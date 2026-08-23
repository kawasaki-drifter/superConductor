package main

import (
	"context"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/knowledge"
)

// fakeAttributeModel satisfies agent.Model (via Turn) and completer (via Complete).
// attributeOne casts model.(completer) — this fake provides that cast.
type fakeAttributeModel struct{ reply string }

func (f *fakeAttributeModel) Turn(_ context.Context, _ []agent.Message) (agent.Step, error) {
	return agent.Step{}, nil // not used in attribution
}
func (f *fakeAttributeModel) Complete(_ context.Context, _ string) (string, error) {
	return f.reply, nil
}

func TestAttributeOne_NumberedRef_PicksCorrectChunk(t *testing.T) {
	admitted := []knowledge.Chunk{
		{ID: "aaaa", Text: "Valve B opens at 500 psi."},
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
		{ID: "cccc", Text: "The system pressure is 100 psi."},
	}
	e := &verbEngine{}
	id, ok := e.attributeOne(context.Background(), &fakeAttributeModel{reply: "2"},
		"Valve A opens at 300 psi.", nil, admitted)
	if !ok {
		t.Fatal("expected attribution to succeed for reply '2'")
	}
	if id != "bbbb" {
		t.Fatalf("expected id bbbb (chunk 2), got %q", id)
	}
}

func TestAttributeOne_NONE_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 300 psi."}}
	e := &verbEngine{}
	_, ok := e.attributeOne(context.Background(), &fakeAttributeModel{reply: "NONE"},
		"The sky is blue.", nil, admitted)
	if ok {
		t.Fatal("NONE reply must return ok=false")
	}
}

func TestAttributeOne_OutOfRange_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "some text"}}
	e := &verbEngine{}
	_, ok := e.attributeOne(context.Background(), &fakeAttributeModel{reply: "5"},
		"some text", nil, admitted)
	if ok {
		t.Fatal("out-of-range number must return ok=false — no fabrication")
	}
}

func TestAttributeOne_EchoedPassage_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa1234", Text: "some text"}}
	e := &verbEngine{}
	// Old failure mode: model echoes the passage text. Must not be laundered.
	_, ok := e.attributeOne(context.Background(),
		&fakeAttributeModel{reply: "[aaaa1234] some text that was echoed verbatim"},
		"some text", nil, admitted)
	if ok {
		t.Fatal("echoed passage text must not be parsed as a valid numbered reference")
	}
}
