package text

import (
	"strings"
)

// Блок text закрепляет работу со строками:
// string, byte, rune, immutable string, Unicode,
// пакет strings и простые операции над текстом.

// ByteLen возвращает длину строки в байтах.
func ByteLen(s string) int {
	return len(s)
}

// RuneLen возвращает количество кодовых точек Unicode в строке.
func RuneLen(s string) int {
	return len([]rune(s))
}

// FirstRune возвращает первую кодовую точку Unicode строки.
func FirstRune(s string) string {
	if s == "" {
		return ""
	}
	return string([]rune(s)[0])
}

// LastRune возвращает последнюю кодовую точку Unicode строки.
func LastRune(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	return string(runes[len(runes)-1])
}

// Trim убирает пробелы по краям строки.
func Trim(s string) string {
	return strings.TrimSpace(s)
}

// ToLower переводит строку в нижний регистр.
func ToLower(s string) string {
	return strings.ToLower(s)
}

// ToUpper переводит строку в верхний регистр.
func ToUpper(s string) string {
	return strings.ToUpper(s)
}

// NormalizeEmail нормализует email.
func NormalizeEmail(email string) string {
	return Trim(ToLower(email))
}

// ContainsWord проверяет, содержит ли text подстроку word.
func ContainsWord(text, word string) bool {
	if word == "" {
		return true
	}
	return strings.Contains(text, word)
}

// ReplaceFirstRune заменяет первую кодовую точку Unicode строки.
func ReplaceFirstRune(s string, r rune) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = r
	return string(runes)
}

// ReverseRunes разворачивает строку по кодовым точкам Unicode.
func ReverseRunes(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; j-- {
		runes[i], runes[j] = runes[j], runes[i]
		i++
	}
	return string(runes)
}

// Initials возвращает инициалы имени и фамилии.
func Initials(firstName, lastName string) string {
	initials := ""
	firstLetter := FirstRune(Trim(firstName))
	secondLetter := FirstRune(Trim(lastName))
	if firstLetter != "" {
		initials = ToUpper(firstLetter)
	}
	if secondLetter != "" {
		initials += ToUpper(secondLetter)
	}
	return initials
}

// RepeatWord повторяет слово count раз.
func RepeatWord(word string, count int) string {
	if count <= 0 {
		return ""
	}

	result := word
	for i := 1; i < count; i++ {
		result += word
	}
	return result
}

// JoinWithComma объединяет строки через запятую.
func JoinWithComma(values []string) string {
	length := len(values)
	if length == 0 || values == nil {
		return ""
	}

	result := values[0]
	for i := 1; i < length; i++ {
		result += "," + values[i]
	}
	return result
}

// IsPalindrome проверяет, является ли строка палиндромом.
func IsPalindrome(s string) bool {
	runes := []rune(ToLower(s))
	for i, j := 0, len(runes)-1; i < j; j-- {
		if runes[i] == ' ' {
			i++
		}
		if runes[j] == ' ' {
			j--
		}
		if runes[i] != runes[j] {
			return false
		}
		i++
	}
	return true
}
