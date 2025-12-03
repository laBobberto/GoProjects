package main

import (
	"errors"
	"strings"
	"unicode"
)

// ErrInvalidString возвращается, когда формат строки некорректен
var ErrInvalidString = errors.New("invalid string")

// Unpack преобразует строку вида "a4bc2d5e" в "aaaabccddddde".
// Поддерживает escape-последовательности для цифр и слеша: "\4" -> "4".
func Unpack(s string) (string, error) {
	if s == "" {
		return "", nil
	}

	// Используем []rune для корректной работы с Unicode символами
	runes := []rune(s)
	var builder strings.Builder
	// Предварительно выделяем память (длина * 2)
	builder.Grow(len(runes) * 2)

	var lastRune rune
	var hasLast bool

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		switch {
		case unicode.IsDigit(r):
			// Если встретили цифру, значит нужно повторить предыдущий символ
			if !hasLast {
				return "", ErrInvalidString
			}

			count := int(r - '0')
			// Записываем накопленный символ count раз
			for k := 0; k < count; k++ {
				builder.WriteRune(lastRune)
			}
			hasLast = false

		case r == '\\':
			// Обработка escape-последовательности
			if hasLast {
				builder.WriteRune(lastRune)
			}

			// Проверяем, есть ли символ после слеша
			if i+1 >= len(runes) {
				return "", ErrInvalidString
			}

			// Перепрыгиваем на следующий символ и запоминаем его как обычный
			i++
			lastRune = runes[i]
			hasLast = true

		default:
			// Обычный символ
			if hasLast {
				builder.WriteRune(lastRune)
			}

			// Запоминаем текущий символ
			lastRune = r
			hasLast = true
		}
	}

	// Если после цикла остался "висящий" символ, дописываем его
	if hasLast {
		builder.WriteRune(lastRune)
	}

	return builder.String(), nil
}
