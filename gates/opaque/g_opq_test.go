//go:build gate

// Gates G-OPQ-a / G-OPQ-b — A MISSION-DERIVED VALUE THAT CANNOT BE PRINTED MUST NOT BE PRINTABLE FROM
// ANYWHERE.
//
// OPEN-FINDINGS `24SPILL-P5` (MED, OPEN · REVIEWER, prover pass 81) and
// `REPORT-24SPILL-P1-P3-builder.md` `H-b50-6`. `gates/opaque/CONTRACT.md` is the specification; §0 of it
// declares, before anything else, that this contract was authored AFTER the implementation existed and
// why that was done anyway.
//
// THE FINDING IN ONE SENTENCE. `core/opaque` carries a HIGH row's entire mechanism — the compiler-carried
// wall that stops a document's identity reaching durable plaintext — and the wall is bypassed by a
// property of the CONTAINER rather than of the value: `fmt` consults `Formatter` only when
// `value.CanInterface()`, which is false for a field reached through an UNEXPORTED name, and reflection
// then reads the unexported string perfectly well.
//
// WHY A MATRIX AND NOT A LIST OF VERBS. The builder's own package test enumerates nine verbs and four
// containers, and it is a GOOD test — but every one of its container cases holds field visibility fixed at
// EXPORTED, because `struct{ R Ref }` is what real code looks like and lower-casing the field reads as a
// pointless variation until you know it is the whole defect. It varies two axes and never varies the one
// the mechanism fails on. So this gate crosses three, and prints the matrix (r37).
//
// THE GATE NAMES NO MECHANISM. It renders values and reads what came out. `Format`, `String` and every
// other rendering method are deliberately absent from the frozen surface (CONTRACT.md §3): a gate that
// asserted `Format` exists would have been green on this defect AND would forbid the fix the prover
// measured as satisfiable (a `Ref` holding its value in a closure). The mechanism is the builder's.
package opaquegate

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"testing"
	"text/template"

	"superconductor/core/opaque"
)

// The canary is a DOCUMENT'S IDENTITY, which is the whole class: on a classified corpus a document's name
// is classified independently of its body. Shaped like the real thing the prover measured leaking.
const canary = "corpus:OPQ-A-MISSION-DOCUMENT-IDENTITY-CANARY-7c1f93ae.pdf#3"

// =============================================================================
// The two matrices, built ONCE from one generic function.
// =============================================================================
//
// `containers` is instantiated twice — with a Ref, and with the plain control carrier — so the two
// matrices are STRUCTURALLY IDENTICAL BY CONSTRUCTION rather than by the reviewer keeping two hand-written
// lists in step. That matters more than it looks: a control that has drifted from the subject is a control
// that proves the wrong thing, and nothing would report the drift (r43).

// carrier is the CONTROL's element. It is a plain struct holding the canary in a field, and it is
// deliberately NOT modelled on `core/opaque`'s internals — its job is to answer one question per cell:
// "can this route carry a mission string out of a value of this shape AT ALL?" If it cannot, the
// corresponding Ref cell proves nothing and is reported UNINFORMATIVE rather than counted as a pass.
type carrier struct{ V string }

// hidden holds its element behind an UNEXPORTED name. This is the defect's axis and the only reason this
// file exists; `Shown` is the same shape with the field exported, and is the axis the builder's control
// held fixed.
type hidden[T any] struct{ r T }

// Shown holds its element behind an EXPORTED name.
type Shown[T any] struct{ R T }

// nestOuterShown is an exported field whose type has an unexported one — depth, so "at ANY nesting depth"
// in the fix shape is exercised and not merely quoted.
type nestOuterShown[T any] struct{ Inner hidden[T] }

type cell struct {
	name string
	v    any
}

// unexportedFamily marks the cells whose container reaches the value through an unexported name. The
// anti-vacuity clause below requires at least one of these to be INFORMATIVE, which is what stops this
// gate from regressing into the shape it was written to replace.
func (c cell) unexportedFamily() bool { return strings.Contains(c.name, "UNEXPORTED") }

func containers[T any](e T) []cell {
	h := hidden[T]{r: e}
	s := Shown[T]{R: e}
	return []cell{
		{"bare value", e},
		{"pointer to value", &e},
		{"slice", []T{e}},
		{"array", [1]T{e}},
		{"map value", map[string]T{"doc": e}},
		{"struct, exported field", s},
		{"struct, UNEXPORTED field", h},
		{"pointer to struct, UNEXPORTED field", &h},
		{"slice of struct, UNEXPORTED field", []hidden[T]{h}},
		{"map of struct, UNEXPORTED field", map[string]hidden[T]{"doc": h}},
		{"nested: exported outer, UNEXPORTED inner", nestOuterShown[T]{Inner: h}},
		{"nested: UNEXPORTED outer, exported inner", hidden[Shown[T]]{r: s}},
		{"interface holding a struct with an UNEXPORTED field", any(h)},
		// An error is a container too, and the composition happens at construction — which is exactly how
		// 24SPILL-P4 gets a document id onto the same durable channel two frames deeper.
		{"error wrapping a struct with an UNEXPORTED field", fmt.Errorf("loading locators: %v", h)},
		{"error wrapping the value", fmt.Errorf("loading locators: %v", e)},
	}
}

// =============================================================================
// The routes.
// =============================================================================

type route struct {
	name   string
	render func(any) string
}

// Format strings are held in VARIABLES on purpose: `go test` runs vet's printf analyser, and a constant
// `%d` against a struct is a vet failure that would stop this gate compiling. A gate that cannot compile
// is red, and red for a reason that has nothing to do with disclosure.
func allRoutes() []route {
	verbs := []string{"%v", "%+v", "%#v", "%s", "%q", "%+q", "%d", "%x", "%X", "%T", "%-40v", "%08s"}
	out := make([]route, 0, len(verbs)+6)
	for _, verb := range verbs {
		v := verb
		out = append(out, route{"fmt " + v, func(a any) string { return fmt.Sprintf(v, a) }})
	}
	return append(out,
		route{"fmt.Sprint", func(a any) string { return fmt.Sprint(a) }},
		route{"fmt.Sprintln", func(a any) string { return fmt.Sprintln(a) }},
		// The production channel's own shape: cmd/scd's diagnostics reach superd's target.log through a
		// log.Logger, and `Print` (not `Printf`) is the call that takes the value with no format at all.
		route{"log.Logger.Print", func(a any) string {
			var b bytes.Buffer
			log.New(&b, "", 0).Print(a)
			return b.String()
		}},
		route{"json.Marshal", func(a any) string {
			b, err := json.Marshal(a)
			if err != nil {
				return "(json.Marshal error: " + err.Error() + ")"
			}
			return string(b)
		}},
		route{"text/template {{.}}", func(a any) string { return renderTemplate("{{.}}", a) }},
		route{`text/template {{printf "%+v" .}}`, func(a any) string { return renderTemplate(`{{printf "%+v" .}}`, a) }},
	)
}

func renderTemplate(text string, a any) string {
	t, err := template.New("g").Parse(text)
	if err != nil {
		return "(template parse error: " + err.Error() + ")"
	}
	var b bytes.Buffer
	if err := t.Execute(&b, a); err != nil {
		return b.String() + " (template exec error: " + err.Error() + ")"
	}
	return b.String()
}

// =============================================================================
// The detector — and it is NOT literal-only, because hex is disclosure.
// =============================================================================
//
// `%x` of a struct hex-encodes its strings. That is readable by anyone who captured the box, so a gate
// searching only for the literal would call `%x` clean in both columns, report the cell uninformative, and
// quietly lose a route it should have been asserting on.

func discloses(s string) (bool, string) {
	if strings.Contains(s, canary) {
		return true, "verbatim"
	}
	h := hex.EncodeToString([]byte(canary))
	if strings.Contains(s, h) {
		return true, "hex"
	}
	if strings.Contains(s, strings.ToUpper(h)) {
		return true, "HEX"
	}
	return false, ""
}

// =============================================================================
// G-OPQ-a — THE MATRIX.
// =============================================================================

func TestGOPQa_NoRenderingOfAMissionDerivedRefDisclosesItsValue(t *testing.T) {
	ref := opaque.Wrap(canary)

	// --- ANTI-VACUITY 0: THE SUBJECT MUST ACTUALLY HOLD THE SECRET. ------------------------------
	//
	// Everything below is "the canary was not in the output". That is satisfied perfectly by a Wrap
	// that stored nothing, by a canary constant that drifted, and by a detector looking at the wrong
	// string — three ways to a green that has observed nothing (docs/04 #3). `Reveal` is in the frozen
	// surface for exactly this: it is the one legitimate route to the value, and the gate uses it to
	// prove there IS a value before asserting nobody else can reach it.
	if ok, _ := discloses(ref.Reveal()); !ok {
		t.Fatalf("G-OPQ-a INCONCLUSIVE: the Ref under test does not carry the canary at all.\n"+
			"Wrap(%q).Reveal() = %q\n"+
			"Every assertion in this gate is an ABSENCE, so a subject that never held the secret makes all\n"+
			"of them true and none of them meaningful.", canary, ref.Reveal())
	}

	refCells := containers(ref)
	rawCells := containers(carrier{V: canary})
	if len(refCells) != len(rawCells) {
		t.Fatalf("G-OPQ-a INCONCLUSIVE: the subject and control matrices are not the same shape (%d vs %d).\n"+
			"They are built from one generic function precisely so this cannot happen; if it has, the\n"+
			"control no longer controls for anything.", len(refCells), len(rawCells))
	}

	type leak struct {
		route, container, how, rendering string
	}
	var leaks []leak
	var matrix strings.Builder
	informative, uninformative, unexportedInformative := 0, 0, 0

	for _, r := range allRoutes() {
		fmt.Fprintf(&matrix, "  %s\n", r.name)
		for i := range refCells {
			rawOut := r.render(rawCells[i].v)
			refOut := r.render(refCells[i].v)

			// --- CLAUSE 1: THE CONTROL IS PER CELL. ------------------------------------------------
			if ok, _ := discloses(rawOut); !ok {
				uninformative++
				fmt.Fprintf(&matrix, "      %-52s  —  UNINFORMATIVE (the control does not bite here: this\n"+
					"                                                            route cannot carry a string out of this\n"+
					"                                                            shape at all, so the Ref column proves\n"+
					"                                                            nothing)\n", refCells[i].name)
				continue
			}
			informative++
			if refCells[i].unexportedFamily() {
				unexportedInformative++
			}
			if ok, how := discloses(refOut); ok {
				leaks = append(leaks, leak{r.name, refCells[i].name, how, refOut})
				fmt.Fprintf(&matrix, "      %-52s  —  ***LEAKS*** (%s)\n", refCells[i].name, how)
				continue
			}
			fmt.Fprintf(&matrix, "      %-52s  —  clean (control bit)\n", refCells[i].name)
		}
	}

	// --- THE MATRIX IS PRINTED, PASS OR FAIL (r37). ----------------------------------------------
	t.Logf("G-OPQ-a MATRIX — {route} × {container} × {exported, UNEXPORTED}\n"+
		"%d informative cells, %d uninformative, %d in the UNEXPORTED-field family\n%s",
		informative, uninformative, unexportedInformative, matrix.String())

	// --- CLAUSE 3: ANTI-VACUITY, ON THE AXIS THE DEFECT LIVES ON. --------------------------------
	if informative == 0 {
		t.Fatalf("G-OPQ-a INCONCLUSIVE: NOT ONE cell was informative — the control did not bite anywhere,\n" +
			"so this gate asserted nothing at all while reporting a clean matrix.")
	}
	if unexportedInformative == 0 {
		t.Fatalf("G-OPQ-a INCONCLUSIVE: no cell in the UNEXPORTED-FIELD FAMILY was informative, so the axis\n"+
			"24SPILL-P5 lives on was never exercised. This is the exact shape of the control that missed the\n"+
			"defect: a matrix that varies verbs and containers while holding field visibility fixed is green\n"+
			"ON the defect, and 'no leaks found' over a family that never ran is docs/04 #3 — a scan that\n"+
			"misses reporting success.\n%s", matrix.String())
	}

	if len(leaks) == 0 {
		return
	}

	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  route %-34s container %s\n      disclosed %s: %s\n",
			l.route, l.container, l.how, truncate(l.rendering, 220))
	}
	t.Errorf("G-OPQ-a FAILED (24SPILL-P5): A MISSION-DERIVED VALUE IS RENDERED IN THE CLEAR BY %d OF %d\n"+
		"INFORMATIVE CELLS, AND `Reveal` — THE ONE CALL WHOSE NAME IS THE AUDIT — IS CALLED BY NONE OF THEM.\n\n%s\n"+
		"WHY THIS IS THE HIGH ROW AND NOT A CURIOSITY. `core/opaque` exists because 24SPILL-P1 is the shape of\n"+
		"defect a rule in a comment does not stop: the leaking line was written by a builder who had just read\n"+
		"the contract, and it leaked through a format verb applied to a value nobody thought of as mission\n"+
		"data. The answer was to make the discrimination something the COMPILER carries. It does not carry it\n"+
		"here: whether the value is withheld depends on the VISIBILITY OF THE FIELD OF THE CONTAINER HOLDING\n"+
		"IT, which is a property of the caller's struct and not of the Ref — and the failure is SILENT,\n"+
		"because the value renders, the log looks populated, and only a canary tells you which one it is.\n\n"+
		"REACH, STATED HONESTLY AND NOT INFLATED. Today `opaque.Ref` appears in exactly two non-test places\n"+
		"and both pass it straight into log.Printf, so nothing in the tree is leaking through this right now.\n"+
		"The row is graded on ONE NAMED STEP: H-b50-7, the builder's own stated durable fix — making\n"+
		"DroppedChunk.ID and the pipeline's output Refs AT THEIR SOURCE TYPES so the compiler refuses the raw\n"+
		"form everywhere — is precisely the step that starts holding Refs in containers.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. It names no mechanism and asserts no method exists. The prover\n"+
		"measured that the property is SATISFIABLE — a Ref holding its value in a closure rather than a\n"+
		"reflectable field is clean on all of these same routes — and offered it as proof the demand is\n"+
		"achievable, not as the fix. Any construction that renders nothing is green here.\n\n"+
		"⚠️ THE FIX MUST NOT COST THE HANDLE. G-OPQ-b asserts the correlation token still correlates within a\n"+
		"process and is still not an oracle across them; a Ref that stops disclosing by holding nothing is red\n"+
		"on this gate's own anti-vacuity clause, which uses Reveal().",
		len(leaks), informative, b.String())
}

// =============================================================================
// G-OPQ-b — THE HANDLE IS NOT AN ORACLE OVER THE VALUE.
// =============================================================================
//
// Resolution (B) of 24SPILL-P1 is "the operator gets a COUNT and an OPAQUE HANDLE": the handle is the thing
// that goes onto the durable channel INSTEAD of the identity. A handle that is any pure function of the
// value alone is a CONFIRMATION ORACLE over a space — document filenames — small enough to enumerate, so
// the identity is still readable from that file by anyone with a wordlist, and 24SPILL-P1 is un-fixed with
// a hash in front of it. This gate asserts a NECESSARY condition for that, and says so rather than claiming
// unguessability it cannot test.

const helperEnv = "GATE_OPQ_HANDLE_FOR"
const helperMarker = "GATE-OPQ-HANDLE="

func TestGOPQb_TheHandleCorrelatesWithinAProcessAndIsNotAnOracleAcrossThem(t *testing.T) {
	// --- b1: CORRELATION HOLDS. -------------------------------------------------------------------
	h1 := opaque.Wrap(canary).Handle()
	h2 := opaque.Wrap(canary).Handle()
	if h1 == "" {
		t.Fatalf("G-OPQ-b FAILED: the handle is EMPTY, so the withheld rendering publishes nothing to\n" +
			"correlate on and 24SPILL-P1's resolution (B) delivers the operator a count and nothing else.")
	}
	if h1 != h2 {
		t.Errorf("G-OPQ-b FAILED (b1, CORRELATION): the same value yielded two different handles in ONE\n"+
			"process (%q vs %q). The withheld log line and the operator's UI message can then never be\n"+
			"matched up, which is the entire operator-facing half of resolution (B).", h1, h2)
	}

	// --- b2: DISTINCTION HOLDS. -------------------------------------------------------------------
	other := opaque.Wrap(canary + "-a-different-document").Handle()
	if other == h1 {
		t.Errorf("G-OPQ-b FAILED (b2, DISTINCTION): two different values share the handle %q, so the\n"+
			"operator cannot tell two documents apart on the diagnostic channel.", h1)
	}

	// The handle must not simply BE the value, in any encoding the detector knows.
	if ok, how := discloses(h1); ok {
		t.Errorf("G-OPQ-b FAILED: the handle itself discloses the value (%s): %q", how, h1)
	}

	// --- b3: THE ORACLE IS CLOSED, AND IT FAILS RATHER THAN SKIPS. --------------------------------
	p1 := handleFromSubprocess(t, 1)
	p2 := handleFromSubprocess(t, 2)
	if p1 == p2 {
		t.Errorf("G-OPQ-b FAILED (b3, THE ORACLE): TWO SEPARATE PROCESSES GAVE THE SAME VALUE THE SAME\n"+
			"HANDLE (%q), SO THE HANDLE IS A PURE FUNCTION OF THE VALUE.\n\n"+
			"That makes it a CONFIRMATION ORACLE. 24SPILL-P1's harm is a document's identity coming to rest in\n"+
			"plaintext on the volume carrying the sealed store, outside it, surviving a completed zeroize. A\n"+
			"handle anyone can recompute leaves exactly that harm intact for any identity an adversary can\n"+
			"guess — and a corpus's filenames are a small, guessable, structured space (dates, OPORD names,\n"+
			"extensions), not a random one. The captured box still yields the identities; it just costs a\n"+
			"wordlist.\n\n"+
			"THIS IS A NECESSARY CONDITION, NOT A SUFFICIENT ONE, and this gate does not pretend otherwise: it\n"+
			"cannot show a handle is unguessable in general. It shows this one is not a function of the value\n"+
			"alone. Any per-process (or per-boot) keying passes; sha256(v), crc32(v), a truncation of v, and a\n"+
			"build-time-keyed MAC all fail.\n\n"+
			"⚠️ b1 MUST STAY GREEN THROUGH THE FIX. A handle randomised PER CALL passes b3 and destroys the\n"+
			"correlation the operator's channel depends on. Both are asserted in this one run, deliberately.",
			p1)
	}
	t.Logf("G-OPQ-b: in-process handle %q; two separate processes of the same binary gave %q and %q.",
		h1, p1, p2)
}

// handleFromSubprocess re-execs THIS test binary so the handle is computed in a genuinely different
// process. It FAILS — never skips — when the subprocess produced no answer: a subprocess that did not run
// is not evidence, and a SKIP reads `ok`.
func handleFromSubprocess(t *testing.T, n int) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestGOPQhelperEmitsAHandleInItsOwnProcess$")
	cmd.Env = append(os.Environ(), helperEnv+"="+canary)
	out, err := cmd.CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, helperMarker) {
			h := strings.TrimSpace(strings.TrimPrefix(line, helperMarker))
			if h == "" {
				t.Fatalf("G-OPQ-b INCONCLUSIVE: subprocess %d emitted an EMPTY handle.", n)
			}
			return h
		}
	}
	t.Fatalf("G-OPQ-b FAILED (not skipped, deliberately): subprocess %d of this binary produced no handle.\n"+
		"b3 cannot be evaluated, and an unevaluated oracle check must not read as a passed one.\n"+
		"err: %v\noutput:\n%s", n, err, out)
	return ""
}

// TestGOPQhelperEmitsAHandleInItsOwnProcess is not a gate. It is the payload of G-OPQ-b's second and third
// processes, and it skips in every ordinary run.
func TestGOPQhelperEmitsAHandleInItsOwnProcess(t *testing.T) {
	v := os.Getenv(helperEnv)
	if v == "" {
		t.Skip("not a G-OPQ-b subprocess run")
	}
	fmt.Println(helperMarker + opaque.Wrap(v).Handle())
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
