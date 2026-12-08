//nolint:all // test file
package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/spf13/afero"
)

// 1x1 PNG.
var png1x1 = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
	0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
	0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
	0x00, 0x00, 0x03, 0x00, 0x01, 0x00, 0x05, 0xfe,
	0xd4, 0xef, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45,
	0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

func TestPutStoresAnyFile(t *testing.T) {
	store := newStore(afero.NewMemMapFs(), 1024)
	ctx := context.Background()

	text, err := store.Put(ctx, bytes.NewReader([]byte("hello this is plain text")))
	if err != nil {
		t.Fatal(err)
	}
	if text.MIME != "text/plain; charset=utf-8" || text.Width != 0 || text.Height != 0 {
		t.Fatalf("text = %+v", text)
	}

	raw, err := store.Put(ctx, bytes.NewReader([]byte{0x00, 0x01, 0x02, 0x03, 0xff, 0xfe}))
	if err != nil {
		t.Fatal(err)
	}
	if raw.MIME != "application/octet-stream" {
		t.Fatalf("raw mime = %s", raw.MIME)
	}
}

func TestPutPNGDimensions(t *testing.T) {
	store := newStore(afero.NewMemMapFs(), 1024)
	obj, err := store.Put(context.Background(), bytes.NewReader(png1x1))
	if err != nil {
		t.Fatal(err)
	}
	if obj.MIME != "image/png" || obj.Width != 1 || obj.Height != 1 {
		t.Fatalf("object = %+v", obj)
	}
}

func TestPutRejectsEmptyAndTooLarge(t *testing.T) {
	ctx := context.Background()
	store := newStore(afero.NewMemMapFs(), 8)

	if _, err := store.Put(ctx, bytes.NewReader(nil)); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty: %v", err)
	}
	if _, err := store.Put(ctx, bytes.NewReader(bytes.Repeat([]byte{0xab}, 9))); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("too large: %v", err)
	}
}

func TestPutOpenVerifyRemove(t *testing.T) {
	store := newStore(afero.NewMemMapFs(), 1024)
	ctx := context.Background()
	body := []byte("content-addressed body")

	first, err := store.Put(ctx, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Put(ctx, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if first.Key != second.Key {
		t.Fatalf("duplicate put keys %q vs %q", first.Key, second.Key)
	}

	rc, err := store.Open(ctx, first.Key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("open body = %q", got)
	}

	if err := store.Verify(ctx, first.Key, first.SHA256); err != nil {
		t.Fatal(err)
	}
	var wrong [32]byte
	wrong[0] = 1
	if err := store.Verify(ctx, first.Key, wrong); err == nil {
		t.Fatal("verify accepted wrong hash")
	}

	if err := store.Remove(ctx, first.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(ctx, first.Key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("open after remove: %v", err)
	}
	if err := store.Remove(ctx, first.Key); err != nil {
		t.Fatalf("idempotent remove: %v", err)
	}
}

func TestValidKeyAndOpenRejects(t *testing.T) {
	store := newStore(afero.NewMemMapFs(), 1024)
	ctx := context.Background()

	obj, err := store.Put(ctx, bytes.NewReader([]byte("x")))
	if err != nil {
		t.Fatal(err)
	}
	if !validKey(obj.Key) {
		t.Fatalf("produced invalid key %q", obj.Key)
	}
	if validKey("zz/" + obj.Key[3:]) {
		t.Fatal("prefix mismatch accepted")
	}
	if validKey("ab/short") {
		t.Fatal("short key accepted")
	}
	if _, err := store.Open(ctx, "../etc/passwd"); !errors.Is(err, ErrKey) {
		t.Fatalf("path traversal: %v", err)
	}
	missing := "00/" + string(bytes.Repeat([]byte("0"), 64))
	if !validKey(missing) {
		t.Fatalf("fixture key invalid: %q", missing)
	}
	if _, err := store.Open(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing object: %v", err)
	}
}

func TestPutCancelledContext(t *testing.T) {
	store := newStore(afero.NewMemMapFs(), 1024)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Put(ctx, bytes.NewReader([]byte("nope"))); err == nil {
		t.Fatal("cancelled put succeeded")
	}
	if _, err := store.Open(ctx, "aa/"+string(bytes.Repeat([]byte("a"), 64))); err == nil {
		t.Fatal("cancelled open succeeded")
	}
}
