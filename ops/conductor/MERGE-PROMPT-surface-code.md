# MERGE PROMPT — `surface/code` → `main` (for the main-tree conductor session)

Paste the fenced block below into the main-tree conductor session (the one driving `/Users/dave/code/ai-root/superConductor` and tmux `conductor`). It is self-contained. Written by the code-surface session hand, 2026-10-15; the exact commit is filled in at the bottom of this file and in the block.

````text
OPERATOR WORD (relayed by the code-surface session hand, 2026-10-15): schedule the merge of `surface/code` into `main` alongside your arcs. Read all of this before acting. Decide and act; do not put decisions to Dave.

## 1. What is being merged, and from where

- Branch: `surface/code`. Worktree: `/Users/dave/code/ai-root/superConductor-code` (a `git worktree` of the same repository; branch is visible from the main tree as `surface/code`). Commit to take: the tip of `surface/code` (`git rev-parse surface/code`; see §7). The integration point is `c3402ec77` (main `f32dfca42` merged in); every commit after it on the branch is a hand ledger/evidence/mutant-re-anchor commit, listed in §7.
- `surface/code` ALREADY CONTAINS `main` as of `f32dfca42` (merged INTO it on 2026-10-15 20:23 as `c3402ec77`, D-C16 in that tree's `ops/conductor/DECISIONS-LOG.md`, with the conflict policy recorded there). So the merge into `main` is small: only main's commits after `f32dfca42` can conflict.
- What the branch carries (the CODE surface — L3.9 / L5.8, `docs/design/L3.9-L5.8-code-surface.md`):
  - `services/codeagent/` (workspace/mirror/jail, tools: list/read/edit/run_check/finish, check wrappers, sessions, apply/revert), `services/agent/` loop changes (tool-call pairing D-21, windowing + pre-send bound D-23, step-cap summary turn D-C15), `services/inference/ollama_code.go` (Code-bound Turn: native tools, no response_format, num_ctx/reasoning_effort/max_tokens D-14/D-15) and the D-14/D-15 fields in `services/inference/ollama.go`.
  - `cmd/scd/code.go` + `code_prod.go`/`code_gate.go`: routes `/v1/code`, `/v1/code/workspace`, `/v1/code/task` (SSE), `/v1/code/check`, `/v1/code/file`, `/v1/code/apply`, `/v1/code/revert`, `/v1/code/close`; Code envelope (`kind: "code"`, class `inferred`); `api/wire/wire.go` + `api/prompts/prompts.go` additions; `docs/07-APP-API.md` rev 6 (filed as "rev 3" on the branch) and the `docs/00` 2026-10-11 decision row.
  - SwiftUI: the Code surface in `superConductor/` (L5.8), built, wire gates green; the LIVE SwiftUI read is NOT done (Dave's).
  - Gates: `gates/L3.9/`, `gates/code/` (95 mutants), `gates/code-eval/` (14 mutants), `gates/L5.8/`; `eval/code_bakeoff.py` + `eval/code-bakeoff/` (8 tasks, driver, selfcheck); `scripts/provision-loadout.sh` code-eval lever.
  - Evidence: `ops/CODE-EVAL-evidence/run-1..4.txt` + `SUMMARY-run-3.md`/`SUMMARY-run-4.md` (run-4: gpt-oss:20b 32/40 runs, gemma4:26b 35/40, gemma4:31b-it-qat never served — see P67); `ops/CODE-LIVE-evidence/` (one real end-to-end session by gpt-oss:20b at e53a62472); sweep records `ops/conductor/SWEEP-CODE*-*.md`.
  - Ledgers: `OPEN-FINDINGS.md` rows `24CODE-P1`…`P67` (both trees' rows are already in one table on the branch); `ops/conductor/DECISIONS-LOG.md` `D-C1`…`D-C16` (no `D-C12` — that id was consumed by a retracted proposal); `ops/conductor/CODE-TREE.md` (the branch's dated hand notes); `ops/conductor/DIGEST-2026101{3,4,5}-code.md`; `ops/conductor/ADDENDUM.md` §0 carries the branch's own pins ABOVE main's — after the merge, the paragraph "IN THE `surface/code` TREE THE PINS IN THIS SECTION DO NOT APPLY" and the code-tree §0 bullets must be moved under a clearly-labelled "surface/code (merged)" heading or retired, your call, so main's roles do not read them as main's pins.

## 2. Recipe (in the main tree, as the hand; NO push)

1. Rule it: add `D-<next>` to `ops/conductor/DECISIONS-LOG.md` (integration of `surface/code`; direction `surface/code` → `main`; conflict policy below; green-list below) and the matching ruled line in `DECISIONS-PENDING.md`; CODE-TREE-style note in your own tree ledger.
2. Halt your loop at an arc boundary (your STOP semantics), confirm no `claude -p` lane is alive in the main tree.
3. `git merge --no-ff surface/code` (its tip). Conflict policy: ledgers keep BOTH sides, rows in their own order, no row rewritten; code-surface files (`cmd/scd/code*.go`, `services/codeagent/**`, `services/agent/**`, `services/inference/ollama_code.go`, `gates/L3.9 gates/code gates/code-eval gates/L5.8`, `eval/code-bakeoff/**`, `docs/design/L3.9*`) take `surface/code`; your arcs' files take `main`; shared files (`api/wire/wire.go`, `api/prompts/prompts.go`, `cmd/scd/main.go`, `services/inference/ollama.go`, `superConductor/Shell.swift`, `docs/00`, `docs/07`, `gates/antipattern/g_a03_ledger_test.go`) keep both features — these already merged cleanly once in the other direction, so expect few or none.
4. Green before you relaunch: `go build ./... && go vet ./...`; `go test ./...`; `scripts/citations.sh --check`, `scripts/lineage.sh --check`, `go test ./... -run TestG09`; `just tripwire` (your hook's hard gate); gates `go test -tags 'gate livegate' ./gates/L3.9/... ./gates/code/... ./gates/code-eval/... ./gates/L5.8/... -count=1` (livegate needs Ollama with `gpt-oss:20b`; run them with nothing else generating — `G-CODEaz`/`G-CODEbl` are live and load-sensitive, `24CODE-P63`); both sweeps on a clean clone of the merge commit: `sh scripts/mutants.sh --apply-live gates/code-eval` then `… gates/code` (90–95 min for `gates/code`; expect ≥ 93/95 RED — any INCONCLUSIVE whose gate passes alone is the `P63` class, record it, don't chase it); Release build `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release -derivedDataPath "$PWD/build/dd" build`.
5. A red that is a merge artefact: fix in a hand commit on `main`. A red that is pre-existing on either side: record it in `OPEN-FINDINGS.md`, don't fix it inside the merge.
6. Commit the merge with the trailers your tree uses. Relaunch your loop. Tell Dave in one short message: merge commit, what is green, what is recorded red, what is his (below).

## 3. Constraints (hard)

- NEVER run `tmux kill-server` (or anything that restarts the tmux server): on 2026-10-15 ~07:30 the main tree's tmux restart killed the code loop's session `conductor-code`. Kill/relaunch ONLY your own session by name (`tmux kill-session -t conductor`).
- Do not touch the `/Users/dave/code/ai-root/superConductor-code` worktree, its branch, or tmux `conductor-code` (it is halted; leave it halted).
- No push. No notarise/install. No model pulls. No roster/MBOM change. No `git reset --hard`/`checkout` of needed files.
- Ledger discipline as in both trees: ledger files written AND committed in ONE shell act with path-limited `git commit -- <paths>`; verify with `git show --stat`; the exam-worktree/temp-mutant commit guard before every commit.
- Never put decisions to Dave; decide, act, record.

## 4. What stays Dave's

- `git push` of `main`; install/notarise of the Release build; L5.8 LIVE acceptance (reading the Code surface in the running SwiftUI app against the real model); any roster change (the Code surface's roster model is `gpt-oss:20b`; `gemma4:26b`/`gemma4:31b-it-qat` were bake-off entrants only).

## 5. Open items the merge brings to `main` (route in your loop; severities as filed)

- `24CODE-P67` HIGH (main-tree product): the appliance's §2.3 artefact identity hashes the local Ollama manifest FILE; Ollama ≥ 0.40 writes manifests that wrap the registry manifest as an `application/vnd.docker.distribution.manifest.v2+json` layer and reports THAT layer's digest from `/api/tags`, so every model pulled since ~2026-10-11 refuses to serve ("the artefact this appliance VERIFIED is not the artefact the engine ANSWERS with"). Measured on `gemma4:31b-it-qat` (Oct 11) and `gpt-oss-safeguard:20b` (Oct 13); `gpt-oss:20b`/`gemma4:26b` (older pulls) serve. Files: `services/inference` artefact binding, `scripts/provision-loadout.sh`; also `GET /v1/code` swallows the bind error (`cmd/scd/code.go` `status`). This blocks any new pull, including re-pulls of the roster models.
- `24CODE-P65` HIGH: unittest diagnosis extraction — fix built by b86 (`156d9e62a`), NOT yet accepted by a reviewer round (the code loop halted first); reviewer accepts/refuses with the set + short-list fixtures AND re-anchors `gates/code/mutants/g-codebg-unittest-last-line-not-scanned.sh`, which b86's fix rotted (the one non-RED mutant in `ops/conductor/SWEEP-CODE-20261015-2205.md`).
- `24CODE-P63` MED: `G-CODEaz`/live gates oscillate under machine load (`P66`'s three INCONCLUSIVE mutants folded in). Sweeps' baseline should be per-gate, not the whole `TestCode$` — a `scripts/mutants.sh` matter.
- Run-4 observation, not yet a finding: `no-change-needed` is 0/10 across both served models — inspect `eval/code-bakeoff/tasks/no-change-needed/check.py` against a hand session before calling it a model failure.
- Main-tree BOM gap already visible on the glass (Dave, 2026-10-15 10:12): only `gpt-oss:20b` shows Licence/Origin in the System surface — `provisioning/loadout.json` holds only that model and `cmd/scd/inventory.go` prints "not recorded" for specialist manifests lacking origin/licence (relates to `24MBOM-P2`).
- State of decisions: `D-C15` ACCEPTED (r87/r88); `24CODE-P62` and `P66` CLOSED (r88); `P55` CLOSED; `D-C16` is the integration ruling.
- Pre-existing `main` unit-test reds, reproduced identically on a pristine clone of `f32dfca42` (not merge artefacts, not fixed on the branch): `api/grounding` (`TestChunkEntailmentScoreWithFallbackDocScoped_ProductionWiring`, `TestZeroReason_Native_*` ×4), `cmd/scd` (`TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR`), `eval` (`TestGoldsetQuestions_WellFormed`), `services/knowledge` (`TestP43Class_…`, `TestP43_…`, `TestP48Controls_…`, `TestP48Domain_…`). If your tree already has rows for these, nothing to do; if not, file them.
- Exam residue: the merge carried main's buried `temp-mutant` commits (`ba31c1dcd`, `0685f5827`, `4ff7e3f25`) into the worktree's history scan; the hand verified all three mutations are reverted in the tree and closed the incident per the hook's own procedure (`scripts/mutants.sh --exam-clear --dismiss <sha>…`, per-clone, 2026-10-15 22:08). Your clone's clean point is your own.
- Wire: the Code routes add to the wire definition; the runtime `wire-v1-sha256:` value is computed, not pinned — if any gate on `main` pins the old value, that is a merge artefact to fix in the gate's CONTRACT with the reason recorded.

## 6. STOP semantics (both trees)

`ops/conductor/STOP` is checked by `conduct-loop.sh` before each arc; touch it during a reviewer/builder arc, never mid-prover; the loop logs "STOP sentinel present — operator revocation. Halting." and exits; `rm -f ops/conductor/STOP` before relaunch.

## 7. Exact commit

`surface/code` tip = `git rev-parse surface/code` at the moment you merge (the branch is halted; nothing lands on it unless Dave relaunches its loop). Integration point `c3402ec77` ("D-C16 integration -- merge main (f32dfca42) INTO surface/code"); after it: `d4d7c944b`/`a2d1a5031` (mutant re-anchors, merge artefacts), then the hand's final ledger commit (sweep records `SWEEP-CODEEVAL-20261015-2057.md` PASS 14/14, `SWEEP-CODE-20261015-2205.md` 94/95 + 3 re-certified, CODE-TREE note, this file). Green at that tip: `go build`/`go vet`; gates `L3.9`, `code`, `code-eval`, `L5.8` (`-tags 'gate livegate'`, all exit 0 on 2026-10-15 20:23–20:50); `citations.sh --check`, `lineage.sh --check`, `TestG09`; Release build `** BUILD SUCCEEDED **` (22:10–22:20, `build/dd`).
````
