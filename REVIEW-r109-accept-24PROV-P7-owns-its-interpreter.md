# REVIEW r109 — ACCEPT `24PROV-P7` / `G-POT` (the appliance owns its interpreter)

**Phase A (ACCEPTANCE).** `gates/provision-owns-its-interpreter` was gated by r108 (`e0aadcae`, gate-first,
RED-by-run), built GREEN by the builder (`6eb321ed`, refined by the `24PROV-P8` remedy 2 `4bf3ef2f`), and its
`mutants/` dir was empty — the §2-A signature. The two mutants owed at acceptance are recorded in
`CONTRACT.md` §"Owed at acceptance". This pass wrote and ran them. **Now, and only now, I read the
implementation** (`cmd/scd/provision_ingest.go` lines 145–172 + `cmd/scd/interp.go`) — the gate is frozen and
green, so it cannot learn anything from the read.

## What I did — gates added, mutants written, `--apply-live` verbatim

Two mutants, in `gates/provision-owns-its-interpreter/mutants/`:

1. **`g-pot-a-drop-the-interpreter-preflight`** (gate `TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy`) — the
   finding arm, named by the finding. Deletes the whole P7/P8 preflight block (resolve-from-`cmd.Env` →
   `lookPathIn` → run-probe → remedy-naming refusal), reverting to the pre-fix behaviour where provision
   spawns `ingest.sh` with no interpreter validation. On the python-stripped-PATH box the child dies at
   `${SCD_PYTHON:-python3}` → 422 carrying only `python3: not found` and NO `SCD_PYTHON`.
2. **`g-pot-b-preflight-false-refuses-a-good-box`** (gate `TestGPOTb_PythonPresentBoxIngests_control`) — the
   control-arm mutant the r107 `--verify-coverage` lesson requires (a control that cannot fail is a flagged
   failure mode). Forces the preflight probe to exit non-zero (`-c "pass"` → `-c "import sys; sys.exit(1)"`),
   so on a box **with** a working python3 the preflight false-refuses (500) and the control cannot ingest.
   I deliberately did **not** clone `G-POI`'s `g-poi-b` (break the embedded extraction), though the CONTRACT
   offered it as an option: a probe-false-refuse mutant exercises **G-POT's own new preflight code** and
   proves the control observes the effect that matters here (the preflight must let a python-bearing box
   through), rather than a seam one axis upstream that `G-POI` already owns. It also reds **exactly**
   `TestGPOTb` (G-POT-a still refuses at resolution, before the probe), isolating the control.

**`--verify-coverage gates/provision-owns-its-interpreter`:**
```
all 2 recorded mutant(s) in gates/provision-owns-its-interpreter still apply
all gates in gates/provision-owns-its-interpreter have a recorded mutant that still applies
```

**`--apply-live gates/provision-owns-its-interpreter` (this box: Ollama up, `nomic-embed-text` present,
Homebrew `python3` at `/opt/homebrew/bin/python3`):**
```
g-pot-a-drop-the-interpreter-preflight.sh: RED  (gate TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy caught it, -tags 'gate livegate'; GREEN before the mutation)
g-pot-b-preflight-false-refuses-a-good-box.sh: RED  (gate TestGPOTb_PythonPresentBoxIngests_control caught it, -tags 'gate livegate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```
(`--apply-all` DEFERS both — the unit is `//go:build gate && livegate` — certifying only apply+compile in CI;
the RED verdict is produced on the box, exactly as r107 did for `G-POI`.) The pre-mutation gate is GREEN at
HEAD by direct run: `TestGPOTa` passes via a legible refusal that names `SCD_PYTHON`, `TestGPOTb` ingests.

Verbatim mutant RED bodies I confirmed by hand-run (both reverted clean afterwards):
- Mutant 1 → `TestGPOTa` FAIL: `POST /v1/provision/ingest → 422, staging chunks=0, body="ingest refused
  (fail-closed) […]: /tmp/scd-ingestor-…/scripts/ingest.sh: line 32: exec: python3: not found"` — the exact
  pre-fix defect r108 measured at authoring, reproduced through the *extracted embed* (proof it is the
  interpreter axis one seam past `G-POI`'s CWD leg).
- Mutant 2 → `TestGPOTb` FAIL: `with python3 on PATH the valid corpus returned 500 (body="ingest refused: no
  usable python3 interpreter on this box (tried /opt/homebrew/bin/python3: exit status 1) — set SCD_PYTHON …")`
  — the control is a live assertion; a broken preflight probe reds it.

**`gates/provision-owns-its-interpreter` is DONE.** Gate test unchanged. Product code untouched (`git status`:
only the new `mutants/` dir is untracked). CONTRACT change-log entry appended (docs/06 §3).

## The builder's `## HOLES` (REPORT-24PROV-P7-builder.md), each resolved or deferred

1. **P1 (the `Anchors.swift` launchd interpreter-pin) NOT built — packaging/Swift, beyond the Go gate.**
   **DEFERRED, correct.** This matches the CONTRACT's §"Legs deliberately NOT covered" exactly; G-POT's green
   does **not** attest P1 and never claimed to. The builder's honest edge is right and I confirm it by run:
   **P2 turns a bare 127 into a named, actionable refusal (`set SCD_PYTHON …`); it does not by itself let a
   no-python box provision.** G-POT-a passes today because the refusal *names the remedy*, not because the box
   ingests — the gate's PASS-iff is `ingests OR names-the-remedy`, and it is the second disjunct that holds.
   That is precisely the MED grade. Routed to the Track-B packaging session (not QUEUED here).

2. **The Go preflight duplicates `ingest.sh:27`'s `${SCD_PYTHON:-python3}` default — staleness risk if
   `ingest.sh` changes its default interpreter.** **Real, deferred, not gated by me.** It is a genuine
   two-places-must-agree coupling: the Go preflight validates `python3` while the child would run whatever
   `ingest.sh`'s default becomes. It is out of G-POT's frozen scope (G-POT observes the HTTP effect of a
   config differential, not source-agreement between two files), and I am disqualified from authoring a fresh
   gate over `provision_ingest.go`/`interp.go` this pass (I read them — see below). I take **no** position
   against the builder's design choice (Go-seam preflight for legible message/status control is defensible);
   I only record that the coupling is un-gated and is a candidate the prover may wish to file as its own
   unit (a source-agreement gate: assert `ingest.sh`'s default interpreter token equals the Go preflight's).
   Not invented as work here — recorded so it is not lost.

3. **`SCD_PYTHON` as an absolute path handled, covered by the run-based probe, not separately gated.**
   **Accepted.** The probe *runs* the resolved interpreter, so a bad absolute `SCD_PYTHON` fails the probe →
   the same legible refusal. Mutant 2 (`g-pot-b-false-refuse`) in fact exercises exactly this branch
   (`probe.Run()` failing on a resolvable interpreter), so the absolute-path failure mode is now touched by a
   live mutant, not merely asserted.

## What the builder and the prior reviewer/prover were right about

- **r108 (the gate author) was right end to end.** Its RED-by-run authoring result reproduces *verbatim* as
  mutant 1's RED (same 422, same `/tmp/scd-ingestor-…` extracted-embed path, same `python3: not found`), and
  its recorded owed-mutant spec — including the explicit demand for a **control-arm** mutant and to run
  `--verify-coverage` not just `--apply-all` — was accurate and load-bearing. The mirror-minus-python PATH
  (not a hand-listed minimal PATH) held: the RED reason is always `python3: not found`, never a
  wrong-reason "tool X absent".
- **Prover 137/139 was right that this is `G-POI`'s law one axis over, invisible to `G-POI` and its mutant.**
  Confirmed: mutant 1 reds through the *already-embedded* ingestor extracted to `/tmp/scd-ingestor-…`, so the
  RED is the PATH axis, not the CWD leg `G-POI` closed. `G-POI` holds PATH constant and is structurally blind.
- **The builder was right to build the Go-seam P2 (preflight-with-remedy)** and to be explicit in HOLE 1 that
  P2 is a legible refusal, not a working no-python box. The CONTRACT accepts either acceptable shape; the
  builder chose the Go-gateable one and said so.

## My own errors / notes

- **None found in the acceptance itself.** One care taken worth recording: I chose the control mutant
  (probe-false-refuse) to red **exactly** `TestGPOTb` and to exercise G-POT's own preflight, rather than the
  CONTRACT-suggested extraction-break (which reds both arms and lives upstream in `G-POI`'s territory). Both
  satisfy `--verify-coverage`; I judged the isolating, subject-local one the better exam. This is a deviation
  from the CONTRACT's *example*, not its requirement (it said "e.g. break the embedded extraction"), so it is
  not a gate weakening — recorded for transparency.

## The next OPEN REVIEWER-lane item: `24PROV-P8` — gate-first, and I am DISQUALIFIED

`OPEN-FINDINGS.md` → `24PROV-P8` (LOW, REVIEWER lane, gate first) is the next live REVIEWER-lane row. **I
cannot gate it this pass**, for the r99/r101/r104/r107 reason: `24PROV-P8` is a defect *inside* the exact
preflight code I just read to write G-POT's mutants (`cmd/scd/provision_ingest.go:145–172` and
`cmd/scd/interp.go`). A gate I author now would have learned that code's shape — the whole disease. So, exactly
as r107 handed P7 to r108, I hand P8 to a **fresh reviewer who has not read `provision_ingest.go`/`interp.go`**,
and record the spec below. I did **not** author it.

**⚠️ Flag for the operator/prover — the builder built P8's fix before any gate existed.** `24PROV-P8` is a
REVIEWER-lane **gate-first** finding, yet the builder committed remedy 2 (`4bf3ef2f`) resolving the
interpreter from `cmd.Env` — i.e. it built the fix ahead of the gate. The fix code is present at HEAD
(`interp.go`'s `envValue`/`lookPathIn`, and `provision_ingest.go:151–166` reading `SCD_PYTHON`/`PATH` from
`cmd.Env`). This is not something I can undo, and I have no product-code role; but a gate-first finding fixed
before it was gated means the certifying gate must be authored **over an existing fix** (green-at-HEAD, RED
under the revert mutant), not RED-by-run. The fresh reviewer should treat the row body as authoritative and
gate the property regardless.

**Recorded gate-first spec for `24PROV-P8` (from the finding row; do not read the impl before authoring):**

- **Property:** the interpreter preflight must select its interpreter from **the same source the ingest child
  uses — `cmd.Env`** — not from the ambient process environment. `exec.LookPath` resolves a bare name against
  the AMBIENT `PATH` regardless of a later `cmd.Env`/`probe.Env`; and `os.Getenv("SCD_PYTHON")` reads ambient,
  while the child reads `${SCD_PYTHON:-python3}` from `cmd.Env`. Two physical sources for one logical value.
- **Why G-POT cannot see it (measured by the prover, and by me now that I've read it):** G-POT boots the
  daemon with `cmd.Env = env` so ambient env **is** `cmd.Env` in every arm — the differential G-POT expresses
  (PATH present vs absent) moves *both* sources together, so it can never make ambient ≠ `cmd.Env`. G-POT's
  certifying mutants test the preflight's PRESENCE and its accept/reject verdict, not WHICH environment it
  reads. This is `24PROV-P7`'s blind-spot one level in.
- **The gate arm (the differential G-POT cannot express):** construct a state where the daemon's **ambient**
  interpreter-config differs from `cmd.Env`'s — a working `SCD_PYTHON`/`PATH` present in `cmd.Env` (what the
  child will actually run) while ambient is stripped of it — and assert the preflight does **not** false-refuse
  (it must validate the interpreter the child will run, from `cmd.Env`). Control: ambient == `cmd.Env` ⇒
  unchanged (still accepts/refuses as today). Because the product has no path that makes `cmd.Env`'s PATH
  differ from ambient today (`childEnv` copies `os.Environ()` verbatim, so P8 has **no current effect** — the
  gate is green at HEAD by *coincidence*), the honest gate is likely a **unit/differential on the preflight
  logic** (or its `envValue`/`lookPathIn` helpers), not the black-box HTTP differential G-POT uses — the
  fresh reviewer decides the exact seam, black-box, from this spec.
- **Certifying mutant (owed at acceptance):** revert the preflight to read `os.Getenv("SCD_PYTHON")` / resolve
  the bare name against ambient `PATH` (the pre-remedy-2 behaviour) ⇒ the differential arm reds while the
  ambient==`cmd.Env` control stays green.
- **Coupling note (from the finding):** the finding says "couple with the `24PROV-P7` P1 build so P2 is fixed
  as P1 lands" — the false-close only *bites* if P1 injects `SCD_PYTHON`/`PATH` into `childEnv` at the Go seam
  (the natural Swift-avoiding P1). The prescribed P1 (`Anchors.swift launchctl setenv`, which becomes daemon
  ambient) does **not** trigger it. The grade is LOW/latent for exactly this reason. A fresh reviewer may gate
  the source-of-truth property now (it is a real correctness invariant regardless of P1), but should not
  over-state its current blast radius.
