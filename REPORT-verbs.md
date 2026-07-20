# REPORT — `verbs` (BUILD-QUEUE Phase 2, the write-surface auth floor)

## What I built

Registered the six POST routes `docs/07` §3 binds — `/v1/ask`, `/v1/report`, `/v1/compute`,
`/v1/provision/{ingest,refresh,dark}` — in `cmd/scd/main.go`'s mux **behind the existing per-run-token
middleware `s.product`** (the same wrapper the Phase-1 authenticated reads use). That middleware
stamps `X-Wire-Version` and requires the bearer token; a missing/wrong token is a legible **401**
(never 200 fail-open, never 403). Behind auth, an admitted request gets an honest **501 Not
Implemented** (`handleVerbNotBuilt`) with a legible JSON body naming the deferred unit.

**Nine lines of new wiring + one handler.** No new packages, no agent-loop wiring, no SSE, no
`api/wire` manifest change. That is deliberate — see "Why this is the whole buildable unit" below.

## The gates' state

- `go test -tags gate ./gates/verbs/` → **GREEN** (`ok … 1.6s`). G-VERBS-a: for all six routes,
  no-token ⇒ 401, wrong-token ⇒ 401, correct `.run/token` ⇒ admitted (501, not 401/403).
- `go test -tags gate ./gates/wire/` → **GREEN** (`ok … 5.9s`) — no regression to the Phase-1 floor.
- `gates/verbs/mutants/` is **empty** — correct (`gates/README.md`): mutants are the reviewer's at
  acceptance. The three anticipated (`CONTRACT.md` §Mutants: verb-fail-open, verb-403,
  blanket-reject) each redden G-VERBS-a against this code — mechanics traced in `TODO-verbs.md`.
- `TestA03_NoTestOnlyExports` → **RED at 24, unchanged.** This unit discharges **no** A03 seam, by
  design: the ~15 verb seams (`AssembleAnswer`, `Screen`, `FuseRRF`, `NewLoop`, …) need the verb
  *substance*, which is not buildable yet (below). A03 clears by WIRING at the end
  (`[[a03-red-is-expected-ledger]]`), not piecemeal here.

## The exact commands I ran

```
go build ./...                                   # clean
go vet ./cmd/scd/                                # clean
# manual auth-floor probe against a live scd (all six routes): 401 / 401 / 501
go test -tags gate -run TestGVerbsA ./gates/verbs/   # GREEN (from committed HEAD, clean clone)
go test -tags gate ./gates/wire/                     # GREEN (no regression)
go test -tags gate -run TestA03 ./gates/antipattern/ # RED at 24 (unchanged, by design)
```

Committed as one change (explicit paths — `cmd/scd/main.go`, `TODO-verbs.md`; never `git add -A`).

## Why this is the whole buildable unit (not an under-build)

The reviewer froze **only** the auth floor (G-VERBS-a) and *deliberately deferred* the grounded-SSE
conformance gate (`REVIEW-verbs.md`; `gates/verbs/CONTRACT.md` §Holes **H-verbs-a**). I did not build
the deferred substance, for two independent reasons — either alone is decisive:

1. **It is ungated, and the method forbids building substance ahead of its gate** (`prompt §2`: "a
   unit you build before its gate exists is a unit whose gate learns its shape"). The SSE envelope
   shapes, `ungrounded`/`UNKNOWN`, and the anti-laundering rule have **no frozen gate** — the §5
   conformance gate is blocked on **H-verbs-a** (a fixture-model/fixture-corpus injection surface at
   the real binary that `docs/` does not specify; inventing it is the reviewer writing a second
   architecture). That is an operator/`docs/` decision, not a build.
2. **The terminal component does not exist in code.** The pipeline is `… → router.Serve(ctx,
   "reason", class) → MODEL produces claims → agent.AssembleAnswer(…)`. `router.Serve` returns
   `Session{Model: router.Entry}` — model **metadata**, not a `Turn`-capable engine. Grepping the
   tree, the **only** implementations of `agent.Model` (`Turn`) are the interface itself and gate
   fakes; there is **no** `Entry`→`agent.Model` binding. That binding is the **LIVE serving layer**
   (Ollama / `llama-server`, `docs/01` §3). Without it, `NewLoop`/`AssembleAnswer`/`AssembleReport`
   cannot be reached honestly, and a fabricated in-process `Model` to make the route "answer" would
   be exactly the stub the method forbids.

So the honest, non-stub build behind the real auth floor is **explicit absence**: 501. The route
enforces the token (the real, gated substance of THIS unit) and *declares* the verb body unbuilt —
the opposite of a stub, which fabricates. Absence is the only honest representation of absence
(`docs/04` #11/#12). A green `gates/verbs` means **only** "no POST route answers without the current
token" — **not** "the verbs work."

## HOLES — the highest-value output

- **H1 (BLOCKING the verb substance — carried, unchanged, and now doubly confirmed).** The grounded
  answer/report/compute pipeline cannot be honestly built until **both**: (a) **H-verbs-a** is
  resolved — the operator decides a documented fixture-injection surface (a `.run/`-seeded fixture
  corpus + a deterministic scripted-`Model` mode behind a documented flag/env), so the reviewer can
  freeze the §5 conformance gate against a real symbol; **and** (b) the **LIVE inference binding**
  (`router.Entry` → `agent.Model`, the Ollama/`llama-server` adapter, `docs/01` §3) exists. (b) is a
  new component with no gate today; I did not invent it. Until both land, `/v1/ask`, `/v1/report`,
  `/v1/compute` stay 501 and A03's ~15 verb seams stay RED. **This is the same H2/H-verbs-a class the
  reviewer already flagged — I am confirming, not re-opening, and adding (b) as the concrete second
  blocker the reviewer's prose implied ("the loop's `Model` is un-injectable across a process
  boundary") but did not name as a missing production symbol.**

- **H2 (a `docs/07` internal tension the reviewer should be aware of).** `docs/07` §3 says a verb is
  "**never a 4xx**" — but that governs a *built* verb's *answer* (an ungroundable answer terminates
  200-SSE `ungrounded`, not 4xx). An **unbuilt** verb is a different case, and 501 honestly signals
  "handler not built," not "your answer is ungrounded / a 4xx refusal." When the pipeline lands it
  returns 200-SSE per §3, and this 501 is replaced. Flagged so the reviewer's acceptance mutants (and
  the eventual §5 gate) don't read the 501 as a §3 violation. **If the reviewer prefers the deferred
  verb to terminate as a 200-SSE `error` event instead of a 501** (which would make the pre-declared
  "fail-open ⇒ 200" mutant bite as a literal 200), that is a reasonable alternative — but it means the
  unbuilt handler emits an SSE envelope, which is closer to fabricating the surface than 501's plain
  "not built." I chose 501 as the more honest absence; recorded as a genuine judgment call, not a
  silent default.

- **H3 (provision auth floor is here; provision substance is Phase 4).** `/v1/provision/*` sit behind
  the same auth floor because the frozen gate makes auth uniform across the whole POST surface (and it
  is — one transport invariant, `docs/07` §2). Their substance (Python `ingestion/`, provenance
  stamped at ingest, loadout-refresh atomicity, the go-dark transition) is Phase 4 and also 501 here.
  The auth floor being green does **not** mean provision works.

## On `GATES.md`/`CONTRACT.md`

Nothing wrong. `gates/verbs/CONTRACT.md` is scoped honestly: it enumerates what it is blind to
("What a defect here … CANNOT see"), keeps the required outcome to auth-fails-closed, and records
H-verbs-a as the blocking hole rather than papering it. The both-halves construction (reject **and**
accept) is right — the accept half is what keeps the missing-token 401 meaningful, and the
pre-declared `blanket-reject` mutant will prove it at acceptance. The only thing I would add to the
reviewer's awareness is **H2** above (the §3 "never 4xx" vs. a 501 for an unbuilt handler) and the
**named** second blocker (the LIVE `Entry`→`Model` binding) in **H1**.

Stopping here. The reviewer's mutant pass is what makes this green sufficient.
