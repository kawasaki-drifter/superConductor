# REVIEW r152 — the tripwire is RED at HEAD `810a1c1bd`; one of three causes was the exam's own bug and is fixed, the other two are not the reviewer's to fix

Under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19); everything below is **delegated**,
not operator-reviewed. Arc 1, reviewer lane. **Nothing is committed**: `guard-commit` fail-closes on the very
red this report is about, and I did not use `CONDUCTOR_OVERRIDE` (it is the operator's bypass, not mine).

## Phase triage

Not A/C: `24RETR-P21` is a builder campaign whose Phase 1 fired its own off-ramp (`ops/24RETR-P21-evidence/
REPORT-24RETR-P21-phase1.md`) — nothing to gate, and no next QUEUED unit is gateable while it is parked.
Not D either: `just tripwire` is red, and `CONDUCTOR-RUNBOOK.md` names greening it as arc 1's first job. So
this is B-shaped work — the part of the red that lives in `gates/`.

## The red, decomposed (measured, `just tripwire`)

| red | who owns it | disposition |
|---|---|---|
| `TestA03Ledger_TheStandingSetIsFrozen` (ledger 20 → dead set 25) | **reviewer (gates/)** | **FIXED below** |
| `TestA04_NoFakeControls` — `scripts/hooks/guard-paths.sh:28`, `scripts/lineage.sh:100`, `:110` | **builder** (scripts/) | **OWED — builder's first job** |
| `TestA05_PythonZoning` — 17 `.py` under `ops/24RETR-P19/P20/P21-evidence/` | **ruling needed** | **D-3 filed** |
| `TestG12_FrozenLedgerDeltaDetectorIsCarried` (gates/D0) | derived | its teeth run `TestA04_NoFakeControls` alone; red *because A04 is red*. Not verified to clear once A04 does — **hypothesis, not measurement** |

`citations.sh` census: `violations=0`. Everything else in `just tripwire` executed green.

## What I did — the A03 ledger, and it was two different things

**1. A census bug (mine to fix). `a03DeadSet` credited `ops/*-evidence/` probes as production callers.**
`24RETR-P19`'s `ops/24RETR-P19-evidence/mechanism-probe/replay_entity_guard.go` and `24RETR-P20`'s
`ops/24RETR-P20-evidence/characterise_wall.go` are `package main` measurement harnesses that import the
product. They call `grounding.ExtractEntityWords` and `grounding.ChunkMentionsAllEntities`, so the census read
both as wired and the frozen-ledger gate reported them `REMOVED` — *"probably good news."* It was not: both
still have **zero** production callers (checked: every non-`ops/`, non-test reference is a doc comment or the
declaration), and the ledger's own existing rows for them say so. `walkGo` skips `gates/` and `eval/` but never
`ops/`. Fix: `a03DeadSet` now skips every `ops/` file on **both** sides — no reference credits a symbol and no
`ops/` declaration becomes a dead-export candidate (skipping only references would have turned every
ops-internal exported helper into a new dead entry). One edit, `gates/antipattern/antipattern_test.go`.

**2. Seven genuinely new dead exports (recorded, per the gate's own text).**
Mechanism found, not assumed — the gate warns an addition is "usually an existing symbol whose caller was
removed": `24RETR-P19` (`56efcee6f`) and `24RETR-P20` (`ed6b469ea`) moved the two production call sites
(`services/agent/backing.go:159-161`, `cmd/scd/attribute.go:376-378`, both function-value assignments) from the
plain `...WithFallback` wrappers to their `...DocScoped` / `...DocScopedReason` twins. That orphaned six
wrappers; `PremisesCertified` is separate — landed ahead of its consumer on purpose by `0c1f2217f` (D4
instrument; its own header says "NOT WIRED INTO ANY SERVING PATH", D1 unbuilt). All seven are now `a03Ledger`
rows with per-symbol reasons in `g_a03_ledger_test.go`. The six wrappers are recorded the same way the ledger
already records `ChunkMentionsAllEntities` and `WholeChunkBacksClaim` (superseded by their own widening) —
that is precedent, not a new ruling. **Deletion is the equally honest alternative and stays open to the
builder lane**; each deletion discharges its row, and the gate will say so (`REMOVED`).

Result: dead set 27 = ledger 27. `TestA03Ledger_TheStandingSetIsFrozen`, `TestA03RootExport_CreditsCrossPackageCaller`,
`TestA01_…`, `TestA02_…` green.

## Mutant, and the sweep — verbatim, and NOT a pass

New: `gates/antipattern/mutants/a03ledger-b-ops-evidence-launders-a-caller.{sh,gate}` — a new production export
whose only caller is a probe under `ops/`. (A self-mutant reverting the skip is impossible: the runner refuses
a mutant that edits the gate dir it certifies.)

```
$ sh scripts/mutants.sh --apply-all gates/antipattern
  a03ledger-a-…sh: SELF-MUTATION — the mutant modified the gate dir it is certifying (gates/antipattern):
           gates/antipattern/antipattern_test.go
           gates/antipattern/g_a03_ledger_test.go
  a03ledger-b-…sh: SELF-MUTATION — (same two files)
  a04-fake-control-in-script.sh: INCONCLUSIVE — the gate was already failing on the UNMUTATED tree
MUTANT PASS FAILED
```

**The sweep certifies nothing yet, and that is because my gate edits are uncommitted** (the runner reads a
dirty gate dir as the mutant editing itself — known, and `a03ledger-a` reads the same way, so it is not a
defect of `-b`). It cannot be committed until A04/A05 clear. **The `--apply-all` pass is OWED to the first
reviewer arc after the tripwire greens; unit `gates/antipattern` is not accepted by this report.**

What I measured instead, by hand, applying the mutant's own two edits and reverting them (tree verified clean
after: `api/prompts` unmodified, probe dir removed):

- **Arm 1 — exclusion present, mutation applied:** RED, `ADDED api/prompts/MutantOpsOnlyExport`, ledger 27→28.
- **Arm 2 — exclusion disabled, same mutation:** the gate is *also* red, but on the two real laundered symbols
  (`REMOVED ChunkMentionsAllEntities`, `ExtractEntityWords`), and `MutantOpsOnlyExport` is **absent** from
  `ADDED` — it was credited by the probe exactly as the real two were. **So arm 2 is confounded**: the gate
  cannot show the mutant *surviving* while the real defect is still red, and under `--apply-all` it would read
  INCONCLUSIVE, not SURVIVED. The mutant demonstrates that the ops-only caller is laundered without the fix and
  caught with it; it does not independently certify the fix by survival. The certification of the fix is the
  fact that the two real symbols return to the dead set.

## Holes and things not to lose

1. **Builder, first job: A04.** Three sites, all `|| true` / `|| exit 0` over a `grep`:
   `scripts/hooks/guard-paths.sh:28` (`[ "${CONDUCTOR:-0}" = "1" ] || exit 0` → an `if … then exit 0; fi`) and
   `scripts/lineage.sh:100`, `:110` (`grep … > "${hits}" 2>/dev/null || true`). The gate is a literal substring
   match and I did not touch it: these are the exact idioms `docs/03` calls a fake control, and an early-out
   guard can be written without one. Note memory's standing caveat that `grep -c` under `set -eu` needs a
   non-`|| true` form — `if grep …; then :; fi` is the drop-in.
2. **D-3** (A05) is filed with a recommendation; I did not apply it. Applying it would be ruling on it.
3. **Stale prose in the builder's files, not mine to edit:** `cmd/scd/attribute.go:326` still names
   `ChunkEntailmentScoreWithFallback` as the scorer; the `WholeChunkBacksClaim` ledger row says
   `WholeChunkBacksClaimWithFallback` "IS called" — true when written, false since `56efcee6f` (annotated in place).
4. **Process gap worth the auditor's eye:** two sibling reds (A03 ledger from P19/P20, A05 from P19/P20/P21
   evidence) landed with `24RETR-P19`/`P20` and were not caught at their acceptances. `REVIEW-24RETR-P20-accept.md`
   records `citations.sh` and package tests, not `just tripwire`. The commit message of `810a1c1bd` says the red
   pre-dates the delegation; I confirm the A03 half is P19/P20-era, and I did not bisect A05.
5. **Not verified:** that `TestG12_FrozenLedgerDeltaDetectorIsCarried` clears once A04 does.

## My own errors, named

- **I put a Go backup of `api/prompts/prompts.go` under `build/`** to guard the mutation. The census walked it as
  production code (`ADDED build/r152-bak/Get`, `…/Names`), reddened the ledger gate on the "unmutated" tree, and made
  the first sweep report INCONCLUSIVE for a reason that was entirely mine. Caught from the runner output, removed,
  re-run. Lesson for a reviewer working in this tree: a scratch copy of `.go` inside the repo is *in the census*;
  keep backups as `.patch` or outside the walk.
- The first version of the ledger edit anchored on the wrong indentation of the closing brace and failed to apply;
  no effect, but the diagnostics that followed were noise, not signal.
- I could not use `/tmp` for backups (outside the session's allowed directories) — recorded because a future
  reviewer should not budget for it.

## Files changed (uncommitted)

`gates/antipattern/antipattern_test.go` (ops/ exclusion in `a03DeadSet`) ·
`gates/antipattern/g_a03_ledger_test.go` (+7 rows, reasons) ·
`gates/antipattern/mutants/a03ledger-b-ops-evidence-launders-a-caller.{sh,gate}` (new) ·
`ops/conductor/DECISIONS-PENDING.md` (D-3) · this file.
