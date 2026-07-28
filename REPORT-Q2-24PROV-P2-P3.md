# REPORT — Q2 provision-reopen round 2: 24PROV-P2 + 24PROV-P3 BUILT (G-REOPEN-e/f GREEN)

**HEAD:** `d489cbe` (fix) → tripwire/TODO commits follow. Gates authored gate-first RED by the reviewer at
`69a5b9f` (`REVIEW-Q2-24PROV-P2-P3.md`, prover pass 16). Both now GREEN. **Stop for the mutant pass.**

## What I built

Two defects, both in `SealedStore.ReopenCorpus` (the online corpus reopen), fixed in one pass:

### 24PROV-P2 — a corpus reopen wiped the append-only record (G-REOPEN-e)

The ingested corpus file carries only corpus tables; the old flow `os.WriteFile`'d it over the whole
working DB, so `Open()`→`migrate()` recreated the record + anchor **empty**, re-armed the anchor key over
nothing, and the mission's record read as a cold appliance — the `wiped==cold` case 24REC-P2's out-of-record
anchor exists to defeat, reached through the product route.

**Fix — carry the record.** New unexported `carryRecord(ctx, dst, src)` (`services/knowledge/record_chain.go`)
copies **every record row + the anchor VERBATIM** (seq, hash chain, and the anchor's `count`/`tail_hash`/`mac`
preserved — NOT re-`Append`ed, which would re-timestamp and re-chain) from the old served store into the new
corpus store. `ReopenCorpus` re-installs the retained anchor MAC key and then carries, so `VerifyRecord`
recomputes the same MAC over the same `(count, tail_hash)` and attests exactly what it did before the swap. A
genuinely cold source (0 rows, no anchor) carries nothing and stays honestly cold.

### 24PROV-P3 — a FAILED reopen left the served store broken (G-REOPEN-f)

The old flow `s.Store.Close()`'d the served store **before** writing/opening the new corpus; a failure in that
window returned an error with `s.Store` pointing at a closed handle, so `/v1/library`, `/v1/transparency`, and
ask/report retrieval all errored `sql: database is closed` until restart — fail-**NOT**-closed, contradicting
the code's own "the served store is left unchanged" claim.

**Fix — validate before teardown.** `ReopenCorpus` now stages the new corpus onto a **fresh** working file
(alternating basename `work.db`↔`work.reopen.db` on the same RAM scratch, so it never collides with the still
open old file), `Open`s it, and carries the record — **all before the old store is touched**. Only once the
new store is fully validated does it retarget the seal, publish the pointer, and *then* close+shred the old
working DB. A corrupt / unopenable corpus (standing in for ENOSPC on the write) fails at `Open`/carry with the
old store still open and serving the prior snapshot. New `SealedDB.retargetWork` (`seal_db.go`) repoints the
seal at the new working file so the deferred Seal captures the reopened corpus.

### Unsealed wiring — same record carry (per CONTRACT change-log)

The CONTRACT requires the same decouple-the-record fix on the unsealed path. New exported
`knowledge.ReopenUnsealed(newCorpusPath, old *Store)` (`store.go`) opens the fresh corpus and carries the old
served store's record into it (fail-closed: on error the old store keeps serving; `old` may be nil at cold
boot). `cmd/scd/main.go`'s unsealed reopen closure now calls it with `s.store.Load()`. The unsealed path
already never closed the old store on failure, so P3 was already satisfied there; this closes P2 for it.

## Files

- `services/knowledge/record_chain.go` — `carryRecord` (verbatim record+anchor copy).
- `services/knowledge/sealed_open.go` — `ReopenCorpus` rebuilt (fresh-file, validate-before-teardown, carry).
- `services/knowledge/seal_db.go` — `SealedDB.retargetWork`.
- `services/knowledge/store.go` — `ReopenUnsealed` (unsealed twin of the carry).
- `cmd/scd/main.go` — unsealed reopen closure calls `ReopenUnsealed`.

## Gate state & exact commands

```
go test -tags gate -run 'TestGReopenE|TestGReopenF' -count=1 -v ./gates/provision-reopen/
  --- PASS: TestGReopenF_FailedReopenLeavesStoreServing (2.13s)   # real RAM scratch (hdiutil)
  --- PASS: TestGReopenE_RecordSurvivesCorpusReopen  (2.11s)      # 3-row authenticated record survived
```

Both ran non-vacuously with a live RAM-scratch working store (not skipped). Regression, all clean:

- `go test -tags gate -run 'TestGReopenA|TestGReopenB' -count=1 -p 1 ./gates/provision-reopen/` → ok
- `go build ./...` · `go vet ./cmd/scd/ ./services/knowledge/` → clean
- `go vet -tags "gate livegate" ./gates/provision-reopen/` → clean (no collision with the livegate C/D + sealed test)
- `go test ./services/knowledge/ -count=1 -p 1` → ok
- `go test -tags gate ./gates/L2.2/... ./gates/L2.3/... -count=1 -p 1` → ok (append-only + sealed-at-rest)
- `go test -tags gate ./gates/wire/ -count=1 -p 1` → ok · `go vet -tags "gate livegate" ./gates/provision/` compiles
- `just tripwire` deterministic subset → GREEN

`gofmt`: the additions are clean. `gofmt -l` still lists `record_chain.go`, `main.go`, `seal_crypto.go` for
**pre-existing** whitespace/import-order nits (a stray blank line, `crypto/ed25519` ordering, comment
alignment) that predate this change; I did not reformat them, to avoid sweeping unrelated churn into the diff.

## HOLES

- **The unsealed record carry (`ReopenUnsealed`) has NO in-package gate.** G-REOPEN-e/f exercise the SEALED
  `ReopenCorpus` only (cleanly constructible in-package); the unsealed twin is verified only by G-REOPEN-c's
  happy-path livegate (Ollama-gated) and the CONTRACT's "verified at acceptance." **The reviewer's mutant
  pass should attack `ReopenUnsealed`'s carry directly** — a mutant that drops the `carryRecord` call there
  would go unseen by any deterministic gate. Flagged so it isn't a silent blind spot symmetric to the one
  prover pass 16 caught on the sealed path.
- **In-flight append racing the carry may be missed.** `carryRecord` reads a best-effort snapshot of the old
  store's record; a row appended concurrently *during* the carry is not carried forward. This is the same
  single-operator online-reopen edge the CONTRACT already defers ("in-flight requests…checked by mutant, not
  a flaky timing race"). Acceptable for a controlled provisioning step; recorded, not hidden.
- **Basename alternation assumes the initial working file is `work.db`.** `OpenSealed` sets exactly that
  (`scratchDir/work.db`), so the `work.db`↔`work.reopen.db` toggle is sound today; if the working filename
  ever changes at open, the alternation invariant must move with it. Low risk, single call site.
- **P2 fix touches only the record; the "unsealed reopen leaks the prior store handle" hole (round-1 HOLE #4)
  is unchanged.** `ReopenUnsealed` does not close the old store (the caller keeps serving in-flight reads
  against it), matching the pre-existing bounded-leak behavior. Not a truth/availability defect; left as-is.

## Anything in GATES/CONTRACT I think is wrong

Nothing. G-REOPEN-e/f observe the EFFECT at exactly the two blind spots the frozen a–d gates could not see
(the record store co-resident in the same file; the served store after a *forced* failure), anchored to
`docs/00` §3, not shaped to the implementation. The "preserve OR refuse" framing on P2 is right — I took the
**preserve** branch because refusing a reopen whenever the record is non-empty would make Q2 unusable for any
active mission (every served answer appends to the record), which contradicts the whole online-reopen intent.

Stopping for the reviewer's mutant pass. Once accepted, Track A is CONVERGED.
