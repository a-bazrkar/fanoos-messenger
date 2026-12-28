package geoip

import (
	"fmt"
	"net"
	"strings"

	"github.com/oschwald/geoip2-golang"
)

// Location is a resolved city and country. Empty fields mean unknown.
type Location struct {
	Country string
	City    string
}

// Locator resolves an IP to an approximate "City, Country" label.
type Locator interface {
	Locate(ip net.IP) (string, bool)
	LocateLocation(ip net.IP) Location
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

func (nopLocator) LocateLocation(net.IP) Location {
	return Location{}
}

// Locate returns "City, Country" for a public IP. Unknown or local addresses return ("", false).
func (r *Reader) Locate(ip net.IP) (string, bool) {
	loc := r.LocateLocation(ip)
	switch {
	case loc.City != "" && loc.Country != "":
		return loc.City + ", " + loc.Country, true
	case loc.City != "":
		return loc.City, true
	case loc.Country != "":
		return loc.Country, true
	default:
		return "", false
	}
}

// LocateLocation returns city and country for a public IP. Unknown or local addresses return empty fields.
func (r *Reader) LocateLocation(ip net.IP) Location {
	if skipLookup(ip) {
		return Location{}
	}
	record, err := r.db.City(ip)
	if err != nil {
		return Location{}
	}
	return Location{
		City:    strings.TrimSpace(record.City.Names["en"]),
		Country: strings.TrimSpace(record.Country.Names["en"]),
	}
}

func skipLookup(ip net.IP) bool {
	return ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
