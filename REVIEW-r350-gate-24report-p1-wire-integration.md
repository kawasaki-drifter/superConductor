# REVIEW r350 — gate `24REPORT-P1`'s wire integration: `gates/report-scoped-wire`

## Context — which phase, and why this finding

Arc slot 2. Acceptance debt first (§2 of this slot's own addendum): the arc's regular reviewer round
(`8270d97e9`, r349) already accepted `24CODE-P67`'s `G-AMW-a` mutant pass — nothing else was green-with-
mutants-owed or broken-mutants this round. "Keep the builder fed": counting units whose gate is RED and
waiting for the builder, only `24GROUND-P66` amendment #6 (gated r346, `c772397f2`) qualified — I checked
`24GROUND-P61` first since its own `OPEN-FINDINGS.md` row body still reads "Not yet ACCEPTED," but that
text is stale: git history (`2b8a46232`, r317) and `gates/grounding-frame-clause-boundary/CONTRACT.md`'s
own change log (#6, #7) show it and its FCB-11/FCB-12 follow-on were both accepted and closed well before
this round — the ledger row was never updated to say so. So exactly one RED unit was waiting, fewer than
the slot's threshold of two, so I authored the next one rather than stopping.

Choice of unit, per `ADDENDUM.md` §4: `24REPORT-P1` (FEATURE-rank, below any HIGH) is the only queued,
actionable feature work with a concrete next step already recorded — `gates/report-scoped-retrieval`'s own
CONTRACT (§5 residual 1) explicitly deferred the wire integration to "a round that starts with it" and left
a detailed recommended shape so it would not be re-derived. No HIGH finding was actionable-and-unblocked
this round that this would displace (the live grounding/SERVE/GUARD HIGH items I checked are each either
already gated-and-builder-owed, operator-live-act-blocked, or SwiftUI/Track-B).

## What I did

1. Read `cmd/scd/verbs.go` (`handleAsk`/`handleReport`, `streamAnswer`/`streamReport`, `retrieveKnown`,
   `verbEngine`) and `cmd/scd/verbs_prod.go` (`queryAwareRetrieve`/`retrieveFunnel`) to confirm, by reading
   rather than assuming, that none of them carry a `documents`/scope concept today, and `services/knowledge`
   (`RetrieveQuery.DocIDs`, `RetrieveDenseScoped`, `DistinctDocIDs`) already does — `G-RSR`'s own frozen
   layer, reused here, not re-gated.
2. Wrote `gates/report-scoped-wire/CONTRACT.md`: finding, scope (wire layer only, not `24REPORT-P2`/`P3`),
   frozen additive signatures (`verbEngine.retrieveScoped`/`knownDocIDs`, `retrieveKnown`'s new `docIDs`
   parameter, `streamAnswer`/`streamReport`'s new parameter, the `documents` wire field on both verbs'
   request structs), six properties (`RSW-1`…`RSW-6`) plus one builder-latitude safety requirement
   (`RSW-7`, a nil-scoped-seam guard the fixture harness cannot drive directly — recorded as a mutant
   obligation at acceptance instead), harness, fixture reuse, residuals, and the owed mutants.
3. Wrote `gates/report-scoped-wire/g_rsw_report_scoped_wire_test.go` — black-box HTTP, the
   `gates/verb-injection`/`gates/ask-dispatch` idiom (clean clone, `just run SCD_BUILD_TAGS=gate`, real SSE
   over the real wire, never a proxy). Reuses the existing `fixtureCorpus` verbatim (five chunks, five
   distinct `DocID`s already present) — no new fixture row, respecting `G-RSR` CONTRACT §1's own warning
   that this file is a shared dependency of roughly a dozen ACCEPTED units at an exact chunk count and
   selectivity boundary. Probe question `"gate scoped-retrieval probe"` checked at authoring against every
   existing `gateAskedAbout` keyword in `verbs_gate.go` — no collision.
4. Ran it and iterated once on a real test bug (not a product defect): `RSW-6`'s byte-identical regression
   check initially compared raw envelopes including the `thread` field, which is a fresh random id on every
   request carrying no `thread` field (L3.7) — unrelated to this unit, and it made the check fail for a
   reason that had nothing to do with `documents`. Fixed by normalizing (`delete(m, "thread")`, re-marshal —
   `encoding/json` sorts map keys, so the comparison stays deterministic) before comparing.
5. Confirmed RED at authoring, run sequentially (`-p 1 -parallel 1`, avoiding a port-contention flake I hit
   once running all four in parallel — a `just run` boot failure unrelated to this gate, re-run clean):
   ```
   go test -tags gate -run TestGRSW -v -p 1 -parallel 1 ./gates/report-scoped-wire/...
   --- FAIL: TestGRSW_AskScope        (RSW-2: wrongly-scoped request still admits `measured`)
   --- FAIL: TestGRSW_ReportScope     (RSW-4: same, on /v1/report)
   --- FAIL: TestGRSW_UnknownDocIDRefuses (RSW-5: unknown id served `ungrounded`, not refused)
   --- PASS: TestGRSW_AbsentVsEmptyByteIdentical (RSW-6: correctly green already — the field is simply
                                                   unread today, so absent and empty are trivially
                                                   identical; stays green after the fix too)
   ```
   `RSW-1`/`RSW-3` (the correctly-scoped-still-admits half) are asserted inside the same two test functions
   as `RSW-2`/`RSW-4` and did not themselves fail — today's unscoped behaviour already admits the known
   chunk, so that half is a non-regression assertion riding along, not a second RED. The compile step
   (`go vet -tags gate`) is clean: this gate is black-box HTTP, so it does not reference any not-yet-built
   Go symbol and was never going to be compile-RED — it is runtime-RED, the same posture `gates/verb-
   injection` itself has.
6. Regression + integrity checks, all green:
   - `CGO_ENABLED=1 go build ./...` — clean.
   - `sh scripts/citations.sh --check` → `violations=0` (567 lines before/after my `OPEN-FINDINGS.md` edit).
   - `sh scripts/lineage.sh --check` → `violations=0`.
   - `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
   - `just tripwire` → deterministic subset GREEN.
7. Appended an acceptance-shaped note to `24REPORT-P1`'s own `OPEN-FINDINGS.md` row recording the new gate
   (row stays `OPEN` — only the retrieval-layer sub-scope was ever `ACCEPTED`; the wire-integration residual
   is now gated, not yet built).

## The builder's HOLES

None — no builder report exists for this unit yet; it is new, gate-first work.

## Anything the builder was right about

N/A this round (acceptance work belonged to r349, not this round).

## My own errors, named

The `RSW-6` byte-comparison bug described in step 4: I wrote the regression check against the raw SSE
payload before accounting for `thread`'s per-request randomness, which would have made a correct fix look
broken (a false RED that was never about `documents` at all) had I not caught it by actually running the
gate before freezing it. Caught and fixed before this unit was committed, not after.

I did not add a fixture-level test for `RSW-7` (the nil-`retrieveScoped`-seam safety guard) because the
black-box harness always boots a binary that, once built, wires both new seams — there is no way to drive
a nil seam through a compiled fixture binary without either a second build mode or touching the binary's
own wiring code, either of which is more invasive than the property is worth at this layer. Recorded as a
named residual (§5 item 4) and a mutant obligation (§6 item 4) instead of silently dropping it or faking a
fixture arm that would not actually exercise the real guard.

## Next

`gates/report-scoped-wire` is RED, frozen, builder work owed. `24GROUND-P66` amendment #6 (gated r346)
stays builder work too — two RED units now wait, at this slot's own stopping threshold, so the NEXT arc-
slot-2 round should write the one-line "builder is fed" note rather than gating a third, per this slot's
own rule. `24REPORT-P2`/`P3` are untouched, as is `24CODE-P63` (informational) and `24TEST-P2`/`P3`
(builder one-liners, no reviewer action owed).
