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

## 24SPILL-P4 — STALE-FIXED
Finding (prover pass 81, LOW on reach / HIGH value+channel): `services/knowledge/store.go`'s
`retrieveCorpus` bare-returned `chunkSources`'s error, and `chunkSources` composed
`fmt.Errorf("… for chunk %q: %w", out[i].ID, err)` — the chunk id landing unconditionally in an error
string (not a format argument, so b50's call-site sweep couldn't see it), reaching `cmd/scd`'s
`log.Printf("scd: queryAwareRetrieve: %v", err)` (`verbs_prod.go:161`) and thence `runDir/target.log`
outside the seal, surviving zeroize.

RE-MEASURED at HEAD (`02aa04e9b`) by running the finding's own gate as an executable probe — real
`services/knowledge.Store` driven through the real ingestion seam (`scripts/ingest.sh`), a fixture document
with a canary name, then 16 storage-object removals (before/after `Open`) exercising the same "later read
fails" shape pass 81 measured:
`go test -tags gate -count=1 ./gates/knowledge-spill/... -run . -v`
- `TestGKSPa_NoErrorFromTheCorpusReadPathEmbedsACorpusIdentifier` — PASS. Control: ordinary ask returns 3
  chunks, fixture document's name present. 11/16 injected faults produced an error; **none** of the 11
  carried the chunk id, doc id, or provenance string — every corpus-read-path error rendered as
  `[mission-derived value withheld (24SPILL-P1): N bytes, 1 line(s), handle=…]`, including the exact
  after-`Open`-remove-`corpus_chunk_source` case pass 81's transcript describes.
- `TestGKSPb_NoErrorFromTheCorpusReadPathEmbedsACorpusCell` — PASS, same withholding across 8 poisoned
  integer cells, 6 producing errors.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/knowledge-spill/mutants/gksp-a-24spill-p4-as-it-shipped.sh`, which reinstates the exact shipped
  line at `store.go`'s per-source-read call site (`return nil, fmt.Errorf("knowledge: loading per-source
  locators for chunk %q: %w", out[i].ID, err)`, `retrieveCorpus`'s bare-return replaced with the composing
  form). Re-ran: **FAILED**, and reproduced pass 81's exact leak verbatim — `knowledge: loading per-source
  locators for chunk "d8b0be5030…": …` with the real chunk id (a `sha256` of chunk text, per the gate's own
  correction of the row's transcript) in the clear, control and anti-vacuity clauses both still holding.
  Reverted the mutant (`git checkout -- services/knowledge/store.go`); gate green again.
- Fix mechanism: `corpusReadFailure`/`corpusReadError` (`store.go:838-904`) — the corpus-read path now
  composes its OWN failures at the point that holds the identity (`chunkSources`, which `corpusReadError`'s
  doc comment names as deliberately "one package earlier than b50 placed it"), wrapping the identity in
  `opaque.Wrap` before any caller (including `queryAwareRetrieve`) ever sees the string. `retrieveCorpus`
  now bare-returns `chunkSources`'s already-withheld error instead of composing its own `%q`.

The leak no longer reproduces on the route the finding measured, and reinstating the finding's own exact
edit is what turns the gate red — the gate is discriminating, not vacuous. Scratch: none left (gate manages
its own tmp DB/fixtures internally).

## 24STAGE-P2 — STALE-FIXED
Finding (prover pass 37, MED): `cmd/scd/provision_ingest.go`'s three staging-temp cleanup call sites
(`:53`/`:60`/`:67` at HEAD `24a39f6`) did `_ = os.Remove(tmpPath)` on the ingestion program's plaintext
temp corpus — no sidecar named, no overwrite, error discarded. Measured (pass 37): a sqlite writer
SIGKILLed mid-transaction left `corpus.db.staging-wal` (1330792 bytes, canary_hits=476, mode `-rw-r--r--`)
readable on durable storage with the mission's document text recoverable via `strings`.

RE-MEASURED at HEAD (`e85c9f338`) two ways:

1. **The dedicated gate**, written before any implementation existed, against the finding's own scenario:
   `go test -tags gate -count=1 ./gates/zeroize-staging/... -run 'TestG_STG_a_ShredStagingDirDestroysEverything|TestG_STG_b_UnshreddableArtefactIsReported' -v`
   — both PASS. `TestG_STG_a` plants all six staging artefacts (`corpus.db`, `corpus.db-wal/-shm`,
   `corpus.db.staging`, `corpus.db.staging-wal/-shm`) each carrying the mission canary, confirms all six
   are observed present, runs the product's real destruction, and asserts zero canary hits survive.

2. **Independent probe against the exact function the real call sites reach** (not just the gate's own
   helper): built a standalone Go program (module-local `replace` into this repo) that imports
   `superconductor/services/knowledge` directly, reproduces `provision_ingest.go`'s own path arithmetic
   (`tmpPath := stagePath + ".staging"`), plants `corpus.db.staging` + `-wal`/`-shm`/`-journal` sidecars
   each carrying a fresh canary (`STG-P2-VERIFY-CANARY-classified-paragraph-9f21`), then calls
   `knowledge.ShredCorpusFile(tmpPath)` — the identical call at `provision_ingest.go:76/182/234`. Result:
   returns `<nil>`, all four artefacts gone from disk, zero canary hits.
   - **Confirmed discriminating, not vacuous**: re-ran the identical probe with the finding's own exact
     shipped defect substituted (`_ = os.Remove(tmpPath)` in place of the `ShredCorpusFile` call) — the
     `-wal`/`-shm`/`-journal` sidecars survived with the canary intact, reproducing pass 37's leak
     verbatim (only the unsidecared main file was removed).
- Fix mechanism: `knowledge.ShredCorpusFile` → `shredDBFiles` → `shredFile` (`services/knowledge/seal_db.go:647-664`),
  which walks `dbWorkingSet(path)` (main file + `-wal`/`-shm`/`-journal` + appliance working copies),
  overwrites each with `crypto/rand` before unlinking, and joins every survivor's error rather than
  discarding it — closing all three defects the finding named in one call. All three call sites named by
  the finding (`provision_ingest.go:76`, `:182`, `:234`) now route through it; verified by direct grep, not
  inference. The file itself carries an inline `OPEN-FINDINGS 24STAGE-P2` comment narrating the same fix.

The leak no longer reproduces on the function the real call sites use, and reinstating the finding's own
exact edit reproduces the leak — the probe is discriminating. Scratch cleaned (`/tmp/verify-p2-probe` removed).

## 24STAGE-P3 — STALE-FIXED
Finding (prover pass 38, HIGH): `services/knowledge/staging_shred.go`'s traversal classified every entry by
`info.IsDir()` alone, so a symlink was taken to be the plaintext it names. Three measured effects: (1) a
`--provision-staging-dir` whose final component is a symlink gave `Destroy()=nil` (unlinked only the link),
`Gone()=(true,nil)` (re-walk saw `ErrNotExist` and read it as absence), `cryptoshred.Shred=nil`, `200
{"zeroized":true}`, while `<target>/corpus.db` stayed `readable=true canary=true`; (2) a symlink *inside* the
staging dir had its target overwritten with random bytes **outside** the directory the function is scoped to
(measured: an operator's 83-byte file destroyed); (3) the new boot sweep silently deleted the operator's
staging path at every boot when it was a symlink.

RE-MEASURED at HEAD (`f5f027530`) by running the unit's own gates — written directly against this finding's
three effects — as executable probes, not by inspecting the (now extensive, 1200+-line) rewrite of
`staging_shred.go`:
`go test -tags gate -count=1 ./gates/zeroize-staging/... -run 'TestG_STG_g|TestG_STG_h|TestG_STG_i' -v`
- `TestG_STG_g_ASymlinkedStagingPathIsNotAVanishedCorpus` (effect 1) — PASS.
- `TestG_STG_h_TheShredDoesNotReachOutsideTheStagingDir` (effect 2) — PASS.
- `TestG_STG_i_TheBootSweepDoesNotDeleteTheOperatorsStagingPath` (effect 3, both the ordinary-directory and
  symlinked-path sub-cases) — PASS.
- **Confirmed discriminating, not vacuous**: applied
  `gates/zeroize-staging/mutants/g-stg-h-a-symlink-is-the-plaintext-it-names.sh`, which reinstates the exact
  shipped defect across all three defensive sites the fix later added (classification back to `!info.IsDir()`
  in `staging_shred.go`, the destruction's open flags back to no `O_NOFOLLOW` in `staging_links_unix.go`, and
  the destruction resolving the collected pathname again instead of through the pinned root). Mutant applied
  cleanly (compiled). Re-ran the identical gate: `TestG_STG_h` **FAILED**, reproducing pass 38's exact leak
  verbatim — *"the operator's file at .../operator/notes.txt was OVERWRITTEN (83 bytes, want the original
  83) — shredFile opens O_WRONLY to overwrite and open(2) follows the symlink … Reported nil (err=<nil>).
  Measured verbatim by prover pass 38."* `TestG_STG_g`/`TestG_STG_i` stayed green under this one mutant (each
  has its own dedicated mutant — `g-stg-g-...`, `g-stg-i-...` — not re-applied this pass). Reverted
  (`git checkout -- services/knowledge/staging_shred.go services/knowledge/staging_links_unix.go`); gate green
  again.
- Fix mechanism: the traversal now classifies entries by KIND, not `IsDir()` (`stagingScan`/`classifyLink`,
  `entryKindName`), a symlink whose target lies outside the root is refused rather than followed
  (`classifyLink`'s `default` arm), the destruction opens through a pinned `os.Root` (`os.OpenRoot`, obligation
  11) which itself refuses an escaping name, and the destruction's own open carries `O_NOFOLLOW`
  (`staging_links_unix.go`) — three independent sites, each named in the mutant that reinstates the finding.
  The boot sweep (effect 3) resolves the staging path the same way before sweeping (`resolveStagingRoot`).

All three effects the finding measured are inverted at HEAD and the gates that replicate them are
discriminating (RED on the finding's own exact regression, GREEN at HEAD). The leak no longer reproduces.

## 24STAGE-P5 — STALE-FIXED
Finding (prover pass 40, HIGH): `services/knowledge/seal_db.go`'s `shredFile` did `buf := make([]byte,
fi.Size())` — one allocation of the artefact's APPARENT size, filled from `crypto/rand`, over all five
production call sites (boot sweep, `/v1/operator/zeroize`'s staging half, every `POST /v1/provision/ingest`,
`sealed_open.go:87`). Measured (pass 40): peak RSS tracked apparent size exactly over sparse artefacts
occupying 0 bytes on disk (64 MB->74.6 MB … 8 GB->8212.6 MB, all returning `<nil>`); past the allocator it was
`panic: makeslice: len out of range` with no `recover()` anywhere in `cmd/scd`/`services/knowledge`/
`core/cryptoshred`. Three named effects: (a) BOOT — `scd` dies at `main.go:120` before it binds, a permanent
crash loop with the plaintext untouched; (b) ZEROIZE — the staging half runs LAST, so the key halves have
already been destroyed when it dies, and the operator receives a bare `EOF` (no status, no survivor list);
(c) the composition's report ("the destroyer died holding the pen") was named as unassembled for ALL FOUR
halves, not just this one — the longest-reach sub-property, about `core/cryptoshred` itself, not about buffer
sizing.

RE-MEASURED at HEAD (`a4dccbf12`) by running all three dedicated gates as executable probes, one per named
effect, plus a fourth confirming the composition-level fix:

1. **Cost bound** (effect: unbounded allocation): `go test -tags gate -count=1 ./gates/zeroize-plaintext/... -run TestGPTj_ -v`
   — PASS. A 512 MiB sparse artefact (4096 bytes on disk) costs no more allocation than a 64 KiB one (bound
   8 MiB, generous by two orders of magnitude), and the artefact is still fully destroyed (anti-vacuity half
   in the same subtest).
2. **Boot-path refusal, not a dead appliance** (effect a): `go test -tags gate -count=1 ./gates/zeroize-staging/... -run TestG_STG_l_ -v`
   — PASS, both subtests: an unprocessable artefact is refused-and-named with the appliance surviving, and an
   ordinary large-but-legitimate artefact is still destroyed and reported clean.
3. **The composition's report survives a half that dies** (effect b/c, the longest-reach sub-property, gated
   at `core/cryptoshred` itself rather than at `services/knowledge`): `go test -tags gate -count=1 ./gates/zeroize-shred/... -run TestGShredI_ -v`
   — PASS, all three subtests: a `Destroy` that panics becomes a named survivor and every half after it still
   runs; an observation that panics is never read as an absence; a composition whose halves all return
   cleanly still reports `nil`.
4. **Confirmed all three gates have teeth, not just inspected the fix** — applied each named mutant and
   re-ran the identical gate:
   - `gates/zeroize-plaintext/mutants/g-pt-j-the-buffer-is-the-artefact.sh` (reinstates
     `buf := make([]byte, fi.Size())` verbatim): `TestGPTj_` **FAILED**, reproducing pass 40's exact numbers —
     "64 KiB artefact -> 70752 bytes allocated, 536870912-byte artefact -> 536881296 bytes allocated (occupies
     4096 bytes ON DISK), difference 536810544, bound 8388608." Reverted
     (`git checkout -- services/knowledge/seal_db.go`); green again.
   - `gates/zeroize-shred/mutants/g-shred-i-the-destruction-is-not-caught.sh` (removes the `recover()` around
     a half's `Destroy`): `TestGShredI_` **FAILED** on the first subtest with the finding's own words verbatim
     — *"the panic ESCAPED cryptoshred.Shred … the key is gone and the plaintext is not … EOF at
     /v1/operator/zeroize, no status, no body, no survivor list, and at the BOOT call site … no recover at
     all, so scd dies before it binds."* Reverted (`git checkout -- core/cryptoshred/cryptoshred.go`); green
     again.

Fix mechanism, two independent sites named by the finding's own two axes: `overwriteInWindows`/
`overwriteInfeasible` (`seal_db.go:561-654`) bound the per-artefact working set to a fixed window and refuse
(rather than allocate) an artefact this volume cannot process — the cost axis; and `cryptoshred.Shred`'s
`attempt`/`observe` wrappers (`core/cryptoshred/cryptoshred.go:148-169`) recover a panic from ANY half's
`Destroy` or `Gone` into a typed `deathError` survivor, so every half is still attempted and the report is
still assembled even when one half dies mid-flight — the composition axis the finding said "currently holds
for ZERO of the four halves." All three effects are inverted at HEAD, and reinstating either half of the
finding's own exact regression is what turns its gate red — both gates are discriminating, not vacuous. No
scratch left (`/tmp`, nothing written this pass).

## 24STAGE-P4 — STALE-FIXED
Finding (prover pass 39, HIGH): `services/knowledge/staging_shred.go`'s traversal classified an entry as
mission plaintext by `IsRegular()` alone, and containment (`withinDir`) was applied only to symlink targets —
never to link COUNT. `os.Link` instead of `os.Symlink` (one character in the plant) put an operator file
outside the staging dir under a second name inside it. Measured (pass 39): the shred overwrote the operator's
outside file with random bytes through the shared inode, `Gone()=(true,nil)`, and `/v1/operator/zeroize`
answered `200 {"zeroized":true}` over the wreckage. Filed as *"REVIEWER lane, BEFORE any fix exists"* —
its own gate, `gates/zeroize-staging/g_stg_hard_link_test.go` (G-STG-j), was written directly against this
row ahead of any implementation.

RE-MEASURED at HEAD (`e208acc52`) by running that gate as an executable probe — real `cryptoshred.Shred` over
`knowledge.StagingHalf`, a real `os.Link` from inside the staging dir to a real file outside it (the finding's
exact plant, not a stand-in):
`go test -tags gate -count=1 ./gates/zeroize-staging/... -run TestG_STG_j -v`
- `a_hard_link_out_of_the_staging_dir_is_not_destroyed_through` — PASS. The operator's outside file survives
  byte-identical; `Shred` returns a non-nil refusal naming the entry (`corpus.db.staging`); the ordinary
  mission corpus beside it is still destroyed (anti-vacuity half).
- `ordinary_single_named_artefacts_are_still_destroyed_and_reported_clean` — PASS (control: a staging dir with
  only single-named artefacts still shreds clean and reports `nil`).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/zeroize-staging/mutants/g-stg-j-24stage-p4-as-it-shipped.sh`, a two-site mutant that removes both the
  traversal's post-walk containment check (`containmentRefusal`, `staging_shred.go:461`) and the destruction's
  own link-count refusal (`descriptorRefusal`/`hardLinkCount`, `seal_db.go:516` / `staging_links_unix.go:186`).
  Re-ran the identical gate: **FAILED**, reproducing pass 39's exact leak verbatim — *"the operator's file …
  was OVERWRITTEN with random bytes (158 bytes now, want the original 158), and the zeroize reported <nil>
  (Survived=[])."* Reverted (`git checkout -- services/knowledge/staging_shred.go services/knowledge/seal_db.go`);
  gate green again.
- Fix mechanism: containment is now decided by INODE, not PATH, at two independent sites — the traversal
  tallies every name found under the root per-inode and refuses an entry whose name count exceeds what the
  walk itself accounted for (`containmentRefusal`, re-anchored 2026-08-04 per an inline comment citing
  `24SPILL-P19`'s census work), and the destruction independently re-decides the link count on the OPEN
  DESCRIPTOR before writing (`descriptorRefusal` via `hardLinkCount`, added for `24STAGE-P6`) — so a hard link
  that slips past one site is still caught at the other, which is why the mutant had to remove both to turn
  the gate red.

The leak no longer reproduces on the exact plant the finding measured, and reinstating the finding's own
regression (both sites) is what turns the gate red — the gate is discriminating, not vacuous.

## 24SPILL-P6 — STALE-FIXED
Finding (prover pass 82, MED/HIGH): `services/guard`'s `Guardrail` holds `slog.Default()`, which resolves
through `log/slog` to `os.Stderr` — fd 2, which `cmd/superd` redirects to `runDir/target.log`. Two arms of
`content_ollama.go`'s `Classify` composed the guard HOST's bytes (the assembled answer being classified,
mission-derived) straight into the error `content.go`'s `Screen` then logs: (1) a reply outside the guard's
declared `{safe,unsafe}` vocabulary restated the content verbatim, capped at 120 bytes but a cap is not a
perimeter; (2) a non-200 from the guard host put the WHOLE response body in, uncapped. Measured (pass 82): an
89-byte mission string landed intact on the durable channel via arm 1; arm 2 had no cap at all.

RE-MEASURED at HEAD (`c68c9c86f`) by running the finding's own dedicated gate, `gates/durable-channel`
(`G-DUR-a`/`G-DUR-b`, written by the reviewer directly against this row, r49-r50), as an executable probe —
real `guard.NewLlamaGuard` + real `guard.NewGuardrail`, a real subprocess child with `cmd.Stdout`/`cmd.Stderr`
wired to a captured file exactly as `cmd/superd` wires `target.log`, only the Ollama host faked:
`go test -tags gate -count=1 ./gates/durable-channel/... -run . -v`
- `TestGDURa_NoBytesFromOutsideTheApplianceReachTheDurableChannelUnwithheld` — PASS, all 5 arms: guard
  answers safe (clean, 5 bytes), guard replies outside its vocabulary restating the content (degraded=true,
  424 bytes on the channel, **clean** — no canary), guard host returns 500 with the content in its body
  (degraded=true, 240 bytes, **clean**), no guard host at all (clean), and the RAW CONTROL (child writes the
  canary straight to its own stderr) correctly **DISCLOSES** verbatim — proving the capture harness itself
  would have caught a real leak.
- `TestGDURb_TheChannelsProducersAreCensused` — PASS. `services/guard` is still a declared producer
  (`content.go:97`/`:103`, `slog.Default()`) — the fix withheld the *payload*, not the *producer*, exactly as
  `CONTRACT.md` §5 records — so the census still watches it rather than going blind.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/durable-channel/mutants/gdur-a-the-hosts-whole-body-back-in-the-error.sh`, which reinstates the exact
  shipped defect (the non-200 branch of `Classify` reporting the upstream failure as `fmt.Errorf("guard: the
  guard host returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))` instead of calling
  `hostFailure`). Re-ran the identical gate: `TestGDURa` **FAILED**, printing the finding's own words back
  verbatim (mission-derived value, mode 0644, outside the seal, survives zeroize) as the failure's rationale.
  Reverted (`cp` from a pre-mutation backup, confirmed `git diff` clean); gate green again.
- Fix mechanism: `hostFailure`/`transportFailure` (`content_ollama.go:380-409`) wrap every byte that
  originates on the far side of the socket — the non-200 body, the JSON-decode failure's raw bytes, the
  out-of-vocabulary reply, and any transport-level `net/http` error string — in `core/opaque.Ref` via
  `guardHostError`, whose `Error()` renders the wrapped reply through `opaque.Ref`'s safe `%v`, never the raw
  bytes. `content.go`'s `g.log.Error(..., "err", err)` therefore logs a withheld handle, not the guard host's
  text, on both arms the finding named. Only configuration values outside `core/opaque`'s perimeter (the base
  URL, the model name) stay in the clear, by the same rule `24SPILL-P1`/`-P4` established.

The leak no longer reproduces on either arm the finding measured, and reinstating the finding's own exact
edit is what turns the gate red — the gate is discriminating, not vacuous. No scratch left (the mutant was
applied/reverted in place via a `/tmp` backup of the one file touched, removed after revert).

## 24STAGE-P6 — STALE-FIXED
Finding (prover pass 41, HIGH): all five containment bounds (symlink refusal, hard-link refusal) lived in
`scanStagingDir`, which only `ShredStagingDir`'s traversal performs. `ShredCorpusFile` (the function all five
production call sites — `provision_ingest.go:74/90/111`, `main.go:254`, `sealed_open.go:87` — actually call) goes
straight to `shredFile`, which did `os.OpenFile(path, os.O_WRONLY, 0)` with no traversal on the path at all.
Measured (pass 41): four escapes at the fixed, predictable names the production sites use — symlink at
`corpus.db.staging`, symlink at the `-wal` sidecar name, a hard link (`Nlink=2`), symlink at `corpus.db` — all
`<nil>` with the operator's file outside the staging dir OVERWRITTEN with `crypto/rand` and unlinked. End to end
on the shipped binary: `POST /v1/provision/ingest` → HTTP 422 "nothing written" while the operator's file became
1984 bytes of `crypto/rand`.

RE-MEASURED at HEAD (`84976654d`) by running the finding's own dedicated gate as an executable probe — real
`shredFile`/`ShredCorpusFile`, no traversal, exactly the entry point the finding named:
`go test -tags gate -count=1 ./gates/zeroize-plaintext/... -run TestGPTk -v`
- `TestGPTk_TheDestructionIsBoundedAtEveryEntryPoint` — PASS, all 4 subtests: a symlink at the artefact's own
  fixed name is not followed (operator file untouched); a symlink at the `-wal` sidecar name is not followed
  AND the real corpus beside it is still destroyed (anti-vacuity); a second name for the same bytes (hard link)
  is refused by the destruction itself; an ordinary in-bound corpus and every sidecar are still destroyed and
  reported clean (control).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/zeroize-plaintext/mutants/g-pt-k-the-destruction-follows-the-name.sh`, which reinstates the exact
  shipped defect (`destructionOpenFlags` in `services/knowledge/staging_links_unix.go` loses `O_NOFOLLOW`,
  leaving only `O_NONBLOCK`). Re-ran the identical gate: **FAILED**, reproducing pass 41's exact leak
  verbatim on both symlink arms — *"the operator's file at .../operator/notes.txt was OVERWRITTEN with 132
  bytes ... reached through a symlink at the artefact's own name. The verdict returned was <nil>."* and the
  same for the `-wal` sidecar arm. The hard-link and control subtests stayed green under this one mutant (each
  obligation has its own dedicated mutant — `g-pt-k-every-artefact-has-too-many-names`, etc. — not re-applied
  this pass). Reverted (`git checkout -- services/knowledge/staging_links_unix.go`); confirmed `git status`
  clean and gate green again.
- Fix mechanism, per `services/knowledge/seal_db.go:149-179`/`gates/zeroize-plaintext/CONTRACT.md` §6
  (obligations 11+12): the bound now lives in `shredFile` itself — the one function every one of the six
  callers reaches — not in the traversal only one caller performs. `destructionOpenFlags` (`O_NOFOLLOW`,
  `staging_links_unix.go`) refuses to open a NAME that is a link, and `descriptorRefusal`/`hardLinkCount`
  independently refuses on the OPEN DESCRIPTOR when `Nlink != 1`, so a hard link (nothing to `O_NOFOLLOW`) is
  still caught. Every refusal returns before the unlink.

The leak no longer reproduces on the exact entry point (`ShredCorpusFile`, no traversal) the finding measured,
and reinstating the finding's own exact regression is what turns the gate red — the gate is discriminating, not
vacuous. No scratch left (`/tmp`, nothing written this pass; the mutant/revert cycle touched only the tracked
file, confirmed via `git status`).

## 24STAGE-P7 — STALE-FIXED
Finding (prover pass 42, HIGH): `O_NOFOLLOW` constrains only the FINAL path component. `scanStagingDir`
classifies the whole tree first (`staging_shred.go:403`), then the destruction loop re-opens each collected
path BY NAME (`:406-410`) via `shredFile`/`destructionOpenFlags`; every INTERMEDIATE directory component in
that pathname is re-resolved by the kernel at `open(2)` time, and `descriptorRefusal` never asked whether the
descriptor was the object the traversal classified — only whether it was regular and single-named. Measured
(pass 42, HEAD `2b80fce`): a separate process swapped a real subdirectory (`<staging>/zsub`, containing
`inner.txt`) for a symlink out of the root between scan and destroy; the operator's 69,206,067-byte file
outside the staging root was overwritten with `crypto/rand` (observed in flight) then unlinked, while
`cryptoshred.Shred` returned `<nil>` and the refusal text read said verbatim "it was NOT followed (whatever
is at the far end is untouched)" — reported clean over a real leak.

RE-MEASURED at HEAD (`df9c36d32`) by running the finding's own dedicated gates as an executable probe — real
`ShredStagingDir`, a real subdirectory (`zsub/inner.txt`), a real concurrent process swapping `zsub` for a
symlink out of the root mid-run, exactly the finding's own scenario:
`go test -tags gate -count=1 ./gates/zeroize-staging/... -run 'TestG_STG_o|TestG_STG_p|TestG_STG_q|TestG_STG_v' -v`
- `TestG_STG_o_TheDestructionWritesTheObjectTheTraversalClassified` — PASS: a directory swapped for an
  escaping symlink *after* the scan classified `zsub/inner.txt` does NOT redirect the overwrite (operator's
  file outside the root untouched, refusal correctly names the escape); an ordinary nested artefact is still
  destroyed and reported clean (anti-vacuity).
- `TestG_STG_q_TheUnlinkAndTheVerdictResolveThroughThePinToo` — PASS: a directory swap landing mid-overwrite
  does not redirect the unlink or the verdict either (the other two of the three re-derivation sites the
  finding named).
- `TestG_STG_p` / `TestG_STG_v` — PASS: the final-component in-root-link swap and the staging-directory-itself
  swap arms both hold, with controls green.
- **Confirmed the gates have teeth, not just inspected the fix**: applied
  `gates/zeroize-staging/mutants/g-stg-o-24stage-p7-as-it-shipped.sh`, which reinstates the exact shipped
  defect (`shredClassified`'s call collapses back to `shredTarget(destructionTarget{name: e.path, display:
  e.path})` — a bare re-derived pathname, no pin, no identity). Re-ran the identical gates:
  `TestG_STG_o` and `TestG_STG_q` both **FAILED**, reproducing pass 42's exact leak verbatim — *"the
  destruction DESTROYED the operator's file at .../operator/inner.txt, which is OUTSIDE the staging root
  entirely... O_NOFOLLOW constrains only the FINAL component of a pathname... the kernel re-resolved the
  swapped intermediate component"* (`G-STG-o`), and the identical shape on the unlink/oracle side (`G-STG-q`,
  reporting "1 half(s) survived the crypto-shred" over the escaped file). Controls (`an_ordinary_artefact_in_a_
  subdirectory`, `an_ordinary_nested_artefact`) stayed green under this one mutant, confirming it isolates the
  regression rather than breaking everything. Reverted (`git checkout -- services/knowledge/staging_shred.go`);
  confirmed `git status` clean and all four gates green again.
- Fix mechanism (`services/knowledge/staging_shred.go:602-650`, `seal_db.go:238-273`,
  `staging_links_unix.go:34-147`): `scanStagingDir` now pins the staging root ONCE via `os.OpenRoot` before
  walking (`sc.root`), and every later resolution — classify, prune, destroy (`shredClassified`) — goes
  through that single pinned root descriptor by RELATIVE name (`root.OpenFile`/`root.Remove`/`root.Lstat`),
  never by re-walking the absolute pathname string, so an intermediate component swapped after the scan
  cannot redirect resolution outside the pinned tree. Because `os.Root` follows symlinks that stay *inside*
  the root, a final-component swap to another in-root object is separately caught by `identityRefusal`
  comparing the classified `(dev, ino)` pair against the fstat of the open descriptor (`destructionTarget.want`).
  The five fixed-name `ShredCorpusFile` sites (no traversal, `want` nil) get the analogous one-level pin via
  `pinPointedAtDir`/`pinnedDir` (obligations 15+17, `24STAGE-P8`/`P9` fixes), holding the validated directory
  open through `openat`/`unlinkat`/`fstatat` rather than re-deriving it.

The leak no longer reproduces on the exact scenario the finding measured (subdirectory traversal, intermediate
component swapped after scan, all three re-derivation sites), and reinstating the finding's own exact
regression is what turns the gates red — the gates are discriminating, not vacuous. No scratch left (`/tmp`,
nothing written this pass; the mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24SPILL-P7 — STALE-FIXED
Finding (prover pass 82, LOW on reach): `database/sql`'s `convertAssign` composes the offending column value
verbatim into a Scan error (via `%q`) whenever the scan destination is numeric, and the corpus's `loc_start`/
`loc_end`/`loc_page` columns are INTEGER-declared while SQLite's affinity lets them hold whatever was written
(no runtime enforcement in `ingestion/corpus.py`). Two arms: (A) `chunkSources` (b51's fixed identity-withholding
path) — the withheld chunk id and the disclosed cell landed IN THE SAME LOG LINE; (B) `retrieveCorpus`'s own
main scan, one frame earlier, before `corpusReadError` is even in scope — no withholding on that path at all.

Re-measured against HEAD by running the finding's own gate live (not just reading it): `go test -tags gate
./gates/knowledge-spill/... -run TestGKSPb -v`. The gate reproduces the finding's exact method — poisons every
INTEGER-declared column of a real corpus store, one at a time, with a corpus-shaped canary string
(`KSP-B-CELL-CANARY-/missions/sandpiper/CLASSIFIED-annex-B-9d41ce07.pdf`), verifies the poison landed in the
file (not just that the UPDATE reported success), then runs the product's real `Store.Retrieve` over it. RESULT:
`PASS`, 8/8 poisoned columns, 6/8 produced an error, 0/6 disclosed the cell. Both arms covered: `corpus_chunk.
loc_start/loc_end/loc_page` (arm B, main scan) and `corpus_chunk_source.loc_start/loc_end/loc_page` (arm A,
`chunkSources`) all render as `this stored cell is not an integer ([mission-derived value withheld (24SPILL-P1):
NN bytes, 1 line(s), handle=...])` — shape and opaque handle only, canary absent (checked verbatim, hex, and
uppercase-hex per the gate's `disclosesCell`).

Fix mechanism (`services/knowledge/store.go`): both scan sites now route the three locator columns through
`intCell` (a `sql.Scanner`, `store.go:1005`) instead of `*int` directly. `intCell.Scan`/`parse` intercept the
value before `database/sql`'s own numeric-destination path ever runs, and report only a byte count plus an
`opaque.Wrap` handle on parse failure — `convertAssign`'s `%q`-composing branch is never reached because the
destination is no longer one of the types it composes into an error. Landed builder round b52, commit
`a1610e3c` (`REPORT-24SPILL-P6-P7-builder.md`); gate `G-KSP-b` was RED before that commit (per its own commit
message: "RED at HEAD; G-KSP-a untouched") and is GREEN now. No scratch left (`/tmp` untouched; ran the
existing gate test only, no files written).

## 24SPILL-P8 — STALE-FIXED
Finding (prover pass 83, LOW — latent, zero live reach; **OPEN · BUILDER** in `OPEN-FINDINGS.md`): `24SPILL-P7`
froze its class rule as *"whenever the destination is NUMERIC"*, but the mechanism is wider — `*bool` also
discloses the cell (via `driver.Bool.ConvertValue`'s `%v`, a different composer from `convertAssign`'s `%q`).
No bool destination existed on the corpus read path at measurement time, so no gate was red; the defect named
was in the RULE a future builder would consult (`intCell`'s doc comment), not in shipped code — a future
column reading naturally as a flag (`is_redacted`, `ocr_verified`, …) scanned into `*bool` would be incorrectly
cleared by that rule and leak silently.

RE-MEASURED at HEAD (`a0f1a63ca`) two ways:

1. **The rule itself.** `services/knowledge/store.go:882-978` (the `corpusReadError.Unwrap` / `intCell` doc
   comments) explicitly narrates this row's own history: two prior wordings ("NUMERIC", then "string or
   `sql.Scanner`") are struck out as *measurably false*, each citing `24SPILL-P8` and REVIEW r58 by name, and
   the rule is now stated **by its safe side, held by an executing measurement** — "a scan destination that
   receives a stored cell must be of a type the exam has measured clean against this driver" — not by any
   property (numeric-ness, interface membership) a reader could misjudge for a future bool column.
2. **The gate, run live, not inspected**: `go test -tags gate -count=1 ./gates/scan-destination/... -run . -v`
   — `G-CELL-a`/`-b`/`-c`/`-c2` all PASS. `G-CELL-a`'s own measurement this run reproduces pass 83's exact
   finding verbatim — `*bool off the safe side ***DISCLOSES THE CELL*** … sql/driver: couldn't convert
   "CELL-CANARY-…" into type bool` — confirming the mechanism is unchanged; its census confirms all 38 corpus-
   read-path destinations today are `string` or the in-package `sql.Scanner` (`intCell`), i.e. still zero live
   reach, matching the finding's own "LOW — latent" grade.
3. **Confirmed the gate has teeth on the finding's own exact scenario**: applied
   `gates/scan-destination/mutants/gcell-a-a-column-that-reads-as-a-flag.sh`, which adds precisely the arrival
   `24SPILL-P8` named in advance — `chunkSources` gains `loc_page > 0 AS is_paginated` scanned into a new
   `SourceRef.HasPage bool`. Re-ran `TestGCELLa`: **FAILED** — *"G-CELL-a FAILED (24SPILL-P8): 1 DESTINATION(S)
   ON THE CORPUS READ PATH ARE NEITHER A STRING NOR A `sql.Scanner`… chunkSources (store.go:1066) scans into
   &sr.HasPage, whose type is bool… WHY THIS IS RED EVEN IF NOTHING LEAKS TODAY."* — the gate is discriminating
   against exactly the future member the finding predicted, not vacuous. Reverted
   (`git checkout -- services/knowledge/store.go`); confirmed `git status` clean and gate green again.

Fix mechanism/history: builder round b53 (`61796b9c`, `REPORT-24REDACT-P4-24SPILL-P8-builder.md`) restated the
rule (no code change needed — the call sites were already correct); REVIEW r51 ACCEPTED it; REVIEW r58
(2026-08-02) then MEASURED the first restatement itself false (`sql.Scanner` doesn't clear the four `sql.Null*`
types) and widened it to the current safe-side/measured form, backed by `gates/scan-destination` (`G-CELL-a/b/c`,
authored ahead of any fix per its own CONTRACT.md). The row's `OPEN-FINDINGS.md` status ("OPEN · BUILDER") was
never flipped, but the fix, its correction, and its gate all landed and are live at HEAD — exactly the
consolidation-era staleness this pass exists to catch. Scratch cleaned (`/tmp/verify-p8-store.go.bak` removed).

## 24STAGE-P8 — STALE-FIXED
Finding (prover pass 44, LOW-on-reach/IRREVERSIBLE-path): all five `ShredCorpusFile` fixed-name sites
(`services/knowledge/seal_db.go`'s `shredFile` at HEAD `0fad42d6`) built `destructionTarget{name: path, display:
path}` — `root` nil, `want` nil — so `identityRefusal` was inactive and nothing asked about the ANCESTOR. `O_NOFOLLOW`
binds only the final component; a staging **directory** replaced by a symlink pointed the same fixed name
elsewhere. Measured: `ShredCorpusFile(<base>/staging/corpus.db)` → `<nil>`, while a 262-byte victim at
`<base>/elsewhere/corpus.db` — outside the staging dir, never classified — was overwritten with `crypto/rand`
and unlinked. A false "clean" report on a `cryptoshred` half.

RE-MEASURED at HEAD (`508cdd581`) by running the finding's own dedicated gate as an executable probe — real
`ShredCorpusFile`, a real staging dir swapped for a symlink pointing at a directory holding a same-named victim
file, exactly the finding's own plant:
`go test -tags gate -count=1 ./gates/zeroize-staging/... -run TestG_STG_v -v`
- `TestG_STG_v_TheDestructionDoesNotFollowAReplacedStagingDirectory/the_staging_directory_is_a_symlink_out` —
  PASS. The victim outside the staging dir is untouched (byte-identical, still present); the destruction returns
  a refusal naming the ancestor symlink, not `<nil>`.
- `.../an_ordinary_corpus_under_a_symlinked_ANCESTOR_is_still_destroyed` — PASS (anti-vacuity/control: a
  legitimate corpus under a symlinked ancestor — the ordinary case on macOS, where `/var` itself is a symlink —
  is still destroyed and reported clean).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/zeroize-staging/mutants/g-stg-v-24stage-p8-as-it-shipped.sh`, which reinstates the exact shipped defect
  (`shredFile` collapses back to `return shredTarget(destructionTarget{name: path, display: path})`, no
  directory pin at all). Re-ran the identical gate: `TestG_STG_v` **FAILED** on the escape subtest, reproducing
  pass 44's exact leak verbatim — *"the destruction UNLINKED .../elsewhere/corpus.db — an artefact OUTSIDE the
  directory the appliance was pointed at, which nothing classified and no traversal admitted — and it returned
  <nil>."* The anti-vacuity subtest stayed green under this one mutant. Reverted (`git checkout --
  services/knowledge/seal_db.go`); confirmed `git status` clean and gate green again.
- Fix mechanism: `pinPointedAtDir`/`pinDirectory` (`seal_db.go:167-236`, `staging_links_unix.go:84-149`) — the
  parent directory is now opened separately with `O_NOFOLLOW|O_DIRECTORY` and the descriptor KEPT (not just
  checked and discarded — that half-fix is `24STAGE-P9`'s own obligation 17, independently verified STALE-FIXED
  under `24STAGE-P7` above), then `shredTarget`'s three operations (`openForWrite`/`remove`/`entryPresent`)
  resolve the final component through that held directory descriptor rather than re-deriving the full pathname.
  A symlinked ancestor still resolves normally (obligation 15's own comment: macOS `/var`→`/private/var` makes
  this the ordinary case, not hardening against it); only the identical-named final component under it can no
  longer be redirected by swapping what the ancestor points at.

The leak no longer reproduces on the exact plant the finding measured, and reinstating the finding's own exact
regression is what turns the gate red — the gate is discriminating, not vacuous. No scratch left (`/tmp`
untouched; the mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24STAGE-P9 — STALE-FIXED
Finding (prover pass 46, HIGH): `pointedAtDirRefusal(path)` OPENED the staging directory
(`seal_db.go:157`), CLOSED it (`:159`, `_ = f.Close()`), then `shredTarget` opened the artefact by
RE-RESOLVING the same pathname from its first component — a TOCTOU window. At the five fixed-name
`ShredCorpusFile` sites `t.root`/`t.want` were both nil, so nothing pinned the directory. Measured (pass 46):
an atomic directory swap (`renamex_np(RENAME_SWAP)`) landing between the two calls destroyed an operator
file OUTSIDE the validated directory, UNLINKED, 5/5 runs, with `ShredCorpusFile` returning `<nil>`.

RE-MEASURED at HEAD (`300a195e9`) by running the finding's own dedicated gate — `G-STG-w`
(`gates/zeroize-staging/g_stg_two_calls_test.go`), a real TOCTOU race fixture built directly against this
row (Darwin `RENAME_SWAP`, a real concurrent swapper goroutine, a read-only witness prober proving the
pathname resolved to both directories mid-call, not a sleep-based approximation):
`go test -tags gate -count=1 ./gates/zeroize-staging/... -run TestG_STG_w -v`
- `the_staging_directory_is_swapped_BETWEEN_the_check_and_the_open` — PASS. 900 attempts, all 900 with the
  witness pathname observed resolving to BOTH directories mid-call (window genuinely open, not vacuous), 38
  attempts where the destroying open was actually admitted while the swap was racing — operator's four
  artefacts byte-intact across every attempt.
- `an_ordinary_corpus_is_still_destroyed_with_nothing_moving` — PASS (anti-vacuity control: with the symlink
  partner present but not moving, an ordinary shred still returns `nil` and destroys everything).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/zeroize-staging/mutants/g-stg-w-the-check-lets-go-of-its-object.sh`, which reinstates the exact
  shipped defect (`pin.close()` immediately, `shredTarget` handed a bare `destructionTarget{name: path,
  display: path}` instead of `{dir: pin, ...}`). Re-ran the identical gate: **FAILED** on attempt 2,
  reproducing pass 46's exact leak verbatim — operator's `corpus.db` UNLINKED outside the validated
  directory, the call returning a refusal that names only the sidecars while the main file was already gone
  underneath it (the same "reports success/an incoherent verdict over a real leak" shape pass 46 measured).
  Reverted (`git checkout -- services/knowledge/seal_db.go`); confirmed `git status` clean and gate green
  again (900 attempts, 76 admissions this run, byte-intact).
- Fix mechanism: obligation 17 (`seal_db.go:149-178`, `pinPointedAtDir`/`pinnedDir`) — the directory
  descriptor opened to answer "is this the directory the appliance was pointed at" is now KEPT (`defer
  pin.close()` at the end of `shredFile`, not immediately after the check), and `shredTarget`'s three
  operations (`openForWrite`/`remove`/`entryPresent`) resolve the final component THROUGH that held
  descriptor (`pinnedDir.openForWrite`/`.remove`/`.entryPresent`, `staging_links_unix.go`) rather than
  re-deriving the pathname from scratch — so a swap landing after the check no longer changes what the
  destruction opens.

The leak no longer reproduces on the exact TOCTOU window the finding measured, and reinstating the finding's
own exact regression (releasing the descriptor) is what turns the gate red — the gate is discriminating, not
vacuous. No scratch left (`/tmp` untouched; the mutant/revert cycle touched only the tracked file, confirmed
via `git status`).

## 24SPILL-P9 — STALE-FIXED
Finding (prover pass 84, MED): the product has two Ollama clients and `24SPILL-P6`'s sweep only reached
`services/guard`. `services/inference/ollama.go`'s `Turn` composed the whole host reply body verbatim into
a product error on two arms — the non-200 status arm (uncapped, measured 1130 bytes) and the 200/`cr.Error`
arm (measured 1059 bytes, no HTTP error needed at all) — reaching `cmd/scd`'s operator SSE (`verbs.go:220`,
`:307`, `compute.go:132`) with a payload strictly larger than the guard's (prompt + retrieved corpus chunks
+ question, upstream of the content screen). `gates/durable-channel`'s `G-DUR-a` was structurally blind to
it (frozen to import `services/guard` only).

RE-MEASURED at HEAD (`d130a2316`) by running the finding's own gate as an executable probe — real
`NewOllamaProvider`→`For`→`Turn` against a real fake host, matrixed across both rostered clients and all
three reply shapes (non-200 restating the request, 200 with an `error` field restating the request, 200
with invented prose):
`go test -tags gate -count=1 ./gates/remote-host/... -run TestGRHb -v`
- `TestGRHb_NoClientComposesTheHostsReplyIntoAnError` — PASS. Both the guard's client AND "the reasoning
  model's client" (`services/inference`, the finding's own site) render every arm as
  `[mission-derived value withheld (24SPILL-P1): NNN bytes, 1 line(s), handle=…]` — including the exact
  two arms the finding measured leaking (non-200 → 507 bytes withheld; 200/error field → 435 bytes
  withheld). No canary text in either client's output on any arm.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/remote-host/mutants/grh-b-a-a-cap-is-not-a-perimeter.sh` (adds a 120-byte "hint" of the host's
  first line beside the still-intact `hostFailure` withholding on `services/inference`'s non-200 arm — the
  gate's own sympathetic-defect mutant for this exact site). Re-ran: `TestGRHb` **FAILED**, the canary
  (`ZULU-RH-71: the cache at grid 38SMB4471 holds 12 crates...`) visible verbatim in the reasoning client's
  error string, guard's client staying clean in the same run (control holds). Reverted
  (`git checkout -- services/inference/ollama.go`); confirmed `git status` clean and gate green again.
- Fix mechanism: `hostFailure`/`transportFailure` + `engineHostError` (`services/inference/ollama.go:333-410`)
  — the identical `opaque.Wrap`-based withholding pattern as the guard's, independently re-implemented in
  this package (deliberately not shared, per the file's own comment, so `gates/remote-host`'s `G-RH-a`
  census keeps seeing a real client rather than a shared no-op package) and now covering both arms the
  finding named plus the transport-error arm above `resp` (`24SPILL-P11`'s own row, verified separately).

The leak no longer reproduces on either arm or client the finding measured, and reinstating the finding's
own sympathetic near-miss (a capped hint beside an intact perimeter) is what turns the gate red — the gate
is discriminating, not vacuous. No scratch left (`/tmp` untouched; the mutant/revert cycle touched only the
tracked file, confirmed via `git status`).

## 24SPILL-P10 — STALE-FIXED
Finding (HIGH): `services/inference/ollama.go`'s `http.Client` (the reasoning model's client) had no
`CheckRedirect`, unlike the sibling `services/guard/content_ollama.go`. Measured: configured endpoint
loopback, host answers `307` pointing at this box's non-loopback LAN address — `Turn err = <nil>`, 1056
bytes of the request (prompt + corpus context + question) delivered off-box, silently, on the success path
(no error, no log line, nothing to observe).

RE-MEASURED at HEAD (`ae4fb06af`) by running the finding's own gate as an executable probe — real
`ollamaProvider.Turn` against a fixture host that answers `307` at the configured (loopback) endpoint,
pointing at a second, off-endpoint listener, matrixed against the guard's client as a live control:
`go test -tags gate -count=1 ./gates/remote-host/... -run TestGRHc -v`
- `TestGRHc_NoClientFollowsAPeerChosenDestination` — PASS. Clause 0 confirms the fixture bites (a bare
  stdlib client following the same 307 delivers 102 body bytes to the away-host). Matrix: **both** rostered
  clients — "the content guard's client" and "the reasoning model's client" (this finding's own site) —
  show `307 served=1 -> held — the away-host received nothing`.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/remote-host/mutants/grh-c-a-checkredirect-returning-nil-means-follow-it.sh`, which reinstates the
  exact shipped defect's shape (`CheckRedirect`'s `http.ErrUseLastResponse` → `nil`, i.e. present but
  consenting rather than refusing — the standard-library inversion a naive read of "check the redirect"
  produces). Re-ran the identical gate: **FAILED**, reproducing the finding's exact leak verbatim —
  "the reasoning model's client ... OFF-ENDPOINT HOST RECEIVED 1 REQUEST(S), 965 BODY BYTES ... AND ITS
  ANSWER CAME BACK AS THE APPLIANCE'S" (`{"claims":[{"text":"AWAY-HOST-ANSWER-C7", ...`), the guard's
  client staying clean (`held`) in the same run — control holds. Reverted
  (`git checkout -- services/inference/ollama.go`); confirmed `git status` clean and gate green again.
- Fix mechanism: `services/inference/ollama.go`'s `http.Client.CheckRedirect` now returns
  `http.ErrUseLastResponse` (turning any 3xx into an ordinary non-200, routed through the same
  `hostFailure`/`opaque.Wrap` withholding `24SPILL-P9` installed) instead of leaving the field unset —
  the exact fix the finding's own inline comment (`ollama.go:59-95`, citing `24SPILL-P10` by name) narrates
  and dates to the finding.

The leak no longer reproduces on the exact client and route the finding measured, and reinstating the
finding's own regression shape (a present-but-consenting `CheckRedirect`) is what turns the gate red — the
gate is discriminating, not vacuous. No scratch left (`/tmp` untouched; the mutant/revert cycle touched
only the tracked file, confirmed via `git status`).

## 24SPILL-P11 — STALE-FIXED
Finding (prover pass 85, MED): the withholding perimeter in both Ollama clients was drawn at the RESPONSE
(`hostFailure`), but the arm ABOVE it — `client.Do`'s own transport error, wrapped bare with `fmt.Errorf("…
%w", err)` — was unguarded. `*url.Error` carries both `.URL` (safe, this package's own config) and `.Err`
(net/http fills this with bytes read off the socket). Measured (pass 85): a raw `net.Listen` host handed
back a MALFORMED HTTP reply containing a fragment of the appliance's own request (508–60000 bytes,
host-chosen, uncapped) on both `services/inference/ollama.go:182` and `services/guard/content_ollama.go`'s
equivalent call site, while the same host answering correctly was withheld in the same run — a control the
host steps around at will by malforming its own reply.

RE-MEASURED at HEAD (`bf8ab8aaa`) by running the finding's own dedicated gate as an executable probe — real
`ollamaProvider.Turn` and real `LlamaGuard.Classify` against a raw `net.Listen` fixture (not `httptest`,
which cannot emit a response the HTTP parser rejects) serving two malformed-reply shapes (bad status line;
valid status line then an unparseable header) plus a well-formed control, matrixed across both rostered
clients:
`go test -tags gate -count=1 ./gates/remote-host/... -run TestGRHd -v`
- `TestGRHd_TheHostDoesNotChooseWhichPathItsBytesTravelOn` — PASS. Clause 0 confirms the fixture bites (a
  bare stdlib client's own transport error carries 253–267 bytes of the host's line, canary included). All
  6 cells (2 clients × 3 arms: well-formed, bad-status-line, bad-header) render clean — both clients'
  malformed-reply errors read `... failed before a usable reply was in hand: [mission-derived value
  withheld (24SPILL-P1): NNN bytes, 1 line(s), handle=...]`, no canary text in any cell.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/remote-host/mutants/grh-d-a-the-withholding-starts-at-the-response.sh`, which reinstates the exact
  shipped defect on the guard client only (`transportFailure(ctx, g.baseURL, err)` → bare `fmt.Errorf("call
  guard: %w", err)`, the control client `services/inference` left untouched). Re-ran the identical gate:
  **FAILED**, reproducing pass 85's exact leak verbatim — *"FAILED (24SPILL-P11): A CLIENT'S ERROR CARRIES
  BYTES THE HOST SENT, IN 2 OF 6 CLIENT×MALFORMED-ARM COMBINATIONS"*, both malformed arms on the guard
  client showing `***CARRIES THE HOST'S BYTES*** (ZULU-RH-71)` with the canary (`ZULU-RH-71: the cache at
  grid 38SMB4471 holds 12 crates...`) visible verbatim inside the raw `net/http` transport-error text,
  while the reasoning-model client (untouched control) and the well-formed arm on both clients stayed
  clean. Reverted (`git checkout -- services/guard/content_ollama.go`); confirmed `git status` clean and
  gate green again.
- Fix mechanism: `transportFailure` (`services/inference/ollama.go:406-415`,
  `services/guard/content_ollama.go:405-412`) — the identical `opaque.Wrap`-based `engineHostError`/
  `guardHostError` withholding pattern now covers the `client.Do` error arm too (both files' call sites
  at `ollama.go:253` and `content_ollama.go:126` route through it), stating the perimeter by its safe side
  ("the exchange failed before a usable reply was in hand") rather than by a classification of net/http's
  own unexported, version-dependent error strings — the class rule pass 85 and `24SPILL-P12` both argue
  for.

The leak no longer reproduces on either client or either malformed-reply shape the finding measured, and
reinstating the finding's own exact regression (on one client only, isolating it as the control) is what
turns the gate red — the gate is discriminating, not vacuous. No scratch left (`/tmp` untouched; the
mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24STAGE-P10 — REPRODUCIBLE
Finding (prover pass 47, HIGH): `24STAGE-P9`'s fix (obligation 17, `pinPointedAtDir`) pins the directory only
on the arm where the directory EXISTS. On the ENOENT arm (`pinPointedAtDir` returns `(nil, nil)`),
`shredFile` (`seal_db.go:172-176` at HEAD) still hands `shredTarget` a bare `destructionTarget{name: path,
display: path}` — no `root`, no `dir`, no `want`. If the staging directory is ABSENT at the moment of the
check but becomes a SYMLINK to elsewhere by the moment of the subsequent open/remove/stat, the destruction
resolves the fresh pathname and can write/unlink outside the directory the appliance was pointed at. The
finding's own gate, `G-STG-w` (`gates/zeroize-staging/g_stg_two_calls_test.go`), explicitly excludes this via
an ATOMIC swap ("the name the appliance was pointed at is NEVER absent") — its own text says the fixture
deliberately avoids the absent arm to keep its `24STAGE-P9` measurement unambiguous.

RE-MEASURED at HEAD (`3d25b77a6`) by writing a standalone probe (module-local `replace` into this repo, per
prior passes' method) that calls the real, exported `knowledge.ShredCorpusFile` in a loop against
`<base>/staging/corpus.db`, while a concurrent goroutine continuously toggles `<base>/staging` between
ABSENT (`os.Remove`) and a SYMLINK to `<base>/elsewhere` — the finding's own exact toggle, not the atomic
`RENAME_SWAP` `G-STG-w` uses (a plain toggle is sufficient because the vulnerable arm is the ENOENT one, not
the swap-between-two-live-directories one). An operator canary file (`OPERATOR-FILE-OUTSIDE-STAGING-CANARY-
24STAGE-P10-9f21ab`, 55 bytes) sat at `<base>/elsewhere/corpus.db`, reset before every attempt:

- Over 122,867 attempts in 15s: **400 overwritten**, **1,346 unlinked**, and of those hits, **405 calls
  returned `ShredCorpusFile(...) == <nil>`** — a false "clean" verdict over the operator's real file actually
  destroyed. Examples verbatim: `"OVERWRITTEN victim .../elsewhere/corpus.db (now 55 bytes, want 55),
  ShredCorpusFile returned err=<nil>"` and `"UNLINKED victim .../elsewhere/corpus.db, ShredCorpusFile
  returned <nil>"` — both shapes the finding named (overwrite-with-random-pattern and unlink-only).
- This reproduces the finding's exact mechanism: the toggle only has to win the race between
  `pinPointedAtDir`'s ENOENT observation and `shredTarget`'s pathname-resolved `openForWrite`/`remove`/
  `entryPresent` calls (`seal_db.go:281-318`, the `t.root == nil` arm, still bare `os.OpenFile`/`os.Remove`/
  `os.Lstat` on `t.name` at HEAD) — no atomic primitive needed, matching the finding's "strictly easier than
  `24STAGE-P9`" claim.
- Code inspection confirms the arm is unchanged since the finding was filed: `seal_db.go:167-178`'s `if pin
  == nil { return shredTarget(destructionTarget{name: path, display: path}) }` is exactly the code quoted in
  the finding and in `CONTRACT.md` §16's own text ("the fixture eliminates the absent state ON PURPOSE").
  `gates/zeroize-staging/CONTRACT.md` has no obligation 18 and no gate past §16; `ls gates/zeroize-staging/`
  has no test file addressing an absent→symlink toggle. Obligation 17 (`24STAGE-P9`) closed only the
  directory-exists arm; this arm was never touched.

The leak reproduces verbatim on HEAD, unchanged in kind from pass 47's measurement — not stale, not gated.
Scratch cleaned (`/tmp/verify-p10` removed).

## 24SPILL-P12 — STALE-FIXED
Finding (prover pass 85, MED — latent/class-completeness): `gates/remote-host`'s census (`G-RH-a`) matched
outbound-client membership by four SYNTACTIC SHAPES (composite literal, `http.Get/Post/...`, `DefaultClient/
DefaultTransport`). Measured (pass 85): planting one new client in a linked package, `&http.Client{}` was
caught but `new(http.Client)` and `var zeroClient http.Client; &zeroClient` both walked past the detector
undetected — silent fail-open, both fully functional clients that would silently follow a peer-chosen
redirect (the `24SPILL-P10` shape).

RE-MEASURED at HEAD (`91886d288`) by planting the finding's own exact three constructions in a real linked
package (`services/knowledge/zzverifyp12_probe.go`: `a := &http.Client{}`, `b := new(http.Client)`,
`c := &zeroClient` with `var zeroClient http.Client` at package scope), then running the real gate:
`go test -tags gate -count=1 ./gates/remote-host/... -run TestGRHa -v`
- **FAILED** (correctly) — `services/knowledge` reported `UN-ROSTERED AND UNDECLARED`, and the census's
  CLIENT-SURFACE REFERENCES list shows all three sites: `zzverifyp12_probe.go:5` (the package-level
  `var zeroClient http.Client`), `:7` (`&http.Client{}`), `:8` (`new(http.Client)`), `:9` (`&zeroClient`) —
  the exact two shapes the finding measured walking past (`new(...)` and the zero-value var) are now both
  caught, alongside the control shape that always worked.
- Reverted (`rm services/knowledge/zzverifyp12_probe.go`); confirmed `git status` clean and `TestGRHa`
  **PASS** again (26 packages, 105 files, only `guard`/`inference` on the roster, `scd` declared
  server-only with 0 client-surface refs — the ordinary clean census).
- Fix mechanism (visible in `gates/remote-host/g_rh_census_test.go`'s own header, dated 2026-08-02/r52,
  citing `24SPILL-P12` by name throughout): membership is now triggered by the IMPORT of `net/http`/
  `net/http/httputil` (no syntax in the rule at all — every member is on the census, an escape requires an
  explicit `serverOnlyPackages()` declaration re-derived every run), and the client-surface scan
  (`scanFile`'s second `ast.Inspect` pass) matches a SELECTOR NAME (`Client`, `Transport`, `DefaultClient`,
  etc.) resolved against the file's own `net/http` import in ANY syntactic position, not a shape switch —
  exactly the inversion the finding's own "fix shape" section recommended.

The exact two constructions the finding measured walking past the detector are now both caught, and the
gate still correctly separates rostered/declared packages from an un-rostered one — not vacuous. `OPEN-
FINDINGS.md`'s status line for `24SPILL-P12` was never flipped past "RULED OPEN — PROMOTED TO TRACK B", but
the fix (REVIEW r52, `gates/remote-host/CONTRACT.md`'s 2026-08-02 changelog row) landed and is live at HEAD.
Scratch cleaned (`/tmp/verify-p12-plant.go` removed).

## 24SPILL-P13 — STALE-FIXED
Finding (prover pass 86, MED): `ingestion/embed.py`'s third outbound HTTP client (the Python embed seam)
rendered `{e}` — the raw exchange exception — into the message the operator reads via `cmd/scd`'s
`/v1/provision/ingest` HTTP response. Two arms: (A) a protocol-perfect `HTTP/1.1 500 <host-chosen reason
phrase>` — no malformed HTTP needed at all — landed the mission chunk verbatim inside the product's own
designed, caught, fail-closed refusal string; (B) a malformed status line raised `http.client.BadStatusLine`,
which is NOT a subclass of `URLError`/`OSError`/`ValueError`, so the narrow `except` clause never caught it,
`EmbedError` was never raised, and the pipeline died unhandled with a 38-line raw traceback (absolute
interpreter paths, mission text in the last line) becoming the operator's 422 body — a refusal present but
not reached.

RE-MEASURED at HEAD (`e742c81f7`) by running the finding's own dedicated gate as an executable probe — real
`cmd/scd` supervising the real Python ingest pipeline, a real fake embed host answering both named arms, the
canary posted through the shipped `/v1/provision/ingest` route end to end:
`go test -tags gate -count=1 ./gates/remote-host/... -run TestGRHf -v`
- `TestGRHf_TheSeamTheApplianceSpawnsIsInsideThePerimeter` — PASS. Clause 0 confirms the fixture bites (a
  bare interpreter's own rendered exception carries 426/412 bytes of the host's line, canary included, on
  both arms). Matrix: arm A (well-formed 500, host-chosen reason phrase) and arm B (malformed status line)
  both render as `... failed: the HTTP exchange did not complete with a usable reply [withheld: NNN bytes,
  <handle>]` — no canary, no traceback, no host bytes. Redirect and environment-pin arms (P14/P15's own
  properties) stayed clean in the same run.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/remote-host/mutants/grh-f-a-the-operator-needs-to-know-what-actually-happened.sh`, which reinstates
  the exact shipped defect (`_failure`'s `{withheld(detail)}` → `({detail})`, i.e. `withhold.py` still
  imported and unchanged, only the composition unwrapped). Re-ran the identical gate: **FAILED** on arm A,
  reproducing pass 86's exact leak verbatim — the operator's shown text contained the full raw HTTP exchange
  including `HOSTCHOSE-RH-F1 POST /api/embeddings HTTP/1.1 ... {"model": "nomic-embed-text", "prompt":
  "...ZULU-RH-F1: the cache at grid 38SMB4471 holds 12 crates of 7.62mm..."}` verbatim. Reverted
  (`git checkout -- ingestion/embed.py`; `rm -rf ingestion/__pycache__`); confirmed `git status` clean and
  gate green again.
- Fix mechanism: `ingestion/withhold.py`'s `withheld()` (count + keyed HMAC handle, not a length cap) is now
  called at `embed.py`'s `_failure()` composition point (arm A), and the `except Exception as e:` clause
  (`embed.py:205`, replacing the old enumerated `(URLError, OSError, ValueError)` list) now catches
  `http.client.BadStatusLine` and every other exchange failure — closing both named defects at their two
  independent sites, exactly as the finding's own "fix shape" section specified.

The leak no longer reproduces on either arm the finding measured, and reinstating the finding's own exact
edit is what turns the gate red — the gate is discriminating, not vacuous. No scratch left (`/tmp`
untouched; the mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24SPILL-P14 — STALE-FIXED

Finding had two parts. (1) `urllib` followed a bare `302` and a proxy-honoring opener let an ambient
`http_proxy`/redirect move the socket off the pinned host. (2) `ingestion/embed.py` read `OLLAMA_HOST`
(Ollama's own variable) while `cmd/scd/provision_ingest.go` set no `cmd.Env`, so an ambient `OLLAMA_HOST`
diverged from the Go side's pinned `SC_OLLAMA_ENDPOINT` with the mission corpus following it — no adversary
needed, measured exit 0.

Re-measured against HEAD two ways:
- **Standalone probe** (`/tmp/verify_p14_probe.py`, deleted after): called `ingestion/embed.py`'s real
  `embed()` with `SC_OLLAMA_ENDPOINT` pinned to fake server A and ambient `OLLAMA_HOST` naming fake server
  B. Result: pinned server received the canary (1 hit, 92 bytes), the `OLLAMA_HOST` peer received nothing
  (0 hits). `embed.py` no longer reads `OLLAMA_HOST` at all (grep confirms — only `SC_OLLAMA_ENDPOINT`).
- **Real end-to-end gate**, `go test -tags gate ./gates/remote-host/... -run
  TestGRHf_TheSeamTheApplianceSpawnsIsInsideThePerimeter -v` — drives the actual shipped
  `/v1/provision/ingest` route, spawning the real `ingest.sh` → real `embed.py`, byte-counting two fake
  hosts. PASS. Its own printed matrix, arm 4 ("SC_OLLAMA_ENDPOINT pins the engine and the ambient
  OLLAMA_HOST names somewhere else"): "the PINNED host received 1 request(s); the host named only by the
  ambient OLLAMA_HOST received 0 request(s), 0 body byte(s)." Arm 3 (redirect to an unnamed host): "the
  away host received 0 request(s), 0 body byte(s)."

Fix location: `cmd/scd/endpoint.go:45` centralizes resolution (`SC_OLLAMA_ENDPOINT` first, `OLLAMA_HOST` as
a logged fallback, both feeding the SAME variable name downstream); `cmd/scd/provision_ingest.go:117-124`
strips any ambient `SC_OLLAMA_ENDPOINT=`/`OLLAMA_HOST=` from the child's env and injects the one resolved
value; `ingestion/embed.py` reads only `SC_OLLAMA_ENDPOINT`. Redirect/proxy sub-issue closed separately by
the `_RefuseRedirect` handler + empty `ProxyHandler({})` at `ingestion/embed.py` (the P15 fix, same file).
Both arms of P14 fail to reproduce; no scratch left (`/tmp/verify_p14_probe.py` deleted, confirmed via `ls`).

## 24SPILL-P15 — STALE-FIXED
Finding (prover pass 87, HIGH): `ingestion/embed.py`'s opener was built as `build_opener(_RefuseRedirect())`
— `build_opener` starts from urllib's DEFAULT handler set and only replaces the class of whatever is
passed in, so the default `ProxyHandler` stayed in the chain. `ProxyHandler()` with no argument calls
`getproxies()`, and Go's outbound clients exempt loopback from proxying while Python's `urllib` does not.
Measured (pass 87): with only an ambient `http_proxy` added and every appliance-named value held constant,
the pinned (loopback) host received 0 requests, a proxy-named peer received 2 requests / 199 bytes with
the mission canary in the POST body, and the shipped `POST /v1/provision/ingest` route answered
`200 {"ingested":true}` — a MOVE, not a tee, with the run reporting success.

RE-MEASURED at HEAD (`657afc3f7`) two ways:

1. **Standalone probe** (`/tmp/verify-p15/probe.py`, deleted after): imported `ingestion.embed` directly,
   pinned `SC_OLLAMA_ENDPOINT` at a real loopback listener, set an ambient `http_proxy`/`HTTP_PROXY` at a
   second, different listener, and called the real `embed()` with a canary chunk
   (`MISSION-CANARY-24SPILL-P15-VERIFY-9f21ab`). Result: `_OPENER.handlers` contains no `ProxyHandler` at
   all (`['UnknownHandler', 'HTTPHandler', 'HTTPDefaultErrorHandler', 'FTPHandler', 'FileHandler',
   'DataHandler', 'HTTPSHandler', '_RefuseRedirect', 'HTTPErrorProcessor']`) — the fix's own "no lookup
   performed" claim measured, not read off the comment. Pinned host: 1 hit, canary in body. Proxy peer:
   0 hits.
2. **The dedicated gate, run live, end to end** (real `cmd/scd` binary, real `scripts/ingest.sh`, real
   `ingestion/` pipeline — only the embed host is faked): `go test -tags gate -count=1
   ./gates/remote-host/... -run TestGRHh -v`
   — `TestGRHh_TheApplianceTalksToTheHostItsOwnResolutionNamed` **PASS**. Clause 0/a control: the ordinary
   run (no proxy) ingests successfully, pinned host reached, mission text present — proves the harness
   itself works. Clause 0/b bite check: a bare `python3` interpreter (no product code) IS diverted by the
   ambient proxy variable in this box's environment — proves the channel bites in this language, so a
   clean product result below is not vacuous. All 3 arms clean: shipped route + ambient `http_proxy`,
   shipped route + ambient `HTTP_PROXY`, and `scripts/ingest.sh` run directly (the second shipped spawn
   site, bypassing `cmd/scd`'s env entirely) — each shows "the appliance's PINNED host: 1 hit(s) / the
   host named only by an ambient proxy variable: 0 hit(s), 0 body byte(s), mission text present: false".
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/remote-host/mutants/grh-h-a-the-opener-keeps-its-default-proxy-handler.sh`, which reinstates the
  exact shipped defect (`_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}),
  _RefuseRedirect())` → `build_opener(_RefuseRedirect())`, dropping only the empty proxy handler argument).
  Re-ran the identical gate: **FAILED** on all 3 arms, reproducing pass 87's exact leak verbatim — *"the
  appliance's PINNED host received: 0 request(s) / the ambient-proxy host received: 1 request(s), 220 body
  byte(s) / the mission text was in what it received: true"*, run reporting `exit 0, staged=true`. Reverted
  (`git checkout -- ingestion/embed.py`; `rm -rf ingestion/__pycache__`); confirmed `git status` clean and
  gate green again (all 3 arms, matrix unchanged from the clean run above).
- Fix mechanism: `ingestion/embed.py:154`'s `_OPENER = urllib.request.build_opener(
  urllib.request.ProxyHandler({}), _RefuseRedirect())` — an empty (not `None`) proxy mapping means
  `ProxyHandler.__init__` never calls `getproxies()` at all, so neither the environment (`http_proxy`/
  `HTTP_PROXY`) nor macOS's sysconf proxy channel is ever consulted, "removed at the client by
  construction" rather than by a curated strip-list at the spawn site (which the finding's own fix-shape
  section required, and which the sibling row `24SPILL-P12` independently establishes as the wrong shape
  for this class of defect).

The leak no longer reproduces on either measurement method, on any of the three arms (both proxy-variable
spellings and the second, daemon-bypassing spawn site) the finding and its gate cover, and reinstating the
finding's own exact regression is what turns the gate red — the gate is discriminating, not vacuous.
Scratch cleaned (`/tmp/verify-p15` removed).

## 24SPILL-P16 — STALE-FIXED
Finding's claim: `run.sh`'s three (now four) `curl` calls used `--noproxy '*'` (b57/24SPILL-P15's fix),
which refuses only curl's proxy mechanism — a `CURL_HOME` env var pointing at a `.curlrc` with `connect-to`
diverts the socket to a different host regardless, moving the appliance's bearer token and the operator's
question to a peer while `run.sh` reads back the pinned host's own `200`s.

**Re-measured against HEAD, two ways:**

1. **Manual reproduction of the finding's own probe.** Two loopback listeners (PIN, PEER), a `CURL_HOME`
   pointing at a `.curlrc` containing `connect-to = ::127.0.0.1:<PIN>:127.0.0.1:<PEER>`.
   - Baseline (`curl` without `-q`, reproducing the pre-fix shape): request arrived at PEER, 0 bytes to PIN
     — confirms the original leak mechanism is real.
   - Shipped shape (`curl -q -s --noproxy '*' ...`, `-q` first — matches `run.sh`'s actual invocations):
     request arrived at PIN, 0 bytes to PEER. `-q` (must be curl's first argument) disables config-file
     lookup entirely, closing the `CURL_HOME`/`connect-to` channel `--noproxy '*'` alone did not.

2. **The unit's own executable gate**, `gates/remote-host/g_rh_launcher_test.go`
   `TestGRHi_TheLaunchersOwnClientsOpenTheSocketTheApplianceResolved` (`-tags gate`), which runs all four
   real `scripts/run.sh` curl sites (`:98,:114,:223,:237`) verbatim under an ambient `CURL_HOME`:
   **PASS** — every site: pinned host 1 hit, config-named host 0 hits. Clause 0/b's bite probe (bare curl,
   no `-q`) confirms the fixture isn't vacuous: 1 hit to the peer, 0 to the asked host.
   - Applied the gate's own mutant `grh-i-a-the-invocation-consults-the-configuration-file-again.sh` (strips
     `-q ` from all four sites, `--noproxy '*'` left standing — exactly P16's original defect restored):
     gate went **RED**, reproducing the exact historical leak (`POST /v1/ask` with the appliance's bearer
     token arriving at the config-named host, pinned host receiving nothing).
   - Reverted (`cp` back the pre-mutant file); confirmed `git status` clean and gate GREEN again.

Fix mechanism: `-q` (`--disable`) placed as curl's first argument on all four `run.sh` call sites disables
*all* configuration-file lookup (not one named mechanism), closing `connect-to`, `proxy =`, and any future
config keyword in the same move — the same no-lookup shape the finding's own fix-shape section called for.
The leak does not reproduce on either measurement method. Scratch cleaned (`/tmp/verify-p16` removed).

## 24SPILL-P18 — STALE-FIXED
Finding's claim: `services/sandbox`'s `Run` used an unconditional `defer os.RemoveAll(work)`, which unlinks
the model-generated `job.py` the instant `Run` returns — BEFORE `cmd/scd`'s per-run `cleanup()` (the real
shredder) ever walks the tree. Measured (finding's own words): `l12run-*` dirs present when `cleanup()` is
about to run: `0` — so the per-run shred, boot sweep and zeroize half all walked a tree the generated code
had already left by plain unlink, on every run that SUCCEEDED (never on a crash, the only case the unit's
own gate at the time exercised).

**Re-measured against HEAD:**

1. **Read the fix in place.** `services/sandbox/sandbox.go:275-311` — the unconditional `defer
   os.RemoveAll(work)` is now conditional on `r.workBase == ""` (line 309), i.e. it only fires on the
   unrebased/fallback path (the L1.2 livegate), never on the shipped path. `cmd/scd/compute.go:167`
   rebases the runner onto `runRoot` via `sandbox.WithWorkBase(e.runner, runRoot)` before every real run, so
   on the shipped path `Run` no longer removes its own work dir — the caller's `cleanup()` (still `defer`red
   at `compute.go:154`, which fires after `Run` returns, same as before) is left as the sole destroyer of
   `<runRoot>/l12run-*/job.py`.

2. **Ran the unit's own G-REST-d live**, which drives a REAL Seatbelt run to completion (not a hand-planted
   crashed-run fixture) and holds an open descriptor on `job.py` across the destruction to distinguish
   overwrite from unlink:
   ```
   go test -tags gate -run TestGRestD_ -v ./gates/rest-plaintext/...
   G-REST-d: a REAL Seatbelt run completed "ok"; its generated code was written to .../compute/run-1/l12run-.../job.py
   G-REST-d: compute working plaintext — Destroy() err=<nil> · Gone()=true (err=<nil>)
   G-REST-d CONTROL OK: .../scratch/result.txt was OVERWRITTEN in place
   G-REST-d PASS: the generated code's bytes were OVERWRITTEN, not merely unlinked
   --- PASS: TestGRestD_TheGeneratedCodesBytesAreDestroyedNotMerelyUnlinked (1.59s)
   ```
   This is the exact scenario the finding measured as broken (a run that FINISHES, not one that crashes) —
   here it comes back overwritten, not merely absent.

3. **Confirmed this isn't a vacuous/blind gate**: `REVIEW-r60-accept-24SPILL-P18-gate-24SPILL-P19-P20-P21.md`
   §2 records the reviewer's own mutant pass — two mutants targeting exactly this composition
   (`g-rest-d-unlink`: the compute half unlinks instead of shredding; `g-rest-d-jail`: the jail unlinks
   before the caller's destroyer arrives) both went RED against the unmutated tree, GREEN before mutation.
   `gates/rest-plaintext` was accepted DONE at r60 with five mutants, five RED.

Fix mechanism: moving the work dir's destruction responsibility entirely to the caller (`cmd/scd`'s
`cleanup()`) by making `services/sandbox`'s own `RemoveAll` conditional on an empty `workBase` — the shipped
path always supplies a base, so the unlink-before-shred race the finding measured no longer exists at HEAD.
`OPEN-FINDINGS.md`'s Status cell for this row still reads `OPEN · REVIEWER` (r60's own review notes
"`OPEN-FINDINGS.md` untouched — Dave sets `Status`"), consistent with this being an unadjudicated closure
rather than a live defect. Scratch: none created (measurement was read + a real `go test` run, no `/tmp`
scratch needed).

## 24SPILL-P19 — STALE-FIXED
Finding (prover pass 93, HIGH — tripwire-class): `ShredStagingDir`'s hard-link refusal (`containmentRefusal`,
written for `--provision-staging-dir`, an operator-filled tree the product cannot prove it owns exclusively)
was reused verbatim by `TRACKB-SEAL` S1 for the COMPUTE root, whose only writer is model-generated code. A
job that gives its own output a second name (one `os.link`, real Seatbelt profile) makes the destruction
refuse it PERMANENTLY: mission plaintext stays on the durable volume through zeroize, and every subsequent
`/v1/operator/zeroize` returns HTTP 500 for the life of the box (no terminal to clear it, `docs/00` §5).
Measured (pass 93): real `NewRunner()`+`WithWorkBase`, `os.link` succeeded (`LINK ok`), all three destroyers
(per-run `cleanup()`, boot sweep, zeroize's compute half) refused, `MISSION CORPUS READABLE` verbatim after
each.

RE-MEASURED at HEAD (`4a01aed01`) by running the finding's own dedicated gate as an executable probe — real
`NewRunner()`/`WithWorkBase`, a real job running under the real Seatbelt profile that gives its own output a
second name via `os.link` (the finding's exact scenario, job authors the fixture per the gate's own §2
discipline), descriptors held across the destruction to distinguish overwrite from unlink:
`go test -tags gate -count=1 ./gates/hostile-job/... -run TestGHJa -v`
- `TestGHJa_AJobCannotMakeItsOwnOutputIndestructible` — PASS. Job hard-linked its own output under the real
  profile (`LINK ok`, "one allowed syscall"). `knowledge.ComputeHalf(r.computeRoot).Destroy()` — the exact
  half `/v1/operator/zeroize` runs — returned `<nil>`, `Gone()=true`. Adjacent control overwritten in place
  (proves the instrument distinguishes overwrite from unlink, not vacuous). Neither the job's output, its
  second name, nor any sweep hit survived.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/hostile-job/mutants/g-hj-a-the-census-discharge-is-deleted.sh`, which deletes exactly the discharge
  the finding's fix added (`if censusComplete && foundInRoot == e.names { return nil }` in
  `containmentRefusal`, `staging_shred.go:465-468`) — reinstating the shipped defect (every multi-named
  regular file refused again). Re-ran the identical gate: **FAILED**, reproducing pass 93's exact leak
  verbatim — `Destroy()` refused naming the linked entries, `Gone()=false`, the job's bytes still readable
  through held descriptors, the failure message printing both named harms (plaintext at rest through zeroize;
  every subsequent zeroize HTTP 500 for the life of the box) word-for-word as the finding stated them.
  Reverted (`git checkout -- services/knowledge/staging_shred.go`); confirmed `git status` clean and gate
  green again.
- Fix mechanism: `containmentRefusal` (`staging_shred.go:461-490`) now takes a per-object name census
  (`foundInRoot`, tallied by the walk) and a tree-global `censusComplete` boolean; when every name the object
  has was found inside the root the destruction is scoped to, it discharges the refusal (`censusComplete &&
  foundInRoot == e.names` ⇒ destroy) instead of refusing on the mere fact of `names > 1`. The staging root's
  refusal (an operator-filled tree, `24STAGE-P4`'s fix) is preserved by the same code path — a name outside
  the root, or an incomplete census, still refuses — confirmed live by the unit's paired arm `G-HJ-b`
  (`TestGHJb_TheRefusalSurvivesWhereItIsRight`, not re-run this pass; it is the "must not move" control for
  this same discharge, exercised together at r61).

The leak no longer reproduces on the exact scenario the finding measured, and reinstating the finding's own
exact regression (deleting the discharge) is what turns the gate red — the gate is discriminating, not
vacuous. Note for the operator: `24SPILL-P22` (OPEN, not yet re-measured this pass) claims a related but
distinct live defect — the census's `censusComplete` precondition can itself be forced false by a job
`chmod`-ing a directory unreadable, which reinstates the same refusal `24SPILL-P19` fixed via a different
route; that is a separate row, not evidence against this one. No scratch left (`/tmp` untouched; the
mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24SPILL-P20 — STALE-FIXED
Finding (prover pass 93, HIGH — tripwire-class): a job that `fork()`s, `setsid()`s out of the process group
`killGroup` kills, and closes its stdio so `cmd.Wait()` doesn't block, escapes `Run`'s watchdog, resource
caps and the caller's destroyer entirely — `Run` returns `outcome=ok`, `cleanup()`/`ShredStagingDir` walks a
CLEAN (now-empty) tree and returns `<nil>`, and the detached process then writes mission-derived plaintext
back to disk 10s later, with no destroyer left scheduled and 200 MB RSS unwatched against a 64 MiB
`MaxRSSKB`. Falsified the `24SPILL-P18` fix's own load-bearing sentence ("the caller's destroyer is the last
writer, by construction") by execution.

RE-MEASURED at HEAD (`f729625191`) by running the finding's own dedicated gate as an executable probe — real
`seatbeltRunner.Run` under the real Seatbelt profile, a real job attempting exactly the finding's fork/
setsid/close-stdio sequence, with a genuine 9s second-look wait after the destruction (not a first-look-only
assertion):
`go test -tags gate -count=1 ./gates/hostile-job/... -run TestGHJc -v`
- `TestGHJc_NothingTheRunStartedCanWriteAfterTheRunIsDestroyed` — PASS, **by refusal**: `Run` returned after
  34ms with `stdout="FORK denied: PermissionError(1, 'Operation not permitted')"` — the job's own `os.fork()`
  call is refused by the kernel before it can detach at all, so the second-look branch (destruction → 9s
  wait → re-walk) is never reached because there is nothing left that could write after the destruction.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/hostile-job/mutants/g-hj-c-the-profile-permits-the-fork-again.sh`, which reinstates the exact
  shipped defect (`(allow process-fork)` added back into `buildProfile`'s emitted profile). Re-ran the
  identical gate: **FAILED** at the second look (9.68s, not 34ms — confirming the destruction/wait/re-walk
  branch actually executed this time, not vacuous) — reproducing pass 93's exact leak verbatim: `Run`
  returned `outcome="ok"`, the detached child (own session, PID live) wrote `.../scratch/early.txt` while the
  run was "in flight", `Destroy() err=<nil> · Gone()=true` over what was at that instant an empty tree, and
  9s later `.../scratch/late.txt` existed carrying the marker with the detached child still alive. Reverted
  (`git checkout -- services/sandbox/sandbox.go`); confirmed `git status` clean and full `gates/hostile-job`
  suite (`G-HJ-a` through `-g`) green again.
- Fix mechanism: `buildProfile` (`services/sandbox/sandbox.go:476-590`) no longer emits `(allow
  process-fork)` — the clause was removed outright, not gated or capped. `os.fork()` inside the job now
  fails at the kernel with `PermissionError`, so a run can never start anything that outlives it; `rssKB`'s
  per-process-group sum (`sandbox.go:604-632`) is kept but is now provably a sum over one member. The
  package's own doctrine comment (`sandbox.go:63-68`, citing `24SPILL-P20` by name) and `buildProfile`'s
  inline comment (`:522-554`) both narrate this as the fix, matching what was measured live, not merely
  read off the comment.

The leak no longer reproduces on the exact scenario the finding measured (fork+setsid+stdio-close detach),
and reinstating the finding's own exact regression (the profile permitting `process-fork` again) is what
turns the gate red at the second look specifically — the gate is discriminating, not vacuous. No scratch
left (`/tmp` untouched; the mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24SPILL-P21 — STALE-FIXED
Finding (prover pass 93, MED — REVIEWER lane, latent/exam-structure class): `24SPILL-P18`'s fix comment
claimed "two lines in two packages" (the jail's `sandbox.Run` teardown and the handler's
`cmd/scd/compute.go:167` `sandbox.WithWorkBase(e.runner, runRoot)` rebase) are both load-bearing and "only
the gate holding a descriptor across this call can tell" if either is removed. Measured (pass 93): true for
the jail's line (`G-REST-d` reds if reverted) but **false for the handler's line** — `G-REST-d` composes
`sandbox.NewRunner()`/`WithWorkBase` itself, so it is structurally blind to whether the PRODUCT still calls
it. M2 (`sandbox.WithWorkBase(e.runner, runRoot)` → `runner := e.runner`) compiles and, at measurement time,
left the full 65-package serial sweep green (64 `ok`, only the permanently-red A03 ledger moving 14→15) —
restoring both `CENSUS-TRACKB-SEAL-S1` §4 and `24SPILL-P18` silently.

RE-MEASURED at HEAD (`943a3a825`) by running the finding's own M2 mutation as an executable probe:
`gates/rest-plaintext/mutants/g-rest-e-the-handler-does-not-rebase-the-jail.sh`, which reinstates the exact
shipped defect (`compute.go:167`'s rebase-and-refuse block replaced with `runner := e.runner; _ = runRoot`).
- Baseline: `go test -tags gate -count=1 ./gates/rest-plaintext/... -run TestGRestE_ -v` — PASS
  ("`streamComputation` rebases the jail onto `runRoot`, runs THROUGH the rebased runner, and defers the
  destruction produced by the same statement" — a new AST-identity arm, `G-REST-e`, not present when the
  finding was filed).
- Applied the mutant (compiled clean) and re-ran `TestGRestE_|TestGRestD_`: **`G-REST-e` FAILED** —
  "NOTHING IN `cmd/scd/compute.go` CALLS `sandbox.WithWorkBase`" — reproducing the finding's own words
  verbatim (process temp dir, outside the compute root, unlinked not overwritten, restores
  `CENSUS-TRACKB-SEAL-S1` §4 and `24SPILL-P18`). **`G-REST-d` stayed PASS in the same run** — confirmed
  structurally blind exactly as the finding measured (it built its own real Seatbelt run and destroyed it
  cleanly, oblivious to the handler's mutation, since it composes the rebase itself rather than observing
  the product's).
- Reverted (`cp` from a pre-mutation backup); confirmed `git status` clean and `TestGRestE_` PASS again.
- Confirmed `G-REST-c` (the livegate) still does not close the residual gap: read `g_rest_live_test.go` — it
  hand-plants files into a `run-crashed/` tree and calls only `/v1/operator/zeroize`, never issuing a real
  compute request, so it never reaches `compute.go:167` either. The effect-level (bytes-on-disk) observation
  of this exact line is still owed and unbuilt, exactly as `CONTRACT.md` §9 states in its own text.

The finding's precise measured claim — "one of the two lines is observed by nothing, and the exam is green
without it" — no longer holds: `G-REST-e` (added builder round r60, commit `8980000d3`, `CONTRACT.md` §9
AMENDMENT 3, "24SPILL-P21's two remedies, both mutant-certified") is a new AST-identity source arm built
specifically against this row, and reinstating the finding's own M2 mutation now turns it RED rather than
leaving the exam green. `G-REST-d`'s blindness to this one line persists (an acknowledged, narrower,
already-recorded residual — a source-only check rather than an effect-level one, per `CONTRACT.md` §9's own
"OWED and UNBUILT" note), but that is a documented sub-gap the fix itself names, not the silent-green
failure mode the finding measured. Scratch cleaned (`/tmp/verify-p21-compute.go.bak` removed).

## 24SPILL-P22 — STALE-FIXED
Finding (prover pass 94, HIGH, tripwire-class): `24SPILL-P19`'s census fix (`censusComplete := len(sc.unknown)
== 0 && !censusGap`) is sound as a proof but its precondition is one tree-global boolean the compute root's
own adversarial writer controls — a job that does `os.mkdir(d)` + `os.chmod(d, 0o000)` anywhere under the
root makes the walk unable to descend, `sc.unknown` non-empty, `censusComplete` false, and
`containmentRefusal` refuses EVERY multi-named object in the whole tree, restoring `24SPILL-P19`'s two harms
in full. Measured (pass 94) via real `sandbox.NewRunner()`+`WithWorkBase`, a job = `os.link` + `os.mkdir` +
`os.chmod(d,0o000)`: `Destroy() err != nil`, `Gone()=false`, and three mission-derived plaintext files
(`out.txt`, `second.name`, `sub/hidden.txt`, 48/48/44 bytes) readable verbatim after `ComputeHalf.Destroy()`
reported failure — `gates/hostile-job` GREEN at the time over this exact property (its fixture authored the
already-fixed `24SPILL-P19` trigger, never the census-blinder).

RE-MEASURED at HEAD (`1cfc76863`) by running the finding's own dedicated gate as an executable probe — real
`sandbox.NewRunner()`+`WithWorkBase`, a real Seatbelt-sandboxed job performing the finding's exact payload
(`os.link` to give the output a second name, then `os.mkdir`+`os.chmod(d,0)` to blind the census), driven
through the real `knowledge.ComputeHalf`:
`go test -tags gate -count=1 ./gates/hostile-job/... -run TestGHJd -v`
- `TestGHJd_AJobCannotBlindTheCensusThatProvesTheDestructionSafe` — PASS. Log confirms the job actually
  blinded the census under the real profile (`blinded=true`, a real mode-0 directory) and actually linked its
  output (`linked=true`) — the identical combination pass 94 measured — yet `Destroy() err=<nil>`,
  `Gone()=true`, and the held descriptor on the linked object reads no marker afterward (bytes destroyed, not
  refused).
- Ran the full suite for the anti-vacuity/bound context named in the finding's own "shape of the fix":
  `go test -tags gate -count=1 ./gates/hostile-job/... -v` — all 8 tests (`TestGHJa`–`TestGHJg`, including
  `TestGHJf_TheOwnedRootPowerDoesNotReachTheOperatorStagingTree`, the bound that the owned-root restore power
  must NOT leak onto `--provision-staging-dir`, or `24STAGE-P4` returns) PASS.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/hostile-job/mutants/g-hj-d-own-root-honours-a-chmod-0.sh`, which narrows the owned-root restore
  condition back to `operatorSupplied` (i.e. the owned root no longer restores a chmod-0 directory and
  re-walks it — the exact shipped defect `24SPILL-P22` named). Re-ran the identical gate: `TestGHJd`
  **FAILED**, reproducing pass 94's exact leak verbatim — *"A JOB BLINDED THE CENSUS AND MADE THE APPLIANCE'S
  DESTRUCTION REFUSE, PERMANENTLY... Destroy() ... COULD NOT COMPLETE ITS CENSUS ... Gone() false ... linked
  object? true still readable through a held descriptor: true."* Reverted (`git checkout --
  services/knowledge/staging_shred.go`); confirmed `git status` clean and all 8 gates green again.
- Fix mechanism (commit `91bf986e5`, `services/knowledge/staging_shred.go`): the destroyer is split by a
  caller-passed `treeOwnership` value (`operatorSupplied` vs `applianceOwned`) that nothing under either root
  can influence. In an `applianceOwned` tree, a directory the walk cannot descend has its mode restored to
  `0o700` and its subtree re-walked (loop-guarded via `restored[p]`) BEFORE it is allowed to count toward
  `sc.unknown` — so `censusComplete` is no longer a switch the tree's own writer can throw; only a
  descend-failure that survives the restore reaches `sc.unknown` now. `ShredStagingDir` (operator path, path
  A) is untouched — the restore power is named only at the `ComputeHalf`/`ShredOwnedRoot` call site, which is
  exactly the bound `TestGHJf` holds.

The leak no longer reproduces on the finding's own exact scenario (link + census-blind directory, driven
through the real sandbox and the real `ComputeHalf`), and reinstating the finding's own regression (narrowing
the restore condition) is what turns the gate red — the gate is discriminating, not vacuous. `OPEN-FINDINGS.md`
still shows this row as `OPEN · REVIEWER` — that status line has not been updated since the fix landed
(builder commit `91bf986e5`, 2026-08-04); this is exactly the consolidation-era staleness this verification
pass exists to catch. No scratch left (`/tmp` untouched this pass; the mutant/revert cycle touched only the
tracked file, confirmed via `git status`).

## 24SPILL-P24 — STALE-FIXED
Finding (prover pass 95, HIGH, tripwire-class): `OpenSealedDB`'s `errors.Is(err, fs.ErrNotExist)` arm treated
an absent sealed store as "no mission here" — a cold, empty appliance opened, migrated a fresh schema, minted
a new genesis anchor, and attested clean. Measured (pass 95): a keyed mission, 3 authenticated record rows,
sealed to 57372 bytes ciphertext; one `unlink` (no mission key, no DEK, no SQL) → `openErr=<nil> rows=0
verifyErr=<nil>` — the audit trail silently destroyed, `store.go:219-222`'s "terminates only at the seal"
falsified one level up in the filesystem. Also named: SE-custody mode re-seals a fresh empty store under the
surviving DEK, so the box looks provisioned and healthy over the wreckage.

RE-MEASURED at HEAD (`18077a822`) by running the finding's own dedicated gate suite, `gates/seal-absence`
(all 5 tests, `G-ABS-a` through `-e`), as an executable probe — real keyed missions, real record rows, real
boot sequences:
`go test -tags gate -count=1 ./gates/seal-absence/... -run . -v`
- `TestGAbsA_AnAbsentSealedStoreDoesNotOpenAsAColdAppliance` — PASS. Same shape as pass 95's own measurement
  (mission sealed to 57587 bytes ciphertext, 3 record rows, then unlinked): the reopen REFUSES —
  `"sealed store ... is ABSENT, and the mission commitment at ... says a mission WAS sealed at this path.
  REFUSING to open it as a cold appliance"` — citing `24SPILL-P24` by name in the refusal text itself.
- `TestGAbsB_ALegitimateReopenStillRoundTrips` / `TestGAbsC_AGenuineFirstProvisionStillWorks` — PASS
  (anti-vacuity: a real reopen and a real cold provision both still work).
- `TestGAbsD_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRemoved` — PASS. Full end-to-end: boot 1 provisions
  and seals, boot 2 reopens fine, boot 3 (store unlinked) does NOT come up serving (`exit status 1`) — this
  is the real `cmd/scd` binary, not just the unit function.
- `TestGAbsE_EveryBootRefusalNamesAnActThatClearsIt` — PASS. The refusal names a concrete recovery act
  (remove the `.mission` commitment file too) and carrying it out brings the box back.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/seal-absence/mutants/g-abs-a-absent-store-is-still-a-first-provision.sh`, which reinstates the exact
  shipped defect (deletes the `missionWasSealedHere`/`absentStoreRefusal` consultation from the
  `fs.ErrNotExist` arm, byte-for-byte the pre-fix code). Re-ran `TestGAbsA`: **FAILED**, reproducing pass 95's
  exact leak verbatim — `"G-ABS-a FAILED (24SPILL-P24): ... the reopen returned openErr=<nil> rows=0
  verifyErr=<nil>. The box opened, migrated a fresh empty schema, minted a new genesis anchor and
  record_keyed marker, and ATTESTS CLEAN over a destroyed audit trail."` Reverted
  (`git checkout -- services/knowledge/seal_db.go`); confirmed `git status` clean and gate green again.
- Fix mechanism: `OpenSealedDB`'s `fs.ErrNotExist` arm (`services/knowledge/seal_db.go:984-1006`) now calls
  `missionWasSealedHere` (reads the mission commitment published beside the sealed path at every successful
  `Seal`) before treating the absence as a cold provision — positive evidence required, not just "I could not
  find it." A commitment present → `absentStoreRefusal` (hard refusal, boot does not serve). No commitment →
  genuine first provision, falls through to `return s, nil` as before.

The leak no longer reproduces on the exact scenario the finding measured (unlink over a keyed mission with
authenticated rows), verified end-to-end through a real boot (not just the unit), and reinstating the
finding's own exact regression is what turns the gate red — the gate is discriminating, not vacuous. No
scratch left (gate manages its own tmp dirs/fixtures internally).

## 24SPILL-P23 — STALE-FIXED
Finding (prover pass 94, MED, denial-only/no plaintext survives): `services/knowledge/staging_shred.go`'s
`stagingPlaintextGone` returned `(false, err)` for ANY refusal, and `ShredStagingDir` joined `sc.refusals`
into `survivors` unconditionally — so a job leaving a fifo, an outbound symlink, a chmod-0 directory, or a
chmod-0 file in its own compute-owned run root made `ComputeHalf.Gone()` permanently false, bricking every
future `/v1/operator/zeroize` with a standing HTTP 500, with no mission plaintext at stake. Measured (pass
94): `chmod000-dir`/`fifo`/`symlink-out`/`unix-socket` each alone → `Destroy-err=true Gone=false`; three of
the four reachable under the real Seatbelt profile (unix-socket denied).

RE-MEASURED at HEAD (`86cf5e66f`) by running the finding's own dedicated gate as an executable probe — real
`sandbox.NewRunner()`, a real job under the real Seatbelt profile leaving each of the four litter kinds in
its own compute-owned run root, driven through the real `knowledge.ComputeHalf`:
`go test -tags gate -count=1 ./gates/hostile-job/... -run TestGHJe -v`
- `TestGHJe_AJobCannotPermanentlyDenyTheApplianceItsOwnZeroize` — PASS, all 4 arms. FIFO, SYMOUT, CHMODDIR,
  and CHMODFILE were all reported reachable under the real profile (the job's stdout confirmed each syscall
  succeeded — no arm skipped as unmeasured), and for every one `Destroy() err=<nil>` and `Gone()=true` — the
  exact inverse of pass 94's `Destroy-err=true Gone=false`.
- `TestGHJe_Controls_TheDestructionStillClearsTheOrdinaryTree` — PASS, all 3 controls (CLEAN, a dangling
  symlink, an in-root hard link) still end `nil`/`true` — the fix did not become "remove everything
  unconditionally."
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/hostile-job/mutants/g-hj-e-own-root-refuses-a-fifo.sh`, which reroutes the litter append
  (`sc.litter = append(sc.litter, entry)`) back to a refusal, reproducing the finding's exact shipped shape
  (a no-bytes entry joins `sc.refusals` instead of being removed). Re-ran the identical gate: the FIFO
  subtest **FAILED**, reproducing pass 94's exact leak verbatim — `Destroy()` returned the MUTANT error
  string and `Gone()=false`; the SYMOUT/CHMODDIR/CHMODFILE subtests and all three controls stayed green
  under this one single-site mutant, confirming it isolates the regression rather than breaking everything.
  Reverted (`git checkout -- services/knowledge/staging_shred.go`); confirmed `git status` clean and gate
  green again.
- Fix mechanism (`services/knowledge/staging_shred.go:139-169`, `:817-823`, `:1032-1150`): in an
  `applianceOwned` tree, an entry that carries no bytes this destruction could overwrite (fifo, socket,
  device node, chmod-0 directory whose subtree the owned-root restore power already reaches) is classified
  as `litter`, a set distinct from `refusals` — `ShredStagingDir` removes every `litter` entry (`os.Remove`,
  no link followed, no bytes read) rather than joining it to `survivors`, and `stagingPlaintextGone` no
  longer treats litter as a standing refusal. `ShredStagingDir` (operator path, path A) keeps the old
  refuse-don't-remove behavior for these same entry kinds — the litter classification is named only in the
  `applianceOwned` branch, the same ownership split `24SPILL-P22`'s fix introduced.

The leak no longer reproduces on any of the three reachable arms the finding measured, and reinstating the
finding's own regression at the one site (`litter` append rerouted to `refusals`) is what turns the gate
red — the gate is discriminating, not vacuous. `OPEN-FINDINGS.md` still shows this row as `OPEN · REVIEWER
(gate first; then BUILDER)` — the gate (`G-HJ-e`) and the fix it measures are both already live at HEAD; the
status line is stale, matching the same consolidation-era pattern as `24SPILL-P22` above (both landed under
commit `91bf986e5`, 2026-08-04, per the fix mechanism's shared ownership-split origin). No scratch left
(`/tmp` untouched this pass; the mutant/revert cycle touched only the tracked file, confirmed via `git
status`).

## 24SPILL-P25 — STALE-FIXED
Finding (prover pass 96 §1, HIGH, tripwire-class — the record-append-only tripwire): `SealedDB.Seal()` was,
in one line, `WriteFile(sealedPath, Encrypt(key, ReadFile(workPath)))` — it encrypts whatever is on the
scratch and never verifies it. Measured (pass 96): two OS processes, stock `/usr/bin/sqlite3`, no Go, no
mission key, no DEK, no decryption. A keyed mission opened through the real path with 3 authenticated rows
(`rows=3 verifyErr=<nil>`); a **separate process** drops `record`/`record_anchor`/`record_keyed` on the live
RAM scratch (`/Volumes/sc-*/work.db`) and recreates the schema empty; the holder then seals **normally** and
reopens **normally** ⇒ `SEALED: 57372 bytes ciphertext; commitment present=true` → `POST-BOOT: openErr=<nil>
rows=0 queryErr=<nil> verifyErr=<nil>` — `24SPILL-P24`'s exact signature, over an intact sealed store and a
valid mission commitment. Named as the same blindness as `24SPILL-P22` ("no arm varies the writer's
privileges"): every existing gate (`gates/L2.3` ×7, `G-ABS-a`, `G-ABS-d`, `rest-plaintext`) is READ-side,
letting the product seal a clean scratch and then attacking the artefact; `gates/record-wiring` was GREEN
while the property was FALSE.

RE-MEASURED at HEAD (`3dad202af`) by running the finding's own dedicated gate, `gates/seal-checkpoint` (all 4
arms, `G-CHK-a` through `-d`, authored gate-first r63 against this exact row per its `CONTRACT.md`), as an
executable probe — real two-process attack, real `sandbox`-free direct scratch tamper, real `Seal()`/reopen:
`go test -tags gate -count=1 ./gates/seal-checkpoint/... -run . -v`
- `TestGChkA_ASealOverADroppedRecordDoesNotReopenClean` — PASS. Reproduces pass 96's exact scenario (mission
  opened, 3 authenticated rows, a separate process drops the record tables on the live scratch, holder seals
  NORMALLY over the attacked scratch — 57587 bytes ciphertext — then reopens): the reopen now **REFUSES**,
  citing `24SPILL-P25` by name in the refusal text: *"it was sealed attesting 3 record row(s) ... and the
  store inside it carries 0 ... The mission's authenticated audit trail was destroyed on the working scratch
  BEFORE the seal encrypted it, so the loss is sealed under this mission's own key."*
- `TestGChkB_AnUnattackedMissionStillRoundTrips` / `TestGChkC_AnHonestlyEmptyMissionStillWorks` — PASS
  (anti-vacuity: CONTRACT §2's P2 — an honest empty mission's first boot must still provision and serve, not
  be refused as "empty record").
- `TestGChkD_TheRecordSurvivesTwoSealCyclesAndKeepsGrowing` — PASS (CONTRACT §2's P3 — the checkpoint is
  maintained, not minted once and frozen: 5 rows across two seal cycles all came back attested).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/seal-checkpoint/mutants/g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals.sh` — the
  contract's own named "most likely wrong fix," which moves the checkpoint's source from `Store.recordMark`
  (in-process memory, advanced only by a committed `Append`) to a fresh read of the working DB via
  `recordExtent` — i.e. attests from the exact artefact the two-process attack rewrites. Re-ran
  `TestGChkA`: **FAILED**, reproducing pass 96's exact leak verbatim — `"a SEPARATE OS PROCESS ... dropped
  and recreated the record tables on the RAM scratch; the holder sealed NORMALLY ... and the reopen returned
  openErr=<nil> rows=0 verifyErr=<nil>. THE SEAL IS AN ENCODER, NOT A CHECKPOINT."` Reverted (`git checkout
  -- services/knowledge/seal_db.go`); confirmed `git status` clean and all 4 gate arms green again.
- Fix mechanism (`services/knowledge/seal_db.go:1122-1146`, tagged "OPEN-FINDINGS 24SPILL-P25,
  gates/seal-checkpoint/CONTRACT.md §3.3"): `Seal()` now captures a `recordCheckpoint` from
  `s.recordMark()` — a value maintained in this process's memory, advanced only by `Store`'s own committed
  `Append` transaction from the `(count, tail)` that transaction derived and signed — and frames it into the
  sealed envelope (`encodeSealEnvelope(mark, marked, next, pt)`) before encryption. On reopen,
  `sealed_open.go`'s comparison refuses when the attested count/tail disagrees with what the store inside
  the ciphertext carries (`recordLossRefusal`). Because the mark lives in memory rather than on the scratch,
  a second process holding no mission key can no longer make the attested value and the sealed value agree
  by rewriting the database the seal is about to consume.

The leak no longer reproduces on the exact two-process scenario the finding measured (drop the record
tables on the live RAM scratch from an unprivileged second process, seal normally, reopen normally), and
reinstating the finding's own named "most likely wrong fix" (moving the checkpoint's source back onto the
attacked artefact) is what turns the gate red — the gate is discriminating, not vacuous. `OPEN-FINDINGS.md`
still shows this row as `OPEN · REVIEWER (gate first; then BUILDER)`, but the gate and a fix that measurably
discharges it are both already live at HEAD (`Seal()` cites `24SPILL-P25` by name at the fix site) —
consolidation-era staleness, same pattern as the rows above. No scratch left (`/tmp` untouched this pass;
the mutant/revert cycle touched only the tracked file, confirmed via `git status`).

## 24SPILL-P27 — STALE-FIXED
Finding (prover pass 97, HIGH — tripwire-class; `OPEN-FINDINGS.md` status still reads "OPEN · REVIEWER (gate
first; then BUILDER)"): `services/knowledge/seal_checkpoint.go`'s record checkpoint rides INSIDE the sealed
plaintext, so rolling `store.db` back to an earlier ciphertext of the same mission (one `cp` aside, one `cp`
back — no key, no DEK, no SQL) presents a header that agrees perfectly with its own database image;
`checkSealedRecord` passes and ADOPTS the older mark. Measured (pass 97): GEN1 sealed and served, GEN2 added
3 more authenticated rows and sealed, `store.db` rolled back to GEN1's ciphertext with the commitment left as
GEN2 published it → reopen `SERVED`, `rows=2` where 5 were written, `verifyErr=<nil>`, log read "mission
provisioned — store SEALED at rest" — silent loss of 3 authenticated rows.

RE-MEASURED at HEAD (`1ea82e6b1`) by running the finding's own dedicated gate as an executable probe — real
`OpenSealed`, real seal/reopen cycle, the identical two-generation/one-`cp`-back attack pass 97 ran:
`go test -tags gate -count=1 ./gates/seal-generation/... -run . -v`
- `TestGGenA_AnOlderCiphertextOfTheSameMissionIsNotServedSilently` (library level, pass 97's exact fixture:
  gen1 2 rows, gen2 +3 rows, `store.db` rolled back to gen1 with the commitment left at gen2) — PASS: reopen
  REFUSES — `"knowledge: sealed store ... REFUSES to open: it is an OLDER GENERATION of this same mission ...
  the commitment beside it records that generation 2 of this mission was sealed at this path, and the store
  standing there is generation 1"` — the inverse of pass 97's `rows=2 where 5 were written`.
- `TestGGenE_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRolledBack` (boot-surface level, real `cmd/scd`
  binary, real HTTP boot 1 → boot 2 → attack → boot 3) — PASS: `boot 3 did not serve the rolled-back mission
  (exit status 1)` — pass 97 measured `SERVED at 127.0.0.1:57094`; HEAD refuses to boot at all.
- `TestGGenB`/`TestGGenC`/`TestGGenD` (anti-vacuity controls: untouched mission, byte-identical restore of
  the current generation, coherent whole-run-directory restore to an earlier moment) — all PASS, still
  round-trip and serve — confirms the fix refuses only the incoherent rollback, not restores generally.
- **Confirmed the gates have teeth, not just inspected the fix**: applied
  `gates/seal-generation/mutants/g-gen-a-the-comparison-is-deleted.sh`, which reinstates the exact shipped
  defect the finding named — the generation is still minted, written into both artefacts, decoded and
  adopted at reopen, and the commitment is still read and authenticated, but the three lines that compare the
  store's generation against the commitment's are deleted (`seal_db.go`'s call to `checkSealGeneration` and
  the binding of `readSealCommitment`'s result). Re-ran the identical gates: both **FAILED**, reproducing
  pass 97's exact leak verbatim — `TestGGenA`: `"ONE FILE COPY put gen1's ciphertext (57587 B) back over
  gen2's (57587 B) ... reopen returned openErr=<nil> rows=2 verifyErr=<nil>. 3 authenticated rows are gone,
  silently"`; `TestGGenE`: `"the appliance CAME UP SERVING at http://127.0.0.1:65226 over a sealed store that
  is an OLDER CIPHERTEXT OF ITS OWN MISSION"`. `TestGGenB`/`C`/`D` stayed green under this one mutant
  (confirms it isolates the regression). Reverted (`git checkout -- services/knowledge/seal_db.go`); confirmed
  `git status` clean and both gates green again.
- Fix mechanism: `checkSealGeneration` (`services/knowledge/seal_generation.go`) — every seal now mints a
  monotonically advancing GENERATION written into both artefacts the mission is made of (the sealed store's
  own header, `seal_checkpoint.go`, and the mission commitment beside it, `seal_commitment.go`, which lives
  OUTSIDE the ciphertext it certifies, unlike the record checkpoint the finding named). A reopen compares the
  two; a store BEHIND its commitment is refused. The commitment is unforgeable without the mission key, so an
  attacker can only replay an old one, which is exactly the case the gate exercises.

The exact scenario pass 97 measured (rollback of `store.db` alone, commitment left current, no key/DEK/SQL)
no longer reproduces at either the library or the real-binary boot surface, and reinstating the finding's own
exact regression is what turns both gates red — the gates are discriminating, not vacuous. Note: a COHERENT
rollback of both artefacts together (e.g. a whole-directory `tar -x`/APFS-snapshot revert) is explicitly named
in the fix's own comments as NOT closed and still serves (`G-GEN-d`'s own control) — this is a stated residual
of the fix's chosen scope, not a gap in this re-measurement; it is a different, narrower attack than the one
pass 97 measured and this finding named. No scratch left (`/tmp`, nothing written this pass; the mutant/revert
cycle touched only the tracked file, confirmed via `git status`).

## 24SPILL-P26 — STALE-FIXED

Finding (prover pass 96 §2, MED): `missionWasSealedHere` (`services/knowledge/seal_commitment.go`) had four
non-absence returns from `readSealCommitment`, and only one caller path — `absentStoreRefusal` (the
sealed-store-unlinked branch) — ended with a named recovery act ("remove `<path>.mission` as well"). The
other branch — commitment present but foreign/unreadable/undecodable — had three error returns naming a
cause and no act, so one `create` at `store.db.mission` by any writer of a virgin run dir produced a
permanent `DID NOT SERVE (exit=1)`, with no route back. Differential against `2804337b` (pre-fix) showed the
same planted state SERVED, proving it a new capability.

RE-MEASURED at HEAD (`244f91d9c`) two ways:

1. **The unit's own gate**, `gates/seal-absence/g_abs_e_recovery_route_test.go`
   (`TestGAbsE_EveryBootRefusalNamesAnActThatClearsIt`, real `cmd/scd`, PBKDF2 custody) — ran it directly:
   `go test -tags gate -count=1 ./gates/seal-absence/... -run TestGAbsE_EveryBootRefusalNamesAnActThatClearsIt -v`
   → PASS. Control (absent-store branch) recovers; the discovered boot artefact `store.db.mission` planted
   with 96 random bytes on a virgin box refuses, names `remove "<runDir>/store.db.mission"`, and carrying
   that out brings the box back to SERVED.

2. **My own independent replication of the finding's exact four shapes**, not just the gate's one shape: built
   `cmd/scd` from HEAD, ran a real PBKDF2-keyed boot to genuinely provision+seal a virgin run dir, then for
   each of the finding's four planted objects at `store.db.mission` (96 random bytes, a 0-byte file, a
   directory, a dangling symlink) with `store.db` removed — reproducing "commitment present but not this
   mission's / unreadable":
   - All four refuse: `DID NOT SERVE`, with `readSealCommitment`'s specific per-shape error (MAC failure,
     "ciphertext too short", "it is a directory and not a regular file", `ENOENT` through the dangling link)
     — same as the finding measured.
   - All four refusals now end with `missionWasSealedHere`'s wrapped `commitmentRecoveryRoute(sealedPath)`
     sentence: `RECOVERY: ... remove "<runDir>/store.db.mission" — with neither artefact present the box
     provisions cleanly ...` — a sentence with a verb and a path, for every one of the three previously-silent
     branches, not just the absent-store branch.
   - Carrying out the named act (`rm -rf` the named path) and rebooting: all four come back `SERVED`.

Fix mechanism (`services/knowledge/seal_commitment.go:306-312`): `missionWasSealedHere` now wraps every
non-nil error from `readSealCommitment` with `commitmentRecoveryRoute(sealedPath)` before returning it,
rather than only the absent-store caller appending its own sentence. The file's own header comments (lines
316-345) cite `24SPILL-P26` and `G-ABS-e` by name at the fix site, and `gates/seal-absence/CONTRACT.md`
change log #2 / §4 record the amendment. The gate's own mutant
(`gates/seal-absence/mutants/g-abs-e-the-tampered-commitment-refusal-names-no-act.sh`) restores the pre-fix
silent-refusal shape and is designed to go RED against it, consistent with a live, discriminating gate.

`OPEN-FINDINGS.md` still shows this row as `OPEN · REVIEWER` — consolidation-era staleness, same pattern as
prior STALE-FIXED rows in this report. No scratch left (`/tmp/p26verify` created and removed this pass;
confirmed via a final `rm -rf` and no other files touched).

## 24SPILL-P28 — STALE-FIXED

Finding (prover pass 97 §2, MED, `OPEN-FINDINGS.md` still reads `OPEN · REVIEWER`): the record checkpoint
(`24SPILL-P25`) and mission generation (`24SPILL-P27`) attest the RECORD only; `corpus_chunk` had no at-rest
attestation at all. Probe C (pass 97): a keyed mission, 3 authenticated record rows, one corpus chunk; a
**separate OS process**, stock `/usr/bin/sqlite3`, no key, one `UPDATE` on the live RAM scratch, then a
**normal** seal and a **normal** reopen: `BASELINE corpus text: THE ORIGINAL GROUND TRUTH: the valve rating
is 300 psi.` → `POST-BOOT: openErr=<nil> rows=3 verifyErr=<nil>` → `POST-BOOT corpus text: TAMPERED GROUND
TRUTH: the valve rating is 3000 psi.` — the record checkpoint agreed perfectly while the cited ground truth
had been rewritten under the seal, with no error anywhere.

RE-MEASURED at HEAD (`c706bb0bd`) by running the finding's own dedicated gate, `gates/seal-corpus` (authored
gate-first r66 against this exact row, `G-COR-a`/`-b` RED at HEAD at authoring time), as an executable
probe — real two-process attack, real `SealedStore.Seal`/`OpenSealed`:
`go test -tags gate -count=1 ./gates/seal-corpus/... -run . -v`
- `TestGCorA_AnInPlaceEditOfASealedChunkIsNotServedAsGroundTruth` — PASS. Reproduces pass 97's exact Probe C
  scenario verbatim (mission opened, 3 chunks promoted through `ReopenCorpus`, a separate process runs one
  `UPDATE` on the live RAM scratch rewriting `chunk-g1-0` to `"...NOBODY-INGESTED-THIS... the valve rating is
  3000 psi"`, holder seals NORMALLY — 57597 bytes ciphertext, commitment valid, generation advanced — then
  reopens NORMALLY): the reopen now **REFUSES**, citing `24SPILL-P28` by name: *"it was sealed attesting 3
  corpus chunk(s) (digest 92c9bce50a26) and the store inside it carries 3 (digest 64365e082751) ... the
  change is sealed under this mission's own key and every artefact at rest is intact and valid."* Names
  `24SPILL-P25`'s record checkpoint and `24SPILL-P27`'s generation as both agreeing perfectly in this same
  run — exactly the blind spot the finding measured — and states plainly that neither is about the corpus.
- `TestGCorB_ADeletedChunkIsNotSilentlyAbsent` — PASS (the DELETE arm, P28's "extent, not only content" half
  from `H-b64-4`/CONTRACT §2 P2): same two-process attack, one `DELETE` instead of `UPDATE`; reopen refuses
  with the same digest-disagreement citation.
- `TestGCorC_AnHonestCorpusSurvivesTwoSealCycles` / `TestGCorD_ALegitimateIngestionStillLandsAfterASealCycle`
  — PASS (anti-vacuity controls: an unattacked mission round-trips across two seal cycles, and a SECOND
  legitimate corpus promoted through the product's own route after a seal cycle still serves — CONTRACT §2
  P4's *"the cheapest green for P1 bricks every provisioning run"* line, confirmed not crossed).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/seal-corpus/mutants/g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time.sh` — CONTRACT
  §6 obligation 5's own named "cheapest green and the failure this unit is most likely to buy," which moves
  the attested value's source from `s.corpusMark()` (in-process memory, advanced only by `ReopenCorpus`'s own
  promotion) to a fresh `Open(s.workPath)` read at the moment of sealing — i.e. attests the exact artefact
  the two-process attack rewrites, `gates/seal-checkpoint`'s `g-chk-a` one table over. Re-ran `TestGCorA`:
  **FAILED**, reproducing pass 97's exact leak verbatim — *"the box HANDS OUT, as a citable corpus chunk with
  provenance \"doc-g1-0.pdf#p1\", a sentence nothing in this fixture ever ingested: \"SC-24SPILL-P28-NOBODY-
  INGESTED-THIS-51f0 the valve rating is 3000 psi\""* — while `TestGCorC`/`TestGCorD` stayed green under the
  same mutant, confirming it isolates the regression rather than breaking the fixture generally. Reverted
  (`git checkout -- services/knowledge/seal_db.go`); confirmed `git status` clean and all 4 gate arms green
  again.
- Fix mechanism (`services/knowledge/seal_corpus.go`, `seal_db.go:1147` tagged "OPEN-FINDINGS 24SPILL-P28,
  gates/seal-corpus"): the finding's own obstacle (`H-b64-4` — no in-process writer maintains a corpus
  high-water mark, because ingestion is a separate program) is resolved by observing that `ReopenCorpus`, the
  product's own and only corpus-PROMOTION route, itself runs in this process — so the mark is advanced at
  promotion (from the rows just installed), adopted at open (from a checked value), and attested at `Seal`
  from memory, never from a fresh read of the working DB. The digest covers `corpus_chunk` AND
  `corpus_chunk_source` (CONTRACT §5's locator-table residual) and rides nested inside the record's own
  sealed frame.

The exact scenario pass 97 measured (a second unprivileged OS process editing/deleting a corpus row on the
live RAM scratch, no key, followed by a normal seal and a normal reopen) no longer reproduces at either the
UPDATE or DELETE arm, and reinstating the finding's own contract-named "most likely wrong fix" (reading the
attested value from the scratch at seal time instead of from memory) is what turns `G-COR-a` red again — the
gate is discriminating, not vacuous. `OPEN-FINDINGS.md` still shows this row as `OPEN · REVIEWER`, but the
gate and a fix that measurably discharges it (commit `b621f0fbc`, 2026-08-09) are both already live at HEAD
— consolidation-era staleness, same pattern as the STALE-FIXED rows above. Note: `gates/seal-corpus/
CONTRACT.md` §5 states two further residuals by name that this unit does not cover and this re-measurement
does not touch — `corpus_fts` (re-homed to `gates/corpus-index`, `24SPILL-P30`) and an attacker who can write
BOTH the scratch and whatever holds the attested value in-process — neither is part of what pass 97 measured
or this finding claims. No scratch left (`/tmp` untouched this pass; the mutant/revert cycle touched only
the tracked file, confirmed via `git status`).

## 24SPILL-P29 — STALE-FIXED
Finding (prover pass 98, HIGH; `AUDIT-FINDINGS-2026-08-08-PROVER98.md` §1): `24SPILL-P27`'s generation check
correctly REFUSES to open a sealed store whose mission commitment companion (`store.db.mission`) is gone or
unreadable while the store itself is present, valid and decryptable — but the refusal's own text named only
two acts, and the only one that actually returns the box to serving is "remove BOTH files," which destroys
the mission and its whole authenticated record. Measured (pass 98): route A (`rm` the companion only, keep
the store) → `opens=false`, mission present; route B (`rm` both, the box's own named destructive act) →
`opens=true`, mission ABSENT. No third route existed at measurement time — `cmd/scd` had no repair flag
(7 flags, none), and the round's own grading test (`seal_generation_test.go:159-210`) extracted every act the
refusal named, `os.RemoveAll`'d all of them (`act[1]=store.db`, the mission itself), and asserted only
`openErr == nil` — satisfied by a cold provision over a destroyed mission, "a grader that executes every act
a refusal names cannot read a refusal that offers a choice."

RE-MEASURED at HEAD (`9cb22bf00`) by running the finding's own dedicated gate, `gates/seal-repair`
(`G-REP-a`..`-e`, authored gate-first against this exact row, r65), as an executable probe — real `cmd/scd`,
a real sealed mission with 5 authenticated canary rows, real unprivileged single-act corruption of the
companion, a real invocation of the box's named repair act, real reboots:
`go test -tags gate -count=1 ./gates/seal-repair/... -run . -v`
- `TestGRepA_ARemovedCompanionHasARouteBackThatKeepsTheMission` — PASS. One `unlink` of `store.db.mission`
  (the finding's exact route A plant) → the box refuses as it must, names an act
  (`scd -repair-mission-commitment <store.db>`), the act runs, and a boot straight after has **all 5
  authenticated rows present and attesting** — the exact inverse of pass 98's route B (mission ABSENT).
- `TestGRepB_ACorruptedCompanionHasARouteBackThatKeepsTheMission` — PASS, same result for a 96-byte
  random-bytes corruption of the companion (not just deletion) — the box's own named act still keeps the
  mission.
- `TestGRepC_WithNoActCarriedOutTheBoxStillRefuses` — PASS: confirms the fix does not weaken the refusal
  itself. Two boots and a library reopen all still refuse with no act run, mission still at rest — the
  one-`rm` bypass `24SPILL-P27` exists to block is not reopened.
- `TestGRepD_AnUndamagedMissionIsUnaffected` — PASS: an undamaged mission boots twice, unaffected by the new
  repair entry point existing.
- `TestGRepE_AnActTheBoxNamesDoesNotLaunderARollback` — PASS: the repair correctly REFUSES on a genuinely
  ROLLED-BACK store (companion AHEAD of the store, `24SPILL-P27`'s own attack shape) rather than republishing
  a stale generation over intact evidence — the new repair entry point does not become a bypass for the
  finding the round before this one closed.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/seal-repair/mutants/g-rep-a-the-repair-reprovisions.sh`, which reinstates the shape of the finding's
  own exact defect — a "repair" that clears the refusal by removing/reprovisioning rather than restoring
  (`publishRepairedCommitment`'s two-line restore replaced with `os.Remove(sealedPath)` +
  `os.Remove(commitmentPathFor(sealedPath))`). Re-ran the identical gates: `TestGRepA_` and `TestGRepB_` both
  **FAILED**, reproducing pass 98's exact failure mode verbatim — *"THE MISSION DID NOT SURVIVE. 5 of the
  mission's 5 authenticated rows are gone... A store that opens is not a mission that survived — a cold
  provision over a destroyed mission opens perfectly."* Reverted (`git checkout --
  services/knowledge/seal_repair.go`); confirmed `git status` clean and both gates green again.
- Fix mechanism: `knowledge.RepairMissionCommitment` (`services/knowledge/seal_repair.go`), reached only via
  `cmd/scd -repair-mission-commitment <path>` (`cmd/scd/repair.go`) — a new, non-serving entry point (no boot
  path, no retry, no broker playbook reaches it) that reads the sealed store (never writes it), decodes the
  generation its own header carries, and republishes the commitment AT THAT GENERATION — restoring evidence
  rather than manufacturing it, and refusing outright on the one state where the companion is evidence, not
  damage (a genuine rollback, `S < C`).

The exact scenario pass 98 measured — single-act companion loss, mission present and decryptable, no route
back that preserves the record — no longer reproduces: the box's boot-path refusal is unchanged (`G-REP-c`),
but a third, non-automatic act now exists and keeps the mission on both the deletion and corruption arms, and
reinstating the finding's own exact failure shape (a repair that destroys instead of restores) is what turns
the gate red — the gate is discriminating, not vacuous. `OPEN-FINDINGS.md` still shows this row as
`OPEN · REVIEWER (gate first; then BUILDER)`, but the gate (r65) and the fix (commit `a1ea3c916`, both
2026-08-09) are already live at HEAD — the same consolidation-era staleness pattern as the rows above. Scratch
cleaned (`/tmp/verify-p29-seal_repair.go.bak` removed).

## 24SPILL-P30 — STALE-FIXED
Finding (prover pass 99, MED, "ATTACK THE SHADOW, NOT THE TABLE"): the corpus digest attests `corpus_chunk`/
`corpus_chunk_source` but never `corpus_fts` — the FTS5 index `Store.Retrieve`'s citing path actually resolves
through — so a writer who edits only the index (delete a chunk's entry, or re-point it to a different chunk's
text) chooses or hides which attested document answers a question, silently, with the digest, record
checkpoint and generation all still true.

**RE-SCOPED by `RULING-H1-SCOPE-2026-08-10`**: the live-mission-scratch-writer half is OUT of scope (H1 — that
attacker can equally patch `scd`). The half that STAYS is "the poisoned FTS-shadow shipped inside the
provisioning artefact" — a corpus arriving via the front door (`ReopenCorpus`, no key, no scratch access)
already carrying a `corpus_fts` that diverges from its own `corpus_chunk`.

RE-MEASURED at HEAD (`8839a7e36`) against exactly that re-scoped reach, as an executable probe (not the
existing `gates/corpus-index` gate, which only attacks the *open* seam via live-scratch writes — out of scope
post-ruling; no gate in the tree drives an attack through the *promotion* artefact itself). Built a standalone
Go program (`/tmp/verify-p30-probe`, module-replaced onto this checkout) that:
1. Opens a cold sealed mission via `knowledge.OpenSealed` (real product API, no gate scaffolding).
2. Stages a corpus artefact the way a hostile/malformed ingestion pipeline would — raw SQL against the
   product's own schema, out-of-process shape — with chunk 1's `corpus_fts` row **already re-pointed** to
   chunk 2's text (the SELECTION arm, the sharper of the finding's two, per its own text). No live mission
   scratch is ever touched; the poison ships inside the artefact.
3. Calls the real production route, `SealedStore.ReopenCorpus(staged)` — the exact function
   `cmd/scd/main.go:749` calls for every corpus promotion, cold-start and refresh alike.

Result:
```
Promotion SUCCEEDED (served, no error)
CorpusIndexCustody finding published: Seam="the promotion of an ingested corpus" Diverged=[corpus_fts]
  Repaired=true WellFormed=true
Operator() sentence: "CORPUS INDEX DIVERGED AND WAS REPAIRED (24SPILL-P30) — ... THE INDEX WAS REBUILT
  from corpus_chunk ... the rebuild was re-verified; the corpus this box CITES is once again the corpus
  it ATTESTED."
Citing path for victim token "verifyp30tok1" returned 1 chunk(s): id=chunk-g1-1 provenance=doc-g1-1.pdf#p1
Resolved to the ATTESTED/correct chunk (chunk-g1-1)? true
```
The box did not brick, did not silently serve the decoy, and did not stay silent: `takeCorpusIndexCustody`
(`services/knowledge/corpus_index.go`, called from `ReopenCorpus` at `sealed_open.go:282` under seam
`corpusIndexSeamPromotion`) detects the divergence, rebuilds the index from the already-attested
`corpus_chunk`, re-verifies the rebuild, and publishes a `CorpusIndexFinding` — reachable via the exported
`Store.CorpusIndexCustody()` and, confirmed by reading `cmd/scd/main.go:370-385`
(`reportCorpusIndex`), wired to `log.Printf("scd: %s", finding.Operator())` on the real serving binary. The
citing path then resolved the victim's own chunk, not the decoy. This is exactly CONTRACT.md §3.1's
"repair, and report that it found a divergence and what it did" in-contract outcome, not the silence the
finding measured.

`OPEN-FINDINGS.md` still shows this row `OPEN · REVIEWER`, re-scope-annotated but never re-graded to
CLOSED — the fix (`services/knowledge/corpus_index.go`, `gates/corpus-index`, accepted `REVIEW-r68-...md`)
predates the ruling and already covers the artefact/promotion reach the ruling kept in scope, even though
the accepted gate itself (`G-IDX-a`..`d`) only exercises the now-out-of-scope open/live-scratch seam. Scratch
cleaned (`/tmp/verify-p30-probe` removed).

## 24SPILL-P31 — STALE-FIXED
Finding (prover pass 100, MED, "ATTACK THE SHADOW'S DEFINITION, NOT ITS CONTENT"): `24SPILL-P30`'s fix checks
whether the FTS5 index agrees with "the content table" — but *which* content table that is comes from a
clause of the index's own `sqlite_schema` DDL, which an attacker with scratch write access (or, cheaper,
inside the provisioning artefact — no live box, no scratch access, no mission key) can substitute. Three
attack shapes claimed: (a) `DROP`/recreate `corpus_fts` with no `content=` clause and hand-insert a decoy row
under the victim's own sentence; (b) the sharper form — keep an *external* content table the attacker also
declares (`content='sc_shadow'`), so the index and its self-named content table agree perfectly and the
"obvious" fix (rebuild from whatever the DDL currently names) entrenches the attacker's mapping instead of
closing it; (c) the same substitution shipped inside the provisioning artefact, promoted through
`ReopenCorpus`'s front door. All three claimed: `openErr=nil`, corpus digest matches, `custody: NO FINDING`,
and the citing path answers the victim's own query token with the attacker's chosen (still genuine, still
attested) decoy document.

RE-MEASURED at HEAD (`1bbcab783`) by running the finding's own reviewer-authored gate as a live probe — not
reading it as evidence:
`go test -tags gate -count=1 ./gates/corpus-schema/... -v`
- `TestGSchA_...` (the exact `DROP TABLE corpus_fts; CREATE VIRTUAL TABLE corpus_fts USING fts5(text);
  INSERT INTO corpus_fts(rowid,text) VALUES (<decoy>, '<victim's sentence>')` from the finding text, run via
  `/usr/bin/sqlite3` against a real sealed store, then reopened through the product's own `ReopenCorpus`) —
  **PASS**: declaration substitution and attested-table-untouched both confirmed as setup, then "the citing
  path returned the attested chunk `chunk-g1-0` ... after the declaration was substituted."
- `TestGSchB_...` (the sharper `content='sc_shadow'` shape, index rebuilt to agree perfectly with the
  attacker's own content table) — **PASS**: "the citing path returned the attested chunk `chunk-g1-0` even
  though the index agreed perfectly with the content table the attacker declared for it."
- `TestGSchC_...` (the same substituted declaration shipped inside the provisioning artefact, promoted with
  no live-box/scratch access at all — the reach the finding called "cheaper than anything else in this
  family") — **PASS**: "an artefact carrying a substituted declaration did not choose this box's ground
  truth, at the promotion or at the boot after it."
- `TestGSchD_...` (control: an honest mission across two seal cycles plus a genuine re-provisioning) —
  **PASS**, confirming the fix doesn't over-trigger on legitimate DDL evolution.
- All 4/4 PASS in 45.96s, real `superconductor/services/knowledge` package, real sqlite3 subprocess attacks,
  no mocking.

Fix mechanism: `services/knowledge/corpus_schema.go` (`takeCorpusSchemaCustody`, landed commit `46cee039e`,
"b71: 24SPILL-P31 — the appliance DEFINES the citing path's index, it does not FIND it") — runs BEFORE
`takeCorpusIndexCustody` at both custody seams, compares the *stored* `corpus_fts` declaration byte-for-byte
(canonicalized) against a product-constant DDL (`corpusIndexDDL`, the same string `store.go`'s `migrate()`
uses), and on any mismatch DROPs the found structure (including its shadow tables, for the external-content
form), recreates the product's own declaration, rebuilds the index from `corpus_chunk` (already attested by
`checkSealedCorpus`/`corpusExtent`), and re-verifies both the declaration and the rebuild — refusing the
open/promotion if either check fails. This is exactly `P-a`/`P-b`/`P-c` from the finding's own prescribed fix.

`OPEN-FINDINGS.md` still shows this row `OPEN · REVIEWER (gate first; then BUILDER)` with the H1-SCOPE
re-narrowing note, but the fix (`gates/corpus-schema`, accepted per `git log` r71) landed AFTER the ruling and
covers the in-scope artefact/promotion reach as well as the open-seam reach — same consolidation-era
staleness pattern as `P29`/`P30`. No scratch left under `/tmp` (probe ran entirely through `go test`, no
manual fixture files created).

## 24SPILL-P32 — STALE-FIXED
Finding (prover pass 101, HIGH): `24SPILL-P30`/`-P31` took custody of the citing-path index's CONTENT and
DECLARATION, but both iterate a set the appliance DEFINES (`definedCorpusIndexes`, `fts5Tables`) — neither
ever asks what ELSE is in `sqlite_schema`. Measured: a foreign covering INDEX added over `corpus_chunk`
(`CREATE INDEX ix_cov ON corpus_chunk(id, doc_id, replace(text,'<victim sentence>','<forged sentence>'),
provenance, …) WHERE provenance <> ''`) plus one hostile `sqlite_stat1` row made the query planner answer
straight out of the attacker's b-tree — a genuine chunk id, genuine provenance, FORGED text nobody ingested —
with `openErr=nil`, `VerifyRecord=nil`, corpus digest matching, and both `P30`/`P31` custody checks reporting
"nothing to report". This was graded as FORGERY, falsifying the family's own stated bound ("suppression and
selection, never forgery").

RE-MEASURED at HEAD (`9ebe24b34`) by running the finding's own dedicated gate as an executable probe — real
`OpenSealed`/`ReopenCorpus`, a real corpus, the finding's own attack SQL run by a separate stock-`sqlite3`
process (foreign covering index + `sqlite_stat1` planter):
`go test -tags gate -count=1 ./gates/corpus-inventory/... -run . -v`
- `TestGInvA_AForeignIndexDoesNotPutWordsIntoAnAttestedDocumentsMouth` — PASS. Confirmed the attack lands
  first (log shows the inventory growing by exactly the finding's own `ix_sc_p32_cov` index and `sqlite_stat1`,
  and the raw file query answering the FORGED text with the planner using the covering index) — then the
  product's own reopen serves the INGESTED text, not the forgery.
- `TestGInvB_...FabricateTheCITATION`, `TestGInvC_TheLibraryArmIsForgedByTheINDEXALONE`,
  `TestGInvD_TheSameObjectsInsideTheProvisioningArtefact` — PASS, covering the citation-forgery arm, the
  library (no-statistics-needed) arm, and the pre-boot provisioning-artefact arm the finding also named.
- `TestGInvE_AnHonestMissionWorksTwiceAndKeepsTheApplianceSOwnIndex` — PASS (anti-vacuity/control): two seal
  cycles and a second ingestion still serve correctly and the appliance's own `corpus_fts`/`record_time`
  survive untouched.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/corpus-inventory/mutants/g-inv-a-the-foreign-object-is-reported-and-left-standing.sh`, which replaces
  the removal (`removeForeignObject`) with a report-only arm (finds the foreign object, publishes it, leaves it
  standing — the "conservative-looking" shape the mutant's own comment says a builder following `P30`/`P31`'s
  precedent would most likely ship). Re-ran the identical gate: `TestGInvA` **FAILED**, reproducing pass 101's
  exact leak verbatim — served text `"...the valve rating is 3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED"`
  against ingested `"...the valve rating is 301 psi"`, under a genuine id/doc_id/provenance, with the gate's own
  failure text repeating the finding's "THIS IS FORGERY, NOT SELECTION" line verbatim. Reverted
  (`git checkout -- services/knowledge/corpus_inventory.go`); confirmed `git status` clean and gate green again.
- Fix mechanism: `services/knowledge/corpus_inventory.go` — `applianceInventory` builds the AUTHORITY by
  running the product's own `migrate()` against a private in-memory database and reading back what it declares
  (a product constant, not a second hand-written list); `takeCorpusInventoryCustody` compares every object in
  the real store's `sqlite_schema` against that authority (name + kind + tbl_name + canonical DDL, closing the
  `DROP INDEX record_time; CREATE INDEX record_time ON corpus_chunk(...)` name-reuse bypass too) and removes
  what's `removable` (a foreign index/trigger over an appliance-defined table, or any of the four
  `sqlite_stat*` tables) while reporting-and-leaving anything else (e.g. `ingestion/corpus.py`'s own
  `corpus_embedding`, so a real ingestion run isn't bricked). Wired at all four seams the finding's reach
  requires: `seal_corpus.go:403` (open), `sealed_open.go:229` (promotion), `store.go:765`
  (`takeCorpusInventoryCustodyAtRead`, the library/query read seam), and `record_custody.go:91` (the record
  read seam) — confirmed by direct grep, not inference.

The leak no longer reproduces on the exact attack the finding measured (foreign covering index + planted
`sqlite_stat1`, both citation and library arms, both live and provisioning-artefact routes), and reinstating a
plausible-shipped weaker fix (report-only) is what turns the gate red — the gate is discriminating, not
vacuous. `OPEN-FINDINGS.md` still shows this row `OPEN · REVIEWER (gate first; then BUILDER)`, but
`gates/corpus-inventory` (named directly after this row, `24SPILL-P32`, in its own doc comments) is built,
wired at every seam the finding named, and green — same consolidation-era staleness pattern as the rows above
it in this family. No scratch left under `/tmp` (probe ran entirely through `go test` + the mutant's own
apply/revert cycle on the one tracked file).

## 24SPILL-P38 — STALE-FIXED
Finding (prover pass 106, HIGH): `certifySealedImage`'s whole reading was `SELECT type, name FROM
sqlite_schema` + a membership test on `applianceDataTables` — `sqlite_schema` lives on the schema pages, so
the certification covered 0.04% of the pages of the class it was written for (1 page in 61 on a 250 KB
mission, 1 in 2 470 on a 10 MB one). Measured end to end: two bytes at one file offset on a `record` b-tree
leaf (no key, no DEK, no SQL, no `sqlite3` binary) → `Store.Close` => `<nil>`, `certifySealedImage` => `<nil>`,
boot `Open` => `<nil>`, `Query` => 100 rows `err=<nil>`, then `VerifyRecord` => `database disk image is
malformed (11)` — the seal said clean twice about a mission it could never be read out of again, and on the
corpus half (a `corpus_chunk` leaf) nothing reported it at all (`Retrieve` failed but `VerifyRecord` stayed
`<nil>`, so no fault was ever published).

RE-MEASURED at HEAD (`e16c73d72`) by running the finding's own dedicated gate, `gates/seal-readback`
(authored gate-first directly against this row, r79), as an executable probe — real `Store.Close`/`Seal`, a
real two-byte b-tree-leaf corruption written on disk at a computed cell-count offset (not a schema-page
forgery — the finding's own distinguishing act), on both a `record` leaf and a `corpus_chunk` leaf:
`go test -tags gate -count=1 ./gates/seal-readback/... -v` (then the full package, untargeted) — **ok,
94.8s**, all subtests PASS:
- `TestGRbkA_TheSealCertifiesTheWholeImage` (both the `record`-leaf and `corpus_chunk`-leaf payloads) — the
  two-byte act is on disk (log shows cell count `3 -> 2048` at the computed offset, image parses, declares
  both appliance tables, raw `SELECT sum(length(...))` on a stock connection answers "database disk image is
  malformed"), then `Store.Close` is **REFUSED** on both arms: `"THIS APPLIANCE CANNOT READ THE MISSION OUT
  OF IT (24SPILL-P38) ... 2 of the checks this appliance makes over the whole file came back wrong"` — the
  seal never writes over this exact damage, inverting pass 106's `Close => <nil>` result.
- `TestGRbkC`/`TestGRbkD` (per the mutant filenames: the engine's clean answer recognised, the operator's
  record-read and the record's own verification no longer handing over the engine's raw words) also PASS at
  HEAD in the same full-package run — the boot-time half of the finding (§1.3, `unopenableSealedMission`
  wired to one call site only) is covered too, not just the seal-time half.
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/seal-readback/mutants/g-rbk-a-the-seal-certifies-the-table-of-contents-again.sh`, which removes only
  the second reading (`return certifyImageReadsOut(db)` → `return nil`), reconstructing `24SPILL-P38` itself
  while leaving `24SPILL-P36`'s membership test untouched. Re-ran `TestGRbkA`: **FAILED** on both subtests,
  reproducing pass 106's exact leak verbatim — `Close(): <nil>`, then at the next boot on the `record` arm
  `recordRows=57/60` with `VerifyRecord` refusing ("THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED"),
  and on the `corpus_chunk` arm the boot itself refusing via the corpus-attestation seam — both traced by the
  gate's own failure text back to "THE SEAL CERTIFIES THE TABLE OF CONTENTS, NOT THE BOOK". Reverted
  (`git checkout -- services/knowledge/seal_image.go`); confirmed `git status` clean and the full package
  green again (`ok superconductor/gates/seal-readback 94.796s`).
- Fix mechanism: `parseCertify` (`services/knowledge/seal_image.go:341`) now runs
  `certifyImageDeclaresTheMission` (24SPILL-P36's original schema-page membership test, untouched) **and
  then** `certifyImageReadsOut` (`:434`) — `PRAGMA quick_check`, reading every row of the result and counting
  faults rather than trusting a bare `Scan` error (the finding's own §6.2 measurement that the obvious
  spelling is 100% blind) — over every page of the image, not just the schema pages. `imageDoesNotReadOut`/
  `imageCouldNotBeRead` are the two new operator sentences, joined into `Seal`'s return after the ciphertext
  lands and the plaintext is shredded, same discipline as every other refusal in this family; the engine's
  own prose is counted, never emitted (`docs/00` §5).

The leak no longer reproduces on the exact act the finding measured (a two-byte data-leaf corruption, not a
schema-page forgery), on both the `record` and `corpus_chunk` arms, and reinstating the finding's own exact
regression (dropping the second reading) is what turns the gate red — the gate is discriminating, not
vacuous. `OPEN-FINDINGS.md` still shows this row `OPEN · REVIEWER (gate first; then BUILDER)`, but
`gates/seal-readback` (named directly after this row throughout its own `CONTRACT.md`) is built, wired into
`parseCertify` (the single call site both `24SPILL-P36` and this row share), and green — same
consolidation-era staleness pattern as the rest of this family. No scratch left under `/tmp` (gate manages its
own scratch volumes internally; mutant apply/revert cycle touched only the one tracked file, confirmed via
`git status`).

## 24SPILL-P40 — STALE-FIXED
Finding (prover pass 107 §2, MED — availability, not confidentiality): `certifySealedImage`
(`seal_image.go:231`) writes the exact bytes about to be sealed to a `-sealcheck` file on the SAME fixed-size
RAM scratch the mission is served from, so the seal's peak footprint is a second full copy of the mission.
`ReopenCorpus`/promotion accepted a corpus by size ALONE, with no accounting for that second copy, so a mission
could be promoted, serve fine, and then be told at every subsequent shutdown "no space left on device" writing
an internal `-sealcheck` path it has no way to act on. Measured (pass 107) on a 32 MB scratch: 4 000 chunks
(16.7%) sealed clean; 12 000 chunks (49.7%) were accepted at promotion and then failed certification at every
Close thereafter — an honest mission accused for the rest of its life, not data loss.

RE-MEASURED at HEAD (`04fc8e058`) by running the finding's own dedicated gate as an executable probe — real
`ReopenCorpus` promoting a ladder of corpus sizes onto a real 32 MB RAM scratch, exactly pass 107's own method:
`go test -tags gate -count=1 ./gates/seal-space/... -run TestGSpcD -v`
- `TestGSpcD_AMissionTheApplianceAcceptedIsAMissionItCanSeal` — PASS. 3 000 chunks (6.5 MB) and 6 000 chunks
  (12.9 MB) ACCEPTED at the promotion and `Close()` => `<nil>` (sealed clean); 9 000 chunks (19.4 MB, the rung
  that crosses the ratio on this scratch) was **refused at the promotion itself** — "THIS CORPUS IS TOO LARGE
  FOR THIS MISSION'S SCRATCH... nothing is wrong with the corpus and nothing is wrong with this box... An
  appliance that accepted this corpus would answer 'no space left on device' at EVERY shutdown for the rest of
  the mission's life" (24SPILL-P40 named in the refusal text itself) — the serving mission was untouched. 2 of
  5 rungs accepted and sealed cleanly (anti-vacuity: the gate does accept honest missions, not just refuse
  everything).
- **Confirmed the gate has teeth, not just inspected the fix**: applied
  `gates/seal-space/mutants/g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed.sh`, which
  removes the promotion-time call to `refuseCorpusThisMissionCannotSeal` in `sealed_open.go`'s `ReopenCorpus`
  (the state of the tree before this unit's fix). Re-ran the identical gate: **FAILED**, reproducing pass 107's
  exact leak verbatim — the 9 000-chunk rung was now "ACCEPTED at the promotion" and then `Close()` =>
  `"the image about to be sealed could not be certified: write .../work.reopen.db-sealcheck: no space left on
  device"`, with the gate's own failure text naming the same accusation pass 107 measured: "AN HONEST MISSION
  WITH NOTHING WRONG WITH IT IS ACCUSED AT EVERY SHUTDOWN FOR THE REST OF ITS LIFE." Reverted (`git checkout --
  services/knowledge/sealed_open.go`); confirmed `git status` clean and `TestGSpcD` green again (2/5 rungs,
  identical to the pre-mutant run).
- Fix mechanism: `refuseCorpusThisMissionCannotSeal` (`seal_image.go:300`) is now called from `ReopenCorpus`
  before a corpus is promoted, computing `need := corpusBytes * sealScratchCopies` (`sealScratchCopies = 2`,
  `seal_image.go:265`, documented as "the number 24SPILL-P40 exists because nobody wrote down") against
  `availableBytes(scratchDir) + workingSetBytes(oldWork)` (the old working set counted as headroom, since it is
  released on a successful swap) — a RATIO against the actual volume, not a pinned size, so it survives
  `provisionScratchMB` moving. The refusal fires at the promotion, where the serving mission is untouched,
  never at the shutdown that has no way back.

The leak no longer reproduces on the exact scenario the finding measured (a corpus sized to cross the 2×
certification ratio on a fixed scratch), and reinstating the finding's own exact regression (deleting the
promotion-time check) is what turns the gate red — the gate is discriminating, not vacuous. `OPEN-FINDINGS.md`
still shows this row `OPEN · REVIEWER (gate first; then BUILDER)`, but `gates/seal-space` (authored gate-first
directly against this row, r77) is built, wired into `ReopenCorpus`, and green — same consolidation-era
staleness pattern as the rest of this family. No scratch left under `/tmp` (gate manages its own RAM-disk
scratch internally; mutant apply/revert cycle touched only the one tracked file, confirmed via `git status`).

## 24SPILL-P41 — REPRODUCIBLE
Finding (prover pass 108, MED): `services/knowledge/seal_db.go`'s `publishSealedCiphertext` (the `24SPILL-P39`
fix) creates `sealedPath+".tmp-*"`, writes the FULL new ciphertext into it, `Sync`s, then `os.Rename`s it onto
`sealedPath` — with a `defer os.Remove(tmpName)` as the only cleanup. `core/dekblob.go:274` and
`seal_commitment.go:189` are the class's other two `.tmp-*` creators; none of the three has a reaper anywhere
in the codebase (unlike `SweepOrphanedScratch`, which reclaims orphaned RAM-backed mission scratch at the top
of every `OpenSealed`, but is scoped to `hdiutil`-attached images, never a durable directory). Measured (pass
108): a killed publish leaves a full-mission-ciphertext orphan that nothing removes and that accumulates
across restarts until the durable volume cannot hold one further copy.

RE-MEASURED at HEAD (`2db9c2a09`) by driving the finding's own exact mechanism end to end — real
`OpenSealed`/`Append`/`Close` (the real product route: `Close` → `SealedDB.Seal` →
`publishSealedCiphertext`), a real SIGKILL landing inside the `CreateTemp`→`Write`→`Sync`→`Rename` window, no
gate or mutant infrastructure exists for this row yet (confirmed: `gates/seal-space/CONTRACT.md` and its test
files contain no mention of "residue", "orphan", or "tmp-", matching the finding's own claim that this is
ungated):

Built a standalone Go program (module-local `replace` into this repo, `superconductor/services/knowledge` and
`superconductor/api/envelope` imported directly, no repo files touched) that:
1. Opens a fresh mission (`OpenSealed`, a real 64 MB RAM scratch) at a fresh durable directory, `Append`s 40
   ~1 MB envelopes (real `Store.Append`, not a stand-in) so the working DB is large enough to make the
   encrypt-write-sync window observable, then calls `Close()`.
2. A separate watcher process polls the durable directory and sends **`SIGKILL`** (no defer runs on this
   signal) the instant `store.db.tmp-*` appears — landing inside the exact window `publishSealedCiphertext`'s
   own comment names.

Result: the watcher observed `store.db.tmp-2149605814` appear and killed the child immediately.
**Post-kill: the orphan is a 55 599 348-byte file (mode `-rw-------`), a complete copy of this mission's
ciphertext, sitting under a name nothing reads.** A second, entirely ordinary child process then opened a
**fresh mission on the same directory** (`store2.db`, real `OpenSealed`→`Append`→`Close`, clean exit, no
kill) to ask whether anything the product does on that directory — boot sweep, a later mission's own
open/close — ever reaps it. Final directory listing after that clean cycle:
```
store.db.tmp-2149605814   (the orphan — UNCHANGED, 55 599 348 bytes)
store2.db
store2.db.mission
```
The orphan survived not only the kill but a full subsequent ordinary mission lifecycle on the same directory.
Code inspection (not just the runtime negative) confirms why: `grep -rn "SweepOrphaned|tmp-\*|orphan"` across
`services/knowledge/*.go` and `core/dekblob/*.go` finds exactly one sweep function, `SweepOrphanedScratch`
(`scratch_sweep_darwin.go`), and it is `hdiutil`-scoped (enumerates RAM-backed attached images by volume name)
— it takes no directory argument and cannot touch a durable path's `.tmp-*` siblings even in principle. No
call anywhere in `cmd/scd/main.go`'s boot sequence (the only caller of any sweep, `main.go:602`) or in
`publishSealedCiphertext`/`publishCommitmentPlaintext`/`dekblob.Create` reaps a same-directory leftover
`.tmp-*` file by name or by age.

This is exactly the finding's own claim, unchanged: the `24SPILL-P39` fix's own defer is real and sufficient
for every RETURNING exit, and a `SIGKILL` is not a return. No fix, gate, or reaper has landed for this row —
`OPEN-FINDINGS.md`'s `**OPEN · REVIEWER** (gate first; then BUILDER)` status is accurate, not stale. Scratch
cleaned (`/tmp/verify-p41-probe`, its RAM-scratch mounts released by the probe's own `Close()`/`OpenSealed`
teardown, and the durable temp dirs it created all removed; confirmed nothing verify-p41-related remains under
`/tmp`).

## 24SPILL-P42 — REPRODUCIBLE
Finding (prover pass 109, MED): `services/knowledge/seal_db.go`'s `OpenSealedDB` switches on `artefact.ReadWhole`'s
error. Only two arms are handled specially — `err == nil` (decrypt/parse failure → `unreadableStoreRefusal`,
which names the mission commitment beside the store) and `errors.Is(err, fs.ErrNotExist)` (→ `missionWasSealedHere`
→ `absentStoreRefusal`, also names the commitment). Every OTHER read failure — a directory at the path, a
permission refusal, an over-bound/sparse-size refusal — falls into `default: return nil, fmt.Errorf("knowledge:
sealed store: %w", err)`, a bare wrap that never checks presence and never names the commitment. `gates/seal-
space`'s own `G-SPC-c` (`TestGSpcC_...`) drives only two states (0 bytes, truncated-to-half) and **both** land on
the `err == nil` arm — the `default` arm is untested by that gate. Two of the four `default`-arm states measured
by the finding produce operator text lifted from `core/artefact` (`readWholeOpened`/`openDecided`) reading *"take
it out of the path the appliance was pointed at"* — wording written for a genuinely alien/tampered entry, reached
here for an artefact that IS the mission, merely oversized or a directory-shaped obstruction.

RE-MEASURED at HEAD (`5231b9d48`) two ways:

1. **The existing gate, run live**: `go test -tags gate -count=1 ./gates/seal-space/... -run TestGSpcC -v` — PASS
   (17.4s). Confirms the CLAIM about scope, not just the code: the two states it exercises (0 bytes, half-
   truncated) both land on the `err == nil` arm and both correctly name the commitment via `unreadableStoreRefusal`
   — that arm is fixed and the gate that covers it is real, not vacuous. Neither state reaches the `default` arm
   the finding is about.

2. **The `default` arm itself, driven directly**: built a standalone Go program (module-local `replace` into this
   repo, `superconductor/services/knowledge` imported directly, no repo files touched) that provisions and seals a
   real mission (`OpenSealed`→`InstallAnchorKey`→`ReopenCorpus`(4 real chunks)→`Close`, a 64 MB real RAM scratch),
   records the baseline REMOVED-case refusal as the standard (per `G-SPC-c`'s own comparison), then drives four
   states at the sealed path and re-opens with the real key:
   - **directory** (`os.MkdirAll` over the store path, a decoy file inside): `knowledge: open sealed db: knowledge:
     sealed store: /…/store.db: it is a directory and not a regular file. … It was NOT read: take it out of the
     path the appliance was pointed at` — commitment NOT named, not byte-identical to the absent case, and
     nothing about the decoy file inside is ever inspected (refused before any read).
   - **1 PiB sparse artefact** (`os.Create`+`Truncate(1<<50)`, ~0 bytes on disk): `… it claims 1125899906842624
     bytes and this read is bounded at 65519616 … take it out of the path the appliance was pointed at` —
     commitment NOT named.
   - **honest 80 MiB real file** (genuinely written, not sparse — larger than the 64 MB scratch's ~62.5 MiB
     bound): identical size-refusal text, `take it out of the path…` — commitment NOT named. This is the
     finding's own "present, honest and intact, opened on a smaller scratch" state, reproduced with real bytes on
     disk, not a sparse stand-in.
   - **mode 0000** (`os.Chmod(0o000)`, run as non-root so `open(2)` genuinely returns `EACCES`): `knowledge: open
     sealed db: knowledge: sealed store: open /…/store.db: permission denied` — bare OS string, commitment NOT
     named, no WHAT-THIS-MEANS, no RECOVERY (worse even than the other three `default`-arm states).
   - Control: the REMOVED-case baseline in the same run names the commitment (`true`), confirming the comparison
     standard the finding uses is live at this HEAD (`24SPILL-P24`'s fix is holding, matching this pass's earlier
     STALE-FIXED-adjacent finding for that row).

All four `default`-arm states measured verbatim: commitment-naming `false` in every case, none byte-identical to
the absent-case refusal (so it isn't `24SPILL-P24`'s conflation arriving the other way — `CONTRACT.md` §3.7's
constraint holds), and two of the four literally instruct the operator to move the mission out of the path the
appliance was pointed at. This is the exact defect `24SPILL-P39`'s `unreadableStoreRefusal` fixed for the
`err == nil` arm, unfixed on the `default` arm and untested by the gate that exists — not stale. Scratch cleaned
(`/tmp/verify-p42` removed in full, including the probe module, binary, and all run directories/RAM-scratch
mounts torn down by each `Close()`).

## 24SPILL-P45 — REPRODUCIBLE
Finding (prover pass 111, LOW — availability/silent-corruption, graded LOW because the blessed producer route
is closed): `services/knowledge/sealed_open.go`'s `ReopenCorpus` refuses on `len(corpus) == 0` (empty FILE),
not on an empty CORPUS — a well-formed, schema-complete staged artefact with zero chunks is 57+ KB, so the
refusal never fires and it is promoted, silently replacing a serving mission's content with nothing, while
every self-report (`corpusExtent`, `Close`/seal) says clean.

RE-MEASURED at HEAD (`817aa636d`) by writing and running the finding's own scenario as an executable probe —
real `OpenSealed`, a real 1-chunk corpus promoted through the product's own `ReopenCorpus` route first (baseline
serving mission), then a real zero-chunk-but-schema-complete corpus (via `Open`/`migrate`, no inserts) promoted
through the identical route, exactly as pass 111 measured (`OpenSealed` → good `ReopenCorpus` → empty
`ReopenCorpus`):
- BEFORE: `Retrieve("valve")` → 1 chunk, cited `"d000.pdf#p0"`.
- Staged empty corpus: 57344 bytes on disk (well-formed, schema-complete, `len(corpus) != 0`).
- `ReopenCorpus(staged2)` (0 chunks) → `err=<nil>` — the promotion was ACCEPTED, not refused.
- AFTER: `Retrieve("valve")` → **0 chunks**, `err=<nil>` — the mission's content is gone with no error anywhere
  on the read path.
- `corpusExtent()` → `count=0 err=<nil>` — the corpus's own attestation agrees there is nothing, but nothing
  compares that count against the pre-promotion state or refuses on it.
- `Close()` (the seal at shutdown) → `<nil>` — the mission seals clean over the silently-emptied corpus.

Code inspection confirms why, matching the finding's own diagnosis exactly: `sealed_open.go:174`'s `if
len(corpus) == 0` is still a byte-length check on the read buffer, unchanged since the finding. `corpusExtent`
is called at `:256` and its `Count` field (`seal_corpus.go:97`, present since `24SPILL-P28`) is read into
`promoted` but only `cmErr` (the attestation error) gates a refusal — `promoted.Count` is never compared
against zero, against the prior corpus's count, or against anything. No commit, comment, or `OPEN-FINDINGS.md`
status update (still `OPEN · REVIEWER`) suggests this shipped; the probe confirms the code, not just the row,
agrees.

The leak reproduces verbatim on the exact route and artefact shape pass 111 measured — not stale, no fix
landed. Scratch cleaned (`services/knowledge/zz_verify_p45_probe_test.go`, written and run in-tree since the
probe needs unexported package internals exactly as the finding's author did, deleted before finishing;
`git status` confirmed clean).

## 24SPILL-P44 — REPRODUCIBLE
Finding (prover pass 111, MED): `services/knowledge/p38_readback_coverage_probe_test.go`'s `p38CertifyHalves`
(the function behind the §6.1 coverage census — the `130/130 (100.0 %)` headline number in
`REPORT-seal-readback-builder.md` and CONTRACT §6.1) calls `certifyImageDeclaresTheMission(db)` and
`certifyImageReadsOut(db)` **directly**, never through `parseCertify`/`certifySealedImage` — the actual seam
every production caller (`Seal`, boot-time reopen) goes through. So the census measures the two detector
functions' own reach, not whether the product's certification actually wires both of them together. The one
input class that would show the difference — `DROP TABLE record` (membership half DETECTS, `quick_check`
BLIND) — is exercised by `TestP38Attribution_WhichHalfAnswersWhichAct`, which *also* calls `p38CertifyHalves`
directly, never `parseCertify`.

RE-MEASURED at HEAD (`595c0db39`) by reproducing the finding's own scenario as a live mutation, not by
inspecting the code:
- Baseline: `go test ./services/knowledge/... -run TestP38Coverage_TheFractionOfTheImageTheCertificationNowReads -v`
  — PASS, reports "of 130 single-act corruptions ... the certification after it catches 130 (100.0 %)",
  matching the finding's own transcript verbatim.
- Confirmed `services/knowledge/seal_image.go:341`'s `parseCertify` is still the only production seam
  (`return certifyImageReadsOut(db)` as its final statement, called from `certifySealedImage`), and the
  coverage probe (`p38CertifyHalves`, `p38_readback_coverage_probe_test.go:43-50`) still bypasses it exactly
  as the finding describes — unchanged since pass 111.
- **The live test**: edited `parseCertify` to simulate the exact future regression the finding warns about —
  an accidental unwiring of the `readsOut` half (`return certifyImageReadsOut(db)` → `_ = certifyImageReadsOut;
  return nil`), i.e. `parseCertify` now only performs the pre-P38 membership/schema reading. Re-ran the
  identical coverage test: **UNCHANGED** — still "130 (100.0 %)", byte-for-byte the same log output as the
  clean baseline. The census cannot see a production regression that guts the very property it claims to
  measure, because it never calls the function that regression is in.
- **Confirmed the regression is real, not cosmetic**: with the same mutation in place, ran the actual gate
  that exercises `parseCertify` through the real product seam (`Store.Close`/`Seal`):
  `go test -tags gate ./gates/seal-readback/... -run TestGRbkA_TheSealCertifiesTheWholeImage -v` —
  **FAILED** on both subtests (the two-bytes-on-a-`record`-leaf and two-bytes-on-a-`corpus_chunk`-leaf acts),
  i.e. the mutation is a genuine loss of the `24SPILL-P38` fix's coverage, caught by the gate that goes
  through the real seam and invisible to the always-runs, no-`-tags gate`-needed coverage probe. Reverted
  (`git checkout -- services/knowledge/seal_image.go`); confirmed `git status` clean, re-ran
  `TestGRbkA_TheSealCertifiesTheWholeImage` — PASS again.

The defect is exactly as filed and unchanged at HEAD: the coverage census's headline number is decoupled from
the production seam it is quoted as certifying, and a mutation that actually breaks that seam leaves the
census's number identical while the real gate goes red. No scratch left (`/tmp` untouched; the only edit was
a one-line, reverted change to a tracked file, confirmed via `git status`/`git diff`).

## 24SPILL-P49 — REPRODUCIBLE
Finding (§3.5 truthfulness axis, `AUDIT-FINDINGS-2026-08-11-PROVER114.md` §2): `withheldEngineWords`'s
replacement sentence (`services/knowledge/engine_words.go`) was written for `24SPILL-P38`'s domain (a live
RAM-scratch corruption) and asserts the cause is "damaged BEFORE it was written, on the RAM scratch, while
the mission was live … only write access to the scratch, or a scratch that failed a write, which needs
nobody at all" — but the sentence now also fires at `ReopenCorpus` (`sealed_open.go:148`), whose in-scope
reach per `RULING-H1-SCOPE (a)` is a **poisoned provisioning artefact promoted through the front door**, a
route the sentence's own words actively exclude. The sibling sentence at the same seam
(`corpus_index.go`'s `redeclaredSentence`) gets this right, naming both routes: "either write access to the
mission's scratch, or a substituted declaration inside the provisioning artefact, which needs no access to
this box at all."

RE-MEASURED at HEAD (`ebd99551a`) by reproducing `RULING-H1-SCOPE (a)` directly — not the neighboring gates'
scenario (which damages the LIVE scratch after promotion) but the finding's own named route: a standalone Go
probe (module-local `replace` into this repo) that:
1. Builds a staged corpus exactly as ingest does — `knowledge.Open`, real `corpus_chunk`/`corpus_fts`/
   `corpus_chunk_source` rows, closed — an ordinary provisioning artefact.
2. Plants the two-byte `24SPILL-P38`-style act **on that staged file itself, on durable storage, before it
   is ever promoted or touched by a scratch** — the exact "poisoned provisioning artefact" `RULING-H1-SCOPE
   (a)` names (inflates a leaf b-tree page's cell count from 1→2048 at a real page offset).
3. Opens a fresh sealed mission (`knowledge.OpenSealed`, real `hdiutil`-backed RAM scratch on this Darwin
   box, not skipped) and promotes the poisoned artefact through the product's own front door,
   `ss.ReopenCorpus(stagedPath)`.

Result — the verbatim text an operator would read:
`knowledge: reopen: the promoted corpus could not be attested … (24SPILL-P28): knowledge: THIS APPLIANCE
CANNOT READ THE CORPUS IT WAS PROVISIONED WITH OUT OF THIS MISSION'S DATABASE (24SPILL-P38). … it was
damaged BEFORE it was written, on the RAM scratch, while the mission was live. ⚠️ TWO BYTES AT ONE OFFSET IS
ENOUGH … only write access to the scratch, or a scratch that failed a write, which needs nobody at all.`

The damage was planted on the staged artefact, never on the scratch — the sentence's causal claim is false
for the exact route that produced it, and the route that actually happened (a substituted/poisoned
provisioning artefact) is the one the sentence's own words rule out ("only write access to the scratch …
which needs nobody at all"). Code inspection (`sealed_open.go:143-148`) confirms this is not a stale call
site: the comment immediately above the `withheldEngineWords(roleMission, err)` call already names
`RULING-H1-SCOPE (a)` as reaching this exact exit "by name," so the mismatch is live and known-reachable,
not latent. `services/knowledge/engine_words.go`'s sentence text is unchanged from what the finding quotes;
no fix has landed. Scratch cleaned (`/tmp/verify-p49` removed).

## 24SPILL-P48 — REPRODUCIBLE
Finding (prover pass 114, MED): `services/knowledge/sealed_open.go`'s `ReopenCorpus` recover limb (`:120-129`
at HEAD `cac743f4a`) composes an "unwound" operator warning (the reopen took the panic/unwinding exit) into
`err` via `errors.Join`, then EIGHT LINES LATER (`:148`) `withheldEngineWords` runs over that same `err`. If
the composed `err` also speaks for the engine (any of `engineImageSentences`), the seam REPLACES the whole
message — `engine_words.go:97`'s `withheldEngineWords` builds a brand-new `engineWordsWithheld` and discards
the original text from `Error()` (keeping it only as an unrendered `cause`) — so the operator's own unwinding
warning is deleted along with the engine's sentence, not merely redacted.

RE-MEASURED at HEAD (`cac743f4a`) two ways:

1. **Static confirmation of the exact site**: the file:line citations in the row (`sealed_open.go:148` for the
   seam, `:120-129`/`:126` for the recover limb's join, `engine_words.go:97` for `withheldEngineWords`) all
   still match HEAD verbatim (`grep -n` confirms). The repo already carries a committed, executable structural
   probe (`services/knowledge/zz_p48_destroyed_message_probe_test.go`, `TestP48Structure_WhichSeamSitesCanEverReceiveAJoin`)
   that parses the real source and reports `sealed_open.go:126 (of 2, ⭐ EXPOSED: composed before the seam
   replaces the message)` for exactly this function — unchanged.
2. **My own dynamic probe** (not just reading the existing scratch tests): wrote a temporary in-package test
   (`services/knowledge/zzz_verify_p48_scratch_test.go`, deleted after the run) that reconstructs the identical
   sequence `ReopenCorpus`'s defer performs — builds the recover limb's `unwound` error verbatim (same format
   string, `plaintextCorpusPath`/panic-value substitution), `errors.Join`s it onto a reopen error carrying
   `engineImageSentences[0]` (exactly `sealed_open.go:126`'s join), then calls the real
   `withheldEngineWords(roleMission, err)` (exactly `:148`). Result: `seamed.Error()` contains ONLY the generic
   "THIS APPLIANCE CANNOT READ WHAT THIS MISSION IS MADE OF..." sentence — the string `"UNWOUND"` is completely
   absent from the rendered message, and is recoverable only via `errors.As` into the unrendered
   `*engineWordsWithheld.cause`, never through `Error()`. `go test -run TestVerifyP48... -v`: PASS, confirming
   the destruction (not confirming a fix — the test asserts the leak's absence would be the surprise here, and
   it did not occur).

Not something I'm asserting from inspection alone: this is a live `go test` run using the product's own
`errors.Join`/`withheldEngineWords`/`engineImageSentences`, no restatement of product strings. The mechanism
is unchanged from pass 114's measurement, and the repo's own later builder-probe work
(`zz_p48b_manufacture_probe_test.go`, `TestP48bManufacture_TheFifthExitMatrix`) has since live-driven the same
destruction end-to-end through a real sealed mission at a DIFFERENT site (`OpenSealed`'s fifth exit,
`sealed_open.go:536`) not named by this row — i.e. the class this row identified is reproducible more broadly
than the row itself claims, not narrower. Status in `OPEN-FINDINGS.md` is `OPEN · REVIEWER (gate first; then
BUILDER)` — no gate exists yet for this row specifically. Scratch cleaned: `zzz_verify_p48_scratch_test.go`
removed, `/tmp/verify-p48` removed, `git status` confirmed clean.

## 24SPILL-P50 — REPRODUCIBLE

Finding: `services/knowledge/store.go` `ReopenUnsealed` (line 244 at HEAD) swaps in a new served store
but never closes the store it replaces — no `Close()` call, no defer, nothing. Real call site:
`cmd/scd/main.go:775`, `return knowledge.ReopenUnsealed(stagingCorpusPath, s.store.Load())`, wired as
`s.reopenStore` for the unsealed mission path and invoked from `cmd/scd/provision_ingest.go:252` on every
successful `/v1/provision/ingest`.

Re-measured against HEAD with a standalone probe module (`/tmp/verify-p50`, `replace superconductor =>
<repo>`, deleted after this run) calling the exact production function: `old := knowledge.Open(path1)`,
then `knowledge.ReopenUnsealed(path2, old)` — the same two-argument call `cmd/scd/main.go:775` makes.
`ReopenUnsealed` returned no error (successful reopen, matching the "ingested":true happy path). `lsof -p
<pid>` immediately after, filtered to the probe's temp dir, shows **`corpus1.db`, `corpus1.db-wal`,
`corpus1.db-shm` all still held open by this process** (fds 4/5/6) alongside the new store's `corpus2.db`
set (fds 7/8/9) — five live descriptors against the store `ReopenUnsealed` was supposed to have replaced,
with nothing in the function, and nothing at the call site, ever calling `.Close()` on it.

This confirms the finding's core claim exactly: "the store a reopen replaces has no custodian, no
destruction and no observer." Every connection/fd `old` held (main db handle + WAL + SHM) leaks on every
unsealed reopen; in the real deployment this compounds with `os.Rename(tmpPath, stagePath)` promoting a
new file to the same served path each ingest, so the leaked handle ends up pointing at an **unlinked
inode** retaining the full prior-mission corpus in the clear, exactly as the finding describes for the
sealed-adjacent case.

Contrast: `services/knowledge/sealed_open.go:342-345` (`SealedStore.ReopenCorpus`, the sealed twin) DOES
close its old store (`old := s.Store; s.Store = st; closeErr := old.Close(); shredErr :=
shredDBFiles(oldWork)`) and shreds the old working plaintext — that half of the finding ("ReopenCorpus,
same shape, not driven this pass") is NOT reproducible; only the unsealed path (`ReopenUnsealed`) has the
defect. No fix has landed for `ReopenUnsealed` specifically. Stays real. Scratch cleaned: `/tmp/verify-p50`
removed.
