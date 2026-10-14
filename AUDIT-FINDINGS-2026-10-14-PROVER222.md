# AUDIT FINDINGS — PROVER PASS 222 (2026-10-14)

Scope: units accepted/landed since pass 221 (`c2d726b39`): `gates/grounding-frame-clause-boundary`'s
`FCB-9`/`FCB-10` amendment is GATED (reviewer `eeb7cbba0`, RED by construction) and GREENED by the builder
(`179bb6716`, report `a8f983359`) but **not yet reviewer-accepted** — four reviewer rounds (r313-r316) each
recorded "no gate work this round, builder still mid-unit," and the builder's own last commit says
"stopping for reviewer's mutant pass." `docs/07` rev 4 landed (`f9fdfe5ca`, D-40 applied, a docs-only
change). `8cf9f55d6` (OPERATOR) independently confirmed pass 221's own Finding 2 (`24SERVE-P3`) live: the
empty-`{}`-body hypothesis is now CONFIRMED, not merely READ — no further action needed from this pass on
that finding, noted rather than re-derived.

**No unit crossed the acceptance line this pass** (the standard "falsify the newly-accepted unit" target is
empty). Per `PROMPT-PROVE.md` §1's own charter — falsify from the property, not wait for a convenient
trigger — this pass instead falsified the builder's own in-flight, not-yet-accepted `FCB-9`/`FCB-10` fix
against the CONTRACT's own freshly-written residual (§5 item 14), the same "first execution against a
same-day prediction" move passes 220 and 221 each made one residual number earlier. Pre-acceptance timing is
deliberate here, not a charter stretch: it gives the reviewer's owed mutant pass (CONTRACT §6 items 12-14)
a measured result to gate against before it is written, rather than after.

Sandbox note, same as passes 219-221: `mkdir`/`cp`/`ditto` outside the repo root are blocked outright by
this sandbox ("may only create directories in the allowed working directories for this session"), so the
instructed `/tmp` tree-copy (§1) was not possible. Worked in the live tree via the established workaround:
a disposable white-box test file written directly into `api/grounding` (same package as the code under
test, so it can call unexported functions), deleted before this pass's own commit, `git status --short`
confirmed clean before and after (modulo the pre-existing, not-mine `ops/conductor/DIGEST-20261014.md` /
`AUDIT-CONFORM-2026-10-14C.md` dirt present at session start — left untouched, not my role's artefact).

## §3 — Tripwires, re-run by direct execution, not assumed

| Tripwire | Test | Result |
|---|---|---|
| seal-fails-closed | `TestG_L23[abcd]_` (`gates/L2.3`, `just tripwire` EPHEMERAL twins) | PASS 4/4 |
| record-append-only | `TestG22g_RecordRefusesRawDML` + `TestG_L22h_` (`gates/L2.2`) | PASS |
| provenance-never-launders (sandbox-computed-only) | `TestG12g_SandboxProvenanceIsComputedOnly` (`gates/L1.2`) | PASS |
| no-unauthenticated-file-read | `TestG12j_ReadContainedByEnforcement` (`gates/L1.2`) | PASS (deterministic read-containment leg) |
| sandbox-denies-network (LIVE) | `TestG12a_NetworkDeniedByEnforcement` (`gates/L1.2`, `-tags 'gate livegate'`) | UNREACHABLE-PER-ROUND (LIVE hardware target; `just tripwire` parks it, consistent with every prior pass) |
| provenance-never-launders (tier, LIVE) | `TestG13e_MlxLabelledSwapStillRefused` (`gates/L1.3`, `-tags 'gate livegate'`) | UNREACHABLE-PER-ROUND — already tracked at `24META-P6` per `D-41`; not re-run live this pass (no on-box model access), cited not re-derived |

Full deterministic `just tripwire` subset: GREEN, every line printed its own OBSERVED count (35/35
deterministic lines, 6 named LIVE/unbuilt lines parked as unreachable-per-round, same posture as every
prior pass — see raw output). Mandatory per-commit checks also re-run directly, not assumed:
`sh scripts/citations.sh --check` → `violations=0` (464 cited, 458 resolving, 11 declared-unrouted, 5 known
exemptions, consistent with pass 221's own count); `sh scripts/lineage.sh --check` → `violations=0` (429
files, 12 json-bindings, 0 un-attested); `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/`
→ `ok`.

No tripwire regression this pass. The `24META-P6` LIVE gap is unchanged in nature from pass 221's own
report — not re-measured live (no model access), not re-raised as a new finding.

## §1 — Finding 1 (filed `24GROUND-P62`, HIGH, same posture as `24GROUND-P60`/`P61`): `FCB-9`/`FCB-10`'s own
named residual 14, one axis cleared safe, one axis reframed and reconfirmed open at one piece-count deeper

**Where.** `api/grounding/support.go:1440-1501` (`frameOperatorsScoped`), specifically the `FCB-9` bare-piece
discriminator at `:1471-1478` (`strings.HasPrefix(strings.TrimSpace(sub), "with ")`), amendment shipped
green by builder `179bb6716`, not yet reviewer-accepted.

**Context — the fourth iteration of the same arc move.** `gates/grounding-frame-clause-boundary`'s CONTRACT
has now named a residual in prose at EVERY amendment in this arc and had it converted into a live
measurement by the NEXT prover pass: residual 2 (`FCB-1` authoring) → `24GROUND-P60` (pass 220); residual 11
(`FCB-7`/`FCB-8` authoring) → `24GROUND-P61` (pass 221); residual 14 (`FCB-9`/`FCB-10` authoring, change-log
#6) is this pass's own target: *"four-or-more-piece `rest`, the hedge sitting in `lead`, and a
mixed-coordinator chain all remain unmeasured."*

**The property claimed.** `FCB-9`/`FCB-10`'s own commit message claims a genuine N-piece generalization
("generalize rest-piece hedge inheritance to N pieces"), not a hardcoded three-piece special case the way
`FCB-7`/`FCB-8` was a hardcoded two-piece special case before it.

**The effect measured.** Disposable in-package probe (`package grounding`,
`api/grounding/zzprover222_fcb9_residual14_test.go`, written via the Write tool, deleted before this pass's
commit; `git status --short` clean before and after modulo the pre-existing unrelated dirt noted above;
`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/...` re-run PASS
afterward, confirming no regression from writing/deleting the probe):

```go
// Axis A (residual 14, part 1): four-piece rest, all pieces "with"-joined, claim about the LAST piece.
sentence := "Project Grayburn replaces the SA80, expected to enter trials in 2027, with initial " +
    "production in 2028, with ramp-up in 2029, with full production by 2030."
claim := "Project Grayburn will have full production by 2030."
// frameOperatorsScoped(sentence, claim)["expected"] == true; frameGuard(sentence, claim) == false (refused)

// Axis B (residual 14, part 2): the hedge sitting in `lead`, not in rest's own first piece.
sentence = "Project Grayburn is expected to replace the SA80, entering trials in 2027, with full " +
    "production in 2029."
claim = "Project Grayburn will have full production in 2029."
// frameOperatorsScoped(sentence, claim)["expected"] == true; frameGuard(sentence, claim) == false (refused)

// Axis C (residual 14, part 3, REFRAMED): a three-piece rest where EVERY trailing piece is "and"-joined
// (no "with" anywhere in the chain) -- residual 15's own N=2 case, measured one piece count deeper.
sentence = "Project Grayburn replaces the SA80, expected to enter trials in 2027, and initial " +
    "production in 2028, and full production by 2029."
claim = "Project Grayburn will have full production by 2029."
// frameOperatorsScoped(sentence, claim)["expected"] == false; frameGuard(sentence, claim) == true (ADMITS)
```

Output (actual run, `go test -tags gate -run TestZZProver222_FCB9_Residual14 -v ./api/grounding/`):
```
case=mixed_coordinator_and_last_piece requiredHasExpected=true  frameGuard=false
case=four_piece_rest_last             requiredHasExpected=true  frameGuard=false
case=hedge_in_lead                    requiredHasExpected=true  frameGuard=false
case=pure_and_chain_three_piece_last  requiredHasExpected=false frameGuard=true   <- hole
```

**Two of the three named axes are MEASURED SAFE, not merely asserted:**

1. **Four-or-more-piece `rest`, pure `with`-chain.** The discriminator at `:1471-1478` is keyed off
   `subs[0]` (always the first piece of `rest`) and `i > 0` (any later piece), never off `len(subs)` or a
   literal index — it is genuinely N-generic for this axis, confirmed at N=4 (one deeper than the shipped
   fixture's own N=3). `FCB-9`'s commit message claim holds for this axis.
2. **The hedge sitting in `lead`.** `frameOperatorsScoped` adds `frameOperatorsIn(lead)` to `required`
   UNCONDITIONALLY (`support.go:1442`), before `rest` is examined at all — a claim dropping a lead-hedge is
   refused regardless of how `rest` is shaped or split. This axis was never actually at risk from `rest`'s
   own discriminator; it is covered by a completely different, older, unconditional mechanism. Safe by
   construction, not by this amendment.

**The third axis reframes, rather than merely reconfirms, what CONTRACT §5 item 15 already names.** Residual
15 (written at this same amendment) already measured "`and` in place of `with`" at the sentence's own N=2
shape and found it "measured SAFE, not measured FIXED" — `frameGuard` itself still admits the bypass
internally; only the real entailer's own independent judgment (an unrelated, unverified-live backstop) saves
it today. This pass's own first probe (`mixed_coordinator_and_last_piece`) initially looked like a
counter-example — `required["expected"]` came back `true` for an `"and"`-joined LAST piece — until isolated
further: that chain ALSO contained an unrelated `"with"`-joined MIDDLE piece, and `frameOperatorsScoped`
accumulates into ONE SHARED `required` map across every piece in the loop (`support.go:1440-1501`), so the
middle piece's own correct `"with"` match leaked "expected" into the required set for the WHOLE claim,
including a piece the discriminator never actually recognized. Removing that accidental "with" sibling
(`pure_and_chain_three_piece_last`) reproduces the bypass residual 15 already found, one piece count deeper
(N=3, not N=2) — meaning:

- **"Mixed-coordinator chain" is the wrong frame.** A chain mixing `"with"` and `"and"` pieces is, if
  anything, MORE likely to be accidentally safe (any `"with"` sibling anywhere drags the hedge in for
  every claim about the chain, correctly scoped or not). The real residual is a chain using a
  coordinator word OTHER than `"with"` EXCLUSIVELY, at any piece count — residual 14's own "mixed-chain"
  wording undersells how the bug actually manifests.
- **The piece-count axis and the coordinator-word axis are independent, and `FCB-9` only closed the
  first.** The commit's own "generalize to N pieces" claim is true for the axis it was built for and does
  not extend to the axis residual 15 already flagged. Nothing in the `FCB-9`/`FCB-10` diff touches
  `strings.HasPrefix(sub, "with ")`'s literal string.

**Not yet shown to reach a live wrong admission** (same caveat as `24GROUND-P60`/`P61`): the lexical default
independently refuses this exact wording by condition (3) order/`admitsBlockRelocation`, a reason unrelated
to this unit's own mechanism — confirmed by the same method `FCB-7`-`FCB-10`'s own CONTRACT used (checked
directly, not assumed). Whether the real on-box entailer's own independent judgment also happens to refuse
this three-piece `"and"`-chain wording, the way it currently does the N=2 one (residual 15), is UNMEASURED —
no live model access this sandbox, same limit every pass in this arc has named.

**Why the gate and its mutant both miss it.** No fixture row in `gates/grounding-frame-clause-boundary`
varies the coordinator word at any piece count beyond residual 15's own un-fixtured N=2 measurement; residual
15 was explicitly "carried forward... not frozen as a row," so there is no mutant that could have caught a
generalization of it either. The `FCB-9`/`FCB-10` mutant pass owed at acceptance (CONTRACT §6 items 12-14)
targets the N-piece-count axis only (item 12: "a mutant that deletes whichever N-piece generalization the
builder wrote") — nothing in the CONTRACT's own owed-mutant list exercises the coordinator-word axis, so
even a clean mutant pass at acceptance would not surface this.

**Shape of the fix (property, not code), for the reviewer to gate, not for this pass to prescribe:**
Either (a) generalize the bare-piece discriminator to recognize ANY coordinator word on a trailing bare
piece — the structural signal that actually matters is "no operator of its own" + "the first piece's hedge
takes an infinitival complement," per the discriminator's own existing comment; the specific word `"with"`
appears to be incidental, exactly as residual 15 already suspected but did not fixture — or (b) explicitly
freeze the coordinator-word axis as an accepted, named-open residual with its OWN fixture rows at both N=2
and N=3 (mirroring how `FCB-9` itself generalized the piece-count axis), so a fifth pass in this arc does
not re-derive the identical prediction a fourth time.

## Cleared this pass

- Residual 14's four-or-more-piece (`with`-chain) axis: MEASURED SAFE, genuinely N-generic, confirmed at
  N=4.
- Residual 14's hedge-in-`lead` axis: MEASURED SAFE, covered by the pre-existing unconditional `lead`
  mechanism, unrelated to this amendment.
- `gates/grounding-frame-clause-boundary`'s full fixture suite re-run PASS, unaffected by this pass's own
  probe activity.

## Probe classes run

1. **Mandatory §3 tripwire re-execution**, deterministic subset via `just tripwire` (35/35 lines GREEN),
   plus the three mandatory per-commit integrity checks (`citations.sh`, `lineage.sh`, `TestG09`). LIVE
   tripwires re-confirmed unreachable-per-round, not re-attempted live (no model/network access, no new
   claim made about their current state beyond citing `24META-P6`).
2. **White-box, disposable, in-package execution probe** converting a CONTRACT's own freshly-named,
   unmeasured residual (§5 item 14, written the SAME day as the amendment this pass is falsifying) into a
   live measurement on all three of its own named axes — the identical method passes 220 and 221 each used
   one residual number earlier, now a fourth consecutive instance, confirming the pattern (each fix predicts
   its own next bypass in prose, and the prediction holds) is structural to this unit's amendment history,
   not coincidence.
3. **Pre-acceptance falsification** — this pass's builder-side fix is GREEN but not yet reviewer-accepted;
   probing it before the reviewer's own mutant pass, rather than waiting, surfaces this residual in time for
   CONTRACT §6's owed mutant list to be amended before it is written, not after.
4. **Isolating a false negative before reporting it** — the first probe (`mixed_coordinator_and_last_piece`)
   measured `true` (looked safe) and was NOT reported as a cleared axis without first explaining the
   mechanism; isolating the accidental shared-map leak and re-testing with the confound removed
   (`pure_and_chain_three_piece_last`) is what actually surfaces this finding. Reporting the first
   measurement alone would have been a false "cleared," the exact failure mode `docs/06` §0 names for a
   proxy that looks like the effect.

## §4b — not run this pass

Same posture as passes 219-221: time went entirely to §1/§3's execution-based falsification plus the
mandatory tripwire sweep. This is now FOUR consecutive prover passes without a §4b sweep (219-222), flagged
explicitly per this project's own rule that a growing coverage gap is itself a finding about the prover's
own coverage, not silently absorbed. Whichever pass next has room should treat `docs/00` re-reading as the
priority before any further §1 work, not after — the gap is now wide enough that it should outrank starting
a fifth iteration of this same `grounding-frame-clause-boundary` residual-chase, if the choice arises.

## What this pass could NOT do, named rather than silently absorbed

- A real tree-copy to `/tmp`, per `PROMPT-PROVE.md` §1's own instruction — `mkdir`/`cp`/`ditto` outside the
  repo root all blocked outright by this sandbox. Substituted the established in-tree disposable-probe-then-
  delete workaround, same as passes 219-221.
- A `/tmp` backup of `OPEN-FINDINGS.md` before editing, per `CLAUDE.md`'s own post-edit discipline — same
  block. Substituted git's own tracking (line-count check, `git status --short`) and named the substitution
  rather than silently skipping it.
- Live confirmation, under the real on-box NLI entailer, of whether the three-piece pure-`"and"`-chain
  wording (`pure_and_chain_three_piece_last`) is independently refused the way residual 15's own N=2 wording
  currently is — no model access this sandbox. This is the open half of this pass's own Finding 1, not
  assumed either way.
- A re-run of the LIVE tripwires (`TestG12a`, `TestG13e`) — no network/model access; cited `24META-P6`
  rather than re-derived.
- `24SERVE-P2`'s own still-open residuals (live `launchctl`/`SMAppService` registration, coexistence with
  `/Applications/Ollama.app`) and `24SERVE-P1`'s own still-open residuals (`repair.Select` response,
  `probe.json` wiring, the SwiftUI lifeboat lever) — all operator-run or Track-B acceptance steps per their
  own OPEN-FINDINGS rows, not re-derived or re-attempted here; no unit crossed the acceptance line this pass
  that would make re-probing them the right use of this pass's time.

## Housekeeping

`api/grounding/zzprover222_fcb9_residual14_test.go` created via the Write tool and deleted within this pass,
never committed — `git status --short` confirmed clean before and after (modulo the pre-existing, not-this-
pass's-own `ops/conductor/DIGEST-20261014.md` diff and `AUDIT-CONFORM-2026-10-14C.md` untracked file, both
present at session start and left untouched). `OPEN-FINDINGS.md` line-count-preserving-append discipline
followed: 484→485 lines, exactly one row added (`24GROUND-P62`), confirmed by `wc -l` before and after.
`sh scripts/citations.sh --check` → `violations=0` (re-run after the append). `sh scripts/lineage.sh --check`
→ `violations=0`. `TestG09` (`gates/D0`) → PASS, confirmed after the append.
`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/...` → `ok`, confirmed
after the probe file's deletion.
