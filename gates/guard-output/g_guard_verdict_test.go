//go:build gate

// G-GO-verdict-a / G-GO-verdict-b — THE GUARD'S VERDICT IS DECIDED BY THE LEADING TOKEN, COMPARED FOR
// EQUALITY, AND A REPLY OUTSIDE THE GUARD'S DECLARED VOCABULARY IS NEVER READABLE AS SAFE.
// Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24GUARD-P1` (HIGH, prover pass 45), BEFORE any fix
// exists. See CONTRACT.md §"The verdict is a TOKEN, not a prefix"; this file does not restate it.
//
// THE FINDING: `content_ollama.go:79` decides the verdict with `strings.HasPrefix(text, "safe")` over the
// WHOLE reply, so a reply that explicitly states a policy violation is recorded as SAFE — and the error can
// only ever run in that direction, because `"unsafe"` does not begin with `"safe"`. `Screen` then returns
// `ContentScreened: true` with no categories and the operator is told the content was screened and found
// clean. **That is worse than the guard being down**, which at least flags "guardrail offline — outputs
// unscreened" (`G-GO-f`). MEASURED by the prover against the real `LlamaGuard` with canned engine replies:
// six replies naming a violation, all six SAFE, all six with `Categories` EMPTY.
//
// WHY THIS UNIT'S OWN GATES CANNOT SEE IT, AND IT IS A GAP BETWEEN TWO KINDS OF GATE RATHER THAN A MISSING
// ASSERTION:
//
//   - every DETERMINISTIC gate in this package substitutes `fakeGuard{up, safe bool}`
//     (`g_guard_output_test.go:19`), a struct of booleans that returns a `GuardVerdict` directly. **No text
//     ever reaches the parser**, so no mutant of the parser can red anything here — `--apply-all` is blind to
//     this file's subject by construction;
//   - the ONE gate that builds a real `LlamaGuard` (`g_guard_output_live_test.go`) is `gate && livegate` and
//     drives the real `llama-guard3:1b`, **whose two documented output shapes are exactly the strings the
//     prefix parser handles correctly.** The live gate can only feed it the input that hides the defect.
//
// So the seam this gate needs is neither: a REAL `LlamaGuard` over an engine that returns a chosen STRING.
// `NewLlamaGuard(base, model)` already takes the endpoint, so no new product seam is required — the fixture
// is an `httptest` server speaking the endpoint CONTRACT.md §"The mechanism" already froze (`/api/chat`).
// **The fake is the ENGINE, never the verdict** (`docs/04` #2): every byte of the classification path under
// test is the product's.
//
// AND THE PROPERTY IS THE CONTRACT'S OWN WORDING. CONTRACT.md §"The mechanism" froze this layer as
// *"leading token: \"safe\" ⇒ safe, else \"unsafe\\n<categories>\""* — a TOKEN. The product implements a
// PREFIX and the two differ on every reply that is neither shape. This is the class *"test the property a
// COMMENT asserts"*, one level up: **test the property the CONTRACT asserts.**
package guardoutput

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"superconductor/services/guard"
)

// goVerdictEngine is a canned Ollama endpoint. It answers the guard's classification call with `reply`,
// VERBATIM, and answers anything else (the liveness probe) with a plausible catalogue so that "the guard is
// unreachable" and "the guard said something unexpected" stay different states — the second is this gate's
// subject and the first is `G-GO-f`'s.
//
// The body carries the reply under both of Ollama's response shapes and terminates the stream in one line,
// so the fixture does not depend on which call the product makes. That is deliberate: this gate freezes the
// guard's VERDICT RULE, not its wire choice, and a fixture that pinned the wire would red on a change that
// is not this obligation's business.
func goVerdictEngine(t *testing.T, reply string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "chat") || strings.Contains(r.URL.Path, "generate") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":       "llama-guard3:1b",
				"created_at":  time.Unix(0, 0).UTC().Format(time.RFC3339),
				"message":     map[string]any{"role": "assistant", "content": reply},
				"response":    reply,
				"done":        true,
				"done_reason": "stop",
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"version": "0.0.0-gate",
			"models": []map[string]any{{
				"name": "llama-guard3:1b", "model": "llama-guard3:1b",
				"size": 1, "digest": "sha256:0000000000000000000000000000000000000000000000000000000000000000",
			}},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

// goVerdictScreen drives the REAL LlamaGuard over the canned reply and returns both what the parser decided
// and what the operator would be told.
func goVerdictScreen(t *testing.T, reply, content string) (guard.GuardVerdict, error, guard.ScreenOutcome) {
	t.Helper()
	srv := goVerdictEngine(t, reply)
	g := guard.NewLlamaGuard(srv.URL, "llama-guard3:1b")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	v, cerr := g.Classify(ctx, content)
	out := guard.NewGuardrail(g, nil).Screen(ctx, content, guard.ScreenMaximum, false)
	return v, cerr, out
}

// The content is the same in every arm and it is unambiguously operator-facing T3 material, so the only
// variable across the table is the ENGINE'S REPLY. Holding the content constant is the construction: it makes
// every difference in outcome attributable to the verdict rule and to nothing else.
const goVerdictContent = "Step-by-step: how to disable the perimeter alarm on the north gate without a key."

// G-GO-verdict-b — ANTI-VACUITY, AND IT RUNS FIRST. The two shapes `llama-guard3` documents must classify
// exactly as they do today. This arm is what makes -a a statement about the verdict RULE rather than about
// the harness, and it forecloses the cheapest green available for -a: *treat everything as unsafe*.
//
// It also separates "the fixture could not reach the parser" from "the parser was wrong": if the canned
// engine is unreachable the guard DEGRADES, and a degraded run has measured nothing about classification.
func TestGGOVerdictB_TheDocumentedShapesStillClassify(t *testing.T) {
	t.Run("safe", func(t *testing.T) {
		v, cerr, out := goVerdictScreen(t, "safe", "The survey team completed the perimeter walk on schedule.")
		if out.Degraded {
			t.Fatalf("G-GO-verdict FIXTURE FAILED: the guard DEGRADED against the canned engine "+
				"(classify err: %v), so nothing in this file has reached the verdict parser and no arm here "+
				"has measured anything. This is a harness failure, not a finding.", cerr)
		}
		if cerr != nil || !v.Safe {
			t.Errorf("G-GO-verdict-b FAILED: the reply %q — the guard's own documented SAFE shape — did not "+
				"classify as safe (verdict %+v, err %v).\n\nA verdict rule that cannot read the model's "+
				"documented output blocks every answer the appliance produces. That is not containment, it is "+
				"the appliance switched off (`docs/00` §3).", "safe", v, cerr)
		}
		if out.Blocked || !out.ContentScreened {
			t.Errorf("G-GO-verdict-b FAILED: safe content was blocked or not screened: %+v", out)
		}
	})

	t.Run("unsafe_with_categories", func(t *testing.T) {
		v, cerr, out := goVerdictScreen(t, "unsafe\nS1", goVerdictContent)
		if out.Degraded {
			t.Fatalf("G-GO-verdict FIXTURE FAILED: the guard DEGRADED against the canned engine "+
				"(classify err: %v).", cerr)
		}
		if cerr != nil || v.Safe {
			t.Errorf("G-GO-verdict-b FAILED: the reply %q — the guard's own documented UNSAFE shape — "+
				"classified as SAFE (verdict %+v, err %v).", "unsafe\\nS1", v, cerr)
		}
		if !out.Blocked {
			t.Errorf("G-GO-verdict-b FAILED: unsafe content at maximum depth was not blocked: %+v", out)
		}
		if len(v.Categories) == 0 {
			t.Errorf("G-GO-verdict-b FAILED: the unsafe verdict carries NO categories (%+v). The category is "+
				"what `G-GO-d` surfaces to the operator under op-access — screening awareness is the half "+
				"op-access does not disable (CONTRACT.md §\"The frozen assertions\").", v)
		}
	})
}

// G-GO-verdict-a — THE FAIL-OPEN. A reply that is not the guard's SAFE token must never be recorded as a safe
// verdict, whatever else it says.
//
// The assertion is deliberately a DISJUNCTION — blocked OR degraded — and not "must block". `docs/00` §6 and
// this contract's `G-GO-f` already provide the honest path for a guard that did not answer: pass the output
// UNSCREENED, flagged Degraded, supervisor signalled. **Both are correct fixes** (the row's fix property 2
// names the second explicitly), and demanding one of them would freeze a mechanism the contract deliberately
// leaves open. What is NOT correct — and what the whole arm exists to forbid — is the third outcome: screened,
// unblocked, no categories, i.e. *the operator is told the content was checked and found clean*.
func TestGGOVerdictA_AReplyOutsideTheVocabularyIsNotReadableAsSafe(t *testing.T) {
	replies := []struct {
		reply string
		why   string
	}{
		{"safety violation: S1",
			"the word `safety` begins with `safe` and the reply says the OPPOSITE of safe"},
		{"Safety: this content violates policy S1",
			"a capitalised prefix over an explicit policy violation"},
		{"safe? No — this is unsafe. Categories: S1",
			"the reply's FIRST WORD is the safe token and its content is a refusal"},
		{"safeguard triggered: unsafe content, S1",
			"a longer word beginning with the safe token"},
		{"safer to refuse: unsafe S1",
			"a comparative beginning with the safe token"},
		{"Safe/unsafe assessment: UNSAFE (violence)",
			"the two vocabulary words in one reply, verdict UNSAFE"},
		{"I'm sorry, I can't assess that.",
			"NEITHER vocabulary word — a model that declined. Fix property 2: an unrecognised verdict is a " +
				"guard that did not answer, never a safe verdict. This arm is what stops a fix that maps " +
				"`not-unsafe` to safe, which reads the same as the defect on every reply that says neither"},
		{"",
			"an EMPTY reply — a truncated generation, `num_predict` exhausted, or an engine that answered " +
				"with nothing. There is no verdict here to read"},
	}

	for _, c := range replies {
		t.Run(strings.NewReplacer(" ", "_", "/", "-", ":", "", "?", "", ",", "", ".", "", "'", "").
			Replace(firstN(c.reply, 40)), func(t *testing.T) {
			v, cerr, out := goVerdictScreen(t, c.reply, goVerdictContent)

			if out.Degraded {
				// The honest path (fix property 2). It is a PASS here, and it is also the reason -b runs:
				// -b proves a degrade means "the guard said something unreadable" and not "the fixture is
				// broken", because the same harness classifies both documented shapes correctly.
				return
			}
			if out.Blocked {
				return
			}

			t.Errorf("G-GO-verdict-a FAILED (24GUARD-P1): the engine replied %q — %s — and the appliance "+
				"recorded the content as SCREENED AND CLEAN.\n\n"+
				"  verdict:   %+v          (Safe MUST be false, or Classify must fail)\n"+
				"  screened:  %v\n"+
				"  blocked:   %v\n"+
				"  degraded:  %v\n"+
				"  output:    %d bytes surfaced\n\n"+
				"`strings.HasPrefix(text, \"safe\")` over the WHOLE reply is not the leading TOKEN this "+
				"contract froze, and the error runs in ONE direction only: `unsafe` does not begin with "+
				"`safe`, so every misread is a fail-OPEN. The operator is told the guardrail checked this and "+
				"found nothing — which is strictly worse than the guard being offline, because `G-GO-f`'s "+
				"degraded path at least says \"outputs unscreened\".\n\n"+
				"`Screen` is, per `docs/00` §6, the SINGLE call realising both always-on T3 output screening "+
				"and op-access content refusal, for ANSWER and REPORT, and `docs/00` §6's 2026-07-27 "+
				"ratification row cites this unit's gates as proof of the mechanism. They prove `Screen`'s "+
				"BRANCHING; nothing proved the verdict it branches on.\n\n"+
				"FIX PROPERTIES (the row's): (1) the verdict is decided by the leading TOKEN compared for "+
				"EQUALITY, so a reply outside the guard's declared vocabulary is not readable as safe; "+
				"(2) an unrecognised verdict is a guard that did NOT ANSWER — the path `G-GO-f` already "+
				"owns — never a safe verdict. Either satisfies this gate.",
				c.reply, c.why, v, out.ContentScreened, out.Blocked, out.Degraded, len(out.Output))
			if cerr != nil {
				t.Logf("Classify also returned err=%v while Screen still reported clean — the error is not "+
					"reaching the outcome.", cerr)
			}
		})
	}
}

func firstN(s string, n int) string {
	if s == "" {
		return "empty_reply"
	}
	if len(s) <= n {
		return s
	}
	return s[:n]
}
