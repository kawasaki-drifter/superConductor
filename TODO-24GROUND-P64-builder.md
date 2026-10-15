# TODO — 24GROUND-P64 (G-ABSCAP-g/-h, G-ABSSCO-g/-h) — builder

Gated r329 (`8b19ec11a`): `gates/grounding-absence-cap/CONTRACT.md` and `gates/grounding-absence-scope/
CONTRACT.md` both amended #2 — under-cap mirror of the `24GROUND-P63` clause-split fix. Tests already
exist (`g_abscap_test.go` g/h, `g_absscope_test.go` g/h), RED by construction (fixture not built).

## Diagnosis (independently re-traced against `cmd/scd/attribute.go:302-364`)

`24GROUND-P63`'s fix made `assertsAbsence` a per-clause OR requiring BOTH axes in the SAME clause. That's
correct for (f)/(d)'s direction (an unrelated self-reference clause must not cap a genuinely-backed
sub-artifact absence in a different clause) but wrongly assumes a CORPUS-SILENCE claim never splits its
own self-reference out of the absence verb's own clause. (g)/(h) are exactly that split
("Looking at the documents provided, no successor to the appliance is mentioned." / "No successor ... is
mentioned, according to the documents provided.") — neither clause carries both axes, so the per-clause OR
returns false and the cap doesn't fire.

**The distinguishing feature between (f)/(d) and (g)/(h):** (d)/(f)'s absence verb is the ACTIVE
transitive shape "does not mention" with an explicit named subject right there in the SAME clause (the
installation guide / the warranty card) — a competing, named sub-artifact. (a)/(g)/(h)'s absence verb is
one of the IMPERSONAL shapes (passive "no … is mentioned", bare "is not mentioned", existential "no
mention of") that names no subject at all — there is no competing sub-artifact signal to protect.

**Fix:** split `absenceMarkers`' phrasings into two groups. The active-transitive subset (`does/did not
state/provide/mention/specify/give/characterise/characterize`) keeps the `24GROUND-P63` clause-scoped
requirement unchanged (axis 2 must be in the SAME clause as the verb). The impersonal subset (the rest of
`absenceMarkers`, plus the three regexes) allows axis 2 to be satisfied by a self-reference ANYWHERE in
the claim (any clause) — there is no named subject in that clause for a split-out self-reference to be
*not about*.

Traced against every row:
- a/b/c: single clause, impersonal shape + self-ref same clause → still capped (unchanged).
- d: active-transitive, no self-ref anywhere → not capped (unchanged).
- f: active-transitive in clause 2, self-ref only in clause 1 → same-clause required, clause 2 has none →
  not capped (unchanged, measured).
- g/h: impersonal shape in one clause, self-ref in the other clause → claim-wide check for impersonal
  shapes → self-ref found → capped (NEW, fixes the under-cap).
- G-ABSSCO mirrors: identical, `absenceScopeNounRE` plays self-ref's role, same claim-wide/same-clause
  split by shape kind.

## Steps

1. `cmd/scd/attribute.go` — add `absenceActiveTransitiveMarkers` (the 14-entry active subset), restructure
   `assertsAbsence`/`clauseAssertsAbsence` into a shape-classified clause scan (active-transitive stays
   same-clause; impersonal falls back to claim-wide self-reference). Keep `absenceClauses` unchanged.
2. `cmd/scd/verbs_gate.go` — append the two new sentences to each sibling's door (both already have the
   `doorAskedAbout` wiring described by `assertCapped`'s shared helper) — `absencecap` door gets
   `selfRefPassiveFrontedSplit`/`selfRefPassiveTrailingSplit`; `absencescope` door gets
   `scopeDeterminerFrontedSplit`/`scopeDeterminerTrailingSplit`. Append to `fixture-known-2`'s `Text` at
   the very end (CONTRACT §2's append-not-add order: G-ABSCAP's pair first, then G-ABSSCO's pair).
3. Run `CGO_ENABLED=1 go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...`
   — all of a/b/c/d/f/g/h green, both units.
4. Run `cmd/scd`'s own `!gate` unit tests (`attribute_absence_test.go`) to confirm no regression.
5. Commit discipline per CLAUDE.md: citations.sh, lineage.sh, TestG09, `go build ./...`.

## HOLES

(none yet — update if the mechanism needs a third classification bucket once implemented)
