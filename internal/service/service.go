package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)

	if data == "" {
		return "", errors.New("пустая строка")
	}

	if strings.Trim(data, ".- \n\r\t") == "" {
		data = strings.NewReplacer(
			"\r\n", " ",
			"\n", " ",
			"\r", " ",
			"\t", " ",
		).Replace(data)

		return morse.ToText(data), nil
	}

	return morse.ToMorse(data), nil
}
