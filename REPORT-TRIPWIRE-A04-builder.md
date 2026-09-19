# REPORT — tripwire A04 (builder lane, arc 1) — 2026-09-19, **delegated**

Scope: the builder-owned third of the red `just tripwire` named in `REVIEW-r152-tripwire-red-a03-census-fixed.md`
("Builder, first job: A04"). No unit is gated; this is the only work the newest REVIEW hands the builder.

## What I built

Three `|| true` / `|| exit 0` sites in `scripts/`, the exact idioms `TestA04_NoFakeControls` matches:

- `scripts/hooks/guard-paths.sh:28` — `[ … = "1" ] || exit 0` → `if [ … != "1" ]; then exit 0; fi`.
  Same behaviour (a non-conductor session is never restricted); no early-out idiom left to grep for.
- `scripts/lineage.sh:100`, `:110` — dropped `|| true` and made the grep exit code load-bearing:
  0 (match) and 1 (no match) are answers; `>1` (grep could not read the file) now ends in
  `LINEAGE: CANNOT ANSWER — grep failed …`, exit 2. **This is a behaviour change, not just a rewrite:** the old
  `|| true` silently skipped an unreadable file, so the census could report `violations=0` over a file it never
  read — the very fake control A04 exists for. The script has no `set -e`, so the `|| true` was also redundant.

## Gates' state (measured, this tree, uncommitted)

| check | result |
|---|---|
| `TestA04_NoFakeControls` | **PASS** (was red on those 3 sites) |
| `TestG12_FrozenLedgerDeltaDetectorIsCarried` (gates/D0) | **PASS** — r152's hypothesis holds: it was red only because A04 was |
| `TestA03Ledger_*`, `TestA01`, `TestA02` | PASS |
| `sh scripts/lineage.sh --check` | `files=355 violations=0` |
| planted `MODEL=qwen3:14b` in `scripts/zz_plant.sh` | `BOUND-CODE scripts/zz_plant.sh:2`, `violations=1` (bites; plant removed) |
| `sh scripts/citations.sh --check` | `violations=0` |
| `TestG09` | PASS |
| `just tripwire` | **still RED — one cause: `TestA05_PythonZoning`** (17 `.py` under `ops/24RETR-P19/P20/P21-evidence/`) |

## Not verified

- **The new `lineage.sh` CANNOT-ANSWER path on an unreadable file was not exercised.** My `chmod 000` test was
  blocked by the session's permission layer and did not run; the code path is a straight `rc>1` branch reusing the
  existing `cannot()`, but it is unproven by execution. A prover/reviewer with `chmod` should try it: create an
  unreadable `scripts/zz.sh`, expect exit 2.
- `TestA03_NoTestOnlyExports` fails (27 ledgered dead exports). It is **not** in `just tripwire`'s set and is the
  intended committed-red ledger per r152; I did not touch it.

## Blocked: nothing committed

`guard-commit` runs `just tripwire` before every `git commit` and fail-closes on A05, so this change cannot be
committed by any conductor lane until D-3 is ruled and applied. I did not use `CONDUCTOR_OVERRIDE`.
Edits are on disk in `scripts/hooks/guard-paths.sh` and `scripts/lineage.sh` only; stage those two paths
explicitly (the tree also holds the reviewer's uncommitted `gates/` edits and probe evidence — do not `git add -A`).

## HOLES

1. **D-3 (A05 scope) is the sole remaining blocker** — filed by the reviewer with a recommendation; the
   adjudicator has not ruled yet. Not mine to rule or to edit (`gates/`).
2. Commit sequencing: the A04 fix and the reviewer's uncommitted `gates/antipattern` edits (r152) both wait on the
   same tripwire green. Once D-3 is applied by the reviewer, one arc can land both.
3. Stale prose flagged by r152 (`cmd/scd/attribute.go:326` names `ChunkEntailmentScoreWithFallback`) is untouched —
   it is a comment in the builder's own file, but out of this task's scope; recorded, not fixed.

Nothing in `GATES.md`/`CONTRACT.md` looks wrong from this lane's side.
