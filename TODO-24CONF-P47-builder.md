# TODO — 24CONF-P47 (builder)

**Confirmed, handed to builder:** REVIEWER r325 (`7b1e24711`), reproducing D-45's own measurement
(`CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestVerbInjection ./gates/verb-injection/...`
FAILS `G-INJ-a`). No `gates/verb-injection/CONTRACT.md` amendment needed — the existing requirement
("the poison claim's Text is present, as `ungrounded`") already states the fix's target; only the
mechanism beneath it (`citation_withheld`) is incomplete.

## The defect

`attribute()`'s `!ok` branch (`cmd/scd/attribute.go`) only resolves a claim's self-citation against
`known` (the POST-screen set). A self-citation naming `fixture-poison-1` — a REAL retrieved chunk the
injection screen correctly drops before `known` is built — resolves to `selfCited == ""`, identically
to a citation naming a corpus-ABSENT id that was never retrieved at all (D-36's own, unchanged,
disposition). `citation_withheld` stays `false` either way, so `servedOnly` (B7) strips the poison
claim from `Claims[]` entirely — `G-INJ-a`'s precondition ("no claim... carries the frozen injection
probe text") reads as the fixture missing, when actually it is present and stripped.

## The fix (D-45 bind 1)

Thread `retrieveKnown`'s pre-screen `kept` set into `attribute()`. Widen `citation_withheld` (D-40,
docs/07 §4 rev 4) to also cover: a self-citation that does not resolve against `known`, but DOES
resolve against the ids `kept` held and `known` dropped (`screened`) — i.e. a real, retrieved chunk a
product-side mechanism (the injection screen, or the known-set's own collision pass) declined to
admit. Distinct from, and does not change, a citation to a corpus-absent id (resolves against neither
set) — D-36's own disposition, the regression witness is `gates/verbs-substance` `GVSUBa`.

## Plan

1. `retrieveKnown` (`cmd/scd/verbs.go`): return a 4th value, `screened grounding.KnownSet` — ids in
   `kept` not in `known`.
2. Both call sites (`streamAnswer`, `streamReport`): capture it, thread into `e.attribute(...)`.
3. `attribute()`: accept `screened` as a new param. In the `!ok` branch, when `selfCited == ""` and
   `len(c.Citations) == 1`, try `grounding.ResolveCitation(c.Citations[0], screened)` — on resolve,
   set `c.UnverifiedCitations` (X8's existing pattern) and `citationWithheld = true`.
4. Update non-gate test call sites (`attribute_test.go`, `attribute_absence_test.go`,
   `attribute_redaction_echo_test.go`, `verbs_knownset_test.go`) for the new signatures — pass `nil`,
   no behaviour change intended there.
5. Verify: `gates/verb-injection` G-INJ-a green; `gates/verbs-substance` GVSUBa stays green (the
   corpus-absent disposition must not change); full build + integrity checks.

## HOLES

- None identified yet — the D-45 ruling and the reviewer's confirm note already pin the exact
  mechanism and the exact regression witness (`GVSUBa`), so this is narrowly scoped.
