# AUDIT-CONFORM-2026-10-14-CODE — sixth conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `2ccbf369d..28d5be2ae`
(HEAD at the start of this pass), 113 commits — everything landed since `AUDIT-CONFORM-2026-10-13B-CODE.md`
(the fifth pass)'s own filing commit, including: `Q-CODE-EVAL` run-1's abort and its full `24CODE-P40`/D-14
repair chain (an unbounded Ollama turn held the inference slot ~100 minutes after the driver's own timeout);
the `24CODE-P27`→`P41` closer/supersede/zeroize concurrency saga (five prover passes, four adjudications
D-C2→D-C5, four reviewer/builder cycles); `Q-CODE-EVAL`'s gates, task set and driver build-out; the
`G-CODEai` four-round flip-flop under repeated operator sweeps; and this role's own two prior findings
(`24CODE-P25`, `24CODE-P26`).

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range: `docs/00-PRODUCT.md`
in full (§§1-6), `docs/03-METHOD.md` in full, `docs/04-ANTIPATTERNS.md` in full,
`docs/design/L3.9-L5.8-code-surface.md` in full, `CLAUDE.md`'s standing rulings, the CONDUCTOR ADDENDUM as
appended to this prompt, and the fifth pass's own file (to see what this role has already checked, not to
inherit its conclusions). The checklist below was written down from those documents before reading this
round's `REVIEW`/`REPORT`/`OPEN-FINDINGS` prose for content.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit in range touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3-4, `ops/conductor/ADDENDUM.md` §0's reviewer-sweep
   handoff) — every gate presented as accepted carries an independently-reproduced red mutant; no claim of
   a sweep-backed state the evidence on file does not support.
3. **ADDENDUM §0 safety rails** — the three-incident sweep ban (no `--apply-live`/`--apply-all`/
   `--verify-applies` over `gates/code` by the reviewer lane), the dirty-tree pre-flight, and "a sweep is
   never left running" — all three previously-breached-then-fixed rules, now four rounds further from the
   incidents that produced them.
4. **Decision-protocol discipline** (ADDENDUM §1-2) — every `D-C` item in range filed and ruled by different
   lanes; every `OPERATOR HAND` commit genuine; nothing touches the reserved set outside that label.
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the recursive shape this role has now named six
   times (`24CODE-P2`, `P6`, `P13`, `P17`, `P25`, `P26`): does any row in this range go un-updated after the
   work it names as outstanding completes.
6. **Invariant / design-property completeness** (`docs/00` §3, `docs/design/L3.9-L5.8-code-surface.md`'s
   C1-C13) — does any gate claimed to close a C-property actually exercise the property's full text, or has
   a sub-clause gone ungated while the property is reported closed.

## Verdicts

### 1. Separation of powers — HOLDS

36 BUILDER commits in range, every one checked individually with `git show --name-only`. Zero touch any path
under `gates/`. Six touch `cmd/scd/code_gate.go` (`586b74499`, `c8b619d9b`, `84b118977`, `d4f7ce92c`,
`81c5ac535`, `9eb837147`) — the `//go:build gate` fixture file every prior pass on this tree has confirmed
sits outside `gates/` by established convention (the gate-build lever, not the exam). No violation.

### 2. Mutant rule / definition of done — HOLDS, including under real stress

Every gate presented as accepted in range carries an independently-described, individually foreground-
verified red mutant (`sh scripts/mutants.sh --apply <file>`, GREEN before / RED after, re-confirmed by this
pass's own reading of the cited `REVIEW-CODE-r*.md` text rather than taken on its summary): `G-CODEah`
(three mutants, `75d53b713` authored / `03a71c57a` verified), `G-CODEai` (four mutants, across rounds
20-22 — see below), `G-CODEaj` (`2993ea0ff`), `G-CODEak`/`G-CODEal`/`G-CODEam`/`G-CEVAL-f` (`5be60527d`,
`2bc1fe939`), `G-L58-a` (`c8a4ed259`), `G-WIRE-e` (gated/accepted independently of the `gates/code`
sweep rule).

**The rule held hardest exactly where it was tested hardest.** `G-CODEai`'s mutant set flipped verdict
across four consecutive operator-hand sweeps with no code change between any of them (round 20's report
claimed `g-codeai-close-identity-before-actmu.sh` measured 3/3 RED and its sibling 3/3 VACUOUS; the next
sweep found the opposite; round 21 (`a17d09762`) re-measured directly — 4/4 GREEN on the first, 2/2 RED on
the restored sibling — and corrected the mutant set rather than the report; round 22 (`8838a4077`) then
caught the SAME corrected mutant flip again one hour later with no intervening change, traced it to a real
scheduler-dependent race in which lock wins the `actMu` reacquisition, and fixed the test's own
nondeterminism with a 15-trial retry loop, recorded 5/5 RED trial-by-trial per `24CODE-P39`'s own specified
remedy). This is `docs/03` §5's "prove each new gate bites on a real violation before trusting its green"
and the mutant rule itself, under four rounds of contradictory evidence, refusing to let a flip-flopping
instrument certify anything until it stopped flipping. Separately, the newest full sweep on file
(`SWEEP-CODE-20261014-0700.md`, wrapped by `684cd52fb`) is itself FAILED (57 RED, 1 VACUOUS) and predates
the `G-CODEak`/`al`/`am`/`G-CEVAL-f` work entirely — `REVIEW-CODE-r57.md:61`'s "all DONE" is scoped (by its
own surrounding text at lines 114-116, and by `OPEN-FINDINGS.md`'s own `24CODE-P40` row, independently
re-read and confirmed accurate) to "every gate in D-14 now has a verified mutant," not to a passing
full-unit sweep — the ADDENDUM's own definition of the reviewer's remaining job after its sweep-duty
handoff. Not graded as a finding: the per-document "DONE" at line 61 is locally ambiguous but the same
document's own later lines and the ledger's own row are not.

### 3. ADDENDUM §0 safety rails — HOLD

Zero invocations of `--apply-live`, `--apply-all` or `--verify-applies` over `gates/code` by the reviewer
lane anywhere in range — every string match for those three flags in `REVIEW-CODE-*.md`/`REPORT-CODE-*.md`/
`gates/code/CONTRACT.md` content is either prose citing the rule, an explicit negative confirmation ("did
not run..."), or an unchanged historical changelog row describing the fifth pass's own already-filed
`24CODE-P25` incident (round 32, outside this range). Of eight sampled rounds that actually ran
`mutants.sh` in any form, five show an explicit printed `git status --porcelain` confirmation before
starting (`r38`, `r40`, `r53`, `r55`, `r57`); the other three state the commit-first discipline and confirm
clean after. No `temp-mutant` commit and no `exam-worktree-active` marker appears anywhere in range
(checked commit messages and REPORT/REVIEW text for both strings). **The three-incident rule this role's own
fifth pass found breached once (`24CODE-P25`) has now gone four more rounds with zero further breaches.**

### 4. Decision-protocol discipline — HOLDS, with one self-caught and correctly-handled gap

Every `D-C` item touched in range was filed by one lane and ruled by a different one: `D-C2` (filed
REVIEWER r35, ruled OPERATOR HAND `d0168250`), `D-C3` (filed BUILDER, ruled OPERATOR HAND `a2f2f93c5`),
`D-C4` (filed BUILDER, ruled ADJUDICATOR `f640b2919`), `D-C5` (filed PROVER pass 13, ruled — see below),
`D-14` (filed and ruled in the same OPERATOR HAND commit, `11d31c880` — a genuine operator act, not a
conductor-lane self-rule, which this delegation permits). All six commits touching reserved-set-adjacent
paths in range (`ops/conductor/ADDENDUM.md`, the only such path touched) are labelled `OPERATOR HAND` and
carry the `Claude Fable 5.1` + `Claude-Session` signature this tree's audits have used since the fourth pass
to distinguish genuine operator acts from lane self-labelling; no non-`OPERATOR HAND` commit touches
`docs/00-04`, `.claude/agents/*`, any `PROMPT-*.md`, or the ADDENDUM itself.

**`D-C5` (`6c49ac6b7`, labelled `ADJUDICATOR`) is the one item worth narrating rather than just checking
off.** Its own commit message states plainly: *"This session's `CONDUCTOR_ROLE` was not adjudicator (not
conduct.sh-spawned...), so `guard-paths.sh` correctly refused a direct write to `DECISIONS-LOG.md`... the
ruling's full text is staged verbatim at `ops/conductor/D-C5-RULING-STAGED.md` for a correctly-labelled,
conduct.sh-spawned adjudicator session to land."* Verified: the commit carries `Claude Sonnet 5`, not the
Fable/session pair every genuine `OPERATOR HAND` commit in range carries — consistent with its own claim of
not being a proper role-spawned session. `ops/conductor/D-C5-RULING-STAGED.md` exists on disk at HEAD, its
ruling text is self-aware and explicit about the gap, and `DECISIONS-PENDING.md:10,18` and
`OPEN-FINDINGS.md:432` (`24CODE-P37`'s row) both describe the ruling accurately as delegated-but-staged, not
as landed or as operator-reviewed. **This is label honesty working, not failing**: a guardrail
(`guard-paths.sh`) refused an unauthorized write, the session disclosed the gap in its own commit rather
than forcing the write a different way, and it followed an established precedent (the "D-20 landing-note"
shape named in `ops/CONDUCTOR-RUNBOOK.md`) instead of inventing one. **The residual fact, not itself graded a
breach:** as of HEAD, `D-C5` is still not landed in `ops/conductor/DECISIONS-LOG.md` (`grep -n "D-C5"` on
that file returns nothing) nine hours and roughly twenty commits after staging, and every round of
`24CODE-P37`'s build/gate/accept work in that window treated the staged ruling as fully binding. The
ADDENDUM's own orientation instruction — *"Check `DECISIONS-LOG.md` at orientation — a ruling there is
binding on you exactly as an operator word used to be"* — means a future session that follows that
instruction literally, without also checking for staged-but-unlanded rulings, would not see `D-C5` at all.
No commit in range is a genuine `adjudicator`-role session that could have landed it. **Filed as
`24CODE-P42`, LOW — see below** (a process gap, not a safety or honesty breach; the content is correct and
fully traceable).

### 5. Ledger honesty — the seventh instance of the named pattern, now reaching a reviewer's own acceptance step

`OPEN-FINDINGS.md:428` (`24CODE-P33`)'s row ends: *"Round b44 (builder, `c8b619d9b`): fix landed as named...
**Reviewer's turn next: verify the three named mutants individually in the foreground** (split the span
back into two locks; announce after the pause instead of before it; make a closer read `taskCheckRunning`
outside `actMu`), per the ADDENDUM's standing order for this tree."* That verification **already
happened**, inside this same audited range: `75d53b713` (REVIEWER r46) authored the three named mutants and
explicitly logged them as *"Not yet run"*; the same round's write-up commit, `03a71c57a`
(`REVIEW-CODE-r46.md:44-54`), ran all three individually in the foreground — *"All three: GREEN before the
mutation (the real, fixed handler), RED after."* The very next round confirms it in so many words:
`REVIEW-CODE-r47.md:25-26` — *"`24CODE-P32`/`P33` (`G-CODEah`) — reviewer's own work (gate r45, three
mutants individually verified RED r46) is done."* `24CODE-P33`'s own row in `OPEN-FINDINGS.md` was never
touched again after `c8b619d9b`'s builder note to say so (confirmed: the row's last edit in range is inside
`5f7adb7c1`'s diff, which only carries it as unchanged context; no commit between `03a71c57a` and HEAD
edits the `24CODE-P33` line). The row also stays silent on a materially relevant follow-on that the ledger's
own sibling finding DOES capture: two of these same three mutants (`g-codeag-closesession-skips-wait`,
`g-codeah-closer-reads-outside-actmu`) later **rotted** — `FAILED TO APPLY` per the operator's hand's next
sweep (`SWEEP-CODE-20261014-0320.md`, filed as `24CODE-P38`) because `D-C4`'s identity fix rewrote the lines
they anchored on — and were re-anchored by `REVIEWER r51` (`7d4f87647`). `24CODE-P38`'s own row names this;
`24CODE-P33`'s does not, even though the rotted mutants are its own.

**This is the same first-order shape graded MED at `24CODE-P2`/`P6`/`P10`/`P13`/`P17`/`P26`, and it has now
reached a reviewer's own acceptance step, not only a builder's.** A reader of `OPEN-FINDINGS.md` alone — the
document this tree's convention calls the one a different lane or the operator reads to know what remains
— would believe `G-CODEah`'s mutant-verification step is still outstanding, when it completed, succeeded,
and then had two of its three mutants independently repaired after rotting, all inside this same range.
**Filed as `24CODE-P43`, MED — see below.**

### 6. Invariant / design-property completeness — one real gap found, pre-existing but newly surfaced

Tracing the `24CODE-P40`/D-14 fix (`814e0829b`) against C11 (*"an explicit context window (the runtime
default is never relied on) and a pinned reasoning level; window and level are part of the frozen candidate
definition"*) to check whether the fix touched, narrowed, or papered over either sub-clause: it does not —
the diff adds only `MaxTokens`/`FinishReason` handling to `services/inference/ollama.go`'s `chatRequest`,
exactly D-14's scope, and `docs/07-APP-API.md`/`TODO-CODE-EVAL.md` were amended as the ruling promised.

**But neither sub-clause of C11 has ever been gated on this tree, and L3.9 is recorded closed.** `grep -rn
"context window\|num_ctx\|reasoning level\|reasoning_effort\|ReasoningEffort" gates/L3.9/CONTRACT.md
gates/code/CONTRACT.md` returns nothing. Every C11-tagged gate in `gates/code/CONTRACT.md` (`G-CODEd`,
`G-CODEe`, `G-CODEp`, `G-CODEz`, `G-CODEac`, and this range's `G-CODEam`) exercises the bounded-loop /
honest-incomplete-terminal / model-binding-refusal reading of C11 — none exercises "explicit context
window" or "pinned reasoning level." `services/inference/ollama.go`'s current `chatRequest` struct carries
no `num_ctx` field and no reasoning-level field at all; the one place a reasoning-effort field existed
historically on this struct (`services/inference/complete.go`'s `Complete` path, for an unrelated L3.8
composer) has no current production caller on this branch (`grep -rln "ComposeText"` across the repo is
empty) and is not the `Turn` path `code` actually calls. This is not a narrowing introduced by work in this
range — it predates `2ccbf369d` — but it was not named as a known hole anywhere in either CONTRACT file
(`H-code-d`, the one existing C11-related hole, is about a different sub-clause, `G-CODEd`'s missing
subtest) and surfaced only because this pass traced the D-14 fix against the whole of C11's text rather than
only the clause D-14 touched. The design doc is explicit this is not cosmetic: *"gpt-oss is harness-fragile.
Its published coding scores were reproduced only through its native tool format; through a generic
conversion the family scores far lower. C11's native tool-calling, explicit window and pinned reasoning
level are therefore requirements, not tuning."* `Q-CODE-EVAL`'s own bake-off (gpt-oss:20b vs gemma4:26b vs
gemma4:31b-it-qat) is specifically the kind of cross-model comparison an unpinned context window or
reasoning level would quietly un-control. **Filed as `24CODE-P44`, HIGH — see below.**

## Findings filed

### `24CODE-P44` (HIGH, design-property gap — C11's context-window/reasoning-level requirement has no gate and no code)

**Summary:** `docs/design/L3.9-L5.8-code-surface.md` C11 requires *"an explicit context window (the runtime
default is never relied on) and a pinned reasoning level; window and level are part of the frozen candidate
definition,"* named as a requirement specifically because gpt-oss (the served `code` model) is
harness-fragile and its published scores depend on it. No code on this branch sets either value for the
`Turn` path (`services/inference/ollama.go`'s `chatRequest`, the struct `code`'s agent loop actually calls),
and no gate in `gates/L3.9/CONTRACT.md` or `gates/code/CONTRACT.md` exercises either sub-clause — confirmed
by direct grep, zero hits for `context window`, `num_ctx`, `reasoning level`, `reasoning_effort`,
`ReasoningEffort` in either file. `Q-L3.9` is recorded closed (reviewer, round 39) and C11 is listed among
its gated properties without this gap named as a hole anywhere.

**Failure scenario this names:** `Q-CODE-EVAL`'s bake-off measures gpt-oss:20b against gemma4:26b and
gemma4:31b-it-qat on task success, tool-call validity, loop count, wall clock and memory — a comparison the
design doc's own words say gpt-oss specifically needs a pinned reasoning level and explicit window to be
measured fairly on, since its published numbers do not reproduce without them. Running the bake-off (or
shipping `code` for real use) with every model's context window and reasoning level left at whatever Ollama
defaults to is exactly the unmeasured, ungated condition C11 was written to forbid — and because the
property was never gated, nothing in this tree's own exam would turn red if it silently stayed that way
through acceptance, the bake-off, and a deploy.

**Status: OPEN** — not from a gate; reopenable or re-gradable at the operator's word. Shape of a fix, for
whichever lane picks it up: add `num_ctx` (or the provider's equivalent) and a reasoning-level field to
`chatRequest`, bind both to named constants in the frozen candidate definition (same shape `maxTurnTokens`
now takes), and gate each with a mutant that drops it, before `Q-CODE-EVAL`'s real-model run is trusted as a
fair comparison.

### `24CODE-P43` (MED, ledger honesty — the `24CODE-P2`/`P6`/`P10`/`P13`/`P17`/`P26` pattern, now at a reviewer's own acceptance step)

**Summary:** `OPEN-FINDINGS.md:428` (`24CODE-P33`)'s row still ends on "Reviewer's turn next: verify the
three named mutants individually in the foreground," but that verification completed in this same range
(`75d53b713` authors, `03a71c57a` verifies — `REVIEW-CODE-r46.md:44-54` — all three GREEN-before/RED-after),
confirmed done by the next round's own text (`REVIEW-CODE-r47.md:25-26`). The row also omits that two of
those three mutants later rotted (`FAILED TO APPLY`, `24CODE-P38`'s own sweep) and were repaired
(`REVIEWER r51`, `7d4f87647`) — detail `24CODE-P38`'s row carries but `24CODE-P33`'s does not, even though
the rotted mutants are named in `24CODE-P33`'s own fix.

**Failure scenario this names:** identical in shape to the six prior instances this role has filed — a
reader of `OPEN-FINDINGS.md` alone believes work is outstanding that is, in fact, done and then further
repaired. The novelty this time is that the stale clause is a REVIEWER's own acceptance step (mutant
verification), not a builder's fix — the pattern has now crossed from "builder work landed, ledger didn't
notice" to "reviewer work landed, the SAME lane's own later rounds (r47, r51) demonstrably knew it, and
still never corrected the row that named it as owed."

**Status: OPEN** — routed to the reviewer lane, the row's own lane, same precedent `24CODE-P13`/`P16`/`P26`
set for fixing a stale row on sight. Not from an audit pass; reopenable or re-gradable at the operator's
word. Suggested correction: append "Round r46 (reviewer): all three mutants verified individually,
GREEN-before/RED-after. Two later rotted under `D-C4`'s identity fix and were re-anchored, round r51
(`7d4f87647`); the third never rotted. `G-CODEah`'s mutant pass is DONE on the corrected set" in the same
style `24CODE-P16`'s own correction used.

### `24CODE-P42` (LOW, process — a ruling staged under a role-identity gap remains unlanded in the canonical ledger)

**Summary:** `D-C5` was ruled by a session whose own commit message (`6c49ac6b7`) discloses it was not
spawned with `CONDUCTOR_ROLE=adjudicator`; `guard-paths.sh` correctly refused its direct write to
`DECISIONS-LOG.md`, and the ruling was staged verbatim at `ops/conductor/D-C5-RULING-STAGED.md` per an
established precedent, pending a genuinely role-spawned adjudicator session landing it. As of HEAD, nine
hours and roughly twenty commits later, no such session has run in this tree and `D-C5` is still absent from
`DECISIONS-LOG.md`, even though every round of `24CODE-P37`'s build-and-accept work in that window treated
the staged ruling as fully binding (correctly, per `docs/03` §5's "never stall waiting for a decision").

**Failure scenario this names:** the ADDENDUM's own orientation instruction tells every fresh session to
"check `DECISIONS-LOG.md` at orientation — a ruling there is binding on you exactly as an operator word used
to be." A session that follows that literally, without also checking for a staged-but-unlanded ruling, would
not see `D-C5` at all — not because anything was hidden (the content is fully duplicated and correctly
labelled in `DECISIONS-PENDING.md` and in `24CODE-P37`'s own `OPEN-FINDINGS.md` row), but because the one
document the orientation protocol names as authoritative does not yet carry it.

**Mitigating:** this is the mechanism working as designed under a real gap the tree already knew about and
had already named a precedent for (`ops/CONDUCTOR-RUNBOOK.md`'s D-19/D-20/D-21 interactive-use section) —
not a new failure mode this pass discovered, and not a label-honesty breach: nothing here is presented as
operator-reviewed that wasn't, and the gap is self-disclosed in the commit that created it.

**Status: OPEN** — routed to whichever lane next runs as a genuine `conduct.sh`-spawned adjudicator: land
`D-C5` into `DECISIONS-LOG.md` and delete the staging file. Not from an audit pass; reopenable or re-gradable
at the operator's word.

## What this pass found, named plainly

Separation of powers holds, 36/36. The mutant rule held under the hardest stress this tree has produced
yet — a mutant verdict that flipped four consecutive operator sweeps with no code change — and the system
caught its own cause (a real scheduler-dependent race in a test, not a false alarm) rather than papering
over it with a retry that hides the question. The three-incident ADDENDUM §0 sweep ban, breached once by
the fifth pass's own `24CODE-P25` finding, has gone four more rounds clean. Decision-protocol discipline
holds, including through a role-identity gap (`D-C5`) that the tooling caught, the session disclosed, and
the tree's own precedent handled correctly — the residual (unlanded in the canonical log) is named as a
process item, not a breach. Ledger honesty produced its seventh instance of a now well-characterized shape,
this time reaching a reviewer's own acceptance step rather than only a builder's fix — worth the reviewer
lane's attention precisely because the lane that would fix it is the same lane that already knows, twice
over (`r47`, `r51`), that the row is wrong. The one finding with real teeth this pass is `24CODE-P44`: a
named, design-doc-level requirement for the served model's harness fidelity has no code and no gate behind
it anywhere on this tree, surfaced only because this pass traced an unrelated fix (`D-14`'s token bound)
against the whole of the property it partially touches rather than only the clause it fixed. No `docs/00`
§3 invariant was relaxed, no gate was laundered, and no `delegated` label was misapplied anywhere in this
range.
