package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert функция преобразования морзе -> текст или текст -> морзе в зависимости от исходной строки
func Convert(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("empty data")
	}

	if isMorse(s) {
		result := morse.ToText(s)
		if result == "" {
			return "", errors.New("failed to convert morse to text")
		}
		return result, nil
	}

	result := morse.ToMorse(s)
	if result == "" {
		return "", errors.New("failed to convert text to morse")
	}
	return result, nil
}

// isMorse проверяет, состоит ли строка только из символов азбуки морзе
func isMorse(s string) bool {
	for _, c := range s {
		if c != '.' && c != '-' && c != ' ' {
			return false
		}
	}
	return true
}
