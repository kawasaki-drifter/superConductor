# AUDIT-FINDINGS — 2026-09-23 — PROVER PASS 194 — `24EVAL-P2`

**Unit under test:** `gates/eval-runner` / `scripts/eval-run.sh` (`24EVAL-P1`), landed and ACCEPTED since
pass 193 (`34371b8a2` REVIEWER r208 gate → `c644fc33c` BUILDER → `1f1ef95cf`/`5dab09f86`/`85c849423` REVIEWER
r209 mutant pass ACCEPTED). This is the first pass to falsify this unit — it did not exist at pass 193.

## The property claimed

Three places state it, in escalating force:

- `docs/design/eval-runner.md` §EV2: *"a context cannot build a test set and grade it in the same
  uncommitted pass; construction must be committed (by one context) before grading (by the runner, in
  another) can touch it."*
- `gates/eval-runner/CONTRACT.md` §3: *"a context that just wrote or edited the input set cannot also
  grade it, because grading requires that exact content to already be at HEAD, which requires a commit —
  a separate act, observable in `git log`, that this context alone cannot silently skip."*
- `docs/00-PRODUCT.md` §6, 2026-09-23 row (frozen, IMMUTABLE doc): *"grades only COMMITTED test sets
  (making the `24CONF-P21` self-verification breach mechanically impossible, not merely forbidden)... the
  same shape as the whole methods discipline (proposer never equals decider), now enforced in code for
  the eval path."*

All three claim the SAME thing: EV2 mechanically prevents one actor from both constructing and grading a
test set — not merely discouraging it, but making it structurally unreachable, the way `gates/**`-write
denial makes "the builder edits its own exam" unreachable rather than merely forbidden.

## The effect measured

Read `scripts/eval-run.sh` in full (all 388 lines, source, not summary). EV2's entire mechanism is:

```sh
git -C "${root}" show "HEAD:${input_set_rel}" > "${TMPHEAD}"   # ... refuse if this fails
cmp -s "${TMPHEAD}" "${input_set_abs}"                          # ... refuse if this differs
```

That is the whole check: byte-identity between the working-tree file and `git show HEAD:<path>`. Nothing
in the script reads `git log`, inspects commit author/committer identity, checks a commit timestamp
against the invoking process's start time, or consults any record of *who* made the commit or *when*
relative to the grading call. The check answers exactly one question — "is the input set committed?" —
never "was it committed by someone other than whoever is asking to grade it now?"

**This is not a hypothetical reading of the source. It is the gate's own accepted positive control.**
`gates/eval-runner/g_ev2_committed_test.go:74-83`:

```go
// Control: a fully committed, byte-identical input set clears EV2 and the run proceeds.
func TestGEV2_CommittedIdenticalRunsControl(t *testing.T) {
    fx := newFixture(t)
    fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
    fx.registerAndCommit([]registryEntry{standardEntry("clean")})   // <- THIS test commits it
    r := run(t, fx, nil, "--eval", "clean", "--out", "ops/ev2-evidence/e.txt")  // <- THIS test grades it
    wantStarted(t, r)
    ...
}
```

`fx.registerAndCommit` (helpers_test.go:149-153) runs `git add -A && git commit` under a fixed fixture
identity (`GIT_AUTHOR_NAME=x`, `helpers_test.go:174-176`) inside the SAME Go test function that, two lines
later, invokes the runner to grade the entry it just committed. Same process, same actor, no session
boundary, no elapsed time beyond a few milliseconds — and it is the CONTRACT's own canonical "clears the
check" example, not an edge case the exam missed.

**Re-executed live, 2026-09-23** (not just read):

```
$ CGO_ENABLED=1 go test -tags gate -run TestGEV2_CommittedIdenticalRunsControl -v ./gates/eval-runner/
=== RUN   TestGEV2_CommittedIdenticalRunsControl
--- PASS: TestGEV2_CommittedIdenticalRunsControl (0.79s)
PASS
ok      superconductor/gates/eval-runner       1.272s
```

MEASURED: a single actor, in a single uninterrupted sequence, can construct a test set, commit it under
its own identity, and successfully invoke the sanctioned runner to grade that exact content — receiving
exit 0, a `STARTED` line, and a fully-headered evidence file indistinguishable in shape from one produced
by two independent contexts. The only thing standing between "build and grade in one uncommitted pass"
(the original `24CONF-P21` shape) and "build, commit, and grade in one continuous pass" (this shape) is
one ordinary `git commit` — an act nothing about the workflow makes suspicious, flags, or routes to a
different actor.

## Why the gate and its mutant both missed it

`gates/eval-runner/mutants/g-ev2-a-uncommitted-input-not-checked.{sh,gate,before,after}.txt` is EV2's one
recorded mutant. Its name states its own scope: it removes the "is it committed" check and asserts the
gate goes RED — i.e. the mutant, like every `TestGEV2_*` test, varies only the boolean "committed at HEAD:
yes/no." Nothing in the CONTRACT, the gates, or the mutant ever varies the orthogonal axis this finding is
about — "committed by the SAME actor who is now grading it: yes/no" — because the CONTRACT's own §0 frames
the exam as observing `scripts/eval-run.sh` as a black box via exit code + stdout/stderr + filesystem state
from a single subprocess invocation. A single subprocess invocation has no way to observe "who committed
this and when relative to me" even if the script checked it (it currently does not) — but more
fundamentally, the property the spec/CONTRACT/docs/00 all *state* in prose ("by one context... by the
runner, in another") was never translated into a gateable, checkable predicate at all. EV2 tests a proxy
(content committedness) for an effect (actor independence) that the exam never separately names as its own
axis, so no mutant targeting that axis could exist to catch its absence — the same shape as pass 166's
"vary a count, not a word" and pass 193's own shape-bucketing finding: the criterion's prose is broader
than what was ever measured.

## Reachability / blast radius

**HIGH.** This is not a cosmetic gap — it is the exact mechanism the current P21 pin cycle is standing on
for its next two steps' evidentiary independence:

1. **Re-deriving the compromised `D-18` spot-check "via the runner, a different context"** (`docs/design/
   eval-runner.md`, "What this unblocks immediately," item 1) — nothing prevents the SAME context that
   (re-)builds the spot-check sample from also committing it and invoking the runner itself, reproducing
   `24CONF-P21`'s substance while now carrying the runner's own "sanctioned" and gate-accepted label. This
   arguably makes a recurrence LESS visible than the original breach, which at least required literally
   signing a ruling as "Adjudicator" — a conspicuous, greppable act. Committing a test set file is
   unremarkable and happens constantly.
2. **The 120-control instrument run and Phase 2** rely on the same runner for the same claimed guarantee.
3. **`docs/00-PRODUCT.md` §6** — a frozen, change-logged, IMMUTABLE-status document — now asserts a
   mechanical guarantee ("mechanically impossible, not merely forbidden") that is measured false as
   implemented. Frozen-doc overclaims are a different order of problem than a CONTRACT prose overclaim:
   this is the document every fresh conductor context reads as ground truth, exactly the failure mode the
   2026-09-19 full-lineage row (docs/00 §6) names when it says "a ruling made in session is a DEBT until it
   lands in a frozen doc" — here the frozen doc itself carries the debt.

EV6's header (the audit trail EV2 is supposed to make trustworthy) has no field that could ever surface
this after the fact: no committer identity, no commit-timestamp-vs-grade-timestamp gap, nothing that would
let a later auditor distinguish a genuinely independent grading from same-actor self-grading routed through
the sanctioned tool. A future audit reading only evidence files would have no way to catch a recurrence.

## Cleared / not (yet) probed this pass — stated honestly

Read `scripts/eval-run.sh` end to end and `CONTRACT.md` end to end; did not find an equivalent gap in
EV1 (registration-at-HEAD), EV3 (lineage/residency), EV4 (network proxy trap), EV5 (no-overwrite), EV6
(header fields), or EV8 (determinism) — but this pass did not independently execute falsification probes
against those seven properties beyond reading source and the existing accepted gates; they are UNPROBED
by this pass, not cleared. EV7 (own-process/detach/survives-kill) in particular makes a strong claim (the
stated fix for `HOLE-1`) that this pass did not independently re-measure live against a killed parent
process — the gate's own `g_ev7_a` mutant + CONTRACT §9 read as sound on inspection, but "read as sound" is
exactly the standard this role exists to not settle for; a future pass should measure it directly.

## Shape of the fix (property for the reviewer to gate, not code)

EV2 as built proves "the input set is not simultaneously uncommitted" — necessary but not sufficient for
the claimed property, which is actor/session independence between construction and grading. Candidate
mechanical predicates (reviewer's call which, if any):

- Require a minimum wall-clock gap between the input set's commit timestamp (`git log -1 --format=%cI
  HEAD -- <input_set>`) and the grading invocation, large enough that it cannot fit inside one continuous
  session turn.
- Require the committer identity of the input set's commit to differ from an identity the invoking
  session asserts (each conductor role would need a distinguishable git identity for this to mean
  anything — not true today per `helpers_test.go`'s single fixed fixture identity, which mirrors the real
  `conduct.sh` roles likely sharing one local git identity too; worth checking).
- Fall back to the honest, narrower claim: rewrite the `docs/00` §6 row, the spec, and `CONTRACT.md` §3 to
  say what is actually true — "grading requires a prior, separately-observable commit" — and drop
  "mechanically impossible," which this pass measures false, until one of the above (or an equivalent)
  actually lands.

## Probe classes run this pass

(1) Full source read of the newly-accepted unit's implementation and CONTRACT against its own stated
property, hunting the proxy-vs-effect gap named in this role's §1.3. (2) Live re-execution (not just
reading) of the unit's own accepted positive-control gate test, `-count` forced where relevant. (3) Full
live re-execution of all four executable §3 tripwires (`TestG12a_NetworkDeniedByEnforcement`,
`TestG13e_MlxLabelledSwapStillRefused`, `TestG22a_RecordIsAppendOnly`,
`TestGStoreI_TraversalTagFailsClosed`) plus `TestG_L23c_TamperFailsClosed` (SE, SKIP as always on this
box) and `citations.sh --check` / `lineage.sh --check` / `TestG09`. (4) §4b — fresh re-read of the ENTIRE
`docs/00-PRODUCT.md` from the file (not memory), tracing `24EVAL-P1`'s justification to the 2026-09-23
change-log row itself: it reaches `docs/00` directly (not a drift candidate by the §4b test — the unit is
justified by the doc, not by loop-introduced scaffolding), but that same read is what surfaced the
frozen-doc overclaim above.

## Tripwires this pass

All four executable: PASS (forced re-run, `-count=1`, not cached). `TestG_L23c_TamperFailsClosed`: SKIP,
`SE unavailable (unsigned/unentitled/non-Apple-Silicon)` — unreachable-by-prover, standing since at least
pass 190. `citations.sh --check`: `cited=373 resolving=368 declared=0 violations=0`. `lineage.sh --check`:
`files=390 json-bindings=10 violations=0`. `TestG09`: ok.

## Not run, gap visible

No fresh execution-based falsification of EV1/EV3/EV4/EV5/EV6/EV7/EV8 beyond source read (named above).
`gates/L5.7` (SwiftUI/frontend) untouched — standing gap, now named in passes 187-194.
