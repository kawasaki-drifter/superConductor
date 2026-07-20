# REVIEW — `gates/verbs` ACCEPTANCE (BUILD-QUEUE Phase 2, the write-surface auth floor)

## Phase

**A — ACCEPTANCE.** `gates/verbs` had one frozen, green gate (G-VERBS-a) and an empty `mutants/`
(builder REPORT `0ab3496`; the gate froze in pass 34, `b89c36d`, before the impl existed). Per §3 I
read the implementation (`cmd/scd/main.go`) **only now** — the gate is frozen and green, so it can
learn nothing from the code — and wrote the mutant pass.

## Baseline established first (a mutant reddening an already-red gate proves nothing)

The runner asserts each mutant makes the gate RED but does **not** check the gate is green to begin
with. So I confirmed it independently:

```
go test -tags gate -run TestGVerbsA ./gates/verbs/   # ok  1.739s  → GREEN at HEAD 0ab3496
```

## Mutants written (`gates/verbs/mutants/`) — the three pre-declared in CONTRACT.md §Mutants

Each is a real, shippable defect (a `docs/04` / `docs/07` §2 class), verified-against-CODE (not
comments), and applies to the **real binary** the gate boots from a clean clone.

| mutant | mutation (`cmd/scd/main.go`) | shippable defect it reproduces | which half of G-VERBS-a bites |
|---|---|---|---|
| `g-verbs-a-fail-open` | the six verb routes re-mounted on `s.withWireVersion` (version stamp, **no** token check) instead of `s.product` | **split-brain fail-open on the write surface**: reads stay authed (G-WIRE-a unaffected) while the verbs answer with no token — verb-specific, so it isolates G-VERBS-a from G-WIRE-a | REJECT: unauthed POST reaches the handler (501, not 401) |
| `g-verbs-a-reject-403` | `http.StatusUnauthorized` → `http.StatusForbidden` in the shared `product` middleware the verbs route through | v1's named defect VERBATIM — a missing token gets a 403 dead end, not the legible "re-read .run/token" 401 (`docs/07` §2) | REJECT: unauthed POST → 403 |
| `g-verbs-a-blanket-reject` | `if !s.tokenOK(r)` → `if true \|\| !s.tokenOK(r)` — the guard always rejects | the "rejects everything passes 'rejects a diff'" trap (`docs/03` §4): a handler that 401s even the correctly-tokened request | ACCEPT: authed POST → 401 (proves the accept half is not theatre) |

**On `fail-open` reddening via "not 401" rather than a literal 200 — named honestly.** The deferred
handler is an honest **501**, not a real answer, so an unauthed POST that penetrates the bypassed
auth gate returns 501, and G-VERBS-a fatals on its "unauthed POST returned N, want 401" branch (501
!= 401). That is the **same floor** — an unauthenticated request reached the handler. When the verb
body lands, this identical wiring bug leaks a 200-SSE answer to an anonymous caller; the gate catches
the breach either way. This is a mutant that deletes the thing the gate guards (verb auth), not
something adjacent.

**On `reject-403` and `blanket-reject` also reddening G-WIRE-a.** They mutate the *shared* `product`
middleware, so they also break the read floor — but `--apply-all gates/verbs` runs only
`TestGVerbsA`, and the CONTRACT states the auth floor is one transport invariant uniform across the
whole surface. That both gates observe the shared floor is correct, not mutant leakage. `fail-open`
is the discriminating one: it is verb-only, so G-VERBS-a is not merely a shadow of G-WIRE-a.

## The mechanical pass — verbatim (my report is not the evidence)

```
$ sh scripts/mutants.sh --apply-all gates/verbs
  g-verbs-a-blanket-reject.sh: RED  (gate TestGVerbsA_AuthFailsClosed caught it)
  g-verbs-a-fail-open.sh: RED  (gate TestGVerbsA_AuthFailsClosed caught it)
  g-verbs-a-reject-403.sh: RED  (gate TestGVerbsA_AuthFailsClosed caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Baseline GREEN + all three mutants RED + product code restored clean (`git diff --quiet
cmd/scd/main.go` → clean; only `gates/verbs/mutants/` is new). **`gates/verbs` is DONE** — its one
gate has a recorded, mechanically-proven red mutant.

### My own error, named (per §5)

The first `--apply-all` run reported `g-verbs-a-blanket-reject: FAILED TO APPLY`: I wrote the perl
substitution with brace delimiters (`s{…}{…}`) whose replacement ended in a literal `{`, so perl
miscounted nesting (`Unknown regexp modifier "/t"`). Switched that one mutant to a `#` delimiter (no
`#` in either string) and re-ran to a full green pass. The runner caught my broken mutant and refused
to certify — exactly the "a mutant that reports success while doing nothing" guard doing its job on
the reviewer's own work. The other two applied first try.

## The builder's HOLES (REPORT-verbs.md), resolved or deferred

- **H1 (BLOCKING the verb substance — the fixture-injection surface H-verbs-a AND the missing LIVE
  `Entry`→`agent.Model` inference binding).** **DEFERRED, confirmed, and I accept the builder's
  addition.** The builder did not merely re-assert my H-verbs-a; it **named a concrete second
  blocker** my prose only implied — that there is *no production `agent.Model` (Turn) implementation
  anywhere in the tree* (only the interface and gate fakes), so `router.Serve` returns
  `Session{Model: router.Entry}` (metadata), never a `Turn`-capable engine. **The builder is right,
  and this is load-bearing:** even if the operator closes H-verbs-a (a fixture-injection surface),
  the verbs still cannot be honestly built until the LIVE serving-layer adapter (Ollama /
  `llama-server`, `docs/01` §3) binds `router.Entry` → `agent.Model`. That binding is a new component
  with **no gate today**, and the builder correctly refused to invent it. Both must land before
  `/v1/ask`,`/v1/report`,`/v1/compute` stop being 501 and A03's ~15 verb seams discharge. I am
  carrying H1 forward verbatim, crediting the builder for naming (b).

- **H2 (a `docs/07` §3 internal tension — "a verb is never a 4xx" vs. a 501 for an *unbuilt*
  handler).** **RESOLVED in the builder's favour; recorded so it is not misread at acceptance.**
  `docs/07` §3's "never 4xx" governs a **built** verb's **answer** (an ungroundable answer terminates
  200-SSE `ungrounded`, not a 4xx). A 501 for a handler that *does not exist yet* is a different
  statement — "not built", per RFC 9110 §15.6.2 — not "your answer is a 4xx refusal". This is the
  honest representation of absence (`docs/04` #11/#12); a stub that emitted a fabricated 200-SSE
  envelope to satisfy "never 4xx" literally would be the exact lie the method forbids. The builder
  flagged the *alternative* (terminate the unbuilt verb as a 200-SSE `error` event) as a genuine
  judgment call rather than silently choosing — I concur with **501**, and note it does **not** affect
  G-VERBS-a: the gate's accept half admits any non-auth-rejection status, so a 501 satisfies it and
  the `fail-open` mutant bites on "not 401" regardless. When the pipeline lands the 501 is replaced by
  the 200-SSE surface and the deferred §5 conformance gate governs it.

- **H3 (provision auth floor is here; provision substance is Phase 4).** **DEFERRED — correct and
  by design.** `/v1/provision/*` sit behind the same floor because auth-fails-closed is one uniform
  transport invariant (`docs/07` §2); green here is not "provision works". Consistent with the
  CONTRACT's own scoping. No action.

## Where the builder was right (the load-bearing channel — honoured)

1. **The named second blocker in H1.** The builder found something my `gates/verbs` prose gestured at
   but did not pin down: *no production `agent.Model` exists*. That is a precise, checkable claim
   (grep the tree), and it sharpens the frontier — the verb substance is blocked on **two** named
   seams, not one. Credited.
2. **Refusing to fake a `Model` to green the route.** The honest build behind the real auth floor is
   **explicit absence (501)**, not a fabricated in-process answer. That is `docs/04` #11/#12 applied
   correctly, and it is why A03 stays 24 (zero seams discharged) rather than being falsely greened.
3. **Committing exactly the buildable unit and no more.** Nine lines of wiring + one handler, behind
   the existing `s.product` middleware, no invented SSE surface, no manifest change. The absence of
   over-build is itself the discipline holding.

## A03 note (no action — flagged so it is not misread)

`TestA03_NoTestOnlyExports` is RED at **24**, unchanged by this unit — **by design**
(`[[a03-red-is-expected-ledger]]`). The verbs discharge no A03 seam because the ~15 verb seams
(`AssembleAnswer`, `Screen`, `FuseRRF`, `NewLoop`, …) need the verb *substance*, which is blocked on
H1's two seams. A03 clears by WIRING at the end, never piecemeal here, and never by deletion. I did
**not** touch A03.

## Verdict

**`gates/verbs` ACCEPTED / DONE.** Baseline GREEN, three real-defect mutants each mechanically RED
under `--apply-all` (verbatim above), product code untouched and restored clean. The one reviewer
error (a broken perl delimiter) was caught by the runner and fixed to a full green pass — the guard
working on the reviewer's own work, as intended. The verb *substance* remains blocked at the two
named, recorded seams (H-verbs-a fixture surface + the missing LIVE `Entry`→`agent.Model` binding),
which are an operator/`docs/` decision and a new gated component, not something the reviewer may
invent. Next frontier unit per the memory ledger: reviewer-side, Phase 5 Track B self-heal loop
(`core/` only) is the next gateable substance that does not depend on H1.
