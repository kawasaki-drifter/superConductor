# REVIEW r329 — arc slot 2: gate `24GROUND-P64` (clause-split under-cap), `gates/grounding-absence-cap`/`-scope` amendment #2

## Phase (arc slot 2, ADDENDUM §"Arc slot 2")

Acceptance debt (phase A/B) was clear after r328 (`8996ad767`, `gates/corpus-chunk-parity` accepted,
3/3 mutants RED, independently re-verified). Counted RED-and-unbuilt gated units before touching phase
C: **zero** — every recently-authored gate in `gates/` is either accepted (mutant-passed) or still
green-pending-builder-pickup from an earlier round with no `go test` failures at HEAD. Fewer than two,
so phase C (gate the next unit) applies.

**Which finding, and why.** `OPEN-FINDINGS.md` row `24GROUND-P64` (HIGH, filed by the prover two commits
before this session started, pass 224, `b32cd8c00`) is unblocked (not HELD, not routed to
`AWAITING-OPERATOR`) and is the newest finding in the active grounding stream the v1-dogfood pin
(`ops/conductor/ADDENDUM.md`, 2026-10-12 18:14) names as preempting everything else while it stays open:
"a new over-admission finding... still preempts." `24GROUND-P64` is the mirror of that language — an
under-admission that reopens the exact `docs/00` §3 IMMUTABLE fabrication guarantee `24GROUND-P58` was
filed to protect, through the clause-split mechanism `24GROUND-P63`'s own accepted fix (`a3c2fde5a`,
`02cb3d620`) introduced. Per ADDENDUM §4 (HIGH before MED before LOW, among actionable findings), this
outranks everything else currently open, including `24SERVE-P4` (MED, filed the same pass) and the
`L3.7`/library-read pins, both of which are already fully built and accepted (confirmed: `gates/L3.7`'s
T1-T10 all closed by r311, `78b494132`; `24SERVE-P1`-`P3` all closed per recent commits) — those pins are
stale, not live work.

## The defect, independently traced before gating (not taken from the finding row's own text)

Read `cmd/scd/attribute.go:333-363` (`assertsAbsence`/`absenceClauses`/`clauseAssertsAbsence`, the
`24GROUND-P63` fix accepted this window). Confirmed by hand-tracing both of the finding's own example
sentences through the per-clause OR the fix introduced:

- `"Looking at the documents provided, no successor to the appliance is mentioned."` splits on the comma
  into `"Looking at the documents provided"` (self-reference marker present, no absence-verb shape) and
  `" no successor to the appliance is mentioned."` (passive absence-verb shape present, no self-reference
  marker). Neither clause carries BOTH axes, so `clauseAssertsAbsence` is false for both and
  `assertsAbsence` returns false — the cap does not fire, reopening (a)'s own live-measured shape.
- `"No successor to the appliance is mentioned, according to the documents provided."` — same failure,
  axes split the other way across the comma.

This confirmed the finding's own diagnosis directly against the real function rather than assuming it,
and confirmed the fix `24GROUND-P63` shipped (requiring both axes in the SAME clause) is exactly what
creates this new gap: it closes the over-cap direction (f) while silently assuming a corpus-silence
claim never splits its own self-reference out of the absence verb's clause — an assumption every (a)-(c)
fixture satisfies by construction and no fixture in either unit tests against.

## What I authored

Amendment #2 to both sibling CONTRACTs (frozen-gate amendment, reason recorded in each file per `docs/03`
discipline — a fresh HIGH finding against the mechanism, same as amendment #1's own precedent):

- **`gates/grounding-absence-cap/CONTRACT.md`** — two new fixture sentences (§2, eleventh/twelfth
  appended to `fixture-known-2`), two new gate rows `G-ABSCAP-g`/`-h` (§3: fronted-adjunct split,
  trailing-qualifier split — both must still cap), updated residual note (§4), changelog row 2.
- **`gates/grounding-absence-scope/CONTRACT.md`** — the mirror pair on `absenceScopeNounRE`'s own
  structural mechanism rather than `G-ABSCAP`'s literal marker list (thirteenth/fourteenth, and now last,
  appended sentences), `G-ABSSCO-g`/`-h`, same residual/changelog updates.
- **`gates/grounding-absence-cap/g_abscap_test.go`** — `selfRefPassiveFrontedSplit`/
  `selfRefPassiveTrailingSplit` consts, `TestGABSCAPg_FrontedAdjunctSelfReferenceStillCapped`,
  `TestGABSCAPh_TrailingQualifierSelfReferenceStillCapped` (both reuse the existing `assertCapped`
  helper — the assertion is identical in shape to (a)-(c), only the claim text differs).
- **`gates/grounding-absence-scope/g_absscope_test.go`** — the mirror pair, `scopeDeterminerFrontedSplit`/
  `scopeDeterminerTrailingSplit`, `TestGABSSCOg_...`/`TestGABSSCOh_...`.

**Did not touch `cmd/scd/verbs_gate.go`** (the `//go:build gate`-only fixture/scripted-model source) —
per this repo's own established convention (`1f4f9caad` → `a3c2fde5a`, amendment #1's own gate-then-build
split), the reviewer's CONTRACT specifies the fixture text and the test asserts against it by exact
string match; appending the sentences to the fixture chunk and wiring the scripted-model claims is
builder work, same file, same discipline, every prior amendment to this pair of units.

## Confirmed RED at authoring, no regression

```
$ CGO_ENABLED=1 go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/... -v
--- PASS: TestGABSCAPa/b/c/d/f_...        (unchanged, all five still green)
--- FAIL: TestGABSCAPg_FrontedAdjunctSelfReferenceStillCapped   (RED by construction — fixture not built)
--- FAIL: TestGABSCAPh_TrailingQualifierSelfReferenceStillCapped
--- PASS: TestGABSSCOa/b/c/d/f_...        (unchanged, all five still green)
--- FAIL: TestGABSSCOg_FrontedAdjunctSelfReferenceStillCapped
--- FAIL: TestGABSSCOh_TrailingQualifierSelfReferenceStillCapped
```

Each new failure is the harness's own "HARNESS BROKEN (or not yet built)" branch — the scripted model
does not yet propose the new claim text — not a panic or a compile error, confirming the gate fails for
the right reason and will compile and pass once the builder appends the two sentences per unit and wires
the corresponding claims.

## What this does not freeze (recorded in both CONTRACTs' §4, not hidden)

(g)/(h) cover two of (f)'s own three named clause arrangements (leading, trailing), on the under-cap
side only. Not exercised by this amendment: the semicolon-separated independent-preceding-clause
arrangement `24GROUND-P63` §4 already named, and the direct over-cap mirror of (f) itself with the
self-reference clause trailing instead of leading. The finding's own suggested fix direction (self-
reference defaults to claim-wide unless a competing named-sub-artifact signal is in the governing clause)
is recorded as the finding's suggestion, not a requirement either CONTRACT imposes — no mechanism frozen,
consistent with every prior amendment to this pair.

## Where prior rounds were right

`24GROUND-P63`'s own fix (`a3c2fde5a`) is not wrong — the per-clause OR is the correct answer to the
over-cap direction it was built for, and (a)-(c)/(d)/(f) all still pass unmodified against it. This is a
new gap the fix's own construction opens one level over, not a flaw in what it already closed.

## Commands run (commit discipline)

```
CGO_ENABLED=1 go vet -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...   clean
CGO_ENABLED=1 go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...   5 PASS, 2 FAIL (new, RED by construction) per unit
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
```
