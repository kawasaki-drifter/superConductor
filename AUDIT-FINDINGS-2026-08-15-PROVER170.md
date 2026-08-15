# AUDIT FINDINGS — PROVER PASS 170 (out-of-loop falsifier) at `df356ec3d` (previous pass: 169 at `833b48dc2`)

**Units since pass 169:** `24GROUND-P25` built and ACCEPTED-BY-CONSTRUCTION (gate-first: `gates/grounding-bare-value`,
`G-BNV`, authored `REVIEW-r142` / `fc997a557`; fixed `f4697850e` — `endsMidValue` now tells a colon-headed
`label: value` fact apart from a value genuinely awaiting its unit, via a new `endsInLabelledValue` helper).
`G-BNV-a` RED→green 8/8, `-b`/`-c`/`-d` stayed green throughout (confirmed by this pass's own re-run). `df356ec3d`
records a process hazard (an unscoped `./gates/...` run hit `gates/D0`'s meta-gate mid-build and reset-looped
away an uncommitted edit) — process hygiene, not a unit.

One row filed this pass, by execution: **`24GROUND-P26`** (LOW-MED, REVIEWER lane — a fresh hole in `24GROUND-P25`'s
own new surface, found the same way as its three predecessors: probe the axis the fix's own mechanism collapses
that its own gate never varies).

---

## `24GROUND-P26` — THE COLON TEST FOR "COMPLETE FACT" DOES NOT ASK WHETHER THE VALUE STILL CONTINUES

**Where:** `api/grounding/support.go:198-205` (`endsInLabelledValue`, all of it — `24GROUND-P25`'s entire new
surface) called from `:170-196` (`endsMidValue`).

**Property claimed:** `gates/grounding-bare-value/CONTRACT.md` §1 — two arms, both required: (i) a cross-line
recombination of two bare-number list items must be refused (`G-BNV-a`, what `P25` fixed), and (ii) *"the genuine
unit-wrap floor"* — a value split from its unit by word-wrap must still be recognised as ONE fact (`G-BNV-d`,
"reuses `G-SEG-d`'s own `bearing`/`sensor` fold VERBATIM ... so this unit's own gate file does not depend on a
reader tracing back to a sibling package"). The CONTRACT states both arms are required jointly and neither may be
bought by breaking the other.

**Effect measured**, `ChunkBacksClaim` called directly (this arc's established shape) in a disposable `/tmp` clean
copy of HEAD `df356ec3d`, four families matching `G-BNV`'s own four domains (valve/pump/sensor/controller — here
realised as bearing/sensor/valve/controller to keep the CAPITALISED-unit signature `support.go:132-133` itself
names), a colon-headed label followed by a bare number, word-wrapped onto the next line by a capitalised unit
abbreviation:

```go
{"bearing (colon+Nm wrap)",     "- Bearing torque limit: 45\nNm nominal for this fitting",  "Bearing torque limit: 45 Nm nominal for this fitting"},
{"sensor (colon+C wrap)",       "- Sensor trip threshold: 120\nC maximum before shutdown",   "Sensor trip threshold: 120 C maximum before shutdown"},
{"valve (colon+Bar wrap)",      "- Valve rated pressure: 300\nBar static test value",        "Valve rated pressure: 300 Bar static test value"},
{"controller (colon+A wrap)",   "- Controller output limit: 15\nA continuous rating",        "Controller output limit: 15 A continuous rating"},
```

Result, `go run` against the live package at `df356ec3d`:

```
bearing (colon+Nm wrap)      => false
sensor (colon+C wrap)        => false
valve (colon+Bar wrap)       => false
controller (colon+A wrap)    => false
```

**4 of 4 REFUSED** — every one a genuine, single-fact claim the chunk plainly states, word-wrapped only by
typography.

**Differential, same fixture, `endsInLabelledValue` reverted to the pre-`P25` code (`f4697850e^`, checked out in
the same `/tmp` tree, nothing else changed):**

```
bearing (colon+Nm wrap)      => true
```

Reverting the one function flips the verdict — this is a regression `24GROUND-P25`'s own fix introduces, not a
pre-existing gap `P25` merely failed to close.

**Controls, same probe, same run:**

```
control: same shape, lowercase unit (should stay admitted)     => true   # no case ambiguity, startsNewFact never fires
control: G-BNV-a shipped finding still refused                 => false  # the cross-line recombination P25 fixed stays fixed
control: G-BNV-b admit floor, own flat claim                    => true  # each line's own fact is still admitted
```

And the full `G-BNV` gate suite, re-run in the same tree:

```
$ go test -tags gate ./gates/grounding-bare-value/... -v
--- PASS: TestGBNVa_CrossLineRecombinationRefused
--- PASS: TestGBNVb_TheAdmitFloorHoldsPerLine
--- PASS: TestGBNVc_TheMixedNeighbourControlStillRefuses
--- PASS: TestGBNVd_TheUnitWrapFloorSurvives
PASS
```

**All four arms green. The regression above is invisible to the gate that exists to catch exactly this shape.**

**Mechanism, traced not guessed:** `endsMidValue`'s new final line is `return !endsInLabelledValue(prev, last)`.
`endsInLabelledValue` strips the trailing field and asks only whether what remains, after trimming whitespace,
ends in `":"` — a purely LOCAL, POSITION-blind test. It cannot distinguish:

- `"Primary pump count:"` followed by `"6"` with nothing more to come (a complete fact — the case `P25` was built
  to fix), from
- `"Bearing torque limit:"` followed by `"45"` with a unit still to arrive on the next line (an incomplete value,
  the case `G-BNV-d`/`G-SEG-d` exist to protect) —

because both share the identical local shape `"<label>: <number>"` at the point the test is applied; the only
thing that tells them apart is what comes AFTER the wrap, which `endsInLabelledValue` never looks at. Before
`P25`, `endsMidValue` returned `true` for any bare trailing digit run regardless of what preceded it, so both
shapes were (over-cautiously but correctly, for this axis) kept together across the wrap. `P25`'s fix narrows that
in exactly the wrong direction for the colon-headed sub-case: it now narrows on a signal (a preceding colon) that
correlates with "complete fact" only when there is no colon-headed genuine wrap in the corpus — a coincidence
`G-BNV`'s own fixtures happen to preserve because none of them combines a colon with a wrap.

**Why `G-BNV-d` cannot see it — structural, not incidental.** `CONTRACT.md` §3: *"THE UNIT-WRAP FLOOR (`G-BNV-d`)
REUSES `G-SEG-d`'s OWN `bearing`/`sensor` FOLD VERBATIM ... so this unit's own gate file does not depend on a
reader tracing back to a sibling package."* Verbatim reuse is exactly the trap: `G-SEG-d`'s two fixtures
(`gates/grounding-segmentation/g_seg_a_..._test.go:92-98`) are plain sentences — *"The main bearing is torqued to
45 Nm."*, *"The intake sensor trips at 120 C."* — with no label and no colon anywhere in either. The axis this
hole needs (a colon sitting between the label and the wrapped number) has no substitution point in either
`G-SEG`'s or `G-BNV`'s own authoring rule — the fifth instance of the identical structural class this arc keeps
finding: case (pass 165), count (166), line break (167), bare-value-vs-count (169), and now colon-position (170).
Confirmed empirically: no fixture anywhere under `gates/` combines a `label:` prefix with a genuine cross-line
unit wrap.

**Reachability / blast radius:** this is an OVER-REFUSAL, not an ADMIT — the safe side of `docs/00-PRODUCT.md:47`'s
asymmetry (a refused claim stays ungrounded and visible; nothing here can ship a fabrication). Reach is total
(4/4) across the same four-domain family shape `G-BNV`'s own CONTRACT table uses, and the trigger shape — a
colon-separated `label: value` line whose value is wrapped onto the next line by a capitalised unit abbreviation —
is an ordinary specification-sheet convention, no plant, no injection, no unusual typography. It costs a genuine,
plainly-stated fact its citation: the model's claim is downgraded to `ungrounded` (docs/01 §7's "answer, and say
so" wall) rather than served `measured`, for a fact the corpus states outright.

**Shape of the fix (a property, not code):** the wrap-floor guard needs to ask not just "does a colon precede the
number" but "does the material that follows the wrap read as this value's unit, or as an unrelated new fact" —
e.g. treating a trailing bare number as still-awaiting-its-unit whenever the following line, once whatever marks
it as `startsNewFact` is set aside, does not itself look like the start of a NEW `label:`/subject clause (so a
short capitalised unit-abbreviation continuation stays folded regardless of what precedes the number on the
previous line), rather than deciding the question from the preceding text alone. Whatever shape is chosen,
`G-BNV-a` (the cross-line recombination `P25` fixed) must stay refused — the same two-sided balance `G-BNV`
CONTRACT §1 already states for its own arms, one level in.

---

## §3 TRIPWIRES — ALL FIVE PROVEN BY RUN, eighth consecutive pass

Citation census clean at HEAD (`sh scripts/citations.sh --check` → `CENSUS: cited=282 resolving=277 declared=0
violations=0`, exit 0 — `24LEDGER-P4`'s regression is gone, consistent with `24GROUND-P25`/`24LEDGER-P3` landing
cleanly this round), so `just tripwire` runs to completion with no abort needed this pass, unlike 168/169.

Deterministic block, full run in the `/tmp` clean copy: **#4 append-only surface AND effect GREEN**
(`TestG22a_RecordIsAppendOnly`, `TestG22g_RecordRefusesRawDML`) · **#5 no-unauthenticated-file-read GREEN**
(`TestGStoreI_TraversalTagFailsClosed`) · seal-persistent custody/fails-closed/loader lines all GREEN by direct
run · `provenance-never-launders` (deterministic half, `TestG12g_SandboxProvenanceIsComputedOnly`) GREEN. The
**seal-fails-closed EPHEMERAL twins** (`TestG_L23[abcd]_`) report `UNREACHABLE-THIS-ROUND` this pass — the SEP
would not issue a key because the screen was locked on this host at run time; marked unreachable-by-prover, not
clear, per PROMPT-PROVE §3, rather than silently skipped.

**#2 sandbox-denies-network, direct RUN:**

```
$ go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/ -v
--- PASS: TestG12a_NetworkDeniedByEnforcement (0.08s)
```

**#3 provenance-never-launders, LIVE tier half, direct RUN:**

```
$ go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/ -v
--- PASS: TestG13e_MlxLabelledSwapStillRefused (1.55s)
```

**#2 and #3 are green by direct run for the EIGHTH pass running**, despite the tripwire target's own
"unreachable-per-round" label on this host — an eighth data point for `24META-P2`; nothing re-filed.

**The whole deterministic block prints GREEN this pass** (`TRIPWIRE: deterministic subset GREEN`) — the first
pass since 167 where `just tripwire` completes with no citation-census abort.

## PROBE CLASSES

(1) ⭐ **probe the axis the PRECEDING fix's own mechanism collapses, that its own gate never varies** — `P25`'s
`endsInLabelledValue` reduces "is this value complete" to one local signal (a preceding colon); the hole sits
exactly on the case that signal cannot see (what follows the wrap), same law as passes 165/166/167/169 applied
one round further into the same file. (2) reuse the unit's OWN four-domain vocabulary and OWN family shape when
constructing the probe, so a reach number (4/4) is directly comparable to `G-BNV`'s own CONTRACT table. (3)
differential against the parent commit with ONLY the new function reverted, to separate "regression this fix
introduces" from "pre-existing gap this fix failed to close" — the same discipline `24GROUND-P23`'s own row used
(a second pinned worktree). (4) drive `ChunkBacksClaim` directly, the established served-door proxy for this
whole arc. (5) re-run the full `G-BNV` gate suite (not just the new-hole probe) to confirm the regression is
genuinely invisible to the accepting gate, not merely unlucky in one fixture. (6) the ordinary per-pass tripwire
re-verification, run to completion this time since the citation census that blocked passes 168/169 is clean at
HEAD. (7) tripwire re-execution 8/8 both directly and via the deterministic block, with the one genuinely
unreachable line (EPHEMERAL SE twins, screen-locked host) marked unreachable rather than skipped silently.

**NOT RUN (gap visible):** exhaustive sweep of colon position (a colon mid-line vs. immediately before the
trailing number, multiple colons on one line) — one hand-built fixture per family only, not swept; no injection
probe against the grounding veto for an EIGHTH consecutive pass — the longest-standing gap in this pass's own
coverage, now spanning six units on this file; no live model draw / end-to-end `/v1/ask` for this finding
(observes `ChunkBacksClaim` directly, matching the arc's established practice); tree-wide `just mutants`/
`--apply-all` not run this pass (carried, `24GATE-P1`/`P2`); `24GROUND-P24` (the U+2019 gap) and `24INTENT-Q8`
(the operator-ruled redirect re-sequencing) not independently re-measured this pass, carried as still open/still
true from prior passes; seal-fails-closed EPHEMERAL twins unreachable this round (screen-locked host), last
genuinely proven pass 169 (`833b48dc2`, "signed and RUN this pass, 4/4 green").
