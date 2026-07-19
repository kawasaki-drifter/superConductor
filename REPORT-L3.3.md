# REPORT-L3.3 — ANSWER (`AssembleAnswer`) built to the frozen gate

The reviewer gated L3.3 in `REVIEW-L3.3.md` (2026-07-20) — contract frozen, `l33/` red-by-signature —
and named the next legitimate move as "the builder implementing `AssembleAnswer`." Done.

## What I built

`services/agent/answer.go` — `Answer` struct + `AssembleAnswer`, implemented to
`gates/L3/CONTRACT.md §L3.3` (which I read; the gate `gates/L3/l33/` I did **not** read as spec — I
implemented against the contract signatures and the landed types it names). Assembly, per proposed
claim, in input order, 1:1:

1. **Drop dangling citations** — any id not present-and-true in `known` is removed; valid ones survive.
   No footnote to nothing is ever emitted (property 1, `docs/04` #3).
2. **Downgrade uncited-measured to `Ungrounded`** — a `Measured` claim with no surviving citation is
   re-classed `Ungrounded`, text intact, no invented citation, never dropped (property 2, `docs/00` §3
   no laundering). A measured claim whose *only* citations were dangling lands here too — correct: post-drop
   it is uncited-and-measured.
3. **Whole-answer class = `grounding.Derive(emitted classes…)`** — the S.3 lattice meet, so the answer is
   never more authoritative than its weakest claim; all-ungrounded (or claimless) falls to `Ungrounded`,
   the returnable honest fallback (property 3, `docs/01` §7). Reuses the landed non-laundering algebra
   rather than inventing a class rule.
4. **`Producer.PromptVersion = prompts.VersionOf(promptText)`** — derived from the exact text, non-empty,
   never hand-set (property 4, `docs/04` #15). This is where S.6's "prompt version logged in every answer"
   effect lands (`REPORT-SPINE-prompts.md` H1).

Envelope built via `envelope.New` (the only door); `Kind=Answer`. It errors **only** on an un-constructable
identity (empty id / zero time) — never on an ungrounded answer. `Body` carries the emitted claims as JSON
(real content; the wire format is deliberately unfrozen — the contract keeps the parse the builder's).

## Gate state

- `go build ./...` → exit 0 (product build excludes the `//go:build gate` files).
- `go test -tags gate ./gates/L3/l33/` → **ok** (4/4: G-L3.3a/b/c/d green).
- `go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/` → **ok, ok** — unchanged.

**I proved the gate bites before trusting its green** (§6): a clean, compiling mutant that emits claims
verbatim (no drop, no downgrade) fails `G-L3.3a` (`FABRICATED SOURCE: ghost-9 … emitted`) and `G-L3.3b`
(`LAUNDERING: uncited measured claim still classed Measured`); reverting restores green. The gate is
behavioral, not vacuous.

## Commands run

```
go build ./...
go test -tags gate ./gates/L3/l33/
go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/
# bite check: mutate answer.go to skip drop+downgrade → l33 RED (G-L33a/b) → revert → green
```

Committed `services/agent/answer.go` + `TODO-L3.3.md` by explicit path (no `git add -A`; the gate and
contract were already the reviewer's committed files). **I did not touch `gates/`.**

## HOLES

- **Mixed-answer `Envelope.Class` is not frozen by the contract** ("Deliberately NOT frozen"). I chose
  `grounding.Derive` (lattice meet ⇒ least-authoritative claim wins). It is the honest, non-laundering
  option and reuses the landed S.3 algebra — a mixed measured+ungrounded answer gets `Ungrounded`, never
  laundered up to `Measured`. The gate only pins the all-ungrounded case (which `Derive` satisfies), so
  this choice is unverified by any gate. **Rule it or reshape it — bring the argument if the product wants
  a mixed answer to carry its *most*-authoritative or a distinct "mixed" class.**

- **Answer wire format (`Body`) is the builder's, per the contract** — I marshal the emitted claims to JSON.
  No consumer reads `Body` yet (the record store round-trips it verbatim). When a real answer consumer/parser
  lands (the model-final → claims parse, explicitly left unfrozen), the format may want pinning.

- **Non-measured, all-dangling claims keep their class.** An `Inferred`/`Computed` claim whose only citations
  were dangling ends up uncited with its class intact — `grounding.Validate` does not flag uncited
  inferred/computed (an unsettled design point it deliberately leaves open, per `api/grounding` §S.2). Only
  `Measured` is downgraded. This matches what the contract froze; flagging it in case the reviewer wants the
  inferred/computed citation duty settled at the answer boundary rather than left to S.2's open hole.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The four frozen properties are the right effects, each maps cleanly to a named defect or product
verb, and all four are deterministic over the assembler exactly as the contract claims — no live model was
needed. The `Answer{Envelope, Claims}` seam (exposing emitted claims so the gate observes the *act*, the
`grounding.Validate(a.Claims, known)` empty invariant) is a good seam; I implemented straight to it.

## State after this round

`DONE (pending reviewer mutant pass): L3.3 (ANSWER)`. Gate green 4/4, product build green, l31/l32
unchanged. **Owed by the reviewer:** the L3.3 acceptance mutant pass, then L3.4 (REPORT deterministic
half — next in-order), L0.4, L0.5. `gates/antipattern` A03 stays **RED at 19** — the governance-precedes-
consumer ledger discharging as the serving path lands (L3.3 is one step of it), not an L5/H2 artifact. I
cannot declare L3.3 done — green + recorded-red mutant + the reviewer's pass is what closes it (§3).
