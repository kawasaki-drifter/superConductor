# REPORT-CODE-b32 — L5.8 Code surface, round 2: one-thing-at-a-time, honest refusals, honest Discard

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `4177167f2` (REVIEWER r33, `24CODE-P24`
ACCEPTED, `24CODE-P23` CLOSED) at `HEAD`.

## 0. Which work this is

Per `REVIEW-CODE-r33.md` §8, the only remaining actionable L3.9 HIGH (`24CODE-P19`) is reviewer-first (not
gated yet); `24CODE-P20` is dual-hand reserved-set work; `24CODE-P3` item 7 waits on the operator's own
sweep. No gated L3.9 work exists for a builder this round. Per `TODO-L5.8.md`'s own standing rule ("in any
round where you have no gated L3.9 work, build the Code surface from this file") and the ADDENDUM's named
exception for this tree, this round builds `TODO-L5.8.md`'s Round 2 checklist — all nine items, none of
them new scope, each closing a named `24CODE-*` wire change or a `REPORT-CODE-b14.md` HOLE.

## 1. What was built

**`CodeClient.swift`** — structured refusals. `CodeRefusalBody {error, refusal}` decodes the `409`/`422`
bodies `docs/07` names; `CodeRefusal` (`.conflict(String)` for `409`, `.workspace(String, String)` for
`422`) replaces the generic `WireError.http` on those two codes only, at the one site (`codeWireError`)
both `CodeAPI.get`/`post` and `CodeStream.task`'s non-200 branch now share. `codePlainError(_:attempting:)`
turns a `CodeRefusal` into the panel's own sentence — "A task is still running. Apply when it has
finished." for `task-running`, the check sibling for `check-running`, the server's own `error` words
verbatim for a workspace `422` — and falls through to `Wire.plainError` for everything else. `Wire.swift`
is untouched; the new error type lives entirely in `CodeClient.swift`.

**`CodeView.swift`:**

1. **One thing at a time (`24CODE-P22`/`24CODE-P24`).** `CodeModel.anyActionRunning` (`busy || applyBusy
   || checkBusy != nil`) is now the single disable-condition for Send, Apply selected, Discard, Revert and
   every check button — not just the control that is itself running. Every `catch` block that used to call
   `plainError` now calls `codePlainError(error, attempting: "<the control's own verb>")`, so a `409` hit
   from any of the five routes reads as one plain sentence in the panel it came from.
2. **Workspace refusals (`24CODE-P10`).** `openWorkspace`'s catch shows the `422` body's `error` text
   verbatim (`codePlainError`'s `.workspace` branch returns the message unconditionally); `refusal` is
   decoded but not read further here — there is exactly one amber tone in this surface (L5.7 P4's 3-colour
   census), so "chooses the tone" has nothing else to choose between yet. Named, not silently dropped.
3. **Refs are workspace-side (`24CODE-P15`).** `ResultPanel`'s ref chips now call
   `m.openFile(path:side:"workspace")`, not `"mirror"` — a ref names what the agent READ, which is
   identical on both sides unless something else already changed it, and the surface's own change
   evidence is the diff panel, not the ref chip.
4. **Diff row opens the file pane (b14 HOLE).** `ChangeFileRow`'s path label is now a button that opens
   the file pane, mirror side, at that file — the file the diff is against.
5. **Check target (b14 HOLE).** `CodeModel.checkTarget` resolves to the open file pane's path, else the
   single selected change-set row, else `nil`. `runCheck` refuses to send with no target (the server's
   `RunCheck` always needs one — confirmed by reading `services/codeagent/check.go`'s `scriptRel`, required
   by all three `CheckID`s, not optional for any of them despite the wire's `target?`). The checks panel
   disables its buttons and names what is missing ("Open a file in the pane, or select exactly one changed
   file, to run a check.") instead of sending an empty target for the engine to refuse by effect.
6. **Discard is honest (b14 HOLE).** `requestDiscard()` → a `.confirmationDialog` ("Discard every change
   that has not been applied?", message naming that Revert goes with the session) → `confirmDiscard()`,
   which does `CodeAPI.close` then `CodeAPI.openWorkspace(path: <the same root>)`, clearing local state and
   refreshing status. No discard route was invented; this is `close`+`workspace`, as the item specifies.
7. **Stale change-set (`G-CODEy`).** `CodeModel.changeSetIsStale` is true when `lastApply.refused` contains
   any `reason == "stale"` row — already the ordinary per-row rendering `outcome(for:)` gave it (never a
   banner). Added: a one-line note plus a "Run the task again" button, which resends the exact text that
   produced the now-stale change-set (`lastSubmittedTask`, captured at submit).
8. **S8, measured** — see §2 below.

## 2. S8, measured

**Contrast** (WCAG relative-luminance formula, computed from `Theme.swift`'s own hex literals — not a
runtime screenshot measurement, named as such): every `text`/`muted`/`amber`/`teal`/`red` foreground this
view uses against `panel`/`raised`/`ground` clears 4.5:1 by a wide margin (4.74 at the tightest, `dim` on
`panel`, up to 15.43 for `text` on `ground`). **One pair failed**: `Theme.dim` foreground on `Theme.raised`
background measures **4.23:1** — under the 4.5:1 floor. It was used in exactly two places in
`ChangeFileRow`, both on a `Theme.raised` row background: the unselected-checkbox glyph and the file-op
label (`"CREATE"`/`"MODIFY"`). Both are now `Theme.muted` (6.11:1 on `raised`), which fixes the only
violation found; nothing else in this file puts `dim` on `raised` (the other `dim` uses sit on `panel` or
`ground`, both already clear).

**Hit targets.** Six controls drew at their literal content bounds with no chrome padding and were under
24 pt before this round: the checkbox toggle glyph, the "Change…" text button, "Show diff"/"Hide diff",
the ref chips, "Show output"/"Hide output", and the file pane's close glyph — plus the new diff-row path
button added this round, which would have inherited the same defect. All seven now carry a
`.frame(minWidth: 24, minHeight: 24).contentShape(Rectangle())` (`codeTapTarget()`, a small `private
extension View` local to this file) so the tappable area is at least 24×24 pt while the drawn glyph/text
keeps its own size. **Not independently verified**: the `.bordered`/`.borderedProminent` buttons (Send,
Apply selected, Discard, Revert, the check buttons, Choose/Choose-a-workspace-folder) have no explicit
frame and were not measured by runtime inspection; they rely on AppKit's own control chrome for the
`.bordered` family, which is comfortably above 24 pt in every build of this shell to date, but that is a
platform-default assertion, not a pixel measurement — naming this rather than claiming a number I did not
take. The master S8 clause's 44 pt floor is unchanged and still not met for any control (carried, not
newly introduced, from `REPORT-CODE-b14.md`'s own HOLE) — this round's instruction set a 24 pt bar and
that is what was fixed; 44 pt stays open below.

## 3. Verified

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release \
  -derivedDataPath "$PWD/build/dd"                                          ** BUILD SUCCEEDED **
CGO_ENABLED=1 go build ./...                                                clean (Go side untouched)
sh scripts/citations.sh --check                                            violations=0 (cited=421 resolving=416)
sh scripts/lineage.sh --check                                               violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/          ok
just tripwire (foreground, to completion)                                  deterministic subset GREEN
  (seal-fails-closed LIVE tripwire: UNREACHABLE-THIS-ROUND, screen locked / no SEP key — environmental,
  same condition REVIEW-CODE-r33.md named, unrelated to this round's work)
```

No Go file, gate, mutant or contract was touched this round — this is SwiftUI-only, per the rule against
touching `gates/`.

## 4. What I got right / wrong, named

- **Right:** reading `services/codeagent/check.go`'s `RunCheck`/`wrapperFor` before wiring the check
  target, rather than trusting the wire's `target?` optionality — all three `CheckID`s need a real
  `scriptRel`; sending `nil` would not fail loudly at the type level (Swift's `Optional` lets it compile)
  but would reach the engine as an empty string and fail inside the jail instead, which is exactly the
  "refuse by effect" the item's own wording warned against reproducing client-side.
- **A process note:** `codePlainError`'s `.workspace` case ignores `action` entirely (it always returns the
  server's own message). That is deliberate — the 422 is never a conflict, so there is nothing for
  "attempting X" to qualify — but it means the `attempting:` argument at that one call site
  (`"Register the workspace"`) is dead text. Left it as a readable call-site label rather than threading an
  `Optional<String>` through the signature for one caller; flagging it here rather than leaving it
  unexplained.

## 5. HOLES

- **The master S8 44 pt target floor is still not met** (carried from `REPORT-CODE-b14.md`). This round
  raised every under-24pt control to 24pt per its own explicit instruction, which is a narrower bar than
  S8's 44pt; closing the gap to 44pt for every control (including the bordered buttons, which were not
  measured at all this round) is still owed.
- **The bordered/borderedProminent buttons' actual rendered hit-target size was not independently
  measured** this round (no runtime UI inspection harness in this loop) — named in §2 rather than assumed.
- **`codePlainError`'s `.conflict` default branch** (an unrecognized refusal string on a 409) falls back to
  "The appliance is busy with another Code operation." — there is no third 409 refusal code today
  (`task-running`/`check-running` are the only two `cmd/scd/code.go` writes), so this is defensive, unused
  code, named rather than silently present.
- Carried unchanged, not touched this round: the D-3 session-id gap (`CodeResult.session` rides as `""`),
  `G-CODEu`'s dedup/cap halves (server-side, not this surface's concern), and every item `REPORT-CODE-b14.md`
  already carried that round 2's checklist did not name.

## 6. Not mine to do this round

- `gates/L5.8` (the wire half, real binary) — reviewer-owned, authored after `24CODE-P3` items (1)-(5) are
  accepted, per `TODO-L5.8.md`'s own header.
- `24CODE-P19` (gate it), `24CODE-P20` (dual-hand reserved), `24CODE-P3` item 7 (operator's sweep) — all
  named in `REVIEW-CODE-r33.md` §8, unchanged by this round's SwiftUI-only work.
