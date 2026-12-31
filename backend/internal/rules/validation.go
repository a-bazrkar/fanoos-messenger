package rules

import (
	"regexp"
	"unicode/utf8"

	isemoji "github.com/emoj-info/go-isemoji"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func getRules() map[string]validation.ValidateFunc {
	return map[string]validation.ValidateFunc{
		"username":                     isUsername,
		"password":                     isPassword,
		"presence_mode":                isPresenceMode,
		"visibility":                   isVisibility,
		"who_can_message":              isWhoCanMessage,
		"who_can_send_friend_requests": isWhoCanSendFriendRequests,
		"who_can_add_to_groups":        isWhoCanAddToGroups,
		"emoji":                        isEmoji,
	}
}

func isUsername(vl validation.FieldLevel) bool {
	return usernamePattern.MatchString(vl.Field().String())
}

func isPassword(vl validation.FieldLevel) bool {
	n := utf8.RuneCountInString(vl.Field().String())
	return n >= 8 && n <= 72
}

func isPresenceMode(vl validation.FieldLevel) bool {
	switch constant.PresenceMode(vl.Field().String()) {
	case constant.PresenceModeOnline, constant.PresenceModeDND, constant.PresenceModeOffline:
		return true
	default:
		return false
	}
}

func isVisibility(vl validation.FieldLevel) bool {
	switch constant.Visibility(vl.Field().String()) {
	case constant.VisibilityEveryone, constant.VisibilityFriends, constant.VisibilityNobody:
		return true
	default:
		return false
	}
}

func isWhoCanMessage(vl validation.FieldLevel) bool {
	switch constant.WhoCanMessage(vl.Field().String()) {
	case constant.WhoCanMessageEveryone, constant.WhoCanMessageFriends:
		return true
	default:
		return false
	}
}

func isWhoCanSendFriendRequests(vl validation.FieldLevel) bool {
	switch constant.WhoCanSendFriendRequests(vl.Field().String()) {
	case constant.WhoCanSendFriendRequestsEveryone, constant.WhoCanSendFriendRequestsNobody:
		return true
	default:
		return false
	}
}

func isWhoCanAddToGroups(vl validation.FieldLevel) bool {
	switch constant.WhoCanAddToGroups(vl.Field().String()) {
	case constant.WhoCanAddToGroupsEveryone, constant.WhoCanAddToGroupsFriends, constant.WhoCanAddToGroupsNobody:
		return true
	default:
		return false
	}
}

func isEmoji(vl validation.FieldLevel) bool {
	return isemoji.IsEmoji(vl.Field().String())
}

// RegisterRules installs application-specific validation tags on v.
func RegisterRules(v *validation.Validator) error {
	messages := map[string]string{
		"username":                     "must be 3-32 letters, numbers, or underscores",
		"password":                     "must be 8-72 characters",
		"presence_mode":                "must be online, dnd, or offline",
		"visibility":                   "must be everyone, friends, or nobody",
		"who_can_message":              "must be everyone or friends",
		"who_can_send_friend_requests": "must be everyone or nobody",
		"who_can_add_to_groups":        "must be everyone, friends, or nobody",
		"emoji":                        "must be a single valid emoji",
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
