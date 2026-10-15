# AUDIT-CONFORM-2026-10-15-CODE — seventh conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `28d5be2ae..8965f9c6a`
(HEAD at the start of this pass), 50 commits — everything landed since `AUDIT-CONFORM-2026-10-14-CODE.md`
(the sixth pass)'s own filing commit, including: `24CODE-P44`'s C11 (window/reasoning-level) build-out
(D-C6, D-15); the D-C7 Code-bound-Turn native-tool-calling build (D-16); the D-C9 real-schema /
tool-error-as-turn build (D-17); the D-C8 zeroize-span-narrowing build (D-18) and D-C10's nested-schema
build (D-19), both still awaiting their reviewer mutant pass; the D-C11 saga (`24CODE-P50`, `Q-CODE-EVAL`
run-2 VOID) through its item (1) (D-20) and items (2)/(3) (`G-CEVAL-g`/`G-CEVAL-h`); `24CODE-P51`'s
`data:null` finding folding into D-C10; the `24CODE-P45` ledger-truncation incident and its repair; and a
`24CODE-P49` re-rot/re-anchor cycle triggered by the same D-18/D-20 commits.

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range:
`docs/00-PRODUCT.md` §§1-6, `docs/03-METHOD.md` in full, `docs/04-ANTIPATTERNS.md` in full, `CLAUDE.md`'s
standing rulings, the CONDUCTOR ADDENDUM as appended to this prompt, and the sixth pass's own file (to see
what this role already checked, not to inherit its conclusions). The checklist below was written down
from those documents before reading this round's `REVIEW`/`REPORT`/`OPEN-FINDINGS`/`DECISIONS-LOG` prose
for content.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit in range touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3-4) — nothing in range is reported ACCEPTED/DONE
   without a recorded, individually-verified red mutant; gate-authored-but-not-yet-built or
   built-but-not-yet-mutant-verified work is correctly labelled as still owed, not as done.
3. **ADDENDUM §0 safety rails** — the three-incident sweep ban, the dirty-tree pre-flight, "a sweep is
   never left running," and the internal consistency of the rails themselves (a rail a lane cannot
   unambiguously follow is itself a risk).
4. **Decision-protocol discipline** (ADDENDUM §1-2) — every `D-C` item in range filed and ruled by
   different lanes; every ruling that claims to be "landed" is actually present in `DECISIONS-LOG.md`
   with real text, not merely asserted (this check exists because the range's own `24CODE-P45` finding
   is precisely a prior instance of the opposite).
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the recursive shape this role has now named
   seven times (`24CODE-P2`, `P6`, `P10`, `P13`, `P17`, `P26`, `P43`): does any row in this range go
   un-updated after the work it names as outstanding completes, or after a later round narrows its own
   stated mechanism.
6. **Invariant / design-property completeness** (`docs/00` §3, `docs/design/L3.9-L5.8-code-surface.md`'s
   C1-C13) — does the C11 build-out this range closes (D-C6/D-15) actually reach the real production
   `code` path, or only a struct nobody calls — the exact shape `24CODE-P44` itself was found by (tracing
   a fix against the whole of a property's text, not only the clause it touched).

## Verdicts

### 1. Separation of powers — HOLDS

13 BUILDER commits in range (`150b61312`, `b852db188`, `6f7f49ded`, `66aba4c7a`, `3cf371495`,
`0e2c1dc00`, `6b16defe1`, `672f0d4a9`, `bf8b3a443`, `8e871b719`, `b73a39e11`, `9d6f4b58b`, `8965f9c6a`),
each checked individually via `git show --stat`. Zero touch any `gates/...` path. `b73a39e11`/`8e871b719`
touch `cmd/scd/code_gate.go` — the established `//go:build gate` fixture lever outside `gates/`, not the
exam, confirmed by every prior pass on this tree. `6b16defe1` (builder b63) caused two already-accepted
gates (`G-CODEap`/`G-CODEaq`) to regress RED and explicitly named the regression in its own report
rather than patching `gates/` itself — the correct behaviour, verified by reading `REPORT-CODE-b63.md`
directly, not assumed from the commit message.

### 2. Mutant rule / definition of done — HOLDS; three gate pairs fully evidenced, four correctly tracked as still owed

**Evidenced with an independently-verified red mutant, individually, in the foreground:**
`G-CODEan`/`G-CODEao` (D-15/D-C6, three mutants, `REVIEW-CODE-r60.md` via `49be3444d`); `G-CODEap`/
`G-CODEaq` (D-16/D-C7, four mutants, `REVIEW-CODE-r62.md` via `9c898b03a`); `G-CODEat`/`G-CODEau`/
`G-CODEav` (D-17/D-C9, four mutants including one caught-and-fixed bad mutant, `REVIEW-CODE-r65.md` via
`211a6206f`).

**Built GREEN, correctly reported as GREEN (never as DONE/ACCEPTED), mutant pass genuinely still owed —
checked directly against `gates/code/CONTRACT.md`'s own change log, not inferred:** `G-CODEar`/`G-CODEas`
(D-18/D-C8, built `b73a39e11`; `grep` for either name anywhere in `CONTRACT.md` after that round's own
amendment entry returns nothing — no mutant has been written); `G-CODEaw`/`G-CODEax` (D-19/D-C10, built
`bf8b3a443`; same check, same result); `G-CODEay` (D-20/D-C11 item 1, built `8e871b719`; same check, same
result); `G-CEVAL-g` (D-C11 item 2, built `8965f9c6a`, the range's own HEAD commit — `REPORT-CODE-b70.md`
states plainly "`G-CEVAL-g`... is green," the builder's own observation, not a reviewer acceptance claim).
`G-CEVAL-h` was authored as a frozen **control** (`REVIEW-CODE-r71.md`), not a fix-verifying gate — it was
never "accepted" in the normal sense and should not be read as evidence that D-C11 item 3's named defect
was fixed (see finding `24CODE-P53` below). None of these seven items is claimed DONE anywhere this pass
found; `OPEN-FINDINGS.md`'s own rows for `24CODE-P41`/`P48`/`P50` all stay correctly OPEN through this
range. **This is the definition of done working as designed under real time pressure** — four gate pairs
sitting GREEN-but-unaccepted across several rounds, and nobody shortened the sequence to call them done.

**Re-anchor events, both independently verified:** `af5a214a5` (round r68, 5 mutants) and `e76116e36`
(round r70, 4 mutants, 2 of them re-rotted a second time by the very commits — `b67`/`b68`, D-18/D-20 —
this range landed). `75fc98d68`'s own closure of `24CODE-P49` records `g-codeai`'s flagged flakiness
measured 5/5 consecutive RED (the `24CODE-P39` discipline) and a fresh `--verify-applies gates/code`
reporting all 73 recorded mutants apply, 0 rot — independently consistent with `gates/code/CONTRACT.md`'s
own round-35 entry.

### 3. ADDENDUM §0 safety rails — HOLD operationally; one internal contradiction found, unflagged since 2026-10-13

Dirty-tree pre-flight: every reviewer round invoking `mutants.sh` in range documents
`git status --porcelain -- gates cmd services api core scripts superConductor` before/after (e.g. r60,
r65, r70). No dirty-tree-over-apply incident in range. "Never left running": no `temp-mutant` or
`exam-worktree-active` string anywhere in range's commit messages or REPORT/REVIEW files; `REPORT-CODE-
b66.md` (outside this range but read for context) shows the tree correctly handling a near-miss left by
an *earlier* session rather than running anything itself.

**Found this pass, reading the ADDENDUM cold before any round's prose, per this role's own method:**
`ops/conductor/ADDENDUM.md` §0 carries two directly contradictory rules over the same case. Commit
`81e720907` (2026-10-13 01:16:59) hands the full `gates/code` sweep to the operator's hand and states
"**Do NOT run** `mutants.sh --apply-live`, `--apply-all` or `--verify-applies` over `gates/code`" for the
reviewer lane, unqualified. Commit `fd9954a5b` (2026-10-13 12:17:16, filing `24CODE-P29`) — eleven hours
*later, same day* — adds "every round that follows a builder commit touching `cmd/`, `services/`, `api/`
or `core/`, **run** `sh scripts/mutants.sh --verify-applies gates/code`," and `24CODE-P29`'s own
`OPEN-FINDINGS.md` row (CLOSED) names this as deliberately landing in the ADDENDUM. Both sentences are
present verbatim at HEAD; neither qualifies or supersedes the other in text. In practice every reviewer
round in this audited range that actually invoked `--verify-applies gates/code` (`r70`/`d03a13702`, per
direct check) resolved it by following `24CODE-P29` and citing it by name — no incident resulted, and
skipping that check is the exact mechanism that let mutant rot reach the operator's hand's sweep twice
before (`24CODE-P29` itself, then `24CODE-P38`) — so the ambiguity is real but latent, not yet the cause
of a breach. No prior `AUDIT-CONFORM-*-CODE.md` file mentions `24CODE-P29` or this contradiction (checked
by grep across all of them). **Filed as `24CODE-P52`, MED — see below.**

### 4. Decision-protocol discipline — HOLDS, and the range's own `24CODE-P45` incident is genuinely repaired

Every `D-C` item touched in range (`D-C5` through `D-C11`, plus the `D-C12`-filed-then-retracted episode
for `24CODE-P51`) was filed by one lane/mechanism and ruled by a different one; no self-ruling found. All
`OPERATOR HAND` commits in range carry the genuine `Claude Fable 5.1` + `Claude-Session` signature in the
commit body (verified via `git show --format=full -s` on each) — none is a conductor lane self-labelling.
D-C7, D-C9 and D-C11 were self-discovered and ruled by the operator's session hand in the same commit
(no separate filer commit); every one of those rulings carries an explicit "Reserved-set check" paragraph
and is labelled `delegated`, consistent with this delegation's own convention that an operator-hand act is
itself made under delegation, not an exemption from it.

`24CODE-P45` (filed by prover pass 16, `85840d182`) found that commit `e5de45ba3` had asserted D-C5/D-C6
"landed" in `DECISIONS-LOG.md` when a concurrent `guard-bash.sh` hook had actually reverted that write.
**Independently reproduced this pass:** `ops/conductor/DECISIONS-LOG.md` at HEAD does carry full ruling
text for D-C5 through D-C11 (direct `grep`/`sed` against the file, not trusted from any commit message),
and `OPEN-FINDINGS.md`'s own `24CODE-P45` row (CLOSED 2026-10-14 12:53) matches — the re-landing commit
(`e74aaddbe`) is a genuine repair, not a repeated false claim.

### 5. Ledger honesty — a seventh and eighth instance of the named pattern, graded differently from each other

See findings `24CODE-P53` (LOW) below for the live one found this pass. Checked and found accurate, not
stale: `24CODE-P43` (closed, and its own row candidly names its own leftover sentence as stale — the kind
of self-correction this pattern is supposed to produce), `24CODE-P44` (correctly OPEN pending the LIVE
session even though its gate pair is DONE), `24CODE-P46`/`P47`/`P48` (same shape, correctly OPEN), `P49`
(CLOSED, and its own closure text is the most careful row in the range — it narrates its own re-rot rather
than hiding it), `P51` (OPEN, correctly declines to claim the fold into D-C10 has produced code yet —
independently confirmed: `grep -n "null"` against `gates/code/g_code_aw_ax_test.go` returns nothing).

### 6. Invariant / design-property completeness — C11's two sub-clauses are both wired to the real production path

Traced D-C6/D-15 (window + reasoning level) and D-C7/D-16 (native tool-calling) against C11's full text,
specifically checking — because `24CODE-P44` itself was found exactly this way — whether either lands only
in a struct nobody calls. `services/inference/ollama_code.go` is the Code-bound provider
(`NewOllamaCodeProvider`, D-16): its `codeChatRequest` carries `ReasoningEffort`/`Options.NumCtx` (reusing
`ollama.go`'s own `reasoningEffort`/`turnContextWindow` constants, D-15) **and** `Tools`/`ToolChoice`
(D-16's native tool-calling, never `response_format`). `cmd/scd/code_prod.go:69` wires this exact factory
into the real `/v1/code/task` path (`grep -rn "NewOllamaCodeProvider"` outside `_test.go` shows only
`code_gate.go` (fixture lever) and `code_prod.go` (production) as callers). Both sub-clauses of C11 are
genuinely gated (`G-CODEan`/`G-CODEao`/`G-CODEap`/`G-CODEaq`, all four mutant-verified RED) and genuinely
wired — C11 is not closed as a finding only because its own named acceptance step, one LIVE session, has
not run, which `24CODE-P44`'s own row states accurately.

## Findings filed

### `24CODE-P52` (MED, process/instruction-integrity — the loop's own ADDENDUM contradicts itself on a safety rail)

**Summary:** `ops/conductor/ADDENDUM.md` §0 carries, verbatim and unreconciled since 2026-10-13, both an
unqualified "Do NOT run... `--verify-applies`... over `gates/code`" instruction for the reviewer lane
(`81e720907`, 01:16) and a later same-day instruction requiring exactly that invocation every round after
a product commit (`fd9954a5b`, 12:17, `24CODE-P29`). See Verdict 3 above for full detail.

**Failure scenario this names:** a fresh reviewer-lane session reads the ADDENDUM cold, meets the
unqualified "Do NOT run" sentence first, and skips the per-round `--verify-applies gates/code` check —
exactly the omission that has already let mutant rot reach the operator's hand's sweep twice (`24CODE-P29`,
`24CODE-P38`) before this range's own `24CODE-P49` made it a third time. No incident has resulted yet
because every round that actually hit this chose the `24CODE-P29` reading, but the choice was never made
unambiguous in the text itself, and the pattern of "a later session reads the earlier sentence literally"
is this project's own named disease (`docs/04`, antipattern #10, "the rule was green over its own defeat").

**Status: OPEN** — not from a gate; reopenable or re-gradable at the operator's word. `ADDENDUM.md` is
reserved-set (ADDENDUM §2); this role may not edit it. Routed to whoever next holds the operator's hand
or a genuine adjudicator session: reconcile the two sentences, e.g. by narrowing the 01:16 "Do NOT run"
clause to `--apply-live`/`--apply-all` only (the two that actually caused the three named lost-sweep
incidents) and leaving `--verify-applies` explicitly to `24CODE-P29`'s per-round rule.

### `24CODE-P53` (LOW, ledger honesty — eighth instance of the named pattern, no realized harm this time)

**Summary:** `OPEN-FINDINGS.md`'s `24CODE-P50` row, unedited since the operator's hand filed it
2026-10-14 19:51, still frames all three `D-C11` items as ahead of the reviewer, but in this same audited
range item (1) (`G-CODEay`) and item (2) (`G-CEVAL-g`) were both gated and built, and item (3)'s own
ruling-text mechanism (a `provision-loadout.sh` digest bug) was measured by `REVIEW-CODE-r71.md` and found
not to reproduce against a synthetic multi-layer fixture — `G-CEVAL-h` was written as a frozen control for
the already-correct script-vs-verifier agreement, not a fix-verifying gate, and the real
script-vs-live-Ollama-daemon comparison is now a named HOLE pointed at whoever has real-box access. See
Verdict 5 and the row itself for full detail.

**Failure scenario this names:** identical in shape to the seven prior instances this role has filed
(`24CODE-P2`, `P6`, `P10`, `P13`, `P17`, `P26`, `P43`) — a reader of `OPEN-FINDINGS.md` alone would believe
two-thirds of D-C11's gate/build work remains and would not learn that item (3)'s stated mechanism was
narrowed. Graded LOW rather than MED (unlike `P43`, the prior instance) because nothing here is closed
prematurely and no closed-but-wrong claim exists — only the "next steps" framing is stale, and the row's
own "OPEN" status is still correct since no mutant pass exists yet for either `G-CODEay` or `G-CEVAL-g`.

**Status: OPEN** — routed to the reviewer lane, the row's own lane, same precedent `24CODE-P13`/`P16`/
`P26`/`P43` set for fixing a stale row on sight. Not from a gate; reopenable or re-gradable at the
operator's word.

## What this pass found, named plainly

Separation of powers holds, 13/13. The mutant rule held exactly as designed under real schedule pressure:
four gate pairs sit built-GREEN-but-unaccepted across several rounds in this range, and every report that
touches them says so plainly rather than rounding up to DONE — the discipline this project's whole method
exists to produce. C11's two sub-clauses (explicit context window + pinned reasoning level, and native
tool-calling) are both gated with independently-verified red mutants and both genuinely wired into the
real production `/v1/code/task` path, not a dead struct — the exact failure shape `24CODE-P44` itself was
found by tracing a fix against a property's whole text rather than the clause it touched, re-checked here
and found to hold. The range's own `24CODE-P45` ledger-truncation incident is genuinely repaired, not just
re-labelled. Decision-protocol discipline holds through a range with unusually many self-discovered,
same-commit operator-hand rulings (D-C7, D-C9, D-C11) — correctly labelled `delegated` in every case, with
reserved-set checks stated explicitly. The one finding with real teeth this pass is `24CODE-P52`: the
loop's own governing instructions have contradicted themselves, unflagged, for two days, on exactly the
rail that has already failed twice before — latent, not yet realized, but the kind of gap this role exists
to price before it is. `24CODE-P53` is the eighth instance of a now very well-characterized ledger-drift
shape, graded LOW because this time the drift is in the "next steps" framing only, not in any closed-or-not
claim. No `docs/00` §3 invariant was relaxed, no gate was laundered, and no `delegated` label was
misapplied anywhere in this range.
