package hashid

import (
	"errors"
	"fmt"

	"github.com/speps/go-hashids/v2"
)

// HashID encodes one positive SQLite row id.
type HashID struct {
	hash *hashids.HashID
}

// New creates a new HashID encoder.
func New(cfg Config) (*HashID, error) {
	if cfg.Salt == "" {
		return nil, errors.New("hashid: empty salt")
	}
	if cfg.MinLength < 0 {
		return nil, errors.New("hashid: negative min length")
	}
	data := hashids.NewData()
	data.Salt = cfg.Salt
	data.MinLength = cfg.MinLength
	h, err := hashids.NewWithData(data)
	if err != nil {
		return nil, fmt.Errorf("hashid: %w", err)
	}
	return &HashID{hash: h}, nil
}

// Encode encodes a positive SQLite row id into a hashid.
func (h *HashID) Encode(id int64) (string, error) {
	if id <= 0 {
		return "", errors.New("hashid: id must be positive")
	}
	return h.hash.EncodeInt64([]int64{id})
}

// Decode decodes a hashid into a positive SQLite row id.
func (h *HashID) Decode(s string) (int64, error) {
	nums, err := h.hash.DecodeInt64WithError(s)
	if err != nil {
		return 0, fmt.Errorf("hashid: %w", err)
	}
	if len(nums) != 1 || nums[0] <= 0 {
		return 0, errors.New("hashid: invalid id")
	}
	return nums[0], nil
}
