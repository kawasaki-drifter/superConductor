# TODO — L5.8 Code surface: BUILD THE SWIFTUI (the LIVE half), starting now

**Operator-directed builder work, 2026-10-12 09:30, by the operator's session hand** under his words of
2026-10-11 21:25 ("build it all") and 2026-10-12 07:40 ("make the best call and action the result").
Tree: `surface/code`.

## Why now, and what this does not change

Four builder rounds in this tree (b5, b7, b9, b12) ended "no new work, reviewer-first" while the reviewer
lane worked `24CODE-P3` and the prover's findings one item per arc. The surface is the longest remaining
piece of the build and none of it is Go. A Go exam cannot run SwiftUI (`gates/L5/CONTRACT.md` H1), so the
views were never going to be gated before they were written: **their acceptance is LIVE, the operator's
read of S1 to S8 on a deployed build**, exactly as L5.7's was (`TODO-L5.7-shell.md`).

So the rule is: **in any round where you have no gated L3.9 work, build the Code surface from this file.**
When gated L3.9 work exists (a `24CODE-*` fix, a `24CODE-P3` item the reviewer has gated), that comes
first, as always. The reviewer still owns the wire half of L5.8 (`gates/L5.8`, real binary) and still
authors it after `24CODE-P3` items (1) to (5) are accepted; L5.8 is not DONE before that exam and the
operator's LIVE read. What changes is only that the views are written in parallel instead of afterwards.

## Read first

`docs/design/L3.9-L5.8-code-surface.md` (S1 to S8 — it is a CHECKLIST, not a reference),
`docs/07-APP-API.md` rev 3 (the Code routes and the Code envelope) with `gates/code/CONTRACT.md` and its
Amendment as the authority on the shapes as actually built, `docs/design/L5.7-unified-shell.md` (tokens,
type, the colour census, "what is not wired is not drawn"), and the existing shell: `Shell.swift`,
`Theme.swift`, `Wire.swift`, `ApplianceClient.swift`, `AskClient.swift` (the SSE client to copy from),
`AskView.swift`, `HoldToConfirm.swift`.

## Build, in this order

1. **`CodeClient.swift`** — the eight routes, token-bearing, against the local `scd` address only:
   `GET /v1/code`, `POST /v1/code/workspace`, `POST /v1/code/task` (SSE: `stage`, `tool`, terminal
   `result` or `error` — there are NO `token` events; do not render any text before `result`),
   `POST /v1/code/check`, `GET /v1/code/file`, `POST /v1/code/apply`, `POST /v1/code/revert`,
   `POST /v1/code/close`. Decodable types for the Code envelope, change-set, refs, checks, apply result.
   Decode exactly what the server sends; where `gates/code/CONTRACT.md` and `docs/07` differ, the CONTRACT
   is what the binary does — follow it and list the difference under HOLES.
2. **S1 — the rail entry.** One `case code = "Code"` after `.ask` in `Shell.swift`, one switch arm, the
   smallest hunk that does it. The entry is DRAWN ONLY when `GET /v1/code` reports `serving: true`;
   otherwise it is absent, not disabled. Nothing typed into Ask reaches the Code verb.
3. **`CodeView.swift` — S2, the workspace bar.** Folder name, full path in mono, file count, the permanent
   amber `OUTSIDE THE SEAL` badge and the sentence "This folder is not sealed and is not destroyed by
   zeroize." Choose / Change open `NSOpenPanel` (directories only); no path is ever typed. With no
   workspace, the surface shows only the picker and that sentence.
4. **S3 — the task field and the live work.** One task field, one Send. Stage and tool events render as
   they arrive, in plain words ("read `store.go`", "ran unit tests: failed").
5. **S4 — the result.** The amber `NOT GROUNDED · MODEL REASONING` badge first, from the envelope's
   `class`, never inferred. `refs` render as mono `path:line` chips that open the file pane at those lines;
   they must not look like citation cards (no document, no section, no Library link). If the server sends
   no refs, draw no chip area.
6. **S5 — the change-set panel.** One row per file: operation, path, checkbox, expandable unified diff.
   Diff bodies use `+` / `−` gutter marks and NEUTRAL tones only; a file DELETION carries a red label; no
   other chromatic colour (L5.7 P4's census must stay green). Apply selected (primary), Discard, Revert
   while the session is open. After apply each row shows applied or refused-stale with its reason — a
   refusal is a result, never an error state.
7. **S6 — the checks panel.** Each run: name, outcome (passed · failed · stopped at a limit), a `COMPUTED`
   label, output in mono, collapsed past a screenful. Buttons are built from the `checks` the server
   lists for this workspace; no command is typed. No checks available: one sentence, no control.
8. **The file pane** (`GET /v1/code/file`, `side` = workspace or mirror) — a pane in the same window,
   paged, mono; never a second window.
9. **S7 / S8.** No prompt, no command field, no typed path anywhere. Appliance failures go through
   `Wire.plainError`. L5.7's tokens, bundled Plex, mono for every identifier, targets of at least 44 pt,
   contrast at least 4.5:1, one window, no network call other than to `scd`.

## Rules for this work

- New files only (`superConductor/Code*.swift`), plus the smallest possible hunks in `Shell.swift` and
  the Xcode project to add them. Do not refactor, rename or reformat any existing Swift file: the main
  tree is editing the same shell today.
- Every build is `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration
  Release -derivedDataPath "$PWD/build/dd"` and must print `** BUILD SUCCEEDED **`. Never build without
  the derived-data path. Never install, sign for distribution, notarize or touch `/Applications`.
- No stubs and no dead controls: a control whose route is not mounted, or whose data the server does not
  send, is not drawn.
- Commit at every green build, your own paths only. Write `REPORT-CODE-b<n>.md` with a line per S-item:
  built, or NOT built and why. Keep this file's checklist current; it is your memory for this unit.

## Checklist (tick as built; say NOT built in the report otherwise)

- [x] CodeClient: 8 routes + SSE + types (`REPORT-CODE-b14.md`)
- [x] S1 rail entry, drawn only when serving
- [x] S2 workspace bar + picker + OUTSIDE THE SEAL
- [x] S3 task field + live stage/tool events
- [x] S4 class badge + result + ref chips
- [x] S5 change-set panel: diff, select, apply, discard, revert, per-row outcome
- [x] S6 checks panel + check buttons from the served list
- [x] file pane
- [x] S7 no terminal / S8 shell rules (tokens, Plex, mono, one window) — targets/contrast NOT verified, see REPORT-CODE-b14.md HOLES
- [x] `xcodebuild` Release with `-derivedDataPath "$PWD/build/dd"`: BUILD SUCCEEDED

## Round 2 — operator-directed, 2026-10-13 02:50 (same rules as above; build in any round with no gated L3.9 work)

The server moved under the surface since `REPORT-CODE-b14.md`. These bring the views back in line with
`docs/07` rev 3 as amended (`24CODE-P10`, `P15`, `P16`, `P22`) and close that report's own HOLES. None of
this is new scope; each line is an S-clause or a wire shape that already exists.

- [x] **One thing at a time (`24CODE-P22`, `24CODE-P24`).** Apply, Revert and Discard are disabled while
      a task is running, exactly as Run already is; check buttons too. While a check is running, Apply,
      Revert, Discard and Run are disabled. `409 check-running` gets its own plain sentence. A `409` whose body says `refusal: "task-running"` (from task,
      apply or revert) is shown as one plain sentence in the panel it came from — "A task is still running.
      Apply when it has finished." — never as an error state. `CodeClient` decodes `{error, refusal}` on
      `409` and on `422`. (`REPORT-CODE-b32.md`)
- [x] **Workspace refusals (`24CODE-P10`).** A `422` from the folder picker shows the server's `error`
      words as they are; `refusal` (`appliance-path` · `not-a-directory` · `over-cap`) only chooses the tone.
- [x] **Refs are real now (`24CODE-P15`).** A ref chip (S4) opens the file pane on that path at
      `line_start`, workspace side. A result with no refs draws no chip row.
- [x] **Diff row to file pane (b14 HOLE).** Clicking a change-set row's path opens it in the file pane,
      mirror side, so the operator can read the whole file the diff belongs to.
- [x] **Check target (b14 HOLE).** A check started from the checks panel sends `target`: the file open in
      the file pane if there is one, otherwise the single selected change-set row; with neither, the button
      says which file it needs.
- [x] **Discard is honest (b14 HOLE).** There is no discard route and none is being added. Discard asks
      once ("Discard every change that has not been applied?") and then ends the session and registers the
      same folder again (`POST /v1/code/close`, then `POST /v1/code/workspace`), which gives a fresh mirror.
      Applied changes stay applied; their Revert goes with the session, and the confirmation says so.
- [x] **Stale change-set (`G-CODEy`).** A `refused` row with reason `stale` or a change-set id mismatch is a
      result with its reason on the row (S5), and the panel offers "Run the task again" — not a red banner.
- [x] **S8, measured.** In the report: the smallest hit target in `CodeView` in points, and the contrast
      ratio of each text/background token pair it uses, computed from the token values. Fix any target
      under 24 pt and any body-text pair under 4.5:1. (`REPORT-CODE-b32.md`)
- [x] `xcodebuild` Release with `-derivedDataPath "$PWD/build/dd"`: BUILD SUCCEEDED, stated in the report.

## Round 3 — audit only, no code change (`REPORT-CODE-b36.md`)

`24CODE-P27`/`24CODE-P28` (`G-CODEaf`/`G-CODEag`, accepted `r36`/`r37`) were audited against the Round 2
client: `CodeClient.swift`'s refusal decode and `CodeView.swift`'s `anyActionRunning` gating are both
generic across all eight routes (never endpoint-specific), so both amendments were already covered by
construction. No Swift file changed. `xcodebuild` Release re-verified `** BUILD SUCCEEDED **`.

## Round 4 — operator-directed, 2026-10-13 22:20 (`24CODE-P35`): the ending routes name their session (`REPORT-CODE-b49.md`)

After `G-CODEai` is green on the wire (builder's own round first, confirmed `REVIEW-CODE-r50.md`):

- [x] Close and Discard send `{session}` — the open session id the client already receives from
      `GET /v1/code` — on `POST /v1/code/close`.
- [x] Changing workspace while a session is open sends `supersedes: <that session id>` on
      `POST /v1/code/workspace`; with no session open it sends none.
- [x] A `422` from either route is shown as the plain words the server sent, then the client refreshes
      `GET /v1/code` and draws what is actually open. No silent retry, no second close.
- [x] `xcodebuild` Release still succeeds (`-derivedDataPath "$PWD/build/dd"`); report what was NOT built.
