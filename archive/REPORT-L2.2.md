# REPORT — L2.2 · The two stores · 2026-07-17

**Built at:** `a29fad7`. **Toolchain:** Go 1.26.4, `modernc.org/sqlite` v1.54.0 (pure Go, no CGo).
**This report is not evidence** (docs/03 §4) — it is the builder's account and its `## HOLES`. The
reviewer's mutant pass is what makes green sufficient. **I cannot declare L2.2 done.**

## What I built

`services/knowledge/store.go` — the two stores in one file, implemented to `gates/L2.2/CONTRACT.md`
(written without reading this code) and `docs/01 §7.0`:

- **`Open(path)`** — opens/creates the one SQLite file (WAL). Initialises the schema idempotently
  (record + corpus + FTS5 + the append-only triggers). Writes no content: an empty store is the
  honest cold state (corpus unprovisioned, record empty).
- **`Append(ctx, e)`** — validates via `envelope.Validate()`, refuses anything invalid, then appends
  the **whole envelope as one verbatim JSON blob** alongside indexed generic columns
  (id / time / kind / class) used only for windowing.
- **`Query(ctx, q)`** — bounded, time-windowed, kind-filtered, most-recent-first, cursor-paginated.
  Reconstructs each envelope from its blob.
- **`Retrieve(ctx, q)`** — bounded read of the corpus (FTS5/BM25 when `Text` is set, else a bounded
  scan). Never returns a chunk with empty provenance.
- Types/consts exactly per contract: `Store`, `Query`, `RetrieveQuery`, `Chunk`, `MaxLimit = 1000`.

### The distinction is enforced structurally, not by convention

- **Record is append-only, two independent lines.** (1) There is no `Update/Delete/Set/Remove/…`
  method — the gate's static half (G2.2a). (2) SQLite `BEFORE UPDATE`/`BEFORE DELETE` triggers
  `RAISE(ABORT)` on the record table, so even hand-written SQL against the file is refused. Proven by
  my own `TestRecordAppendOnlyAtStorageLayer` (a raw `UPDATE`/`DELETE` both error, row unchanged).
- **Corpus is read-only at runtime.** `Store` has no method that inserts a corpus row (G2.2b). `Open`
  creates the corpus *schema* (idempotent) so a not-yet-provisioned store reads empty; it never writes
  corpus *content*. Ingestion (L2.4, Python) writes the file at provisioning. If the serving process
  has no door, generated sandbox code cannot reach one (docs/01 §8).
- **Domain is carried by never being touched.** The store persists the whole envelope opaquely, so
  `Domain` rides inside the blob intact and no core/L0–L3 code names it (L2.1 G2.1a; round-trip G2.1f).

## The gates' state — exact commands

```
$ go test -tags gate ./gates/L2.2/
ok  	superconductor/gates/L2.2

$ go test -tags gate -v ./gates/L2.2/     # per-test
--- PASS: TestG22a_RecordIsAppendOnly
--- PASS: TestG22b_NoCorpusWritePathAtRuntime
--- PASS: TestG22c_QueriesAreBounded
--- PASS: TestG22d_AppendRefusesInvalid
--- SKIP: TestG22e_NoChunkWithoutProvenance      # no ingestion + no fixture — see HOLE 2
--- PASS: TestG22f_OneFile

$ go test -tags gate ./gates/L2.1/   # regression: the cross-unit Domain seam
ok   (7/7 — G2.1a/G2.1f green after the whole-envelope-blob fix)

$ go test -tags gate ./gates/D0/     # regression
ok

$ go vet ./...            # clean
$ golangci-lint run ./services/knowledge/   # 0 issues
$ go test ./services/knowledge/   # builder's own tests (decide nothing) — ok
```

**5 of 6 L2.2 gates green; G2.2e SKIPs.** Per docs/02, a unit is done only when its gates are green —
**a gate that only skips is not green**, so by the definition of done L2.2 is **not yet done**, and I
am not claiming it is. The store *enforces* the G2.2e property (SQL `provenance <> ''` + Go re-check,
proven by my own `TestRetrieveDropsEmptyProvenance`); what is missing is the field-real path the gate
insists on. See HOLE 2.

## `## HOLES` — the highest-value output

**1. `sqlite-vec` and the retrieval funnel are L2.5, but the contract/§7.0 name `sqlite-vec` under
L2.2.** L2.2's gate exercises *store* properties (append-only, bounded, one-file, provenance,
validate); **none exercise vector search, RRF, or rerank**, and the embeddings they'd need come from
ingestion (L2.4), which does not exist. So I built the store with a pure-Go driver that has FTS5 (BM25)
and R-Tree but no vec extension, and `Retrieve` does a bounded FTS5/text read — not the
dense + BM25 → RRF → cross-encoder rerank → 3–5 funnel, which is L2.5 (docs/01 §7, docs/02 L2.5).
**Reason recorded (docs/03 §5, "deferrals name their revival condition"):** the vec index + funnel
belong to L2.5, where a gate can exercise them against real embeddings; adding a CGo vec extension now
would be surface with no gate behind it — a seam with no producer. **Revival: L2.5, or a reviewer gate
that requires the vec index to land structurally at L2.2.** Flagging because the contract's "one file:
sqlite-vec + FTS5 + R-Tree" could be read as requiring the vec table at Open time. I chose the reading
where the store owns storage and L2.5 owns the funnel; if that split is wrong, it is a one-line schema
addition, but the *search* is L2.5's regardless.

**2. G2.2e is UNRUNNABLE this round — it SKIPs, and L2.2 cannot be *done* until it can run.**
`helpers_test.go:seeded()` runs the real ingestion program (`uv run python -m ingestion --source
gates/L2.2/fixtures/corpus`) — the field-real requirement (docs/03 §5: "the input comes from the real
producer; a test that injects the missing piece is not a gate"). Neither exists: **ingestion is L2.4,
unbuilt**, and the **fixture is marked "reviewer to supply" (`helpers_test.go:65`)**. So the gate
correctly `t.Skipf`s rather than faking its input. The store enforces the property regardless, but a
skip is not a green. **This is a genuine ordering tension in the deliverables:** L2.2's provenance gate
is field-real against L2.4's producer, so L2.2 has a done-criterion (a green G2.2e) it *cannot satisfy*
until L2.4 lands and the reviewer supplies the fixture. Options I can see, for the reviewer to weigh:
(a) accept L2.2's store on the five runnable gates + the enforced-but-skipped G2.2e, and let G2.2e's
green + recorded-red-mutant close retroactively when L2.4 lands; or (b) treat G2.2e as belonging to
L2.4's acceptance. I did **not** route around it (e.g. by making `seeded` inject chunks) — that would
convert a field-real gate into a fake one, the exact anti-pattern docs/03 names. Parked and logged.

**3. `/v1/status` "exercised" (done-criterion 3) has no L2.2 subject yet.** The done definition wants
`/v1/status` to report the capability `exercised`. The store is a *service*, not a registered
`capability` in `core/capability`'s sense (those are the L1 router verbs: reason/code/embed/…), and it
is not yet wired into a running process (the topology's `knowledge` unix-socket process — docs/05 §4 —
is not built; that is integration, ungated at L2.2). **L2.1 was accepted DONE without a `/v1/status`
entry** (the Envelope is a data type), so the precedent is that pure data/store units carry no status
subject and that is the honest absence — I did **not** register a fake `knowledge` capability with no
real invocation (a stub/lie). Flagging so the reviewer can confirm criterion 3 is N/A for L2.2 as it
was for L2.1, rather than an omission.

**4. Cursor pagination is implemented but ungated.** `Query.Cursor` is an opaque `seq` boundary
(rows with `seq <` the cursor). It is real (my own `TestQueryWindowedAndOrdered` exercises windowing;
cursor itself is covered only by construction) but no L2.2 gate observes it. Noting it exists so it is
not mistaken for a stub — it is a working bounded-pagination primitive, minimal because nothing above
consumes it yet.

## Gate/contract items I think are worth the reviewer's eye

- **None I believe are *wrong*.** G2.1a (the L2.1 cross-unit gate) firing on my first draft was the
  gate working correctly — it pushed the store from field-by-field decomposition (which named `Domain`)
  to whole-envelope carriage (which cannot). That is the seam doing its job across units.
- **One observation on G2.2e's field-real design (not a defect):** binding L2.2's done-ness to L2.4's
  producer + a reviewer fixture is deliberate and correct in spirit (field-real over injected), but it
  means L2.2 has a done-criterion outside its own build. HOLE 2 lays out the ordering choice; I flag it
  as a *sequencing* question for the reviewer, not a gate error.

## Next

Per REVIEW-L2.1-accept: building L2.2 puts the ball in the reviewer's **phase A** — read
`services/knowledge/store.go`, write mutants under `gates/L2.2/mutants/`, run the sanctioned
`--apply-all` pass. The mutants for the five runnable gates (a/b/c/d/f) can be written now; **G2.2e's
mutant is blocked on the same L2.4 + fixture** that blocks its green (HOLE 2).
