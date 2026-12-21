package geoip

import (
	"net"
	"os"
	"testing"
)

func TestLocateSkipsPrivateIP(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.1.1", "::1"} {
		if !skipLookup(net.ParseIP(raw)) {
			t.Fatalf("%s should skip lookup", raw)
		}
		loc, ok := Nop().Locate(net.ParseIP(raw))
		if ok || loc != "" {
			t.Fatalf("nop %s = %q, %v", raw, loc, ok)
		}
	}

	path := os.Getenv("GEOIP_TEST_DATABASE")
	if path == "" {
		path = os.Getenv("GEOIP_DATABASE_PATH")
	}
	if path == "" {
		return
	}
	reader, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })

	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.1.1", "::1"} {
		loc, ok := reader.Locate(net.ParseIP(raw))
		if ok || loc != "" {
			t.Fatalf("%s = %q, %v", raw, loc, ok)
		}
	}
}

func TestReaderLocatePublicIP(t *testing.T) {
	path := os.Getenv("GEOIP_TEST_DATABASE")
	if path == "" {
		path = os.Getenv("GEOIP_DATABASE_PATH")
	}
	if path == "" {
		t.Skip("no geoip database file")
	}
	reader, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })

	if _, err := os.Stat(path); err != nil {
		t.Skip("no geoip database file")
	}
	_, _ = reader.Locate(net.ParseIP("8.8.8.8"))
}
