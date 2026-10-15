# AUDIT-CONFORM-2026-10-15B-CODE — eighth conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `b62925e36..9f91e87c6`
(HEAD at the start of this pass), 39 commits — everything landed since `AUDIT-CONFORM-2026-10-15-CODE.md`
(the seventh pass)'s own filing commit, including: the G-CEVAL-g acceptance and `24CODE-P53` close (r72);
the post-halt sweep and `Q-CODE-EVAL` run-3 (committed, then read — `24CODE-P54`/`P55` filed); the D-21
tool_calls/tool_call_id wire-pairing build and acceptance (b72, r75/r76); the D-22 edit-tool per-op-contract
saga across three live measurements and two rebuilds (`24CODE-P56`, b73→r77→b74→r78, ACCEPTED); prover
pass 21's falsification of D-21's own unbounded echo (`24CODE-P57`); the D-C13 ruling and its build
(transcript windowing + pre-send context bound, b75); and the first real edit ever landed by the model on
this tree, immediately exposing `run_check`'s own invisible contract (`24CODE-P58`, filed, not yet built).

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range:
`docs/00-PRODUCT.md` in full (§§1-6, including the full CODE-verb change-log row), `docs/03-METHOD.md` in
full, `docs/04-ANTIPATTERNS.md` in full, `docs/design/L3.9-L5.8-code-surface.md` in full (C1-C13, S1-S8),
`CLAUDE.md`'s standing rulings, and the CONDUCTOR ADDENDUM as appended to this prompt. The checklist below
was written down from those documents before reading this round's `REVIEW`/`REPORT`/`OPEN-FINDINGS`/
`DECISIONS-LOG`/`DECISIONS-PENDING`/`AWAITING-OPERATOR` prose for content. The seventh pass's own file was
read afterward, to see what that role already checked, not to inherit its conclusions.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit in range touches `gates/`, and no second
   `gate/`-shaped directory appears.
2. **Mutant rule / definition of done** (`docs/03` §3-4) — nothing in range is reported ACCEPTED/DONE
   without a recorded, individually-verified red mutant; gate-authored-but-not-yet-built or
   built-but-not-yet-mutant-verified work is correctly labelled as still owed, not as done.
3. **ADDENDUM §0 safety rails** — the dirty-tree pre-flight, "a sweep is never left running," the
   reconciled `--verify-applies`-is-the-reviewer's-duty rule (`24CODE-P52`, closed last pass — re-checked
   that the reconciliation actually landed and nobody reverted to the old ambiguous text).
4. **Decision-protocol discipline** (ADDENDUM §1-2) — every `D-C` item in range filed and ruled by
   different lanes/mechanisms; every ruling that claims to be "landed" is actually present in
   `DECISIONS-LOG.md` with real text.
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the recursive shape this role has now named
   eight times (`24CODE-P2`, `P6`, `P10`, `P13`, `P17`, `P26`, `P43`, `P53`): does any row in this range go
   un-updated after the work it names as outstanding completes, or after a later round narrows its own
   stated mechanism — specifically checked against each row the D-22 saga touches, since that saga crossed
   three measurements and two rebuilds inside one range.
6. **Invariant / design-property completeness** (`docs/00` §3, `docs/design/L3.9-L5.8-code-surface.md`'s
   C1-C13) — does the D-23 build this range produces (transcript windowing + pre-send context bound,
   closing `D-C13`/`24CODE-P57`) actually reach the real production `code` path, or only a struct nobody
   calls — the `24CODE-P44` shape, re-checked every pass since it was found.

## Verdicts

### 1. Separation of powers — HOLDS

Five BUILDER commits in range (`af997de15` b71, `a581b7ff7` b72, `717d0d22a` b73, `546f1b872`+`2099b4ce0`
b74, `9f91e87c6` b75), each checked individually via `git show --stat`. Zero touch any `gates/...` path;
zero touch a second `gate/`-shaped directory. b71/b72/b73/b74 touch only `services/codeagent/tools.go`,
`services/agent/loop.go`, `services/inference/ollama.go`/`ollama_code.go`, `cmd/scd/code_gate.go` (the
established `//go:build gate` fixture lever, not the exam) and their own `REPORT-CODE-*.md`. b75
(`9f91e87c6`) touches only `services/agent/loop.go` and `services/inference/ollama_code.go` plus its
report — confirmed by direct read of the diff (reproduced in Verdict 6 below), not merely the stat line.
Every `gates/code/...` touch in range belongs to a REVIEWER commit (`b5a407762`, `e6fa27d13`, `a25e8196e`,
`e8c93bba0`, `7076e682d`, `2ff1317ca`, `1d63d1057`, `79cd2fd87`, `bc86112de`, `6f1ea910b`, `b85b3bd25`,
`1b91ed9cc`, `b7892905e`) or to the operator's hand ruling `D-C13` into `DECISIONS-LOG.md`/
`DECISIONS-PENDING.md` (not `gates/`).

### 2. Mutant rule / definition of done — HOLDS; the full D-22 saga is correctly disciplined end to end

Traced the whole arc rather than any single commit, because it is the one place in this range where
"DONE" could plausibly have been claimed early under schedule pressure (three live measurements in under
three hours):

- `717d0d22a` (b73, first build) — `REVIEW-CODE-r77.md` measured it against the WIDENED gate from the
  operator hand's second wire probe and reported, in its own words, **"D-22 is NOT accepted — the builder
  has not rebuilt against the widened bar."** No DONE claim anywhere for this build.
- `546f1b872`/`2099b4ce0` (b74, rebuild) — only ACCEPTED after `REVIEW-CODE-r78.md` (a) verified
  `G-CODEba`/`G-CODEbb` GREEN directly (not taken on the builder's report), (b) wrote and individually
  foreground-verified two acceptance mutants (one of which failed to compile under its own first-draft
  mutation — caught by `mutants.sh`'s "GATE DID NOT EXECUTE" backstop, not a false green, then correctly
  widened and re-verified), (c) found and repaired one ROT (`g-codeax-unknown-op-silently-applied`,
  anchor moved by the rebuild's own refactor) via `--verify-applies gates/code` → 84/84 apply, 0 rot, and
  (d) re-ran the unit's own live acceptance measure (`G-CODEaz`, Property 3) against the resident
  `gpt-oss:20b` and got a real PASS (21.63s). `gates/code/CONTRACT.md`'s own change log independently
  records the identical sequence. This is `docs/03` §3's four-step sequence (gate first, build, mutants
  against the real implementation, accept) followed exactly, through two false starts, with no step
  skipped under time pressure.
- `9f91e87c6` (b75, D-23) — the range's HEAD commit. `REPORT-CODE-b75.md` names its own HOLES plainly:
  no mutant-sweep verification run (explicitly reserved to the reviewer in this tree), no re-run of the
  live Property-3 gate (reserved to the reviewer's acceptance step). Correctly reports test-GREEN, never
  DONE/ACCEPTED. No reviewer round has yet accepted it in this range — consistent with it being the most
  recent commit.

No instance in this saga claims acceptance ahead of a verified red mutant; the two false-start measurements
(`ed5e2edea`, the second probe) correctly widened the gate rather than widening it loosely or skipping
straight to a rebuild without re-verifying RED first (`b5a407762`/`e6fa27d13` show the widened gate
verified RED against the UNCHANGED b73 build before any rebuild was dispatched).

### 3. ADDENDUM §0 safety rails — HOLDS; the `24CODE-P52` reconciliation stands, un-reverted

Checked `ops/conductor/ADDENDUM.md` §0 at HEAD directly: the reconciled text from `90334f20d` (closing
`24CODE-P52`, prior to this range's start but inside the audited lookback) is still present verbatim — the
"Do NOT run" sentence is narrowed to `--apply-live`/`--apply-all`, and `--verify-applies gates/code` stays
named as the reviewer's per-round duty under `24CODE-P29`. No commit in this range touches `ADDENDUM.md`
(`git log -- ops/conductor/ADDENDUM.md` over the range returns nothing), so there was no opportunity to
re-introduce the contradiction, and none was introduced. Every reviewer round that invoked `mutants.sh`
in range (`r77`, `r78`) used `--apply <single-mutant>.sh` or `--verify-applies gates/code` only — no
`--apply-all`/`--apply-live` call appears anywhere in range's REVIEW files or commit messages. Dirty-tree
pre-flight is documented in `REVIEW-CODE-r78.md` implicitly via its "no new product commits landed between
my dispatch and my verification" framing, and no `temp-mutant` or `exam-worktree-active` marker appears in
range.

### 4. Decision-protocol discipline — HOLDS

One `D-C` item in range: `D-C13` (`24CODE-P57`). Filed by the PROVER (`8b8f7e598`, pass 21) — a
mechanism distinct from the decider. Ruled by the OPERATOR'S HAND (`66b952658`, 06:35), labelled
`delegated` in `DECISIONS-LOG.md`, with the full ruling text actually present (`grep -n "D-C13"
ops/conductor/DECISIONS-LOG.md` returns a real, substantive section, not a stub) and cross-referenced
correctly from `DECISIONS-PENDING.md`. No self-ruling: the prover does not rule its own finding, the hand
that rules is not the same act as the filing. The `24CODE-P51`-shaped near-miss this project has hit
before (a ruling landed, then separately found already-superseded) does not recur here — `D-C13` was filed
once, ruled once, and every subsequent round (`r78`) cites it by id correctly.

### 5. Ledger honesty — a ninth instance of the named pattern, found and routed as `24CODE-P59`

This is where the audit found real teeth. The D-22 saga is exactly the shape that has produced every prior
instance of this pattern (`24CODE-P2`/`P6`/`P10`/`P13`/`P17`/`P26`/`P43`/`P53`): a row's text is written at
one moment, the work it describes completes later, and nobody updates the row's prose to match. Specifically:

`OPEN-FINDINGS.md` row 451 (`24CODE-P56`) was last written by `ed5e2edea` (05:50, the second wire
measurement) and its `Status` cell still reads *"b73… built D-22 but the hand's second measurement shows
the key name `op` is still unspoken, so the reviewer must NOT accept D-22 as built… Run-4 waits for this
and P55."* Chronologically after that text was written, this same range produced the rebuild (`546f1b872`)
AND its acceptance (`2ff1317ca`/`d6fdd1422`, round r78, "`D-22` is DONE" — verified above in full). The
row was never touched again. The very next commit to edit `OPEN-FINDINGS.md` at all (`8dc546277`, filing
`24CODE-P58`) names "b74's D-22 rebuild" in its own commit message — the session that last touched the
ledger demonstrably knew the rebuild existed — and still appended a new row beneath row 451 without
correcting it.

Contrast with what this same range did correctly, six commits earlier: round r72 (`b7892905e`) fixed
`24CODE-P53`'s own stale row on sight, following exactly the precedent `24CODE-P13`/`P16`/`P26`/`P43`
set, and explicitly cited that precedent in doing so. The discipline exists, is known, and was exercised
once in this very range — then not exercised the second time it was needed, six commits later, on a
higher-severity row (P56 is HIGH; P53 was LOW).

**Filed as `24CODE-P59`, LOW** (graded LOW rather than MED/HIGH for the same reason `P53` was graded LOW,
not `P43`'s MED: the authoritative record — `gates/code/CONTRACT.md`'s own change log — is correct and is
what every subsequent round actually consulted, so no round in this range was misled into redundant work
or a wrong decision by the stale row; only the ledger text, not the ledger's load-bearing mechanism, is
wrong). See `OPEN-FINDINGS.md` row 454 for the full citation and the exact replacement text proposed.

Checked and found accurate, not stale, in the same pass: `24CODE-P54`'s row (correctly narrates its own
wire-pairing sub-property as DONE while staying OPEN as P56's tracking predecessor — the pattern P56's row
should now also use); `24CODE-P57`'s row (correctly OPEN, correctly names the D-C13 ruling and the standing
order, does not overclaim the b75 build that landed after the row was last written, since nothing in range
claims P57 itself is accepted); `24CODE-P58`'s row (freshly filed, nothing to go stale yet).

### 6. Invariant / design-property completeness — D-23 is wired to the real production path, not a dead struct

Read `9f91e87c6`'s full diff directly (not the stat line, not the report's prose). `windowTranscript` is
called from `Loop.Run` itself (`l.model.Turn(ctx, windowTranscript(transcript))`, replacing the prior raw
`transcript` argument) — the actual function every real `/v1/code/task` session drives, confirmed the same
way the seventh pass traced D-C6/D-C7 against `cmd/scd/code_prod.go` (not repeated here since
`Loop.Run` itself, not a factory, is the call site, and it is unambiguously the one production loop:
`grep -rn "func.*Loop.*Run"` outside `_test.go` returns exactly this one definition). `estimateTranscriptTokens`
is called at the top of `ollamaCodeModel.Turn`, before the wire request is built and before any network
call — the same production `Turn` method D-16's native tool-calling already lives in, re-confirmed present
and unmodified around it. Neither addition is gated behind a flag only a test sets, and neither is a new
exported symbol whose only caller is a `_test.go` file (`docs/04` #11/#12's check) — `windowTranscript` and
`estimateTranscriptTokens` are both package-private, called exactly once each, from the one real call site.
C11's "the loop is bounded… and ends in a deliberate, honest 'could not finish this' result" is directly
served by `G-CODEbd`'s refusal path (a visible `Turn` error, not silence or a crash) — traced end to end,
not assumed from the gate's name.

## Findings filed

### `24CODE-P59` (LOW, ledger honesty — ninth instance of the named pattern)

Filed directly into `OPEN-FINDINGS.md` (row 454, inserted immediately after `24CODE-P58`) per Verdict 5
above; full citation, failure scenario and routing are in the row itself, not duplicated here per this
project's own "documents own different things" rule (`docs/03` §6) — this file owns the audit trail that
found it, the ledger row owns the finding.

## What this pass found, named plainly

Separation of powers holds, 5/5 builder commits, zero `gates/` touches, zero second-directory evasion.
The mutant rule held through the hardest case this range offered — a unit that needed three live wire
measurements and two rebuilds before it was actually right — and every intermediate state was reported
at its true level (NOT accepted, NOT accepted, then genuinely DONE with a live re-run against the resident
model), never rounded up. The `24CODE-P52` ADDENDUM reconciliation from the prior pass stands, untouched
and un-reverted. The one `D-C` item in range (`D-C13`) was filed and ruled by distinct mechanisms, labelled
`delegated`, with real text landed. `D-23`'s build (windowing + pre-send bound) is genuinely wired into the
one real production loop and provider, not a struct nobody calls — the `24CODE-P44` shape, re-checked and
clean a second time. The one finding with real teeth this pass is `24CODE-P59`: the exact ledger-honesty
pattern this role has now named nine times recurred inside this very range, on a HIGH-severity row, six
commits after the SAME range correctly applied the fix to a different (LOW-severity) row — the discipline
is known, present, and was exercised once, then skipped the second time it was needed. No `docs/00` §3
invariant was relaxed, no gate was laundered, and no `delegated` label was misapplied anywhere in this
range.
