# REVIEW-CODE-r39 — close `24CODE-P3`/`24CODE-P29`; open `gates/wire` + `gates/L5.8`

**Tree:** `surface/code`. **Phase:** reviewer, round 39. **Starting point:** `c7bfe0994` (OPERATOR
HAND's full `gates/code` sweep, PASS 51/51, at `70fff5ffe`) at `HEAD`.

## 1. Phase

The operator's hand's re-sweep landed clean since r38's repair. That satisfies `24CODE-P29`'s own
order ("the operator's hand then re-runs the full sweep; `24CODE-P28` and the unit cite THAT sweep
file") and `24CODE-P3` item 7's last open sub-item ("the full sweep... declaring L3.9 ready"). Phase
A/C by this role's own §2: close the finished ledger rows, then move to the next queued unit
(`BUILD-QUEUE.md`: `Q-L3.9` → `Q-L5.8`).

## 2. `OPEN-FINDINGS.md` — `24CODE-P3` and `24CODE-P29` CLOSED (`4c8b687b6`)

Cited `ops/conductor/SWEEP-CODE-20261013-1401.md` (commit `70fff5ffe`, run `c7bfe0994`): 51/51
mutants RED, zero NOT CERTIFIED, zero FAILED TO APPLY. `24CODE-P29`'s repair verification is now
fully discharged; `24CODE-P3`'s item 7 — the only sub-item still open after r25/r31/r33's prior
closures — closes with it, and the row itself closes. Noted in the row that the LIVE full-bait
mutant half of item 7 was independently satisfied back at r3/r25 (`G-L39-C4e`/`C5c` gated,
`m-c6-tool-reaches-apply` its mutant) rather than re-litigated.

Edit protocol followed: backed up before editing, line count unchanged (424 before/after),
`sh scripts/citations.sh --check` violations=0 before and after. **One self-inflicted near-miss,
named:** my first backup copy went to `.tmp-review/` inside the repo tree (the CLAUDE.md-suggested
`/tmp` path is outside this sandbox's allowed directories) and, left in place while I ran the
tripwire, tripped `TestG09_CitedFindingIdsHaveLedgerRows` — a scratch copy of `OPEN-FINDINGS.md`
citing real ids from a path the census doesn't recognize as the ledger itself. Deleted before
committing; recorded here because it is exactly the kind of self-caused red the standing rule ("run
the rot/tripwire check before advancing HEAD") exists to catch, and it did.

## 3. `gates/wire` — G-WIRE-e added (`13375d053`)

`docs/design/L3.9-L5.8-code-surface.md`'s "Units and order" names step 3, "Wire conformance," as its
own undone prerequisite to L5.8. Checked: all eight `/v1/code` routes are mounted in
`cmd/scd/main.go`, but `api/wire/wire.go`'s `routes` list — the single source the Swift client's
bundled copy and every response's `X-Wire-Version` header both derive from — names none of them.
Added `g_wire_code_routes_test.go` (`TestGWireE_ManifestListsCodeRoutes`), restating `docs/07` rev
3's eight routes independently of `api/wire` so the gate cannot be satisfied by a manifest that
echoes itself, and amended `CONTRACT.md` (table row + change-log entry, citing `BUILD-QUEUE.md`
Q-L3.9's own authorization to extend this unit for the new routes).

**Verified RED against the real binary** (first attempt hit a transient `just run` boot failure
under load from other lanes on the shared box — a `TestConcurrentHammer` process and several
resident `scd`/Ollama processes were running at the time; retried clean): `/v1/wire does not list
GET /v1/code`. The three pre-existing `gates/wire` gates re-ran clean alongside it (`go test -tags
gate -v ./gates/wire/...`, 3/4 PASS, the new one FAIL as expected) — no rot.

## 4. `gates/L5.8` — created, CONTRACT + G-L58-a (`6a0314e84`)

`Q-L5.8`'s own stated precondition ("the reviewer's wire-half exam still waits for `24CODE-P3` (1)
to (5)") is satisfied; `24CODE-P3` is now closed outright. First `gates/L5.8` unit, authored per
`BUILD-QUEUE.md`'s order ("the reviewer gates the wire half in Go... before the builder wires a
route" — read here as "before the SwiftUI is accepted," since the SwiftUI itself and the routes it
calls already exist per `TODO-L5.8.md`'s own checklist).

**Citation-first, not re-measurement:** before writing anything new, I read `gates/code/CONTRACT.md`
in full to find what S1–S8's wire-observable half already has a certificate for. Six of the eight
properties do (`G-CODEh`, `G-CODEu`, `G-CODEk`/`G-CODEy`/`G-CODEj`, `G-CODEn`) — `CONTRACT.md`'s own
scope table cites each rather than re-gating it, and names S2/S3/S7/S8 as rendering-only, LIVE-
accepted (`gates/L5` H1), consistent with how `gates/code/CONTRACT.md` already scopes out the wire
manifest as a separate unit.

**The one real gap, measured not assumed:** `grep -n "\.Serving\b" gates/code/*_test.go` has no hit
anywhere in the tree. Read why: every `gates/code` subtest boots `cmd/scd/code_gate.go`'s fixture
composition, whose router `open`/`available` closures are unconditional over a fixed in-memory blob
— `serving` can only ever read `true` there, by construction, so no existing gate could have
exercised the false state even if one had tried. `cmd/scd/code.go:781-797`'s own comment says this
field must be re-probed on every call, never cached, and S1's entire rail-entry decision is gated on
exactly this one field (`GET /v1/code` reporting `serving`) — the highest-leverage, least-tested
property in the whole unit.

**G-L58-a** drives three consecutive `GET /v1/code` calls — armed, disarmed, armed again, no restart
between them — against a new sentinel-gated lever the CONTRACT specifies but does not build
(`H-L58-2`, same family as the existing `codeReadArmSentinel`/`codeRecordArmFailSentinel` branches in
`code_gate.go`). The three-state sequence is deliberate: a two-state before/after check would also
pass a flag that only ever flips once at boot; three calls in one process lifetime is what actually
proves re-probe. **Verified RED against the real `gate`-tagged binary** for the expected reason — the
lever does not exist, so the armed call still answers `serving:true, model:"fixture-code"`.

Integrity checks after both gate additions: `CGO_ENABLED=1 go build ./...` clean,
`sh scripts/citations.sh --check`/`sh scripts/lineage.sh --check` both violations=0,
`go test -tags gate -run TestG09 ./gates/D0/` ok.

## 5. Where the builder (and the operator's hand) were right

- `REPORT-CODE-b37.md`'s own gap analysis was exactly correct about what was and wasn't builder work
  this cycle — it named `24CODE-P3` item 7 and `24CODE-P18`/`P21`/`P9` as not builder-actionable and
  every one of those calls holds up against what I found re-reading the same rows fresh this round.
- `REVIEW-CODE-r38.md`'s own "next actionable work" section named exactly this round's second and
  third tasks (`gates/L5.8`'s wire-half exam as "the next substantial reviewer task... fresh,
  unstarted work... belongs to its own round") — followed verbatim rather than re-derived.

## 6. My own errors, named

- The `.tmp-review/` backup near-miss, §2 above.
- Initially designed G-L58-a around corrupting the router's artefact at the OS level (the real
  Ollama-resident blob a live build would point at) before checking which composition the gate build
  actually wires. Reading `code_gate.go` first showed the fixture router is a fully in-memory closure
  with no file-backed blob at all — the corrupt-a-real-file plan would have risked a shared, ambient
  resource other lanes on this box depend on, for no reason, since there was nothing to corrupt that
  would have worked anyway. Caught by reading the composition before writing the test, not after.

## 7. Next actionable work

- **Builder: `H-L58-2`'s lever** (`cmd/scd/code_gate.go`'s `open`/`available` closures, sentinel-
  gated) — the next gated L3.9/L5.8 work, ahead of further `TODO-L5.8.md` SwiftUI rounds per this
  tree's own standing rule ("gated L3.9 work... comes first").
- **Reviewer, next round:** once G-L58-a is green, the mutant pass `CONTRACT.md` already names
  (hardcode `serving:true`; drop the re-probe so a second call still reads stale `true`).
- `24CODE-P9`'s race half and `24CODE-P18`/`P21` remain reviewer-first and ungated, unchanged from
  `b37`'s own accounting — not this round's or this unit's.
