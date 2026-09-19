# TODO — `24LINEAGE-P2` / `gates/lineage-census` (builder)

Builder lane, delegated (`docs/00` §6, 2026-09-19). Implementation file: `scripts/lineage.sh` only.
Gate: `go test -tags gate -count=1 ./gates/lineage-census/` (scoped — never bare `./gates/...`).
Gate at start (REVIEW-r155): 7 of 12 top-level tests RED.

## Plan (one commit per green where separable; all in `scripts/lineage.sh`)

1. [x] G-LIN-e.2 — `find`'s exit status is checked; an unreadable directory is CANNOT ANSWER.
2. [x] G-LIN-f — `--live`: `ollama list` status captured (no `| awk || cannot` masking); empty output is CANNOT ANSWER.
3. [x] G-LIN-c — exemptions are exact path shapes: root-level `gates vendor build node_modules archive .wip-parked`,
       and `ops/<x>-evidence/` at exactly the second segment. Walk relative to `--root`.
4. [x] G-LIN-d — walk `.swift justfile Makefile Modelfile .plist .yaml .yml .toml .jsonl .env`; DISCLOSE `.txt .md`
       in a `LINEAGE: not walked:` line.
5. [x] G-LIN-g — `LINEAGE: evidence-zone bindings: <n>` (files, not lines; gates/ not counted; zero stated).
6. [x] G-LIN-a — widen `DENY` by family (org tokens + distinctive names), bounded short tokens; G-LIN-b collision
       controls must stay green.
7. [x] Real tree: `sh scripts/lineage.sh --check` still `violations=0`; citations; tripwire; TestG09.

## Constraints

- Never write `gates/`. Never background a sweep. Add paths explicitly (no `git add -A`).
- `find` exit status on an unreadable directory must be MEASURED on this box's `find`, not assumed.

## HOLES

See REPORT-lineage-census.md ## HOLES (7 recorded; #1 self-path skip ungated is the one to weigh first).
