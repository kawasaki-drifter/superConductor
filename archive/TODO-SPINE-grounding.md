# TODO — SPINE S.2 (grounding validation) + S.3 (provenance non-laundering)

Both target one package: `api/grounding`. Both unblocked (only dep is `api/envelope`, which exists
and is frozen at L2.1). Newest review `REVIEW-SPINE-accept.md` named S.2/S.3/S.4/S.6 as next buildable;
S.2/S.3 share a home so they build in one pass.

Contract: `gates/SPINE/CONTRACT.md` §S.2, §S.3. Gates: `gates/SPINE/s2/`, `gates/SPINE/s3/`.
No per-unit GATES.md — the frozen test files ARE the definition of done.

## Signatures to implement (frozen — do not deviate)

S.2 (`grounding.go`):
- `type Claim struct { Text string; Citations []string; Class envelope.Class }`
- `type KnownSet map[string]bool`
- `type Violation struct { ClaimIndex int; Reason string }`
- `func Validate(claims []Claim, known KnownSet) []Violation`

S.3 (`provenance.go`):
- `func Derive(inputs ...envelope.Class) envelope.Class`
- `func CanCiteAs(src, dst envelope.Class) bool`

## Behaviour (from CONTRACT + the gate assertions)

Validate — per-claim, each independently:
- MEASURED claim with NO citation ⇒ violation (per-claim, not per-answer). [G-S2a]
- ANY claim citing an id absent from `known` ⇒ DANGLING violation, whatever its class. [G-S2b]
- UNGROUNDED claim needs no citation; never flagged for lacking one. [G-S2c]
- inferred/computed citation duty is DELIBERATELY not frozen — do NOT flag them for a missing
  citation. Only `measured` must cite. [G-S2d has an inferred claim WITH a citation — passes]
- Empty `known` is NOT "everything valid": absent id ⇒ dangling. [Forbidden clause]

Derive — measured IFF every input is measured; any non-measured input taints. Never more
authoritative than the weakest source. Implement as a lattice meet with `measured` as top and
`ungrounded` as the floor for two distinct non-measured classes (a downgrade is never laundering;
only laundering UP is forbidden). Empty input ⇒ ungrounded. [G-S3a, G-S3b]

CanCiteAs(src, dst) == (src == dst) || (src == Measured). [G-S3c, G-S3d]

## Order
1. [x] Write `api/grounding/grounding.go` (S.2). `go test -tags gate ./gates/SPINE/s2/` — GREEN.
2. [x] Write `api/grounding/provenance.go` (S.3). `go test -tags gate ./gates/SPINE/s3/` — GREEN.
3. [x] Regression: D0/L2.1/L2.2/SPINE s1/s5 still green; `go build ./...` clean.
4. [x] Proved each gate bites: vacuous `Validate`→nil reddens s2; `Derive`→measured reddens s3.
5. [ ] Commit (explicit paths — never `git add -A`; reviewer's untracked gates must not be swept).
6. [ ] REPORT-SPINE-grounding.md with HOLES.

## HOLES
- **H1 — no `/v1/status` `exercised` consumer yet.** S.2/S.3 are pure library functions (like S.1's
  `Screen`/`Spotlight`). Their callers — the report writer / ANSWER path (L3) and the retrieval
  assembly (L2.5) — are unbuilt. Same posture the reviewer accepted for S.1 H2/H3: a pure layer
  becomes `exercised` where it is *called*, not by a ceremonial registration, and registering a fake
  `grounding` capability to force `exercised` would be a stub (docs/04). Deferred to L3/L2.5. NOT done
  on the `exercised` criterion until a real caller lands.
- **H2 — `Derive`'s result for two DISTINCT non-measured inputs is a design choice `docs/` does not
  pin.** The gate only asserts (a) any non-measured input ⇒ not measured, (b) all-measured ⇒ measured.
  It says nothing about `Derive(inferred, computed)`. I chose the lattice MEET with `ungrounded` as
  the floor, because a downgrade is never laundering and only laundering UP is forbidden. Defensible
  and safe, but unverified by any gate — flagged so it is not later read as a frozen decision. Ties to
  CONTRACT §S.2's recorded hole (inferred/computed citation duty unsettled).
- **H3 — S.2 does not flag an uncited `inferred` or `computed` claim.** This is deliberate and matches
  CONTRACT §S.2 ("the gate bites only where docs is unambiguous"). But it means an `inferred`
  conclusion presented with zero citations passes `Validate`. Whether inferred must name the measured
  material it reasoned from is the open design point CONTRACT flags for Dave before L3. Not a defect
  against the frozen gate; recorded so the boundary is explicit.
