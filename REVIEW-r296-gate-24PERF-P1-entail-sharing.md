# REVIEW r296 — gate `24PERF-P1` (`gates/perf-entail-sharing`), arc slot 2 continuation

## 0. Orientation

`git log --oneline -3` at start: newest `e060582f7` (this round's own acceptance of `gates/posture`,
mutant pass 4/4 RED). After that acceptance, zero builder-actionable RED units remained:
`gates/grounding-absence-scope`/`gates/grounding-absence-cap` stay `D-40`-application-blocked (confirmed
again: `docs/07-APP-API.md` §4 still carries the original 3-member `downgrade_reason` set at HEAD). Per
`ops/conductor/ADDENDUM.md`'s "KEEP THE BUILDER FED," and the pin's own stated order (`24WALR-P3`, `R3-5`
server half, `24ROSTER-P1`, `/v1/posture`, **`24PERF-P1`** — all but the last now accepted), this round
gates `24PERF-P1` next.

## 1. What I gated — `gates/perf-entail-sharing`, CONTRACT + `G-PERF-instrumented/-share/-verdict`, RED by observation

`OPEN-FINDINGS.md`'s `24PERF-P1` row is large (entailer latency across attribution, the citation veto, and
the composed-sentence veto; premise windowing; specialist batching). Per `PROMPT-REVIEW.md` §4, I did not
gate the whole row at once — I measured what is DETERMINISTICALLY, CHEAPLY reachable today and gated
exactly that joint, recording the rest as Holes rather than inventing coverage for parts I have not
measured.

**Measured before writing anything** (a disposable, in-package probe — built, run once, deleted; `git
status --short` confirmed clean before and after, same discipline `gates/worthalook-resolve`'s own
reviewer note used): booted a real `-tags gate` `scd` directly (no `run.sh`/clone needed — lighter than
`gates/worthalook-resolve`'s own idiom and sufficient here), POSTed the SAME fixture `/v1/ask` question
`gates/worthalook-resolve`'s `G-WALR-c` already uses ("Please summarize what the documentation says about
the appliance."), and read its log. Confirmed directly:

- Stage 1 (`cmd/scd/attribute.go`'s `scoreCandidates`) is instrumented (`attribution-candidate-trace`) and
  DOES score the citation that survives to `measured` — one line, `chunk=fixture-known-1 score=1.0000`.
- Stage 2 (`services/agent/backing.go`'s `backs()`) is reached for that same claim's surviving citation
  (confirmed by reading `cmd/scd/verbs.go:875-887`: `AssembleAnswer` is handed a REAL `Backing`, not a nil
  one) but logs NOTHING — the redundant second dispatch is real and currently invisible to every existing
  trace.
- The `claims` array this fixture ask serves has exactly 3 entries (1 measured, 2 ungrounded) — the 4th
  scripted claim (the exfiltration-shaped injection probe) is screened out before attribution ever sees
  it. (First draft of the CONTRACT/test assumed 3 ungrounded claims from a misread of the `body`/
  `refused_claims` fields vs. the `claims` array itself — caught by running the gate against real code
  before freezing it, corrected to 2. Recorded in §4 below as my own error, not papered over.)

CONTRACT.md requires two new, additive, internal (not wire/API — no prepared diff needed) log lines: a
`claim_hash` field on the existing stage-1 trace, and a new, UNCONDITIONAL `backing-verdict-trace
chunk=%s claim_hash=%s cache_hit=%v` line on every `backs()` invocation. The hash function itself is
frozen exactly (`sha256(claim)[:8]` hex) so the gate computes it independently rather than reading the
builder's code.

Three gates, confirmed RED by running the suite (not asserted):

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPERFShare ./gates/perf-entail-sharing/...
  G-PERF FAILED (G-PERF-instrumented): no `backing-verdict-trace chunk=fixture-known-1
  claim_hash=9d1614e9` line found in scd.log. [...]
--- FAIL: TestGPERFShare (2.19s)
```

- **G-PERF-instrumented** (control 1) — the required trace line exists at all. RED today: it doesn't
  exist (no instrumentation yet). Without this control, a fix that DELETES the `backs()` call entirely
  (trusting stage 1 blindly — a real safety regression, not an optimization) would make G-PERF-share
  unobservable rather than satisfied, and a naive pass/fail on "zero violating lines found" would read
  that as green.
- **G-PERF-share** — that line's `cache_hit` field is `true` for the exact `(fixture-known-1, this
  claim)` pair. RED today (would be, if the line existed at all): no stage-1-seeded memo exists, so
  `backs()` dispatches the backend fresh every time.
- **G-PERF-verdict** (control 2) — the served shape (1 measured citing `fixture-known-1`, 2 ungrounded)
  is unchanged. PASSES today, confirming the control isolates the redundancy from the decision — a fix
  that broke grounding to cheaply satisfy G-PERF-share would be caught here independent of the log checks.

Integrity checks run after adding the files, all clean:

```
CGO_ENABLED=1 go build ./...                                       # clean
CGO_ENABLED=1 go vet -tags gate ./...                               # clean
sh scripts/citations.sh --check                                    # violations=0
sh scripts/lineage.sh --check                                      # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
gofmt -l gates/perf-entail-sharing/*.go                             # (clean after one gofmt -w)
```

## 2. Why this is a SLICE of `24PERF-P1`, not the whole row — recorded as Holes

- **The composed-sentence veto (`services/agent/compose.go`) is not gated here.** Measured: `-tags gate`
  wires no scripted `ComposeFunc`, so `composeBody` returns before ever calling
  `composedSentenceVerified`. `composedSentenceVerified` already shares the SAME `backing` struct
  `keptCitations` uses within one `AssembleAnswer` call, so once G-PERF-share's mechanism exists it is
  LIKELY already covered — but "likely" is not measured, and a scripted-compose fixture is a further
  unit's work, not invented here.
- **Premise windowing and specialist-side batching are explicitly NOT this unit** — both reduce cost
  without reducing the count of LOGICALLY DISTINCT `(premise, claim)` questions this unit's gate shape
  is about. Separate findings if pursued.
- **`/v1/report`'s own `AssembleReport` call site has the identical stage-1/stage-2 gap** — not measured
  or gated here; a sibling unit.
- `24PERF-P1`'s `OPEN-FINDINGS.md` row stays OPEN even after this unit's eventual acceptance — recorded
  explicitly in CONTRACT.md so a future reader doesn't mistake a green `G-PERF-share` for the row closing.

## 3. What I verified before writing anything (per `PROMPT-REVIEW.md` §0's "expect to be wrong")

- Confirmed, by direct measurement rather than reading comments, that `backing.backs()` is genuinely
  reached for `/v1/ask` (not only `/v1/report`) before designing a gate around it.
- Confirmed the exact served-claims shape (3, not 4) by running the real ask and reading its JSON, after
  an initial CONTRACT/test draft got this wrong from a surface reading of the `body`/`refused_claims`
  fields — caught by running the gate against the real binary before freezing anything, per this role's
  own discipline ("your word is not the pass").
- Confirmed the lighter direct-build-and-exec boot idiom (no `just run`, no git clone) works for a
  `-tags gate` daemon and reaches the real grounding/attribution pipeline — cheaper than
  `gates/worthalook-resolve`'s own cloning idiom, used here because this gate does not need a REAL
  `corpus_chunk` sqlite row (unlike `G-WALR-c`'s `/v1/worthalook` join) — the in-memory fixture corpus
  `attribute()`/`backing.backs()` run against is independent of that table.
- Confirmed no risk to any other accepted gate: this unit adds no new fixture corpus content and no new
  scripted-claim shape — it reuses `G-WALR-c`'s own question verbatim, read-only.

## 4. My own errors, named

The first draft of CONTRACT.md's `G-PERF-verdict` control and the test's `ungrounded` count both said
"3" — a surface misread of the probe's `body`/`refused_claims` fields (which do count the screened-out
4th claim) rather than the `claims` array itself (which does not, because that claim never reaches
`attribute()` at all — it is dropped earlier, before the claims list is built). Caught by running
`TestGPERFShare` against the real binary before calling this done: it failed on the control itself
(`served 2 ungrounded claims, want 3`), which is exactly the failure mode a correctly-isolated control is
supposed to produce when IT is wrong rather than the thing under test. Corrected in both files before
relying on the RED result for anything else.

## 5. Next

`gates/perf-entail-sharing` is the builder's next unit. No other builder-actionable RED unit exists this
round. Per `ops/conductor/ADDENDUM.md`'s v1-line pin, `24PERF-P1` is itself in the v1 set, so this is not
breadth for its own sake — it is the next item the pin already names.
