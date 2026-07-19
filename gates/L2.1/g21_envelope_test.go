//go:build gate

// Gate L2.1 — the Envelope.  docs/02-DELIVERABLES.md L2.1 · docs/01-ARCHITECTURE.md §7.0
//
// Written before the implementation, against CONTRACT.md, without reading any code.
package l21

import (
	"encoding/json"
	"testing"
	"time"

	"superconductor/api/envelope"
)

func good(t *testing.T) envelope.Envelope {
	t.Helper()
	e, err := envelope.New("e1", time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "olmo3-instruct", Tier: "T1", PromptVersion: "answer@3"},
		[]byte("body"))
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	return e
}

// G2.1a — NO CORE PACKAGE READS INSIDE Domain. The seam, and the gate that matters most.
//
// The previous build's equivalent check measured IMPORTS while the coupling was
// stringly-typed: the core knew the domain through JSON tags and a private struct that
// re-implemented the pack's contract verbatim, so a GREEN CHECK CERTIFIED A REGRESSION —
// the dependency had moved from visible (an import) to invisible (a duplicate). docs/04 #10.
//
// This observes the READ. If a core package needs a domain fact, the fact is generic and was
// misclassified: promote it and let the pack map onto it.
func TestG21a_CoreNeverReadsDomain(t *testing.T) {
	hits := scanCore(t, `\.Domain\[|\.Domain\s*\)|GetDomain\(|SetDomain\(|DomainString\(|range\s+\w+\.Domain|:=\s*\w+\.Domain\b`)
	if len(hits) > 0 {
		t.Fatalf("G2.1a FAILED — L0–L3 reads inside Domain at:\n  %s\n\n"+
			"Domain is opaque to the core: carried verbatim, inspected only by the pack that owns the key.\n"+
			"If the core needs a fact from in there, THE FACT IS GENERIC AND WAS MISCLASSIFIED — promote it "+
			"to the Envelope proper and let the pack map onto it. That question IS the classifier.",
			join(hits))
	}
}

// G2.1b — the Envelope carries no domain vocabulary.
//
// docs/00 §4: position, geo, CoT, sensors are PACK concerns. The moment one appears here, the
// core is a TAK core with the serial numbers filed off and it cannot be reused.
func TestG21b_NoDomainVocabularyInTheType(t *testing.T) {
	forbidden := `(?m)^\s*(Position|Lat|Lon|Latitude|Longitude|Alt|Altitude|Geo|CoT|Cot|Sensor|Track|Bearing|Range)\s`
	if hits := scanPkg(t, "api/envelope", forbidden); len(hits) > 0 {
		t.Fatalf("G2.1b FAILED — domain vocabulary in the Envelope at:\n  %s\n"+
			"Those are pack concerns. They go in Domain.", join(hits))
	}
}

// G2.1c — no confidence score.
//
// The Class carries the epistemic status. A float invites laundering: "inferred, 0.91" reads
// as measured to a tired operator at 0300, which is the entire failure the class system
// exists to prevent.
func TestG21c_NoConfidenceScore(t *testing.T) {
	if hits := scanPkg(t, "api/envelope", `(?m)^\s*(Confidence|Score|Certainty|Probability)\s+(float|f)`); len(hits) > 0 {
		t.Fatalf("G2.1c FAILED — a confidence score exists at %s.\n"+
			"The Class carries epistemic status. A float next to it launders inference into measurement.",
			join(hits))
	}
}

// G2.1d — Class is MANDATORY. An envelope with no class could be cited as anything.
func TestG21d_ClassIsMandatory(t *testing.T) {
	if _, err := envelope.New("e1", time.Now(), envelope.Answer, "", envelope.Producer{}, []byte("x")); err == nil {
		t.Fatal("G2.1d FAILED: New accepted an empty Class. docs/00 §3 — provenance classes never launder, " +
			"and an entry with no class launders by default.")
	}
	var zero envelope.Envelope
	if err := zero.Validate(); err == nil {
		t.Fatal("G2.1d FAILED: the zero-value Envelope validated. It has no class, no kind and no time.")
	}
}

// G2.1e — unknown Kind and unknown Class are refused.
//
// A closed set that accepts anything is not a closed set — it is documentation.
func TestG2e_UnknownKindOrClassRefused(t *testing.T) {
	now := time.Now()
	if _, err := envelope.New("e1", now, envelope.Kind("detection"), envelope.Measured, envelope.Producer{}, nil); err == nil {
		t.Fatal("G2.1e FAILED: an unknown Kind was accepted. A pack adds kinds by extending the core " +
			"deliberately, not by the core accepting any string.")
	}
	if _, err := envelope.New("e1", now, envelope.Answer, envelope.Class("probably"), envelope.Producer{}, nil); err == nil {
		t.Fatal("G2.1e FAILED: an unknown Class was accepted. The four classes are the laundering boundary.")
	}
}

// G2.1f — a pack's Domain block round-trips VERBATIM.
//
// The core neither reads it nor damages it. This is the property that lets a future pack put
// a sensor observation on the same timeline as an answer given today.
func TestG21f_DomainRoundTripsVerbatim(t *testing.T) {
	e := good(t)
	raw := json.RawMessage(`{"type_raw":"a-f-A-M-F-Q","video_uid":"x-1","nested":{"a":[1,2,3]}}`)
	e.Domain = map[string]json.RawMessage{"tak": raw}

	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back envelope.Envelope
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	got, ok := back.Domain["tak"]
	if !ok {
		t.Fatal("G2.1f FAILED: the pack's Domain block did not survive a round trip. The core must carry " +
			"it verbatim — every ingest loss is also a round-trip loss.")
	}
	if !jsonEqual(t, got, raw) {
		t.Fatalf("G2.1f FAILED: the Domain block was ALTERED in transit.\n got: %s\nwant: %s", got, raw)
	}
}

// G2.1g — no core package REASSIGNS an envelope's Class or Kind after construction.
//
// A mutable class is a laundering path with extra steps: measured -> inferred -> measured and
// the citation trail never notices.
//
// REOPENED 2026-07-19 (Option C — Dave). The original gate scanned api/envelope for a `Set…`
// METHOD and passed when none existed. But Class is an EXPORTED FIELD, so the laundering path
// was never a method — it was one statement, `e.Class = envelope.Measured`, and the setter-
// regex was green over it. That is a proxy (does a setter exist) standing in for the effect
// (can a Class change after construction) — the exact miss this project keeps making: an
// import check over stringly-typed coupling, a regex over registration, a path rule beaten by
// `gate/`. Found by an out-of-loop audit, because the reviewer that wrote this gate shared its
// blind spot and its self-authored mutant would never have chosen the mutation it missed.
//
// The fix keeps the Envelope a plain JSON struct (the wire format needs it) and enforces
// immutability by the SAME technique as G2.1a, which is the soundest gate in this unit: scan
// the core for the EFFECT — an assignment to .Class/.Kind — rather than for a method name.
// api/envelope is excluded (scanCore does this): New legitimately sets the fields at
// construction there, and only there.
//
// Residual, recorded honestly: a plain exported struct can also be built by literal
// (`envelope.Envelope{Class: X}`), bypassing New's validation. That is a construction-bypass,
// not a post-construction relabel, and its backstop is the store: Append validates every
// envelope on the way in (G2.2d). This gate is scoped to reassignment, which is the laundering
// path the audit named.
func TestG21g_ClassNotReassignedInCore(t *testing.T) {
	// `\b` so .Classification is not a hit; `=[^=]` so `==` comparison is not a hit.
	if hits := scanCore(t, `\.(Class|Kind)\b\s*=[^=]`); len(hits) > 0 {
		t.Fatalf("G2.1g FAILED — a core package REASSIGNS an envelope's Class/Kind after construction:\n"+
			"  %s\n"+
			"That relabels provenance without the citation trail noticing — measured -> inferred -> measured.\n"+
			"Construct a new envelope through New; never rewrite an existing one's class.", join(hits))
	}
}
