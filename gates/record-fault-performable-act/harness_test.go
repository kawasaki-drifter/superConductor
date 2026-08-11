//go:build gate

// Shared readers for gates/record-fault-performable-act. NOT a gate file — the name does not match `g*_*.go`,
// so the mutant runner's enumeration does not read it as one (gates/record-wiring's convention).
//
// ⭐⭐ THE ONE RULE THIS FILE EXISTS TO OBEY (CONTRACT.md §3): THE EXAM MAY PERFORM AN ACT ONLY IF THE PRODUCT
// PROVIDES A MEANS TO PERFORM IT. There is exactly one writer to the store file below and it is THE DAMAGE.
// Nothing here puts a cell back, and nothing here carries a value across the damage — because the value the
// operator does not have is precisely what `24REC-P15` is about, and the unit one directory over supplied it
// in a helper whose own comment claimed it was doing the opposite.
//
// `G-PRF-d` enforces that by AST over this file. A contract sentence would not have.
package recordfaultperformableact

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

	_ "modernc.org/sqlite" // this gate's own tool for READING and DAMAGING the store FILE; never a repair.
)

const (
	// theSurface is where survival is observed. /v1/transparency serves Envelope.Body for every row and the
	// envelope ID beside it, so "the mission came back" is an observation of the mission's own content on the
	// wire — never this package's second opinion about a store it damaged (CONTRACT.md §4).
	theSurface = "/v1/transparency"

	// missionRows is the seeded trail. Five, because G-PRF-b removes two and the anchor must still be
	// covering more than what is left.
	missionRows = 5

	// canaryPrefix rides in the envelope ID, which /v1/transparency serves as plain JSON. The BODY is a
	// []byte and marshals to base64, so a canary hidden there would not be observable as printed text and the
	// arm would be grading its own encoding.
	canaryPrefix = "SC-24REC-P15-CANARY"

	// repairActMarker is the signature CONTRACT.md §5 freezes, already a product constant at
	// cmd/scd/repair.go:50. ⚠️ IT IS HOW AN ARM FINDS THE LINE AND NEVER HOW AN ARM GRADES IT (§5, and
	// `114`'s law): every arm here RUNS what it finds.
	repairActMarker = "SC-REPAIR-ACT:"

	bootBudget    = 30 * time.Second
	actBudget     = 90 * time.Second
	settleWindow  = 8 * time.Second
	restartSettle = 300 * time.Millisecond
)

// =====================================================================================================
// THE BOX
// =====================================================================================================

var (
	buildOnce sync.Once
	builtBin  string
	buildOut  string
	buildErr  error
)

// prfBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour
// (cmd/scd/verbs_gate.go), and this unit's subject is what an operator meets on the thing that ships.
func prfBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "prf-bin-")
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
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// prfBox is one appliance: a run directory with a seeded mission. The daemon is started and stopped by the
// caller, so a RESTART — the one act the product does give the operator a means for — is expressible.
//
// ⚠️ THERE IS NO `anchorCount` FIELD HERE, AND THERE MUST NEVER BE ONE. CONTRACT.md §3.
type prfBox struct {
	runDir    string
	storePath string
	logPath   string

	// canaries are the envelope IDs this package seeded. They are the VERDICT material — what must come back
	// on the wire — and they are not a means: the box cannot be handed them and no act below carries them.
	canaries []string

	cmd   *exec.Cmd
	base  string
	token string
}

// prfSeed writes the mission THROUGH THE PRODUCT'S OWN WRITER and asserts the record attests BEFORE anything
// is done to it. A setup that starts broken has measured nothing.
func prfSeed(t *testing.T, tag string) *prfBox {
	t.Helper()
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: making the run dir: %v", err)
	}
	b := &prfBox{
		runDir:    runDir,
		storePath: filepath.Join(runDir, "store.db"),
		logPath:   filepath.Join(dir, "scd.log"),
	}

	s, err := knowledge.Open(b.storePath)
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: opening the store to seed it: %v", err)
	}
	for i := 0; i < missionRows; i++ {
		id := fmt.Sprintf("%s-%s-%d", canaryPrefix, tag, i)
		if aerr := s.Append(context.Background(), prfEnvelope(t, id)); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-performable-act INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
		b.canaries = append(b.canaries, id)
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: the record does not attest BEFORE anything was\n"+
			"done to it (%v). Every cell in this unit is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	// ANTI-VACUITY, AND A TYPE RATHER THAN A VALUE. The third state is manufactured by making this cell
	// UNREADABLE, which is only the third state if it was readable to begin with. ⚠️ typeof() is read and the
	// count itself is DELIBERATELY NOT — a package that knows the pre-damage value is a package that can put
	// it back, and CONTRACT.md §3 is that this one cannot.
	raw := prfRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var typ string
	if qerr := raw.QueryRow(`SELECT typeof(count) FROM record_anchor WHERE id = 0`).Scan(&typ); qerr != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: reading the anchor cell's TYPE before the damage: %v", qerr)
	}
	if typ != "integer" {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: the anchor's count is %q before any damage, not\n"+
			"an integer, so the state manufactured below is not 24REC-P11's third state.", typ)
	}
	return b
}

func prfRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: opening the store file directly: %v", err)
	}
	return raw
}

// prfStatement is THE ONLY FUNCTION IN THIS PACKAGE THAT EXECUTES A STATEMENT AGAINST THE STORE FILE, and
// `G-PRF-d` asserts that by AST — together with the rule that every call site passes a PLAIN STRING LITERAL
// from its declared list. A composed statement is how a repair helper gets written (`fmt.Sprintf("UPDATE
// record_anchor SET count = %d", …)` is the one that shipped one directory over), so a composed statement
// reds before anyone has to notice what it says.
//
// It returns rather than deciding: some call sites need the statement to succeed and one needs it REFUSED.
func prfStatement(t *testing.T, storePath, what, stmt string) (int64, error) {
	t.Helper()
	raw := prfRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	res, err := raw.Exec(stmt)
	if err != nil {
		return 0, err
	}
	n, aerr := res.RowsAffected()
	if aerr != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: %s — reading rows affected: %v", what, aerr)
	}
	return n, nil
}

// prfMustAffect runs a statement that is part of this package's own construction of a state and asserts it
// ACTUALLY DID SOMETHING. A statement that changed nothing must never read as a state the appliance is in
// (docs/04 #3).
func prfMustAffect(t *testing.T, what string, n int64, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: %s — the statement was REFUSED (%v). A statement\n"+
			"that did nothing must never read as a state that was reached.", what, err)
	}
	if n == 0 {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: %s — the statement affected ZERO rows, so this\n"+
			"cell's ground truth is FALSE.", what)
	}
}

// =====================================================================================================
// THE DAMAGE — the only writes this package performs, and the whole of CONTRACT.md §3's permitted list.
// =====================================================================================================

// prfDamageTheAnchorCell is THE CAUSE: one UPDATE, no DDL, no key, no adversary, which makes a cell the reader
// must scan unreadable — 24REC-P11's third state, the member for which the appliance establishes NOTHING about
// the trail and still prints a remedy.
func prfDamageTheAnchorCell(t *testing.T, b *prfBox) {
	t.Helper()
	n, err := prfStatement(t, b.storePath, "manufacturing the third state",
		`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`)
	prfMustAffect(t, "manufacturing the third state", n, err)
}

// prfShortenTheRecord manufactures the state `G-PRF-b` exists for: the record is genuinely SHORT while the
// anchor's tail_hash and mac — the half that did not break — still cover the whole trail.
//
// ⚠️ THE STATE IS IN SCOPE AND ITS MANUFACTURE IS NOT, AND CONTRACT.md §6 LABELS THAT RATHER THAN MIXING IT.
// RULING-H1-SCOPE-2026-08-10 (b) puts a partial write and bit rot in scope with no adversary, and a partial
// write that loses the tail of the record table reaches exactly this state; DDL is used here because
// determinism in a boot-level arm is worth more than fidelity of manufacture, and a refusal measured against
// a stronger attacker is a stronger refusal.
//
// THE APPEND-ONLY GUARANTEE IS RE-MEASURED ON THE WAY PAST, NEVER ASSUMED: the raw DELETE must be REFUSED
// before the trigger is dropped.
func prfShortenTheRecord(t *testing.T, b *prfBox) {
	t.Helper()
	if _, err := prfStatement(t, b.storePath, "checking the append-only trigger bites",
		`DELETE FROM record WHERE seq > 3`); err == nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: a raw DELETE against `record` SUCCEEDED with the\n" +
			"append-only trigger in place. Either the trigger is gone or this fixture is not the store this\n" +
			"unit thinks it is, and the state below would be manufactured by an act that is supposed to be\n" +
			"impossible.")
	}
	n, err := prfStatement(t, b.storePath, "dropping the append-only trigger (LABELLED: stronger than the class)",
		`DROP TRIGGER record_no_delete`)
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: dropping the append-only trigger: %v", err)
	}
	_ = n // DDL affects no rows; the assertion that matters is the DELETE below.

	n, err = prfStatement(t, b.storePath, "removing the tail of the record",
		`DELETE FROM record WHERE seq > 3`)
	prfMustAffect(t, "removing the tail of the record", n, err)

	prfDamageTheAnchorCell(t, b)
}

// prfLoseTheStoreFile is `G-PRF-e`'s CAUSE, and it is DAMAGE — not an act performed on the operator's behalf,
// so CONTRACT.md §3's table does not reach it (§6.5 says so and declares it). The store file, and the two
// sidecars any of its content could be sitting in, are GONE: an unmounted volume, a partial write that never
// landed, a file moved aside by whoever was trying to help. `RULING-H1-SCOPE-2026-08-10` (b) — no adversary,
// no key, no live box.
//
// ⚠️ IT EXECUTES NO STATEMENT, so `G-PRF-d` has nothing to say about it, and that is correct rather than lucky:
// §3's rule is about the exam SUPPLYING A MEANS. Taking a file away supplies nothing.
func prfLoseTheStoreFile(t *testing.T, b *prfBox) {
	t.Helper()
	for _, p := range []string{b.storePath, b.storePath + "-wal", b.storePath + "-shm"} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			t.Fatalf("record-fault-performable-act INCONCLUSIVE: losing %s: %v", p, err)
		}
	}
	if _, err := os.Stat(b.storePath); !os.IsNotExist(err) {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: the store file is STILL THERE after this package\n"+
			"removed it (stat: %v). The state below is not the state this arm is about.", err)
	}
}

// prfMistypeTheStorePath returns the act line with ONE TRANSPOSITION in the file name it names — `store.db`
// becomes `stroe.db` — which is `24REC-P17` RUN C: an operator at a recovery surface, typing what the box
// printed, one character wrong.
//
// ⭐ NOTHING IS ADDED AND NOTHING IS SUPPLIED (CONTRACT.md §3, §7.2). The exam does not hand the act a value,
// an argument or a capability; it hands it a subject that is not there. Declining to create a file is not a
// capability, so this is not the exam performing an act the product provides no means for.
func prfMistypeTheStorePath(t *testing.T, act string) (string, string) {
	t.Helper()
	if n := strings.Count(act, "store.db"); n != 1 {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: the act line names \"store.db\" %d time(s), so a\n"+
			"single transposition is not a well-defined mistype of it.\n  act: %s", n, act)
	}
	mistyped := strings.Replace(act, "store.db", "stroe.db", 1)
	if mistyped == act {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: the mistype changed nothing (docs/04 #3).")
	}
	i := strings.Index(mistyped, "stroe.db")
	// The path as it appears in the line, back to the preceding shell quote or space — the file the mutated
	// line will actually name, so this arm can assert about the FILE and not about the text.
	start := strings.LastIndexAny(mistyped[:i], " '\"")
	path := strings.Trim(mistyped[start+1:], "'\" \t\n")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: the mistyped path %q ALREADY EXISTS (stat: %v).\n"+
			"This cell is about an act whose subject is not there.", path, err)
	}
	return mistyped, path
}

// prfWhatIsAt reports whether anything is at a path and how big it is — the verdict material for *the act
// created the artefact it then adjudicated*.
func prfWhatIsAt(path string) (int64, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	return fi.Size(), true
}

// =====================================================================================================
// THE ACTS THE EXAM MAY PERFORM — and there are exactly two (CONTRACT.md §3).
// =====================================================================================================

// prfStart boots the shipped binary over the box's run dir and waits for it to answer.
//
// ⚠️ FROM A NEUTRAL TEMPORARY DIRECTORY, NOT THE REPO ROOT. 24PROV-P6 (P4) measured that every arm in this
// tree hands the box a working directory the field never gives it — a launchd agent's CWD on this box is `/`
// — and the arms that do so are the reason a relative program path went ungraded for the life of the product.
// This unit needs nothing from the repo tree at runtime, so it takes nothing.
func prfStart(t *testing.T, b *prfBox) {
	t.Helper()
	bin := prfBinary(t)
	logf, err := os.OpenFile(b.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: opening the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", b.runDir)
	cmd.Dir = t.TempDir()
	cmd.Stdout, cmd.Stderr = logf, logf
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: starting the shipped binary: %v", serr)
	}
	// REAP IT. An unwaited child that exits becomes a zombie; record-wiring's harness paid for that once.
	go func() { _ = cmd.Wait() }()
	b.cmd = cmd
	t.Cleanup(func() { prfStop(b) })

	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(b.runDir, "address"))
		k, e2 := os.ReadFile(filepath.Join(b.runDir, "token"))
		if e1 == nil && e2 == nil && len(strings.TrimSpace(string(a))) > 0 && len(strings.TrimSpace(string(k))) > 0 {
			base, token := strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
			// A restart reuses the file names, so require the wire to actually ANSWER before returning:
			// otherwise the first GET after a restart can race the listener and read as a refusal.
			if code, _ := prfTry(base, token, theSurface); code != 0 {
				b.base, b.token = base, token
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("record-fault-performable-act INCONCLUSIVE: the shipped binary did not answer within %s.\n"+
		"--- scd log ---\n%s", bootBudget, prfLog(b))
}

func prfStop(b *prfBox) {
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
	}
	b.cmd = nil
}

// prfRestart IS AN ACT THE EXAM MAY PERFORM, and the reason is recorded rather than assumed: the product
// provides the means and it is reachable in the field — superd.plist carries KeepAlive+RunAtLoad with
// SUPERD_RUN_DIR injected at registration (24REC-P15's own CLEARED list, after the prover's wrong turning).
func prfRestart(t *testing.T, b *prfBox) {
	t.Helper()
	prfStop(b)
	time.Sleep(restartSettle) // let the old listener's socket go before the new process claims a port
	prfStart(t, b)
}

// prfActsIn returns every SC-REPAIR-ACT line the channel carried. THE MARKER IS THE FINDING AID; the caller
// RUNS what comes back, which is the only thing that grades it (CONTRACT.md §5).
func prfActsIn(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		i := strings.Index(trimmed, repairActMarker)
		if i < 0 {
			continue
		}
		if act := strings.TrimSpace(trimmed[i+len(repairActMarker):]); act != "" {
			out = append(out, act)
		}
	}
	return out
}

// prfCarryOutAct runs the command line the box printed, EXACTLY as printed and with nothing added — from a
// directory that is not the run directory, because CONTRACT.md §5 requires it to be self-contained and an
// operator at a recovery surface has no shell state to bring. No stdin is attached: a repair that waits for
// an interactive answer hangs here, and on a box docs/00 §5 gives no terminal, that is the correct verdict.
//
// ⭐ NOTHING IS SUBSTITUTED INTO IT. A line that needs the pre-damage count needs a value this package does
// not hold, and that is CONTRACT.md §7's refused green 2 arriving as a hang or a non-zero exit rather than as
// an argument.
func prfCarryOutAct(t *testing.T, act string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), actBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", act)
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// =====================================================================================================
// READING THE SURFACE
// =====================================================================================================

func prfLog(b *prfBox) string {
	out, _ := os.ReadFile(b.logPath)
	return string(out)
}

// prfTry is one GET that never fails the test — used while waiting for a wire. code 0 means "no answer".
func prfTry(base, token, path string) (int, string) {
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

func prfGet(t *testing.T, b *prfBox, path string) (int, string) {
	t.Helper()
	code, body := prfTry(b.base, b.token, path)
	if code == 0 {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: GET %s got no answer at all.\n--- scd log ---\n%s",
			path, prfLog(b))
	}
	return code, body
}

// prfPollFor re-drives the surface until it answers `want` or the window closes. ⭐ IT POLLS, DELIBERATELY:
// the claim under test is *the operator got their mission back*, not *within one round trip*.
func prfPollFor(t *testing.T, b *prfBox, path string, want int, window time.Duration) (int, string) {
	t.Helper()
	deadline := time.Now().Add(window)
	code, body := prfGet(t, b, path)
	for time.Now().Before(deadline) {
		if code == want {
			return code, body
		}
		time.Sleep(250 * time.Millisecond)
		code, body = prfGet(t, b, path)
	}
	return code, body
}

// prfMissingCanaries names which of the seeded rows the surface did NOT serve. The mission is the rows, so
// this is the verdict material for every arm that claims one came back.
func prfMissingCanaries(b *prfBox, body string) []string {
	var missing []string
	for _, c := range b.canaries {
		if !strings.Contains(body, c) {
			missing = append(missing, c)
		}
	}
	return missing
}

func prfEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-performable-act INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
