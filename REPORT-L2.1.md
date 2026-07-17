# REPORT — L2.1 · The Envelope · 2026-07-17

**Built at:** `dccbe50`. **Toolchain:** Go 1.26.4. **Unit:** L2.1 (Track A foundation, first un-built
gated unit in `docs/02` order). D0 remains accepted and green.

## What I built

`api/envelope/envelope.go` — the record's entry type and the core's public data contract
(`docs/01-ARCHITECTURE.md` §7.0), implemented to `gates/L2.1/CONTRACT.md`.

- `Kind` (closed set: question·answer·report·computation) and `Class` (closed set:
  measured·inferred·computed·ungrounded), each a string type with a private `known()` membership test —
  a closed set that accepts any string is documentation, not a set.
- `Producer{Model, Tier, PromptVersion}` — `PromptVersion` present per S.6, carried but not *required*
  here (see HOLE 3).
- `Envelope{ID, Time, Kind, Class, Producer, Body, Links, Domain}`. Generic only; `Domain` is
  `map[string]json.RawMessage`, opaque to the core and round-tripped verbatim.
- `New(...)` is the only door: refuses empty ID, zero Time, unknown Kind, unknown-or-zero Class.
  `Validate()` shares those rules, so the zero-value Envelope fails (no id/time/kind/class).
- No `Set*` mutators for Class/Kind; no domain vocabulary fields; no confidence/score float.

House idiom matched to `core/capability`: single-constructor "only door", package doc citing the docs,
validation errors that name the failure and the anti-pattern.

## Gate state — GREEN

```
go test -tags gate ./gates/L2.1/     ->  ok   (7/7: G2.1a–g)
go build ./...                       ->  clean
go vet ./...                         ->  clean
golangci-lint run ./api/envelope/    ->  0 issues
go test -tags gate ./gates/D0/       ->  ok   (D0 unregressed)
```

**Proven the green is not vacuous** (my rule, not the gate's): neutering `Validate()` to `return nil`
turned **G2.1d** and **G2.1e** RED with the expected messages; restoring returned all seven to green.
The reviewer's mutant pass is what makes this sufficient — this report is not evidence.

**Not yet satisfied (I cannot declare done):** no recorded mutants for L2.1 (reviewer-authored at
acceptance), and no reviewer mutant pass. `/v1/status exercised` — see HOLE 2.

## Commands I ran

```
git symbolic-ref --short HEAD
go test -tags gate ./gates/D0/                 # RED on arrival — see HOLE 1
rm -f .git/index.lock ; go test -tags gate ./gates/D0/   # -> ok
# ...implement api/envelope/envelope.go...
gofmt -l ... ; go vet ./api/envelope/
go test -tags gate ./gates/L2.1/               # -> ok, then -v for per-subtest
# proven-bites: neuter Validate -> D/E red -> restore -> green
go build ./... ; go vet ./... ; golangci-lint run ./api/envelope/
git add api/envelope/envelope.go TODO-L2.1.md ; git commit
```

## HOLES

1. **`gates/D0` was RED on arrival, and it was an *environment* artifact, not a code defect.** A stale,
   empty `.git/index.lock` (Jul 17 15:05, **no live git process**) made `mutants.sh --apply-all` refuse
   to run, failing G0.3c. I removed the stale lock and D0 returned to green (10/10). The lock most likely
   came from an interrupted git op in the prior session (reviewer or builder). **`mutants.sh` correctly
   refuses under a lock** — but consider whether it should distinguish a *stale* lock (empty file, no
   owning pid) from a live one, or the next interrupted commit re-reds an accepted unit for reasons
   unrelated to any implementation. Recorded in `TODO-L2.1.md`.

2. **The `exercised` done-criterion does not map onto a type-only unit.** `docs/02` §0 #3 makes
   `/v1/status exercised` part of "done". L2.1 is a pure data contract — it registers no capability, so
   there is nothing on `/v1/status` for *this* unit to report. Its first real exercise happens when a
   producer constructs and validates envelopes through it (the L2.2 record write-path, then L3). Either
   L2.1's "done" is met by the other three criteria + the reviewer pass (my reading), or the intent is
   that `New`/`Validate` be exercised via a capability that does not yet exist. Flagging so it is not
   silently assumed covered. Cross-refs `REVIEW-SPINE.md` hole #3.

3. **`Producer.PromptVersion` is carried but not *required*.** The CONTRACT's "Refuses" list is explicit
   and does not include an empty Producer, so `New` accepts `Producer{}`. This matches `REVIEW-SPINE.md`
   hole #3 (the envelope "does not require a non-empty prompt version; enforcement lands at the
   ANSWER/REPORT production site, L3"). Recorded so the S.6 "prompt version logged in every answer" law is
   understood to be enforced downstream, not here.

4. **`Body` and `Links` are unconstrained by the contract, so I left them so.** `New` accepts an empty/nil
   `Body` and empty `Links` for any Kind. No rule ties `Links` non-emptiness to a cited Kind (answer/
   report) — that is a grounding concern (S.2, per-claim), not the envelope's. Implemented to the
   contract's explicit refusal list; flagging the two fields the list is silent on.

5. **Kind and Class are independent closed sets — no cross-rule.** Nothing forbids e.g. a `question`
   marked `computed`, or an `answer` marked `measured`. The CONTRACT defines them as orthogonal and lists
   no coupling, so I enforced none. If a Kind×Class legality table is intended, it is unstated and belongs
   in the CONTRACT with a reason, not invented in the loop.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The contract is precise and the gates observe effects, not proxies — G2.1a in particular observes
the *read* of `Domain` across `core/services/api` (excluding the mechanism's own home) rather than an
import, which is the exact `docs/04` #10 lesson. I have no argument to hand back this round; the surface
was small and fully specified. The open questions above are holes, not defects.

## Next

Reviewer's mutant pass on L2.1 (`api/envelope` now exists, so mutants can be authored). The next un-built
gated units are **L2.2** (the two stores; depends on L2.1, now present), **L1.1** (router), and the
**SPINE** sub-units whose homes are unbuilt (`services/guard`, `api/grounding`, `core/auth`,
`api/prompts`). Per `docs/02`, Track A continues L2.1 → L2.2.
