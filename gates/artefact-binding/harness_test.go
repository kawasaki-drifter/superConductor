//go:build gate

// Shared harness for gates/artefact-binding. NOT a gate file — the name does not match `g*_test.go`, so
// the mutant runner's enumeration does not read the `TestMain` below as a gate owing a mutant.
//
// THIS FILE EXISTS BECAUSE THE CENSUS CAUGHT ME. `TestMain` started life in the gate file, and
// `just mutants` duly reported `MISSING mutants for: TestMain …` — a permanent entry in the exam's own
// coverage ledger for something that is not a gate and can never have a mutant. `gates/record-wiring`
// set the precedent for exactly this (`harness_test.go`, "no g*_*.go name, so the runner does not read
// it as one"); this is that precedent applied.
package artefactbinding

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var (
	builtBin string
	buildErr string
)

// TestMain builds `./cmd/scd` with NO build tags — the shippable composition, in which the `//go:build
// gate` fixture provider is compiled OUT (docs/08 §3). A gate that drove the fixture-tagged daemon would
// be asking a different binary this question.
//
// It is built ONCE, here, rather than in a `sync.Once` behind a `t.TempDir()`: that directory is removed
// when the FIRST test that touched it finishes, and the second test would then boot a path that no longer
// exists — a harness failure that looks like a daemon which would not start.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gates-artefact-binding-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "gates/artefact-binding: %v\n", err)
		os.Exit(1)
	}
	bin := filepath.Join(dir, "scd-production")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	if wd, werr := os.Getwd(); werr == nil {
		cmd.Dir = filepath.Dir(filepath.Dir(wd)) // <repo>/gates/artefact-binding -> <repo>
	}
	if out, berr := cmd.CombinedOutput(); berr != nil {
		buildErr = fmt.Sprintf("%v\n%s", berr, out)
	} else {
		builtBin = bin
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
