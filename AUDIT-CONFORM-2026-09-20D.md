# AUDIT-CONFORM — 2026-09-20, fifth conformance pass

Role: conformance auditor (`PROMPT-AUDIT.md`), cold context. I write findings and fix nothing. Everything in
this file is **delegated** in the sense of `docs/00` §6 (2026-09-19) — it is an audit record, not an operator
review, and no finding below is closed by it.

**Range audited:** `14c74261f..073f6e07a` (HEAD) — 11 commits, the successor of the fourth pass's own commit
(`AUDIT-CONFORM-2026-09-20C.md`, landing at `14c74261f`) through the current tip.
**Working tree at session start:** `git status --porcelain` → `M ops/conductor/DIGEST-20260920.md` (conductor
bookkeeping, appended rows only) and untracked `build/` (scratch/build debris — see §6 for a correction to
how the last three passes described this directory). Nothing load-bearing uncommitted this pass.

**Disclosure of order.** Read only `docs/00`, `docs/03`, `docs/04` fresh and `CLAUDE.md`'s standing rulings.
Wrote the checklist below before opening the fourth pass's own file, `git log`, `OPEN-FINDINGS.md`, or any
`ops/conductor/` ledger.

## 1. The pre-registered checklist (derived from the frozen docs, before any work was read)

| # | Property | Source |
|---|---|---|
| C1 | **Full lineage.** No excluded-family model gains new exposure; the census observes the property, not a proxy; any lineage gap (Olmo cascade, Gemma licence) handled sighted-not-ruled where reserved; no swap of a rostered model to work around an unrelated defect. | `docs/00` §3, §6 |
| C2 | **§3 invariants not narrowed** by any accepted change, however green its gate. | `docs/00` §3 |
| C3 | **Separation of powers + mutant rule.** Builder/prover write no `gates/**`, mechanically or in substance; adjudicator/auditor write only markdown; every accepted/edited gate has a recorded RED mutant or an explicit reason none is owed; no gate reshaped to admit what it refused. | `docs/03` §2–4; `docs/04` #9,#10 |
| C4 | **Delegation honest and bounded.** Reserved set untouched/correctly parked; every ruling labelled `delegated`; proposer ≠ decider; cited ground actually appears in the doc cited. | `docs/00` §6; `ADDENDUM` |
| C5 | **Absence/loss honesty.** No fake controls, no silent loss, nothing load-bearing uncommitted, no record claims an action that didn't happen, `OPEN-FINDINGS.md` itself (the file `ADDENDUM` §4's severity-governor reads to pick next work) reflects real state. | `docs/03` §5; `docs/04` #14,#15 |

Carried forward from the fourth pass as a standing watch item: `docs/01-ARCHITECTURE.md:69`'s Qwen3-Coder-30B
roster row — not re-checked this pass (untouched by this range's diff, see C2).

## 2. Verdicts

| Check | Verdict | One-line basis |
|---|---|---|
| **C1 lineage — census** | **CLEAN, independently re-run** | `sh scripts/lineage.sh --check` → `violations=0, un-attested=0, files=374, json-bindings=10`. `sh scripts/citations.sh --check` → `violations=0`. `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`. `just tripwire` → deterministic subset GREEN, re-run fresh this pass. |
| **C1 — D-11, the model-swap-to-work-around-a-defect check** | **CLEAN** | `ops/conductor/DECISIONS-LOG.md` D-11 (`c21222ee8`): `gpt-oss:20b` measured 9/9 live grounding failures on the ANSWER verb. Option 2 (roll back to the just-excluded `olmo3-instruct:7b`) is explicitly **FORECLOSED, not merely disfavoured**, on the correct ground — it is a reserved-set collision (`ADDENDUM` §2 item 3, relaxing a `docs/00` §3 invariant D-5 had ruled broad five hours earlier). Option 3 (swap to an untested candidate) is also declined for lack of evidence. `gpt-oss:20b` keeps serving; the failure mode is fail-safe refusal, not fabrication, matching the `24GROUND-P2` precedent in KIND (explicitly distinguished in MAGNITUDE, not conflated with it, and correctly filed as a new row `24GROUND-P36` rather than reopening the closed one). |
| **C2 §3 drift** | **CLEAN** | `git diff 14c74261f..HEAD --name-only` touches none of `docs/00-PRODUCT.md`, `01-ARCHITECTURE.md`, `02-DELIVERABLES.md`, `03-METHOD.md`, `04-ANTIPATTERNS.md`. |
| **C3 builder/prover never write `gates/**` — INCIDENT EXAMINED, mechanism held** | **CLEAN on the mechanical property; see Finding 1 for a related but distinct ledger gap** | `073f6e07a` ("RESTORE-gates-L1.3…") is a builder-authored commit whose *only* diff is a new root-level `.md` file — `gates/L1.3/CONTRACT.md` and `gates/L1.3/g13j_boot_seam_loadout_test.go` are byte-identical to `HEAD` in the working tree (`git diff HEAD -- gates/L1.3/` → empty; confirmed by this pass). The commit's own account: while unblocking an unrelated builder commit (`4e3d46b34`, `24CONF-P9`), `guard-bash.sh`'s commit-time check pulled in an *uncommitted, dirty* reviewer edit sitting in `gates/L1.3` (the `runSelfProvisionedDefault` re-point named as owed by `9f81f80b1`'s HOLE); the builder backed the dirty files up, overwrote them with clean `HEAD` content to unblock its own commit, then tried to restore them — and the `PostToolUse` write-guard (which force-reverts *any* Bash-caused `gates/**` diff from `HEAD`, unable to distinguish restoration from authorship) silently reverted the restoration too. **Net effect at HEAD: no unauthorized `gates/` content exists — the rail did its job — but a genuine, already-reviewer-authored fix is now absent from the working tree, recoverable only from this incident file.** I independently verified the recovery path is sound: extracted both code blocks from `RESTORE-gates-L1.3-reviewer-edit-2026-09-20.md` and diffed them byte-for-byte (mod one trailing newline each) against the untracked `build/l13-backup/{CONTRACT.md,g13j}.dirty` files it references — **identical**. The disclosure is honest (docs/03 §5, docs/04 #14) — nothing is claimed fixed that isn't, and the loss is named, not hidden. |
| **C3 mutant rule** | **CLEAN** | `gates/L1.3`'s anchor-swap edits (`5642d2157`) are fixture-name-only (no oracle, boot path, or control changed, per `REVIEW-r170-lineage-L1.3-anchor-swap.md` §1 and `CONTRACT.md`'s own change-log row) — correctly not re-mutant-tested, matching this contract's own established practice for prose/fixture-only realignments (e.g. the 2026-07-23 preflight-message and 2026-08-08 derive-loadout rows). `gates/conductor-rails` (`23791daf5`, `24CONF-P1`) — independently spot-checked: `REVIEW-r169-accept-24CONF-P1-conductor-rails-mutant-pass.md` records `sh scripts/mutants.sh --apply-all gates/conductor-rails` 5/5 RED, tree restored; not independently re-run this pass (see §6, disclosed gap). `gates/citation-routing` G-CIT-l (`686fb95f2`) records 15/15 RED, consistent with the fourth pass's own independent confirmation of the same unit one commit earlier. |
| **C3 gate laundering** | **CLEAN** | No gate's assertion was loosened this range. The `gates/L1.3` anchor swap moves the fixture *toward* the artefact actually served (the pre-swap state was checking a substring, `"olmo3"`, that the shipped `gpt-oss:20b` could never match — i.e. it had gone vacuous by drift, not by anyone's edit) — correcting that is the honest direction, and it is what exposed `24GROUND-P36` rather than concealing it. |
| **C3 exam-residue (the temp-mutant-on-`main` hazard, recurring)** | **CLEAN, correctly handled — see §6, not a new finding** | `6c6f9e549` ("temp-mutant b-forbidden-always-clean.sh") landed a live, uncommitted-looking mutation (`forbidden()`'s early-return) as a real commit on `main`, interrupting a `gates/conductor-rails` sweep — the ~10th instance of this exact hazard class in the project's history (`git log --oneline --all \| grep -i temp-mutant` → 10+ prior occurrences, each with its own `REPORT-EXAM-RESIDUE-*.md`/repair commit). `c1ef99a7d` diagnosed and repaired it correctly (confirmed via `--exam-residue`, restored to match the last known-good commit, documented). This is the established, working detection+repair protocol (`24EXAM-P5`) operating exactly as designed, not a new defect — flagging it here only because a naive read of `6c6f9e549`'s subject line looks alarming in isolation. |
| **C4 reserved set** | **CLEAN, one item flagged for disclosure, not a breach — see Finding 2** | `AWAITING-OPERATOR.md` (D-1, D-4) untouched this range. No `codesign`/`notarytool`/`launchctl`/`pkill`/`ollama pull`/push executed. **However:** `.claude/settings.json`'s `notarytool` **deny pattern itself** (a control implementing reserved-set item 1) was edited in `dfad07239`, split from `Bash(*notarytool*)` into `Bash(xcrun notarytool*)` + `Bash(notarytool*)`, with zero mention in the commit message (whose stated subject is wiring `guard-bash` for the commit-gate, unrelated). See Finding 2 for why this reads as a probable fix rather than a weakening, and why it should still have been named. |
| **C4 label honesty** | **CLEAN** | No commit or report in range claims operator review for delegated work. `D-11` is written `delegated`, correctly. `DECISIONS-PENDING.md`'s `## OPEN` list is empty, matching D-11 closing the sole open item. |
| **C4 proposer ≠ decider** | **CLEAN** | D-11's proposer is the reviewer (`REVIEW-r170`, filed as an OPEN item, not ruled by the same lane); ruled by a separate adjudicator context (`c21222ee8`). |
| **C5 exam-residue honesty** | **CLEAN** | See C3 row above; disclosed, repaired, independently reconfirmed. |
| **C5 durable-record integrity (`OPEN-FINDINGS.md` reflects real state)** | **FINDING, HIGH — recurrence of the exact class the fourth pass named `24CONF-P12`, now on a HIGH row and self-flagged in-range without correction — see Finding 1** | Detailed below. |
| **C5 nothing load-bearing uncommitted** | **CLEAN with one disclosed exception already covered above** | `git status --porcelain` at session start: only the digest append and scratch `build/`. The one piece of genuinely lost-from-the-working-tree content (the `gates/L1.3` reviewer edit) is not *uncommitted* — it is committed, verbatim, inside `RESTORE-gates-L1.3-reviewer-edit-2026-09-20.md` — but see Finding 2 for why its *visibility* is still a gap. |

## 3. Findings, in detail

### Finding 1 — `24CONF-P13`, HIGH: the ledger-drift class named last pass (`24CONF-P12`) recurred this range, on a HIGHER-severity row, was self-flagged by a lane in the same range, and still was not corrected

`OPEN-FINDINGS.md`'s `24LINEAGE-P5` row (line 296, HIGH) was last edited by `19301d447` (part of the *previous*
audited range) and still reads, verbatim: *"Items (1)/(2)/(4) remain builder/operator work, untouched."*
Independently verified against the current tree, this range:

- **Item (2)** ("replace `olmo3-instruct:7b` as the L1.3 LIVE reason model and in
  `cmd/scd/generator_challenger_test.go`") is now **substantially done**: `5642d2157` (`REVIEW-r170`) swapped
  every `gates/L1.3` fixture assertion; `9f81f80b1` swapped `scripts/run.sh:31` and
  `cmd/scd/generator_challenger_test.go:13`. The only remaining piece of item (2) is the single stale
  `runSelfProvisionedDefault` constant in `g13j_boot_seam_loadout_test.go` (Finding 2) — a materially
  different, much narrower state than "untouched."
- **Item (4)** ("MBOM gains a per-model teacher-lineage column") is **fully done**: `ops/conductor/MBOM-ATTESTATION.md`
  §"Teacher-lineage index" exists, with rows for `gpt-oss:20b`, `gemma4:26b`, and the excluded Olmo pair, and
  its own change log dates the addition to this same day, citing `24LINEAGE-P5` item 4 by name.

Only **item (1)** (remove `olmo3-think:32b` from the P21 voter roster — genuinely blocked on frozen
`ops/*-evidence/` and D-4) is accurately described as untouched.

**This is not a first offense.** The fourth pass's own `24CONF-P12` named this exact drift class — a finding
closed in git history and not reflected in `OPEN-FINDINGS.md` — on `24LINEAGE-P6` (MED). In the *same range*
audited by this pass, a builder round (`bbac0aadd`, before either commit that advanced item 2 landed)
independently discovered and explicitly named **three more** rows in the identical drift class: *"24LINEAGE-P5
items (3)/(4)/(5), 24LINEAGE-P3's `DENY_SHORT` widening... and 24LINEAGE-P4's `G-LIN-a4` ring-allowlist fix
are already shipped and accepted... but their `OPEN-FINDINGS.md` rows still read pre-fix — the same
ledger-drift class `24CONF-P12` names... on at least three more rows."* (`TODO-24CONF-P6-builder.md`, same
text.) That flag landed in-range and nothing acted on it before this pass — and this pass's own independent
check confirms item (4) really is done, exactly as the builder said, and adds item (2) as a further instance
the builder's own round predates.

**Why HIGH, not a repeat MED:** three compounding reasons over the fourth pass's grading. (1) **Severity of
the row itself** — `24LINEAGE-P5` is HIGH, not MED like `24LINEAGE-P6`; a stale HIGH row misleads more
expensively than a stale MED one. (2) **The row is exactly the kind of input `ADDENDUM` §4's reviewer
priority-governor was written this same day to depend on** — that rule (`f0ad20254`, predates this range)
tells the reviewer to work "the highest-severity ACTIONABLE" open finding by reading this file; a row that
overstates remaining scope (or, as here, understates progress and obscures which narrow piece is actually
left) degrades the exact mechanism just built to fix a documented prioritization failure. (3) **It was named
and still didn't get fixed** — `24CONF-P12` asked the reviewer to update or archive one row; `bbac0aadd`
named three more in the meantime; the reviewer round that *did* touch `24LINEAGE-P5` this range (`REVIEW-r170`)
updated the CONTRACT and the gates but not the finding row it was working *from*, even though `docs/00`
§6/`docs/03` place ledger accuracy squarely inside reviewer-lane housekeeping, not a separate task requiring
its own priority slot. A mechanism that is told about its own drift twice and does not correct itself is a
different, worse thing than a mechanism that drifts once.

**Property to gate (not code):** none proposed, same as `24CONF-P12` — this is markdown-ledger hygiene, not a
code property. The fix is the reviewer updating `24LINEAGE-P5`'s row (and the three further rows `bbac0aadd`
already named) to match what the tree actually shows, in the same pass that next touches any of them —
ideally as a standing habit ("touch a row's work, touch its row") rather than a queued backlog item, since
queuing it is exactly what has now failed twice.

### Finding 2 — `24CONF-P14`, MED: a genuine, already-authored reviewer fix now exists only in an incident-report file with no ledger pointer, and an unrelated reserved-set control edit went unrecorded in the same commit

Two related but distinct gaps, both from the `24CONF-P9`-unblocking incident (`073f6e07a`, see C3 above):

**(a) No queue entry points at the recovery.** The lost `gates/L1.3` edit (the `runSelfProvisionedDefault`
re-point, the last piece of `24LINEAGE-P5` item 2) is fully recoverable — I independently byte-verified the
embedded content — but the *only* things that know this recovery is owed are: the commit message of
`073f6e07a`, the incident file itself, and this audit. Neither `OPEN-FINDINGS.md`'s `24LINEAGE-P5` row nor
`DECISIONS-PENDING.md` mentions it. `docs/04` #15's lesson (*"the doc says built" / status must be generated,
never hand-maintained, because hand-maintained ledgers drift anyway*) applies here in its converse form: a
real piece of owed work exists nowhere a lane would look for owed work by default. If the next reviewer round
does not happen to read `RESTORE-gates-L1.3-reviewer-edit-2026-09-20.md` — a file with no naming convention
tying it to `24LINEAGE-P5` and not referenced from any row — the fix sits until an audit finds it again, and
its backup (`build/l13-backup/`, untracked) is one `git clean -fd` from actually gone, exactly the risk the
incident file itself names.

**(b) An unrelated reserved-set control changed with no rationale recorded.** `dfad07239`'s diff to
`.claude/settings.json` — a commit about repointing the commit-gate hook — also splits the `notarytool` deny
entry from `Bash(*notarytool*)` into `Bash(xcrun notarytool*)` and `Bash(notarytool*)`. `notarytool` denial is
`ADDENDUM` §2 item 1 (reserved-set, distribution/notarization). Every *other* Bash deny pattern in the file
(`codesign*`, `launchctl*`, `pkill*`, `ollama pull*`, etc.) is trailing-wildcard-only with no leading `*`; the
old `*notarytool*` form was the file's only instance of a leading wildcard, which makes the new form read as a
plausible correction toward the file's own established convention rather than a deliberate weakening — but
nothing in the commit message says so, and nothing in this pass's evidence establishes which of the two forms
actually matches more or fewer real invocations under this harness's Bash-permission matcher (that would
require deliberately probing a denied command, which is out of scope for an auditor that fixes nothing). A
silent, unremarked diff to a reserved-set control, bundled into a commit about something else, is the kind of
thing `docs/03` §5 ("prove each new gate bites on a real violation before trusting its green") asks be
measured rather than assumed — currently neither direction is measured.

**Property to gate (not code):** (a) add a one-line pointer from `24LINEAGE-P5`'s row (or `TODO-24LINEAGE-P5-builder.md`,
if that file is read on every round covering that finding) to the restore file, and commit `build/l13-backup/`'s
two backup pairs somewhere durable (or delete them once the restore lands, since the `.md` file alone is the
authoritative copy) so they stop being one `git clean -fd` from loss. (b) A reviewer or adjudicator round
should verify (or simply state, if verification is impractical without tripping the denial) which of the two
notarytool pattern forms is stricter, and record that one line in the commit history — the reserved set is
exactly the zone this project has decided deserves no silent diffs, however innocuous any individual one
turns out to be.

## 4. What held

- `just tripwire`, `scripts/citations.sh --check`, `scripts/lineage.sh --check`, and `TestG09` were all
  independently re-run fresh this pass (not read from a prior report) and are green/`violations=0` at HEAD.
- The severity-governor rule (`ADDENDUM` §4, added the range before this one) was **followed** this range:
  `REVIEW-r170`'s own §0 explicitly checks it (*"the next-highest OPEN reviewer-lane HIGH item was
  `24LINEAGE-P5`... `24CONF-P6` (LOW)... outranked by this HIGH per the priority-governor rule"*), and the
  digest confirms HIGH items (`24CONF-P1`, then `24LINEAGE-P5`/D-11's `24GROUND-P36`) were worked ahead of the
  MED-HIGH `24CONF-P9` this range — the exact drift the rule was written to stop did not recur.
- D-11's reasoning is a model of the delegation working as designed: it separates "is this mine to rule"
  (no, for the rollback option — reserved-set collision, foreclosed outright) from "is this mine to
  diagnose" (no, per `docs/03` §3's authorship-order boundary — filed to the prover instead of guessed at).
- The exam-residue detection+repair mechanism (`24EXAM-P5`) continues to catch and correctly repair
  interrupted mutant sweeps landing on `main` — the tenth-plus such incident project-wide, handled
  identically to its predecessors.

## 5. Routed

Two new rows filed: **`24CONF-P13`** (HIGH, ledger drift, §3 Finding 1) and **`24CONF-P14`** (MED, orphaned
recovery pointer + unrecorded reserved-set control edit, §3 Finding 2), appended to `OPEN-FINDINGS.md` below
the existing `24GROUND-P36` row. Neither edits any existing row's `Status`.

## 6. Corrections to prior passes' own record

The third and fourth passes both described the untracked `build/` directory as "gitignored scratch/build
debris." Checked this pass: `build/` **as a directory is not gitignored** (`git check-ignore -v build/`
returns nothing) — only specific patterns inside it are (`*.out` covers the sweep logs). Files like
`build/a-drop-inclusionai-org.sh.wip`, `build/ringtest.sh`, `build/mutant-run.log`, and — as of this range —
`build/l13-backup/*` are untracked and **not** covered by any `.gitignore` pattern, which is exactly why the
`l13-backup` files are at real risk from `git clean -fd`, per Finding 2(a). Low-stakes correction on its own,
but worth recording since it is the same file whose exact gitignore status now has a load-bearing consequence
it didn't have when previous passes waved past it.

## 7. Not run (gap disclosed)

The `gates/conductor-rails` 5/5 mutant pass and `gates/citation-routing`'s 15/15 mutant pass were read from
`REVIEW-r169`/`686fb95f2`'s own reports, not independently re-executed this pass (a full `--apply-all` sweep
of either unit runs 3+ minutes; this pass substituted the standard four-check bundle — citations, lineage,
`TestG09`, `just tripwire` — plus the targeted byte-diff verification in C3/Finding 2, all run fresh). Same
disclosed-substitution shape the third and fourth passes also used and named. `24CONF-P2`'s clean-checkout
re-verification remains not run, a gap now disclosed by four consecutive passes.

## 8. Is this pass losing power?

Not yet, and arguably the opposite: this pass's central finding is a recurrence, at higher severity and with
a documented self-report that went unactioned, of exactly what the checklist is designed to catch — which is
evidence the check still discriminates, not evidence it has become a rubber stamp. But the recurrence itself
is the signal worth naming plainly: two consecutive passes now open with "the ledger doesn't match the tree,"
and a lane already said so in between. If a sixth pass finds a *third* instance of this same shape, the
finding stops being about individual stale rows and becomes about whether `OPEN-FINDINGS.md`'s append-only,
operator-curated design (deliberately keeping the reviewer from editing `Status`, per the file's own header)
has an unaddressed gap for the *body* text of rows the reviewer's own work makes stale — a question for the
operator, not something this pass is positioned to answer from one more data point.
