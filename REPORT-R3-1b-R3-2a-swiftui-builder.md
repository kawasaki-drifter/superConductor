# REPORT — R3-1(b) UI navigation + R3-2(a) session persistence, builder pass (LIVE SwiftUI)

**Lane:** builder, L5.7-shell pin. Follows `REPORT-R3-1-wire-builder.md`'s wire fix (G-WALR-a/b green) in
the same session, per `REVIEW-r193`'s "Next": R3-1(b) then R3-2(a), both pure SwiftUI, unobservable by
`go test` (`gates/L5.7/CONTRACT.md` §0/H-L57-0 precedent, `gates/worthalook-resolve/CONTRACT.md` §3). No
`gates/` unit exists or is owed for either; acceptance is LIVE, the operator's next dogfood pass.

## R3-1(b) — worth-a-look / citations open the real document, never nowhere

**Root cause, confirmed, was NOT only the missing wire field.** `AskView.swift`'s old `openInLibrary`
called `LibraryIndex.shared.chunk(row.id)?.docID` — but `WorthALookRow.id` is the RECORD's id (the
envelope this row surfaced, `sf.Entry.ID` server-side), never a chunk id. No chunk in the corpus was ever
going to carry a record's id, so this lookup was structurally guaranteed to miss regardless of whether
`doc_id` existed on the wire. Fixed:

- **`ApplianceClient.swift`:** `WorthALookRow` gained `let docID: String?` / `case docID = "doc_id"`,
  decoding the field `handleWorthALook` now serves (`REPORT-R3-1-wire-builder.md`).
- **`AskView.swift`, `WorthALookPanel`:** deleted the old `openInLibrary` (the mis-typed lookup). Each row
  renders a `Button` calling `LibraryNavigation.shared.open(doc:)` ONLY when `row.docID` is present and
  non-empty; otherwise the row renders inert (no tap target) with a visible "no document to open" line.
  Never `open(doc: "")` standing in for "I don't know."
- **`AskView.swift`, `CitationCard`:** same treatment — added a `resolvedDocID` computed property
  (`citation.docID` first, the shared `LibraryIndex` chunk's `docID` second, `nil` if neither resolves);
  wraps the card in a `Button` only when it resolves, else renders the card inert. This is the "citations
  also lack an open action" half of R3-1 the CONTRACT named — citations already had SOME open action
  (added in Round 2), but it still silently degraded to `open(doc: "")` on a miss, same defect shape as
  worth-a-look.
- **What was already correct and untouched:** `LibraryView.swift`'s `pendingDocFilter` consumption
  (`onAppear`, Round 2) — setting `LibraryNavigation.shared.open(doc:)` still switches the rail to Library
  and filters its table down to just that one document. This shell has no separate per-document detail
  pane (Library IS the table), so "the document on screen, selected" is realized as a one-row filtered
  table, not a new surface. I did not build a document-detail view — the finding's own wording ("the
  actual doc to open up") is satisfied by the existing filter mechanism once it receives a REAL doc_id;
  the missing piece was always the resolution, never the navigation plumbing.

## R3-2(a) — Ask state survives a tab switch

- **`Shell.swift`:** added `@StateObject private var askModel = AskModel()`, alongside the existing
  `appliance` state object. `content`'s `case .ask:` now reads `AskView(m: askModel)`.
- **`AskView.swift`:** `AskView` now takes `@ObservedObject var m: AskModel` (a required init parameter)
  instead of owning `@StateObject private var m = AskModel()`.
- **What this does and does not fix:** the rail's `@ViewBuilder switch` still constructs a fresh `AskView`
  VALUE on every visit — SwiftUI view structs are meant to be cheap and re-created; that part was never
  the bug. The bug was the MODEL being re-created with it. Now the model instance is Shell-lived, so
  `question`, `result`, `stage`, `sources`, `worthALook` and `elapsed` all survive a switch to Library/
  System/Provision and back — confirmed by inspection of the data flow (Shell holds the one instance,
  AskView never constructs its own). Scroll position is SwiftUI's own `ScrollView` state, which is part
  of the view identity, not `AskModel` — untested whether it also survives; not named a requirement
  separately from "the question and the answer" in the finding's own wording, and out of scope to add
  bespoke scroll-position tracking not asked for.
- **Explicitly NOT built:** the conversation/thread view (R3-2's second checkbox, L3.7/P13) — multi-turn
  grounding needs a backend `thread` param (the L3.7 verb) that does not exist yet. Session persistence
  alone does not make "what calibre does IT fire" resolve against a prior turn; it only stops the prior
  turn's text from vanishing when you leave and return to Ask.

## Build verification

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
  ... ** BUILD SUCCEEDED **
CGO_ENABLED=1 go build ./...                 # clean (no Go touched by this pass)
sh scripts/citations.sh --check              # violations=0, OPEN-FINDINGS.md line count unchanged (334)
sh scripts/lineage.sh --check                # violations=0
```

I did not launch the built bundle end-to-end (`launchctl`/notarize/install is denied to this lane per
`ops/conductor/ADDENDUM.md` §3) — a real Release compile is the verification available to this lane; the
actual behaviour (tab switch, worth-a-look tap, citation tap) is unverified beyond code inspection until
the operator's next dogfood pass, exactly as `gates/L5.7/CONTRACT.md` §0 requires for any SwiftUI property.

## HOLES

- **Scroll-position persistence** across a tab switch is untested — `AskModel` now holds all published
  state, but `ScrollView`'s own offset is separate SwiftUI view state. If the operator's next LIVE read
  finds the scroll position itself resets (distinct from the question/answer text resetting), that is a
  narrower follow-on finding, not covered by this fix.
- **R3-1's "citation lacks an open action"** wording in the original finding is now stale — citations DID
  already have a tap action (Round 2), the defect was that it silently degraded to unfiltered Library on a
  miss. Recording this in case the reviewer's acceptance pass re-reads the original finding text literally.
- Both `OPEN-FINDINGS.md` rows (R3-1, R3-2) stay `Status: OPEN` — this report does not close either
  finding; only the operator's LIVE observation does, per `TODO-L5.7-shell.md`'s own acceptance section.

## Next

Both findings are now fully built (wire + UI for R3-1; session persistence for R3-2's first layer) and
await the operator's next dogfood pass. R3-2's second layer (the conversation thread, L3.7/P13) is
separately queued and not part of this pass.
