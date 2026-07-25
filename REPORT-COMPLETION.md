# REPORT-COMPLETION — superConductor, honest-edge convergence

**HEAD:** `752a5fd` (`REVIEW(24INJ-P1 H-inj-b accept)`) · code frontier at `1504f33` (`BUILD(24INJ-P1 H-inj-b)`
— served verb path screens+frames the corpus, plus the 2nd-shape `fixture-poison-2` chunk).
**Written by:** the builder loop, at true three-role convergence — frontier DRY, prover idle (last builder-
actionable finding 24INJ-P1 / H-inj-b discharged and mutant-certified), reviewer's last word
`REVIEW-24INJ-P1-Hinjb-accept.md` (G-INJ-a `--apply-all` **4/4 RED**). **Refreshed from the `d8b68ff` state**
— H-inj-b landed (2nd disjoint-signal probe + owed `screen-hardcoded-to-poison-1` mutant certified), so the
gate now certifies the screen bites on attack **shape**, not a hardcoded id; corrections folded in below
(§1, §4).
**Mandate:** `OPEN-FINDINGS.md` 24DONE-P1 — *the loop's last act is an honest-edge completion report; the
UAT worklist is its final section, not a hidden gap.* This is that report. **It does not declare the product
finished** — it states exactly what is proven, what is proven only on the box, and what physics puts beyond the
prover.

## What I measured this pass (verbatim commands)

```
go build -tags gate ./...                         → exit 0 (compile sweep clean)
go test -tags gate ./gates/antipattern/           → FAIL, 10 exported-no-caller (Screen/Spotlight discharged; §5)
just tripwire                                     → exit 0; deterministic subset GREEN; LIVE/unbuilt flagged
git diff --name-only | grep -v '^gates/'          → empty (product tree clean)
grep VerifyArtefact / guard. (non-test)           → both WIRED (verbs_prod.go:63, verbs.go:274,279)
git status (tracked)                              → clean (untracked = memory/, prior REPORTs, drive logs)
```

Every gate package carries recorded mutants (only `antipattern` does not — it is the meta-ledger, not a unit).
No product code, no gate, and no mutant was written or weakened this pass; there was no buildable lane to take.

---

## §1 — Built AND effect-proven (deterministic, off-box reproducible)

Gate green **+** at least one recorded mutant proven RED. These stand without a network or a model download and
reproduce on any box. `docs/02` unit → gate package → recorded-mutant count.

| Unit (`docs/02`) | Gate pkg | Mutants | Notes |
|---|---|---|---|
| D0 skeleton | `gates/D0` | 10 | |
| L0.1–L0.5 appliance | `gates/L0/l01…l05` | 3·3·2·4·4 | independent track; ships via launchd (`21-F1`) |
| L1.1 router | `gates/L1.1` | 9 | |
| L1.2 sandbox (deterministic half) | `gates/L1.2` | 8 | Seatbelt jail; kill-latency `g12i` 8/8 |
| L1.3 serving (deterministic half) | `gates/L1.3` | 4 | |
| L2.1 envelope | `gates/L2.1` | 8 | |
| L2.2 store (append-only, DML half) | `gates/L2.2` | 9 | `g22g` raw-DML refusal EFFECT-certified |
| L2.4 ingestion (deterministic path) | `gates/L2.4` | 12 | `g24b/f/g/h` — provenance, locator, per-source, ingest identity |
| L2.5 | `gates/L2.5` | 5 | |
| L2.6 | `gates/L2.6` | 4 | |
| L3.1–L3.5 agent | `gates/L3/l31…l35` | 4·6·4·4·4 | thin loop, registry, ANSWER, REPORT-bait, salience |
| L4.1–L4.2 plugin | `gates/L4/l41…l42` | 4·8 | |
| L5 presentation | `gates/L5` | 5 | |
| SPINE S.1 injection | `gates/SPINE/s1` | 5 | tags travel + re-checked at assembly |
| SPINE S.2 grounding | `gates/SPINE/s2` | 5 | per-claim; empty-known ≠ wildcard |
| SPINE S.3 provenance classes | `gates/SPINE/s3` | 4 | no class launders into another |
| SPINE S.4 operator auth | `gates/SPINE/s4` | 4 | signature bound to *what was authorised* |
| SPINE S.5 op-access mode | `gates/SPINE/s5` | 3 | toggles content refusals ONLY |
| SPINE S.6 eval harness | `gates/SPINE/s6` | 3 | prompts versioned in `api/prompts/` |
| STORE (model store) | `gates/STORE` | 10 | traversal fail-closed, pin-identity distinct types |
| compute (deterministic half) | `gates/compute` | 5 | |
| heal | `gates/heal` | 6 | |
| operator | `gates/operator` | 4 | |
| superd | `gates/superd` | 5 | ships via launchd KeepAlive |
| wire | `gates/wire` | 6 | |
| verbs / verbs-substance | `gates/verbs` · `gates/verbs-substance` | 3 · 8 | prompt_version from served prompt |
| verb-injection (24INJ-P1 + H-inj-b) | `gates/verb-injection` | 4 | tainted corpus chunk not laundered as a grounded citation on the WIRED `/v1/ask` path; `screen-not-called`/`blanket-taint`/`invert-verdict`/`screen-hardcoded-to-poison-1` 4/4 RED — the 4th certifies the screen bites on attack SHAPE (disjoint poison-2 signals) not a hardcoded id |
| loadverify | `gates/loadverify` | 3 | |

**Standing tripwire** (`just tripwire`, `24TRIP-P1`): 3 deterministic mutant-backed tripwires re-fire every
round (gstorei / g22a / g12g), plus 3 LIVE rows printed as `unreachable-per-round`. Exit 0 this pass.

---

## §2 — Built BUT LIVE-unproven off-box (effect-proven only with the model resident)

These gates carry a `//go:build livegate` half. Their **effect** was proven RED on the box when Ollama +
`nomic-embed-text` / the serving models are resident (reviewer passes, prover passes 1–8), but they are **not
deterministically reproducible off-box** — they need the real producer (local model server), so they cannot be
part of a portable green.

| Lane | Gate pkg | LIVE property | Proven on box |
|---|---|---|---|
| L1.2 network denial | `gates/L1.2` | `g12a` — sandboxed process is denied network by enforcement | YES (RED live) |
| L1.3 tier non-launder | `gates/L1.3` | `g13e` — an MLX-labelled swap is still refused across tiers | YES (RED live) |
| L2.4 ingestion embed | `gates/L2.4` | `g24b/g/h` under `-tags 'gate livegate'` — injection tag travels, locator/per-source recover real text through the live embed path | YES (RED live) |
| compute | `gates/compute` | boot-external runner (needs `-count=1`; cache-blind) | YES |

**Edge:** off a box with the models resident these lanes cannot be exercised. That is a property of the
producer, not a hole in the gate — the deterministic siblings above cover the shape; the LIVE half proves the
field-real effect.

---

## §3 — Unreachable-by-prover — the hardware UAT worklist (final section, not a hidden gap)

`docs/00`'s core at-rest guarantees require the **M5 Secure Enclave** and real weights. They are unreachable by
the prover **by physics, not process**. Forcing convergence past them would make GREEN camouflage for an
unproven seal — the exact `docs/00` §3 failure (`never-fired` must be visible truth) the method forbids. **None
of these is built; none is gated; none may be greened by the loop.**

| UAT item | `docs/02` | Why the loop cannot prove it | Standing evidence |
|---|---|---|---|
| **Seal-fails-closed at rest** | L2.3 (UNBUILT — no `gates/L2.3/`) | needs SE-held key; "even raw SQL cannot edit the record" was **MEASURED FALSE** by the prover via DDL `DROP TRIGGER/TABLE` (pass 1, `cf713b8`) — `Open()` silently recreates an empty store | prover pass-1 chain; `just tripwire` prints `seal-fails-closed → L2.3 (UNBUILT LIVE/SE) — no gate exists yet` |
| **Crypto-shred zeroize** | L2.3 / operator §6 | destroying the SE key material is a hardware effect; a gate can only assert the call, not the physics | operator auth gated (S.4) but zeroize *effect* is UAT |
| **Tier isolation on real weights** | L1.2/L1.3 | deterministic + LIVE gates prove the *refusal path*; isolation of actual T3 weights on the real device is UAT | `g13e` LIVE RED covers the label-swap refusal |
| **Thermal / sustained-load behaviour** | L0 appliance | physical thermal envelope of the appliance | — |
| **Tier-swap on real weights under load** | L1.3 serving | swap correctness under real inference load + memory pressure | — |

**Do not manufacture a gate for L2.3.** The reviewer chain already ruled (`frontier-dry-reviewer-reverify-c7f5691`)
that L2.3 sealed-at-rest is an **unbuilt LIVE unit, not an ungated hole** — a gate written now would learn a
shape from nothing and give a false green.

---

## §4 — Every OPEN / HELD row and its reason (from `OPEN-FINDINGS.md`)

The loop has discharged everything **deterministically buildable** by execution; the residue below is either
operator-owned Status, an operator/hardware fork, or process scaffolding. **The loop writes no `docs/`, sets no
Status — those are Dave's.**

| Row | Lane | State at convergence |
|---|---|---|
| **24L24-F3** | REVIEWER | **Discharged by execution** — `g24g` authored + green (locator + ingest identity). Status flip → CLOSED awaits Dave. |
| **24L24-F3B** | REVIEWER | **Discharged** — `g24g` re-authored rune-sliced, multibyte fixture, 8/8 RED (`5fb2afb`). Storage was right, gate was wrong; fixed. Status → Dave. |
| **24L24-F3C** | REVIEWER | **Discharged** — per-source locator built, `g24h` mutant-certified 12/12 (`d86b83c` / accept `243a1a3`). **arm (b)** (locator scoped to `DocID` alone) needs Dave to amend `docs/02` L2.4; the loop writes no docs → recorded, not acted on. Status → Dave. |
| **24REC-P1** | REVIEWER + OPERATOR | **DML half CLOSED** by `g22g` (raw-DML refusal, EFFECT, mutant-certified, wired into `just tripwire`). **DDL/at-rest half STAYS OPEN** — an operator fork tied to L2.3 SE sequencing; not foreclosed either way. |
| **24INJ-P1** | REVIEWER | **Discharged + mutant-certified, incl. H-inj-b** — injection defence wired onto the served `/v1/ask` path (`7326a3e`); `gates/verb-injection` G-INJ-a GREEN, `--apply-all` now **4/4 RED** (H-inj-b accept `752a5fd`). Falsifies the old §5 burial of guard as "consumer downstream": the consumer ships and now calls the guard. **H-inj-b DONE** — the 2nd `fixture-poison-2` probe (disjoint jailbreak/sysprompt signals vs poison-1's override/exfil) + the owed `screen-hardcoded-to-poison-1` mutant, so the gate certifies the screen bites on attack SHAPE not a hardcoded id. Status flip → Dave. |
| **24INJ-P2** | REVIEWER | **OPEN — runtime honest-edge item, NOT a hidden gap.** Clause-(b) `Spotlight` base64-encodes the corpus and nothing `Unspotlight`s before the model → a LIVE model gets gibberish (strong model mis-decodes a fact yet stamps it `measured`; `docs/00` §27). Surfaces as the last guard A03 row (§5). Blocked on the operator's transcript-reflecting `//go:build gate` model surface (H-inj-a) — no deterministic gate can observe round-trip fidelity; the reviewer will not invent that surface. A co-equal-invariant tension (§43 injection-on vs §27 grounded-never-fabricated), not `§4b` drift. |
| **24AUTO-P1** | OPERATOR (process) | The out-of-loop auditor (prover) is a standing role invoked via `drive.sh`, not builder-buildable. Scaffolding decision is Dave's. |
| **24DONE-P1** | OPERATOR (standing) | **This report.** |
| 23STORE-F1 · 24L24-F1 · 24L24-F2 · 24L24-F4 · 24SEC-1 · 23STORE-F3/F4/F5 · 23GATE-F1 · 21-F1…F4 · 23-F1/F2/F4 · … | — | **CLOSED** (17 rows). See `OPEN-FINDINGS.md`. |

---

## §5 — The A03 ledger (do not green it)

`gates/antipattern` is RED with **exactly 10** exported symbols that have no production caller (down from 12 —
the 24INJ-P1 fix `7326a3e` gave `services/guard.Screen` and `.Spotlight` real callers at
`cmd/scd/verbs.go:274,279`, discharging both by the *correct* mechanism, a production consumer):

```
api/grounding.Validate · api/grounding.CanCiteAs · api/prompts.Names · core/updater.NewSlotManager
services/agent.NewTool · services/agent.Rank · services/guard.Unspotlight
services/operator.NewShell · services/plugin.Load · services/plugin.NewManifest
```

This is the **intended governance-precedes-consumer ledger** (`a03-red-is-expected-ledger`). Each row discharges
**only on a real production caller** landing in a later consumer unit — never by greening the check. Most are
SPINE/L3 capability surfaces whose production consumer is downstream presentation/agent wiring. Committed-RED at
10 is the honest state, not a defect.

**One row is NOT governance-precedes-consumer — it is a live finding.** `services/guard.Unspotlight` has no
caller because `Spotlight` base64-encodes the corpus into the model task and **nothing decodes it before the
model** — this is **24INJ-P2** (prover pass 10) seen structurally: the clause-(b) frame is not
readability-preserving. It discharges by a *fix* (readable data-frame, or a decode step + LIVE-tier validation),
not by a future consumer. See §4 and `REPORT-24INJ-P1-Hinjb-handback.md` §4.

---

## §6 — What the loop did NOT do, and why (the discipline that keeps green sufficient)

- **Started no ungated unit.** Every `gates/<unit>/` is built and green; L2.3 is deliberately unbuilt (§3). §2
  of the builder pass forbids building ahead of a gate.
- **Greened no A03 row and flipped no Status.** Those are production-caller (future consumer) and operator acts.
- **Manufactured no L2.3 seal gate.** Absence is the only honest representation of absence — a stub is a lie
  with a timestamp.
- **Wrote no `docs/`.** arm (b) of 24L24-F3C and the 24REC-P1 DDL fork are recorded for Dave, not acted on.
- **Built H-inj-b's fixture row only AFTER its gate was frozen — never ahead of it.** The 2nd-probe fixture
  chunk is builder work, but the poison-2 reject half that observes it is frozen-gate authorship the reviewer
  landed **first** (`83688f2`, else the gate learns its anchor from my fixture — §2's disease). The builder
  handed the gate-first half back, the reviewer froze it, then the builder supplied the chunk (`1504f33`) and
  the reviewer certified the owed mutant at acceptance (`752a5fd`). The ordering held.

## Bottom line

The **deterministic software is built, gated, mutant-certified, and prover-idle** — a DRY frontier, now
including injection defence wired onto the served verb path (`gates/verb-injection`, 24INJ-P1). The honest
edge has **two** parts, both stated, neither hidden behind a green:

1. **At-rest hardware edge** (§3): the security core — seal-fails-closed, crypto-shred zeroize, tier isolation
   on real weights — is unbuilt-by-design and awaits UAT on the M5 Secure Enclave; visible in §3, the
   `just tripwire` `unreachable-per-round` rows, and the still-OPEN 24REC-P1 DDL half.
2. **Runtime grounding-fidelity edge** (§4, §5): **24INJ-P2** — the clause-(b) `Spotlight` base64 frame is not
   readability-preserving, so a LIVE model can mis-decode a grounded fact. It is `OPEN · REVIEWER`, surfaced
   structurally as the lone live A03 row (`guard.Unspotlight`, no caller), blocked on the operator's
   transcript-reflecting gate-model surface — not a "not-yet-built consumer," a fix owed at a co-equal-invariant
   tension.

This is the finished *software* deliverable with an honest edge — and the earlier report's burial of the
injection guard as "consumer downstream" (falsified by prover pass 9) is corrected: the guard is wired, its
one remaining gap (decode fidelity) is named here, not hidden.
