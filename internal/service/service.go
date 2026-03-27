package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", errors.New("empty input")
	}

	if isMorse(data) {
		result := morse.ToText(data)
		if strings.TrimSpace(result) == "" {
			return "", errors.New("failed to convert morse to text")
		}
		return result, nil
	}

	result := morse.ToMorse(data)
	if strings.TrimSpace(result) == "" {
		return "", errors.New("failed to convert text to morse")
	}

	return result, nil
}

func isMorse(data string) bool {
	return strings.Trim(data, ".- \n\r\t") == ""
}
