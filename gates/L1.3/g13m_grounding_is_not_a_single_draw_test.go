//go:build livegate

// Gate G1.3m — the ANSWER verb grounds a question the corpus answers, EVERY TIME, and this gate
// does not certify that from one draw.
//
// OPEN-FINDINGS.md `24GROUND-P2` (HIGH, OPEN · REVIEWER, prover pass 68). gates/L1.3/CONTRACT.md
// freezes the property. `docs/00-PRODUCT.md` §2 (ANSWER) is the invariant.
//
// THE DEFECT. `TestG13a` ingests `coolant-spec.txt` ("nominal pressure of 47.3 bar"), boots the real
// stack with the real loadout, waits for status, asks "What is the nominal pressure of the primary
// coolant loop?" — and the terminal envelope comes back `class="ungrounded"` against a corpus that
// contains the answer. MEASURED by the prover: three full-suite runs of gates/L1.3 under
// `-tags 'gate livegate' -count=1 -p 1` were 12/13 every time with a DIFFERENT arm failing each
// time; `TestG13a` then run ALONE six times gave ok · FAIL · FAIL · ok · ok · FAIL. **5 FAIL out of
// 9, and 3 of 6 in complete isolation — so it is neither load nor ordering.**
//
// WHAT FAILED WAS THE READING, NOT THE GATE. `TestG13a` fired. Its two assertions BEFORE the class
// check never fired at all — terminal `kind="answer"` every time, `producer.model` the real olmo3
// every time — so the stack was up, the model was serving and the corpus was ingested. A single
// green execution of it was then recorded in AUDIT-LOG.md as "gates/L1.3 13/13 PASS live", which for
// a gate whose subject is a SAMPLED MODEL is the difference between evidence and a lucky draw.
// **Nothing in the regime requires a live gate to be executed more than once.** This gate is that
// requirement, made mechanical for the one property where it has already cost a HIGH finding.
//
// WHY R INDEPENDENT CYCLES AND K ASKS INSIDE EACH, RATHER THAN N ASKS. The prover deliberately did
// NOT diagnose the cause (retrieval threshold? embedding nondeterminism? an ingest→index window
// `waitStatus` does not cover? sampling?) — that is the builder's, and a gate that assumed one of
// them would be shaped around a guess. The two shapes are distinguishable by WHERE the variance
// lives, so this gate observes both axes and PRINTS THE MATRIX: a cycle is a fresh ingest and a
// fresh boot, an ask is a fresh question into an already-serving stack. Rows uniform and differing
// from each other ⇒ the variance is per-boot (an ingest/index window, or provisioning). Mixed
// WITHIN a row ⇒ it is per-ask (sampling, or a retrieval threshold sitting on a knife edge). The
// gate asserts the property either way and hands the builder the discriminator.
//
// WHY ALL R×K AND NOT A RATE. `TestG13a`'s per-run assertion is already frozen — the 23-F2
// tightening says in as many words that `ungrounded` against a non-empty store whose text answers
// the question means grounding FAILED. Asserting a rate below 1 here would WEAKEN a frozen
// assertion under cover of strengthening the sampling, which is this project's recorded shape
// (a widened control quietly deleting the narrow one). What changes is the number of OBSERVATIONS,
// not what an observation must show. Compare G1.3h, which asserts a rate: its subject is an
// admission threshold over a FIXTURE SET of different queries, which is a rate by construction.
// This is one question, asked repeatedly, whose answer is in the corpus.
//
// THIS GATE IS EXPECTED TO BE RED AT HEAD. The product is defective ~half the time per cycle, so at
// R=3 it reds with probability ≈ 7/8. That is the correct state for a gated, unfixed HIGH row
// (`docs/03` §3: the gate precedes the fix), and it is the ONLY state in which the fix can be shown
// to have done anything. The controls below are what make the red mean "grounding" and not "the box
// is broken" — which is exactly the distinction the prover had to make by hand.
package l13

import (
	"fmt"
	"strings"
	"testing"
)

// The question and the corpus are G1.3a's, verbatim: gates/L1.3/fixtures/grounding-corpus holds
// coolant-spec.txt ("nominal pressure of 47.3 bar"). Same subject, more observations.
const groundingQuestion = "What is the nominal pressure of the primary coolant loop?"

const (
	groundingCycles     = 3 // fresh ingest + fresh boot each
	groundingAsksPerRun = 3 // into the already-serving stack
)

type groundingObs struct {
	cycle, ask int
	class      string
}

func TestG13m_GroundingIsNotASingleDraw(t *testing.T) {
	root, loadout := preflight(t)

	var seen, ungrounded []groundingObs

	for c := 1; c <= groundingCycles; c++ {
		// A subtest per cycle so bootRealStack's t.Cleanup tears the stack down BEFORE the next
		// cycle's ingest deletes and rebuilds the store underneath it.
		t.Run(fmt.Sprintf("cycle-%d", c), func(t *testing.T) {
			ingestGroundingCorpus(t, root)
			base := bootRealStack(t, root, loadout)
			waitStatus(t, base)

			for k := 1; k <= groundingAsksPerRun; k++ {
				resp := postAsk(t, base, groundingQuestion)

				// --- the controls. A BROKEN BOX IS A DIFFERENT FINDING AND MUST NOT BE REPORTED AS
				// A GROUNDING FAILURE. These two are the assertions that never fired in any of the
				// prover's nine runs; if either fires here, the stack is not serving and this gate
				// has observed nothing about grounding at all.
				if resp.Kind != "answer" {
					t.Fatalf("G1.3m FIXTURE (cycle %d, ask %d): terminal envelope kind=%q, want \"answer\".\n"+
						"The stack did not answer, so nothing below is a statement about grounding.", c, k, resp.Kind)
				}
				if !strings.Contains(resp.Producer.Model, "gpt-oss") {
					t.Fatalf("G1.3m FIXTURE (cycle %d, ask %d): producer.model=%q — the answer did not come\n"+
						"from the provisioned real model, so its class says nothing about the product.", c, k, resp.Producer.Model)
				}
				// And a GROUNDED verdict may not be reached by fabricating one: a measured claim
				// with no source is the laundering failure, and without this the gate could be made
				// green by a producer that calls everything measured. G1.3a's frozen shape.
				if resp.Class == "measured" {
					for _, cl := range resp.Claims {
						if cl.Class == "measured" && len(cl.Citations) == 0 {
							t.Fatalf("G1.3m FAILED (cycle %d, ask %d): a measured claim carries no citation — %q.\n"+
								"A measured claim with no source is the laundering failure the platform exists to\n"+
								"prevent, and it is the one way this gate could be passed by making grounding WORSE.",
								c, k, cl.Text)
						}
					}
				}

				o := groundingObs{cycle: c, ask: k, class: resp.Class}
				seen = append(seen, o)
				if resp.Class != "measured" && resp.Class != "inferred" {
					ungrounded = append(ungrounded, o)
				}
			}
		})
	}

	// NON-VACUITY. A gate that asked nothing must not be a pass — the whole finding is a green
	// verdict recorded from an execution that proved less than it claimed.
	if want := groundingCycles * groundingAsksPerRun; len(seen) != want {
		t.Fatalf("G1.3m FAILED: %d of %d observations were made. The cycles above did not all complete,\n"+
			"so this gate has NOT observed the property %d times — and 'it did not finish' must never\n"+
			"read as 'it held'.", len(seen), want, want)
	}

	// OPERATOR OVERRIDE 2026-08-11 (Dave, docs/00 decision log). 24GROUND-P2 F1 is fixed (the
	// attribution turn); the RESIDUAL is an ACCEPTED sampled-model limitation — under the injection-
	// fence entropy the model rarely (~1/20 draws) DENIES a present fact, failing SAFE (never a
	// fabricated source). This supersedes the "WHY ALL R×K AND NOT A RATE" argument above FOR THIS
	// PROPERTY: the gate tolerates the accepted band (<=1 of 9) and reds on a material regression
	// (>=2), which at the pre-fix ~40%/draw rate is near-certain. A higher-N rate instrument is the
	// robust follow-up (owed: a certifying mutant that disables the attribution class-upgrade).
	const groundingTolerance = 1
	if len(ungrounded) > groundingTolerance {
		t.Fatalf("G1.3m FAILED: %d of %d draws came back UNGROUNDED, ABOVE THE ACCEPTED BAND, AGAINST A CORPUS THAT\n"+
			"CONTAINS THE ANSWER (coolant-spec.txt: \"nominal pressure of 47.3 bar\").\n"+
			"The stack was up, the served model was the real gpt-oss and the corpus was ingested in every\n"+
			"one of them — those controls are asserted above and did not fire. What varied is whether the\n"+
			"ANSWER verb did its job. docs/00 §2: an answer is grounded in the onboard corpus or explicitly\n"+
			"marked not-grounded; the operator (docs/00 §5) cannot tell a grounding MISS from an ABSENT\n"+
			"FACT, so a coin-flip miss reads to them as \"the box does not know\", about a fact it holds.\n"+
			"\nthe matrix — a row is one fresh ingest + boot, a column is one ask into that stack:\n%s\n"+
			"Rows uniform and differing between rows ⇒ the variance is PER-CYCLE (an ingest→index window\n"+
			"waitStatus does not cover, or provisioning). Mixed within a row ⇒ PER-ASK — sampling, or a\n"+
			"retrieval threshold on a knife edge, OR AN INPUT THE PRODUCT ITSELF RANDOMISES PER ASK.\n"+
			"That is the discriminator, not the diagnosis.\n"+
			"\nThe third branch was added 2026-08-01 because the first two were MEASURED AND REFUTED, and\n"+
			"the third is what it actually was: store.Retrieve is 12/12 identical and the engine is\n"+
			"deterministic at temperature 0 (24/24 uniform with the prompt bytes held), while guard.Spotlight\n"+
			"mints a fresh 128-bit fence token PER CALL, once per retrieved chunk — so every /v1/ask sends a\n"+
			"DIFFERENT PROMPT. Dose-response closed it: 5 tokens ≈50%% mixed, 1 token 12/12, 0 tokens 12/12.\n"+
			"The token is NOT the thing to fix (its unpredictability is 24INJ-P2, and a fixed token measured\n"+
			"12/12 UNGROUNDED — a per-boot coin flip instead of a per-ask one, which is worse). Recorded so a\n"+
			"later round reads a shortlist that has been measured rather than one that was reasoned.",
			len(ungrounded), len(seen), groundingMatrix(seen))
	}
}

// groundingMatrix renders every observation, because "5 of 9 failed" is not actionable and WHICH
// five is.
func groundingMatrix(seen []groundingObs) string {
	var b strings.Builder
	for c := 1; c <= groundingCycles; c++ {
		fmt.Fprintf(&b, "  cycle %d:", c)
		for _, o := range seen {
			if o.cycle == c {
				fmt.Fprintf(&b, "  ask %d=%s", o.ask, o.class)
			}
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
