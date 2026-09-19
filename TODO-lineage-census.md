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

---

## Round 2 (`24CONF-P7`, post-acceptance extension, `REVIEW-r158`) — builder, delegated, 2026-09-19

`REVIEW-r158` gated `gates/lineage-census/g_lin_a2_missed_spellings_test.go` (new file, `TestGLin_a2_BareOllamaTagsAreCaught`, RED) — six BARE ollama-library tags the accepted census still passed: `minimax-m2`, `yi1.5:9b`, `bge:large`, `gte:base`, `ling-mini:2b`, `ring-1t`.

**Fix, in `scripts/lineage.sh` only** (§1a of CONTRACT.md, no other file touched):
- `DENY_LONG` gained `ling-mini|ring-1t` — distinctive two-token product names, same tier as `wan2\.[0-9]`/`intern-s1`; checked against `ringBuf`/`string`/`handling`/`calling`/`sibling`/`ceiling` in the frozen G-LIN-b collide fixture, none of which contain `ling-mini` or `ring-1t` as a substring.
- `DENY_SHORT`'s `(bge|gte)_` group widened to `(bge|gte)[_:]` (catches the colon-tag form).
- `DENY_SHORT` gained two boundary-anchored alternatives: `(^|[^[:alnum:]])yi[0-9]` (catches `yi1.5:9b`, where nothing separates `yi` from the digit) and `(^|[^[:alnum:]])minimax-m[0-9]` (catches `minimax-m2` without also flagging bare `minimax` — a real CS term — elsewhere).
- **Verified**: all 12 new J/S sub-tests green; all 14 pre-existing top-level tests (published-name catches, the `ringBuf`/`string`/`step3 :=` collision controls, benign tags, exemptions, disclosure, CANNOT ANSWER, `--live`, G-LIN-h) still green — this change reds nothing that was green. `sh scripts/lineage.sh --check` on the real tree: `violations=0`. `citations.sh --check`: `violations=0`. `TestG09`: ok. `go build ./...`: clean.

**BLOCKED ON COMMIT — reviewer-lane bug, not mine to fix.** `just tripwire`'s `guard-commit` pre-commit hook reds:

```
lineage-census-reach (24LINEAGE-P2) -> ./gates/lineage-census/ TestGLin_ [a-original-deny] RED (15 ran, 0 skipped, 14 declared)
TRIPWIRE NOT OBSERVED: 'lineage-census-reach (24LINEAGE-P2)' declares 14 test(s); the selection contained 15
```

This is **independent of the `DENY` fix above** — confirmed by counting `^func TestGLin_` across the package: 15 today (14 pre-r158 + the new `TestGLin_a2_BareOllamaTagsAreCaught`), regardless of whether `scripts/lineage.sh` catches the six tags or not. `REVIEW-r158`'s own integrity-check list (`citations.sh`, `lineage.sh --check`, `TestG09`) never included `just tripwire`, so the round that added the 15th top-level test never surfaced this.

The fix is a two-file, reviewer-only edit — I traced why the builder cannot do half of it:
- `justfile:314`'s `obs --label "lineage-census-reach (24LINEAGE-P2)" --want 14 ...` needs `--want 15`. This file is NOT under `gates/`, so I could edit it — but doing so ALONE does not fix anything, it only moves the red: `gates/D0/g10_tripwire_membership_test.go`'s `declaredIndex` (line ~170) hardcodes `{label: "lineage-census-reach (24LINEAGE-P2)", want: 14, run: "TestGLin_", pkg: "./gates/lineage-census/"}`, and `TestG11_EveryTripwireDeclaresWhatItObserves` (`gates/D0/g11_tripwire_referent_test.go:260`, `bindingProblems`) cross-checks the justfile recipe text against this exact struct — G0.10/G0.11 exist *specifically* to catch a `--want` changed in one place and not the other (`24TRIP-P7`/`24TRIP-P10`). Bumping `declaredIndex`'s `want` is an edit inside `gates/D0/` — forbidden to the builder (`gates/` is the reviewer's, in its entirety, per `docs/03`).
- Comment at `justfile:308` ("`TestGLin_` selects all 14 top-level tests") is also now stale, same reviewer-only reconciliation.

**Per CLAUDE.md: "Never fix a reviewer bug yourself — diagnose it precisely and hand it back."** `scripts/lineage.sh`'s fix is complete and verified but left **uncommitted** (working tree only) because the pre-commit hook blocks the commit until `gates/D0/g10_tripwire_membership_test.go`'s `declaredIndex` entry for `lineage-census-reach` is bumped `want: 14` → `want: 15` by the reviewer, in the same round as (or before) landing `justfile:314`'s `--want 15` and the stale "all 14 top-level tests" comment. Once that lands, `scripts/lineage.sh`'s working-tree diff here is ready to commit as-is — re-run the four checks above to confirm, they were all green at hand-off.
