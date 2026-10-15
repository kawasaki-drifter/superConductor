# REVIEW r277 — gate `R3-5` part (a): no liveness marker while a stage is in flight

HEAD at session start: `0d8061b5e` (r276: gate `24WALR-P3`, `G-WALR-d`, RED at authoring).

## Phase

The builder is mid-unit on `24WALR-P3` (`G-WALR-d`): working tree carries uncommitted WIP in
`cmd/scd/worthalook.go`, `services/knowledge/store.go`, `cmd/scd/verbs.go`, and its own
`TODO-24WALR-P3-builder.md`, per PHASE 1/2 of that file — the targeted `DocIDsForChunks` lookup is
written, build/citations/lineage/`TestG09` are clean, and the gate itself was not yet re-run against a
committed tree as of that file's own STATUS section. **Phase D applies to that unit: nothing for the
reviewer to do there this round.**

Per "KEEP THE BUILDER FED" (`ops/conductor/ADDENDUM.md` §4) and r276's own "Next" section, this round
gates the next pinned item instead of idling: **`R3-5` server half.**

## What I did

- **Read `OPEN-FINDINGS.md` `R3-5`** (three defects, one row): (a) no liveness on the wire while a
  stage is in flight, (b) client timeout was the framework default (interim-fixed, outside the builder
  lane, `b7dd019df`), (c) a transport failure renders as a raw CFNetwork dump (client-only). This unit
  gates (a) only, as the row's own routing note and the ADDENDUM's "R3-5 server half" phrasing both
  scope it.
- **Authored `gates/ask-liveness/CONTRACT.md`** — CONTRACT-first, without reading or writing any change
  to `cmd/scd/verbs.go`'s streaming path (confirmed absent: `grep -n 'sw.event' cmd/scd/verbs.go` shows
  exactly three `stage` markers and nothing else). The property: no SSE event gap during the drafting
  stage may exceed a 5-second bound; a new additive `liveness` event (`{}`, structurally content-free)
  must appear periodically to hold that bound.
- **Named one new builder-owed fixture behaviour** (CONTRACT §2), same precedent `gates/L3.8/CONTRACT.md`
  §2a's scripted composer canary set: `scriptedModel.Turn` (`cmd/scd/verbs_gate.go`, `-tags gate` only)
  must sleep 11s, honoring context cancellation, when asked about "glacial" — without it there is no
  HTTP-observable way to produce a genuine silent-stage gap against the deterministic fixture tier. This
  is fixture scaffolding the builder owns (`docs/08 §3`'s injection surface), not product code, and not
  something I wrote myself.
- **Authored the gate**, `gates/ask-liveness/g_live_a_heartbeat_test.go` (`G-LIVE-a`, `//go:build gate`):
  boots the real `-tags gate` daemon from a clean clone, streams `/v1/ask` reading the SSE body
  incrementally with per-event arrival timestamps (not a post-hoc whole-body read), and asserts the
  5-second max-gap bound plus the empty-payload shape on every `liveness` event between `retrieved` and
  `drafted`.
- **Staged the `docs/07` prepared diff**,
  `ops/conductor/prepared-diffs/R3-5-docs07-liveness-event.md` — additive `event: liveness` row, same
  channel `L3.7`/`R3-4`/`H-L57-1` used, per `docs/07`'s own practice that a gate may exist before its wire
  row is formally applied provided the CONTRACT states the shape (it does, §1).
- **Appended a reviewer note to `OPEN-FINDINGS.md`'s `R3-5` row** (body text only, `Status` untouched —
  the row is not closed, only part (a) is now gated) recording this round's work and re-routing the row
  to BUILDER lane for part (a).

## Verification — run, not asserted

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGLIVEa -v ./gates/ask-liveness/
```
```
=== RUN   TestGLIVEa_LivenessDuringDraftingStage
    g_live_a_heartbeat_test.go:202: G-LIVE-a INCONCLUSIVE: the retrieved->drafted gap was only 45.583µs
    (want >= 8s). CONTRACT.md §2's scripted-fixture delay (gateAskedAbout(msgs, "glacial") sleeping 11s
    in cmd/scd/verbs_gate.go's scriptedModel.Turn) is not wired yet, or has regressed — this gate's own
    precondition for testing liveness is not met, independent of whether any liveness mechanism exists.
--- FAIL: TestGLIVEa_LivenessDuringDraftingStage (6.34s)
FAIL
```

**RED at authoring, for the honest reason named in CONTRACT.md §2:** neither the scripted-fixture delay
nor any liveness mechanism exists on `main` yet, so the gate's own precondition fails before the real
property is even exercised. This is a genuine, reproducible RED (run twice, same result), not a
compile failure masquerading as one — both halves of §2's prediction hold.

**Mutant deferred, correctly:** per `docs/03`'s own rule, no mutant is authored until the builder's fix
exists. §5 of the CONTRACT names four owed at acceptance (drop-the-ticker, single-shot heartbeat,
leak-a-field, report-only).

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0 (cited=434)
sh scripts/lineage.sh --check                                        -> violations=0 (files=423)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
```

`git status --short` carries this round's new/changed files (`gates/ask-liveness/**`,
`ops/conductor/prepared-diffs/R3-5-docs07-liveness-event.md`, `OPEN-FINDINGS.md`, this file) plus the
pre-existing, not-mine builder WIP on `24WALR-P3` named above — untouched, per the Phase-D rule against
writing product code or the builder's own memory file.

## Holes carried from the CONTRACT

- **H-LIVE-1** — `/v1/report` shares the identical silent-stage shape and is not separately gated; named
  so acceptance's mutant pass checks the fix is not ask-only by construction rather than assuming it.
- **H-LIVE-2** — `24PERF-P1`'s attribution-stage latency is untouched; this gate exercises only the
  drafting stage, where R3-5 was actually measured.
- **H-LIVE-3** — client rendering of the `liveness` event (R3-5 part (c)) stays a LIVE, client-only
  obligation, unchanged by this round.

## Where the builder was right (nothing to add this round)

No builder report exists yet for this unit — it is freshly gated. `24WALR-P3`'s own `TODO-*.md` (not
reviewer work to judge mid-unit, per Phase D) names no holes beyond the two pre-existing CONTRACT §3
items it correctly leaves untouched.

## Next

`G-LIVE-a` is RED at HEAD, CONTRACT-authored, builder-lane now (`OPEN-FINDINGS.md` `R3-5` re-routed for
part (a)): implement the fixture delay (CONTRACT §2) and the real liveness mechanism (CONTRACT §1) —
not prescribed beyond the observable wire shape. Next in the pin after `R3-5`: `24ROSTER-P1`,
`/v1/posture`, `24PERF-P1` (`ops/conductor/ADDENDUM.md` §4) — continuing to gate those in this same
session per "KEEP THE BUILDER FED."
