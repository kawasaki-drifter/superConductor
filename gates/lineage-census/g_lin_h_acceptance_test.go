//go:build gate

// G-LIN-h (CONTRACT.md §8) — two properties the acceptance mutant pass found the exam could not see. Added at
// acceptance, with the reason recorded in CONTRACT.md's change log and REVIEW-r156: a mutant that restored the
// name-keyed self-skip stayed GREEN under every gate (the builder's own HOLE 1 predicted it), and a mutant that
// masked `ollama list`'s exit status stayed GREEN because the empty-listing check happened to back it up.
package lineagecensus

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// censusAt runs a SPECIFIC copy of the script (`sh <script> --check --root <root>`), not the repo's. The
// script's self-skip is by its own path, so the property is only observable from a copy that lives inside the
// fixture root.
func censusAt(t *testing.T, script, root string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sh", script, "--check", "--root", root).CombinedOutput()
	r := result{out: string(out)}
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("could not run the census copy %s: %v", script, err)
		}
		r.code = ee.ExitCode()
	}
	return r
}

// G-LIN-h.1 — the census carries the family list, so it must not judge ITSELF; and it must not exempt any
// OTHER file that happens to be called lineage.sh. Both halves in one fixture: the copy we run sits at
// <root>/scripts/lineage.sh (a census that does not skip its own exact path reds itself), and a second copy at
// <root>/svc/lineage.sh must be judged (a skip keyed on the file NAME lets any lineage.sh hide a binding —
// the `gate/`-for-`gates/` shape, CONTRACT §3, one file down).
func TestGLin_h_TheScriptSkipsItselfByExactPathOnly(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "lineage.sh"))
	if err != nil {
		t.Fatal(err)
	}
	root := newBase(t)
	self := filepath.Join(root, "scripts", "lineage.sh")
	write(t, root, "scripts/lineage.sh", string(src))

	wantClean(t, censusAt(t, self, root),
		"the census run from <root>/scripts/lineage.sh — it carries the family list and must skip its own exact path")

	write(t, root, "svc/lineage.sh", string(src))
	r := censusAt(t, self, root)
	wantCaught(t, r, "svc/lineage.sh")
	if hasBound(r.out, "scripts/lineage.sh") {
		t.Errorf("the census judged ITSELF (scripts/lineage.sh) while judging the copy at svc/lineage.sh:\n%s", r.out)
	}
}

// fakeOllamaPartial answers `ollama list` with a header and one benign tag and THEN fails (exit 1, an error on
// stderr) — a registry listing cut off mid-way, as a crashing daemon produces. Its stdout is not empty, so an
// empty-listing check cannot notice; only the command's own exit status can.
func fakeOllamaPartial(t *testing.T) (binDir string) {
	t.Helper()
	binDir = t.TempDir()
	body := `#!/bin/sh
if [ "$1" = "list" ]; then
  printf 'NAME ID SIZE MODIFIED\n'
  printf '%s abc123 4.7GB 2 days ago\n' olmo3:7b
  echo 'Error: connection reset by peer' >&2
  exit 1
fi
exit 0
`
	if err := os.WriteFile(filepath.Join(binDir, "ollama"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return binDir
}

// G-LIN-h.2 — a listing the census did not get to the end of is not a registry it judged. G-LIN-f's dead-daemon
// case prints nothing, so a check for an empty listing alone would pass it; this is the case the exit status
// alone must carry.
func TestGLin_h_APartialRegistryListingIsCannotAnswer(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	bin := fakeOllamaPartial(t)
	wantCannotAnswer(t, census(t, root, envWithPath(bin+":"+os.Getenv("PATH")), "--live"),
		"`ollama list` printing a header and a tag, then exiting 1, under --live")
}
