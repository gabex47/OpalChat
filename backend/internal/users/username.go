package users

import (
	"errors"
	"regexp"
	"strings"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,24}$`)

func NormalizeUsername(value string) (string, error) {
	username := strings.TrimSpace(strings.ToLower(value))
	username = strings.TrimPrefix(username, "@")

	if !usernamePattern.MatchString(username) {
		return "", errors.New("username must be 3-24 characters and use only letters, numbers, or underscores")
	}

	return username, nil
}
