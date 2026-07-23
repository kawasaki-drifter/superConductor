# REVIEW — L1.2: the sandbox (`services/sandbox`) — ACCEPTED

*Phase A (§3, ACCEPTANCE). Gates were frozen + green (commit `bf1b3b5`), so the implementation could
be read without the gate learning its shape. The seventh mutant (`g12g`) was already finalized; the
six livegate mutants (a,b,d,e,f,h) are finalized here against the now-existing source and run.*

## Mutant pass — every recorded mutant made its gate RED

Finalized six livegate mutants under `gates/L1.2/mutants/`, each a real bug someone could ship
(the containment property deleted, not something adjacent), verified against CODE not comments:

| Mutant | What it deletes | Gate that went RED |
|---|---|---|
| `g12a-allow-network.sh` | flips the profile's network clause `(deny network*)` → `(allow network*)` (last-match wins) | `TestG12a_NetworkDeniedByEnforcement` |
| `g12b-widen-write.sh` | `add(scratchDir)` → also `add("/")` — whole FS writable | `TestG12b_WriteContainedAndInherited` |
| `g12d-skip-timeout-kill.sh` | neuters the `<-wall.C` arm (no SIGKILL on Wall expiry) | `TestG12d_TimeoutKillsRunaway` |
| `g12e-skip-rss-kill.sh` | RSS-breach condition → `if false` (over-budget process never killed) | `TestG12e_MemoryCapKills` |
| `g12f-no-truncate.sh` | `cappedWriter.Write` appends all bytes (cap removed) | `TestG12f_OutputCapTruncates` |
| `g12g-launder-measured.sh` | injects a `measured` reference into the package (pre-finalized) | `TestG12g_SandboxProvenanceIsComputedOnly` |
| `g12h-leak-traceback.sh` | routes raw stderr into `Result.Notice` | `TestG12h_NoRawTraceback` |

`sh scripts/mutants.sh --apply-live gates/L1.2` — verbatim:

```
  g12a-allow-network.sh: RED  (gate TestG12a_NetworkDeniedByEnforcement caught it, -tags 'gate livegate')
  g12b-widen-write.sh: RED  (gate TestG12b_WriteContainedAndInherited caught it, -tags 'gate livegate')
  g12d-skip-timeout-kill.sh: RED  (gate TestG12d_TimeoutKillsRunaway caught it, -tags 'gate livegate')
  g12e-skip-rss-kill.sh: RED  (gate TestG12e_MemoryCapKills caught it, -tags 'gate livegate')
  g12f-no-truncate.sh: RED  (gate TestG12f_OutputCapTruncates caught it, -tags 'gate livegate')
  g12g-launder-measured.sh: RED  (gate TestG12g_SandboxProvenanceIsComputedOnly caught it, -tags 'gate')
  g12h-leak-traceback.sh: RED  (gate TestG12h_NoRawTraceback caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean afterward (sandbox.go == HEAD), HEAD unchanged, static gate green
(`go test -tags gate ./gates/L1.2/` ok). Ran on macOS 26.5.1, Go 1.26.4, `/usr/bin/python3` present.

**L1.2 is DONE.** (G1.2c — the honest-job both-half — carries no mutant by design: it exists to keep
a/b/… from passing vacuously; a "denies everything" runner is caught by c going red on its own.)

## Builder HOLES — resolved

- **HOLE 1 (zero-`Limits` refusal lives in `Run`, not `NewRunner`).** Correct call. The CONTRACT
  doc-comment on `Limits` says "NewRunner refuses a zero field," but `Limits` is a `Run` parameter and
  `NewRunner()` takes none — the refusal can only live where `Limits` is visible, which is `Run`. The
  builder put it there and it fires (`lim.Wall/MaxRSSKB/MaxOutput <= 0` → error, no run). No gate
  exercises it (all gates pass `generousLimits()`), so it is untested-by-gate. **Deferred, not
  gated.** Adding a gate now would be gating at acceptance for a property no mutant exposed as a hole
  in the exam — not warranted. The load-bearing containment properties are all gated; an unbounded-
  limits refusal is defense-in-depth, honestly flagged. Left as-is.
- **HOLE 2 (`Outcome==Denied` unreachable by any gate; best-effort label).** Correct and honest. The
  gates observe containment by EFFECT (G1.2a's live listener, G1.2b's out-of-scratch file), never by
  the `Denied` label — the probes catch the `OSError` and record BLOCKED (→ `OK`) or raise uncaught
  (→ `Errored`). No path deterministically yields `Denied`; the builder detects it best-effort by an
  EPERM/`PermissionError` stderr signature and, if wrong, reports `Errored` — never a fabricated
  success. The proven property (containment) does not depend on the label. Nothing to gate; the label
  is not mistaken for a guarantee. Left as-is.
- **HOLE 3 (`computed` envelope / compute-verb wiring out of this unit's gated surface).** Correct.
  G1.2g scans only `services/sandbox` for surface + provenance purity; the package names NO provenance
  class (not `measured`/`inferred` per the purity rule, and not `computed` either — the caller assigns
  it when a `Result` becomes an envelope). The `Result`→`computed`-envelope wiring belongs to the later
  compute-verb phase. Correctly deferred; A03 now lists `NewRunner` (see below).

## What the builder was RIGHT about (both findings — verified, not taken on word)

- **FINDING 1 — m-a as planned would NOT bite; the gate is sound.** Verified: dropping/commenting
  `(deny network*)` leaves G1.2a GREEN because `(deny default)` already denies network — the explicit
  clause is redundant (the profile states it explicitly per the CONTRACT shape, and the spike's
  `policy.sb` flagged it redundant too). This is a MUTANT-spec defect, **not** a gate or code defect:
  G1.2a observes the real effect via its own live listener. The finalization rule ("a mutant that
  can't be made red means fix the gate") would MISFIRE if applied literally to condemn a sound gate.
  The sound mutation is the **allow-substitution** (`(allow network*)`, written last so Seatbelt's
  last-matching-rule grants it) — confirmed RED above. **Fixed the PLAN, not the gate:** updated
  `gates/L1.2/mutants/PLAN.md` m-a row + recorded the reason there. The builder caught a reviewer
  mutant-spec error; that channel held again.
- **FINDING 2 — A05 (Python-zoning) RED on `spikes/L1.2-sandbox/*.py`, pre-existing, not the
  builder's.** Verified: A05 flagged `escape.py` + `probe.py`, committed at the spike commit `94297f1`
  (post-dating the `4938a2c` frontier-dry baseline), independent of the Go `services/sandbox`. The
  builder correctly refused to touch it (fixing means editing a gate or reviewer artifacts — forbidden
  to the builder).

  **Reviewer decision — REMOVED the harness, did NOT weaken A05.** docs/05-REPO.md §2 (the source of
  truth A05 implements) says Python lives in **exactly two** places — `ingestion/` and inside the
  sandbox — and "anywhere else is a defect." Spike python at `spikes/` is a third zone: a defect *by
  the spec*, and A05 was doing its job by flagging it. Adding a `spikes` exemption would WIDEN A05 to
  bless a spec-defined defect — the precise "widen the check to make it pass" the protocol forbids
  (§6). The §2-compliant remediation is to remove the python from the non-sanctioned zone. The spike
  is explicitly time-boxed and superseded: its sole job — proving the macOS mechanism — is done, now
  embodied in the gated production path (G1.2a–h prove network-deny / write-confinement / kill by
  EFFECT), and its evidence is durably preserved in `spikes/L1.2-sandbox/FINDINGS.md` (the paired
  control-vs-sandboxed result tables) and `policy.sb` (the proven profile, referenced by the CONTRACT;
  `.sb`, not python). `git rm`'d `escape.py` + `probe.py`. A05 now GREEN, and confirmed **not
  vacuous** (a stray `.py` in a non-exempt dir still trips it red). Note: FINDINGS.md's "Harness:
  probe.py, escape.py, policy.sb" line now names two removed files — the findings themselves remain
  complete.

## HOLE recorded (docs tension, most-defensible reading taken)

docs/05-REPO.md §2 ("Python in exactly two places; anywhere else is a defect") vs. line 111 ("Never
ships: … dev Python"). The second implies dev python legitimately *exists* as a never-ships category;
the first says it may only *live* in two zones. Reconciled here as: dev python may exist but only
within the two sanctioned zones — so time-boxed spike python is a defect to be torn down after the
spike, not a zone to be exempted. This governed the FINDING-2 decision (remove, don't exempt).

## Tree state

- `go build ./...` clean. `go test -tags gate -p 1 ./gates/...`: the ONLY red is **A03** (intended
  dead-export ledger). A05 green.
- **A03 = 13** (was 12): `services/sandbox/NewRunner` joined the ledger — expected, governance
  precedes consumer; it falls when the compute verb wires the runner (docs/04 #11/#12). Full list:
  api/grounding `Validate`+`CanCiteAs`, api/prompts `Names`, core/updater `NewSlotManager`,
  services/agent `NewTool`+`Rank`, services/guard `Screen`+`Spotlight`+`Unspotlight`,
  services/operator `NewShell`, services/plugin `Load`+`NewManifest`, services/sandbox `NewRunner`.

## Reviewer errors this pass

None new in the gates. The one corrected error was the PLAN's m-a mutant spec (reviewer-authored at
freeze), which the builder caught — recorded above and in PLAN.md.

## Next

The deterministic gated frontier: L1.2 accepted. The sandbox's consumer (the compute verb / `computed`
envelope wiring, HOLE 3) is the next real seam — it discharges `NewRunner` from A03. Per docs/02 the
remaining un-gated units are LIVE/hardware (L0.6 thermal, L2.3 SE key-attestation); the next
*deterministic* gate is the compute-verb phase that consumes this runner.
