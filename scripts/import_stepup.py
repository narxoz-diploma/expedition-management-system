"""Импорт выгрузки Step Up (scripts/stepup-export.sql) в организацию step-up.

Люди получают вымышленные имена, телефоны и контакты на случай ЧП: база
показывается на защите. Настоящими остаются походы, записи, явка и даты
рождения. Сверху добавляются походы под день защиты, чтобы были видны все
этапы: день выхода, закрытая очередь, лист ожидания, набор и черновик.

Запуск: python3 scripts/import_stepup.py scripts/stepup-export.csv > /tmp/stepup.sql
"""
import csv
import json
import random
import sys
import uuid
from collections import Counter
from datetime import datetime, timedelta, timezone

ORG = "b0000000-0000-4000-8000-000000000001"
TEST_ADMIN, TEST_LEADER, TEST_MEMBER = (f"a0000000-0000-4000-8000-00000000000{i}" for i in (1, 2, 3))
# Хеш пароля Member2026! из сида: под любым импортированным участником можно войти.
PASSWORD_HASH = "$2a$12$g8/T.KZbPQDP7tDIVaqQMeByfnFYH4PvnckaqnRtw/zUs5623ePc6"
DEFENSE = datetime(2026, 12, 15, 6, 0, tzinfo=timezone.utc)  # 11:00 по Алматы

MALE = ["Айдар", "Алихан", "Арман", "Асхат", "Бауыржан", "Данияр", "Ерасыл", "Жандос", "Ильяс", "Кайрат",
        "Мирас", "Нурлан", "Олжас", "Руслан", "Санжар", "Улан", "Азамат", "Дамир", "Ернар", "Максим",
        "Артём", "Дмитрий", "Илья", "Кирилл", "Никита", "Ержан", "Темирлан", "Адильбек", "Роман", "Даурен"]
FEMALE = ["Аружан", "Айгерим", "Алина", "Балжан", "Жанель", "Назерке", "Сабина", "Томирис", "Улжан",
          "Аяулым", "Диана", "Анастасия", "Виктория", "Дарья", "Екатерина", "Полина", "София", "Мария",
          "Карина", "Динара", "Айым", "Мерей", "Асем", "Индира", "Ксения", "Жибек", "Акерке", "Лаура"]
SURNAMES = ["Байжанов", "Жумабеков", "Касенов", "Мусин", "Сарсенбаев", "Есенов", "Иванов", "Смирнов",
            "Кузнецов", "Попов", "Нурпеисов", "Калиев", "Омаров", "Алиев", "Рахимов", "Садыков",
            "Турсунов", "Шаяхметов", "Абдрахманов", "Ермеков", "Ким", "Ли", "Пак", "Жакупов", "Утепов",
            "Серикбаев", "Волков", "Морозов", "Ибрагимов", "Мамыров", "Тлеубаев", "Бекмуханов"]

TRANSLIT = dict(zip("абвгдеёжзийклмнопрстуфхцчшщъыьэюяәғқңөұүһі",
                    ["a", "b", "v", "g", "d", "e", "e", "zh", "z", "i", "y", "k", "l", "m", "n", "o", "p", "r",
                     "s", "t", "u", "f", "kh", "ts", "ch", "sh", "shch", "", "y", "", "e", "yu", "ya", "a", "g",
                     "q", "ng", "o", "u", "u", "h", "i"]))


def q(value):
    if value is None:
        return "null"
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, (int, float)):
        return str(value)
    return "'" + str(value).replace("'", "''") + "'"


def insert(table, rows, conflict="do nothing"):
    if not rows:
        return ""
    cols = list(rows[0].keys())
    values = ",\n  ".join("(" + ", ".join(q(r[c]) for c in cols) + ")" for r in rows)
    return f"insert into {table} ({', '.join(cols)}) values\n  {values}\non conflict {conflict};\n"


def slugify(text, date):
    s = "".join(TRANSLIT.get(ch, ch) for ch in text.lower())
    s = "".join(ch if ch.isascii() and ch.isalnum() else "-" for ch in s)
    s = "-".join(part for part in s.split("-") if part)
    return f"{s}-{date:%Y-%m-%d}"


def iso(dt):
    return dt.isoformat()


def main(path):
    csv.field_size_limit(10**9)
    data = json.loads(list(csv.reader(open(path, encoding="utf-8")))[1][0])
    rnd = random.Random(15122026)

    hikes = [h for h in data["hikes"] if not (h["status"] == "draft" and h["title"].startswith("Тест"))]
    hike_ids = {h["id"] for h in hikes}
    profiles = {p["id"]: p for p in data["profiles"]}

    # Три реальных профиля становятся тестовыми аккаунтами из README.
    led = Counter(x["user_id"] for x in data["hike_leaders"] if x["hike_id"] in hike_ids)
    completed = Counter(a["user_id"] for a in data["attendance"] if a["result"] == "completed")
    by_role = lambda role: sorted((p for p in profiles.values() if p["role"] == role), key=lambda p: -led[p["id"]])
    member = max((p for p in profiles.values() if p["role"] == "participant"), key=lambda p: completed[p["id"]])
    mapping = {by_role("admin")[0]["id"]: TEST_ADMIN, by_role("leader")[0]["id"]: TEST_LEADER, member["id"]: TEST_MEMBER}
    uid = lambda pid: mapping.get(pid, pid) if pid else None

    taken = set()

    def fake_name():
        while True:
            female = rnd.random() < 0.5
            first = rnd.choice(FEMALE if female else MALE)
            last = rnd.choice(SURNAMES)
            if female and last.endswith(("ов", "ев", "ин")):
                last += "а"
            if (first, last) not in taken:
                taken.add((first, last))
                return f"{first} {last}", last, female

    out = ["begin;", "set local lock_timeout = '5s';",
           f"delete from events where organization_id = '{ORG}' and id::text like 'c0000000-%';",
           f"delete from events where organization_id = '{ORG}' and id::text like 'd0000000-%';",
           # Вымышленные участники сида в Step Up больше не нужны: там теперь настоящие походы.
           f"delete from organization_members where organization_id = '{ORG}' and user_id::text like 'a0000000-%'"
           f" and user_id not in ('{TEST_ADMIN}', '{TEST_LEADER}', '{TEST_MEMBER}');"]

    users, members, contacts = [], [], []
    for n, p in enumerate(sorted(profiles.values(), key=lambda p: p["created_at"]), start=1):
        target = uid(p["id"])
        # Выпускников у платформы нет, а лидер и админ гостем быть не могут.
        status = "member" if p["membership_status"] == "alumni" or p["role"] != "participant" else p["membership_status"]
        if target == p["id"]:
            name, last, female = fake_name()
            year = p["study_year"]
            users.append(dict(
                id=p["id"], email=f"member{n:03d}@stepup.demo", password_hash=PASSWORD_HASH,
                platform_role="user", full_name=name, phone=f"+7701556{n:04d}", birth_date=p["birth_date"],
                occupation="student" if year else None, institution="Narxoz University" if year else None,
                study_year=year, fitness_level=p["fitness_level"], consent_pd_at=p["consent_pd_at"],
                created_at=p["created_at"], updated_at=p["updated_at"]))
            if p["consent_pd_at"]:
                birth = datetime.fromisoformat(p["birth_date"]) if p["birth_date"] else None
                minor = birth is not None and (DEFENSE.replace(tzinfo=None) - birth).days < 18 * 365
                parent = minor or rnd.random() < 0.6
                relation = rnd.choice(["мама", "папа"]) if parent else rnd.choice(["брат", "сестра", "друг"])
                contacts.append(dict(user_id=p["id"], full_name=f"{rnd.choice(FEMALE + MALE)} {last}",
                                     phone=f"+7702556{n:04d}", relation=relation, is_parent=parent))
        members.append(dict(
            organization_id=ORG, user_id=target, role=p["role"], status=status, joined_at=p["joined_at"],
            verified_by=uid(p["verified_by"]), verification_method=p["verification_method"],
            banned_at=p["banned_at"], club_title=p["club_title"], team_order=p["team_order"],
            chat_status=p["club_chat_status"], chat_status_at=p["club_chat_status_at"], created_at=p["created_at"]))

    out.append(insert("users", users))
    out.append(insert("emergency_contacts", contacts))
    member_cols = "role = excluded.role, status = excluded.status, joined_at = excluded.joined_at, club_title = excluded.club_title, team_order = excluded.team_order"
    out.append(insert("organization_members", members, f"(organization_id, user_id) do update set {member_cols}"))

    event_cols = ["id", "slug", "title", "route_name", "summary", "description", "category", "distance_km",
                  "elevation_gain_m", "duration_hours", "starts_at", "meeting_point", "meeting_point_url",
                  "registration_opens_at", "registration_closes_at", "route_lat", "route_lon", "route_altitude_m",
                  "capacity", "open_to_newcomers", "cost_amount", "cost_note", "status", "cancelled_reason",
                  "created_at", "updated_at"]
    events = [dict({c: h[c] for c in event_cols}, organization_id=ORG, type="hike", leader_id=uid(h["leader_id"]))
              for h in hikes]
    out.append(insert("events", events))
    out.append(insert("event_leaders", [dict(event_id=x["hike_id"], user_id=uid(x["user_id"]), added_by=uid(x["added_by"]),
                                             added_at=x["added_at"]) for x in data["hike_leaders"] if x["hike_id"] in hike_ids]))
    reg_cols = ["id", "status", "waitlist_pos", "manual_override", "as_leader", "created_at", "promoted_at",
                "cancelled_at", "was_late_cancel", "cancelled_by_leader", "chat_status", "chat_status_at"]
    out.append(insert("registrations", [dict({c: r[c] for c in reg_cols}, event_id=r["hike_id"], user_id=uid(r["user_id"]))
                                        for r in data["registrations"] if r["hike_id"] in hike_ids]))
    out.append(insert("attendance", [dict(id=a["id"], event_id=a["hike_id"], user_id=uid(a["user_id"]), result=a["result"],
                                          marked_by=uid(a["marked_by"]), marked_at=a["marked_at"])
                                     for a in data["attendance"] if a["hike_id"] in hike_ids]))
    out.append(insert("strike_excuses", [dict(event_id=s["hike_id"], user_id=uid(s["user_id"]), kind=s["kind"],
                                              excused_by=uid(s["excused_by"]), excused_at=s["excused_at"])
                                         for s in data["strike_excuses"] if s["hike_id"] in hike_ids]))

    gear_slug = {g["id"]: g["slug"] for g in data["gear_items"]}
    out.append("insert into user_gear (user_id, gear_id, ownership, updated_at)\nselect x.user_id::uuid, g.id, x.ownership, x.updated_at::timestamptz\n"
               "  from (values " + ",\n    ".join(f"({q(uid(u['user_id']))}, {q(gear_slug[u['gear_id']])}, {q(u['ownership'])}, {q(u['updated_at'])})"
                                                   for u in data["user_gear"] if u["gear_id"] in gear_slug) +
               f") as x(user_id, slug, ownership, updated_at)\n  join gear_items g on g.organization_id = '{ORG}' and g.slug = x.slug\n"
               "on conflict (user_id, gear_id) do update set ownership = excluded.ownership;\n")

    s = data["club_settings"][0]
    out.append(f"update organization_settings set late_cancel_weight = {s['late_cancel_weight']}, no_show_weight = {s['no_show_weight']}, "
               f"restriction_threshold = {s['restriction_threshold']}, strike_lifetime_hikes = {s['strike_lifetime_hikes']}, "
               f"strikes_counted_from = {q(s['strikes_counted_from'])} where organization_id = '{ORG}';\n")

    out.append(demo_events(hikes, members, rnd, uid))
    out.append("commit;")
    print("\n".join(out))

    # Пары «поход - снимки» для загрузки через API: path, thumb_path, порядок, на главной.
    photos = [dict(event_id=p["hike_id"], path=p["path"], thumb=p["thumb_path"], sort_order=p["sort_order"],
                   featured=p["featured"]) for p in data["hike_photos"] if p["hike_id"] in hike_ids]
    json.dump(photos, open("/tmp/stepup-photos.json", "w"))


def demo_events(hikes, members, rnd, uid):
    """Походы под 15 декабря 11:00 на основе настоящих маршрутов."""
    by_title = {}
    for h in sorted(hikes, key=lambda h: h["starts_at"]):
        by_title[h["title"]] = h
    pool = [m["user_id"] for m in members if m["role"] == "participant" and m["status"] == "member"
            and m["user_id"] != TEST_MEMBER]
    guests = [m["user_id"] for m in members if m["status"] == "guest"]
    rnd.shuffle(pool)
    rnd.shuffle(guests)
    real_leaders = [m["user_id"] for m in members if m["role"] in ("leader", "admin")
                    and m["user_id"] not in (TEST_ADMIN, TEST_LEADER)]
    t = lambda d, h, m=0: datetime(2026, 12, d, h, m, tzinfo=timezone.utc)

    plans = [
        # День выхода: явка уже открыта, итога ещё нет.
        dict(n=1, src="Горельник", start=t(15, 7), opens=t(12, 7), closes=t(14, 13), cap=25,
             confirmed=20, newbies=4, waitlist=0, late=1, leaders=[TEST_LEADER, TEST_ADMIN], member="confirmed"),
        # Запись закрылась утром, одно место освободилось: очередь стоит.
        dict(n=2, src="Гора Волчья", start=t(16, 3), opens=t(12, 7, 15), closes=t(15, 5), cap=25,
             confirmed=24, newbies=0, waitlist=3, late=1, late_at=t(15, 5, 40), leaders=[TEST_LEADER, real_leaders[0]]),
        # Набор идёт, мест нет, очередь двигается сама. Тестовый участник вторым.
        dict(n=3, src="Поляна Терра", start=t(20, 3), opens=t(12, 7, 15), closes=t(19, 11), cap=20,
             confirmed=20, newbies=2, waitlist=5, late=0, leaders=[TEST_ADMIN], member="waitlist"),
        # Набор открыт, места есть.
        dict(n=4, src="Эдельвейс-дорога-БАО", start=t(27, 3), opens=t(12, 7, 15), closes=t(26, 11), cap=40,
             confirmed=12, newbies=5, waitlist=0, late=0, leaders=[TEST_LEADER]),
    ]
    out, used_slugs = [], set()
    for plan in plans:
        src = by_title[plan["src"]]
        eid = f"d0000000-0000-4000-8000-{plan['n']:012d}"
        slug = slugify(src["route_name"] or src["title"], plan["start"] + timedelta(hours=5))
        used_slugs.add(slug)
        event = {c: src[c] for c in ["title", "route_name", "summary", "description", "category", "distance_km",
                                     "elevation_gain_m", "duration_hours", "meeting_point", "meeting_point_url",
                                     "route_lat", "route_lon", "route_altitude_m", "cost_amount", "cost_note"]}
        event.update(id=eid, organization_id=ORG, slug=slug, type="hike", status="published",
                     starts_at=iso(plan["start"]), registration_opens_at=iso(plan["opens"]),
                     registration_closes_at=iso(plan["closes"]), capacity=plan["cap"],
                     open_to_newcomers=plan["newbies"] > 0, leader_id=plan["leaders"][0],
                     created_at=iso(plan["opens"] - timedelta(days=2)))
        out.append(insert("events", [event]))
        out.append(insert("event_leaders", [dict(event_id=eid, user_id=u, added_by=plan["leaders"][0]) for u in plan["leaders"]]))

        regs = [dict(event_id=eid, user_id=u, status="confirmed", waitlist_pos=None, as_leader=True,
                     created_at=iso(plan["opens"]), cancelled_at=None, was_late_cancel=False, chat_status="added",
                     chat_status_at=iso(plan["opens"] + timedelta(hours=3))) for u in plan["leaders"]]
        people = pool[: plan["confirmed"] - plan["newbies"]] + guests[: plan["newbies"]]
        rnd.shuffle(pool)
        rnd.shuffle(guests)
        if plan.get("member") == "confirmed":
            people[-1] = TEST_MEMBER
        tail = [u for u in pool if u not in people]
        step = (min(plan["closes"], DEFENSE - timedelta(hours=2)) - plan["opens"]) / (len(people) + plan["waitlist"] + plan["late"] + 1)
        at = lambda i: iso(plan["opens"] + step * (i + 1))
        for i, u in enumerate(people):
            chat = "added" if plan["n"] == 1 and i < 14 else ("invited" if plan["n"] == 1 and i < 16 else None)
            regs.append(dict(event_id=eid, user_id=u, status="confirmed", waitlist_pos=None, as_leader=False,
                             created_at=at(i), cancelled_at=None, was_late_cancel=False, chat_status=chat,
                             chat_status_at=iso(plan["opens"] + timedelta(days=1)) if chat else None))
        queue = tail[: plan["waitlist"]]
        if plan.get("member") == "waitlist":
            queue[1] = TEST_MEMBER
        for i, u in enumerate(queue):
            regs.append(dict(event_id=eid, user_id=u, status="waitlist", waitlist_pos=i + 1, as_leader=False,
                             created_at=at(len(people) + i), cancelled_at=None, was_late_cancel=False,
                             chat_status=None, chat_status_at=None))
        for i, u in enumerate(tail[plan["waitlist"]: plan["waitlist"] + plan["late"]]):
            late_at = plan.get("late_at", plan["closes"] + timedelta(hours=5))
            regs.append(dict(event_id=eid, user_id=u, status="cancelled", waitlist_pos=None, as_leader=False,
                             created_at=at(len(people) + plan["waitlist"] + i), cancelled_at=iso(late_at),
                             was_late_cancel=True, chat_status=None, chat_status_at=None))
        out.append(insert("registrations", regs))

    draft_src = by_title["Пик Букреева"]
    draft = {c: draft_src[c] for c in ["title", "route_name", "summary", "description", "category", "distance_km",
                                       "elevation_gain_m", "duration_hours", "meeting_point", "meeting_point_url",
                                       "route_lat", "route_lon", "route_altitude_m", "cost_amount", "cost_note"]}
    draft.update(id="d0000000-0000-4000-8000-000000000005", organization_id=ORG, type="hike", status="draft",
                 slug=slugify(draft_src["route_name"] or draft_src["title"], datetime(2027, 1, 10)),
                 starts_at=iso(datetime(2027, 1, 10, 2, tzinfo=timezone.utc)), registration_opens_at=None,
                 registration_closes_at=None, capacity=15, open_to_newcomers=False, leader_id=TEST_LEADER,
                 created_at=iso(datetime(2026, 12, 10, 9, tzinfo=timezone.utc)))
    out.append(insert("events", [draft]))
    out.append(insert("event_leaders", [dict(event_id=draft["id"], user_id=TEST_LEADER, added_by=TEST_LEADER)]))
    out.append(insert("registrations", [dict(event_id=draft["id"], user_id=TEST_LEADER, status="confirmed", as_leader=True)]))
    return "\n".join(out)


if __name__ == "__main__":
    main(sys.argv[1])
