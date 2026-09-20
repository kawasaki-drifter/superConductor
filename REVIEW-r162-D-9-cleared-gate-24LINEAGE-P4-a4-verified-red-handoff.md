# REVIEW-r162 — D-9 cleared; `G-LIN-a4` re-verified RED against the live census, handed to the builder

Delegated — `docs/00` §6, standing build-autonomy delegation, 2026-09-19. Continuing off `REVIEW-r161`
(D-9 filed) and the adjudicator's ruling at `9242264a5`.

## 1. What phase this was

D-9 (`ops/conductor/DECISIONS-LOG.md`) was ruled 2026-09-20: option (1), the reviewer's own
recommendation, adopted as written. The bind is explicit and names this exact gate: rename
`g_lin_a4_ring_allowlist_gap_test.go.pending-D-9` back to `.go`, verify it RED against the live
implementation, record the measurement here, hand off — builder builds the `ALLOW_SHORT` widening,
reviewer writes the mutant, **gate + fix + mutant land together in one commit boundary**, no point at
which `just tripwire` is left red. This is not phase C (gate the next unit) or phase A (mutant an
accepted unit) — it's the specific handoff D-9 created, so I executed its bind directly rather than
re-deriving a phase from the prompt's own decision tree.

## 2. What I did

1. `git mv gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go.pending-D-9
   gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go` — no content edit, exactly the file r161
   authored and measured (eight `ring-` compounds: `ring-0`, `ring-3`, `ring-signature`,
   `ring-shaped`, `ring-around`, `ring-topology`, `ring-oscillator`, `ring-terminal`).
2. Re-verified RED against the live, unmodified `scripts/lineage.sh` before any fix code exists:

   ```
   CGO_ENABLED=1 go test -tags gate -count=1 -run TestGLin_a4_RingCompoundsStayClean ./gates/lineage-census/ -v
     → FAIL, 8/8 subtests: each reports "FALSE POSITIVE ... want exit 0, got exit 1", violations=1
       for every one of the eight ring- compounds. No change to scripts/lineage.sh since r161's
       original measurement.
   ```

   This is the authorship-order evidence D-9's bind calls for: the gate was authored and is proven
   red before the fix exists, the fact is recorded here rather than in git commit ordering.
3. **Renamed it back to `.pending-D-9` before committing anything.** First attempt left it staged as
   `.go` and tried to commit only this REVIEW file with `git commit -- <path>` — `guard-commit.sh`
   still blocked it: the hook runs `just tripwire` against the actual working tree, not the commit's
   pathspec, so ANY commit is blocked while a red `.go` file sits in the tree at all, staged or not.
   D-9's bind ("locally, uncommitted") reads as compatible with either state, but the mechanism only
   permits the non-compiling suffix — exactly r161's own shape (its commit `0812f0e2c` carried the
   REVIEW file plus the still-suffixed, non-compiling gate; the a5 gate+mutant landed separately once
   genuinely green). Restored that shape here: `TestGLin_a4_RingCompoundsStayClean` is present in the
   tree as `g_lin_a4_ring_allowlist_gap_test.go.pending-D-9` (not compiled, not tracked as `.go`,
   untracked in git), and `just tripwire` is confirmed green again with it in that state. Whoever
   builds the `ALLOW_SHORT` widening renames it back to `.go` themselves, alongside the fix and its
   mutant, in one commit.
4. Did not touch `ops/conductor/DIGEST-20260920.md`'s pending diff — that appears to be conduct.sh's
   own bookkeeping, outside this review's scope.

## 3. Handoff to the builder

**Builder:** `ALLOW_SHORT` in `scripts/lineage.sh` needs widening to cover ordinary technical-English
`ring-`/`ling-` compounds without re-opening the enumeration regression D-8/`G-LIN-a5` already closed
(no per-tag literal list — `a5-widen-to-enumeration.gate` will catch a narrowing back to enumeration
if the fix's shape drifts that way). The eight-case table in
`gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go` is the exact fixture to green. Build the
fix, then hand back for the mutant; commit gate+fix+mutant together per D-9's bind — do not commit the
gate alone.

## 4. Standing state, unchanged by this round

- `24LINEAGE-P4`'s `OPEN-FINDINGS` row is unaffected substantively by D-9 (D-9 ruled the workflow
  question only) — still open until `G-LIN-a4` lands.
- `G-LIN-a5` (closure half) remains landed and accepted since r161/r160 — untouched here.
- No other unit is in scope this round; `docs/02-DELIVERABLES.md`'s queue is unchanged.

## 5. Full integrity set, run before closing this round

```
sh scripts/citations.sh --check   → violations=0
sh scripts/lineage.sh --check     → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → pass
CGO_ENABLED=1 go build ./...      → clean
```

`just tripwire` (deterministic subset) IS run here, against the working tree as it is left at the end
of this round (gate suffixed `.pending-D-9`, not compiled) — GREEN. This matters because §2.3 above
found the hook enforces the working tree's live state, not the commit's pathspec: a genuinely-red
`.go` file anywhere in the tree blocks every commit, not just one touching that file. Confirmed clean:

```
just tripwire   → deterministic subset GREEN, every line prints its own observed count.
```
