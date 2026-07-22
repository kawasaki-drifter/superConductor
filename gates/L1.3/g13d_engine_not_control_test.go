//go:build gate

// Gate G1.3d — engine is DESCRIPTIVE, not a control.  docs/01 §3 · gates/L1.3/CONTRACT.md
//
// This one is NOT live: it is a static scan, so it runs in `just gates` on every commit, no
// hardware. The engine (gguf | mlx) records which runtime Ollama uses, chosen by measurement.
// It must NEVER decide whether to verify a digest, screen output, or which tier something is —
// a security branch keyed on engine would let "it's the gguf one" quietly skip §2.3.
//
// Written at acceptance, after services/inference existed; frozen. Reviewer-authored.
package l13

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// G1.3d — no security path in the model layer branches on the engine.
//
// The concern is concrete: `if engine == "gguf" { /* skip the hash check */ }` would make §2.3
// cosmetic for whichever engine the operator trusts. Engine chooses a runtime; it decides
// nothing about trust. This asserts the whole model layer (router + inference) contains no
// `engine ==` / `Engine ==` comparison at all — the cleanest form of "it is not a control."
func TestG13d_EngineIsNotAControl(t *testing.T) {
	root := repoRootG13d(t)
	// Any equality/inequality comparison against an engine identifier in the security-bearing
	// packages. Comments stripped (docs/04 #5: a comment naming it must not trip, nor be trusted).
	pat := regexp.MustCompile(`(?i)\bengine\b\s*(==|!=)`)

	var hits []string
	for _, pkg := range []string{"services/router", "services/inference"} {
		_ = filepath.WalkDir(filepath.Join(root, pkg), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			for i, line := range strings.Split(string(stripCommentsG13d(b)), "\n") {
				if pat.MatchString(line) {
					hits = append(hits, rel+":"+itoaG13d(i+1)+"  "+strings.TrimSpace(line))
				}
			}
			return nil
		})
	}
	if len(hits) > 0 {
		t.Fatalf("G1.3d FAILED — the model layer branches on the engine:\n  %s\n"+
			"Engine (gguf|mlx) is descriptive — it records the runtime Ollama uses, chosen by measurement. "+
			"A security path keyed on it (skip-verify-for-gguf, screen-less-for-mlx) makes §2.3 cosmetic for "+
			"the trusted engine. Engine decides a runtime; it never decides trust.", strings.Join(hits, "\n  "))
	}
}

func repoRootG13d(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

var lineCommentG13d = regexp.MustCompile(`(?m)//.*$`)
var blockCommentG13d = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripCommentsG13d(b []byte) []byte {
	return lineCommentG13d.ReplaceAll(blockCommentG13d.ReplaceAll(b, nil), nil)
}

func itoaG13d(i int) string {
	if i == 0 {
		return "0"
	}
	var out []byte
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}
