//go:build gate

// Gate L2.6 — the loadout's DETERMINISTIC resident-set memory budget: the always-resident tier is
// refused at provisioning if its summed footprint exceeds the RAM ceiling, and passes if it fits.
// docs/02-DELIVERABLES.md L2.6 · docs/01-ARCHITECTURE.md §1 · ./CONTRACT.md
//
// Written against ./CONTRACT.md's frozen signatures WITHOUT reading any L2.6 implementation — none
// exists (services/router/router.go holds only the L1.1 surface: Entry has no Resident/ResidentBytes
// field, Manifest has no CheckResidentBudget method). Those symbols are not defined yet, so this file
// DOES NOT COMPILE, and `go test -tags gate ./gates/L2.6/` is RED. That is the correct pre-build
// state: a gate committed before its implementation, red until built — the same shape as A03. When
// the builder lands the resident-set budget it goes green; the reviewer's mutant pass then makes it
// done.
//
// DETERMINISTIC, not LIVE. Every property is observed by handing CheckResidentBudget a directly-built
// Manifest — no router construction, no availability oracle, no blob loader, no model. The value
// checked is the production code's own returned error, so the budget may be reported Operational. The
// LIVE half — the DISK governor refusing a real pull under real disk pressure — is deferred with its
// revival condition in ./CONTRACT.md ("The LIVE half").
//
// The load-bearing invariant: the overflow is REFUSED at provisioning (a pure function of the
// manifest), never discovered in the field (docs/01 §1, docs/04 #6); the charge is the SUM of the
// ALWAYS-RESIDENT set only — the on-demand reasoning/specialist models are not charged (docs/01 §1).
package l26

import (
	"testing"

	"superconductor/services/router"
)

const giB = 1 << 30 // 1 GiB in bytes — the docs' budget is stated in GB (docs/01 §1).

// resident builds a Resident entry with an attested footprint of n bytes.
func resident(name string, cap router.Capability, n int64) router.Entry {
	return router.Entry{Name: name, Capability: cap, Tier: router.T2, Digest: "d-" + name,
		Resident: true, ResidentBytes: n}
}

// onDemand builds a NON-resident entry with a footprint of n bytes (loaded on demand — the primary
// reasoning model or the hot-swap specialist; docs/01 §1). It must never be charged against the
// always-resident ceiling.
func onDemand(name string, cap router.Capability, n int64) router.Entry {
	return router.Entry{Name: name, Capability: cap, Tier: router.T2, Digest: "d-" + name,
		Resident: false, ResidentBytes: n}
}

// G26a — the budget REFUSES at provisioning above the ceiling and PASSES at/under it, and the
// ceiling is actually READ. Both halves on ONE manifest (resident set sums to exactly 6 GiB): a
// generous ceiling admits it, a ceiling one byte below the sum refuses it, and the exact-equal
// ceiling FITS. This kills the always-pass check, the always-fail check, the hard-coded/ignored
// ceiling, and pins the strict-"exceeds" boundary (charge == ceiling ⇒ nil; +1 ⇒ error).
func TestG26a_RefusesAboveCeilingPassesWithin(t *testing.T) {
	m := router.Manifest{Entries: []router.Entry{
		resident("embed", router.Embed, 2*giB),
		resident("rerank", router.Rerank, 2*giB),
		resident("guard", router.Guard, 2*giB),
	}} // resident set = 6 GiB

	if err := m.CheckResidentBudget(7 * giB); err != nil {
		t.Fatalf("6 GiB resident set under a 7 GiB ceiling must PASS; got %v", err)
	}
	if err := m.CheckResidentBudget(6 * giB); err != nil {
		t.Fatalf("6 GiB resident set at a 6 GiB ceiling must FIT (exceeds is strict); got %v", err)
	}
	if err := m.CheckResidentBudget(6*giB - 1); err == nil {
		t.Fatalf("6 GiB resident set above a (6 GiB - 1) ceiling must be REFUSED at provisioning, " +
			"not discovered in the field (docs/01 §1); got nil")
	}
	if err := m.CheckResidentBudget(5 * giB); err == nil {
		t.Fatalf("6 GiB resident set over a 5 GiB ceiling must be REFUSED; got nil")
	}
}

// G26b — the charge is the SUM of the resident set, not the largest entry and not the first. Two
// resident entries each individually UNDER the ceiling (4 and 3 GiB, ceiling 5 GiB) but summing to
// 7 GiB OVER it: the correct answer is refuse. A check that returns the max (4 < 5) or reads only
// the first entry (4 < 5) would pass and is caught. The single-entry control proves it is
// specifically the sum-over-two that trips — not "any entry over."
func TestG26b_ChargeIsTheSumNotTheMax(t *testing.T) {
	const ceiling = 5 * giB

	overBySum := router.Manifest{Entries: []router.Entry{
		resident("a", router.Embed, 4*giB),
		resident("b", router.Rerank, 3*giB),
	}} // sum 7 GiB > 5 GiB, yet each entry < 5 GiB
	if err := overBySum.CheckResidentBudget(ceiling); err == nil {
		t.Fatalf("two resident entries (4 GiB + 3 GiB = 7 GiB) over a 5 GiB ceiling must be REFUSED — " +
			"the budget is the SUM, not the max/first entry; got nil")
	}

	control := router.Manifest{Entries: []router.Entry{resident("a", router.Embed, 4*giB)}}
	if err := control.CheckResidentBudget(ceiling); err != nil {
		t.Fatalf("a single 4 GiB resident entry under a 5 GiB ceiling must PASS — proving G26b's "+
			"refusal is the SUM crossing the ceiling, not entry a alone; got %v", err)
	}
}

// G26c — ONLY the always-resident set is charged; the on-demand reasoning/specialist models are not
// (docs/01 §1: they have their own budget lines and load on demand). A small resident set (2 GiB)
// plus a HUGE on-demand model (16 GiB) passes a 6 GiB ceiling; flipping that same model to Resident
// refuses it. This catches the "sum everything" defect (18 GiB would blow every realistic loadout)
// AND proves the Resident flag actually gates the charge (a check that ignores it and charges
// nothing would wrongly pass the flipped case).
func TestG26c_OnDemandModelsNotCharged(t *testing.T) {
	const ceiling = 6 * giB
	small := resident("embed", router.Embed, 2*giB)
	huge := onDemand("reason", router.Reason, 16*giB)

	within := router.Manifest{Entries: []router.Entry{small, huge}}
	if err := within.CheckResidentBudget(ceiling); err != nil {
		t.Fatalf("a 2 GiB resident set plus a 16 GiB ON-DEMAND model must PASS a 6 GiB ceiling — "+
			"on-demand models are not charged against the always-resident budget (docs/01 §1); got %v", err)
	}

	hugeResident := huge
	hugeResident.Resident = true // same 16 GiB model, now in the always-resident tier
	over := router.Manifest{Entries: []router.Entry{small, hugeResident}}
	if err := over.CheckResidentBudget(ceiling); err == nil {
		t.Fatalf("flipping the 16 GiB model to Resident makes the resident set 18 GiB over a 6 GiB " +
			"ceiling — it must be REFUSED; the Resident flag gates the charge; got nil")
	}
}

// G26d — a Resident entry that attests NO footprint is refused, whatever the ceiling. A resident
// model with ResidentBytes <= 0 is how the always-resident tier accretes silently (docs/01 §1); it
// is refused, the mirror of Verify's blank-digest rule — NOT charged as zero. The ceiling is set
// absurdly high so a budget-only (sum-vs-ceiling) implementation would pass and is caught. Both
// halves: a proper footprint at the same ceiling passes; a negative footprint is also refused; and
// a NON-resident zero-footprint entry is NOT refused (the rule is scoped to the resident set).
func TestG26d_ResidentEntryMustAttestFootprint(t *testing.T) {
	const ceiling = 100 * giB // far above anything, so only the footprint rule can refuse

	zero := router.Manifest{Entries: []router.Entry{resident("embed", router.Embed, 0)}}
	if err := zero.CheckResidentBudget(ceiling); err == nil {
		t.Fatalf("a Resident entry with ResidentBytes == 0 attests no footprint and must be REFUSED " +
			"(docs/01 §1 — the resident tier must not drift silently); got nil")
	}

	negative := router.Manifest{Entries: []router.Entry{resident("embed", router.Embed, -1)}}
	if err := negative.CheckResidentBudget(ceiling); err == nil {
		t.Fatalf("a Resident entry with a negative footprint is nonsense and must be REFUSED; got nil")
	}

	ok := router.Manifest{Entries: []router.Entry{resident("embed", router.Embed, 2*giB)}}
	if err := ok.CheckResidentBudget(ceiling); err != nil {
		t.Fatalf("a Resident entry with a real 2 GiB footprint under a 100 GiB ceiling must PASS — "+
			"proving G26d's refusal is the missing footprint, not an always-fail check; got %v", err)
	}

	onDemandZero := router.Manifest{Entries: []router.Entry{onDemand("reason", router.Reason, 0)}}
	if err := onDemandZero.CheckResidentBudget(ceiling); err != nil {
		t.Fatalf("a NON-resident entry with a zero footprint must NOT be refused — the footprint rule "+
			"is scoped to the always-resident set; got %v", err)
	}
}
