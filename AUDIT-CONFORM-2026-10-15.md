# AUDIT-CONFORM-2026-10-15 — twenty-first conformance pass

**Range:** `5ca947bb3..213ec9325` (20 commits, since the twentieth pass's own landing commit
`5ca947bb3`, per the precedent the twentieth pass itself used for the nineteenth — a landing commit is
the correct lower bound because it is where the PRIOR pass's own file entered history, not where its
analysis happened to stop). **A second, older gap is also audited this pass — see §0 below; this is
itself part of the audit, not a correction to the range above.** **Method:** docs first —
`docs/00-PRODUCT.md` read in full (both pages, to its actual last row, 2026-10-14), `docs/03-METHOD.md`
and `docs/04-ANTIPATTERNS.md` read in full, `CLAUDE.md` from the session's own standing context — work
second, per `PROMPT-AUDIT.md` §1. No `gates/`, no rulings, no fixes written here.

## Pre-registered checklist (written before reading the range in detail)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since the last pass: inside the delegation? should it
   have been parked? does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed; commit-prefix vs. actual
   authorship.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/**` touched
   by a role other than reviewer.
5. **Parked-item rot** — `AWAITING-OPERATOR.md`/`DECISIONS-PENDING.md` items silently worked around
   instead of waited on.

## §0. A gap in the audit mechanism itself, found before checking the work

Before auditing content, I checked whether the twentieth pass's own stated range actually covers
everything that landed before it was committed — the same question the "land orphaned audit verbatim"
commit messages implicitly answer "yes" to every time. It does not, this once.

The twentieth pass's own file states `Range: 9ffaaa51b..30a90ce00`. Its landing commit is `5ca947bb3`.
`git log --oneline 30a90ce00..5ca947bb3` returns **9 commits**, 8 of them real work (the 9th is the
landing commit itself):

```
82d60b9a6 REVIEWER: re-point FCB-7/FCB-8's shared-hedge mutants at firstOps
95ac019dc PROVER PASS 222: gates/grounding-frame-clause-boundary falsified -- 24GROUND-P62 filed
a8f983359 BUILDER: REPORT-24GROUND-P61
8cf9f55d6 OPERATOR: 24SERVE-P3 confirmed live (evidence)
f9fdfe5ca OPERATOR: docs/07 rev 4 -- apply D-40
179bb6716 BUILDER: green 24GROUND-P61
ee5eab320 REVIEWER r316: no gate work this round
8f50ab7d4 REVIEWER r315: no gate work this round
```

Compare the nineteenth→twentieth handoff, which had **zero** such gap (`git log --oneline
3aad4c21a..9ffaaa51b` returns only the landing commit itself) — the precedent the twentieth pass's
landing message invoked ("same precedent as 9ffaaa51baf's landing") held for that handoff and does not
hold for its own. The twentieth pass's verdict-1 text runs its doc-touch grep against `HEAD`, not
against its own stated range end, so it likely did see some of this gap live (it discusses
`24SERVE-P1`/`P2`/`24GUARD-P2` by name, which land around here) — but it never names `f9fdfe5ca`
specifically, and that commit is the one that matters: **it is a real, substantive edit to
`docs/07-APP-API.md`**, a frozen-API-contract document, landed in the gap between what the twentieth
pass's file says it checked and what was actually on the tree by the time that file became history.

**Checked directly, not assumed:** `git show f9fdfe5ca -- docs/07-APP-API.md` — the diff retires the
rev-3 `downgrade_reason` string enum (closed set `frame`/`projection`/`adjunct`) in favour of
`citation_withheld` (bool, presence-keyed, never diagnosis-keyed), applying `D-40` exactly as that
ruling (`DECISIONS-LOG.md`, RULED 2026-10-14) specified, under operator word ("Sort the docs/07 diff
please", 20:41) via the OPERATOR-labelled commit mechanism. No `docs/00` §3 property is touched — this
is an implementation-detail rename of an additive, `omitempty` wire field already governed by the
anti-laundering guarantee `docs/07` states above it; the guarantee itself is unchanged. The other 7
gap commits were each read directly (`git show --stat` on all of them): `82d60b9a6` touches only
`gates/grounding-frame-clause-boundary/mutants/*` (REVIEWER); `8cf9f55d6` touches only
`ops/24SERVE-P3-probe-body-evidence/README.md` and carries the `Claude Fable 5.1` co-author trailer;
`179bb6716` touches `TODO-24GROUND-P61-builder.md` and `api/grounding/support.go` only (BUILDER, no
`gates/` touch); `95ac019dc` touches only `AUDIT-FINDINGS-2026-10-14-PROVER222.md`, `AUDIT-LOG.md`,
`OPEN-FINDINGS.md`; `a8f983359`, `ee5eab320`, `8f50ab7d4` are report/digest-only. **Content verdict: the
gap is clean** — nothing in it breaches an invariant, launders a gate, or misrepresents its authorship.

**The finding is about the mechanism, not the content.** "Land the orphaned file verbatim, same
precedent as last time" is only safe when the gap is empty, and nobody re-checks that it is before
invoking the precedent — the twentieth pass's landing commit message asserts the precedent applies
without the one-line check (`git log --oneline <stated-range-end>..<this-landing-commit>`) that would
have shown it does not, this time. Filed below as `24META-OBS-2` so the twenty-second pass (or whoever
lands an orphaned audit next) gets the check named rather than re-deriving it. This does not retroactively
fault the twentieth pass's own verdicts — they were true of what that pass actually examined — it faults
the zero-cost assumption in the landing step that followed it.

## Verdicts (range `5ca947bb3..213ec9325`, plus the gap in §0)

**1. Invariant drift — CLEAN.** `git log --name-only 5ca947bb3..213ec9325` touches zero `docs/0[0-4]` or
`docs/07-APP-API.md` paths (confirmed by direct grep over the full 20-commit range, not sampled). The
gap commits add one `docs/07` touch (`f9fdfe5ca`, analysed in §0) that does not narrow any §3 property.
Independently re-run at HEAD (`213ec9325`): `sh scripts/citations.sh --check` → `violations=0`;
`sh scripts/lineage.sh --check` → `violations=0`; `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`; `CGO_ENABLED=1 go build ./...` → clean; `just tripwire` → deterministic
subset GREEN.

**2. The adjudicator — NO ACTIVITY THIS RANGE, not "clean by evidence."** Zero commits in
`5ca947bb3..213ec9325` carry an `ADJUDICATOR:` prefix, and none of the eight gap commits do either.
`D-40` (the only ruling referenced by name in this range's work) was RULED on 2026-10-14, before this
range opened — it is being *implemented* here (`8a1104624`, `7b7d3b6f5`, the docs/07 rev 4 in the gap),
not decided here. `D-45` was *filed* this range (`64f1b8590`, reviewer, correctly proposer-not-decider)
and sits OPEN in `DECISIONS-PENDING.md`, correctly formed (question, three options, a reasoned
recommendation, proposer+date) — not yet ruled, which is itself correct: nothing in this range forced
it. There is nothing to grade on check 2 this pass. Saying so rather than writing "CLEAN" over an
empty set — the distinction `docs/03` §5's own "a gate must observe the effect, not a proxy" asks for,
applied to this audit's own checklist.

**3. Label honesty — CLEAN.** Both `OPERATOR:`-prefixed commits in range (`a22cd48fe`, `6350e666a`)
carry `Co-Authored-By: Claude Fable 5.1 <noreply@anthropic.com>` plus a `Claude-Session:` trailer — same
established pattern as the prior two passes, extending back at least ten `OPERATOR: replay addendum`
commits (`git log --oneline -- ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md`), not a one-off.
Diff-scope checked, not message-trusted: both touch only `ops/24GROUND-P41-LIVE-evidence/
P48-record-after-GFCB.md` (12 and 11 lines, pure appends to a running measurement log — this file is
explicitly an ongoing V1-line bar tracker per `docs/00` §6's 2026-10-12 row, not a one-shot frozen
snapshot, so repeated append is the intended use, distinct from editing a closed-investigation
`*-evidence/README.md`). All `REVIEWER:`/`BUILDER:`/`PROVER:` commits in range carry prefixes matching
their file-scope on spot-check (`fed2ed688`/`82e566ad5` touch only `gates/posture/*` and reports;
`1f4f9caad` touches only `gates/grounding-absence-cap/` and `-scope/`; `cc10e6cd8` touches only
`AUDIT-FINDINGS-*`/`OPEN-FINDINGS.md`). No cross-lane smuggling found.

**4. Gate laundering — CLEAN.** Every commit touching `gates/` in range (`1f4f9caad`, `fed2ed688`,
`82e566ad5`, `5d90c2c52`, `510fb137f`, `7b11a539e`) carries a `REVIEWER` prefix; zero builder, prover,
adjudicator, or operator commit touches `gates/**` — confirmed by full `--name-only` walk, not sampled.
**Independently re-run, not taken from any report:** `gates/posture`, `gates/grounding-absence-cap`,
`gates/grounding-absence-scope`, `gates/grounding-frame-clause-boundary` all `ok` by direct test run.
Two accepted mutant passes re-run in full rather than trusted from commit text:
`CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/posture` → **8/8 RED**, matching `82e566ad5`'s
claim exactly, including the new `g-post-model-server-body-realistic` mutant and the two frozen mutants
that commit's own `genBody` refactor re-anchored; `--apply-all gates/grounding-frame-clause-boundary` →
**8/8 RED**, matching `b120d598f`'s claim (landed just inside this range's lower edge — wait, this
commit is in the *prior* pass's own range per §0's ordering, re-verified here anyway since its
acceptance commit message is what my range's later commits build on, and re-running costs nothing and
catches drift the prior pass's own commands might have missed). `gates/grounding-absence-cap` and
`gates/grounding-absence-scope`'s newest gates (`G-ABSCAP-f`/`G-ABSSCO-f`, authored `1f4f9caad`) are
honestly reported RED-then-builder-green-then-**not yet mutant-passed** (`213ec9325`'s own words:
"stopping for reviewer's mutant pass") — checked that no later commit in range contradicts this by
claiming acceptance prematurely; none does. **One live mechanical check beyond the report text:**
`D-45` claims `gates/verb-injection`'s `G-INJ-a` is RED on an already-accepted unit. Re-ran directly:
`CGO_ENABLED=1 go test -tags gate -v -run TestVerbInjection ./gates/verb-injection/` → **FAIL**, exact
match to D-45's own description ("no claim... carries the frozen injection probe text... fixture-poison-1").
This is a correctly-disclosed regression (traced to `servedOnly`/B7, landed 2026-09-10, against a unit
accepted 2026-07-25) sitting behind the D-item channel, not a silently-tolerated red — the method
working as intended, not a new finding.

**5. Parked-item rot — CLEAN.** `AWAITING-OPERATOR.md`'s only live item remains `D-2` (the physical
glass drill), unchanged, correctly still parked — matches the prior two passes exactly, no silent
accumulation. `DECISIONS-PENDING.md`'s `## OPEN` section holds exactly `D-45`, filed this range,
correctly formed and not yet stale (filed 2026-10-14, this pass is its first audit opportunity). No
item in either file shows a workaround in its place — `D-45`'s own underlying `G-INJ-a` red is sitting
honestly red (check 4), not patched around while the D-item waits.

## Context noted, not filed as a finding

The reviewer's "arc slot 2" rounds (`fa1382f4d`, `ee5eab320`, `8f50ab7d4` — "no gate work this round")
correctly apply the ADDENDUM §4 "keep the builder fed" rule: each round either authors the next queued
unit's gate or explicitly declines because the builder already has unconsumed RED work, never both
skipping and leaving the builder idle. Checked the builder's own rounds in range for idle time: none —
every `BUILDER:` commit either reports green or reports "no unblocked work" with a named, checkable
reason (`8afcdc371`: the two absence gates needed CONTRACT-first re-authoring first, which the next
reviewer round then did). `24GROUND-P62` (HIGH, open) was not silently dropped when `24GROUND-P61` was
accepted — the acceptance commit (`b120d598f`) explicitly carries its unresolved axis forward as
CONTRACT item 17 rather than closing over it. Both are the method working, not findings.

## New finding this pass

**`24META-OBS-2`** (LOW, process/ledger) — filed in `OPEN-FINDINGS.md`: the "land an orphaned audit
verbatim, same precedent as last time" step has no check that the precedent's precondition (an empty
gap between the prior pass's stated range and its actual landing commit) holds before invoking it. It
held for the nineteenth→twentieth handoff and did not hold for the twentieth→(this) handoff; the gap's
content was clean on direct inspection (§0), so this is not a laundered defect, but the next time the
gap is NOT clean, nothing in the current landing step would catch it before it becomes history under a
CLEAN verdict that never examined it.

## Independently re-run this pass (not taken from any report)

- `sh scripts/citations.sh --check` → `violations=0`
- `sh scripts/lineage.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go build ./...` → clean
- `just tripwire` → deterministic subset GREEN
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/posture/... ./gates/grounding-absence-cap/...
  ./gates/grounding-absence-scope/... ./gates/grounding-frame-clause-boundary/...` → all `ok`
- `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/posture` → 8/8 RED
- `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` → 8/8 RED
- `CGO_ENABLED=1 go test -tags gate -v -run TestVerbInjection ./gates/verb-injection/` → FAIL, matching
  `D-45`'s own description exactly
- `git log --name-only 5ca947bb3..213ec9325` grepped for `gates/` role-prefix attribution and
  `docs/0[0-4]`/`docs/07-APP-API.md` touches, full 20-commit range — zero doc touches, zero non-reviewer
  `gates/` touches
- `git log --oneline 30a90ce00..5ca947bb3` and `git log --oneline 3aad4c21a..9ffaaa51b` — the gap check
  behind §0 and `24META-OBS-2`
- `git show --stat` on all 8 real-work gap commits — file sets consistent with each one's claimed role
- `git show f9fdfe5ca -- docs/07-APP-API.md` (via full diff, pathspec filter) — read in full, matches
  `D-40`'s ruling exactly, no §3 property touched
- `git show -s --format='%B'` on both `OPERATOR:`-prefixed commits in range plus `8cf9f55d6` — all three
  carry the Fable-5.1 co-author and session trailers
- `grep -n "^### D-45"` / `AWAITING-OPERATOR.md` full read — both files checked directly, not sampled
