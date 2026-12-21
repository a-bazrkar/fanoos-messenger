package geoip

import (
	"fmt"
	"net"
	"strings"

	"github.com/oschwald/geoip2-golang"
)

// Locator resolves an IP to an approximate "City, Country" label.
type Locator interface {
	Locate(ip net.IP) (string, bool)
}

// Reader looks up city records in a MaxMind-format database.
type Reader struct {
	db *geoip2.Reader
}

type nopLocator struct{}

// New opens a MaxMind-format city database.
func New(path string) (*Reader, error) {
	db, err := geoip2.Open(path)
	if err != nil {
		return nil, fmt.Errorf("geoip: open: %w", err)
	}
	return &Reader{db: db}, nil
}

// Close releases the database file.
func (r *Reader) Close() error {
	return r.db.Close()
}

// Nop returns a Locator that never resolves a location.
func Nop() Locator {
	return nopLocator{}
}

func (nopLocator) Locate(net.IP) (string, bool) {
	return "", false
}

// Locate returns "City, Country" for a public IP. Unknown or local addresses return ("", false).
func (r *Reader) Locate(ip net.IP) (string, bool) {
	if skipLookup(ip) {
		return "", false
	}
	record, err := r.db.City(ip)
	if err != nil {
		return "", false
	}
	city := strings.TrimSpace(record.City.Names["en"])
	country := strings.TrimSpace(record.Country.Names["en"])
	switch {
	case city != "" && country != "":
		return city + ", " + country, true
	case city != "":
		return city, true
	case country != "":
		return country, true
	default:
		return "", false
	}
}

func skipLookup(ip net.IP) bool {
	return ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
