# REVIEW r193 — gate R3-1's wire half (`gates/worthalook-resolve`); R3-2 dispositioned as a LIVE-only hole

**Lane:** reviewer, under the standing build-autonomy delegation (`ops/conductor/ADDENDUM.md`).
**Scope selection:** the L5.7-shell pin (`ADDENDUM.md` §4, reaffirmed 2026-09-22) — R3-1 and R3-2 are the
operator's newest LIVE findings and are ordered first within the pin. Between the two, R3-1 before R3-2 per
the pin's own explicit ordering note in `OPEN-FINDINGS.md`. `H-L57-1`/`H-L57-2` are unchanged this pass:
`H-L57-1` is still parked on the operator applying `ops/conductor/prepared-diffs/D-15-docs07-l57-minimal-
fields.md` (D-15), `H-L57-2` is already accepted (`REVIEW-r188`). Neither had unblocked reviewer work this
round beyond what R3-1/R3-2 themselves cover.

## What I found, entering this pass

`TODO-L5.7-shell.md` ROUND 3 (R3-1, R3-2) is entirely unticked — no builder work has started on either
finding. `gates/L5.7` and `gates/worthalook` are both ACCEPTED and FROZEN. So this is phase C/§4 (gate the
next unit), not an acceptance pass: I authored gates FIRST, without reading any implementation of either
finding (none exists).

## R3-1 — gated: `gates/worthalook-resolve/`

R3-1 is two parts. Per the precedent `H-L57-2` set (a new operator-filed finding on the already-accepted
L5.7 unit gets its OWN gate directory rather than reopening `gates/L5.7`'s frozen CONTRACT), I did the same:

- **New unit `gates/worthalook-resolve/CONTRACT.md`** — frozen against `OPEN-FINDINGS.md` R3-1 and
  `docs/design/L5.7-unified-shell.md`'s P6, without reading `cmd/scd/worthalook.go`'s eventual fix. Names
  the property (a worth-a-look row resolves to a real, openable document when its record has a surviving
  citation; never fabricates one when it does not), and explicitly notes compatibility with the frozen
  `gates/L5.7` G-L57-d (adding `doc_id` to a WAL row does not redden it; adding `chunk_id` would, and the
  CONTRACT says so up front so the builder doesn't reach for the wrong fix).
- **`g_walr_resolve_test.go`, `//go:build livegate`** — G-WALR-a (a grounded, cited answer's WAL row
  resolves in `/v1/library`) and G-WALR-b (an ungrounded answer's WAL row carries no `doc_id` — the
  anti-fabrication half; a resolver that always hands back some real document's id would pass G-WALR-a and
  fail here). Same tier and harness shape as `gates/L5.7`'s own ask-seam gates, for the identical reason:
  this needs a real grounded (and a real ungrounded) record entry, not a fixture blob.
- **RUN, in the foreground, against the real stack** (real Ollama, `gpt-oss:20b`, the committed
  `gates/L1.3/fixtures/grounding-corpus`), before any fix exists: **G-WALR-a is genuinely RED** — confirms
  the wire gap is real, not a paper finding (`/v1/worthalook`'s row for the grounded answer carries no
  `doc_id`). **G-WALR-b passes**, honestly vacuously — no `doc_id` field exists at all yet, so "never
  fabricated" trivially holds; it stays in the exam as the tripwire against the wrong fix. This is the same
  shape `gates/L5.7`'s own CONTRACT records at its authoring time (four gates green because the floor was
  already solid, one gate — G-L57-e — red because it wasn't): most of the assertion surface here happened
  to already be honest by default, and the one gate that could tell the difference is the one that's red.
- **R3-1(b)** (the UI navigation half — open Library filtered/scrolled to the resolved document, never
  `open(doc: "")`) is pure SwiftUI, named a LIVE hole in the new CONTRACT, same reasoning as `gates/L5.7`
  §0/H-L57-0. Not gated; not fakeable with a source-text regex.
- `mutants/` is correctly empty (nothing exists yet to mutate); the CONTRACT names the mutants the
  acceptance pass owes (fabricated-doc-id, stale-doc-id, merged-shape/chunk_id — the last one explicitly
  cross-referenced to the frozen `gates/L5.7` G-L57-d rather than duplicated).

### A harness thing I found while running this, worth recording plainly

My first two attempts at G-WALR-a assumed "the record has exactly one entry after one ask" (mirroring how
`gates/worthalook`'s own G-WAL-b test reasons about an empty record). That assumption is **wrong** on this
harness: `scripts/run.sh` step 7b — the honoured-`SC_LOADOUT` serve probe — sends its own real `/v1/ask`
(`"serve-probe: confirm this box can serve its loadout"`) against the same fresh store before either test
body runs, landing its own ungrounded record entry every time. My first run's row count was 2, not 1, and I
initially had to debug it with a disposable probe test (dumped raw JSON, then deleted — `git status --short`
confirms no trace survives) rather than assume the harness matched my expectation. Fixed by identifying "the
row under test" by `class` (measured is unique to a real cited answer) instead of by row count, which also
turned G-WALR-b into a stronger gate for free (it now checks the invariant across two independent ungrounded
entries — the serve probe's and its own — not one).

## R3-2 — no gate authored; dispositioned as fully LIVE

R3-2's ROUND-3 scope (session persistence: lift Ask's `question`/result state above `Shell.content`'s
`case .ask: AskView()` so it survives a tab switch) is pure SwiftUI state-lifting with **no backend or wire
surface at all** — there is nothing for a Go exam to observe, and this repo's own standing rule forbids
faking that with a source-text regex or an `osascript`/`screencapture` UI probe. This is the same shape
`gates/L5.7/CONTRACT.md` §0/H-L57-0 already named for P1/P4/P10/P11's client halves: a LIVE obligation,
proven on the real device, not by `just gates`. I did not author a `gates/` unit for it — there is nothing
in it a unit could own. Recorded this plainly in `OPEN-FINDINGS.md`'s R3-2 row rather than silently skipping
it, so the next pass (or the operator) doesn't wonder why no gate exists. R3-2's other layer (the
conversation-thread view) is the client half of the already-queued L3.7 and stays tracked there, not
duplicated into this row.

## `OPEN-FINDINGS.md`

Appended reviewer notes to the R3-1 and R3-2 rows in place (both stay `Status: OPEN` — neither finding is
closed; R3-1's wire half has a red gate, not a green fix, and R3-2 has no fix at all yet). Line count
unchanged (334 before and after); `sh scripts/citations.sh --check` → `violations=0`;
`sh scripts/lineage.sh --check` → `violations=0`; `TestG09` passes.

## What I was right and wrong about, named

- **Wrong, corrected before this landed:** my first-draft row-selection logic in G-WALR-a/b (exactly-one-row
  assumption). Caught by actually running the gate rather than trusting that it would behave the way
  `gates/worthalook`'s existing test does — the method's own point (§0: "Expect to be wrong. Say so.").
- **Right, and worth restating because it's easy to skip under time pressure:** authoring the gate
  livegate-tier and actually running it against the real stack (not just checking it compiles) is what
  caught both the row-count bug and produced a genuine, measured RED rather than an assumed one. A gate that
  only compiles proves nothing about `/v1/worthalook`'s current shape.

## Next

Builder: green G-WALR-a (add `doc_id` to `walRow`, resolved from the record's surviving citation against
the same store `/v1/library` reads from — the resolution machinery `cmd/scd/verbs.go`'s
`citationInfoByChunkID` already does at ask-time is the natural reference, not a mandate) without touching
`chunk_id` on the WAL row (G-L57-d), then R3-1(b) and R3-2(a) as LIVE SwiftUI work, verified by the operator
on the next dogfood pass.
