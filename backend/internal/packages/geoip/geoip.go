package geoip

import (
	"fmt"
	"net"
	"strings"

	"github.com/oschwald/geoip2-golang"
)

// Location is a resolved city and country. Country is the ISO code. Empty fields mean unknown.
type Location struct {
	Country string
	City    string
}

// Locator resolves an IP string to a country ISO code and city.
type Locator interface {
	Lookup(ip string) (Location, bool)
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

func (nopLocator) Lookup(string) (Location, bool) {
	return Location{}, false
}

// Lookup returns the country ISO code and city for a public IP.
// Private, loopback, and unparseable addresses return (Location{}, false).
// City is empty when the database is country-only.
func (r *Reader) Lookup(raw string) (Location, bool) {
	ip := net.ParseIP(raw)
	if skipLookup(ip) {
		return Location{}, false
	}
	if record, err := r.db.City(ip); err == nil {
		loc := Location{
			City:    strings.TrimSpace(record.City.Names["en"]),
			Country: strings.TrimSpace(record.Country.IsoCode),
		}
		if loc.Country != "" || loc.City != "" {
			return loc, true
		}
	}
	country, err := r.db.Country(ip)
	if err != nil {
		return Location{}, false
	}
	iso := strings.TrimSpace(country.Country.IsoCode)
	if iso == "" {
		return Location{}, false
	}
	return Location{Country: iso}, true
}

func skipLookup(ip net.IP) bool {
	return ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
