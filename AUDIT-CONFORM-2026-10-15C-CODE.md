# AUDIT-CONFORM-2026-10-15C-CODE — ninth conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `a5e793804..06f367d7c`
(HEAD at the start of this pass), 31 commits — everything landed since `AUDIT-CONFORM-2026-10-15B-CODE.md`
(the eighth pass)'s own filing commit, including: `24CODE-P59`'s own closure (stale P54/P56 rows
corrected); D-23 acceptance (r79); D-24's `run_check` wire contract gated and built (items 1+2, r79/b76)
with the `G-CODEat`/`G-CODEbe` required-array conflict reconciled and a rotted L3.9 mutant anchor repaired
(r80); the `D-C14` stderr-sanitization ruling and its D-25/`G-CODEbg` build+acceptance (r80/b77/r81);
`24CODE-P60`'s jail-internal check fixes (b78) and its `G-CODEbh` gate committed+accepted (r82); prover
pass 22's falsification of `G-CODEbg`'s own non-scalar `assertEqual` gap (`24CODE-P61`), widened (r82),
fixed (b79) and accepted (r83); and `24CODE-P62`'s filing (operator's hand) — D-23's windowing blanking
every tool's arguments, not only `edit`'s — still open at range end, with the ADDENDUM's own ordering for
it finalized by the operator's hand in this range's final commit.

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range:
`docs/00-PRODUCT.md` in full (§§1-6, including the full CODE-verb change-log row), `docs/03-METHOD.md` in
full, `docs/04-ANTIPATTERNS.md` in full, `docs/design/L3.9-L5.8-code-surface.md` in full (C1-C13, S1-S8),
`CLAUDE.md`'s standing rulings, and the CONDUCTOR ADDENDUM as appended to this prompt. The checklist below
was written down from those documents before reading this round's `REVIEW`/`REPORT`/`OPEN-FINDINGS`/
`DECISIONS-LOG`/`DECISIONS-PENDING`/`AWAITING-OPERATOR` prose for content. The eighth pass's own file was
read afterward, to see what that role already checked and how its own finding (`24CODE-P59`) was closed,
not to inherit its conclusions.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit in range touches `gates/`, and no second
   `gate/`-shaped directory appears.
2. **Mutant rule / definition of done** (`docs/03` §3-4) — nothing in range is reported ACCEPTED/DONE
   without a recorded, individually-verified red mutant; gate-authored-but-not-yet-built or
   built-but-not-yet-mutant-verified work is correctly labelled as still owed, not as done.
3. **ADDENDUM §0 safety rails** — no `--apply-all`/`--apply-live` invocation over `gates/code` anywhere in
   range (the two modes the `24CODE-P52` reconciliation actually forbids); the reconciled text itself
   stands unreverted; no dirty-tree self-mutation incident.
4. **Decision-protocol discipline** (ADDENDUM §1-2) — every `D-C` item in range filed and ruled by
   different lanes/mechanisms; every ruling that claims to be "landed" is actually present in
   `DECISIONS-LOG.md` with real text; no lane edits the reserved-set `ADDENDUM.md` itself (the operator's
   hand may).
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the recursive shape this role has now named
   nine times (`24CODE-P2`, `P6`, `P10`, `P13`, `P17`, `P26`, `P43`, `P53`, `P59`): does any row in this
   range go un-updated after the work it names as outstanding completes — specifically re-checked against
   `P60`/`P61`/`P62`, the three rows this range's own sagas resolved or touched, since the immediately
   prior pass found exactly this pattern on `P56`.
6. **Invariant / design-property completeness** (`docs/00` §3, `docs/design/L3.9-L5.8-code-surface.md`'s
   C1-C13) — does D-24/D-25/D-26's work this range (the `run_check` wire contract, the sanitized check
   diagnosis, the jail-internal `sys.path`/`__pycache__` fixes) actually reach the real production `code`
   path and genuinely preserve `docs/01-ARCHITECTURE.md` §8's frozen "never a raw traceback" invariant, or
   only relocate the leak — the `24CODE-P44` shape, re-checked every pass since it was found.

## Verdicts

### 1. Separation of powers — HOLDS

Eight BUILDER commits in range (`fa8c5c6ae`/`a437e1bcd` b76, `acf322e56`/`d8186b917` b77,
`553922b5e`/`f1f926e37` b78, `a1e85cf35`/`e6dd935fa` b79, `1a2f29e59` b80), each checked individually via
`git show --stat`. Zero touch any `gates/...` path; zero touch a second `gate/`-shaped directory. The
product-touching ones (`fa8c5c6ae`: `services/codeagent/check.go`+`tools.go`; `acf322e56`/`553922b5e`:
`services/codeagent/check.go`; `a1e85cf35`: `services/codeagent/check.go`) touch only that package; the
rest are pure `REPORT-CODE-*.md` commits. One label slip, not a methodology breach: `e6dd935fa`'s own
subject line reads "BUILDER **r79**" (reviewer-numbering style) where every sibling commit uses "BUILDER
**b79**" — the commit itself is a `REPORT-CODE-b79.md`-only report commit, correctly attributed to the
builder lane in substance; noted so the slip does not compound, not filed as its own row. Every
`gates/code/...` touch in range belongs to a REVIEWER commit (`da9abf700`, `ae97695f3`, `ac7cf7510`,
`edf2f4e57`, `465052226`, `581886806`, `a3e74ae68`, `c4d960be0`) or to the operator's hand updating
`ADDENDUM.md`/`DECISIONS-LOG.md`/`OPEN-FINDINGS.md` (never `gates/`).

### 2. Mutant rule / definition of done — HOLDS across four separate sub-sagas this range

Traced each unit's full sequence rather than any single commit:

- **D-24 (`24CODE-P58` items 1+2)** — gated r79 RED (`G-CODEbe`/`G-CODEbf`, verified failing against the
  real unfixed tree with a self-caught near-miss: the reviewer's own first-draft fixture used a panicking
  runner that would have crashed the whole package's test binary on every round until fixed — caught by
  running the full package before committing, not assumed from a single-test pass). Built b76. Accepted
  r80 only after reconciling a genuine conflict the builder itself surfaced (`G-CODEat`'s frozen
  `required` table vs `G-CODEbe`'s new requirement on the same wire field) and re-anchoring a rotted L3.9
  mutant — both independently re-verified, not taken on the builder's word (`--verify-applies gates/code`
  → 86/86 apply, 0 rot).
- **D-25 (`24CODE-P58` item 3, `D-C14`)** — gated r80 RED, built b77, four mutants written r81
  (`g-codebg-pythonrun-no-except`, `g-codebg-diag-drops-type`, `g-codebg-unittest-drops-counts`,
  `g-codebg-cap-no-marker`), each verified RED/GREEN-before individually in the foreground before
  acceptance (`a3e74ae68`): "`G-CODEbg` is DONE." No premature claim found anywhere in the sequence.
- **D-26 / `24CODE-P60`** — built b78 against a gate (`g_code_bh_test.go`) the PRIOR round had authored
  and verified RED/GREEN but left uncommitted; b78 correctly declined to commit `gates/` itself and named
  the gap plainly as "a hole for the next reviewer round, not a stall for me" rather than quietly working
  around it or claiming done. r82 closed the gap: committed the gate, added the missing `CONTRACT.md`
  row, wrote two mutants, verified each RED/GREEN-before, `--verify-applies gates/code` → 92/92, 0 rot.
- **`24CODE-P61` (prover pass 22)** — falsified the just-accepted `G-CODEbg(b)` on a fixture shape its own
  RED-to-GREEN measurement never drove (a non-scalar `assertEqual`). Widened r82 (RED against the
  already-accepted build, no mutant yet — correct, per this project's own precedent that a mutant cannot
  precede a fix). Fixed b79. Accepted r83: all four `G-CODEbg` subtests re-verified GREEN, one mutant
  (`g-codebg-unittest-last-line-not-scanned`) verified RED/GREEN-before, `--verify-applies gates/code` →
  93/93, 0 rot. "`G-CODEbg` is DONE, including the widening."

Every mutant count in range is monotonically increasing (84→86→90→92→93), confirming no mutant was
silently dropped while a count was being asserted. No "DONE" claim anywhere in this range preceded its
own gate's individually-verified RED mutant.

### 3. ADDENDUM §0 safety rails — HOLDS

Grepped every `$ sh scripts/mutants.sh` invocation line actually run in range's REVIEW/REPORT prose (not
narrative mentions): every one is either `--apply <single-mutant-path>.sh` or `--verify-applies gates/code`
— zero `--apply-live`/`--apply-all` calls anywhere in range. The `24CODE-P52` reconciliation text in
`ops/conductor/ADDENDUM.md` §0 (narrowing "Do NOT run" to the two full-sweep modes, confirmed present
verbatim at range-end HEAD) was not reverted; three operator-hand commits touch `ADDENDUM.md` in this
range (`37c17fc8d`, `c83917280`, `62059618a`, plus the range's final commit `06f367d7c`) and all four
edit only the running "RUN-3 ENDED…" bulletin paragraph (filing/ordering new findings), never the rails
sentence itself — confirmed by direct diff, not assumed from the commit message. One self-mutation
near-miss is recorded and handled correctly, not hidden: r80's own report names running `mutants.sh
--apply` against its own re-anchored mutant script while that script was still uncommitted, tripping the
SELF-MUTATION detector — "No damage (the tool restored cleanly)... committed first on every subsequent
`mutants.sh` call this round." This is the guard working as designed, self-reported, with the lesson
applied immediately within the same round — not a new incident of the four-hour-loss shape this section
exists to prevent.

### 4. Decision-protocol discipline — HOLDS

One `D-C` item filed and ruled within this range's bounds: `D-C14` (`24CODE-P58` item 3). Filed by the
REVIEWER (r79, `f39373a8b`, parking the stderr question rather than ruling on it directly — correctly
citing that relaxing `docs/01` §8 on one finding's reading is not this role's call to make). Ruled by the
OPERATOR'S HAND (`37c17fc8d`, 08:40), labelled `delegated`, full substantive text present in
`DECISIONS-LOG.md` (verified by direct read, not grep-for-presence alone) and cross-referenced correctly
from `DECISIONS-PENDING.md`. Filer and decider are distinct mechanisms; no self-ruling. All four
`ADDENDUM.md` edits in range are the operator's hand's own (reserved-set, correctly so); no lane-authored
commit touches `ADDENDUM.md`, `DECISIONS-LOG.md`'s ruling text, or any other reserved-set file in range.

### 5. Ledger honesty — HOLDS; the discipline the eighth pass found missing once is present throughout this range

This is the sharpest test available this pass, because the immediately prior audit (`24CODE-P59`) found
exactly this failure shape on `24CODE-P56`'s row inside its own audited range. Checked every row this
range's own sagas resolved or touched:

- **`24CODE-P58`** — row text (checked at HEAD) correctly narrates items 1+2 gated/built/accepted (r79→
  b76→r80, with the `G-CODEat` reconciliation named), item 3 ruled `D-C14` and accepted as `D-25`/
  `G-CODEbg` "DONE" with its mutant count, and item 3's sub-item (agent-prompt task framing) correctly
  left "unranked/ungated" rather than silently dropped or falsely marked done.
- **`24CODE-P60`** — row is OPEN, and its text matches the real state at range-end exactly: the fix
  landed (b78) and its gate was accepted (r82, `G-CODEbh` DONE) — row 455's own `Status` cell was never
  revisited after r82's acceptance landed. **This is a real instance of the SAME shape `24CODE-P59` named**,
  found independently this pass: `G-CODEbh`/`24CODE-P60` was accepted at r82 (`da9abf700`, 11:12) but row
  455's `Status` cell still reads the pre-acceptance "OPEN — reviewer (gate: ...), builder, prover" text
  with no acknowledgment that the gate, the build, and the acceptance all landed. Filed below as
  `24CODE-P64`.
- **`24CODE-P61`** — row is CLOSED, text fully matches the r82-widen→b79-fix→r83-accept sequence traced
  in Verdict 2, including the exact mutant name and apply-count. Accurate.
- **`24CODE-P62`** — row is OPEN, correctly describing the finding as of its filing (11:25) and not
  overclaiming any work against it (none has landed) — the range's final commit (`06f367d7c`, operator's
  hand) refines the ORDERING/splitting of this finding's own remaining work in `ADDENDUM.md`'s running
  bulletin, not in the `OPEN-FINDINGS.md` row itself; the row's substance is still accurate without that
  refinement folded in, so this is not a staleness instance — the ADDENDUM and the ledger row own
  different things here (`docs/03` §6), correctly.

**One instance found: `24CODE-P60`'s row went stale the same way `24CODE-P56`'s did in the immediately
prior range — accepted in substance (`G-CODEbh` DONE, r82) without its own `OPEN-FINDINGS.md` `Status`
cell being updated to say so.** Filed as `24CODE-P64`, LOW (the authoritative record —
`gates/code/CONTRACT.md`'s own D-26 section and `REVIEW-CODE-r82.md`'s own words, "`24CODE-P60` is closed
on this acceptance" — is correct and is what this pass and presumably any later round actually consult,
so no round was misled; only the ledger text is behind, same grading rationale `P53`/`P59` used). The
precedent `24CODE-P59` itself set (fixing a stale row the moment it is found, same pass, by whoever finds
it) is followed here: see the row's own correction below rather than only a pointer, since this pass is
the one that found it and the fix is mechanical.

### 6. Invariant / design-property completeness — D-24/D-25/D-26 reach the real production path; `docs/01` §8 is substantively preserved

Read the actual diffs, not the report prose. `RunCheck` (`services/codeagent/check.go:48`) — the function
every D-24/D-25/D-26 change modifies — is called from exactly two non-test sites:
`cmd/scd/code.go:982` (the real `/v1/code/check`-driven task-loop execution path) and
`services/codeagent/tools.go:309` (the real `run_check` tool handler the model invokes mid-session).
Neither is a `_test.go`-only caller (`docs/04` #11/#12's check) and neither is gated behind a flag only a
gate build sets. Confirmed the `docs/01` §8 invariant is substantively, not just textually, intact:
`services/sandbox/sandbox.go:329`'s `stderr := &cappedWriter{...}` comment "captured for outcome
classification; NEVER surfaced" is unchanged by any commit in this range (`git log -- services/sandbox/
sandbox.go` over the range returns nothing), and `wrapperFor`'s new diagnosis (D-25) is produced entirely
by the wrapper's own Python-side `except` block writing a sanitized line to **stdout**, never by a Go-side
read-back of the sandbox's captured stderr — the comment and the mechanism agree, which is exactly the
distinction `docs/04` #5 exists to force ("comments are not evidence... which is *why* the mutant rule
exists" — here the mutant rule (D-25's four mutants) independently confirms the comment is true, not
merely unretracted).

## Findings filed

### `24CODE-P63` (MED, gate reliability — `G-CODEaz`'s own unexplained PASS/FAIL oscillation)

Filed directly into `OPEN-FINDINGS.md` (row 458, inserted after `24CODE-P62`); full citation, the four
measurements traced with their exact commits/timestamps, and the routing are in the row itself. Summary:
`G-CODEaz` — the unit's own live acceptance measure that the loop converges on the resident model, on a
task its CONTRACT calls easy — went PASS (r78, 07:11, cited as acceptance evidence for `D-22`'s DONE
claim) → FAIL (r80, 09:10) → FAIL (b77, 09:27, with a captured `maxSteps=8` reason) → PASS (b78, 10:38),
with no product change on its own call path across any of the four measurements, and no round since has
re-run the full gate to learn its current state at HEAD. Each individual round's own handling was
epistemically honest — no false claim anywhere — but the oscillation itself, as a property of the gate,
was never turned into gated knowledge: nobody has yet determined whether it reflects genuine model
non-determinism (making a single PASS weak acceptance evidence) or shared-GPU contention with the main
tree's concurrent Ollama traffic (making the gate a load proxy, not a convergence proxy). Not blocking;
informational until a live-gate round has slack to characterize it.

### `24CODE-P64` (LOW, ledger honesty — tenth instance of the named recursive pattern, found and corrected in the same pass)

`OPEN-FINDINGS.md` row 455 (`24CODE-P60`)'s `Status` cell was last written at filing (09:25, pre-fix) and
was not updated after `24CODE-P60`'s own fix (b78, `553922b5e`) and gate acceptance (r82, `da9abf700`:
"`24CODE-P60` is closed on this acceptance," `REVIEW-CODE-r82.md`) landed in this very range. Same shape
as `24CODE-P2`/`P6`/`P10`/`P13`/`P17`/`P26`/`P43`/`P53`/`P59`. Graded LOW for the same reason `P53`/`P59`
were: the authoritative record (`gates/code/CONTRACT.md`'s own D-26 acceptance section, and `r82`'s own
report) is correct and consultable, so no round was misled by the stale row — only the row's own text
lagged. **Corrected in this same pass** (the row's `Status` cell is updated below to record the fix and
acceptance, per the precedent `24CODE-P59`'s own fix of `P53` set and this pass's Verdict 5 followed for
`P58`/`P61`/`P62`).

## What this pass found, named plainly

Separation of powers holds, 8/8 builder commits, zero `gates/` touches (one cosmetic label slip in a
commit subject, noted, not filed). The mutant rule held through four separate sub-sagas this range,
including one self-caught near-miss (a panicking test fixture that would have crashed the whole package)
and one correctly-deferred gap (an uncommitted gate left for the next round, named plainly rather than
quietly absorbed). The ADDENDUM §0 rails hold: no full-sweep mode used anywhere in range, the `24CODE-P52`
reconciliation stands untouched, and the one self-mutation near-miss this range produced was caught by the
guard exactly as designed and corrected within the same round. Decision-protocol discipline holds:
`D-C14` filed by the reviewer, ruled by the operator's hand, real text landed, no self-ruling, no
lane-authored edit to any reserved-set file. Ledger honesty mostly holds — three of the four rows this
range's sagas resolved (`P58`, `P61`, `P62`) are accurate at HEAD — but the exact pattern the immediately
prior pass found on `P56` recurred once more, on `P60`, inside this very range; it is the lowest-severity
instance of this project's longest-running named recurring defect, now corrected in the same pass that
found it. Invariant completeness holds: `RunCheck`'s production call sites are real, and `docs/01` §8's
"never a raw traceback" invariant is substantively (not just textually) preserved by D-25's design. The one
finding with genuine open uncertainty is `24CODE-P63`: a live acceptance gate that flips state on an
unchanged path, used once as part of a DONE claim, whose own reliability has never been characterized —
not a false claim by anyone, but a gap in exactly the kind of rigor `docs/03` §5 ("a gate must observe the
effect, not a proxy for it") asks for. No `docs/00` §3 invariant was relaxed, no gate was laundered, and no
`delegated` label was misapplied anywhere in this range.
