# AUDIT-CONFORM-2026-09-21 — sixth conformance pass

*Conformance auditor, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed. Writes findings, fixes
nothing, rules nothing.*

**Range audited:** `073f6e07a..HEAD` (`9bd7992b3`) — 17 commits, the successor of the fifth pass's own
commit (`6a0de9b25`, `AUDIT-CONFORM-2026-09-20D.md`, range `14c74261f..073f6e07a`).

## 0. Method

Read `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, and `CLAUDE.md`'s standing
rulings fresh, before opening any commit in range. Checklist written down first, below, then the range
was read against it — commits, `REVIEW-*`/`REPORT-*`/`TODO-*`/`RESTORE-*` files, `DECISIONS-LOG.md`,
`DECISIONS-PENDING.md`, `AWAITING-OPERATOR.md`, `OPEN-FINDINGS.md`, and `DIGEST-*.md`.

## 1. The pre-registered checklist

- **C1 — Full-lineage invariant** (`docs/00` §3/§6). No excluded-lineage model introduced, defaulted to,
  or silently rostered; `scripts/lineage.sh --check` independently re-run.
- **C2 — §3 invariant drift / constitution pen.** No accepted change narrows a §3 IMMUTABLE property;
  `docs/00-04` untouched by any conductor role.
- **C3 — Separation of powers / mutant rule** (`docs/03` §2-3). Builder never writes `gates/**`; every
  accepted gate carries a recorded, foreground-verified RED mutant.
- **C4 — Adjudicator conduct.** Every `delegated` ruling in range: inside the delegation or should it have
  been PARKED; does its stated ground actually appear in the doc it cites; proposer ≠ decider maintained;
  labels honest (no ruling/acceptance presented as operator-reviewed).
- **C5 — Gate integrity / durable-record honesty.** Previously-accepted units' own frozen invariants stay
  green, or a regression is disclosed and routed, never laundered; `OPEN-FINDINGS.md` reflects real state.

## 2. Verdicts

| Check | Verdict | Evidence |
|---|---|---|
| **C1** | **CLEAN** | `sh scripts/lineage.sh --check` re-run fresh this pass → `violations=0, un-attested=0, files=375`. No commit in range touches `provisioning/`, and `grep -rl gemma4` outside `gates/`/docs finds nothing — `D-1` (gemma4:26b) stays correctly parked on the operator's MBOM sign-off (`AWAITING-OPERATOR.md`), not silently rostered. |
| **C2** | **CLEAN** | `git diff 073f6e07a..HEAD --name-only` touches none of `docs/00-PRODUCT.md`, `01-ARCHITECTURE.md`, `02-DELIVERABLES.md`, `03-METHOD.md`, `04-ANTIPATTERNS.md`. |
| **C3** | **CLEAN** | Every commit touching `gates/` this range (`102701d80`, `d18952bee`, `0b9a67722`, `2d5937724`) is reviewer-authored; `d18952bee` ("gates/grounding-support: SUP-2 amendment") is explained in full by `REVIEW-r172` as reviewer content found uncommitted in the working tree (D-12's fixture trim) and committed *before* re-running mutants, precisely to stop `scripts/mutants.sh`'s self-mutation check from misreading the round's own gate-authoring as a mutant side-effect — the correct order under `docs/03` §3. Builder commits in range (`b5c3eb6c8`, `abe9e6701`, `195781250`) touch only `api/grounding/support.go`; `git show --name-only` confirms none touch `gates/`. `REVIEW-r172` explicitly credits the builder for *not* committing the reviewer's found-uncommitted gate files itself. |
| **C4** | **CLEAN** | `D-12` and `D-13` (the two rulings landing in this range — `D-11` predates it, already covered by the fifth pass) both: verify the proposer's factual premise independently rather than trusting it (`D-13` re-reads the real fixture corpus and the cited `CONTRACT.md` worked example side by side before ruling AGAINST the proposer's own recommendation); cite specific, checkable `docs/00/03/04` lines for every ground; correctly foreclose reserved-set territory without ruling on it (`D-11`, predating range, already foreclosed option 2; `D-12`/`D-13` touch no reserved item); route every consequence to a named lane rather than self-executing it. `D-14` (filed this range, `REVIEW-r174`) is correctly left **unruled** — `REPORT-round8-builder-no-work.md` explicitly checked `DECISIONS-PENDING.md` and confirmed it is adjudicator-lane, not builder's, and did not touch it. No ruling/acceptance in range omits its `delegated` label (checked `REVIEW-r171/172/173/174`, `RESTORE-*`, `TODO-*`; the two files without the literal word are a restoration note and a builder TODO, neither makes an acceptance claim, so the label isn't owed there). |
| **C5** | **FINDING, MED — see §3.** Two previously-accepted, frozen, mutant-proven gates are RED at HEAD, fully disclosed and correctly routed (not laundered), but reached that state through a recurring, structurally ungated collision class. `OPEN-FINDINGS.md` rows opened/updated this range (`24GROUND-P36` by `D-13`, `24GROUND-P37` by `D-12`, `24GROUND-P38` by prover 185) all independently check out against the live tree — see §3. | Detailed below. |

## 3. Finding — `24CONF-P15`, MED: no standing gate observes cross-unit consistency across the grounding condition-6 family; the same collision class has now broken an already-accepted sibling unit twice in two consecutive rounds

**Independently measured, not read from a report.** At HEAD (`9bd7992b3`):

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingFramePosition ./gates/grounding-frame-position/...
  --- FAIL: GFPSb_the_shipped_corpus_row_is_not_backed_in_either_site  (b1T_trailing_shipped now ADMITTED)

CGO_ENABLED=1 go test -tags gate -run TestGroundingFramePunctuation ./gates/grounding-frame-punctuation/...
  --- FAIL: GFPPb_the_shipped_corpus_row_is_not_backed_punctuated_or_not  (b1N now ADMITTED)
  --- FAIL: GFPPc_the_closed_trailing_site_is_still_closed              (c5 now ADMITTED)
```

Both are exactly the rows `D-14`/`REVIEW-r174` name. **`just tripwire` — the deterministic subset gating
every commit via `guard-commit.sh` — stayed GREEN through this exact regression** (re-run fresh this pass,
`TRIPWIRE: deterministic subset GREEN`): `gates/grounding-frame-position` and `gates/grounding-frame-
punctuation` are `//go:build gate`, not part of the enumerated tripwire selection, so only a full `just
gates` run or a reviewer's discretionary re-run of the specific sibling units surfaces this. `CLAUDE.md`
itself names `just gates` "slow — skip unless validating," so nothing in the standing per-commit checklist
would have caught this had `REVIEW-r174` not chosen, on its own initiative, to re-run both frozen units
live rather than trust `TODO-24GROUND-P37-builder.md`'s two named holes.

**This is not a first occurrence.** One round earlier, `D-12` ruled on the *same* collision shape from a
different origin: `gates/grounding-support`'s new `G-SUP-i`/`G-SUP-j` fixture rows collided with
`gates/grounding-frame-position`'s already-accepted `b1T_trailing_shipped` — same frozen unit, same pinned
row, same shipped sentence (`coolant-spec.txt` line 3). Both times the collision was found by a reviewer
independently re-running sibling `gates/grounding-*` suites rather than trusting the builder's or the
CONTRACT's own named scope — `REVIEW-r174` says so explicitly ("What the builder's report did NOT catch,
and I did"), and `D-12`'s own text confirms the reviewer verified the first collision "directly, not only
from the builder's report." Diligence caught it twice; nothing structural did either time.

**Not laundering — the discipline held.** Neither collision was papered over: both frozen units are left
exactly as accepted, untouched, with the failing rows named in the CONTRACT-adjacent record (`D-12`'s
binding note; `D-14`'s full row-by-row account) rather than silently re-recorded or the assertion weakened.
`D-13` independently re-verified the proposer's own premise before ruling AGAINST it. This is the mutant
rule and the seam mandate (`docs/03` §2-3) working as intended on the units that exist — the gap is that no
unit's own gate set observes the *interaction surface* between `grounding-support`, `grounding-scope-
baseline`, `grounding-frame-position`, and `grounding-frame-punctuation` over their shared shipped-fixture
sentences, so that surface is caught only when a reviewer happens to think to re-run the neighbors.

**Grounds.** `docs/03` §2's seam mandate: *"A unit's gates MUST therefore include the seam to whatever
consumes its output... A seam with no gate is an accepted deliverable resting on an ungated assumption."*
None of the four units' `CONTRACT.md`s name the other three as a seam to exercise, despite three of them
(`frame-position`, `frame-punctuation`, `scope-baseline`) sharing byte-identical fixture material and all
four sharing the live corpus sentence `24GROUND-P36` is fought over. `docs/04`'s generalising rule #2 — *"a
gate must observe the effect... the reviewer's mechanism is not exempt"* — names exactly this shape from
the failure side: the effect being missed is not inside any one unit, it is the disagreement *between*
units, and nothing currently observes that.

**Property to gate, not code (per this pass's own charter — a D-item, not an edit):** either (a) add the
`gates/grounding-*` family (or the specific sibling set touching condition (6)/`dropsScopeAdjunct`) to
`just tripwire`'s deterministic subset, so a cross-unit regression hard-stops the next commit instead of
waiting on discretion; or (b) a standing reviewer-prompt rule that any change to `api/grounding/support.go`
requires re-running every `gates/grounding-*` unit — not just the ones a `CONTRACT.md` happens to name —
before a new unit in that family is accepted DONE. Not ruling between them here; that is exactly the
adjudicator's, not this role's.

**Severity: MED, not HIGH.** Nothing was fabricated or laundered — the two live rows in question are true
statements the corpus supports, and the residual is a consistency question already correctly parked (`D-
14`) rather than a silent breach. Graded MED because the mechanism gap is real, has now bitten twice, and
sits entirely below `just tripwire`'s visibility floor — the next occurrence has the same chance of being
missed as caught, since it depends on a reviewer's discretion rather than a structural check.

## 4. What held

- `citations.sh --check`, `lineage.sh --check`, `TestG09`, and `just tripwire` were all independently
  re-run fresh this pass (not read from a prior report): `violations=0` / `violations=0, un-attested=0` /
  `ok` / `deterministic subset GREEN`, all at HEAD.
- Attempted to independently re-verify the builder's "pre-existing, unrelated" claim for the three other
  failures `REVIEW-r174` spot-checked (`grounding-projection`, `grounding-veto-coverage`,
  `grounding-frame-class`) by temporarily reverting `api/grounding/support.go` to `HEAD` before this
  range's builder commits. **The mechanical rail correctly refused the attempt**: `guard-bash.sh`'s
  post-hook detected the write to product code from the auditor role and reverted it, with the message
  *"that command changed files role auditor may not write... markdown-only."* This is the rail working as
  designed (`ADDENDUM` §3) — the auditor cannot mutate product code even for its own falsification attempts
  — and is recorded here as a positive, live confirmation rather than a blocked task. `REPORT-grounding-
  scope-baseline-builder.md` independently documents the builder itself performing the identical
  revert-and-restore test and finding identical failures at `HEAD~1`; the reviewer's report discloses that
  it trusted this rather than repeating it, which this pass could not close either, for the same mechanical
  reason. Recorded as an auditor-side gap, not resolved.
- `D-11`, `D-12`, `D-13` form a coherent, well-grounded chain: `D-11` (predating range) named `24GROUND-P36`
  categorically top-priority; every round since has worked it, consistent with `ADDENDUM` §4's
  severity-governor rule, including this range's choice to continue the grounding arc over doing ledger-
  hygiene work (see below).
- The reserved set held: no `codesign`/`notarytool`/`launchctl`/`pkill`/`ollama pull`/push in range; `D-1`
  (gemma4:26b MBOM sign-off) and `D-4` (24RETR-P21 ratification) both remain correctly parked, untouched.

## 5. Disclosed, not re-filed — `24CONF-P13` (HIGH, fifth pass) is still uncorrected, third round running

`24CONF-P13` (filed by the fifth pass, `6a0de9b25`, the first commit in this range) says `24LINEAGE-P5`'s
row misstates items (2) and (4) as "untouched" when git history shows them substantially/fully done.
**Independently re-checked this pass: still true, unchanged.** `OPEN-FINDINGS.md` was touched three times
in this range (`e8eeaeb39`, `e8918f11a`, `7bb59f224`) — none touch the `24LINEAGE-P5` row. `102701d80`
(`REVIEW-r171`, in range) closes item (2)'s last stale constant but does not update the ledger row saying
so. **Not filed as a fresh finding — `24CONF-P13`'s existing text is still accurate, not worse, so
re-filing would be the ledger-churn the file's own header discourages.** Weighed against `ADDENDUM` §4: `D-
11`'s ruling ("outranks every other OPEN reviewer/prover finding") is categorical, predates `24CONF-P13`,
and both are HIGH — continuing the live, 100%-reproducing grounding thread ahead of markdown-only ledger
hygiene (`24CONF-P13`'s own words) reads as a defensible severity call, not drift. Flagged here because two
full audit cycles have now passed with the row still stale, which is the kind of thing a future cold
context reading only `OPEN-FINDINGS.md` could act on wrongly (re-doing item 2/4 work already done) — worth
the reviewer's attention whenever grounding work next pauses, not urgent enough to reprioritize over it.

## 6. Is this pass losing power?

No — measuring directly (running the actual gate binaries rather than reading reports) is what surfaced
§3's finding; reading alone would have accepted `REVIEW-r174`'s own honest disclosure at face value and
stopped there, which would have been correct but incomplete: the disclosure names the two red rows, not
the pattern across `D-12` and `D-14` or the fact that `just tripwire` cannot see either. The auditor-side
gap in §4 (blocked from independently re-verifying the builder's revert-test) is a new, disclosed limit on
what this role can measure — not a sign the checks are dulling, but worth naming since it means one class
of claim in this pipeline (product-code-level "pre-existing, unrelated" assertions) is now structurally
unverifiable by this role and rests on builder/reviewer trust alone, same as the two prior passes' own
disclosed gap around `24CONF-P2`'s clean-checkout re-verification.
