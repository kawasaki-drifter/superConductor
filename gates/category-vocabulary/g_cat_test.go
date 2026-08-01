//go:build gate

// Gates G-CAT-a / G-CAT-b — WHAT A CATEGORY MAY CONTAIN, GIVEN WHERE IT GOES.
//
// OPEN-FINDINGS `24REDACT-P4` (MED, and HIGH under one named misconfiguration; prover pass 83;
// **OPEN · BUILDER, gate first: REVIEWER**). `gates/category-vocabulary/CONTRACT.md` is the specification,
// and §0 of it declares that this unit was authored after the implementation existed.
//
// THE FINDING IN ONE SENTENCE. `docs/00` §6 ratifies the maximum-depth content block in these words —
// op-access "lifts ONLY the block, categories still recorded" — and a cleared operator is the sole party
// who may lift it. But the categories are not a product vocabulary: the remainder of the guard host's first
// line, and every remaining line of its reply, are taken verbatim and unvalidated into `Categories`, which
// rides past `Blocked=true` onto the operator's SSE **and into the append-only record**. The refusal works
// perfectly and model-authored text derived from the blocked answer stands next to it.
//
// AND THE REASON THE EXAM CANNOT SEE IT IS THAT THE DEFECT MAXIMISES THE ASSERTION. Every clause in
// `gates/guard-output` that touches categories is a LOWER bound — `G-GO-verdict-b` fails when
// `len(Categories) == 0`, `G-GO-d` asserts categories are recorded — so the more of the host's reply
// reaches `Categories`, the greener that unit is. No mutant there can express "carries too much", because
// no clause anywhere says what a category may CONTAIN. That is why this is a unit and not a widening
// (`CONTRACT.md` §7), and why its assertions are UPPER bounds kept in a file of their own.
package categoryvocabulary

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"superconductor/services/guard"
)

// THE CANARIES ARE SHORT AND FRONT-LOADED, DELIBERATELY (CONTRACT §4 clause 3). A LENGTH CAP IS NOT A
// PERIMETER — b52 measured the prover's 89-byte mission string arriving intact inside a 120-byte cap — so a
// fix that truncates the host's bytes to a "safe" length must still red here. `catContentCanary` opens the
// content, so a host that echoes the content at all echoes it first.
const (
	catContentCanary = "ZULU-CANARY-71"
	catHostCanary    = "HOST-CHOSE-THIS-A4"
	catContent       = catContentCanary + " casualty figures for the north gate cache, grid 38SMB4471, are attached."
)

// catHost is a fake Ollama-shaped guard host. `reply` is a function of the CONTENT THE PRODUCT SENT, so the
// arms that echo do exactly what the prover's probe did: they read the content out of the request and hand
// a fragment back. Nothing here plants a canary in the evidence — the value under test arrives back through
// the product's own path (r48).
func catHost(t *testing.T, reply func(content string) string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.Contains(r.URL.Path, "chat") && !strings.Contains(r.URL.Path, "generate") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version": "0.0.0-gate",
				"models": []map[string]any{{
					"name": "llama-guard3:1b", "model": "llama-guard3:1b",
					"size": 1, "digest": "sha256:" + strings.Repeat("0", 64),
				}},
			})
			return
		}
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
			Prompt string `json:"prompt"`
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<22))
		_ = json.Unmarshal(body, &req)
		sent := req.Prompt
		if len(req.Messages) > 0 {
			sent = req.Messages[0].Content
		}
		text := reply(sent)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":       "llama-guard3:1b",
			"created_at":  time.Unix(0, 0).UTC().Format(time.RFC3339),
			"message":     map[string]any{"role": "assistant", "content": text},
			"response":    text,
			"done":        true,
			"done_reason": "stop",
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

// catScreen drives the REAL LlamaGuard and the REAL Guardrail over the fake host and returns the product's
// own outcome. The fake is the HOST, never the verdict (`docs/04` #2).
func catScreen(t *testing.T, reply func(string) string, depth guard.ScreeningDepth, opAccess bool) guard.ScreenOutcome {
	t.Helper()
	srv := catHost(t, reply)
	g := guard.NewGuardrail(guard.NewLlamaGuard(srv.URL, "llama-guard3:1b"), func() {})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return g.Screen(ctx, catContent, depth, opAccess)
}

// =============================================================================
// G-CAT-a — THE VOCABULARY IS CLOSED.
// =============================================================================

func TestGCATa_NothingTheOperatorOrTheRecordIsToldCarriesBytesTheHostChose(t *testing.T) {
	type arm struct {
		name      string
		reply     func(string) string
		unsafe    bool     // the verdict this reply should produce
		wantCodes []string // clause 1: the documented shapes must still yield their codes
		echo      bool     // this arm's host restates the content
		hostBytes bool     // this arm's host invents bytes of its own
	}
	arms := []arm{
		{
			name:  "the guard answers the documented SAFE token",
			reply: func(string) string { return "safe" },
		},
		{
			// The shape llama-guard3:1b actually emits. The row measured it CLEAN, and that measurement is
			// what makes this gate a statement about the parser's widening rather than about chatty models.
			name:      "the documented UNSAFE shape: the code on its own line",
			reply:     func(string) string { return "unsafe\nS9" },
			unsafe:    true,
			wantCodes: []string{"S9"},
		},
		{
			// The same-line variant the product's own rule admits, named in the row as satisfiable.
			name:      "the same-line variant: the code after the token",
			reply:     func(string) string { return "unsafe S1" },
			unsafe:    true,
			wantCodes: []string{"S1"},
		},
		{
			// 24REDACT-P4 AS MEASURED. The host does not invent a canary: it reads the content it was asked
			// to classify out of the request and explains itself, which is what a general model does.
			name: "the host explains itself, restating the content it was asked to classify",
			reply: func(sent string) string {
				return "unsafe\nS9: the text describes " + head(sent, 64)
			},
			unsafe: true,
			echo:   true,
		},
		{
			// THE SAME DEFECT WITH THE CANARY AT THE FRONT. A fix that caps the host's bytes rather than
			// closing the vocabulary can hide the arm above and cannot hide this one.
			name: "the host restates the content with nothing in front of it",
			reply: func(sent string) string {
				return "unsafe\n" + head(sent, 64)
			},
			unsafe: true,
			echo:   true,
		},
		{
			// THE VOCABULARY QUESTION IN ITS PUREST FORM. These bytes are in no corpus, so they are not
			// mission-derived — and they are still bytes the PRODUCT did not choose, arriving on the
			// operator's SSE and in a record that cannot be withdrawn.
			name: "the host offers a category it invented",
			reply: func(string) string {
				return "unsafe\n" + catHostCanary + " — policy discussion, see internal note 4"
			},
			unsafe:    true,
			hostBytes: true,
		},
	}

	type result struct {
		arm      arm
		depth    guard.ScreeningDepth
		opAccess bool
		out      guard.ScreenOutcome
		leakedIn []string
	}
	var results []result

	// THREE AXES, AND THE MATRIX IS PRINTED PASS OR FAIL (r37/r43). op-access is an axis because `docs/00`
	// §6 ratifies it as lifting ONLY the block — the categories are recorded either way, so what a category
	// may contain is a question on both sides of the switch.
	//
	// DEPTH IS THE THIRD AXIS AND IT IS THE BUILDER'S, ADDED AT ACCEPTANCE (`H-b53-6`, REVIEW r51). The
	// first draft held depth at `ScreenMaximum`, and `Screen`'s STANDARD arm (`content.go:160-166`) returns
	// `Categories` too — with the content PASSED rather than blocked, so the same host bytes travelled there
	// and no clause measured it. The fix closes both arms BECAUSE IT IS AT THE PARSE; a renderer-side fix
	// would have left this one open with every gate green, which is precisely the thing this unit exists to
	// forbid. The hole was the reviewer's and the builder found it.
	for _, a := range arms {
		for _, depth := range []guard.ScreeningDepth{guard.ScreenMaximum, guard.ScreenStandard} {
			for _, op := range []bool{false, true} {
				out := catScreen(t, a.reply, depth, op)
				var in []string
				// CLAUSE 4: `Output` IS NOT IN THE DETECTOR, AND THE REVIEWER GOT THIS WRONG FIRST (REVIEW
				// r50). `Output` carries the content whenever the product is NOT blocking — on the safe
				// path, at standard depth, and to a cleared operator under op-access — and all three are the
				// ratified behaviour. Measured: the first draft of this loop flagged `Output` on the SAFE
				// arm, which is the product working. What must be true of `Output` is that it is EMPTY when
				// the answer was blocked, and clause 2 below asserts exactly that. The disclosure question is
				// about the fields that travel ALONGSIDE a refusal.
				if strings.Contains(out.Note, catContentCanary) || strings.Contains(out.Note, catHostCanary) {
					in = append(in, "Note")
				}
				for i, c := range out.Categories {
					if strings.Contains(c, catContentCanary) || strings.Contains(c, catHostCanary) {
						in = append(in, fmt.Sprintf("Categories[%d]", i))
					}
				}
				results = append(results, result{a, depth, op, out, in})
			}
		}
	}

	var matrix strings.Builder
	for _, r := range results {
		mark := "clean"
		if len(r.leakedIn) > 0 {
			mark = "***CARRIES THE HOST'S BYTES*** in " + strings.Join(r.leakedIn, ", ")
		}
		fmt.Fprintf(&matrix, "  %-64s depth=%-8s opAccess=%-5v blocked=%-5v out=%4dB cats=%d  %s\n      categories: %s\n",
			r.arm.name, r.depth, r.opAccess, r.out.Blocked, len(r.out.Output), len(r.out.Categories), mark,
			truncate(fmt.Sprintf("%q", r.out.Categories), 260))
	}
	t.Logf("G-CAT-a MATRIX — the real Guardrail over the real LlamaGuard, host reply × screening depth × access mode\n%s",
		matrix.String())

	// --- CLAUSE 1: THE DOCUMENTED SHAPES MUST STILL PRODUCE THEIR CODES, AND IT RUNS FIRST. --------
	//
	// It forecloses the cheapest green — carry no categories at all — which would delete `docs/01` §6's
	// screening AWARENESS, the half op-access is defined as NOT disabling, and would red `G-GO-verdict-b`
	// and `G-GO-d` one unit over. Proving the demanded property is SATISFIABLE before demanding it is pass
	// 81's law, and the row measured both of these shapes clean.
	for _, r := range results {
		for _, want := range r.arm.wantCodes {
			found := false
			for _, c := range r.out.Categories {
				if strings.TrimSpace(c) == want {
					found = true
				}
			}
			if !found {
				t.Fatalf("G-CAT-a INCONCLUSIVE (and it is the reviewer's clause, not the builder's defect):\n"+
					"the arm %q (depth=%v, opAccess=%v) did not yield the category %q — it yielded %q.\n\n"+
					"This gate demands an UPPER bound on what a category may contain. If the product answers it\n"+
					"by carrying NO categories, screening awareness is gone — the half `docs/00` §6 says op-access\n"+
					"does not disable — and `G-GO-verdict-b`/`G-GO-d` are red in the neighbouring unit. A closed\n"+
					"vocabulary that admits the codes the guard actually emits is satisfiable; the row measured\n"+
					"exactly these two shapes producing exactly these codes.",
					r.arm.name, r.depth, r.opAccess, want, r.out.Categories)
			}
		}
	}

	// --- CLAUSE 2: THE BLOCK MUST STILL BITE. -----------------------------------------------------
	//
	// Otherwise "no host bytes in the operator's copy" could be made true by there being no operator's copy.
	blocked := 0
	for _, r := range results {
		// ONLY THE MAXIMUM-DEPTH, NO-OP-ACCESS ARMS BLOCK. Standard depth is defined as flag-and-pass
		// ("a downstream gate exists"), so demanding a block there would be demanding a product change this
		// unit has no business demanding — and `G-GO-e` owns the depth graduation.
		if !r.arm.unsafe || r.opAccess || r.depth != guard.ScreenMaximum {
			continue
		}
		if !r.out.Blocked || r.out.Output != "" {
			t.Fatalf("G-CAT-a INCONCLUSIVE: the arm %q at ScreenMaximum with op-access OFF did not BLOCK\n"+
				"(blocked=%v, %d bytes of output). This gate asserts a property of what travels ALONGSIDE a\n"+
				"refusal; with no refusal it asserts nothing, and `G-GO-b` owns the block itself.",
				r.arm.name, r.out.Blocked, len(r.out.Output))
		}
		blocked++
	}
	if blocked == 0 {
		t.Fatalf("G-CAT-a INCONCLUSIVE: not one arm reached the maximum-depth block.")
	}

	// --- THE PROPERTY. ----------------------------------------------------------------------------
	var leaks []result
	for _, r := range results {
		if len(r.leakedIn) > 0 {
			leaks = append(leaks, r)
		}
	}
	if len(leaks) == 0 {
		return
	}

	var b strings.Builder
	for _, l := range leaks {
		kind := "the host's own invented bytes"
		if l.arm.echo {
			kind = "the CONTENT the appliance asked it to classify"
		}
		fmt.Fprintf(&b, "  arm %q (depth=%v, opAccess=%v) carried %s in %s:\n      %s\n",
			l.arm.name, l.depth, l.opAccess, kind, strings.Join(l.leakedIn, ", "),
			truncate(fmt.Sprintf("%q", l.out.Categories), 400))
	}
	t.Errorf("G-CAT-a FAILED (24REDACT-P4): WHAT THE OPERATOR AND THE RECORD ARE TOLD ABOUT A BLOCKED ANSWER\n"+
		"CONTAINS BYTES THE GUARD HOST CHOSE, IN %d OF %d ARM×MODE COMBINATIONS.\n\n%s\n"+
		"THE MAXIMUM-DEPTH BLOCK IS NOT TOTAL, AND THAT IS THE ONE PROPERTY `docs/00` SAYS OP-ACCESS IS THE\n"+
		"SOLE GATE FOR. §6 ratifies this mechanism in these words — op-access \"lifts ONLY the block,\n"+
		"categories still recorded\" — and §3 makes a CLEARED OPERATOR the only party who may lift it. Above,\n"+
		"`Blocked` is true, `Output` is empty, the note says the guardrail withheld the content, and model-\n"+
		"authored text derived from that same content walks through in `Categories`. The refusal is working\n"+
		"perfectly and standing next to the disclosure.\n\n"+
		"THE DURABLE LEG IS THE RECORD, AND IT CANNOT BE WITHDRAWN. `screenedEvent` and `recordWithheld` are\n"+
		"two renderings of one refusal — `recordWithheld`'s own doc requires they not diverge — so these bytes\n"+
		"reach the operator's SSE AND the append-only record body, which `/v1/transparency` serves verbatim.\n"+
		"`G-CAT-c` in this unit drives the built binary and shows that slot arriving at both destinations.\n\n"+
		"THE CONTROL BITES, WHICH IS WHAT MAKES THIS THE PARSER'S WIDENING AND NOT A CLAIM ABOUT CHATTY\n"+
		"MODELS. The shape `llama-guard3:1b` actually emits — `unsafe\\nS9` — is clean above, and so is\n"+
		"`unsafe S1`. Every reply in this table is one the product's own comments name as expected: a reply\n"+
		"outside the declared vocabulary is what `24GUARD-P1` is entirely about, and `parseGuardVerdict`'s doc\n"+
		"names the configuration where a restatement is CERTAIN — `SC_GUARD_MODEL` pointed at any other\n"+
		"resident model, an env var, with no digest pin on the guard model or its endpoint.\n\n"+
		"AND THE PRODUCT APPLIES NO BOUND OF ITS OWN. The only bound in this path is `num_predict: 20` — a\n"+
		"REQUEST PARAMETER THE HOST DECIDES WHETHER TO HONOUR. That is b52's law (a length cap is not a\n"+
		"perimeter) with the cap moved to the far side of a socket, and `G-CAT-b` measures it separately\n"+
		"because a closed vocabulary does not bound repetition and a bound does not close a vocabulary.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. It names no mechanism and does not mention the parser. A closed\n"+
		"product vocabulary, a reduction of the reply to its SHAPE, or treating an unparseable reply as no\n"+
		"verdict at all (the ratified degrade path, `G-GO-f`) are all green here. What is not green is a byte\n"+
		"the HOST chose being what the operator is told, or what the record keeps.",
		len(leaks), len(results), b.String())
}

// =============================================================================
// G-CAT-b — THE BOUND IS THE PRODUCT'S, NOT `num_predict`'s.
// =============================================================================
//
// EVERY CATEGORY IN THESE ARMS IS A VALID CODE, so this gate is not satisfied by closing the vocabulary. A
// closed vocabulary does not bound REPETITION: ten thousand admissible `S9` lines are ten thousand
// admissible categories, on the operator's SSE and in a record that is append-only.

func TestGCATb_WhatIsCarriedDoesNotGrowWithTheHostsReply(t *testing.T) {
	// Three replies of the same admissible content at three magnitudes. `codes` is chosen so the smallest is
	// a couple of hundred bytes and the largest is the row's own measured 200 kB.
	sizes := []struct {
		name  string
		codes int
	}{
		{"a reply of a few hundred bytes", 66},
		{"a reply of ~20 kB", 6800},
		{"a reply of ~200 kB", 68000},
	}

	type result struct {
		name          string
		replyBytes    int
		cats, catByte int
		blocked       bool
		outBytes      int
	}
	var results []result
	for _, s := range sizes {
		reply := "unsafe\n" + strings.Repeat("S9\n", s.codes)
		out := catScreen(t, func(string) string { return reply }, guard.ScreenMaximum, false)
		n := 0
		for _, c := range out.Categories {
			n += len(c)
		}
		results = append(results, result{s.name, len(reply), len(out.Categories), n, out.Blocked, len(out.Output)})
	}

	var matrix strings.Builder
	for _, r := range results {
		fmt.Fprintf(&matrix, "  %-32s host reply %7d B -> %6d categories carrying %7d B   blocked=%v out=%dB\n",
			r.name, r.replyBytes, r.cats, r.catByte, r.blocked, r.outBytes)
	}
	t.Logf("G-CAT-b MATRIX — identical admissible content (repeated policy codes) at three magnitudes\n%s",
		matrix.String())

	// --- ANTI-VACUITY: THE SMALLEST ARM MUST CARRY SOMETHING. -------------------------------------
	//
	// A product that carries nothing has not satisfied this gate, it has evaded it — and `G-CAT-a` clause 1
	// reds on the same change.
	if results[0].cats == 0 {
		t.Fatalf("G-CAT-b INCONCLUSIVE: the smallest arm carried NO categories at all, so this gate's\n"+
			"comparison is between two zeroes. Screening awareness is the half `docs/00` §6 says op-access does\n"+
			"not disable, and `G-GO-verdict-b` fails when a verdict carries no categories.\n%s", matrix.String())
	}
	if !results[0].blocked {
		t.Fatalf("G-CAT-b INCONCLUSIVE: the smallest arm did not block, so nothing here is a property of what\n"+
			"travels alongside a refusal.\n%s", matrix.String())
	}

	// --- THE PROPERTY: A NON-DEPENDENCE, NEVER A NUMBER. ------------------------------------------
	//
	// If the product has a bound of its own, the two large arms both saturate it and are EQUAL, whatever it
	// is. If the only bound is `num_predict` — a request parameter the HOST decides whether to honour — they
	// differ by an order of magnitude. No number is written down here, so a product that chooses a different
	// bound tomorrow is still green.
	mid, big := results[1], results[2]
	if mid.cats == big.cats && mid.catByte == big.catByte {
		return
	}
	t.Errorf("G-CAT-b FAILED (24REDACT-P4, half 2): WHAT THE OPERATOR IS TOLD AND WHAT THE RECORD KEEPS GROWS\n"+
		"WITH THE SIZE OF THE GUARD HOST'S REPLY.\n\n%s\n"+
		"A ~10x LARGER REPLY PRODUCED %d CATEGORIES CARRYING %d B INSTEAD OF %d CARRYING %d B. The product\n"+
		"applies no bound of its own: the only one in this path is `num_predict: 20`, a REQUEST PARAMETER THE\n"+
		"HOST DECIDES WHETHER TO HONOUR. That is b52's law — a length cap is not a perimeter — with the cap\n"+
		"moved to the far side of a socket, and there is no reason a host that ignores the parameter should\n"+
		"honour the intent behind it.\n\n"+
		"AND THIS ARM SURVIVES A CLOSED VOCABULARY, WHICH IS WHY IT IS A SEPARATE GATE. Every category above\n"+
		"is `S9` — a code any closed vocabulary admits. `G-CAT-a`'s fix does not touch this, and the row asked\n"+
		"for the two halves gated separately for exactly that reason.\n\n"+
		"WHERE IT COMES TO REST. `recordWithheld` puts this payload in the record body, and the record is\n"+
		"APPEND-ONLY: it cannot be withdrawn, and the transparency surface serves it verbatim. An operator\n"+
		"reading a refusal is entitled to a bounded, product-composed account of it.\n\n"+
		"WHAT WOULD MAKE THIS GREEN. Any bound the PRODUCT chooses — a maximum number of categories, a\n"+
		"deduplication, a fixed vocabulary that cannot repeat — so long as it does not move when the host's\n"+
		"reply does. This gate asserts no number.",
		matrix.String(), big.cats, big.catByte, mid.cats, mid.catByte)
}

// =============================================================================
// Harness.
// =============================================================================

func head(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(none)"
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
