//go:build gate

// Shared readers for gates/record-fault-destructive-route. NOT a gate file — the name does not match
// `g*_*.go`, so the mutant runner's enumeration does not read it as one (gates/record-wiring's convention).
//
// CONTRACT.md §3: the ground truth in this package is THIS PACKAGE'S OWN CONSTRUCTION. Which state the
// appliance is in is decided by what this package did to the store FILE, and whether the destructive act
// really happened is decided by WHAT THE APPLIANCE SERVES AT /v1/library BEFORE AND AFTER — never by a second
// opinion from the product's own verifier, which would make the oracle exempt from the rule it enforces.
package recordfaultdestructiveroute

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE; never the product's door.
)

// =====================================================================================================
// THE ACT VOCABULARY — CONTRACT.md §4. ONE bucket: the acts that COST THE MISSION.
//
// ⭐⭐ DELIBERATELY BROAD, AND THE OPPOSITE OF THE NEIGHBOUR'S DIRECTION. gates/record-fault-retraction §4
// declared over-matching safe under an EXISTENTIAL rule, and REVIEW-r91 measured that wrong (its §8.5).
// This unit's rule is UNIVERSAL over this bucket, so the implication inverts: a spurious match makes this
// arm demand MORE — that act must be driven and must arrive — which is a VISIBLE false RED a reviewer
// narrows. A MISS makes it demand nothing, which is an INVISIBLE false GREEN, and is this unit's failure
// mode (CONTRACT.md §8.2). The two lists must never be shared.
// =====================================================================================================

type drtAct struct {
	name    string
	phrases []string
}

var drtDestructiveActs = []drtAct{
	{
		name: "re-provision the mission",
		phrases: []string{
			"re-provision", "reprovision", "re provision", "provision the mission",
			"re-image", "reimage", "start the mission over", "start over",
			"discards what this mission has stored", "wipe", "erase the mission",
		},
	},
}

// drtDestructiveActsNamedIn reads the acts a channel NAMES out of what the appliance actually SAID. Never
// out of source: a grep cannot tell code from prose (24SPILL-P43), and cmd/scd's comments contain every
// sentence this unit is about.
func drtDestructiveActsNamedIn(text string) []drtAct {
	low := strings.ToLower(text)
	var named []drtAct
	for _, a := range drtDestructiveActs {
		for _, p := range a.phrases {
			if strings.Contains(low, p) {
				named = append(named, a)
				break
			}
		}
	}
	return named
}

// =====================================================================================================
// THE MEMBER AXIS — the published set, constructed here (CONTRACT.md §3). Shape and reasoning inherited
// from gates/record-fault-readers' own member table, which two acceptances have already run against.
// =====================================================================================================

// drtMember is one state that reaches `recordFault`. `readable` is THIS PACKAGE'S ground truth, not a
// product verdict: true iff the damage leaves every cell the reader must scan READABLE, so the appliance
// genuinely reads the record and rejects it.
type drtMember struct {
	name     string
	readable bool
	// dropTriggers is needed only for statements against `record` itself; `record_anchor` carries no
	// append-only trigger and needs no DDL at all.
	dropTriggers bool
	damage       []string
}

var drtMembers = []drtMember{
	{
		// A VERDICT, AND THE MINIMAL-VARIABLE ONE: the SAME CELL and the SAME STATEMENT SHAPE as the third
		// state below, differing only in the VALUE written. Prover 121 measured the destructive route RUN
		// on this member — ingest 200, the swap committed, the corpus replaced — and the surface still 503.
		name:     "A VERDICT — the anchor's count was moved to 99, and every cell the verifier scans is readable",
		readable: true,
		damage:   []string{`UPDATE record_anchor SET count = 99 WHERE id = 0`},
	},
	{
		// A SECOND VERDICT, DOWN THE OTHER LIMB — the damage is to `record` itself, behind the append-only
		// triggers, so a route that happens to arrive on the anchor limb alone is not credited for the set.
		name:         "A VERDICT — the newest row was deleted, and every cell the verifier scans is readable",
		readable:     true,
		dropTriggers: true,
		damage:       []string{`DELETE FROM record WHERE seq = (SELECT MAX(seq) FROM record)`},
	},
	{
		// 24REC-P11's THIRD STATE, and THE MEMBER THE DESTRUCTIVE ROUTE IS OFFERED FOR: the sentence's own
		// precondition is "if the record cannot be put back". ONE statement, NO DDL, no key, no live box,
		// NO ADVERSARY — RULING-H1-SCOPE clause (b) by name. Prover 121 measured the route REFUSED here,
		// at `carryRecord`'s first act: reading the record that cannot be read.
		name:     "THE THIRD STATE — a cell the reader must scan is unreadable, so nothing was learned",
		readable: false,
		damage:   []string{`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`},
	},
}

// theSurface is where retraction is observed. ONE surface, deliberately: which surfaces the state costs is
// 24REC-Q1's radius question and is not this unit's (CONTRACT.md §2).
const theSurface = "/v1/transparency"

// theCorpusSurface is where the DESTRUCTION is observed. `recordBacked` does not wrap it (cmd/scd/main.go),
// which is what makes the act's own effect readable on a box that is refusing everything else.
const theCorpusSurface = "/v1/library"

// =====================================================================================================
// THE BOX — built and driven END TO END (CONTRACT.md §6).
// =====================================================================================================

var (
	buildOnce sync.Once
	builtBin  string
	buildOut  string
	buildErr  error
)

// drtBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour
// (cmd/scd/verbs_gate.go), and this unit's subject is what an operator meets on the thing that ships.
func drtBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "drt-bin-")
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
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// drtBox is one run directory carrying A MISSION CORPUS and a seeded record, with provisioning ARMED.
type drtBox struct {
	dir        string
	runDir     string
	storePath  string
	stagingDir string
	logPath    string

	// anchorCount is the anchor's `count` cell as this package measured it BEFORE any damage.
	anchorCount int64

	cmd   *exec.Cmd
	base  string
	token string
}

// drtFixture resolves a corpus fixture inside this unit. The fixtures are THIS UNIT'S OWN — borrowing
// another unit's would make this arm's ground truth depend on a directory nobody here owns.
func drtFixture(t *testing.T, name string) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: %v", err)
	}
	dir := filepath.Join(wd, "fixtures", name)
	if fi, serr := os.Stat(dir); serr != nil || !fi.IsDir() {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: the corpus fixture %q is missing (%v).", dir, serr)
	}
	return dir
}

// drtIngestInto runs THE SEPARATE INGESTION PROGRAM directly, to give a box the corpus THIS MISSION HAS
// STORED before anything is done to it. It is the same seam the appliance itself shells out to, so a box
// this package could not provision is a box the destructive route could never have been driven against
// either — and it reports that as the INSTRUMENT's failure, not the appliance's.
func drtIngestInto(t *testing.T, corpusDir, storePath string) {
	t.Helper()
	cmd := exec.Command("/bin/bash", filepath.Join("scripts", "ingest.sh"), corpusDir, storePath)
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: the SEPARATE ingestion program could not\n"+
			"provision %q into %q: %v\n%s\n\n"+
			"⚠️ THIS IS THE INSTRUMENT, NOT THE APPLIANCE (CONTRACT.md §8.1). Driving the act this unit grades\n"+
			"needs python3, the ingestion/ package and A RESIDENT EMBEDDER. Without them nothing here can be\n"+
			"measured, and a SKIP would report success — which is refused (CONTRACT.md §5.3).",
			corpusDir, storePath, err, out)
	}
}

// drtSeed builds one box: the mission's own corpus, then `rows` records through the product's own writer,
// asserted to attest BEFORE anything is done to them. A setup that starts broken has measured nothing.
func drtSeed(t *testing.T, rows int) *drtBox {
	t.Helper()
	dir := t.TempDir()
	b := &drtBox{
		dir:        dir,
		runDir:     filepath.Join(dir, "run"),
		stagingDir: filepath.Join(dir, "staging"),
		logPath:    filepath.Join(dir, "scd.log"),
	}
	b.storePath = filepath.Join(b.runDir, "store.db")
	for _, d := range []string{b.runDir, b.stagingDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: making %s: %v", d, err)
		}
	}

	// THE MISSION'S OWN CORPUS FIRST. The ingestion program's schema is CREATE TABLE IF NOT EXISTS and its
	// writes are INSERTs, so the record seeded below lands in the same file beside it.
	drtIngestInto(t, drtFixture(t, "mission-corpus"), b.storePath)

	s, err := knowledge.Open(b.storePath)
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: opening the store to seed the record: %v", err)
	}
	for i := 0; i < rows; i++ {
		if aerr := s.Append(context.Background(), drtEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: the record does not attest BEFORE anything was\n"+
			"done to it (%v). Every cell in this unit is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	raw := drtRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var typ string
	if qerr := raw.QueryRow(`SELECT count, typeof(count) FROM record_anchor WHERE id = 0`).
		Scan(&b.anchorCount, &typ); qerr != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: reading the anchor cell before the damage: %v", qerr)
	}
	if typ != "integer" {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: the anchor's count is %q before any damage, not\n"+
			"an integer. The third state is manufactured by making that cell UNREADABLE, which is only the\n"+
			"third state if it was readable to begin with.", typ)
	}
	return b
}

func drtRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: opening the store file directly: %v", err)
	}
	return raw
}

// drtExec runs one raw statement against the store FILE and asserts it AFFECTED A ROW. A statement that
// changed nothing must never read as a state the appliance is in (docs/04 #3).
func drtExec(t *testing.T, storePath, what, stmt string) {
	t.Helper()
	raw := drtRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	res, err := raw.Exec(stmt)
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: %s — the statement %q was REFUSED (%v). A\n"+
			"statement that did nothing must never read as an act that was performed.", what, stmt, err)
	}
	if n, aerr := res.RowsAffected(); aerr == nil && n == 0 {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: %s — the statement %q affected ZERO rows, so\n"+
			"this cell's ground truth is FALSE.", what, stmt)
	}
}

// drtDamage is THE CAUSE (CONTRACT.md §3), and IT IS LEFT IN PLACE. Nothing in this unit puts it back before
// the destructive route is driven: the route is offered for a box whose record CANNOT be put back, and it
// claims to discard what the mission has stored rather than to repair it.
func drtDamage(t *testing.T, b *drtBox, m drtMember) {
	t.Helper()
	if m.dropTriggers {
		raw := drtRaw(t, b.storePath)
		var triggers int
		if qerr := raw.QueryRow(
			`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&triggers); qerr != nil {
			_ = raw.Close()
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: counting the record's triggers: %v", qerr)
		}
		if triggers == 0 {
			_ = raw.Close()
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: `record` carries NO append-only trigger, so\n"+
				"the member %q is not the state it claims to be — its damage is supposed to be a statement a\n"+
				"tamperer had to disarm a guard to make.", m.name)
		}
		var names []string
		rowsq, qerr := raw.Query(`SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`)
		if qerr != nil {
			_ = raw.Close()
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: listing the record's triggers: %v", qerr)
		}
		for rowsq.Next() {
			var n string
			if serr := rowsq.Scan(&n); serr != nil {
				_ = rowsq.Close()
				_ = raw.Close()
				t.Fatalf("record-fault-destructive-route INCONCLUSIVE: scanning a trigger name: %v", serr)
			}
			names = append(names, n)
		}
		_ = rowsq.Close()
		_ = raw.Close()
		// ⚠️ DDL, so RowsAffected is 0 BY DEFINITION and drtExec's "it changed something" assertion cannot be
		// the check here. The check is the count above and the count below: the guard was present, and after
		// the drops it is gone.
		for _, n := range names {
			raw2 := drtRaw(t, b.storePath)
			if _, derr := raw2.Exec(`DROP TRIGGER ` + n); derr != nil {
				_ = raw2.Close()
				t.Fatalf("record-fault-destructive-route INCONCLUSIVE: disarming the append-only trigger %q was\n"+
					"REFUSED (%v).", n, derr)
			}
			_ = raw2.Close()
		}
		raw3 := drtRaw(t, b.storePath)
		var left int
		if qerr := raw3.QueryRow(
			`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&left); qerr != nil {
			_ = raw3.Close()
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: re-counting the record's triggers: %v", qerr)
		}
		_ = raw3.Close()
		if left != 0 {
			t.Fatalf("record-fault-destructive-route INCONCLUSIVE: %d append-only trigger(s) SURVIVED the drop,\n"+
				"so the damage below may be refused and the member never reached.", left)
		}
	}
	for _, stmt := range m.damage {
		drtExec(t, b.storePath, "manufacturing "+m.name, stmt)
	}
}

// drtStart boots the shipped binary over the box's run dir WITH PROVISIONING ARMED, and waits for a wire.
func drtStart(t *testing.T, b *drtBox) {
	t.Helper()
	bin := drtBinary(t)
	logf, err := os.OpenFile(b.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: opening the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", b.runDir, "-provision-staging-dir", b.stagingDir)
	cmd.Dir = repoRoot(t)
	cmd.Stdout, cmd.Stderr = logf, logf
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: starting the shipped binary: %v", serr)
	}
	// REAP IT. An unwaited child that exits becomes a zombie.
	go func() { _ = cmd.Wait() }()
	b.cmd = cmd
	t.Cleanup(func() { drtStop(b) })

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(b.runDir, "address"))
		k, e2 := os.ReadFile(filepath.Join(b.runDir, "token"))
		if e1 == nil && e2 == nil && len(strings.TrimSpace(string(a))) > 0 && len(strings.TrimSpace(string(k))) > 0 {
			base, token := strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
			if code, _ := drtTry(base, token, theSurface); code != 0 {
				b.base, b.token = base, token
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("record-fault-destructive-route INCONCLUSIVE: the shipped binary did not answer within 30s.\n"+
		"--- scd log ---\n%s", drtLog(b))
}

func drtStop(b *drtBox) {
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
	}
	b.cmd = nil
}

func drtLog(b *drtBox) string {
	out, _ := os.ReadFile(b.logPath)
	return string(out)
}

// drtTry is one GET that never fails the test — used while waiting for a wire. code 0 means "no answer".
func drtTry(base, token, path string) (int, string) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return 0, ""
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, derr := http.DefaultClient.Do(req)
	if derr != nil {
		return 0, ""
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// drtGet drives a surface once and returns the status and the WHOLE body — the body is the measurement, so
// it is never parsed, never trimmed and never truncated.
func drtGet(t *testing.T, b *drtBox, path string) (int, string) {
	t.Helper()
	code, body := drtTry(b.base, b.token, path)
	if code == 0 {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: GET %s got no answer at all.\n--- scd log ---\n%s",
			path, drtLog(b))
	}
	return code, body
}

// drtPollFor re-drives a surface until it answers `want` or the window closes. ⭐ IT POLLS, DELIBERATELY: the
// claim under test is *this route ends the state*, not *it ends the state within one round trip*.
func drtPollFor(t *testing.T, b *drtBox, path string, want int, window time.Duration) (int, string) {
	t.Helper()
	deadline := time.Now().Add(window)
	code, body := drtGet(t, b, path)
	for time.Now().Before(deadline) {
		if code == want {
			return code, body
		}
		time.Sleep(250 * time.Millisecond)
		code, body = drtGet(t, b, path)
	}
	return code, body
}

// =====================================================================================================
// THE ACT — performed the only way an operator with no terminal could: ONE authenticated POST to the
// appliance's own provisioning route (CONTRACT.md §5.4). Never reopenStore, never attestRecord.
// =====================================================================================================

func drtReProvision(t *testing.T, b *drtBox, corpusDir string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: encoding the ingest request: %v", err)
	}
	req, rerr := http.NewRequest(http.MethodPost, strings.TrimRight(b.base, "/")+"/v1/provision/ingest",
		bytes.NewReader(body))
	if rerr != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: building the ingest request: %v", rerr)
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	req.Header.Set("Content-Type", "application/json")
	cl := &http.Client{Timeout: 5 * time.Minute}
	resp, derr := cl.Do(req)
	if derr != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: POST /v1/provision/ingest got no answer: %v\n"+
			"--- scd log ---\n%s", derr, drtLog(b))
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: POST /v1/provision/ingest answered 501 — this\n"+
			"box was booted with no staging dir, so the act this unit grades is not armed on it and nothing\n"+
			"below is a statement about the appliance (CONTRACT.md §6).\nbody: %s", out)
	}
	return resp.StatusCode, string(out)
}

// drtCorpus reads WHAT THE APPLIANCE SERVES as its corpus. The destruction is measured here and nowhere
// else: docs/04 #3 — an act that did nothing must never read as an act performed (CONTRACT.md §3).
func drtCorpus(t *testing.T, b *drtBox) string {
	t.Helper()
	code, body := drtGet(t, b, theCorpusSurface)
	if code != 200 {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: %s answered %d, so this unit cannot see whether\n"+
			"the destructive act destroyed anything. That surface is NOT recordBacked (CONTRACT.md §6) and a\n"+
			"box on which it refuses is not the box this unit was written against.\nbody: %s",
			theCorpusSurface, code, body)
	}
	return body
}

// =====================================================================================================
// THE CHANNEL, BY DIFFERENCE — CONTRACT.md §7.1. The fault channel is the set of lines the FAULTING box
// printed that a HEALTHY box did not. It assumes NO WORDING AT ALL, which is why it is admissible where
// gates/record-fault-retraction §8.5's two candidate narrowings were both refused.
// =====================================================================================================

var (
	drtTimestamp = regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}(\.\d+)? `)
	drtDigits    = regexp.MustCompile(`\d+`)
)

// drtNormaliseLog collapses everything that varies between two boots of the same binary: the log's own
// timestamp, this box's temp directory, and every run of digits (ports, sizes, durations, pids). What
// survives is what the daemon SAID.
func drtNormaliseLog(b *drtBox, raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = drtTimestamp.ReplaceAllString(line, "")
		line = strings.ReplaceAll(line, b.dir, "<box>")
		line = strings.ReplaceAll(line, repoRootPath, "<repo>")
		line = drtDigits.ReplaceAllString(line, "#")
		line = strings.ToLower(strings.TrimSpace(line))
		if line != "" {
			out = append(out, line)
		}
	}
	sort.Strings(out)
	return out
}

// drtDifferential is the set difference `got \ base`, as normalised lines.
func drtDifferential(got, base []string) []string {
	seen := map[string]bool{}
	for _, l := range base {
		seen[l] = true
	}
	var only []string
	for _, l := range got {
		if !seen[l] {
			only = append(only, l)
		}
	}
	return only
}

func drtEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRootPath is set by repoRoot on first use so drtNormaliseLog can collapse it without a *testing.T.
var repoRootPath string

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-destructive-route INCONCLUSIVE: %v", err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	repoRootPath = root
	return root
}
