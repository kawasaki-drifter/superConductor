# REPORT — 24CONF-P47 (D-45)

**Handed to the builder by REVIEWER r325 (`7b1e24711`):** `gates/verb-injection`'s `G-INJ-a` was RED
on an accepted unit — `citation_withheld` (D-40) did not cover a self-citation naming a real, retrieved
chunk the injection screen (correctly) dropped before `known` was built, so `servedOnly` (B7) stripped
the poison claim from `Claims[]` entirely and the gate's own non-vacuous precondition read as the
fixture missing. No `CONTRACT.md` amendment was needed — confirmed by the reviewer before hand-back.

## What was built

`cmd/scd/verbs.go` — `retrieveKnown` now returns a 4th value, `screened grounding.KnownSet`: the ids
its own pre-screen `kept` set holds that `known` (post-screen) does not — i.e. every id a product-side
mechanism (`guard.Screen`'s taint verdict, or `KnownSetForContext`'s own collision pass) declined to
admit, whatever the reason. Both call sites (`streamAnswer`, `streamReport`) capture it and thread it
into `e.attribute(...)` as a new parameter.

`cmd/scd/attribute.go` — in `attribute()`'s `!ok` branch, when a claim's self-citation does not resolve
against `known` (`selfCited == ""`) and the claim named exactly one citation, that citation string is
now additionally tried against `screened`. If it resolves there — a real, retrieved chunk that was
declined, not a corpus-absent id that was never retrieved at all — `citationWithheld` is forced `true`
and `UnverifiedCitations` records the resolved id, the same rendering X8 already uses for a self-cited
id that named a real admitted chunk but failed the entailment veto. A citation to a corpus-absent id
resolves against neither `known` nor `screened` and is completely unaffected — same disposition as
before this change, matching D-36.

Non-gate test call sites updated for the new signatures (`attribute_test.go`,
`attribute_absence_test.go`, `attribute_redaction_echo_test.go`, `verbs_knownset_test.go`) — all pass
`nil`/discard the new value; none of their own assertions changed.

## The gates' state

- `gates/verb-injection` `TestVerbInjection` (`G-INJ-a`): **PASS** (was FAIL at hand-back).
- `gates/verbs-substance` `TestVerbsSubstance/GVSUBa_anti_laundering_downgrade` (the reviewer's named
  regression witness for the corpus-absent disposition): **PASS**, unaffected.
- Every other consumer of `retrieveKnown`/`attribute`'s changed signature, re-run directly rather than
  assumed: `gates/grounding-projection`, `gates/grounding-absence-cap`, `gates/grounding-absence-scope`,
  `gates/verb-cite`, `gates/known-set` — all **PASS**.

## Exact commands run

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test ./... -skip TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR   # ok (24TEST-P1, pre-existing, unrelated flake skipped)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestVerbInjection ./gates/verb-injection/...     # PASS
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/verbs-substance/...                           # PASS, GVSUBa included
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-projection/... ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/... ./gates/verb-cite/... ./gates/known-set/...   # all ok
sh scripts/citations.sh --check        # violations=0
sh scripts/lineage.sh --check          # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                          # deterministic subset GREEN
```

## HOLES

- None found beyond what D-45 and the reviewer's confirm note already named. The mechanism is narrowly
  scoped to the one widening the ruling specifies; no new wire member, no new pipeline stage.

## Anything in GATES.md/CONTRACT.md believed wrong

- Nothing — the reviewer's confirm note already established `G-INJ-a`'s existing text needs no
  amendment, and this build did not find reason to disagree.

## Stopping point

Green, not accepted. The reviewer's mutant pass is owed next — D-45 bind 2 specifies varying the
screened-real vs. corpus-absent axis, with `gates/verbs-substance`'s `GVSUBa` already serving as the
corpus-absent regression witness (no new axis test needed there, per the reviewer's own note).
