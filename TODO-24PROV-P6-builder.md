# TODO — 24PROV-P6 / G-POI (the appliance owns its ingestor)

Gated by REVIEW-r106 as `gates/provision-owns-its-ingestor` (`G-POI`), RED at authoring.
Baseline confirmed on this box: `go test -tags "gate livegate" -p 1 ./gates/provision-owns-its-ingestor/`
→ G-POI-a **FAIL** (422, 0 chunks), G-POI-b **PASS**.

## The property to green
`cmd/scd/provision_ingest.go:82` resolves the ingestor by the RELATIVE path
`filepath.Join("scripts","ingest.sh")` → resolves against process CWD. A launchd field box has CWD=/
(pass 125) ⇒ cannot find its own provisioner. Fix: resolve the ingestion program from the appliance
itself, independent of the daemon's working directory.

## Why embedding, not os.Executable-relative
The gate (`bootFrom`) builds `scd` into `t.TempDir()` and runs it there — **no `scripts/` sits beside the
binary**, and the temp dir is not under the repo. So NO filesystem-relative scheme (cwd OR exe-dir OR
walk-up) can find `scripts/ingest.sh` from G-POI-a's neutral CWD. The only mechanism that greens the
authored gate is to carry the seam INSIDE the binary (`go:embed`) and materialise it per-ingest into a
dir this process owns. This also satisfies the owed mutant exactly: reverting to
`filepath.Join("scripts","ingest.sh")` re-reds G-POI-a (cwd=neutral) while leaving G-POI-b (cwd=repoRoot)
green. (Mechanism note for the reviewer goes in REPORT HOLES — CONTRACT names `bundlepath`/`os.Executable`
as the mechanism; the gate's hermetic build forces embed. Property is unchanged & better served.)

## STATUS: GREEN, committed 5b1f5a4e. Report written. Stopping for the reviewer's mutant pass.

## Plan
1. [x] Root package file `embedded_ingestor.go` (`package superconductor`): `//go:embed scripts/ingest.sh`
       + `//go:embed ingestion/*.py`; `ExtractIngestor(destRoot)` writes the seam preserving the
       `scripts/`+`ingestion/` layout ingest.sh expects (`dirname($0)/..`, `-m ingestion.ingest`).
       ingestion is self-contained (stdlib + intra-pkg only — verified) so *.py is complete.
2. [x] `cmd/scd/ingestor_bundle.go`: `extractBundledIngestor() (root, cleanup, err)` — MkdirTemp + extract.
3. [x] `cmd/scd/provision_ingest.go:82`: swap the relative join for extract+resolve. **KEEP `ingestSh` as
       the var name and the exec line verbatim** — `g-prov-a-not-spawned` anchors on
       `cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath)`.
4. [x] `go build ./...`; run G-POI gate; commit at green.
5. [x] Regression: `--verify-applies gates/provision` + `gates/provision-reopen` (their mutants anchor on
       lines I preserve). Run `gates/provision` livegate (green after fix). Guard D0 (commit).
6. [x] REPORT-24PROV-P6-builder.md with HOLES (mechanism divergence; UNARMED/UNSHIPPED legs still open;
       temp-dir extraction location).

## HOLES
- (to fill) mechanism divergence embed vs bundlepath.
- (to fill) extraction uses system TMPDIR; field-box TMPDIR writability unverified here.
