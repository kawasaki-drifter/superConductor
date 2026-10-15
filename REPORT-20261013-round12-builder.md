# REPORT — builder, round 12, 2026-10-13 — `gates/grounding-absence-cap` (G-ABSCAP, `24GROUND-P58`) built, partially green

## Orientation

`git symbolic-ref --short HEAD` → `main`. Newest `REVIEW-*.md`:
`REVIEW-r288-accept-G-RAIL-j-mutant-pass-gate-24GROUND-P58-absence-cap.md` — gates `gates/grounding-absence-cap`
(`G-ABSCAP`, `24GROUND-P58`), CONTRACT + `g_abscap_test.go` authored, RED by construction (fixture/door not
yet built). This is the newest not-yet-built unit; took it.

## What was built

- `cmd/scd/attribute.go`: `assertsAbsence` now requires BOTH an absence-phrasing verb (existing
  `absenceMarkers`, plus three new regex shapes — `absencePassiveNoMention`/`absenceBareNegMention`/
  `absenceExistentialNoMention` — for CONTRACT.md §3's passive/bare-negation/existential forms) AND a
  self-reference to the corpus/context/documents themselves (`absenceSelfReferenceMarkers`) — closing
  CONTRACT.md §0's own named over-cap risk (the shipped list already capped a genuinely corpus-backed fact
  about a named sub-artifact's own silence).
- `cmd/scd/verbs_gate.go`: CONTRACT.md §2's four fixture sentences appended to `fixture-known-2` (never a
  sixth chunk) and the `absencecap` door, proposing all four claims self-cited to `fixture-known-2`,
  `Class: "measured"`.
- `cmd/scd/attribute_absence_test.go` (not a gate, does not count toward done): updated for the new
  two-axis property — three of the four original tests now pin SELF-REFERENTIAL subjects (the corpus does
  X) rather than bare named documents (the strategy/report does X), with a new test
  (`TestAssertsAbsence_NamedArtifactNotSelfReferential_NotCaught`) pinning that the bare-named-document
  shape is now correctly NOT capped. New tests added for the phrasing axis directly and for
  `(*verbEngine).attribute`'s own internal effect.

## Gate state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...
  G-ABSCAP-d  PASS
  G-ABSCAP-a  FAIL
  G-ABSCAP-b  FAIL
  G-ABSCAP-c  FAIL
```

**a/b/c are built and internally correct, not wire-visible — a pre-existing, independently-documented
blocker, not a defect in this round's logic.** Verified directly (non-gate,
`TestAttribute_AbsenceCap_FiresInternally`): the absence cap DOES fire and DOES clear the citation for all
three shapes. They never reach `/v1/ask`'s terminal envelope because `servedOnly` (`cmd/scd/verbs.go`)
strips any `class=="ungrounded"` claim whose `DowngradeReason` is empty, and this cap's call site — a
candidate DID clear threshold (`ok==true`), unlike every existing `DowngradeReason`-setting branch — never
sets one. This is the SAME `servedOnly`-strips-the-witness collision `ops/conductor/DECISIONS-LOG.md`
already tracks across four rulings (`D-30`→`G-PRJ-w`/`G-PRJ-a`/`G-FRC-w`; `D-36`→`G-VSUB-a`;
`D-37`→`G-VCV-w`, "support", staged not built; `D-38`→`G-PCC-w`, "class", staged not built) — this is a
SIXTH distinct instance. `D-38`'s own binding text: a sixth mechanism "triggers the mandatory reframe...
not a sixth wire member." I did not invent a seventh/sixth ad-hoc value to force green — filed `D-39`
(`ops/conductor/DECISIONS-PENDING.md`) instead, recommending G-ABSCAP-a/-b/-c stay honestly RED until that
reframe (or a ruled one-off) lands, matching `D-37`'s own explicit precedent for the identical-shape
`G-VCV-w` ("stays honestly RED until then — not re-scoped, not silently marked blocked"). Full trace and
options in `D-39`'s own text.

**This is not new news I am breaking — it is a pre-existing structural fact I inherited by building this
unit**, same as round 11 independently found `G-VCV-w`/`G-PCC-w` red for reasons D-37/D-38 already name.

## HOLES (full text in `TODO-24GROUND-P58-builder.md`)

1. The wire-visibility blocker (D-39, filed, not resolved here).
2. **24RETR-P17 regression risk, named not hidden.** The corrected property un-caps bare named-document
   absence claims ("the strategy does not give a size...") that `24RETR-P17` previously, deliberately,
   capped — CONTRACT.md §0's own worked example matches this shape almost verbatim, so this is the
   CONTRACT's intended correction, not an oversight on my part. Whether `24RETR-P17`'s original LIVE defect
   can reproduce is unmeasured: inert under today's lexical-veto default (CONTRACT.md §1 measures 0.0 for
   any non-verbatim absence claim), but CONTRACT.md §5 separately names that the real NLI entailer CAN
   score exactly this shape as backed — the same forward-compatibility gap CONTRACT.md §5 already flags,
   now with a concrete historical regression case attached (`national-security-strategy-2025-neg60`) for
   whoever authors that livegate unit.
3. CONTRACT.md §5's own named gap (the livegate unit against the real entailer) — reviewer-lane, not
   authored this round, not authored here either.

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                          -> clean
CGO_ENABLED=1 go vet -tags gate ./...                                 -> clean
CGO_ENABLED=1 go test ./cmd/scd/...                                   -> 1 pre-existing, unrelated FAIL
   (TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR — a compute/sandbox TRACKB-SEAL driver probe;
   read in full, confirmed unrelated to this unit, untouched by this round's diff)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-*/...    -> all green except
   grounding-veto-coverage (G-VCV-w, pre-existing, D-37-blocked, unchanged by this round — re-confirmed,
   not assumed, against round 11's own independent finding of the same red)
sh scripts/citations.sh --check                                       -> violations=0
sh scripts/lineage.sh --check                                         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
```

## What is committed and what is not

Committed: `cmd/scd/attribute.go`, `cmd/scd/verbs_gate.go`, `cmd/scd/attribute_absence_test.go`,
`TODO-24GROUND-P58-builder.md`, `ops/conductor/DECISIONS-PENDING.md` (D-39).

NOT committed, left for the reviewer/operator exactly as found: `gates/grounding-absence-cap/` (CONTRACT.md
+ `g_abscap_test.go`) — reviewer-authored, sitting untracked since `REVIEW-r288`; per this project's
standing rule the builder never writes or stages `gates/`, including by `git add`.
