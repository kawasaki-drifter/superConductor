# REVIEW — Q2 (online store/loadout reopen): gate authored gate-first

**Phase §4 (GATE THE NEXT UNIT).** At `bcc7bfa`, Q1 is converged and every other queued unit is accepted;
`BUILD-QUEUE.md` Q2 ("Online store/loadout reopen") is the sole QUEUED-unbuilt frontier and is
reviewer-first with **no gate directory**. This pass authors that gate. I did **not** read a Q2
implementation — it does not exist. I read only earlier code (`cmd/scd/*`, the frozen `gates/provision`
gate, `docs/07`) to bind the contract to real symbols.

## What I did

Authored `gates/provision-reopen/`:

- **`CONTRACT.md`** — frozen. Records the gap (refresh renames a *file*, ingest writes a *staging* corpus;
  the running process's served `s.loadout`/`s.store` are untouched → a `docs/04` timestamp-lie,
  `24PROV-P1` "STILL UNBUILT"), the wire-shape decision, and the four properties.
- **`g_reopen_loadout_test.go`** (`//go:build gate`, deterministic) — G-REOPEN-a, G-REOPEN-b.
- **`g_reopen_store_sealed_test.go`** (`//go:build gate && livegate`) — G-REOPEN-c, G-REOPEN-d.

**The gates observe the SERVED surface, never the on-disk file.** `/v1/roster` (served loadout) and
`/v1/library` (served store) are the effect; the file check is the proxy `G-PROV-a/b` already own and is
blind to exactly the Q2 gap. That is the whole point of the unit.

| gate | build | property | what a defect looks like that it sees |
|---|---|---|---|
| G-REOPEN-a | `gate` | refresh→B ⇒ `/v1/roster` serves B; refresh→C ⇒ serves C, not B | a reopen that updates the file but not `s.loadout` (today); a one-shot boot load (C would not replace B); a merge (B survives) |
| G-REOPEN-b | `gate` | after refresh→B, a malformed refresh is a legible 4xx **and** `/v1/roster` still serves exactly B | a half-swap that mutates the served snapshot before validating the new loadout |
| G-REOPEN-c | `gate && livegate` | after a 200 ingest, `/v1/library` (same process) carries the ingested corpus | ingest writes staging but the served store is stale until next boot (today) |
| G-REOPEN-d | `gate && livegate` | a sealed mission's online ingest+reopen leaves **no** corpus plaintext at rest | a reopen that serves the plaintext staging corpus / opens the new corpus unsealed → seal dropped |

### `--apply-all` result

Not applicable this pass — the mutant pass is acceptance (§3), and the implementation does not exist yet.
Instead, the gate-first proof is that every gate is **RED for the right reason** against `bcc7bfa`
(verbatim):

```
$ go test -tags gate -run 'TestGReopenA|TestGReopenB' ./gates/provision-reopen/ -count=1 -p 1
--- FAIL: TestGReopenA_LoadoutServedSwap (1.46s)
    G-REOPEN-a FAILED: after a 200 refresh, GET /v1/roster does not serve the new entry
    'reopen-bravo' (served []). The refresh renamed the loadout FILE but the running process's
    served loadout (s.loadout) was not reopened — the reopen took effect only at next boot ...
--- FAIL: TestGReopenB_LoadoutFailClosedServedIntact (1.29s)
    G-REOPEN-b FAILED: setup — served roster is not B after refresh (served []) ...

$ go test -tags "gate livegate" -run 'TestGReopenC|TestGReopenD' ./gates/provision-reopen/ -count=1 -p 1
--- FAIL: TestGReopenC_StoreServedSwap (1.84s)
    G-REOPEN-c FAILED: after a 200 ingest, GET /v1/library (same process, no restart) carries
    NONE of the ingested corpus canaries [...] (served 0 rows) ...
--- FAIL: TestGReopenD_SealedMissionReopensSealed (4.11s)
    G-REOPEN-d FAILED: after a sealed-mission ingest+reopen, corpus PLAINTEXT "QX-1187" is
    readable at rest in .../staging/corpus.db — the reopen dropped the seal ...
```

The reds are correct: refresh returns 200 but the served roster stays `[]` (loadout half); ingest returns
200 (embedder present) but `/v1/library` serves 0 rows (store half); and a sealed mission's ingest leaves
a **plaintext** `staging/corpus.db` at rest (seal half). All observe the served effect, not the file.
`go vet -tags "gate livegate"` is clean.

## The wire-shape decision (reviewer-owned, from `docs/07`, not invented)

**The reopen is the completion of the provision call itself — no new route.** `docs/07` §3 enumerates the
provision surface as exactly `ingest`/`refresh`/`dark`, and the wire manifest (§1) is the single source of
truth the §5 conformance gate checks. A new `POST /v1/provision/reopen` route would be reviewer-invented
product API (forbidden — `docs/README`, `docs/03` §0) **and** a route the manifest does not carry.
`BUILD-QUEUE.md` Q2 explicitly leaves the shape to the reviewer between "a token-gated reopen (or the
completion of the provision call itself)"; I took the completion-of-the-call reading because it stays
inside the shape `docs/07` already froze. A successful `refresh`/`ingest` swaps the served snapshot as
part of the same 200.

## The builder's `## HOLES` (REPORT-frontier-dry-builder-aa83e9d)

1. **"Q2 needs its gate authored (reviewer)."** — **RESOLVED. This pass is that work.** The builder was
   right: it named the single item between here and Track-A convergence, and it was correctly the
   reviewer's to do. Honoring the channel plainly.
2. A03 seal ×5 RED (hardware-day discharge) — not this pass, not a defect. Deferred, correct.
3. A05 has no runner-recorded mutant (untracked-`.py` convention gap) — not this pass. Deferred, correct.

## My own errors, named

- **G-REOPEN-d's first scan was a false-positive machine.** I walked the whole per-test temp dir and
  matched the generic word "shutdown" **in the compiled `scd` binary / `scd.log`** — reporting a "seal
  breach" that was just English in a binary. `G-L23h` scopes its scan to the store *file* for exactly this
  reason; I fixed the scan to read only sqlite mission-data files (`store.db*`, `corpus.db*`). After the
  fix it reds on real plaintext in `staging/corpus.db`.
- **SIGKILL bypasses the seal-on-shutdown.** My first `stop()` used `Process.Kill()`, which skips
  `main.go`'s deferred `sealed.Close()` — so a *correct* future impl that seals on graceful shutdown could
  not pass the anti-vacuous `store.db >= 1024` check. Fixed to SIGTERM + wait (SIGKILL fallback), matching
  the real shipped shutdown path. (The core plaintext-scan is shutdown-independent, but the anti-vacuous
  floor was not.)

## Notes for acceptance / observations (not defects)

- **No frozen-gate conflict.** `G-PROV-a` asserts on the staging file, `G-PROV-b` on the loadout file,
  `G-PROV-c` froze `dark` as a **no-lockout** environmental ack, and `G-WIRE-d` tolerates an empty roster.
  Q2 is additive to all four.
- **`s.loadout` is never loaded from `-loadout-file` at boot today** (`main.go:143` sets `loadoutPath`,
  not `loadout`), so `/v1/roster` is currently always `[]`. G-REOPEN-a deliberately asserts only the
  *refresh* effect (B then C), so it does not couple to whether boot pre-loads the file — but the builder
  will need `handleRoster` and `refresh` to read/write the same served `s.loadout`.
- **In-flight-reads-see-old-snapshot** (Q2's concurrency clause) is recorded in `CONTRACT.md` as a
  property to enforce by an atomic pointer swap and to prove by mutant at acceptance, not by a flaky
  timing race in the gate. The gate does prove atomic *replacement* (roster is only ever fully B or fully
  C).

**Next:** the builder builds Q2 to green; then reviewer acceptance writes `gates/provision-reopen/mutants/`
and proves every gate reds. After Q2 accepts, Track A is converged (`BUILD-QUEUE.md`).
