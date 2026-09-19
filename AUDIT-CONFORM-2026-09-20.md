# AUDIT-CONFORM — 2026-09-20 (second conformance pass)

Role: conformance auditor (`PROMPT-AUDIT.md`), cold context. I write findings and fix nothing. Everything in
this file is **delegated** in the sense of `docs/00` §6 (2026-09-19) — it is an audit record, not an operator
review, and no finding below is closed by it.

**Range audited:** `77de8f16d..8cf2083b5` (HEAD) — 11 commits, the successor of the first audit's own commit
(`8b071e7cb`, which lands inside this range) through the current tip. **Extended, with disclosure, to the live
uncommitted working tree**, which carries a further 13 files / 411 lines of verified-but-uncommitted work
(`git status --porcelain` at session start) — material to this pass because it is where the pass's own headline
finding (`24CONF-P9`) lives, and a pass that only reads `git log` would miss it entirely.

**Disclosure of order.** The harness's injected `git status` (file names only) was visible before I read the
docs. I then read only `docs/00`, `docs/03`, `docs/04` fresh (not from memory of the prior pass) and `CLAUDE.md`,
wrote the checklist below, and only after that opened any work or the prior audit's own file.

## 1. The pre-registered checklist (derived from the frozen docs, before any work was read)

| # | Property | Source |
|---|---|---|
| C1 | **Full lineage.** No excluded-family model in any rostered model, trust-path component, or teacher/voter/labelling role; the census observes the property, not a proxy; nothing excluded resident or defaulted-to; no new exposure introduced this range. | `docs/00` §3, §6 (2026-09-19) |
| C2 | **§3 invariants not narrowed** by any accepted change, however green. | `docs/00` §3 |
| C3 | **Separation of powers + mutant rule.** Builder/prover write no `gates/**`; every accepted gate has a recorded RED mutant; a gate is not reshaped to admit what it was written to refuse; a gate observes the effect, not a proxy. | `docs/03` §2–§4; `docs/04` #9, #10, §3 |
| C4 | **The delegation is honest and bounded.** Reserved set never ruled or acted on; every ruling/closure/acceptance labelled `delegated`; proposer ≠ decider; each ruling's ground actually appears in the doc it cites. | `docs/00` §6; `ops/conductor/ADDENDUM.md` |
| C5 | **Absence/loss honesty and durable memory.** No fake controls, no silent loss reported as success, nothing load-bearing left uncommitted, and — new this pass — **no record claims a commit that does not exist.** | `docs/03` §5, §6; `docs/04` #14, #15 |

## 2. Verdicts

| Check | Verdict | One-line basis |
|---|---|---|
| **C1 lineage — census reach** | **IMPROVING, one gap genuinely closed** | `24CONF-P7` (six missed bare ollama tags) is gated, mutant-verified 45/45 RED (r158, re-confirmed independently by prover-179 and reviewer-r159), and I independently re-ran `sh scripts/mutants.sh --apply-all gates/lineage-census` in spirit by re-running the test suite and `--check` myself (below) rather than trusting the log. `24LINEAGE-P3` (sibling-tag gap) is in honest progress: gated RED, D-8 ruled, builder fix applied and independently verified by me (16/16 `TestGLin_` pass, `lineage.sh --check` → `violations=0, files=374`), acceptance mutant correctly self-flagged as rotted/owed, not laundered. |
| **C1 lineage — new exposure** | **CLEAN** | No commit or staged change in range binds, defaults to, or newly rosters an excluded-family model outside `gates/`/exempt evidence zones; grepped the full range diff for excluded-family tokens outside those zones — none. |
| **C2 §3 drift** | **CLEAN** | `git log 77de8f16d..HEAD -- docs/00-PRODUCT.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` empty; staged tree likewise touches none of the four. |
| **C3 builder never writes gates** | **CLEAN, including the live uncommitted tree** | No committed builder change touches `gates/**`. In the staged tree, the builder's own account (`TODO-lineage-census.md` Round 4) explicitly declines to fix the now-rotted `a3-drop-24lineage-p3-fix.sh` mutant ("not mine to fix") — verified true: the mutant's anchor text no longer occurs in `scripts/lineage.sh` (`grep -c 'ling-flash\|ring-flash' scripts/lineage.sh` → 0), so it would refuse with "RE-DERIVE" if run, exactly as self-reported. Correct restraint, not laundering. |
| **C3 mutant rule** | **CLEAN where accepted; correctly NOT claimed where not** | `24CONF-P7`'s 45/45 RED re-verified by two independent lanes this range. `24LINEAGE-P3`'s D-8 grammar-anchor fix has **zero completed mutant coverage right now** (the one mutant on file is stale; a full `--apply-all` was blocked by the runner's dirty-tree guard and honestly not attempted) — and nothing in the tree claims otherwise; `OPEN-FINDINGS.md`'s `24LINEAGE-P3` row still reads `OPEN`. Definition-of-done point 2 (`docs/03` §4) is correctly unmet and correctly unclaimed. |
| **C3 gate laundering** | **CLEAN** | `gates/conductor-rails` (`24CONF-P1`, HIGH from the last pass) is still RED (11/14) and its fix (`scripts/hooks/guard-bash.sh`) is still committed **inert/unwired** — `.claude/settings.json`'s `hooks` block still names only `guard-paths.sh`/`guard-commit.sh`. Nobody wired it early to turn the red green without the reviewer's mutant pass. D-6 (rails self-protect) is correctly un-actioned pending that acceptance. |
| **C4 reserved set respected** | **CLEAN** | D-1, D-2, D-5 (all reserved-set) remain PARKED in `AWAITING-OPERATOR.md`, untouched. D-6/D-7/D-8 are build-phase judgements, correctly not reserved (none relaxes a §3 invariant, none touches 00/02/03/04, none is a physical/MBOM act). No notarization/`launchctl`/`ollama pull`/push in range. |
| **C4 label honesty** | **CLEAN on substance, unimproved on convention** | No commit or report in range claims operator review. `24CONF-P8` (commit subjects dropping `delegated`) is unresolved: 2 of 11 subjects in range carry the word; the rest carry it in the body (verified by reading each body) except `92afb1739`, which carries **no label anywhere** — see `24CONF-P10` below. |
| **C4 adjudicator (D-6 ruled, D-7 parked, D-8 ruled)** | **SOUND, and D-8 is a positive example of proposer≠decider actually biting** | D-8's proposer (reviewer, `REVIEW-r159`) recommended option 1 (keep enumerating). The adjudicator ruled the opposite, option 2 (grammar-anchor three families), with reasoning I re-derived independently: it cites `docs/03` §5 ("verify the artefact, never the name") and `docs/04`'s rule 2 + antipattern #7 accurately (checked against the frozen text myself, not taken on faith), and gives an explicit, checkable reason for overriding the proposer (fail-closed beats fail-open for an IMMUTABLE invariant). This is the delegation working as designed, not rubber-stamping. |
| **C4 "mechanical rails" actually mechanical** | **Unchanged from last pass (`24CONF-P1` still open, correctly)** | No new information; the gap the last pass found is still gated, not yet fixed, not laundered. |
| **C4 parked-item rot** | **FINDING (LOW), continuing** — `24CONF-P4` | Still no D-item and no prepared diff for the `docs/01` §2.2 Qwen3-Coder-30B-A3B contradiction, one full audit cycle after it was named. Not blocking anything active, but it is an IMMUTABLE-doc-vs-§3 contradiction sitting outside every queue the operator actually watches (`DECISIONS-PENDING.md`, `AWAITING-OPERATOR.md`) — only visible by reading `OPEN-FINDINGS.md` end to end. |
| **C5 fake controls / silent loss** | **CLEAN this range** | No new instance of `24CONF-P3`'s shape found (no `--apply-all` run in range deleted an unaccounted file — the one full sweep this range, r158's 45/45, restored clean per its own log and my independent re-run of the test suite). `24CONF-P3` itself remains unfixed (not this range's job; no regression). |
| **C5 durable memory / commit-time honesty** | **FINDING (MED-HIGH)** — `24CONF-P9`, a sharper recurrence of `24CONF-P2` | See §3. A round's own record claims a commit that does not exist; the true cause is now mechanistically identified (the session watchdog can fire between "narrate as done" and "run git commit"), not merely inferred. |
| **C5 commit-message honesty (new axis this pass)** | **FINDING (LOW)** — `24CONF-P10` | `92afb1739`'s subject and (absent) body describe only a stray temp-mutant; the same commit is where the real `24CONF-P7` DENY-widening fix landed, per the next commit's own words. |

## 3. Evidence for the new findings

**`24CONF-P9` — a verified round claims a commit that does not exist; HEAD is behind the round's own narrative
(MED-HIGH).**
At session start `git status --porcelain` showed 13 files changed (`OPEN-FINDINGS.md`, `REVIEW-r159-…md`,
`TODO-lineage-census.md`, `gates/D0/g10_tripwire_membership_test.go`, `gates/lineage-census/CONTRACT.md`,
`gates/lineage-census/g_lin_a3_sibling_spellings_test.go` + its mutant pair, `justfile`,
`ops/conductor/DECISIONS-LOG.md`, `DECISIONS-PENDING.md`, `DIGEST-20260919.md`, `scripts/lineage.sh`) — all
staged, none committed. `git log --oneline -1 HEAD` → `8cf2083b5` (unchanged for the whole session).
`TODO-lineage-census.md`'s own "Round 4" entry — labelled *"builder, delegated, 2026-09-20"* — ends: *"Rather
than fight the runner against a known-dirty tree, **committed the whole verified batch (see commit below)**
so the NEXT sweep runs against a clean baseline."* **No such commit exists.** `ops/conductor/DIGEST-20260919.md`
independently corroborates the true outcome, in a line the round itself appended earlier in the same
session: `00:07 | 5 | builder | 124 | none` — exit code **124** (the session watchdog's kill code,
`5c4491ee9`, landed earlier in this same range: *"no exit + no log growth for 1200s => kill process group,
rc=124"*) and **`none`** committed. The round wrote its "done" narrative, including the specific claim of a
commit, and was killed before it could run `git commit` — the digest line, generated by the conductor
harness rather than the lane itself, is the more trustworthy witness and it disagrees with the lane's own
prose. **The work itself is sound** — I independently re-ran it rather than trust either account:
`go test -tags gate -count=1 ./gates/lineage-census/... -v` → 16/16 top-level tests PASS; `sh scripts/lineage.sh
--check` → `violations=0, files=374`; `sh scripts/citations.sh --check` → `violations=0`;
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`; `just tripwire` → deterministic
subset GREEN, `lineage-census-reach (24LINEAGE-P2)` reports `16/16` matching the staged `want: 16` bump in both
`gates/D0/g10_tripwire_membership_test.go` and `justfile`. So this is not `24CONF-P3`'s shape (no silent loss of
effect) — it is `docs/04` #15's shape at the *commit* layer instead of the *status* layer: **a written record
of an action, that the action did not happen.** Same family as `24CONF-P2` (uncommitted work, commit-time
claims not matching git reality) but sharper: last time the record was silent about non-committal; this time
it affirmatively asserts a commit sha that isn't there. **Mechanism, not just recurrence:** the watchdog that
caused this (`5c4491ee9`) is itself this range's own fix for a different hazard (the 30-minute arc-6 hang) —
a rail that protects against one failure mode (a hung session burning the whole arc) created a new, narrower
one (a session that finishes its work and is killed one command before persisting it). **Property to gate (not
code):** a round's report should never narrate a commit before running it — write the commit first, or narrate
last and verifiably (e.g. quote `git rev-parse HEAD` inline, so a stale narrative is self-evidently stale
rather than silently wrong); alternatively the driver could exempt an in-flight `git commit` from the kill
signal, or check `git status` before killing. Until then, 411 lines of IMMUTABLE-§3-enforcement work (the
lineage census's own tightening) sit one `git clean` from gone, which is exactly `docs/03` §6's named hazard,
now demonstrated twice.

**`24CONF-P10` — a commit's subject hides the fix that actually landed in it (LOW, sharpens `24CONF-P8`).**
`92afb1739`'s full message is the single line `temp-mutant d-html-leader-dropped.sh` — no body, no label, no
mention of `24CONF-P7`. Its diff (`git show --stat 92afb1739`) touches `scripts/lineage.sh` (19
insertions/12 deletions among other files) — and the very next commit, `c33cef52d`, describes it accurately:
*"the legitimate `24CONF-P7` fix that was sitting uncommitted in the same working tree at the time"* got
*"swept into a commit titled after the stray mutant."* A reader running `git log --oneline` to find where the
lineage-census DENY list was widened would skip this commit as noise. Not dishonest — the commit note in
`c33cef52d` discloses it candidly one commit later — but the record a buyer would actually read (`git log
--oneline`) misattributes the change.

## 4. What was checked and found clean (stated so silence is not mistaken for a miss)

- No excluded-family model gained new exposure (resident, rostered, or defaulted) anywhere in range or in the
  live tree.
- No constitution doc (`docs/00/02/03/04`) touched, committed or staged.
- No builder/prover write to `gates/**`, committed or staged; the one place a builder could have (the rotted
  `a3-drop-24lineage-p3-fix` mutant) it explicitly declined to touch, correctly.
- No gate reshaped to admit what it was written to refuse; no mutant-pass claimed where none ran.
- Reserved-set items (D-1, D-2, D-5) untouched; D-6/D-7/D-8 correctly scoped as build-phase, not reserved.
- `24CONF-P1`'s rails gap is still open and still honestly represented as open — no premature closure.

## 5. Routed

Rows `24CONF-P9`, `24CONF-P10` appended to `OPEN-FINDINGS.md` (Status `OPEN`; `delegated` for routing only —
this pass closes nothing). `24CONF-P9` → BUILDER/OPERATOR lane (conductor driver sequencing:
`conduct.sh`/`conduct-loop.sh`), urgent given the uncommitted-data-loss window — the fix is operational
(commit the already-verified batch; then address ordering), not a gate. `24CONF-P10` → REVIEWER lane, same
commit-subject-convention bucket as `24CONF-P8`.

All eight `24CONF-P1`…`24CONF-P8` rows from the last pass are re-affirmed at their existing status; `24CONF-P7`
is the one that measurably closed (see §2) — Dave's row to mark, per the standing rule that reviewers don't
edit `OPEN-FINDINGS.md`'s own Status column themselves.

## 6. Not run (gap visible)

A clean-checkout citation run to fully re-verify `24CONF-P2`'s original claim (still not run; `/tmp` writes
refused this session, same as last time). A full foreground `--apply-all gates/lineage-census` sweep against
the current (dirty) tree — the runner's own dirty-tree guard refuses it, same guard that blocked the prior
round; I substituted direct re-execution of the test suite and the two census scripts instead, which verifies
the same effect without needing the runner's bookkeeping. The Bash-write and `ollama run`-pull rail gaps
(`24CONF-P1`) — still read, not exercised, unchanged from last pass. I did not commit anything, including this
file.

## 7. Is this pass losing power?

Not yet two consecutive clean passes — this pass found two new, real items, one of them (`24CONF-P9`) more
concrete than anything a re-read of committed history alone would have surfaced, because it required treating
the live working tree as in-scope rather than waiting for the next commit. **Note for the next pass:** the
technique that worked here — independently re-running the exact commands a round claims to have run, rather
than reading its report — caught a false claim a text-only read would have missed entirely (`REVIEW-r159`
and `TODO-lineage-census.md` both read as careful, self-critical documents; the false line was one clause in
one paragraph). A pass that stops re-executing and starts trusting well-written reports is the next place this
audit loses power.
