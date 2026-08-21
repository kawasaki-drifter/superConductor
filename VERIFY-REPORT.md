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

## 24SPILL-P2 — REPRODUCIBLE
Finding (prover pass 80, MED): `cmd/superd/main.go`'s `target.log` sink (the supervised child's diagnostic
stream) is one `O_APPEND` descriptor for the daemon's lifetime, shared by every incarnation, with no
rotation, no size cap, no truncation, no reaper. Measured (pass 80): `634 → 923` bytes across one
supervised restart, monotonic.

RE-MEASURED at HEAD (`19e5ba7b5`) by building real `cmd/superd` and driving it exactly as pass 80 did —
a crash-looping child (`/tmp/verify-p2/child.sh`: prints a canary line, `sleep 0.2`, exits) under
`SUPERD_TICK=100ms`, `SUPERD_HYST_N=1000`/`SUPERD_HYST_WINDOW=60s` (high enough that escalation never
stops remediation mid-measurement):
- `rd/target.log` after ~1 restart cycle: 60 bytes → after ~2 cycles: 120 bytes → after ~4 cycles: 240
  bytes. Monotonic growth, one canary line appended per restart, never truncated, no cap ever consulted.
- Killed that `superd` process and started a **fresh incarnation** (new PID, same run dir, same
  `SUPERD_TARGET_CMD`): the file continued from 240 → 330 bytes rather than resetting to 0 — confirms
  "restarts must accumulate rather than truncate" holds across daemon incarnations, not just child
  restarts within one process.
- Code inspection confirms why: `core/artefact.OpenAppend` (`core/artefact/open.go:94`) applies only the
  BR-7 entry-type precondition (regular-file-or-refuse) — no size argument, no bound anywhere in the
  function. `grep` across `cmd/superd/*.go` for `MaxSize|[Rr]otate|Truncate|maxBytes` finds nothing tied
  to `target.log` (the only `Truncate` in the file is `bootNoteName`'s *separate*, deliberately-bounded
  sink at `main.go:175` — a different file, not this one).
- The codebase names this as a live, acknowledged gap rather than an oversight: `cmd/superd/main.go:154-159`'s
  own comment reads *"24SPILL-P2 is the row for a sink that grows without limit, and it is OPEN and
  deliberately ungated (gates/operator-log H-oplog-4)"*, and `gates/operator-log/CONTRACT.md` §10 `H-oplog-4`
  states the omission is deliberate, held pending `24SPILL-P1`'s resolution choice (a size bound picked
  before that choice risks leaving un-shredded rotated segments, or reintroducing `24OPLOG-P1`'s
  "operator never sees it" via silent-delete rotation).

The leak reproduces verbatim on HEAD, unchanged in kind from pass 80's measurement — not stale, not
gated, and the tree itself documents it as still open.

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

## 24SPILL-P3 — STALE-FIXED
Finding (prover pass 80, MED): `cmd/superd/main.go:173-175`'s `log.Fatalf("opening supervised target log:
%v", err)` fired when the child diagnostic sink (`target.log`) was unopenable, before the child was ever
spawned. Measured (pass 80): sink unopenable → `EXIT=1`, 0 children spawned, and under the shipped launchd
plists (no `StandardErrorPath`, so superd's own fd 2 is the null device too — `H-oplog-2`) **no message
anywhere** — a silent boot loop under `KeepAlive`, unreadable on a box `docs/00` §5 forbids a terminal on.

RE-MEASURED at HEAD (`19e5ba7b5`) by building real `cmd/superd` and reproducing the finding's own scenario
directly (not via a gate — this row has no dedicated gate file; `main.go`'s own inline comments at
193-263 already narrate the fix, so this pass verified it by running the binary rather than trusting the
comment):
- Run dir `rd/target.log` created as a **directory** (unopenable, the finding's exact condition), stderr
  redirected to `/dev/null` (the finding's exact "shipped launchd plist" condition, `H-oplog-2`), a real
  child script (`/tmp/verify-p3/child.sh`, prints a canary and sleeps) as `SUPERD_TARGET_CMD`.
- Clean result: `ps aux` showed `child.sh` **running** (PID live, spawned — not the finding's `0`), `rd/`
  gained `served` and `flight.jsonl` (the appliance is actively supervising/serving), and — with stderr
  fully discarded, exactly as the finding measured — `rd/superd-boot.log` (mode `0600`) contained: *"2026-
  08-21T18:44:40Z superd: DEGRADED, SERVING: the supervised child's diagnostic sink
  /tmp/verify-p3/rd/target.log could not be opened (open …/target.log: is a directory) … This boot's child
  diagnostics are LOST … and this line is the record that they were. The appliance is serving: refusing to
  run because a log cannot be kept is 24SPILL-P3."*
- Both properties the finding named are inverted: children spawn (not 0), and the condition is recorded
  durably (`superd-boot.log`, a channel separate from both `target.log` and superd's own stderr) rather
  than "no message anywhere."
- Fix mechanism: `cmd/superd/main.go:264-280` replaced the `log.Fatalf` with a degrade-and-serve path
  (`diag = os.Stderr` on open failure) plus `noteBootCondition` (`main.go:174-189`, `artefact.OpenAppend`
  under BR-7, truncate-once-per-process so the sink named in `24SPILL-P2` isn't reintroduced unbounded).
  `gates/operator-log/CONTRACT.md` §10 `H-oplog-2`/amendment 1 (2026-08-01) documents this as the
  fail-closed-vs-degraded scope call, resolved toward "serve and say why."

The exact failure mode measured in pass 80 — silent death before spawn — no longer occurs; the daemon now
serves through the identical unopenable-sink condition and records it durably. Scratch cleaned
(`/tmp/verify-p3` removed).
