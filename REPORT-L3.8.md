# REPORT — `gates/L3.8` (the Explainer)

Written after the fact, at the reviewer's own flagged gap (REVIEW-r247 HOLES: "the builder did not write
a final `REPORT-L3.8.md` or update `TODO-L3.8-builder.md` past its Phase-1 planning entry"). `gates/L3.8`
was authored by REVIEW-r246 (X1-X9) and already ACCEPTED by REVIEW-r247 (nine mutants, 9/9 RED,
`348e2b2f1`) before this file was written — the implementation reasoning below is reconstructed from the
three builder commits' own messages (`ff25a8a54`, `8e8a5951d`, `9fc035ff5`), which is why the reviewer
could read it in place of a report, per r247's own note. This file exists so the record has one anyway.

## What I built

1. **`TODO-L3.8-builder.md` (Phase 1, `ff25a8a54`).** Gap analysis against `CONTRACT.md`/`GATES.md`: zero
   span infrastructure existed anywhere outside `gates/`/`docs/`. Planned shared infra first (span types,
   classifier, wire plumbing into both `streamAnswer`/`streamReport`), the X8 unverified-preservation fix
   as a prerequisite (X1/X5/X8/X9 all depend on it), then an attack order respecting dependencies
   (X1 → X2/X3 → X8 → X5 → X4 → X6 → X7 → X9).

2. **Shared span/classifier infrastructure (`8e8a5951d`).** New `services/agent/explain.go`:
   `Span`/`SpanKind`(`factual`/`connective`)/`SpanState`(`measured`/`unknown`/`unverified`)/
   `AssembleExplanation` — a rendering layer over the EXISTING `AssembleAnswer`/`AssembleReport` grounded
   claims, zipped 1:1 against the drafted text (no replacement of the underlying claims/class computation,
   per CONTRACT.md §0's "additive" framing). `classify`, the X2/X3 decision point: a span is `connective`
   only if it introduces no new drafted content AND every citation it carries is already in the grounded
   set — a real, relaxable conditional, not a vacuous one (CONTRACT.md §5's named mutant target).
   `grounding.Claim` gains `UnverifiedCitations` (additive): `keptCitations` now also reports citations
   that resolved to `known` but were refused by the veto, distinct from a citation that never resolved —
   the X8 distinction nothing in the codebase could previously make. `cmd/scd/verbs.go`: `wireAnswer`/
   `wireReport` gain `summary`/`body` (`[]wireSpan`), wired into BOTH `streamAnswer` and `streamReport`
   through the SAME `AssembleExplanation` call (X7: one classifier, not two paths that could drift).
   `wireSpan` reuses the existing `wireCitation` shape and `citationInfoByChunkID`'s ask-time resolution
   (X4: scale-independent, deliberately NOT routed through `worthalook.go`'s capped `chunkDocIDs`, which
   `24WALR-P3` later confirmed is broken at corpus scale for an unrelated reason).

3. **X8 correction, measured not assumed (`9fc035ff5`).** Debug reproduction against the real fixture
   pipeline showed `keptCitations`' veto-refusal path (added in the previous commit, matching
   CONTRACT.md's own described mechanism) does NOT fire for this unit's frozen "unbacked" witness claim —
   `cmd/scd/attribute.go`'s `attributeByArgmax` discards the self-citation one stage earlier (the
   self-cited candidate scores 0.0 against the real entailment scorer, hits the existing `!ok` branch, and
   clears `c.Citations` before `AssembleAnswer` ever reaches `keptCitations`). Rather than forcing the
   fixture to match CONTRACT.md's assumed mechanism, I added a SECOND, independent `UnverifiedCitations`
   source on `proposedClaim` itself (set only by `attribute()`, never parsed from model output — a claim
   whose self-cited candidate resolved to a real admitted chunk but scored below threshold is distinguished
   from one that never named a candidate, which must stay bare `unknown` per X2). `explain.go` checks BOTH
   sources; either is sufficient to render `unverified`. Both mechanisms are real and may fire for
   different claim shapes — this fixture happens to exercise the `attribute()`-stage one. Dropped the
   resulting dead `ProposedTexts` helper (caught by the A03 zero-caller ledger before it could rot).

## The gates' state (exact commands, re-run after this report)

```
CGO_ENABLED=1 go build ./...                                          # exit 0
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.8/...         # ok  superconductor/gates/L3.8  68.5s (9/9 PASS)
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

All nine gates green; nine acceptance mutants (X1-X9, authored and run by the reviewer, REVIEW-r247)
each measured RED after mutation, GREEN before. **L3.8 is ACCEPTED** (REVIEW-r247, `348e2b2f1`) — this
report documents the already-accepted work; it does not reopen or re-claim the acceptance.

## What is NOT built, and why that is correct

- **X4's UI footnote-open affordance** — SwiftUI, unobservable by `go test`, explicitly out of scope
  (CONTRACT.md §3). Not touched.
- **`24WALR-P3` / `R3-4` / `24LIB-P1`** — named alongside this unit in the operator's 2026-10-11 pin as
  "worked alongside, never ahead," explicitly reviewer-lane, gate-first, and (checked this round) still
  `OPEN · REVIEWER lane — gate-first` in `OPEN-FINDINGS.md` — no gate exists yet for any of the three, so
  there is nothing for a builder to build against them. Not started.
- **`R3-5`** (liveness signal during long stages) — named as a side-effect risk in CONTRACT.md §3, not
  this unit's fix; no gate exists.
- **Whole-answer/report `class` when spans are mixed measured/unknown/unverified** — inherited unchanged
  from `grounding.Derive`'s existing lattice-meet behavior; spans are an additional rendering layer, not a
  replacement of the class computation. Not a new hole; not touched.

## HOLES

No new holes beyond what `TODO-L3.8-builder.md`'s Phase-1 planning already recorded (the template
connective-glue implementation, since no real prose-drafting step exists in this product yet — resolved
as planned, per REVIEW-r247's own read: "the gates test the wire-observable properties, which hold, and
CONTRACT.md §0 never required model-authored prose"). Nothing in `GATES.md`/`CONTRACT.md` struck me as
wrong; no objection to file.

## Next

Per the operator's 2026-10-11 pin, L3.8's mutant-pass acceptance (done, r247) is not the pin's own
acceptance bar — that is the operator's LIVE dogfood read, not builder or reviewer work. Next unblocked
work in THIS lane is nothing on L3.8 itself. The step-2 prerequisites (`24WALR-P3`, `R3-4`, `24LIB-P1`)
are reviewer-lane and still ungated; builder work on them starts only once their gates exist and are RED.
