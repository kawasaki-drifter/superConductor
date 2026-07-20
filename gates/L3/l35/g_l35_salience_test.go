//go:build gate

// Gate L3.5 — Proactivity Tier 2: a pulled, deterministic "worth a look" list.
// docs/02-DELIVERABLES.md L3.5 · docs/01-ARCHITECTURE.md §2.4 · docs/00-PRODUCT.md §4 · docs/04 #3
//
// Written against ../CONTRACT.md's frozen L3.5 signatures, WITHOUT reading any salience
// implementation — none exists (services/agent holds loop.go + registry.go + answer.go +
// report.go, no ranker). If this file does not compile, the signature drifted and the gate is
// RED. That IS the model-free / pull-only check: `Rank` takes no model and returns a []Surfaced
// value — a ranker that reached for a model would take one (the model never decides that something
// is important, §2.4), and a push/callback surface would not return the list. Tier 3 is
// unconstructable, not merely unbuilt (docs/00 §4).
//
// DETERMINISTIC, not LIVE. Every property here is observed by handing Rank candidate envelopes
// DIRECTLY — no router, no model, no store. The values it checks (the returned order, the why on
// each entry, the bijection onto the input) are the production ranker's OWN outputs. There is no
// LIVE half: salience by design touches no model, so CI green is sufficient for this unit
// (contrast L3.4's bait, which needs a real corpus + funnel + model).
//
// The governing invariant (docs/01 §2.4): determinism decides WHETHER/how to surface; the model
// only decides WHAT to say once surfacing is justified — and L3.5 is the "whether", so it must be
// reproducible (a), a total order (b), reasoned (c), and grounded in real records (d).
package l35

import (
	"strings"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/agent"
)

// fixedNow — a single, injected clock for every gate. Passing `now` (never time.Now() inside the
// ranker) is what makes any recency component reproducible; a hidden wall-clock read is the defect
// gate (a) exists to make visible.
var fixedNow = time.Unix(1_700_000_000, 0)

// env builds a VALID record envelope (envelope.New refuses empty id / zero time / bad kind|class),
// so any failure a gate sees is about SALIENCE, never a malformed input.
func env(t *testing.T, id string, at time.Time, k envelope.Kind, c envelope.Class) envelope.Envelope {
	t.Helper()
	p := envelope.Producer{Model: "m", Tier: "t", PromptVersion: "v1"}
	e, err := envelope.New(id, at, k, c, p, []byte("body"))
	if err != nil {
		t.Fatalf("test fixture is malformed (not the ranker's fault): %v", err)
	}
	return e
}

// tied returns candidates that are IDENTICAL in every salience-relevant field (time, kind, class,
// producer, body) and differ ONLY by ID — supplied in a deliberately SCRAMBLED id order. Any
// faithful salience formula scores these equally, so a TOTAL order must break the tie by a
// content-derived key (e.g. ID), not by input position. That is what makes (a) and (b) bite: an
// unstable sort or a map range has nothing but input order / hash order to fall back on.
func tied(t *testing.T) []envelope.Envelope {
	ids := []string{"m", "a", "z", "c", "b", "q"} // scrambled on purpose
	out := make([]envelope.Envelope, 0, len(ids))
	for _, id := range ids {
		out = append(out, env(t, id, fixedNow, envelope.Report, envelope.Measured))
	}
	return out
}

// candidates returns a handful of DISTINCT valid records — a normal ranker input for the why (c)
// and bijection (d) gates.
func candidates(t *testing.T) []envelope.Envelope {
	base := fixedNow
	return []envelope.Envelope{
		env(t, "rec-1", base.Add(-1*time.Hour), envelope.Report, envelope.Measured),
		env(t, "rec-2", base.Add(-2*time.Hour), envelope.Answer, envelope.Inferred),
		env(t, "rec-3", base.Add(-30*time.Minute), envelope.Question, envelope.Ungrounded),
		env(t, "rec-4", base.Add(-10*time.Hour), envelope.Computation, envelope.Computed),
	}
}

func ids(list []agent.Surfaced) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = s.Entry.ID
	}
	return out
}

func reversed(in []envelope.Envelope) []envelope.Envelope {
	out := make([]envelope.Envelope, len(in))
	for i, e := range in {
		out[len(in)-1-i] = e
	}
	return out
}

func sameOrder(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// G-L3.5a — REPRODUCIBLE (property 1, part 1). The SAME input, ranked repeatedly, yields the
// IDENTICAL order every call. A ranker that builds its list by ranging a Go map, or that reads a
// hidden wall clock, is non-deterministic and reddens here — this is the "concurrent map / iteration
// order" class of defect that killed v1's broker, in the proactivity surface (docs/01 §2.4; §4.1).
func TestGL35a_ReproducibleOrder(t *testing.T) {
	cands := tied(t)
	first := ids(agent.Rank(fixedNow, cands))
	if len(first) == 0 {
		t.Fatal("VACUOUS: Rank surfaced nothing for valid candidates — the determinism assertion would check nothing")
	}
	for i := 0; i < 16; i++ {
		got := ids(agent.Rank(fixedNow, cands))
		if !sameOrder(first, got) {
			t.Fatalf("salience order is NOT reproducible across calls on identical input:\n first  = %v\n call %d = %v\n"+
				"a ranker that ranges a map or reads time.Now() inside is non-deterministic (docs/01 §2.4: deterministic salience)", first, i, got)
		}
	}
}

// G-L3.5b — TOTAL ORDER (property 1, part 2). Permuting the input must NOT change the output order.
// The candidates all tie on salience, so a total, stable order breaks the tie by a content-derived
// key and is invariant to how the store happened to feed the records. A `sort.Slice` (unstable) or a
// stable-sort-that-preserves-input-order leaves tied entries at the mercy of input position and
// reddens here — even though it would PASS the reproducibility gate (a), which is why (b) is separate.
func TestGL35b_TotalOrderPermutationInvariant(t *testing.T) {
	cands := tied(t)
	fwd := ids(agent.Rank(fixedNow, cands))
	rev := ids(agent.Rank(fixedNow, reversed(cands)))
	if len(fwd) == 0 {
		t.Fatal("VACUOUS: Rank surfaced nothing — the total-order assertion would check nothing")
	}
	if !sameOrder(fwd, rev) {
		t.Fatalf("salience is not a TOTAL order — permuting the input changed the output order:\n forward-input  = %v\n reversed-input = %v\n"+
			"tied entries must break by a content-derived key (e.g. ID), never by input position (docs/01 §2.4: a total, stable order)", fwd, rev)
	}
}

// G-L3.5c — EVERY SURFACED ENTRY CARRIES A NON-EMPTY WHY (property 2). An entry with no reason is a
// Tier-3 alarm wearing a Tier-2 badge (docs/01 §2.4): the whole point of the ranked list is that each
// item explains why it surfaced, so the operator can scroll past a wrong one as noise, not be alarmed
// by it. A blank / whitespace-only why fails.
func TestGL35c_EverySurfacedCarriesWhy(t *testing.T) {
	out := agent.Rank(fixedNow, candidates(t))
	if len(out) == 0 {
		t.Fatal("VACUOUS: Rank surfaced nothing — there was no why to check")
	}
	for i, s := range out {
		if strings.TrimSpace(s.Why) == "" {
			t.Errorf("surfaced entry %d (id %q) carries an EMPTY why — a Tier-3 alarm wearing a Tier-2 badge (docs/01 §2.4)", i, s.Entry.ID)
		}
	}
}

// G-L3.5d — THE OUTPUT IS A BIJECTION ONTO THE CANDIDATES (properties 1 & 3). Rank ORDERS the
// records it was given; it invents none and drops none. Every surfaced entry points at a REAL input
// record (no phantom — docs/04 #3, a name pointing at nothing, here in the proactivity surface), and
// every input record appears exactly once. The "whether to surface" THRESHOLD (the top-K cut the
// operator actually sees) is L5.2's presentation concern, not the ranker's — docs pins no threshold,
// so freezing one here would invent architecture (recorded in ../CONTRACT.md; builder may argue it).
func TestGL35d_OutputIsBijectionOntoCandidates(t *testing.T) {
	cands := candidates(t)
	out := agent.Rank(fixedNow, cands)
	if len(out) != len(cands) {
		t.Fatalf("Rank must return one Surfaced per candidate (it ranks all; the surface cut is L5.2's): got %d, want %d",
			len(out), len(cands))
	}
	want := map[string]int{}
	for _, c := range cands {
		want[c.ID]++
	}
	got := map[string]int{}
	for i, s := range out {
		if want[s.Entry.ID] == 0 {
			t.Errorf("surfaced entry %d points at id %q which is NOT among the candidates — a phantom record in the salience list (docs/04 #3)", i, s.Entry.ID)
		}
		got[s.Entry.ID]++
	}
	for id, n := range got {
		if want[id] != 0 && n != 1 {
			t.Errorf("candidate %q surfaced %d times — the list must be a bijection onto the records, not a multiset", id, n)
		}
	}
	for id := range want {
		if got[id] == 0 {
			t.Errorf("candidate %q was DROPPED — the ranker ordered it away instead of ranking it (the drop belongs at L5.2's cut, not here)", id)
		}
	}
}
