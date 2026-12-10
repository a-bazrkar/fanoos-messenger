package rules

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"

func getRules() map[string]validation.ValidateFunc {
	return map[string]validation.ValidateFunc{}
}

// RegisterRules installs application-specific validation tags on v.
func RegisterRules(v *validation.Validator) error {
	for tag, fn := range getRules() {
		if err := v.RegisterRule(tag, fn).Err(); err != nil {
			return err
		}
	}
	return nil
}
