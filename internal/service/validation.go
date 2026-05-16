package service

import (
	"strings"
	"unicode/utf8"
)

const maxNameLen = 200

func trimRequired(field, value string) (string, error) {
	v := strings.TrimSpace(value)
	if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > maxNameLen {
		return "", &ValidationError{Message: field + " must be between 1 and 200 characters"}
	}
	return v, nil
}
