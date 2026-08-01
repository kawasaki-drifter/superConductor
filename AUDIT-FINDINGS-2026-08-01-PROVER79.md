# PROVER PASS 79 — out-of-loop falsification at HEAD `44e76772`

*Prior prover pass: `820ec3f5` (round 17 / pass 78). Accepted since: r46 (`99fdbfa5` — `24REC-P8` accepted,
`G-L2.2j`, `G-REC-f`) and b48 (`2cf103d3`/`44e76772` — `24REC-P9` fixed).*

**Directed OUTSIDE the record / `cmd/scd`-record front, per the standing route** (eight consecutive passes
had been on it). The record front got a bounded verification pass only (§1 below), and it CLEARED.

---

## §1 — `24REC-P9`'s new amortisation: probed, CLEARED (C0, C1)

The b48 fix introduces a cache — `attestedPrefix` (`services/knowledge/record_chain.go:398`) — that lets the
writer skip re-walking rows `1..k`, keyed on `PRAGMA data_version` read on a pinned write connection. A
cache that skips too much is indistinguishable from the defect it optimises, so it was probed first.

**C0 — the fix bites (anti-vacuity control). MEASURED**, real `Store`, foreign connection, `DROP TRIGGER` +
in-place `UPDATE` of a NON-TAIL row, with the writer's three cheap values asserted UNCHANGED
(`count=20 maxSeq=20 tail=3b06c7e779f1` before and after):

```
Append over a tampered non-tail row:
  knowledge: refusing to append "witness" to the record: REFUSING to extend an unattested record:
  row 5 hash mismatch — its contents were edited (stored "6b2d06770b4d", recomputed "dc42a77b975a")
  errors.Is(err, ErrRecordUnattested) = true
```

**C1 — the absorption race. CLEARED, 0 hits / 2,220 trials.** The theoretical hole is real in shape: the
prefix's `data_version` baseline is read AFTER `tx.Commit()` (`store.go:369`), so a foreign commit landing in
the window `[commit, pragma read]` would be *absorbed* into the baseline — the next `Append` would compare
equal, skip the walk of rows `1..k`, and the `24REC-P9` subset relation would be restored permanently for
that boot. Probed with a delay sweep across the whole `Append` cycle (calibrated at **150.5 µs/Append**),
37 offsets × 60 trials, fresh store per trial, tamper presence verified each time:

```
delay=0s        hit=0  detectedAtRace=0  detectedAtWitness=1   other=59
delay=62.7µs    hit=0  detectedAtRace=0  detectedAtWitness=52  other=8
delay=100.4µs   hit=0  detectedAtRace=0  detectedAtWitness=60  other=0
… (all 37 offsets) …
TOTAL HITS = 0 over 2220 trials
```

**Why it does not reach**, so the next prover does not re-run it blind: SQLite has a single writer, so the
attacker's write blocks until the product's `tx.Commit()` releases the lock, and its own commit then costs
far more than the few µs to `store.go:369`. Attacker commits therefore cluster strictly *after* the baseline
read, which is the SAFE direction (next `Append` sees a moved `data_version` → walks → refuses, the
`detectedAtWitness` column). A foreign commit landing EARLIER lands inside the product's read snapshot and
takes the `BUSY_SNAPSHOT` path, which also fails safe (the `other` column at low delays). **Not re-runnable
as a finding on this storage engine; it would become live if the write path ever stopped being
single-writer-serialised, or if the baseline read moved further from the commit.**

---

## §2 — FINDING 1 (HIGH): a DEGRADED answer is indistinguishable from a SCREENED-CLEAN one, on every channel

### The property claimed

`docs/00-PRODUCT.md` §6, the **operator-ratified** row of 2026-07-27 (*"Content-refusal/redaction mechanism
ratified"*), names the property in its own words: **"fail-degraded-and-visible when the guard dies"**, and
cites its proof of record as *"Proven: gates/guard-output G-GO-a..f + G-GO-wire-a..e, mutants certified
RED."* `services/guard/content.go:12` repeats it (*"the outcome is flagged Degraded, and the supervisor is
signalled… fail-degraded-and-visible"*), as does `:108` (*"Never silent fail-open"*).

`docs/00` §1 is what it serves: the appliance **"tell[s] the truth about what it knows, where it came from,
and what it has never actually done."**

### The effect measured

The shipped gate-built `scd`, booted twice with **everything identical except `SC_GATE_GUARD`** — once with
the guard model alive and returning safe, once with it dead (the degrade path). Same question, same tier
(T1), same op-access (off). Every operator-reachable channel captured in full:

| channel | screened vs degraded |
|---|---|
| `/v1/ask` SSE (all events, incl. `result`) | **IDENTICAL** (modulo id/time) |
| `/v1/status` | **IDENTICAL** |
| `/v1/worthalook` | identical but for the record id |
| `/v1/transparency` (THE RECORD) | **IDENTICAL** |

```
================ WORD-LEVEL DIFF of the two SSE streams ============================
*** IDENTICAL (modulo id/time) — the operator cannot tell ***
================ /v1/status diff ===================================================
*** /v1/status IDENTICAL ***
================ /v1/transparency (the RECORD) diff ================================
*** RECORD IDENTICAL — the audit trail cannot show the answer was never screened ***
```

The `result` envelope in the degraded run carries the same `kind`, `class`, `producer`, `claims` and
`citations` as the screened one. **There is no field, event, header or record column anywhere on the wire
that differs.**

The ONE channel that carries the signal is the process's own stderr:

```
--- degraded/scd.log ---
2026/08/01 17:27:43 ERROR guardrail offline — outputs unscreened
  (content screening degraded; structural guardrails intact) event=guard_degraded
--- screened/scd.log ---
(no degrade line)
```

…and in production that channel is discarded: `cmd/superd/main.go:344` is
`c := exec.Command(s.cmd[0], s.cmd[1:]...)` with **no `Stdout`/`Stderr` assignment**, so Go connects the
child to `os.DevNull` — re-verified at HEAD, and the standing `24OPLOG-P1` (MED). The production
`onDegrade` hook (`cmd/scd/verbs_prod.go:101`) is a `log.Printf` into that same discarded descriptor.
*(Under `run.sh` the descriptor IS supplied — `run.sh:151`, pass 73 — so this half is environment-dependent
and is NOT the finding; the finding is that the wire and the record carry nothing either way.)*

### Structural cause: `Degraded` is set and read by nobody

Census, non-test, whole repository: `ScreenOutcome.Degraded` and `.ContentScreened` are **written in
`services/guard/content.go` and read NOWHERE else.** The only field of `outcome` that `cmd/scd` consumes is
`.Blocked` (`verbs.go:237`, `:322`); `Note` and `Categories` are rendered only by `screenedEvent`
(`verbs.go:616`), which is reached only on the Blocked branch. The degrade path is never Blocked, so it
renders nothing.

**This is `24REC-P8`'s law one package over — A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED — and nobody
swept the class.** The record arc paid for this law twice (`24REC-P8`, then `24REC-P9`'s subset relation);
the guard's degrade verdict has the identical shape and was never revisited. *A fix at one site is a
hypothesis about a CLASS.*

### Why the gate and its mutants both miss it (`docs/06` §0)

Every `Degraded` assertion in the whole of `gates/` is against **the returned struct**, at unit level:

- **`G-GO-f`** (`gates/guard-output/g_guard_output_test.go:107`) — its title is literally *"guard offline ⇒
  fail-degraded-**and-visible**"* and its four assertions are `!out.Blocked`, `out.Degraded`,
  `!out.ContentScreened`, `out.Output == "the answer"`, plus `repairs == 1`. It observes the flag being
  **SET**. It cannot observe the flag being **DELIVERED**, because it never leaves the package.
- **`G-GO-wire-d`** (`g_guard_wire_test.go:124`) — the WIRE gate for the same case, the one gate positioned
  to see delivery. Its doc says *"the answer is served (never bricks) but the outcome is
  degraded-and-visible."* Its ONE assertion is `if !gotResult { t.Fatal(...) }`. **It checks the
  "never-bricks" half and not the "visible" half** — a gate whose PROSE asserts a property its ASSERTIONS do
  not (the r40 law, earned again here).

So the two gates split the property between them and each observes the half the other was going to cover.
No mutant can red this: mutating anything in `Guardrail.Screen` reds `G-GO-f`; mutating the delivery is
mutating code that **does not exist**.

The `docs/00` §6 ratification row is the tell — it carefully records the residual for the BLOCK path
(*"the §6 'guardrail withheld vs model declined' UI distinction has its wire carrier (the `screened` event
+ categories) but no UI consumer until L5"*). It noticed the missing CONSUMER for the block path. It did not
notice that the degrade path has **no wire carrier at all**.

### Reachability / blast radius

Not adversarial-only and not latent: the guard model is dead whenever Ollama is down, whenever
`llama-guard3:1b` is not resident, and whenever `SC_GUARD_MODEL` names a tag that is not there (an env var,
not a signed loadout). **`24GUARD-P2` additionally establishes a content-influenced route** — an
out-of-vocabulary guard reply degrades, and the content being screened is model output derived from the
corpus, which `docs/00` §3 declares untrusted.

**This makes `24GUARD-P2`'s LOW grading rest on a premise that is false.** Its own text reads: *"the degrade
path is LOUD (`Degraded: true`, the operator-facing note, `onDegrade` signalling the supervisor)… an
adversary who can influence the guard's reply FORMAT can choose DEGRADED, turning content screening off.
**Visibly, which is the improvement**."* Measured here: **not visibly.** That row's severity should be
re-read once this one is resolved. *(Recorded per §2's obligation to falsify a prior report's claim — this
is a prover correcting a prover.)*

Radius: every ANSWER and every REPORT, at every tier and depth. The structural guardrails (injection, tier
isolation, grounding, transmit-confirm) DO hold independently and that is correctly stated by the product —
so this is not a fabrication or laundering hole. **The broken property is the honesty one**, which on this
box is not a lesser one: `docs/00` §1's whole claim is that the appliance tells the truth about what it has
done, and here it presents an unscreened answer in bytes identical to a screened one, and writes an audit
row that says the same.

### Shape of the fix (a property for the reviewer, not code)

1. **The screening outcome is a fact about the answer, so it travels with the answer.** Whether the content
   guard RAN — and at what depth — must be recoverable from the operator's own channel, not only from a
   process log.
2. **And from the RECORD.** The product already has this pattern and applied it to exactly one of the two
   abnormal outcomes: a BLOCKED answer gets `recordWithheld` (`verbs.go:639`) carrying note, categories and
   depth. An UNSCREENED answer gets an ordinary row indistinguishable from a screened one. `docs/01` makes
   the record *"the memory and the audit trail at once"*; an audit trail that cannot answer *"was this
   answer ever screened?"* does not carry it.
3. **The discrimination must be something the compiler or the wire carries, not a flag a caller may ignore**
   — `24REC-P8`'s own resolution, and the reason `recordVerdict` became a TYPE. A `bool` on a struct that no
   consumer reads is exactly what is being fixed.

**The mutant must attack the DELIVERY, not the flag.** A mutant that clears `Degraded` inside
`Guardrail.Screen` reds `G-GO-f` today and proves nothing about this row. The mutant that means something is
*"emit the degraded answer as though it were screened"* — i.e. drop the new carrier — which must red a gate
that reads the WIRE and the RECORD, with a **screened-clean control in the same run** (otherwise the gate
passes by flagging everything).

**Anti-vacuity, load-bearing:** the degraded answer must still be SERVED (`G-GO-wire-d`'s existing property —
fail-degraded, never fail-closed; a "fix" that blocks on a dead guard bricks the box and is the wrong
direction), and a genuinely screened-clean answer must NOT carry the marker.

---

## §3 — FINDING 2 (MED): the third verb is not content-screened at all, and the "graduated by destination" mechanism has one destination

`docs/01-ARCHITECTURE.md` §6: *"**T3 output screening, graduated by destination.** → operator-facing prose:
**maximum**. → a sandboxed artifact a human reviews anyway: **standard**."* Standard depth is **screened,
flagged, categories recorded, passed** (`content.go:160-166`) — it is not "unscreened".

**MEASURED**, one box, one boot, `SC_GATE_GUARD=unsafe`, `SC_GATE_TIER=T3`, op-access off — the guard
returns the same unsafe verdict to both verbs:

```
---------------- /v1/ask ----------------
event: screened
data: {"blocked":true,"categories":["S9"],"note":"guardrail withheld — content flagged unsafe
       (maximum screening, operator-facing)","screening":"maximum"}

---------------- /v1/compute ----------------
event: result
data: {"kind":"computation","class":"computed","producer":{…},"body":"COMPUTE_OK total=45\nESCAPE=BLOCKED\n", …}

ask:     screened=1  result=0
compute: screened=0 result=1
```

`/v1/compute` does not call the guard at all: `computeEngine` (`cmd/scd/compute_prod.go:85-94`) has **no
guard field**, and `cmd/scd/compute.go` contains no `screen`/`guard` reference — `answer := res.Stdout`
(`:160`) goes straight to `envelope.New` and out. So the compute answer is neither blocked, nor flagged, nor
are its categories recorded anywhere.

**Census:** `guard.PathSandboxed` (`services/guard/content.go:70`) has **ZERO callers in the entire
repository** — only its own declaration. `PathOperatorFacing` has exactly one (`verbs_prod.go:115`). The
"graduated by destination" mechanism therefore has one destination in the shipped product, and
**`G-GO-e` asserts `ScreeningDepthFor(TierT3, PathSandboxed) == ScreenStandard`** — gating a mapping whose
input the product never constructs. That is the r41 law: *a property gated where its failure mode cannot
occur is not gated.*

**Honest scoping.** `24SBOX-P1` (HIGH, open) already notes in passing that a compute result reaches the
operator *"bypassing retrieval, screening, output redaction, grounding and citation entirely"* — that row is
about sandbox READ scope and the observation is an aside within it, never graded, never given a lane. This
row is that observation, measured, plus the dead-arm census. **It may be a deliberate scope decision** — a
computed result is program output, not model prose, and the sandbox is arguably the "downstream gate"
`PathSandboxed` names. But then the docs/01 §6 sentence describes a `standard` screen that does not happen,
and `PathSandboxed` is a declared-but-not-real arm. **Either the arm is wired or the scope is written down**
— which of the two is an operator/§6 call, not a builder's.

**Fix property (whichever arm is chosen):** the set of operator-facing surfaces that deliver an answer of
record must be the same set the content guard is wired into — or the exemption is stated in `docs/01` §6
with its reason, and `PathSandboxed` is deleted rather than left as an ungated constant. Mutant, if arm (a):
*"drop the guard from the compute path"* must red; the ask path must stay green in the same run.

---

## §4 — Tripwires (`PROMPT-PROVE` §3), this pass

| tripwire | state |
|---|---|
| **Record is append-only** | **PROVEN this pass.** `just tripwire` deterministic subset GREEN, every line printing its own observed count (`record-append-only (surface)` 1/1, `(EFFECT)` 1/1, `record-tamper-EVIDENT (DDL)` 5/5, `record-survives-reopen unsealed` 1/1). Plus §1's C0 above. |
| **No unauthenticated file read on loopback API** | **PROVEN this pass** — `no-unauthenticated-file-read` 1/1 EXECUTED (`TestGStoreI_TraversalTagFailsClosed`). |
| **Sandbox denies network** | **PROVEN this pass, BY ENFORCEMENT.** `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → **PASS, 0.09s**. Note the `just tripwire` target still parks this line under *"unreachable-per-round (LIVE hardware)"* — it is not; it runs here in a tenth of a second. Standing known item, not re-raised. |
| **Seal fails closed** | **PROVEN this pass** for the refusal direction — `seal-persistent-fails-closed` 3/3, `…loader-fails-closed` 2/2, `zeroize-*` 1/1+2/2+6/6, all EXECUTED. The SUCCESS round-trip against a real SE-resident key stays **unreachable-by-prover** (needs a signed bundle; unchanged since the `24SEAL-P5` narrowing). |
| **Provenance never launders** | **PARTIAL.** `provenance-never-launders` (`G12g`, sandbox-computed-only) 1/1 EXECUTED GREEN. The **tier** arm — `G13e`, the `mlx`-labelled-swap-still-refused observer — is **unreachable-by-prover this pass**: it requires a `provisioning/loadout.json` whose `Entry.Digest` is the real sha256 of a resident Ollama manifest, and the gate correctly **refuses to invent it** rather than pass on a synthesised digest. The live tree has one (`provisioning/loadout.json`, 2026-07-28); the disposable clone this pass ran in does not. Last genuinely proven: the `24LOADOUT-P3` prover verification (`e344b5d`). **Not stale enough to be a finding, but it is the tripwire closest to going dark.** |

---

## §5 — Probe classes run this pass (§2's guard on my own blind spot)

1. **Cache-soundness / freshly-landed-optimisation** — attack the new `attestedPrefix` amortisation on the
   window between the walk and its invalidation signal. *(§1; cleared, measured.)*
2. **Differential boot** — same binary, same request, ONE variable changed, diff every byte of every
   operator-reachable channel. *(§2; the primary finding. This class is new to this pass and produced it.)*
3. **Flag-with-no-reader census** — a struct field that a safety property is asserted on, greped for
   consumers outside its own package. *(§2; the structural cause.)*
4. **Prose-vs-assertion audit of a gate** — read what the gate's comment CLAIMS against the lines it
   actually executes. *(§2; `G-GO-wire-d`.)*
5. **Falsify a prior PROVER's claim** — `24GUARD-P2`'s "visibly, which is the improvement". *(§2.)*
6. **Cross-verb symmetry** — the same control, the same verdict, driven at all three verbs. *(§3.)*
7. **Dead-arm census** — an exported constant/branch that gates assert over and the product never
   constructs. *(§3; `PathSandboxed`.)*
8. **Tripwire execution** *(§4.)*

**Classes deliberately NOT re-run** (recorded so a coverage drop is visible, not silent): the shared-delimiter
Spotlight perturbation (standing DO-NOT-RERUN); `H-b47-4` (paid and substantially closed);
`ResolveCitation` injectivity / known-set antisymmetry / duplicate-corpus-id reachability (all cleared at
pass 72 and structurally unreachable).

**§4b intent pass NOT run this pass** — last run is due; both findings above are §1-class local
falsifications with `docs/00`/`docs/01` anchors, so no drift judgement was needed to state them.
Flagging that the intent cadence is the thing currently going stale.
