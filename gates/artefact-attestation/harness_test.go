//go:build gate

// Shared harness for gates/artefact-attestation. NOT a gate file — the name does not match `g*_test.go`,
// so the mutant runner's enumeration does not read the `TestMain` below as a gate owing a mutant.
//
// The precedent is `gates/record-wiring`'s and `gates/artefact-binding`'s, for the reason b59 recorded when
// the census caught it there: a `TestMain` living in the gate file becomes a permanent `MISSING mutants
// for: TestMain …` entry in the exam's own coverage ledger, for something that is not a gate and can never
// have a mutant.
package artefactattestation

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
// gate` fixture provider is compiled OUT (docs/08 §3). A gate that drove the fixture-tagged daemon would be
// asking a different binary this question.
//
// Built ONCE, here, rather than in a `sync.Once` behind a `t.TempDir()`: that directory is removed when the
// FIRST test that touched it finishes, and the next test would then boot a path that no longer exists — a
// harness failure that looks like a daemon which would not start.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gates-artefact-attestation-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "gates/artefact-attestation: %v\n", err)
		os.Exit(1)
	}
	bin := filepath.Join(dir, "scd-production")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	if wd, werr := os.Getwd(); werr == nil {
		cmd.Dir = filepath.Dir(filepath.Dir(wd)) // <repo>/gates/artefact-attestation -> <repo>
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
