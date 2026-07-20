# REVIEW-L2.5-accept — the retrieval funnel's deterministic spine: mutant pass

**Phase A (ACCEPTANCE).** `gates/L2.5/` was green, `gates/L2.5/mutants/` was empty ⇒ the mutant pass was
owed. Gates were frozen at `REVIEW-L2.5.md` and green at commit `2b1abfc`, so reading
`services/knowledge/funnel.go` at acceptance could teach the gates nothing — §3, not §4. **L2.5 is DONE.**

## Gates added / changed

**None.** The four gates (G25a–G25d in `g25_funnel_test.go`) were frozen before the build and stay frozen.
I added no gate and weakened none. Acceptance exposed no protocol hole, so §4's one-time exception did not
apply.

## Mutants written — `gates/L2.5/mutants/`

One per guarded property; each reproduces a v1-class defect the gate exists to catch.

| mutant | defect reproduced | gate that must go RED |
|---|---|---|
| `g25a-fuse-first-list-only` | fusion ignores the 2nd retriever (only list[0] fused) — consensus signal dropped | `TestG25a_FusionRewardsConsensus` |
| `g25b-sum-score` | score-summing fusion (reads `Candidate.Score`, not rank) — the "no score normalisation" defect | `TestG25b_FusionIgnoresScore` |
| `g25c-drop-tiebreak` | ChunkID tie-break dropped → tied weights follow **random map-range order** (the v1 broker nondeterminism, docs/01 §2.4) | `TestG25c_DeterministicTieBreakByID` |
| `g25d-uncapped-trim` | `Trim` returns the whole set — unbounded read path (docs/01 §7 /picture cap) | `TestG25d_KeepThreeToFiveBound` |
| `g25d-wrong-finalmax` | cap collapsed to the floor (`FinalMax = 3`) — the "keep 3–5" off-by-two | `TestG25d_KeepThreeToFiveBound` |

Every `.sh` verifies its mutation **against code** (grep on the mutated statement, not a comment — docs/04
#5) and refuses to report success if the target statement is still present.

Why two mutants for G25d: that gate bundles two independent facts — `FinalMax == 5` (the constant) and
`Trim` actually enforcing the cap without padding. `g25d-uncapped-trim` deletes enforcement while leaving
the constant; `g25d-wrong-finalmax` deletes the constant while leaving enforcement. One mutant would have
left half the gate un-probed — "what would a defect look like that this cannot see" (§4).

## `--apply-all` — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/L2.5
  g25a-fuse-first-list-only.sh: RED  (gate TestG25a_FusionRewardsConsensus caught it)
  g25b-sum-score.sh: RED  (gate TestG25b_FusionIgnoresScore caught it)
  g25c-drop-tiebreak.sh: RED  (gate TestG25c_DeterministicTieBreakByID caught it)
  g25d-uncapped-trim.sh: RED  (gate TestG25d_KeepThreeToFiveBound caught it)
  g25d-wrong-finalmax.sh: RED  (gate TestG25d_KeepThreeToFiveBound caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Working tree restored clean after the run; `go test -tags gate ./gates/L2.5/` green, `go build ./...` exit 0.

**G25c red is the EFFECT, not a compile error** — the specific reviewer failure mode the prompt names. I
applied `g25c` standalone and confirmed: `go build ./services/knowledge/` exits 0 (the mutant keeps `sort`
imported and used — only the tie-break comparator is neutralised to `return false`), and the gate fails on
its own assertion, `g25_funnel_test.go:101: tie not broken deterministically by ChunkID ascending`, not on a
build failure. The 50-call loop is what makes the map-range nondeterminism observable; the mutant exercises
exactly that machinery.

## The builder's `## HOLES` — each resolved or deferred

1. **LIVE half is the substance and remains deferred; nothing calls `FuseRRF`/`Trim`.**
   **DEFERRED — correct, not a gap the builder opened.** The contract itself deferred the LIVE half
   (dense ANN + cross-encoder rerank + end-to-end entry point) with a named revival condition: L1.3 landing
   the always-resident embedder + reranker and a retrieval golden set (S.6). Freezing the retriever/reranker
   call surface now is the forbidden invention. This is the same deterministic/LIVE split already accepted at
   L0.4, L0.5, L3.3, L3.4. The builder is right that L2.5-det advances the critical path only halfway — the
   L3.3/L3.4 LIVE halves need the *wired* funnel, not just these two pure functions. Consistent with the
   standing frontier state (memory: L2.5-det gated, frontier not dry).

2. **No caller ⇒ no field-real exercise of `Candidate.Score` being ignored end-to-end.**
   **DEFERRED — same revival condition.** G25b proves fusion ignores `Score` on hand-fed input (and the
   mutant proves that gate bites); only the LIVE half can prove the *real* retrievers' raw scores never leak
   in. Not fixable now without inventing the retriever surface.

3. **`Trim`'s floor of 3 is unenforced and unobservable here — a property of the upstream corpus.**
   **ACCEPTED as correct, recorded as a standing hole.** The floor is availability-bound: the funnel returns
   fewer than 3 when fewer than 3 exist and never pads. There is no deterministic guard on "≥3 when ≥3
   available" because that depends on corpus size, not on `Trim`. The "3" of "keep 3–5" has no det. guard,
   only the LIVE corpus. The gate does guard the *no-pad* direction (short list passes through untouched +
   the length-differ degenerate guard), which is the part that IS `Trim`'s responsibility — and my
   `g25d-uncapped-trim` mutant leaves that assertion intact while `g25d-wrong-finalmax` leaves the constant
   intact, so both `Trim` halves are probed. The floor itself correctly waits on the LIVE half.

## What the builder was right about

- **a & b are non-redundant, and it proved it.** The `g25b` score-sum mutant **passes G25a** (there the
  scores agree with the RRF answer, so summing still ranks `y-chunk` first) and fails only G25b. I confirmed
  this holds under my own mutant, not just the builder's throwaway: `--apply-all` runs each mutant against
  only its own `.gate`, and `g25b` reddened `TestG25b` exactly as claimed. The reviewer's `REVIEW-L2.5.md`
  claim — G25a isolates second-list-blindness, only G25b's weaponised `Score` catches score-summing — is
  correct and now mechanically demonstrated.
- **`RRFk`'s exact value is deliberately not gated, and I should not spend a mutant chasing a k-change.**
  Honoured: no mutant targets `RRFk`. G25a/b/c compare ranks within a single fixed k, so any k ≥ 1 yields the
  same orderings — a k-change is invisible to every gate by design (the contract states the rank-based
  *shape* is frozen, the constant is a stated default). The builder flagging this pre-emptively is exactly
  the load-bearing builder→reviewer channel; a mutant on k would have been theatre.

## My own errors / notes

- I first considered a **descending tie-break** for G25c (deterministic, trivially red). I rejected it: it
  never exercises the gate's 50-call determinism machinery — the gate's distinctive guard is *nondeterminism*
  (a map-range emit, docs/01 §2.4), so the faithful mutant must be nondeterministic. The `drop-tiebreak →
  return false` mutant lets the random map-range order survive, which is the real defect. This matches the
  already-accepted `g-l35a`/`g-l35b` precedent in `gates/L3/l35/mutants/`.
- No caller exists for `FuseRRF`/`Trim`, so — like L3.5 — this unit registers **no capability** and there is
  no `exercised` ledger entry. Absence is honest; a stub registration would be the lie. Consistent with the
  A03 RED ledger awaiting the serving path (memory: a03-red-is-expected). This unit does **not** close that
  hole and I do not claim it does.

## Frontier note (not part of this acceptance)

L2.5-det done does not make the frontier dry: the LIVE halves (L2.5 rerank/dense, L3.4 LIVE bait, L0.4/L0.5
LIVE, L0.6 thermal) and the standing `docs/05 §2` core/updater hole remain open, all gated behind the H2
serving path. Per §4 the next *deterministic docs-frozen* unit to gate is taken from `docs/02` in order;
that is the builder's next-unit decision to surface, not this acceptance's to make. Nothing to green, nothing
to alarm.
