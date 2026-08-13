# REPORT — `24PROV-P6` / `G-POI`: the appliance owns its ingestor

**Builder pass on `OPEN-FINDINGS` `24PROV-P6` (HIGH, REVIEWER lane), gated by `REVIEW-r106` as
`gates/provision-owns-its-ingestor` (`G-POI`), RED at authoring.** Both arms are now green.

| | |
|---|---|
| built | `embedded_ingestor.go` (NEW, `package superconductor` at repo root) + `cmd/scd/ingestor_bundle.go` (NEW) + one edit at `cmd/scd/provision_ingest.go` |
| property | provision resolves the ingestion program from the APPLIANCE ITSELF (embedded bytes), not the process CWD — cwd-independent |
| gate | `gates/provision-owns-its-ingestor` **ok 3.899s** — `TestGPOIa` (finding) PASS, `TestGPOIb` (control) PASS |
| owed mutant | **hand-verified to bite**: reverting the resolution to `filepath.Join("scripts","ingest.sh")` → G-POI-a RED, G-POI-b GREEN |
| neighbours | `gates/provision` livegate **ok 5.814s** (incl. `TestGProvA_IngestWiring`); `gates/provision` all 4 mutants still apply; `gates/provision-reopen` all 7 still apply |
| commit | `5b1f5a4e` (fix) |

## §1 What the defect was, in one line of placement

`provision_ingest.go` resolved the ingestor by the **relative** path `filepath.Join("scripts", "ingest.sh")`,
which resolves against the process CWD. Under `just run` the CWD is the repo root, so it resolved — but a
launchd-spawned field box has **CWD=/** (measured, prover pass 125), so `POST /v1/provision/ingest` failed at
program resolution (`/bin/bash: scripts/ingest.sh: No such file or directory`, exit 127), and the box `docs/00`
§1 says provisions itself could not find its own provisioner — nor perform the re-provision remedy it names to
an operator with no terminal (`docs/00` §5).

## §2 The fix — embedding, and why it is the ONLY thing that greens the authored gate

The gate's `bootFrom` builds `scd` into `t.TempDir()` and runs it there. **No `scripts/` sits beside the
binary, and the temp dir is not under the repo.** G-POI-a runs that binary from a *neutral* CWD. So no
filesystem-relative resolution — not CWD-relative, not `os.Executable()`-dir-relative, not a walk-up — can
find `scripts/ingest.sh` from G-POI-a's world. The only mechanism that makes the seam resolvable there is to
carry it **inside** the binary.

So the Go-free ingestion seam now travels embedded in `scd`:

- `embedded_ingestor.go` — `//go:embed scripts/ingest.sh` + `//go:embed ingestion/*.py`, and
  `ExtractIngestor(destRoot)` which materialises them preserving the `scripts/` + `ingestion/` layout
  `ingest.sh` depends on (it computes its own root as `dirname($0)/..` and runs `-m ingestion.ingest` from
  there). Lives at the repo root because `go:embed` cannot reach `..` — the root is the only directory with
  both `scripts/` and `ingestion/` as descendants. It imports stdlib only (depguard-clean).
- `cmd/scd/ingestor_bundle.go` — `extractBundledIngestor()` MkdirTemps a private dir this process owns,
  extracts into it, returns `(root, cleanup, err)`; cleanup removes it on the handler's return.
- `provision_ingest.go` — the relative join is replaced by `extractBundledIngestor()` + a fail-closed refusal
  if materialisation fails; **`ingestSh` keeps its name and the `exec.Command("/bin/bash", ingestSh, …)` line
  is preserved verbatim** so `gates/provision`'s `g-prov-a-not-spawned` anchor does not rot (verified).

The ingestion package is self-contained (imports are stdlib + intra-package only; it reads no data files of
its own, only the operator's corpus at runtime), so `ingestion/*.py` is a complete embed. `__pycache__` is not
embedded.

## §3 Commands run (verbatim intent)

```
go build ./...                                                   # rc 0
go vet . ./cmd/scd/                                              # clean
go test -tags "gate livegate" -p 1 ./gates/provision-owns-its-ingestor/ -run TestGPOI   # ok — both arms PASS
# owed-mutant hand-check: perl-revert ingestSh to filepath.Join("scripts","ingest.sh")
#   -> TestGPOIa FAIL, TestGPOIb PASS ; git checkout -- provision_ingest.go
./scripts/mutants.sh --verify-applies gates/provision           # all 4 apply (clean HEAD)
./scripts/mutants.sh --verify-applies gates/provision-reopen    # all 7 apply
go test -tags "gate livegate" -p 1 ./gates/provision/           # ok 5.814s
```

## HOLES — the highest-value output

1. **Mechanism divergence from the CONTRACT — flagged, not routed around.** `CONTRACT.md` §"The property"
   names the resolution mechanism as `core/bundlepath` / `os.Executable()`. But the gate as authored builds
   the binary into a temp dir with nothing beside it and runs it from a neutral CWD, so **no filesystem-path
   scheme (including `os.Executable()`-relative) can green G-POI-a** — the scripts are not beside the exe
   there. Embedding is the only mechanism that satisfies the authored gate. It satisfies the **frozen
   property** (resolve from the appliance itself, independent of the daemon's working directory) and the
   **owed mutant** (revert to the relative join) exactly. The gate is **not wrong** — its hermetic build
   correctly forbids a CWD/location crutch; it simply constrains the mechanism more than the prose suggested.
   Suggest the reviewer record in the CONTRACT change-log that the resolution is **by-embedding** (the
   property is frozen; the named mechanism was illustrative).

2. **Embedding also closes the UNSHIPPED leg — which changes the premise of that follow-on.** The CONTRACT
   leaves UNSHIPPED (`embed-helpers.sh` embeds no `scripts/`/`ingestion/` into the `.app`) as a distinct,
   uncovered leg. With this fix the appliance **no longer depends on the `.app` carrying `scripts/`** for
   provision — the seam is in the `scd` binary. A future UNSHIPPED gate should be authored against the new
   premise (does the *binary* carry the seam?), not the old one (does the `.app` copy `scripts/`?), or it will
   assert over a dependency the fix removed. **UNARMED** (`bundlepath.Compose` passes no
   `-provision-staging-dir` → 501) is untouched and still open.

3. **Extraction uses the system TMPDIR (`os.MkdirTemp("", …)`); field-box writability is unverified here.**
   No hardware in this loop. If the field box's `TMPDIR` (under the App Sandbox) is not writable, extraction
   fails and provision returns a **legible fail-closed 500** ("could not materialise its embedded ingestion
   program"), never a hollow success — but whether that path is ever hit is a LIVE/hardware question. Worth a
   look on the hardware day; if TMPDIR is a problem, extract under the run dir instead.

4. **Per-ingest extraction cost.** ~150 KB is written and removed on every `provision/ingest`. Provisioning is
   infrequent (`docs/01` §4, "provision while briefly online, then run dark"), so this is kept simple rather
   than cached; noted in case a future high-frequency caller appears.

## The owed certifying mutant (for the reviewer at acceptance)

The finding names it and I hand-verified it: change `ingestSh := filepath.Join(ingestorRoot, "scripts",
"ingest.sh")` back to `filepath.Join("scripts", "ingest.sh")` (drop the extract, e.g. `_ = ingestorRoot`).
Observed: **G-POI-a RED, G-POI-b GREEN**. The resolution point is the finding's exact axis.

## Not done by me (the rules)

`/v1/status exercised` is not applicable — this is a bug-fix to an existing endpoint, not a new registered
surface with a status hook; there is nothing new to mark `exercised`. `OPEN-FINDINGS` `24PROV-P6` Status stays
Dave's — untracked here. D0 not run: the tree is committed clean (D0 reds only over *uncommitted* product
change). The reviewer's mutant pass is what makes this green sufficient.
