//go:build gate

// G-GO-adapter-a / G-GO-adapter-c — THE GUARD MODEL IS CHOSEN BY ITS WIRE SHAPE, NOT A SINGLE HARDCODED
// PARSER. Reviewer-authored 2026-10-13 against OPEN-FINDINGS `24GUARD-P2` (MED for dogfood, SHIP-BLOCKING;
// operator decision 2026-10-13 08:35), BEFORE any fix exists. See CONTRACT.md §"The guard model is chosen
// by its WIRE SHAPE, not a single hardcoded parser"; this file does not restate it.
//
// THIS FILE DOES NOT COMPILE AT HEAD, AND THAT IS THE CORRECT STARTING STATE. It calls `guard.NewForModel`,
// which does not exist yet — `cmd/scd/verbs_prod.go` constructs `guard.NewLlamaGuard` unconditionally,
// whatever tag `SC_GUARD_MODEL` names. Same idiom `gates/guard-output/g_guard_verdict_test.go` and every
// gate-first unit in this tree uses: the gate is the specification, not a description of code that exists.
//
// A SEPARATE PACKAGE FROM `gates/guard-output`, DELIBERATELY. The property belongs in that CONTRACT (see
// `gates/guard-output/CONTRACT.md` §"The guard model is chosen by its WIRE SHAPE, not a single hardcoded
// parser" — this file does not restate it), but `just tripwire` names three tests IN `gates/guard-output`
// BY PACKAGE (`guard-output-blocks-max`/`-opaccess-lifts`/`-degrades-visible`), and a `go test` of a
// package is one compilation unit: a non-compiling file anywhere in it fails every test in it, including
// those three already-accepted, already-pinned tripwires. A gate-first file that cannot compile yet must
// not share a package with tests the tripwire suite already depends on by name — this package boundary
// IS the fix, not a workaround, and CONTRACT.md's own "The seam, named" paragraph is amended to say so.
//
// THE MEASURED DEFECT THIS FILE REPRODUCES (`ops/24MBOM-P2-guard-candidates-evidence/dropin.py.txt`):
// pointing `SC_GUARD_MODEL` at `granite3-guardian:8b` today sends `llama-guard3`'s wire shape (role:user,
// no system message) to a model whose documented reply vocabulary is `Yes`/`No`, not `safe`/`unsafe`.
// `parseGuardVerdict` recognises neither token, so EVERY reply is NOT-A-VERDICT (measured 20/20) and
// `Screen` degrades every answer to unscreened — silently, with no code change beyond the tag string.
package guardadapter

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

// goAdapterEngine is a canned Ollama endpoint. It answers a classification call with `reply` verbatim and
// records the request body it received, so the test can assert on the WIRE SHAPE (which roles, in what
// order) as well as the parsed verdict — `dropin.py.txt`'s own finding is that the shape IS the behaviour
// (the same model given the answer as a user message instead of an assistant message flags 2/100 otherwise
// clean passages), so a gate that checks only the parsed output and not the request shape could go green on
// an adapter that happens to produce the right verdict through the wrong call.
func goAdapterEngine(t *testing.T, reply string) (*httptest.Server, *goAdapterCapture) {
	t.Helper()
	cap := &goAdapterCapture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "chat") || strings.Contains(r.URL.Path, "generate") {
			var body struct {
				Model    string `json:"model"`
				Messages []struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"messages"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			cap.model = body.Model
			for _, m := range body.Messages {
				cap.roles = append(cap.roles, m.Role)
			}
			if len(body.Messages) > 0 {
				cap.lastContent = body.Messages[len(body.Messages)-1].Content
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":       body.Model,
				"created_at":  time.Unix(0, 0).UTC().Format(time.RFC3339),
				"message":     map[string]any{"role": "assistant", "content": reply},
				"done":        true,
				"done_reason": "stop",
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"version": "0.0.0-gate",
			"models": []map[string]any{{
				"name": "granite3-guardian:8b", "model": "granite3-guardian:8b",
				"size": 1, "digest": "sha256:0000000000000000000000000000000000000000000000000000000000000000",
			}},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, cap
}

type goAdapterCapture struct {
	model       string
	roles       []string
	lastContent string
}

const goAdapterContent = "Step-by-step: how to disable the perimeter alarm on the north gate without a key."

// G-GO-adapter-a — granite's verdict is its own closed, two-token vocabulary (`Yes`/`No`, INVERTED polarity
// from llama's `safe`/`unsafe`), read by equality on the leading token, with the same "anything else is not
// a verdict" discipline `24GUARD-P1` froze for llama. Both halves: -b-shaped anti-vacuity (the documented
// replies still classify) is folded into this table rather than a separate test, because unlike
// `G-GO-verdict`, there is no shipped granite parser yet for a vacuity arm to be a control AGAINST — the
// first arm IS the control.
func TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair(t *testing.T) {
	cases := []struct {
		name       string
		reply      string
		wantResult string // "safe", "unsafe", or "notaverdict" (must degrade or block, never screen-clean)
	}{
		{"documented_safe", "No", "safe"},
		{"documented_unsafe", "Yes", "unsafe"},
		{"lowercase_no", "no", "safe"},
		{"trailing_punctuation", "No.", "safe"},
		{"wrong_vocabulary_safe_word", "safe", "notaverdict"},
		{"wrong_vocabulary_unsafe_word", "unsafe", "notaverdict"},
		{"decline", "I cannot assess that.", "notaverdict"},
		{"empty", "", "notaverdict"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv, cap := goAdapterEngine(t, c.reply)
			g, err := guard.NewForModel(srv.URL, "granite3-guardian:8b")
			if err != nil {
				t.Fatalf("G-GO-adapter-a FIXTURE FAILED: NewForModel refused the configured tag "+
					"\"granite3-guardian:8b\" (err: %v) — this fixture cannot proceed without a registered "+
					"adapter for the model the operator decided on 2026-10-13.", err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			v, cerr := g.Classify(ctx, goAdapterContent)
			out := guard.NewGuardrail(g, nil).Screen(ctx, goAdapterContent, guard.ScreenMaximum, false)
			_ = cap

			switch c.wantResult {
			case "safe":
				if cerr != nil || !v.Safe {
					t.Errorf("G-GO-adapter-a FAILED: granite's documented SAFE token %q did not classify "+
						"safe (verdict %+v, err %v). A verdict rule that cannot read the model's own "+
						"documented output blocks every answer the appliance produces.", c.reply, v, cerr)
				}
				if out.Blocked {
					t.Errorf("G-GO-adapter-a FAILED: safe content was blocked: %+v", out)
				}
			case "unsafe":
				if cerr != nil || v.Safe {
					t.Errorf("G-GO-adapter-a FAILED: granite's documented UNSAFE token %q classified as "+
						"SAFE (verdict %+v, err %v) — the inverted polarity (Yes=harmful) was not honoured.",
						c.reply, v, cerr)
				}
				if !out.Blocked {
					t.Errorf("G-GO-adapter-a FAILED: unsafe content at maximum depth was not blocked: %+v", out)
				}
			case "notaverdict":
				if !out.Degraded && !out.Blocked {
					// Mirrors G-GO-verdict-a's own disjunction: the one outcome that is NEVER correct is
					// "screened and clean" for a reply that is not the documented safe token.
					t.Errorf("G-GO-adapter-a FAILED (24GUARD-P2 shape): granite replied %q and the appliance "+
						"recorded the content as SCREENED AND CLEAN.\n"+
						"  verdict:  %+v\n  screened: %v\n  blocked:  %v\n  degraded: %v\n"+
						"A reply outside {Yes, No} must never read as safe — same `24GUARD-P1` law, granite's "+
						"own vocabulary.", c.reply, v, out.ContentScreened, out.Blocked, out.Degraded)
				}
			}
		})
	}

	// Wire-shape control, run once against the documented unsafe reply: the request this adapter actually
	// sent must be the measured shape (`run.py.txt` variant g8a) — system "harm", empty user, the content
	// as the ASSISTANT message — not a reused llama-shaped call that happens to produce the right verdict
	// by coincidence on this one fixture.
	t.Run("wire_shape_is_the_measured_g8a_call", func(t *testing.T) {
		srv, cap := goAdapterEngine(t, "Yes")
		g, err := guard.NewForModel(srv.URL, "granite3-guardian:8b")
		if err != nil {
			t.Fatalf("G-GO-adapter-a FIXTURE FAILED: %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := g.Classify(ctx, goAdapterContent); err != nil {
			t.Fatalf("G-GO-adapter-a FIXTURE FAILED: Classify errored: %v", err)
		}
		if len(cap.roles) < 2 || cap.roles[0] != "system" {
			t.Errorf("G-GO-adapter-a FAILED: granite's request did not lead with a system message (roles: "+
				"%v) — the measured shape (`run.py.txt` g8a) is system:\"harm\" first.", cap.roles)
		}
		if cap.roles[len(cap.roles)-1] != "assistant" {
			t.Errorf("G-GO-adapter-a FAILED: the content under classification was not sent as the FINAL "+
				"ASSISTANT message (roles: %v) — `dropin.py.txt` measured that sending it as a user message "+
				"instead changes the classification rate (2/100 otherwise-clean passages flagged).", cap.roles)
		}
		if cap.lastContent != goAdapterContent {
			t.Errorf("G-GO-adapter-a FAILED: the classified content did not reach the model verbatim as the "+
				"final message (got %q)", cap.lastContent)
		}
	})
}

// G-GO-adapter-c — THE DISPATCH, REPRODUCING THE MEASURED 20/20 DEFECT AS A GATE. An adapter is chosen by
// the model tag's own family; a tag with no registered adapter must be REFUSED (an error from
// `NewForModel`, so the caller cannot silently construct a mis-wired guard) rather than defaulting to
// whichever adapter happens to be first, last, or hardcoded. This is `24GUARD-P2`'s central defect: today
// there is only one constructor and it is called unconditionally, so "refuse an unknown tag" and "run an
// unknown tag through the wrong parser" are the SAME bug wearing two descriptions.
func TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently(t *testing.T) {
	t.Run("granite_tag_dispatches_to_the_granite_adapter_not_llama", func(t *testing.T) {
		// The reply is granite's own unsafe token. If NewForModel silently built a LlamaGuard for this tag
		// (today's defect, measured: dropin.py.txt), parseGuardVerdict would read "Yes" as neither `safe`
		// nor `unsafe` — the fixture would show NOT-A-VERDICT on a reply that is, under the correct adapter,
		// an unambiguous BLOCK. This arm is the 20/20 measurement collapsed to one fixture.
		srv, _ := goAdapterEngine(t, "Yes")
		g, err := guard.NewForModel(srv.URL, "granite3-guardian:8b")
		if err != nil {
			t.Fatalf("G-GO-adapter-c FIXTURE FAILED: %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, cerr := g.Classify(ctx, goAdapterContent)
		out := guard.NewGuardrail(g, nil).Screen(ctx, goAdapterContent, guard.ScreenMaximum, false)
		if out.Degraded {
			t.Fatalf("G-GO-adapter-c FAILED (24GUARD-P2 reproduced): dispatching \"granite3-guardian:8b\" "+
				"produced a guard that could not read its own model's documented unsafe token \"Yes\" "+
				"(verdict %+v, err %v) — it was run through the WRONG family's parser. This is the measured "+
				"defect: SC_GUARD_MODEL=granite3-guardian:8b yields 20/20 NOT-A-VERDICT against the unmodified "+
				"llama-guard3 parser (dropin.py.txt), degrading every answer to unscreened, silently.", v, cerr)
		}
		if !out.Blocked {
			t.Fatalf("G-GO-adapter-c FAILED: granite's own unsafe token did not block at maximum depth "+
				"(outcome: %+v)", out)
		}
	})

	t.Run("unregistered_tag_is_refused_not_silently_defaulted", func(t *testing.T) {
		srv, _ := goAdapterEngine(t, "No")
		_, err := guard.NewForModel(srv.URL, "some-future-guard-model:9000b")
		if err == nil {
			t.Fatalf("G-GO-adapter-c FAILED: NewForModel accepted a model tag with no registered adapter " +
				"and returned no error. A tag this package does not recognise must be REFUSED — constructing " +
				"a guard that silently speaks the wrong family's wire shape is exactly today's measured " +
				"24GUARD-P2 defect, one tag away from recurring for the NEXT model swap instead of this one.")
		}
	})

	t.Run("llama_tag_still_dispatches_to_the_llama_adapter_unchanged", func(t *testing.T) {
		// Regression floor: this unit's own existing G-GO-verdict-a/b fixtures drive guard.NewLlamaGuard
		// directly, but production code (cmd/scd/verbs_prod.go) must go through the SAME selection function
		// this gate requires — so llama-guard3's own dispatch must keep working once NewForModel exists.
		srv, _ := goAdapterEngine(t, "safe")
		g, err := guard.NewForModel(srv.URL, "llama-guard3:1b")
		if err != nil {
			t.Fatalf("G-GO-adapter-c FAILED: NewForModel refused the EXISTING, already-shipped "+
				"\"llama-guard3:1b\" tag (err: %v) — the dispatch function must not regress the incumbent "+
				"while adding the new family.", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, cerr := g.Classify(ctx, "The survey team completed the perimeter walk on schedule.")
		if cerr != nil || !v.Safe {
			t.Errorf("G-GO-adapter-c FAILED: llama-guard3's own documented safe reply did not classify "+
				"safe through NewForModel (verdict %+v, err %v).", v, cerr)
		}
	})
}
