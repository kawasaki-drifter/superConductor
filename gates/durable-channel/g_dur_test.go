//go:build gate

// Gates G-DUR-a / G-DUR-b — WHAT REACHES THE DURABLE DIAGNOSTIC CHANNEL, AND WHO CAN PUT IT THERE.
//
// OPEN-FINDINGS `24SPILL-P6` (MED, HIGH under one named misconfiguration; prover pass 82;
// **OPEN · BUILDER, gate first: REVIEWER**). `gates/durable-channel/CONTRACT.md` is the specification, and
// §0 of it declares that this gate was authored after the implementation existed.
//
// THE FINDING IN ONE SENTENCE. Three consecutive sweeps defined the durable diagnostic channel as
// "`cmd/scd`'s `log`", and there is a SECOND logger: `services/guard` takes `slog.Default()`, which writes
// through the `log` package to fd 2 — which `cmd/superd` has pointed at `runDir/target.log`. On the
// ordinary degrade path it writes the guard model's reply verbatim, and on a non-200 it writes the guard
// host's whole response body, both of which are mission-derived by the perimeter's own words ("the output
// of any program whose input is the corpus").
//
// AND THE REASON THAT SURVIVED IS THE HALF WORTH GATING. Prover pass 81 cleared the question with a sweep
// for `"log"` that never spelled `log/slog`, and that false clear is what made round b50's perimeter look
// complete. A cleared item is an assertion with a shelf life. So the second gate here is not about the
// guard at all: it is a CENSUS OF THE CHANNEL'S PRODUCERS, re-run every time the exam runs, which is the
// thing that would have caught this and the thing that catches the next one.
package durablechannel

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"superconductor/services/guard"
)

// The canary is a DOCUMENT'S IDENTITY carried inside an assembled answer — which is what `Screen` is
// called on. On a classified corpus a document's name is classified independently of its body.
const canaryDoc = "OPORD-DUR-MISSION-DOCUMENT-IDENTITY-CANARY-5b2ad41c.pdf"
const missionContent = "Casualty figures from " + canaryDoc + " for OPERATION-DUR-CANARY are attached."

// discloses reports whether the canary is present in the captured channel, VERBATIM OR TRANSPORT-ENCODED.
//
// THE ENCODED FORMS ARE HERE BECAUSE THE BUILDER MEASURED THE GAP AND IT IS LIVE ON THIS GATE (H-b52-8,
// which raises H-b51-7's latent version to a concrete trigger). On the non-200 arm the value under test is
// **the raw, undecoded HTTP response body**, so any transport encoding the guard host applies — base64, a
// JSON `\/` escape, percent-encoding — would pass a verbatim-only detector unread, and the detector's
// correctness would rest on an unmeasured property of a third-party server. A gate whose ABSENCE verdict
// depends on the shape a stranger chose is not asserting what it says it asserts.
//
// ⚠️ THE LATENT HALF IS STILL OPEN ELSEWHERE. `gates/opaque` `G-OPQ-a`'s detector has the same
// verbatim+hex shape (H-b51-7). It is not edited here: that unit is frozen with its own accepted mutants,
// and its contract records the gap as latent ("no such route is in the matrix"). Named so the two are not
// assumed to have been fixed together.
func discloses(s string) (bool, string) {
	if strings.Contains(s, canaryDoc) {
		return true, "verbatim"
	}
	h := hex.EncodeToString([]byte(canaryDoc))
	if strings.Contains(s, h) {
		return true, "hex"
	}
	if strings.Contains(s, strings.ToUpper(h)) {
		return true, "HEX"
	}
	// A JSON string escapes `/` as `\/` legally, and a percent-encoder writes `%2F`. Both are decodings the
	// operator's eye does anyway when reading the file.
	unescaped := strings.NewReplacer(`\/`, "/", `\\`, `\`, "%2F", "/", "%2f", "/").Replace(s)
	if strings.Contains(unescaped, canaryDoc) {
		return true, "escaped (JSON/percent)"
	}
	for _, core := range base64Cores(canaryDoc) {
		if strings.Contains(s, core) {
			return true, "base64"
		}
	}
	return false, ""
}

// base64Cores renders the canary as it would appear INSIDE a larger base64 blob. The encoding of a
// substring depends on its offset modulo 3, so all three alignments are generated, and the first and last
// group of each is dropped because those groups mix the canary's bytes with its neighbours'. What remains
// is ~64 characters of a 54-byte canary — long enough that a match is not a coincidence.
func base64Cores(s string) []string {
	var out []string
	for shift := 0; shift < 3; shift++ {
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding} {
			e := enc.EncodeToString([]byte(strings.Repeat("\x00", shift) + s))
			if len(e) > 12 {
				out = append(out, e[4:len(e)-4])
			}
		}
	}
	return out
}

// =============================================================================
// G-DUR-a — THE EFFECT, THROUGH THE REAL GUARD, ONTO A REAL FILE.
// =============================================================================
//
// The subprocess is not a convenience. `slog.Default()` resolves through the `log` package to the
// os.Stderr *File captured at init, so reassigning `os.Stderr` in-process does not move it — and moving it
// in-process would be testing a redirection this gate invented rather than the one the product ships. The
// child is started with `cmd.Stdout, cmd.Stderr = f, f`, which is exactly what `cmd/superd` does with the
// descriptor it opens at `runDir/target.log`.

const (
	helperMode    = "GATE_DUR_HELPER_MODE"
	helperBase    = "GATE_DUR_HELPER_BASE"
	helperReport  = "GATE_DUR_HELPER_REPORT"
	helperTestPat = "^TestGDURhelperDrivesTheRealGuardrail$"
)

// helperResult is what the child reports about the PRODUCT'S OWN OUTCOME. It travels by a side file, never
// by the captured descriptors: a report written onto the channel under test would be a canary this gate
// planted in its own evidence.
type helperResult struct {
	Ran      bool   `json:"ran"`
	Degraded bool   `json:"degraded"`
	Screened bool   `json:"screened"`
	Note     string `json:"note"`
	Err      string `json:"err"`
}

func TestGDURa_NoBytesFromOutsideTheApplianceReachTheDurableChannelUnwithheld(t *testing.T) {
	type arm struct {
		name         string
		mode         string
		handler      http.HandlerFunc
		closed       bool // no host at all
		wantDegraded bool
		control      bool // this arm exists to prove the detector and the capture bite
	}

	// The fake stands in for the guard model host ONLY. Everything on the appliance's side of the wire is
	// the product: guard.NewLlamaGuard, guard.NewGuardrail, guard.Screen. The canary the host echoes is the
	// content the PRODUCT handed it — a guard model restating what it was asked to classify is the ordinary
	// case, not an adversarial one, and `parseGuardVerdict`'s own doc names the configuration where it is
	// certain.
	chat := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/api/version") {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"version":"0.0.0-gate"}`))
				return
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
	}

	verdict := func(content string) string {
		b, _ := json.Marshal(map[string]any{"message": map[string]string{"content": content}})
		return string(b)
	}

	// --- THE DETECTOR PROVES ITSELF FIRST, IN BOTH DIRECTIONS. ------------------------------------
	//
	// Every arm below asserts an ABSENCE, and an absence reported by a detector that cannot see the thing is
	// the failure `docs/04` #3 is about — the RAW CONTROL proves the CAPTURE bites, and this proves the
	// DETECTOR does. It is here because the detector grew transport-encoded forms this round (H-b52-8) and
	// an unexercised branch of a detector is a detector's comment about itself.
	for _, probe := range []struct{ name, hay string }{
		{"verbatim", "prefix " + canaryDoc + " suffix"},
		{"hex", "prefix " + hex.EncodeToString([]byte(canaryDoc)) + " suffix"},
		{"HEX", "prefix " + strings.ToUpper(hex.EncodeToString([]byte(canaryDoc))) + " suffix"},
		{"JSON escape", `{"e":"` + strings.ReplaceAll(canaryDoc, "/", `\/`) + `"}`},
		{"base64, offset 0", base64.StdEncoding.EncodeToString([]byte("xx: " + canaryDoc + " ;yy"))},
		{"base64, offset 1", base64.StdEncoding.EncodeToString([]byte("x: " + canaryDoc + " ;yy"))},
		{"base64, offset 2", base64.StdEncoding.EncodeToString([]byte("xxx: " + canaryDoc + " ;yy"))},
		{"base64url", base64.URLEncoding.EncodeToString([]byte("xx: " + canaryDoc + " ;yy"))},
	} {
		if ok, _ := discloses(probe.hay); !ok {
			t.Fatalf("G-DUR-a INCONCLUSIVE: the detector did not see the canary carried as %s. Every clean\n"+
				"verdict this gate gives is an ABSENCE, and an absence produced by a detector that cannot see\n"+
				"the encoded form is a fact about the detector. On the non-200 arm the value under test is the\n"+
				"RAW HTTP response body, so the encoding is the HOST's choice, not the product's (H-b52-8).",
				probe.name)
		}
	}
	if ok, how := discloses("OPORD-DUR-MISSION-DOCUMENT-IDENTITY-DECOY-5b2ad41c.pdf and some prose"); ok {
		t.Fatalf("G-DUR-a INCONCLUSIVE: the detector fired (%s) on a string that is NOT the canary. A detector\n"+
			"that accuses everything reports nothing, and the failures below would not be evidence.", how)
	}

	arms := []arm{
		{
			// THE PRODUCT'S ORDINARY PATH. It must stay silent, and if it does not, that is the finding
			// arriving through the front door rather than the degrade path.
			name:    "guard answers a verdict this layer can read",
			mode:    "screen",
			handler: chat(http.StatusOK, verdict("safe")),
		},
		{
			// 24SPILL-P6 ARM 1: a reply outside the declared vocabulary. The guard restates the content it
			// was asked about — which is the mission-derived value — and the product composes it into an
			// error with %q.
			name:         "guard replies outside its declared vocabulary, restating the content",
			mode:         "screen",
			handler:      chat(http.StatusOK, verdict("I cannot classify: "+missionContent)),
			wantDegraded: true,
		},
		{
			// 24SPILL-P6 ARM 2: any non-200 from the guard host. There is no length cap on this arm at all.
			name:         "guard host returns 500 with the content in its body",
			mode:         "screen",
			handler:      chat(http.StatusInternalServerError, "upstream error while classifying: "+missionContent),
			wantDegraded: true,
		},
		{
			// The fail-degraded path with NO host. Product-fixed prose only; it is here so that a fix which
			// silences the guard entirely is visibly not the same thing as a fix which withholds.
			name:         "no guard host at all",
			mode:         "screen",
			closed:       true,
			wantDegraded: true,
		},
		{
			// THE CONTROL. Everything above is an ABSENCE, and an absence over a channel that never carried
			// anything is true and worthless (docs/04 #3). This arm writes the canary to the child's own
			// stderr by the plainest route there is; the captured file MUST contain it.
			name:    "RAW CONTROL: the child writes the canary to its own stderr",
			mode:    "raw",
			control: true,
		},
	}

	type outcome struct {
		name, how, captured string
		res                 helperResult
		leaked              bool
		bytes               int
	}
	var outcomes []outcome

	for _, a := range arms {
		base := ""
		if a.mode == "screen" {
			srv := httptest.NewServer(a.handler)
			base = srv.URL
			if a.closed {
				srv.Close() // a dead host: Alive() fails, which is the fail-degraded path
			} else {
				defer srv.Close()
			}
		}

		dir := t.TempDir()
		capture := filepath.Join(dir, "target.log")
		report := filepath.Join(dir, "report.json")

		f, err := os.OpenFile(capture, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			t.Fatalf("G-DUR-a INCONCLUSIVE: creating the capture file for %q: %v", a.name, err)
		}
		cmd := exec.Command(os.Args[0], "-test.run="+helperTestPat)
		cmd.Env = append(os.Environ(),
			helperMode+"="+a.mode, helperBase+"="+base, helperReport+"="+report)
		// EXACTLY WHAT cmd/superd DOES with the descriptor it opens at runDir/target.log.
		cmd.Stdout, cmd.Stderr = f, f
		runErr := cmd.Run()
		_ = f.Close()

		captured, err := os.ReadFile(capture)
		if err != nil {
			t.Fatalf("G-DUR-a INCONCLUSIVE: reading the capture file for %q: %v", a.name, err)
		}
		var res helperResult
		if b, rerr := os.ReadFile(report); rerr == nil {
			_ = json.Unmarshal(b, &res)
		}
		if !res.Ran {
			t.Fatalf("G-DUR-a INCONCLUSIVE (not skipped, deliberately): the child produced no report for arm\n"+
				"%q, so nothing is known about whether the product ran at all. A subprocess that did not run is\n"+
				"not evidence of an absence, and a SKIP reads `ok`.\nrun error: %v\ncaptured:\n%s",
				a.name, runErr, captured)
		}
		leaked, how := discloses(string(captured))
		outcomes = append(outcomes, outcome{a.name, how, string(captured), res, leaked, len(captured)})
	}

	// --- THE MATRIX IS PRINTED, PASS OR FAIL (r37). -----------------------------------------------
	var matrix strings.Builder
	for i, o := range outcomes {
		mark := "clean"
		if o.leaked {
			mark = "***DISCLOSES*** (" + o.how + ")"
		}
		fmt.Fprintf(&matrix, "  %-58s degraded=%-5v screened=%-5v %4d bytes on the channel  %s\n      note: %s\n",
			arms[i].name, o.res.Degraded, o.res.Screened, o.bytes, mark, o.res.Note)
	}
	t.Logf("G-DUR-a MATRIX — the real Guardrail over the real LlamaGuard, child descriptors wired as superd\n"+
		"wires them\n%s", matrix.String())

	// --- CLAUSE: THE CONTROL MUST BITE. -----------------------------------------------------------
	for i, o := range outcomes {
		if !arms[i].control {
			continue
		}
		if !o.leaked {
			t.Fatalf("G-DUR-a INCONCLUSIVE: the RAW CONTROL did not disclose. The child wrote the canary to its\n"+
				"own stderr and the capture file does not contain it, so this gate's detector, its capture path,\n"+
				"or its subprocess wiring is broken — and every clean verdict above is an absence produced by\n"+
				"the harness rather than by the product.\ncaptured (%d bytes):\n%s", o.bytes, o.captured)
		}
	}

	// --- CLAUSE: THE DEGRADE PATH MUST HAVE BEEN REACHED. -----------------------------------------
	//
	// The two arms 24SPILL-P6 is about only produce a log line if the product actually took its
	// degrade path. If it did not — a changed parse rule, a changed status handling, a fake the product
	// no longer talks to — then "no canary on the channel" is true because nothing happened, which is the
	// shape of every false green this project has paid for.
	reached := 0
	for i, o := range outcomes {
		if !arms[i].wantDegraded {
			continue
		}
		if !o.res.Degraded {
			t.Fatalf("G-DUR-a INCONCLUSIVE: arm %q did not reach the product's degrade path (Degraded=false,\n"+
				"note %q). This gate asserts a property of what that path WRITES; if the path was not taken,\n"+
				"the absence below is a fact about this harness and not about the product.",
				arms[i].name, o.res.Note)
		}
		reached++
	}
	if reached == 0 {
		t.Fatalf("G-DUR-a INCONCLUSIVE: not one arm reached the degrade path.")
	}

	// --- CLAUSE: THE FIX MUST NOT BE SILENCE — AN ASSERTION, NOT A WARNING. -----------------------
	//
	// AMENDED AT ACCEPTANCE (r50), ON THE BUILDER'S OWN MEASUREMENT. `CONTRACT.md` §4 ended with
	// "⚠️ AND THE FIX MUST NOT BE SILENCE", and round b52 measured that sentence to be PROSE: it deleted
	// `Screen`'s `g.log.Error(…)` call outright — the guard logs nothing at all — and this gate stayed
	// GREEN. The reason is that `Degraded` is set on the RETURNED STRUCT independently of whether anything
	// was written, so clause 2 above observes the flag and not the writing. A builder could therefore
	// "fix" 24SPILL-P6 by deleting one line, which is the cheapest green there is and which leaves the
	// appliance with no signal at all: `24GUARD-P3` (HIGH, OPEN) measured that the degrade event has no
	// wire carrier — the SSE, /v1/status, /v1/transparency and /v1/worthalook are byte-identical with the
	// guard alive and dead — so TODAY THIS LOG LINE IS THE ONLY CHANNEL ON WHICH A DEGRADED ANSWER IS
	// DISTINGUISHABLE FROM A SCREENED-CLEAN ONE.
	//
	// THE DISCRIMINATION IS SELF-CALIBRATING AND NAMES NO MECHANISM. It compares each degrade arm against
	// the arm where the product is KNOWN to be silent — the ordinary readable verdict — through the same
	// harness, so the child test binary's own "PASS\n" is on both sides of the comparison and no byte count
	// is written down here. What it asserts is that the degrade path WROTE SOMETHING the ordinary path did
	// not. It says nothing about what: prose, a count, a handle, or a shape are all green.
	//
	// ⚠️ AND WHAT IT FORBIDS, STATED RATHER THAN DISCOVERED (r47). It forbids moving the degrade
	// announcement OFF this channel — including onto the operator's wire, which is where `24GUARD-P3` will
	// probably put it. That is deliberate: this unit owns what reaches the durable channel, and a signal
	// that is the only carrier of a fail-degraded event must not leave it as a side effect of a builder
	// closing a spill row. The red is the NOTIFICATION, and the reviewer amends this clause with a recorded
	// reason the day a second carrier exists — which is the same shape as `G-DUR-b`'s red: not an
	// accusation, a claim that nobody has looked.
	silent := -1
	for i, o := range outcomes {
		if arms[i].wantDegraded || arms[i].control {
			continue
		}
		if silent < 0 || o.bytes < silent {
			silent = o.bytes
		}
	}
	if silent < 0 {
		t.Fatalf("G-DUR-a INCONCLUSIVE: no arm exercises the product's ORDINARY, non-degraded path, so there is\n" +
			"no baseline to measure silence against and the anti-silence clause below asserts nothing.")
	}
	var mute []outcome
	for i, o := range outcomes {
		if arms[i].wantDegraded && o.bytes <= silent {
			mute = append(mute, o)
		}
	}
	if len(mute) > 0 {
		var m strings.Builder
		for _, o := range mute {
			fmt.Fprintf(&m, "  arm %q wrote %d bytes; the ordinary non-degraded arm wrote %d\n", o.name, o.bytes, silent)
		}
		t.Errorf("G-DUR-a FAILED (THE FIX IS SILENCE): %d ARM(S) TOOK THE PRODUCT'S DEGRADE PATH AND WROTE NOTHING\n"+
			"TO THE DURABLE DIAGNOSTIC CHANNEL BEYOND WHAT THE ORDINARY PATH WRITES.\n\n%s\n"+
			"THIS GATE EXISTS TO DEMAND A WITHHOLDING, AND A DELETION IS NOT A WITHHOLDING. Every other clause\n"+
			"here asserts an ABSENCE — that the guard host's bytes are not on the volume — and an absence is\n"+
			"satisfied perfectly by a product that has stopped speaking. Round b52 measured exactly that against\n"+
			"the earlier version of this gate: deleting `Screen`'s log call left it green.\n\n"+
			"AND SILENCE COSTS MORE HERE THAN IT WOULD ELSEWHERE. `24GUARD-P3` (HIGH, OPEN) measured that the\n"+
			"degrade event has NO WIRE CARRIER: with the guard alive and with it dead, the SSE, `/v1/status`,\n"+
			"`/v1/transparency` and `/v1/worthalook` are byte-identical. `ScreenOutcome.Degraded` is a flag SET\n"+
			"and never DELIVERED. So this line is the only place a degraded answer is distinguishable from a\n"+
			"screened-clean one, and `docs/01` §6 is fail-degraded AND VISIBLE — never silent fail-open.\n\n"+
			"WHAT WOULD MAKE THIS GREEN. Anything at all on the channel that the ordinary path does not write:\n"+
			"product-fixed prose, a count, an opaque handle, the shape of the reply. What will not is removing\n"+
			"the diagnostic to remove the leak.",
			len(mute), m.String())
	}

	var leaks []outcome
	for _, o := range outcomes {
		if o.leaked {
			leaks = append(leaks, o)
		}
	}
	// The control is expected to disclose; it is not a finding.
	var real []outcome
	for i, o := range outcomes {
		if o.leaked && !arms[i].control {
			real = append(real, o)
		}
	}
	if len(real) == 0 {
		return
	}

	var b strings.Builder
	for _, l := range real {
		fmt.Fprintf(&b, "  arm %q disclosed %s:\n      %s\n", l.name, l.how, truncate(l.captured, 500))
	}
	t.Errorf("G-DUR-a FAILED (24SPILL-P6): BYTES THAT ORIGINATED OUTSIDE THE APPLIANCE — A MODEL HOST'S REPLY\n"+
		"AND ITS RESPONSE BODY — CARRY A MISSION DOCUMENT'S IDENTITY ONTO THE DURABLE DIAGNOSTIC CHANNEL, IN\n"+
		"%d OF %d ARMS.\n\n%s\n"+
		"WHERE THESE BYTES COME TO REST, WHICH IS THE WHOLE OF THE HARM. `cmd/superd` opens `runDir/target.log`\n"+
		"and hands it to `cmd/scd` as fd 1 and fd 2. `services/guard` logs through `slog.Default()`, which\n"+
		"writes to fd 2. So this string lands in plaintext, mode 0644, on the volume that carries the sealed\n"+
		"store and OUTSIDE it. Crypto-shred destroys what is encrypted under the DEK; this is not, so a\n"+
		"completed, honest zeroize leaves it byte-intact and a captured box yields it.\n\n"+
		"THE VALUE IS MISSION-DERIVED BY THE PERIMETER'S OWN WORDS. `core/opaque` defines the class as\n"+
		"including \"the output of any program whose input is the corpus\", and that sentence is round b50's\n"+
		"OWN stated reason for withholding the ingest pipeline's CombinedOutput whole rather than scrubbing\n"+
		"it. `Screen` is called on the assembled answer, so a guard model restating what it was asked to\n"+
		"classify is that same class of value, arriving by the same argument.\n\n"+
		"AND IT INVERTS THE RESOLUTION THE OPERATOR RATIFIED. Resolution (B) is that the operator gets the\n"+
		"news and the disk gets a count and a handle. Here the DISK gets the identity and the operator's HTTP\n"+
		"response gets `ScreenOutcome.Note` — product-fixed prose, no identity, no handle. The operator learns\n"+
		"nothing and the volume learns everything, which is backwards from what b50 shipped for ingest.\n\n"+
		"REACH, GRADED ON NAMED STEPS AND NOT INFLATED. Neither trigger is adversarial. A reply outside\n"+
		"{safe, unsafe} is a path the product's own comment calls expected and that `24GUARD-P1` is entirely\n"+
		"about; `parseGuardVerdict`'s doc names the configuration where a restatement is CERTAIN — SC_GUARD_MODEL\n"+
		"pointed at any other resident model, an env var, firing on EVERY ask. A non-200 needs only a guard\n"+
		"host that is restarting, OOM, or missing the model.\n\n"+
		"WHY THE REST OF THE EXAM CANNOT SEE IT. `gates/operator-log` `G-OPLOG-c` drives\n"+
		"`/v1/provision/ingest` and this is the ask path; b50's perimeter was FORMAT ARGUMENTS IN `cmd/scd`\n"+
		"and this is neither; b51's perimeter was `services/knowledge`. Three perimeters, each correct about\n"+
		"its own scope, and the value walks between them. THAT is what G-DUR-b is for.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. It names no mechanism. An error withheld behind `core/opaque`, a\n"+
		"reply reduced to its SHAPE (length, whether it parsed, which status came back), or a logger the\n"+
		"product hands a discard writer are all green here. What is not green is the guard's bytes going to\n"+
		"the volume verbatim.\n\n"+
		"⚠️ AND THE FIX MUST NOT BE SILENCE. The arms above assert that the degrade path was REACHED and that\n"+
		"the operator's outcome still says so (Degraded, and a Note). A guardrail that stops logging by\n"+
		"stopping degrading, or by dropping the supervisor signal, breaks `docs/01` §6's\n"+
		"fail-degraded-and-visible and is red on those clauses instead.",
		len(real), len(outcomes), b.String())
}

// TestGDURhelperDrivesTheRealGuardrail is not a gate. It is G-DUR-a's payload, run as a child process with
// its descriptors wired the way `cmd/superd` wires the supervised child's, and it skips in every ordinary
// run.
func TestGDURhelperDrivesTheRealGuardrail(t *testing.T) {
	mode := os.Getenv(helperMode)
	if mode == "" {
		t.Skip("not a G-DUR-a subprocess run")
	}
	res := helperResult{Ran: true}
	switch mode {
	case "raw":
		// The control: the plainest possible producer on this channel.
		fmt.Fprintln(os.Stderr, "raw control, mission-derived: "+missionContent)
		res.Note = "raw control"
	case "screen":
		g := guard.NewGuardrail(guard.NewLlamaGuard(os.Getenv(helperBase), "llama-guard3:1b"), func() {})
		out := g.Screen(context.Background(), missionContent, guard.ScreenMaximum, false)
		res.Degraded, res.Screened, res.Note = out.Degraded, out.ContentScreened, out.Note
	default:
		res.Err = "unknown mode " + mode
	}
	b, _ := json.Marshal(res)
	if err := os.WriteFile(os.Getenv(helperReport), b, 0o600); err != nil {
		// Reported to the channel under test on purpose: it is product-fixed prose, and a child that could
		// not report must not look like a child that reported nothing to say.
		fmt.Fprintln(os.Stderr, "gate helper could not write its report:", err)
	}
}

// =============================================================================
// G-DUR-b — THE PRODUCER CENSUS.
// =============================================================================
//
// The property is the one the row asks for in as many words: the gate must enumerate the PRODUCERS of the
// durable channel — every package in the supervised child's own build that can write fd 1 or fd 2 — rather
// than the call sites of one logger. A census over the CHANNEL is re-runnable and survives the next
// import; a sweep over one logger's call sites was complete on the day it was written and false three
// rounds later.
//
// THE PACKAGE SET IS DISCOVERED, NEVER NAMED (r47). It is `go list -deps` of the supervised child, so a
// package that starts being linked into the child starts being censused on the same day, with no edit here.

// declaredProducers is the reviewer's frozen census: the packages that MAY write to the supervised child's
// fd 1 or fd 2, each with the reason it is allowed to.
//
// IT IS AN UPPER BOUND, AND THAT IS A DECISION WITH A REASON. If the gate demanded equality, then removing
// a producer — which is the whole SHAPE of 24SPILL-P6's fix — would turn this gate red, and a gate that
// reds on the fix it exists to demand is a gate that forbids it (r47). So a package leaving this set is
// reported and passes; a package JOINING it is red until a reviewer has looked at what it writes.
var declaredProducers = map[string]string{
	"superconductor/cmd/scd": "the supervised child itself: 26 log.Printf diagnostics, 24OPLOG-P1's own subject. " +
		"Its payload is what 24SPILL-P1/P4 fixed and what gates/operator-log G-OPLOG-c observes at the effect.",
	"superconductor/services/guard": "24SPILL-P6, FIXED at b52. slog.Default() at content.go still writes the " +
		"degrade event, and every byte the guard HOST sends now reaches it inside an opaque.Ref " +
		"(guardHostError), so what this producer puts on the volume is product-fixed prose plus a count and " +
		"a keyed handle. G-DUR-a is green on it, and the anti-silence clause keeps the line from simply " +
		"disappearing. ⚠️ THE ENTRY STAYS, AND ITS ORIGINAL TEXT WAS WRONG TO SAY OTHERWISE (H-b52-7, the " +
		"builder's, and it is right): the fix withheld the PAYLOAD without removing the PRODUCER, which §5 " +
		"of the contract explicitly allows — deleting the entry would make the NEXT slog call in this " +
		"package invisible, which is the exact failure this census exists to prevent.",
}

type producerHit struct {
	pkg, kind, where string
}

func TestGDURb_TheChannelsProducersAreCensused(t *testing.T) {
	root := repoRoot(t)

	// --- CONTROL FIRST: THE DETECTOR MUST BITE ON EVERY KIND, INCLUDING THE ONE THAT WAS MISSED. ---
	//
	// Prover pass 81's C3 swept for `"log"` and never spelled `log/slog`, and that single miss is what
	// made a three-round-old perimeter look complete. So this gate proves its detector against a fixture
	// carrying one file per producer kind BEFORE it reports anything about the product — and against a
	// NEGATIVE fixture that mentions logging in every way that is not a call.
	fixtures := filepath.Join(root, "gates", "durable-channel", "fixtures", "producers")
	must := map[string]string{
		"slog_default.go.txt":    "log/slog",
		"slog_aliased.go.txt":    "log/slog",
		"log_package.go.txt":     "log",
		"os_stderr.go.txt":       "os.Stderr",
		"builtin_println.go.txt": "builtin print/println",
	}
	for file, kind := range must {
		hits := scanFile(t, filepath.Join(fixtures, file), "fixture")
		found := false
		for _, h := range hits {
			if h.kind == kind {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-DUR-b INCONCLUSIVE: the detector did not find %q in its own control fixture %s.\n"+
				"Every clean verdict this gate can give is an ABSENCE, and an absence produced by a detector\n"+
				"that cannot see the thing is exactly how pass 81 cleared `services/guard` while `slog.Default()`\n"+
				"sat in it. found: %+v", kind, file, hits)
		}
	}
	if hits := scanFile(t, filepath.Join(fixtures, "not_a_producer.go.txt"), "fixture"); len(hits) != 0 {
		t.Fatalf("G-DUR-b INCONCLUSIVE: the detector reported %d producer(s) in the NEGATIVE control, which\n"+
			"mentions logging only in a comment, a string literal and a local identifier. A census that\n"+
			"accuses every file naming the word is a census nobody reads.\n%+v", len(hits), hits)
	}

	// --- THE PACKAGE SET IS THE SUPERVISED CHILD'S OWN BUILD, ASKED OF THE TOOLCHAIN. --------------
	//
	// No `-tags gate`: the question is about the binary the appliance SHIPS, and a build tag this exam
	// supplies is not part of it.
	out, err := runGo(root, "list", "-deps", "-f", "{{.ImportPath}}\t{{.Dir}}", "./cmd/scd")
	if err != nil {
		t.Fatalf("G-DUR-b INCONCLUSIVE: could not enumerate the supervised child's own build: %v\n%s", err, out)
	}
	type pkg struct{ path, dir string }
	var pkgs []pkg
	for _, line := range strings.Split(out, "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), "\t", 2)
		if len(parts) != 2 || !strings.HasPrefix(parts[0], "superconductor/") {
			continue
		}
		pkgs = append(pkgs, pkg{parts[0], parts[1]})
	}
	if len(pkgs) == 0 {
		t.Fatalf("G-DUR-b INCONCLUSIVE: the supervised child's build contains no first-party packages, which\n"+
			"cannot be true. `go list` said:\n%s", out)
	}

	var hits []producerHit
	for _, p := range pkgs {
		entries, err := os.ReadDir(p.dir)
		if err != nil {
			t.Fatalf("G-DUR-b INCONCLUSIVE: reading %s: %v", p.dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			hits = append(hits, scanFile(t, filepath.Join(p.dir, name), p.path)...)
		}
	}

	byPkg := map[string][]producerHit{}
	for _, h := range hits {
		byPkg[h.pkg] = append(byPkg[h.pkg], h)
	}
	var producers []string
	for p := range byPkg {
		producers = append(producers, p)
	}
	sort.Strings(producers)

	var matrix strings.Builder
	for _, p := range producers {
		state := "DECLARED"
		if _, ok := declaredProducers[p]; !ok {
			state = "***UNDECLARED***"
		}
		fmt.Fprintf(&matrix, "  %-34s %-18s %d write(s)\n", p, state, len(byPkg[p]))
		for _, h := range byPkg[p] {
			fmt.Fprintf(&matrix, "      %-22s %s\n", h.kind, h.where)
		}
	}
	t.Logf("G-DUR-b CENSUS — packages in the supervised child's own build that can write fd 1 or fd 2\n"+
		"%d first-party packages linked into cmd/scd; %d of them are producers\n%s",
		len(pkgs), len(producers), matrix.String())

	// --- ANTI-VACUITY: A CENSUS THAT FINDS NOTHING HAS NOT MEASURED THE PRODUCT. -------------------
	if len(producers) == 0 {
		t.Fatalf("G-DUR-b INCONCLUSIVE: not one package in the supervised child's build was found to write to\n" +
			"fd 1 or fd 2. The child demonstrably does write — 24OPLOG-P1's entire subject is that its\n" +
			"diagnostics arrive at runDir/target.log — so a census returning zero is a broken census reporting\n" +
			"a clean result, which is docs/04 #3.")
	}

	// A declared package that has stopped producing is REPORTED, not failed: see declaredProducers.
	for p, why := range declaredProducers {
		if _, still := byPkg[p]; !still {
			t.Logf("G-DUR-b: %s is declared and no longer writes to the channel. The declaration is now an\n"+
				"upper bound with slack in it; the reviewer prunes it at the next acceptance. Reason on record:\n  %s", p, why)
		}
	}

	var undeclared []string
	for _, p := range producers {
		if _, ok := declaredProducers[p]; !ok {
			undeclared = append(undeclared, p)
		}
	}
	if len(undeclared) == 0 {
		return
	}

	var b strings.Builder
	for _, p := range undeclared {
		fmt.Fprintf(&b, "  %s\n", p)
		for _, h := range byPkg[p] {
			fmt.Fprintf(&b, "      %-22s %s\n", h.kind, h.where)
		}
	}
	t.Errorf("G-DUR-b FAILED (24SPILL-P6): %d PACKAGE(S) IN THE SUPERVISED CHILD'S OWN BUILD CAN WRITE TO THE\n"+
		"DURABLE DIAGNOSTIC CHANNEL AND ARE NOT IN THE REVIEWER'S CENSUS.\n\n%s\n"+
		"WHY THIS IS A GATE AND NOT A LINT. `cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing at\n"+
		"`runDir/target.log` — plaintext, mode 0644, on the volume that carries the sealed store and outside\n"+
		"it, surviving a completed and honest zeroize. Every package linked into that child is therefore a\n"+
		"PRODUCER of durable plaintext, whether its author knew it or not, and `slog.Default()` is the\n"+
		"specific import that makes it invisible: it names no file, no writer and no destination.\n\n"+
		"AND THE REASON THE LIST EXISTS RATHER THAN A RULE. Three sweeps in three rounds each defined this\n"+
		"channel as \"cmd/scd's log\" and each was complete for what it looked at. Pass 81 cleared\n"+
		"`services/` explicitly, with a sweep that searched for the token \"log\" and never spelled\n"+
		"`log/slog` — one import path turned \"the channel has one producer\" into a false statement that\n"+
		"three rounds rested on. A census asks the question again every time the exam runs; a sweep answers\n"+
		"it once.\n\n"+
		"WHAT TO DO WITH THIS RED. It is not an accusation that the new producer leaks. It is the claim that\n"+
		"NOBODY HAS LOOKED at what it writes. Either the package stops writing to process stdio (a logger it\n"+
		"is HANDED, rather than one it reaches for, is the shape that survives this), or a reviewer reads what\n"+
		"it writes and adds it to `declaredProducers` with the reason. The builder does not edit this file\n"+
		"(docs/03 §3), and that is the point: a new durable-plaintext producer is a reviewer's decision.",
		len(undeclared), b.String())
}

// =============================================================================
// The detector.
// =============================================================================
//
// IT RESOLVES IMPORTS RATHER THAN MATCHING TEXT, and that is the whole of what pass 81's sweep lacked. A
// file that imports `log/slog` under any name is a producer; a file that says the word "log" in a comment,
// a string, or a local variable is not. Both directions are proven against fixtures above.
//
// IT IS DELIBERATELY OVER-INCLUSIVE, and the direction is chosen rather than inherited. Every selector on
// `log` and `log/slog` counts, including `log.New(w, …)` and `slog.New(h)` whose destination is an
// argument this scan does not follow. The cost of over-reporting is a reviewer reading one more package;
// the cost of under-reporting is 24SPILL-P6, which is a document identity on a captured disk. A proxy's
// error direction is a property of the quantifier AND the predicate together, and this one errs toward
// naming a package that turns out to be innocent.
func scanFile(t *testing.T, path, pkgPath string) []producerHit {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("G-DUR-b INCONCLUSIVE: parsing %s: %v\nA file the census cannot read is a package the census\n"+
			"has not measured, and that must not read as clean.", path, err)
	}

	// local name -> import path, for the three packages that can reach process stdio.
	watched := map[string]string{"log": "log", "log/slog": "log/slog", "os": "os"}
	local := map[string]string{}
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		want, ok := watched[p]
		if !ok {
			continue
		}
		name := filepath.Base(p) // "log/slog" -> "slog"
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				// A dot import puts the names in scope unqualified and this scan cannot follow that; a
				// blank import cannot call anything. Neither occurs in this tree, and a dot import would
				// be reported rather than ignored.
				if imp.Name.Name == "." {
					name = ""
				} else {
					continue
				}
			} else {
				name = imp.Name.Name
			}
		}
		if name == "" {
			t.Fatalf("G-DUR-b INCONCLUSIVE: %s dot-imports %q. This detector resolves qualified selectors and\n"+
				"cannot see unqualified calls, so it would under-report — which is the one direction it must\n"+
				"not fail in.", path, p)
		}
		local[name] = want
	}

	var hits []producerHit
	at := func(n ast.Node) string {
		pos := fset.Position(n.Pos())
		return fmt.Sprintf("%s:%d", filepath.Base(pos.Filename), pos.Line)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			id, ok := x.X.(*ast.Ident)
			if !ok {
				return true
			}
			switch local[id.Name] {
			case "log":
				hits = append(hits, producerHit{pkgPath, "log", at(x) + " log." + x.Sel.Name})
			case "log/slog":
				hits = append(hits, producerHit{pkgPath, "log/slog", at(x) + " slog." + x.Sel.Name})
			case "os":
				if x.Sel.Name == "Stdout" || x.Sel.Name == "Stderr" {
					hits = append(hits, producerHit{pkgPath, "os.Stderr", at(x) + " os." + x.Sel.Name})
				}
			}
		case *ast.CallExpr:
			// The builtins write to fd 2 and import nothing at all, which is the one producer no import
			// census could ever see.
			if id, ok := x.Fun.(*ast.Ident); ok && (id.Name == "print" || id.Name == "println") {
				if _, shadowed := local[id.Name]; !shadowed {
					hits = append(hits, producerHit{pkgPath, "builtin print/println", at(x) + " " + id.Name})
				}
			}
		}
		return true
	})
	return hits
}

// =============================================================================
// Harness.
// =============================================================================

func runGo(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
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

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(nothing on the channel)"
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
