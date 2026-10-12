# The `surface/export` tree — what it is, how to start it, how to watch it, how to stop it, how it comes home

Filed 2026-10-12 by the operator's session hand, at his word. He asked which other items could be built in
parallel with the code surface; the hand recommended classification marking then export as the most
separable unbuilt unit and offered the brief; he answered "Yes, let's do it." (15:00 BST). The scope below
is the hand's proposal, his to overrule. **The loop was started at 15:03 BST on his word in chat ("start the export loop").**

## What exists

| | |
|---|---|
| Worktree | `/Users/dave/code/ai-root/superConductor-export` |
| Branch | `surface/export`, cut from `main` at `088bd2bcd` |
| Builds | L2.7 Classification at ingest (C1–C5) → L3.6 Export (E1–E9). Spec: `docs/design/L2.7-L3.6-classification-export.md`. Queue entries: `BUILD-QUEUE.md` Q-L2.7, Q-L3.6 |
| Scope rules for the lanes | `ops/conductor/ADDENDUM.md` §0 |
| Driver | its own conductor: tmux session `conductor-export` (started 2026-10-12 15:03, `conduct-loop.sh --batch 8 --max-batches 6`), its own lock (`ops/conductor/.driver.lock`), its own logs and digest, the same lanes and rails |
| Exam clean point | set to the main clone's recorded value (`0ace39af6b64…`), in `.git/worktrees/superConductor-export/exam-clean-point`, as for `-code` and `-release` |

## Why this unit, and why it can run beside the other two

- Export is a new verb that only READS a finished envelope; the spec's own rule is "no assembler changes,
  re-decides nothing". Classification is a mark on a document at ingest. Neither needs a model.
- Shared files are few and small: one route line in `cmd/scd/main.go`, one wire entry, one additive field
  on the library row, one corpus-schema column, one new signing domain.
- What it must stay out of is written into §0: the grounding guards (the main tree's live work), the
  envelope and `gates/L2.1` (the code tree is changing the record gate; L3.7 will change the ask envelope),
  the verbs, the shell.

## The brief, in one screen

1. **First gate:** reviewer authors `gates/L2.7/` CONTRACT-first — C1 (every document carries a mark or the
   literal `UNMARKED`), C2 (no machine-readable mark and no operator mark → REFUSED at ingest), C3 (banner =
   max over cited sources, line = its source, `UNKNOWN` inherits; mutant max → min must go RED), C4 (closed
   vocabulary), C5 (no path re-marks a stored document). All red at the branch point.
2. **Builder greens L2.7:** the mark at ingest, one schema column, the read-only library field, the
   derivation as a pure function over cited chunk ids and store marks. No envelope field.
3. **Then `gates/L3.6/`:** E1–E9, with E3 (the bait: a half-filled report exports with every `UNKNOWN` and
   every line's class present) and E9 (byte-identical PDF/A twice, no subprocess) carrying the weight.
4. **Builder greens L3.6:** `POST /v1/export` behind the confirm boundary, a deterministic in-bundle PDF/A
   writer, the signed JSON sidecar with its hash in the PDF, local media only, one record entry per export.
5. **Decisions this tree will probably need** (file as `D-X<n>`, do not guess): the facility's marking
   scheme used in fixtures (the spec says "configured at provision" and gives UK OFFICIAL / SECRET /
   TOP SECRET as an example); which PDF/A level; whether Markdown output is in v1.

## Start

From this worktree, the same way the code tree runs:

```
cd /Users/dave/code/ai-root/superConductor-export
tmux new -d -s conductor-export 'sh conduct-loop.sh --batch 8 --max-batches 6 2>&1 | tee -a ops/conductor/logs/driver.log'
```

Use the exact session name when checking (`tmux has-session -t '=conductor-export'`): tmux matches by
prefix, and `conductor` alone also matches `conductor-code` and `conductor-export`.

## Your read

1. `ops/conductor/DIGEST-<date>.md` in THIS tree — arcs, roles, exits, commits.
2. `ops/conductor/AWAITING-OPERATOR.md` — this tree's items are `D-X<n>`.
3. `REVIEW-EXP-r<n>.md` / `REPORT-EXP-b<n>.md` at the tree root.

## Stop

`touch /Users/dave/code/ai-root/superConductor-export/ops/conductor/STOP` halts this tree before its next
arc and touches neither other loop.

## What the three loops share

- **Claude usage.** Three loops draw on one allowance. If a limit is hit, sessions in ALL trees fail, and
  two consecutive failed arcs halt a driver. If another tree matters more on a given day, STOP this one.
- **Ollama and the GPU.** This tree should not need either; §0 says so.
- **The appliance.** Nothing here installs, signs, notarizes or touches the running appliance, its loadout
  or the read-only artifact directories.
- **Ledgers.** All three trees append to `OPEN-FINDINGS.md`, the decisions files and
  `AWAITING-OPERATOR.md`. This tree's entries are namespaced (`D-X<n>`, `24EXP-P<n>`, `*-EXP-*` reports) so
  the merge is a concatenation.

## Amendments to main-tree gates

- **2026-10-12, reviewer (`REVIEW-EXP-r2.md`), `gates/antipattern/g_a03_ledger_test.go`.** Added two rows
  to `a03Ledger`: `services/classification/NewScheme`, `services/classification/UnknownMark`. Both landed
  this tree's round 1 (`gates/L2.7`'s builder, `REPORT-EXP-b1.md`) exported, ahead of their production
  caller, by the frozen `gates/L2.7/CONTRACT.md`'s own design (the ingestion/provisioning bridge and
  `services/export` respectively are not yet built) — not a regression. Verified independently before
  landing (`grep` for every caller; only the two definitions and `gates/L2.7`'s own test files). The
  smallest possible declaration: two list entries plus their reasons, no existing row touched, no
  assertion loosened.
- **2026-10-12, reviewer (`REVIEW-EXP-r3.md`), `gates/antipattern/g_a03_ledger_test.go`.** Added two more
  rows to `a03Ledger`: `services/export/NewLocalDestination`, `services/export/NewShell`. Same shape as
  the r2 amendment above — both landed this tree's round 2 (`gates/L3.6`'s builder, `REPORT-EXP-b2.md`)
  exported, callerless in production by `gates/L3.6/CONTRACT.md` §3's own design (`POST /v1/export`'s
  wiring is reserved for the prepared-diff channel, out of this tree). Verified independently before
  landing (`grep` for every caller; only the two definitions and `gates/L3.6`'s own test files). Committed
  `798e0c388`. (Missing from this log until 2026-10-12's reviewer round 4 noticed the gap — recorded now
  so the merge can re-apply it; no gate assertion was ever loosened, only the log entry was late.)
- **2026-10-12, reviewer (`REVIEW-EXP-r6.md`), `gates/antipattern/g_a03_ledger_test.go`, in THIS commit**
  (the exact same-commit discipline `24EXP-P2` — filed by this tree's auditor the same day — flags as
  missed once before). Removed `services/classification/UnknownMark`: DISCHARGED, it acquired its
  named-in-advance production caller, `services/export/render.go`'s `buildSidecar` (builder round 4,
  `REPORT-EXP-b4.md`). Added two new rows, same `24HOME-P1` "ahead of its consumer" shape as the
  `NewLocalDestination`/`NewShell` pair above: `services/export/NewDefaultRenderFunc` and
  `./ExportFontTTF` (the module-root `ExportFontTTF`), both landing in the same round-4 delivery, both
  still callerless because `POST /v1/export`'s wiring (the only place that would construct a `Shell` with
  a real `render` func) is the addendum's own prepared-diff item. Verified independently: `grep -rn
  'classification\.UnknownMark\|export\.NewDefaultRenderFunc\|superconductor\.ExportFontTTF'
  --include='*.go' .` outside `_test.go` finds exactly the one `UnknownMark` call site (`render.go:87`)
  and no caller anywhere for the other two.

## Known gaps for the merge

- **2026-10-12, prover pass 1 → reviewer triage (`REVIEW-EXP-r4.md`), `24EXP-P1` (HIGH, OPEN-FINDINGS.md).**
  L2.7's gates are correctly green against their own fixture, but the real `ingestion/corpus.py` writer
  (main tree, out of this tree's addendum scope) was never given the `classification` column
  `services/knowledge/store.go`'s DDL gained in `b0e20df20` — every document the real pipeline ingests
  today silently reads back `classification=""`, not `Unmarked`, not a refusal. Root cause is the
  pre-existing `24CORPUS-P1` (MED, main tree): the two `CREATE TABLE corpus_chunk` declarations are
  unenforced-identical, and this is that class's first live instance. Recorded in `gates/L2.7/CONTRACT.md`
  §7. **Do not treat this tree's L2.7 acceptance as "ingestion wired" at merge time** — one of
  `24CORPUS-P1`'s two fix directions (give `ingestion/corpus.py` the column + a fail-closed derivation, or
  a byte-compare gate between the two DDL strings) must land, in either tree, before re-ingesting the
  corpus is expected to produce real classification marks. Documents ingested before that fix will not be
  backfilled by it.

- **2026-10-12, reviewer round 5 (`REVIEW-EXP-r5.md`), `gates/L3.6` acceptance-reading decision.**
  `gates/L3.6` is NOT fully accepted. E1 (confirm boundary, including envelope-binding), E2 (local-media
  refusal), E5 (cross-gate domain separation) and E7 (record semantics) are accepted — real mutants
  against the committed `services/export/export.go`, all RED, `sh scripts/mutants.sh --apply-all
  gates/L3.6` passing for those five. **E3/E4/E6/E9 are NOT accepted**: no concrete `RenderFunc`
  implementation exists anywhere in the tree (`export.go` only defines the type; `Shell` takes one as an
  injected constructor argument and nothing in production code ever provides one) — `docs/02` L3.6's own
  text ("Emits per export: PDF/A, appliance-rendered… footnoted citations… a provenance block") and the
  addendum's explicit font/renderer paragraph both presuppose an actual in-bundle PDF/A writer exists;
  without one, this unit cannot literally export anything yet. `gates/L3.6/g36e3469_renderfunc_contract_
  test.go`'s own header already named this exact amendment ("at ACCEPTANCE… this file is AMENDED to ALSO
  call `l36RenderFuncContractViolations` against [the real renderer]") — not yet actionable because the
  renderer does not exist. **Do not treat this tree's L3.6 acceptance as "export produces a real
  artifact" at merge time.** Next builder step: a concrete, in-bundle, deterministic `RenderFunc`
  (embedding the `superConductor/Fonts/` faces already committed, no subprocess, no new `go.mod`
  dependency, per the addendum) satisfying CONTRACT.md §4's E3/E4/E6/E9; then the reviewer amends
  `g36e3469_renderfunc_contract_test.go` to also exercise it and writes `g-l36-e4-max-to-min` /
  `g-l36-e3-unknown-dropped` (CONTRACT.md §5) against the real code.

  **UPDATE 2026-10-12, reviewer round 6 (`REVIEW-EXP-r6.md`):** the builder delivered that renderer
  (`services/export/render.go`'s `NewDefaultRenderFunc`, round 4, `REPORT-EXP-b4.md`) and this round
  cashed in the amendment named above — see `REVIEW-EXP-r6.md` for the full verdict and verbatim mutant
  result, and `gates/L3.6/CONTRACT.md` §8 for the gate-level record. **One process limitation found and
  worked around this round, not yet closed as a finding:** `scripts/mutants.sh`'s apply/restore is
  git-diff-based, and `services/export/render.go` was still UNTRACKED (blocked on this same round's a03
  fix, `REPORT-EXP-b4.md` §3) when the two new mutants were authored — running `--apply-all` against them
  while untracked is UNSAFE (confirmed directly: the runner's own self-mutation guard fired on an
  unrelated dirty `gates/` file, and its git-based restore left the untracked `render.go` sitting mutated
  on disk afterward, silently, until caught and hand-restored from the exact content read during
  authoring). Verified each new mutant by hand instead (apply, confirm `go test` reds, restore
  byte-for-byte, confirm green) rather than risk corrupting the builder's uncommitted work a second time.
  **Recorded here for the merge, not filed as its own `24EXP-P<n>` this round** — once the builder commits
  `render.go` (now unblocked), a follow-up round should re-run `sh scripts/mutants.sh --apply-all
  gates/L3.6` in full against tracked code to get the canonical, tool-verified result on record, and
  should consider whether `scripts/mutants.sh` itself needs to refuse (rather than silently mis-restore)
  when its target is untracked — that second half is main-tree tooling, not this tree's to fix.

  **UPDATE 2026-10-12, reviewer round 7 (`REVIEW-EXP-r7.md`), `24EXP-P3` (HIGH, OPEN-FINDINGS.md):**
  `gates/L3.6` REOPENS from DONE to NOT DONE. Prover pass 2 measured that `Shell.Export`'s sequencing
  (`render` → `writeArtifact` → `record`) lets a `record()` failure — or a mid-`writeArtifact` failure —
  leave a complete, signed, classified PDF+sidecar on `dest` with zero append-only record entry; the
  existing accepted `g36e7_record_test.go` only asserts `Export`'s return value, never the filesystem
  state left behind. `gates/L3.6/CONTRACT.md` §4's E7 row is strengthened (no new signature) and
  `gates/L3.6/g36e7b_record_atomicity_test.go` added, two tests, both RED at HEAD by construction (not a
  mutation — the gap is in committed code today; `Shell.Export` has no production caller yet so nothing
  live is affected). **Do not treat this tree's L3.6 acceptance as "no artifact can ever be left
  unaccounted" at merge time until this is green.** Next builder step: make `Shell.Export`/`writeArtifact`
  guarantee an artifact can exist on `dest` only if a corresponding record entry also exists (rollback on
  any later failure, or stage-before-write) — a property, not a prescribed implementation, per
  `REVIEW-EXP-r7.md` §4. `24EXP-P3` stays OPEN; closing it needs the gate green plus a mutant pass against
  the real fix.

## Coming home (reserved: the operator's word)

> **2026-10-12 21:45 — the operator delegated the merge to the session hand** (his word in chat: "I delegate
> merging into main to you so we can work faster"). This tree's loop was stopped by STOP sentinel at 21:46
> and halted at 22:18 with both queue units DONE (`gates/L2.7` and `gates/L3.6` accepted, `36323fab6`) and
> `D-X1` ruled (`379fc418e`). The session hand merges at the main loop's next arc boundary, by the steps
> below. The deploy window and the LIVE acceptance stay the operator's.

Merge `surface/export` into `main` with the main loop stopped. Take `main`'s `BUILD-QUEUE.md` and
`ADDENDUM.md` (this tree's edits to both are branch-local scaffolding), concatenate the ledgers, re-apply
each listed gate amendment deliberately, apply the `EXP-…` prepared `docs/07` diffs as his own rows. Then a
deploy window (re-ingest is needed for existing documents to carry marks), then his LIVE acceptance: export
one real report to removable media, verify the signature on another machine, read the marks.
