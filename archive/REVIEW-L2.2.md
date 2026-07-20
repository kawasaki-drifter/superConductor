# REVIEW — L2.2 · the two stores · PHASE A: acceptance (the mutant pass) · 2026-07-17

**Reviewed at:** `38ac48b`. **Toolchain:** Go 1.26.4 — every claim below is a command that ran, not a reading.
**Phase:** A. L2.2's gates were frozen and green (5/6; G2.2e SKIPs), and `gates/L2.2/mutants/` was empty, so
the discipline permits me to read `services/knowledge/store.go` for the first time — the gates cannot learn
from it now, because they already exist and passed. I read it only to write mutants against it.

**This report is not evidence.** The `--apply-all` transcript below is. My word that a gate bites is worth
nothing; the recorded red is the whole point.

---

## What I did — mutants written, `--apply-all` verbatim

I added **no gates and changed none** (they are frozen — §5). I wrote **8 mutants** under
`gates/L2.2/mutants/`, one or more per runnable gate, each a defect a real person could ship:

| Mutant | Deletes the thing the gate guards | Gate that must go RED |
|---|---|---|
| `g22a-add-delete-method` | adds `DeleteEnvelope` — a door on the append-only record (docs/04, "a diary") | `TestG22a` |
| `g22b-add-corpus-write` | adds `AddChunk` — a runtime corpus write path (docs/01 §8, the injection vector) | `TestG22b` |
| `g22c-limit-unbounded` | neuters `Limit > 0` — the /picture-with-no-cap regression | `TestG22c` |
| `g22c-cap-bypass` | neuters the `> MaxLimit` cap — the cap becomes advisory | `TestG22c` |
| `g22c-topk-unbounded` | neuters `TopK > 0` on Retrieve | `TestG22c` |
| `g22c-add-queryall` | adds `QueryAll` — the unbounded variant the static half forbids | `TestG22c` |
| `g22d-skip-validate` | removes `envelope.Validate()` in Append — the zero-value envelope is accepted | `TestG22d` |
| `g22f-second-file` | Open materialises `<path>.vec` — a SECOND storage engine (REPORT HOLE 1, made real) | `TestG22f` |

Each script verifies its own application against **code** and exits non-zero if the mutation did not take, so
a mutant that mutates nothing (docs/04 #3) fails loudly rather than reporting a false RED.

```
$ sh scripts/mutants.sh --apply-all gates/L2.2
  g22a-add-delete-method.sh: RED  (gate TestG22a_RecordIsAppendOnly caught it)
  g22b-add-corpus-write.sh:  RED  (gate TestG22b_NoCorpusWritePathAtRuntime caught it)
  g22c-add-queryall.sh:      RED  (gate TestG22c_QueriesAreBounded caught it)
  g22c-cap-bypass.sh:        RED  (gate TestG22c_QueriesAreBounded caught it)
  g22c-limit-unbounded.sh:   RED  (gate TestG22c_QueriesAreBounded caught it)
  g22c-topk-unbounded.sh:    RED  (gate TestG22c_QueriesAreBounded caught it)
  g22d-skip-validate.sh:     RED  (gate TestG22d_AppendRefusesInvalid caught it)
  g22f-second-file.sh:       RED  (gate TestG22f_OneFile caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

**I checked the reds are for the RIGHT reason** — a caught behaviour, not an incidental compile break (a build
failure reds every pattern and would falsely certify any gate). The two behavioural mutants both `go build`
clean and fail on their own assertion:

```
$ (apply g22c-limit-unbounded) && go build ./services/knowledge/   # BUILD OK
  g22_stores_test.go:56: G2.2c FAILED: Query accepted Limit: 0.
$ (apply g22f-second-file) && go build ./services/knowledge/       # BUILD OK
  g22_stores_test.go:124: G2.2f FAILED: the store created files beyond the one: [store.db.vec].
```

Working tree restored clean after the pass (`git diff --quiet services/knowledge/store.go`). Baseline still
green: `go test -tags gate ./gates/L2.2/` → ok. Regressions green: `./gates/L2.1/` ok, `./gates/D0/` ok.

**Acceptance status:** **5 of 6 L2.2 gates are green with a recorded RED mutant — the store is accepted on
those five. L2.2 is NOT `done`**, because G2.2e neither runs green nor has a mutant (it SKIPs). Per docs/02,
done = every gate green; a skip is not green. G2.2e's doneness is deferred to L2.4 — see HOLE 2 below, which I
am resolving as a deferral with a named revival condition, not waving through.

## The builder's `## HOLES` — each resolved or deferred

**HOLE 1 — sqlite-vec + the retrieval funnel are L2.5, not L2.2. RESOLVED, builder's reading accepted.**
I own the L2.2 gates, and I confirm mechanically: **none of the six exercises vector search, RRF, or rerank.**
G2.2f (one file) is satisfied by FTS5 + R-Tree in the single file; it does not require a `vec` table at `Open`.
The contract line "sqlite-vec + FTS5 + R-Tree in a single file" states the *appliance/one-file* principle, not
a requirement that the vector index exist before its producer (embeddings from L2.4) or its consumer (the L2.5
funnel) do. The builder was **right** not to add a CGo vec extension with no gate behind it — that is surface
with no producer, "a seam with no producer," precisely the shape docs/03 forbids. **Revival condition on
record:** L2.5's gate requires the vec index to land structurally and exercises the dense+BM25→RRF→rerank→3–5
funnel against real embeddings. If that split is wrong it is a one-line schema addition; the *search* is L2.5's
regardless. No change to L2.2.

**HOLE 2 — G2.2e is UNRUNNABLE this round. DEFERRED to L2.4 acceptance, with a named revival condition. The
gate stays FROZEN and I did not weaken it.** G2.2e is field-real by design: `helpers_test.go:seeded()` runs the
real ingestion program (`uv run python -m ingestion`) against a fixture. Neither exists — ingestion is L2.4
(unbuilt) and the fixture is mine to supply. The builder made the gate `t.Skipf` rather than reach into the
store and inject chunks. **This was the correct call and I am crediting it explicitly (see below):** injecting
the chunks would convert a field-real gate into a fake one — "a gate whose input the gate itself manufactured
is not a gate" (docs/03 §5), the exact antipattern. I considered the builder's two options and chose neither
cleanly-(a) nor -(b) but the honest hybrid:

- G2.2e **remains an L2.2 gate**, frozen. It is not reassigned to L2.4.
- L2.2's **store** is accepted now on the five runnable gates + their eight RED mutants. L2.2 is **not `done`**
  until G2.2e can run green with a recorded RED mutant.
- **Revival condition:** when L2.4 (ingestion) lands, I supply the corpus fixture at
  `gates/L2.2/fixtures/corpus`, run G2.2e green, and write its mutant — delete the `provenance <> ''` SQL
  filter **and** the Go re-check in `Retrieve`, and assert a chunk with empty provenance leaves `Retrieve`
  (→ red). That mutant is on record here as the closing obligation; L2.2 closes retroactively when it goes red.

Why not just accept L2.2 as done? Because that would be saying a thing is done because it looks done — four
green reports were wrong that way. G2.2e is a real done-criterion this unit cannot yet satisfy; I record the
gap rather than paper it. I could **not** write ingestion myself (product code — §6) and must not fake the
input, so this genuinely cannot close this round. It is a real ordering tension in the deliverables, not an
omission by either party.

**HOLE 3 — `/v1/status` "exercised" has no L2.2 subject. RESOLVED: criterion 3 is N/A for L2.2, as it was for
L2.1.** The store is a data/storage unit, not a registered `capability` (those are the L1 router verbs). L2.1
(the Envelope, a data type) was accepted DONE with no `/v1/status` entry — that is the precedent, and it is the
honest one. The builder was **right** not to register a fake `knowledge` capability with no real invocation;
that is a stub, docs/04. Wiring the store into the `knowledge` unix-socket process (docs/05 §4) is integration,
ungated at L2.2. Confirmed N/A.

**HOLE 4 — cursor pagination implemented but ungated. ACKNOWLEDGED; no gate added, by design.** No L2.2 gate
observes `Query.Cursor`, and I am **not** adding one at acceptance. Adding a gate here is legitimate only when
acceptance exposes a protocol hole (§5); an ungated minor primitive with no consumer is not that. It would also
be the disease: gating a property I invent against code I have just read. One observation worth recording:
`Cursor` is an *input* field, but `Query` returns `[]Envelope` and **nothing returns the next cursor to the
caller** — so pagination is not yet usable end-to-end. That is fine for L2.2 (no consumer), but when a consumer
lands (L3/status paging the record), the gate that consumer needs is "the cursor round-trips": page 1's tail
seeds page 2 with no gap and no overlap. Recorded so the half-built primitive is not later mistaken for a
finished one.

## What the builder was right about

- **It refused to fake G2.2e's input.** Making the gate SKIP rather than injecting chunks kept a field-real
  gate field-real. This is the single most important correctness call in the round, and it is exactly the kind
  of thing the builder-channel exists to protect. Credit stated plainly.
- **G2.1a firing on its first draft was the gate working, and the builder fixed it structurally.** It moved
  from field-by-field decomposition (which named `Domain`) to whole-envelope-blob carriage (which cannot). It
  credited the gate rather than fighting it, and I read the store: `Append` marshals the whole envelope and
  `Query` unmarshals it verbatim — Domain rides opaque, as G2.1a/G2.1f demand. The cross-unit seam did its job.
- **It did not register a fake capability (HOLE 3) and did not add an ungated CGo vec surface (HOLE 1).** Both
  are the honest absence over the plausible stub.

## My own errors, named

**The `g22d-skip-validate` mutant's self-check was fooled by a comment — I reproduced docs/04 #5 inside the
acceptance mechanism.** My first draft verified the mutation with `grep -F 'e.Validate()'`. The mutation
applied correctly (the guard block was gone), but line 130's doc comment — `// Append validates via
envelope.Validate() ...` — *contains the substring* `e.Validate()`, so the grep matched the comment and the
script falsely reported "mutation did not apply" and errored out. The mutant was sound; my verification was
not. The irony is exact: the gate's own `scanPkg` **strips comments before matching** (correct), and my mutant
verification **did not** (wrong) — I failed the very "comments are not evidence" rule this phase enforces, in
the tool built to enforce it. Two things caught it, neither my reading: the `--apply-all` run reported the
failure mechanically, and the fix was to check for the guard *statement* (`if err := e.Validate(); err != nil
{` — code, appears once) rather than a substring that lives in prose. Fixed and re-run: all 8 RED. Recorded
because the record is worth more than my dignity, and because "verify against code, not comments" clearly
applies to the reviewer's own scripts, not just the builder's.

## Next

- **L2.2 store accepted on 5/6 gates; L2.2 is not `done`** — G2.2e is deferred with the revival condition
  above. When L2.4 (ingestion) lands, its phase-A acceptance also closes G2.2e: supply the fixture, run it
  green, write the provenance-filter mutant, and L2.2 closes retroactively.
- The next **ungated** unit is already gated (SPINE, `REVIEW-SPINE.md`, phase C last round). Per docs/02 order,
  gating continues **L3 → L0 → L5 → L4** once the current front is accepted. SPINE and the L-track units accept
  per-sub-unit as their implementations land. Nothing to gate this round beyond what exists.
