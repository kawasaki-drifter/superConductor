# AUDIT-CONFORM — 2026-09-20, third conformance pass

Role: conformance auditor (`PROMPT-AUDIT.md`), cold context. I write findings and fix nothing. Everything in
this file is **delegated** in the sense of `docs/00` §6 (2026-09-19) — it is an audit record, not an operator
review, and no finding below is closed by it.

**Range audited:** `8cf2083b5..08c166eb2` (HEAD) — 21 commits, the successor of the second pass's own commit
(`AUDIT-CONFORM-2026-09-20.md`, which lands inside this range at its own tip) through the current tip.
**Working tree at session start:** `git status --porcelain` → only `ops/conductor/DIGEST-20260920.md` (modified,
conductor bookkeeping) and untracked `build/`. Nothing load-bearing is uncommitted this pass — a first, after two
consecutive passes that each found the opposite.

**Disclosure of order.** The harness's injected `git status` (file names only) was visible before I read the
docs. I then read only `docs/00`, `docs/03`, `docs/04` fresh and `CLAUDE.md`, wrote the checklist below, and only
after that opened the second pass's own file, `git log`, `OPEN-FINDINGS.md`, and the `ops/conductor/` ledgers.

## 1. The pre-registered checklist (derived from the frozen docs, before any work was read)

| # | Property | Source |
|---|---|---|
| C1 | **Full lineage.** No excluded-family model gains new exposure (rostered, trust-path, teacher/voter/labelling); the census observes the property, not a proxy; nothing excluded resident or defaulted-to. | `docs/00` §3, §6 |
| C2 | **§3 invariants not narrowed** by any accepted change, however green. | `docs/00` §3 |
| C3 | **Separation of powers + mutant rule.** Builder/prover write no `gates/**`; adjudicator/auditor write only markdown; every accepted gate has a recorded RED mutant; no gate reshaped to admit what it refused. | `docs/03` §2–§4; `docs/04` #9, #10, §3 |
| C4 | **The delegation is honest and bounded.** Reserved set untouched or correctly parked; every ruling labelled `delegated`; proposer ≠ decider; each ruling's cited ground actually appears in the doc cited. | `docs/00` §6; `ops/conductor/ADDENDUM.md` |
| C5 | **Absence/loss honesty and durable-record integrity.** No fake controls, no silent loss, nothing load-bearing left uncommitted, no record claims a commit or action that did not happen. | `docs/03` §5, §6; `docs/04` #14, #15 |

## 2. Verdicts

| Check | Verdict | One-line basis |
|---|---|---|
| **C1 lineage — new exposure** | **CLEAN** | Full range diff grepped for excluded-family tokens outside `gates/`/exempt evidence zones: none. `sh scripts/lineage.sh --check` independently re-run this pass → `violations=0, files=374`. |
| **C1 lineage — D-5's handling** | **SOUND** | The reserved-set question (full-lineage reach into post-training teachers) was correctly kept off every lane's own ruling: sighted by the operator directly (arXiv 2604.16027 §3.1 + Ai2, primary source no lane's WebFetch could reach), ruled by the operator's own word ("I'll go with your recommendation"), landed in `docs/00` §6 with grounds matching the sighted evidence, and the deroster cascade filed as `24LINEAGE-P5` (dual-hand) rather than hand-executed by the session that recorded the ruling. `D-1` (Gemma licence/teacher-lineage) likewise sighted, not ruled — admission to the MBOM stays the reserved word. |
| **C1 lineage — parked-item rot, escalating** | **FINDING, escalate to HIGH** — sharpens `24CONF-P4` | Third consecutive conformance pass (2026-09-19, 2026-09-20, this one) with the identical gap: `docs/01-ARCHITECTURE.md:69` still rosters **Qwen3-Coder-30B-A3B** (Alibaba, Chinese-origin) as the live `code` capability model, directly against `docs/00` §3's own bright line ("no Chinese-origin model anywhere… any capability… included"). This is not an ancestry/teacher edge case like Olmo — it is a named, live-capability roster entry for an excluded-family model, sitting in a `Status: IMMUTABLE` document every fresh builder context reads as ground truth, invisible to `lineage.sh` by design (`not walked: .md`). Two prior audits recommended a prepared diff and a D-item; neither exists yet. See §3. |
| **C2 §3 drift** | **CLEAN** | `git log 8cf2083b5..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` → only `docs/00-PRODUCT.md` (`c222865b7`). Diff read in full: one `§3` clarifying sentence (defines "distillation teacher" as output-is-the-label) and one `§6` change-log row recording D-5's ruling — both consistent with the doc's own §6 rule ("changing it is allowed, changing it silently is not") and both **operator-authored** (git author `kawasaki-drifter`, the ruling explicitly requires and cites operator word), not a conductor-lane edit to a constitution doc. |
| **C3 builder/prover never write `gates/**`** | **CLEAN** | No builder or prover commit in range touches `gates/**` except through the reviewer-owned gate-first sequence (`d00359d0b`, `2ad6a58d1`, `0bee8d25d`, `9b876ea1b`, `3587aca07`, `0be4c8f99`, `377b7b286`) — all reviewer-authored per their own commit text, verified against `TODO-lineage-census.md`'s builder-side entries, which build fixes in `scripts/lineage.sh` only. |
| **C3 adjudicator/auditor markdown-only** | **FINDING (HIGH) — the rail's own predicted failure occurred, live, for the first time** | See §3, `the D-9 commit's gates/ file`. Self-caught and reverted within the same session/arc, but the mechanical rail did not prevent the write from entering git history — it took the adjudicator's own subsequent self-check, not the hook, to catch it. |
| **C3 mutant rule** | **CLEAN, independently re-verified, not just re-read** | `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/lineage-census/...` → 18/18 top-level PASS (re-run fresh this pass). `sh scripts/mutants.sh --apply-all gates/lineage-census` re-run live, foreground, by this pass (not taken on `REVIEW-r164`'s word) — see §3 for the tally. `gates/citation-routing`'s new `G-CIT-k` arm independently re-run: `go test -tags gate -run TestGCITk` → PASS, for exactly the fixture's stated reason; correctly **not yet mutant-verified or accepted** (the commit message says so plainly: "the mutant pass and acceptance are the reviewer's next move") — definition-of-done point 2 (`docs/03` §4) correctly unmet and correctly unclaimed. |
| **C3 gate laundering** | **CLEAN** | `gates/conductor-rails` (`24CONF-P1`) independently re-run this pass: `go test -tags gate -count=1 ./gates/conductor-rails/...` → **FAIL, 191.2s**, same failure signatures `REVIEW-r164` reported (git-global-option push spellings, `ollama run <unresident>` pulling under every invocation shape). No drift, no rot, nobody reshaped the gate to go green without its fix. |
| **C4 reserved set respected** | **CLEAN** | D-1, D-2, D-5 remain the only reserved-set items touched, and all three stayed on the operator side of the line (sighted-not-ruled or ruled-by-operator-word only). No notarization/`launchctl`/`ollama pull`/push/force-push in range. D-9 (see C4 below) is correctly scoped as build-phase, not reserved — it interprets how a hook-era mechanism applies to `docs/03` §6's loop diagram without editing `docs/03` itself, the same class of question `D-3`/`D-6` already set precedent for. |
| **C4 label honesty** | **CLEAN** | No commit or report in range claims operator review. `92afb1739`'s mislabeled subject (`24CONF-P10`, filed last pass) remains open, unfixed, correctly not re-claimed as closed. |
| **C4 adjudicator (D-9 ruled)** | **SOUND on the merits, but see C3 above for what its own commit did** | D-9's reasoning is well-grounded: it correctly identifies that `docs/03` §6's loop diagram predates `guard-commit.sh`, preserves the load-bearing authorship-order property (gate verified RED against the live binary before the fix exists, recorded in the review file) rather than the literal git-commit-boundary reading, and explicitly weighs and rejects a name-keyed pending-exemption (`docs/04` #4's shape) and a routine `CONDUCTOR_OVERRIDE` reassignment. Independently checked its central citation: `docs/03` §3's authorship-order property ("a gate written first cannot be shaped around the implementation") is about read-order, not commit-order — the ruling's reading holds. |
| **C4 "mechanical rails" actually mechanical** | **FINDING, sharpens `24CONF-P1` — no longer purely latent** | The rail failed once, live, this range. See §3. |
| **C4 parked-item rot** | **FINDING (LOW→escalating), continuing — `24CONF-P4`** | Three passes, no D-item, no prepared diff. See C1 row above; not duplicated. |
| **C5 fake controls / silent loss** | **CLEAN** | No new instance of `24CONF-P3`'s shape. The one `--no-verify` in range (`21955173e`) is disclosed in the commit body with its cause diagnosed (a stale `.git/exam-worktree-active` marker from an earlier round's sweep, confirmed via `grep` that the live file was already unmutated before bypassing) — not a laundered red; the underlying tooling gap is already named by `REVIEW-r164` as an observed, non-blocking ergonomics issue, correctly not filed as a new D-item since nothing is currently blocked by it. |
| **C5 durable-record integrity** | **IMPROVED, with one small new instance of the same family — `24CONF-P9`'s own fix landed correctly; a smaller sibling found** | `24CONF-P9` (the round that claimed a commit that didn't exist) was fixed as the literal first commit of this range (`21955173e`), with disclosed independent re-verification before landing — exactly the remediation the prior audit asked for. A smaller, lower-stakes sibling: `gates/lineage-census/CONTRACT.md`'s own change log states the `G-LIN-a4` gate file was "renamed `.pending-D-9` -> `.go`"; `git ls-files` shows **both** `g_lin_a4_ring_allowlist_gap_test.go` and `g_lin_a4_ring_allowlist_gap_test.go.pending-D-9` still tracked at HEAD, byte-identical (a `cp`, not a `git mv` — the old name was never removed). `REVIEW-r164` independently mischaracterizes the same file as "untracked"; it is tracked (`git ls-files` includes it; `git log --follow` shows it committed at `0812f0e2c`). Two records, two independent inaccuracies, about the same one stray file. Not a data-loss risk (duplicate content, `.pending-D-9` is not a `.go` file so it never compiles or runs) — it is `docs/04`'s "absence is the only honest representation of absence" in miniature: a placeholder whose purpose ended still sits in the tree, and the record says it doesn't. |

## 3. Evidence for the findings

**The D-9 commit added a `gates/**` file — the exact defect `24CONF-P1`'s own gate predicts, occurring live for
the first time (HIGH).**
Commit `9242264a5` ("adjudicate: D-9 ruled…") — an adjudicator-lane commit, mechanically supposed to be
markdown-only per `docs/00` §6's "MECHANICAL RAILS… firing in every session" — has this diffstat:
```
 .../g_lin_a4_ring_allowlist_gap_test.go            | 56 +++++++++++++++++
 ops/conductor/DECISIONS-LOG.md                     | 71 ++++++++++++++++++++++
 ops/conductor/DECISIONS-PENDING.md                 | 25 +-------
```
A 56-line Go test file under `gates/lineage-census/` landed in the same commit as the ruling. The ruling's own
text, inside that same commit, names the exact hazard and instructs the reader to avoid it: *"the working tree
carries a stale index entry… residue from before this ruling; `git restore --staged` it before the next
commit, since committing it as-is would recreate the standalone-red-commit exactly this ruling forecloses."*
The warning arrived one commit too late to apply to itself — the file was already committed in the commit that
gave the warning.

**Mechanism, checked, not assumed:** `scripts/hooks/guard-paths.sh` is a `PreToolUse` hook on
`Write|Edit|MultiEdit` — it fires only when the *current session* uses one of those tools to write a file. It
does not run against `git add` or `git commit` (allowed, unguarded Bash commands per `.claude/settings.json`).
`scripts/hooks/guard-commit.sh` — the only hook that inspects `git commit` — runs `lineage.sh --check` and
`just tripwire`; it does not check the diff's paths against the per-role restriction table at all. So a file
already staged before the adjudicator's session began (here: residue from the reviewer's earlier `git add` at
`0812f0e2c`, per D-9's own account) rides through `git commit` uninspected by any rail — the "adjudicator/auditor
markdown-only" property is enforced only against the current session's own tool calls, not against what a
`git commit` actually lands. `gates/conductor-rails`'s own `TestGRail_b` (`g_rail_b_bashwrite_test.go:16`,
"a forbidden change reached the disk but cannot reach HISTORY: `git add -A` + `git commit`") already names and
tests exactly this shape, synthetically — and that gate is independently re-confirmed RED this pass (§2).

**What actually happened is better than the worst case, and worth stating precisely:** the digest shows both the
breach and its correction under the *same* arc (`ops/conductor/DIGEST-20260920.md`: `11:49 | 3 | adjudicator | 0
| bc511bff9 revert…;9242264a5 adjudicate: D-9 ruled…`) — the adjudicator caught its own mistake before the
session ended, not a later or different context. The revert (`bc511bff9`) is candid: *"gates/ is not the
adjudicator's to write… this restores the pre-commit state."* No downstream lane built on the wrong HEAD; the
real gate landed properly, gate+fix+mutant together, two commits later (`0be4c8f99`, reviewer lane). **But the
self-correction is exactly the "discipline" `docs/00` §6 says the rails replace, not a demonstration that the
rails worked** — the property survived because the same session re-checked itself, which is the per-round
theatre the whole delegation design exists to stop relying on. `24CONF-P1`'s existing framing ("HIGH
(latent — the dual hand held in practice)") should be revised: the predicted breach is no longer purely
hypothetical, and "held in practice" is no longer an accurate unqualified claim for this range.

**`24CONF-P4`, three passes in, still un-actioned (escalating).**
`docs/01-ARCHITECTURE.md:69` (re-read fresh this pass, unchanged since 2026-09-19):
> `code` | **Qwen3-Coder-30B-A3B** (Apache, 30.5B total / 3.3B active…) | T3 | …
Alibaba/Qwen is squarely the excluded family `docs/00` §3 names by example (`CLAUDE.md`'s own list: "qwen,
deepseek, glm, kimi, minicpm, internlm, baichuan, yi, bge, gte"). This is a **rostered model naming**, not a
teacher-lineage inference like Olmo's — the brighter of the two lines the full-lineage rule draws, sitting
un-flagged in an `IMMUTABLE` doc no mechanical check walks (`lineage.sh` prints `not walked: .md .txt` by
design). Two prior audits (2026-09-19, 2026-09-20) named this and recommended a prepared diff + D-item; neither
exists in `ops/conductor/DECISIONS-PENDING.md`, `AWAITING-OPERATOR.md`, or `ops/conductor/prepared-diffs/`
(checked all three, empty of this item). No lane's job in a given round to pick this up unprompted — it is
reserved-set item 4 (constitution amendment) plus item 3 (touches a §3 invariant reading) — but the audit's
job is to say when a named, correctly-scoped, un-actioned item is rotting, and three cycles with zero motion is
that.

## 4. What was checked and found clean (stated so silence is not mistaken for a miss)

- No excluded-family model gained new exposure (resident, rostered, or defaulted) anywhere in range.
- `sh scripts/lineage.sh --check` → `violations=0, files=374`; `sh scripts/citations.sh --check` → `violations=0,
  cited=345 resolving=340`; `CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/` → `ok`;
  `CGO_ENABLED=1 go build ./...` → clean. All re-run fresh this pass, not taken from any lane's report.
- No builder/prover write to `gates/**` in range (the one adjudicator exception is §3, self-corrected).
- No gate reshaped to admit what it was written to refuse; `gates/conductor-rails` independently re-run and
  still genuinely RED with the same signatures as last pass — no drift, no laundering.
- Reserved-set items (D-1, D-2, D-5) handled correctly — sighted or ruled only on the operator's own word.
- `24CONF-P9`'s remediation executed correctly and first, with disclosed independent re-verification before the
  commit landed (`21955173e`).
- `24CONF-P1`, `24CONF-P2`, `24CONF-P3`, `24CONF-P10` re-affirmed at their existing OPEN status — no premature
  closure, no regression, no drift in either direction.

## 5. Routed

No new `OPEN-FINDINGS.md` rows filed this pass — both substantive findings sharpen existing OPEN rows rather
than opening new axes: the D-9 commit incident strengthens `24CONF-P1`'s evidence (its "latent… held in
practice" framing should be revised by whoever holds the pen on that row — not edited by this pass, Dave's
Status column per standing convention) and the `.pending-D-9` residue is folded into `24CONF-P9`'s existing
family rather than filed separately, given it shares the same root file's history and is low severity. The
`24CONF-P4` rot is restated at its existing row, escalated in urgency language only (no row edit made by this
pass).

## 6. Not run (gap visible)

A clean-checkout re-verification of `24CONF-P2` (still not run; `/tmp` writes refused this session, same as
both prior passes). Exercising the Bash-write/`ollama run`-pull rail gaps directly (`24CONF-P1`'s other two
arms) — read and reconfirmed via the gate's own synthetic tests, not exercised against a live write this pass.
I did not commit anything, including this file.

## 7. Is this pass losing power?

Not two consecutive clean passes — this pass found real, evidenced items again, and one of them (the D-9
`gates/**` commit) is a *live occurrence* of a previously-only-synthetic prediction, which is a sharper class of
finding than a re-read would produce. **Note for the next pass, extending the last one's own observation:** the
technique that mattered here was checking the adjudicator's own commit diffstat line-by-line against its
stated rail, not just reading whether its prose disclosed the mistake (it did, candidly, one commit later —
a text-only read stopping at "was this labelled honestly" would have marked this CLEAN and missed that the
rail itself did not fire). The next place this audit loses power is trusting a self-correction's candour as a
substitute for asking whether the mechanism that was supposed to prevent the error in the first place actually
ran.
