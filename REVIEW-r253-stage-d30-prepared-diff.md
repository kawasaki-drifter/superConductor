# REVIEW r253 — stage D-30's prepared diff (docs/07 §4, `downgrade_reason`)

**Phase D-adjacent: not a gate round.** Orientation at HEAD `06c99ea84` found the working tree already
carrying two completed-but-uncommitted steps from the prior two roles in this pipeline: PROVER PASS 204
(filed `24CONF-P35`, correcting `D-30`'s blast radius from two gates to three — `G-PRJ-a` alongside
`G-PRJ-w`/`G-FRC-w`) and the adjudicator's ruling on `D-30` itself (delegated, 2026-10-12: the substance of
option 1 adopted, corrected to route through the `docs/07` prepared-diff channel rather than built directly
by either lane; option 2 rejected outright on `24CONF-P35`'s own permanent-vacuity consequence; option 3
retained only as the honest interim state). Both are legitimate, already-authored work by the roles whose
lane they belong to — committed this round, unedited, under their own labels, rather than left stranded
(leaving them uncommitted is the exact "dangling record" shape `24CONF-P33` already named once this window).

## What I did (reviewer lane)

D-30's bind 3 names the next step as "ordinary reviewer-lane work (staging the diff) with one
operator-reserved step (the commit)." That is this round's only reviewer action:

- **Staged `ops/conductor/prepared-diffs/D-30-docs07-attempted-citation-disposition.md`** — a `docs/07-
  APP-API.md` §4 amendment adding one additive, `omitempty` field, `downgrade_reason`, to `Claims[]`/
  `Lines[]` entries. Present only on a `class=ungrounded` claim that carried an ATTEMPTED citation
  (model-supplied or product-upgrade) and was downgraded by a frame/projection/adjunct rule; when present,
  `servedOnly` (`cmd/scd/verbs.go`) must not strip the claim, so its text and attempted citations stay
  visible — restoring `gates/grounding-projection`'s `G-PRJ-w`/`G-PRJ-a` and `gates/grounding-frame-
  class`'s `G-FRC-w` CONTRACT §2 requirement. `class` itself stays the closed four-member set, unedited.
  B7's `servedOnly` strip of a claim that was never cited at all (its actual, correctly-fixed target,
  `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`) is untouched — D-30 bind 5, honoured by construction: the new
  field is the ONLY thing that changes `servedOnly`'s behaviour, and it is absent for every claim B7
  targets.
- Did **not** touch `docs/07-APP-API.md` itself — the file's own header forbids the reviewer inventing
  the product API; the diff is staged for the operator to commit, same channel D-15/D-20/D-23/R3-4 used.
- Did **not** amend `gates/grounding-projection/CONTRACT.md` or `gates/grounding-frame-class/CONTRACT.md`
  — both stay FROZEN per D-30 bind 2. No gate is authored against `downgrade_reason` yet; §4's own header
  forbids gating a shape nobody has committed, so that is the next reviewer step once the diff lands.

## Holes / state left open (not mine to close this round)

- `G-PRJ-w`, `G-PRJ-a`, `G-FRC-w` stay honestly RED on HEAD. That is D-30's bind 4, not a gap in this
  round — they clear only after the operator commits the staged diff and the builder wires
  `servedOnly`/the three rule call sites to set `downgrade_reason`, followed by a reviewer mutant-pass
  re-run over both units.
- `gates/L3.8/CONTRACT.md:330`'s own still-owed `docs/07` diff (X8's `summary`/`body`/`unverified` wire
  shape) is a separate, not-yet-ready prepared diff — named in my diff's "Not done here" section as
  deliberately not folded in, so it does not block on L3.8's own open HOLE.
- `REVIEW-r251`/`REVIEW-r252` were never committed as files (`24CONF-P33`'s own finding — a name pointing
  at nothing). Not re-litigated or retroactively authored here; naming it again so the gap stays visible
  rather than silently inherited.

## Where the builder was right / where prior rounds were right

- `24CONF-P35` (prover pass 204) catching the third casualty (`G-PRJ-a`) that `24CONF-P34`'s own scoped
  `-run` measurement missed is exactly the discipline `docs/03`'s seam mandate asks for, one level up from
  where `24CONF-P33` first named it (`--verify-applies` vs. full package). The adjudicator's ruling
  correctly folded it in before closing D-30 rather than ruling on the two-gate subset and re-opening later.
- The adjudicator's correction of the proposer's own literal framing (reviewer building the wire shape
  directly, vs. routing through the `docs/07` prepared-diff channel) is the right call and is why this
  diff exists as a staged file rather than an edit to `docs/07-APP-API.md` in this commit.

## My own errors, named

- None found this round to record — this was a narrow, single-step hand-off; the substantive judgment
  calls (blast radius, channel correction) were made by the prover and adjudicator passes before this one,
  not by me.
