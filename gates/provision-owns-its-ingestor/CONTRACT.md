# gates/provision-owns-its-ingestor — G-POI

**Finding:** `OPEN-FINDINGS.md` → `24PROV-P6` (HIGH, REVIEWER lane, gate first). Detail in
`AUDIT-FINDINGS-2026-08-11-PROVER125.md`.

**Authority:** `docs/00-PRODUCT.md` §1 (the box is a single unit that provisions itself while briefly online),
§5 (the field box has no terminal); `docs/07` §3 (the three provision routes are in scope as full substance).
Do not restate these; they govern.

## The property this unit freezes

**The appliance owns its ingestion program: provision resolves it from the box's own install location, not
from wherever the process happens to be standing.** A field box spawned by launchd gets `CWD = /` — measured
on this hardware (pass 125). Today `cmd/scd/provision_ingest.go` resolves the ingestor by the *relative* path
`filepath.Join("scripts", "ingest.sh")`, so `POST /v1/provision/ingest` on the field box fails to find its own
provisioner (`/bin/bash: scripts/ingest.sh: No such file or directory`, `exit status 127`), and the box that
`docs/00` §1 says provisions itself cannot ingest a corpus — nor perform the re-provision remedy `cmd/scd`
names to the operator on a box with no terminal.

This is the finding's **P4/P1**: the ingestion program must be resolved from the appliance's own location
(`core/bundlepath` / `os.Executable()`), so provision works **regardless of the daemon's working directory**.

## Why no existing arm and no mutant caught it

`gates/provision/g_provision_test.go` (`execCommand(root, bin, …)` → `cmd.Dir = repoRoot`) and
`gates/record-fault-destructive-route/harness_test.go` both spawn the daemon **standing in the repo root**, so
the relative path always resolves. **The arm supplies the box configuration it is grading over** (pass 122's
law, pointed at a working directory). A source mutant cannot help either: the defect is a CWD the *supervisor*
sets, not a branch in product source. The gate's whole content is therefore a **configuration differential** —
the daemon's working directory is the only axis that varies between the two arms.

## Gates (executable, `//go:build gate && livegate`)

Livegate: the positive control ingests a real corpus through the resident embedder (nomic-embed via Ollama),
exactly as `gates/provision` does. The **finding arm** does not need the embedder to go RED at HEAD (it fails
at program resolution, before any embedding) — but both arms are kept in one livegate file so the control's
green is produced on the same box, same run, same binary.

- **`TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus`** — the finding. Boots scd with `cmd.Dir` = a neutral
  temp dir (as launchd spawns it), supplies `--provision-staging-dir` (so the UNARMED leg is not what fails),
  POSTs a valid corpus. **PASS iff the corpus ingests (200 + staging chunks > 0).** RED at HEAD: 422, 0 chunks.
- **`TestGPOIb_RepoRootBoxIngests_control`** — the second half. Same binary, same corpus, `cmd.Dir` = repo
  root (as every existing arm supplies). **Must ingest (200 + chunks > 0)** — proves G-POI-a's RED is caused by
  the working directory, not by a broken corpus/pipeline/embedder. GREEN at HEAD and after the fix.

## Owed at acceptance — the certifying mutant

Named by the finding: after the fix resolves the ingestor from the install location, reverting that resolution
to `filepath.Join("scripts", "ingest.sh")` (the shipped line) must turn **G-POI-a** RED again while leaving
**G-POI-b** GREEN. (At authoring the defect is live, so G-POI-a is RED at HEAD with no mutant — the mutant is
owed only once the fix makes it a positive guard, the r97 law.)

## Legs deliberately NOT covered here (recorded, not buried)

`24PROV-P6` has three independently-fatal legs. This unit gates only the **UNFINDABLE** leg (relative-path
resolution), because it is the one with a deterministic in-test observable and a named certifying mutant.

- **UNARMED** (`bundlepath.Compose` = `{exe, "--run-dir", dir}` passes no `-provision-staging-dir` ⇒ 501
  "provision not configured"): a property of the composed argv the supervisor builds. Gating it means asserting
  over `core/bundlepath.Compose` + `cmd/superd` composition — a distinct seam; not this unit.
- **UNSHIPPED** (`scripts/xcode/embed-helpers.sh` embeds no `scripts/`/`ingestion/` into the `.app`): a
  property of the bundle, not observable from a `go test` (there is no `.app` here). Distinct unit.

Both are left for follow-on reviewer work; this gate's green does **not** attest them. P2 (a program-absent
refusal must name itself and not be laundered as mission-derived pipeline output) and P3 (a full-substance
route must be armed or the box must say so at boot) likewise follow the fix and are not gated here.

## Change log (docs/06 §3)

- **2026-08-13 — r107 (acceptance).** The resolution mechanism is **by-embedding**, not `os.Executable()`-dir
  resolution. §"The property this unit freezes" named `core/bundlepath` / `os.Executable()` as the mechanism;
  that phrasing was **illustrative**, and the builder flagged (`REPORT-24PROV-P6` HOLE 1) that the gate as
  authored — build the binary into a `t.TempDir()` with nothing beside it, run it from a neutral CWD — forbids
  **every** filesystem-relative scheme, `os.Executable()`-dir included (the scripts are not beside the exe
  there), so embedding is the only mechanism that greens G-POI-a. **The gate is not wrong and is not changed:**
  its hermetic build correctly forbids any location/CWD crutch. What is **frozen** is the property — provision
  resolves the ingestor from the appliance itself, independent of the daemon's working directory — and the
  **owed mutant** (revert to the relative `filepath.Join("scripts","ingest.sh")`); the fix
  (`embedded_ingestor.go`, `//go:embed`) satisfies both. This note records the clarification; no assertion or
  signature moved. The certifying mutant (`mutants/g-poi-a-resolve-the-ingestor-by-a-relative-path.sh`) is RED
  on the box (`--apply-live`, GREEN before the mutation).
