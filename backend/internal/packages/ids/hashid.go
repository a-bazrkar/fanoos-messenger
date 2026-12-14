package ids

import (
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/speps/go-hashids/v2"
)

const defaultMinLength = 10

var hashID atomic.Pointer[hashids.HashID]

// Init installs the process-wide codec. Salt is required. A min length of 0 means 10.
// A second call returns an error. Encoding or decoding before Init panics.
func Init(salt string, minLength int) error {
	if salt == "" {
		return errors.New("ids: empty salt")
	}
	if minLength < 0 {
		return errors.New("ids: negative min length")
	}
	if minLength == 0 {
		minLength = defaultMinLength
	}
	data := hashids.NewData()
	data.Salt = salt
	data.MinLength = minLength
	h, err := hashids.NewWithData(data)
	if err != nil {
		return fmt.Errorf("ids: %w", err)
	}
	if !hashID.CompareAndSwap(nil, h) {
		return errors.New("ids: already initialized")
	}
	return nil
}

func hash() *hashids.HashID {
	h := hashID.Load()
	if h == nil {
		panic("ids: Init not called")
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
