//go:build gate

package l23gate

import (
	"crypto/pbkdf2"
	"crypto/sha256"
)

// pbkdf2Local mirrors cmd/scd/provision.go's primitive + constants (210k rounds, SHA-256, 32 bytes). If
// provision.go changes these, G-L23h (live seal) still passes but a mission would not reopen — this pins
// the derivation shape so that drift is visible in the deterministic lane too.
func pbkdf2Local(material []byte, salt string) []byte {
	k, err := pbkdf2.Key(sha256.New, string(material), []byte(salt), 210_000, 32)
	if err != nil {
		panic(err)
	}
	return k
}
