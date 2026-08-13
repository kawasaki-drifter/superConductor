# Prover pass 149 — 2026-08-13 — the membership meta-gate cannot observe its own removal

**HEAD:** `eeb782b4` (builder post-r119 hand-back). **Delta since pass 148 (`146cb32d`):** reviewer r119
(`fe766828` gates, `7a75cfa8` REVIEW) LANDING the **`24TRIP-P17` RESIDUAL** — putting the whole D0 meta-gate
LAYER (G0.10 membership / G0.11 referent / G0.12 carrier) on the per-round wire via three scoped `-run` `obs`
lines + three `declaredIndex` entries — plus a dry builder hand-back (`eeb782b4`, no product/gate change).
**GATES-ONLY delta**, no product change. Disposable clone `/tmp/scprove` at HEAD, torn down. go1.26.4
darwin/arm64, full toolchain (codesign identity *Apple Development* present, sandbox-exec live, screen state
irrelevant this pass). **ALL VERDICTS RUN.**

## 1 NEW FINDING — `24TRIP-P18` (LOW–MED, REVIEWER lane, gate-first)

### The r119 fixed-point claim, verbatim

r119 closed the `24TRIP-P17` residual with a **fixed-point** argument, stated in three places (justfile
`tripwire` comment `:242`, `g10_tripwire_membership_test.go:170-182`, `gates/D0/CONTRACT.md` r119 row):

> "This is the fixed point, not an infinite tower: **G0.10 run per round enforces that every declared line
> (these three included) is present in the recipe, so removing any of them is caught by the run that still
> happens**; the only silent removal left is a SYMMETRIC edit to declaredIndex here, which is a frozen-gate
> edit under PROMPT-REVIEW §4."

The claim has two load-bearing parts: **(a)** removing *any* of the three new obs lines is caught by the run
that still happens; **(b)** the *only* silent removal left is a symmetric edit (obs line **and** its
`declaredIndex` entry deleted together).

### The effect measured — (a) is FALSE for one of the three lines, and (b) is not the only silent path

G0.10 (`TestG10_EverySection3TripwireHasALine`) is the **only** membership checker. It runs
`membershipProblems(recipe, declaredIndex)` over **all** of `declaredIndex` regardless of `sec3`
(`g10_..._test.go:506`), so it does catch a declared-but-absent line. **But G0.10 now runs per round only via
its own obs line — `meta-gate-membership`.** Nothing else in the `tripwire` recipe invokes `TestG10`.

Three asymmetric-deletion cases (delete the obs line from the justfile recipe, KEEP its `declaredIndex`
entry — exactly the deletion r119 says is caught), each run through the real per-round recipe `just tripwire`:

| Case | deleted obs line | `just tripwire` | caught? |
|---|---|---|---|
| baseline | — | **exit 0**, 4 D0 meta-gate lines `green (1/1 EXECUTED)`, tree clean | — |
| **A** | `meta-gate-referent` (runs G0.11) | **exit 1** — `G0.10 FAILED: the recipe makes NO observation for declared tripwire "meta-gate-referent…"` | ✅ caught |
| **C** | `meta-gate-membership` (runs G0.10 itself) | **exit 0** — GREEN; `meta-gate-membership` silently absent from the output; final line still `deterministic subset GREEN — every line above printed its own OBSERVED count` | ❌ **NOT caught** |

Case A proves the mechanism works for the two lines G0.10 does not itself carry: G0.10 still runs, and it
reds on the missing declared line. **Case C is the hole.** Deleting `meta-gate-membership` removes the *only*
per-round invocation of G0.10, so the membership invariant is unchecked that round; G0.11 and G0.12 still run
but neither checks membership. The round exits 0, prints GREEN, and the disappearance of the membership
tripwire is silent — the exact `24TRIP-P7 / P16 / P17` camouflage class, now at the **root of the fixed
point**. r119's "removing any of them is caught by the run that still happens" is false precisely because, for
this one line, *the run that still happens is the run that no longer happens.*

Raw (Case C), verbatim tail:

```
  meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual) -> ./gates/D0/ TestG11_… green (1/1 EXECUTED this round)
  meta-gate-carrier  (D0 index-integrity layer, 24TRIP-P17 residual) -> ./gates/D0/ TestG12_… green (1/1 EXECUTED this round)
  … (no meta-gate-membership line) …
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
EXIT=0
```

So the true residual set after r119 is not just "(b) a symmetric edit to declaredIndex." There is a **third
silent-removal path r119 does not acknowledge and explicitly denies exists**: the *asymmetric* deletion of
`meta-gate-membership` alone. And it is the worst of the three to lose — because once G0.10 stops running,
the *entire* `24TRIP-P7` protection (every other asymmetric deletion, of any of the ~30 tripwire lines) also
goes unobserved. Killing this one line silently disarms the membership check for all subsequent rounds until
someone reads the recipe by eye.

### Why the gate and its mutants miss it (`docs/06` §0)

r119's three certifying mutants (`g10-delete-the-{membership,referent,carrier}-observation`) each delete an
obs line and assert **G0.10 reds** — but they run G0.10 *directly* (`--apply` then `go test -run TestG10
./gates/D0/`), i.e. they measure "does G0.10, WHEN RUN, notice the deletion." They never measure "does the
per-round *recipe* still run G0.10 after the deletion." The membership mutant deletes the membership line and
then hand-runs the very test whose per-round invocation it just deleted — so it observes a red that the
actual round would never reach. The mutant inherited G0.10's own blind spot: a membership checker models
"a line is missing from the set it checks," not "the checker is missing from the set that runs." This is the
identical existential-vs-membership gap `24TRIP-P7` opened one level down, reproduced at the top: G0.10 closed
it for the tripwires; nothing closes it for G0.10.

### Reachability / blast radius

Governance/observability integrity, `sec3: 0` (not one of the five §3 properties). No runtime data /
provenance / seal breach. It is not live today (all four D0 meta-gate lines are present and green at HEAD).
The exposure is a **future edit**: any author (or careless justfile change) that removes the
`meta-gate-membership` obs line — with or without intent — silently retires the membership tripwire AND
disables asymmetric-deletion detection for every other tripwire, with `just tripwire` continuing to print
GREEN. Same silent-green class the whole 24TRIP-Pn arc exists to close; graded LOW–MED because it takes a
specific future edit and the layer is loud-green today, but the multiplier (one deletion disarms the whole
membership layer) is why it is not merely LOW.

### Shape of the fix (property, for the reviewer — not code)

The root defect is that **G0.10's own per-round execution is gated by a recipe line G0.10 does not protect.**
Any design where the membership checker is "a line among the observed lines" has this hole, because a line
cannot assert its own presence in the set that runs it. Adding a G0.13 to watch G0.10 only moves the hole up
(the tower r119 rightly refused). The terminating shape is to make **"the round printed GREEN"** and
**"membership was checked over the actual recipe this round"** the *same indivisible act*: fold the membership
assertion into the harness/terminal step that emits the final `deterministic subset GREEN` verdict (or have
that emitter refuse to print GREEN unless the count of observations actually made equals `len(declaredIndex)`
minus the parked set), so that removing membership means the round *cannot* emit a green verdict — not-silent
by construction. That collapses the self-reference: the check is carried by the one act every passing round
must perform, rather than by a deletable sibling line. The `G-SUP`-style question the gate must answer:
*a recipe with the membership line removed must not be able to exit 0.* (OPERATOR note: this is arguably where
the 24TRIP-Pn treadmill should be declared to bottom out — a single structural "verdict-carries-membership"
property rather than one more per-round line — but that is Dave's call, already folded into `24TRIP-P17`'s
operator fork on how far the meta-gate layer should descend.)

## §3 tripwires — ALL GREEN by RUN this pass (T1 + T2 LIVE)

Measured in the clone, from `just tripwire` deterministic subset + one direct LIVE run:

- **T1 seal fails closed** — EPHEMERAL twins `TestG_L23[abcd]_` **4/4 EXECUTED**, signed *Apple Development:
  dave@davehill.org (DUQ6HW6GK5)* (LIVE); persistent family `L23j` 1/1, `L23m` 3/3, loader `L23n` 2/2,
  `L23p` 2/2; zeroize `GOpE` 1/1, `GPT[abcdef]` 6/6. Fuller than many recent passes (SE-signed twins live).
- **T2 sandbox denies network** — `TestG12a_NetworkDeniedByEnforcement` **ok 0.384s**, LIVE, by enforcement
  against the real sandbox (not profile-text).
- **T3 provenance never launders** — `TestG12g_SandboxProvenanceIsComputedOnly` green 1/1.
- **T4 record append-only** — `TestG22a` green 1/1 + EFFECT `TestG22g_RecordRefusesRawDML` green 1/1;
  `L22h` tamper-evident 5/5.
- **T5 no unauthenticated file read** — `TestGStoreI_TraversalTagFailsClosed` green 1/1.

None unreachable-by-prover this pass; T1's SE-entitled arms were reachable and green (signing identity live).

## §4b — intent pass (re-read `docs/00` from file, first)

Re-read `docs/00-PRODUCT.md` in full from the file. My working summary of the intent (air-gapped appliance;
three verbs; provenance never launders; fails closed under one SE key; the system reports its own truth with
no hand-maintained ledger) matches the file verbatim. **No prover self-drift.**

The r119 unit (observe the D0 meta-gate layer per round) traces to `docs/00` §3 *"The system reports its own
truth … no hand-maintained status ledger"* + the `PROMPT-PROVE` §3 tripwire model: the meta-gate layer keeps
the five load-bearing §3 property-observations honest per round, so it is governance integrity that reaches
`docs/00` directly, not scaffolding-justified. **Intent-convergent, no OPERATOR drift row.** The one honest
caution — the 24TRIP-Pn arc has now spent r116–r119 (four reviewer rounds) + prover 146–149 on pure
governance machinery with zero product change — is already captured as the operator fork inside `24TRIP-P17`
(how far the meta-gate layer should descend); `24TRIP-P18`'s fix-shape note reinforces that this is the
natural place to bottom it out, but I do not open a second operator row.

## Probe classes run this pass

1. **Fixed-point self-reference by RUN** — the core: does the membership gate observe its own removal from the
   round (Case C, the finding), and does it observe the removal of its siblings (Case A, the control that
   proves the mechanism otherwise works).
2. **Mutant blind-spot analysis** — why the three r119 certifying mutants (hand-run G0.10 directly) cannot see
   the recipe-invocation hole.
3. **Verbatim-claim falsification** — held the r119 comment's exact words ("removing any of them is caught by
   the run that still happens"; "the only silent removal left is a SYMMETRIC edit") against measured effect.
4. **§3 tripwire re-execution** — all five properties, T1+T2 LIVE.
5. **§4b intent + prover self-drift check** against the frozen `docs/00`.

**NOT run (visible):** no product probe (gates-only delta); no re-audit of G0.11/G0.12 internal logic beyond
their per-round invocation; no symmetric-deletion re-measurement (already the acknowledged residual); no fresh
corpus/loopback/sandbox-read sweep (unchanged since pass 148).

**Verdict:** the r119 fix genuinely de-camouflages G0.11 and G0.12 (their asymmetric deletion is now caught —
Case A), but its **fixed-point claim overreaches**: the membership gate G0.10 is the one line whose own
asymmetric deletion is silent, because a set-membership checker cannot assert its own membership in the set
that runs. Filed `24TRIP-P18`.
