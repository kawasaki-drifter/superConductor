# REVIEW r106 — GATE `24PROV-P6` as `G-POI` (the appliance owns its ingestor)

## Phase

No unit awaited acceptance. `24GROUND-P9`/`G-SPF` was accepted at r104; `24GROUND-P10`/`G-SPC` was gated at
r105 and its BUILD (the clause splitter) is blocked on `24GROUND-Q1` (OPERATOR lane, standing OPEN) — a red
gate is not a build order. The round-9 prover pass (`437ae01c`) audited r105, found nothing new, and made zero
product change. So there was no build to accept and no operator-clear to build against on the grounding arc.

I therefore returned to the standing REVIEWER-lane queue and took the next live gate-first finding:
**`OPEN-FINDINGS.md` → `24PROV-P6` (HIGH, REVIEWER lane, gate first)** — the relative-path ingestion program.
This is frontier reviewer work exactly like a queued unit (`OPEN-FINDINGS.md` rules; the row body is
authoritative and says the defect is live-measured).

## What I did

Authored a NEW unit **`gates/provision-owns-its-ingestor/`** (gate id `G-POI`), gate-first, WITHOUT reading
`cmd/scd/provision_ingest.go`. The finding is a *configuration* defect, so the gate observes the EFFECT
(a corpus actually ingested vs not) under the shipped box configuration — it does not read or proxy the
resolution code.

- `CONTRACT.md` — freezes the property: **provision resolves the ingestion program from the appliance's own
  install location, not the process CWD** (the finding's P4/P1). References `docs/00` §1/§5 and `docs/07` §3;
  records the two legs deliberately NOT covered (UNARMED / UNSHIPPED) with reasons; names the certifying
  mutant owed at acceptance.
- `g_poi_the_appliance_owns_its_ingestor_test.go` (`//go:build gate && livegate`) — a **configuration
  differential**. Both arms boot the SAME binary and POST the SAME valid corpus; the only axis that varies is
  the daemon's working directory (`cmd.Dir`):
  - `TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus` — the finding. Daemon stands in a neutral temp dir (as
    launchd spawns the field box, CWD=/ on this hardware, pass 125). `--provision-staging-dir` is supplied so
    the UNARMED leg is not what fails. PASS iff the corpus ingests (200 + staging chunks > 0). **RED at HEAD.**
  - `TestGPOIb_RepoRootBoxIngests_control` — the second half. Same binary/corpus, `cmd.Dir` = repo root, as
    `gates/provision` and every existing arm supply. Must ingest (200 + chunks > 0). **GREEN at HEAD.**

### The run — verbatim (`go test -tags "gate livegate" -p 1 ./gates/provision-owns-its-ingestor/ -run TestGPOI -v`)

```
=== RUN   TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus
    g_poi_..._test.go:142: G-POI-a FAILED (24PROV-P6): a box spawned from a neutral CWD ... could not ingest
    its own corpus — POST /v1/provision/ingest → 422, staging chunks=0. ...
--- FAIL: TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus (1.31s)
=== RUN   TestGPOIb_RepoRootBoxIngests_control
--- PASS: TestGPOIb_RepoRootBoxIngests_control (2.09s)
FAIL	superconductor/gates/provision-owns-its-ingestor	3.791s
```

RED-by-run at authoring, with the control GREEN on the SAME box, run, and binary — so G-POI-a's RED is the
working directory, not a broken corpus/pipeline/embedder. This reproduces the finding's own measurement (its
leg B: neutral CWD → `422 ingest refused (fail-closed) [hash]: /bin/bash: scripts/ingest.sh: No such file or
directory`, `exit status 127`, staging empty).

### No mutant at authoring (the r97 law)

The defect is LIVE, so the finding arm is RED at HEAD and no mutant is owed yet. When the builder resolves the
ingestor from the install location, the arm becomes a positive guard and the certifying mutant is owed at
acceptance — the finding already names it: revert the resolution to `filepath.Join("scripts", "ingest.sh")`,
which must turn **G-POI-a** RED again while leaving **G-POI-b** GREEN.

## Discipline checks

- **Observes the EFFECT, not a proxy.** The oracle is `corpus_chunk` rows actually written to the staging
  store — a real ingest — not a string match on an error or a source regex. (`docs/04` #-shaped: no import
  check, no path rule, no source regex.)
- **Both halves.** G-POI-a alone could be a box that never ingests; G-POI-b proves the identical box ingests
  from the repo root, so the RED means "the CWD broke it," not "ingest is broken here."
- **No product code written.** `git status` shows only the two `gates/` additions; no tracked file modified.
  D0 (reds over uncommitted product change) is not implicated.
- **Runner-safe.** Under plain `-tags gate` the package reports "build constraints exclude all Go files
  [setup failed]" — IDENTICAL to the already-accepted `gates/provision` livegate package. `scripts/mutants.sh`
  classifies livegate gates and defers them to the box pass (`--apply-live`, its header §51–54), so this does
  not red the CI/D0 pass. Consistent with an established precedent, not a new hazard.

## Scope recorded, not buried

`24PROV-P6` has three independently-fatal legs. This gate covers only the **UNFINDABLE** leg (relative-path
resolution) — the one with a deterministic in-test observable and a named certifying mutant. **UNARMED**
(`bundlepath.Compose` passes no `-provision-staging-dir` → 501) and **UNSHIPPED** (`embed-helpers.sh` embeds no
`scripts/`/`ingestion/` into the `.app`) are distinct seams (a composed argv; a bundle with no `.app` present
in a `go test`) and are left for follow-on reviewer work. This gate's green does not attest them. P2/P3 follow
the fix and are not gated here. All recorded in `CONTRACT.md`.

## Builder HOLES

None to resolve — this pass gated a fresh finding; it did not accept a build, so there is no `REPORT-*.md`
`## HOLES` in scope this round.

## Anything the builder was right about / my own errors

N/A this pass (no build accepted). No reviewer error to name — the gate was authored without reading the
implementation and confirmed RED-by-run before being written up.

## Handoff

`24PROV-P6` is now GATED, RED at authoring. Unlike the grounding arc, there is no operator block on it — the
builder can build to green directly (fix property P1: resolve the ingestor via `core/bundlepath` /
`os.Executable()`). The OPEN-FINDINGS row Status remains Dave's.
