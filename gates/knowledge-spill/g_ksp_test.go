//go:build gate

// Gate G-KSP-a — AN ERROR IS A VALUE THAT COMES TO REST ON DURABLE STORAGE, SO AN ERROR MUST NOT CARRY A
// DOCUMENT'S IDENTITY.
//
// OPEN-FINDINGS `24SPILL-P4` (LOW on reach, `24SPILL-P1`'s HIGH value and HIGH channel verbatim; prover
// pass 81; **OPEN · BUILDER, gate first: REVIEWER**). `gates/knowledge-spill/CONTRACT.md` is the
// specification, and §0 of it declares that this gate was authored after the implementation existed.
//
// THE FINDING IN ONE SENTENCE. Builder round b50 closed the mission-derived-plaintext class at two call
// sites in `cmd/scd` by wrapping the values in `core/opaque` before they reach `log`. The class has a
// third member and the sweep could not see it, because it is not a format argument — it is composed into
// an ERROR STRING in a library package (`services/knowledge`), and a call site in `cmd/scd` that has no
// idea what is inside it prints the error whole onto the same `runDir/target.log`.
//
// A PERIMETER DEFINED OVER CALL SITES IS BLIND TO A VALUE THAT ARRIVES WRAPPED IN AN ERROR. That is the
// law this gate exists to hold, and it is why the property is asserted HERE — where the value is born —
// rather than one more time at the channel. `gates/operator-log` `G-OPLOG-c` owns the channel and drives
// exactly one route (`/v1/provision/ingest`); this is on the ask path and it cannot see it.
//
// THE FAULT IS DISCOVERED, NEVER NAMED. This gate does not know which table the corpus read path consults
// second, and must not: naming it would make the gate a restatement of today's schema, green the moment
// the schema moves. It enumerates every table and view the PRODUCT created in its own store file, removes
// each in turn, and asks the product the same ordinary question. Whatever the read path says when a piece
// of its own storage is missing, it must not say it with a document's identity in it.
package knowledgespill

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite" // the raw seam the fault injection needs; the product opens the same file

	"superconductor/services/knowledge"
)

// The canary is a DOCUMENT'S NAME, and the gate never composes a chunk id itself: the real ingestion
// program derives the id from the filename, so what ends up inside the store is whatever the product's
// own ingest decided — not a shape this gate guessed. On a classified corpus a document's name is
// classified independently of its body, which is the distinction the whole 24SPILL family turns on.
const canary = "KSP-MISSION-DOCUMENT-IDENTITY-CANARY-3f8c21d7"

// A term from the fixture's body, so the ordinary retrieval path actually reaches the planted document.
// The BODY carries no canary: a fix that scrubbed document text and left identities alone stays red.
const probeTerm = "gearbox torque specification"

func TestGKSPa_NoErrorFromTheCorpusReadPathEmbedsACorpusIdentifier(t *testing.T) {
	golden := ingestFixture(t)

	// --- CONTROL 1: THE PRODUCT'S OWN CLEAN PATH HOLDS, AND THE SECRET IS REALLY IN THERE. ---------
	//
	// Everything below is an ABSENCE. An absence over a store that never held the identity, or over a
	// query that never reached it, is true and worthless (docs/04 #3). So the ordinary ask is run first
	// and the canary must come back through the product's own API.
	base := openStore(t, copyStore(t, golden, "baseline"))
	chunks, err := base.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: probeTerm, TopK: 5})
	_ = base.Close()
	if err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the ORDINARY ask failed before any fault was injected: %v\n"+
			"This gate asserts what the read path says when something is broken; it cannot do that if the\n"+
			"unbroken path does not work.", err)
	}
	if len(chunks) == 0 {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the ordinary ask for %q returned NO chunks, so the planted document\n"+
			"is not reachable by the path under test and no error below could have mentioned it.", probeTerm)
	}
	// --- THE DETECTOR IS BUILT FROM WHAT THE PRODUCT ITSELF RETURNED, NOT FROM A SHAPE I GUESSED. --
	//
	// The row's property names three things — "a chunk id, document id or provenance string" — so the
	// detector is exactly those, harvested from the ordinary ask. This matters more than it looks:
	// against the REAL ingestion program a chunk id is `sha256(chunk text)`, NOT the `corpus:<file>#n`
	// shape the finding's own transcript shows, so a gate that searched only for a canary planted in a
	// filename would be GREEN on the id half of its own row. See CONTRACT.md §5.
	ids := identitiesOf(chunks)
	if len(ids) == 0 {
		t.Fatalf("G-KSP-a INCONCLUSIVE: %d chunks came back carrying no id, doc id or provenance long enough\n"+
			"to search for. The detector would then be looking for nothing.\nfirst chunk: %+v", len(chunks), chunks[0])
	}
	if !containsAny(fmt.Sprintf("%+v", chunks), canary) {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the document whose NAME carries %q is not represented in the %d chunks\n"+
			"the ordinary ask returned, so the fixture is not the thing under test.\nfirst chunk: %+v",
			canary, len(chunks), chunks[0])
	}
	var idList strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&idList, "      %-12s %s\n", id.kind, truncate(id.value, 120))
	}
	t.Logf("G-KSP-a CONTROL: the ordinary ask returned %d chunks; the fixture document's name is among them,\n"+
		"and these are the %d identities no error may carry:\n%s", len(chunks), len(ids), idList.String())

	// --- THE FAULT FAMILY, ENUMERATED FROM THE PRODUCT'S OWN STORE. --------------------------------
	objects := storeObjects(t, golden)
	if len(objects) == 0 {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the product's store file declares no tables or views, so there is\n" +
			"nothing to remove and no fault to inject.")
	}

	type outcome struct {
		when, object, kind, phase, text string
		leaked                          []string
	}
	var outcomes []outcome
	errored := 0

	// TWO WHENS, AND THE SECOND IS THE ONE THAT REACHES. Removing an object BEFORE Open is repaired by
	// the product itself: Open creates the corpus schema idempotently, so the table comes back empty and
	// the read path never notices. Removing it AFTER Open is the "already-migrated store" the finding's
	// own transcript describes — the storage goes away underneath a live Store, which is what an IO
	// error, a corruption or an exhausted scratch device look like from here.
	for _, when := range []string{"before Open", "after Open"} {
		for _, o := range objects {
			path := copyStore(t, golden, when+"-"+o.name)
			phase, text := "clean", ""
			var s *knowledge.Store

			if when == "before Open" {
				if derr := dropObject(path, o); derr != nil {
					outcomes = append(outcomes, outcome{when, o.name, o.kind, "not injectable", derr.Error(), nil})
					continue
				}
			}
			s, oerr := knowledge.Open(path)
			if oerr != nil {
				phase, text = "Open", oerr.Error()
			} else {
				if when == "after Open" {
					if derr := dropObject(path, o); derr != nil {
						_ = s.Close()
						outcomes = append(outcomes, outcome{when, o.name, o.kind, "not injectable", derr.Error(), nil})
						continue
					}
				}
				_, rerr := s.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: probeTerm, TopK: 5})
				if rerr != nil {
					phase, text = "Retrieve", rerr.Error()
				}
				_ = s.Close()
			}
			if phase != "clean" {
				errored++
			}
			outcomes = append(outcomes, outcome{when, o.name, o.kind, phase, text, disclosedIdentities(text, ids)})
		}
	}

	// --- THE MATRIX IS PRINTED, PASS OR FAIL. -----------------------------------------------------
	var matrix strings.Builder
	var leaks []outcome
	for _, o := range outcomes {
		mark := "clean"
		if len(o.leaked) > 0 {
			mark = "***LEAKS***"
			leaks = append(leaks, o)
		}
		fmt.Fprintf(&matrix, "  %-12s %-28s %-6s -> %-14s %s\n      %s\n",
			o.when, o.object, o.kind, o.phase, mark, truncate(o.text, 200))
	}
	t.Logf("G-KSP-a MATRIX — one product-created storage object removed per row, same ordinary ask each time\n"+
		"%d cases, %d produced an error from the product\n%s", len(outcomes), errored, matrix.String())

	// --- ANTI-VACUITY: A FAMILY THAT NEVER FAILED PROVES NOTHING ABOUT FAILURE MESSAGES. -----------
	if errored == 0 {
		t.Fatalf("G-KSP-a INCONCLUSIVE: removing EVERY one of the product's %d storage objects produced not\n"+
			"one error from Open or Retrieve. This gate asserts a property of error TEXT; with no errors it\n"+
			"asserted nothing while reporting clean.\n%s", len(outcomes), matrix.String())
	}

	if len(leaks) == 0 {
		return
	}

	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  removing %s (%s, %s) -> error from %s disclosed %s:\n      %s\n",
			l.object, l.kind, l.when, l.phase, strings.Join(l.leaked, ", "), truncate(l.text, 400))
	}
	t.Errorf("G-KSP-a FAILED (24SPILL-P4): AN ERROR RETURNED BY THE CORPUS READ PATH EMBEDS AN IDENTIFIER OF\n"+
		"THE OPERATOR'S CORPUS, IN %d OF %d INJECTED FAULTS.\n\n%s\n"+
		"WHERE THAT ERROR GOES, WHICH IS THE WHOLE OF THE HARM. `cmd/scd` logs the errors of this path whole;\n"+
		"`cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing at `runDir/target.log`. So this string comes to\n"+
		"rest in plaintext, on the volume that carries the sealed store and OUTSIDE it. Crypto-shred destroys\n"+
		"what is encrypted under the DEK; this is not, so a completed, honest zeroize leaves it byte-intact.\n\n"+
		"⚠️ WHAT THE IDENTIFIER ACTUALLY IS, BECAUSE 24SPILL-P4's TRANSCRIPT SHOWS SOMETHING ELSE AND THE\n"+
		"DIFFERENCE CHANGES THE ARGUMENT. The row's measured error carries a chunk id of the form\n"+
		"`corpus:<filename>#n`. Driven through the PRODUCT'S OWN ingestion seam (scripts/ingest.sh), a\n"+
		"corpus_chunk id is `sha256(chunk text)` — ingestion/ingest.py:144 — so what leaks here is a content\n"+
		"digest and NOT a filename. A gate that had searched for a canary planted in a document's name would\n"+
		"have been GREEN on the id half of its own row; this one searches for the identifiers the product\n"+
		"itself returned, which is why it is red.\n\n"+
		"THAT IS STILL DISCLOSURE, AND THE ARGUMENT IS b50's OWN. `core/opaque` keys its correlation handle\n"+
		"under a per-process CSPRNG key precisely because *\"a bare digest of a document filename is\n"+
		"low-entropy enough to confirm by guessing\"*. A bare sha256 of a chunk's text is the same object: an\n"+
		"unkeyed CONFIRMATION ORACLE. Anyone holding a candidate document can chunk it, hash it, and learn\n"+
		"from a captured target.log that this box held that document — which is the corpus-membership fact\n"+
		"the seal exists to protect. It is not the identical VALUE cmd/scd/verbs.go:449 wraps (that is the\n"+
		"known-set's citation id, a different string); it is the identical CLASS on the identical channel.\n"+
		"And the row's other two named things — doc id and provenance, which ARE filenames — are one line\n"+
		"away: the same `fmt.Errorf` habit applied to a chunk's source would put them there verbatim.\n\n"+
		"WHY THE EXISTING PERIMETER CANNOT SEE IT, AND WHY THAT IS THE FINDING RATHER THAN THIS ONE STRING.\n"+
		"b50 closed the class by sweeping `cmd/scd` for mission-derived values passed as FORMAT ARGUMENTS.\n"+
		"This one is composed into an `error` in a library package and printed by a call site that has no\n"+
		"idea what is inside it. A perimeter defined over call sites is blind to a value wrapped in an error,\n"+
		"and H-b50-7's own words — \"the class is closed by DISCIPLINE at two call sites\" — were already\n"+
		"false at three on the day they were written.\n\n"+
		"REACH, STATED HONESTLY. Fault-conditional, not the ordinary path: it needs the main scan to succeed\n"+
		"and a later read to fail. The prover measured one trigger and FAILED to reproduce the realistic one\n"+
		"(200 races of ask-in-flight vs Store.Close gave zero, because db.Close waits for the in-use\n"+
		"connection). Plausible-but-unexecuted field triggers: sqlite corruption, IO error or exhaustion on\n"+
		"the RAM scratch device, a reader blocked past busy_timeout. THE ROW IS GRADED LOW ON REACH AND THIS\n"+
		"GATE DOES NOT INFLATE IT — the weight is structural.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. It names no mechanism, no table and no error text. The property is\n"+
		"the row's own: no error returned by the corpus read path embeds a chunk id, document id or\n"+
		"provenance string. An error that says which OPERATION failed and how, with a handle or an opaque\n"+
		"reference in place of the identity, is green here — as is one that carries the identity in a typed\n"+
		"field a caller must ask for by name rather than in the message. The perimeter is a property of the\n"+
		"VALUE, so it is enforced where the value is born; that is H-b50-7's \"at their source types\", one\n"+
		"package earlier than b50 placed it.\n\n"+
		"⚠️ THE CONTROL ABOVE MUST STAY GREEN THROUGH THE FIX. The ordinary ask still has to return the\n"+
		"document's identity to its CALLER — Retrieve's whole job is citation (gates/L2.2 G2.2e). Making the\n"+
		"error clean by making the chunk anonymous would red this gate's own control, deliberately.",
		len(leaks), len(outcomes), b.String())
}

// =============================================================================
// Harness.
// =============================================================================

// ingestFixture builds the store with the REAL ingestion program against a real fixture document, and
// does not reach around into the file to inject a chunk. The chunk id under test has to be the one the
// PRODUCT composes from the document's name; a gate that manufactured that id would be asserting over its
// own guess about a format, and would go green the day the format changed.
func ingestFixture(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	fixture := filepath.Join(root, "gates", "knowledge-spill", "fixtures", "corpus")
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the corpus fixture is missing at %s (%v). It is committed with this\n"+
			"gate; a missing fixture is a broken checkout, not a reason to skip.", fixture, err)
	}
	// scripts/ingest.sh is the reviewer-frozen ingestion seam (gates/L2.4/CONTRACT.md §2) — the same
	// entry point cmd/scd's provisioning route uses. Driving the seam rather than the interpreter means a
	// change to how the pipeline is invoked cannot silently take this gate out of service.
	ingest := filepath.Join(root, "scripts", "ingest.sh")
	if _, err := os.Stat(ingest); err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the frozen ingestion seam is missing at %s (%v).", ingest, err)
	}
	path := filepath.Join(t.TempDir(), "store.db")
	cmd := exec.Command(ingest, fixture, path)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the real ingestion program failed, and this gate must not fake its\n"+
			"input: %v\n%s", err, out)
	}
	return path
}

func repoRoot(t *testing.T) string {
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
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}

func openStore(t *testing.T, path string) *knowledge.Store {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: knowledge.Open(%q): %v", path, err)
	}
	return s
}

// copyStore gives each fault its own untouched copy, including any sqlite sidecars the product left.
func copyStore(t *testing.T, src, label string) string {
	t.Helper()
	dir := t.TempDir()
	dst := filepath.Join(dir, filepath.Base(src))
	for _, suffix := range []string{"", "-wal", "-shm"} {
		b, err := os.ReadFile(src + suffix)
		if err != nil {
			continue
		}
		if err := os.WriteFile(dst+suffix, b, 0o600); err != nil {
			t.Fatalf("G-KSP-a INCONCLUSIVE: copying the store for %s: %v", label, err)
		}
	}
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: the store copy for %s does not exist: %v", label, err)
	}
	return dst
}

type storeObject struct{ name, kind string }

// storeObjects asks the store file what the PRODUCT put in it. Nothing here names a table.
func storeObjects(t *testing.T, path string) []storeObject {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: raw open of the store file: %v", err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query(
		`SELECT name, type FROM sqlite_master WHERE type IN ('table','view') AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: enumerating the store's objects: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []storeObject
	for rows.Next() {
		var o storeObject
		if err := rows.Scan(&o.name, &o.kind); err != nil {
			t.Fatalf("G-KSP-a INCONCLUSIVE: scanning sqlite_master: %v", err)
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("G-KSP-a INCONCLUSIVE: reading sqlite_master: %v", err)
	}
	return out
}

func dropObject(path string, o storeObject) error {
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	stmt := `DROP TABLE "` + o.name + `"`
	if o.kind == "view" {
		stmt = `DROP VIEW "` + o.name + `"`
	}
	if _, err := db.Exec(stmt); err != nil {
		return err
	}
	// Verify against the FILE, not against the absence of an error.
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, o.name).Scan(&n); err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("the drop reported success and %s is still in sqlite_master", o.name)
	}
	return nil
}

type identity struct{ kind, value string }

// identitiesOf harvests the row's three named things — chunk id, document id, provenance — from what the
// product's own ordinary ask returned. Nothing here assumes a format.
//
// THE LENGTH FLOOR IS A FALSE-POSITIVE GUARD AND IS DELIBERATELY CONSERVATIVE. A two-character doc id
// would match half the sqlite error vocabulary and turn this gate into a random red. It errs toward NOT
// reporting a leak, which is the unsafe direction — so the anti-vacuity clause and the fixture-name check
// above are not optional.
const minIdentityLen = 12

func identitiesOf(chunks []knowledge.Chunk) []identity {
	seen := map[string]bool{}
	var out []identity
	add := func(kind, v string) {
		if len(v) < minIdentityLen || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, identity{kind, v})
	}
	for _, c := range chunks {
		add("chunk id", c.ID)
		add("doc id", c.DocID)
		add("provenance", c.Provenance)
		for _, s := range c.Sources {
			add("source doc id", s.DocID)
		}
	}
	return out
}

func disclosedIdentities(text string, ids []identity) []string {
	if text == "" {
		return nil
	}
	var out []string
	for _, id := range ids {
		if strings.Contains(text, id.value) {
			out = append(out, id.kind+" "+truncate(id.value, 80))
		}
	}
	return out
}

func containsAny(hay, needle string) bool { return strings.Contains(hay, needle) }

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(no error)"
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
