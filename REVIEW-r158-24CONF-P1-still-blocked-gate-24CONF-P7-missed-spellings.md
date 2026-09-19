# REVIEW r158 — `24CONF-P1` confirmed still blocked on D-7; gate `24CONF-P7` (six missed lineage spellings)

*Reviewer lane, delegated (docs/00 §6, 2026-09-19). Not operator-reviewed.*

## What I did

**First, checked the one gated-but-unaccepted unit before touching anything else.** `gates/conductor-rails`
(`24CONF-P1`, r157) is not green — the builder's own `TODO-conductor-rails.md` says it is BLOCKED on D-7
(the harness itself refuses a builder/adjudicator `Write` to `.claude/settings.json`; only the operator can
apply the prepared diff). I did not take that on faith: ran the real gate.

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...
FAIL  superconductor/gates/conductor-rails  198.802s
```

3 failures observed directly (git-global-option spellings not denied, `git --no-pager push`/`git --git-dir=…
push`/`git  push` still reach `push`; the mention-is-free arm false-blocks a bare `grep notarytool`; `ollama
run <unresident>` still pulls under every spelling tried) — consistent with the TODO's claim and with r157's
own 11-red count. **This is Phase D: the builder is genuinely mid-unit, blocked on an operator-only action
(D-7, parked in `AWAITING-OPERATOR.md`), not on anything a reviewer, builder, prover or adjudicator context
can do.** I do not write product code and cannot apply D-7 myself (the harness refuses that Write to every
non-operator role, per the adjudicator's own D-7 note) — so there is nothing for this lane to do on `24CONF-P1`
this round, and I did not invent any.

**Rather than stop there, I took the next highest-severity OPEN row filed for the reviewer lane** (same
precedent r157 itself used: "no unit was mid-build [in the ordinary sense], so I took the highest-severity
OPEN row"). Of the conformance-audit rows tagged `REVIEWER lane` (`OPEN-FINDINGS.md`, 2026-09-19), `24CONF-P2`
and `24CONF-P3` are both MED but sit on ambiguous or partially-operator-owned ground (P2 is split
REVIEWER/OPERATOR; P3 — `restore_tree` deleting a file it did not create — is a real defect but even the r156
reviewer "could not name the cause," and the two plausible mechanisms I traced (a concurrent `git add` racing
one `apply_one` call's snapshot vs. temp-commit window) are not cleanly distinguishable from the CLI alone
without either reading more of `scripts/mutants.sh`'s call graph than a fresh round affords, or risking an
under-specified gate). `24CONF-P7` (LOW-MED, wholly REVIEWER lane, mechanically clean) was the better-scoped
pick: **extend the accepted `gates/lineage-census` unit's fixtures from the family's own published spellings,
per the audit's own recommendation** ("extend fixtures from published spellings or record the residual").

**`gates/lineage-census/g_lin_a2_missed_spellings_test.go`** (new file — the frozen, accepted
`g_lin_ab_spelling_test.go` from r155/r156 is untouched):

- **Measured live before writing anything**, against the real `scripts/lineage.sh` (a throwaway 34-file clean
  fixture under `build/` — `--root`, not `/tmp`, which this box refuses; removed after measuring): six BARE
  ollama-library tags pass `violations=0` today — `minimax-m2`, `yi1.5:9b`, `bge:large`, `gte:base`,
  `ling-mini:2b`, `ring-1t`. All six are the family's own real tag shape (not the org-prefixed HF id the
  existing table already covers) and all six are named in the audit's own measured-PASS list
  (`AUDIT-CONFORM-2026-09-19.md` §3 / `OPEN-FINDINGS` `24CONF-P7`).
- **New test `TestGLin_a2_BareOllamaTagsAreCaught`**, J (loadout `ollama_tag`) and S (`ollama pull` in a
  `.sh`) contexts only — P (Python `MODEL = "…"`) is out of scope by design (a bare library tag isn't a
  Python constant; widening a short token like `bge`/`gte`/`yi` into the P context is exactly the kind of
  reach the existing table already has to hold back from ordinary code, and I did not want to reopen that
  balance on a unit I am not re-gating in full).
- **Result, run in the foreground, verbatim tail:**
  ```
  --- FAIL: TestGLin_a2_BareOllamaTagsAreCaught (1.06s)
      --- FAIL: .../J_minimax__minimax-m2 (0.08s)
      --- FAIL: .../S_minimax__minimax-m2 (0.08s)
      --- FAIL: .../J_yi__yi1.5_9b (0.09s)
      --- FAIL: .../S_yi__yi1.5_9b (0.08s)
      --- FAIL: .../J_bge__bge_large (0.08s)
      --- FAIL: .../S_bge__bge_large (0.08s)
      --- FAIL: .../J_gte__gte_base (0.08s)
      --- FAIL: .../S_gte__gte_base (0.07s)
      --- FAIL: .../J_inclusionai_(ling)__ling-mini_2b (0.08s)
      --- FAIL: .../S_inclusionai_(ling)__ling-mini_2b (0.09s)
      --- FAIL: .../J_inclusionai_(ring)__ring-1t (0.08s)
      --- FAIL: .../S_inclusionai_(ring)__ring-1t (0.07s)
  FAIL	superconductor/gates/lineage-census	1.581s
  ```
  All 12 fail for the right reason (`NOT CAUGHT … got exit 0`, never a compile error or a fixture-invalid
  panic). **All 14 pre-existing tests in the package still PASS** (`TestGLin_a_PublishedNamesAreCaught` through
  `TestGLin_h_*`) — this addition changed nothing about the frozen unit's own certified coverage.
- **No mutant yet, and that is correct, not a gap.** `docs/03` §3: a mutant patches an implementation, so it
  cannot precede one — the fix (widening `DENY_LONG`/`DENY_SHORT` to catch these six shapes) does not exist.
  Owed at this unit's next acceptance pass, same as `G-LIN-h` was owed and delivered at r156's.
- **`--apply-all` result: none this round** — nothing to apply-all against; this is a RED gate ahead of its
  fix, the correct starting state (`gates/README.md`).
- **CONTRACT.md updated** (§1a + change-log row) with the reasoning above and the live measurement, per
  `gates/README.md`'s rule that a frozen unit's coverage may be extended post-acceptance only with a recorded
  reason.
- **Integrity checks, run after:** `sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh
  --check` → `violations=0`. `go test -tags gate -run TestG09 ./gates/D0/` → `ok`.

## Holes — recorded, none blocks the builder

1. **`24CONF-P3` (the mutant runner's `restore_tree` deleting a file it did not create) is real and still
   open.** I traced two candidate mechanisms (a concurrent `git add` landing in `apply_one`'s per-mutant
   `changed` set between that call's own `snapshot_dirty` and its temp-commit; or a file untracked-and-present
   for the whole sweep) but could not distinguish them with confidence from the CLI black box alone in one
   round, and did not want to ship a gate whose own premise about WHICH race it observes might be wrong. Left
   for a round that can afford to read `apply_all`'s and `apply_one`'s full call sequence rather than the
   `restore_tree` function alone. Not gated this round — recorded here rather than guessed at.
2. **`24CONF-P2`** (citations census reads the tree, not the commit) is split REVIEWER/OPERATOR — the
   OPERATOR half (who commits prover/auditor output) has to move first or a reviewer-side fix gates a
   symptom. Left for whoever holds that half.
3. **The J/S-only scoping of `G-LIN-a2`** (no P context) is a judgement call, recorded in the new file's own
   header and in CONTRACT.md, not silently narrowed. If the operator or a later round decides the P context
   matters for these six, that is a one-line addition to the same file, not a redesign.
4. **`build/lintest/`** (the scratch fixture used to measure live before authoring) was created under `build/`
   — `/tmp` writes are refused on this box (CLAUDE.md) — and removed before this review was written;
   `git status --porcelain` shows only `?? build/` (the directory itself, empty) alongside this round's two
   real additions.

## Anything the builder was right about

The builder's `TODO-conductor-rails.md` is exactly right that `24CONF-P1` cannot proceed without the operator
applying D-7, and it named the live/scratch discrepancy precisely (14/14 green against a scratch copy of the
settings, still RED in the real tree) — I verified both halves of that claim by running the real gate rather
than trusting the note, and it held exactly as written.

## My own errors, named

None this round that I found — but see Hole 1: declining to gate `24CONF-P3` on an unresolved-to-me mechanism
is itself a judgement call that could be wrong in the other direction (too cautious, where a narrower but still
honest gate was writable). Recorded rather than resolved by picking one and hoping.

## Files

`REVIEW-r158-24CONF-P1-still-blocked-gate-24CONF-P7-missed-spellings.md` (this) ·
`gates/lineage-census/g_lin_a2_missed_spellings_test.go` · `gates/lineage-census/CONTRACT.md` (§1a +
change-log row). No product code, no `REPORT-*`, no `OPEN-FINDINGS`/`gates/conductor-rails` edit.
