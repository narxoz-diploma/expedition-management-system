package textutil

import (
	"regexp"
	"strings"
	"time"
)

var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh",
	'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o",
	'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "kh", 'ц': "ts",
	'ч': "ch", 'ш': "sh", 'щ': "shch", 'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu",
	'я': "ya",
	'ә': "a", 'ғ': "g", 'қ': "q", 'ң': "ng", 'ө': "o", 'ұ': "u", 'ү': "u", 'һ': "h", 'і': "i",
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify - латиница, цифры и дефисы: адрес должен читаться и пересылаться.
func Slugify(text string, maxLen int) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		if t, ok := translit[r]; ok {
			b.WriteString(t)
		} else {
			b.WriteRune(r)
		}
	}
	slug := strings.Trim(nonSlug.ReplaceAllString(b.String(), "-"), "-")
	if len(slug) > maxLen {
		slug = strings.TrimRight(slug[:maxLen], "-")
	}
	return slug
}

// EventSlug - название и дата выхода в поясе организации, как в Step Up:
// «kok-zhaylyau-2026-09-14». Дата в адресе отличает повторы одного маршрута.
func EventSlug(title string, startsAt time.Time, loc *time.Location) string {
	date := startsAt.In(loc).Format("2006-01-02")
	if base := Slugify(title, 60); base != "" {
		return base + "-" + date
	}
	return "hike-" + date
}
