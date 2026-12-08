package storage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"

	"github.com/gabriel-vasile/mimetype"
	"github.com/spf13/afero"
	"golang.org/x/image/webp"
)

var (
	ErrEmpty    = errors.New("storage: file is empty")
	ErrTooLarge = errors.New("storage: file is too large")
	ErrNotFound = errors.New("storage: file not found")
	ErrKey      = errors.New("storage: invalid key")
)

// Object is a stored file. Width and Height are 0 unless the file is a jpeg, png, gif, or webp.
type Object struct {
	Key    string
	Size   int64
	SHA256 [32]byte
	MIME   string
	Width  int
	Height int
}

type Store struct {
	fs       afero.Fs
	maxBytes int64
}

// New stores files under cfg.Root. The key is the hex SHA-256, so the same bytes land on one path.
func New(cfg Config) (*Store, error) {
	if cfg.Root == "" {
		return nil, fmt.Errorf("storage: root is required")
	}
	if cfg.MaxBytes <= 0 {
		return nil, fmt.Errorf("storage: max bytes must be positive")
	}
	if err := os.MkdirAll(cfg.Root, DirMode); err != nil {
		return nil, fmt.Errorf("storage: root: %w", err)
	}
	return newStore(afero.NewBasePathFs(afero.NewOsFs(), cfg.Root), cfg.MaxBytes), nil
}

func newStore(fs afero.Fs, maxBytes int64) *Store {
	return &Store{fs: fs, maxBytes: maxBytes}
}

// Put hashes the body, sniffs its type, and writes it.
// Any file under the size limit is stored. A second put of the same bytes returns the
// existing key without rewriting (content-addressed; the Stat-then-Rename race is fine).
func (s *Store) Put(ctx context.Context, r io.Reader) (Object, error) {
	if err := ctx.Err(); err != nil {
		return Object{}, err
	}

	// Stage bytes into a temp file while hashing.
	tmpName, tmpFile, err := s.temp()
	if err != nil {
		return Object{}, err
	}
	retainTemp := false
	defer func() {
		_ = tmpFile.Close()
		if !retainTemp {
			_ = s.fs.Remove(tmpName)
		}
	}()

	hash := sha256.New()
	byteCount, err := io.Copy(io.MultiWriter(tmpFile, hash), ctxReader{ctx: ctx, r: io.LimitReader(r, s.maxBytes+1)})
	if err != nil {
		return Object{}, fmt.Errorf("storage: write: %w", err)
	}
	if byteCount == 0 {
		return Object{}, ErrEmpty
	}
	if byteCount > s.maxBytes {
		return Object{}, ErrTooLarge
	}

	var digest [32]byte
	copy(digest[:], hash.Sum(nil))

	// Detect MIME from the staged bytes.
	if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
		return Object{}, fmt.Errorf("storage: rewind: %w", err)
	}
	detectedMIME, err := mimetype.DetectReader(tmpFile)
	if err != nil {
		return Object{}, fmt.Errorf("storage: mime: %w", err)
	}
	mimeType := detectedMIME.String()
	width, height := imageSize(tmpFile, mimeType)

	hexSum := hex.EncodeToString(digest[:])
	key := hexSum[:ShardPrefixLen] + "/" + hexSum
	if err := s.fs.MkdirAll(hexSum[:ShardPrefixLen], DirMode); err != nil {
		return Object{}, fmt.Errorf("storage: mkdir: %w", err)
	}
	object := Object{Key: key, Size: byteCount, SHA256: digest, MIME: mimeType, Width: width, Height: height}

	// Content-addressed: identical bytes already stored reuse the key.
	if _, err := s.fs.Stat(key); err == nil {
		return object, nil
	}

	_ = tmpFile.Close()
	if err := s.fs.Rename(tmpName, key); err != nil {
		return Object{}, fmt.Errorf("storage: rename: %w", err)
	}
	retainTemp = true
	return object, nil
}

// Open returns the stored body. The caller closes it.
func (s *Store) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validKey(key) {
		return nil, ErrKey
	}
	file, err := s.fs.Open(key)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("storage: open: %w", err)
	}
	return file, nil
}

// Remove deletes the stored body. A missing file is not an error.
func (s *Store) Remove(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validKey(key) {
		return ErrKey
	}
	if err := s.fs.Remove(key); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("storage: remove: %w", err)
	}
	return nil
}

// Verify re-reads the file and checks that its SHA-256 matches.
func (s *Store) Verify(ctx context.Context, key string, sum [32]byte) error {
	file, err := s.Open(ctx, key)
	if err != nil {
		return err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, ctxReader{ctx: ctx, r: file}); err != nil {
		return fmt.Errorf("storage: verify: %w", err)
	}
	var actualSum [32]byte
	copy(actualSum[:], hash.Sum(nil))
	if actualSum != sum {
		return fmt.Errorf("storage: sha256 mismatch")
	}
	return nil
}

func imageSize(f afero.File, mime string) (int, int) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0
	}
	var (
		imgCfg image.Config
		err    error
	)
	switch mime {
	case "image/jpeg", "image/png", "image/gif":
		imgCfg, _, err = image.DecodeConfig(f)
	case "image/webp":
		imgCfg, err = webp.DecodeConfig(f)
	default:
		return 0, 0
	}
	if err != nil {
		return 0, 0
	}
	return imgCfg.Width, imgCfg.Height
}

func (s *Store) temp() (string, afero.File, error) {
	var randBytes [8]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		return "", nil, fmt.Errorf("storage: temp: %w", err)
	}
	name := TempDir + "/" + hex.EncodeToString(randBytes[:])
	if err := s.fs.MkdirAll(TempDir, DirMode); err != nil {
		return "", nil, fmt.Errorf("storage: temp: %w", err)
	}
	tmpFile, err := s.fs.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, FileMode)
	if err != nil {
		return "", nil, fmt.Errorf("storage: temp: %w", err)
	}
	return name, tmpFile, nil
}

func validKey(key string) bool {
	if len(key) != KeyLen || key[ShardPrefixLen] != '/' {
		return false
	}
	for i := 0; i < len(key); i++ {
		if i == ShardPrefixLen {
			continue
		}
		c := key[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return key[:ShardPrefixLen] == key[ShardPrefixLen+1:ShardPrefixLen+1+ShardPrefixLen]
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}
