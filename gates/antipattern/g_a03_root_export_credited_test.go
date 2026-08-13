//go:build gate

// A03-ROOT-EXPORT — the census must CREDIT callers of root-`package superconductor` exports.
//
// Authored r116 (2026-08-13) for OPEN-FINDINGS `24TRIP-P16` (MED, REVIEWER lane), Property 2 (census
// correctness). GATE-FIRST: authored before any census fix, RED at HEAD, and it observes the census's OWN
// OUTPUT (`a03DeadSet`), not a proxy for it.
//
// THE DEFECT, MEASURED (RUN at HEAD). `a03DeadSet` resolves an internal import by
// `strings.HasPrefix(p, "superconductor/")` (antipattern_test.go:88, :127) and `strings.TrimPrefix(p,
// "superconductor/")` (:130) — both assume a TRAILING SLASH. The module root package `superconductor`
// (embedded_ingestor.go, repo root) is imported by the BARE path `"superconductor"` (no slash), so :127's
// `!strings.HasPrefix("superconductor", "superconductor/")` is true and the import is DROPPED. Every caller
// of a root-package export that lives in another package is therefore never credited, and a live export is
// reported dead. The census is structurally blind to the whole root package's cross-package call sites — one
// symbol today, and it grows with each root-package export.
//
// MEASURED: `ExtractIngestor` (embedded_ingestor.go:37, `package superconductor`) has a production caller at
// cmd/scd/ingestor_bundle.go:24 (`superconductor.ExtractIngestor(dir)`; `go build ./cmd/scd` exit 0), yet
// `a03DeadSet` lists `./ExtractIngestor` dead — which is WHY `TestA03Ledger_TheStandingSetIsFrozen` went red
// (14->15) and rode 33 commits as a false positive.
//
// WHAT THIS GATE OBSERVES — THE EFFECT, BOTH HALVES.
//   - RED half: a root-package export WITH a live cross-package caller (`./ExtractIngestor`) must NOT be in
//     the dead set. Reverting the census fix (restoring the slash-only prefix match) reds this. RED at HEAD.
//   - anti-vacuity half: the census must STILL report a genuinely uncalled export dead
//     (`services/seal/UnsealDEK`, a frozen a03Ledger governance-precedes-consumer entry). A fix that
//     blanket-credited the tree — the `23STORE-F4` shape, the correction that destroys the detector — greens
//     the RED half while turning the census off; this half forbids exactly that.
//
// HOLE (recorded for the acceptance mutant — REVIEW-r116). The OVER-credit direction SPECIFIC to the root
// package (a broken fix that credits EVERY root-`superconductor` export regardless of caller) is not gateable
// on this tree: `ExtractIngestor` is the only root-package export today and it HAS a caller, so no uncalled
// root export exists to plant, and `a03DeadSet` scans the real tree rather than a fixture. The acceptance
// reviewer must verify by READING that the fix is NARROW — map the bare `"superconductor"` import to dir `.`
// ONLY, leaving the no-caller flag intact — and record it.
//
// DO NOT discharge the HEAD red by adding `./ExtractIngestor` to `a03Ledger`. It HAS a consumer, so that
// records a FALSE governance reason (`24TRIP-P16` remedy trap) and freezes a census blind spot into the
// permanent ledger forever. The correct fix is the census.

package antipattern

import "testing"

func TestA03RootExport_CreditsCrossPackageCaller(t *testing.T) {
	dead := a03DeadSet(t)

	// RED half — the census must credit the caller of a live root-package export.
	if pos, isDead := dead["./ExtractIngestor"]; isDead {
		t.Errorf("A03-ROOT-EXPORT FAILED — the census lists `./ExtractIngestor` (%s) as having no production\n"+
			"caller, but it does: cmd/scd/ingestor_bundle.go:24 calls `superconductor.ExtractIngestor(dir)` and\n"+
			"`go build ./cmd/scd` exits 0.\n\n"+
			"`a03DeadSet` resolves internal imports by a `\"superconductor/\"` prefix that assumes a trailing\n"+
			"slash (antipattern_test.go:88, :127, :130). The root package is imported as the bare\n"+
			"`\"superconductor\"`, so the caller's import is dropped and every cross-package call site of a\n"+
			"root-package export is uncounted. Map the bare `\"superconductor\"` import to dir `.`.\n"+
			"OPEN-FINDINGS 24TRIP-P16.\n\n"+
			"Do NOT discharge this by adding `./ExtractIngestor` to `a03Ledger` — it HAS a consumer, so that\n"+
			"records a false governance reason and freezes a census blind spot into the permanent ledger.",
			pos)
	}

	// anti-vacuity half — the census must still flag a genuinely uncalled export dead. If this stops being
	// dead, either the seal wiring genuinely changed (a ledger discharge that belongs in
	// TestA03Ledger_TheStandingSetIsFrozen, not here) or a fix blanket-credited the tree — the correction that
	// turns the detector off.
	if _, isDead := dead["services/seal/UnsealDEK"]; !isDead {
		t.Errorf("A03-ROOT-EXPORT FAILED (anti-vacuity) — `services/seal/UnsealDEK` is a frozen a03Ledger entry\n"+
			"(a governance-precedes-consumer symbol with no production caller) and the census no longer reports\n"+
			"it dead. A census that credits a symbol with NO caller is not a fix, it is the detector switched\n"+
			"off (`23STORE-F4` shape). If UnsealDEK legitimately acquired a caller, that is a ledger discharge\n"+
			"and belongs in TestA03Ledger_TheStandingSetIsFrozen, not here.")
	}
}
