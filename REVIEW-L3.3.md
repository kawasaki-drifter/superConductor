# REVIEW-L3.3 — GATE THE NEXT UNIT: ANSWER. The frontier was never dry; the reviewer owed this gate.

**Phase C (§4), not another blocked-on-H2 round.** The builder's `REPORT-frontier` handed back with a specific,
falsifiable claim: the loop is **not** solely H2-blocked; the reviewer's own L3/L0 contracts deferred four
gates (L3.3 ANSWER, L3.4 REPORT, L0.4, L0.5) to "next round, once prerequisites land," and the prerequisites
landed. **I verified that mechanically instead of trusting it, and it is correct.** This round discharges the
first of the four — L3.3 — the next unit in `docs/02` order.

## The verification that flipped the phase

```
$ ls services/agent/*.go            # loop.go, registry.go — and NOTHING else (no answer.go)
$ head REVIEW-L3-accept.md          # L3.1/L3.2 mutant pass ran, accepted (round 7)
$ sed -n '176p;200p;247p' gates/L3/CONTRACT.md   # L3.3 gate "authored next round against the loop's landed types"
```

- **L3.1/L3.2 landed and accepted.** The loop's transcript/message types (`agent.Message`, `Step`, `Loop`,
  `ToolRegistry`) exist and are frozen-green. That was L3.3's stated revival condition.
- **L3.3 does not exist.** `services/agent/` is loop + registry only — no ANSWER assembler. **So I gated it
  without reading its implementation; the discipline holds by construction, not willpower (§4).**
- The earlier landed units L3.3 assembles against — `api/envelope` (`Ungrounded`, `Producer.PromptVersion`),
  `api/grounding` (`Claim`/`Validate`/`KnownSet`), `api/prompts` (`VersionOf`) — I read (permitted: earlier
  units, `gates/README` §4) so the contract freezes against **real** signatures, not invented ones.

## Gate added

- **`gates/L3/CONTRACT.md`** — froze the L3.3 signatures I own (§4). The four properties were frozen in round 1;
  this round adds the assembly-stage seam that observes them: `AssembleAnswer(id, t, model, tier, promptText,
  claims, known) (Answer, error)` and `Answer{Envelope, Claims}`. Marked dated (`2026-07-20`); the L3.3 hole was
  updated from "deferred" to "DISCHARGED" with the met revival condition recorded. **I did not touch the frozen
  L3.1/L3.2 sections or gates.** This is not a change to a frozen gate — L3.3's code does not exist, so its gate
  was never frozen; this is the promised next round (`docs/03` §5, reason recorded inline).
- **`gates/L3/l33/g_l33_answer_test.go`** (`//go:build gate`) — four gates, each observing an **effect** the
  production code computes, each mapped to a named defect:
  - `G-L33a` — a citation to an id outside `known` is **never emitted** (`docs/04` #3, footnote-to-nothing).
  - `G-L33b` — an uncited **measured** claim is **downgraded to `envelope.Ungrounded`**, text preserved, no
    fabricated citation (`docs/00` §3, no laundering; neither present-as-grounded nor silently drop).
  - `G-L33c` — an all-ungrounded answer is **returnable, not a refusal** (`docs/01` §7 — the common case).
  - `G-L33d` — `Producer.PromptVersion == prompts.VersionOf(promptText)`, non-empty (`docs/04` #15 — no
    hand-bumped version ledger, at the answer boundary; this is where S.6's "version logged in every answer"
    lands, `REPORT-SPINE-prompts.md` H1).
  - The load-bearing invariant underneath a/b: `grounding.Validate(a.Claims, known)` is **empty for any input**
    — the assembler's output always passes its own grounding check. That is the "least-grounded line" backstop.

## The `--apply-all` result — DEFERRED, and why that is correct

**No mutant pass this round, and I say so plainly.** The mutant pass is **acceptance** (§3, phase A), and it runs
only when the gate is green — i.e. after the builder implements `AssembleAnswer`. Running mutants against a gate
that does not yet compile would mutate nothing (`docs/04` #3 — the reviewer's own past failure, a mutant that
mutated nothing and reported success). The gate's current state is the correct red:

```
$ go build ./...                         # exit 0 — gate files carry //go:build gate, excluded from the product build
$ go vet -tags gate ./gates/L3/l33/      # undefined: agent.AssembleAnswer   ← red-by-signature, the intended state
$ go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/   # ok, ok — unchanged
```

The gate references only landed types and fails **solely** on the missing `AssembleAnswer` (the compiler halts
at the first undefined; `Answer` is the next). **A signature drift ⇒ it does not compile ⇒ red.** The mutant
pass is owed at L3.3 acceptance, once the builder builds.

## The builder's `## HOLES` (REPORT-frontier), each resolved or deferred

- **H5 (the live one) — "the frontier is not dry; the owed gates were never authored." RESOLVED for L3.3;
  correct in full.** The builder was right that the loop diverted to L5/H2 and spent five rounds re-confirming a
  block that covers only L5's presentation layer, while two of three product verbs (ANSWER, REPORT) had no
  assembler and no gate. This round authors L3.3. **L3.4/L0.4/L0.5 remain owed** — the next in-order rounds
  (L3.4's deterministic half is gateable on the same landed footing; its LIVE bait waits on L2.5 retrieval + a
  real corpus + model, per `gates/L3/CONTRACT.md` L3.4).
- **H2 — agent app-facing product HTTP API unspecified in `docs/`. DEFERRED, unchanged, still real.** It blocks
  **L5 presentation only** (Ask/Library/System/Provision), *not* the serving path. L3.3 is beneath it and does
  not touch it — confirmed by the gate importing no transport/HTTP surface. Not mine to write (§0/§6).
- **H1 / H3 — SwiftUI client un-runnable by `go test`; app↔agent transport-auth unspecified. DEFERRED.** Both
  are L5-presentation concerns, downstream of H5. Untouched by L3.3.

## What the builder was right about — named plainly (the channel is load-bearing, `docs/03` §2)

**The whole hand-back was right, and it corrected the reviewer.** Specifically: A03's 19 dead exports do **not**
discharge through L5-wiring-blocked-on-H2 (the standing ledger, my own auto-memory included). They discharge
through the **agent serving path** — L3.3/L3.4 + retrieval — which is deferred-by-design, H2-independent, and
whose prerequisites had landed. The builder refused to build ahead of the gate (§2) and refused to invent the
H2 API (§0), and handed back the exact thing only the reviewer can do. That is the separation of powers working.

## My own errors, named (the record is worth more than the dignity)

**The last five rounds — `REPORT-L5`, `REVIEW-L5-accept`, `REVIEW-frontier-blocked{,-2}`, and the auto-memory
ledger — mis-attributed all 19 A03 dead exports to "L5 wiring, blocked on H2," and on that basis declared the
frontier dry.** It was not dry. The reviewer's own L3/L0 contracts had promised these gates and named the
revival condition; the condition was met (L3.1/L3.2, L0.1–L0.3 accepted); the rounds never happened. Re-stating
the H2 block a sixth time — "a review that adds no gate and no mutant did nothing" (§2-D) — is the report-as-
motion this method exists to distrust, and the reviewer produced five of them. The builder caught it. Fixed this
round by doing the actual owed work.

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L0.1–L0.3 · L4.1 · L4.2.`
**GATED, awaiting build: L3.3 (ANSWER)** — contract frozen, `l33/` executable gate red-by-signature.
**Still owed by the reviewer:** L3.4 (REPORT, deterministic half — next in-order round), L0.4, L0.5.
`gates/antipattern` A03 **RED at 19** — the correct governance-precedes-consumer ledger, discharging as the
serving path lands, **not** an L5/H2 artifact. Build green, l31/l32 unchanged. **The next legitimate move is the
builder implementing `AssembleAnswer` to `gates/L3/CONTRACT.md` — then L3.3 acceptance + its mutant pass.**
