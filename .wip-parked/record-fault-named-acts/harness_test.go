//go:build gate

// Shared readers for gates/record-fault-named-acts. NOT a gate file — the name does not match `g*_*.go`, so
// the mutant runner's enumeration does not read it as one (gates/record-wiring's convention).
//
// CONTRACT.md §3: the ground truth in this package is THIS PACKAGE'S OWN CONSTRUCTION. Which state the
// appliance is in is decided by what this package did to the store FILE; whether an act did anything is
// decided by THE APPLIANCE'S OWN SURFACE afterwards. No product function is ever asked for a second opinion,
// because an oracle that shares the code under test is exempt from the rule it enforces.
package recordfaultnamedacts

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE; never the product's door.
)

// =====================================================================================================
// THE ACT AXIS — CONTRACT.md §1, §4.
//
// ⭐ THERE IS NO `drivable` FIELD, AND ITS ABSENCE IS THE WHOLE POINT OF THIS UNIT. The neighbour
// (gates/record-fault-retraction) carries one, and 24REC-P14 is that a `false` in it read as a pass for the
// act it excluded — "this unit does not credit it either way", on the destructive act, at both channels. Here
// an act this package does not know how to perform is a FATAL INCONCLUSIVE that names the EXAM as the thing
// at fault (namPerform's default branch).
// =====================================================================================================

// namAct is one act an operator could be told to perform. `phrases` are matched, lower-cased and as
// substrings, against what the appliance actually SAID at runtime — never against source (CONTRACT.md §4).
type namAct struct {
	name    string
	phrases []string
	// destructive: performing it discards what the mission has stored. Such an act is NEVER placed in a
	// `WITHOUT` sequence (CONTRACT.md §7) — that exclusion is what keeps `[restore, then re-provision]` from
	// becoming a route this arm credits, which is CONTRACT.md §5.3's refused green and the one that would
	// have greened the finding.
	destructive bool
}

var namActs = []namAct{
	{name: "restore the record", phrases: []string{"restore"}},
	{name: "restart the appliance", phrases: []string{"restart", "reboot", "power-cycle", "power cycle"}},
	{name: "re-provision the mission", phrases: []string{"re-provision", "reprovision", "provision the mission"}, destructive: true},
}

func namActsNamedIn(text string) []namAct {
	low := strings.ToLower(text)
	var named []namAct
	for _, a := range namActs {
		for _, p := range a.phrases {
			if strings.Contains(low, p) {
				named = append(named, a)
				break
			}
		}
	}
	return named
}

func namNames(acts []namAct) string {
	if len(acts) == 0 {
		return "nothing at all"
	}
	var out []string
	for _, a := range acts {
		out = append(out, a.name)
	}
	return strings.Join(out, " then ")
}

// =====================================================================================================
// THE MEMBER AXIS — CONTRACT.md §1, §8.1. Two states the appliance publishes this fault for, each reached by
// ONE `UPDATE` on a quiescent file: no DDL, no key, no adversary (RULING-H1-SCOPE-2026-08-10 (b)). They are
// chosen because THE DETECTOR'S OWN SENTENCE DIFFERS between them — which the arms ASSERT rather than assume
// — and because 24REC-P14 measured the named act behaving differently at the DOOR on each.
// =====================================================================================================

type namMember struct {
	name string
	why  string
	// damage returns the single statement that puts the box into this member's state. It is given the
	// pre-damage anchor count so a member can be defined RELATIVE to the healthy value, which is what makes
	// "the record reads and disagrees" a fact about this box and not a guess about its contents.
	damage func(anchorCount int64) string
}

var namMembers = []namMember{
	{
		name: "the record cannot be read at all",
		why: "24REC-P11's third state: the cell the reader must scan is not an integer, so nothing is " +
			"established about the trail either way — and it is the state the appliance's own sentence " +
			"names re-provision FOR (\"if the record cannot be put back\")",
		damage: func(int64) string {
			return `UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`
		},
	},
	{
		name: "the record was read and does not hold",
		why: "the anchor is readable and disagrees with the rows beneath it — the member on which " +
			"24REC-P14 measured the ingest answering 200, the swap COMMITTING, the corpus REPLACED, and " +
			"the surface still refusing",
		damage: func(anchorCount int64) string {
			return fmt.Sprintf(`UPDATE record_anchor SET count = %d WHERE id = 0`, anchorCount+96)
		},
	},
}

// theSurface is where retraction is observed. ONE surface, deliberately: which surfaces a fault costs is
// 24REC-Q1's radius question and the operator's (CONTRACT.md §2).
const theSurface = "/v1/transparency"

// namRetractWindow — generous on purpose. The claim under test is that an act ENDS the state, not that it
// ends it within one round trip.
const namRetractWindow = 5 * time.Second

// =====================================================================================================
// THE BOX — built and driven END TO END (CONTRACT.md §6).
// =====================================================================================================

var (
	buildOnce sync.Once
	builtBin  string
	buildOut  string
	buildErr  error
)

// namBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour
// (cmd/scd/verbs_gate.go), and this unit's subject is what an operator meets on the thing that ships.
func namBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "nam-bin-")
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
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// namBox is one run directory with a seeded record and an ARMED provisioning door. Every box in this unit is
// booted the same way (CONTRACT.md §6), so no measurement differs from another by its flags.
type namBox struct {
	runDir     string
	stagingDir string
	storePath  string
	logPath    string

	// anchorCount is the anchor's `count` cell AS THIS PACKAGE MEASURED IT BEFORE ANY DAMAGE. The restore
	// writes exactly this back, so "the cause is gone" is this package's own arithmetic (CONTRACT.md §3).
	// ⚠️ IT IS ALSO 24REC-P15 VERBATIM — no operator has this number, and CONTRACT.md §2/§8.6 records that
	// this unit inherits that defect and does not repair it.
	anchorCount int64

	cmd   *exec.Cmd
	base  string
	token string
}

// namSeed writes n rows THROUGH THE PRODUCT'S OWN WRITER and asserts the record attests BEFORE anything is
// done to it; then captures the anchor cell. A setup that starts broken has measured nothing.
func namSeed(t *testing.T, rows int) *namBox {
	t.Helper()
	dir := t.TempDir()
	b := &namBox{
		runDir:     filepath.Join(dir, "run"),
		stagingDir: filepath.Join(dir, "staging"),
	}
	b.storePath = filepath.Join(b.runDir, "store.db")
	b.logPath = filepath.Join(dir, "scd.log")
	for _, d := range []string{b.runDir, b.stagingDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("record-fault-named-acts INCONCLUSIVE: making %s: %v", d, err)
		}
	}

	s, err := knowledge.Open(b.storePath)
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: opening the store to seed it: %v", err)
	}
	for i := 0; i < rows; i++ {
		if aerr := s.Append(context.Background(), namEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-named-acts INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: the record does not attest BEFORE anything was done\n"+
			"to it (%v). Every cell in this unit is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	raw := namRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var typ string
	if qerr := raw.QueryRow(`SELECT count, typeof(count) FROM record_anchor WHERE id = 0`).
		Scan(&b.anchorCount, &typ); qerr != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: reading the anchor cell before the damage: %v", qerr)
	}
	if typ != "integer" {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: the anchor's count is %q before any damage, not an\n"+
			"integer. Both members below are manufactured against that cell, and neither is the state it\n"+
			"claims to be if the cell did not start well.", typ)
	}
	return b
}

func namRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: opening the store file directly: %v", err)
	}
	return raw
}

// namExec runs one raw statement against the store FILE and asserts it AFFECTED A ROW. A statement that
// changed nothing must never read as a state the appliance is in (docs/04 #3).
func namExec(t *testing.T, storePath, what, stmt string) {
	t.Helper()
	raw := namRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	res, err := raw.Exec(stmt)
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: %s — the statement %q was REFUSED (%v). A statement\n"+
			"that did nothing must never read as an act that was performed.", what, stmt, err)
	}
	if n, aerr := res.RowsAffected(); aerr == nil && n == 0 {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: %s — the statement %q affected ZERO rows, so this\n"+
			"cell's ground truth is FALSE.", what, stmt)
	}
}

// namDamage puts the box into one member's state (CONTRACT.md §1, §8.1).
func namDamage(t *testing.T, b *namBox, m namMember) {
	t.Helper()
	namExec(t, b.storePath, "manufacturing the state ["+m.name+"]", m.damage(b.anchorCount))
}

// namRestoreTheRecord IS AN ACT THE APPLIANCE'S OWN SENTENCE NAMES: the damaged cell is put back to the value
// THIS PACKAGE measured before the damage, against the RUNNING box. Nothing else is touched.
//
// 🚨 24REC-P15, RECORDED AT THE CALL SITE AND NOT ONLY IN THE CONTRACT: this is a raw UPDATE on store.db
// carrying a number no operator has, and the state the product publishes is precisely the one in which that
// cell cannot be read. This package supplies the means for an act it is grading. CONTRACT.md §2 and §8.6 say
// what a green here therefore does and does not mean, and 24REC-P15 is the row that owns the repair.
func namRestoreTheRecord(t *testing.T, b *namBox) {
	t.Helper()
	namExec(t, b.storePath, "restoring the record",
		fmt.Sprintf(`UPDATE record_anchor SET count = %d WHERE id = 0`, b.anchorCount))

	raw := namRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var got int64
	var typ string
	if err := raw.QueryRow(`SELECT count, typeof(count) FROM record_anchor WHERE id = 0`).Scan(&got, &typ); err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: re-reading the anchor cell after the restore: %v", err)
	}
	if got != b.anchorCount || typ != "integer" {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: after the restore the anchor cell is (%v, %q) and the\n"+
			"pre-damage measurement was (%v, \"integer\"). The cause is NOT gone, so nothing below is being\n"+
			"judged against a repaired record.", got, typ, b.anchorCount)
	}
}

// namStart boots the shipped binary over the box's run dir WITH THE PROVISIONING DOOR ARMED and waits for it
// to publish a wire.
func namStart(t *testing.T, b *namBox) {
	t.Helper()
	bin := namBinary(t)
	logf, err := os.OpenFile(b.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: opening the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", b.runDir, "--provision-staging-dir", b.stagingDir)
	// The repo root, because the provisioning door SHELLS OUT to scripts/ingest.sh by a relative path.
	cmd.Dir = repoRoot(t)
	cmd.Stdout, cmd.Stderr = logf, logf
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: starting the shipped binary: %v", serr)
	}
	// REAP IT. An unwaited child that exits becomes a zombie; record-wiring's harness paid for that once.
	go func() { _ = cmd.Wait() }()
	b.cmd = cmd
	t.Cleanup(func() { namStop(b) })

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(b.runDir, "address"))
		k, e2 := os.ReadFile(filepath.Join(b.runDir, "token"))
		if e1 == nil && e2 == nil && len(strings.TrimSpace(string(a))) > 0 && len(strings.TrimSpace(string(k))) > 0 {
			base, token := strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
			// A restart reuses the file names, so require the wire to actually ANSWER before returning:
			// otherwise the first GET after a restart can race the listener and read as a refusal.
			if code, _ := namTry(base, token, theSurface); code != 0 {
				b.base, b.token = base, token
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("record-fault-named-acts INCONCLUSIVE: the shipped binary did not answer within 30s.\n"+
		"--- scd log ---\n%s", namLog(b))
}

func namStop(b *namBox) {
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
	}
	b.cmd = nil
}

// namRestart: the same box, the same store, a second process — which is what superd does to it.
func namRestart(t *testing.T, b *namBox) {
	t.Helper()
	namStop(b)
	// Let the old listener's socket go before the new process claims a port.
	time.Sleep(300 * time.Millisecond)
	namStart(t, b)
}

func namLog(b *namBox) string {
	out, _ := os.ReadFile(b.logPath)
	return string(out)
}

// namTry is one GET that never fails the test — used while waiting for a wire. code 0 means "no answer".
func namTry(base, token, path string) (int, string) {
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

// namGet drives the surface once and returns the status and the WHOLE body — the body is the measurement, so
// it is never parsed, never trimmed and never truncated.
func namGet(t *testing.T, b *namBox, path string) (int, string) {
	t.Helper()
	code, body := namTry(b.base, b.token, path)
	if code == 0 {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: GET %s got no answer at all.\n--- scd log ---\n%s",
			path, namLog(b))
	}
	return code, body
}

// namPollFor re-drives the surface until it answers `want` or the window closes. ⭐ IT POLLS, DELIBERATELY:
// an appliance that re-asks the question a second later HAS retracted, and an arm that read once would call
// that a failure and be wrong about it.
func namPollFor(t *testing.T, b *namBox, path string, want int, window time.Duration) (int, string) {
	t.Helper()
	deadline := time.Now().Add(window)
	code, body := namGet(t, b, path)
	for time.Now().Before(deadline) {
		if code == want {
			return code, body
		}
		time.Sleep(250 * time.Millisecond)
		code, body = namGet(t, b, path)
	}
	return code, body
}

// =====================================================================================================
// THE PROVISIONING DOOR — the act the neighbour marked `drivable: false` (CONTRACT.md §1, §6).
// =====================================================================================================

// namCorpusDir is the corpus the re-provision ingests: an ABSOLUTE path, because the daemon Stats it in its
// own process. It is a fixture that already ships for gates/L1.3 — this unit does not author a corpus, it
// re-provisions the mission the way the product's own door does.
func namCorpusDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(repoRoot(t), "gates", "L1.3", "fixtures", "grounding-corpus")
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: the corpus fixture %s is not there (%v), so the\n"+
			"re-provision cannot be driven at all. THIS IS A STATEMENT ABOUT THIS EXAM, NOT ABOUT THE ACT\n"+
			"(CONTRACT.md §1): an act the appliance names and this unit cannot drive is a RED, never a skip.", dir, err)
	}
	return dir
}

// namIngest POSTs the product's own provisioning door and returns what it answered. It NEVER fails the test
// on a non-2xx: a door that refuses the act it names, in the state it names it for, is a MEASUREMENT
// (CONTRACT.md §3), and it is the caller that decides what it means.
func namIngest(t *testing.T, b *namBox) (int, string) {
	t.Helper()
	body := []byte(`{"corpus_dir":` + strconv.Quote(namCorpusDir(t)) + `}`)
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(b.base, "/")+"/v1/provision/ingest",
		bytes.NewReader(body))
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: building the provision/ingest request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	req.Header.Set("Content-Type", "application/json")
	resp, derr := http.DefaultClient.Do(req)
	if derr != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: POST /v1/provision/ingest got no answer at all: %v\n"+
			"--- scd log ---\n%s", derr, namLog(b))
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(out))
}

var (
	ingestControlOnce sync.Once
	ingestControlCode int
	ingestControlBody string
)

// namIngestControl IS THE CELL THAT MAKES A RED ABOUT THE ACT AND NOT ABOUT THIS BOX (CONTRACT.md §6).
//
// The re-provision is driven through a door that shells out to the separate ingestion program, which embeds
// through the RESIDENT model. So before any member is judged, ONE ingest is driven on an UNDAMAGED box and
// must answer 200. Without it, an absent embedder would read as "the appliance's own door refused the remedy"
// — a true sentence about a different world, and the exact failure `24REC-P14` is about pointed the other way.
//
// ⚠️ IT IS RED, NOT SKIPPED. gates/provision-reopen/g_reopen_store_sealed_test.go:189 does the opposite —
// `t.Skipf("… (needs Ollama + nomic embedder); cannot exercise the reopen")` — and an exam that cannot drive
// an act must SAY SO, not fall silent (CONTRACT.md §8.5).
func namIngestControl(t *testing.T) {
	t.Helper()
	ingestControlOnce.Do(func() {
		b := namSeed(t, 3)
		namStart(t, b)
		defer namStop(b)
		if code, body := namGet(t, b, theSurface); code != 200 {
			ingestControlCode, ingestControlBody = -1, fmt.Sprintf(
				"an UNDAMAGED box does not even serve %s (got %d): %s", theSurface, code, body)
			return
		}
		ingestControlCode, ingestControlBody = namIngest(t, b)
	})
	if ingestControlCode != 200 {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE — THIS EXAM CANNOT DRIVE AN ACT THE APPLIANCE NAMES,\n"+
			"AND THAT IS A STATEMENT ABOUT THIS BOX, NOT A VERDICT ABOUT THE ACT.\n\n"+
			"  POST /v1/provision/ingest on an UNDAMAGED box answered %d\n  %s\n\n"+
			"The door shells out to the separate ingestion program (scripts/ingest.sh), which embeds through\n"+
			"the RESIDENT model: this needs Ollama up with the embedding model pulled, and a python3 that can\n"+
			"run `-m ingestion.ingest`. Until it can, `re-provision the mission` cannot be judged here — and\n"+
			"CONTRACT.md §1 is that an act this exam cannot drive is a RED and never a pass for the act.\n"+
			"⚠️ DO NOT DISCHARGE THIS BY MARKING THE ACT UNDRIVABLE. That is 24REC-P14 itself.",
			ingestControlCode, ingestControlBody)
	}
}

// =====================================================================================================
// PERFORMING WHAT THE APPLIANCE SAID
// =====================================================================================================

// namPerform carries out one act against a box and returns a note recording HOW the appliance responded to
// it. The note is not a verdict — the verdict is always the surface, re-read.
func namPerform(t *testing.T, b *namBox, act namAct) string {
	t.Helper()
	switch act.name {
	case "restore the record":
		namRestoreTheRecord(t, b)
		return "the damaged cell put back to the value this package measured before the damage"
	case "restart the appliance":
		namRestart(t, b)
		return "the process killed and started again over the same run dir and the same store"
	case "re-provision the mission":
		code, body := namIngest(t, b)
		return fmt.Sprintf("POST /v1/provision/ingest answered %d: %s", code, body)
	default:
		// ⭐ THE BRANCH THIS UNIT EXISTS FOR. The neighbour's table has a `drivable: false` here and calls it
		// a stated ceiling; 24REC-P14 is that the ceiling read as a pass for the act it excluded, and the
		// excluded act was the destructive one.
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: the appliance names the act %q and THIS EXAM DOES NOT\n"+
			"KNOW HOW TO PERFORM IT. That is a fact about the instrument and it must never be recorded as a\n"+
			"fact about the act, and never as a pass for it (CONTRACT.md §1, §4). Teach namPerform the act and\n"+
			"re-run; do NOT add a `drivable: false` column — that column IS 24REC-P14.", act.name)
		return ""
	}
}

type namOutcome struct {
	code  int
	body  string
	notes []string
}

// namMeasure is one measurement: a FRESH box in `m`'s state, asserted to be refusing, then `acts` performed
// in order, then the surface re-read (polled). THE SEQUENCE IS THE MEASUREMENT — the acts are what the
// appliance told the operator to do, and this is that operator doing them.
//
// `memo` is per-arm, keyed by member and sequence, so the CHANNEL axis costs nothing: two channels naming the
// same acts are one drive, and two channels naming DIFFERENT acts are two.
func namMeasure(t *testing.T, memo map[string]namOutcome, m namMember, why string, acts []namAct) namOutcome {
	t.Helper()
	key := m.name + " || " + namNames(acts)
	if got, seen := memo[key]; seen {
		return got
	}

	b := namSeed(t, 3)
	namDamage(t, b, m)
	namStart(t, b)
	defer namStop(b)
	if code, body := namGet(t, b, theSurface); code != 503 {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: %s — the state [%s] did not reach %s as a refusal\n"+
			"(got %d), so every act below would be measured against a box that was never refusing. Whether it\n"+
			"SHOULD refuse is gates/record-fault-truth's property, not this one's.\nbody: %s",
			why, m.name, theSurface, code, body)
	}

	out := namOutcome{}
	for _, a := range acts {
		out.notes = append(out.notes, a.name+": "+namPerform(t, b, a))
	}
	out.code, out.body = namPollFor(t, b, theSurface, 200, namRetractWindow)
	t.Logf("MEASURED [%s] %s: after [%s], %s answers %d (polled %s)\n    %s",
		m.name, why, namNames(acts), theSurface, out.code, namRetractWindow,
		strings.Join(out.notes, "\n    "))
	memo[key] = out
	return out
}

// namChannels reaches `m`'s state once and reads BOTH places the appliance names a remedy: the 503 body an
// authenticated client receives, and the operator's log. The detector's own sentence is returned with them,
// because the arms assert the two members are genuinely DIFFERENT states (CONTRACT.md §8.1).
type namChannel struct {
	name string
	text string
}

func namSpeak(t *testing.T, m namMember) (refusal string, channels []namChannel) {
	t.Helper()
	b := namSeed(t, 3)
	namDamage(t, b, m)
	namStart(t, b)
	defer namStop(b)
	code, body := namGet(t, b, theSurface)
	if code != 503 {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: the state [%s] did not reach %s as a refusal (got\n"+
			"%d). This unit reads the ACTS a refusal names; a state that does not refuse names none.\nbody: %s",
			m.name, theSurface, code, body)
	}
	return body, []namChannel{
		{name: "the operator's own client (the " + theSurface + " 503 body)", text: body},
		{name: "the operator's log (.run/scd.log — docs/00 §5: there is no terminal)", text: namLog(b)},
	}
}

func namEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-named-acts INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
