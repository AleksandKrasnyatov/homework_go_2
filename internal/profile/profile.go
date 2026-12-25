package profile

import (
	"fmt"
	"strings"
	"unicode"
)

// Блок profile — объединяющая задача.
// Здесь нужно закрепить:
// string normalization, int, bool, if,
// форматирование строки и простую бизнес-логику.

// BuildUserCard собирает карточку пользователя.
func BuildUserCard(name string, age int, active bool) string {
	group, statusLabel := "minor", "inactive"

	if age >= 18 {
		group = "adult"
	}

	if active {
		statusLabel = "active"
	}

	return fmt.Sprintf("name=%s age=%d group=%s status=%s", buildName(name), age, group, statusLabel)
}

func buildName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "Unknown"
	}

	lowered := strings.ToLower(trimmed)
	runes := []rune(lowered)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}
