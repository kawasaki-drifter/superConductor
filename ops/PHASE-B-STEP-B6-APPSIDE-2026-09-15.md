# Phase B — B6 app-side: the progress lane, rendered

Follow-up to `ops/PHASE-B-STEP-B6-2026-09-15.md`, which shipped the server-side progress lane and
explicitly deferred the app-side rendering as its own checkpoint. This closes that checkpoint.

## What shipped

`superConductor/AskClient.swift`: `AskStream.ask` gains an `onProgress: (ProgressEvent) -> Void` callback
(defaulted to a no-op so existing call sites are unaffected), firing for every `stage`/`source`/
`adjudication`/`guard` event in wire order before the terminal `result`. Three new `Decodable` types
mirror the server's wire shapes exactly (`ProgressSource`, `ProgressAdjudication` — `text` absent when
`claimClass == "ungrounded"`, matching the server's own exclusion — and `ProgressGuardVerdict`).

`superConductor/App.swift`:
- `AskModel` accumulates `stage: String?`, `sources: [ProgressSource]`, `guardVerdict:
  ProgressGuardVerdict?` from the progress callback, alongside the existing `answer`. `adjudication`
  events are received but not separately stored — the terminal `result`'s own claims are what renders;
  adjudication's purpose here is a future live per-claim status indicator, not duplicated storage.
- `ProgressLaneView` — shown WHILE `busy`: a stage label ("searching the corpus…" / "drafting…" /
  "checking sources…") plus a running count of sources consulted so far. Never renders claim or draft
  text, only chunk identity — the corpus's own already-trusted text, not model output — which is what
  makes it safe to show as it streams, unlike the `token` channel B1 deleted.
- `SourcesConsultedView` — shown AFTER the answer, as its own section below `AnswerView`, separated by a
  `Divider()` and a `"SOURCES CONSULTED"` label: each post-attribution source's doc/store/section
  (advisory-marked) plus a text preview, and the guard verdict's flagged categories if any. **Deliberately
  a separate view from `AnswerView`, not a merged list** — this is the literal shape of the directive's
  own line ("UI renders progress... distinct from answer... sources-consulted visually distinct from
  claims-asserted"): consulting a chunk is not asserting it, and the two must not visually blur.

## Confirmed GREEN

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
    ** BUILD SUCCEEDED **
```

Not separately UI-tested in a running app session (no screenshot/interactive pass) — the wire side has a
real, live-fired confirmation instead: this session's B4 smoke test (see the B4 measurement work-record)
hit a real `scd` built at current HEAD with real Ollama models and captured the exact live event sequence
(`stage` x3, `adjudication`, `guard`, `result`) this Swift code decodes, so the shapes are verified against
a live server, not just against the Go source. A manual drive of the actual app UI (the rifle question
B6's own directive names as "the drill check") is recommended before B5, but is operator-scheduled work,
not something to run unattended here.

## Next

This closes out the app-side half of B6. Remaining open items from this pass: the B3 claim-set
consistency check (deferred, rationale in `ops/PHASE-B-STEP-B3-2026-09-15.md`) and B4's paired
neutrality/latency measurement (running in the background as of this record; reported separately once
complete).
