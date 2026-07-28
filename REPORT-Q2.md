# REPORT — Q2 (BUILD-QUEUE): online store/loadout reopen (`gates/provision-reopen`)

Built the reopen to green against the reviewer's gate-first `gates/provision-reopen` (authored `c201ec0`,
`REVIEW-Q2-reopen.md`). Closes `24PROV-P1` — the last provision-surface timestamp-lie. **All four gates
GREEN, including the LIVE pair** (this box has Ollama + hdiutil). Stopping here for the mutant pass; after
acceptance Track A is CONVERGED (`BUILD-QUEUE.md`).

## What I built

The provision surface staged for next boot; now the successful call REOPENS the served surface in the
running process — **no new route** (docs/07 §3), **no in-process corpus write path** (G2.2b: the reopen
OPENS the file the separate ingestion program wrote).

- **Served loadout reopen (greens G-REOPEN-a/b).** `server.loadout` is now `atomic.Pointer[router.Manifest]`.
  On a successful `POST /v1/provision/refresh`, AFTER the existing validate(`inference.LoadManifest`) +
  atomic file rename, `handleProvisionRefresh` builds the served manifest and `s.loadout.Store(&m)`.
  `handleRoster` reads `s.loadout.Load()`. A malformed loadout is still refused (422) BEFORE the rename, so
  `s.loadout` is never touched by a bad refresh → fail-closed, byte-intact (G-REOPEN-b).
- **Served store reopen (greens G-REOPEN-c).** `server.store` is now `atomic.Pointer[knowledge.Store]`.
  On a successful `POST /v1/provision/ingest`, after the staging corpus is promoted, `s.reopenStore(stage)`
  returns a store over the ingested corpus and `s.store.Store(newStore)`. `handleLibrary` (and
  transparency, worthalook, the verbs' live retriever) read `s.store.Load()`. Unsealed missions serve the
  ingestion-written corpus file directly.
- **Sealed reopen keeps the seal (greens G-REOPEN-d).** New `knowledge.SealedStore.ReopenCorpus`: closes
  the old working handle, copies the ingested plaintext corpus onto the RAM-scratch `work.db` (clearing WAL
  sidecars), opens a fresh store (`migrate()` adds the empty record tables the corpus file lacks),
  **re-installs the record-anchor MAC key** (24REC-P2 — no silent downgrade to structural), rebinds the
  seal closer, swaps the embedded `*Store`. The deferred `sealed.Close()` seals the NEW corpus at shutdown.
  The sealed `reopenStore` then `knowledge.ShredCorpusFile(stage)` — the plaintext staging (`corpus.db`)
  must not survive at rest (docs/00 §3). Verified live: `G-REOPEN-d`'s anti-vacuous floor engaged
  (`code==200`, at-rest `store.db` ≥ 1024 bytes of ciphertext, no plaintext canary).

The swaps are whole-pointer replacements (atomic pointer, not in-place mutation of the served structure),
so an in-flight read keeps the snapshot it Loaded — the CONTRACT's atomic-replacement property.

## Gate state — 4/4 GREEN (causally proven, not vacuous)

```
$ go test -tags gate -run 'TestGReopenA|TestGReopenB' ./gates/provision-reopen/ -count=1 -p 1
ok   G-REOPEN-a PASS: refresh reopens the SERVED loadout (B then C, atomic replace, no restart)
ok   G-REOPEN-b PASS: a malformed refresh is a legible 4xx and the SERVED loadout is byte-intact

$ go test -tags "gate livegate" -run 'TestGReopenC|TestGReopenD' ./gates/provision-reopen/ -count=1 -p 1
ok   G-REOPEN-c PASS: a successful ingest reopens the SERVED store (/v1/library reflects the corpus)
ok   G-REOPEN-d PASS: a sealed mission's ingest+reopen left NO corpus plaintext at rest
```

**Teeth (proven by execution).** The reviewer recorded all four RED at `c201ec0`; my HEAD greens them.
I additionally re-proved causality on the new-to-green store half: disabling the ingest reopen
(`s.store.Store(newStore)` → no-op) reds `G-REOPEN-c` at the exact right reason ("served 0 rows … the
served store was not reopened"); reverting greens it. Not a stale-corpus coincidence.

**Regression (clean).** Frozen `gates/provision` (G-PROV-a/b/c, `gate livegate`) `ok`; `gates/wire`
(G-WIRE-d roster/library) `ok`; `gates/verbs` `ok`; `just tripwire` deterministic subset EXIT 0;
`services/knowledge` units `ok`; `go build ./...` + `go build -tags gate ./cmd/scd` + `go vet` clean.

Files: `cmd/scd/{main,provision_refresh_dark,provision_ingest,worthalook,verbs_prod}.go`,
`services/knowledge/{sealed_open,seal_db}.go`. Commit `Q2 provision-reopen … (4/4 GREEN)`.

## Things in the CONTRACT I believe are imprecise (with the argument)

1. **The roster `name` mapping — CONTRACT prose vs the frozen loader.** `CONTRACT.md` says the loadout
   `name` field flows `name → router.Entry.Name → roster name`, "validated by `inference.LoadManifest`
   (the exact loader `handleProvisionRefresh` already uses)." But `inference.LoadManifest` maps
   `router.Entry.Name` from the **`ollama_tag`**, not the `name` field (loadout.go:71, by design — the
   served-model identity for provenance, §2.3). The gate's B/C fixtures share ONE tag
   (`olmo3-instruct:7b`) and vary only `name`, so building the served manifest via `LoadManifest` would
   collapse B and C to the same roster name and make **G-REOPEN-a unsatisfiable**. So I did NOT reuse
   `LoadManifest` for the served roster — I map the loadout **`name`** field → roster `name`
   (`rosterManifestFromLoadout`), which is the only mapping the gate is green under, and which reads
   correctly: the roster is a display of the operator-facing portfolio, read solely by `handleRoster`,
   distinct from the verbs' router (which keeps `Name = tag` for provenance). The gate is **correct and a
   good check** — only the CONTRACT's one-line description of the loader is off. **Reviewer decision to
   ratify:** confirm the roster shows the operator nickname (my build), not the ollama tag. If the tag is
   wanted, the gate fixtures need distinct tags and this mapping changes.

## HOLES

1. **A corpus reopen presents an EMPTY record after the swap.** The ingestion corpus file carries only the
   corpus schema, so both reopen paths open a fresh store whose record (audit trail) is empty (the sealed
   path re-arms the anchor, so it is an empty *authenticated* record). At provisioning time (online, before
   field operation) this is acceptable — the record accumulates in the field. But conceptually a corpus
   swap should not erase "what the system has done." **Reviewer: is preserving the pre-reopen record in
   scope for Q2, or a later unit?** The gates don't observe it; I did not invent a record-carry path.
2. **In-flight read racing a store reopen may error (sealed only).** The sealed reopen MUST close the old
   working handle to replace `work.db`, so a `/v1/library` mid-`Retrieve` across the swap can fail. The
   loadout swap is clean (immutable value; the old snapshot survives). Provisioning is a controlled,
   single-operator online step, and the CONTRACT explicitly defers the strict in-flight property ("not by a
   flaky timing race in the gate"). Flagging as the honest edge of "atomic".
3. **Boot does not pre-load `s.loadout` from `-loadout-file`** (status quo; CONTRACT calls it orthogonal).
   A provisioned box therefore shows an empty `/v1/roster` until the first refresh. Candidate follow-up,
   out of Q2 scope; G-REOPEN-a asserts only the refresh effect (B then C), so it does not depend on this.
4. **Unsealed reopen leaks the prior (empty boot) store handle** until process exit — not closed, to avoid
   use-after-close on in-flight reads. Bounded to a few provisioning ingests. The deferred `store.Close()`
   in `main` still closes the original boot store.
5. **The verbs engine's boot `corpus` snapshot does not update on reopen** (existing documented limitation,
   verbs_prod.go:132) — only the live `queryAwareRetrieve` closure (which reads `s.store.Load()`) does.
   Out of Q2 scope (the gate observes `/v1/library`, which is live), noted for completeness.

## Not mine to commit
`AUDIT-LOG.md` and `drive-unmanned-*.log` were modified/created by the audit/drive lanes during this pass;
I left them unstaged and committed only my explicit product/gate-adjacent paths (never `git add -A`).

**Next:** the reviewer's mutant pass writes `gates/provision-reopen/mutants/` and proves every gate reds.
After Q2 accepts, Track A is converged — then the `REPORT-COMPLETION.md` honest-edge refresh (24DONE-P1).
