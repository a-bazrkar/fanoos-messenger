package rules

import (
	"regexp"
	"unicode/utf8"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func getRules() map[string]validation.ValidateFunc {
	return map[string]validation.ValidateFunc{
		"username": isUsername,
		"password": isPassword,
	}
}

func isUsername(vl validation.FieldLevel) bool {
	return usernamePattern.MatchString(vl.Field().String())
}

func isPassword(vl validation.FieldLevel) bool {
	n := utf8.RuneCountInString(vl.Field().String())
	return n >= 8 && n <= 72
}

// RegisterRules installs application-specific validation tags on v.
func RegisterRules(v *validation.Validator) error {
	messages := map[string]string{
		"username": "must be 3-32 letters, numbers, or underscores",
		"password": "must be 8-72 characters",
	}
	for tag, fn := range getRules() {
		builder := v.RegisterRule(tag, fn)
		if msg, ok := messages[tag]; ok {
			builder = builder.WithCustomClientErrorMessage(msg)
		}
		if err := builder.Err(); err != nil {
			return err
		}
	}
	return nil
}
