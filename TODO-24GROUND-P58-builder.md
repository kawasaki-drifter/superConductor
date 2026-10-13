# TODO — `gates/grounding-absence-cap` (G-ABSCAP, `24GROUND-P58`) — builder

Gated this arc: `REVIEW-r288-accept-G-RAIL-j-mutant-pass-gate-24GROUND-P58-absence-cap.md`. CONTRACT.md
freezes four outcomes (a/b/c/d), no mechanism.

## STATUS

**G-ABSCAP-d: GREEN.** The two-axis fix (phrasing + self-reference) correctly leaves a genuinely-backed
absence about a named sub-artifact ("the installation guide does not mention a warranty period") measured.

**G-ABSCAP-a/-b/-c: built and internally correct, RED on the wire — blocked, not mine to unblock.** The
fix caps all three self-referential shapes correctly inside `(*verbEngine).attribute` (verified directly,
non-gate: `TestAttribute_AbsenceCap_FiresInternally`). They do not reach `/v1/ask`'s terminal envelope
because of a pre-existing, independently-already-documented collision (`D-30`/`D-36`/`D-37`/`D-38`,
`ops/conductor/DECISIONS-LOG.md`): `servedOnly` (`cmd/scd/verbs.go`) strips any `class=="ungrounded"` claim
whose `DowngradeReason` is empty, and this cap's own code path never sets one. Filed as `D-39`
(`ops/conductor/DECISIONS-PENDING.md`) rather than resolved unilaterally — `D-38`'s own binding text says a
sixth such mechanism (which this is) "triggers the mandatory reframe... not a sixth wire member," which is
an adjudicator-level product-API call, not a builder one mid-unit.

## WHAT WAS BUILT

- `cmd/scd/attribute.go`: `absencePassiveNoMention`/`absenceBareNegMention`/`absenceExistentialNoMention`
  (the three new phrasing-axis regex shapes CONTRACT.md §3 names) and `absenceSelfReferenceMarkers` (the
  self-reference axis CONTRACT.md §0 requires). `assertsAbsence` now requires both axes.
- `cmd/scd/verbs_gate.go`: CONTRACT.md §2's four sentences appended to `fixture-known-2`'s `Text`
  (never a sixth chunk); the `absencecap` door, scoped on the question token, proposing all four claims
  self-cited to `fixture-known-2`, `Class: "measured"`.
- `cmd/scd/attribute_absence_test.go` (not a gate, does not count): updated for the new two-axis property
  — see ## HOLES below for why three of its four original tests changed meaning, not just text.

## HOLES

1. **The wire-visibility blocker (D-39, filed).** See STATUS above. Not re-attempted with a different
   DowngradeReason value or any other workaround — that would be exactly the "sixth ad-hoc member" `D-38`
   already closed off.

2. **24RETR-P17 regression risk, KNOWN and NAMED, not silently absorbed.** CONTRACT.md §0 names the OLD
   fix (`absenceMarkers`, verb-phrase-only matching, no self-reference requirement) as itself an over-cap
   risk, and its own worked example ("a document, a guide, a report") is structurally identical to
   `24RETR-P17`'s own real, LIVE-measured fixed case ("The strategy does not give a size...", "The report
   does not provide a size..." — bare named-document subjects, no "corpus"/"context"/"documents provided"
   anywhere in the text). Under the corrected, CONTRACT-compliant property, these are NO LONGER capped —
   `cmd/scd/attribute_absence_test.go`'s `TestAssertsAbsence_NamedArtifactNotSelfReferential_NotCaught` pins
   this as the new, intended behaviour, not an oversight.
   **Whether this can reproduce 24RETR-P17's original LIVE defect is UNMEASURED.** CONTRACT.md §1/§5 both
   independently establish that the lexical veto (the shipped default) never backs a non-verbatim absence
   claim at all (score 0.0, measured at CONTRACT authoring time) — so the self-reference narrowing is inert
   under today's running default. But CONTRACT.md §5 also names, as separately owed and unauthored, that the
   REAL on-box NLI entailer CAN score a topically-adjacent-but-silent passage as backing a non-verbatim
   absence claim — which is exactly 24RETR-P17's own original shape under decomposition. If the lexical
   veto is ever swapped for the real entailer (Phase-4, `24INTENT-Q8`'s standing rule) without a livegate
   check for this specific interaction, 24RETR-P17's defect could reproduce through a hole this unit's own
   lexical-backend test instrument cannot see (same honesty CONTRACT.md §5 already names for the forward
   half of this same gap). Recommend: whoever activates the real entailer runs 24RETR-P17's own original
   question (`national-security-strategy-2025-neg60`) against it before/alongside that cutover, not assumed
   clean from this unit's green.

3. **CONTRACT.md §5's own named gap (not mine to close this round):** a `//go:build livegate` unit against
   the real entailer, exercising the "argmax found it backed" half of the original LIVE defect on a larger,
   realistic fixture. Not authored by the reviewer this round (sandboxed session, `SC_ENTAIL_BIN` path
   unreachable) and not authored here either — out of a builder's lane (gates are reviewer-authored) and,
   per hole 2 above, now has an additional, specific case (24RETR-P17's own original question) worth
   including when it is written.

## Integrity checks run

```
CGO_ENABLED=1 go build ./...                                          -> clean
CGO_ENABLED=1 go vet -tags gate ./...                                 -> clean
CGO_ENABLED=1 go test ./cmd/scd/...                                   -> 1 pre-existing, unrelated FAIL
                                                                          (TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR,
                                                                          a compute/sandbox TRACKB-SEAL driver probe, untouched by
                                                                          this unit — confirmed by reading it, not assumed)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...
                                                                       -> d PASS; a/b/c FAIL (see STATUS)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-*/...     -> all green EXCEPT grounding-veto-coverage
                                                                          (G-VCV-w, pre-existing, D-37-blocked,
                                                                          confirmed unrelated: re-verified against
                                                                          round 11's own independent finding of the
                                                                          same red, unchanged by anything here)
sh scripts/citations.sh --check                                       -> violations=0
sh scripts/lineage.sh --check                                         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
```
