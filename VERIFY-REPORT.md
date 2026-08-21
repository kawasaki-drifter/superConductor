# VERIFY-REPORT — SPILL/STAGE re-measurement (prover appends; operator adjudicates closes)

Each entry: a finding re-measured against HEAD. STALE-FIXED → operator closes it in OPEN-FINDINGS.md.
REPRODUCIBLE → stays a real open finding. BLOCKED → needs a live box / harness; operator decides.

## 24SPILL-P5 — STALE-FIXED
Wall (core/opaque) v2 closure. Re-measured 0 leaks across all 7 v1 routes (struct{r Ref} %v/%+v/%#v, nested,
ptr, []hidden, errwrap); gates/opaque implements the {verb}×{container}×{exported,UNEXPORTED} matrix, green.
Closed by operator (commit 761c644f6).

## 24SPILL-P43 — STALE-FIXED
withheldEngineWords seam now on every call site (store.go:196/245/465/612/741, sealed_open.go:148/389, etc.);
P46's own text confirms "P43 CLOSED THE SEAM'S CALL-SITE AXIS." Closed by operator (commit 70e7dc82d).

## 24SPILL-P17 — STALE-FIXED
Sixth egress (ollama ls, vendored binary) no longer invoked; run.sh replaces it with a pinned curl to
/api/tags. Closed by operator (commit 3292b9895).

## 24SPILL-P1 — STALE-FIXED
Finding (prover pass 80, HIGH): a classified PDF's full path, refused by `ingest.py`'s text-only path,
landed verbatim in `superd`'s `runDir/target.log` (mode 0644, plaintext, outside the seal, unreachable by
zeroize's three key halves) — measured end-to-end on the shipped binaries.

RE-MEASURED at HEAD (`19e5ba7b5`) by running the finding's own gate as an executable probe — real
`cmd/superd` supervising a real `cmd/scd` built from HEAD, driven over its own loopback API, a document
named with a canary (`OPLOG-C-MISSION-DOCUMENT-IDENTITY-CANARY-4b7e21d0.pdf`) posted to
`/v1/provision/ingest`:
`go test -tags gate -count=1 ./gates/operator-log/... -run TestGOPLOGc -v`
- Clean run: `TestGOPLOGc_...` PASS — "the product handled the document (HTTP 422), wrote 1332 bytes of
  diagnostics, and carried the document's identity into none of them." Walked every file under both run
  dirs (`superd-run`, `scd-run`) plus the daemon's own stdout/stderr stream for the canary — zero hits.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/operator-log/mutants/goplog-c-24spill-p1-as-it-shipped.sh`, which reinstates the exact shipped
  defect (`cmd/scd/provision_ingest.go`'s `log.Printf(..., pipeline)` → `log.Printf(..., string(out))`,
  i.e. logs the raw pipeline output instead of the `opaque.Wrap`ped `Ref`). Re-ran the identical gate:
  FAILED, and reproduced pass 80's exact leak — `superd-run/target.log`, mode `-rw-r--r--`, containing
  `"...scd: provision/ingest REFUSED (fail-closed): exit status 1 ... ingestion: …"` with the canary
  filename in the clear. Reverted the mutant (`git checkout -- cmd/scd/provision_ingest.go`); gate green
  again.
- Fix mechanism: `core/opaque.Ref` (added for this row) — a closure-carried, non-reflectable wall (the
  reflection bypass that broke the first version was itself found and closed under `24SPILL-P5`/pass 81,
  independently re-verified STALE-FIXED above). Both call sites the finding named are wrapped at HEAD:
  `cmd/scd/provision_ingest.go:205` (the ingest pipeline's `CombinedOutput`, the site this gate exercises)
  and `cmd/scd/verbs.go:485` (dropped-chunk id/reason on the ask path) — inspected, not independently
  gate-exercised by this pass.

The leak no longer reproduces on the route the finding measured, and reinstating the finding's own exact
edit is what turns the gate red — the gate is discriminating, not vacuous.

## 24SPILL-P46 — REPRODUCIBLE
SQLite sentence-axis: withheldEngineWords' discriminator is strings.Contains over 4 image-refusal sentences;
every other engine sentence walks through all call sites. Live frontier. Fix: withhold by engine-error TYPE.

## 24SPILL-P47 — REPRODUCIBLE
Instance of P46: OpenSealed's boot corruption sentence ("database disk image is malformed") is not one of the
4 sampled sentences, so it leaks despite being on the seam. Fixes with P46.

## 24STAGE-P1 — STALE-FIXED
Finding (prover pass 37, HIGH): the promoted staging corpus (`<staging>/corpus.db`, written by
`os.Rename` in `provision_ingest.go`) had no destroyer — `ReopenCorpus`'s six fail-closed exits all sat
upstream of the one `ShredCorpusFile` call, no crypto-shred half named the staging dir, and nothing at
boot swept it. Measured (pass 37): a corrupt-corpus reopen refused, the staging canary stayed readable,
and the full zeroize composition still answered `200 {"zeroized":true}`.

RE-MEASURED at HEAD (`bc5705540`) by running the finding's own probe as an executable gate — real
`OpenSealed`, real hdiutil RAM scratch, not skipped:
`go test -tags gate ./gates/zeroize-staging/... -run . -v`
- `TestG_STG_d_ZeroizeCoversThePromotedCorpus` — corrupt corpus drives `ReopenCorpus` into a fail-closed
  exit (verified it actually failed), then fires `cryptoshred.Shred(ss.ShredHalf(), knowledge.StagingHalf(stagingDir))`
  (the operator's real zeroize composition). PASS: the staging canary is unreadable after — the exact
  inverse of pass 37's `Survived=[]` + canary-still-readable result.
- `TestG_STG_f_FailedReopenDestroysThePromotedCorpus` — same fail-closed reopen, no zeroize call at all:
  `ReopenCorpus` itself destroys the promoted corpus on every exit now (via a `defer`d `ShredCorpusFile`
  in `services/knowledge/sealed_open.go:150`, added over every one of the six refusals). PASS.
- `TestG_STG_e_BootSweepsAbandonedStagingCorpus` — a canary-bearing corpus left in the staging dir by a
  "prior run" (process-death-before-reopen, pass 37's other named gap), then a real sealed `scd` boot.
  Log: "the sealed boot swept 2 abandoned staging artefacts". PASS. Wired at `cmd/scd/main.go:558-564`
  (unconditional boot sweep of `provisionStagingDir` before anything serves).

All three fix properties CONTRACT.md §2 requires (the fourth crypto-shred half at `main.go:834-836`
`knowledge.StagingHalf(*provisionStagingDir)`, the reopen-destroys-on-every-exit at
`sealed_open.go:89-161`, and the boot sweep at `main.go:558-564`) are present and wired at HEAD, and the
gates that replicate pass 37's exact measurement (corrupt-corpus fail-closed exit → canary check →
composition verdict) all PASS, not skip. The leak no longer reproduces.
