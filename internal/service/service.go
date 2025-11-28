// Пакет service определяет тип входных данных и выполняет конвертацию.
package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// DetectPattern определяет тип входных данных (текст или код Морзе).
// Также возвращает ошибку, если входная строка пуста или содержит только пробелы.
func DetectPattern(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("no text or morse has been given")
	}
	isMorse := true
	for _, char := range text {
		if char != '.' && char != '-' && char != ' ' {
			isMorse = false
			break
		}
	}

	if isMorse {
		return morse.ToText(text), nil
	}
	return morse.ToMorse(text), nil
}
