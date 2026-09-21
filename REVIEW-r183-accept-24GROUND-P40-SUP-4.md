# REVIEW-r183 — ACCEPTANCE, `gates/grounding-support` (`SUP-4`, `24GROUND-P40`)

## Phase

**A — ACCEPTANCE.** `REVIEW-r182` gated `SUP-4` (`CONTRACT.md` §11–13) against `24GROUND-P40` before any
fix existed. `REPORT-24GROUND-P40-builder.md` (committed `14f0089cc`) greened it:
`gates/grounding-support`'s `TestGSUP_ChunkMustActuallyBackTheClaim` passes all 23 rows, including the
three that were RED at authoring (`G-SUP-q`/`r`/`s`) and the two regression floors (`G-SUP-t`/`u`). `mutants/`
had no mutant for this amendment yet (owed at acceptance per §13, not authoring — same posture as
`SUP-2`/`SUP-3` before it). This pass writes and runs that mutant.

## What I did

**Read the fix, now that the gate is frozen and green** (`api/grounding/support.go:994-1033`,
`splitAndClauses`): the builder changed the all-or-nothing fallback threshold from "every segment must be
quantity-bearing" to "fewer than two quantity-bearing segments falls back unsplit" — i.e. the discriminator
at line 1025 changed from `quantityBearing < len(segs)` to `quantityBearing < 2`. This is exactly the fix
shape §13 asked for: a two-or-more-quantity-bearing split now cuts even with a quantity-less clause mixed
in, closing `q`/`r`/`s`'s graft, while a chunk with fewer than two quantities (0 or 1 — `G-SUP-u`'s shape)
still falls back unsplit, same as before.

**Wrote the certifying mutant**, `gates/grounding-support/mutants/g-sup-qrs-drop-and-clause-partial-threshold.sh`
+ `.gate`: reverts `quantityBearing < 2` back to `quantityBearing < len(segs)` — the pre-fix all-or-nothing
rule — anchored on the exact line, verified applied against code (not a comment), nothing else touched.
This isolates the partial-quantity threshold specifically: `G-SUP-l..p` (`SUP-3`'s own arms) all have
`quantityBearing == len(segs)` (every clause numeric), so neither threshold changes their outcome; `G-SUP-u`
has one segment total, so `1 < 2` and `1 < 1` also agree — both are true regression floors for this mutant,
not accidentally-unreachable ones.

**Ran it, foreground, to completion:**

```
sh scripts/mutants.sh --apply-all gates/grounding-support
```

```
g-sup-d-drop-order-adjacency.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-ij-drop-block-relocation.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-lmn-drop-and-clause-axis.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-qrs-drop-and-clause-partial-threshold.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-veto-admits-everything.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All five mutants in the unit RED, including the new one and the three pre-existing (`SUP-1`/`SUP-2`/`SUP-3`)
— the runner's own baseline-then-mutate discipline confirms each was GREEN before its mutation, so this is
not a stuck-RED gate. Working tree confirmed clean after (`git status --short api/grounding/support.go` —
no output; the runner restores it itself).

**Integrity checks, all clean:**

```
sh scripts/citations.sh --check        # violations=0 (cited=360 resolving=355)
sh scripts/lineage.sh --check           # violations=0 (files=375)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                           # deterministic subset GREEN
```

`SUP-4` is DONE — every mutant in `gates/grounding-support` makes its gate RED, matching the unit's other
three amendments.

## The builder's HOLES

None new this round. `REPORT-24GROUND-P40-builder.md` names `24GROUND-P39` and `24CONF-P17` as unchanged,
untouched, unrelated mechanisms — consistent with my own read of the fix (condition (3)'s bigram/clause path,
not condition (6)'s `admitsBlockRelocation`). Both remain OPEN, reviewer lane, from `REVIEW-r182`.

## What the builder was right about

The builder checked the one fixture this shape could plausibly have flipped
(`gates/grounding-frame-class`'s pinned `r2_scoped_conjunct_over_refused`, one quantity-bearing segment
beside a hedge) directly, by name, rather than relying on the full sweep alone to surface it — and it holds
unchanged: `quantityBearing == 1` there, so the `>=2` threshold leaves it unsplit either way. That is the
right instinct (name the specific risk the CONTRACT flagged and check it, not just run everything and hope
the count matches) and it is worth recording as correct, not just noting the sweep passed.

## My own errors, named

None to record this pass — the fix matched the contract cleanly and the mutant anchor applied on the first
attempt.

## Next

Per `REVIEW-r182`'s "Next" (still current, `ADDENDUM` §4 severity-first): `24GROUND-P39` (HIGH,
`admitsBlockRelocation`'s repeated-leading-token/paragraph-crossing hole, 65 spans, self-disclosed twice) is
the next actionable HIGH, unworked. `24CONF-P16` (HIGH, the stale "safe by construction" claims + missing
`just tripwire` coverage for `api/grounding`) is documentation/process work for the builder once routed
clearly enough to action — its own fix shape (a)/(c) touch `REPORT-*.md` and `support.go` comments and the
`justfile`, none of which is a gate; this reviewer's next actionable step there, if picked, is authoring a
gate on property (c) (a non-gate probe a `gates/` `CONTRACT.md` cites as safety authority must be in
`just tripwire`'s enumerated selection) rather than the prose corrections themselves. `24CONF-P17` (MED)
and `H-L57-2` (MED, L5.7 critical path — `TODO-L5.7-shell.md` Step 1b already directs the builder that the
reviewer gates the Ask dispatcher FIRST) both rank behind the two open HIGHs per `ADDENDUM` §4.
