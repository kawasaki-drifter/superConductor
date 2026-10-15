# REVIEW r267 — accept `24GROUND-P50` (FRA-3 mutant pass), repair two stale mutants, halt on STOP

Reviewer pass. Orientation read: `git log -8`, `REVIEW-r266-*.md`, `OPEN-FINDINGS.md` rows
`24GROUND-P50`/`24GROUND-P51`/`24GROUND-P52`/`24CONF-P38`/`24GROUND-P47-READING`/`24CONF-P39`,
`gates/grounding-fronted-redundancy/CONTRACT.md`. One piece of work was squarely ready — an
ACCEPTANCE (the builder had greened `FRA-3`, `658cfa58f`, and left CONTRACT §6 item 4's mutant for
the reviewer). Per `docs/03`/the ADDENDUM's "acceptance first," did that. Mid-pass, `ops/conductor/
STOP` appeared (operator revocation sentinel, `ops/CONDUCTOR-RUNBOOK.md`/`conduct.sh:242`, halts
before the NEXT arc) — see §4; the three other OPEN reviewer-lane HIGHs (`24GROUND-P51`/`P52`, each
real new CONTRACT-authoring work) are deliberately NOT started this pass, to avoid opening work the
operator is about to pause between arcs.

## 1. Accepted `gates/grounding-fronted-redundancy` (G-FRA) — CONTRACT §6 item 4 mutant pass

Builder's `658cfa58f` added `leadDenotesEntity`/`frontedFramePrepositions` to `dropsFrontedAdjunct`'s
`mainClauseRenamesLead` carve-out (FRA-3, `24GROUND-P50`). Confirmed green at HEAD first
(`TestGroundingFrontedRedundancy` PASS). Wrote the owed mutant:

- `gfra-p50-revert-entity-check.sh` — deletes the `leadDenotesEntity(sentence[:i]) &&` guard, reverting
  to the exact over-admitting shape `24GROUND-P50` measured (carve-out fires on renaming-span SHAPE
  alone, no check that `lead` denotes a referent).

```
sh scripts/mutants.sh --apply-all gates/grounding-fronted-redundancy
  gfra-p50-revert-entity-check.sh: RED  (GREEN before the mutation)
  gfra-revert-rename.sh:           RED  (GREEN before the mutation)
  gfra-widen-no-usage-check.sh:    RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

CONTRACT §6 item 5's regression re-run (unmutated): `TestGroundingCoordinatedDisjunct` (G-CLD),
`TestGroundingPremiseConstruction` (G-PCX), `TestGroundingFrameClauseBoundary` (G-FCB) all PASS.
`G-FRA` is DONE: every mutant, including the two that had rotted (below), makes its gate RED.

## 2. Two of the unit's own existing mutants had rotted — found and repaired, not just re-run

The first `--apply-all` this pass reported two FAILURES, neither a real defect in the product:

- **`gfra-revert-rename.sh`** (CONTRACT §6 item 1) anchored on the BARE pre-`FRA-3` call site
  (`if mainClauseRenamesLead(sentence[i+1:], lead, claimSet) {`). `658cfa58f` wrapped that exact line
  in `leadDenotesEntity(sentence[:i]) && …`, so the anchor no longer matched anything and the mutant
  FAILED TO APPLY — a mutant going stale the moment its own unit's CONTRACT is amended in place, the
  same shape `D-32`/`D-33`/`D-34` already flagged for `G-PCX`. Re-anchored on the current guarded call
  site; it still deletes the WHOLE carve-out (both halves), which is what item 1 asks for — item 4's
  new mutant is the narrower one that removes only the entity half.
- **`gfra-widen-no-usage-check.sh`** (CONTRACT §6 item 2, the mutant `24CONF-P38` had just repaired at
  the PRECONDITION) still FAILED TO APPLY after the precondition fix — but this time the mutation had
  genuinely applied (confirmed via `git diff` before the forced restore: the real anchor was gone,
  replaced correctly). The script's own POSTCONDITION check — `grep -q 'if !claimSet\[t\] {'` — is the
  SAME bare one-line idiom `24CONF-P38` moved the precondition away from, and `G-CLD`'s
  `secondDisjunctByFullName` (accepted into this file the same day) made that idiom non-unique BEFORE
  this fix ever landed: the postcondition grep matched CLD's unrelated line and reported "the original
  usage-check survived" on a mutation that had, in fact, applied correctly. `24CONF-P38`'s own fix
  closed one occurrence of this exact bug class in this exact script and missed a second one three
  lines later. Moved the postcondition into the same python pass, keyed on the same exact multi-line
  anchor/replacement the precondition and the replace step already use — one check, not two bare-idiom
  greps that can drift from each other and from the file.

Both are process repairs to the exam's own mechanism (`docs/04` #9/#10's family — a mutant's own
plumbing rotting silently), not changes to what any mutant certifies. Committed `f3ba49b46`.

## Where `24CONF-P38`'s fix was right, and where it was incomplete

The builder/auditor pairing that found and fixed `24CONF-P38` correctly diagnosed the ROOT CAUSE (a
bare one-line idiom made non-unique by a same-day sibling fix) and correctly fixed the precondition —
that half of the mutant genuinely could not have been fooled into a false "defeated protection" abort
again. It did not occur to that round (or to r266, which fixed it) that the exact same idiom was
ALSO load-bearing in the postcondition three lines down, in the same file, written before the
precondition fix existed. Worth recording plainly: a fix scoped to "the precondition" when the defect
is "this bare idiom, wherever it appears in this script" leaves a sibling instance for the next mutant
pass to trip over — found here by actually running `--apply-all`, not by re-reading the diff.

## 3. Items not started this pass — `24GROUND-P51`, `24GROUND-P52`, `24GROUND-P47-READING`

All three are real, actionable reviewer-lane work (`P52` needs a CONTRACT amendment to `G-CLD`
mirroring `FRA-3`'s own shape over `secondDisjunctByFullName`; `P51` needs a new/amended CONTRACT for
`sentenceContradicts`'s companion fix per `D-35`'s ruling; `P47-READING` needs `gates/L3.8`'s
`wantRefused` constants re-measured against `docs/07` rev 3's `downgrade_reason`). None was started —
see §4. `24CONF-P39` (loop/session hygiene) is explicitly not reviewer-lane: its own row says "where
the property lives… is the operator's or the adjudicator's to say."

## 4. `ops/conductor/STOP` present — halting cleanly rather than opening new work

`ops/conductor/STOP` appeared partway through this pass (empty file, created at the time the
`gfra-widen-no-usage-check.sh` postcondition fix was being written). `ops/CONDUCTOR-RUNBOOK.md`
("touch ops/conductor/STOP — halts before the next arc — revocation is one touch") and `conduct.sh:242`
("STOP sentinel present — operator revocation. Halting before arc…") are both unambiguous: this is the
operator's one-touch revocation, checked at the TOP of the driver loop before the next arc's roles are
spawned. It does not retroactively invalidate THIS arc's reviewer pass, and `24GROUND-P50`'s
acceptance (§1) was already in progress with a builder-greened unit waiting — finishing a bounded,
already-started acceptance is not the same as starting new work. But authoring a brand-new CONTRACT
for `24GROUND-P52` or `24GROUND-P51` now, with the loop about to pause, is exactly the kind of fresh
multi-round commitment the sentinel exists to prevent starting unsupervised. Stopping here, after the
in-flight unit closes clean, rather than opening a new one.

## Integrity checks (this round, independently re-run)

```
sh scripts/citations.sh --check       -> cited=424 resolving=419 declared=0 violations=0
sh scripts/lineage.sh --check          -> files=416 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/   -> ok
just tripwire                          -> TRIPWIRE: deterministic subset GREEN
```

(`just tripwire` failed once mid-session on `TestG_L23g_OrphanScratchSwept` — a busy/stray mounted
scratch volume, `hdiutil`/`diskutil` resource-busy, not a code regression; re-ran clean seconds later.
Not investigated further since it never recurred and this pass touches nothing in `gates/L2.3` or the
scratch-sweep path — named here per the same "say so rather than silently re-running" discipline this
file's own method asks for, not folded into either finding above.)

## Next

Whoever starts the next arc (adjudicator/reviewer, once `ops/conductor/STOP` is lifted): the three
items in §3 are queued, in HIGH-before-HIGH order by when they were filed — `24GROUND-P52` and
`24GROUND-P51` both need a new/amended CONTRACT before any builder work starts on `secondDisjunctByFullName`
or `sentenceContradicts`; `24GROUND-P47-READING` is a re-measurement, not a fix. None is blocked on
anything else in this file.
