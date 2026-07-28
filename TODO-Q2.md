# TODO — Q2 (BUILD-QUEUE): online store/loadout reopen (`gates/provision-reopen`)

Reviewer authored the gate gate-first at `c201ec0` (`REVIEW-Q2-reopen.md`). Four gates, all RED for the
right reason. My job: build the reopen to green, then stop for the mutant pass. Closes `24PROV-P1` (the
last provision-surface timestamp-lie). After acceptance, Track A is CONVERGED.

## The gap (from CONTRACT.md)

Provision **stages for next boot**: `refresh` renames the loadout FILE, `ingest` writes a STAGING corpus,
but the running process's SERVED `s.loadout` (→ `/v1/roster`) and `s.store` (→ `/v1/library`) are never
reopened. "refreshed/ingested" = "true after a restart" — a docs/04 timestamp-lie. Q2 = complete the
provision call by reopening the SERVED surface in-process, no restart. Wire shape = COMPLETION of the same
token-gated `refresh`/`ingest` route (reviewer decided, docs/07 §3, NO new route).

## The four gates (observe the SERVED surface, never the file)

- **G-REOPEN-a** (`gate`, det): refresh→B ⇒ `/v1/roster` serves B; refresh→C ⇒ serves C, not B (live re-read, atomic replace).
- **G-REOPEN-b** (`gate`, det): after B, a malformed refresh is a legible 4xx AND roster still serves exactly B (fail-closed, no half-swap).
- **G-REOPEN-c** (`gate && livegate`): after a 200 ingest, `/v1/library` (same process) carries the corpus.
- **G-REOPEN-d** (`gate && livegate`): a SEALED mission's ingest+reopen leaves NO corpus plaintext at rest (seal survives the swap, or refuse).

## Build plan (prioritised)

1. **[loadout, det — greens a+b] Served-loadout atomic swap.**
   - `server.loadout` → `atomic.Pointer[router.Manifest]`; `handleRoster` reads `s.loadout.Load()`.
   - `handleProvisionRefresh`: AFTER the existing validate(`inference.LoadManifest`)+atomic-rename success,
     build the served manifest from the promoted file and `s.loadout.Store(&m)`. Malformed → 422 BEFORE the
     rename (unchanged) so `s.loadout` is never touched → fail-closed (b).
   - **Roster `name` = loadout `name` field** (NOT the ollama tag). `inference.LoadManifest` maps
     `router.Entry.Name` from `OllamaTag`; the gate's B/C fixtures share ONE tag and vary only `name`, so
     tag-mapping makes G-REOPEN-a unsatisfiable. `s.loadout` is display-only (read by `handleRoster`
     alone), distinct from the verbs' router (verbs_prod, Name=tag for provenance) — no conflict. Parse via
     `inference.Loadout` → `rosterManifestFromLoadout`. Flag the CONTRACT prose imprecision in the report.

2. **[store — greens c] Served-store atomic swap (unsealed).**
   - `server.store` → `atomic.Pointer[knowledge.Store]`; readers `s.store.Load()` (main handleLibrary/
     handleTransparency, worthalook nil-check, verbs_prod queryAwareRetrieve/provisionedCorpus).
   - `server.reopenStore func(stagingCorpusPath) (*knowledge.Store, error)` set in main.
   - Unsealed: `reopenStore = knowledge.Open(stagingPath)` (open the ingestion-written file — NOT an
     in-process corpus WRITE path, G2.2b holds).
   - `handleProvisionIngest`: after promote, `newStore := s.reopenStore(stagePath); s.store.Store(newStore)`.

3. **[store, sealed — greens d] Sealed reopen keeps the seal.**
   - New `SealedStore.ReopenCorpus(plaintextCorpusPath)`: close old working handle, copy the ingested
     plaintext corpus onto the RAM-scratch work.db (clear WAL/shm sidecars), `Open` fresh (migrate adds
     empty record tables), re-install the record anchor MAC key (24REC-P2, no silent downgrade), rebind
     seal closer, swap embedded `*Store`. Deferred `sealed.Close()` seals the NEW corpus at shutdown.
   - Sealed `reopenStore`: `ReopenCorpus` then `knowledge.ShredCorpusFile(stagingPath)` — the plaintext
     staging (basename `corpus.db`, scanned by the gate) must not survive at rest (docs/00 §3).
   - `SealedStore` retains anchor key: shadow `InstallAnchorKey` to keep a copy for re-install.
   - Add exported `knowledge.ShredCorpusFile` (wraps `shredDBFiles`).

## Files

- `cmd/scd/main.go` — struct (store/loadout atomic + reopenStore), init, handleRoster/Library/Transparency, imports.
- `cmd/scd/worthalook.go`, `cmd/scd/verbs_prod.go` — `s.store.Load()`.
- `cmd/scd/provision_refresh_dark.go` — loadout reopen + `rosterManifestFromLoadout`.
- `cmd/scd/provision_ingest.go` — store reopen.
- `services/knowledge/sealed_open.go` — `InstallAnchorKey` retain, `ReopenCorpus`.
- `services/knowledge/seal_db.go` — `ShredCorpusFile`.

## Commands

- `go test -tags gate -run 'TestGReopenA|TestGReopenB' ./gates/provision-reopen/ -count=1 -p 1` (det, must go GREEN)
- `go test -tags "gate livegate" -run 'TestGReopenC|TestGReopenD' ./gates/provision-reopen/ -count=1 -p 1` (LIVE — SKIP w/o Ollama+hdiutil here; must COMPILE + be right)
- `go build ./... && go vet ./cmd/scd/ ./services/knowledge/`
- Regression: `go test -tags gate -run TestGProvision ./gates/provision/ -count=1 -p 1`; `go test -tags gate ./gates/wire/ -count=1 -p 1`

## Round 2 (24PROV-P2 + 24PROV-P3, reviewer gate-first RED at 69a5b9f)

Reviewer added `G-REOPEN-e` (record survives corpus reopen or refuse) + `G-REOPEN-f` (failed reopen still
serves) — both RED on b1e7832 via `knowledge.OpenSealed`+`ReopenCorpus`. Built at d489cbe, both GREEN:

- **P2 fix — carry the record.** New `carryRecord(dst,src)` (record_chain.go) copies every record row +
  the anchor VERBATIM (seq/hash/mac preserved, NOT re-Appended) from the old served store into the new
  corpus. `ReopenCorpus` calls it after opening the new store and re-installing the anchor key →
  VerifyRecord attests exactly what it did before. Same carry on the unsealed path via new
  `knowledge.ReopenUnsealed` (store.go), wired in main.go's unsealed reopen closure.
- **P3 fix — fail-closed order.** `ReopenCorpus` now opens the new corpus on a FRESH working file
  (alternating basename `work.db`↔`work.reopen.db` on the same RAM scratch) and validates open + carry
  BEFORE closing the old store. `SealedDB.retargetWork` (seal_db.go) repoints the seal at the new file;
  old plaintext shredded post-swap. A corrupt/ENOSPC corpus fails at `Open`/carry with the old store
  untouched and serving.

Commands: `go test -tags gate -run 'TestGReopenE|TestGReopenF' -count=1 ./gates/provision-reopen/` GREEN;
a/b det GREEN; `go test ./services/knowledge/` + L2.2/L2.3/wire regress clean.

## HOLES

- In-flight request racing a store reopen may fail (sealed reopen MUST close the old working handle to
  replace work.db). Provisioning is a controlled online step; the gate defers the strict in-flight property
  (CONTRACT: "not by a flaky timing race"). Loadout swap is clean (immutable value, old snapshot survives).
- Boot does NOT pre-load `s.loadout` from `-loadout-file` (status quo; CONTRACT says orthogonal/optional).
  A provisioned box shows an empty roster until the first refresh — candidate follow-up, out of Q2 scope.
- Unsealed reopen leaks the prior (empty boot) store handle until process exit (not closed to avoid
  use-after-close on in-flight reads). Bounded: a few provisioning ingests.
