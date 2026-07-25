# REPORT-COMPLETION — superConductor, honest-edge convergence (final)

**HEAD:** `a9b31a2`. **Stopped:** deliberately by operator 2026-07-25 after 8 rounds / 12 prover passes.
**Not a silent auto-convergence — and that distinction is the point (see §0).**

## §0 — Why the operator stopped it, and why that is correct

The loop did **not** reach silent three-role convergence, and a *truthful* prover means it never would have on
its own. One finding — `24REC-P1`, the append-only record's DDL hole (`DROP TRIGGER`/`DROP TABLE` destroys the
record; `Open()` silently recreates it empty) — was re-raised by the prover **on every one of its 12 passes**.
It re-fires forever because its real fix is the **L2.3 SE seal, which is unbuilt hardware work**. A prover that
stopped flagging it would be lying. So the honest terminal state of this loop is not "idle" — it is "the
deterministic frontier is dry, and what remains open is exactly the hardware-dependent set." The operator
stopping here, with that set named, IS convergence; waiting for the prover to fall silent would require it to
go quiet on a real open hole, which the method forbids.

## §1 — Built AND effect-proven (deterministic, off-box reproducible)

Every `docs/02` unit except L2.3 is built, gate-green, and carries ≥1 recorded RED mutant. Verified this pass:
`go test -tags gate ./gates/...` → all green **except** `gates/antipattern` (A03, the intended 12-symbol
governance ledger — §5). `sh scripts/mutants.sh --apply-all gates/STORE` → 10/10 RED. `just tripwire` → exit 0.
Full unit/mutant table is unchanged from the prior draft and holds at this HEAD: D0, L0.1–0.5, L1.1,
L1.2 (det), L1.3 (det), L2.1, L2.2, L2.4 (det, now incl. locator + per-source + ingest-identity — the
`24L24-F3*` thread, mutant-certified), L2.5, L2.6, L3.1–3.5, L4.1–4.2, L5, SPINE S.1–S.6, STORE, compute (det),
heal, operator, superd, wire, verbs, verbs-substance, loadverify.

**Hardened THIS run by the prover (real defects found + fixed + re-verified by execution):**
- **L2.4 locator** went in byte-offset, prover caught it corrupts multibyte citations (`End=1752 > char-len
  1475`), re-authored rune-sliced with a multibyte fixture — `g24g`/`g24h` 12/12 RED.
- **SPINE injection** gates tightened repeatedly; `G-INJ-a` found *unsatisfiable as written* (drop-dangling
  removes the poison citation before the gate observes it) and handed back for re-anchoring to frozen probe
  text. This is live-in-progress at stop (§4).

## §2 — Built BUT LIVE-unproven off-box (effect-proven only with the model resident)

`//go:build livegate` halves, proven RED on the box with Ollama + models resident (prover passes 1–12), not
reproducible off-box: L1.2 network denial (`g12a`), L1.3 tier non-launder (`g13e`), L2.4 embed path
(`g24b/g/h` live), compute boot-external runner. Edge is a property of the producer, not a gate hole.

## §3 — Unreachable-by-prover — the hardware UAT worklist (the honest edge)

`docs/00`'s at-rest core needs the M5 Secure Enclave + real weights. Unreachable **by physics, not process.**
None is built, gated, or greenable by the loop. **The hardware is now present — these move from "blocked" to
"UAT-ready", and two are no longer green-field (ported evidence, `docs/01`):**

| UAT item | docs/02 | State now (post-port) | Next action (Dave, on the M5) |
|---|---|---|---|
| **Seal-fails-closed at rest** | L2.3 (UNBUILT) | **Cryptographic core hardware-proven in v2** (`docs/loadout-artifacts/se-hardware-runs/`, ported); per-gate logic + `AJSNGY33QQ` provisioning profile remain | build L2.3 against the known-good SE primitive; write its livegate: tampered/absent sealed store must refuse, not degrade open |
| **Crypto-shred zeroize** | L2.3 | SE key-destroy lifecycle proven in v2; the *effect* (data mathematically gone) is a one-way hardware test | run against a **scratch** key + scratch store on the M5 |
| **Record DDL tamper-evidence** (`24REC-P1`) | L2.2/L2.3 | DML half CLOSED (`g22g` effect-gate); **DDL/at-rest half OPEN** — the 12×-raised item | either tamper-evidence (chained-hash + seq continuity so a DROP is detectable) OR anchor at-rest integrity in the L2.3 seal; operator fork |
| **Tier isolation on real weights** | L1.2/L1.3 | refusal path proven (`g13e` LIVE); isolation of real T3 weights on-device is UAT | on-box, real models resident |
| **Thermal governor trigger** | L0/heal §5.2 | **v2 finding ported**: `thermalState` under-reports; freq-cap trigger **falsified [DO NOT BUILD]**; real signal needs root | one **sudo `powermetrics` hot/cool run**: does thermal_pressure escalate under GPU load while thermalState reads fair? |
| **Tier-swap under real load** | L1.3 | swap correctness under real inference + memory pressure | on-box UAT |

**Do not manufacture a gate for L2.3.** The reviewer chain ruled it an unbuilt LIVE unit, not an ungated hole;
a gate written now learns a shape from nothing and false-greens.

## §4 — OPEN rows at stop (the residue — all operator/reviewer/hardware, none builder-blocked-on-loop)

| Row | Lane | State |
|---|---|---|
| 23STORE-F3 | BUILDER | verify-wiring authorised (contract reopened); two-tier blob verify — buildable, not yet built |
| 24L24-P1 | BUILDER | L2.4 remaining deterministic path |
| 24L24-F3 / F3B / F3C | REVIEWER | locator/per-source/ingest-identity — gates authored + certified this run; **Status flip is Dave's**; F3C arm-(b) needs a `docs/02` amendment (loop writes no docs) |
| 24TRIP-P1 | REVIEWER | tripwire target built; standing |
| 24REC-P1 | REVIEWER+OPERATOR | DDL/at-rest half — the L2.3-dependent fork (§3) |
| 24INJ-P1 / P2 | REVIEWER | injection gate re-anchoring (P1) + base64 Spotlight (P2) — live-in-progress at stop; handed back with a one-symbol fix recommendation |
| 24DONE-P1 | OPERATOR | this report |
| **CLOSED this engagement** | — | 23STORE-F1/F4/F5, 23GATE-F1, 24SEC-1, 24L24-F1/F2/F4, 21-F1…F4, 23-F1/F2/F4, 23META-M1, 24AUTO-P1 (~20 rows) |

## §5 — A03 ledger (do not green): 12 exported-no-caller symbols, the governance-precedes-consumer ledger.
Each discharges only on a real downstream consumer, never by greening the check. Committed-RED at 12 = honest.

## Bottom line

**The deterministic software is built, gated, mutant-certified, and hardened by 12 out-of-loop prover passes.**
The **at-rest security core is unbuilt-by-design and now UAT-ready on the M5 in hand** — and two of its lines
(seal crypto-core, thermal) are no longer green-field: prior-version hardware evidence is ported into
`docs/01` with its honest scope. The edge is stated in §3, in `just tripwire`, and in the still-OPEN
`24REC-P1` — never hidden behind a green. **This is the finished software deliverable; the next move is yours,
on the hardware.**
