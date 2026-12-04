package errcore

import (
	stderrors "errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
)

const (
	codeUserNotFound         Key = "user.not_found"
	codeDatabaseQueryFailed  Key = "database.query_failed"
	codeConversationNotFound Key = "conversation.not_found"
	codeMessageNotFound      Key = "message.not_found"
	codeAuthInvalidToken     Key = "auth.invalid_token"
)

var (
	catNotFound = NewCategory("NOT_FOUND", 404, LogInfo)
	catDatabase = NewCategory("DATABASE", 500, LogError)
	catAuth     = NewCategory("AUTHENTICATION", 401, LogWarn)
	catInternal = NewCategory("INTERNAL", 500, LogError)
)

func TestMain(m *testing.M) {
	reg, err := NewRegistry([]Definition{
		Def(19001, codeUserNotFound, catNotFound, "User not found"),
		Def(19002, codeDatabaseQueryFailed, catDatabase, "A database operation failed"),
		Def(19003, codeConversationNotFound, catNotFound, "Conversation not found"),
		Def(19004, codeMessageNotFound, catNotFound, "Message not found"),
		Def(19005, codeAuthInvalidToken, catAuth, "Invalid token").CloseSocket(SocketClose),
	})
	if err != nil {
		panic(err)
	}
	SetDefault(reg)
	os.Exit(m.Run())
}

func TestNewUsesRegistry(t *testing.T) {
	err := New(nil, codeUserNotFound)
	if err.Key != codeUserNotFound || err.Category != catNotFound || err.Message != "User not found" {
		t.Fatalf("error = %+v", err)
	}
	if err.Cause != nil || err.detail != "" {
		t.Fatalf("new error carries cause or detail: %+v", err)
	}
}

func TestWrapUnwrapAndIs(t *testing.T) {
	cause := stderrors.New("sql connection")
	err := Wrap(nil, codeDatabaseQueryFailed, cause)
	if !stderrors.Is(err, cause) {
		t.Fatal("cause was dropped")
	}
	if stderrors.Unwrap(err) != cause {
		t.Fatal("unwrap mismatch")
	}
	if !stderrors.Is(err, New(nil, codeDatabaseQueryFailed)) {
		t.Fatal("same code did not match")
	}
	if stderrors.Is(err, New(nil, codeUserNotFound)) {
		t.Fatal("different code matched")
	}

	wrapped := fmt.Errorf("load user: %w", New(nil, codeConversationNotFound))
	if !stderrors.Is(wrapped, New(nil, codeConversationNotFound)) {
		t.Fatal("wrapped application error was not found")
	}
	var target *Error
	if !stderrors.As(wrapped, &target) {
		t.Fatal("errors.As failed")
	}
	if target.Key != codeConversationNotFound || target.Message != "Conversation not found" {
		t.Fatalf("as = %+v", target)
	}
}

func TestWrapWithMessageKeepsPublicMessage(t *testing.T) {
	cause := io.EOF
	err := WrapWithMessage(nil, codeUserNotFound, cause, "SELECT secret FROM users")
	if err.Message != "User not found" {
		t.Fatalf("public message = %q", err.Message)
	}
	if err.detail != "SELECT secret FROM users" {
		t.Fatalf("detail = %q", err.detail)
	}
	text := err.Error()
	for _, part := range []string{"user.not_found", "User not found", "SELECT secret FROM users", "EOF"} {
		if !strings.Contains(text, part) {
			t.Fatalf("Error() = %q, missing %q", text, part)
		}
	}
}

func TestWithMetadataCopies(t *testing.T) {
	base := New(nil, codeMessageNotFound)
	first := base.WithMetadata(map[string]any{"id": 1, "": "skip"})
	second := first.WithMetadata(map[string]any{"id": 2, "room": "a"})
	if base.Metadata != nil {
		t.Fatalf("base metadata = %#v", base.Metadata)
	}
	if first.Metadata["id"] != 1 || len(first.Metadata) != 1 {
		t.Fatalf("first metadata = %#v", first.Metadata)
	}
	if _, ok := first.Metadata[""]; ok {
		t.Fatal("empty key was stored")
	}
	if second.Metadata["id"] != 2 || second.Metadata["room"] != "a" {
		t.Fatalf("second metadata = %#v", second.Metadata)
	}
}

func TestLookupAndFallback(t *testing.T) {
	def, ok := Lookup(codeAuthInvalidToken)
	if !ok || def.Message != "Invalid token" || def.HTTPStatus != 401 || def.Category != catAuth || def.CloseCode != WSCloseCode(401) {
		t.Fatalf("lookup = %+v ok=%v", def, ok)
	}
	if _, ok := Lookup(Key("missing.code")); ok {
		t.Fatal("unknown code was registered")
	}
	fb := Fallback()
	if fb.Key != InternalUnexpectedErrorKey || fb.Code != InternalUnexpectedErrorCode || fb.Message != "An unexpected error occurred" || fb.HTTPStatus != 500 || !fb.ShouldAlert {
		t.Fatalf("fallback = %+v", fb)
	}
}

func TestUnknownCodeStillBuilds(t *testing.T) {
	err := New(nil, Key("no.such_code"))
	if err.Key != "no.such_code" || err.Message != "" || err.Category != catInternal {
		t.Fatalf("error = %+v", err)
	}
}

func TestNewRegistryRejectsDuplicate(t *testing.T) {
	def := Def(19010, "test.duplicate", catNotFound, "Duplicate")
	if _, err := NewRegistry([]Definition{def, def}); err == nil {
		t.Fatal("duplicate code was accepted")
	}
}

func TestNewRegistryRejectsInvalidSocketPolicy(t *testing.T) {
	base := Def(19011, "test.socket", catNotFound, "Missing")
	withCode := base
	withCode.CloseCode = WSCloseCode(404)
	if _, err := NewRegistry([]Definition{withCode}); err == nil {
		t.Fatal("close code without a close policy was accepted")
	}
	closing := base
	closing.Socket = SocketClose
	if _, err := NewRegistry([]Definition{closing}); err == nil {
		t.Fatal("close policy without a private close code was accepted")
	}
	closing.CloseCode = 1000
	if _, err := NewRegistry([]Definition{closing}); err == nil {
		t.Fatal("protocol close code was accepted")
	}
}

func TestLookupIsConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 100; n++ {
				if _, ok := Lookup(codeUserNotFound); !ok {
					t.Error("missing user.not_found")
					return
				}
				if len(Codes()) == 0 {
					t.Error("empty code list")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestValidateRejectsDuplicatesAndInvalidDefinitions(t *testing.T) {
	valid := Def(19001, codeUserNotFound, catNotFound, "User not found")
	if err := Validate([]Definition{valid, valid}); err == nil {
		t.Fatal("duplicate code was accepted")
	}
	mismatch := valid
	mismatch.HTTPStatus = 200
	badLevel := valid
	badLevel.Key = "user.bad_level"
	badLevel.Code = 19020
	badLevel.LogLevel = "fatal"
	cases := []Definition{
		Def(19021, "Bad.Code", catNotFound, "User not found"),
		Def(19022, "single", catNotFound, "User not found"),
		Def(19023, codeUserNotFound, NewCategory("nope", 404, LogInfo), "User not found"),
		Def(19024, codeUserNotFound, catNotFound, ""),
		mismatch,
		badLevel,
	}
	for _, def := range cases {
		if err := Validate([]Definition{def}); err == nil {
			t.Fatalf("accepted invalid definition %+v", def)
		}
	}
}
