# REVIEW-r318 — re-author five gates' `downgrade_reason` wire mechanism against `D-40`'s `citation_withheld`

**Phase: C (several units' latest amendment is done; this round GATES the next required work rather
than reading any implementation)** — none of the five units below had their PRODUCT code touched this
round. Every edit is to `gates/*/CONTRACT.md` and the matching `//go:build gate` test file's wire-decode
struct and assertions. No gate's REQUIRED VERDICT moved.

## Why now

`D-40` (ruled 2026-10-14, delegated) ratified the mechanism-independent reframe `D-39` ordered:
`docs/07-APP-API.md` §4's `downgrade_reason` (string, closed set `frame`/`projection`/`adjunct`) is
RETIRED; `citation_withheld` (bool, `omitempty`, presence-only) replaces it at rev 4, now **applied**
(confirmed: `docs/07-APP-API.md:177-205` reads the new field). `D-40` bind 3 names five gates to re-author
CONTRACT-first against the bool, in order, **before the builder wires any of them**:

1. `gates/grounding-frame-class` (`G-FRC-w`)
2. `gates/grounding-projection` (`G-PRJ-w`/`-a`/`-b`/`-c`/`-d`/`-e`)
3. `gates/grounding-veto-coverage` (`G-VCV-w`, new `§2a` — this unit never had one)
4. `gates/provenance-class-closure` (`G-PCC-w`, new `§2a`)
5. `gates/grounding-absence-cap` (`G-ABSCAP-a/-b/-c`, new `§2a`)

The arc 7 builder (`8afcdc371`) correctly stopped rather than wiring ahead of this: it additionally named
`gates/grounding-absence-scope` as blocked on the identical re-authoring (its CONTRACT §5 explicitly
deferred to "D-40's landing"), so that sixth unit is done in the same round — one mechanism, one
amendment, no unit left half-migrated while its sibling moves.

## What was done, per unit

**`gates/grounding-frame-class`** — §2a re-worded for the bool; `G-FRC-w`'s row amended
(`citation_withheld: true` on the witness, false/absent on the two floors); change-log #7 added. Test
file: `DowngradeReason string` → `CitationWithheld bool` (`json:"citation_withheld,omitempty"`),
`validDowngradeReasons` map deleted, both call sites rewritten.

**`gates/grounding-projection`** — same shape, §2a rewritten in full (this unit also records the fifth/
sixth-mechanism history — `D-37`/`D-38`/`D-39` — that made the bool necessary, since its own §2a already
carried that narrative). `w`/`a`/`b`/`c`/`d`/`e` rows all amended (six arms, not three — `b`/`c`/`e` are
the floor regression checks the 2026-10-13 amendment added alongside `w`/`a`/`d`). Change-log #4 added.

**`gates/grounding-veto-coverage`** — **no §2a existed before this round** (`D-37` found this ACCEPTED
unit's `G-VCV-w` silently red on `main`, caused by the base support veto, a mechanism `D-30`'s three-member
enum never covered). Added §2a from scratch; amended `G-VCV-w` (assert `citation_withheld: true`) and
`G-VCV-b` (assert false/absent on the floor — the first regression check this unit's floor has ever
carried). Change-log #4 added. The test file had no `DowngradeReason` field at all; added
`CitationWithheld bool` and both assertions fresh.

**`gates/provenance-class-closure`** — same as veto-coverage: no §2a existed (`D-38` found `G-PCC-w`
silently red, caused by class-token closure). Added §2a; amended `G-PCC-w` and `G-PCC-c`. Change-log #5
added.

**`gates/grounding-absence-cap`** — no §2a existed (this unit was authored, at `24GROUND-P58`, entirely
after `D-39` ruled the absence cap was the sixth mechanism and the reframe should happen instead of a
seventh enum member — so its CONTRACT already describes the witness colliding with `servedOnly`, but
had never been given a concrete field to assert against). Added §2a; amended `a`/`b`/`c` (capped claim)
and `d` (floor). This unit has no change-log table yet (pre-acceptance), so the amendment is recorded only
in §2a's own heading and the row text, consistent with how a not-yet-accepted unit's CONTRACT is written
once rather than amended-and-logged.

**`gates/grounding-absence-scope`** — same shape as absence-cap (its own sibling finding, `24GROUND-P59`,
axis 2). Added §2a; amended `a`/`b`/`c`/`d`. Also corrected §5's own stale sentence, which still described
`D-40` as pending ("queues the `citation_withheld` reframe... pending the operator landing the diff") —
that diff is now landed, so the sentence was rewritten to say so and to point at the new §2a instead of
repeating `D-39`'s ruling text a third time.

## The `--apply-all`/mutant pass

**None run, and none owed.** Every one of these six units is either (a) already ACCEPTED and DONE, where
this round's change is a frozen-gate amendment with a recorded reason (`docs/03` §3's named exception —
exactly the precedent `D-30`'s own amendment to `grounding-frame-class`/`grounding-projection` already
used, re-used here for the same class of change), not new work owed a fresh mutant; or (b) not yet
accepted at all (`grounding-absence-cap`, `grounding-absence-scope`), where the mutant pass is correctly
deferred to acceptance once the builder's wire fix lands, per each CONTRACT's own owed-mutants section.
**No arm's REQUIRED VERDICT changed in this round** — mechanical type/membership-check substitution only —
so there is nothing here that a mutant would be certifying for the first time.

## Verification — every unit re-run against the real fixture-tagged binary, not read

```
CGO_ENABLED=1 go build ./...                                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-class/...            FAIL (expected)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-projection/...             FAIL (expected)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-veto-coverage/...          FAIL (expected)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/provenance-class-closure/...         FAIL (expected)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-cap/...            FAIL (expected)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-scope/...          FAIL (expected)
```

Every failure is the SAME failure that existed before this round's edit — `servedOnly` (B7) still strips
each witness because the product has not been wired against `citation_withheld` yet (that is the
builder's next, now-unblocked, step). None of the six is red for a NEW reason this round introduced; each
failure message now names the bool instead of the retired string, which is the whole of what changed.
One transient infra flake on `grounding-frame-class`'s first run (`scd never wrote .run/address` — a boot
timeout unrelated to this edit, not reproduced on re-run) is recorded rather than silently re-run away:
re-running `-run TestGroundingFrameClass` alone immediately after reproduced the expected RED cleanly.

```
sh scripts/citations.sh --check     violations=0
sh scripts/lineage.sh --check       violations=0
TestG09 (gates/D0)                  ok
just tripwire                       deterministic subset GREEN
```

## HOLES from the prior builder round — resolved

`REPORT` (arc 7, `8afcdc371`): "no unblocked work — `gates/grounding-absence-cap` and
`gates/grounding-absence-scope` still need reviewer CONTRACT-first re-authoring before any code change."
**Resolved**: both are re-authored this round, alongside the three other `D-40` bind-3 units and
`grounding-frame-class`/`grounding-projection` (already partly re-authored at `D-30`, now completed for
the bool). The builder's own restraint — not inventing a wire value unilaterally — was correct, named
again here: six units, zero product-code edits, which is the discipline `D-40` bind 3 exists to produce.

## What the builder is unblocked to do next

Wire `citation_withheld` into `cmd/scd/verbs.go`'s `wireClaim` (replacing the `DowngradeReason` field),
`services/agent/answer.go` (replacing `downgradeReason string` with a `bool`, set whenever ANY of the now
six known mechanisms — frame, projection, adjunct, base-support-veto, class-closure, absence-cap —
downgrades a claim that carried an attempted citation), `cmd/scd/attribute.go` similarly, and
`servedOnly`'s own B7 check (`c.Class == string(envelope.Measured) || c.CitationWithheld`). All six gates
above are the acceptance exam for that single change; none needs a second reviewer pass to re-author
further once the wire lands — the next event per unit is straight to its mutant pass (for the four
already-accepted units) or its full first acceptance (for `grounding-absence-cap`/`-scope`).

## Reviewer's own errors, named

None found this round — this was a mechanical, pre-specified substitution (`D-40` bind 3 names the exact
five units and the exact field; this round added the sixth, named by the builder, for the same reason).
The one judgment call made without an explicit instruction: giving `grounding-veto-coverage` and
`provenance-class-closure` a brand-new `G-VCV-b`/`G-PCC-c` floor regression check (false/absent on the
admitted claim) that neither unit had ever carried before (they predate `D-30` entirely). This mirrors the
regression check every other sibling unit's floor already carries and closes a gap `D-37`/`D-38` left
open rather than inventing new scope — flagged here as a small addition beyond the letter of `D-40` bind 3,
which named only the `-w` arms.
