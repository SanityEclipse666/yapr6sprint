package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Функция автоматически определяет тип содержимого (обычный текст или символы азбуки Морзе)
func AutoDetectAndConvert(input string) (string, error) {
	if len(strings.TrimSpace(input)) == 0 {
		return "", errors.New("input string is empty")
	}
	// Если входные данные - Морзе, то конвертируем в текст
	if isMorse(input) {
		result := morse.ToText(input)
		return result, nil
	}
	// Если входные данные - текст, то конвертируем в Морзе
	result := morse.ToMorse(input)
	return result, nil
}

// Проверяем, является ли строка кодом Морзе
func isMorse(s string) bool {
	trimmed := strings.TrimSpace(s)
	for _, r := range trimmed {
		if r != '.' && r != '-' && r != ' ' && r != '/' && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}
