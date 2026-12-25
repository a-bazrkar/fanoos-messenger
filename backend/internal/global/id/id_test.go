package id

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
)

func TestMain(m *testing.M) {
	if err := hashid.Init(hashid.Config{
		Salt:      "id-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestUserAndMessageMarshalHashids(t *testing.T) {
	userText, err := User(7).MarshalText()
	if err != nil || len(userText) < 10 {
		t.Fatalf("user hashid = %q, %v", userText, err)
	}
	messageText, err := Message(7).MarshalText()
	if err != nil || len(messageText) < 10 {
		t.Fatalf("message hashid = %q, %v", messageText, err)
	}
	if string(userText) != string(messageText) {
		t.Fatalf("user %q message %q", userText, messageText)
	}

	raw, err := json.Marshal(User(7))
	if err != nil {
		t.Fatal(err)
	}
	var user User
	if err := json.Unmarshal(raw, &user); err != nil {
		t.Fatal(err)
	}
	if user != 7 {
		t.Fatalf("user = %d", user)
	}

	var message Message
	if err := json.Unmarshal(raw, &message); err != nil {
		t.Fatal(err)
	}
	if message != 7 {
		t.Fatalf("message = %d", message)
	}

	sessionText, err := Session(7).MarshalText()
	if err != nil || len(sessionText) < 10 {
		t.Fatalf("session hashid = %q, %v", sessionText, err)
	}
	if string(sessionText) != string(userText) {
		t.Fatalf("session %q user %q", sessionText, userText)
	}
	var session Session
	if err := json.Unmarshal(raw, &session); err != nil {
		t.Fatal(err)
	}
	if session != 7 {
		t.Fatalf("session = %d", session)
	}
}
