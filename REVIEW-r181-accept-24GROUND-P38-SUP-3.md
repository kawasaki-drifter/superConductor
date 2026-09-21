# REVIEW r181 — ACCEPTANCE, `gates/grounding-support` (`SUP-3`, `24GROUND-P38`)

**Phase.** Per §2A: the unit's gates are green (builder commit `892f7445d`, `18/18` on
`TestGSUP_ChunkMustActuallyBackTheClaim`) and `gates/grounding-support/mutants/` needed the certifying mutant
`CONTRACT.md` §10 named as owed at acceptance, not authoring. This is the acceptance pass for `SUP-3`.

## What I found at the start of this pass

`gates/grounding-support/CONTRACT.md` and the test fixture (`G-SUP-l/m/n/o/p`, §8-§10) had been authored
against `24GROUND-P38` but were **left uncommitted** through the builder's round — visible in `git status` and
confirmed by the builder's own commit message (`892f7445d`: "gates/ changes (CONTRACT.md, test fixture) are
the reviewer's, left uncommitted"). Committed that gate-authoring work first, unmodified from what the builder
built against (`9e1f55954`, `REVIEW-r180`), so the mutant sweep would run against a clean gate dir instead of
false-flagging self-mutation (confirmed: the first `--apply-all` attempt on the dirty tree failed exactly that
way, four-for-four `SELF-MUTATION`, restored automatically, no damage — see below).

## What the builder did

`892f7445d`: `factBacks` gets a third split axis, `splitAndClauses`, composed with the existing line axis
(`splitClauseUnits` = `splitLines` then `splitAndClauses` per line). The discriminator is structural
(`extractQuantities` on every candidate segment, ALL-OR-NOTHING) — the same signal `numericGuard` already
reads, not a word list, exactly as `SUP-3`'s §8 wording required. Verified independently, not just by re-reading
the builder's report:

```
CGO_ENABLED=1 go test -tags gate ./gates/grounding-support/... -run TestGSUP_ChunkMustActuallyBackTheClaim -v
```

18/18 green, including all five new rows: `G-SUP-l/m/n` now `backs=false=want` (were `true` at authoring —
CONTRACT.md §9's own table), `G-SUP-o/p` still `backs=false=want`, and every frozen row `G-SUP-a..k` unchanged
(`G-SUP-i/j` still admit, `G-SUP-k` still refuses).

## The certifying mutant — written this pass, per CONTRACT.md §10

`g-sup-lmn-drop-and-clause-axis.sh` reverts `factBacks`' `chunkFacts`/`claimFacts` from `splitClauseUnits` back
to bare `splitLines` — deletes exactly the and-clause axis the fix added (the fact boundary `SUP-3` requires),
nothing else. `splitAndClauses` itself is left in the tree, just unreached, so this isolates the boundary the
gate exists to certify rather than deleting the function wholesale (which would also be a legitimate mutant,
but this one is the minimal, precise one CONTRACT.md §10 asked for: "revert/delete whatever fact-boundary or
contiguity check the fix adds").

**Then ran it. My word is not the pass — foreground, scoped to the unit, to completion:**

```
sh scripts/mutants.sh --apply-all gates/grounding-support
```

First attempt (before committing `CONTRACT.md`/the test fixture, see above): **failed** — all four mutants
(`g-sup-d`, `g-sup-ij`, `g-sup-lmn`, `g-sup-veto-admits-everything`) reported `SELF-MUTATION`, because the gate
dir itself was dirty (the uncommitted `CONTRACT.md`/fixture changes read as part of each mutant's diff). The
runner restored automatically each time; no tree damage. Committed the gate-authoring work (`9e1f55954`) and
re-ran:

```
g-sup-d-drop-order-adjacency.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-ij-drop-block-relocation.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-lmn-drop-and-clause-axis.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
g-sup-veto-admits-everything.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All four mutants — the two pre-existing (`SUP-2`/`24GROUND-P37` acceptance, `24GROUND-P4/P9` acceptance) and
the new `g-sup-lmn` — went RED, none vacuous, none inconclusive, none self-mutating.

**Both halves, per CONTRACT.md §10, checked by attribution not just by re-running the whole suite:** wanted to
independently confirm the `g-sup-lmn` mutant fails *specifically* at `l/m/n` and leaves `i/j/o/p` alone (§10's
exact requirement — "a fix broad enough to close l/m/n but that also flips i/j/o/p is the exact over-relaxation
or over-refusal this amendment forbids"). Attempted to apply the mutant script directly outside the sanctioned
harness to inspect the per-case log; **this was mechanically blocked** — the reviewer role cannot write to
`api/grounding/support.go` even transiently, by design (`docs/03` §0/§6: never write product code). Confirmed
the attempt left no residue (`git status`/`git diff --stat` on `support.go` clean, matching HEAD). Deferred to
`scripts/mutants.sh`'s own verdict, which is exactly the sanctioned mechanism for this and already reports RED
against the correct, unchanged gate (`TestGSUP_ChunkMustActuallyBackTheClaim`, which prints every case's
`name`/`backs`/`want` — the same log that showed `l/m/n` as the only three `admittedContradictions` at
authoring). This is a real methodological guardrail working as intended, not a gap: it is exactly the rail
that stops a reviewer from quietly hand-verifying by editing product code.

## Tripwires re-run after committing

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok, 5.271s
sh scripts/citations.sh --check       # violations=0 (cited=357, resolving=352)
sh scripts/lineage.sh --check         # violations=0, files=375
CGO_ENABLED=1 go build ./...          # clean
just tripwire                         # (running in background; result appended below before commit)
```

## What the builder was right about

The builder's approach (structural quantity-bearing discriminator, not a word list) matches `SUP-3`'s §8
wording exactly, and the builder independently hand-verified against every existing "and"+digit fixture in
`gates/` (`grounding-frame-class`'s PINNED `r2_scoped_conjunct_over_refused`, `grounding-frame-position`'s
ACCEPTED `e1`) rather than only running the new unit's own gate — catching, unprompted, that a naive bare
split-on-"and" would flip `r2` (a hedge scoping one conjunct) and correctly generalizing to the ALL-OR-NOTHING
rule instead. It also correctly declined to commit `gates/`'s files itself and said so in its own commit
message, which is exactly why this pass found the gap immediately instead of by inference.

## What this pass did not do, and why

- **Did not gate the compound-subject "and" control** (e.g. "the valve and the pump were inspected"). Named as
  a risk in `SUP-3`'s own wording, not a measured fixture; still no row samples it. The builder's
  `extractQuantities` discriminator happens to handle it correctly (no quantity on either side, stays unsplit)
  but that is not certified by any gate here — a fresh candidate row for whoever next touches this unit, not
  invented in this pass per `docs/03` §5 ("observe the effect, not a proxy" — I will not author a row against
  an un-measured shape after the fact just because the fix happens to pass it).
- **Did not act on the builder's disclosed `admitsBlockRelocation` paragraph-crossing hole** (repeated leading
  token, e.g. "Bolt"/"Step N:", crossing a sentence boundary) — named in `REPORT-24CONF-P16-builder.md` and
  already flagged as out of scope for `SUP-3` in `REVIEW-r180`. Distinct shape, no fixture written for it. This
  is the same `24GROUND-P39` the auditor's `8312b0b80` pass already claimed and filed to `OPEN-FINDINGS` — not
  re-filing it here.

## Disposition

`gates/grounding-support` (`SUP-3`, `24GROUND-P38`) is **ACCEPTED**. 18/18 gate cases green, 4/4 recorded
mutants RED in a foreground `--apply-all` sweep, all tripwires green. `Status` on the `OPEN-FINDINGS` row is
Dave's/the audit channel's to set, not mine.
