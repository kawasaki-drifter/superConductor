//go:build gate

// Shared readers for gates/record-fault-readers. NOT a gate file — the name does not match `g*_*.go`, so the
// mutant runner's enumeration does not read it as one (gates/record-wiring/harness_test.go's convention).
//
// CONTRACT.md §3: the ground truth in this package is THIS PACKAGE'S OWN CONSTRUCTION. Which member of the
// published set a cell is exercising is decided by WHAT THIS PACKAGE DID TO THE STORE, never by asking a
// product function afterwards.
package recordfaultreaders

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE; never the product's door.
)

// =====================================================================================================
// THE READER AXIS — CONTRACT.md §1. This table is the GRADED set; G-RFR-a enumerates the set cmd/scd
// ACTUALLY HAS and compares. A name added here and nowhere else is the census agreeing with the code.
// =====================================================================================================

// rfrReader is one function in cmd/scd that READS `recordFault` and composes operator-visible text around
// it. `fn` is the function name as it appears in cmd/scd — a CENSUS KEY read by G-RFR-a, not prose, so
// renaming the product function reds that arm rather than silently dropping a row.
type rfrReader struct {
	fn string
	// surfaces are the wire paths through which this reader's composed text is observable end to end.
	// TWO of them, deliberately: if the sentence were one handler's rather than the READER's, the two would
	// not agree, and G-RFR-b would be measuring a property of /v1/transparency instead of a property of
	// recordBacked.
	surfaces []string
}

var rfrReaders = []rfrReader{
	{
		// cmd/scd/main.go:296 — the wrapper that refuses the two record-serving surfaces and the three verbs
		// while `recordFault` is set. It is 24REC-P12's subject: it READS the state and never publishes one,
		// so every enumeration in the 24REC arc (all of them keyed on `publishRecordFault`) walks past it.
		fn:       "recordBacked",
		surfaces: []string{"/v1/transparency", "/v1/worthalook"},
	},
}

// =====================================================================================================
// THE MEMBER AXIS — the published set, constructed here (CONTRACT.md §3).
// =====================================================================================================

// rfrMember is one member of the set that reaches `recordFault`. `finding` is THIS PACKAGE'S ground truth,
// not a product verdict: it is true iff the damage below leaves every cell the reader must scan READABLE,
// so that the appliance genuinely reads the record and rejects it.
type rfrMember struct {
	name    string
	finding bool
	// dropTriggers is needed only for statements against `record` itself; `record_anchor` carries no
	// append-only trigger (services/knowledge/store.go:311) and needs no DDL at all.
	dropTriggers bool
	damage       []string
}

var rfrMembers = []rfrMember{
	{
		// A VERDICT, AND THE MINIMAL-VARIABLE ONE. It is the SAME CELL and the SAME STATEMENT SHAPE as the
		// third state below — `record_anchor.count`, one UPDATE, no DDL — differing only in the VALUE
		// written. An integer the reader can scan and disbelieve is a VERDICT; text it cannot scan at all is
		// the third state. One cell, two values, and the whole of what separates a finding from a failure to
		// read. Every constant in the 24REC arc was written for this member, and for it they are all true.
		name:    "A VERDICT — the anchor's count was moved to 99, and every cell the verifier scans is readable",
		finding: true,
		damage:  []string{`UPDATE record_anchor SET count = 99 WHERE id = 0`},
	},
	{
		// A SECOND VERDICT, REACHED DOWN THE OTHER LIMB. The anchor above is intact here and the damage is to
		// `record` itself, behind the append-only triggers — so a constant that happens to be true of the
		// anchor limb alone is not true of the set. TWO verdict members are also what lets §4's
		// vocabulary-bites control be honest across them rather than calibrated to one sentence.
		name:         "A VERDICT — the newest row was deleted, and every cell the verifier scans is readable",
		finding:      true,
		dropTriggers: true,
		damage:       []string{`DELETE FROM record WHERE seq = (SELECT MAX(seq) FROM record)`},
	},
	{
		// 24REC-P11's THIRD STATE, and the cheapest reach the product's own comment names
		// (services/knowledge/record_chain.go:527, :698): `record_anchor.count` is a plain INTEGER cell, so
		// affinity accepts a text value and the READER cannot scan it. ONE statement, NO DDL, no key, no
		// live box, NO ADVERSARY MODEL — RULING-H1-SCOPE clause (b) by name. The appliance learns nothing
		// about the trail, and says so through `err` — while the reader's constants say otherwise.
		name:    "THE THIRD STATE — a cell the reader must scan is unreadable, so nothing was learned",
		finding: false,
		damage:  []string{`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`},
	},
}

// =====================================================================================================
// THE FINDING VOCABULARY — CONTRACT.md §4. A closed list of phrases that assert a COMPLETED CHECK WITH A
// BAD ANSWER, or damage found. It is applied ONLY to the mechanically isolated common part of two
// responses, and it must BITE (G-RFR-b's own control) or it certifies nothing.
//
// ⚠️ `unattested` is deliberately NOT here. It means "not attested", which is true of every member
// including a record nobody managed to read — CONTRACT.md §2. So is every REMEDY word: what a record fault
// should COST is 24REC-Q1, the OPERATOR's question, and this unit does not answer it.
// =====================================================================================================

var rfrFindingWords = []string{
	"does not verify",
	"do not verify",
	"no longer verifies",
	"walked",
	"tamper",
	"edited",
	"moved behind",
	"forged",
	"fabricated",
}

func rfrFindingHits(s string) []string {
	low := strings.ToLower(s)
	var hits []string
	for _, w := range rfrFindingWords {
		if strings.Contains(low, w) {
			hits = append(hits, w)
		}
	}
	return hits
}

// =====================================================================================================
// THE BOX — built and driven END TO END. cmd/scd is `package main` and cannot be imported (CONTRACT.md
// §7), and a claim about what the operator READS is a claim about the shipped binary or it is nothing.
// =====================================================================================================

var (
	buildOnce sync.Once
	builtBin  string
	buildOut  string
	buildErr  error
)

// rfrBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour
// (cmd/scd/verbs_gate.go), and this unit's whole subject is the sentence the operator's own client receives
// from the thing that ships.
func rfrBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "rfr-bin-")
		if err != nil {
			buildErr = err
			return
		}
		bin := filepath.Join(dir, "scd")
		cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
		cmd.Dir = repoRoot(t)
		out, berr := cmd.CombinedOutput()
		builtBin, buildOut, buildErr = bin, string(out), berr
	})
	if buildErr != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// rfrSeed writes n genuine rows THROUGH THE PRODUCT'S OWN WRITER and asserts the result attests BEFORE
// anything is done to it. Hand-seeded rows would let a broken seed masquerade as a tamper, and a setup that
// starts broken has measured nothing (CONTRACT.md §3).
func rfrSeed(t *testing.T, storePath string, rows int) {
	t.Helper()
	s, err := knowledge.Open(storePath)
	if err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: opening the store to seed it: %v", err)
	}
	for i := 0; i < rows; i++ {
		if aerr := s.Append(context.Background(), rfrEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-readers INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-readers INCONCLUSIVE: the record does not attest BEFORE anything was done to\n"+
			"it (%v). Every cell is read against this.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: closing the seeded store: %v", cerr)
	}
}

// rfrDamage is the attacker's door and the other half of the ground truth: a SECOND connection to the store
// FILE, with the box stopped. It asserts every statement was accepted and affected at least one row — a
// tamper that did not apply is a mutation that mutates nothing and reports success (docs/04 #3).
func rfrDamage(t *testing.T, storePath string, m rfrMember) {
	t.Helper()
	if len(m.damage) == 0 {
		return
	}
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: opening the store file directly: %v", err)
	}
	defer func() { _ = raw.Close() }()

	if m.dropTriggers {
		var triggers int
		if qerr := raw.QueryRow(
			`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&triggers); qerr != nil {
			t.Fatalf("record-fault-readers INCONCLUSIVE: counting the record's triggers: %v", qerr)
		}
		if triggers == 0 {
			t.Fatal("record-fault-readers INCONCLUSIVE: the `record` table carries NO triggers, so the statement\n" +
				"below would be an ordinary write and this member would not be the member it names.\n" +
				"gates/L2.2 G-L2.2g owns that property.")
		}
		for _, trg := range []string{"record_no_delete", "record_no_update"} {
			if _, derr := raw.Exec("DROP TRIGGER IF EXISTS " + trg); derr != nil {
				t.Fatalf("record-fault-readers INCONCLUSIVE: dropping %s: %v", trg, derr)
			}
		}
	}
	for _, q := range m.damage {
		res, xerr := raw.Exec(q)
		if xerr != nil {
			t.Fatalf("record-fault-readers INCONCLUSIVE: the damage %q was REFUSED (%v). A cell that damaged\n"+
				"nothing must never read as a cell that found nothing wrong.", q, xerr)
		}
		if n, aerr := res.RowsAffected(); aerr == nil && n == 0 {
			t.Fatalf("record-fault-readers INCONCLUSIVE: the damage %q affected ZERO rows — it did not apply,\n"+
				"so this cell's ground truth is FALSE.", q)
		}
	}
}

// rfrBox seeds a store, applies m's damage with the box STOPPED, then COLD BOOTS the shipped binary over it
// — which is where cmd/scd/main.go:530 attests the store it is about to serve. Returns the wire base and
// the operator's token.
//
// ⚠️ It is a cold boot on a QUIESCENT file and not a live tamper, deliberately: RULING-H1-SCOPE (b) is about
// what an operator meets in ordinary operation, and a race would make every cell's ground truth a timing
// claim (REVIEW-r85's law: a green from a timing-dependent arm is a green about the timing).
func rfrBox(t *testing.T, m rfrMember) (base, token string) {
	t.Helper()
	bin := rfrBinary(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: making the run dir: %v", err)
	}
	storePath := filepath.Join(runDir, "store.db")

	rfrSeed(t, storePath, 3)
	rfrDamage(t, storePath, m)

	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = repoRoot(t)
	logPath := filepath.Join(dir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: creating the daemon log: %v", err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: starting the shipped binary: %v", serr)
	}
	// REAP IT. An unwaited child that exits becomes a zombie; record-wiring's harness paid for that once.
	go func() { _ = cmd.Wait() }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = logf.Close()
	})

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		k, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(k) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
		}
		time.Sleep(150 * time.Millisecond)
	}
	b, _ := os.ReadFile(logPath)
	t.Fatalf("record-fault-readers INCONCLUSIVE: the shipped binary did not publish a wire within 30s for\n"+
		"member %q. Nothing below is a statement about what an operator reads.\n--- scd log ---\n%s", m.name, b)
	return "", ""
}

// rfrGet drives one surface and returns the status and the WHOLE body — the body is the measurement, so it
// is never parsed, never trimmed and never truncated.
func rfrGet(t *testing.T, base, token, path string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: GET %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, rerr := io.ReadAll(resp.Body)
	if rerr != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: reading %s's body: %v", path, rerr)
	}
	return resp.StatusCode, string(body)
}

// =====================================================================================================
// ISOLATING THE READER'S OWN CONSTANTS — CONTRACT.md §4 step 2.
//
// The response is `PREFIX + <the published fault> + SUFFIX`, where PREFIX and SUFFIX are the reader's
// per-call-site CONSTANTS and the fault travels with its member. So the constants are exactly the longest
// common prefix and longest common suffix of two responses that differ only in which member was installed.
// This is why the arm drives TWO members and compares, rather than reading either one on its own: nothing
// here needs to know what the reader's text says, only which part of it cannot vary.
// =====================================================================================================

func rfrCommonPrefix(a, b string) string {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]
}

func rfrCommonSuffix(a, b string) string {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[len(a)-1-i] == b[len(b)-1-i] {
		i++
	}
	return a[len(a)-i:]
}

// rfrSplit returns the two responses' shared constants and the part of `a` that is a's alone. The overlap
// guard matters: for two responses that are nearly identical, prefix and suffix would otherwise both claim
// the same bytes and the "differing" part would come out empty and negative-length.
func rfrSplit(a, b string) (prefix, suffix, aOnly string) {
	prefix = rfrCommonPrefix(a, b)
	suffix = rfrCommonSuffix(a, b)
	shortest := len(a)
	if len(b) < shortest {
		shortest = len(b)
	}
	if len(prefix)+len(suffix) > shortest {
		suffix = suffix[len(prefix)+len(suffix)-shortest:]
	}
	return prefix, suffix, a[len(prefix) : len(a)-len(suffix)]
}

func rfrEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-readers INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
