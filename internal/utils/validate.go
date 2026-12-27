package utils

import (
	"fmt"
	"regexp"
)

var nameCheck = regexp.MustCompile(`^[a-z0-9_-]+$`)

func ValidateName(p string) error {
	if !nameCheck.MatchString(p) {
		return fmt.Errorf("please enter a valid name [a-z0-9_-]")
	}
	return nil
}
