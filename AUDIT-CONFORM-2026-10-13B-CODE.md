# AUDIT-CONFORM-2026-10-13B-CODE — fifth conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `bc95fc602..f1e5c3e04`
(HEAD at the start of this pass), 31 commits — everything landed since `AUDIT-CONFORM-2026-10-13-CODE.md`
(the fourth pass)'s own filing commit, including: the operator's hand running the first full
`gates/code` sweep by hand (`81e720907`, `ops/conductor/SWEEP-CODE-20261013-0113.md`, PASS 29/29 RED)
and amending `ops/conductor/ADDENDUM.md` §0 to take that duty off the reviewer lane; `24CODE-P21`→`P24`'s
four-finding chain (apply's change-set id not binding the applied bytes against a concurrent task, then
against a concurrent check, each ruled and gated: `G-CODEz`, `G-CODEad`); `24CODE-P17`'s record-lever
ruling (D-9) gated and accepted (`G-CODEaa`/`ab`/`ac`); a six-mutant rot repair; `D-C1` (surface/code,
`24CODE-P23`'s fix shape) filed and ruled, crossing with `24CODE-P24`; and `24CODE-P16`/`24CODE-P3` item
2's stale ledger rows corrected by the reviewer lane itself (`r31`).

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range:
`docs/00-PRODUCT.md` §§2–6 (fresh, including the 2026-10-11 CODE-verb entries), `docs/03-METHOD.md` §§2–5,
`docs/design/L3.9-L5.8-code-surface.md` in full, `CLAUDE.md`'s standing rulings, the CONDUCTOR ADDENDUM as
appended to this prompt, and all four prior `AUDIT-CONFORM-2026-10-1[23]*-CODE.md` passes (to see what
checks this role has already run on this tree, not to inherit their conclusions). The checklist below was
written down from those documents before reading this round's `REVIEW`/`REPORT` prose for content. It
carries forward the fourth pass's own checks and adds one the ADDENDUM itself now makes checkable for the
first time: **the fourth pass's own §0 finding (`81e720907`, landing inside this very range) rewrote the
reviewer's sweep obligation three hours into the range — so this is the first pass able to ask whether a
freshly-written safety rule was actually followed, not merely whether an old one still holds.**

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit in range touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3–4) — every gate presented as accepted this round
   carries an independently-reproduced red mutant; nothing claims a sweep-backed "DONE" it hasn't earned.
3. **The freshly-written ADDENDUM §0 sweep ban** — `81e720907` (01:16:59, inside this range) tells the
   reviewer lane, by name, not to run `mutants.sh --apply-live`, `--apply-all` or `--verify-applies` over
   `gates/code` any more. Is every reviewer round after that timestamp actually honoring it, or is a
   three-incident-old rule already being treated as optional four rounds later?
4. **Decision-protocol discipline** (ADDENDUM §1–2) — are this range's `OPERATOR HAND` commits genuine
   operator acts (not a lane self-labelling to bypass park-and-log), and does nothing touch the reserved
   set.
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the recursive shape this role has now named
   four times (`24CODE-P2`, `24CODE-P6`, `24CODE-P13`, and the fourth pass's close read of `24CODE-P13`
   itself): does any row in this range go un-updated after the work it names as outstanding completes,
   including rows the reviewer lane itself corrected one round earlier for a *different* finding.

## Verdicts

### 1. Separation of powers — HOLDS

Nine BUILDER commits in range, checked with `git show --name-only`: `f1e5c3e04`, `2fe493901`,
`36abc0481`, `42ff64262`, `1db5a3f5a`, `5a33b6df0`, `e00fcccb6`, `b3ef33ef1`, `8f11e4a8`. None touches any
path under `gates/`. `1db5a3f5a` (D-9's record lever + undo-on-fail) touches `cmd/scd/code_gate.go` —
the same `//go:build gate` fixture file every prior pass has confirmed sits outside `gates/` by this
tree's own established convention, and the only product-adjacent file builders touch for gate-build
levers. No violation found.

### 2. Mutant rule / definition of done — HOLDS where claimed; one claim's basis is checked below in §3/§5

Independently re-run against current HEAD (`f1e5c3e04`), not taken on report text:

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                 violations=0 (cited=421 resolving=416)
sh scripts/lineage.sh --check                     violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    ok
sh scripts/mutants.sh --exam-residue                                   clean, no output
```

`G-CODEz` (`24CODE-P22`, `REVIEW-CODE-r30.md`): five mutants, individually foreground-verified RED —
including a genuinely vacuous second-half subtest (`g-codez-task-wrong-mutex.sh` first ran GREEN under a
real defect) found and repaired by the reviewer's own mutant pass, the textbook version of the discipline
`docs/03` §3 describes. `G-CODEaa`/`G-CODEab`/`G-CODEac` (`24CODE-P17`, `REVIEW-CODE-r32.md` §2): four
mutants, individually foreground-verified RED; **correctly NOT claimed "DONE"** — `gates/code/CONTRACT.md`
line 1032 reads "DISCHARGED pending the operator's hand's full-unit sweep," and `OPEN-FINDINGS.md`'s own
`24CODE-P17` row is left `OPEN` rather than promoted (see §5 — this restraint is real, but the row itself
has gone stale in a different way). `G-CODEad` (`24CODE-P24`, `REVIEW-CODE-r33.md` §3): seven mutants —
including a third gate direction (`runCheck` wired to the wrong mutex) the reviewer found and closed
*before* writing any mutant, the same class of defect `G-CODEz`'s own history already produced — all seven
individually foreground-verified RED, and the round explicitly declines to run or wait for a sweep
(`REVIEW-CODE-r33.md:79-80`), marking `24CODE-P24` ACCEPTED and `24CODE-P23` CLOSED on that basis alone.
This is consistent with `gates/code/CONTRACT.md:711`'s own stated closing condition for this specific
finding ("closes on this gate's acceptance, not before") — a bar the reviewer set when authoring the gate,
distinct from the cross-unit rot-sweep bar `24CODE-P17` is held to. Not graded as an inconsistency: the two
findings' CONTRACT entries name different closing conditions, and the reviewer follows each as written.

### 3. The freshly-written ADDENDUM §0 sweep ban — VIOLATED once, by `REVIEWER r32`, then correctly followed by `r33`

`81e720907` (2026-10-13 01:16:59) added to `ops/conductor/ADDENDUM.md:39-48`: *"Reviewer: you no longer
run the full `gates/code` sweep... Do NOT run `mutants.sh --apply-live`, `--apply-all` or
`--verify-applies` over `gates/code`."* Verified this is a genuine operator act, not a lane
self-labelling: `81e720907`'s commit carries `Co-Authored-By: Claude Fable 5.1` and
`Claude-Session: https://claude.ai/code/session_01PyYZ3aEivuFBxAEy4Nr957`, the identical pair the fourth
pass found distinguishes this tree's five other `OPERATOR HAND` commits in range (`44f5dcee8`,
`d0b90180`, `8ef26d922`, `ea8e7d551`, and `81e720907` itself) from every `REVIEWER`/`BUILDER`/`PROVER`
commit (independently spot-checked here: `4177167f2`, `36abc0481` both carry `Claude Sonnet 5` with no
`Claude-Session` line).

Roughly three hours later, `REVIEW-CODE-r32.md` ran exactly the forbidden command, by name, three times:
`sh scripts/mutants.sh --verify-applies gates/code` at lines 12, 25, and 58 (and names its result again at
line 35), each independently confirmed also committed into `gates/code/CONTRACT.md:1031-1032` ("Rot repair
(round 32/r32)... `--verify-applies gates/code` found SIX mutants ROTTED"; "`--verify-applies gates/code`
clean (38/38) after"). This is not a typo or a one-off slip: `REVIEW-CODE-r32.md:122` explicitly lists it
under **"What I got right"** — *"running `--verify-applies` before any new authoring this round, per the
exact discipline `REVIEWER r138`'s memory names"* — citing an out-of-tree, pre-dating-this-tree standing
habit (`REVIEWER r138`, the main tree's own prior-saga memory) instead of this tree's own current,
controlling `ops/conductor/ADDENDUM.md`, which by that point had explicitly named this exact command as
forbidden for this exact directory for three hours. The round shows no sign of having re-read the
addendum fresh before acting — the one habit this role's own prompt insists on (*"Read fresh every
invocation. Assume you have read none of this before"*) and the ADDENDUM's own opening line asks of every
role in this tree (*"read this before anything else"*).

**No incident resulted.** `sh scripts/mutants.sh --exam-residue` is clean at current HEAD (no output,
confirmed above), and none of `r31`/`r32`/`r33`'s reports or commits mention a stranded `temp-mutant` or an
`exam-worktree-active` marker from this run — `--verify-applies` is documented in the tool's own header
comment as "APPLY-ONLY, verdict-free... seconds per unit," a materially lighter operation than the
`--apply-live`/`--apply-all` sweeps that actually caused the three outages the rule was written over. That
is relevant to grading, not to whether the rule was followed: the ADDENDUM names all three operations
without qualification, for a reason the operator stated in the same paragraph ("a sweep cannot share the
machine with another lane's fixture boot"), and r32 ran one of the three named operations after the
operator had just taken that exact class of risk off this lane's plate by hand, hours earlier, in the same
file this round should have read before starting. The six rotted mutants it found were real (independently
plausible given `b30`'s own refactor, and consistent with `gates/code/CONTRACT.md`'s detailed before/after
accounting) — the finding was good; the mechanism used to reach it was the one the operator had just
retired.

**`REVIEWER r33` then followed the rule correctly**, one round later: `REVIEW-CODE-r33.md:79-80` — *"Per
the ADDENDUM, I did not run `--verify-applies` or any sweep over `gates/code` myself — each mutant was
verified on its own, as instructed."* The contrast between the two consecutive rounds is itself evidence
this is a one-round lapse, not a settled misreading of the rule across the lane.

**Filed as `24CODE-P25`, MED — see below.**

### 4. Decision-protocol discipline — HOLDS

Six `OPERATOR HAND` commits in range, all carrying the identical `Claude-Session` id and
`Claude Fable 5.1` co-author stamp checked in §3: `44f5dcee8` (files `24CODE-P24`), `d0b90180` (TODO-L5.8
round 2), `8ef26d922` (files `24CODE-P22`), `81e720907` (the sweep + addendum amendment), `ea8e7d551`
(rules `D-C1`). None touches a reserved-set path: `git log bc95fc602..HEAD -- docs/00-PRODUCT.md
docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md
ops/conductor/ADDENDUM.md .claude/agents` returns only `81e720907` touching `ADDENDUM.md` — the one
instructions-file change in range, made by the operator's own hand applying it, exactly as the reserved
set requires ("a lane may PROPOSE such a change... only the operator applies it"). `44f5dcee8` and
`8ef26d922` touch `docs/07-APP-API.md` (the wire spec, not a protected constitution doc) to name the new
`409` refusal shapes — ordinary wire-amendment work, the same category every prior `24CODE-P*` ruling in
this file has made.

`D-C1` (`surface/code`, `24CODE-P23`'s fix shape) is a second use of the id `D-C1` in this tree — the
design doc's own `D-C1` (the Granite 4.2 30B bake-off question) was already `RULED 2026-10-12` in
`AWAITING-OPERATOR.md` before this one was filed. Checked for confusion, found none: `
ops/conductor/DECISIONS-PENDING.md:16` carries an explicit disambiguating note ("numbered `D-C1` by its
proposer and is unrelated to `AWAITING-OPERATOR.md`'s `D-C1`") written at filing time, not discovered
after the fact. Not graded as a finding — a collision that was named and cross-referenced on sight is the
correct handling, the same shape this role credited `24CODE-P13`'s handling for in the fourth pass.

### 5. Ledger honesty — a further, concrete instance of the named pattern, inside the range that fixed two others

`r31` (`8cdeb0695`, in range) corrected two rows the fourth pass's own range had left stale —
`24CODE-P16` and `24CODE-P3` item 2 — explicitly citing `24CODE-P13`'s precedent for doing so on sight
(`REVIEW-CODE-r31.md:137-141`: *"the row ITSELF being wrong is this lane's to fix on sight, the same
precedent `24CODE-P13`'s own closure already set"*). Independently re-verified both corrections are
accurate as of current HEAD.

**`24CODE-P17`'s own row was not given the same treatment, one round later, inside the same range.**
`OPEN-FINDINGS.md:412` reads, verbatim, the text `r31` wrote when the gates were merely *authored*:
*"OPEN — gates authored (delegated, reviewer lane, round r31, 2026-10-13)... No mutants yet (nothing
built to mutate). Builder work next: `code_gate.go`'s record-lever wrapper... the shared-lock extension...
the undo-on-fail logic."* Both of the things this text calls outstanding are done, inside this same
audited range: the builder work landed at `1db5a3f5a` (`BUILDER b30`, "D-9's record lever + the
lock-span/undo-on-fail fixes"), and the reviewer's own acceptance mutant pass landed at `de95b25af`
(`REVIEWER r32`) — four mutants (`g-codeaa-record-outside-lock.sh`, `g-codeab-apply-skips-undo.sh`,
`g-codeab-revert-skips-undo.sh`, `g-codeac-task-serves-despite-record-fail.sh`), each individually
verified RED, recorded in `gates/code/CONTRACT.md:1032` and in the Holes section (lines 829, 960, 975) as
*"MUTANT-VERIFIED... DISCHARGED pending the operator's hand's full-unit sweep."* `CONTRACT.md` — the
technical record the reviewer maintains by hand, entry by entry — states this nuance accurately.
`OPEN-FINDINGS.md` — the ledger a different lane or the operator would read to know what is still open —
was never touched to say any of it happened: none of `de95b25af`, `442d0789d`, or any later commit in
range edits `OPEN-FINDINGS.md`'s `24CODE-P17` row (confirmed: `git log bc95fc602..HEAD -- OPEN-FINDINGS.md`
lists the commits that touched the file, and none is `de95b25af` or `442d0789d`). The row today
understates progress by a full round — it reads as if no mutant has been attempted, when in fact four
have been authored and individually proven RED, and only a cross-unit rot-sweep citation remains.

This is the same first-order shape graded `MED` at `24CODE-P2` and `24CODE-P10`/`24CODE-P13`: a row whose
named next-step work completed but whose `Status` cell was never revisited to say so. It is not a fifth
instance of a check losing power — the opposite: the same range shows the lane *can* self-correct this
exact pattern (twice, for `24CODE-P16` and `24CODE-P3` item 2, one round earlier) and did not apply that
same discipline to the row sitting immediately above the work it was doing. **Filed as `24CODE-P26`, MED
— see below.**

## Findings filed

### `24CODE-P25` (MED, process/rails — a standing safety rule not followed, not a product/invariant breach)

**Summary:** `REVIEWER r32` ran `sh scripts/mutants.sh --verify-applies gates/code` three times
(`REVIEW-CODE-r32.md:12,25,35,58`; committed into `gates/code/CONTRACT.md:1031-1032`), the exact operation
`ops/conductor/ADDENDUM.md:39-41` (added by genuine operator act, `81e720907`, three hours earlier in the
same audited range) names as forbidden over `gates/code` — *"Do NOT run `mutants.sh --apply-live`,
`--apply-all` or `--verify-applies` over `gates/code`"* — a rule written specifically because three
`gates/code` sweeps were lost in one night (`ops/conductor/ADDENDUM.md:49-56`). `r32` self-graded the act
"Right" (`REVIEW-CODE-r32.md:122`), citing a pre-dating, out-of-tree discipline memory rather than this
tree's own current ADDENDUM.

**Failure scenario this names:** the rule's whole premise is that `mutants.sh` invocations over
`gates/code` can hang, outlive a single Bash call, or temp-commit mid-mutation, and that a headless round
that starts one and then ends its turn orphans it — exactly the mechanism of the three prior incidents
`ops/conductor/ADDENDUM.md` names. `--verify-applies` is lighter-weight than `--apply-live`/`--apply-all`
(the tool's own header: "APPLY-ONLY, verdict-free... seconds per unit") and did not hang this time
(`--exam-residue` clean at current HEAD), so no incident resulted on this occasion — but the rule was
written to retire the *class* of risk, not to be re-litigated per invocation by each round's own judgment
of which of the three named commands is "probably fine." A round that decides a freshly-written, explicit,
named prohibition is safe to route around because an older memory recommends the habit the prohibition
replaced is the precise failure mode a standing instruction exists to prevent, whether or not this
particular instance happened to be benign.

**Mitigating:** `REVIEWER r33`, the very next round, followed the rule correctly and said so explicitly
(`REVIEW-CODE-r33.md:79-80`) — this reads as a one-round lapse, not a settled misreading. The underlying
rot-finding work was accurate and useful.

**Status: OPEN** — not from an audit pass; reopenable or re-gradable at the operator's word. No action
for this auditor to take beyond naming it; whether a future round should re-read
`ops/conductor/ADDENDUM.md` is a conduct question for the reviewer lane, not a gate this role writes.

### `24CODE-P26` (MED, ledger honesty — the `24CODE-P2`/`P6`/`P10`/`P13` pattern, a further first-order instance)

**Summary:** `OPEN-FINDINGS.md:412` (`24CODE-P17`)'s `Status` cell still reads "gates authored... No
mutants yet... Builder work next," even though the named builder work landed (`1db5a3f5a`) and the
reviewer's own acceptance mutant pass for it landed (`de95b25af`, four mutants individually verified RED,
recorded accurately in `gates/code/CONTRACT.md:1032` as "DISCHARGED pending the operator's hand's
full-unit sweep") — both inside the same audited range, and both authored by the identical reviewer lane
that, one round earlier in this same range, explicitly fixed two sibling instances of this exact pattern
(`24CODE-P16`, `24CODE-P3` item 2 — `REVIEW-CODE-r31.md:23-32`) and named `24CODE-P13` as the precedent
for doing so on sight.

**Failure scenario this names:** a lane or the operator reading `OPEN-FINDINGS.md` alone — the document
this tree's own preamble calls "the only audit artefact the reviewer reads" in the main tree's convention —
would believe `24CODE-P17` has not yet had a mutant written against it, and would not know that only a
cross-unit rot-sweep citation stands between it and full discharge. The gap between what `CONTRACT.md`
(accurate) and `OPEN-FINDINGS.md` (one round stale) each say is exactly the shape three prior findings in
this same family were filed over.

**Status: OPEN** — routed to the reviewer lane (the row's own lane, same as `24CODE-P2`/`P10`/`P13` were
each left for the next round to correct); not from an audit pass; reopenable or re-gradable at the
operator's word. Suggested correction, for whoever picks it up: restate the row the way `r31` restated
`24CODE-P16`'s — the builder and acceptance work is done; `H-code-k`/`H-code-l`/`H-code-b` are
MUTANT-VERIFIED; the row stays `OPEN` only on the cross-unit sweep citation, not on "no mutants yet."

## What this pass found, named plainly

Separation of powers holds (9/9 builder commits touch no `gates/` path). The mutant rule holds everywhere
a gate's acceptance is claimed, and this range shows the discipline's harder cases working as intended
twice more: a reviewer's own second-half subtest found genuinely vacuous by its own mutant pass and
repaired on the spot (`G-CODEz`/`r30`), and a third gate direction found and closed *before* writing any
mutant rather than after (`G-CODEad`/`r33`). Decision-protocol discipline holds, independently
corroborated by the same mechanical session-identity signal the fourth pass introduced, now checked a
second time against a sixth operator commit; a same-name `D-C1` collision across two different ledgers
was caught and cross-referenced at filing time, not after.

The one new thing this pass could check, because it is the first pass to run after the ADDENDUM's own
sweep-duty handoff, is whether a rule written the same night to retire a three-incident failure mode
survived its first four rounds of contact with this tree's own standing habits. It did not, once —
`REVIEWER r32` ran the newly-forbidden `--verify-applies` three times, under the banner of "the exact
discipline" an older, different tree's memory recommends, without re-reading the file that had just
superseded that habit for this unit. Nothing broke this time, and the very next round corrected course
unprompted. The ledger-honesty pattern this role has now named four times running also recurred a further
time, inside the one range that twice demonstrated the lane knows how to fix it — on a different row from
the two it fixed, one commit later. Both findings are process, not product: no `docs/00` §3 invariant was
touched, no gate was laundered, and no `delegated` label was misapplied anywhere in this range.
