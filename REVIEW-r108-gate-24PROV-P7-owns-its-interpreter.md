# REVIEW r108 — GATE `24PROV-P7` as `G-POT` (the appliance owns its interpreter)

**Phase C / OPEN-FINDINGS REVIEWER lane.** `OPEN-FINDINGS.md` → `24PROV-P7` is OPEN, REVIEWER lane, gate-first
(prover round 10 filed it `724a1bb9`; re-affirmed round 11 `5b7fd3cd`). r107 accepted `24PROV-P6`/`G-POI` and
explicitly **disqualified itself** from gating P7 (it read `cmd/scd/provision_ingest.go:92` in full at
acceptance — the r99/r101/r104 "the acceptance read disqualifies me" law), and recorded the gate spec for a
fresh reviewer. I am that fresh reviewer: I had **not** read `provision_ingest.go` or `scripts/ingest.sh`'s
interpreter branch, and I did not read either to author this gate. It is entirely black-box over the HTTP
response and the staging chunk count.

## What I did

- **Authored a new unit `gates/provision-owns-its-interpreter` (`G-POT`) — RED-by-run at HEAD over existing
  code.** Unlike a frontier unit, the provision route and `ingest.sh` already ship, so the gate compiles and
  runs now; authoring it RED-by-run is the strongest gate-first evidence the finding is live. `CONTRACT.md`
  + `g_pot_the_appliance_owns_its_interpreter_test.go` (`//go:build gate && livegate`).

- **The gate is a CONFIGURATION DIFFERENTIAL — `G-POI`'s exact structure one axis over (PATH instead of CWD).**
  Both arms boot the SAME binary from the SAME working directory (repo root) and POST the SAME valid corpus.
  The ONLY axis that varies is the daemon's environment:
  - **`TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy`** (the finding) — PATH mirrored to the full system
    toolchain **minus every `python*`**, `SCD_PYTHON` stripped (the Homebrew-only / no-CLT launchd box).
    **PASS iff** the corpus ingests (a working interpreter was resolved from the appliance's own config)
    **OR** the refusal body **names the remedy** (`SCD_PYTHON`, case-insensitive).
  - **`TestGPOTb_PythonPresentBoxIngests_control`** — the tester's real python-bearing PATH. **Must ingest.**

- **Mirror-minus-python, not a hand-listed minimal PATH — deliberately.** I symlink every executable on the
  real PATH except `python*` into one dir and set PATH to it, so the ONLY missing tool is the interpreter. A
  hand-picked minimal PATH risked omitting some tool `ingest.sh` needs and producing a **wrong-reason RED**
  ("tool X absent") that looks like the finding but isn't. This required no read of `ingest.sh` (I do not need
  to know which tools it uses if I supply all of them but python). Sanity asserts python3 is genuinely
  unreachable through the mirror.

- **`--apply-live` on this box (Ollama up, `nomic-embed-text` present, Homebrew `python3` at
  `/opt/homebrew/bin/python3`):**

  ```
  CONTROL  G-POT-b: ok   superconductor/gates/provision-owns-its-interpreter  2.623s   (ingests, chunks > 0)
  FINDING  G-POT-a: FAIL (RED at HEAD) — POST /v1/provision/ingest → 422, staging chunks=0, body:
    ingest refused (fail-closed) [360e3ff1b371575e]:
      /tmp/scd-ingestor-2013251638/scripts/ingest.sh: line 32: exec: python3: not found
  ```

  The differential holds: same binary, same corpus, same CWD — only the daemon's PATH differs. **G-POT-a is
  RED for exactly the right reason** ("python3: not found"), and the ingestor path
  (`/tmp/scd-ingestor-…/scripts/ingest.sh`) is the **extracted embed** from `G-POI`'s accepted fix — proof
  this is genuinely the interpreter axis *one seam past* the embed, not the CWD leg `G-POI` already closed.

- **No mutant written now.** The defect is live at authoring, so G-POT-a is RED at HEAD with no mutant — the
  r97 law: the certifying mutant is owed only once the fix turns the arm into a positive guard. Two mutants
  are owed at acceptance (recorded in `CONTRACT.md`): (1) the finding arm — drop the interpreter-pin/preflight
  → G-POT-a reds; (2) **the control arm** — force the ingest to fail (break the extraction, as `G-POI`'s
  `g-poi-b` does) so `--verify-coverage` is satisfied (the r107 lesson: a control that cannot fail is a flagged
  failure mode; every top-level Test fn needs a covering mutant — run `--verify-coverage`, not just
  `--apply-all`).

- **Zero product change; residue clean.** `git status` shows only the new gate unit + this file. `t.TempDir`
  auto-cleans; no scd process leaks (each arm `stop()`s).

## The finding's spec vs what I froze — deviations, named

- The finding's "Gate arm" says *provision resolves via pinned config OR refuses with a remedy-naming message*.
  I froze the remedy assertion on the literal token **`SCD_PYTHON`** (case-insensitive) appearing in the
  operator-visible body, because that is the concrete, actionable escape hatch (`ingest.sh:14` documents it)
  and the terminal-less operator (`docs/00` §5) needs a *named* remedy, not just "some error." This observes
  the EFFECT (what the operator reads), not a source proxy. If the builder names a different remedy at
  acceptance, that is a legitimate CONTRACT discussion then — but I judged an unnamed "it's legible because it
  says python3-not-found" (today's behaviour) to be exactly the MED defect, so "legible" alone cannot be the
  bar; the remedy must be nameable and actionable.

- **P1 (the `Anchors.swift` interpreter-pin) is deliberately NOT gated** — it is a packaging/Swift property
  beyond the Go harness (no launchd domain in a `go test`), exactly like `G-POI`'s UNARMED leg. This gate's
  green does not attest it. If the builder lands only P1, the Go-gateable behaviour that greens G-POT-a is the
  P2 preflight-with-remedy — the finding splits these this way and so do I.

## The builder's HOLES

None to resolve — this is a gate-authoring pass; no build has occurred against this unit. The builder's HOLES
land in the REPORT for the P7 build, resolved at that acceptance.

## Anything the prover/prior reviewer was right about

- **Prover 137 was right that this is `G-POI`'s law one seam over and invisible to `G-POI` and its mutant.**
  Confirmed by run: G-POT-a is RED precisely because python is off PATH, through the *already-embedded*
  ingestor — `G-POI` varies only CWD and holds PATH constant, so it is structurally blind here. The MED grade
  (fail-closed + legible-but-unremedied, conditional on box config) matches what I measured: a 422 with the raw
  error, not a silent loss.
- **r107 was right to disqualify itself and hand this to a fresh reviewer**, and its recorded spec was
  accurate and load-bearing — I gated straight from it without needing to reconstruct the finding.

## My own errors / notes

None found this pass. One care taken worth recording: I boot **both** arms from the repo-root CWD and vary
**only** the environment, so CWD is fully removed as a confound — the RED is attributable to the interpreter
axis alone, and the `/tmp/scd-ingestor-…` path in the failure body independently confirms the embed
(CWD-independent) resolution is what ran.
