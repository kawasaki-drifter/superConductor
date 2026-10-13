# REVIEW r272 — gate `L3.7`, thread memory ("thread, not chat")

## Orientation

Per the operator's 2026-10-12 pin ("pin L3.7" — the next product unit, worked ahead of
`BUILD-QUEUE.md` `Q-L3.6`'s own queue position) and `KEEP THE BUILDER FED` (the standing rule that a
reviewer round finishing one unit's acceptance goes on to gate the NEXT pinned unit rather than stopping),
this continues the same session as `REVIEW-r271` (G-CLD CLD-3 acceptance, `24GROUND-P52` closed). The
builder's own round-4 report (`REPORT-20261012-round4-builder.md`) confirmed `gates/L3.7/` did not exist
and nothing was blocking it except the gate itself.

## What I did

**Read `docs/design/L3.7-thread.md`, `docs/02-DELIVERABLES.md` L3.7, and `BUILD-QUEUE.md` Q-L3.7 first.**
Confirmed directly, before writing anything, that no thread implementation exists anywhere: `grep -rn
"thread" cmd/scd/*.go api/envelope/*.go services/*/*.go` (excluding tests) returns nothing; `/v1/ask`'s
request struct is `{Question, Voice}` only (`cmd/scd/verbs.go:313-316`); no envelope anywhere sets
`Domain["thread"]`/`Domain["parent"]` (`Domain` round-trips, per `gates/L2.1`'s own ACCEPTED G2.1f, but no
caller anywhere writes into it); `Envelope.Links` is likewise wired and completely unused. That absence is
`docs/03-METHOD.md`'s own correct starting state.

**Surveyed the surfaces this unit plugs into** (streamAnswer's drafting pipeline, `services/
knowledge.Store`'s `Append`/`Query`/`Query` struct, `/v1/transparency`'s existing record-read surface,
`classifyAskKind`'s dispatch seam, `gates/ask-dispatch`'s own harness idiom, and `gates/L2.1`'s own
`coreDirs` scan — which is what settled §0's own placement decision: `Domain` reads/writes for this unit
belong in `cmd/scd`, NOT `services/` or `api/`, because `gates/L2.1`'s ACCEPTED G2.1a mechanically forbids
any package under `coreDirs` (`core`, `services`, `api`) from reading inside `Domain` at all) before
writing the CONTRACT — this is reading EARLIER, already-ACCEPTED units' code, which the reviewer protocol
permits; nothing about `L3.7`'s own implementation exists to read.

**Authored `gates/L3.7/CONTRACT.md`**: §0 scope + three frozen mechanism exceptions (the `Domain`
placement forced by `gates/L2.1`'s own frozen gate; the never-read-prior-`Body` invariant, named directly
so a gate that only measures the symptom (T2) is backed by a stated rule; a fixed finite context cap).
§1 freezes T1-T8 as a gate table, each with its OBSERVABLE assertion, no mechanism named. §2 freezes what
new fixture content `cmd/scd/verbs_gate.go` needs (an Ajax-phases sentence APPENDED to the EXISTING
`fixture-known-2` chunk — never a sixth chunk, per that file's own standing warning at
`verbs_gate.go:106-115` that a sixth chunk makes `fixtureRetrieve` selective and would regress four other
ACCEPTED units' fixed fixtures; a `leakprobe` bait/echo keyword) and names the regression re-run this
requires at acceptance (`gates/ask-dispatch`, `gates/verbs-substance`, `gates/compute`,
`gates/grounding-frame-class` G-FRC-w, and a fresh tree search for any other daemon-boot gate — not a
list frozen here that could go stale). §3 freezes the exact fixture strings verbatim. §5 names six owed
mutants, including the correction (below) that T6 is deliberately insensitive to mutant 1.

**Authored two gate test files**, `gates/L3.7/g_l37_wire_test.go` (T1, T2, T3, T4, T7, T8 — boots the
fixture binary exactly as `gates/ask-dispatch` does, clean clone + `just run` + `SCD_BUILD_TAGS=gate`) and
`gates/L3.7/g_l37_store_test.go` (T5, T6 — `services/knowledge` package level, same idiom as
`store_test.go`/`gates/zeroize-staging`).

**Staged `ops/conductor/prepared-diffs/L3.7-docs07-thread-field.md`** for the wire shape (`thread` on the
request, `thread` on the response) rather than editing `docs/07-APP-API.md` directly, per that doc's own
header rule and the same `D-15`/`R3-4` channel.

## Verified RED (and GREEN), by actually running it — not by reading the code

```
CGO_ENABLED=1 go vet -tags gate ./gates/L3.7/...                               → clean, both files compile
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T5 ./gates/L3.7/...   → PASS (T5a, T5b)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T6 ./gates/L3.7/...   → PASS
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37Thread ./gates/L3.7/... (clean clone, `just run`)
  → FAIL, all 7 subtests, 6.0s
```

T5/T6 are genuinely GREEN at authoring — the same shape `gates/ask-dispatch`'s own G-DISP-c/d/e already
established (a floor the unit inherits, not evidence of partial work): they measure a GENERIC mechanism
(`Domain` round-tripping through `Store`, a parent-chain walking to its root, the store having no
survival path outside its own file) that is already true independent of any thread-specific product code.
T1-T4/T7/T8 are RED, confirmed by booting the real fixture binary, each failing for the specific reason
CONTRACT.md §1's own "RUN at authoring" block now records verbatim (most at HARNESS SETUP — the fixture
content doesn't exist yet — rather than at their own real assertion; T8's CONTROL arm genuinely passes
today via `gates/ask-dispatch`'s own floor, so T8 fails on its real assertion specifically).

## My own errors, found and corrected before this review closed

1. **I first wrote §1's "RUN at authoring" block from reasoning, not measurement**, predicting T5 would
   be RED. Running it showed T5 (and, once I added it, T6) are GREEN — I had conflated "no thread-specific
   code exists" with "nothing this gate touches exists," which is false for a property that's really
   about a GENERIC, already-accepted mechanism. Caught before committing anything, by actually running
   `go test`, per `docs/03-METHOD.md`'s own rule that a reviewer's word is not the pass.
2. **I had not written a dedicated T6 test at all** — my first draft of the store-level test file only
   had T5's admit/destroy pair, and I was about to let T5a's own round-trip stand in for T6 as well. T6
   (audit reconstructability, a 3+ turn walk to root) is a DISTINCT property from T5 (survives/dies with
   the store) even though both are cheap to measure at the same package level; I added
   `TestL37T6_WalkThreadToRootFromRecordAlone` as its own test rather than letting one test quietly cover
   two named properties.
3. **My own first draft of §5 mutant item 1 claimed T6 would go RED under a mutant that deletes the
   record-side `Domain` write** — wrong, because T6's own gate deliberately bypasses the product's
   drafting/write path (constructing its fixture via `Store.Append` directly) to isolate "can the record
   reconstruct a chain" from "does the product populate it correctly." Corrected in §5 item 1, naming the
   mistake rather than silently fixing it, per `docs/03-METHOD.md`'s "never weaken a gate... fix it and
   record why."
4. **My own first test code decoded `citations` as `[]string`** — the real wire shape is an array of
   objects (`{chunk_id, doc_id, store}`, confirmed via `cmd/scd/verbs.go`'s `wireCitation`). Caught
   immediately by the JSON unmarshal error on the very first boot, not by inspection.
5. **My own first test relied on an `id` field on the `/v1/ask` terminal response** that does not exist
   (`wireAnswer`, `cmd/scd/verbs.go:178-192`, carries no `id`) — rewritten to correlate envelopes by
   DIFFING two `/v1/transparency` snapshots instead, which also keeps the frozen wire addition to exactly
   the two fields (`thread` on request and response) the prepared diff names, rather than silently adding
   a THIRD field this CONTRACT never froze.

## What the builder was right about, elsewhere, that this unit leans on

`gates/L2.1`'s own `coreDirs`/G2.1a (REVIEW history predates this session) is why this CONTRACT did not
need to amend an ACCEPTED unit's frozen `Envelope` struct at all — `cmd/scd` sitting outside that scanned
set is exactly the escape valve a product-level, non-core feature like thread memory needs, and it was
already there, unused, waiting.

## Next

Reviewer-lane: this unit is now gate-first per `docs/03-METHOD.md` §3; builder picks it up. Per `KEEP THE
BUILDER FED`, if this round has time left, the next reviewer step is checking whether the grounding
over-refusal stream (`24GROUND-P53`/`P54`, both filed this session by the operator/prover) has anything
immediately actionable before `L3.7`'s builder work lands — per the pin, that stream still keeps its place
ahead of `L3.7` for ACCEPTANCE purposes, but `L3.7` itself is gated and ready either way.
