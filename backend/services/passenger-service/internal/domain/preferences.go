package domain

import "regexp"

var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

func ValidateContactPhone(phone string) bool {
	return phoneRegex.MatchString(phone)
}
