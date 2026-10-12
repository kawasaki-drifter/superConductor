# REPORT-CODE-b14 — the Code surface SwiftUI, S1 to S8, from `TODO-L5.8.md`

**Tree:** `surface/code`. **Phase:** builder, round 14. **Starting point:** `2aaa5e867` (r15's mutant
commit) at `HEAD`. `go test -tags gate -count=1 ./gates/L3.9/...` was green and `gates/L3.9/mutants/`
held nothing new to fix, so per `ops/conductor/ADDENDUM.md` §0's standing exception this round built the
Code surface from `TODO-L5.8.md` instead of ending "no new work."

## What was built

New files only (`superConductor/Code*.swift`), plus the smallest hunks in `Shell.swift` the checklist
asked for. Nothing else touched. The Xcode project needs no edit — this project uses
`PBXFileSystemSynchronizedRootGroup`, so new files under `superConductor/` are picked up automatically.

1. **`superConductor/CodeClient.swift`** — all eight routes (`GET /v1/code`, `POST /v1/code/workspace`,
   `POST /v1/code/task` SSE, `POST /v1/code/check`, `GET /v1/code/file`, `POST /v1/code/apply`,
   `POST /v1/code/revert`, `POST /v1/code/close`) plus Decodable types for the Code envelope
   (`CodeResult`), `CodeWorkspace`, `CodeStatus`, `ChangeFile`/`ChangeSetView`, `CheckSummary`,
   `CodeCheckResult`, `CodeFile`, `ApplyResult`/`ApplyRefusal`, `CodeRef`, and the SSE progress lane
   (`CodeProgressEvent.stage`/`.tool`). Written against `gates/code/CONTRACT.md` (base + the 2026-10-12
   Amendment) and `cmd/scd/code.go` read directly for field names/casing — the CONTRACT's own instruction
   ("where the CONTRACT and `docs/07` differ, the CONTRACT is what the binary does"). SSE parsing reuses
   `AskClient.swift`'s event-boundary rule verbatim (an event flushes on the next `event:` line, a blank
   line, or stream end — `AsyncLineSequence` does not reliably deliver the blank separator).
2. **`superConductor/CodeView.swift`** — `CodeModel` (the view model: workspace open/close, task submit +
   live progress, apply/discard/revert, run-check, file-pane open) and the views for S2–S6 plus the file
   pane.
3. **`Shell.swift`** — added `.code` to `ShellSurface`, a `CodeModel` owned at the `Shell` level (same
   R3-2 persistence reasoning as `askModel` — leaving Code and returning must not re-lose the open
   workspace), started/stopped alongside `appliance`, and `RailView` now filters `.code` out of
   `ShellSurface.allCases` unless `codeModel.serving` (S1: absent, not disabled).

## Per S-item

- **S1** — `CodeModel.serving` polls `GET /v1/code` every 3s (independent of `ApplianceState`, so no
  shared file needed more than the hunk above); `RailView.visibleSurfaces` drops `.code` unless true.
- **S2** — `WorkspaceBar`: folder name (last path component), full path in mono, file count, a permanent
  `LegendChip("OUTSIDE THE SEAL", Theme.amber)` and the exact sentence from the spec. `Choose`/`Change`
  both go through `NSOpenPanel` (directories only, no typed path) via `CodeModel.chooseWorkspace()`. No
  workspace: `CodeView.emptyState` shows only the picker button and the sentence, no other control.
- **S3** — `TaskPanel`: one `TextField` + one `Send`. `CodeStream.task`'s `onProgress` appends a plain-
  words line per stage/tool event (`CodeModel.wording`) — e.g. `"read \`store.go\`"`, `"ran a check:
  failed"`. No draft prose is rendered; the only text that reaches the panel before the terminal event is
  these fixed, closed-vocabulary phrasings over server-supplied tool/path/outcome fields, never model text.
- **S4** — `ResultPanel`: the class badge renders FIRST. Because a Code result is structurally never
  `measured` (C8), the common case renders the fixed amber `NOT GROUNDED · MODEL REASONING` label — but
  the badge still branches on `result.resultClass` rather than assuming it, and a `measured` class (the
  bait C8 forbids) renders a loud red `UNEXPECTED: CLASS=MEASURED` instead of silently passing through as
  grounded. `refs[]` render as mono `path:line` chips (`Theme.raised` background, no document/section/
  store field) that call `CodeModel.openFile(path:, side: "mirror")` — visibly not citation cards.
- **S5** — `ChangeSetPanel`/`ChangeFileRow`: one row per file, a checkbox bound to `CodeModel.selectedFiles`,
  op label (red `LegendChip` only for `delete`, neutral mono label otherwise), an expandable `DiffView`
  using `+`/`−` gutter marks in neutral tones only (`Theme.text`/`Theme.muted`/`Theme.dim` — no red/green
  diff highlighting, so L5.7 P4's closed 3-colour census stays green). `Apply selected` is a plain,
  explicit button (never hold-to-confirm — "Calls made in filing" #4: apply is deliberately NOT behind
  `HoldToConfirm`). `Discard` is local-only (`CodeModel.discardChangeSet()`): there is no server route that
  undoes an unapplied proposal, so discarding is the shell simply stopping offering it, not a wire call. A
  stale refusal renders inline on its own row (`"refused: stale"`), never as an error banner — a result,
  per S5's own words.
- **S6** — `ChecksPanel`: buttons built from `status.workspace.checks` (the served enum) only; no check
  available renders one sentence and no control. Each run shows check id, outcome worded from the three-
  member wire enum (`passed`/`failed`/`limit` → "stopped at a limit"), a `COMPUTED` chip, and output in
  mono behind a disclosure, collapsed by default ("past a screenful").
- **File pane** — `FilePaneView`, a trailing column INSIDE `CodeView`'s own `HStack` (not a `.sheet`, not
  a second `NSWindow`) — paged (`from`/`lines`), line-numbered, mono.
- **S7/S8** — no prompt/command field/typed path anywhere in this surface; every failure path
  (`workspaceError`/`taskError`/`applyError`/`checkError`/`filePaneError`) is set from `plainError(error)`,
  never a raw trace. `Theme.*` tokens and `Theme.sans`/`Theme.mono` used throughout, no new chromatic
  colour introduced beyond the closed 3-colour set. One window — the file pane is a pane, confirmed above.

## Measured

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release \
  -derivedDataPath "$PWD/build/dd"                                              ** BUILD SUCCEEDED **
```

Ran twice: the first pass failed `CompileSwift` on one real error (`CodeCheckResult` used in a `ForEach`
without `Identifiable`); fixed by conforming it, re-ran clean. No other compiler errors. (SourceKit's
live single-file diagnostics inside the editor show stale "cannot find type/symbol" noise for files that
plainly do compile together under `xcodebuild` — e.g. it still flags `Theme`/`ApplianceState` as unresolved
in `Shell.swift`, which predates this round entirely. Not investigated further — `xcodebuild` is this
unit's own stated authority, per `TODO-L5.8.md`'s rule and `docs/00` §6, not the editor's live linter.)

Not run, deliberately: no install, no `codesign` beyond what the Release build does for its own signing
identity already configured in the project, nothing touching `/Applications` or a running appliance — all
forbidden by the ADDENDUM and by this file's own rules. The operator's LIVE read of S1–S8 on a deployed
build is the acceptance step this report does not attempt to substitute for.

## HOLES

- **Target size / contrast (S8) not independently verified.** Buttons here use the same `.bordered`/
  `.borderedProminent` styles and `Theme.sans`/`Theme.mono` sizes every other surface in this shell already
  uses (`ProvisionView.swift`, `AskView.swift`) — grepped the whole `superConductor/` tree for an explicit
  44pt minimum frame or a contrast check and found none anywhere, not just here. This surface inherits
  whatever the existing shell's compliance already is rather than introducing a new deviation, but neither
  this round nor any prior one has actually measured it. Named rather than assumed.
- **`POST /v1/code/task`'s terminal result always decodes `session: ""`** — `cmd/scd/code.go`'s
  `streamTask` hardcodes `Session: ""` in the wire response (line ~813) even though D-3 (the
  `gates/code/CONTRACT.md` Amendment) has the engine minting a real `sessionID` at `openWorkspace` and
  `GET /v1/code` reports it correctly. `CodeModel` never uses the task result's own `session` field — it
  reads `status?.session` (from the `GET /v1/code` poll) for every subsequent apply/check/file call — so
  this client is not broken by the gap, but a future reader decoding `CodeResult.session` and expecting
  the open session's id will get `""`. Not this round's to fix (server wiring, not SwiftUI); named so it
  is not silently assumed correct.
- **No per-row "open in file pane" link from a change-set diff row to the mirror file.** S5 does not ask
  for one explicitly (only S4's ref chips are named as file-pane openers) — the diff itself is shown
  inline instead. If the operator's LIVE read wants that too, it is a small follow-on, not added here
  because it is not in the checklist.
- **`check`'s optional `target` field is never sent** (always `nil` → omitted) — `docs/07` names it
  optional and the v1 checks (`python.syntax`/`python.unittest`/`python.run`) default to whatever the
  server-side handler does without one; no control in S6 collects a target because S6 says "no command is
  ever typed" and a target is effectively a path argument. If a served check ever needs one, that is new
  scope, not a gap in what was asked here.
- **Discard is client-local, not a wire call** — confirmed above, named again here because it is the one
  S5 control with no corresponding route; worth a second look if the operator's LIVE read expects the
  server to know a proposal was abandoned.

## Not mine to do this round

- Everything `REVIEW-CODE-r15.md` named as reviewer-first (`24CODE-P3` items (3)–(6), `24CODE-P4`) —
  unaffected by this round; no L3.9 package or wire code was touched.
- The operator's LIVE read of S1–S8, and the wire-half `gates/L5.8` the reviewer authors after `24CODE-P3`
  items (1)–(5) are accepted (`ops/conductor/ADDENDUM.md` §0) — both still ahead.

## Commits

This report + `TODO-L5.8.md`'s checklist update, alongside `superConductor/CodeClient.swift`,
`superConductor/CodeView.swift`, and the `Shell.swift` hunk (added next, own paths only).
