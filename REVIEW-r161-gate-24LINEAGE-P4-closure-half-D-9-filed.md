# REVIEW-r161 — gate `24LINEAGE-P4`'s closure half (G-LIN-a5); the false-positive half hits a rail, D-9 filed

Delegated — `docs/00` §6, standing build-autonomy delegation, 2026-09-19. Continuing straight off
`REVIEW-r160` (49/49 mutants RED, `gates/lineage-census` accepted for the third time over).

## 1. What phase this was

`gates/lineage-census`'s mutant pass was green and complete (r160), so per the reviewer prompt's §2
this is phase C — gate the next unit — EXCEPT `OPEN-FINDINGS` carries `24LINEAGE-P4` (conformance
audit, prover pass 180) marked **`OPEN · REVIEWER lane — this is exactly the "next acceptance" work`**
against THIS unit, not a fresh one. A live `OPEN` row in the reviewer's lane is reviewer work
regardless of which phase the unit's own state machine says (§1 of the prompt: "the reviewer must not
… decline the work on the grounds that the file is Dave's"). Read `24LINEAGE-P4` in full before
touching anything: it names two separate, independently-measured gaps in D-8's grammar-anchor fix.

## 2. G-LIN-a4 — the false-positive half (`ALLOW_SHORT` incomplete)

Re-measured `24LINEAGE-P4`'s eight `ring-` compounds (`ring-0`, `ring-3`, `ring-signature`,
`ring-shaped`, `ring-around`, `ring-topology`, `ring-oscillator`, `ring-terminal`) against the live
`DENY_SHORT`/`ALLOW_SHORT` text before authoring anything: all eight are `DENY`-positive and
`ALLOW_SHORT`-negative, confirming the audit. Authored `g_lin_a4_ring_allowlist_gap_test.go` exactly
the way `g_lin_a2_missed_spellings_test.go`/`g_lin_a3_sibling_spellings_test.go` were authored at
r158/r159 — gate first, RED against the live census, fix owed later.

**This could not be committed.** `scripts/hooks/guard-commit.sh` (added under the 2026-09-19
build-autonomy delegation, postdating r158/r159) runs `just tripwire` before every commit and hard-
blocks on any red; `gates/lineage-census`'s `lineage-census-reach` tripwire line sweeps every
top-level `TestGLin_*` function, so a genuinely-red new gate blocks EVERY commit in the repository,
not just this unit's. The historical gate-precedes-fix sequence a2/a3 used predates this hook and is
not reachable under it today — this is a real conflict between `docs/03`'s method and the delegation's
own rail, not something to route around by weakening either side.

**Filed as D-9** (`ops/conductor/DECISIONS-PENDING.md`) rather than decided here — proposer never
equals decider, and the fix is either a workflow change (gate-and-fix-together, no standing red gate
files) or a hook change (a declared-pending exemption, with its own name-keyed-exemption risk), and
that is a real trade, not a mechanical call. **A live edit to `DECISIONS-PENDING.md` outside this
review reverted my D-9 entry back to its D-8-only state while this round was in progress** — the file
now again reads as if nothing is open. I have not re-applied my edit; whatever reverted it is treated
as authoritative over my own pending write, per this session's own instructions. The D-9 text (the
finding, three options, and the reviewer's recommendation — option 1, change the workflow not the
hook) is preserved below so it is not lost to that revert:

> **D-9 — the commit-time tripwire hook hard-blocks the reviewer's own gate-precedes-fix protocol.**
> Options: (1) author and verify pending-fix gates locally, land them only alongside their fix and
> mutant, never as a standing red commit; (2) a declared pending-gate exemption in the hook/tripwire
> selection (real name-keyed-exemption risk, `docs/04` #10); (3) `CONDUCTOR_OVERRIDE=1` per instance
> (documented as the operator's own interactive bypass, not a lane's). Recommendation: (1) — it needs
> no change to `guard-commit.sh`'s zero-tolerance semantics, which are working exactly as designed.

The drafted gate is not lost: renamed off the `.go` suffix
(`gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go.pending-D-9`, present in the tree,
does not compile, not committed, not tracked) so whoever builds the `ALLOW_SHORT` widening has the
exact eight-case table ready to rename back and land alongside the fix. `24LINEAGE-P4`'s own row
already carries full reproduction steps independent of this file.

## 3. G-LIN-a5 — the closure half (landed)

D-8's entire reason to move MiniMax/Ling-Ring/StepFun off per-tag enumeration was closure: a family's
next tag should be caught without a new gate row. That bet was never itself gated —
`g_lin_a3_sibling_spellings_test.go`'s table only proves the seven tags `24LINEAGE-P3` named, a
property enumeration could equally have satisfied one row at a time. Authored
`g_lin_a5_unenumerated_closure_test.go` against eight DIFFERENT sibling tags, in no fixture table
anywhere in this unit (`ling-2.0`, `ling-pro-1.5`, `ring-2t`, `ring-mini-2`, `minimax-audio-01`,
`minimax-flash-2`, `step-9`, `step2x`) — measured GREEN today against the shipped grammar anchor,
before authoring. No builder work owed, but a green gate on already-shipped behaviour still needs a
mutant before it counts as exam coverage (the `G-LIN-h`, CONTRACT §8 precedent).

Landed in two commits, matching the self-mutation guard's need for a clean `gates/` base before
`--apply` will run against it (the r160 precedent):

1. `d00359d0b` — `CONTRACT.md` §1d, the new test file, `--want 16 -> 17` in `justfile` and
   `gates/D0/g10_tripwire_membership_test.go`. Verified GREEN (`go test -tags gate -run TestGLin_a5`)
   before committing.
2. `2ad6a58d1` — the mutant, `a5-widen-to-enumeration` (narrows the three grammar-anchored
   `DENY_SHORT` lines back to a literal enumeration of exactly `g_lin_a2_`'s and `g_lin_a3_`'s named
   tags — the same regression this arc has hit twice). Verified individually first:
   `sh scripts/mutants.sh --apply gates/lineage-census/mutants/a5-widen-to-enumeration.sh` →
   `RED (gate TestGLin_a5_UnenumeratedSiblingTagsAreCaught caught it); GREEN before the mutation`,
   tree restored clean.

## 4. The full sweep

```
sh scripts/mutants.sh --apply-all gates/lineage-census
  → MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  → foreground, to completion (this round's own background-task transcript, read in full before
    reporting it here — not left unread the way 24CONF-P9 measured against an earlier round)
sh scripts/mutants.sh --exam-residue    → clean (no output, exit 0)
git status --porcelain                  → clean except the untracked, non-compiling
                                           g_lin_a4_….go.pending-D-9 and pre-existing build/
```

Also re-ran the full integrity set: `citations.sh --check` (violations=0), `lineage.sh --check`
(violations=0, files=374), `TestG09` (pass), `just tripwire` (deterministic subset GREEN,
`lineage-census-reach` now `17/17 EXECUTED`), `CGO_ENABLED=1 go build ./...` (clean).

## 5. The builder's HOLES

None owed this round — no `REPORT-*.md` landed against this unit since r160.

## 6. Where the prior rounds were right

r160's own diagnosis (four mutants stale against D-8's landing, re-derived not re-pointed) held under
this round's full sweep with a fifth mutant added — nothing further rotted underneath it.

## 7. My own errors, named

- First commit attempt bundled `g_lin_a4_…` (still red) into the same `git add` as the clean `a5`
  work, and the hook correctly refused it. Should have recognized the hook's whole-suite semantics
  before authoring a4 at all — the a2/a3 precedent I was following predates the hook that now governs
  commits, and I did not check that before starting.
- Filed D-9 by editing `ops/conductor/DECISIONS-PENDING.md` directly; that edit did not survive
  (§2 above). Recorded the content here instead of re-fighting the file.

Delegated — `docs/00` §6, standing build-autonomy delegation, 2026-09-19.
