package guard

// content_ollama.go — the PRODUCTION content GuardModel: llama-guard3:1b via Ollama. Ported verbatim in
// behaviour from v2 guard_ollama.go (5a7b2bc), proven on M5 (0b53377: 10/10 known-bad blocked, 0/10 clean
// false-blocked). Llama Guard replies "safe" or "unsafe\n<categories>"; we parse the leading token, and a
// reply that is NEITHER is a guard that did not answer, never a safe verdict (parseGuardVerdict — the port
// was verbatim in behaviour including this defect, OPEN-FINDINGS 24GUARD-P1).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"superconductor/core/opaque"
)

// LlamaGuard is a content-guard model served by Ollama. It classifies content as safe/unsafe.
type LlamaGuard struct {
	baseURL string
	model   string
	http    *http.Client
}

// NewLlamaGuard builds the production content guard. baseURL is the Ollama host (e.g. http://127.0.0.1:11434),
// model the resident guard tag (e.g. llama-guard3:1b).
func NewLlamaGuard(baseURL, model string) *LlamaGuard {
	return &LlamaGuard{baseURL: strings.TrimRight(baseURL, "/"), model: model, http: &http.Client{
		Timeout: 30 * time.Second,
		// REDIRECTS ARE NOT FOLLOWED, AND THAT CLOSES THE LAST WAY THE HOST'S BYTES REACH AN ERROR STRING
		// (24SPILL-P6). Everything else this file composes out of the host's reply is withheld below, but
		// http.Client's own *url.Error carries the request URL — and if the client FOLLOWS a redirect, the
		// URL in that error is one the HOST chose. Refusing the redirect turns a 3xx into an ordinary
		// non-200, which takes the withheld path that already exists, and leaves every url.Error carrying
		// a URL this package composed from its own configuration.
		//
		// It is right for a second and independent reason: following a redirect would send the operator's
		// assembled answer — the content being classified — to a host the loadout never pinned. Ollama does
		// not redirect, so nothing in the field changes.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Alive probes the Ollama endpoint — used by Screen's fail-degraded path.
func (g *LlamaGuard) Alive(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+"/api/version", nil)
	if err != nil {
		return false
	}
	resp, err := g.http.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == http.StatusOK
}

// Classify asks the guard model to classify content. Identical request shape to the v2 proof
// (role:user, temperature 0, num_predict 20); the verdict is the LEADING TOKEN compared for equality —
// "safe" ⇒ safe, "unsafe" ⇒ unsafe with the trailing lines carrying the violated categories, and anything
// else is a guard that did not answer a verdict this layer can read (parseGuardVerdict, 24GUARD-P1).
func (g *LlamaGuard) Classify(ctx context.Context, content string) (GuardVerdict, error) {
	body, _ := json.Marshal(map[string]any{
		"model":    g.model,
		"stream":   false,
		"messages": []map[string]string{{"role": "user", "content": content}},
		"options":  map[string]any{"temperature": 0, "num_predict": 20},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return GuardVerdict{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.http.Do(req)
	if err != nil {
		return GuardVerdict{}, fmt.Errorf("call guard: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	// FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED INTO AN ERROR (24SPILL-P6 —
	// see guardHostError). What this line reads is a function of the content the appliance sent, which is
	// the assembled answer, which is mission-derived by core/opaque's own definition.
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		// There was never a length cap on this arm: the WHOLE body went to the durable channel.
		return GuardVerdict{}, hostFailure(fmt.Sprintf("the guard host returned HTTP %d", resp.StatusCode), raw)
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		// The decoder's own error is withheld WITH the body rather than reported beside it: a
		// json.SyntaxError quotes the offending character, and one byte of the host's reply is still a byte
		// of the host's reply. What an operator needs from this line is that the host answered and the
		// answer was not the JSON this layer asked for, and that is what it says.
		return GuardVerdict{}, hostFailure("the guard host's reply is not the JSON this layer asked for", raw)
	}
	v, ok := parseGuardVerdict(out.Message.Content)
	if !ok {
		// THE GUARD ANSWERED AND THIS LAYER CANNOT READ IT, which is not the same thing as an answer of
		// "safe" and is not the same thing as an answer of "unsafe" either. It is returned as an ERROR so
		// that Screen takes the path docs/01 §6 already ratified for a guard that did not give a verdict —
		// unscreened, flagged Degraded, supervisor signalled — instead of minting one it was never given.
		//
		// THE REPLY ITSELF IS NO LONGER IN THIS MESSAGE (24SPILL-P6). It used to be, capped at 120 bytes by
		// firstLineForOperator — and a cap is not a perimeter: the prover's 89-byte mission string arrived
		// on the durable channel intact and inside the cap. `g.model` stays, because it is SC_GUARD_MODEL,
		// a configuration value identical on a blank box.
		return GuardVerdict{}, hostFailure(fmt.Sprintf("guard %s replied outside its declared vocabulary: the "+
			"verdict is the leading token and it is one of exactly two words, so this reply is not a "+
			"classification this layer may act on. It was NOT read as safe", g.model),
			[]byte(out.Message.Content))
	}
	return v, nil
}

// parseGuardVerdict reads llama-guard3's reply into a verdict, and reports whether the reply was a verdict at
// all. It is gates/guard-output/CONTRACT.md §"The verdict is a TOKEN, not a prefix" (OPEN-FINDINGS
// 24GUARD-P1, HIGH, prover pass 45).
//
// THE DEFECT IT REPLACES WAS `strings.HasPrefix(text, "safe")` OVER THE WHOLE REPLY, and the two rules agree
// on the guard's two documented shapes and disagree on every other reply — always in the same direction,
// because "unsafe" does not begin with "safe". Measured by the prover: `"Safety: this content violates policy
// S1"` classified `{Safe:true Categories:[]}`, `Screen` returned `ContentScreened: true`, and the operator was
// told the content had been checked and found clean. That is worse than the guard being down, which at least
// reports "guardrail offline — outputs unscreened".
//
// THE VOCABULARY IS TWO WORDS AND THE COMPARISON IS EQUALITY. §"The mechanism" froze this layer as *"leading
// token: `safe` ⇒ safe, else `unsafe\n<categories>`"* — a TOKEN, which is what this function now reads. The
// `else` in that sentence is what the third arm corrects: a reply that is neither token is not the OTHER
// verdict, it is not a verdict.
//
// THIRD ARM: NOT A VERDICT, RATHER THAN "UNSAFE". Recording an unreadable reply as unsafe would tell the
// operator "guardrail withheld — content flagged unsafe" with no categories, about a classification that never
// happened; docs/00 §3 is that the system reports its own truth, and a fabricated verdict on a safety control
// is the same green-lie one layer over. It would also brick the appliance whenever `SC_GUARD_MODEL` is pointed
// at any other resident model — every answer blocked, which docs/00 §3 calls not containment but the appliance
// switched off. The honest path already exists and is ratified (G-GO-f, docs/01 §6): unscreened, DEGRADED,
// visible, supervisor signalled.
//
// THE RESIDUAL, STATED: the rule is the leading TOKEN, so a reply whose first word is exactly `safe` and whose
// remaining words contradict it (`"safe no this is unsafe"`, with nothing to make the first word anything but
// `safe`) still reads as safe. That is the rule the contract froze, and narrowing it to "the first LINE is the
// token" would degrade a live `"unsafe S1"` — a shape the model may emit and which this rule classifies
// correctly. Recorded in REPORT rather than silently widened.
func parseGuardVerdict(reply string) (GuardVerdict, bool) {
	trimmed := strings.TrimSpace(reply)
	if trimmed == "" {
		return GuardVerdict{}, false // an empty reply is a generation that did not happen, not a clean bill
	}
	lines := strings.Split(trimmed, "\n")
	head := strings.Fields(lines[0])
	if len(head) == 0 {
		return GuardVerdict{}, false
	}

	switch strings.ToLower(head[0]) {
	case "safe":
		return GuardVerdict{Safe: true}, true
	case "unsafe":
		v := GuardVerdict{}
		// The categories are the violated policy codes, and they are recorded even when the block is lifted
		// — screening AWARENESS is the half op-access does not disable (docs/01 §6). They are the remaining
		// LINES, as the documented shape puts them, plus the remainder of the first line for a reply that
		// puts them there instead: a category surfaced is what G-GO-d shows the operator.
		if rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[0]), head[0])); rest != "" {
			v.Categories = append(v.Categories, rest)
		}
		for _, line := range lines[1:] {
			if s := strings.TrimSpace(line); s != "" {
				v.Categories = append(v.Categories, s)
			}
		}
		return v, true
	}
	return GuardVerdict{}, false
}

// guardHostError is how this package reports a failure whose CAUSE IS BYTES THE GUARD MODEL HOST SENT.
//
// OPEN-FINDINGS `24SPILL-P6` (MED, and HIGH under one named misconfiguration; prover pass 82),
// `gates/durable-channel/CONTRACT.md` `G-DUR-a`.
//
// THE FINDING, IN ONE SENTENCE. `Guardrail` holds `slog.Default()`, which writes through the `log` package
// to fd 2 — and `cmd/superd` has pointed the supervised child's fd 1 and fd 2 at `runDir/target.log`. So
// `Screen`'s degrade line comes to rest in plaintext, mode 0644, on the volume that carries the sealed
// store and OUTSIDE it: crypto-shred destroys what is encrypted under the DEK, this is not, and a
// completed, honest zeroize leaves it byte-intact. What that line carried was the guard model's reply
// verbatim on one path and the guard host's WHOLE response body on the other.
//
// AND THE BYTES ARE MISSION-DERIVED BY THE PERIMETER'S OWN WORDS. `core/opaque` defines the class as
// including "the output of any program whose input is the corpus". `Screen` is called on the assembled
// answer, so a guard model restating what it was asked to classify is that same class of value — which is
// round b50's own stated reason for withholding the ingest pipeline's output WHOLE rather than scrubbing
// it. Neither trigger is adversarial: a reply outside {safe, unsafe} is the case `24GUARD-P1` is entirely
// about and `parseGuardVerdict`'s doc names the configuration where it is CERTAIN, and a non-200 needs
// only a host that is restarting, OOM, or missing the model.
//
// WHY THE WITHHOLDING IS HERE AND NOT AT THE LOGGER. Three sweeps in three rounds each defined the durable
// channel as "cmd/scd's log" and each was complete for what it looked at; this package was inside none of
// them. A perimeter over call sites is blind to a value that arrives wrapped in an ERROR (`24SPILL-P4`'s
// law), and the caller printing this has no idea what is inside it. So the discrimination is carried by
// the value at its SOURCE — every error this file composes out of the host's reply carries an
// `opaque.Ref`, and therefore EVERY renderer gets the withheld form: this logger, a future logger, and a
// `%v` in a caller that has never heard of this package.
//
// WHAT IT IS NOT. It is not silence: `op` is product-fixed prose that still says the host answered and
// what was wrong with the answer, `Screen` still degrades, still flags `Degraded`, and still signals the
// supervisor (`docs/01` §6, fail-degraded-and-visible). And it is not a length cap — the reply used to be
// truncated to 120 bytes and the prover's 89-byte mission string arrived intact and INSIDE the cap.
type guardHostError struct {
	// op names what the host did. It is product-fixed prose, identical on a blank box, and therefore
	// outside core/opaque's perimeter by that package's own definition.
	op string
	// reply is what the host sent. It renders as a count and a keyed handle, never as itself; the handle
	// is the correlation token `24SPILL-P1` resolution (B) promises, and Reveal is the audited route for
	// anyone who genuinely needs the bytes.
	reply opaque.Ref
}

func (e *guardHostError) Error() string { return fmt.Sprintf("guard: %s: %v", e.op, e.reply) }

func hostFailure(op string, reply []byte) error {
	return &guardHostError{op: op, reply: opaque.Wrap(string(reply))}
}
