# REPORT — L5.7 unified shell, ROUND 2 (canvas fidelity)

Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed. Picks up
`TODO-L5.7-shell.md`'s ROUND 2 checklist, filed after the operator's LIVE read of `336853a31` found the
round-1 shell "under-featured" against the locked canvas. Round-2 boxes are ticked in
`TODO-L5.7-shell.md` next to each item; this report gives the argument and the exact Swift for each,
plus what I did not build and why.

## What I built

**A — the two unmet spec properties (data already on the wire, nothing drew it):**
- P6 Worth-a-look panel: `WorthALookPanel` (`AskView.swift`) — fetched post-result via the existing
  `ApplianceAPI.worthALook`, rendered as a structurally distinct card type from `CitationCard` (no shared
  fields, no shared view), each row opens its document in Library.
- P5 stage strip: `StageStripView` (`AskView.swift`) — six-stage mono strip lighting teal as
  `AskModel.stage` advances. The "result" stage is a known limit: the strip only sees `stage`, and the
  event stream never emits a literal `"result"` stage name — it stops lit at "guard" while `busy` is
  true, and disappears (replaced by the result view) once `busy` goes false. I did not fake a sixth event;
  the strip is honest about what it can observe.

**B — canvas content the design names, with data available now:**
- Ask: result header ("grounded in N passages · answered in Ns"), citation excerpts (new `LibraryIndex`
  shared cache resolving chunk id → `/v1/library` row, reused by both citation cards and worth-a-look),
  "document · §section" titles, the three-class legend, the worth-a-look provenance note, and the Report
  header's `N lines · M cited · K unknown · 0 unsourced` counts (the `unsourced` count is computed from
  the actual line data, not asserted zero, so a line that is neither UNKNOWN nor cited — a shape L3.4's
  bait-it invariant is supposed to forbid — would show up here rather than being silently assumed away).
- Library: totals row (documents/sections/passages), filter + "Showing N of M", the PROVENANCE column
  (live — `/v1/library` returns it per chunk; the document row uses its first chunk's value), ATTESTATION
  kept as a placeholder (H-L57-1). Zeroize band untouched.
- System: all four cards built; the Loadout table restyled to the design's five named columns
  (Role/Model/Origin/Lineage/Digest) with an honest "roster not yet exposed on the wire" empty state
  instead of a blank area; a new Integrity panel with one genuinely live row (`RecordCheckpointModel`,
  reading `/v1/transparency` for entry count + latest entry) and five labelled placeholders.
- Provision: restyled into three numbered step cards (Loadout/Corpus/Go dark) per the canvas, real
  roster/source/staging-path values where the wire has them, the Go-dark one-way copy now always visible
  above the button rather than only inside the confirmation dialog (the dialog itself is kept as the
  actual confirmation gate — P9 asks for the copy to be visible, not for the confirmation step to be
  removed; that removal instruction belongs to P7 zeroize alone, named explicitly there).

New files: `LibraryIndex.swift` (shared chunk-id → row cache, lazy-loaded once per app run, used by both
Ask's citation cards and the worth-a-look panel) and `LibraryNavigation.swift` (the one piece of
cross-surface state that must outlive the shell's per-surface `@StateObject` teardown: "open this
document in Library" from a citation/worth-a-look tap, posted as a notification `Shell.swift` observes to
flip the rail selection).

## What I did NOT build, and why

- **Envelope id in the result header.** The checklist's B-1 box asks for it "in mono on the right."
  Searched `wireAnswer`/`wireReport`/`wireComputation` and `api/envelope`: no envelope id reaches this
  client-side event at all. Rather than invent one, I omitted it — the same absence-is-honest rule this
  codebase already applies everywhere else (H-L57-1 placeholders). This is a real wire gap, not a
  rendering gap; H-L57-1 (or a fresh finding) would need to add the field before this box can close.
- **"Corpus `<size>` · ingested `<date>`" in the citation metadata line.** Same reason — not on
  `/v1/library`'s chunk rows today. Showing `chunk <id> · store <store>` instead of inventing the other
  two tokens.
- **Tripwire card presented as "live."** The checklist's System box says "Tripwire and Build are live
  now." Build is (`appliance.reachable`); Tripwire is not — I searched every served route in
  `cmd/scd/*.go` and found none that reports tripwire status; `just tripwire`/`scripts/lineage.sh` are
  dev-time checks with no appliance-facing endpoint. I kept Tripwire as a placeholder with an honest note
  ("no live route on the wire") instead of fabricating a value to satisfy the checklist literally. I
  believe the checklist item is factually wrong about what's servable, not that I skipped a step — flagged
  here rather than silently deviating.
- **A separate "Sources list below" under Report results.** The design line names one; I judged the
  per-line citation chips (already full `CitationCard`s, not a bare label) as satisfying the same
  need without a second, redundant enumeration of the same citations. If the operator's LIVE read wants
  a literal separate list, that's a one-paragraph addition, not a structural gap — naming it as a judgment
  call rather than an omission.

## Gates' state (exact commands)

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
                                                                        # ** BUILD SUCCEEDED **
CGO_ENABLED=1 go build ./...                                           # exit 0
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L5.7/...             # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L5/...               # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/worthalook/...       # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/zeroize-plaintext/...  # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/zeroize-shred/...      # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/zeroize-staging/...    # ok
just tripwire                                                          # deterministic subset GREEN
sh scripts/citations.sh --check                                        # violations=0 (cited=361 resolving=356)
sh scripts/lineage.sh --check                                          # violations=0 (files=388)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

`gates/provision/...` matches no packages under the plain `gate` tag — its three tests
(`TestGProvA/B/C`) are `livegate`-only, consistent with `just tripwire`'s own LIVE/unbuilt list. Not a
regression; not this round's business (no verb changed).

## HOLES

- **Envelope id and citation ingested-date/corpus-size are not on the wire** (see above) — real gaps for
  a future H-L57-1-style finding, not this pass's to invent.
- **Tripwire has no live wire route at all** — the checklist assumed one exists; it does not. Worth a
  finding of its own if the operator wants Tripwire to actually go live on System, since that is new
  server work (a route), not a rendering fix.
- **This is still LIVE-unproven.** Everything above is proven by `xcodebuild` succeeding and the named
  gates staying green — none of it is proof the canvas actually reads right on the glass. Per
  `TODO-L5.7-shell.md`'s round-2 acceptance line, only the operator's next LIVE read against the deployed
  build closes L5.7 itself.
- **`H-L57-2` (ask-dispatch) landed separately this session** (`REVIEW-r188`, `42ffc231a`/`f37a3b7f9`) —
  unrelated to this pass, noted only so the two don't get conflated in the next digest read.
