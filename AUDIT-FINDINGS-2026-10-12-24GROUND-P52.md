# AUDIT FINDING — 24GROUND-P52 (HIGH) — PROVER PASS 210

**Where:** `api/grounding/support.go`, `secondDisjunctByFullName` (the `G-CLD` carve-out inside
`dropsFrontedAdjunct`, `24GROUND-P48` mechanism (b), accepted `ba2f41c2b`).

**Property claimed** (`gates/grounding-coordinated-disjunct/CONTRACT.md` §0/§1, `CLD-1`): a claim about
one member of a coordinated list, named by its own full designation, "has not dropped anything... `lead`
is never a fronted adjunct here, it is the FIRST coordinated item's own name." The property is stated
about what `lead` (the sentence text before the first comma) **is** — the first coordinated item's own
name continuing past the comma — not merely about what follows the comma.

**The effect measured.** The code never checks what `lead` is. `secondDisjunctByFullName` takes only
`afterComma` as an argument and reads the shape `[words] (ACRONYM1) or [words] (ACRONYM2)`; if the claim
names ACRONYM2's entity in full, it returns `true` ("nothing dropped") regardless of what `lead` actually
is. This is the identical structural flaw `24GROUND-P50` found in `G-FRA`'s sibling carve-out
(`mainClauseRenamesLead`, which also reads only the post-comma shape) — found here, one carve-out over, in
a unit accepted in the *same* round `24GROUND-P50` was filed against the other one. The reviewer's own
companion fix for `24GROUND-P50` (`leadDenotesEntity`, FRA-3) was uncommitted in the working tree when
this pass measured the finding below and landed at `658cfa58f` while this writeup was being finished; its
diff patches only the `mainClauseRenamesLead` call site (adding `leadDenotesEntity`/
`frontedFramePrepositions`) and leaves `secondDisjunctByFullName` byte-for-byte unchanged — confirmed
directly from that commit's own diff, not assumed — so this finding is not mooted by it landing.

Minimal pair, measured end-to-end through the **exported, production** `grounding.ChunkBacksClaim`
(default lexical veto — no `UseEntailer` call in this process; `dropsFrontedAdjunct`/`adjunctGuard` are
backend-independent hoisted preconditions regardless, see Reachability below), in a disposable white-box
test (`api/grounding/zzprover210_gcld_test.go`, deleted after measurement; `git status --short` clean
before and after):

```
sentence = "In early trials, the Thermal Imaging Device (TID) or Night Vision Goggles (NVG) achieved an
            85 percent hit rate."
claim    = "Night Vision Goggles achieved an 85 percent hit rate."

dropsFrontedAdjunct(sentence, claimToks) = false  (claims nothing was dropped -- WRONG)
sentenceBacksClaim(sentence, claim)      = true
ChunkBacksClaim(sentence, claim)         = true   (ADMITTED -- WANT false)
```

The claim drops the sentence's only scoping information (the 85% figure is scoped to "early trials," not
general operation) and is wrongly admitted as if the two sentences assert the same thing — the same
"trial-scoped figure generalised to an unscoped one" shape `24GROUND-P50` named, now reached through
`G-CLD`'s own carve-out instead of `G-FRA`'s.

**Reproduced on a second, independently-worded pair:**

```
sentence = "Following extended trials, Thermal Imaging Device (TID) or Night Vision Goggles (NVG)
            achieved a 90 percent reliability score."
claim    = "Night Vision Goggles achieved a 90 percent reliability score."

dropsFrontedAdjunct(sentence, claimToks) = false
ChunkBacksClaim(sentence, claim)         = true   (ADMITTED -- WANT false)
```

**Why `frameGuard`/condition (4) does not independently catch it (ruled out, not assumed).** Neither
"trial(s)" nor "following" is in `frameOperators` — confirmed directly, `frameOperatorsIn(lead)` returns
an empty map for both sentences' leads. With nothing for condition (4) to require, the claim's fate rests
on `dropsFrontedAdjunct` alone.

**A listed-operator control, checked to confirm the gap is specific to UNLISTED frame vocabulary, not a
property of "fronted-adjunct-then-coordinated-pair" generally:**

```
sentence = "During the 2019 trials, Thermal Imaging Device (TID) or Night Vision Goggles (NVG) were
            issued to all crews."
claim    = "Night Vision Goggles were issued to all crews."

dropsFrontedAdjunct(sentence, claimToks) = false  (the carve-out STILL wrongly fires, confirmed)
sentenceBacksClaim(sentence, claim)      = false  (correctly refused anyway)
```

Isolated directly: `"during"` IS in `frameOperators`' TEMPORAL RESTRICTION class, and — unlike the hoisted
`frameGuard` wrapper, which deliberately excludes that class (its own doc comment explains why: condition
(5)/(6) exist to cover it instead) — `sentenceBacksClaim`'s own INLINE condition (4) does **not** exclude
it. So this control is refused via condition (4) directly, a guard this finding's two admitting pairs never
reach because their own frame words are absent from the lexicon entirely. This is not a coincidental mask
of the same kind pass 209 logged for its own third construction — it confirms the boundary of the gap
(unlisted frame vocabulary only), rather than clearing an unrelated confound.

**Two confounds on the admitting pairs checked directly, not assumed clear:**

1. Condition (3) (ordinary bigram/order). Diagnostic instrumentation (`adjacentPairs`/direct iteration)
   shows the ordinary check fails on both admitting pairs — the acronym parenthetical interrupts the one
   adjacency the claim needs (`(goggles, were)` is not among the chunk's bigrams; the chunk's actual
   neighbour of `goggles` is `nvg`). But `admitsBlockRelocation(chunkToks, claimToks)` independently
   measures `true` for both pairs (the excised block `[thermal imaging device tid or]` and the remaining
   claim both recur as literal contiguous runs in the chunk), so condition (3) does not save either case —
   confirmed by direct measurement, not inferred from the final `ChunkBacksClaim=true` alone.
2. Condition (1) (content coverage) and (2) (polarity): both pass trivially (claim tokens are a literal
   subset of the chunk's; no negation on either side) — checked directly via `contentTokens` output, not
   assumed.

**The unit's own fixture, re-run unmodified as a control, continues to behave as documented** — this
finding does not touch the `lead`-is-really-an-entity shape `gates/grounding-coordinated-disjunct` was
built to admit (`"Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights (LDS) - for
use with the SA80."` ⊢ `"SpecterOS Lightweight Day Sights - for use with the SA80."` → `ChunkBacksClaim =
true`, as accepted).

**Why the gate and its mutants missed it.** `CONTRACT.md` §5 residual 2 names only "a THIRD coordinated
member, or a coordination joined by a comma instead of `or`" as unmeasured. No residual, and no arm
(`G-CLD-second`, `-ctl-first`, `-ctl-either`, `-ctl-wrong-target-first`, `-ctl-wrong-target-second`,
`-ctl-right-target-first`), varies what `lead` IS: every arm shares one premise chunk
(`p43-candidate-rows.json` rows 2/4/5) in which `lead` ("Sight Unit Small Arms") genuinely is the first
coordinated entity's own name. No arm fronts an unrelated adjunct ahead of the same coordination, so no
arm could have caught this — the identical shape of miss `24GROUND-P50`'s own write-up documented for
`G-FRA`'s fixture one unit over.

**Reachability / blast radius.** `dropsFrontedAdjunct` (called by `adjunctGuard`) is a deterministic
precondition checked BEFORE either Entailer backend is consulted (support.go:1383-1398's own doc comment,
`24GROUND-P41`'s hoist) — activating the real on-box entailer does not route around this, the same
argument `24GROUND-P49`/`24GROUND-P50` both already rely on for this file. Not separately re-run against
the real backend this pass; expected-by-structure, not separately confirmed (named as a gap below, the
same posture pass 209 logged for the identical reason). The trigger shape — any unlisted fronted
adjunct, anywhere in the same sentence as a coordinated, acronym-closed pair of named entities, however
far the pair sits from the dropped material — sits in the same spec-sheet/equipment-list genre as the
unit's own fixture, which is itself built from one such coordinated pair inside a longer vision-systems
list; corpora of this shape routinely front a trial/pilot/evaluation-phase qualifier ahead of a list of
alternatives.

**Fix (a property, not code, for the reviewer to gate):** `secondDisjunctByFullName` must not fire unless
`lead` is affirmatively confirmed to be the SAME entity's own name continuing past the comma — the same
positive signal `leadNamesOwnAcronym` already requires one call site over (an acronym-closed designation
for `lead` itself), or equivalently `leadDenotesEntity`'s own check once FRA-3 lands, applied to this
carve-out too. Both `G-FRA`'s and `G-CLD`'s carve-outs share one root cause (deciding whether `lead` is an
entity by looking only at what follows the comma); a reviewer fix that patches `mainClauseRenamesLead`
(FRA-3) without patching `secondDisjunctByFullName` leaves this row open.

**Reopens nothing already accepted.** Every named arm of `gates/grounding-coordinated-disjunct` was
re-checked unmodified (the fixture control above) and stays as documented; the finding is that the
carve-out backing `G-CLD-second` over-admits on an adjacent, unexercised input shape the unit's own
fixture never varies.

## Probe classes run this pass

1. Orientation: diffed `AUDIT-LOG.md`'s last recorded pass (209, `e8b9522a7`) against HEAD. Units accepted
   in the window: `G-CLD` (`24GROUND-P48` mechanism (b), `ac3148ae1`/`ba2f41c2b`) and `G-FCB`
   (mechanism (c) half, `b11e55cda`/`e8b9522a7`/accepted `261d9db93`). Out of scope, confirmed and left
   untouched: `G-FRA`'s own FRA-3 companion fix for `24GROUND-P50` (CONTRACT amended at `cd0e8fbc6`, but
   the actual code — `leadDenotesEntity`/`frontedFramePrepositions` — sits UNCOMMITTED in the working tree,
   not yet mutant-certified or reviewer-accepted); the reviewer's own new finding `24GROUND-P51`
   (`sentenceContradicts` poisoning) and its `D-35` ruling, both already filed by the reviewer, not
   something for this pass to re-find.
2. CONTRACT-directed falsification, same discipline passes 206-209 established: read
   `gates/grounding-coordinated-disjunct/CONTRACT.md` in full, identified that the property (`CLD-1`/§0)
   is stated about what `lead` IS, confirmed the code never checks it, and asked whether the identical gap
   `24GROUND-P50` found in `G-FRA`'s sibling carve-out (committed and accepted the SAME round) recurs here
   — it does.
3. Direct function-level confirmation (`dropsFrontedAdjunct`, `sentenceBacksClaim`, `ChunkBacksClaim`,
   `frameOperatorsIn`, `adjacentPairs`, `admitsBlockRelocation`) to isolate which guard admits or refuses
   and why, bypassing the top-level boolean alone — the same discipline passes 208/209 used.
4. Two independently-worded minimal admitting pairs, one listed-operator control (confirms the boundary of
   the gap is "frame vocabulary absent from `frameOperators`," not the construction generally), and the
   unit's own real fixture re-run unmodified as a non-regression control.
5. Two confounds (condition (3)'s ordinary bigram check; `admitsBlockRelocation`) checked directly via
   instrumentation rather than inferred from the top-level result, after a first printed diagnostic showed
   the ordinary bigram check does fail on these pairs — avoiding exactly the mistake of assuming a passing
   top-level result means no intervening guard could have objected.
6. Standing-tripwire re-execution (below), including one FULL re-run after an initial transient failure,
   isolated and confirmed non-reproducing before being recorded as cleared rather than as a live finding.

## Not run, gap named

- `G-HOS` (`24GROUND-P49`'s own fix) remains unfalsified by any prover pass — carried forward unread at
  pass 209, still unread at this pass. Two consecutive passes have now logged this as a named gap rather
  than cleared; if a third pass passes over it again, that is itself a coverage signal (§2 of this role's
  own charter) and should be weighed against continuing to chase the `G-FRA`/`G-CLD` family.
- The reviewer's own in-flight `24GROUND-P50` fix (FRA-3) and `24GROUND-P51` (`sentenceContradicts`
  poisoning, with its `D-35` ruling) were read far enough to confirm scope/non-overlap with this finding,
  not falsified — both are uncommitted/still-open reviewer-lane items, not yet accepted units.
- No corpus-scale replay of how often "[unlisted fronted frame], [coordinated acronym-closed pair]" occurs
  in the real ingested corpus or the generator's actual output — hand-built minimal pairs only, the same
  discipline `24GROUND-P50` and this file's own sibling finding both use.
- Real-on-box-entailer behaviour for this exact pair was not separately run this pass; expected-by-structure
  (the same backend-independence argument `24GROUND-P49`/`24GROUND-P50` both rely on identically for this
  file), not separately confirmed.
- Whether `24GROUND-P52` is reachable through `/v1/ask` end-to-end was not measured — this pass, like the
  unit's own gates, stays at the `ChunkBacksClaim` level.

## Tripwires

Deterministic subset GREEN on completion (`just tripwire`, run to completion in the foreground, exit 0).
`citations.sh --check` violations=0 (cited=424 resolving=419). `lineage.sh --check` violations=0
(files=416). `TestG09` pass. Standing LIVE-hardware tripwires UNREACHABLE-PER-ROUND, unchanged from every
prior pass since 187.

**One transient failure recorded, not routed.** The FIRST `just tripwire` run this pass reported
`TestG_L23j_SECustodyNeverSilentlyDowngrades` FAILing with an `hdiutil`/scratch-volume error ("the free
space on the mission's working volume could not be read"; "hdiutil detach -force /dev/disk5: exit status
1... No such file or directory"), alongside a sweep-log line in the same run noting a SEPARATE, live-looking
volume (`/Volumes/sc-default-1d7c43a8`) that the boot sweep correctly declined to touch because "something
is using it." Isolated directly: `TestG_L23j` re-run alone, immediately after, PASSED cleanly (4.11s); a
full, fresh `just tripwire` re-run immediately after THAT was GREEN end to end, including this exact line.
Read as host-side `hdiutil` resource contention from concurrently-running gate processes each mounting/
unmounting their own RAM-backed scratch volumes in this long-running session — not a code regression: it
reproduces nowhere on retry, both in isolation and inside the full target, and `justfile`'s own
`seal-persistent-loader-fails-closed`/REOPEN-branch lines (the ones actually exercised every round on this
host) were green in both the failing and the clean run. Recorded here per this role's own "record what you
could not break too" discipline — this is not filed as an OPEN finding because it did not reproduce, but a
future prover hitting the same line should know it is a known, host-level flake under load on this box and
not assume it is novel.
