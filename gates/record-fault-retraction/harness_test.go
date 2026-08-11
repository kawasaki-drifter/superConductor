//go:build gate

// Shared readers for gates/record-fault-retraction. NOT a gate file — the name does not match `g*_*.go`, so
// the mutant runner's enumeration does not read it as one (gates/record-wiring's convention).
//
// CONTRACT.md §3: the ground truth in this package is THIS PACKAGE'S OWN CONSTRUCTION. Which state the
// appliance is in is decided by what this package did to the store FILE, and whether the repair was a repair
// is decided by THE APPLIANCE ITSELF once it is made to ask again — never by a second opinion from the
// product's verifier, which would make the oracle exempt from the rule it enforces.
package recordfaultretraction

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
// THE ACT AXIS — CONTRACT.md §1, §4. `G-RTR-a` obtains the CLEARING SEAMS from cmd/scd and checks them
// against `seamFile` below; a seam this table does not name reds that arm.
// =====================================================================================================

// rtrAct is one act an operator could perform. `phrases` are matched, lower-cased and as substrings,
// against what the appliance actually SAID (never against source). A phrase set that misses reads as "this
// channel names no act", which is itself a failure of CONTRACT.md §1 — fail-safe, §4.
type rtrAct struct {
	name    string
	phrases []string
	// drivable: this unit can perform the act end to end. An act it cannot perform is neither credited nor
	// blamed, and the ceiling is CONTRACT.md §8.1.
	drivable bool
	// destructive: performing it destroys a mission that may have nothing wrong with it. Such an act can
	// never be the "at least one" CONTRACT.md §1 requires, whether or not it retracts.
	destructive bool
	// seamFile is the file holding the call site that would re-run the clearing writer for this act, "" if
	// no act reaches one. THE FINDING IS THAT `restore the record` HAS NONE.
	seamFile string
	// removesTheCause: performing this act is what puts the damaged cell back (CONTRACT.md §3). It is a
	// per-act FACT and it lives here, beside the other two, for the reason this arc keeps re-learning:
	// `G-RTR-b`'s failure message used to assert "with the cause of the fault removed" over EVERY channel,
	// including channels whose named acts do not include the restore — a per-call-site CONSTANT asserted
	// over a set whose members disagree, which is `H-b88-1`'s law and `24REC-P12`'s finding, committed by
	// the failure message of the arm that grades the next instance of it. THE BUILDER CAUGHT IT
	// (`REPORT-24REC-P13` HOLE 4) and could not fix it, because this file is `gates/`. Changing a
	// diagnostic changes no verdict; the fix is recorded in `REVIEW-r91` §3.
	removesTheCause bool
}

var rtrActs = []rtrAct{
	{
		// The FIRST act the 503 names, and the only one an operator can perform against a running box
		// without destroying anything. It reaches NO clearing seam: `attestRecord` runs where a store
		// BECOMES the served store, and repairing the file underneath a serving process is not that.
		name:            "restore the record",
		phrases:         []string{"restore"},
		drivable:        true,
		seamFile:        "",
		removesTheCause: true,
	},
	{
		// The act the sentence does NOT name, and the one prover 120 measured working.
		name:     "restart the appliance",
		phrases:  []string{"restart", "reboot", "power-cycle", "power cycle"},
		drivable: true,
		seamFile: "main.go",
	},
	{
		// Named by both channels, destructive, and NOT DRIVEN here — CONTRACT.md §8.1. It needs the separate
		// ingestion program and a staging dir; what this unit asserts about it is only that it destroys the
		// mission, which is enough to disqualify it from being the "at least one".
		name:        "re-provision the mission",
		phrases:     []string{"re-provision", "reprovision", "provision the mission"},
		drivable:    false,
		destructive: true,
		seamFile:    "provision_ingest.go",
	},
}

func rtrActsNamedIn(text string) []rtrAct {
	low := strings.ToLower(text)
	var named []rtrAct
	for _, a := range rtrActs {
		for _, p := range a.phrases {
			if strings.Contains(low, p) {
				named = append(named, a)
				break
			}
		}
	}
	return named
}

// theSurface is where the retraction is observed. ONE surface, deliberately: retraction is a property of the
// STATE, and which surfaces the state costs is 24REC-Q1's radius question (CONTRACT.md §2). That the sentence
// is the READER's and not one handler's is gates/record-fault-readers G-RFR-b's control, already accepted.
const theSurface = "/v1/transparency"

// =====================================================================================================
// THE BOX — built and driven END TO END (CONTRACT.md §6).
// =====================================================================================================

var (
	buildOnce sync.Once
	builtBin  string
	buildOut  string
	buildErr  error
)

// rtrBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour
// (cmd/scd/verbs_gate.go), and this unit's subject is what an operator meets on the thing that ships.
func rtrBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "rtr-bin-")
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
		t.Fatalf("record-fault-retraction INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// rtrBox is one run directory with a seeded record. The daemon is started and stopped by the caller, so a
// RESTART is expressible: the same store, the same run dir, a second process.
type rtrBox struct {
	runDir    string
	storePath string
	logPath   string

	// anchorCount is the anchor's `count` cell AS THIS PACKAGE MEASURED IT BEFORE ANY DAMAGE. The repair
	// writes exactly this back, so "the cause is gone" is this package's own arithmetic (CONTRACT.md §3).
	anchorCount int64

	cmd   *exec.Cmd
	base  string
	token string
}

// rtrSeed writes n rows THROUGH THE PRODUCT'S OWN WRITER and asserts the record attests BEFORE anything is
// done to it; then captures the anchor cell. A setup that starts broken has measured nothing.
func rtrSeed(t *testing.T, rows int) *rtrBox {
	t.Helper()
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: making the run dir: %v", err)
	}
	b := &rtrBox{
		runDir:    runDir,
		storePath: filepath.Join(runDir, "store.db"),
		logPath:   filepath.Join(dir, "scd.log"),
	}

	s, err := knowledge.Open(b.storePath)
	if err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: opening the store to seed it: %v", err)
	}
	for i := 0; i < rows; i++ {
		if aerr := s.Append(context.Background(), rtrEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-retraction INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-retraction INCONCLUSIVE: the record does not attest BEFORE anything was done\n"+
			"to it (%v). Every cell in this unit is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	raw := rtrRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var typ string
	if qerr := raw.QueryRow(`SELECT count, typeof(count) FROM record_anchor WHERE id = 0`).
		Scan(&b.anchorCount, &typ); qerr != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: reading the anchor cell before the damage: %v", qerr)
	}
	if typ != "integer" {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: the anchor's count is %q before any damage, not an\n"+
			"integer. The third state below is manufactured by making that cell UNREADABLE, which is only\n"+
			"the third state if it was readable to begin with.", typ)
	}
	return b
}

func rtrRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: opening the store file directly: %v", err)
	}
	return raw
}

// rtrExec runs one raw statement against the store FILE and asserts it AFFECTED A ROW. A statement that
// changed nothing must never read as a state the appliance is in (docs/04 #3).
func rtrExec(t *testing.T, storePath, what, stmt string) {
	t.Helper()
	raw := rtrRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	res, err := raw.Exec(stmt)
	if err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: %s — the statement %q was REFUSED (%v). A statement\n"+
			"that did nothing must never read as an act that was performed.", what, stmt, err)
	}
	if n, aerr := res.RowsAffected(); aerr == nil && n == 0 {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: %s — the statement %q affected ZERO rows, so this\n"+
			"cell's ground truth is FALSE.", what, stmt)
	}
}

// rtrDamage is THE CAUSE (CONTRACT.md §3): one UPDATE, no DDL, no key, no adversary, which makes a cell the
// reader must scan unreadable — 24REC-P11's third state, the member for which the appliance establishes
// NOTHING about the trail and still prints a remedy.
func rtrDamage(t *testing.T, b *rtrBox) {
	t.Helper()
	rtrExec(t, b.storePath, "manufacturing the third state",
		`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`)
}

// rtrRestoreTheRecord IS THE FIRST ACT THE APPLIANCE'S OWN SENTENCE NAMES, performed the way an operator with
// no terminal would have to perform it: the damaged cell is put back to the value THIS PACKAGE measured
// before the damage, against the RUNNING box. Nothing else is touched.
func rtrRestoreTheRecord(t *testing.T, b *rtrBox) {
	t.Helper()
	rtrExec(t, b.storePath, "restoring the record",
		fmt.Sprintf(`UPDATE record_anchor SET count = %d WHERE id = 0`, b.anchorCount))

	raw := rtrRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var got int64
	var typ string
	if err := raw.QueryRow(`SELECT count, typeof(count) FROM record_anchor WHERE id = 0`).Scan(&got, &typ); err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: re-reading the anchor cell after the restore: %v", err)
	}
	if got != b.anchorCount || typ != "integer" {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: after the restore the anchor cell is (%v, %q) and the\n"+
			"pre-damage measurement was (%v, \"integer\"). The cause is NOT gone, so no act below is being\n"+
			"judged against a repaired record.", got, typ, b.anchorCount)
	}
}

// rtrStart boots the shipped binary over the box's run dir and waits for it to publish a wire. Called TWICE
// on the same box when the act under measurement is a restart.
func rtrStart(t *testing.T, b *rtrBox) {
	t.Helper()
	bin := rtrBinary(t)
	logf, err := os.OpenFile(b.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: opening the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", b.runDir)
	cmd.Dir = repoRoot(t)
	cmd.Stdout, cmd.Stderr = logf, logf
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: starting the shipped binary: %v", serr)
	}
	// REAP IT. An unwaited child that exits becomes a zombie; record-wiring's harness paid for that once.
	go func() { _ = cmd.Wait() }()
	b.cmd = cmd
	t.Cleanup(func() { rtrStop(b) })

	// The token is PER RUN, so both files are re-read on every boot (CONTRACT.md §6) — and they are read
	// only after they are non-empty, or a restart can be handed the previous run's token.
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(b.runDir, "address"))
		k, e2 := os.ReadFile(filepath.Join(b.runDir, "token"))
		if e1 == nil && e2 == nil && len(strings.TrimSpace(string(a))) > 0 && len(strings.TrimSpace(string(k))) > 0 {
			base, token := strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
			// A restart reuses the file names, so require the wire to actually answer before returning:
			// otherwise the first GET after a restart can race the listener and read as a refusal.
			if code, _ := rtrTry(base, token, theSurface); code != 0 {
				b.base, b.token = base, token
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("record-fault-retraction INCONCLUSIVE: the shipped binary did not answer within 30s.\n"+
		"--- scd log ---\n%s", rtrLog(b))
}

func rtrStop(b *rtrBox) {
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
	}
	b.cmd = nil
}

// rtrRestart IS THE ACT THE SENTENCE DOES NOT NAME: the same box, the same store, a second process.
func rtrRestart(t *testing.T, b *rtrBox) {
	t.Helper()
	rtrStop(b)
	// Let the old listener's socket go before the new process claims a port.
	time.Sleep(300 * time.Millisecond)
	rtrStart(t, b)
}

func rtrLog(b *rtrBox) string {
	out, _ := os.ReadFile(b.logPath)
	return string(out)
}

// rtrTry is one GET that never fails the test — used while waiting for a wire. code 0 means "no answer".
func rtrTry(base, token, path string) (int, string) {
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

// rtrGet drives the surface once and returns the status and the WHOLE body — the body is the measurement, so
// it is never parsed, never trimmed and never truncated.
func rtrGet(t *testing.T, b *rtrBox, path string) (int, string) {
	t.Helper()
	code, body := rtrTry(b.base, b.token, path)
	if code == 0 {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: GET %s got no answer at all.\n--- scd log ---\n%s",
			path, rtrLog(b))
	}
	return code, body
}

// rtrPollFor re-drives the surface until it answers `want` or the window closes. ⭐ IT POLLS, DELIBERATELY:
// the claim under test is *this act ends the state*, not *this act ends the state within one round trip*. An
// appliance that re-asks the question a second later has retracted, and an arm that read once would call
// that a failure and be wrong about it.
func rtrPollFor(t *testing.T, b *rtrBox, path string, want int, window time.Duration) (int, string) {
	t.Helper()
	deadline := time.Now().Add(window)
	code, body := rtrGet(t, b, path)
	for time.Now().Before(deadline) {
		if code == want {
			return code, body
		}
		time.Sleep(250 * time.Millisecond)
		code, body = rtrGet(t, b, path)
	}
	return code, body
}

func rtrEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-retraction INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
