package prompts

// Versioned prompts (docs/02-DELIVERABLES.md §D-SPINE S.6 · docs/05 §2 · CONTRACT §S.6).
//
// A prompt is a versioned ARTIFACT, not a string literal, and its version is DERIVED FROM CONTENT —
// never hand-bumped. docs/04 #15 is the whole reason: a hand-maintained ledger (96 KB) drifted anyway.
// A hand-bumped prompt version is that ledger in miniature and will one day read v3 over v4's text.
// Deriving the version from the text makes that unconstructable: an edit moves the version mechanically
// or the derivation is broken, and there is no separate place to forget to bump.
//
// `api/`, and Python-free — the only home docs/ names for prompt artifacts (docs/05 §2).
//
// NOTE (honest absence, not a stub): the catalog `sources` below is EMPTY. No docs/ names any prompt
// content and no consumer exists yet — L3 answer-production is unbuilt, so nothing runs a prompt.
// Registering invented prompt text now would fabricate field-real input to make G-S6b bite, and
// docs/00 §42 (IMMUTABLE) says grounding/citation is STRUCTURAL, not a prompt instruction — inventing
// an answer prompt is a product decision this pass must not make. The registration MECHANISM is
// complete and every future entry derives its version through it; the store is empty because the
// absence is real. See TODO-SPINE-prompts.md ## HOLES H1 and REPORT-SPINE-prompts.md.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

// Prompt is a versioned artifact. Version is ALWAYS derived from Text (Version == VersionOf(Text));
// see newPrompt — there is no code path that sets Version independently of Text, so the hand-bumped
// prompt that G-S6b forbids cannot be constructed through this package.
type Prompt struct {
	Name    string
	Version string
	Text    string
}

// scheme tags the derivation so it can rotate without silent ambiguity: a version string names the
// algorithm that produced it, exactly as core/auth's signing scheme is labelled. Rotating the scheme
// moves every derived version, which is correct — a derivation change IS a version change.
const scheme = "prompt-v1-sha256"

// VersionOf is the canonical, deterministic, collision-resistant derivation of a version from a
// prompt's content. Same text ⇒ same version (provenance is reproducible); any edit ⇒ a different
// version (a behaviour change cannot hide behind an unchanged version). Never empty — even the empty
// string derives a full digest, so a version is never a missing-value sentinel.
//
// SHA-256 over the exact bytes: deterministic across processes and machines (no map iteration, no
// salt, no clock), and collision resistance is the property that makes "different text ⇒ different
// version" a guarantee rather than a hope.
func VersionOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return scheme + ":" + hex.EncodeToString(sum[:])
}

// newPrompt is the ONLY constructor. It derives Version from Text, so a Prompt in the registry can
// never carry a Version that disagrees with its content. Referenced by the registry build below (so
// it is not dead) even while the catalog is empty.
func newPrompt(name, text string) Prompt {
	return Prompt{Name: name, Version: VersionOf(text), Text: text}
}

// sources is the prompt catalog: (name, text) pairs. EMPTY today — see the package note. Real prompts
// are added here (never a pre-computed version — only name and text), and their versions derive
// through newPrompt. Adding a prompt is adding a line here; there is no second list to keep in sync.
var sources = []struct{ name, text string }{}

// registry is the store, built once from sources. Names() and Get() read it — the list and the store
// are the same object, so the "second list" drift (docs/02 L3.2) has nowhere to live.
var registry = buildRegistry()

func buildRegistry() map[string]Prompt {
	m := make(map[string]Prompt, len(sources))
	for _, s := range sources {
		m[s.name] = newPrompt(s.name, s.text)
	}
	return m
}

// Get returns the named prompt, or an error for an unknown name — never a zero Prompt with a nil
// error (a blank instruction is not a missing one; docs/04 #3, a name pointing at nothing, at the
// most dangerous spot — the instruction the model actually runs).
func Get(name string) (Prompt, error) {
	p, ok := registry[name]
	if !ok {
		return Prompt{}, fmt.Errorf("prompts: unknown prompt %q", name)
	}
	return p, nil
}

// Names lists the registered prompt names, derived from the store — there is no second list. Sorted
// for a deterministic order, so callers never depend on map-iteration randomness.
func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
