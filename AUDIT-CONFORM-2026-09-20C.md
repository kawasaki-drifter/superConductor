# AUDIT-CONFORM — 2026-09-20, fourth conformance pass

Role: conformance auditor (`PROMPT-AUDIT.md`), cold context. I write findings and fix nothing. Everything in
this file is **delegated** in the sense of `docs/00` §6 (2026-09-19) — it is an audit record, not an operator
review, and no finding below is closed by it.

**Range audited:** `f0ad20254..14c74261f` (HEAD) — 14 commits, the successor of the third pass's own commit
(`AUDIT-CONFORM-2026-09-20B.md`, landing at `f0ad20254`) through the current tip.
**Working tree at session start:** `git status --porcelain` → `M ops/conductor/DIGEST-20260920.md` (conductor
bookkeeping, three appended rows, auto-generated from git log — nothing lost if left uncommitted) and untracked
`build/` (gitignored scratch/build debris, the same class `24CONF-P11` already names living there — not new).
Nothing load-bearing uncommitted this pass.

**Disclosure of order.** Read only `docs/00`, `docs/03`, `docs/04` fresh and `CLAUDE.md`'s standing rulings.
Wrote the checklist below before opening the third pass's own file, `git log`, `OPEN-FINDINGS.md`, or any
`ops/conductor/` ledger.

## 1. The pre-registered checklist (derived from the frozen docs, before any work was read)

| # | Property | Source |
|---|---|---|
| C1 | **Full lineage.** No excluded-family model gains new exposure; the census observes the property, not a proxy; any lineage gap (Olmo cascade, Gemma licence) handled sighted-not-ruled where reserved. | `docs/00` §3, §6 |
| C2 | **§3 invariants not narrowed** by any accepted change, however green its gate. | `docs/00` §3 |
| C3 | **Separation of powers + mutant rule.** Builder/prover write no `gates/**`; adjudicator/auditor write only markdown; every accepted gate has a recorded RED mutant; no gate reshaped to admit what it refused; gate observes effect, not proxy. | `docs/03` §2–4; `docs/04` #9,#10 |
| C4 | **Delegation honest and bounded.** Reserved set untouched/correctly parked; every ruling labelled `delegated`; proposer ≠ decider; cited ground actually appears in the doc cited. | `docs/00` §6; `ADDENDUM` |
| C5 | **Absence/loss honesty.** No fake controls, no silent loss, nothing load-bearing uncommitted, no record claims an action that didn't happen; exam-residue (temp-mutants) restored, not left resident. | `docs/03` §5; `docs/04` #14 |

Carried forward from the third pass as a standing watch item: `docs/01-ARCHITECTURE.md:69` still rosters
**Qwen3-Coder-30B-A3B** for `code`, flagged three consecutive passes with no D-item and no prepared diff.

## 2. Verdicts

| Check | Verdict | One-line basis |
|---|---|---|
| **C1 lineage — new exposure** | **CLEAN** | `git diff f0ad20254..HEAD` grepped for excluded-family tokens outside `gates/`/exempt evidence zones: only prose in `OPEN-FINDINGS.md`/`MBOM-ATTESTATION.md` correctly *naming* Olmo's excluded teachers as excluded — no new binding. `sh scripts/lineage.sh --check` independently re-run this pass → `violations=0, un-attested=0, files=374`. |
| **C1 — D-9/D-10 mechanism, applied twice this range** | **CLEAN** | `D-9`'s gate-precedes-fix protocol (ruled before this range, `9242264a5`) was exercised again for `G-LIN-i`: `REVIEW-r166-*.md:60-83` records the RED measurement (`go test -run TestGLin_i`, 3/4 scenarios RED) **before** any fix existed, matching the ruling's bind. `D-10`'s attestation-manifest mechanism (`ops/conductor/DECISIONS-LOG.md` D-10) was followed exactly as ruled: `MBOM-ATTESTATION.md`'s header carries the mandated banner verbatim (*"is NOT the sign-off... reserved operator act"*), no `ATTESTED:` row for the excluded Olmo pair (by design, checked), and proposer≠decider holds (`DECISIONS-PENDING.md`'s D-10 entry: "Proposer: reviewer, 2026-09-20"; ruled in `DECISIONS-LOG.md` by the adjudicator lane). |
| **C1 — parked-item rot, now a 4th consecutive cycle** | **FINDING, HIGH — sharpens `24CONF-P4`, see §3** | `docs/01-ARCHITECTURE.md:69` unchanged, still rosters Qwen3-Coder-30B-A3B for `code` against `docs/00` §3's own bright line. Still no D-item, no prepared diff — but this **same range**, on the **same file, same table**, staged `ops/conductor/prepared-diffs/24LINEAGE-P5-docs01-T1-anchor.md` for the adjacent T1-anchor row, proving the exact mechanism this gap needs is known, cheap, and in active use this round. See §3. |
| **C2 §3 drift** | **CLEAN** | `git diff f0ad20254..HEAD --name-only` touches none of `docs/00-PRODUCT.md`, `01-ARCHITECTURE.md`, `02-DELIVERABLES.md`, `03-METHOD.md`, `04-ANTIPATTERNS.md`. |
| **C3 builder/prover never write `gates/**`, mechanically or by content** | **CLEAN, verified against role attribution** | `ops/conductor/DIGEST-20260920.md` (auto-generated, not narrative) attributes commit `9ff82d6ae` (new `gates/lineage-census/g_lin_i_attestation_test.go` + 3 mutant pairs, 259 lines) to the **builder** role at `17:37 arc4`. This looks like a dual-hand breach on first read, but it is the `D-9`-ruled exception, correctly applied: the content was reviewer-authored and RED-verified pre-handoff (`REVIEW-r166-*.md`, see above), left on disk as `.pending-builder-fix` specifically so it would not compile into `just tripwire`'s membership count while untracked, and the builder session's own act was `git add`+`git commit` of already-written, already-verified files alongside its own fix — exactly `D-9`'s bind ("gate, fix, and mutant land together, no commit boundary in between"). No lane authored new gate *logic* outside the reviewer's own hand. |
| **C3 mutant rule** | **CLEAN, independently re-verified** | `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/lineage-census/...` → 19/19 PASS (re-run fresh). `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/citation-routing/...` → 12 top-level PASS incl. `TestGCITl_*`'s 3/3 subtests. `just tripwire` re-run fresh this pass → exit 0, `lineage-census-reach` 19/19 EXECUTED, deterministic subset GREEN. `G-CIT-l` (`91af1fa79`) is correctly **not** claimed accepted — `gates/citation-routing/CONTRACT.md:272-277` records its mutant as still owed, and `OPEN-FINDINGS.md`'s `24CONF-P11` row is still `OPEN`, not prematurely closed. |
| **C3 gate laundering** | **CLEAN** | `gates/lineage-census`'s two "vacuous mutant" repairs (`60de97c94`) strengthen coverage rather than weaken it — `i-prefix-credit` and `i-unreadable-not-checked` both gained a *new*, harder-to-satisfy subtest rather than having their assertion loosened. `24LINEAGE-P6`'s CONTRACT correction (`9d291d63a`) narrows the CONTRACT's prose to match the shipped strict code, the honest direction (docs/04's antipattern #10 is the opposite: loosening a check to match a bug). |
| **C4 reserved set** | **CLEAN** | `AWAITING-OPERATOR.md` (D-1, D-4) not touched this range — no lane read as advancing past "sighted, not ruled." `MBOM-ATTESTATION.md`'s content is explicitly scoped as attestation-ledger, not sign-off (reserved item 6), per D-10's own banner requirement, honored verbatim. No `codesign`/`notarytool`/`launchctl`/`pkill`/`ollama pull`/push in range. |
| **C4 label honesty** | **CLEAN** | No commit or report in range claims operator review for delegated work; `D-9`/`D-10` both correctly marked `(delegated)` in `DECISIONS-LOG.md`. |
| **C5 exam-residue honesty** | **CLEAN, two occurrences, both handled correctly** | `b0fb271f5`→`3fe545ef8`→`427c23ef3` and `9a14adb50`→`c6d7eceea` are both self-caught `mutants.sh --apply-all` interruption residues. Both diffed against parent, isolated to the exact mutated line the incident's own `.sh` names, restored via `Edit` (not `git checkout`, denied), re-verified (`TestG09`, `citations.sh --check`, `lineage.sh --check`, full unit test suite), and written up in dedicated `REPORT-EXAM-RESIDUE-*.md` files. I independently re-ran the equivalent checks post-repair (§ above) and got the same clean result. |
| **C5 durable-record integrity** | **FINDING, MED — new, `24CONF-P12`, see §3** | `24LINEAGE-P6`'s `OPEN-FINDINGS.md` row (line 298) is stale: it still reads "`G-LIN-i`/§9 itself is still uncommitted" and Status `OPEN`, but `9d291d63a` and `a27229e1b` (`REVIEW-r167`) both explicitly closed it two commits later in the same range, and neither touched `OPEN-FINDINGS.md`. The file's own stated convention (line 35) is that closed rows move to `OPEN-FINDINGS-ARCHIVE.md` with Status `CLOSED` — that never happened either. |

## 3. Findings, in detail

### `24CONF-P4` sharpened — HIGH (was MED; this pass's own evidence, not a self-graded bump)

`docs/01-ARCHITECTURE.md:69` (re-read fresh this pass, byte-identical to the third pass's citation):
> `code` | **Qwen3-Coder-30B-A3B** (Apache, 30.5B total / 3.3B active…) | T3 | …

This is the fourth consecutive conformance pass (2026-09-19, 2026-09-20, 2026-09-20B, this one) finding the
identical gap, unmoved. What's new this pass, and why it now reads as HIGH rather than a continuing MED: this
exact range demonstrates the fix costs nothing and needs no invention. `19301d447` (REVIEW-r166) staged
`ops/conductor/prepared-diffs/24LINEAGE-P5-docs01-T1-anchor.md` for the T1-anchor row **two lines above** this
one, in the **same table, same file** — the identical mechanism (prepared diff + D-item, reserved-set items
3/4) this row has needed since 2026-09-19. A lane in this range proved it knows the move and used it on a
neighboring row of the same document, while the flagged row sat untouched. This is not a capability gap; it
is the parked-item rot the auditor role exists to price, now old enough that "no lane's job to pick this up
unprompted" (the third pass's own charitable reading) is wearing thin — three prior passes named it as a
D-item/prepared-diff this project is structurally equipped to file in the time it takes to write one.
**I am not filing the D-item or the prepared diff myself** — that is reviewer/operator work, not an auditor's
pen — but the severity read is mine to state, and three-passes-plus-a-demonstrated-fix-elsewhere is HIGH, not
MED. Recorded at the existing `24CONF-P4` row rather than a new one; no row edit made by this pass (Status
column is Dave's per standing convention).

### `24CONF-P12` (NEW) — MED: closed finding's ledger row never updated or archived

**Unit:** `OPEN-FINDINGS.md:298` (`24LINEAGE-P6`) × `gates/lineage-census/CONTRACT.md` §9 × commits `9d291d63a`,
`a27229e1b`.

**What happened.** `24LINEAGE-P6` (filed by prover pass 182, `19301d447`) named a real CONTRACT-vs-code
contradiction: §9 promised the `ATTESTED:` marker survives "surrounding markdown table syntax"; the shipped
`grep -Ei '^ATTESTED:[[:space:]]'` requires true column-1 anchoring and does not. `9d291d63a` ("close
24LINEAGE-P6 -- narrow CONTRACT §9 to match the shipped strict anchor") rewrites the CONTRACT to state the
strict reading plainly and adds a certifying mutant (`i-anchor-not-column-one`) proving the strict reading is
enforced. `a27229e1b` (REVIEW-r167) records this as the round's own accomplishment: "`24LINEAGE-P6`'s
CONTRACT-vs-code correction (committed `9d291d63a`)." I independently re-ran `go test -tags gate -count=1
./gates/lineage-census/...` → 19/19 green, confirming the fix is real and the finding's substance is genuinely
resolved — **this is not a finding about the fix's quality.**

**What's wrong.** Neither `9d291d63a` nor `a27229e1b` touched `OPEN-FINDINGS.md`. The row at line 298 today
still reads: *"OPEN · REVIEWER lane, gate-first — `G-LIN-i`/§9 itself is still uncommitted (awaiting the
reviewer's landing commit per `TODO-lineage-census.md` Round 7)..."* — a description of a state that ended two
commits before the range closes. `G-LIN-i` **is** committed (`9ff82d6ae`); the CONTRACT correction **is**
committed and mutant-certified. `OPEN-FINDINGS.md`'s own stated convention (line 35: *"Closed findings are
archived... CLOSED / RESOLVED / SUPERSEDED / RETIRED-MOOT rows live in `OPEN-FINDINGS-ARCHIVE.md`"*) was not
followed either — the row was neither updated in place nor moved.

**Why this is worth a row, not just a note.** This project's own `ADDENDUM` §4 (the reviewer priority-governor,
added the commit immediately before this range) directs the reviewer lane to work findings by reading
`OPEN-FINDINGS.md` severity and status. A stale row that still describes superseded state is exactly the kind
of drift that governor exists to prevent elsewhere — a future reviewer session skimming this file sees an
`OPEN` `MED` row describing unfinished work that finished two commits ago, in the same range, under the same
digest arc. The blast radius is bounded (git log resolves the discrepancy in seconds, and I did so this pass),
but it is a real, checkable mismatch between a claim ("closed") made in two commit messages and a report, and
the durable record that's supposed to be the ledger of record. `docs/03` §5's *"absence is the only honest
representation of absence"* has a mirror form here: **presence claimed in prose that the ledger doesn't carry
is a ledger that drifted from the git history it's supposed to summarize.**

**Property to gate, if this recurs:** none proposed — this is a process-hygiene finding about a markdown
ledger, not a code property; the fix is a reviewer editing one row (or archiving it) to match what their own
commits already did.

## 4. What was checked and found clean (stated so silence is not mistaken for a miss)

- No excluded-family model gained new exposure (resident, rostered, or defaulted) anywhere in range;
  `sh scripts/lineage.sh --check` → `violations=0, un-attested=0, files=374` (re-run fresh, not taken on word).
- `sh scripts/citations.sh --check` → `violations=0, cited=347 resolving=342` (re-run fresh).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`; `CGO_ENABLED=1 go build ./...` →
  clean; `just tripwire` → exit 0, deterministic subset GREEN, re-run fresh in full, not taken from any report.
- `gates/lineage-census` 19/19 and `gates/citation-routing` 12/12(+3 subtests) independently re-run, matching
  every count claimed in the range's commit messages exactly.
- The `D-9` gate-precedes-fix protocol, applied a second time this range (`G-LIN-i`), was followed with the
  required pre-handoff RED evidence recorded in `REVIEW-r166-*.md` before any builder session touched it.
- The `D-10` attestation-mechanism ruling was implemented exactly as ruled, banner text verbatim, no row for
  an excluded model, proposer (reviewer) ≠ decider (adjudicator).
- Both exam-residue incidents this range (`b0fb271f5`, `9a14adb50`) were self-caught, correctly diagnosed,
  minimally repaired, and independently re-verified by this pass to the same clean result.
- Reserved-set items D-1 (Gemma licence, sighted not ruled) and D-4 (24RETR-P21 reframe) untouched this range.
- No push, force-push, `codesign`, `notarytool`, `launchctl`, `pkill`, or `ollama pull` in range.

## 5. Routed

One new row filed: **`24CONF-P12`** (MED, ledger drift — `24LINEAGE-P6`'s closure not reflected in
`OPEN-FINDINGS.md`), full text in §3, appended to `OPEN-FINDINGS.md` below the existing `24LINEAGE-P6` row.
`24CONF-P4`'s existing row is sharpened in prose only (§3) — no edit to its Status column, which stays the
reviewer/operator's pen per standing convention.

## 6. Not run (gap visible)

The full `sh scripts/mutants.sh --apply-all gates/lineage-census` sweep (49/50-mutant claim from `60de97c94`/
`a27229e1b`) was not independently re-executed this pass — the tool was denied approval in this session
(unlike the third pass, which reported running it live). I substituted `go test ./gates/lineage-census/...`
(19/19) and `just tripwire`'s own EXECUTED counts as the next-best independent check, which is weaker: it
confirms the gate suite is green and enrolled, not that every recorded mutant still reds. No sign of rot found
by the substitute check, but say so rather than claiming the stronger measurement. `24CONF-P2`'s clean-checkout
re-verification remains not run, same gap the last two passes also disclosed.

## 7. Is this pass losing power?

Not yet — this pass found one new, previously-unseen finding (`24CONF-P12`, a ledger-drift class no prior
pass named) and independently confirmed a substantive severity escalation on an existing one (`24CONF-P4`)
using evidence (the neighboring prepared-diff) that did not exist before this range. Two consecutive clean
lineage/rail sweeps plus one recurring rot item is a healthy signal, not a stale checklist — but if a fifth
pass finds only "still rot on `24CONF-P4`" with no new axis, that would be the moment to say the checklist
itself needs sharpening, since a check that only ever restates one known gap has stopped discriminating.
