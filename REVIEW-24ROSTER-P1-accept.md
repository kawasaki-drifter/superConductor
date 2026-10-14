# REVIEW — ACCEPT `24ROSTER-P1`: `gates/roster`, the served roster at cold boot — mutant pass

## 0. Orientation

`git log --oneline -3` at start: newest `9b0777936` (BUILDER report for `gates/roster`, all three gates
green, `## HOLES` recorded). `b4bfdbd46`/`25f5ea721` are r294's gate and the builder's build. No
`REVIEW-*.md` for this unit existed past r294 (which only authored the gate; it explicitly deferred the
mutant pass — "No mutant pass owed this round… applies once the builder has greened it, not at
authoring"). Confirmed GREEN myself before writing anything:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGROST ./gates/roster/...
  TestGROSTa_ColdBootWithLoadoutServesRoster     PASS
  TestGROSTb_ColdBootWithoutLoadoutServesEmpty   PASS
  TestGROSTc_RefreshAfterLoadoutBootStillSwaps   PASS
```

`gates/roster/mutants/` did not exist — Phase A (ACCEPTANCE, §2) per `PROMPT-REVIEW.md`. Read the
implementation only now, with the gate frozen and green.

## 1. What I built — three mutants, one per gate

- **`g-rost-a-delete-boot-time-read.sh`/`.gate`** — deletes the boot-time `SC_LOADOUT` read entirely
  (`cmd/scd/main.go:854-860`), reproducing the exact `24ROSTER-P1` defect the fix closed: `s.loadout`
  stays the unconditional empty `Manifest()`. Targets `TestGROSTa_ColdBootWithLoadoutServesRoster`.
- **`g-rost-b-fabricate-default-when-unset.sh`/`.gate`** — adds an `else` branch to the boot-time `if`
  that stores a hardcoded one-entry manifest when `SC_LOADOUT` is UNSET — the docs/04 #2/#6
  "fabricates a state it never measured" shape the control (`-b`) exists to catch. Leaves `-a`'s own
  branch untouched, isolating the control from the defect it controls for. Targets
  `TestGROSTb_ColdBootWithoutLoadoutServesEmpty`.
- **`g-rost-c-refresh-shadowed-by-boot-loadout.sh`/`.gate`** — guards `provision_refresh_dark.go`'s
  final `s.loadout.Store(&served)` on `SC_LOADOUT` having been UNSET at boot, reproducing the shadowing
  shape `CONTRACT.md`'s "Why `-c` and not just `-a`" section names: a box provisioned via `SC_LOADOUT`
  would answer a `/v1/provision/refresh` call 200 while the served roster silently never changes.
  Targets `TestGROSTc_RefreshAfterLoadoutBootStillSwaps`.

Each `.sh` verifies the mutation lands against CODE (not comments), before and after.

## 2. My own error, caught before it shipped

`g-rost-a`'s first-draft check (both pre- and post-condition) grepped for the single line
`if loadoutPath := os.Getenv("SC_LOADOUT"); loadoutPath != "" {` — **not a unique anchor**:
`activateEntail` and `activateRerank` (same file, lines 1538 and 1593) open with the byte-identical
guard for an unrelated purpose (entailer/reranker artifact pinning). Running it via
`sh scripts/mutants.sh --apply` reported "the mutation did not apply" even though the real multi-line
block at line 854 WAS deleted — the post-check's own grep was matching one of the other two
unrelated occurrences, a false negative in the mutant's own verification, not in the mutation. Fixed by
keying both checks on the boot-time block's own unique log text (`"could not populate served roster at
boot"`), which appears nowhere else in the file. Re-verified RED after the fix. Recording this because
it is exactly `PROMPT-REVIEW.md` §0's standing warning — "you are subject to the same rule… expect to be
wrong" — applied to my own mutant, not the builder's code.

## 3. `--apply-all` result, verbatim

```
mutant applied: cmd/scd/main.go's boot-time SC_LOADOUT read is deleted; s.loadout stays the empty Manifest()
  g-rost-a-delete-boot-time-read.sh: RED  (gate TestGROSTa_ColdBootWithLoadoutServesRoster caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: cmd/scd/main.go stores a hardcoded non-empty roster when SC_LOADOUT is unset
  g-rost-b-fabricate-default-when-unset.sh: RED  (gate TestGROSTb_ColdBootWithoutLoadoutServesEmpty caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: cmd/scd/provision_refresh_dark.go skips reopening the served roster on refresh when SC_LOADOUT was set at boot
  g-rost-c-refresh-shadowed-by-boot-loadout.sh: RED  (gate TestGROSTc_RefreshAfterLoadoutBootStillSwaps caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Ran in the foreground to completion, as a single sweep (`sh scripts/mutants.sh --apply-all gates/roster`),
after first verifying each mutant individually via `--apply` (not trusted from the `--apply-all` summary
alone). `git status --short cmd/scd/main.go cmd/scd/provision_refresh_dark.go` empty both before the sweep
and after — the runner's own revert is exact.

**`24ROSTER-P1` is DONE.** `gates/roster` is accepted: three frozen gates, each with a mutant that
deletes the real thing it guards, each confirmed RED-from-GREEN by the sanctioned runner, not by my word.

## 4. The builder's `## HOLES`

From `REPORT-24ROSTER-P1-boot-roster.md`:

- *"No new mutant exists yet… the reviewer's to write at acceptance."* — Resolved by this review (§1-3).
- *"A malformed `SC_LOADOUT` today produces TWO different outcomes depending on which consumer reads it
  first… worth a second set of eyes."* — Read `wireVerbs`'s call order against the builder's own line
  numbers: `wireVerbs` (which `log.Fatalf`s on a malformed `SC_LOADOUT`) runs at `main.go` line ~1004+,
  strictly after the roster population at line 854, so on the CURRENT code path the fatal always fires
  first in practice, exactly as the builder described. This is a real latent divergence (if `wireVerbs`'s
  call ever moved earlier, the roster's silent degrade-to-empty would become the only visible failure
  signal instead of a process crash) but it is NOT a new externally observable property of `24ROSTER-P1`
  as specified — `CONTRACT.md`'s own Holes section already named this exact construction constraint
  ("reuse the already-validated read, don't re-derive... not a frozen assertion here") before the builder
  built anything, so the builder's choice (reuse, log-and-stay-empty, never a second fatal path) matches
  what was asked for. Not gated here, for the same reason `G-GO-adapter-d` wasn't gated by direct
  construction-constraint reasoning (r293, cited by both the CONTRACT and the builder). Deferred — if
  `wireVerbs`'s ordering ever changes, this is a fresh finding at that time, not a hole in THIS unit.
- *"The CONTRACT's own recorded Holes (digest/lineage fields…) are unchanged by this build"* — confirmed;
  those remain `H-L57-1`'s scope, untouched by `24ROSTER-P1`, as designed.

## 5. What the builder was right about

Reused `rosterManifestFromLoadout` verbatim rather than re-deriving the parse, exactly as the CONTRACT's
Hole asked, and the REPORT said so plainly rather than silently complying — that channel stayed honest.
The one-line diff at `main.go:854-860` is the minimal fix the CONTRACT called for: no re-derivation, no
new failure mode invented, composes with Q2 (confirmed by `-c` itself, not by the builder's claim alone).

## 6. My own errors, named

- §2 above: a non-unique grep anchor in my own first-draft mutant produced a false "did not apply"
  verdict against a mutation that had, in fact, landed correctly. Caught before any mutant was recorded
  as passing, by actually reading the surrounding file for other occurrences rather than trusting the
  runner's one-line verdict.

## 7. Next

Acceptance debt is now clear for this unit. Per the arc-slot-2 "keep the builder fed" rule (r294 §0):
RED-and-waiting units after this acceptance: `gates/grounding-absence-scope` (still D-40-blocked, per
r293/r294's own orientation — not builder-actionable until the operator's `docs/07` reframe lands). That
is fewer than two RED units, so the next reviewer round should author the next unblocked gate per the
ADDENDUM's pinned order rather than stopping here.
