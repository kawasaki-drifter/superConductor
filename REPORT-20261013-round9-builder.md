# REPORT — builder, round 9, 2026-10-13

## Orientation

`git symbolic-ref --short HEAD` → `main`. HEAD at session start: `a6cdf061c` ("REVIEWER r284:
re-author gates/grounding-projection (G-PRJ-w/a/d) and gates/grounding-frame-class (G-FRC-w) against
D-30 bind 3's now-applied downgrade_reason field; file D-37 for grounding-veto-coverage's separate
out-of-scope case"). This was exactly the unblocked unit round 8's own report (`REPORT-20261013-round8-
builder.md`) predicted: "the reviewer re-author G-PRJ-w/G-PRJ-a/G-FRC-w against [downgrade_reason]
first, then the builder wires it" — r284 did that; this round is the wiring.

## What was built

Wired `docs/07-APP-API.md` §4 rev 3's `downgrade_reason` field (`D-30` bind 3) end to end:

- **`api/grounding/grounding.go`**: `Claim.DowngradeReason string` — dual-purpose like `Class` (an
  input-claim candidate-reason HINT from `attribute()`'s door-2 upgrade path; an emitted-claim FINAL
  reason set only when `AssembleAnswer` actually downgrades).
- **`api/grounding/support.go`**: `DowngradeReasonFor(reason string) string` maps the existing internal
  `zeroReason` diagnostic onto docs/07's closed wire set — only `frameGuard`→`"frame"` and
  `adjunctGuard`→`"adjunct"` map to anything; everything else (content-floor, entity-guard, non-
  entailment/contradiction, truncation) maps to `""`. Added `ChunkBacksClaimWithFallbackDocScopedReason`
  / `WholeChunkBacksClaimWithFallbackDocScopedReason`, asked ONLY on the refusal path (so the common
  case pays no second entailer call) — see the HOLES/design-decision note below on why these are
  siblings rather than signature changes to the existing functions.
- **`services/agent/backing.go`**: `backs()` now returns a third value, `reason`, fetched via the
  Reason-suffixed sibling only when the plain call already refused. `keptCitations()` returns a fourth
  value, `downgradeReason`, the first wire-mapped reason among the claim's refused citations (door 1).
- **`services/agent/answer.go`**: `AssembleAnswer` sets `emitted[i].DowngradeReason` only on the
  branch that downgrades `measured→ungrounded`, from `keptCitations`' reason or, failing that,
  `attribute()`'s own door-2 hint.
- **`services/agent/report.go`** / **`compose.go`**: updated call sites for the new return arities; no
  behavioural change (the report path replaces an ungroundable line's text with the literal `UNKNOWN`,
  so the field has nothing to attach to there).
- **`cmd/scd/attribute.go`**: `scoreCandidates`/`attributeByArgmax` now also return the first candidate's
  wire-mapped reason across the pool (door 2); `attribute()`'s `!ok` branch sets `c.DowngradeReason`
  before discarding the self-citation.
- **`cmd/scd/verbs.go`**: `proposedClaim.DowngradeReason` (no json tag, set by `attribute()`, mirrors
  the existing `UnverifiedCitations` idiom exactly); `wireClaim.DowngradeReason` (`json:
  "downgrade_reason,omitempty"`); `toClaims`/`toWireClaims` carry it; `servedOnly` now serves a claim
  when `Class == Measured` **or** `DowngradeReason != ""` — CONTRACT §2a's anti-refusal floor.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-projection/... ./gates/grounding-frame-class/...
```
Both green, all arms (`GPRJw/a/b/c/d/e/f/g/h`, `GFRCa/b/c/d/e/r/w`) PASS against the real fixture
binary from a clean clone.

## Design decision worth recording (not a HOLE, but the reasoning a later pass should not have to
re-derive)

My first implementation changed the SIGNATURE of the existing `ChunkBacksClaimWithFallbackDocScoped`/
`WholeChunkBacksClaimWithFallbackDocScoped` in place (going through the score path unconditionally).
That reds `gates/antipattern`'s `TestA03Ledger_TheStandingSetIsFrozen` — not a REGRESSION in the
product, but a real zero-production-caller orphan the ledger is designed to catch (its own frozen
comment names the exact precedent: `24RETR-P20` added `*Reason`-suffixed siblings and left the plain
`ChunkEntailmentScoreWithFallbackDocScoped`/`WholeChunkEntailmentScoreWithFallbackDocScoped` as
ledger-registered accepted orphans). Since I cannot write to `gates/` to register a new ledger row (and
the commit hook hard-blocks on a red tripwire regardless of intent), I instead kept the PLAIN functions'
exact original bodies/signatures (same call graph, same behaviour) and added the `*Reason` siblings as
a SEPARATE, genuinely-called addition: `backing.go`'s `backs()` calls the plain function first (as
production already did) and asks the `*Reason` sibling ONLY when it already refused. Net effect: zero
new exported-symbol orphans, `gates/antipattern` stays at its frozen 32 entries, and the common
(backed) path pays no extra entailer call — only a refused claim (already the rarer, already-costly
path) pays one extra score computation to learn why.

## HOLES

1. **`24CONF-P45` filed** (this round): running the sibling-gate regression sweep
   (`./gates/grounding-support/... ./gates/grounding-veto-coverage/... ./gates/provenance-class-closure/...
   ./gates/L3.8/... ./gates/L3/...`) after greening my own two units turned up a FIFTH casualty of the
   same `servedOnly` collision: `gates/provenance-class-closure`'s `GPCCw`. Traced, not assumed: its
   witness is downgraded by `closeClass` (a non-canonical `"Measured"` class token, `24GROUND-P13`'s own
   subject) — a FOURTH mechanism, distinct from `D-37`'s `G-VCV-w` (base contradiction) and from all
   three families `downgrade_reason` names. Confirmed pre-existing via `git show
   a6cdf061c:cmd/scd/verbs.go` (the unconditional B7 strip, unchanged until my own commit) — not
   introduced by this round's wiring, simply never swept (`D-37`'s own "full affected-unit sweep" caught
   `G-VCV-w` but not this unit). Filed as `24CONF-P45` in `OPEN-FINDINGS.md`, reviewer lane, same shape
   as `D-37`: a product-API judgment call (fourth `downgrade_reason` member, vs. a correction to this
   unit's own frozen disposition, vs. a separate out-of-scope case) this lane may not make unilaterally.
2. **Also RED in the same sweep, already known and NOT this session's regression**: `gates/L3.8`'s
   `TestGL38X10d`/`TestGL38X10i` (`refused_claims=5, want 3`) — this is `24GROUND-P47` /
   `24GROUND-P47-READING`, filed 2026-10-12, bisected to `5a80379bd` (the `24GROUND-P41` frame/adjunct
   hoist), unrelated to `downgrade_reason`. The exact failure numbers (`refused_claims=5, want 3`)
   match that row's own prior measurement byte for byte, confirming this round's wiring did not shift
   it. `24GROUND-P47-READING`'s own open question — "say whether the two witnesses are now 'downgraded,
   text still served' rows under docs/07 rev 3's downgrade_reason" — is now answerable: yes, both of
   X10d/X10i's two frame-stripped fixture claims now reach the served array with
   `downgrade_reason="frame"` rather than being silently stripped; the refusal COUNT itself is
   unchanged by that (`partiality()` already counted them before `servedOnly` ran). Not re-filed; the
   existing rows already have the reviewer-lane disposition question recorded.
3. One environmental flake this round, not a product or gate defect: `just tripwire`'s first run hit
   `TestG12j_ReadContainedByEnforcement` ("orphan-scratch fixture... could not be torn down... Bad file
   descriptor") — a stray `hdiutil` RAM-scratch disk image on this shared box, the same class
   `24TRIP-P28` already documents. Confirmed transient: `go test -tags 'gate livegate' -count=1 -run
   TestG12j_ReadContainedByEnforcement ./gates/L1.2/` passed cleanly on direct re-run, and the
   subsequent full `just tripwire` was clean.

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                          -> clean
CGO_ENABLED=1 go vet ./... && go vet -tags gate ./...                 -> clean
CGO_ENABLED=1 go test -count=1 ./api/grounding/... ./services/agent/... ./cmd/scd/...
  -> clean except the pre-existing, already-filed 24TEST-P1 (shared-$TMPDIR flake, unrelated)
sh scripts/citations.sh --check        -> CENSUS: cited=444 resolving=439 violations=0
sh scripts/lineage.sh --check          -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     -> ok
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/
  -> ok (32 entries, unchanged)
just tripwire                          -> deterministic subset GREEN (LIVE/unbuilt unchanged)
```

## Commits

- `e466f1949` — the `downgrade_reason` wiring itself.
- `9b233f7aa` — `24CONF-P45` filed in `OPEN-FINDINGS.md`.

## Outcome

Both units `D-30` bind 3 named (`gates/grounding-projection`, `gates/grounding-frame-class`) are green
against the real binary. `24CONF-P34`/`24CONF-P35` are closeable at the reviewer's acceptance (not
closed here — builder does not close reviewer-lane rows). No further builder work is unblocked this
round: the next steps are all reviewer-lane — the mutant pass accepting this wiring, and a ruling on
`24CONF-P45` (and the still-pending `D-37`) deciding whether `G-PCC-w`/`G-VCV-w` extend the
`downgrade_reason` set or are separate out-of-scope cases.
