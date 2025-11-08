package service

import (
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorseCode(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, char := range s {
		if char != '.' && char != '-' && !unicode.IsSpace(char) {
			return false
		}
	}
	return strings.Contains(s, ".") || strings.Contains(s, "-")
}

func ConversionText(s string) string {
	if isMorseCode(s) {
		return morse.ToText(s)
	}
	return morse.ToMorse(s)
}
