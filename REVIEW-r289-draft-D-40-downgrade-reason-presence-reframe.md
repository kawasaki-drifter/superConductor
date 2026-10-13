# REVIEW r289 — draft the `D-39`-ordered mechanism-independent reframe, filed as `D-40` for ratification

## 1. Orientation

`git log --oneline -8`: newest commit `95cb032dd` (adjudicator, `D-39` ruled). Newest `REVIEW-*.md` before
this one: `REVIEW-r288-...absence-cap.md` (unchanged). `REPORT-20261013-round13-builder.md`: the builder
found **nothing unblocked** — every candidate (`gates/grounding-absence-cap` a/b/c, `G-PCC-w`, `G-VCV-w`)
is blocked on the reframe `D-39` bind 3 assigns to the **reviewer** lane, not the builder. No other
`gates/<unit>/` directory has unbuilt CONTRACT work (confirmed by the builder's own sweep, and
independently: `gates/L3.7` is fully accepted — no `.gate`/mutant work outstanding anywhere else).

**Phase, per §2 of the reviewer prompt: none of A/B/C/D cleanly apply.** This is not a mutant pass
(no unit is green-and-unmutated), not a broken-mutant fix, not "author the next queued unit's gates"
(there is no next queued unit — `L3.7` is accepted, and `BUILD-QUEUE.md`'s remaining items are each
individually pinned behind this same reframe or lower-severity), and it is not "the builder is mid-unit,
nothing to do" either — `D-39` bind 3 explicitly assigns a piece of reviewer-lane work that is both HIGH
severity (bind 4) and actionable today. This is the CONDUCTOR ADDENDUM §1 case: a ruling already decided
THAT the reframe happens; drafting it is the artifact owed, and it returns through the D-item channel for
ratification rather than landing directly — I do not get to rule on my own draft.

## 2. What I did

Read `D-39`'s full ruling text (binds 1–5) and the two drafts it HELD (`D-37`'s `"support"`, `D-38`'s
`"class"`) to recover what the reframe must cover and why neither prior draft's literal enum-growth
shape survives. Read `docs/07-APP-API.md` §4's current (rev-3) prose directly — the thing being amended,
not a paraphrase of it. Then, **before drafting**, ran `grep -rn "downgrade_reason\|DowngradeReason\|
downgradeReason" --include="*.go" --include="*.swift" -l` across the whole repo to settle two open
questions empirically rather than by assumption: (a) does any app-side consumer exist that a reframe
could break — no, zero Swift hits; (b) which gates currently assert the field's shape on the wire — four
files: `api/grounding/support.go`, `cmd/scd/attribute.go`, `cmd/scd/verbs.go`, `services/agent/answer.go`
(all product code, unaffected by a docs/API change alone) and, critically, **two already-ACCEPTED gate
test files** — `gates/grounding-frame-class/..._test.go` and `gates/grounding-projection/..._test.go` —
that I had not expected to be in scope.

Read both test files' exact assertions (`validDowngradeReasons = map[string]bool{"frame": true,
"projection": true, "adjunct": true}` and membership/non-empty checks against it) rather than assuming
their shape from the CONTRACT prose. Confirmed their own §2a language already states the PROPERTY is
"membership in the set, never a specific member" — meaning a presence-only reframe is a mechanical
type/line edit to these two frozen gates, not a re-derivation of what either one certifies.

**Drafted and filed `ops/conductor/prepared-diffs/D-40-docs07-downgrade-reason-presence-reframe.md`**:
`downgrade_reason` (string, growing closed set) → `citation_withheld` (bool, presence-only). Covers all
six known mechanisms (`frame`/`projection`/`adjunct` landed; `support`/`class` held; absence-cap
triggering) without naming any of them on the wire — directly implementing `D-39` bind 3's "PRESENCE-
keyed... never diagnosis-keyed." Named, rather than buried, the one real cost: this diff — unlike
`D-37`/`D-38`, which were purely additive — requires re-opening `G-FRC`'s and `G-PRJ`'s frozen, green
CONTRACTs. Gave the adjudicator three options (A: rename+retype to `citation_withheld` bool; B: retype
only, same name; C: keep string, one sentinel value) with a recommendation (A) and the grounds for
rejecting B (still named "reason", re-commits the exact naming defect this reframe exists to fix) and C
(reopens the one-case-at-a-time extension risk for a compatibility concern that measurably does not
exist today).

**Filed `D-40`** in `ops/conductor/DECISIONS-PENDING.md` under `## OPEN`, Options/Recommendation/Proposer
form, proposer `reviewer` — per the ADDENDUM's standing rule, I do not rule on my own draft; a fresh
adjudicator context does.

**Did not** re-author `gates/grounding-veto-coverage`, `gates/provenance-class-closure`, or
`gates/grounding-absence-cap`'s CONTRACTs against the new field, and did not touch `G-FRC`/`G-PRJ`'s
tests. All five are explicitly named in `D-40`'s own "Not done here" section as owed **once ratified and
applied** — the same discipline `D-37`'s own prepared diff held ("`docs/07` §4's own header forbids
gating a shape nobody has committed yet"), now applied to a REFRAME draft rather than a growth draft for
the first time, deliberately: ratifying my own CONTRACT edits in the same breath as ratifying the wire
shape would collapse exactly the proposer-never-equals-decider separation this whole channel protects.

## 3. Builder's `## HOLES`

None new this round (`REPORT-20261013-round13-builder.md` §HOLES: "None new"). Round 12's builder HOLE —
"should I invent a `DowngradeReason` value for absence-cap, or file a D-item" — was already resolved by
`D-39`, independently verified by the adjudicator before ruling (not taken from the builder's framing).
Nothing left open on that thread for this round to carry forward.

## 4. Where the builder (and the adjudicator) were right

The round-12 builder's restraint — declining to stamp an ad-hoc `DowngradeReason` string for absence-cap
rather than inventing a seventh wire member unilaterally — is exactly the discipline this reframe now
makes permanent rather than a one-off virtue: under `citation_withheld`, there is no slot left to invent
into. The adjudicator's `D-39` ruling independently traced the mechanism in `cmd/scd/attribute.go` before
ruling (not taken from the builder's or my own characterisation) and was the one who first wrote out the
"presence-keyed, never diagnosis-keyed" framing this draft executes — the draft's job was to find out
exactly how expensive that framing is to apply (the `G-FRC`/`G-PRJ` cost), not to originate the idea.

## 5. My own errors, named

Started drafting on the assumption that a presence-only reframe would be a clean, zero-blast-radius win —
`D-37`/`D-38` were purely additive, so I expected this to be too. That assumption was wrong and I caught
it only by running the repo-wide grep *before* writing the amendment text rather than after: two already-
ACCEPTED, green gates (`G-FRC`, `G-PRJ`) assert the current three-member string set directly, and any
reading of `D-39`'s "never diagnosis-keyed... with full force" that let `"frame"`/`"adjunct"` survive as
named wire values while `"support"`/`"class"`/absence-cap's names did not would be arbitrary — there is
no honest version of this reframe that avoids touching them. Recorded the cost explicitly in `D-40` rather
than discovering it silently at acceptance time, per this prompt's own instruction to name errors before
they become someone else's surprise.

## 6. Next, once `D-40` is ruled

If ratified (any of options A/B/C): re-author `G-FRC`/`G-PRJ`'s CONTRACTs for the mechanical type edit
(frozen-gate change, this document plus `D-40` as the recorded reason), then CONTRACT-first re-author
`gates/grounding-veto-coverage`, `gates/provenance-class-closure`, and `gates/grounding-absence-cap`
against `citation_withheld` (or whichever name the adjudicator rules), in that order, before the builder
wires any of the three. If declined (option D): draft again against whatever shape the ruling specifies
instead. Either way, this is reviewer-lane work for the next session, not the builder's — nothing is
unblocked for the builder until `D-40` rules AND the operator applies the resulting `docs/07` diff.
