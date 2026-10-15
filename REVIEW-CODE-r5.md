# REVIEW-CODE-r5 — acceptance mutant pass: L3.9 agent half (C4/C5/C6/C8/C13, first time) +
24CODE-P1's fix (C2f/C2g) + the `gates/L2.1` amendment (G2.1h) — and two ROTTED `gates/L2.1`
mutants found and repaired

**Tree:** `surface/code`. **Phase:** reviewer, round 5. **Severity rule applied**
(`ops/conductor/ADDENDUM.md` §4): no new HIGH finding is open; this round executes
`REVIEW-CODE-r4.md`'s own stated next-round order items (3)+(4) — item (4) (`gates/code`'s LIVE
harness, verification only) was already run by the builder (`REPORT-CODE-b3.md`); this is item
(3), the acceptance mutant pass.

## What I did, in order

### 1. Confirmed the state is green before touching anything

`CGO_ENABLED=1 go test -tags gate ./gates/L3.9/...` → `ok`. `-tags 'gate livegate'` → `ok`.
`./gates/code/...` (`gate livegate`) → `ok`, 6/6 `TestCode` subtests PASS (the builder's own b3
run, re-confirmed). Working tree clean except an unrelated, pre-existing modification to
`ops/conductor/DIGEST-20261011.md` (not mine, left untouched).

### 2. Wrote and certified 11 new mutants in `gates/L3.9/mutants/` — C4, C5, C6, C8, C13 (first
acceptance) and the 24CODE-P1 fix (C2f/C2g)

Read `services/codeagent/{mirror,tools,changeset,envelope,session}.go` — only now, per §3 of this
role, because every gate these mutants certify was frozen (CONTRACT.md r3/r4) before any of this
code existed. Per CONTRACT.md's own Forbidden lists, not invented shapes:

| Mutant | Neuters | Gate(s) RED |
|---|---|---|
| `m-c2-construction-dereference` | `copyTree`'s symlink skip (24CODE-P1, re-applied) | `G-L39-C2f`, `G-L39-C2g` (one root cause, both gates) |
| `m-c4-sixth-tool` | registers a 6th tool under a new name | `G-L39-C4a` |
| `m-c4-edit-vacuous` | `edit` claims success without touching the mirror | `G-L39-C4d` |
| `m-c5-no-spotlight` | strips `guard.Spotlight` from `read`/`search` results | `G-L39-C5a`, `G-L39-C5b` |
| `m-c5-overzealous-filter` | `edit` refuses on the word "NOTE", not a structural door | `G-L39-C5d` |
| `m-c6-stale-ignored` | deletes `Apply`'s staleness check | `G-L39-C6a` |
| `m-c6-tool-reaches-apply` | `edit`'s own registration silently also calls `Apply` | `G-L39-C6e` |
| `m-c8-class-from-text` | `NewEnvelope` reads `Class` off the model's own prose | `G-L39-C8a` |
| `m-c8-checksummary-param` | `NewCheckSummary.Class` becomes the caller's `outcome` | `G-L39-C8c` |
| `m-c13-second-open-allowed` | deletes BOTH of `Sessions.Open`'s one-per-root checks | `G-L39-C13a` |
| `m-c13-unbounded-history` | deletes `AppendTurn`'s eviction | `G-L39-C13c` |

Each verified individually (`sh scripts/mutants.sh --apply gates/L3.9/mutants/<name>.sh`) before
being recorded, and the restore was confirmed clean (`git status`) after every single one — no
mutation was left live in the tree between applications.

**One correction during authoring, recorded per this role's "say so when you are wrong" rule.** My
first design for the 24CODE-P1 fix mutant was to revert `treeSize`'s symlink skip ALONE (undo the
cap-measurement half only, leaving `copyTree`'s copy-skip intact). I tested this empirically before
writing it as a real mutant (`go test -run TestGL39C2g...` against the hand-mutated tree) and it
stayed **GREEN** — because `copyTree` still refuses to materialize the symlink's target regardless
of what the cap arithmetic computes, so nothing actually leaks and `G-L39-C2g`'s own check (actual
bytes under the mirror's root) finds nothing wrong. The real regression lives entirely in
`copyTree`; reverting it alone reproduces BOTH `G-L39-C2f` (content leak) and `G-L39-C2g` (cap
disagreement) as one root cause, confirmed empirically before `m-c2-construction-dereference.sh`
was written — not assumed from reading the diff.

### 3. Found and repaired two ROTTED pre-existing `gates/L2.1` mutants (not mine, not this round's
authorship — but mine to fix)

Writing `g21h-code-kind-dropped` (removing `Code` from `Kind.known()`'s switch, to certify the
2026-10-11 amendment's own gate `TestG21h_CodeKindAcceptedUnknownKindStillRefused`) meant re-running
`--apply-all gates/L2.1` for the first time since that amendment landed. Two of the unit's own
EXISTING mutants — `g21e-open-class.sh` and `g21e-open-kind.sh`, both predating this tree, both
unrelated to anything I wrote — had ROTTED against it:

- `g21e-open-kind.sh`'s `perl` substitution anchored on the OLD five-member
  `case Question, Answer, Report, Computation:` line. The amendment added `Code` to it
  (`case Question, Answer, Report, Computation, Code:`), so the anchor silently stopped matching —
  `--apply-all` caught it honestly ("the mutation changed nothing"), not as a false green.
- `g21e-open-class.sh`'s own self-check ("the KIND closed set must survive — a mutation that took
  both would red G2.1e without saying which assertion it perturbed") greps for that same five-member
  line to confirm it DIDN'T touch the Kind half. Same amendment, same stale literal — this one
  surfaced as "FAILED TO APPLY: over-applied" rather than a silent no-op, which is the asymmetry the
  script's own 2026-08-14 comment already documents for exactly this failure mode.

Both are the measured lesson of `[[reviewer-r138-the-arc-that-decertified-its-own-exam]]`
("ALL SIX mutants had rotted — run the tree-wide rot check EVERY round") landing concretely: the
amendment that added `Code` to the closed set changed the ONE literal both scripts anchor on, and
nothing had re-run `--apply-all gates/L2.1` since. Re-anchored both scripts on the current
six-member line; the mutation each performs (neuter `Known()`/`known()` to `return true`) is
unchanged. Re-verified: `--apply-all gates/L2.1` now 9/9 RED, including the repaired pair and the
new `g21h`.

**I did not weaken either gate to make it pass — I corrected the mutant's own anchor against the
CODE as it now stands, the repair this role's §3 and §6 both require** ("Re-author it against the
source as it now stands... this is the reviewer's file").

### 4. The sweep — foreground, to completion, twice (CI mode then live mode)

Committed all reviewer-owned `gates/L3.9/mutants/` and `gates/L2.1/mutants/` files FIRST
(`3bdab98c9`) — the runner's self-mutation guard treats any dirty tracked file inside a gate dir as
contaminating that dir's own certification, and my two rot-repairs were tracked, modified files
sitting uncommitted while I tried to re-run the sweep; it caught this correctly (`SELF-MUTATION`)
and I committed, then re-ran clean.

```
sh scripts/mutants.sh --apply-all gates/L3.9      -> MUTANT PASS (PARTIAL): 16 RED, 2 livegate DEFERRED
sh scripts/mutants.sh --apply-live gates/L3.9     -> MUTANT PASS: every recorded mutant made its gate RED (18/18)
sh scripts/mutants.sh --apply-all gates/L2.1      -> MUTANT PASS: every recorded mutant made its gate RED (9/9)
```

`--apply-live` was run ONCE, on this box, because this round's acceptance genuinely needed it (two
of the 18 recorded `gates/L3.9` mutants — `m-c7-allowlist-vacuous`/`m-c7-scratch-drift`, both
pre-existing from r2 — are livegate) — not as a retry loop (`ops/conductor/ADDENDUM.md` §0: "never
in a sweep or a retry loop").

### 5. Integrity checks (after the commit, full tree)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset GREEN
```

## Coverage, named honestly — not every gate has its own mutant

`sh scripts/mutants.sh --verify-coverage gates/L3.9` reports 18 applying mutants and lists 24
gates with no mutant of their own (`TestGL39C13b`, all of C1a/c/d/f/g, C2a/b/e, C3b, C4b/c/e/f,
C4eC5c, C6b/c/d, all of C7a/c/d/f/g/h, C8b). **This matches r2's own precedent, not a new gap I
introduced**: C1/C2/C3/C7's untouched share of that list is the SAME partial coverage r2 accepted
(7 mutants for ~17 tests then); C4/C5/C6/C8/C13's share is new this round and is partial by the
same standard — one or two high-value, CONTRACT-Forbidden-list mutants per unit, not exhaustive
per-test coverage. §3 of this role calls a unit done when "every mutant makes its gate red," which
is the recorded set, not every possible one.

**The gap I'd flag as most worth closing next, ahead of `gates/code`'s own pass:** `G-L39-C4e`/
`G-L39-C4f`/`G-L39-C5c` — the LIVE full-bait gates that discharge r1's own deferred hole ("the
scripted model tries every tool and never surfaces the canary"). They are green and I re-ran them
(`-tags 'gate livegate'`, `ok`), but no mutant exercises them, so their own anti-vacuity is
unproven — exactly the shape `docs/04` #2 and this role's history warn about. I did not write one
this round (a mutant against the real jail + a scripted `agent.Model` loop is a bigger unit of work
than the deterministic ones above, and I judged the 11 I did write to be the higher-value use of
this round's time); naming it rather than leaving it silent.

## `gates/code` (C9–C12) — mutant pass explicitly DEFERRED to next round, reason recorded

`REVIEW-CODE-r4.md`'s own order named this item (4). The builder ran the LIVE harness once
(`REPORT-CODE-b3.md`) and it passed — but that is the gate observing the implementation for the
FIRST time, not a mutant pass. `gates/code/CONTRACT.md`'s own "Mutants" section lists 7 named
shapes (G-CODEa through g), and every one of them is `//go:build gate && livegate`: each requires
booting a real `scd` binary from a clean clone of HEAD (`just run`) and driving a real SSE task
turn through the real jail. Writing and certifying 7 of these in the SAME round as the 11 I already
wrote and ran (including one already-necessary `--apply-live` pass) would be running the LIVE
harness repeatedly in what the conductor addendum explicitly names as the thing to avoid: "never in
a sweep or a retry loop" (`ops/conductor/ADDENDUM.md` §0). Deferred to a dedicated next round whose
own sweep is this one unit, not stacked onto this one. Recorded here rather than silently dropped —
`TODO-L3.9.md`'s plan item 7 is building; its mutant pass is not, and should be the next reviewer
round's whole focus.

## The builder's `## HOLES` (`REPORT-CODE-b3.md`) — unchanged, correctly deferred again

All six are byte-identical to what `REPORT-CODE-b2.md`/`REVIEW-CODE-r4.md` already named and
resolved/deferred, and the builder said so explicitly ("I did not find anything this round that
REPORT-CODE-b2.md/REVIEW-CODE-r4.md had not already named"). Re-checked against this round's own
mutant pass and nothing changed the disposition:

1. **C2's boot-sweep/zeroize reach** — still `cmd/scd` wiring (Q-L5.8), not `services/codeagent`'s
   or this unit's gate to carry.
2. **`applianceForbiddenPaths`'s provisional cut** — named accurately; no gate requires more today.
3. **`ChangeSetView.ID` is `genID()`, not digest-derived** — re-checked against C6's own gates
   (G-L39-C6a–e): none observes `ChangeSetView.ID` at all, only `Files()`'s per-file fields. Still a
   real gap per `docs/07`'s own words, still correctly ungated rather than guessed at.
4. **`Result.Refs` always empty** — absence correctly represents absence; no CONTRACT clause
   requires otherwise.
5. **`CheckSummary.CheckID` stamped `""` in `streamTask`** — still real, still `gates/code`'s to
   gate if anywhere (C9–C12's round, now explicitly deferred per the section above).
6. **`H-code-c` (`/v1/code/apply`'s handler)** — still deferred; `Apply`/`Revert` still have zero
   `ToolHandler` callers by construction, confirmed again this round by `m-c6-tool-reaches-apply`'s
   own mutant (the one path that WOULD reach it is exactly what that mutant adds and the gate
   catches).

**CONTRACT.md §Holes item 4 (`C6`'s `ApplyRecord.before` is unexported, so no `gates/L3.9` gate can
inspect it directly) — re-checked this round, as the CONTRACT's own text asked.** Confirmed by
construction: every `G-L39-C6` assertion observes `ws`'s bytes on disk, never `before` itself, so a
mutant that corrupted `before` without changing any observable revert result would pass unnoticed
by every mutant I wrote or could write against these frozen gates. This is the one gap this file's
own author flagged as structurally unreachable from here, not an oversight I'm newly discovering —
recorded again so it stays visible rather than quietly resolving itself off this list.

## Where the builder was right

- **`REPORT-CODE-b3.md` stopped at "the reviewer's exam to write, not the builder's"** rather than
  inventing mutants itself to call its own round more finished — the exact discipline this method
  depends on, stated plainly rather than just followed silently.

## My own errors

- The `treeSize`-only mutant design for 24CODE-P1 (§2 above) — caught by testing it empirically
  against the real source before writing it as a committed mutant, not by re-reading the CONTRACT
  harder. Recorded because the INSTINCT (revert the function the CONTRACT names first) was wrong in
  a way reading alone would not have caught; running it was what caught it.
- I did not notice `gates/L2.1`'s two mutants had rotted until I tried to add a ninth one and ran
  the unit's own `--apply-all` for the first time since the 2026-10-11 amendment landed. The
  amendment itself (adding `Code` to `Kind.known()`) was reviewed and committed correctly; what was
  missing was re-running the OTHER unit's mutant sweep at the time of a change that touched its
  anchors, not just the unit being directly amended.

## `--apply-all` / `--apply-live` — verbatim, both units

```
$ sh scripts/mutants.sh --apply-all gates/L3.9
[... 16 RED, 2 DEFERRED ...]
MUTANT PASS (PARTIAL): 16 mutant(s) made their gate RED.
  2 livegate mutant(s) DEFERRED — mutation applies, verdict NOT certified here.

$ sh scripts/mutants.sh --apply-live gates/L3.9
[... 18 RED ...]
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/L2.1
[... 9 RED ...]
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

## Where this leaves the queue

`Q-L3.9`'s agent half (C4/C5/C6/C8/C13) and the 24CODE-P1 fix (C2f/C2g) are now ACCEPTED — gates
green, mutant pass certified, per this role's own §3 standard (the recorded set, not exhaustive
coverage — see the honest gap list above). `gates/L2.1`'s 2026-10-11 amendment (G2.1h) is likewise
accepted, and its two incidentally-discovered rotted mutants are repaired. **Next round, in order:**
(1) `gates/code`'s own acceptance mutant pass (C9–C12, 7 named shapes, deliberately not attempted
this round — see above); (2) if time remains after that, a mutant for the LIVE full-bait gates
(`G-L39-C4e`/`C4f`/`C5c`) named above as the most consequential coverage gap; (3) `Q-L5.8` (the Code
surface) stays queued behind both, per `BUILD-QUEUE.md`'s own order for this tree.
