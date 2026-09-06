//go:build !gate

package main

import (
	"testing"

	"superconductor/api/prompts"
)

func TestApplyAskPromptChallenger_UnsetIsNoOp(t *testing.T) {
	t.Setenv("SC_ASK_PROMPT_CHALLENGER", "")
	base, err := prompts.Get("ask")
	if err != nil {
		t.Fatalf("prompts.Get(ask): %v", err)
	}
	got, err := applyAskPromptChallenger(base)
	if err != nil {
		t.Fatalf("expected no error when unset, got %v", err)
	}
	if got != base {
		t.Fatalf("expected the base prompt unchanged when SC_ASK_PROMPT_CHALLENGER is unset, got %+v", got)
	}
}

func TestApplyAskPromptChallenger_SelectsDecompositionPrompt(t *testing.T) {
	t.Setenv("SC_ASK_PROMPT_CHALLENGER", "ask-decompose")
	base, err := prompts.Get("ask")
	if err != nil {
		t.Fatalf("prompts.Get(ask): %v", err)
	}
	got, err := applyAskPromptChallenger(base)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want, err := prompts.Get("ask-decompose")
	if err != nil {
		t.Fatalf("prompts.Get(ask-decompose): %v", err)
	}
	if got != want {
		t.Fatalf("expected the ask-decompose prompt, got %+v", got)
	}
}

func TestApplyAskPromptChallenger_UnknownName_Refuses(t *testing.T) {
	t.Setenv("SC_ASK_PROMPT_CHALLENGER", "does-not-exist")
	base, err := prompts.Get("ask")
	if err != nil {
		t.Fatalf("prompts.Get(ask): %v", err)
	}
	if _, err := applyAskPromptChallenger(base); err == nil {
		t.Fatal("expected a refusal for an unregistered prompt name — no side-door for unreviewed prompt text")
	}
}
