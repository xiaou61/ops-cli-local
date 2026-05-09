package safety

import (
	"errors"
	"regexp"
)

var ErrUnresolvedPlaceholders = errors.New("命令仍包含未解析参数，拒绝执行")

func ValidateExecutable(command string) error {
	if HasUnresolvedPlaceholders(command) {
		return ErrUnresolvedPlaceholders
	}
	return nil
}

func HasUnresolvedPlaceholders(command string) bool {
	return regexp.MustCompile(`\{\{\s*[a-zA-Z0-9_-]+\s*\}\}`).MatchString(command)
}
