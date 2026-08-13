# PROVER PASS 146 (out-of-loop falsifier) — 2026-08-13

**HEAD** `25a3077167b85222afdedfdefc44bcf4f81285a9`
**Delta audited** `7f7d3578..25a30771` = exactly ONE commit, reviewer round 8 (`25a30771`, "gates: reviewer
pass (round 8)").
**Toolchain** go1.26.4 darwin/arm64, `just` present; full macOS toolchain on box (SIP `sandbox-exec`,
codesign identity present, screen LOCKED).
**Working copy** throwaway clone `/tmp/pXX` at HEAD, torn down. Live tree carries only this file + the
AUDIT-LOG entry (no OPEN-FINDINGS row — no new finding). `git status --porcelain` on the live repo EMPTY
before and after.
**All verdicts RUN.**

## Verdict: NO NEW OPEN FINDING.

This is a claim about the probe classes run this pass (below), not a certificate that the unit is sound.

## What the delta is

`25a30771` is **GATES-ONLY** — `git diff --stat 7f7d3578..HEAD -- ':!gates' ':!*.md'` is EMPTY. It gates my
own round-8 finding `24TRIP-P16` (the A03 frozen-ledger delta detector is camouflaged) with **two gate-first
RED gates, no fix, no mutants** (the reviewer correctly deferred the fix to a subsequent REVIEWER pass — both
fix halves live in gate files the builder may not touch: the census is `//go:build gate`
`gates/antipattern/antipattern_test.go`, the tripwire selection is the `justfile` + `gates/D0` declaredIndex).

- `gates/D0/g12_frozen_ledger_carried_test.go` — Property 1 (observability): the frozen-ledger delta detector
  must be a per-round tripwire, `-run`-selected out of the permanently-FAIL antipattern package.
- `gates/antipattern/g_a03_root_export_credited_test.go` — Property 2 (census correctness): the census must
  credit callers of root-`package superconductor` exports (the bare-`"superconductor"` import the
  `modPrefix="superconductor/"` slash prefix drops).

Since the delta is gates-only, §1 falsification reduces to: are these two gates RED-at-HEAD-for-the-right-
reason and greenable-by-the-intended-fix, with teeth that actually bite?

## §1 — the gates falsified by execution (RUN, right-reason / effect-vs-proxy)

**Underlying finding re-confirmed by RUN:** `go build ./cmd/scd` rc=0; the caller
`superconductor.ExtractIngestor(dir)` is at `cmd/scd/ingestor_bundle.go:24`; the def is at
`embedded_ingestor.go:37` (`package superconductor`); the census uses `const modPrefix = "superconductor/"`
(trailing slash) at `antipattern_test.go:88`, dropping the bare root import at `:127`. The finding holds.

### Census gate `TestA03RootExport_CreditsCrossPackageCaller` (Property 2)

- **RED at HEAD, right reason.** rc=1 with the `./ExtractIngestor` listed-dead message. It observes
  `a03DeadSet(t)`'s OWN OUTPUT (`dead["./ExtractIngestor"]`) — the census's product, not a grep/proxy. The
  anti-vacuity half PASSED at HEAD (only the RED half fired), so `UnsealDEK` is measured-dead as intended.
- **Greenable by the NARROW fix.** Simulated the fix the gate text prescribes (map bare `"superconductor"`
  import → dir `"."`, leaving the slash branch otherwise intact). Census gate → `ok`; and independently
  `TestA03Ledger_TheStandingSetIsFrozen` returned to GREEN (ledger 15→14) — confirming `ExtractIngestor` was a
  false positive that rode 33 commits. Reverted; tree clean.
- **Teeth by RUN — the escape-hatch fork is genuinely blocked.** Added `./ExtractIngestor` to `a03Ledger`
  (the wrong governance fork the finding warns of): `TestA03Ledger_TheStandingSetIsFrozen` went GREEN (the
  delta detector silenced) BUT `TestA03RootExport_CreditsCrossPackageCaller` **STAYED RED** — because it
  observes `a03DeadSet` (measured), not the ledger (declared). The wrong fork does not go green. Reverted.
- **Teeth by RUN — anti-vacuity blocks the blanket-credit shortcut.** Forced `a03DeadSet` to report nothing
  dead (`if false` in the dead-classification, the `23STORE-F4` "detector switched off" shape): the RED half
  passed (ExtractIngestor no longer dead) but the anti-vacuity half **RED** on `services/seal/UnsealDEK` no
  longer dead. A fix that turns the census off cannot green this gate. Reverted.

### Observability gate `TestG12_FrozenLedgerDeltaDetectorIsCarried` (Property 1)

- **RED at HEAD.** rc=1 at Half A (`t.Fatalf`) — the `tripwire` recipe makes NO observation of
  `TestA03Ledger_TheStandingSetIsFrozen` on `./gates/antipattern/`. Because Half A fatals, the Half B teeth
  (subprocess de-camouflage checks) do NOT execute at HEAD — so I verified them under the fix:
- **Greenable, and the runtime teeth genuinely execute + pass.** Added the analogous `obs --label
  "frozen-ledger-delta (A03)" --want 1 --run 'TestA03Ledger_TheStandingSetIsFrozen' --pkg ./gates/antipattern/`
  line (mirroring A04's selection out of the same FAIL package). g12 → `ok 1.506s` — the ~1.5s is Half B's
  three subprocess teeth actually running: (1) A04 selected-alone greens through the FAIL package; (2) the
  whole antipattern package is genuinely FAIL; (3) the observer script over the ledger selection tracks the
  ledger test's own verdict. Not a magic-string check — the `-run` de-camouflage mechanism is exercised.
  Reverted.

**The HOLE the reviewer disclosed is real and correctly routed.** The over-credit direction *specific to the
root package* (a broken fix crediting EVERY root export regardless of caller) is not gateable on this tree —
`ExtractIngestor` is the only root export and it HAS a caller, so there is no uncalled root export to plant and
`a03DeadSet` scans the real tree not a fixture. The anti-vacuity half catches a blanket-credit over the WHOLE
tree (proven above) but not one scoped to only the root package. The reviewer routed this to
verify-by-reading-the-narrow-fix at acceptance and recorded it in both the gate header and REVIEW-r116. I
concur — the residual is honestly disclosed, not buried.

**Conclusion:** both gate-first gates are RED-for-the-right-reason, greenable-by-fix, and teethed against both
the escape-hatch fork and the detector-off shortcut. The reviewer's gate-first pass is sound. Nothing to
falsify.

## §3 — TRIPWIRES, checked every pass (ALL reachable ones GREEN BY RUN)

| # | property | test | result |
|---|---|---|---|
| T1 | seal fails closed (SHIPPING persistent family) | `TestG_L23m_` ./gates/L2.3/ | **ok 0.400s** |
| T1 | seal custody fails closed | `TestG_L23j_` ./gates/L2.3/ | **ok 4.114s** |
| T1 | seal software-key refused (ephemeral half) | `TestG_L23a_SoftwareKeyRefused` | **PASS 0.01s** |
| T2 | sandbox denies network (enforcement, real HW) | `TestG12a_NetworkDeniedByEnforcement` (`-tags 'gate livegate'`) | **PASS 0.09s** |
| T3 | provenance never launders | `TestG12g_SandboxProvenanceIsComputedOnly` ./gates/L1.2/ | **ok 0.284s** |
| T4 | record append-only (surface) | `TestG22a_RecordIsAppendOnly` ./gates/L2.2/ | **ok 0.410s** |
| T4 | record append-only (EFFECT) | `TestG22g_RecordRefusesRawDML` ./gates/L2.2/ | **ok 0.286s** |
| T5 | no unauthenticated file read (traversal) | `TestGStoreI_TraversalTagFailsClosed` ./gates/STORE/ | **ok 0.297s** |

**This is the strongest tripwire state in many passes** — T2 net-denial LIVE, T3/T4/T5 LIVE, and T1's SHIPPING
persistent family (`24SEAL-P2`: the ephemeral twins are dead-code-eliminated from `cmd/scd`; the persistent
family is what the binary contains) proven fail-closed by RUN, plus the ephemeral software-key-refusal arm.

**UNREACHABLE-BY-PROVER (unchanged, standing §3 staleness):** the SE-ENTITLED ephemeral seal arms
`TestG_L23b/c/d` (SE round-trip / tamper-fails-closed / crypto-shred) still SKIP — the blocker is the SE
**entitlement** (keychain-access-group), not the screen lock (codesign works while locked; diagnosed pass 144).
Last genuine 4/4 SE-resident 2026-07-28 (`a508f00`), last live seal pass 138. The core tamper-fails-closed
tripwire has been unreachable for ~8 rounds — a load-bearing property no automated pass can see. **Stands
surfaced for Dave** (needs the box's binary signed WITH the SE entitlement, not merely an identity).

## §4b — intent self-check (docs/00 re-read FROM FILE)

Re-read `docs/00-PRODUCT.md` invariants from the file before judging. My working model of the five tripwires
matches verbatim: "fail-closed on mismatch" + "Crypto-shred zeroize / SE-held key" (T1), the air-gapped
compute jail (T2), "Provenance classes never launder" (T3, word-for-word), "append-only record" (T4, named in
the crypto-shred scope bullet), the operator/trust boundary (T5). **No prover self-drift.**

`24TRIP-P16` is intent-CONVERGENT, not drift: the frozen-ledger delta detector is the meta-tripwire that reds
when a tracked export silently loses its only production caller — the mechanism that guards the seal wiring
(`24WIRE-P1`) and the injection guard (`24INJ-P1`) against being silently un-called while the suite stays
green. Making it observable per-round serves docs/00's "the box that fails closed" and "injection defence
always on" directly, against exactly the green-suite-that-lies failure the prover exists for. Justification
chains to docs/00, not merely to another gate's CONTRACT. **No OPERATOR-lane drift row.**

## Probe classes run this pass (5)

1. **Gate right-reason / effect-vs-proxy** — confirmed the census gate observes `a03DeadSet`'s output, not a
   proxy; g12 Half A reads the recipe via `observedIndex`, Half B exercises the real observer script.
2. **Greenable-by-fix simulation** — applied the narrow census fix + the obs line; both gates green, ledger
   returns to 14; reverted, tree clean.
3. **Gate-teeth-by-RUN** — escape-hatch fork (ledger-add) leaves census RED; blanket-credit shortcut (`if
   false`) reds anti-vacuity; g12's runtime de-camouflage teeth execute and pass under the fix.
4. **Tripwire re-execution** — 8 tests across the 5 §3 properties, all reachable ones green by RUN.
5. **§4b intent self-check** — docs/00 re-read from file, tripwire model verified, unit traced to intent.

## NOT run (gaps visible, not hidden)

- No product probe — the delta is gates-only; no product code changed since pass round-8.
- No fresh probe of the census against OTHER root-package exports (only `ExtractIngestor` exists today; the
  gate grows as more are added — the reviewer noted this).
- No SE-ENTITLED seal round-trip (unreachable-by-prover; needs entitled signing).
- No fresh sandbox-escape, ingestion/corpus, or loopback-API traversal sweep beyond the T-tests above.

## For Dave

- The subsequent REVIEWER pass that lands the `24TRIP-P16` fix owes: the census fix (bare `"superconductor"`
  → dir `.`, NARROW), the `obs` line in the `tripwire` recipe, the matching `declaredIndex` entry in
  `gates/D0/g10` (G0.10 enforces recipe↔declaration), and the two certifying mutants the reviewer recorded
  (carrier-removal for g12; slash-only-prefix revert for the census). This is REVIEWER work end-to-end — the
  fix is in gate files, not builder territory.
- The §3 seal tamper-fails-closed tripwire remains unreachable-by-prover for ~8 rounds. This is itself the
  finding the prompt names: a load-bearing property no automated pass can see. Signing the box's binary WITH
  the SE entitlement would restore `TestG_L23b/c/d` to live coverage.
