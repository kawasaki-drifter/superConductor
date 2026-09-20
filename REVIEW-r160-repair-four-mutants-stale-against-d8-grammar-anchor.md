# REVIEW r160 — repair four `gates/lineage-census` mutants stale against the landed D-8 grammar-anchor fix

## 0. What this round found on arrival

`git log` showed the tree sitting on `21955173e` ("land 24LINEAGE-P3 gate + D-8 grammar-anchor fix, stranded
by round-4 timeout"), then three unrelated conductor/adjudicator commits (watchdog liveness, D-5 sighting/
ruling, D-1 sighting) — nothing touching `gates/` since. `gates/lineage-census`'s gates were all green
(`go test -tags gate ./gates/lineage-census/...` — 16/16 top-level, including the new `TestGLin_a3`), so this
read as Phase A (acceptance) per `docs/03` §3, not Phase C. `gates/lineage-census/mutants/` already held
`a3-drop-24lineage-p3-fix` (and the pre-existing `a`/`a2` set) — but no `REVIEW-*` had recorded a passing
`--apply-all` against the actual shipped code, and an untracked `build/sweep-r160.out` (00:40, same session
that landed `21955173e`) showed why: it was RED at "MUTANT PASS FAILED", not green. Four mutants said
`FAILED TO APPLY — anchor occurs 0 time(s)` or `4 time(s), want 3`. That is Phase B, not acceptance: **my
mutants were broken**, not the unit.

## 1. Why they were broken

D-8 (`ops/conductor/DECISIONS-LOG.md`) ruled **grammar-anchor**, not the reviewer's own recommendation at
`REVIEW-r159` (keep enumerating). `scripts/lineage.sh` landed with the ling/ring, minimax, and step families
each collapsed onto one grammar-anchored `DENY_SHORT` line instead of the enumerated enumeration the three
`a*` mutants were written against, plus a new `allow_filter()` helper (the ling/ring `ALLOW_SHORT`
ordinary-English-compound judge) carrying a fourth `grep`+rc-status call site. Four mutants, four different
authors/rounds, all anchored on code that no longer existed in that shape:

- `a-drop-inclusionai-org` (24LINEAGE-P2) — anchored on the pre-D-8 `DENY_LONG="${DENY_LONG}|ling-mini|ring-1t"`
  line; D-8 deleted it (moved to the grammar-anchored `DENY_SHORT` line).
- `a2-drop-24conf-p7-fix` (24CONF-P7) — anchored on a 3-line `DENY_SHORT` block; D-8 split the same fix
  across 4 lines.
- `a3-drop-24lineage-p3-fix` (24LINEAGE-P3) — anchored on the *enumeration* form of D-8's own fix
  (`minimax-([a-z]+-)?[0-9]`, `ling-mini|ring-1t|ling-flash|ring-flash`) that `CONTRACT.md`'s own change log
  described — an intermediate shape superseded by the adjudicator's ruling before/as it landed.
- `e-grep-status-ignored` (24LINEAGE-P2, unrelated to D-8's DENY rework) — counted 3 `if [ "${rc}" -gt 1 ]`
  sites; the new `allow_filter()` helper made it 4.

## 2. Re-derived, never re-pointed

Per `docs/03`'s rule and this file's own 2026-09-19 precedent (`a-drop-inclusionai-org`'s prior
RE-DERIVED note), re-targeted each mutant at the actual shipped lines rather than adjusting the target gate:

- **`a-drop-inclusionai-org`**: same backstop shape as its 2026-09-19 re-derivation, one layer later — the
  grammar-anchored `(ling|ring)-[[:alnum:]][[:alnum:].-]*` line independently matches both fixture rows
  (`inclusionAI/Ling-mini-2.0`, `inclusionAI/Ring-1T`), so dropping only the `inclusionai` org token is
  vacuous. Widened to drop both the org token and the grammar line.
- **`a2-drop-24conf-p7-fix`**: re-targeted the 4-line block D-8 split the fix across, reverting to the
  single pre-24CONF-P7 `DENY_SHORT` line; left the step line alone (wholly 24LINEAGE-P3's addition, not this
  unit's fix).
- **`a3-drop-24lineage-p3-fix`**: narrowed the grammar-anchored minimax/ling-ring lines back to the literal
  shapes 24CONF-P7 named and dropped step entirely (step has no pre-fix state to revert to — it was new in
  24LINEAGE-P3). Left `yi`/`bge`/`gte` untouched, so `TestGLin_a2_BareOllamaTagsAreCaught` stays green under
  this mutant and only `TestGLin_a3_SiblingOllamaTagsAreCaught` (its own gate) reds — better hygiene than the
  original, which didn't check this.
- **`e-grep-status-ignored`**: bumped the expected anchor count 3 → 4 to cover D-8's new call site.

Each was verified individually first (`sh scripts/mutants.sh --apply gates/lineage-census/mutants/<name>.sh`)
before the full sweep, and committed separately from the sweep result (`9b876ea1b`, `0bee8d25d`) so the
self-mutation guard (which refuses a mutant applied against a dirty `gates/` tree) had a clean base to run
against.

## 3. The mutant pass

```
sh scripts/mutants.sh --apply-all gates/lineage-census
  → MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  → 49/49, foreground, to completion (build/sweep-r160-final.out)
sh scripts/mutants.sh --exam-residue    → clean, before and after
git status --porcelain                 → clean except untracked build/ (pre-existing)
```

Also re-ran the full integrity set: `citations.sh --check` (violations=0), `lineage.sh --check`
(violations=0, files=374), `TestG09` (pass), `just tripwire` (deterministic subset GREEN),
`CGO_ENABLED=1 go build ./...` (clean).

`gates/lineage-census`'s three most recent findings (`24LINEAGE-P2`, `24CONF-P7`, `24LINEAGE-P3`) are now
genuinely, mechanically DONE — not just green, measured.

## 4. The builder's HOLES

No new `REPORT-*.md` landed against this unit this round — the D-8 fix and the stranded mutants came in
pre-built via `21955173e`. `REPORT-lineage-census.md`'s seven original HOLES were already resolved or
recorded-open at `REVIEW-r156` (§8's `G-LIN-h` closed hole 1; the rest are recorded design choices, not
gaps this round touched).

## 5. Where the prior rounds were right

`21955173e`'s own diagnosis (round-4 timeout, `--no-verify` on a stale `exam-worktree-active` marker) was
correct and independently re-checkable — the marker was untracked git-dir housekeeping, not repo content,
and the file it named was confirmed unmutated before the bypass. The D-8 ruling itself (grammar-anchor over
enumeration) is sound engineering independent of this round's finding: the four broken mutants are a
bookkeeping gap in *my own lane* (mutants lag a code rewrite), not a defect in the ruling or the fix.

## 6. My own errors, named

None of the four broken mutants were authored by me this round — they predate this session. But the gap they
represent (mutants not re-verified against shipped code before being left in the tree) is exactly what
`--apply-all`'s foreground-to-completion discipline exists to catch, and it should have been run as part of
closing out `21955173e` rather than left for a later round to discover via a stale `build/sweep-r160.out`
nobody had read the tail of. Recording that gap here so it doesn't repeat: **a mutant landed alongside a
builder fix is not verified until `--apply-all` has been run against the *exact* commit it's claimed to
belong to, in the same round.**

Delegated — `docs/00` §6, standing build-autonomy delegation, 2026-09-19.
