# REVIEW r118 — LAND `24TRIP-P17`: de-camouflage the finding-routing gate G0.9

**`24TRIP-P17` (MED, REVIEWER lane, gate-first) is the prover's own follow-on to `24TRIP-P16`:** the fix r117
landed for the frozen-ledger detector was a point-fix, and it left *the same camouflage class one meta-gate
over*. `G0.9` (`TestG09_CitedFindingIdsHaveLedgerRows`) — the gate that discharges `24LEDGER-P1` (HIGH), the
watcher that no cited finding id goes unrouted — was **RED at HEAD *and* observed by nothing per round.** This
pass lands both halves of the fix. Its whole body is in gate/justfile machinery (G0.9's `knownUnrouted`,
g10's `declaredIndex`, the `tripwire` recipe), so it is a REVIEWER pass end-to-end; the builder touches none of
it (`REPORT-post-r117-builder.md` found it and correctly handed it back).

## What I did — gates changed, mutants written, `--apply` verbatim

### The RED (clear the false positive) — `gates/D0/g09_finding_routing_test.go`
`G0.9` reds when a finding-id-shaped token is cited anywhere in the tree with no first-column row in
`OPEN-FINDINGS.md`. Two ids tripped it: `24GROUND-P11` and `24REC-P20`. Both are **hypothetical
self-disqualification devices** — `REVIEW-r105`/`gates/grounding-support-per-clause/CONTRACT.md` coined
`24GROUND-P11` to name "a granularity finer that a fresh reviewer must gate"; `REVIEW-r101` coined
`24REC-P20` for "a hypothetical next-state hole in the same guard". Neither is a recorded finding, and
`24GROUND-P11`'s axis is **retired** by `24GROUND-Q1`, so it is a permanently dangling ref. Prover pass 147
and the builder both diagnosed this independently and by RUN.

I cleared the RED with **G0.9's own designed mechanism**: added both ids to `knownUnrouted` (the may-only-shrink
declaration of "cited with no row", checked in both directions — the gate reds if a row is ever filed) and
raised `maxKnown` **3 → 5** under the ceiling's *own sanctioned exception* ("raising it must carry its reason
into `gates/D0/CONTRACT.md`" — done). I also corrected G0.9's `knownUnrouted` doc comment, which claimed every
entry is "OPERATOR-lane to close, disappears when its row is filed" — that was already false for the shipped
`23L24-P1` (a mis-citation cleared at the citation site, never rowed). The comment now names the two shapes
explicitly. **No gate LOGIC changed** — the scanner, the negative controls, the both-directions check, the
row/citation floors are all untouched.

### The CAMOUFLAGE (de-camouflage) — `justfile` `tripwire` recipe + g10 `declaredIndex`
`G0.9` lives in `gates/D0`, and the whole package is avoided every round because a *different* D0 test
(`TestG03c`) drives the mutant runner and temp-commits (`gatesD0-test-makes-commits`). So `just tripwire`
printed exit 0 while `G0.9` was RED — the watcher of "no finding goes unrouted" was itself unwatched, the
`24TRIP-P16` shape exactly. I added a **scoped** `obs --run 'TestG09_CitedFindingIdsHaveLedgerRows' --pkg
./gates/D0/` line (label `finding-routing-integrity (24LEDGER-P1 meta-gate)`, `--want 1`, unconditional, no
`--skip`, teeth `g09-cite-a-finding-with-no-row`) and the matching `declaredIndex` entry (`sec3: 0`, as the
frozen-ledger line). The `-run` isolation runs only the routing scanner and is **tree-clean — MEASURED**
(`git status` identical before/after both the scoped run and the full `just tripwire`). End-to-end:

```
finding-routing-integrity (24LEDGER-P1 meta-gate) -> ./gates/D0/
  TestG09_CitedFindingIdsHaveLedgerRows  [g09-cite-a-finding-with-no-row]  green (1/1 EXECUTED this round)
```

`just tripwire` exit **0**; `TestG10_`, `TestG11_`, `TestG12_` all green with the new declaration.

### Mutants — `--apply` verbatim (clean tree, committed first per r117)
```
g10-delete-the-finding-routing-observation.sh: RED  (gate TestG10_EverySection3TripwireHasALine caught it, -tags 'gate'; GREEN before the mutation)
g09-cite-a-finding-with-no-row.sh:              RED  (gate TestG09_CitedFindingIdsHaveLedgerRows caught it, -tags 'gate'; GREEN before the mutation)
g09-cite-in-a-gate-contract.sh:                 RED  (gate TestG09_CitedFindingIdsHaveLedgerRows caught it, -tags 'gate'; GREEN before the mutation)
```
- `g10-delete-the-finding-routing-observation` (**new**, this pass) deletes my `obs` line and asserts **G0.10**
  reds (the declaration is now unobserved). It reproduces `24TRIP-P17` exactly and proves the de-camouflage is
  load-bearing, not decoration.
- The two `g09-*` mutants are pre-existing and I did not touch them — but their `--apply` output carries a
  second proof: **"GREEN before the mutation."** Before this pass `G0.9` was RED, so these mutants could not
  have certified anything (the runner requires green-before). Clearing the false RED *restored G0.9's own
  certifiability* — a nice confirmation the fix is right-reason.

## The OPERATOR fork — and why `knownUnrouted` is the non-foreclosing choice

The row carries an OPERATOR sub-question: *should hypothetical finding-ids be coinable in gate-parseable shape
at all?* The finding frames two resolution arms; I took **neither**, and here is why each is wrong for a
reviewer to enact:

- **Arm A1 — excise the citations** (reword `24GROUND-P11`/`24REC-P20` to prose). **Mechanically insufficient,
  MEASURED.** Both ids are *also* cited in `REPORT-post-r117-builder.md` — a builder file the reviewer must not
  edit — so even after excising every reviewer-editable site, `G0.9` stays RED. The scoped run at HEAD names
  `REPORT-post-r117-builder.md` first in the offender list; I have the output. Excise cannot reach it. It also
  quietly answers the operator's question ("don't coin them"), which is not mine to answer.
- **Arm A2 — teach `G0.9` a "marked-hypothetical" exemption.** This is a *general bypass*: any id written next
  to the word "hypothetical" becomes exempt, a permanent new blind spot in the exact gate that exists to catch
  unrouted findings — the `docs/04`/§6 "armour over the blind spot" shape. And it answers the operator's
  question the other way ("yes, coinable with a marker").

**`knownUnrouted` is a third option the finding did not name, and it is strictly narrower than both.** It names
*exactly these two ids*, both-directions-checked (reds if a row is ever filed — which also deters the
`24LEDGER-P1` escape-hatch trap), under a ceiling that may only shrink. It does **not** create a general
category, and it does **not** foreclose the operator fork: if Dave rules "hypotheticals must not be coinable",
a future pass excises the reviewer-side citations, the builder clears its REPORT, and the two entries drop —
the list shrinks, the intended direction; if Dave rules "coinable with a marker", A2 is built and these entries
are the interim tracking. Either way the declaration is compatible. This mirrors r117's handling of `24TRIP-P16`'s
own governance fork: take the defensible, non-trap arm and record the note. **I did not file rows** (the named
trap). The operator sub-question stays OPEN for Dave; nothing here decides it.

## Residual, recorded — I did NOT build a carrier gate, and why

r117 gave the frozen-ledger `obs` line a dedicated carrier (`G0.12`) so its *symmetric* deletion (line +
declaration together) is caught. I deliberately did **not** build a `G0.13` for the G0.9 line:

1. A carrier gate would itself be an **unobserved `gates/D0` meta-gate** — it moves the camouflage up one
   level rather than removing it. The finding's whole thesis is that per-gate point-fixes leave the class one
   meta-gate over; another carrier continues that treadmill.
2. `G0.12`'s teeth can safely demonstrate its camouflage premise (running the always-FAIL antipattern package
   is harmless). `G0.9`'s camouflage premise is *"the full `gates/D0` package mutates the tree"* — a carrier's
   teeth **cannot** demonstrate that without themselves mutating the tree (and making commits). The mechanism
   that makes a carrier work for the frozen-ledger does not transfer.

So the de-camouflage here is protected against **asymmetric** removal (delete the `obs` line, keep the
declaration → G0.10 reds; certified by the new mutant) but **not** against symmetric removal — the same
residual r117 left for `G0.12` (whose own deletion is likewise uncaught). **The structural fix — the one that
actually breaks the treadmill — is to observe the D0 meta-gate LAYER per round** (scoped `-run` lines for
`TestG09/G10/G11/G12`, each verified tree-clean), so the watchers watch each other. That is a larger unit than
this finding and I record it here as an **open hole** for a future reviewer pass / the operator, rather than
half-build it or leave it unsaid. `24TRIP-P17` names this state ("the whole D0 meta-gate layer G09/G10/G11/G12
is camouflaged"); this pass closes the G0.9 instance and surfaces the layer.

## Builder's `## HOLES` (from `REPORT-post-r117-builder.md`), each resolved

- **"D0 `G0.9` is RED at HEAD, camouflaged" (the hand-back itself).** RESOLVED — this pass. The builder's
  diagnosis was correct in full: both ids hypothetical, `24GROUND-P11`'s axis retired, every candidate fix on a
  surface the builder must not touch (ledger / reviewer REVIEW files / gate files). It was right to diagnose
  and hand back, not fix.
- **"`./gates/D0/` mutates the working tree" (`gatesD0-test-makes-commits`).** ACKNOWLEDGED, not fixed here —
  it is exactly *why* G0.9 was camouflaged, and the fix works *with* it (scoped `-run` avoids the mutating
  sibling). The tree-pollution defect of the full-package run is its own separate concern, unchanged by this
  pass. I confirmed every command I ran left the tree clean.
- **"No product or gate change / no builder unit ready."** Correct — the frontier is REVIEWER/OPERATOR lane;
  no builder unit is gated. Unchanged by this pass.

## What the builder was right about

Everything in its hand-back. It ran the scoped `./gates/D0/`, found the RED that every routine round hides,
diagnosed both ids as hypothetical devices (not findings), spotted that `24GROUND-P11`'s axis is retired, and
correctly refused to fix it because every surface (ledger, REVIEW files, gate files) is off the builder's desk.
It even pre-argued the two resolution arms. It handed back a clean, precise finding — the channel working as
intended. The one thing its "suggested resolution" missed — that Arm A1 (excise) cannot clear the RED because
`REPORT-post-r117-builder.md` itself cites the ids — is not a criticism: it is the builder's own file doing the
citing, which the builder cannot edit, which is precisely why this is reviewer work.

## My own notes / errors, named

- I initially reached for **Arm A1 (excise)** as the obvious fix before measuring that the builder's own REPORT
  keeps both ids cited — a file I cannot edit. Recorded so the next pass reaches "excise is insufficient" by
  the measurement, not by trying it.
- I considered a `G0.13` carrier for parity with r117's `G0.12` and rejected it for the two reasons above.
  Named here because the *asymmetry* with the frozen-ledger line (that one has a carrier, this one does not) is
  a real and deliberate difference, not an oversight.
- Raising `maxKnown` runs *against* the gate's "may only shrink" telos. I take the ceiling's own sanctioned
  exception (a recorded reason in CONTRACT) rather than pretend it is costless; the honest framing is that this
  is a debt whose intended repayment is the operator deciding the coinage policy and the list shrinking again.

## State

`just tripwire` GREEN, exit 0 — `G0.9` now observed 1/1 every round. `TestG09_/G10_/G11_/G12_` green.
Three mutants RED via `--apply` (verbatim above), tree clean throughout. `24TRIP-P17` RED-at-HEAD cleared
right-reason (both G0.9 mutants now green-before). No product change. No exam residue.
