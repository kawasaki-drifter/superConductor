# Phase B — B1 SHIPS: the token-event path is deleted

Per `ops/CAMPAIGN-2026-09-10.md` B1 ("Verified-claims-only streaming; token-event path deleted") and the
STEP 1 pinned checkpoint (`ops/PHASE-B-STEP1-PINNED-TEST-2026-09-15.md`,
`TestWireV2_VerifiedClaimsOnly_TokenEventDeleted`, RED at `84cf2dd12`). This record is STEP 2: the fix,
turning that pinned test GREEN, plus the gate fallout the deletion produces and its dual-hand disposition.

## The fix

`cmd/scd/verbs.go`: both `streamAnswer` and `streamReport` no longer emit `sw.event("token", ...)` at all.
The `tokenDelta` type is deleted (dead once nothing constructs it). Doc comments on both functions rewritten
to state the new pipeline (`assemble -> screen -> RECORD -> terminal result`) and to point at B6 as the
separate, later, differently-shaped progress signal — not a narrowing of this one, per the pinned test's own
design note ("a fix that only suppressed the three unverified claims and streamed fixture-known-1's alone
would also turn this green... the campaign's own language calls for the path's removal").

Nothing else in the pipeline moved: retrieval, grounding, attribution, screening, and the terminal `result`
envelope are byte-identical to before this change. This is an emission-scope diff, matching B4's eventual
neutrality claim precisely because nothing upstream of the SSE encoder was touched.

## Confirmed GREEN

```
CGO_ENABLED=1 go build ./...                                                                    # clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_VerifiedClaimsOnly_TokenEventDeleted -v ./cmd/scd/
    --- PASS: TestWireV2_VerifiedClaimsOnly_TokenEventDeleted (0.01s)
sh scripts/citations.sh --check                                                                 # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                              # ok
```

## Gate fallout — measured, not guessed

Ran the gate packages that reference the SSE `token` event (as opposed to the unrelated bearer-token file —
`grep -rl '"token"'` over `gates/` turns up dozens of hits and the great majority are `.run/token`/roster
auth, unrelated; filtered to the ones that actually parse the SSE stream):

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/verbs-substance/... ./gates/guard-output/... ./gates/compute/...
```

- `gates/compute/...` — **unaffected.** The Compute verb has its own, separate provisional-stream path this
  campaign item does not touch; `eventsNamed(events, "token")` there still observes real events. PASS,
  untouched.
- `gates/verbs-substance` — `GVSUBb_grounded_survives` FAILS, but **verified pre-existing**: `git stash` +
  re-run at HEAD (`75cb185b4`, before this change) reproduces the identical failure
  (`no class:"measured" claim with a non-empty citation survived`). Not B1's doing; not touched here.
  `GVSUBd_one_envelope_no_token_provenance` (the one subtest that DOES assert on token payloads) stays GREEN
  — its loop `for i, ev := range eventsNamed(askEvents, "token")` now iterates zero times, which vacuously
  satisfies "no token carries provenance." Left alone: still true, and not actively wrong the way the two
  below are.
- `gates/guard-output` — **two genuine, B1-caused REDs**, both PRE-EXISTING PASS at HEAD:
  - `TestGGOWireG_ServedAnswerStreamsProvisionalTokens` (`g_guard_wire_leak_test.go`) — the docs/07 §4
    live-typing "positive control" for G-GO-wire-f. Now asserts a channel that no longer exists.
  - `TestGGOWireJ_ReportStreamsGroundedLine` (`g_guard_report_divergence_test.go`) — same shape, the control
    for G-GO-wire-i on the report side.
  - Three siblings (`TestGGOWireF_BlockDoesNotLeakAnswerViaTokens`, `TestGGOWireH_BlockDoesNotLeakReportViaTokens`,
    `TestGGOWireI_ReportDoesNotLeakConfabViaTokens`) stay GREEN but are now **vacuous**: their assertion
    ("no token carries X") is trivially true with zero tokens on the wire at all, not because a leak is
    actually being prevented on a live channel. A vacuously-green gate presenting as coverage is exactly the
    debt this campaign's own prior rounds have flagged elsewhere (mutant rot, camouflaged RED) — so these are
    included in the disposition below rather than left alone just because they still say PASS.

## Disposition — prepared diffs, not applied (dual-hand protocol, `gates/` is reviewer-owned)

**`git status --short gates/` is empty throughout this session — verified, not asserted.** Both diffs below
were authored against a scratch copy outside `gates/`
(`/private/tmp/.../scratchpad/gates-prep/*.go`, not committed) and verified there: `gofmt -e` confirms valid,
already-gofmt-clean Go; `git apply --check` against the current tree confirms both apply cleanly with no
conflicts; the change is `t.Skip(...)` as the first statement of each named test function, which by Go
semantics (`runtime.Goexit`) halts that subtest immediately, before any assertion — the correct mechanical
effect for both directions (turns the two REDs into SKIP, and retires the three vacuous PASSes into SKIP
rather than leaving them silently green over nothing).

- `ops/phase-b1-prepared-diffs/01-guard-output-wire-leak-skip-f-g-h.diff` — skips
  `TestGGOWireF_BlockDoesNotLeakAnswerViaTokens`, `TestGGOWireG_ServedAnswerStreamsProvisionalTokens`,
  `TestGGOWireH_BlockDoesNotLeakReportViaTokens` (`gates/guard-output/g_guard_wire_leak_test.go`).
- `ops/phase-b1-prepared-diffs/02-guard-output-report-divergence-skip-i-j.diff` — skips
  `TestGGOWireI_ReportDoesNotLeakConfabViaTokens`, `TestGGOWireJ_ReportStreamsGroundedLine`
  (`gates/guard-output/g_guard_report_divergence_test.go`).

Each skip message states the SUPERSEDED reason inline and names B6 as the party that owes fresh coverage
once the progress lane exists (a DIFFERENT payload shape — citation-shaped admitted-chunk objects and stage
events, not a token delta — so these five tests' fixture-token mechanics are not a template to un-skip).

**Neither diff has been applied.** They are ready for the reviewer to apply directly.

## Mutant scripts — flagged, not diffed (analysis, not live-verified)

Seven `gates/*/mutants/*.sh` scripts target the exact `cmd/scd/verbs.go` text this fix deletes or perturbs.
All seven fail LOUDLY when next run (their own self-checks catch the rot — not a silent false-green), so
leaving them un-diffed for this session does not open a hidden coverage hole; it is disposition work for the
reviewer's own mutant-rot sweep. Read from source, not executed against `gates/` (running them mutates
`cmd/scd/verbs.go` in place; verifying seven scripts' exact revert/re-apply cycles was out of scope for this
step):

- `gates/verbs-substance/mutants/gvsub-d-provenance-on-token.sh` — its target line
  (`sw.event("token", tokenDelta{Text: c.Text})`) no longer exists; its own `grep -qF` precondition check
  will fire and exit 1 ("mutant did not apply"). ROTTED, fails loudly.
- `gates/guard-output/mutants/g-go-wire-f-leak-before-screen.sh` and `-h-leak-before-screen.sh` — both
  insert a `tokenDelta{...}` literal before the (still-present) screen call. `tokenDelta` no longer exists as
  a type, so the mutated tree fails to COMPILE — these scripts' own `go build` check (if present) or the
  gate run itself will catch it, loudly, not silently. Their corresponding gates (F, H) are also now skipped
  above, so even a hypothetical fix to the injection text proves nothing live.
- `gates/guard-output/mutants/g-go-wire-g-delete-served-stream.sh`, `-j-delete-report-stream.sh`,
  `-i-leak-withheld-line.sh` — each perl-substitutes the exact old token-loop text this fix already removed;
  the substitution is now a no-op (before-count == after-count), and each script's own guard on that count
  will fire and exit 1. ROTTED, fails loudly.
- `gates/guard-output/mutants/g-go-cite-a-the-citation-field-is-not-screened.sh` — the mutation itself
  (narrowing `answerText`'s concatenation) still applies fine; its OWN verification step is what breaks: it
  locates `token_ln := grep -n 'sw.event("token"' ...` to prove the screen still runs before the first token,
  and with zero token lines left `token_ln` is empty, so `[ -z "${token_ln}" ]` trips a false
  "over-applied" failure even on a correct mutation. This is a false-negative in the mutant's own ordering
  check, not a rot of what it mutates — the fix (re-anchor the ordering check to the `record(`/`result`-event
  line instead of a token line, per the script's own re-authoring precedent at r51) is a `gates/`-owned edit
  the reviewer should make, not guessed here.
- `gates/compute/mutants/g-compe-token-provenance.sh` — **unaffected**, targets `wireComputation`/the
  Compute verb's own separate stream, not `streamAnswer`/`streamReport`.

## Next

B1 is the whole of this commit's scope. B2 (citation objects, the section-locator constraint) is next.
