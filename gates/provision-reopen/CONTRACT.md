# CONTRACT — provision-reopen (BUILD-QUEUE Q2: online store/loadout reopen)

**Reviewer-authored FIRST, before the reopen exists. Frozen from here.** This gate does not restate
`docs/`; it references it. Authority: `docs/00` §2–§3 (truthfulness / provenance), `docs/01` §4
(provision-while-online-then-dark), `docs/07` §3 (the provision routes), `docs/04` (the timestamp-lie
antipattern), `BUILD-QUEUE.md` Q2, and the `24PROV-P1` finding ("STILL UNBUILT (separate): an online
store/loadout REOPEN so ingest/refresh take effect without a restart").

## The gap this closes

The provision surface is wired but **stages for next boot**:

- `POST /v1/provision/refresh` (`cmd/scd/provision_refresh_dark.go`) atomically renames a validated
  loadout over `s.loadoutPath` — a **file on disk**. The running process's served loadout `s.loadout`
  (`cmd/scd/main.go` `type server`, read by `handleRoster` → `GET /v1/roster`) is **never updated**; in
  fact it is never even loaded from `-loadout-file` at boot (`main.go` sets `loadoutPath`, not
  `loadout`). So a refresh returns `200` while the served roster is unchanged.
- `POST /v1/provision/ingest` (`cmd/scd/provision_ingest.go`) writes a **staging** corpus at
  `<provision-staging-dir>/corpus.db`; the served store `s.store` (opened at `<run-dir>/store.db`, read
  by `handleLibrary` → `GET /v1/library`) is **not** swapped.

"refresh/ingest succeeded" therefore means "will be true after a restart" — a `docs/04` timestamp-lie at
the operational level, and the last untruthful edge of the provision surface (`24PROV-P1`).

## The wire shape — DECIDED (reviewer, from `docs/07`, not invented)

**The reopen is the COMPLETION of the provision call itself. No new route.** `docs/07` §3 enumerates the
provision surface as exactly `ingest`, `refresh`, `dark`; the wire manifest (`docs/07` §1) is the single
source of truth and the §5 conformance gate flags any route not derived from it. Inventing
`POST /v1/provision/reopen` would be reviewer-invented product API (forbidden — `docs/README`,
`docs/03` §0) **and** a route the manifest does not carry. `BUILD-QUEUE.md` Q2 offers "a token-gated
reopen (or the completion of the provision call itself — reviewer decides the wire shape from `docs/07`,
not by invention)"; the completion-of-the-call reading takes the shape `docs/07` already froze.

So, on the SAME already-token-gated route:

- A successful `POST /v1/provision/refresh` **atomically swaps the served loadout** in the running
  process (`s.loadout`, so `GET /v1/roster` reflects the new portfolio) — no restart.
- A successful `POST /v1/provision/ingest` **atomically swaps the served store** in the running process
  (`s.store`, so `GET /v1/library` reflects the newly ingested corpus) — no restart.

This does not alter the frozen provision gates: `G-PROV-a` observes the **staging file**
(`countCorpusChunks(stagingDir)`), `G-PROV-b` observes the **loadout file** (`os.ReadFile(loadoutPath)`),
`G-PROV-c` froze `dark` as a no-lockout environmental ack — none observe the served surfaces. Q2 is
purely additive: after the existing staging write / file rename, the served snapshot is reopened.

## The properties gated (all EFFECT, observed on the SERVED surface, same running process)

| id | build | property |
|---|---|---|
| **G-REOPEN-a** | `gate` | **loadout reopen takes effect without restart, and is a live re-read.** A `refresh` to loadout **B** makes `GET /v1/roster` serve B's entries; a subsequent `refresh` to loadout **C** makes the roster serve C's entries and **no longer** B's. Distinct entry names, so "serves B" cannot be satisfied by the boot/prior state, and the C-replaces-B step proves a live re-read (not a one-shot boot load, not next-boot). |
| **G-REOPEN-b** | `gate` | **loadout reopen is fail-closed — the served snapshot is byte-intact on refusal.** After a good `refresh` to B (roster == B), a **malformed** refresh returns a legible `4xx` **and** `GET /v1/roster` still serves **exactly B** — never emptied, never half-swapped. The served snapshot is only ever replaced by a fully-validated loadout. |
| **G-REOPEN-c** | `gate && livegate` | **store reopen takes effect without restart.** Baseline `GET /v1/library` is `[]`; after a successful `ingest` of a fixture corpus, `GET /v1/library` from the **same process** contains the ingested doc. LIVE because ingest shells to the resident embedder (`scripts/ingest.sh`, as `G-PROV-a`/`G-L23h`). |
| **G-REOPEN-d** | `gate && livegate` | **a SEALED mission reopens SEALED.** On a mission booted with `-mission-key-file`, after an `ingest`+reopen and process shutdown, the store **at rest** contains no corpus plaintext (the seal survives the swap) — OR the reopen refused (the served store was never downgraded to an unsealed file). Reuses `G-L23h`'s at-rest canary scan. The seal is never silently dropped by a reopen. |
| **G-REOPEN-e** | `gate` | **a corpus reopen does not destroy the append-only record** (added post-freeze — see change-log 2026-07-28). After N authenticated record rows exist on a sealed mission, an online corpus reopen either PRESERVES them (N rows + anchor survive, `VerifyRecord` still attests) OR REFUSES the reopen (fail-closed). Observes the RECORD (`ReopenCorpus` → `Query`/`VerifyRecord`), **not** the corpus — the seam no frozen gate looked at. |
| **G-REOPEN-f** | `gate` | **a FAILED sealed reopen leaves the served store intact and serving** (added post-freeze — see change-log 2026-07-28). Forcing a reopen to fail in its write/open window (corrupt staging corpus, standing in for ENOSPC) must leave the served store answering the prior snapshot — never a closed-handle error. Observes the served store AFTER a forced failure, which `G-REOPEN-c`/`-d` (happy path only) do not. |

### What a defect this gate must SEE looks like

- A reopen that updates the disk file/staging corpus but **not** the in-process snapshot — the current
  next-boot behavior. Seen by observing `/v1/roster` / `/v1/library`, **never** the file (the file check
  is the proxy `G-PROV-a/b` already own; repeating it here would be blind to exactly the Q2 gap).
- A reopen that swaps the served snapshot **before** validating the new loadout/corpus (half-swap on a
  bad input) — seen by G-REOPEN-b's byte-intact assertion.
- A one-shot boot load that reads the loadout file once and never re-reads on refresh — seen by
  G-REOPEN-a's C-replaces-B step.
- A store reopen that points `s.store` at the plaintext staging corpus, dropping a mission's seal —
  seen by G-REOPEN-d's at-rest scan.

## Frozen signatures the gates bind to (real symbols, already existing)

- Routes (`cmd/scd/main.go`): `POST /v1/provision/ingest`, `POST /v1/provision/refresh`, all behind
  `s.product` (per-run `Authorization: Bearer` token; missing/wrong → `401`).
- Served reads: `GET /v1/roster` → array of `{name,capability,tier,origin,resident}` from
  `s.loadout.Entries` (`handleRoster`); `GET /v1/library` → array carrying `provenance`/`doc_id`/`text`
  from `s.store.Retrieve` (`handleLibrary`).
- Loadout manifest JSON shape: `{"entries":[{"name",…}]}`, validated by `inference.LoadManifest`
  (the exact loader `handleProvisionRefresh` already uses); `name` → `router.Entry.Name` → roster `name`.
- Boot flags: `--run-dir`, `--provision-staging-dir`, `--loadout-file`, `--mission-key-file`,
  `--mission-id`.
- Seal-at-rest observation: `knowledge.OpenSealed(path, dek, missionID, sizeMB)` + `Close()` seals to
  ciphertext; scan the at-rest file for canaries (`G-L23h` idiom).

## Holes / notes for acceptance

- **In-flight requests complete against the old snapshot, new requests see the new one** (`BUILD-QUEUE`
  Q2). The atomic *replacement* is gated (roster is only ever fully B or fully C, never a merge). The
  strict "an in-flight read spanning the swap sees the pre-swap snapshot" is a concurrency property not
  cleanly observable from a black-box HTTP gate without a request the server can be made to stall across
  the swap; it is recorded here as a property the builder must honor (atomic pointer swap, not an
  in-place mutation of the served structure) and is checked at acceptance by mutant, not by a flaky
  timing race in the gate.
- **`s.loadout` is never loaded from `-loadout-file` at boot today.** For refresh's reopen to be
  observable, `handleRoster` must read the same `s.loadout` that refresh updates. Whether boot *also*
  pre-loads the file is orthogonal to Q2 and left to the builder; G-REOPEN-a deliberately asserts only
  the refresh effect (B then C), so it does not depend on a boot pre-load.

## Change log

- **2026-07-28 — added `G-REOPEN-e` and `G-REOPEN-f` post-freeze.** The original four gates (a–d) went
  green and the unit shipped (`b1e7832`, 4/4 GREEN). An **out-of-loop prover pass (16)** then measured two
  live defects the frozen gates provably cannot see, because both live in a seam none of a–d observes:
  what a reopen does to the **append-only record** (a different store, co-resident in the same sqlite
  file — `G-REOPEN-c` reads `/v1/library`, `G-REOPEN-d` scans for CORPUS plaintext; neither touches the
  record), and what a **failed** reopen leaves behind (`G-REOPEN-c`/`-d` observe only the HAPPY path).
  Adding a gate at acceptance is legitimate only when the acceptance itself exposed a hole in the
  protocol (`docs/03` §4); here the prover pass did exactly that. The additions close `OPEN-FINDINGS`
  **24PROV-P2** (record-wipe reads as cold — the §3 append-only tripwire falsified through the product
  reopen route) and **24PROV-P3** (fail-NOT-closed — a failed sealed reopen breaks the served store).
  Both RED against `b1e7832`. The builder's own `## HOLES` #1 flagged the record-wipe and asked the
  reviewer whether preserving it was in Q2 scope; the answer, per `docs/00` §3, is **yes** — the record
  must survive a corpus swap or the swap must refuse. **Unsealed-path note:** the finding records that the
  unsealed reopen (`knowledge.Open(stagingCorpusPath)` in `cmd/scd/main.go`) drops the served record too;
  `G-REOPEN-e` gates the SEALED `ReopenCorpus` (cleanly exercisable in-package), and the builder must
  apply the same decouple-the-record fix to the unsealed wiring — verified at acceptance.
