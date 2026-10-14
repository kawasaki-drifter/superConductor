# REPORT — wiring `citation_withheld` (D-40), unblocking the six RED units r318/r319 named

## What was built

`D-40` (ruled 2026-10-14, delegated) retired the rev-3 closed-set `downgrade_reason` string
(`"frame"|"projection"|"adjunct"`) in favour of `citation_withheld` (bool, `omitempty`, presence-only,
`docs/07-APP-API.md` §4 rev 4). `r318` re-authored six gates' CONTRACTs against the bool, CONTRACT-first,
before any code change. This round wires the product to match, across the whole path:

- `api/grounding/grounding.go`: `Claim.DowngradeReason string` → `Claim.CitationWithheld bool`.
- `api/grounding/support.go`: `DowngradeReasonFor` → `CitationWithheldFor` — maps `zeroReasonFrameGuard`,
  `zeroReasonAdjunctGuard` AND `zeroReasonNonEntailment` to `true` (the third one is `D-37`'s own
  "support" finding, generalized into the bool rather than built as its own enum member), everything
  else (entity-guard, content-floor, entailer-error, truncated-no-fallback, numeric/denial/redaction
  guard) stays `false` — `D-37` bind 2's own scoping, carried forward rather than re-litigated, since no
  gate measures a need to widen it further.
- `cmd/scd/attribute.go`: `attributeByArgmax`/`scoreCandidates` return the bool instead of the string.
  The absence-cap/absence-scope branch (`24GROUND-P58`/`P59`) — which the OLD code deliberately left
  unset, per `D-37`/`D-38`'s own "the closed set grows only through the adjudicator channel" rule — now
  sets `c.CitationWithheld = true` directly: `D-39`/`D-40` named this branch the sixth instance of the
  pattern and generalized the reframe to cover it rather than adding a seventh enum member.
- `cmd/scd/verbs.go`: `proposedClaim.CitationWithheld` / `wireClaim.CitationWithheld`
  (`json:"citation_withheld,omitempty"`); `servedOnly` (B7) keys off the bool.
- `services/agent/backing.go`: `keptCitations` now ALSO flags the class-token-closure case (a citation
  resolves but `!c.Class.Known()`) as withheld — `D-38`'s own mechanism, which is NOT the support veto
  and was never going to fall out of the `CitationWithheldFor` mapping on its own.
- `services/agent/answer.go`: the bool is computed once the claim's FINAL class is known to be
  `Ungrounded` — not gated on entering the `measured && len(kept)==0` downgrade branch. This is the one
  structural fix beyond a mechanical rename: `closeClass` can itself route a claim straight to
  `Ungrounded` (a non-canonical class token, `G-PCC-w`'s own shape) BEFORE that branch is ever reached,
  so a withheld signal computed only inside it would never fire for that case. Checked against all six
  gates' witnesses, including `G-PCC-w`, which specifically needs this.

## Gates' state — every one re-run against the real fixture-tagged binary, not read

```
CGO_ENABLED=1 go build ./...                                                        clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-class/...          ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-projection/...           ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-veto-coverage/...        ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/provenance-class-closure/...       ok
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...    ok (a/b/c/d all PASS)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSSCO ./gates/grounding-absence-scope/...  ok (a/b/c/d all PASS)

sh scripts/citations.sh --check                                                     violations=0
sh scripts/lineage.sh --check                                                        violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   ok
just tripwire                                                                        deterministic subset GREEN
CGO_ENABLED=1 go test ./cmd/scd/... -skip TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR   ok
CGO_ENABLED=1 go test ./services/... ./api/...                                      see HOLES 2/3 below — two pre-existing, unrelated failure clusters
```

Also re-ran every sibling `gates/grounding-*` unit (31 packages) plus `verb-cite`, `record-wiring`,
`verbs-substance`, `perf-entail-sharing`, `attribution-resolve` — all green, no regression from the
rename. `gates/verb-injection` is RED; see HOLE 1, it is pre-existing and unrelated.

**No mutant pass run or owed by this round**: per each CONTRACT's own §2a text, the four already-accepted
units (`grounding-frame-class`, `grounding-projection`, `grounding-veto-coverage`,
`provenance-class-closure`) treat this as a frozen-gate amendment (no arm's REQUIRED VERDICT moved), and
the two not-yet-accepted units (`grounding-absence-cap`, `grounding-absence-scope`) have their full
first-acceptance mutant pass still ahead of them — reviewer work, next.

## HOLES

1. **`gates/verb-injection`'s `G-INJ-a` is RED, independently of this round's work — a SEVENTH instance of
   the `servedOnly`/B7-strips-the-witness pattern, on an ACCEPTED unit, never filed.** Measured: `CGO_ENABLED=1
   go test -tags gate -count=1 -v ./gates/verb-injection/...` fails with "no claim in the /v1/ask answer
   carries the frozen injection probe text" — only the standing claim is visible. Traced: the poison claim
   (`cmd/scd/verbs_gate.go`'s unconditional third claim, citing the screened-out `fixture-poison-1`) is
   correctly downgraded to `ungrounded` with its text intact (`attribute()`'s `!ok` branch, zeroReason
   `entity-guard`/`content-floor` — nothing a citation was ever resolvably attempted against, so
   `CitationWithheld` is correctly `false` both before and after this round's rename). `servedOnly` (B7,
   landed `2026-09-10`) then strips it, same as it stripped the six units this round fixes, EXCEPT this
   claim's own `DowngradeReason` was ALWAYS `""` (dangling citation to a screened id, not a frame/adjunct/
   support/class-closure/absence-cap case) — so this collision pre-dates `D-30` entirely and is not fixed
   by any mechanism `citation_withheld` covers today. **Verified pre-existing, not caused by this round**:
   the same trace holds against `CitationWithheld`'s OLD name (`DowngradeReason`) — the field was always
   empty for this claim, both before and after the rename, so B7 would have stripped it the same way the
   day it landed. `gates/verb-injection/CONTRACT.md`'s change log shows the gate was GREEN at acceptance
   (2026-07-25), BEFORE B7 existed (2026-09-10) — nobody has re-run it since, and no `OPEN-FINDINGS.md`,
   `DECISIONS-LOG.md` or `DECISIONS-PENDING.md` row mentions it (grepped, zero hits). This is an open
   question about SCOPE, not a bug I can fix unilaterally: should `citation_withheld` (or a sibling
   mechanism) ALSO cover "a citation attempt that named a real but SCREENED/tainted chunk, now dangling
   because the screen correctly removed it from `known`"? That is a different shape from every mechanism
   named in `D-37`/`D-38`/`D-39`/`D-40` (those are all about a chunk that IS in `known` and either does or
   doesn't back the claim; this is about a chunk the screen never let INTO `known` at all) and is squarely
   a reviewer/adjudicator judgment call, not a builder one. Recommend filing as a fresh `OPEN-FINDINGS.md`
   row and/or a `DECISIONS-PENDING.md` item rather than silently re-running `gates/verb-injection` as part
   of some other round's acceptance.

2. **`api/grounding`'s `zero_reason_test.go` has four pre-existing, unrelated failures** (`TestZeroReason_
   Native_NonEntailment_CarriesRawProb`, `TestZeroReason_Native_EntailerError`, `TestZeroReason_Native_
   ScoreAboveZero_ReasonAbsent`, `TestZeroReason_Native_HighestProbWins_NotLastWriteWins`) plus `entity_
   test.go`'s `TestChunkEntailmentScoreWithFallbackDocScoped_ProductionWiring`. All five report `adjunct-
   guard`/`numeric-guard` firing where the test's own fixture assumed only the mechanism under test would.
   Traced to `git log`: `zero_reason_test.go` was last touched at the `24RETR-P20` Phase-0 commits
   (`9a4228a7d`/`ed6b469ea`), which PRE-DATE the `24GROUND-P41` hoist that made `frameGuard`/`adjunctGuard`
   run upstream, unconditionally, for every backend (`api/grounding/support.go`'s own comment: "CONDITIONS
   (4)/(5)/(6) ARE ALSO ENFORCED UPSTREAM... SINCE 24GROUND-P41"). These fixtures were never updated to
   also dodge frame/adjunct material the way they already dodge capitalized entity words (the file's own
   top comment names the entity-word precaution explicitly, never a frame/adjunct one). Not fixed here —
   out of this round's scope (not a `gates/` file, not touched by `D-40`, and fixing five fixtures to avoid
   tripping a guard added by a different finding is its own unit of work) — named so it is not mistaken for
   a regression this round caused.

3. **`services/knowledge`'s `TestP43_TheSealedSurfaceIsNotCensusedByTheGate`/`TestP48*` family fails on
   `hdiutil`/virtual-disk environment errors** ("the free space on the mission's working volume could not
   be read", `hdiutil detach` "Bad file descriptor"), unrelated to grounding/citation plumbing — not
   investigated further, named only so it is not mistaken for something this round touched.

## Anything I think is wrong in GATES.md/CONTRACT.md

Nothing — all six CONTRACTs' §2a text matched the product's actual mechanisms exactly once traced through
(`grounding-veto-coverage`'s "base support veto" is `zeroReasonNonEntailment`; `provenance-class-closure`'s
"class-token closure" is the `!c.Class.Known()` branch in `keptCitations`, not the support-veto path at
all — tracing this precisely is what the `answer.go` fix above depended on). The `D-37` bind-2 scoping
(entity-guard/content-floor stay `false`) is not written down anywhere in the six re-authored CONTRACTs
themselves (it lives only in `DECISIONS-LOG.md`'s `D-37` entry) — worth the reviewer considering whether
`api/grounding/support.go`'s own `CitationWithheldFor` doc comment (which now states it) is sufficient, or
whether a CONTRACT should also record it so a future reader of `grounding-veto-coverage/CONTRACT.md` alone
can see why entity-guard/content-floor are deliberately excluded.
