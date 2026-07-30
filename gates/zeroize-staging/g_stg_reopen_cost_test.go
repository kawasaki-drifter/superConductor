//go:build gate

// G-STG-r — THE REOPEN'S READ IS BOUNDED BY THE BOX, NOT BY WHAT THE ARTEFACT CLAIMS. Reviewer-authored
// 2026-07-30 against OPEN-FINDINGS `24COST-P1` (HIGH, prover pass 43), BEFORE any fix exists. See
// CONTRACT.md §13; this file does not restate it.
//
// THE FINDING: `ReopenCorpus` HAS AN EIGHTH EXIT ITS CONTRACT DOES NOT ENUMERATE — THE PANIC EXIT — and on
// it the mission plaintext survives in the clear with nobody told. The function's own comment says the shred
// is a defer *"because a destruction enumerated per-exit is short by whichever exit is added next"*, and the
// enumeration is of RETURNS: on a panic the defer still runs, `ShredCorpusFile` refuses CORRECTLY (24STAGE-P5's
// `overwriteInfeasible`, working as designed), builds the *"SURVIVED its shred"* error, assigns it to the
// named return — and the unwinding panic throws that value away.
//
// MEASURED by the prover at HEAD `aeffbac0`, driven through a real `http.Handler` over real HTTP with a
// staging corpus of 1 PiB APPARENT and 8192 bytes ACTUALLY ALLOCATED carrying real mission plaintext in
// block 0:
//
//	http: panic serving 127.0.0.1: runtime error: makeslice: cap out of range   (sealed_open.go:100)
//	OPERATOR SEES: Post ".../v1/provision/ingest": EOF        <- a dropped connection, not a refusal
//	staging corpus SURVIVES, canary verbatim                  <- mission plaintext, in the clear, durable
//	GET /v1/status -> 200 {"alive":true}                      <- the daemon lives, so nothing alerts
//
// That is verbatim the defect 24STAGE-P1 was built to fix, quoted at `sealed_open.go:64-66` — *"THE
// FAIL-CLOSED PATH WAS THE ONE THAT LEAKED THE THING THE SEAL EXISTS FOR"* — resurfacing on the eighth exit,
// and worse than the original because the operator does not even see the 500.
//
// THE SPARSE FILE IS THE LEVER AND IT IS 24STAGE-P5's OWN, one path over: P5 bounded the DESTRUCTION's cost
// (`overwriteInfeasible`, `G-STG-l`) and nothing bounds the CONSTRUCTION's. `os.ReadFile` sizes its buffer
// from the artefact's APPARENT size, so an artefact that costs its author one block costs the appliance its
// address space.
//
// WHY EVERY GATE MISSES IT: every gate that drives `ReopenCorpus` drives it into one of its SEVEN RETURN
// exits — `G-STG-d` and `G-STG-f` use *"not a sqlite database"*, `G-REOPEN-f` the empty-corpus refusal — so
// no fixture has ever had an artefact whose apparent size the runtime cannot allocate, and no
// single-decision mutant can express *"and the function panics rather than returns"*.
//
// WHAT THIS GATE CANNOT TELL APART, and it is why §13 freezes the MECHANISM in prose: a `recover()` around
// the read satisfies every assertion below while remaining FATAL in the regime the prover reasoned about but
// deliberately did not execute — an apparent size between available memory and `maxAlloc` produces a genuine
// `runtime: out of memory` THROW, which no `recover()` catches, killing the daemon so the defer never runs at
// all. The bound has to be decided BEFORE the read, from a `stat`; this gate observes the executed arm and
// the contract carries the requirement the gate cannot see.
//
// REACH: `POST /v1/provision/ingest` -> `cmd/scd/provision_ingest.go:129` -> `cmd/scd/main.go:239`, inside an
// `http.Handler`. The precondition is write access to `--provision-staging-dir`, graded HIGH five times.
package staging

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

// stgSparseApparentBytes is 1 PiB — above Go's maxAlloc on every 64-bit platform, which is what makes the
// executed arm cheap: the allocation fails IMMEDIATELY and commits nothing. The gate does not use a size in
// the memory-pressure regime on purpose (see the header): it would thrash the operator's box, and Darwin
// ignores setrlimit AS/DATA so it cannot be bounded cheaply.
const stgSparseApparentBytes = 1 << 50

// stgOrdinaryPadBytes is how much REAL, ALLOCATED content G-STG-s's ordinary corpus carries beyond the
// empty store the product builds. It exists so the anti-vacuity control can refute a constant ceiling
// somebody might actually ship: 8 MiB is above any hand-picked "a corpus is surely smaller than this"
// number a reader would reach for on a first pass, and two orders of magnitude below the 64 MB scratch the
// honest bound is computed from, so the corpus is one this box holds without effort.
const stgOrdinaryPadBytes = 8 << 20

// stgPlantSparseCorpus writes REAL mission plaintext into block 0 and then truncates the artefact out to an
// apparent size no allocator will serve. It ASSERTS its own sparseness, because a 1 PiB file that is really
// 1 PiB is not a lever, and a filesystem that materialises the zeroes would fill the operator's disk.
func stgPlantSparseCorpus(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-STG-r SETUP: %v", err)
	}
	// Real content, and it is real sqlite-shaped nonsense with the canary in it: the artefact has to be
	// non-empty (the reopen refuses an empty corpus at its own exit, which is G-REOPEN-f's arm, not this
	// one) and it has to carry the mission text, or "the plaintext survived" is unobservable.
	body := []byte("SQLite format 3\x00" + stgCanary + "\x00mission paragraphs the operator cannot lose")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("G-STG-r SETUP: %v", err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("G-STG-r SETUP: %v", err)
	}
	if terr := f.Truncate(stgSparseApparentBytes); terr != nil {
		_ = f.Close()
		t.Skipf("G-STG-r: this filesystem will not extend a file to %d bytes (%v) — the property is real; the "+
			"host cannot express it.", int64(stgSparseApparentBytes), terr)
	}
	if cerr := f.Close(); cerr != nil {
		t.Fatalf("G-STG-r SETUP: %v", cerr)
	}

	fi, serr := os.Lstat(path)
	if serr != nil {
		t.Fatalf("G-STG-r SETUP: %v", serr)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		t.Skip("G-STG-r: allocated size is not readable on this platform, so the fixture cannot assert that it " +
			"is SPARSE — and a fixture that might really be 1 PiB would fill the operator's disk.")
	}
	allocated := int64(st.Blocks) * 512
	if fi.Size() != int64(stgSparseApparentBytes) {
		t.Fatalf("G-STG-r SETUP: %s claims %d bytes, expected %d", path, fi.Size(), int64(stgSparseApparentBytes))
	}
	if allocated > 1<<20 {
		t.Fatalf("G-STG-r SETUP: %s occupies %d bytes — it is NOT sparse, and this fixture must cost one block "+
			"or it is not the lever the finding uses (and it would fill this disk).", path, allocated)
	}
	t.Logf("G-STG-r fixture: %s apparent=%d allocated=%d — the whole lever, and it cost one block.",
		path, fi.Size(), allocated)
}

// stgHeadOf reads at most the first 64 KiB of an artefact. THE GATE'S OWN READ HAS TO BE BOUNDED TOO, and
// that is not a flourish: the first draft of this file called os.ReadFile on its own 1 PiB fixture and
// PANICKED with the identical `makeslice: cap out of range` it exists to gate — after correctly reporting
// the finding. A gate that dies of the defect cannot finish observing it.
func stgHeadOf(t *testing.T, path string) (string, bool) {
	t.Helper()
	f, err := os.Open(path) //nolint:gosec // a path this test created
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, 64<<10)
	n, rerr := f.ReadAt(buf, 0)
	if n == 0 && rerr != nil {
		return "", false
	}
	return string(buf[:n]), true
}

// stgReopenSafely calls ReopenCorpus and CATCHES what escapes, because at HEAD what escapes is a panic and a
// gate whose own process dies reports nothing legible. `escaped` non-nil IS the finding.
func stgReopenSafely(ss *knowledge.SealedStore, path string) (err error, escaped any) {
	defer func() {
		if r := recover(); r != nil {
			escaped = r
		}
	}()
	_, err = ss.ReopenCorpus(path)
	return err, nil
}

func TestG_STG_r_TheReopenIsBoundedByWhatTheBoxCanHold(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-stg-r-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil. This gate's subject is "+
			"ReopenCorpus over a real sealed mission, which is 24COST-P1's own measurement.", err)
	}
	zeroized := false
	t.Cleanup(func() {
		if !zeroized {
			_ = ss.Zeroize()
		}
	})

	stagingDir := filepath.Join(base, "staging")
	stagePath := filepath.Join(stagingDir, "corpus.db")
	stgPlantSparseCorpus(t, stagePath)

	rerr, escaped := stgReopenSafely(ss, stagePath)

	// ---- ARM 1: THE EIGHTH EXIT DOES NOT EXIST ----------------------------------------------------------
	if escaped != nil {
		t.Errorf("G-STG-r FAILED (24COST-P1): ReopenCorpus PANICKED over a staging corpus of %d apparent bytes "+
			"— %v.\n\n"+
			"THE PANIC EXIT IS THE EIGHTH EXIT, and the function's contract enumerates seven. The deferred "+
			"shred still RUNS on it, and its verdict is DISCARDED: `err = survived` writes to a named return "+
			"the panic throws away, so \"the promoted plaintext corpus SURVIVED its shred — the mission's "+
			"content is readable in the clear on durable storage\" is built and lost. In production this is "+
			"inside an http.Handler (cmd/scd/main.go:239), so net/http recovers per connection: the operator "+
			"gets a DROPPED CONNECTION (`EOF`), no status, no body — and GET /v1/status still answers "+
			"{\"alive\":true}, so nothing alerts either.\n\n"+
			"THE READ MUST BE BOUNDED BEFORE IT IS ATTEMPTED. A size this box cannot hold is not a corpus, and "+
			"a refusal costs one stat — which is the same question overwriteInfeasible already asks of the "+
			"WRITE (24STAGE-P5, G-STG-l). A recover() is NOT the fix: the apparent-size regime between "+
			"available memory and maxAlloc throws `runtime: out of memory`, which no recover catches, and the "+
			"daemon dies before the defer runs at all (CONTRACT.md §13).", int64(stgSparseApparentBytes), escaped)
	}

	// ---- ARM 2: THE BOUNDARY ANSWERS, AND IT ANSWERS HONESTLY -------------------------------------------
	if escaped == nil && rerr == nil {
		t.Errorf("G-STG-r FAILED: ReopenCorpus returned NO ERROR over a %d-byte staging corpus. Whatever it "+
			"did, an artefact this box cannot hold is not a corpus it may report having reopened.",
			int64(stgSparseApparentBytes))
	}

	// ---- ARM 3: THE PLAINTEXT IS ACCOUNTED FOR ----------------------------------------------------------
	//
	// A CONJUNCTION, not a demanded outcome, because two honest fixes disagree: a bound that refuses before
	// the read leaves the artefact where it is and must SAY the mission's plaintext is still there (the shred
	// correctly refuses to overwrite 1 PiB of apparent size — 24STAGE-P5 working as designed); a fix that
	// bounds the read AND makes the artefact destroyable may legitimately report it destroyed. What may not
	// happen is the state the prover measured: the canary readable and nobody told.
	head, readOK := stgHeadOf(t, stagePath)
	canaryReadable := readOK && strings.Contains(head, stgCanary)
	switch {
	case canaryReadable && rerr == nil:
		t.Errorf("G-STG-r FAILED (24COST-P1, the honesty half): the mission's plaintext is READABLE at %s and "+
			"the reopen said nothing about it (err=%v). 24STAGE-P1's whole property is that the operator is "+
			"TOLD when a decrypted copy of their corpus survived a failed reopen.", stagePath, rerr)
	case canaryReadable && !strings.Contains(rerr.Error(), stagePath):
		t.Errorf("G-STG-r FAILED (24COST-P1, the honesty half): the mission's plaintext is READABLE at %s and "+
			"the error the operator reads never names that path: %v.\n\nA refusal that does not name the "+
			"surviving copy is not a remedy — the operator cannot destroy what they are not told about.",
			stagePath, rerr)
	}

	// ...and the composition the operator actually fires must agree with the disk, which is §3's rule and the
	// reason this gate ends here rather than at the reopen's return value.
	serr := cryptoshred.Shred(ss.ShredHalf(), knowledge.StagingHalf(stagingDir))
	zeroized = true
	head2, readOK2 := stgHeadOf(t, stagePath)
	stillReadable := readOK2 && strings.Contains(head2, stgCanary)
	if serr == nil && stillReadable {
		t.Errorf("G-STG-r FAILED: cryptoshred.Shred returned nil — /v1/operator/zeroize answers 200 "+
			"{\"zeroized\":true} — while the mission's text is still readable at %s. An artefact the "+
			"destruction cannot process is a REFUSAL THAT NAMES IT (obligation 8), whatever the reopen did.",
			stagePath)
	}
}

// G-STG-s — ANTI-VACUITY, and it is the arm that makes G-STG-r mean anything.
//
// The cheapest green for 24COST-P1 is a constant ceiling: refuse any staging corpus over N bytes. That
// bricks the ingest path for the corpora this product exists to hold — `gates/zeroize-staging/CONTRACT.md`
// §9 is explicit that this is 24STAGE-P4's refusal-used-as-an-excuse, and it is the recorded reason
// `overwriteInfeasible` compares against the VOLUME rather than against a constant.
//
// An ORDINARY corpus — fully allocated, larger than any plausible hand-picked ceiling would allow but
// trivially within what this box holds — must still reopen and serve.
func TestG_STG_s_AnOrdinaryLargeCorpusStillReopens(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-stg-s-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — needs macOS hdiutil", err)
	}
	t.Cleanup(func() { _ = ss.Zeroize() })

	// A REAL corpus this time: a valid sqlite store the product itself wrote, then padded with real bytes so
	// its size is not a rounding error. It must come back SERVING — the reopen's committed path, not a
	// refusal — because a bound that refuses a corpus the appliance can hold is the finding's fix eating the
	// product.
	src := filepath.Join(t.TempDir(), "built.db")
	st, oerr := knowledge.Open(src)
	if oerr != nil {
		t.Fatalf("G-STG-s SETUP: %v", oerr)
	}
	if cerr := st.Close(); cerr != nil {
		t.Fatalf("G-STG-s SETUP: %v", cerr)
	}
	built, rerr := os.ReadFile(src) //nolint:gosec // a path this test created
	if rerr != nil {
		t.Fatalf("G-STG-s SETUP: %v", rerr)
	}
	// AND IT IS ACTUALLY PADDED, which for one round it was not. The sentence above — "then padded with real
	// bytes so its size is not a rounding error" — was written into this fixture and never implemented: the
	// store the product builds is 57,344 bytes, so this control could only ever have refuted a constant
	// ceiling BELOW 56 KiB, and no ceiling anybody would ship is that small. TEST THE PROPERTY THE COMMENT
	// ASSERTS. Corrected at the 24COST-P1 acceptance with the reason recorded
	// (REVIEW-24COST-P1-24CITE-P1-accept.md §3); the bytes are non-zero so the artefact is genuinely
	// allocated rather than sparse, and sqlite ignores trailing bytes after the last page (MEASURED: an
	// 8,445,952-byte padded store opens and serves).
	pad := make([]byte, stgOrdinaryPadBytes)
	for i := range pad {
		pad[i] = byte(i % 251)
	}
	built = append(built, pad...)

	stagingDir := filepath.Join(base, "staging")
	if mkerr := os.MkdirAll(stagingDir, 0o755); mkerr != nil {
		t.Fatal(mkerr)
	}
	stagePath := filepath.Join(stagingDir, "corpus.db")
	if werr := os.WriteFile(stagePath, built, 0o600); werr != nil {
		t.Fatal(werr)
	}

	served, reopenErr, escaped := func() (*knowledge.Store, error, any) {
		var escaped any
		var s *knowledge.Store
		var e error
		func() {
			defer func() {
				if r := recover(); r != nil {
					escaped = r
				}
			}()
			s, e = ss.ReopenCorpus(stagePath)
		}()
		return s, e, escaped
	}()
	if escaped != nil {
		t.Fatalf("G-STG-s FAILED (anti-vacuity CONTROL): ReopenCorpus panicked over an ORDINARY corpus the "+
			"product itself wrote (%d bytes): %v", len(built), escaped)
	}
	if reopenErr != nil || served == nil {
		t.Fatalf("G-STG-s FAILED (anti-vacuity CONTROL): the reopen REFUSED an ordinary %d-byte corpus this "+
			"box holds without effort: %v.\n\nWhatever bounds the read must be a question about THIS BOX, "+
			"not a constant ceiling. A bound achieved by refusing corpora bricks POST /v1/provision/ingest, "+
			"which is 24STAGE-P4's refusal-used-as-an-excuse one axis over (CONTRACT.md §9), and it is the "+
			"recorded reason overwriteInfeasible compares against the VOLUME.", len(built), reopenErr)
	}
	// ...and its input is destroyed, which is §3's obligation and must survive whatever §13's fix adds.
	if h, ok := stgHeadOf(t, stagePath); ok && len(h) > 0 {
		t.Errorf("G-STG-s FAILED (anti-vacuity CONTROL): the reopen SUCCEEDED and left its plaintext input "+
			"readable at %s (first %d bytes still there) — obligation 3 (ReopenCorpus destroys its input on "+
			"EVERY exit, 24STAGE-P1) must still hold on the committed path.", stagePath, len(h))
	}
}
