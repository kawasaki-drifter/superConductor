# REVIEW r150 — triage only: `24GROUND-P27` NOT gated this pass — it forks on the standing
# `do NOT route` disposition its own two same-day siblings (`P25`/`P26`) already carry, and the row's
# own text declines to resolve that fork itself

Starting state: `7d4f7995e` (prover: out-of-loop pass, round 177, filed `24GROUND-P27`) — immediately prior
commit `573b9210b` (`review: round 149 — accept 24GROUND-P25`). Per §2 of the reviewer prompt: `git log -8`,
`docs/README.md`, the newest `REPORT-*.md` (`REPORT-24GROUND-P25-builder.md`), `OPEN-FINDINGS.md`.

## Phase triage

No `REPORT-*.md` postdates `REPORT-24GROUND-P25-builder.md`, `git status --short` is clean, and HEAD is a
prover round, not a builder one — the builder is not mid-unit (not phase D). `gates/grounding-bare-value`
is green with a populated, already-swept `mutants/` (`REVIEW-r149`) — nothing there to re-accept (not phase
A/B). Per the standing rule, a `REVIEWER`-lane `OPEN` row is frontier work; I read `OPEN-FINDINGS.md` end to
end, not grepped piecemeal, to find the live ones.

`BUILD-QUEUE.md`'s active head, Q0 (`24GROUND-Q1` (b)-redirect), is confirmed NOT gateable this round:
`docs/design/meaning-aware-veto.md`'s own `BUILD STATUS` section states U1–U4 are built and certified
end-to-end (32/33, 0 Wall-A leaks, `G-ACT` attested activation certified) and U5 (retiring the lexical axis)
is explicitly "blocked until the meaning-aware veto is the live default" — a Phase-4 provisioning dependency,
not a loop gap. What remains is named as packaging/bundle-structure work waiting on decisions outside this
round. Nothing there is gateable today.

## `24GROUND-P27` (MED, prover pass 177) — triaged, NOT gated this pass

**The row itself**: `endsInLabelledValue` (the `24GROUND-P25` fix, `support.go:488-493`) tells "label: value"
apart from "value awaiting its unit" by a literal colon; drop the colon (`"Primary valve count 4"` instead of
`"Primary valve count: 4"`) and neither that fix nor `numericGuard`'s backstop engages — MEASURED 8/8 across
`G-BNV`'s own four families, the identical reach `P25` itself reports for the defect it closed.

**Why I did not author a gate against it this round:**

The row is explicit that `24GROUND-P25` and `24GROUND-P26` — its own two siblings, same surface
(`gates/grounding-bare-value`), filed and dispositioned the *same day* — were marked **SUPERSEDED** by
delegated adjudication with the instruction stated in imperative terms: *"Its fix is the redirect, NOT
further lexical-axis hardening; **do NOT route**."* `24GROUND-P27` is not a different defect class from `P25`
— it is the identical `endsInLabelledValue` colon-heuristic, on the identical unit, missing a delimiter
sub-shape the fix didn't cover. Gating it would be authoring a fifth round of hardening on an axis I have a
standing, same-day, explicit instruction not to extend.

The row also names the one fact that makes this not a rubber-stamp SUPERSEDED call either: `gates/grounding-
bare-value` was gated and **accepted** (`r149`, this session) *after* the `P25`/`P26` SUPERSEDED ruling, and
`defaultVeto` is `NewLexicalVeto()` **today** — U5 (lexical retirement) is Phase-4-gated per the design doc
confirmed above, so the code this finding is against is not legacy-and-ignorable, it is the running product
default until an operator-scheduled activation that has not happened. A false ADMIT of `docs/00:47`'s
IMMUTABLE invariant, in the shipping default, is squarely the kind of thing `docs/00`'s 2026-07-28 delegation
entry means by *"rows touching trust scope... should still be SURFACED to the operator before closure even
under this delegation"* — and closing it either way (gate-and-fix, extending the axis I'm told not to extend;
or SUPERSEDE-and-drop, discarding a measured live-default IMMUTABLE breach) is a scope call, not a mutant
call. The row's own text says as much: *"whether that makes it OPEN... or SUPERSEDED... is Dave's call, not
preempted here."* I am not preempting it either.

This is the same shape `REVIEW-r148` hit on `24WIRE-P2`: a HIGH/MED finding sitting on ground where the
loop's own prior ruling forecloses the obvious fix path, and where picking a path myself would be exactly
the unilateral-architecture move `docs/03`'s discipline exists to prevent, just expressed here as "do I
honour `do NOT route` or do I honour the IMMUTABLE-violation-in-the-running-default fact" rather than a
mechanism choice.

**Not a stall** — measured, understood, and left parked with the specific question named, per §2D's
instruction not to invent work when none is available.

**Recommend, for whoever next has Dave's ear:** rule once, for the family rather than the row — is
`gates/grounding-bare-value`'s "do NOT route" instruction meant to cover *only* the two findings it was
written against (`P25`/`P26`), or every future finding on the same lexical surface until Phase-4 activation
(which would then also predecide `P27`, and any `P28`+ the same axis produces, without a fresh escalation
each time)? The prover's own count — six passes now on axes "with no substitution point in any authoring
rule" (case, line-break, negation-count, bare-value colon-form, unit-wrap colon-headed, this delimiter) —
suggests the axis itself, not any one delimiter sub-shape, is what needs a standing ruling.

## The builder's `## HOLES` — none to resolve

No `REPORT-*.md` postdates `REPORT-24GROUND-P25-builder.md`; its holes were already resolved in `REVIEW-r149`
(verified by reading it this round).

## What prior rounds got right

`r148`'s park-and-name treatment (rather than either gating on unstable ground or silently dropping a live
finding) is the right template here too — a HIGH/MED row that forks on a standing ruling is not the same
thing as no work being available, and treating it as the latter would have been the actual stall.

## My own errors, named

None this round.

## Next

Nothing is gateable without Dave ruling on the `24GROUND-P27` fork above (or, separately, on the two
`24WIRE-P2`/`se-custody-default` questions `r148` already parked, still untouched — prover pass 176 added
measurement but no new row). Per `BUILD-QUEUE.md` the queue head remains Q0, confirmed not gateable this
round (Phase-4-blocked packaging, not loop work). Next reviewer round should re-check `OPEN-FINDINGS.md` for
fresh prover rows before assuming phase D, same as this one did.
