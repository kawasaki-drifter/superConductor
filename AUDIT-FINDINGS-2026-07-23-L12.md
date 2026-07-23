# AUDIT FINDINGS — 2026-07-23 (L1.2 sandbox + COMPUTE verb)

Out-of-loop audit per `docs/06-AUDIT.md`. HEAD `3274ab8`. Last audited sha `d2eb039` (`AUDIT-LOG.md`).
Newly-accepted work since then, in scope for this pass:
- **L1.2** — the sandbox (`services/sandbox`), accepted per `REVIEW-L1.2-accept.md`.
- **COMPUTE** — the `/v1/compute` verb wiring code→jail→`computed` envelope, accepted per `REVIEW-compute-accept.md` (5/5 LIVE mutants RED).
- **L2.3 decisions** (capture-response=passive, zeroize-scope=total/one-key) recorded in `docs/00 §6` — audited as a *decision record*, not a gated unit (L2.3 gates not yet frozen); trigger 2 of `docs/06 §1` (before a LIVE unit freezes).

**Toolchain (read this — it is the change):** this is the project's **first RUN, not READ** audit. Go 1.26.4,
`sandbox-exec`, `/usr/bin/python3` all present on the box (macOS 26.5.1). Every verdict below was **executed**:
a byte-identical copy of the tree at `/tmp/scd-audit` was built and driven; the real repo was never modified,
and my probe files were torn down. Baseline confirmed before probing: `go test -tags "gate livegate" ./gates/L1.2/`
is **GREEN**, and the L1.2 static gate is GREEN, exactly as accepted.

**One finding: 1 HIGH.** It is a textbook `docs/06 §0` instance — a gate and its author-written mutant that
share a blind spot, certified sound in-loop, and only a mutation *the reviewer would not have written* exposes
the hole. Two probes were **cleared** (containment I suspected but could not break). Recorded below.

---

## F1 — HIGH — the RSS memory cap is not enforced against a fast (single-shot) allocator; G1.2e and its mutant share the blind spot

**Where:** `services/sandbox/sandbox.go` — the watchdog `select` loop (`case <-poll.C: if rssKB(pid) > lim.MaxRSSKB`)
polling at `pollInterval = 100 * time.Millisecond`; gate `gates/L1.2/g12_sandbox_live_test.go:142` (`TestG12e_MemoryCapKills`);
recorded mutant `gates/L1.2/mutants/g12e-skip-rss-kill.sh`; in-loop certification `REVIEW-L1.2-accept.md` (G1.2e).

**The property that is supposed to hold.** `docs/01 §8` and the L1.2 CONTRACT make `MaxRSSKB` a *resource bound*:
"an allocator past `MaxRSSKB` returns `Outcome==oom`." Darwin ignores `setrlimit` AS/DATA (spike Caveat 1), so
the RSS poll **is** the memory enforcement — there is no OS backstop under it. The contract states the cap as
enforced, not advisory.

**The effect it cannot see — MEASURED, not argued.** I drove the **real** `Runner` (via a `//go:build livegate`
harness importing `services/sandbox`, since removed). Against a **100 MB cap**, single-shot allocations:

| Alloc (one `bytearray(N)`) | Cap | Measured `Outcome` | stdout reached the wire? |
|---|---|---|---|
| 300 MB | 100 MB | **`ok`** | yes (`DONE 314572800`) |
| 800 MB | 100 MB | **`ok`** | yes (`DONE 838860800`) |
| 2000 MB | 100 MB | `oom` | **yes** (`DONE 2097152000` — leaked before the kill) |
| 6000 MB | 100 MB | `oom` | no |

A fast allocator can exceed the cap by **~8×** (≥800 MB over a 100 MB limit) and return a **clean `ok` result**.
The allocation completes and the process exits inside the 100 ms poll window, so the watchdog never samples it
over budget. Even when a larger spike *is* caught (2000 MB), its stdout has already been written and survives to
`Result.Stdout`. The cap enforces only against a **sustained** allocator that climbs across multiple poll cycles.

**Why the in-loop pass missed it — the §0 structure, exactly.** G1.2e's probe is
`b = bytearray(); while True: b += bytearray(50MB)` — a **sustained incremental** climber, the one shape the
100 ms poll always catches. Its recorded mutant (`g12e-skip-rss-kill.sh`) neuters the kill (`if false`) and
observes that the *same slow climber* is no longer caught. Both the gate and its mutant orbit the reviewer's
mental model of "over-budget process = a process that grows and stays big." A single-shot `bytearray(N)` — the
natural adversarial shape — is never probed by either. The reviewer cannot guess the mutation their own blind
spot hides (`docs/06 §0`), so the mutant dodges exactly the hole the gate has. `REVIEW-L1.2-accept.md` certified
G1.2e sound on the strength of that mutant; the certification is real but insufficient.

**Reachability / blast radius.** This is not academic. The sandbox is "the single largest attack surface on the
platform," running **model-generated** code, and COMPUTE now inherits it: `gates/compute` G-COMPd proves the
verb routes through `NewRunner`, and the CONTRACT states "all of L1.2's containment is inherited by the one call
it makes." The soft memory cap is part of what is inherited. On the 64 GB appliance a single generated
`bytearray(48*1024*1024*1024)`-shaped line — or an accidental one — can spike well past a modest per-run cap
before the poll fires, contending with the resident LLM (the exact GPU/memory-contention failure `docs/01 §1`
and the thermal/heal design are built to avoid). "Immaterial on the appliance's headroom" (the code comment at
`pollInterval`) is true for *overshoot between polls on a slow climber*; it is **not** true for a single-shot
spike that never gets polled at all.

**Recommended reopen (Dave's decision).** The honest fix is to stop relying on a sampled poll as the sole
memory bound. Options, in rough order of robustness:
1. **A hard memory ceiling under the poll** — e.g. run the child in a memory-limited context so the OS caps
   RSS regardless of poll timing. `setrlimit` AS/DATA is out (Darwin ignores it — measured), but a Seatbelt
   `(deny …)` on the allocation path is not available either; the practical Darwin lever is a wrapper that sets
   a **Jetsam / task memory limit** on the child, or running under the VM fallback the spike already kept in
   reserve, where a guest memory ceiling is real. This is the only option that closes the window rather than
   narrowing it.
2. **Shrink the window** (drop `pollInterval` to ~5–10 ms) — cheaper, but still a race; a fast `malloc` beats
   any poll. Narrows, does not close. Reject as the *sole* fix.
3. **At minimum, gate the real shape.** Add a G1.2e-companion whose probe is a **single-shot** `bytearray(N)`
   at N ≫ cap and assert `Outcome==oom` **and** that no over-cap stdout reached `Result.Stdout`. That makes the
   defect visible and stops a future "narrow the window" fix from false-greening. This is the floor even if (1)
   is deferred — an un-gated known gap is `docs/04 #15` waiting to happen.
Record the reopen in `gates/L1.2/CONTRACT.md` change log per `docs/06 §3`. Note the interaction with the
L2.6 resident-set budget: a real per-run ceiling must be sized against it, not chosen freely.

---

## Cleared — probes that did NOT break containment (recorded so they are not re-run blind)

**C1 — write-containment vs a symlink-through-scratch escape. HELD.** I placed a symlink *inside* scratch
pointing to a sibling dir and wrote through it (`open(scratch/link/pwned)`); and separately wrote to scratch's
parent directly. Both **denied** — Seatbelt canonicalises the target before matching `(subpath scratchDir)`,
so the symlink does not launder the destination, and the parent write is `PermissionError`. No file landed
outside scratch. The write half is genuinely enforced, not a proxy. (G1.2b's `add("/")` mutant is a weaker
probe than this and still correctly reds, so G1.2b is sound *and* stronger than its recorded mutant shows.)

**C2 — child-process memory bomb vs group-summed RSS. HELD.** A 600 MB allocation in a **shelled-out child**
(`subprocess.run([...])`) against a 150 MB cap returned `oom`: `rssKB` sums the whole process group, so a bomb
in a descendant is caught — *provided it is sustained enough to be polled* (a fast child spike inherits F1's
gap; the group-accounting itself is correct). The parent did not survive. Inheritance works.

---

## Checklist coverage (`docs/06 §2`)

1. **Contract vs implementation** — one divergence, F1 (cap stated enforced, is advisory vs fast alloc). Builder
   HOLES 1–3 in `REPORT-L1.2.md` re-read: HOLE 1 (Limits refusal in `Run` not `NewRunner`) and HOLE 2 (`Denied`
   label best-effort) are honestly disclosed and gate-neutral; HOLE 3 (computed wiring in the compute phase) is
   discharged by `gates/compute`. None resolved-by-assertion. FINDING 1 in the builder report (mutant m-a
   redundant-clause) and FINDING 2 (A05 red on `spikes/*.py`) are reviewer-channel and correctly handed back.
   **[CORRECTION 2026-07-23, same session]** An earlier revision of this line claimed "confirmed A05 still reds
   on the two spike files at HEAD." That was **wrong and unrun** — inferred from the builder's report rather
   than executed. `go test -tags gate -run A05 ./gates/antipattern/` → `TestA05_PythonZoning` **PASSES** at
   HEAD `3274ab8`; nothing in the suite flags `spikes/`. A05 is discharged, not outstanding. Recorded rather
   than silently edited: an audit that quietly repairs its own unrun claim is doing the thing it exists to
   catch (`docs/04` #11 — a lie with a timestamp).
2. **Effect or proxy** — G1.2a/b/c/d/f/h observe effects (verified a/b by live probe). G1.2e observes an effect
   but an **incomplete** one (F1). G1.2g is static but is the driver + purity scan, acceptable.
3. **Adversarial mutation** — F1 is the mutation no in-loop actor wrote.
4. **Dead wiring** — `services/sandbox/NewRunner` was the one A03 un-consumed export at L1.2 accept; COMPUTE now
   consumes it (`gates/compute` green). No new dead exports.
5. **Enforcement scope** — L1.2 + compute mutant dirs are populated and each `.sh` targets real source; spot-ran
   g12b and g12e semantics against source. Not the D0-only gap `docs/06 §5` found. **RUN at HEAD:** `just gates`
   is **RED on A03 only** (12 exported symbols with no production caller — `grounding.Validate`/`CanCiteAs`,
   `prompts.Names`, `updater.NewSlotManager`, `agent.NewTool`/`Rank`, `guard/injection.Screen`/`Spotlight`/
   `Unspotlight`, `operator.NewShell`, `plugin.Load`/`NewManifest`). Every other gate package is green,
   including L1.2 and compute under `livegate`. A03 is behaving as the frontier driver it is designed to be —
   these are later-phase seams awaiting wiring, not new breakage — but the loop therefore starts from red, and
   A03's remediation text reads "wire it or delete it." Deleting a Phase-4/5 seam to green A03 would be a real
   defect; the list is named here so that distinction is on record.
6. **Holes ledger** — covered under (1).

## Verdict

L1.2 and COMPUTE are **sound on containment** (network, write, inheritance, output-cap, no-traceback,
no-unsandboxed-fallback all verified by execution or accepted mutant) with **one HIGH gap on the memory bound**
that both the gate and its mutant structurally could not see. The L2.3 decision record is coherent and correctly
placed. Recommend F1 reopen (gate floor at minimum, real ceiling as the decision) before L2.6's resident-set
budget is frozen, since the two interact. First RUN audit — re-runnable by anyone with the toolchain via the
probe shapes described inline.
