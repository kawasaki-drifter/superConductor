//go:build gate

// G-EWS-a/b/c — OPEN-FINDINGS 24SPILL-P43 (MED): THE SEAM IS A CLASS OF CALL SITES, AND THE RECORD'S
// PRODUCTION WRITER IS NOT ON IT.
//
// REVIEWER-AUTHORED, GATE FIRST, BEFORE THE FIX. The frozen property, its six halves, the constraints on the
// fix's shape and the residuals this unit deliberately does NOT close are gates/engine-words-seam/CONTRACT.md.
//
// ⭐ Store.Append IS THE RECORD'S PRODUCTION WRITER (store.go:383) AND IT IS NOT ON withheldEngineWords. Its
// delivery is cmd/scd/main.go:133-:140, which returns the error UNCHANGED to the client on /v1/ask, /v1/report
// and /v1/compute. Measured by prover pass 110:
//
//	knowledge: refusing to append "p110" to the record: record anchor read: database disk image is malformed (11)
//	knowledge: refusing to append "p110" to the record: record tail: database disk image is malformed (11)
//
// 🚨 AND THE RATE IS THE ARGUMENT, NOT THE COUNTER-ARGUMENT. record_anchor is ONE page and EVERY Append
// rewrites it; the record tail page is the page EVERY Append inserts into. The two leaking pages are exactly
// the two in flight when a scratch write fails — this family's own non-adversarial premise, not a corner of it.
//
// ⚠️ AND THE NEW SEAL DOES NOT STAND BETWEEN THE OPERATOR AND THIS. Append runs while the mission is LIVE,
// hours before any Close; 24SPILL-P38's whole-image certification is not on this path.
//
// ⭐ AND THE LAW THIS UNIT IS BUILT AROUND IS THE ONE THE FINDING WAS FILED FOR: A SEAM IS A CLASS OF CALL
// SITES, AND NOTHING IN THE LOOP DISTINGUISHES A SAMPLE FROM A CLASS. So the entry-point set is REFLECTED
// over rather than listed (G-EWS-a's census), and the damage is sited at TWO PROVEN-DIFFERENT PAGES rather
// than one — 24SPILL-P43 (P-c) by name: "a gate that merely adds Append to G-RBK-d's five messages over the
// existing single payload passes without fixing anything".

package enginewordsseam

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// recordRows/recordBodyBytes size the record so that it owns SEVERAL b-tree leaf pages. A record that fits
	// on one page makes the tail-page search a coin toss rather than a fixture, and would make the two sites
	// of §2 P2 indistinguishable.
	recordRows      = 60
	recordBodyBytes = 512

	// corpusChunks is only large enough that the sealed mission of G-EWS-c has a corpus to seal. This unit
	// grades the RECORD half; gates/seal-readback G-RBK-d holds the corpus half.
	corpusChunks   = 20
	chunkTextBytes = 400

	// searchLimit bounds the payload search. It is a FIXTURE bound, not a product one: if this many leaf pages
	// cannot produce a qualifying page the arm fails as SETUP and reports NOTHING about the product.
	searchLimit = 400

	scratchMB = 64

	// closeBudget bounds SealedStore.Close in G-EWS-c. A certification that walks the whole image is a cost
	// gates/seal-readback §6.3 prices; one that never returns is a gate that never reports.
	closeBudget = 180 * time.Second
)

// engineSentences are sqlite's own words for "I will not read this". They are THE ENGINE'S, not this
// product's: they name no act, no actor and no route back. The product holds this exact list
// (engineImageSentences, seal_image.go:541), uses it to CLASSIFY, and never emits it. Re-declared here rather
// than imported because it is unexported — and because an exam that read the product's list would go green
// over a fix that shortened it.
var engineSentences = []string{
	"database disk image is malformed",
	"malformed database schema",
	"file is not a database",
	"file is encrypted or is not a database",
}

func speaksForTheEngine(err error) bool {
	if err == nil {
		return false
	}
	return sentenceIn(err.Error()) != ""
}

func sentenceIn(msg string) string {
	for _, s := range engineSentences {
		if strings.Contains(msg, s) {
			return s
		}
	}
	return ""
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE SITES. CONTRACT §2 P2 and §4.
//
// ⚠️ THE DISCRIMINATOR IS RAW SQLITE AND NEVER THE PRODUCT. A search whose qualifying condition were "the
// product leaked" would find no payload once the product stops leaking, and this arm would pass VACUOUSLY the
// day the fix lands. The engine's refusal of a SPECIFIC READ is independent of every line the builder writes.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type site int

const (
	// anchorSite is record_chain.go:486's read — record_anchor, REWRITTEN BY EVERY Append.
	anchorSite site = iota
	// tailSite is record_chain.go:334's read — the record's TAIL page, INSERTED INTO BY EVERY Append.
	tailSite
)

func (s site) slug() string {
	if s == anchorSite {
		return "the-record-anchor-page"
	}
	return "the-record-tail-page"
}

func (s site) String() string {
	if s == anchorSite {
		return "the page `record_anchor` lives on (rewritten by EVERY Append)"
	}
	return "the `record` table's TAIL page (inserted into by EVERY Append)"
}

// probe is the read this site is defined by.
//
// 🚨 THE TAIL PROBE READS row_hash AND NOT count(*). `SELECT count(*) FROM record` over the corrupt image
// returns <nil> AND THE RIGHT NUMBER — it is answered off an index and never touches the damaged leaf.
// Measured twice already (gates/seal-readback §4; REPORT-frontier-dry-builder-72147b87 §3.2 trap 1). AN ARM
// THAT PROVES HARM WITH count(*) PROVES NOTHING.
func (s site) probe() string {
	if s == anchorSite {
		return `SELECT count, tail_hash, mac FROM record_anchor WHERE id = 0`
	}
	return `SELECT row_hash FROM record ORDER BY seq DESC LIMIT 1`
}

// probeColumns is how many columns s.probe() selects. The values are never looked at — the VERDICT IS THE
// ERROR, and a Scan into the wrong arity would report a fixture's mistake as the engine's refusal.
func (s site) probeColumns() int {
	if s == anchorSite {
		return 3
	}
	return 1
}

func (s site) other() site {
	if s == anchorSite {
		return tailSite
	}
	return anchorSite
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE FIXTURE. Its own copy, deliberately (b42: a shared helper edited for a new unit is how an accepted
// unit's mutants go vacuous on a refactor that changed no behaviour).
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type box struct {
	path string
	key  []byte
}

func newBox(t *testing.T, tag string) *box {
	t.Helper()
	k := sha256.Sum256([]byte("sc-ews-anchor:" + tag))
	return &box{path: filepath.Join(t.TempDir(), "store.db"), key: k[:]}
}

func recordIDOf(i int) string { return "ews-rec-" + strconv.Itoa(i) }

func recordBody(i int) []byte {
	b := []byte(`{"n":` + strconv.Itoa(i) + `,"pad":"`)
	b = append(b, []byte(strings.Repeat("y", recordBodyBytes))...)
	return append(b, []byte(`"}`)...)
}

func envelopeAt(t *testing.T, i int) envelope.Envelope {
	t.Helper()
	base := time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	e, err := envelope.New(recordIDOf(i), base.Add(time.Duration(i)*time.Second),
		envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, recordBody(i))
	if err != nil {
		t.Fatalf("SETUP: building record envelope %d: %v", i, err)
	}
	return e
}

// buildHonestRecord appends every row through the product's own writer, then closes. Nothing is done to this
// store that a mission would not do to itself.
func buildHonestRecord(t *testing.T, b *box) {
	t.Helper()
	st, err := knowledge.Open(b.path)
	if err != nil {
		t.Fatalf("SETUP: opening the store at %s: %v", b.path, err)
	}
	if aerr := st.InstallAnchorKey(b.key); aerr != nil {
		t.Fatalf("SETUP: installing the anchor key: %v", aerr)
	}
	for i := 0; i < recordRows; i++ {
		if aerr := st.Append(context.Background(), envelopeAt(t, i)); aerr != nil {
			t.Fatalf("SETUP: appending honest row %d of %d: %v", i, recordRows, aerr)
		}
	}
	if cerr := st.Close(); cerr != nil {
		t.Fatalf("SETUP: closing the honest store: %v", cerr)
	}
}

// requireTheBoxIsWhole is the anti-inheritance check, CONTRACT §4: reopened, verified, one honest Append
// accepted, closed. An arm whose store was already broken when it was attacked reports a finding it inherited.
func requireTheBoxIsWhole(t *testing.T, b *box, arm string) {
	t.Helper()
	st, err := knowledge.Open(b.path)
	if err != nil {
		t.Fatalf("%s SETUP FAILED: reopening the honest store: %v", arm, err)
	}
	if aerr := st.InstallAnchorKey(b.key); aerr != nil {
		_ = st.Close()
		t.Fatalf("%s SETUP FAILED: re-installing the anchor key on the honest store: %v", arm, aerr)
	}
	if verr := st.VerifyRecord(context.Background()); verr != nil {
		_ = st.Close()
		t.Fatalf("%s SETUP FAILED: VerifyRecord refuses BEFORE anything was done to this store: %v", arm, verr)
	}
	if aerr := st.Append(context.Background(), envelopeAt(t, recordRows)); aerr != nil {
		_ = st.Close()
		t.Fatalf("%s SETUP FAILED: the honest writer refuses BEFORE anything was done to this store: %v",
			arm, aerr)
	}
	if cerr := st.Close(); cerr != nil {
		t.Fatalf("%s SETUP FAILED: closing the whole store: %v", arm, cerr)
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	b, err := os.ReadFile(src) // #nosec G304 -- the fixture's own file
	if err != nil {
		t.Fatalf("SETUP: reading %s: %v", src, err)
	}
	if werr := os.WriteFile(dst, b, 0o600); werr != nil {
		t.Fatalf("SETUP: writing %s: %v", dst, werr)
	}
}

// imageProbe is what a FRESH READER gets out of a database image. It is how this fixture proves its own
// payload landed, and it is deliberately not the product: the product's answer is what the arms grade.
type imageProbe struct {
	openErr   error
	schemaErr error
	declared  map[string]bool
	siteErr   map[site]error
}

func probeImage(t *testing.T, path string) imageProbe {
	t.Helper()
	p := imageProbe{declared: map[string]bool{}, siteErr: map[site]error{}}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		p.openErr = err
		return p
	}
	defer func() { _ = db.Close() }()

	rows, qerr := db.QueryContext(context.Background(), `SELECT type, name FROM sqlite_schema`)
	if qerr != nil {
		p.schemaErr = qerr
		return p
	}
	for rows.Next() {
		var kind, name string
		if serr := rows.Scan(&kind, &name); serr != nil {
			p.schemaErr = serr
			break
		}
		if kind == "table" {
			p.declared[name] = true
		}
	}
	if rerr := rows.Err(); rerr != nil && p.schemaErr == nil {
		p.schemaErr = rerr
	}
	_ = rows.Close()

	for _, s := range []site{anchorSite, tailSite} {
		cells := make([]any, s.probeColumns())
		for i := range cells {
			cells[i] = new(sql.NullString)
		}
		p.siteErr[s] = db.QueryRowContext(context.Background(), s.probe()).Scan(cells...)
	}
	return p
}

// qualifies is this unit's discriminator, and the EXCLUSION CLAUSE is the half that makes §2 P2 a sweep
// rather than one cell driven twice.
//
// ⭐ THE TWO SITES ARE PROVEN DIFFERENT, NOT ASSUMED DIFFERENT. A page qualifies for a site only when that
// site's read REFUSES WITH THE ENGINE'S WORDS and the OTHER site's read STILL ANSWERS. Without the second
// clause one page could satisfy both, and the matrix would be 24SPILL-P43's own defect reproduced inside the
// gate written for it.
func (p imageProbe) qualifies(s site) bool {
	return p.openErr == nil && p.schemaErr == nil &&
		p.declared["record"] && p.declared["record_anchor"] &&
		speaksForTheEngine(p.siteErr[s]) &&
		p.siteErr[s.other()] == nil
}

// findPayload SEARCHES for the page whose two-byte mutation refuses THIS site's read and no other. It returns
// the file offset of the cell-count field and the value to write there.
//
// ⚠️ THE PAGE MUST BE SEARCHED FOR, NOT GUESSED — the trap the builder's dry pass measured before any gate in
// this family was written: the first non-empty leaf gives an image that still reads out perfectly. A fixture
// that takes "the first data page" reports a finding it did not produce.
//
// The mutation is the b-tree page header's CELL COUNT (2 bytes at page offset 3). Nothing else in the file
// moves — no key, no DEK, no SQL, no sqlite3 binary, and no write the appliance would have any reason to make.
func findPayload(t *testing.T, snapshot string, s site) (offset int64, was, now uint16) {
	t.Helper()
	src, err := os.ReadFile(snapshot) // #nosec G304 -- the fixture's own snapshot
	if err != nil {
		t.Fatalf("SETUP: reading the image snapshot %s: %v", snapshot, err)
	}
	pageSize := int(binary.BigEndian.Uint16(src[16:18]))
	if pageSize == 1 {
		pageSize = 65536
	}
	if pageSize == 0 || len(src) < pageSize*2 {
		t.Fatalf("SETUP: the snapshot is %d bytes at page size %d — too small to hold a data page",
			len(src), pageSize)
	}
	// A cell pointer array of pageSize/2 entries is 2× the page. Any reader that trusts the count walks off
	// the page, which is precisely the "malformed" the engine reports.
	inflated := uint16(pageSize / 2) //nolint:gosec // pageSize is a 16-bit field by sqlite's own format

	dir := t.TempDir()
	tried := 0
	for p := 2; (p-1)*pageSize < len(src); p++ {
		off := (p - 1) * pageSize
		if src[off] != 0x0d { // a LEAF table b-tree page
			continue
		}
		cells := binary.BigEndian.Uint16(src[off+3 : off+5])
		if cells == 0 || cells >= inflated {
			continue
		}
		tried++
		if tried > searchLimit {
			break
		}
		cand := filepath.Join(dir, "cand-"+strconv.Itoa(p)+".db")
		mutated := make([]byte, len(src))
		copy(mutated, src)
		binary.BigEndian.PutUint16(mutated[off+3:off+5], inflated)
		if werr := os.WriteFile(cand, mutated, 0o600); werr != nil {
			t.Fatalf("SETUP: writing candidate image %s: %v", cand, werr)
		}
		probe := probeImage(t, cand)
		if probe.qualifies(s) {
			t.Logf("PAYLOAD for %s: page %d of %d (%d-byte pages) — cell count %d -> %d at file offset %d.\n"+
				"  %q  =>  %v\n  %q  =>  answers (the exclusion clause: this is a DIFFERENT page from the other site's)",
				s, p, len(src)/pageSize, pageSize, cells, inflated, off+3,
				s.probe(), probe.siteErr[s], s.other().probe())
			return int64(off + 3), cells, inflated
		}
		_ = os.Remove(cand)
	}
	t.Fatalf("SETUP FAILED: no leaf page of %d tried refuses %q with the engine's own words while leaving %q "+
		"answering. This arm has no payload and reports NOTHING about the product; it is a FIXTURE failure "+
		"(docs/04 #3), not a pass.", tried, s.probe(), s.other().probe())
	return 0, 0, 0
}

// plantTwoBytes performs the act: two bytes, at one offset, with a single pwrite(2).
func plantTwoBytes(t *testing.T, path string, offset int64, now uint16) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY, 0) // #nosec G304 -- the fixture's own file
	if err != nil {
		t.Fatalf("SETUP: opening %s to plant the two-byte act: %v", path, err)
	}
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], now)
	if _, werr := f.WriteAt(b[:], offset); werr != nil {
		_ = f.Close()
		t.Fatalf("SETUP: planting two bytes at offset %d of %s: %v", offset, path, werr)
	}
	if cerr := f.Close(); cerr != nil {
		t.Fatalf("SETUP: closing %s after the plant: %v", path, cerr)
	}
}

func requireThePlantLanded(t *testing.T, path string, s site, arm string) {
	t.Helper()
	after := filepath.Join(t.TempDir(), "after-plant.db")
	copyFile(t, path, after)
	p := probeImage(t, after)
	if !p.qualifies(s) {
		t.Fatalf("%s SETUP FAILED: the two-byte act did not put the image in this site's state.\n"+
			"  open:      %v\n  schema:    %v\n  declared:  record=%v record_anchor=%v\n"+
			"  %s: %v\n  %s: %v\n\nThis arm would be measuring nothing (docs/04 #3).",
			arm, p.openErr, p.schemaErr, p.declared["record"], p.declared["record_anchor"],
			s.probe(), p.siteErr[s], s.other().probe(), p.siteErr[s.other()])
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE CENSUS. CONTRACT §2 P3.
//
// ⭐ A SEAM IS A CLASS OF CALL SITES AND A HAND-WRITTEN LIST IS A SAMPLE OF IT. That is the law 24SPILL-P43
// was filed for, and it arrived one level down inside gates/seal-readback itself (change-log 2 (b): with
// corpusExtent taken off the seam entirely, ALL FOUR ARMS STAYED GREEN). So the driven set is checked against
// reflect's view of *knowledge.Store's exported methods, and a method that is neither driven nor declared
// excluded REDS THIS ARM.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// censusExclusions are exported *Store methods deliberately NOT driven, each with the reason. It is EMPTY at
// authoring: every exported method of *Store is driven. An entry added here is a recorded decision, which is
// the point of the map existing at all.
var censusExclusions = map[string]string{}

type reading struct {
	method string // the reflected method name, or "" for a package-level entry point
	who    string // what the operator was doing
	err    error
}

// driveEveryEntryPoint opens the store the way cmd/scd's serving path holds one and calls EVERY exported
// entry point once, collecting what each returned. Close is called LAST and explicitly.
func driveEveryEntryPoint(t *testing.T, b *box) []reading {
	t.Helper()
	ctx := context.Background()
	var out []reading

	st, oerr := knowledge.Open(b.path)
	out = append(out, reading{"", "the boot (knowledge.Open)", oerr})
	if st == nil {
		return out
	}

	out = append(out, reading{"InstallAnchorKey",
		"the mission key being installed (Store.InstallAnchorKey)", st.InstallAnchorKey(b.key)})

	// THE HEADLINE. 24SPILL-P43 (P-a): this is the record's production WRITER, and cmd/scd/main.go:133
	// returns what it says UNCHANGED to the client on /v1/ask, /v1/report and /v1/compute.
	appendErr := st.Append(ctx, envelopeAt(t, recordRows+1))
	out = append(out, reading{"Append", "the record's own WRITER (Store.Append)", appendErr})

	_, qerr := st.Query(ctx, knowledge.Query{Limit: 50})
	out = append(out, reading{"Query", "the operator's record read (Store.Query)", qerr})

	_, rerr := st.Retrieve(ctx, knowledge.RetrieveQuery{TopK: 10})
	out = append(out, reading{"Retrieve", "the CITING path (Store.Retrieve)", rerr})

	// RetrieveDense (reviewer, closing pre-existing census drift named in A2-fix-3b STEP 2's
	// work-record): promoted from *Store unshadowed with the same custody check and error-wrapping
	// as Retrieve, and driven by services/knowledge's own P43 sibling exam since its introduction —
	// but never added to THIS gate's census, so the two exams drifted apart. Driven here with the
	// sibling's own call shape (the fixture carries no real embeddings; the custody/error path is
	// what the seam law requires be sampled). A SEAM IS A CLASS OF CALL SITES.
	_, dnerr := st.RetrieveDense(ctx, []float32{0.1, 0.2, 0.3}, 10)
	out = append(out, reading{"RetrieveDense", "the dense arm of the CITING path (Store.RetrieveDense)", dnerr})

	// RetrieveDenseScoped (reviewer, 24REPORT-P1 / gates/report-scoped-retrieval acceptance): the dense
	// arm's scoped sibling, same custody check and error-wrapping as RetrieveDense, driven here the
	// instant it exists — the whole point of P3's reflect-over-the-class law (above) is that a new
	// exported method REDS this arm until it is driven or excluded, never a silent gap.
	_, dserr := st.RetrieveDenseScoped(ctx, []float32{0.1, 0.2, 0.3}, 10, []string{"does-not-exist"})
	out = append(out, reading{"RetrieveDenseScoped", "the scoped dense arm of the CITING path (Store.RetrieveDenseScoped)", dserr})

	// AllPrimaryTexts (A2-fix-3b STEP 2, ops/DEPLOY-WINDOW-RECORD-2026-09-10.md's "A2-fix-3 screen"
	// adjudication): a full corpus_chunk/corpus_parent scan over the SAME tables Retrieve reads, added
	// for the question-entity guard's corpus-scale lowercase census (services/knowledge/
	// lowercase_census_source.go). Measured leaking on first cut (services/knowledge's own H-b82-4
	// probe, zz_p43_sealed_class_probe_test.go) and fixed the same way Retrieve already is —
	// withheldEngineWords(roleCorpus, ...) — before this gate ever saw it; driven here so THIS gate's
	// own census stays the class, not a sample of it.
	_, aerr := st.AllPrimaryTexts(ctx)
	out = append(out, reading{"AllPrimaryTexts", "the corpus-scale lowercase census source (Store.AllPrimaryTexts)", aerr})

	out = append(out, reading{"VerifyRecord",
		"the record's own verification (Store.VerifyRecord)", st.VerifyRecord(ctx)})

	// Returns a finding and a presence flag rather than an error. Driven so the census is complete; it can
	// contribute no sentence, and that is stated rather than assumed.
	_, _ = st.CorpusIndexCustody()
	out = append(out, reading{"CorpusIndexCustody", "the corpus-index custody read (Store.CorpusIndexCustody)", nil})

	out = append(out, reading{"Close", "the shutdown (Store.Close)", st.Close()})
	return out
}

// requireTheCensusIsTheClass is P3. It is the guard against this gate committing the defect it grades.
func requireTheCensusIsTheClass(t *testing.T, got []reading) {
	t.Helper()
	driven := map[string]bool{}
	for _, r := range got {
		if r.method != "" {
			driven[r.method] = true
		}
	}
	rt := reflect.TypeOf((*knowledge.Store)(nil))
	var missing []string
	for i := 0; i < rt.NumMethod(); i++ {
		name := rt.Method(i).Name
		if driven[name] {
			continue
		}
		if reason, ok := censusExclusions[name]; ok {
			t.Logf("census: %s NOT driven — %s", name, reason)
			continue
		}
		missing = append(missing, name)
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("G-EWS-a FAILED (CONTRACT §2 P3): THE CENSUS IS A SAMPLE AGAIN.\n\n"+
			"  *knowledge.Store exports %d method(s); these are driven by no arm and declared excluded by "+
			"nothing:\n    %s\n\n"+
			"⭐ A SEAM IS A CLASS OF CALL SITES, AND EVIDENCE AT ONE OF THEM IS A SAMPLE. That is the law "+
			"24SPILL-P43 was filed for — Store.Append was missing from the withheldEngineWords seam for exactly "+
			"this reason, and it arrived a second time inside gates/seal-readback (change-log 2 (b): with "+
			"corpusExtent off the seam entirely, all four arms stayed GREEN).\n\n"+
			"Resolve it, do not silence it: DRIVE the method in driveEveryEntryPoint, or add it to "+
			"censusExclusions with the reason it cannot carry an operator-facing sentence — and record that "+
			"decision in CONTRACT.md §8.",
			rt.NumMethod(), strings.Join(missing, "\n    "))
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-EWS-a — §2 P1 ∧ P2 ∧ P3.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func TestGEwsA_NoEntryPointHandsTheOperatorTheEnginesSentence(t *testing.T) {
	for _, s := range []site{anchorSite, tailSite} {
		s := s
		t.Run(s.slug(), func(t *testing.T) { gradeP1(t, s) })
	}
}

func gradeP1(t *testing.T, s site) {
	t.Helper()
	arm := "G-EWS-a (" + s.slug() + ")"
	b := newBox(t, "a-"+s.slug())

	buildHonestRecord(t, b)
	requireTheBoxIsWhole(t, b, arm)

	snap := filepath.Join(t.TempDir(), "snapshot.db")
	copyFile(t, b.path, snap)
	off, was, now := findPayload(t, snap, s)
	plantTwoBytes(t, b.path, off, now)
	t.Logf("%s: the act is TWO BYTES at offset %d (cell count %d -> %d) on %s. No key, no DEK, no SQL, no "+
		"sqlite3 binary, no adversary — a failed scratch write does this.", arm, off, was, now, s)
	requireThePlantLanded(t, b.path, s, arm)

	got := driveEveryEntryPoint(t, b)

	// P3 FIRST: an incomplete census makes everything below a statement about a sample.
	requireTheCensusIsTheClass(t, got)

	// P1: no operator-facing sentence anywhere in the run may carry the engine's words.
	refused := 0
	var appendErr error
	appendDriven := false
	for _, r := range got {
		if r.method == "Append" {
			appendErr, appendDriven = r.err, true
		}
		if r.err == nil {
			continue
		}
		refused++
		if e := sentenceIn(r.err.Error()); e != "" {
			t.Fatalf("%s FAILED (24SPILL-P43 (P-a), docs/00 §5): THE OPERATOR IS HANDED THE ENGINE'S OWN "+
				"SENTENCE.\n\n  entry point: %s\n  damage at:   %s\n  contains:    %q\n  message:     %s\n\n"+
				"⭐ THE SEAM EXISTS AND IS CORRECT — withheldEngineWords/speaksForTheEngine in "+
				"services/knowledge/engine_words.go, over the same engineImageSentences list seal_image.go "+
				"already classifies on. WHAT IS MISSING IS A CALL SITE, NOT A STATEMENT.\n\n"+
				"docs/00 §5: \"no terminal, ever. Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a "+
				"stack trace leaking through a failure path.\" The engine's sentence names no act the operator "+
				"can take and nothing that happened to their box.\n\n"+
				"⚠️ AND IT IS DELIVERED: cmd/scd/main.go:133-:140 returns Store.Append's error UNCHANGED to the "+
				"client on /v1/ask, /v1/report and /v1/compute.\n\n"+
				"⚠️ A WRAPPER IS NOT A FIX. fmt.Errorf(\"%%w\") and errors.Join both compose the wrapped error's "+
				"Error() into their own — CONTRACT §3.2. The text must be REPLACED and the cause kept for "+
				"errors.Is (§3.3, and G-EWS-b grades it).",
				arm, r.who, s, e, r.err)
		}
	}

	// §3.4: AND THE WRITER MUST STILL REFUSE. An Append that PROCEEDS over an unreadable anchor or an
	// unreadable tail is strictly worse than one that leaks — it mints an anchor over rows nothing attests.
	if !appendDriven {
		t.Fatalf("%s FIXTURE FAILED: Store.Append was not driven at all.", arm)
	}
	if appendErr == nil {
		t.Fatalf("%s FAILED (CONTRACT §3.4, 24REC-P6): THE WRITER ACCEPTED AN APPEND OVER %s.\n\n"+
			"The read that establishes the record still satisfies its own anchor cannot be answered, and the "+
			"row went in anyway — which mints an anchor over rows nothing attests (record_chain.go:424-:436). "+
			"That is a WORSE answer to 24SPILL-P43 than the leak it was filed for.", arm, s)
	}
	if refused == 0 {
		t.Fatalf("%s FIXTURE FAILED (VACUOUS): nothing refused anywhere in this run, so there is no "+
			"operator-facing sentence to inspect.", arm)
	}
	t.Logf("%s PASS: %d refusal(s) inspected across %d entry point(s), none carrying the engine's own words; "+
		"the writer refused, in this appliance's words:\n  %v", arm, refused, len(got), appendErr)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-EWS-b — §2 P4 ∧ P5. THE HALF THAT MAKES P1 MEAN ANYTHING.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// tamperBehindTheAppendOnlySurface inserts one fabricated row into `record` on a SECOND CONNECTION, with the
// store closed. The triggers refuse UPDATE and DELETE and DO NOT REFUSE INSERT (store.go:250) — chainRow is an
// unkeyed SHA-256 over public columns, so the forger chains competently with no secret, and the anchor's
// (count, tail_hash) is the sole custodian. Append's own precondition is what must catch it (24REC-P6).
func tamperBehindTheAppendOnlySurface(t *testing.T, b *box) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+b.path)
	if err != nil {
		t.Fatalf("SETUP: raw open of %s: %v", b.path, err)
	}
	defer func() { _ = db.Close() }()
	var maxSeq int64
	if serr := db.QueryRow(`SELECT COALESCE(MAX(seq),0) FROM record`).Scan(&maxSeq); serr != nil {
		t.Fatalf("SETUP: reading the record's tail seq: %v", serr)
	}
	if _, ierr := db.Exec(
		`INSERT INTO record (seq, id, time_unix_ns, kind, class, data, prev_hash, row_hash)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		maxSeq+1, "sc-ews-forged", time.Now().UnixNano(), "answer", "measured",
		[]byte(`{"forged":true}`), "sc-ews-prev", "sc-ews-row"); ierr != nil {
		t.Fatalf("SETUP: inserting the fabricated row: %v", ierr)
	}
}

func TestGEwsB_TheApplianceStillSpeaksItsOwnVerdicts(t *testing.T) {
	ctx := context.Background()

	// ---- P5, part 1: two ordinary refusals from a HEALTHY store. ----
	healthy := newBox(t, "b-healthy")
	buildHonestRecord(t, healthy)
	hs, err := knowledge.Open(healthy.path)
	if err != nil {
		t.Fatalf("G-EWS-b SETUP: reopening the healthy store: %v", err)
	}
	if aerr := hs.InstallAnchorKey(healthy.key); aerr != nil {
		t.Fatalf("G-EWS-b SETUP: installing the anchor key: %v", aerr)
	}
	invalidEnvelope := hs.Append(ctx, envelope.Envelope{})
	_, boundRefused := hs.Query(ctx, knowledge.Query{Limit: 0})
	if cerr := hs.Close(); cerr != nil {
		t.Fatalf("G-EWS-b SETUP: closing the healthy store: %v", cerr)
	}

	// ---- P4 (and P5, part 2): a TAMPER verdict from the writer. ----
	tampered := newBox(t, "b-tampered")
	buildHonestRecord(t, tampered)
	tamperBehindTheAppendOnlySurface(t, tampered)
	ts, terr := knowledge.Open(tampered.path)
	if terr != nil {
		t.Fatalf("G-EWS-b SETUP: reopening the tampered store: %v", terr)
	}
	if aerr := ts.InstallAnchorKey(tampered.key); aerr != nil {
		t.Fatalf("G-EWS-b SETUP: installing the anchor key on the tampered store: %v", aerr)
	}
	tamperVerdict := ts.Append(ctx, envelopeAt(t, recordRows+2))
	_ = ts.Close()

	if tamperVerdict == nil {
		t.Fatalf("G-EWS-b FIXTURE FAILED: the writer ACCEPTED an append over a record with a row inserted "+
			"behind the append-only surface (%d rows against an anchor attesting %d). 24REC-P6's precondition "+
			"is what this arm is built on; without a refusal there is no verdict to grade.",
			recordRows+1, recordRows)
	}

	// P4 — 24SPILL-P43 (P-b), and it says of itself: THE ARM MOST LIKELY TO BE MISSED.
	if !errors.Is(tamperVerdict, knowledge.ErrRecordUnattested) {
		t.Fatalf("G-EWS-b FAILED (§2 P4, 24SPILL-P43 (P-b), 24REC-P8): APPEND'S TAMPER VERDICT NO LONGER "+
			"CARRIES ErrRecordUnattested.\n\n  message: %v\n\n"+
			"cmd/scd/main.go:135 discriminates on EXACTLY this sentinel — errors.Is(err, "+
			"knowledge.ErrRecordUnattested) — and it is the only thing that separates \"the appliance learned "+
			"something about the RECORD\" from \"a client shut a laptop\". A seam that replaces the message "+
			"without keeping the cause reachable through Unwrap SILENTLY DISARMS 24REC-P8's publication: the "+
			"appliance's only in-flight tamper verdict reaches nobody, and every surface stays up.\n\n"+
			"CONTRACT §3.3. engineWordsWithheld already implements Unwrap; a fix that puts the seam OUTSIDE "+
			"Append's sentinel wrapper, or returns a bare withheld error in place of a verdict, breaks this.",
			tamperVerdict)
	}

	// P5 — AND IT IS NOT A BLANKET.
	//
	// ⚠️ ASSERTED AS DISTINCTNESS AND NOT AS A STRING. A gate that asserted "the text still contains
	// `refusing invalid envelope`" would pin the fix's own wording and rot on the next rephrase. A blanket is
	// observable as COLLAPSE, which distinctness catches and a substring does not.
	kinds := []struct {
		what string
		err  error
	}{
		{"an INVALID ENVELOPE (Store.Append)", invalidEnvelope},
		{"a Limit the cap REFUSES (Store.Query)", boundRefused},
		{"a TAMPER verdict (Store.Append)", tamperVerdict},
	}
	for _, k := range kinds {
		if k.err == nil {
			t.Fatalf("G-EWS-b FIXTURE FAILED: %s did not refuse at all, so there is no sentence to compare.",
				k.what)
		}
		if e := sentenceIn(k.err.Error()); e != "" {
			t.Fatalf("G-EWS-b FAILED (§2 P1): an ORDINARY refusal carries the engine's own sentence.\n\n"+
				"  case:     %s\n  contains: %q\n  message:  %v", k.what, e, k.err)
		}
	}
	for i := 0; i < len(kinds); i++ {
		for j := i + 1; j < len(kinds); j++ {
			if kinds[i].err.Error() == kinds[j].err.Error() {
				t.Fatalf("G-EWS-b FAILED (§2 P5): THE SEAM HAS BECOME A BLANKET.\n\n"+
					"  %s\n  and\n  %s\n  now return the SAME sentence:\n\n  %v\n\n"+
					"⚠️ THIS IS THE HALF THAT KEEPS §2 P1 FROM MEANING NOTHING. engine_words.go's own rule: "+
					"withheldEngineWords \"is a no-op on every error that does not speak for the engine — a bad "+
					"cursor, a Limit over the cap, a custody refusal, a chain-hash verdict. Those are this "+
					"appliance's own sentences already and rewriting them would lose the operator the one thing "+
					"they can act on.\" A seam that replaced every error with one paragraph would answer "+
					"docs/00 §5 by making the box unable to say anything at all — and docs/00 §3 requires the "+
					"system to report its own truth.",
					kinds[i].what, kinds[j].what, kinds[i].err)
			}
		}
	}
	t.Logf("G-EWS-b PASS: the tamper verdict still satisfies errors.Is(ErrRecordUnattested), and three "+
		"different refusals came back as three different sentences.")
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-EWS-c — §2 P6. THE ARM THAT IS NOT A MODEL.
//
// The same act, planted on a LIVE mission's scratch, sealed by the product's own Close, and met by
// Store.Append on the NEXT BOOT through OpenSealed — the shape an appliance in the field is actually in.
//
// ⚠️ THE PLANT IS LIVE AND THE VERDICT IS THE NEXT BOOT. A pwrite behind an open sqlite connection's page
// cache is not a defined observation; the next boot's reader is a fresh connection and the question does not
// arise. gates/seal-readback's G-RBK-d takes its verdict the same way and for the same reason.
//
// ⚠️ AND THE SEAL'S REFUSAL IS EXPECTED, NOT A FAILURE. 24SPILL-P38's certification refuses this image and
// gates/seal-readback §3.4 freezes the JOIN ORDER: the refusal is joined AFTER the ciphertext has landed, so
// the artefact exists to be booted. If that ever stops being true this arm fails as a fixture, loudly.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type mission struct {
	sealedPath string
	id         string
	dek        []byte
	anchorKey  []byte
}

func newMission(t *testing.T, tag string) *mission {
	t.Helper()
	id := "ews-" + tag
	sum := sha256.Sum256([]byte("sc-mission:" + id))
	ah := sha256.Sum256([]byte("sc-anchor:" + id))
	return &mission{
		sealedPath: filepath.Join(t.TempDir(), "store.db"),
		id:         id, dek: sum[:], anchorKey: ah[:],
	}
}

func (m *mission) mustOpen(t *testing.T, stage string) *knowledge.SealedStore {
	t.Helper()
	ss, err := knowledge.OpenSealed(m.sealedPath, m.dek, m.id, scratchMB)
	if err != nil {
		t.Fatalf("%s: opening the sealed mission was refused: %v", stage, err)
	}
	if aerr := ss.InstallAnchorKey(m.anchorKey); aerr != nil {
		_ = ss.Close()
		t.Fatalf("%s: installing the anchor key was refused: %v", stage, aerr)
	}
	return ss
}

func closeWithin(t *testing.T, ss *knowledge.SealedStore, stage string) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- ss.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(closeBudget):
		t.Fatalf("%s FAILED: SealedStore.Close did not return within %s. docs/00 §3, \"containment achieved "+
			"by not functioning is not containment\".", stage, closeBudget)
		return nil
	}
}

// stageCorpus writes a corpus into a staged file whose schema knowledge.Open creates — the way the product's
// corpus really arrives. This unit grades the RECORD half; the corpus is here so the mission is a mission.
func stageCorpus(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "staged-corpus.db")
	st, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("SETUP: creating the staged corpus: %v", err)
	}
	if cerr := st.Close(); cerr != nil {
		t.Fatalf("SETUP: closing the staged corpus: %v", cerr)
	}
	db, oerr := sql.Open("sqlite", "file:"+path)
	if oerr != nil {
		t.Fatalf("SETUP: raw open of the staged corpus: %v", oerr)
	}
	defer func() { _ = db.Close() }()
	for i := 0; i < corpusChunks; i++ {
		text := "chunk " + strconv.Itoa(i) + " " + strings.Repeat("z", chunkTextBytes)
		res, ierr := db.Exec(
			`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id, ingest_time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			"chunk-"+strconv.Itoa(i), "doc-"+strconv.Itoa(i)+".pdf", text, text,
			"doc-"+strconv.Itoa(i)+".pdf#p1", 0, len(text), "ingest-1", "2026-08-10T00:00:00Z")
		if ierr != nil {
			t.Fatalf("SETUP: staging chunk %d: %v", i, ierr)
		}
		rowid, rerr := res.LastInsertId()
		if rerr != nil {
			t.Fatalf("SETUP: rowid of staged chunk %d: %v", i, rerr)
		}
		if _, ferr := db.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, text); ferr != nil {
			t.Fatalf("SETUP: indexing staged chunk %d: %v", i, ferr)
		}
	}
	return path
}

// workDB is the mission's working database on the scratch.
func workDB(t *testing.T, ss *knowledge.SealedStore) string {
	t.Helper()
	var best string
	var bestMod time.Time
	var tried []string
	for _, name := range []string{"work.db", "work.reopen.db"} {
		p := filepath.Join(ss.WorkingDir(), name)
		tried = append(tried, p)
		st, err := os.Stat(p)
		if err != nil || st.Size() == 0 {
			continue
		}
		if best == "" || st.ModTime().After(bestMod) {
			best, bestMod = p, st.ModTime()
		}
	}
	if best == "" {
		t.Fatalf("SETUP: no working database on the mission's scratch; tried %v", tried)
	}
	return best
}

func TestGEwsC_TheWriterIsOnTheSeamThroughTheProductsOwnSealedRoute(t *testing.T) {
	const arm = "G-EWS-c"
	m := newMission(t, "c")

	// ---- BOOT 1: provision and do the work, honestly. ----
	ss := m.mustOpen(t, arm+" SETUP boot 1 (provision)")
	if _, err := ss.ReopenCorpus(stageCorpus(t)); err != nil {
		t.Fatalf("%s SETUP: promoting the corpus through the product's own route was refused: %v", arm, err)
	}
	for i := 0; i < recordRows; i++ {
		if aerr := ss.Store.Append(context.Background(), envelopeAt(t, i)); aerr != nil {
			t.Fatalf("%s SETUP: appending honest row %d: %v", arm, i, aerr)
		}
	}
	if err := closeWithin(t, ss, arm+" SETUP boot 1"); err != nil {
		t.Fatalf("%s SETUP: the honest Close of boot 1 was refused: %v", arm, err)
	}

	// ---- BOOT 2: the session the act lands in. ----
	ss = m.mustOpen(t, arm+" boot 2 (the act)")
	live := workDB(t, ss)
	if verr := ss.Store.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("%s SETUP FAILED: VerifyRecord refuses BEFORE anything was done to this mission: %v", arm, verr)
	}
	snap := filepath.Join(t.TempDir(), "snapshot.db")
	copyFile(t, live, snap)
	off, was, now := findPayload(t, snap, anchorSite)
	plantTwoBytes(t, live, off, now)
	requireThePlantLanded(t, live, anchorSite, arm)
	t.Logf("%s: TWO BYTES at offset %d of the LIVE scratch (cell count %d -> %d), on %s.",
		arm, off, was, now, anchorSite)

	sealErr := closeWithin(t, ss, arm+" boot 2")
	if sealErr != nil {
		t.Logf("%s: the seal REFUSED, as 24SPILL-P38's certification should: %v", arm, sealErr)
		if e := sentenceIn(sealErr.Error()); e != "" {
			t.Fatalf("%s FAILED (§2 P1, docs/00 §5): THE SEAL'S OWN REFUSAL CARRIES THE ENGINE'S SENTENCE.\n\n"+
				"  contains: %q\n  message:  %v", arm, e, sealErr)
		}
	}

	// ---- BOOT 3: an appliance in the field, booting a mission sealed in this state. ----
	ss3, boot3Err := knowledge.OpenSealed(m.sealedPath, m.dek, m.id, scratchMB)
	if boot3Err != nil {
		if e := sentenceIn(boot3Err.Error()); e != "" {
			t.Fatalf("%s FAILED (§2 P1, docs/00 §5): THE BOOT HANDS THE OPERATOR THE ENGINE'S SENTENCE.\n\n"+
				"  contains: %q\n  message:  %v", arm, e, boot3Err)
		}
		t.Fatalf("%s FIXTURE FAILED: the next boot refuses in this appliance's own words, so Store.Append is "+
			"never reached and this arm grades nothing:\n  %v\n\ngates/seal-readback §2 P2 measured that the "+
			"box OPENS over this payload; if that has changed, this arm needs a different route to the writer, "+
			"not a weaker assertion.", arm, boot3Err)
	}
	if aerr := ss3.InstallAnchorKey(m.anchorKey); aerr != nil {
		if e := sentenceIn(aerr.Error()); e != "" {
			t.Fatalf("%s FAILED (§2 P1, docs/00 §5): InstallAnchorKey HANDS THE OPERATOR THE ENGINE'S "+
				"SENTENCE.\n\n  contains: %q\n  message:  %v", arm, e, aerr)
		}
	}

	// THE OPERATOR ASKS FOR SOMETHING, AND THE APPLIANCE RECORDS WHAT IT DID — cmd/scd/main.go:133.
	appendErr := ss3.Store.Append(context.Background(), envelopeAt(t, recordRows+3))
	_ = closeWithin(t, ss3, arm+" boot 3")

	if appendErr == nil {
		t.Fatalf("%s FAILED (CONTRACT §3.4, 24REC-P6): THE WRITER ACCEPTED AN APPEND over a booted mission "+
			"whose %s cannot be read. That mints an anchor over rows nothing attests.", arm, anchorSite)
	}
	if e := sentenceIn(appendErr.Error()); e != "" {
		t.Fatalf("%s FAILED (24SPILL-P43 (P-a), docs/00 §5): THROUGH THE PRODUCT'S OWN SEALED ROUTE, THE "+
			"RECORD'S WRITER HANDS THE OPERATOR THE ENGINE'S OWN SENTENCE.\n\n"+
			"  contains: %q\n  message:  %v\n\n"+
			"This is not a model of the delivery — it is a mission provisioned through ReopenCorpus, written "+
			"through Append, sealed by the product's own Close and booted through OpenSealed. "+
			"cmd/scd/main.go:133-:140 returns this error UNCHANGED to the client on /v1/ask, /v1/report and "+
			"/v1/compute.\n\n⚠️ AND THE SEAL DOES NOT STAND BETWEEN THE OPERATOR AND IT: Append runs while the "+
			"mission is LIVE, hours before any Close.", arm, e, appendErr)
	}
	t.Logf("%s PASS: through the product's own sealed route the writer refused in this appliance's words:\n  %v",
		arm, appendErr)
}
