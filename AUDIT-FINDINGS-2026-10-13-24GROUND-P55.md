# AUDIT FINDING — `24GROUND-P55` — PROVER PASS 212

**Where:** `api/grounding/support.go`, `leadNamesOwnAcronym` (line 2837, the carve-out backing `G-PCX-head`
— `24GROUND-P45`/`D-32`, accepted as part of `gates/grounding-premise-construction`), called from
`dropsFrontedAdjunct` at line 2744, the FIRST of `dropsFrontedAdjunct`'s three fronted-segment carve-outs
and the one checked before either `leadDenotesEntity`-guarded carve-out (`secondDisjunctByFullName` at
line 2764, `mainClauseRenamesLead` at line 2791).

**The property claimed.** `dropsFrontedAdjunct`'s own doc comment and `G-PCX`'s `CONTRACT.md` both state
`leadNamesOwnAcronym`'s precondition in words: the text before the sentence's first comma (`lead`) is the
SAME entity's own name continuing past the comma into its own parenthetical acronym, so a claim citing
that acronym alone has dropped nothing. The code never checks that `lead` actually denotes an entity at
all — `leadNamesOwnAcronym(afterComma, claimSet)` takes only the text AFTER the comma and the claim's
token set; `lead` itself never reaches it, and `leadDenotesEntity` (the exact guard `24GROUND-P50`'s
`FRA-3` fix added for `mainClauseRenamesLead`'s identical presupposition, and `24GROUND-P52`'s `CLD-3` fix
just added for `secondDisjunctByFullName`'s identical presupposition) has no counterpart here at all. This
is the SAME structural flaw `24GROUND-P50` and `24GROUND-P52` already found and fixed in this function's
two siblings, now found in the third, oldest, and first-checked carve-out — one that CLD-3's own change
window (`bfa73081d`/`e74582370`, landed since my last pass) did not touch.

**The effect measured.** MEASURED directly, both backends, through the EXPORTED, production
`grounding.ChunkBacksClaim`, disposable white-box probes deleted after measurement (`api/grounding/
zzprover212_test.go`, package `grounding`, for the deterministic half; `zzprover212real/
zzprover212real_test.go`, a throwaway top-level package importing `api/grounding` and `services/entail`,
for the real-backend half — both deleted, `git status --short` clean before and after, confirmed).

Minimal pair, default lexical veto (no entailer activated):
- `chunk = "In early trials, the Thermal Imaging Device (TID) achieved an 85 percent hit rate."`
- `claim = "TID achieved an 85 percent hit rate."`
- `leadDenotesEntity("In early trials") = false` (correctly: FRA-3/CLD-3's own guard recognises this lead
  is not an entity)
- `leadNamesOwnAcronym(" the Thermal Imaging Device (TID) achieved...", claimSet) = true` (fires anyway —
  this carve-out never consults `leadDenotesEntity`)
- `dropsFrontedAdjunct(chunk, claimToks) = false` ("nothing was dropped")
- `ChunkBacksClaim(chunk, claim) = true` — **ADMITTED. Want `false`**: a trial-scoped figure generalised to
  an unscoped one, the identical fabrication shape `24GROUND-P50`/`24GROUND-P52` already named for this
  function's other two carve-outs.

Second, independently-worded pair, same shape, same result:
- `chunk = "Following extended trials, the Night Vision Goggles (NVG) achieved a 90 percent reliability
  score."`, `claim = "NVG achieved a 90 percent reliability score."` → `leadDenotesEntity = false`,
  `leadNamesOwnAcronym = true`, `ChunkBacksClaim = true` (ADMITTED).

**Re-measured under the real on-box entailer** (`gates/entail-pin/loadout-entail.json`'s pins, the same
pin `G-CWP`/`G-CLD`/`G-FPR`/`G-BKP` all activate, via a direct `entail.NewClient` + `grounding.UseEntailer`
in the throwaway top-level package, torn down after): a direct sanity call confirms the model itself reads
both pairs as a clean Entailment, not a scope mismatch it might independently catch —
`client.Entails(chunk, claim)` = `Entailment, prob=0.9980` (first pair) and `Entailment, prob=0.9955`
(second pair) — and `grounding.ChunkBacksClaim` under the real backend is `true` for both. The hoisted
guard never reaches the entailer either way (same posture `24GROUND-P41`/`24GROUND-P50`/`24GROUND-P52`
already established for this file: `adjunctGuard` is deterministic and backend-independent), but unlike
those findings this one does not rest on "expected by structure" for the ADMIT outcome downstream of the
guard — the real model was asked directly and it also admits.

**Control, cleared, not disputed.** The genuine-entity-lead row this carve-out exists for stays correctly
admitted and is unaffected: `chunk = "Sight Unit Small Arms, Trilux (SUSAT) achieved an 85 percent hit
rate."`, `claim = "SUSAT achieved an 85 percent hit rate."` → `leadDenotesEntity("Sight Unit Small Arms") =
true`, `leadNamesOwnAcronym = true`, `ChunkBacksClaim = true` (correctly admitted either way — this finding
does not ask for that row to change).

**Non-regression control.** `gates/grounding-premise-construction`, `gates/grounding-coordinated-disjunct`
and `gates/grounding-fronted-redundancy` — the three units that read `leadNamesOwnAcronym` or its sibling
carve-outs — were re-run in FULL, unmodified, after the probe: `go test -tags gate -count=1
./gates/grounding-premise-construction/... ./gates/grounding-coordinated-disjunct/...
./gates/grounding-fronted-redundancy/...` → all three `ok`, no row touched. This finding does not reopen
any named arm of any of the three; it is an adjacent, unexercised input shape none of their fixtures vary.

**Why the gate and its mutant both missed it.** `G-PCX`'s own `CONTRACT.md` (where `leadNamesOwnAcronym`
was born, `24GROUND-P45`/`D-32`) names only the acronym-continuation shape itself (`G-PCX-head`, now
withdrawn from the admit-set for an unrelated reason, `D-34`) and never varies what `lead` IS — its fixture
always fronts the SAME entity's own real name. `G-CLD`'s own `CONTRACT.md` names `leadNamesOwnAcronym`
explicitly as the sibling mechanism its own `G-CLD-ctl-first` control depends on staying green ("Already
correctly admitted (`G-PCX`'s `leadNamesOwnAcronym`)"), but no arm or residual of `G-CLD` — including the
brand-new `CLD-3`/`G-CLD-ctl-fronted-adjunct-then-coord` arm this window added — varies `leadNamesOwnAcronym`
itself; `CLD-3`'s own scope is `secondDisjunctByFullName` only, by name, in both the CONTRACT text and the
mutant (`gcld-revert-cld3-precondition.sh`'s own comment: "isolates CLD-3's own companion fix from
mechanism (b) itself"). No gate anywhere in the tree grep-matches `leadNamesOwnAcronym` with a fronted
non-entity lead in its own fixture. The same root cause (checking only the after-comma shape, never asking
what `lead` denotes) that `24GROUND-P50` found in `mainClauseRenamesLead` and `24GROUND-P52` found in
`secondDisjunctByFullName` was fixed twice, by name, in two siblings — and never generalised to the
function that predates both and runs first.

**Reachability / blast radius.** Backend-independent on the GUARD side (deterministic, runs before either
Entailer backend is consulted, identical posture to every other finding in this file's lineage) and now
also confirmed, not merely assumed, on the ADMIT side under the real entailer — the model agrees. The
trigger shape (a fronted temporal/conditional frame, then a comma, then an entity closed by its own
parenthetical acronym the claim cites alone) is the same spec-sheet/vision-systems genre `G-CLD`'s and
`G-PCX`'s own fixtures are drawn from, and is textually CLOSER to ordinary than either of the two already-
fixed siblings: `leadNamesOwnAcronym` fires on ANY acronym-closed entity following ANY comma-fronted lead,
with no coordinator and no second-comma renaming-span requirement to narrow it — strictly fewer structural
preconditions than either `secondDisjunctByFullName` (needs a coordinator and a second acronym) or
`mainClauseRenamesLead` (needs a second comma-bounded bare NP), so the unguarded carve-out is reached by a
strictly WIDER set of sentences than either of the two just-fixed siblings.

**Fix (a property, not code).** The same shape FRA-3/CLD-3 already established for the other two carve-outs:
`leadNamesOwnAcronym` must not fire unless `leadDenotesEntity(sentence[:i])` is true — gating it on the
existing, shared guard, the natural third call site next to the two the builder just added one comma over.
A fix widening `leadDenotesEntity`'s own `frontedFramePrepositions` map beyond `"in"`/`"following"` is a
separate, already-named residual (`G-CLD/CONTRACT.md` §5 items 7/8) and not required to close THIS finding
— `leadDenotesEntity` already correctly returns `false` for both probe pairs above; the gap is only that
`leadNamesOwnAcronym` never asks it.
