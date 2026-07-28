# PROVER pass 14 — out-of-loop falsifier — HEAD `0b31ce6` (2026-07-28)

**Toolchain: Go 1.26.4 + just + Ollama UP + real Secure Enclave (Apple Development identity present).
Verdicts RUN, not READ.** Work done in the disposable copy `/tmp/proverN`; the live tree carries only this
appended finding. Live operator appliance (`scd` pid 17989) left untouched.

Delta since PROVER pass 13 (`417ace0`) = 4 commits: `8c7153c` (my pass-13 commit), `a5f9893`
(gates/superd-deploy acceptance mutant pass, 6/6 RED), `a324a30` (run.sh A04 fake-control fix), `0b31ce6`
(REPORT-A04-runsh, docs). Two newly-accepted changes to falsify under §1; the mandatory §3 tripwire sweep;
and the full §4b tier-drift intent pass that pass 13 explicitly cued ("worth running next given 41 commits").

---

## §4b self-check FIRST (the drift most worth catching is my own)

Re-read `docs/00-PRODUCT.md` from the file, whole, before judging any unit. My compressed intent —
air-gapped single-MacBook NATSEC appliance; three trustworthy verbs (ANSWER/REPORT/COMPUTE); provenance
never launders; grounding structural; **injection defence always-on for external data, NOT the operator's
query** (§3 + the 2026-07-27 change-log ratification); op-access lifts content-refusal/redaction **only**;
passive crypto-shred under one SE key; bounded rollback-only self-heal, no free-form shell; the system reports
its own truth (`never-fired` is a runtime state); **no terminal, ever** — matches the file. **No prover
self-drift detected this pass.**

---

## §1 — the two newly-accepted changes: BOTH FALSIFIED → SOUND, no new §1 finding

### 1a. `gates/superd-deploy` 6/6 mutants (Q1/L0.5 slot-swap) — SOUND

Baseline GREEN by execution (`go test -tags gate -count=1 ./gates/superd-deploy/` → `ok 5.679s`).
`bash scripts/mutants.sh --apply-all gates/superd-deploy` → **6/6 RED** (a-never-swaps, a-slotswap-not-
allowlisted, b-swaps-regardless-of-health, c-fresh-manager-per-deploy, d-escalation-ignored,
e-deploy-shadows-liveness). Teeth confirmed independently, not trusted from the report.

**Re-proved the reviewer's own finding F1 by execution (proxy-vs-effect is the prover's specialty).** The
acceptance review (`REVIEW-Q1-L0.5-deploy-accept.md` §1) honestly self-reports that G-DEPLOY-a's "through the
allow-listed broker" firing is a **PROXY, not an effect**. I wrote the free-form broker-bypass mutant myself —
`swapErr := d.broker.Execute(ctx, slotSwap)` → `swapErr := d.deploy()` (route around the broker) — against
the working-tree build (this gate `go build`s `./cmd/superd` from the tree, no HEAD clone, so an uncommitted
edit is observed) and ran `TestGDeployA`: **STAYED GREEN** (`ok 0.886s`). Structural cause read straight from
`cmd/superd/main.go:390-394`: the `slot-swap` firing is written **by the daemon on `swapErr == nil`**, not
derived from broker execution; `slotSwap` is a compile-time-constant, unconditionally allow-listed id, so
`broker.Execute(slotSwap)` and a direct `deploy()` are behaviourally identical on every path the gate can see.
The reviewer's self-report is **honest and complete**: latent dead-wire (docs/01 §5.4 second-line-of-defence
provably absent-if-refactored, but no runtime path makes it observable), routed to prover/operator, no gate
assertion changed, unit not blocked (all five effects + the allow-list *dependency* have certified mutants).
**Confirmed, not a new finding** — the loop surfaced it.

### 1b. `scripts/run.sh` A04 fake-control fix — SOUND, genuine fix

`git show a324a30`: `resident="$(ollama ls 2>/dev/null || true)"` → `resident="$(ollama ls 2>/dev/null)"`.
Teeth checked by execution: with `|| true` restored, `go test -tags gate -run A04 ./gates/antipattern/` →
**FAIL** (`docs/03-METHOD.md: no fake controls, no || true`); without it → **ok**. Genuine control, genuine
fix. (But its *observability* is a finding — see §NEW below.)

---

## §3 — TRIPWIRES (mandatory every pass, by execution)

| tripwire | this pass | evidence |
|---|---|---|
| **seal fails closed** | **PROVEN GREEN on real SE** | Built + `codesign --sign`ed the L2.3 test binary with the on-box Apple Development identity; `TestG_L23c_TamperFailsClosed` → **PASS: tampered sealed blob REFUSED (fail closed, no degrade-to-open)**. (G-L23h served-at-rest SKIPPED — fixture path resolves off-cwd when run as a prebuilt signed binary; the *property* G-L23h proves was proven pass 13, 94KB ciphertext at rest.) |
| **sandbox denies network** | GREEN (enforcement) | `TestG12a_NetworkDeniedByEnforcement` (`-tags 'gate livegate'`) → `ok 0.368s`. |
| **no unauthenticated file read on loopback API** | GREEN | `TestGStoreI_TraversalTagFailsClosed` GREEN. **Extended the probe to the newest surface** (pass 13 deferred it): the three `/v1/provision/*` routes are ALL `s.product`-gated (app token, docs/00 2026-07-27 ratification), and none derives an *unconfined* filesystem path from request input — ingest writes `filepath.Join(configDir,"corpus.db")` and passes `req.CorpusDir` as **argv** to `/bin/bash ingest.sh` (no shell interpolation → no injection; the dir is the authenticated operator's intended arbitrary corpus root); refresh writes the server-config `loadoutPath`; dark is a no-op 200. **Cleared** — no request→path traversal beyond authenticated operator intent. The only unauthenticated route is `/v1/status` (`withWireVersion`, no file-path surface). |
| **record append-only** | GREEN + teeth | deterministic subset (`g22a`/`g22g`/`g-l22h`) GREEN; tooth: disturbing the append-only triggers reds `TestG22g`, revert → GREEN. The prior HIGH 24REC-P2 (wipe/tail-truncate verifies clean) remains CLOSED by the out-of-table anchor (pass 13). |
| **provenance never launders** | deterministic GREEN; tier-LIVE **unreachable this pass** | `TestG12g_SandboxProvenanceIsComputedOnly` GREEN. LIVE tier half `g13e` does `ollama cp`/`ollama rm` against the SHARED model store the live appliance (pid 17989) serves from; pass 13 declined for the same reason — **UNREACHABLE-by-prover this pass (would perturb the operator's live appliance)**. Last genuinely proven GREEN passes 8 & 12. |

Deterministic tripwire subset + seal canary/orphan-sweep all GREEN (`go test` exit 0).

---

## §NEW FINDING — 24TRIP-P2 (MED, REVIEWER lane): the fake-control gate has NO per-round observer

**Where:** `justfile` `tripwire` recipe (`-run` subset) + `gates/antipattern` package structure.

**Property claimed:** the antipattern gate (`TestA04_NoFakeControls`, and by identical structure `A05`) is the
project's own green-lie detector — docs/04's `|| true`/fake-control/stub-with-a-timestamp class. The whole
method rests on "a red gate is a hard stop"; a fake control that hides a real failure is the failure mode the
gate exists to catch.

**Effect measured (MEASURED, on the box):** that gate has **no standing per-round observer**, for two
compounding reasons proven by execution:

1. **Masked in every full sweep.** `go test -tags gate -count=1 ./gates/antipattern/` (no `-run`) →
   **FAIL** — permanently, from the **A03 governance-precedes-consumer ledger** (dead-wire seal-family symbols
   `NewSealedStore`, `UnsealDEK`, … flagged "wire it or delete it"). So in any `just gates` / `go test ./...`
   run, `gates/antipattern` **always** reports `FAIL` regardless of A04/A05: a green A04 and a red A04 both
   render as `FAIL antipattern`. The package verdict cannot distinguish them.
2. **Absent from the tripwire subset.** The `just tripwire` deterministic `-run` list is
   `TestGStoreI_…|TestG22a_…|TestG22g_…|TestG_L22h_|TestG12g_…|TestG24i_…` (+ seal canary). It **does not name
   `TestA04`/`TestA05`.** So the per-round standing check is blind to a fake-control regression too.

**Demonstrated, not argued:** the `|| true` fake-control at `scripts/run.sh:71` was introduced at `867a6ea`
(2026-07-27 21:01) and **survived 9 commits** (`git rev-list --count 867a6ea..a324a30` = 9) until `a324a30`
fixed it — caught only by an **out-of-loop frontier-DRY pass**, never by a per-round gate. The green-lie
detector regressed silently for a day. (`REVIEW-frontier-dry-executed` had earlier recorded A04 PASS, so this
was a genuine regression, not a never-passing gate.)

**Why the gate + its mutant miss it (docs/06 §0):** the A04 gate itself is **sound** — I proved its teeth
(§1b). The defect is not in the gate's logic; it is that the gate's verdict is **structurally unobservable
per-round** — masked by its own package's permanent A03-red and omitted from the tripwire subset. This is the
**23META-M1 shape** (a finding written where no standing role reads it) applied to a gate: a load-bearing
check with no receptacle. No mutant can catch "the verdict is never looked at," because a mutant tests the
gate's logic, not whether anyone observes the gate.

**Reachability / blast radius:** every script the antipattern gate guards — `run.sh`, `drive.sh`,
`provision-loadout.sh`, `ingest.sh`, `run-stop.sh`. A `|| true`, `... || echo ok`, `2>/dev/null` swallow, or
any fake control introduced in any of them reds A04, but that red is invisible in a full sweep and absent from
the tripwire → it ships. This specific `ollama ls || true` instance was *functionally* inert (`run.sh` uses
`set -uo pipefail`, no `set -e`, and the next `grep -q … || die` still fired) — but the NEXT fake control may
sit on a load-bearing line, and nothing per-round would see it. The generality is the point: **A03 masks not
just A04 but ANY antipattern regression** the moment it lands in the same package.

**Shape of the fix (a property for the reviewer to gate, not code):** give the fake-control check a standing
per-round observer. Either
- **(a)** add `TestA04_NoFakeControls`/`TestA05` to the `just tripwire` deterministic `-run` subset, so a
  fake-control regression reds the per-round tripwire independent of the A03-red package; **or**
- **(b)** split the A03 governance-ledger dead-wire assertions out of `gates/antipattern` into their own
  package (e.g. `gates/a03-ledger`), so `gates/antipattern`'s package verdict reflects only LIVE antipatterns
  and goes RED exactly when one regresses — restoring the full-sweep signal and removing the general masking.
  (b) is the stronger fix: it also un-masks every future antipattern, not just A04/A05.

This makes durable what previously lived only in a builder memory + `REPORT-A04-runsh.md` ("HOLE→reviewer: add
TestA04/A05 to tripwire subset") — which the reviewer, who reads `OPEN-FINDINGS.md` and not memory/reports
(23META-M1), would not otherwise pick up.

---

## §4b — the intent / tier-drift pass (cued by pass 13): NO DRIFT

Ran the structural tell from `PROMPT-PROVE.md` §4b — "a unit whose CONTRACT cites another unit's CONTRACT,
never docs/00, is justified by scaffolding" — mechanically across all 28 `gates/*/CONTRACT.md`:

- **Every contract anchors to a frozen doc.** 12 cite `docs/00` directly (L0, L2.1, L2.3, L2.4, L3, L5,
  SPINE, compute, verb-injection, verbs-substance, worthalook); the rest cite `docs/01`/`docs/02` (the frozen
  architecture/deliverables, themselves subordinate to and tracing up to `docs/00`).
- **Only `gates/verbs` cites no docs/00|01|02** — but it anchors heavily to `docs/07` (the app-API spec,
  itself operator-ratified) + docs/03/06. **Not scaffolding-only; not a drift candidate.**
- **Recent changelog growth** — L2.3 seal (5 rows), verb-injection (4), superd-deploy (2), L2.2 record (2),
  worthalook (1), guard-output (new section) — is the recent-work batch, and each traces to a `docs/00` §3
  invariant: crypto-shred/sealed-at-rest, injection-always-on, bounded self-heal (A/B slot rollback),
  append-only record. **Corrections toward intent, not capability accretion** (§4b's healthy-vs-drifting tell).

Spot-checked the loop's convergence plan (`BUILD-QUEUE.md`): operator-authored (Dave), **subordinate to the
frozen docs**, with named operator-ratified deferrals (L2.5, L5, asr, OCR/Whisper, L4, Docling-as-LIVE). Q1 is
done; only Q2 (online store/loadout reopen) remains, then the loop STOPS and Track B (L5/packaging/hardware
day) is human-led. Q2 traces to `docs/00` §110's UAT flow (provision → go dark → ask, no visible restart) +
§3 truth-telling ("ingest succeeded" must not mean "true later"). **Anchored; not a drift candidate.** No
OPERATOR-lane intent question this pass.

---

## Standing / carried

- **24REDACT-P2** (pass 13, MED/latent-HIGH, REVIEWER) — token-pre-stream content-block leak: re-confirmed
  UNCHANGED/OPEN by inspection (`verbs.go` streaming order byte-identical since 417ace0). Still the top
  reviewer frontier item.
- **24REC-P2 / 24SEAL-P1 / 24WIRE-P1** — CLOSED by execution as of pass 13 (anchor + wired seal + SE custody);
  re-confirmed via this pass's seal + record tripwires.
- **24INJ-P2, 24DONE-P1** — stand, awaiting Dave.
- **tier-launder LIVE (g13e)** — UNREACHABLE-by-prover while the operator appliance is up (last proven 8 & 12).

## Probe classes run this pass (guard on my own blind spot, §2)
proxy-vs-effect re-falsification (G-DEPLOY-a broker bypass); mutant-teeth re-execution (superd-deploy 6/6, A04
restore); seal fail-closed on real SE (signed binary); sandbox network-denial; request→path-traversal on the
NEW provision surface (argv/shell + auth-boundary trace); record append-only trigger tooth; observability /
receptacle analysis (the A04-masking finding — a class I had not run before: "is this gate ever looked at
per-round?"); §4b mechanical CONTRACT-anchoring map + changelog-trajectory + convergence-plan trace; §4b prover
self-drift check against docs/00.

## NOT run / honest edges
- tier-launder LIVE (g13e) — declined to protect the live appliance.
- G-L23h served-store-at-rest — fixture-path artifact under the signed prebuilt binary (property proven pass 13).
- thermal (L0.6), real-bad-deploy slot swap, launchd crash-loop — LIVE hardware-day, unreachable-by-prover.
