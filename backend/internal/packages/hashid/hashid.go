package hashid

import (
	"errors"
	"fmt"
	"sync/atomic"
	"unicode"

	"github.com/speps/go-hashids/v2"
)

const defaultMinLength = 10

var hashID atomic.Pointer[hashids.HashID]

// Init installs the process-wide codec. Salt and Alphabet are required.
// A min length of 0 means 10. A second call returns an error.
// Encoding or decoding before Init panics.
func Init(cfg Config) error {
	h, err := newHashID(cfg)
	if err != nil {
		return err
	}
	if !hashID.CompareAndSwap(nil, h) {
		return errors.New("hashid: already initialized")
	}
	return nil
}

func newHashID(cfg Config) (*hashids.HashID, error) {
	if cfg.Salt == "" {
		return nil, errors.New("hashid: empty salt")
	}
	if cfg.MinLength < 0 {
		return nil, errors.New("hashid: negative min length")
	}
	if cfg.Alphabet == "" {
		return nil, errors.New("hashid: empty alphabet")
	}
	for _, r := range cfg.Alphabet {
		if !allowedHashIDAlphabetRune(r) {
			return nil, fmt.Errorf("hashid: invalid alphabet character %q", r)
		}
	}
	minLength := cfg.MinLength
	if minLength == 0 {
		minLength = defaultMinLength
	}
	data := hashids.NewData()
	data.Salt = cfg.Salt
	data.MinLength = minLength
	data.Alphabet = cfg.Alphabet
	h, err := hashids.NewWithData(data)
	if err != nil {
		return nil, fmt.Errorf("hashid: %w", err)
	}
	return h, nil
}

func allowedHashIDAlphabetRune(r rune) bool {
	if r > unicode.MaxASCII {
		return false
	}
	switch {
	case r >= 'a' && r <= 'z':
		return true
	case r >= 'A' && r <= 'Z':
		return true
	case r >= '0' && r <= '9':
		return true
	case r == '-' || r == '_':
		return true
	default:
		return false
	}
}

func hash() *hashids.HashID {
	h := hashID.Load()
	if h == nil {
		panic("hashid: Init not called")
	}
	return h
}

func encode(n int64) (string, error) {
	if n <= 0 {
		return "", ErrInvalid
	}
	text, err := hash().EncodeInt64([]int64{n})
	if err != nil {
		return "", ErrInvalid
	}
	return text, nil
}

func decode(text string) (int64, error) {
	nums, err := hash().DecodeInt64WithError(text)
	if err != nil || len(nums) != 1 || nums[0] <= 0 {
		return 0, ErrInvalid
	}
	return nums[0], nil
}
