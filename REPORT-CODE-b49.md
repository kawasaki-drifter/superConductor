# REPORT-CODE-b49 — TODO-L5.8.md Round 4: the ending routes name their session

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `3ee733c79` (REVIEWER r50:
`REPORT-CODE-r50.md`, `G-CODEai` acceptance mutant pass, all four mutants RED) at `HEAD` when this
round began.

## 1. Which work this is

`REVIEW-CODE-r50.md` §7 found no further gated `Q-L3.9` work this round (`24CODE-P3`/`P32`–`P35` all
closed; `24CODE-P9` parked by contract) and named the addendum's own exception: with no gated L3.9
work, build `TODO-L5.8.md`'s next round. That file's Round 4 (`24CODE-P35`, operator-directed
2026-10-13 22:20) was gated on `G-CODEai` being green on the wire first — r50 just measured exactly
that (four RED mutants against the committed `openWorkspace`/`closeSession` identity checks). Round 4
is this round's work.

## 2. What Round 4 asks and what I built

`cmd/scd/code.go` read directly to confirm the shapes (not assumed from `docs/07` alone, per this
round's own rule): `handleCodeWorkspace` decodes `{path, supersedes}`, `handleCodeClose` decodes
`{session}`. `openWorkspace`'s total-form check (line 657–661, `G-CODEai`) refuses unless `supersedes`
names the session currently open, or is empty while none is open. `closeSession`'s check (line 743)
refuses a non-empty `reqSession` that names anything other than the open session, but tolerates an
empty one unconditionally (several frozen gates close bare).

- **`CodeClient.swift`** — `CodeAPI.openWorkspace` gained a `supersedes: String = ""` parameter; the
  body omits the `supersedes` key entirely when it is empty rather than sending `""` (the server's
  struct-decode default and an explicit empty string are wire-identical, but omitting makes the
  client's own belief about openness visible on the wire instead of painted over). `CodeAPI.close`
  gained a `session: String` parameter, sent as `{"session": session}`, and now routes its error
  through `codeWireError` (previously a bare `WireError.http` throw) so a `409 check-running` — JSON,
  unlike the plain-text 422 — decodes into the same `CodeRefusal.conflict` wording every other route
  already gets. This was not asked for verbatim but is the same one-line pattern every other route in
  the file already uses, and `close` now carries a body for the first time, so leaving it as the one
  route with no structured-refusal path would have been the thing that needed noticing next.
- **`CodeView.swift`** — `openWorkspace(_:)` (the private handler both "Choose a workspace folder"
  and "Change…" call) now captures `session` (the currently-open id, `""` if none) before the call and
  passes it as `supersedes`. `confirmDiscard()` captures the same value as `openSession`, sends it on
  `CodeAPI.close`, then re-registers the same root with no `supersedes` argument — correct, since the
  close that just ran is what made the workspace unopen; passing the just-closed id there would be
  stale by construction. Both catch blocks now call `await refreshStatus()` after setting the plain
  error message, so a `422` (either route disagreeing with this client's belief about what is open)
  re-syncs `GET /v1/code` rather than leaving the UI showing a now-wrong workspace/session — no retry
  of the failed call, no second close, exactly as asked.

## 3. The double-`code:` prefix on close's 422 — named, not fixed

`handleCodeClose`'s non-`checkRunning` error path is `http.Error(w, "code: "+err.Error(), 422)`, and
`errCodeSessionMismatch` is itself `errors.New("code: named session is not the one currently open")` —
so the body a mismatched close actually receives is the plain text `code: code: named session is not
the one currently open`, doubled. The client still shows it verbatim (`Wire.plainError`'s `.http` case
wraps it as "The appliance refused the request: code: code: …") — Round 4 only asks that the 422 be
shown as "the plain words the server sent," which this is, double prefix and all. `cmd/scd/code.go` is
not a file this lane may touch (it is `Q-L3.9`'s wire half, reviewer/gate-owned); flagging it here
rather than hand-editing it.

## 4. Verification this round

```
CGO_ENABLED=1 go build ./...                                                clean
xcodebuild -project superConductor.xcodeproj -scheme superConductor \
  -configuration Release -derivedDataPath "$PWD/build/dd"                   ** BUILD SUCCEEDED **
```

No Go file changed (client-only round, as every L5.8 round has been); the Go build was run to confirm
this round touched nothing that affects it. `xcodebuild`'s tail is the authority per `CLAUDE.md` §
"the bundle build is NOT covered by the checks above" — read in full, not just the last two lines,
confirming `CodeSign`/`Validate`/`RegisterWithLaunchServices` all ran clean before `** BUILD
SUCCEEDED **`.

Not run: a LIVE round-trip against a real `scd` (no appliance boot in this session; S1–S8's LIVE
acceptance stays the operator's read per `TODO-L5.8.md`'s own framing, as it has every round).

## 5. HOLES

- The double-`code:` prefix (§3) — cosmetic, but it is the literal text now shown in the UI for a
  session-mismatch close; whoever next touches `handleCodeClose` could drop the handler's own
  `"code: "+` prefix since `errCodeSessionMismatch`'s message already carries one.
- `openWorkspace`'s 422 for a session mismatch IS JSON (`writeCodeWorkspaceRefusal`, unlike close's
  plain text) but carries `refusal: ""` for this case (the switch in `writeCodeWorkspaceRefusal` only
  names `appliance-path`/`not-a-directory`/`over-cap`; `errCodeSessionMismatch` matches none of them).
  `codePlainError`'s `.workspace` case already shows the `error` field regardless of `refusal`'s value,
  so this is inert for Round 4's purpose — named in case a future round wants to give the mismatch its
  own closed refusal code instead of falling through with an empty one.
- No LIVE verification this round (see §4) — carried forward, not new.

## 6. Checklist state

`TODO-L5.8.md` Round 4's four items are now `[x]`, citing this report.

## 7. Next actionable work

Per `REVIEW-CODE-r50.md` §7: the operator's hand owns the standing full `gates/code` sweep citation
gap (`24CODE-P32`–`P35`, sweep-citation step only). `Q-L3.9` has no further gated builder work visible.
`TODO-L5.8.md` has no further rounds queued — the next L5.8 work, if any, is the reviewer's wire-half
exam (`gates/L5.8`), which still waits on `24CODE-P3` items (1)–(5) per the addendum, or a fresh
operator-directed round. If the next session finds neither new gated `Q-L3.9` work nor a new
`TODO-L5.8.md` round, that is this tree's own "no new work" state, named rather than invented.
