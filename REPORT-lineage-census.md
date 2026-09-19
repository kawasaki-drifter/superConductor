# REPORT — `24LINEAGE-P2` / `gates/lineage-census` (builder)

Builder lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19). Everything here is
**delegated**, not operator-reviewed. **Not done, not accepted** — the reviewer's mutant pass is what makes green
sufficient (`PROMPT-BUILD.md` §3). I touched `scripts/lineage.sh` and `TODO-lineage-census.md` only; no `gates/`,
`justfile`, `docs/`, or `OPEN-FINDINGS.md`.

## What I built (`scripts/lineage.sh`, one file)

| gate | what changed |
|---|---|
| **G-LIN-e** unreadable dir | `find`'s own exit status is captured; non-zero → `CANNOT ANSWER` (exit 2, no summary). Previously the status was discarded and `violations=0` was printed over a directory never opened. |
| **G-LIN-f** dead daemon | `listing=$(ollama list) \|\| cannot …` — the status is ollama's, not `awk`'s. An empty listing (not even the header) is also CANNOT ANSWER. |
| **G-LIN-c** exact shapes | The walk runs from `--root` with relative paths: `-path ./gates` (root only), likewise `vendor build node_modules archive .wip-parked`; `.git` alone stays name-keyed at any depth. `ops/<x>-evidence/` is classified in the loop by its **second path segment** (`case`'s `*` spans `/`, so the segment is cut out first). The script skips itself by its exact path, not `! -name lineage.sh`. |
| **G-LIN-d** file types | Now walked: `.swift .plist .yaml .yml .toml .jsonl .env .env.* justfile Justfile Makefile makefile GNUmakefile *.mk Modelfile*`. `.jsonl` uses the JSON key rule; the rest use the code rule with `#`, `//`, `<!--` as comment leaders. **Disclosed** on a `LINEAGE: not walked:` line: `.md .txt` and *every other type not named* (`.log .diff .tmpl .pbxproj` and extensionless files). |
| **G-LIN-g** evidence zone | `LINEAGE: evidence-zone bindings: <n>` on every exit-0/1 run, zero included. Counts **files** (not lines) that carry a binding under `ops/<x>-evidence/`; `gates/` is not counted. Exit code untouched. |
| **G-LIN-a** spellings | `DENY` split into a DISTINCTIVE tier (org ids and family names, matched anywhere) and a SHORT tier (`bge- gte- bgem3 bge_ gte_ yi[-:]…`, matched only in a model-name shape). Where a family publishes under an org id the org id is the token (`inclusionai`, `stepfun`, `bytedance`, `rednote`, `wan-ai`…), so no English-word name (`ring`, `step`, `seed`, `dots`, `moon`) is ever added. |

## Gate state (commands run, all foreground, scoped)

```
go test -tags gate -count=1 ./gates/lineage-census/        # ok — 12 of 12 top-level, 230 subtests PASS, 0 skip/fail (~21s)
sh scripts/lineage.sh --check                              # files=371 json-bindings=10 violations=0; evidence-zone bindings: 2
sh scripts/citations.sh --check                            # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                                              # deterministic subset GREEN
```

Real-tree effect of greening: `violations=0` before and after (355 → 371 files walked, 4 → 10 json-bindings — the
delta is the newly-walked types). The evidence zone reports **2** files with a binding today.

**Recorded reds:** the gates were RED at `563a9cc5a` per `REVIEW-r155` (7 of 12 top-level tests; I did not re-run
the pre-change state myself). Mutants are the reviewer's (`gates/lineage-census/mutants/` does not exist yet).

## HOLES

1. **The exact-self-path skip is unexecuted and ungated.** I replaced `! -name lineage.sh` (skips a copy at any
   depth) with a comparison against the script's own absolute path. I tried to probe "a nested copy is judged" and
   the tool guard refused each fixture shape, so **I did not observe it bite**. No test in the exam covers it. A
   reviewer mutant that restores the name-keyed skip would stay green. Candidate gate: a fixture holding a copy of
   the script at `svc/lineage.sh` must be walked and red (it carries the family list).
2. **`not walked:` is now open-ended by design, and that is a choice.** §4 asked for "each type walked or
   disclosed"; a closed list of 11 types cannot be the whole property (`.ipynb`, `Dockerfile`, `.cfg`, `.ini`,
   `.conf`, extensionless scripts such as `scripts/hooks/pre-commit`, `.tmpl`, `.prompt` all exist or could). I
   disclosed "every other type" rather than enumerate. Measured in the real tree outside the exempt zones: `.log`
   48, `.pyc` 18, `.diff` 12, `.png` 11, `.entitlements` 2, and one each of `.tmpl .sb .prompt .pbxproj` and an
   extensionless hook. None was inspected for a binding. If the operator wants an *extensionless-shell* walk
   (shebang sniff) that is a scope decision, not mine.
3. **Widened distinctive tokens are my judgement, not the table's.** Beyond what G-LIN-a needs I added `alibaba`,
   `tencent`, `baidu`, `baai`, `zhipu`, `sensenova`, `iflytek`, `telechat`, `tigerbot`, `flagembedding`, `glm`
   (unbounded). A non-model line naming Alibaba/Tencent/Baidu in walked code would now red (measured zero in the real
   tree). `glm` unbounded would red a C++ `glm::` (OpenGL Mathematics) reference — none exists in the walked types
   today; if one lands, the fix is a bounded `glm`, not dropping the family. The list "never shrinks without a
   `docs/00` §6 row", so I widened rather than tuned to the table.
4. **Comment leaders are single-line only.** `#`, `//`, `<!--` at line start. A `/* … */` block, a Swift `///` (covered
   by `//`), or a multi-line `<!-- … -->` plist comment's continuation lines read as bindings. No walked file
   trips this today; a false positive there is a loud red (safe direction), not a miss.
5. **`ollama cp` aliasing is still not judged** (`REVIEW-r155` hole 1 — `--live` sees the tag, not the parent). Not
   touched; `ollama show` protocol is a design the reviewer said it would not invent in a fake.
6. **`yi` short tier retains the old unbounded digit form** (`yi[-:][0-9]`), so `a[yi-1]` in walked code reds as it
   did before this change; measured zero in the real tree. New bounded arm (`yi[-:]<letter>`) requires a non-alnum
   before it.
7. **Not wired into `just tripwire`** — per `REVIEW-r155` this is owed to acceptance (`declaredIndex` entry), not the
   builder. I did not touch `justfile` or `gates/`.

## Anything in `GATES.md` / `CONTRACT.md` I think is wrong

Nothing that blocks. Two notes for the reviewer's row-landing:
- **§4's disclosure disjunction** is satisfied by my open-ended line; if the reviewer wants the line to name the
  *specific* types (a closed list), the contract should say so — as written it accepts either.
- **G-LIN-g's count = 2** matched my implementation's rule (files, first-hit, `gates/` excluded) on the first run;
  the reviewer's "cannot rule out my expectation of 2 is wrong in some detail" is discharged as far as this
  implementation goes.
- The published-name table needed **no corrections**: every name in it is caught by an org or family token. I could
  not verify any spelling against a live registry (no network by rule) — same caveat as `REVIEW-r155` hole 3.

## Exact commands

`go vet` was not run on the gate (reviewer's file). Everything above was run foreground from the repo root; the
single `cp /tmp/…` backup I attempted was refused by the tool guard, so the pre-change script is recoverable only
from git (`git show HEAD:scripts/lineage.sh`).
