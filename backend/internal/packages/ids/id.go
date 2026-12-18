package ids

import (
	"encoding/json"
	"errors"
)

// ErrInvalid is a public id that is empty, malformed, non-canonical, or not a positive row id.
var ErrInvalid = errors.New("ids: invalid id")

// ID is a database row id. Clients see a hashid string. Go and SQLite keep the int64.
type ID[K any] int64

type (
	userKind         struct{}
	refreshTokenKind struct{}
	friendshipKind   struct{}
	fileKind         struct{}
	conversationKind struct{}
	joinRequestKind  struct{}
	memberKind       struct{}
	messageKind      struct{}
	reactionKind     struct{}
)

type (
	User         = ID[userKind]
	RefreshToken = ID[refreshTokenKind]
	Friendship   = ID[friendshipKind]
	File         = ID[fileKind]
	Conversation = ID[conversationKind]
	JoinRequest  = ID[joinRequestKind]
	Member       = ID[memberKind]
	Message      = ID[messageKind]
	Reaction     = ID[reactionKind]
)

// Int64 returns the raw row id for logs, metrics, and SQL that cannot use the type itself.
func (id ID[K]) Int64() int64 {
	return int64(id)
}

// MarshalJSON writes null for the zero id and a JSON string otherwise.
func (id ID[K]) MarshalJSON() ([]byte, error) {
	if id == 0 {
		return []byte("null"), nil
	}
	text, err := id.MarshalText()
	if err != nil {
		return nil, err
	}
	return json.Marshal(string(text))
}

// UnmarshalJSON accepts one JSON string. Null leaves the value unchanged.
// Numbers and invalid hashids are rejected.
func (id *ID[K]) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	if len(data) < 2 || data[0] != '"' {
		return ErrInvalid
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return ErrInvalid
	}
	n, err := decode(text)
	if err != nil {
		return err
	}
	*id = ID[K](n)
	return nil
}

// MarshalText writes the hashid. The zero id writes an empty string.
func (id ID[K]) MarshalText() ([]byte, error) {
	if id == 0 {
		return nil, nil
	}
	text, err := encode(int64(id))
	if err != nil {
		return nil, err
	}
	return []byte(text), nil
}

// UnmarshalText decodes a hashid used as a map key or other text.
func (id *ID[K]) UnmarshalText(text []byte) error {
	return id.UnmarshalParam(string(text))
}

// UnmarshalParam decodes a path, query, or form value. Gin calls it through binding.BindUnmarshaler.
func (id *ID[K]) UnmarshalParam(param string) error {
	n, err := decode(param)
	if err != nil {
		return err
	}
	*id = ID[K](n)
	return nil
}
