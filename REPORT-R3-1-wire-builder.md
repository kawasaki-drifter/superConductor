# REPORT — R3-1's wire half (`gates/worthalook-resolve`), builder pass

**Lane:** builder, under the standing build-autonomy delegation. Scope: the L5.7-shell pin
(`ops/conductor/ADDENDUM.md` §4), R3-1's wire half, per `REVIEW-r193-gate-R3-1-worthalook-resolve.md`'s
"Next" — green G-WALR-a without touching `chunk_id` (G-L57-d compatibility).

## What I built

`cmd/scd/worthalook.go`:

- `walRow` gained `DocID string \`json:"doc_id,omitempty"\`` — never `chunk_id` (G-L57-d stays untouched).
- `handleWorthALook` now builds `docIDByChunk` from `st.Retrieve(ctx, knowledge.RetrieveQuery{TopK:
  knowledge.MaxLimit})` — THE SAME live-corpus read `handleLibrary` serves, re-fetched every request, never
  cached and never the ask-time-only `admitted` slice (which is request-scoped and gone by the time
  `/v1/worthalook` is later polled).
- `resolveWorthALookDocID(e envelope.Envelope, docIDByChunk map[string]string) string`: returns `""`
  immediately unless `e.Class == envelope.Measured` AND `e.Kind` is `Answer` or `Report` (Computation has
  no citations, ever — this is the honest-absence branch G-WALR-b measures). For a Measured Answer/Report,
  unmarshals `e.Body` into `[]grounding.Claim` and returns the first citation (in claim/citation order)
  that resolves against `docIDByChunk` — a citation to a chunk no longer in the live corpus is skipped, not
  served stale, which is what the CONTRACT's named "stale-doc-id" mutant targets.

No change to `gates/L5.7`, `gates/worthalook`, or any other frozen contract. No new store method — chunk→doc
resolution reuses `Retrieve`, the same call `handleLibrary` already makes, rather than adding a per-ID
lookup path to `services/knowledge/store.go`.

## Gates — measured, not asserted

```
CGO_ENABLED=1 go build ./...                                                    # clean
CGO_ENABLED=1 go vet -tags livegate ./gates/worthalook-resolve/...              # clean
CGO_ENABLED=1 go test -tags livegate -run TestGWALRa -v ./gates/worthalook-resolve/...   # PASS (27.5s)
CGO_ENABLED=1 go test -tags livegate -run TestGWALRb -v ./gates/worthalook-resolve/...   # PASS (52.3s)
CGO_ENABLED=1 go test -tags gate ./gates/worthalook/...                          # PASS (unrelated frozen unit)
CGO_ENABLED=1 go test -tags livegate -run TestGL57d -v ./gates/L5.7/...          # PASS — no chunk_id regression
sh scripts/citations.sh --check                                                 # violations=0
sh scripts/lineage.sh --check                                                   # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               # PASS
just tripwire                                                                   # deterministic subset GREEN
```

Both gates ran against the real stack (real Ollama, `gpt-oss:20b`, `gates/L1.3/fixtures/grounding-corpus`),
not merely compiled.

`OPEN-FINDINGS.md` R3-1 row: appended a builder note in place (no new line — table row is one physical
line); `wc -l` unchanged at 334 before/after.

`TODO-L5.7-shell.md` ROUND 3: ticked R3-1's Wire checkbox.

## Mutants

Not authored here — `gates/worthalook-resolve/CONTRACT.md` §4 reserves mutant authorship for the reviewer's
acceptance pass (fabricated-doc-id, stale-doc-id, merged-shape/chunk_id). `mutants/` stays empty; this is a
builder pass, not an acceptance.

## HOLES

- **R3-1(b) — UI navigation** (open Library filtered/scrolled to the resolved document; the same treatment
  for citations, which also lack an open action today) is unbuilt. Pure SwiftUI, unobservable by `go test`
  per `gates/L5.7/CONTRACT.md` §0/H-L57-0 precedent — the next builder step, LIVE, verified by the operator.
- **R3-2 (session persistence)** is also unbuilt — pure SwiftUI, no gate exists or is owed. Named next by
  `REVIEW-r193`'s own "Next" line, after R3-1(b).
- Both remain `Status: OPEN` in `OPEN-FINDINGS.md` — this pass closes neither finding, only R3-1's wire
  sub-part.

## Next

R3-1(b) then R3-2(a), both LIVE SwiftUI work in `superConductor/AskView.swift` / `Shell.swift`, per
`REVIEW-r193`'s ordering. `xcodebuild -scheme superConductor -configuration Release` must succeed before
either is called done, and the actual property is only closed by the operator's next dogfood pass.
