package hashid

import (
	"errors"
	"fmt"
	"math"

	"github.com/speps/go-hashids/v2"
)

// Hash encodes one positive SQLite row id.
type Hash struct {
	hash *hashids.HashID
}

func New(cfg Config) (*Hash, error) {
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
	return &Hash{hash: h}, nil
}

func (h *Hash) Encode(id int64) (string, error) {
	if h == nil || h.hash == nil {
		return "", errors.New("hashid: nil hash")
	}
	if id <= 0 || id > math.MaxInt {
		return "", errors.New("hashid: id must be a positive int")
	}
	return h.hash.Encode([]int{int(id)})
}

func (h *Hash) Decode(s string) (int64, error) {
	if h == nil || h.hash == nil {
		return 0, errors.New("hashid: nil hash")
	}
	nums, err := h.hash.DecodeWithError(s)
	if err != nil {
		return 0, fmt.Errorf("hashid: %w", err)
	}
	if len(nums) != 1 || nums[0] <= 0 {
		return 0, errors.New("hashid: invalid id")
	}
	return int64(nums[0]), nil
}
