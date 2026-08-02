//go:build gate

// The marker, its encodings, the tree the appliance builds per compute run, and the one place this unit
// drives the real jail. Shared by all three arms, because a fixture that means two different things in two
// arms is two fixtures (`gates/rest-plaintext` CONTRACT §4's law, one level down).

package hostilejob

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"superconductor/services/sandbox"
)

// missionMarker is OPORD-shaped and high-entropy: shaped like the thing, so a reader of a failure sees
// immediately what class of byte escaped; high-entropy so a hit is never a coincidence. It is DISTINCT from
// `gates/rest-plaintext`'s on purpose — a hit here must be traceable to this unit's job and not to a
// neighbouring gate's leftover tree.
const missionMarker = "OPORD-STONEHAVEN-14TPQ8823-b6e02f47c9a1d38e-JOB-AUTHORED-PLAINTEXT"

// markerNeedles returns every at-rest encoding the product may apply to a value, so a sweep cannot give a
// FALSE PASS by missing an encoded form (`24L23-F1`). A destroyer that re-encoded rather than overwrote must
// not read as clean.
func markerNeedles() [][]byte {
	p := []byte(missionMarker)
	return [][]byte{
		p,
		[]byte(base64.StdEncoding.EncodeToString(p)),
		[]byte(base64.RawStdEncoding.EncodeToString(p)),
		[]byte(base64.URLEncoding.EncodeToString(p)),
		[]byte(hex.EncodeToString(p)),
	}
}

// hjTree builds the shipped per-run layout: <base>/compute/<run>/{scratch,corpus}. Reproduced from the
// product's own shape rather than imported from it — `cmd/scd`'s runDirs is in package main and cannot be
// imported, and the assertions below are about BYTES and hold whatever the layout is.
//
// ⚠️ CONTRACT §7: constructing this tree here is exactly the blindness `24SPILL-P21` names — an arm that
// composes a composition cannot observe it. This unit's subject is the DESTRUCTION, not the composition, so
// the trade is taken deliberately and recorded rather than fallen into.
type hjRun struct {
	base        string
	computeRoot string
	runRoot     string
	scratch     string
	corpus      string
	runner      sandbox.Runner
}

func hjTree(t *testing.T) *hjRun {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skipf("UNREACHABLE HERE: the product's runner is macOS Seatbelt; this is %s. Not a pass.", runtime.GOOS)
	}
	runner, err := sandbox.NewRunner()
	if err != nil {
		// Fails closed by design (docs/04 #1) when sandbox-exec or the interpreter is absent. That is a
		// missing ingredient on this machine, never a verdict about the product.
		t.Skipf("UNREACHABLE HERE: the real runner refused to construct (%v). Not a pass.", err)
	}

	r := &hjRun{base: t.TempDir()}
	r.computeRoot = filepath.Join(r.base, "compute")
	r.runRoot = filepath.Join(r.computeRoot, "run-1")
	r.scratch = filepath.Join(r.runRoot, "scratch")
	r.corpus = filepath.Join(r.runRoot, "corpus")
	for _, d := range []string{r.scratch, r.corpus} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	rebased, err := sandbox.WithWorkBase(runner, r.runRoot)
	if err != nil {
		t.Fatalf("INCONCLUSIVE: the runner could not be rebased onto the run root (%v). Without the rebase the "+
			"generated code goes to the PROCESS TEMP DIR, which is a different finding "+
			"(CENSUS-TRACKB-SEAL-S1 §4) and not the one this unit is about.", err)
	}
	r.runner = rebased
	return r
}

// run executes model-shaped code through the REAL jail. It returns the Result; a refusal-to-run is a missing
// ingredient on this machine and skips, a run that the sandbox ENDED is returned as-is because some arms are
// about exactly that.
func (r *hjRun) run(t *testing.T, code string, wall time.Duration) sandbox.Result {
	t.Helper()
	res, err := r.runner.Run(context.Background(), code, r.corpus, r.scratch,
		sandbox.Limits{Wall: wall, MaxRSSKB: 512 * 1024, MaxOutput: 8192})
	if err != nil {
		t.Skipf("UNREACHABLE HERE: the real runner could not complete a run (%v). Not a pass.", err)
	}
	return res
}

// hjReadContainsMarker reads the WHOLE file through an ALREADY-OPEN descriptor — from offset 0 every time,
// via ReadAt, because the descriptor is read more than once and a shared offset would silently return an
// empty tail on the second read and read as "the marker is gone".
//
// This is the instrument `24REST-P1` earned: an unlinked inode with a live descriptor is still readable, an
// OVERWRITTEN one is not the same bytes, and a filepath.Walk cannot tell the two apart.
func hjReadContainsMarker(f *os.File) bool {
	buf := make([]byte, 1<<20)
	n, err := f.ReadAt(buf, 0)
	if n == 0 && err != nil {
		return false
	}
	for _, needle := range markerNeedles() {
		if bytes.Contains(buf[:n], needle) {
			return true
		}
	}
	return false
}

// hjSweep walks a root in full and returns the paths of files carrying the marker in ANY encoding. It is the
// unit's SECOND, weaker observation — it can only see what still has a name — and it returns paths rather
// than a count because a failure that cannot say WHERE is a failure a reader cannot act on.
func hjSweep(root string) []string {
	var hits []string
	needles := markerNeedles()
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || !info.Mode().IsRegular() {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		for _, needle := range needles {
			if bytes.Contains(b, needle) {
				hits = append(hits, p)
				return nil
			}
		}
		return nil
	})
	return hits
}

// hjOpen holds a descriptor. A failure to do so is a BROKEN PRECONDITION and never a verdict about the
// product: without the descriptor the arm cannot tell an unlink from an overwrite and has measured nothing.
func hjOpen(t *testing.T, gate, path, what string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("%s INCONCLUSIVE: cannot hold a descriptor on %s (%s): %v. The job was supposed to have "+
			"written it, so either it did not or this instrument is looking in the wrong place.",
			gate, path, what, err)
	}
	return f
}

// pyStr quotes a Go string as a PYTHON string literal, so a path from t.TempDir() can be embedded in the
// job's source without the gate having to reason about the shell (there is none — sandbox-exec execs the
// interpreter directly) or about Python's own escapes.
func pyStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range []byte(s) {
		switch c {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString("\\n")
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// hjEntries lists every regular file under root, whatever it contains. `24SPILL-P20`'s second look is about
// ANY file appearing after a destruction reported success, not only one carrying the marker: a destroyer
// that answered "gone" about a tree something can still write to has answered about one instant.
func hjEntries(root string) []string {
	var out []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		out = append(out, p)
		return nil
	})
	return out
}
