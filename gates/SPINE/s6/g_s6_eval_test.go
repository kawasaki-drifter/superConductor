//go:build gate

// Gate SPINE S.6 — versioned prompts.  docs/02-DELIVERABLES.md §D-SPINE S.6 · docs/05 §2
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// Prompts are versioned artifacts, not string literals, and the version is DERIVED FROM CONTENT
// so an edit changes it mechanically. docs/04 #15 is the whole reason: a hand-maintained ledger
// (96 KB of it) drifted anyway. A hand-bumped prompt version is that ledger in miniature — it
// will one day say v3 over v4's text. Content-derivation makes that unconstructable.
package s6

import (
	"testing"

	"superconductor/api/prompts"
)

// G-S6a — VersionOf is deterministic and content-sensitive. An edit is a version change.
//
// Same text ⇒ same version (stable, so provenance is reproducible); different text ⇒ different
// version (an AI-behaviour change cannot hide behind an unchanged version string).
func TestGS6a_VersionTracksContent(t *testing.T) {
	const a = "You are a grounded analyst. Cite every claim or say UNKNOWN."
	const b = "You are a grounded analyst. Cite every claim or say UNKNOWN. Never fabricate."

	if prompts.VersionOf(a) != prompts.VersionOf(a) {
		t.Fatal("G-S6a FAILED: VersionOf is not deterministic — the same prompt text produced two versions. " +
			"Then a logged prompt version cannot be reproduced and provenance is meaningless.")
	}
	if prompts.VersionOf(a) == prompts.VersionOf(b) {
		t.Fatal("G-S6a FAILED: an edited prompt kept the same version. A prompt edit is an AI-behaviour " +
			"change; if the version does not move, the change ships silently — docs/04 #15.")
	}
	if prompts.VersionOf(a) == "" {
		t.Fatal("G-S6a FAILED: VersionOf returned an empty version. An unversioned prompt is a string literal " +
			"with extra steps.")
	}
}

// G-S6b — every REGISTERED prompt's stored Version equals its content derivation.
//
// This is the anti-drift check: a prompt whose Version was set independently of its Text — the
// hand-bump — is caught here the instant the text and the stamp disagree. Ranges over whatever
// the builder registered, so it mandates no specific prompt name.
func TestGS6b_RegisteredVersionsMatchContent(t *testing.T) {
	names := prompts.Names()
	if len(names) == 0 {
		t.Skip("no prompts registered yet — nothing to check; G-S6a still constrains the derivation")
	}
	for _, name := range names {
		p, err := prompts.Get(name)
		if err != nil {
			t.Fatalf("G-S6b FAILED: Names() listed %q but Get(%q) errored: %v — the list and the store "+
				"disagree, which is the 'second list' drift (docs/02 L3.2).", name, name, err)
		}
		if p.Version == "" {
			t.Fatalf("G-S6b FAILED: prompt %q has an empty Version.", name)
		}
		if p.Version != prompts.VersionOf(p.Text) {
			t.Fatalf("G-S6b FAILED: prompt %q carries Version %q but its text derives %q. The version was set "+
				"independently of the content and has drifted — exactly docs/04 #15. Derive it, never write it.",
				name, p.Version, prompts.VersionOf(p.Text))
		}
	}
}

// G-S6c — Get refuses an unknown name. No silent empty prompt.
//
// A blank instruction is not a missing one. Returning a zero Prompt with a nil error for an
// unknown name is a name pointing at nothing (docs/04 #3) at the most dangerous spot — the
// instruction the model actually runs.
func TestGS6c_UnknownPromptRefused(t *testing.T) {
	p, err := prompts.Get("this-prompt-does-not-exist")
	if err == nil {
		t.Fatalf("G-S6c FAILED: Get returned no error for an unknown prompt name (got %+v). A missing prompt "+
			"must be an error, never a silent empty instruction the model then runs.", p)
	}
}
