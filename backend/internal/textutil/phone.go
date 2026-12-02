// Package textutil - чистые функции разбора ввода: телефон, адреса.
// Без зависимостей приложения, чтобы их было просто тестировать.
package textutil

import (
	"regexp"
	"strings"
)

var (
	// Мобильные под кодом +7: Казахстан (70x, 74x-77x) и Россия (9xx).
	// Городские номера отсекаются - WhatsApp на них не работает.
	sevenMobile = regexp.MustCompile(`^(7[04567]\d{8}|9\d{9})$`)
	// Остальные страны проверяются только по форме E.164: мобильные префиксы
	// полутора сотен стран угадывать нельзя, проверка, отклоняющая настоящий
	// номер, вреднее отсутствующей.
	international  = regexp.MustCompile(`^[1-9]\d{7,14}$`)
	separatorsOnly = regexp.MustCompile(`^[0-9 ().-]+$`)
	nonDigits      = regexp.MustCompile(`\D`)
)

// NormalizePhone приводит телефон к виду +<код><номер> или возвращает "",
// если на телефон не похоже. Повторяет frontend/src/lib/phone.ts.
func NormalizePhone(input string) string {
	trimmed := strings.TrimSpace(input)
	body := strings.TrimPrefix(trimmed, "+")
	if !separatorsOnly.MatchString(body) {
		return ""
	}
	digits := nonDigits.ReplaceAllString(trimmed, "")
	if digits == "" {
		return ""
	}

	if strings.HasPrefix(trimmed, "+") {
		if strings.HasPrefix(digits, "7") {
			// Со своим кодом обязаны идти ровно 10 цифр, иначе короткий номер
			// молча стал бы чужим.
			if len(digits) != 11 {
				return ""
			}
			national := digits[1:]
			if sevenMobile.MatchString(national) {
				return "+7" + national
			}
			return ""
		}
		if international.MatchString(digits) {
			return "+" + digits
		}
		return ""
	}

	var national string
	switch {
	case len(digits) == 11 && (digits[0] == '7' || digits[0] == '8'):
		national = digits[1:]
	case len(digits) == 10:
		national = digits
	default:
		return ""
	}
	if sevenMobile.MatchString(national) {
		return "+7" + national
	}
	return ""
}
