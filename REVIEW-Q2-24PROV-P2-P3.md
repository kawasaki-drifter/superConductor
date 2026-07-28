# REVIEW — Q2 provision-reopen: gating OPEN-FINDINGS 24PROV-P2 + 24PROV-P3 (prover pass 16)

**Phase:** OPEN·REVIEWER frontier work. Two `OPEN` rows whose lane is REVIEWER (`24PROV-P2`, `24PROV-P3`,
prover pass 16, HEAD `b1e7832`) are reviewer work, treated like a frontier unit — a gate authored FIRST,
RED against current code, for the builder to green. **No product code written.** **No mutant pass** — that
comes after the builder greens these (they are gate-first RED right now).

## What I did

Added two gates to `gates/provision-reopen/` (post-freeze; the reason is recorded in the CONTRACT change
log and justified below):

- **`g_reopen_record_preserved_test.go` — `G-REOPEN-e`** (closes `24PROV-P2`). A sealed mission
  accumulates N=3 authenticated record rows, then an online corpus reopen must PRESERVE them (N rows +
  anchor survive, `VerifyRecord` still attests) OR REFUSE the reopen. Observes the **record**
  (`ReopenCorpus` → `Query`/`VerifyRecord`), the seam no frozen gate touched.
- **`g_reopen_failclosed_test.go` — `G-REOPEN-f`** (closes `24PROV-P3`). A sealed mission serving a prior
  snapshot has a reopen forced to fail in its write/open window (a corrupt, non-empty staging corpus that
  fails `Open()`/`migrate()` **after** the current store was closed — standing in for the ENOSPC trigger
  the finding names). The served store must still serve the prior snapshot, never a closed-handle error.

Both are external `//go:build gate` tests in `package reopen`, using the exported
`knowledge.OpenSealed` + `ReopenCorpus` API exactly as `gates/L2.3/g_l23f` does (Skip if `hdiutil` is
unavailable; deterministic elsewhere). No Ollama needed. They RAN on the box (real RAM scratch, ~2.1s
each), non-vacuous (setup asserts N=3 rows verify / the prior snapshot serves before the reopen).

### `--apply-all` result — N/A this pass

These are gate-first RED gates, not an acceptance. No `mutants/` written yet; the mutant pass runs once the
builder greens them. Verbatim RED against `b1e7832`:

```
$ go test -tags gate -run 'TestGReopenE_...|TestGReopenF_...' -count=1 -v ./gates/provision-reopen/
--- FAIL: TestGReopenF_FailedReopenLeavesStoreServing (2.11s)
    ... after a failed reopen (knowledge: reopen: open reopened working store: ... file is not a
    database (26)), the served store errors on read: knowledge: query: sql: database is closed. ...
--- FAIL: TestGReopenE_RecordSurvivesCorpusReopen (2.13s)
    ... an online corpus reopen destroyed the append-only record — 3 authenticated rows before, 0 after.
    ... The wipe reads as a cold appliance (VerifyRecord=<nil>) ... (24PROV-P2).
FAIL	superconductor/gates/provision-reopen	4.743s
```

`go vet -tags gate` clean; package compiles under both `gate` and `gate livegate` (no collision with the
livegate-tagged `g_reopen_store_sealed_test.go`).

## Why gates a–d missed this, and why adding e/f is legitimate (not gate-shaping)

`docs/03` §4: gates freeze once the unit's code exists; adding one at acceptance is legitimate **only when
the acceptance itself exposed a hole in the protocol.** An out-of-loop prover pass did exactly that. Both
defects live in a seam none of `G-REOPEN-a..d` observes:

- a–d observe the **corpus** (`/v1/library`, at-rest CORPUS-plaintext scan) — never the **record**, a
  different store co-resident in the same sqlite file. So a reopen that overwrites the whole working DB
  drops the record + anchor and it is invisible to every frozen gate. `just tripwire` stayed GREEN over
  the live deletion path (L2.2 tripwires test raw-conn UPDATE/DELETE, not whole-DB-file replacement).
- a–d observe only the **happy** reopen; there is a `G-REOPEN-b` byte-intact assertion for the loadout
  REFRESH but none for the store INGEST **failure** window.

The new gates observe the EFFECT at exactly those blind spots (the record itself; the served store after a
forced failure), anchored to `docs/00` §3, not shaped to the implementation.

## The builder's `## HOLES` — resolved

The builder (`REPORT-Q2.md`) flagged five holes. Disposition:

1. **"A corpus reopen presents an EMPTY record after the swap … Reviewer: is preserving the pre-reopen
   record in scope for Q2? … I did not invent a record-carry path."** — **RESOLVED: yes, in scope, and now
   gated (`G-REOPEN-e`).** The builder was **right** to flag it and right to refuse to invent a record-carry
   path rather than guess — that judgement is exactly what this hole channel is for. Per `docs/00` §3 the
   append-only record is sealed *beside* the corpus as a first-class store ("one workspace, one key, one
   zeroize"); a corpus swap that erases "what the system has done" defeats the §3 truth-telling property,
   and the prover measured it reading as `wiped==cold` (the very case 24REC-P2's anchor was built to
   defeat). The gate's answer to the builder's question: **preserve the record across the swap, or refuse
   the reopen when the record is non-empty.** The builder correctly noted this affects BOTH the sealed
   (`ReopenCorpus`) and unsealed (`Open`) paths; `G-REOPEN-e` gates the sealed path in-package, and the
   CONTRACT change log records that the same fix must land on the unsealed wiring (`cmd/scd/main.go`),
   verified at acceptance.
2. **"In-flight read racing a store reopen may error (sealed only)."** — **DEFERRED (distinct from
   `G-REOPEN-f`).** This is the concurrency edge the CONTRACT already deferred to mutant, not a timing race
   in the gate. `24PROV-P3` / `G-REOPEN-f` is a *different* and stronger defect: not a race, but a
   *deterministic* fail-NOT-closed — a **failed** reopen leaves the served store broken with no concurrency
   involved. Gated. The in-flight race remains the honest edge of "atomic," acceptable for a single-operator
   online provisioning step.
3. **Boot does not pre-load `s.loadout` from `-loadout-file`.** — Deferred, out of Q2 scope; `G-REOPEN-a`
   deliberately does not depend on it. No change.
4. **Unsealed reopen leaks the prior (empty boot) store handle until exit.** — Bounded, out of scope; not a
   truth/availability defect. No new gate. (Note: the record-preservation fix for the unsealed path in
   HOLE #1 will touch this wiring — the builder should keep the leak bounded when it does.)
5. **The verbs engine's boot `corpus` snapshot does not update on reopen.** — Pre-existing documented
   limitation; the live `queryAwareRetrieve` closure reads `s.store.Load()`, which `/v1/library` observes.
   Out of Q2 scope. No change.

## Other OPEN·REVIEWER rows — accounted for, not silently skipped

- **`24TRIP-P2`** (prover pass 14) — **already worked, awaiting Dave's `Status`.** `TestA04`/`TestA05` are
  in the `just tripwire` `-run` subset (`justfile:76`), the fix landed at `aa83e9d`, and prover pass 15
  (`8cdee48`) re-proved the teeth. The row is `OPEN` only because Status is Dave's. Not reviewer work to
  redo.
- **`24REDACT-P2`** (prover pass 13) — **genuinely unworked; the next reviewer frontier.** No guard-output
  gate inspects `token` SSE payloads (confirmed: no payload/content match in `gates/guard-output/`), so the
  provisional-token-pre-stream leak is still ungated. Its fix property (block must cover the token channel;
  the wire gate must assert no `token` event carries the blocked content on a fixture where the token IS the
  blocked text) is a substantial, distinct piece of work in `cmd/scd/verbs.go`'s stream path — it deserves
  its own focused pass rather than a rushed second gate here. Flagged so the loop picks it up next.

## My own errors, named

- **I gated Q2 first (`c201ec0`) and gates `a–d` missed both of these defects.** They observe the corpus
  and the happy path; neither reaches the record or the failure window. The out-of-loop prover, not my
  gates, caught them. `G-REOPEN-e`/`-f` are the correction, but the record-seam blind spot was mine — the
  same "observe a proxy, not the effect" failure `docs/06` §0 names: `G-REOPEN-c` reads `/v1/library`
  (corpus) as the reopen's effect and never asked "what does the reopen do to the *other* store in the same
  file?"
