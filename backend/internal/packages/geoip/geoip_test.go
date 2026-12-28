package geoip

import (
	"net"
	"os"
	"testing"
)

func TestNopLookup(t *testing.T) {
	loc, ok := Nop().Lookup("8.8.8.8")
	if ok || loc != (Location{}) {
		t.Fatalf("nop = %+v, %v", loc, ok)
	}
}

func TestLookupSkipsPrivateIP(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.1.1", "::1", "not-an-ip"} {
		if !skipLookup(net.ParseIP(raw)) {
			t.Fatalf("%s should skip lookup", raw)
		}
		loc, ok := Nop().Lookup(raw)
		if ok || loc != (Location{}) {
			t.Fatalf("nop %s = %+v, %v", raw, loc, ok)
		}
	}
	if skipLookup(net.ParseIP("8.8.8.8")) {
		t.Fatal("public IP should not skip lookup")
	}

	path := geoipTestPath()
	if path == "" {
		return
	}
	reader, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })

	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.1.1", "::1", "not-an-ip"} {
		loc, ok := reader.Lookup(raw)
		if ok || loc != (Location{}) {
			t.Fatalf("%s = %+v, %v", raw, loc, ok)
		}
	}
}

func TestReaderLookupPublicIP(t *testing.T) {
	path := geoipTestPath()
	if path == "" {
		t.Skip("no geoip database file")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("no geoip database file")
	}
	reader, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	_, _ = reader.Lookup("8.8.8.8")
}

func geoipTestPath() string {
	path := os.Getenv("GEOIP_TEST_DATABASE")
	if path == "" {
		path = os.Getenv("GEOIP_DATABASE_PATH")
	}
	return path
}
