# REVIEW r271 — accept `gates/grounding-coordinated-disjunct` (`G-CLD`) `CLD-3` mutant pass — `24GROUND-P52`

## Orientation

Continuing the same arc as `REVIEW-r270`. The builder greened `CLD-3` (`ddb6c40b7`: `dropsFrontedAdjunct`'s
`secondDisjunctByFullName` call site now gated on `leadDenotesEntity(sentence[:i])`, the same precondition
`FRA-3` already established for `mainClauseRenamesLead` one line below). Per §2 of the reviewer protocol
("the newest unit is done, every mutant red ⇒ gate the next unit" / "a unit's gates are green and
`mutants/` owes a pass ⇒ ACCEPTANCE"), this is Phase A: `CLD-3`'s own gate (`G-CLD-ctl-fronted-adjunct-
then-coord`) is green, and CONTRACT §6 items 4–5 (new, this amendment) plus items 1–3 (pre-existing,
already accepted at `ba2f41c2b`) were re-verified.

## Found first: a rotted mutant (`24MUT`-shape, same lesson as r138's `G-FPP` rot)

Before running the sweep, I checked whether the CLD-3 fix (which edits the exact line `gcld-revert-fix.sh`
anchors on) had rotted the already-accepted item-1 mutant. It had: `gcld-revert-fix.sh`'s anchor —
`if secondDisjunctByFullName(sentence[i+1:], claimSet) {` — had an exact-string count of **0** against
`api/grounding/support.go` after `ddb6c40b7`, because that fix prepended `leadDenotesEntity(sentence[:i])
&& ` to the same line. An `--apply-all` run on a rotted mutant either errors out at the anchor-count guard
(as this one would have) or, worse, silently stops certifying anything if the guard were ever loosened.
Repaired the anchor to the new combined condition — same effect (deletes the WHOLE mechanism (b)
carve-out) — recorded in the script's own header rather than silently patched.

**First `--apply-all` attempt failed with SELF-MUTATION** (`gates/grounding-coordinated-disjunct` modified
by its own mutant dir) — caused by my own uncommitted edit sitting in the gate dir, the exact gotcha
[[conductor-session-tool-friction]] already names ("an uncommitted file under `gates/<unit>/` reads as
SELF-MUTATION/ROTTED — commit before `--apply-all`"). Committed the repair + the new mutant (`3abdfc59e`)
before re-running.

## Mutants run (CONTRACT §6)

```
sh scripts/mutants.sh --apply-all gates/grounding-coordinated-disjunct
  gcld-revert-cld3-precondition.sh: RED (GREEN before)   — item 4, new this amendment
  gcld-revert-fix.sh:                RED (GREEN before)   — item 1, repaired this round
  gcld-widen-skip-entailer.sh:       RED (GREEN before)   — item 2, pre-existing, unaffected by CLD-3
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

- **Item 1** (`gcld-revert-fix.sh`, repaired): deletes the entire mechanism (b) carve-out including CLD-3's
  own precondition — `G-CLD-second` goes RED again, as predicted.
- **Item 2** (`gcld-widen-skip-entailer.sh`, untouched by CLD-3 — anchor is `sentenceBacks`'s
  `adjunctGuard`/`Entails` sequence, a different function): unaffected, still RED as before.
- **Item 4** (`gcld-revert-cld3-precondition.sh`, new): deletes ONLY the `leadDenotesEntity` precondition,
  restoring the bare `secondDisjunctByFullName` call — `G-CLD-ctl-fronted-adjunct-then-coord`'s two rows
  go RED (wrongly admitted again) while every other arm, confirmed by the full-suite run inside
  `--apply-all`, stays green — proving the precondition is load-bearing, exactly CLD-3's own text.
- **Item 3** (pre-existing regression re-run) and **item 5** (new): `gates/grounding-frame-clause-boundary`
  and `gates/grounding-premise-construction` re-run in full, unmutated:

```
go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/...   -> ok
go test -tags gate -count=1 ./gates/grounding-premise-construction/...    -> ok
```

Both stay green against the shared `leadDenotesEntity` call graph — CLD-3's fix did not regress either
sibling's own accepted carve-out.

## Verified clean

```
git status --short   -> clean (only this review + the pre-existing unrelated DIGEST modification)
sh scripts/citations.sh --check   -> violations=0
sh scripts/lineage.sh --check     -> violations=0
go test -tags gate -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go build ./...      -> clean
```

## Disposition

**`24GROUND-P52` — CLOSED by this acceptance.** `CLD-3` is frozen (CONTRACT §1 corollary), its gate is
green under the real on-box entailer, and all five owed mutants (1–5) are RED/confirmed. `G-CLD` as a
whole now certifies `CLD-1`/`CLD-2`/`CLD-3` together.

## The builder was right about

Reusing `leadDenotesEntity` verbatim rather than inventing a second discriminator (`REPORT-G-CLD-
builder.md`'s own framing, "no new discriminator needed") — exactly what `CONTRACT.md` §1 asked for, and
it is why item 4's mutant could isolate the precondition this cleanly: one function, one call site added,
nothing else touched.

## My own error, named

I nearly ran `--apply-all` with an uncommitted repair sitting in the gate dir — the runner's own
SELF-MUTATION guard caught it before anything was falsely certified, but the instinct to fix-then-
immediately-run instead of fix-then-commit-then-run is the same corner `r138` already flagged. Recording
it again because it recurred.

## Next (KEEP THE BUILDER FED)

Per the pin's order ("(1) the grounding over-refusal work already in flight… keeps its place; (2)
`L3.7`"), the grounding arc's immediate in-flight items (`G-CWP`/`G-CLD`) are both now ACCEPTED or gated.
`L3.7` (thread memory) is the next reviewer-lane unit: author `gates/L3.7/CONTRACT.md` T1–T8, CONTRACT-
first, per `docs/design/L3.7-thread.md`, this session.
