# TODO — `verbs` (BUILD-QUEUE Phase 2, the write-surface auth floor)

*Builder memory. State lives here + git, not in context.*

## The frozen gate (what "done" means for THIS unit)

`gates/verbs/g_verbs_auth_test.go` → **G-VERBS-a** only: for each of the six POST routes
(`/v1/ask`, `/v1/report`, `/v1/compute`, `/v1/provision/{ingest,refresh,dark}`):
- no-token ⇒ **401** (never 200 fail-open, never 403);
- wrong-token ⇒ **401**;
- correct `.run/token` ⇒ **admitted** (not 401/403 — any other status satisfies it).

It boots the real binary from a clean clone via `just run`, reads `.run/address` + `.run/token`.
This is the **write-side complement** to `gates/wire` G-WIRE-a (read-side auth floor). It gates
**auth only** — NOT the grounded-SSE substance.

## The central structural fact (drives the whole build)

The verb *substance* — grounded SSE envelope, `ungrounded`/`UNKNOWN`, anti-laundering — is
**ungated AND not-yet-buildable**, for two independent reasons:

1. **Ungated (reviewer, H-verbs-a).** `REVIEW-verbs.md` / `gates/verbs/CONTRACT.md` §Holes:
   the §5.4–§5.6 conformance gate is *deliberately deferred*. Forcing a grounding outcome needs a
   fixture-model/fixture-corpus injection surface at the real binary; `docs/` specifies none;
   inventing one is "the reviewer wrote a second architecture." An **operator/`docs/` decision**,
   not a build. The method forbids building substance ahead of its gate (`prompt §2`).
2. **No inference binding exists.** The pipeline is `… → router.Serve(ctx,"reason",class) → MODEL
   produces claims → agent.AssembleAnswer(…)`. `router.Serve` returns `Session{Model: router.Entry}`
   — model **metadata** (name/tier/digest), not a `Turn`-capable engine. There is **no code**
   binding an `Entry` to `agent.Model` (grep: the only `Turn` impls are the interface + gate fakes).
   That binding is the **LIVE serving layer** (Ollama / `llama-server`, `docs/01 §3`). Absent it,
   `agent.NewLoop`/`AssembleAnswer`/`AssembleReport` cannot be reached honestly.

⇒ Phase 2's ~15-seam A03 discharge (AssembleAnswer, AssembleReport, Rank, FuseRRF, Trim, Validate,
CanCiteAs, Get, Names, Screen, Spotlight, Unspotlight, NewLoop, NewTool, NewToolRegistry) **stays
RED until H-verbs-a is resolved AND the LIVE inference binding lands.** A03 does not move this unit.
Consistent with `[[a03-red-is-expected-ledger]]` (A03 clears by WIRING, at the end, not piecemeal).

## The build (minimal, honest, to the frozen gate — nothing more)

Register the six POST routes in `cmd/scd/main.go`'s mux **behind the existing per-run-token
middleware** (`s.product`, which already: stamps X-Wire-Version, requires the bearer token, 401s a
missing/wrong token — never 200, never 403). Behind auth, an honest **501 Not Implemented** with a
legible body naming the deferred conformance unit.

- 501 is the **honest representation of absence** (`docs/04 #11/#12`): the route enforces the token
  (the real, gated substance of THIS unit) and *explicitly declares* the verb body is not built —
  the opposite of a stub, which would fabricate an answer. Absence is the only honest representation
  of absence.
- Do **not** add the verb routes to the `api/wire` manifest — the manifest advertises *conformant*
  surfaces the client should use; a 501 is not yet one. They join the manifest when the streaming
  body + its conformance gate land (and the content-derived wire version moves then, by design).
  (Verified: the wire gate has **no** served-route⟷manifest bijection assertion, so this is legal.)

## Gate-mechanics check (done before trusting green)

Reuse `s.product`, so all three anticipated acceptance mutants redden G-VERBS-a:
- fail-open (drop middleware): no-token reaches 501 handler ⇒ `501 != 401` ⇒ RED. ✔
- 403 (middleware rejects with 403): no-token ⇒ 403 ⇒ RED. ✔
- blanket-reject (401 everything): correct-token ⇒ 401 ⇒ accept half RED. ✔

## Plan

1. [ ] Add `notImplementedVerb` handler + register the 6 POST routes behind `s.product`.
2. [ ] `go build ./...` clean; `go vet` clean.
3. [ ] `go test -tags gate ./gates/verbs/` → GREEN (real binary, clean clone).
4. [ ] Re-run `gates/wire` to prove no regression.
5. [ ] Commit (paths explicit — never `git add -A`; reviewer's untracked gates must not be swept).
6. [ ] Write `REPORT-verbs.md` with HOLES.

## HOLES

- **H1 (carried, BLOCKING the verb substance).** The grounded-SSE conformance gate is blocked on
  **H-verbs-a** (fixture-injection surface — operator/`docs/` decision) **and** on the missing LIVE
  inference binding (`Entry`→`agent.Model`, Ollama). Until both land, `/v1/ask`,`/v1/report`,
  `/v1/compute` cannot honestly produce answers and stay 501; the ~15 verb A03 seams stay RED.
  This is not a build I can make; it is the same H2/H-verbs-a class the reviewer already flagged.
- **H2.** `docs/07 §3` says a verb "never a 4xx" — but that governs a *built* verb's *answer*
  (an ungrounded answer terminates 200-SSE `ungrounded`, not 4xx). An **unbuilt** verb is a
  different case; 501 honestly signals "handler not built", not "your answer is ungrounded". When
  the pipeline lands it returns 200-SSE per §3. Flagged so a green `gates/verbs` is never read as
  "the verbs answer."
- **H3.** Provision routes (`/v1/provision/*`, Phase 4) are included in this auth floor by the
  frozen gate (auth is uniform across the whole POST surface). Their *substance* (Python
  `ingestion/`, provenance-at-ingest, loadout refresh atomicity, go-dark) is Phase 4 — also 501
  behind auth here.
