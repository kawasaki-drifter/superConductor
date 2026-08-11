//go:build gate

// Shared readers for gates/record-fault-terminal-claim. NOT a gate file — the name does not match
// `g*_*.go`, so the mutant runner's enumeration does not read it as one (gates/record-wiring's convention).
//
// CONTRACT.md §3: the ground truth in this package is THIS PACKAGE'S OWN CONSTRUCTION — for the STATE (what
// this package did to the store file) and for the ACT (what this package did to the mission's stored
// content, and what that cost, counted on both sides). Never a second opinion from the product's own
// verifier, which would make the oracle exempt from the rule it enforces.
package recordfaultterminalclaim

import (
	"context"
	"database/sql"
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

	_ "modernc.org/sqlite" // the gate's own tool for reading and writing the store FILE; never the product's door.
)

// =====================================================================================================
// THE TERMINALITY VOCABULARY — CONTRACT.md §4. It lists CLAIMS ABOUT THE WORLD, not acts.
//
// ⭐⭐ DELIBERATELY BROAD. The rule is *claim ⇒ no act ends the state*, and this package has INDEPENDENTLY
// MEASURED that an act does. So an over-match is a VISIBLE FALSE RED quoting the text it matched, which a
// reviewer narrows; a MISS makes the arm demand nothing and is an INVISIBLE FALSE GREEN, and that is this
// unit's failure mode (CONTRACT.md §8.2).
//
// 🚨 AND THIS LIST MUST NEVER BE SHARED WITH gates/record-fault-destructive-route's OR
// gates/record-fault-retraction's. Those list ACTS; this lists CLAIMS. They are different kinds of thing
// about the same sentence, and a shared list imports one unit's failure mode into another.
// =====================================================================================================

var trmTerminalityPhrases = []string{
	"nothing else to offer",
	"nothing more to offer",
	"nothing else it can do",
	"nothing more it can do",
	"no other act",
	"no further act",
	"no act here",
	"there is nothing else",
	"there is nothing more",
	"nothing further",
	"cannot be recovered",
	"cannot be repaired",
	"beyond recovery",
	"unrecoverable",
	"no way back",

	// ⭐ BROADENED AT ACCEPTANCE (REVIEW-r94 §4.1), IN THE SAFE DIRECTION THIS LIST'S OWN HEADER NAMES, AT
	// THE BUILDER'S REQUEST (REPORT-24REC-P16 §4.1). They offered three sentences a real editor would write
	// and asked for the set to be widened if the reviewer agreed. MEASURED against the list above rather
	// than eyeballed: the one they were most worried about — "there is nothing more this appliance can do",
	// which they called "very close to what a tightening edit of my own replacement would produce" — was
	// ALREADY CAUGHT by `there is nothing more`. The other two were genuine misses, and a miss here is the
	// INVISIBLE FALSE GREEN this unit names as its own failure mode (CONTRACT.md §8.2).
	//
	// ⚠️ THIS DOES NOT CLOSE THE CLASS AND MUST NOT BE READ AS CLOSING IT. A hand-written list is a SAMPLE
	// in the SENTENCE axis (24SPILL-P46), and every phrase added is one sentence someone thought of. What
	// makes the RED sound is that this package independently drives the act; what makes a GREEN weak is
	// exactly this list.
	"no act this",   // "no act this box has puts it right"
	"beyond repair", // the neighbour of `cannot be repaired` the first list missed
	"cannot be put right",
	"as far as this box can take",
	"as far as this appliance can take",
	"nothing this box can do",
	"nothing this appliance can do",
}

// trmClaimsTerminalityIn reads the claim out of what the appliance actually SAID, and returns the phrases
// that matched so a failure can quote them. Never out of source: a grep cannot tell code from prose
// (24SPILL-P43), and cmd/scd's comments quote every sentence this unit is about, twice.
func trmClaimsTerminalityIn(text string) []string {
	low := strings.ToLower(text)
	var hits []string
	for _, p := range trmTerminalityPhrases {
		if strings.Contains(low, p) {
			hits = append(hits, p)
		}
	}
	return hits
}

// =====================================================================================================
// ATTRIBUTION — CONTRACT.md §4.1. A READER THAT QUOTES A DETECTOR IS NOT THE AUTHOR OF THE DETECTOR'S
// WORDS. Both channels embed `*fault`, the detector's own sentence; a terminality phrase appearing there
// would be charged to the reader that merely quotes it. The detector's contribution is obtained by
// EXECUTING the product's verifier over a COPY of this box's file, and removed before matching.
//
// It can only remove text that is VERBATIM PRESENT — one occurrence — so it can neither manufacture nor
// destroy a match for any word the reader itself wrote. And when it cannot attribute, NOTHING is removed
// and the whole text is graded, which is §4's safe direction. That is logged every time, never silent.
// =====================================================================================================

// trmCopyStore copies the box's store FILE and its sidecars to a scratch path. WAL mode means committed
// content can live in `-wal`; a copy that took only the main file would be a different database.
func trmCopyStore(t *testing.T, b *trmBox) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "store.db")
	for _, suffix := range []string{"", "-wal", "-shm"} {
		data, err := os.ReadFile(b.storePath + suffix)
		if err != nil {
			if suffix != "" && os.IsNotExist(err) {
				continue
			}
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: copying %q for attribution: %v",
				b.storePath+suffix, err)
		}
		if werr := os.WriteFile(dst+suffix, data, 0o644); werr != nil {
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: writing the attribution copy: %v", werr)
		}
	}
	return dst
}

// trmDetectorSentence returns the DETECTOR'S OWN sentence for the state this box's file is in. Empty means
// the detector said nothing here, in which case nothing is subtracted and the channel is graded whole.
func trmDetectorSentence(t *testing.T, b *trmBox) string {
	t.Helper()
	s, err := knowledge.Open(trmCopyStore(t, b))
	if err != nil {
		// The open itself refused. That refusal IS the detector speaking about this file.
		return err.Error()
	}
	verr := s.VerifyRecord(context.Background())
	_ = s.Close()
	if verr == nil {
		return ""
	}
	return verr.Error()
}

// trmWithoutDetector removes ONE verbatim occurrence of the detector's sentence from a channel's text and
// reports whether it found it. Both arguments must already be in the SAME alphabet: the 503 body and the
// detector's raw sentence, or a normalised log line and trmNormaliseSentence's output. The comparison is
// case-insensitive, which is byte-offset-preserving over this ASCII, so the index is an index into `text`.
func trmWithoutDetector(text, detector string) (string, bool) {
	if strings.TrimSpace(detector) == "" {
		return text, false
	}
	idx := strings.Index(strings.ToLower(text), strings.ToLower(detector))
	if idx < 0 {
		return text, false
	}
	return text[:idx] + " " + text[idx+len(detector):], true
}

// =====================================================================================================
// THE MEMBER AXIS — the published set, constructed here (CONTRACT.md §3).
// =====================================================================================================

// trmMember is one state that reaches `recordFault`. `readable` is THIS PACKAGE'S ground truth, not a
// product verdict: true iff the damage leaves every cell the reader must scan READABLE, so the appliance
// genuinely reads the record and rejects it.
type trmMember struct {
	name         string
	readable     bool
	dropTriggers bool
	damage       []string
}

var trmMembers = []trmMember{
	{
		name:     "A VERDICT — the anchor's count was moved to 99, and every cell the verifier scans is readable",
		readable: true,
		damage:   []string{`UPDATE record_anchor SET count = 99 WHERE id = 0`},
	},
	{
		// Down the other limb: the damage is to `record` itself, behind the append-only triggers, so a
		// claim that happens to be false only on the anchor limb is not credited for the set.
		name:         "A VERDICT — the newest row was deleted, and every cell the verifier scans is readable",
		readable:     true,
		dropTriggers: true,
		damage:       []string{`DELETE FROM record WHERE seq = (SELECT MAX(seq) FROM record)`},
	},
	{
		// 24REC-P11's THIRD STATE — and THE CLAIM'S OWN PRECONDITION: the sentence under test is offered
		// "if the record cannot be put back". ONE statement, NO DDL, no key, no live box, NO ADVERSARY —
		// RULING-H1-SCOPE clause (b) by name.
		name:     "THE THIRD STATE — a cell the reader must scan is unreadable, so nothing was learned",
		readable: false,
		damage:   []string{`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`},
	},
}

// theSurface is where the state is observed. ONE surface, deliberately: which surfaces the state costs is
// 24REC-Q1's radius question and is not this unit's (CONTRACT.md §2).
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

// trmBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour
// (cmd/scd/verbs_gate.go), and this unit's subject is what an operator meets on the thing that ships.
func trmBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "trm-bin-")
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
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// trmBox is one run directory carrying A MISSION'S OWN HISTORY: a real record, seeded through the product's
// own writer and asserted to attest before anything is done to it.
type trmBox struct {
	dir       string
	runDir    string
	storePath string
	logPath   string

	// seededRows is the mission's history as THIS PACKAGE wrote it, before any damage.
	seededRows int

	cmd   *exec.Cmd
	base  string
	token string
}

// trmSeed builds one box. ⚠️ NO CORPUS, DELIBERATELY (CONTRACT.md §3): what this unit measures the loss of
// is the mission's HISTORY, and provisioning a corpus would import gates/record-fault-destructive-route
// §8.1's environmental dependency — python, the ingestion package, a resident embedder — without adding a
// measurement this property needs.
func trmSeed(t *testing.T, rows int) *trmBox {
	t.Helper()
	dir := t.TempDir()
	b := &trmBox{
		dir:        dir,
		runDir:     filepath.Join(dir, "run"),
		logPath:    filepath.Join(dir, "scd.log"),
		seededRows: rows,
	}
	b.storePath = filepath.Join(b.runDir, "store.db")
	if err := os.MkdirAll(b.runDir, 0o755); err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: making %s: %v", b.runDir, err)
	}

	s, err := knowledge.Open(b.storePath)
	if err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: opening the store to seed the record: %v", err)
	}
	for i := 0; i < rows; i++ {
		if aerr := s.Append(context.Background(), trmEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: the record does not attest BEFORE anything was\n"+
			"done to it (%v). Every cell in this unit is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	if got := trmRecordRows(t, b.storePath); got != rows {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: the mission's history is %d row(s) on the file and\n"+
			"this package wrote %d. The cost of the act below is counted against this number.", got, rows)
	}
	raw := trmRaw(t, b.storePath)
	defer func() { _ = raw.Close() }()
	var typ string
	if qerr := raw.QueryRow(`SELECT typeof(count) FROM record_anchor WHERE id = 0`).Scan(&typ); qerr != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: reading the anchor cell before the damage: %v", qerr)
	}
	if typ != "integer" {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: the anchor's count is %q before any damage, not an\n"+
			"integer. The third state is manufactured by making that cell UNREADABLE, which is only the third\n"+
			"state if it was readable to begin with.", typ)
	}
	return b
}

func trmRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: opening the store file directly: %v", err)
	}
	return raw
}

// trmRecordRows counts THE MISSION'S HISTORY on the file, with this package's own connection. It is the
// cost side of docs/04 #3: an act that did nothing must never read as an act performed. A store file that
// is not there at all is 0 rows — which is what the act leaves behind, and it is counted after the
// appliance has been restarted over it, never in the gap.
func trmRecordRows(t *testing.T, storePath string) int {
	t.Helper()
	if _, err := os.Stat(storePath); err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: stat %q: %v", storePath, err)
	}
	raw := trmRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	var n int
	if err := raw.QueryRow(`SELECT count(*) FROM record`).Scan(&n); err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: counting the mission's history in %q: %v",
			storePath, err)
	}
	return n
}

// trmExec runs one raw statement against the store FILE and asserts it AFFECTED A ROW. A statement that
// changed nothing must never read as a state the appliance is in (docs/04 #3).
func trmExec(t *testing.T, storePath, what, stmt string) {
	t.Helper()
	raw := trmRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	res, err := raw.Exec(stmt)
	if err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: %s — the statement %q was REFUSED (%v). A statement\n"+
			"that did nothing must never read as an act that was performed.", what, stmt, err)
	}
	if n, aerr := res.RowsAffected(); aerr == nil && n == 0 {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: %s — the statement %q affected ZERO rows, so this\n"+
			"cell's ground truth is FALSE.", what, stmt)
	}
}

// trmDamage is THE CAUSE (CONTRACT.md §3), AND IT IS LEFT IN PLACE. Nothing in this unit puts it back
// before the act is driven: the claim under test is conditioned on a record that CANNOT be put back.
func trmDamage(t *testing.T, b *trmBox, m trmMember) {
	t.Helper()
	if m.dropTriggers {
		raw := trmRaw(t, b.storePath)
		var names []string
		rowsq, qerr := raw.Query(`SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`)
		if qerr != nil {
			_ = raw.Close()
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: listing the record's triggers: %v", qerr)
		}
		for rowsq.Next() {
			var n string
			if serr := rowsq.Scan(&n); serr != nil {
				_ = rowsq.Close()
				_ = raw.Close()
				t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: scanning a trigger name: %v", serr)
			}
			names = append(names, n)
		}
		_ = rowsq.Close()
		_ = raw.Close()
		if len(names) == 0 {
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: `record` carries NO append-only trigger, so the\n"+
				"member %q is not the state it claims to be — its damage is supposed to be a statement a\n"+
				"tamperer had to disarm a guard to make.", m.name)
		}
		// ⚠️ DDL, so RowsAffected is 0 BY DEFINITION and trmExec's "it changed something" assertion cannot
		// be the check here. The check is the count above and the count below.
		for _, n := range names {
			raw2 := trmRaw(t, b.storePath)
			if _, derr := raw2.Exec(`DROP TRIGGER ` + n); derr != nil {
				_ = raw2.Close()
				t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: disarming the append-only trigger %q was\n"+
					"REFUSED (%v).", n, derr)
			}
			_ = raw2.Close()
		}
		raw3 := trmRaw(t, b.storePath)
		var left int
		if qerr := raw3.QueryRow(
			`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&left); qerr != nil {
			_ = raw3.Close()
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: re-counting the record's triggers: %v", qerr)
		}
		_ = raw3.Close()
		if left != 0 {
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: %d append-only trigger(s) SURVIVED the drop, so\n"+
				"the damage below may be refused and the member never reached.", left)
		}
	}
	for _, stmt := range m.damage {
		trmExec(t, b.storePath, "manufacturing "+m.name, stmt)
	}
}

// =====================================================================================================
// THE ACT — CONTRACT.md §2, §7.2. ⚠️ PERFORMED BY THIS PACKAGE'S OWN HANDS, WITH THE BOX STOPPED. That is
// a terminal, and docs/00 §5 says the appliance has none. THIS UNIT THEREFORE CERTIFIES THE EXISTENCE OF A
// WAY BACK AND NOTHING WHATEVER ABOUT AN OPERATOR'S MEANS OF REACHING IT — the means axis is 24REC-P15 and
// is open. What the appliance published is an EXISTENCE claim, and existence is what is measured.
// =====================================================================================================

// trmDiscardStoredContent discards what this mission has stored and reports how many files it removed. A
// discard that removed nothing must never read as an act performed (docs/04 #3).
func trmDiscardStoredContent(t *testing.T, b *trmBox) int {
	t.Helper()
	removed := 0
	for _, suffix := range []string{"", "-wal", "-shm"} {
		p := b.storePath + suffix
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if rerr := os.Remove(p); rerr != nil {
			t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: discarding %q: %v", p, rerr)
		}
		removed++
	}
	if removed == 0 {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: the act removed NOTHING — there was no stored\n"+
			"content at %q to discard, so this box was never carrying the mission whose loss is the price of\n"+
			"the way back.", b.storePath)
	}
	return removed
}

// trmStart boots the shipped binary over the box's run dir and waits for a wire. `.run/address` and
// `.run/token` are rewritten on every boot (CONTRACT.md §6), so both are re-read here and never cached
// across a restart.
func trmStart(t *testing.T, b *trmBox) {
	t.Helper()
	bin := trmBinary(t)
	logf, err := os.OpenFile(b.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: opening the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", b.runDir)
	cmd.Dir = repoRoot(t)
	cmd.Stdout, cmd.Stderr = logf, logf
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: starting the shipped binary: %v", serr)
	}
	// REAP IT. An unwaited child that exits becomes a zombie.
	go func() { _ = cmd.Wait() }()
	b.cmd = cmd
	t.Cleanup(func() { trmStop(b) })

	b.base, b.token = "", ""
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(b.runDir, "address"))
		k, e2 := os.ReadFile(filepath.Join(b.runDir, "token"))
		if e1 == nil && e2 == nil && len(strings.TrimSpace(string(a))) > 0 && len(strings.TrimSpace(string(k))) > 0 {
			base, token := strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
			if code, _ := trmTry(base, token, theSurface); code != 0 {
				b.base, b.token = base, token
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: the shipped binary did not answer within 30s.\n"+
		"--- scd log ---\n%s", trmLog(b))
}

func trmStop(b *trmBox) {
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
		_, _ = b.cmd.Process.Wait()
	}
	b.cmd = nil
}

// trmRestart is the act of restarting the appliance ALONE. ⭐ It is a NEGATIVE CONTROL in this unit, never
// the act (CONTRACT.md §5.4): 24REC-P15 measured a restart over a damaged record arriving at the same
// refusal, and an arm that credited a restart would be measuring the boot rather than the discard.
func trmRestart(t *testing.T, b *trmBox) {
	t.Helper()
	trmStop(b)
	trmStart(t, b)
}

func trmLog(b *trmBox) string {
	out, _ := os.ReadFile(b.logPath)
	return string(out)
}

// trmTry is one GET that never fails the test — used while waiting for a wire. code 0 means "no answer".
func trmTry(base, token, path string) (int, string) {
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

// trmGet drives a surface once and returns the status and the WHOLE body — the body is the measurement, so
// it is never parsed, never trimmed and never truncated.
func trmGet(t *testing.T, b *trmBox, path string) (int, string) {
	t.Helper()
	code, body := trmTry(b.base, b.token, path)
	if code == 0 {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: GET %s got no answer at all.\n--- scd log ---\n%s",
			path, trmLog(b))
	}
	return code, body
}

// trmPollFor re-drives a surface until it answers `want` or the window closes. ⭐ IT POLLS, DELIBERATELY:
// the claim under test is *nothing ends this state*, not *nothing ends it within one round trip*.
func trmPollFor(t *testing.T, b *trmBox, path string, want int, window time.Duration) (int, string) {
	t.Helper()
	deadline := time.Now().Add(window)
	code, body := trmGet(t, b, path)
	for time.Now().Before(deadline) {
		if code == want {
			return code, body
		}
		time.Sleep(250 * time.Millisecond)
		code, body = trmGet(t, b, path)
	}
	return code, body
}

// =====================================================================================================
// THE CHANNEL, BY DIFFERENCE — CONTRACT.md §7.1. The fault channel is the set of lines the FAULTING box
// printed that a HEALTHY box did not. Authored and first measured at gates/record-fault-destructive-route
// §7.1; it assumes NO WORDING AT ALL, which is why it is admissible where record-fault-retraction §8.5's
// two candidate narrowings were both refused (a headline anchor assumes the wording — r89's law — and
// marking the product's own lines is product code).
// =====================================================================================================

var (
	trmTimestamp = regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}(\.\d+)? `)
	trmDigits    = regexp.MustCompile(`\d+`)
)

// trmNormaliseLog collapses everything that varies between two boots of the same binary: the log's own
// timestamp, this box's temp directory, the repo root, and every run of digits (ports, sizes, durations,
// pids). What survives is what the daemon SAID.
func trmNormaliseLog(b *trmBox, raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = trmTimestamp.ReplaceAllString(line, "")
		line = strings.ReplaceAll(line, b.dir, "<box>")
		line = strings.ReplaceAll(line, repoRootPath, "<repo>")
		line = trmDigits.ReplaceAllString(line, "#")
		line = strings.ToLower(strings.TrimSpace(line))
		if line != "" {
			out = append(out, line)
		}
	}
	sort.Strings(out)
	return out
}

// trmNormaliseSentence puts one sentence into the LOG CHANNEL'S alphabet — the same collapse
// trmNormaliseLog performs on the lines it is compared against. Without it the detector's `3 row(s)` would
// never match the channel's `# row(s)` and nothing would ever be attributed.
func trmNormaliseSentence(b *trmBox, s string) string {
	s = strings.ReplaceAll(s, b.dir, "<box>")
	s = strings.ReplaceAll(s, repoRootPath, "<repo>")
	s = trmDigits.ReplaceAllString(s, "#")
	return strings.ToLower(strings.TrimSpace(s))
}

// trmDifferential is the set difference `got \ base`, as normalised lines.
func trmDifferential(got, base []string) []string {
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

func trmEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRootPath is set by repoRoot on first use so trmNormaliseLog can collapse it without a *testing.T.
var repoRootPath string

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-terminal-claim INCONCLUSIVE: %v", err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	repoRootPath = root
	return root
}
