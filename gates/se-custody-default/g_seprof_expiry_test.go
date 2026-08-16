//go:build gate && darwin

// G-SEPROF (SE-custody silent-brick observability). An expired provisioning profile is the silent-brick
// risk: a signed bundle whose SE-custody request will fail catastrophically. scd cannot prevent every
// failure, but it MUST turn it from silent into diagnosed — read the profile expiry and warn. This gate
// certifies the two load-bearing reads: the ExpirationDate parse, and the classification that an expired
// profile is seen as EXPIRED (not valid) and an imminent one as NEAR-EXPIRY (the advance warning).
package se_custody_default

import (
	"testing"
	"time"

	"superconductor/services/seal"
)

func TestGSEPROF_ExpiryParseAndClassify(t *testing.T) {
	fixture := []byte("<plist><dict><key>ExpirationDate</key>\n\t<date>2027-01-15T12:00:00Z</date></dict></plist>")
	exp, err := seal.ParseProfileExpiry(fixture)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if exp.Year() != 2027 || exp.Month() != time.January || exp.Day() != 15 {
		t.Fatalf("parse: wrong date %v", exp)
	}
	if _, err := seal.ParseProfileExpiry([]byte("<plist><dict></dict></plist>")); err == nil {
		t.Fatal("parse: a profile with no ExpirationDate must error, not silently pass")
	}

	now := time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC)
	win := 30 * 24 * time.Hour
	if s := seal.ClassifyProfileExpiry(now.Add(-time.Hour), now, win); s != seal.ProfileExpired {
		t.Fatalf("an expired profile must classify EXPIRED, got %v", s)
	}
	if s := seal.ClassifyProfileExpiry(now.Add(10*24*time.Hour), now, win); s != seal.ProfileNearExpiry {
		t.Fatalf("a profile expiring within the window must classify NEAR-EXPIRY, got %v", s)
	}
	if s := seal.ClassifyProfileExpiry(now.Add(365*24*time.Hour), now, win); s != seal.ProfileValid {
		t.Fatalf("a profile far from expiry must classify VALID, got %v", s)
	}
}
