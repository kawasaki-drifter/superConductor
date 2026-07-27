# BUILD-QUEUE — Track A work for the unmanned loop (post-ratification, 2026-07-27)

**Rewritten 2026-07-27 (operator-authorised, Dave).** The previous queue predated the app-API build and was
STALE — it listed Phases 1–3 as pending when they were BUILT (see `SCOPE-VERIFIED-2026-07-27.md`), and it had
**no reader**: no prompt, `drive.sh`, or `justfile` referenced it, which is why it rotted unnoticed. It now has
one: `PROMPT-BUILD.md` §2 consults this file, and its NOT-QUEUED list is **load-bearing** — the builder's
fallback rule ("next un-built `docs/02` unit with a `gates/` directory") would otherwise resurrect units the
operator has deferred, because deferred units (L2.5, L5) still have gate directories.

**Authority.** Subordinate to `docs/00-PRODUCT.md` and `docs/02-DELIVERABLES.md`. The deferrals below are not
this file's decisions — they are operator-ratified change-log entries (`docs/00` §6 + `docs/02` §5,
2026-07-27, commit d29016b); this file only reflects them. If this file and the frozen docs disagree, the
docs win and this file is the bug.

**Method order unchanged (`docs/03`).** For each queued unit: reviewer authors the gate FIRST, builder builds
to green, mutant pass accepts. A unit is not started until its gate exists and is RED.

---

## QUEUED — in order

### Q1 — L0.5 slot-swap remediation wired into superd (the last dead self-heal seam)

`updater.NewSlotManager` is built + unit-gated but A03-dead: superd's repair broker carries
`[Restart, ThermalGovern]` and no blue/green deploy playbook, so update-by-redeploy with health-gated
auto-revert exists as a component and not as a remediation. **Property to gate (reviewer-first, appliance
rule `docs/02` §4.1 — a REAL injected fault):** a deploy of an unhealthy build is detected by the health
check and AUTO-REVERTS to the previous slot; a healthy deploy switches atomically; the swap is a broker
playbook (schema enum, allow-listed) selected by classification — never free-form. Also close the recorded
superd HOLE (Live→CanaryOK wired by composition, not end-to-end verified) inside the same gate. Discharges
the `NewSlotManager` A03 row. LIVE half (real bad deploy on the box) lands on the hardware day; the
deterministic half (broker selects slot-swap, revert logic, oscillation escalates) is loop work now.

### Q2 — Online store/loadout reopen (staged provisioning takes effect without restart)

Today `/v1/provision/ingest` stages a corpus that goes live at NEXT BOOT, and `/v1/provision/refresh`
swaps the loadout manifest that the router reads at next process start — recorded as "STILL UNBUILT
(separate)" in `24PROV-P1`. **Property to gate (reviewer-first):** after a successful ingest/refresh, a
token-gated reopen (or the completion of the provision call itself — reviewer decides the wire shape from
`docs/07`, not by invention) atomically swaps the SERVED store/loadout: in-flight requests complete against
the old snapshot, new requests see the new one, a failed reopen leaves the old serving state byte-intact
(fail-closed, no half-swap), and a SEALED mission reopens SEALED (G-L23h must stay green through a reopen —
the seal survives the swap or the swap refuses). This is the last piece of the provision surface's
truthfulness: "ingest succeeded" currently means "will be true later," which is a `docs/04` timestamp-lie
shape at the operational level.

**After Q1 + Q2:** Track A is converged. The loop's exit state is `just gates` green, A03 at its floor
(only governance-precedes-consumer rows remain, each named), tripwires green, and a refreshed
`REPORT-COMPLETION.md`. Then the loop stops — everything else on the project is NOT loop work.

---

## NOT QUEUED — do not build, even where a `gates/` directory exists

| Item | Why not | Authority |
|---|---|---|
| **L2.5 dense retrieval + cross-encoder rerank** | Deferred; BM25+RRF serves. Revival is MEASURED (G-S6d/e inadequacy on a real corpus), adjudicated by the operator — not by a builder noticing the funnel is "incomplete." | `docs/02` §5 2026-07-27 |
| **L5 (all units) + the app bundle / packaging** | Track B: human-led sessions, not the unmanned loop. The loop's gate discipline transfers to L5 only at the wire seam; UI acceptance is operator judgment. Do not scaffold SwiftUI, do not touch `v3/` or `app/`. | `docs/00` §6 2026-07-27 (vehicle + 1.0 set) |
| **`asr` / push-to-talk** | Deferred, capability stays unprovisioned. Revival: first hands-busy operator need. | `docs/02` §5 2026-07-27 |
| **OCR-of-scans + Whisper ingestion** | Deferred. Revival: first corpus containing scans or audio. (Docling PDF is IN 1.0 but LIVE-laned — hardware session, not loop.) | `docs/02` §5 2026-07-27 |
| **L4 plugin-loader wiring** | Blocked on substance the core does not own (no pack exists); wiring now hits G-L4.1c by design. Revival: the first domain pack. | `24PLUG-P1`, `docs/02` §D-L4 |
| **SE-custody packaging of scd** | Part of the bundle (Track B). The crypto + provision integration are proven; only Xcode-target/entitlements packaging remains, which is bundle work. | `24WIRE-P1` Part 2 residual |
| **Anything touching `docs/00`, `docs/01`, `docs/02` body prose** | Immutable; operator-only. Park-and-log per `PROMPT-BUILD.md` §0. | `docs/00` header |

---

## STANDING OBLIGATIONS — operator-owned, calendar not memory

1. **Golden set vs the first REAL corpus** — the condition on trusting the L2.5 deferral (`docs/02` §5).
   Run G-S6d/e against the first genuine provisioned corpus before relying on BM25-only retrieval.
2. **Hardware day** (schedule after the bundle skeleton exists): L0.6 real-thermal-pressure gate
   (spec-required LIVE, `docs/02`), Q1's real-bad-deploy slot-swap, launchd/SMAppService crash-loop check,
   SE persistence re-proven inside the ACTUAL shipped bundle, Docling-PDF ingestion livegates.
3. **Final UAT = the 1.0 sentence** (`docs/00` §6 2026-07-27): provision → go dark → ask → report →
   compute → library → op-access → recover → zeroize, touching nothing but the UI. Any terminal = not done.
