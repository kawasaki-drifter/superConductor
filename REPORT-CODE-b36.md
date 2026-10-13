# REPORT-CODE-b36 — L5.8 audit against `24CODE-P27`/`24CODE-P28`: no SwiftUI gap found

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `5d5a62d5d` (REVIEWER r37's
`24CODE-P13`/`24CODE-P26` ledger fix) at `HEAD`.

## 0. Why this round

No gated L3.9 work exists for the builder: `TODO-L3.9.md`'s own "Not mine to do this round" list still
names `24CODE-P3` items (3)/(6) and `24CODE-P9` as reviewer-first/ungated, and `G-CODEag`'s three
acceptance mutants (`24CODE-P28`) were reviewer-owned and verified RED in `r37`. Per
`ops/conductor/ADDENDUM.md` §0, that means this round builds from `TODO-L5.8.md` instead of ending "no
new work." `TODO-L5.8.md`'s own checklist (both the initial build and its "Round 2" amendment) was
already fully checked off as of `REPORT-CODE-b32.md`. Since then the wire contract moved twice more
(`24CODE-P27`'s `G-CODEaf` and `24CODE-P28`'s `G-CODEag`, both accepted in `r36`/`r37`): this round audits
whether those two amendments left a client-side gap, the way Round 2 audited `P10`/`P15`/`P16`/`P22`.

## 1. What `G-CODEaf`/`G-CODEag` changed on the wire

- `G-CODEaf`: `openWorkspace` and `closeSession` now refuse with `409 {error, refusal:"check-running"}`
  while an operator-started check is in flight.
- `G-CODEag`: ending a session (close, a superseding workspace switch, or zeroize) now WAITS for a
  task's own in-flight `run_check` to finish rather than proceeding or refusing — a behavioural change in
  how long the call takes, not a new status code or body shape.

## 2. Audit — read, not assumed

- `CodeClient.swift`'s `codeWireError`/`parseCodeRefusal` path (lines 186-211) is wired generically into
  the shared `get`/`post` helpers (lines 214-230) that EVERY route call goes through, `openWorkspace` and
  `close` included — it was never written per-endpoint. A `409 {error, refusal:"check-running"}` from
  `openWorkspace` or `close` decodes through the exact same `CodeRefusal.conflict("check-running")` arm
  `codePlainError` already renders ("A check is still running. \(action) when it has finished.") for the
  task/check/apply/revert routes Round 2 was written against. **No new decoding path was needed because
  none of the existing ones were endpoint-specific.**
- `CodeViewModel.anyActionRunning` (`busy || applyBusy || checkBusy != nil`, `CodeView.swift:48`) already
  disables the "Change…" workspace-switch control (`CodeView.swift:361`) whenever a check OR a task is
  running — the same client-side pre-emption Round 2 built for Apply/Revert/Discard/Run, covering
  `G-CODEaf`'s property from the UI side before the server's `409` is ever needed as a backstop.
- `G-CODEag`'s wait (vs. the prior instant proceed/refuse) is invisible to the client beyond the call
  taking longer: `openWorkspace(_:)`/the close call in `CodeView.swift` already hold their own busy flag
  for the duration of the `await`, so a session-end that now blocks on a jailed subprocess still shows
  the ordinary busy indicator for however long the wait takes — no spinner text names the specific reason
  (see HOLES), but no control is left in an inconsistent state.

**Conclusion: no code change required.** Round 2's generic refusal decoding and generic busy-gating
already covered both amendments by construction, not by luck — they were written against "a 409 from any
Code route" and "any action in flight," never against a specific endpoint or status string.

## 3. Verification

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release \
  -derivedDataPath "$PWD/build/dd"
  -> ** BUILD SUCCEEDED **
sh scripts/citations.sh --check   -> violations=0 (cited=425, resolving=420)
sh scripts/lineage.sh --check     -> violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

No Go, Swift, or gate file was edited this round — this is an audit-only pass. `TODO-L5.8.md` gains a
one-line "Round 3" note recording the audit so a future round does not re-walk the same two amendments.

## 4. HOLES

- The busy indicator shown during a now-possibly-longer workspace-switch/close wait (`G-CODEag`) does not
  distinguish "waiting on network" from "waiting for a jailed subprocess to finish before ending the
  session" — both render as the same spinner. Not required by any S-item; noted for whoever next touches
  `CodeView.swift`'s busy copy.
- Carried unchanged from prior rounds (`REPORT-CODE-b14.md`/`b32.md`): targets/contrast were measured and
  fixed in `b32`; no new measurement was needed this round since no view code changed.

## 5. Next actionable work

Same as `TODO-L3.9.md`'s own list: `24CODE-P3` items (3)/(6) and `24CODE-P9` are reviewer-first and
ungated. `Q-L5.8`'s wire half (`gates/L5.8`) still waits on `24CODE-P3` (1)-(5) per `BUILD-QUEUE.md`. If a
future round gates a new `24CODE-*` amendment, re-run this same audit (does the existing generic
decode/busy-gate already cover it, or does it need a new client-visible affordance) before assuming new
SwiftUI is required — most amendments so far have not needed any.
