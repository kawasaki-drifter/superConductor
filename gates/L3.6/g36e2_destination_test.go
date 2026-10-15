//go:build gate

// Gate G-L36-e2 — E2: "local media only" (docs/design/L2.7-L3.6-classification-export.md; CONTRACT.md §2/§4).
//
// NewLocalDestination refuses anything shaped like a network resource (a URL, a UNC path, a relative
// path, or a conventional network-automount prefix) and accepts a plain absolute local path — exactly the
// string-shape contract CONTRACT.md §2 freezes for `Destination`. The live statfs/mount-table check that a
// path CLAIMING to be local truly is not a disguised, already-mounted network share is explicitly NOT
// covered here (H-L36-live-mount, CONTRACT.md §2/§6) — this gate is the shape refusal only.
//
// Imports `superconductor/services/export`, which does not exist yet — this file does not compile, which
// is RED, which is correct (gates/README.md; same starting state as gates/L2.7 and gates/operator).
package l36

import (
	"path/filepath"
	"testing"

	"superconductor/services/export"
)

// TestG36E2_RefusesNetworkShapedDestinations — every one of these strings resolves to a network
// resource or something that is not a plain absolute local path, and NewLocalDestination must refuse
// every one of them (CONTRACT.md §2: "refuses any path shaped like a network resource").
func TestG36E2_RefusesNetworkShapedDestinations(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"http URL", "http://fileserver.local/exports"},
		{"https URL", "https://fileserver.local/exports"},
		{"smb URL", "smb://fileserver.local/exports"},
		{"file URL", "file://fileserver.local/exports"}, // has a scheme — refused on the same ground as http
		{"windows UNC backslash", `\\fileserver\exports`},
		{"windows UNC backslash with drive-ish tail", `\\fileserver\exports\report.pdf`},
		{"posix-style UNC double-slash", "//fileserver/exports"},
		{"macOS NFS automount prefix", "/net/fileserver/exports"},
		{"relative path", "exports/report"},
		{"relative path with dot", "./exports/report"},
		{"empty path", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := export.NewLocalDestination(c.path); err == nil {
				t.Fatalf("G-L36-e2 FAILED: NewLocalDestination(%q) succeeded — %s must be refused as a "+
					"non-local destination (docs/design: \"local media only\").", c.path, c.name)
			}
		})
	}
}

// TestG36E2_AcceptsPlainAbsoluteLocalPaths — a plain absolute local directory, and a path nested under
// one (standing in for a mounted removable volume: CONTRACT.md §2 "a directory or a mounted removable
// volume alike... the appliance does not distinguish them by anything other than 'resolves to a local
// mount'"), must succeed.
func TestG36E2_AcceptsPlainAbsoluteLocalPaths(t *testing.T) {
	base := t.TempDir()
	cases := []string{
		base,
		filepath.Join(base, "exports"),
		filepath.Join(base, "removable-volume-standin", "report.pdf"),
	}
	for _, p := range cases {
		if _, err := export.NewLocalDestination(p); err != nil {
			t.Fatalf("G-L36-e2 FAILED: NewLocalDestination(%q) was refused: %v — a plain absolute local "+
				"path must be accepted.", p, err)
		}
	}
}

// TestG36E2_ErrIsTheNamedSentinel — CONTRACT.md §2 names ErrNetworkDestination specifically so a caller
// (the export verb handler) can distinguish "not local media" from any other construction failure.
func TestG36E2_ErrIsTheNamedSentinel(t *testing.T) {
	if _, err := export.NewLocalDestination("https://fileserver.local/exports"); err != export.ErrNetworkDestination {
		t.Fatalf("G-L36-e2 FAILED: refusing a network-shaped path returned %v, not the frozen "+
			"export.ErrNetworkDestination sentinel — a caller cannot tell this refusal apart from any other.", err)
	}
}
