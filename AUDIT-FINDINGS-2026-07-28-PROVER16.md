# AUDIT FINDINGS — PROVER pass 16 (out-of-loop)

**HEAD:** `b1e7832` · **Delta since pass 15 (`8cdee48`):** the loop built Q2 `provision-reopen` (online
store/loadout reopen — `99885cb`, 4/4 GREEN; gate-first RED `c201ec0`; report `b1e7832`), closing
`24PROV-P1`. This is the **last Track-A frontier**, so §4b (intent) was run alongside §1.

**Toolchain:** Go 1.26.4 + just — verdicts **RUN**, in `/tmp/prover16` copy; live tree touched only by
these appended findings. Probes torn down.

**Unit under test:** `gates/provision-reopen` + its product wiring —
`cmd/scd/main.go` (`s.store`/`s.loadout` → `atomic.Pointer`, `reopenStore`),
`cmd/scd/provision_ingest.go` (ingest reopen), `cmd/scd/provision_refresh_dark.go` (refresh reopen),
`services/knowledge/sealed_open.go` (`SealedStore.ReopenCorpus`, `InstallAnchorKey`),
`services/knowledge/seal_db.go` (`ShredCorpusFile`).

The gate's own §"what a defect this gate must SEE" enumerates four defect shapes, all observed on the
SERVED HTTP surface (`/v1/roster`, `/v1/library`) or the at-rest canary scan. **Neither of the two
findings below is in that list** — both live in a seam the gate does not observe: what a reopen does to
the *append-only record* (a different store, co-resident in the same sqlite file as the corpus), and what
a *failed* reopen leaves behind.

---

## 24PROV-P2 — an ingest reopen destroys the append-only record and the wipe reads as COLD (append-only tripwire, §3)

**Severity:** MED (latent-HIGH by reachability) · **Lane:** REVIEWER

**Where:** `services/knowledge/sealed_open.go:47-84` (`ReopenCorpus`) and `cmd/scd/main.go:170-179` (the
unsealed `reopenStore = knowledge.Open(stagingCorpusPath)` closure) — both reached from
`cmd/scd/provision_ingest.go:78-87` on a successful `POST /v1/provision/ingest`.

**Property claimed.** `docs/00` §3 names the **append-only record** as a first-class store, sealed under
the mission key beside the corpus: *"the single SE-wrapped DEK seals BOTH stores (provisioned corpus +
append-only record)… one workspace, one key, one zeroize"* (lines 62-64, change-log line 104). The §3
tripwire is **"the record is append-only — no deletion, no in-place edit reaches it."** `24REC-P2`'s
out-of-record-table anchor exists specifically to make a **wipe** detectable: `VerifyRecord`
(`record_chain.go:186-215`) says the anchor *"CANNOT see a full WIPE (0 rows reads as cold)… the anchor
is the external high-water mark that makes those detectable."* The builder's own `ReopenCorpus` comment
asserts the mission's record *"stays AUTHENTICATED across a corpus swap."*

**Effect MEASURED.** `ReopenCorpus` (and the unsealed `Open`) replaces the whole working DB with the
freshly-ingested corpus file. That file carries **only corpus tables** (Python ingestion writes no record
tables); `Open()→migrate()` then recreates the record + `record_anchor` tables **empty**, and the anchor
key is re-armed (`st.InstallAnchorKey`). Re-arming installs a key but **writes no anchor row** (only
`Append`'s `updateAnchorTx` does). So after a reopen: record = 0 rows, `record_anchor` = no row
(`present=false`), key installed → `VerifyRecord` hits the *"genuinely cold: no rows, no anchor"* branch
and **returns nil**.

Probe `TestProver16_ReopenWipesRecordReadsAsCold` (knowledge pkg, RUN, torn down):

```
BEFORE reopen: record has 3 rows, VerifyRecord=OK (authenticated anchor)
AFTER reopen:  record has 0 rows, VerifyRecord=<nil>
MEASURED: an ingest reopen destroyed a 3-row authenticated audit record and the result
          verifies CLEAN AS COLD — no tamper signal.
```

The wiped store is **byte-for-byte indistinguishable from a box that never ran a mission.** This is
exactly the `wiped==cold` case `24REC-P2` was built to defeat — the reopen defeats it by dropping the
record **and** the anchor row together (a fresh DB has neither) then re-arming the key so any subsequent
`Append` re-anchors consistently. Applies to **both** sealed (`ReopenCorpus`) and unsealed
(`Open(stagingCorpusPath)`) paths. The loadout `refresh` reopen is NOT affected (it swaps `s.loadout`, a
separate `Manifest`, never `s.store`).

**Why the gate and its mutant both miss it.** `docs/06` §0: the gate observes a *proxy*. `G-REOPEN-c`
asserts `/v1/library` reflects the newly-ingested doc; `G-REOPEN-d` scans the at-rest file for **corpus
plaintext**. Neither reads the **record** at all — the record is a different store in the same file, owned
by neither the provision unit nor gated here, and the L2.2 append-only tripwires (`g22a`/`g22g`/`g-l22h`)
only test raw-connection `UPDATE`/`DELETE` refusal, never a **whole-DB-file replacement**. A reviewer
mutant orbits the reopen's corpus behaviour; "the swap also throws away the audit trail" is one store
over from where anyone is looking. `just tripwire` is GREEN (exit 0) this pass **while this deletion path
is live** — the green-lie the prover exists for.

**Reachability / blast radius.** Any `POST /v1/provision/ingest` issued when the record has rows. In the
happy provisioning flow (ingest → go dark → ask/report) the record is empty at ingest, so no harm. But
Q2's entire purpose is **restart-free re-ingest of a RUNNING box**; the route stays mounted and
token-gated for the run's life. A re-ingest after the mission has answered queries (curating the corpus,
adding a document) **silently destroys the entire tamper-evident audit record** — every "what did this
box do / what has this capability fired" fact `docs/00` §3 promises the product reports truthfully — and
leaves no tamper signal. Reachable by any holder of the per-run app token.

**Shape of the fix (property, for the reviewer to gate — not code).** The record's lifetime must be
**decoupled from the corpus file's lifetime**: a corpus reopen must **preserve the pre-existing record
and its anchor** (carry the record rows + anchor across the swap, or refuse the reopen when the record is
non-empty), so that after an ingest reopen `VerifyRecord` still attests the rows that existed before it.
Gate the effect on the *record*, not the corpus: append N rows, reopen with a fresh corpus, assert the N
rows and the anchor survive (or the reopen is refused) — a defect that resets the record to cold reds.

---

## 24PROV-P3 — a FAILED sealed reopen leaves the served store BROKEN, not "unchanged" (fail-not-closed)

**Severity:** MED · **Lane:** REVIEWER

**Where:** `services/knowledge/sealed_open.go:47-84` (`ReopenCorpus` ordering) + the "fail-closed, served
store unchanged" claim at `cmd/scd/provision_ingest.go:76,81`.

**Property claimed.** `provision_ingest.go` comment: *"Fail-closed: a reopen error leaves the served store
unchanged and is a legible 500."* On `rerr` the handler returns 500 and does **not** swap `s.store`.

**Effect MEASURED.** `ReopenCorpus` runs in order: (1) read corpus, (2) **`s.Store.Close()` — tears down
the currently-served store**, (3) `os.WriteFile(workPath)`, (4) `Open(workPath)`. A failure at step 3 or 4
returns an error **without restoring the store closed at step 2**. `s.store` still points at that
now-CLOSED store, so `/v1/library`, `/v1/transparency` and the ask/report retrieval path all operate on a
closed sqlite handle until the process restarts.

Probe `TestProver16_SealedReopenFailLeavesStoreBroken` (RUN, torn down; WriteFile forced to fail after
Close, standing in for the real trigger):

```
ReopenCorpus failed: knowledge: reopen: stage ingested corpus onto working DB: open …/gone/work.db: no such file or directory
MEASURED: after a failed sealed reopen, the retained served store errors on Query: knowledge: query: sql: database is closed
```

The served store is not "unchanged" — it is **broken**. Note the asymmetry: the **unsealed** path
(`Open(stagingCorpusPath)`) never closes the old store, so it genuinely fails-closed; only the **sealed**
path (the classified config) has the close-before-write hazard.

**Why the gate and its mutant both miss it.** `G-REOPEN-c`/`-d` observe only the **happy** reopen (library
reflects the doc; seal survives). No gate observes the **served store after a FAILED reopen** — there is a
`G-REOPEN-b` byte-intact assertion for the *loadout refresh* but no equivalent for the *store ingest*.
The failure window is invisible to a mutant that only mutates success-path behaviour.

**Reachability / blast radius.** `os.WriteFile` onto the RAM scratch fails with **ENOSPC when the
re-ingested corpus exceeds the mission's `scratchSizeMB`** (a mission scratch sized for corpus v1, then a
larger v2 re-ingest) — or on any I/O error in the write/open window. Sealed mission only. Blast radius:
the entire knowledge-retrieval surface (library, transparency, ask, report) down until restart —
availability failure on the high-security config, contradicting the code's own fail-closed claim.

**Shape of the fix (property, for the reviewer to gate).** A failed reopen must leave the
**previously-served store intact and serving** — open the new corpus on a fresh handle FIRST and only
`Close`+swap the old one once the new store opens successfully (or restore/re-open the old on failure).
Gate: force a reopen to fail after the old store was live, then assert `/v1/library` still serves the
prior snapshot (never a closed-handle 500).

---

## §3 TRIPWIRES (this pass)

- **RECORD APPEND-ONLY — FALSIFIED (24PROV-P2 above).** A new deletion path (ingest reopen) reaches the
  record and verifies as cold. Deterministic L2.2 subset (`g22a`/`g22g`/`g-l22h`) still GREEN — it does
  not cover whole-DB-file replacement.
- **NO UNAUTH FILE READ — GREEN.** `just tripwire` deterministic subset exit 0 (`gstorei` no-unauth-read).
  Provision routes remain `s.product`-gated; `ReopenCorpus` reads `stagePath` (server-derived staging
  path), not request input → no new traversal surface.
- **SANDBOX DENIES NETWORK — GREEN (deterministic portion).** L1.2 in subset, exit 0; LIVE enforcement
  last proven pass 14.
- **PROVENANCE NEVER LAUNDERS — GREEN.** Deterministic provenance gates in subset; product provenance path
  byte-identical to pass 15.
- **SEAL FAILS CLOSED — unreachable-by-prover this pass** (no SE-codesigned build here; would perturb the
  live appliance). Last genuinely proven passes 13/14 on real SE. NOTE: `ReopenCorpus` does not change the
  seal/decrypt path (`services/seal`, `OpenSealedDB` byte-identical); a tampered/absent sealed file still
  refuses. 24PROV-P3 is an *availability* defect of a successfully-decrypted store after a failed corpus
  swap, NOT a seal-open regression.

## §4b INTENT (convergence-cued: Q2 = last Track-A frontier)

- **Self-check FIRST:** re-read `docs/00` from file. My compressed intent (append-only record as a
  load-bearing tripwire) MATCHES `docs/00` §3 lines 62-64/104. **No prover self-drift.**
- **Q2 justification → `docs/00`:** reaches directly. `docs/00` §1 "provisioned while briefly online then
  runs dark" + §110 v1.0 UAT "an operator can **provision**, go dark, ask…" + §2/§3 truth-telling (Q2
  closes the `24PROV-P1` `docs/04` timestamp-lie: refresh/ingest returned 200 while the served surface was
  stale). Legitimate, not drift. **No OPERATOR-lane intent question this pass.**
- The two findings are §1 *defects in a legitimate unit*, routed REVIEWER — not drift questions.

## Probe classes run (guard on the prover's own blind spot)

1. **Seam probe** — record lifetime coupled to corpus-file lifetime (knowledge store × provision reopen; a
   seam owned by neither, gated by neither). → 24PROV-P2.
2. **Fail-closed inversion** — force the reopen to fail in its write/open window; measure served-store
   state vs the code's "unchanged" claim. → 24PROV-P3.
3. **Tamper-evidence evasion** — does the 24REC-P2 anchor detect a whole-DB-swap wipe (wiped==cold)?
   → measured NO.
4. **Tripwire re-execution** — deterministic subset exit 0; append-only tripwire falsified by (1).
5. **§4b intent/drift** — re-read `docs/00` from file; anchor Q2 + the record invariant.

**Cleared (could not break this pass):**
- **C1 — `G-REOPEN-b` loadout byte-intact.** The refresh pointer swap is on the success path *after*
  `inference.LoadManifest` validates; a malformed loadout is refused before `s.loadout` is touched. Not
  broken. (Noted but not a defect: `rosterManifestFromLoadout` re-reads the file and uses plain
  `json.Unmarshal`, not `LoadManifest` — deliberate, so roster `name` = operator name not ollama tag; only
  reached post-validation.)
- **C2 — sealed-at-rest plaintext (`G-REOPEN-d` core).** The reopen writes onto the RAM scratch and shreds
  the plaintext staging; the LIVE at-rest portion is **unreachable-by-prover** without an hdiutil RAM disk
  / SE-codesigned build (would perturb the live appliance). Last proven passes 13/14.

**NO §4b drift finding. TWO §1 findings: 24PROV-P2 (append-only tripwire falsified), 24PROV-P3
(fail-not-closed). Both MEASURED by execution, both anchored to `docs/00` §3. Awaiting Dave.**
