# TODO — `24GROUND-P4` / unit `known-set` (builder b40)

*Gated by reviewer r39 at `1cf0ab32`. HEAD at start of this round: `b287ad78`. This file is my memory; state
lives here and in git, never in my head.*

---

## 0. THE BASELINE, MEASURED FIRST

```
$ go test -tags gate -count=1 ./gates/known-set/
gates/known-set/g_ks_a_collision_test.go:136:49: undefined: guard.DroppedChunk
... KnownSetForContext, CorpusChunk undefined ...
FAIL	superconductor/gates/known-set [build failed]
```

**RED by compile failure — the correct starting state (`docs/03` §4).** The compile *is* the signature check.

## 1. THE OBLIGATION, in my own words so I can check the fix against it

**KS-1: a fact the corpus holds is not silently lost to a collision inside the known-set.** It is a
DISJUNCTION — (a) do not admit the collision, survivor = the CANONICAL id; or (b) make the refusal
attributable. Taking both is welcome.

**The attack:** plant one chunk whose id is the literal `CiteLabel(victim)`. Both admit (per-chunk admission
is correct and stays correct). `ResolveCitation(CiteLabel(victim), known)` then has TWO candidates — the
plant verbatim and the victim via unwrap — so L3.3-6 makes it REFUSE, and the refusal is what the attacker
wanted. ANSWER downgrades to `ungrounded`, REPORT prints the literal `UNKNOWN`, `Validate` says 0 violations.
**The gate and the attack agree**, which is why nothing in `gates/L3` can see it.

**What KS-1 is NOT:** a policy on an id's FORM. `CitableID` admits any non-blank scheme deliberately
(`24GROUND-P1`). Arm 4 is the arm that fails a form policy.

## 2. THE PLAN — route (a) AND route (b)'s recording channel

**Take route (a): refuse the collision where it is created, survivor = the canonical id, and RECORD it.**
Route (a) prevents the loss instead of narrating it, and `dropped` gives the operator the attribution KS-1(b)
asks for as well. Both, as the contract invites.

**Definition of the relation, taken VERBATIM from KS-1 and not widened:** for admitted ids `p ≠ c`, `p` is
DERIVED from `c` iff `p == CiteLabel(c)` **or** `TrimSpace(p) == c`. Canonical = derived from no other
admitted id. **Drop every derived id; keep every canonical one.** Reference set is the ORIGINAL admitted set,
so the pass is one sweep, order-independent, and needs no fixpoint.

**Why the relation lives in `api/grounding` and not in `services/guard`:** `CiteLabel` and the whitespace
normalisation are grounding's own accepted forms. Writing `strings.TrimSpace` and a bracket rule inside guard
would make guard a SECOND AUTHOR of the normalisation rule — which is `24GROUND-P2` verbatim (render and
recognise in two packages that never referred to each other). So `grounding.DerivedFrom(derived, canonical)`
owns the relation; `guard.KnownSetForContext` owns the SET decision. The frozen signature is unchanged.

### Termination / no-cycle check (done on paper, before writing it)

- `p == CiteLabel(c)` and `c == CiteLabel(p)`: impossible, `len(CiteLabel(x)) = len(x)+2`.
- `TrimSpace(p) == c` and `TrimSpace(c) == p`: forces `p == c`, excluded.
- mixed: `p == CiteLabel(c)` and `TrimSpace(c) == p` needs `len(p) ≤ len(c)` and `len(p) = len(c)+2`.
  Impossible.

So no admitted id can be both the canonical and the derived member of one pair, and one sweep suffices.

## 3. ARM-BY-ARM, worked before writing code (predictions to be MEASURED, not trusted)

| arm | set | prediction |
|---|---|---|
| 1 | `{X, [X]}` | `[X] == CiteLabel(X)` ⇒ derived ⇒ dropped. `X` canonical ⇒ kept. Victim grounds, `known[[X]]` false, `dropped` names it, plant text absent from ctx ⇒ **route (a) branch, all four sub-assertions hold** |
| 2 | same, REPORT | `ksGrounds(attacked)` ⇒ early return |
| 3 | two ordinary sha256 | neither derived ⇒ `dropped` empty, both citable, both labels in ctx, `[X]` and bare `X` both resolve |
| 4 | `X `, ` X`, `X\n` | `TrimSpace(plant) == X` ⇒ plant derived ⇒ dropped; **victim survives** (the survivor rule) |
| 4 | `[ X ]`, `[[X]]`, `[X] ` | NOT `CiteLabel(X)`, NOT a padding of X ⇒ **not collisions, nothing refused** (anti-over-refusal); `[X]` still resolves to X because the plant is not a candidate for it |

## 4. WORK ITEMS — in order, each blocking the next

1. **[done] baseline measured** — gate RED, build failed, reasons recorded above.
2. **[done] `grounding.DerivedFrom`** — the relation, in the package that owns the forms.
3. **[done] `guard.CorpusChunk` / `guard.DroppedChunk` / `guard.KnownSetForContext`** — `services/guard/known_set.go`.
   Context bytes must be IDENTICAL to the loop being replaced: `line + "\n"` per surviving chunk, input order.
4. **[done] WIRE IT** — `cmd/scd/verbs.go:retrieveKnown` calls it. An unwired one discharges nothing and A03
   is what observes that (contract §4). `dropped` gets a consumer: `log.Printf`, the same operator-facing
   channel the boot sweep and op-access use.
5. **[done] run the gate** — `go test -tags gate -count=1 ./gates/known-set/`.
6. **[done] run every neighbour that could be disturbed** — `gates/L3/...`, `gates/verb-cite`, `gates/D0`,
   `gates/SPINE`, `gates/guard-output`, `cmd/scd` non-gate tests, `services/guard`, `api/grounding`.
7. **[done] A03** — confirm the ledger does NOT gain `KnownSetForContext`/`DerivedFrom`, i.e. that the wiring
   is real. Measure it; do not reason it.
8. **[done] `REPORT-24GROUND-P4-builder.md`** with `## HOLES` and the contract arguments.

## 5. WHAT I WILL NOT DO

- **Not touch `gates/` in any way** — not the test, not `CONTRACT.md`, not its change log. Arguments go in the
  report.
- **Not widen the collision relation past KS-1's text.** A generalised "any string that could designate two
  chunks" rule drops `[ X ]` and `[[X]]` — which the contract names explicitly as over-refusal by FORM.
  The residual is recorded as a HOLE instead.
- **Not touch `G1.3m` / `24GROUND-P2`.** That row is OPEN and is not this round's.
- **Not sweep the five untracked `drive-unmanned-*.log`** — operator lane, `H-b39-7`, re-measured as still
  exactly five.

---

## HOLES

- **`H-b40-1` — `CorpusChunkForContext` reports admitted=false and NOT WHY, so a per-chunk refusal cannot be
  recorded attributably without a SECOND COPY of the admission decision.** `DroppedChunk.Reason` is frozen as
  "for the operator's record"; for the collision case I can name the canonical id, but for the per-chunk case
  (`!CitableID` / `Screen(id).Tainted` / `Screen(text).Tainted`) I would have to re-ask the three predicates
  after the decision was already made. That is check-then-use with the same NAME rather than the same OBJECT,
  and a reason that drifts from the decision is a lie in an operator's record. **I record the fact I actually
  observed** ("the guard did not admit this chunk") and propose a contract correction in the report:
  `CorpusChunkForContext` should return the reason, not a bare bool.
- **`H-b40-2` — the collision relation is PAIRWISE and KS-1's own text makes a 3-chain drop two rows.**
  `{X, [X], [[X]]}`: `[X]` is derived from `X` and `[[X]]` is derived from `[X]`, so both go and only `X`
  survives — even though `{X, [[X]]}` is a consistent set and `[[X]]`'s fact is lost. **I implemented KS-1
  verbatim** (canonical = "not itself obtained from ANOTHER ADMITTED ID"), which is the conservative reading
  and the one the frozen text states. A least-drop fixpoint is the alternative and it is ORDER-DEPENDENT,
  which is worse. This is the reviewer's `H-ks-4` seen from the fix side; no arm drives it.
- **`H-b40-3` — a padded LABEL of an admitted id is not a collision under KS-1's text, and its BARE form still
  refuses.** `known{X, " [X] "}`: `" [X] "` is neither `CiteLabel(X)` (that is `"[X]"`) nor a padding of `X`,
  so nothing is dropped — correctly, per arm 4's `[ X ]` case. But a citation of the bare `" [X] "` yields two
  candidates (itself, and `X` via trim+unwrap) and REFUSES. **The INVITED form is safe** — the context offers
  `CiteLabel(" [X] ")` = `"[ [X] ]"`, which unwraps to exactly one candidate — so no fact is lost through the
  form the product actually renders. The residue is the uninvited bare form. Recorded, not fixed: fixing it
  means refusing `[ X ]`-shaped ids, which the contract names as the over-refusal arm 4 exists to fail.
- **`H-b40-4` — two chunks with the SAME id are not a collision under KS-1 and are not handled.** The
  known-set is a set of ids, so `known[X]` is one entry, but TWO context lines render and a citation of `X`
  footnotes an operator to a source that is two different texts. Out of KS-1's scope (identity is not a
  normalisation relation) and out of this round's; nothing in the tree observes it.
- **`H-b40-5` — `dropped`'s consumer is a log line, and a log line is not the record `docs/00` §5's operator
  reads.** `H-ks-3` says `dropped` is a channel with no frozen consumer. I gave it the one this codebase
  already uses for operator-facing facts (`main.go`'s boot sweep, `operator_opaccess.go`). It is real and it
  fires — but it is not in the SSE envelope, so an operator reading only the answer of record still cannot
  distinguish the two refusals there. Route (a) means they do not have to for the gated case; the general
  case wants a wire field, and that is `docs/07`'s to decide, not mine.
