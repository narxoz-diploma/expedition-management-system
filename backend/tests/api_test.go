//go:build integration

package tests

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthenticationFlow(t *testing.T) {
	anon := &client{t: t}
	email := fmt.Sprintf("flow-%d@example.com", userCounterNext())

	res := anon.do(http.MethodPost, "/auth/register", map[string]string{
		"email": email, "password": "mountain-2026", "fullName": "Айгерим Сапарова",
	})
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))

	t.Run("повторная регистрация на ту же почту", func(t *testing.T) {
		res := (&client{t: t}).do(http.MethodPost, "/auth/register", map[string]string{
			"email": email, "password": "mountain-2026", "fullName": "Другой Человек",
		})
		assert.Equal(t, http.StatusConflict, res.Status)
		assert.Equal(t, "EMAIL_TAKEN", res.code(t))
	})

	t.Run("неверный пароль", func(t *testing.T) {
		res := (&client{t: t}).do(http.MethodPost, "/auth/login", map[string]string{"email": email, "password": "wrong-one"})
		assert.Equal(t, http.StatusUnauthorized, res.Status)
		assert.Equal(t, "INVALID_CREDENTIALS", res.code(t))
	})

	res = anon.do(http.MethodPost, "/auth/login", map[string]string{"email": email, "password": "mountain-2026"})
	require.Equal(t, http.StatusOK, res.Status)
	var tk tokens
	res.decode(t, &tk)

	t.Run("профиль с токеном и без", func(t *testing.T) {
		me := (&client{t: t, token: tk.AccessToken}).do(http.MethodGet, "/me", nil)
		assert.Equal(t, http.StatusOK, me.Status)
		noToken := (&client{t: t}).do(http.MethodGet, "/me", nil)
		assert.Equal(t, http.StatusUnauthorized, noToken.Status)
		badToken := (&client{t: t, token: "forged.token.value"}).do(http.MethodGet, "/me", nil)
		assert.Equal(t, http.StatusUnauthorized, badToken.Status)
	})

	t.Run("refresh меняет токен, старый больше не работает", func(t *testing.T) {
		first := anon.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": tk.RefreshToken})
		require.Equal(t, http.StatusOK, first.Status)
		var rotated tokens
		first.decode(t, &rotated)
		assert.NotEqual(t, tk.RefreshToken, rotated.RefreshToken)

		reused := anon.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": tk.RefreshToken})
		assert.Equal(t, http.StatusUnauthorized, reused.Status)

		// Повтор отозванного токена гасит все сессии, включая новую.
		afterTheft := anon.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": rotated.RefreshToken})
		assert.Equal(t, http.StatusUnauthorized, afterTheft.Status)
	})

	t.Run("пароль хранится хешем", func(t *testing.T) {
		var hash string
		require.NoError(t, db.Raw("select password_hash from users where email = ?", email).Scan(&hash).Error)
		assert.NotContains(t, hash, "mountain-2026")
		assert.Contains(t, hash, "$2a$")
	})
}

func TestRolesAndPermissions(t *testing.T) {
	admin, org, event := newOrgWithEvent(t, 10, true)
	outsider, _ := signUp(t, "Посторонний Человек")

	t.Run("посторонний не правит организацию", func(t *testing.T) {
		res := outsider.do(http.MethodPatch, "/orgs/"+org.Slug, map[string]any{"name": "Захваченный клуб"})
		assert.Equal(t, http.StatusForbidden, res.Status)
	})

	t.Run("посторонний не создаёт события", func(t *testing.T) {
		res := outsider.do(http.MethodPost, "/orgs/"+org.Slug+"/events", map[string]any{"title": "Чужое событие"})
		assert.Equal(t, http.StatusForbidden, res.Status)
	})

	t.Run("состав с телефонами только лидеру", func(t *testing.T) {
		assert.Equal(t, http.StatusForbidden, outsider.do(http.MethodGet, "/events/"+event.ID+"/roster", nil).Status)
		assert.Equal(t, http.StatusUnauthorized, (&client{t: t}).do(http.MethodGet, "/events/"+event.ID+"/roster", nil).Status)
		assert.Equal(t, http.StatusOK, admin.do(http.MethodGet, "/events/"+event.ID+"/roster", nil).Status)
	})

	t.Run("черновик не виден посторонним", func(t *testing.T) {
		var draft created
		res := admin.do(http.MethodPost, "/orgs/"+org.Slug+"/events", map[string]any{
			"title": "Черновой маршрут", "category": 1, "capacity": 5, "startsAt": "2030-01-01T05:00:00Z",
		})
		require.Equal(t, http.StatusCreated, res.Status)
		res.decode(t, &draft)
		assert.Equal(t, http.StatusNotFound, outsider.do(http.MethodGet, "/events/"+draft.ID, nil).Status)
		assert.Equal(t, http.StatusOK, admin.do(http.MethodGet, "/events/"+draft.ID, nil).Status)
	})

	t.Run("раздел админа платформы закрыт обычному пользователю", func(t *testing.T) {
		assert.Equal(t, http.StatusForbidden, admin.do(http.MethodGet, "/admin/users", nil).Status)
	})

	t.Run("админ назначает лидера, последнего админа понизить нельзя", func(t *testing.T) {
		var me struct{ ID string }
		admin.do(http.MethodGet, "/me", nil).decode(t, &me)
		res := admin.do(http.MethodPut, "/orgs/"+org.Slug+"/members/"+me.ID+"/role", map[string]string{"role": "participant"})
		assert.Equal(t, http.StatusUnprocessableEntity, res.Status)
		assert.Equal(t, "LAST_ADMIN", res.code(t))
	})
}

func TestEventCrudAndRegistration(t *testing.T) {
	admin, org, event := newOrgWithEvent(t, 2, true)

	t.Run("валидация на сервере", func(t *testing.T) {
		res := admin.do(http.MethodPost, "/orgs/"+org.Slug+"/events", map[string]any{"title": "x", "category": 9})
		assert.Equal(t, http.StatusBadRequest, res.Status)
		assert.Equal(t, "VALIDATION_ERROR", res.code(t))
	})

	guest, _ := signUp(t, "Гость Первый")
	t.Run("без анкеты записаться нельзя", func(t *testing.T) {
		res := guest.do(http.MethodPost, "/events/"+event.ID+"/registration", nil)
		assert.Equal(t, http.StatusUnprocessableEntity, res.Status)
		assert.Equal(t, "PROFILE_INCOMPLETE", res.code(t))
	})

	completeProfile(t, guest, userCounterNext())
	res := guest.do(http.MethodPost, "/events/"+event.ID+"/registration", nil)
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))
	var placement struct{ Status string }
	res.decode(t, &placement)
	assert.Equal(t, "confirmed", placement.Status)

	t.Run("место сбора видно записанному", func(t *testing.T) {
		var point struct{ Visible bool }
		guest.do(http.MethodGet, "/events/"+event.ID+"/meeting-point", nil).decode(t, &point)
		assert.True(t, point.Visible)
	})

	t.Run("правка события и счётчики", func(t *testing.T) {
		res := admin.do(http.MethodPut, "/events/"+event.ID, map[string]any{
			"title": "Кок-Жайляу через Казачку", "category": 2, "capacity": 3, "openToNewcomers": true,
			"startsAt": "2030-06-01T03:00:00Z",
		})
		require.Equal(t, http.StatusOK, res.Status, string(res.Body))
		var view struct {
			Title          string
			Capacity       int
			ConfirmedCount int
			LeaderCount    int
		}
		(&client{t: t}).do(http.MethodGet, "/events/"+event.ID, nil).decode(t, &view)
		assert.Equal(t, "Кок-Жайляу через Казачку", view.Title)
		assert.Equal(t, 3, view.Capacity)
		assert.Equal(t, 1, view.ConfirmedCount, "лидер место участника не занимает")
		assert.Equal(t, 1, view.LeaderCount)
	})

	t.Run("отмена записи", func(t *testing.T) {
		assert.Equal(t, http.StatusOK, guest.do(http.MethodDelete, "/events/"+event.ID+"/registration", nil).Status)
		again := guest.do(http.MethodDelete, "/events/"+event.ID+"/registration", nil)
		assert.Equal(t, "NOT_REGISTERED", again.code(t))
	})

	t.Run("удалить можно только черновик", func(t *testing.T) {
		res := admin.do(http.MethodDelete, "/events/"+event.ID, nil)
		assert.Equal(t, "NOT_A_DRAFT", res.code(t))
	})

	t.Run("поиск и пагинация", func(t *testing.T) {
		var page struct {
			Items []struct{ Slug string }
			Total int
		}
		(&client{t: t}).do(http.MethodGet, "/orgs?q="+url.QueryEscape("Клуб")+"&limit=1", nil).decode(t, &page)
		assert.GreaterOrEqual(t, page.Total, 1)
		assert.Len(t, page.Items, 1, "limit=1 - одна организация на страницу")
	})
}

// TestConcurrentRegistrationDoesNotOverbook - двадцать человек жмут
// «Записаться» одновременно на пять мест. Без блокировки строки события
// каждая транзакция видит свободные места и занимает их: мест становится
// больше, чем есть. Тест проверен на способность падать: если убрать
// FOR UPDATE из EventRepository.FindForUpdate, confirmed выходит больше пяти.
func TestConcurrentRegistrationDoesNotOverbook(t *testing.T) {
	const capacity, people = 5, 20
	_, _, event := newOrgWithEvent(t, capacity, true)

	clients := make([]*client, people)
	for i := range clients {
		clients[i], _ = signUp(t, fmt.Sprintf("Участник %c", 'А'+i))
		completeProfile(t, clients[i], userCounterNext())
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	statuses := make([]int, people)
	for i, c := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			statuses[i] = c.do(http.MethodPost, "/events/"+event.ID+"/registration", nil).Status
		}()
	}
	close(start)
	wg.Wait()

	for i, status := range statuses {
		assert.Equal(t, http.StatusCreated, status, "запрос %d", i)
	}

	var confirmed, waitlist int64
	require.NoError(t, db.Raw(`select count(*) from registrations
		where event_id = ? and status = 'confirmed' and not as_leader`, event.ID).Scan(&confirmed).Error)
	require.NoError(t, db.Raw(`select count(*) from registrations
		where event_id = ? and status = 'waitlist'`, event.ID).Scan(&waitlist).Error)
	assert.Equal(t, int64(capacity), confirmed, "мест занято больше, чем есть")
	assert.Equal(t, int64(people-capacity), waitlist)

	var distinct int64
	require.NoError(t, db.Raw(`select count(distinct waitlist_pos) from registrations
		where event_id = ? and status = 'waitlist'`, event.ID).Scan(&distinct).Error)
	assert.Equal(t, int64(people-capacity), distinct, "позиции в очереди не должны повторяться")
}

func userCounterNext() int {
	userCounter.Lock()
	defer userCounter.Unlock()
	userCounter.n++
	return userCounter.n + 1000
}

// TestKnownPhonesAcceptPlatformUsers - номер из списка группы делает
// участником и того, кто на платформе есть, а в организацию ещё не заходил.
// Такой человек раньше оставался гостем: строки членства у него не было,
// и обновлять было нечего.
func TestKnownPhonesAcceptPlatformUsers(t *testing.T) {
	admin, org, _ := newOrgWithEvent(t, 5, true)
	person, tk := signUp(t, "Давний Участник")
	n := userCounterNext()
	completeProfile(t, person, n)

	res := admin.do(http.MethodPost, "/orgs/"+org.Slug+"/known-phones", map[string]string{
		"phones": fmt.Sprintf("+7701%07d\nгородской 8 727 123 45 67", n), "note": "группа",
	})
	require.Equal(t, http.StatusOK, res.Status, string(res.Body))
	var result struct {
		Added      int64
		MatchedNow int64
		Rejected   []string
	}
	res.decode(t, &result)
	assert.Equal(t, int64(1), result.Added)
	assert.Equal(t, int64(1), result.MatchedNow)
	assert.Len(t, result.Rejected, 1)

	var status string
	require.NoError(t, db.Raw(`select m.status from organization_members m
		join organizations o on o.id = m.organization_id
		where o.slug = ? and m.user_id = ?`, org.Slug, tk.User.ID).Scan(&status).Error)
	assert.Equal(t, "member", status)
}

// TestOrganizationDashboard - статистика видна только лидерам организации и
// считает прошедшее событие с отмеченным итогом.
func TestOrganizationDashboard(t *testing.T) {
	admin, org, _ := newOrgWithEvent(t, 5, true)

	var past created
	res := admin.do(http.MethodPost, "/orgs/"+org.Slug+"/events", map[string]any{
		"title": "Бутаковка", "category": 1, "capacity": 4, "openToNewcomers": true, "distanceKm": 8,
		"startsAt": time.Now().Add(-3 * time.Hour).UTC().Format(time.RFC3339),
	})
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))
	res.decode(t, &past)
	require.Equal(t, http.StatusOK, admin.do(http.MethodPost, "/events/"+past.ID+"/publish", nil).Status)

	hiker, _ := signUp(t, "Участник Походный")
	completeProfile(t, hiker, userCounterNext())
	var me struct{ ID string }
	hiker.do(http.MethodGet, "/me", nil).decode(t, &me)
	res = admin.do(http.MethodPost, "/events/"+past.ID+"/participants", map[string]any{"userId": me.ID})
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))
	res = admin.do(http.MethodPut, "/events/"+past.ID+"/attendance/"+me.ID, map[string]any{"result": "completed"})
	require.Equal(t, http.StatusOK, res.Status, string(res.Body))

	t.Run("участнику закрыто", func(t *testing.T) {
		res := hiker.do(http.MethodGet, "/orgs/"+org.Slug+"/dashboard", nil)
		assert.Equal(t, http.StatusForbidden, res.Status)
	})

	var dashboard struct {
		Months int
		Totals struct {
			EventsHeld, Participations, UniqueParticipants int
			PersonKm                                       float64
		}
		Outcomes []struct {
			Result string
			Count  int
		}
		ByMonth []struct {
			Month  string
			Events int
		}
		TopParticipants []struct {
			FullName string
			Count    int
		}
		Recent []struct {
			Slug      string
			Completed int
		}
	}
	res = admin.do(http.MethodGet, "/orgs/"+org.Slug+"/dashboard?months=3", nil)
	require.Equal(t, http.StatusOK, res.Status, string(res.Body))
	res.decode(t, &dashboard)

	assert.Equal(t, 3, dashboard.Months)
	assert.Len(t, dashboard.ByMonth, 3, "пустые месяцы тоже приходят")
	assert.Equal(t, 1, dashboard.Totals.EventsHeld, "будущее событие в статистику не входит")
	assert.Equal(t, 1, dashboard.Totals.Participations, "лидер участником не считается")
	assert.Equal(t, 8.0, dashboard.Totals.PersonKm)
	require.Len(t, dashboard.Outcomes, 1)
	assert.Equal(t, "completed", dashboard.Outcomes[0].Result)
	require.Len(t, dashboard.TopParticipants, 1)
	assert.Equal(t, 1, dashboard.TopParticipants[0].Count)
	require.Len(t, dashboard.Recent, 1)
	assert.Equal(t, past.Slug, dashboard.Recent[0].Slug)
	assert.Equal(t, 1, dashboard.Recent[0].Completed)
}
