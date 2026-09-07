//go:build !gate

package main

import (
	"fmt"
	"os"
	"strings"

	"superconductor/api/prompts"
)

// applyAskPromptChallenger is the decomposition phase's own challenger-env seam (24RETR-P4, "wire per
// the original decomposition directive's Step 2: challenger-env pattern, single-sourced selection").
// Same posture as applyGeneratorChallenger and the entail-challenger's own SC_ENTAIL_CHALLENGER_BIN:
// additive, checked once, unset in every real deployment.
//
// NO DIGEST NEEDED, UNLIKE THE GENERATOR SEAM — a prompt is not a weights blob fetched from a mutable
// store; api/prompts.Prompt.Version is ALREADY derived from Text by construction (prompts.go's own
// newPrompt), so naming a registered prompt by NAME carries the same tamper-evidence a digest gives
// the generator seam: the registry cannot hand back text that disagrees with its own name's version,
// because there is no code path that constructs a Prompt any other way. Naming an UNREGISTERED prompt
// is simply an unknown-name error (prompts.Get's own contract), not a side-door — there is nowhere to
// smuggle unreviewed prompt text in through this seam, unlike a bare tag string naming an arbitrary
// weights blob.
//
// SC_ASK_PROMPT_CHALLENGER names the prompt from api/prompts' registry to use in place of the BASE
// prompt `wireVerbs()` loads for the /v1/ask verb — "ask-decompose" shipped as that base 2026-09-06
// (three full runs vs. the frozen champion, positive on every pre-stated metric but one; see
// eval/decomposition/README.md), so this seam now selects among candidates for the NEXT bake-off,
// same as `applyGeneratorChallenger` after the generator shipped. Unset: every existing
// configuration, unchanged — which is `ask-decompose`, not `ask`.
func applyAskPromptChallenger(base prompts.Prompt) (prompts.Prompt, error) {
	name := strings.TrimSpace(os.Getenv("SC_ASK_PROMPT_CHALLENGER"))
	if name == "" {
		return base, nil // unset: every existing configuration, unchanged
	}
	p, err := prompts.Get(name)
	if err != nil {
		return prompts.Prompt{}, fmt.Errorf("scd: SC_ASK_PROMPT_CHALLENGER=%q: %w", name, err)
	}
	return p, nil
}
