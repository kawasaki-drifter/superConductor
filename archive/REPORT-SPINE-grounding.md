# REPORT — SPINE S.2 (grounding validation) + S.3 (provenance non-laundering) · 2026-07-17

Newest review `REVIEW-SPINE-accept.md` accepted S.1+S.5 and named S.2/S.3/S.4/S.6 as buildable next.
S.2 and S.3 share one home (`api/grounding`, per CONTRACT §S.2/§S.3) and depend only on `api/envelope`
(frozen at L2.1), so I built both in one pass.

## What I built

- **`api/grounding/grounding.go`** — S.2. `Claim`, `KnownSet`, `Violation`, and `Validate`. Per-claim
  validation: an uncited `measured` claim is a violation even when every other claim is cited; a
  citation to an id absent from the known-set dangles (whatever the class); an `ungrounded` claim needs
  no citation. `inferred`/`computed` are not flagged for a missing citation — CONTRACT §S.2 deliberately
  leaves that duty unfrozen, so the gate bites only the unambiguous cases. An empty `KnownSet` rejects
  (every citation dangles), never waves everything through.
- **`api/grounding/provenance.go`** — S.3. `Derive` and `CanCiteAs`. `Derive` is the lattice MEET with
  `measured` as the top (the fold identity) and `ungrounded` as the floor: measured IFF all inputs
  measured, any non-measured input taints, two distinct non-measured classes fall to `ungrounded`.
  `CanCiteAs(src, dst) == (src == dst) || (src == Measured)`.

Both files are Python-free (`api/`, docs/05 §2). No stubs, no registrations that don't run.

## Gates' state — GREEN, and proven to bite

```
$ go test -tags gate ./gates/SPINE/s2/     ok   (G-S2a..d)
$ go test -tags gate ./gates/SPINE/s3/     ok   (G-S3a..d)
```

Proved neither is vacuously green (my standing rule — a check I don't watch fail I don't trust):

- Mutated `Validate` to `return nil` before the loop → **s2 RED**. Restored → green.
- Mutated `Derive` to `return envelope.Measured` → **s3 RED**. Restored → green.

Regression, no cross-unit breakage:

```
$ go test -tags gate ./gates/SPINE/s1/ ./gates/SPINE/s5/     ok ok
$ go test -tags gate ./gates/D0/ ./gates/L2.1/ ./gates/L2.2/  ok ok ok
$ go build ./...                                              exit 0
```

`gates/SPINE/s2/mutants/` and `s3/mutants/` are empty — correct: the reviewer writes mutants at
acceptance, and a mutant cannot precede the implementation it patches.

## Done-criteria status — NOT done, and honestly so

Gate green is necessary, not sufficient. Missing, by design not by omission:

- **The `/v1/status` `exercised` criterion is unmet** and I did not fake it. S.2/S.3 are pure library
  functions with no caller yet (the report writer / ANSWER at L3, the retrieval assembly at L2.5). This
  is the exact posture the reviewer accepted for S.1 (H2/H3 in `REVIEW-SPINE-accept.md`): a pure layer
  becomes `exercised` where it is *called*; registering a `grounding` capability just to flip the status
  would be a stub (docs/04). Deferred to L3/L2.5.
- **The reviewer's mutant pass has not run.** Only that makes green sufficient. I cannot declare done.

## HOLES

- **H1 — no `exercised` consumer.** S.2/S.3 are pure functions; their callers are unbuilt (L3 report
  writer, L2.5 assembly). Same as S.1 H2/H3. Deferred; not a defect.
- **H2 — `Derive(inferred, computed)` is a design choice `docs/` does not pin.** The gate asserts only
  "any non-measured ⇒ not measured" and "all-measured ⇒ measured"; it says nothing about which
  non-measured class results from mixing two distinct ones. I chose the lattice meet → `ungrounded`
  floor, because a downgrade can never launder up. Defensible and safe, but ungated. Ties to CONTRACT
  §S.2's own recorded hole. Flagged so it is not later read as a frozen decision.
- **H3 — `Validate` does not flag an uncited `inferred`/`computed` claim.** Deliberate, matching
  CONTRACT §S.2 ("bites only where docs is unambiguous"). It means an inferred conclusion with zero
  citations passes. Whether inferred must name the measured material it reasoned from is the open design
  point CONTRACT flags for Dave before L3. Recorded so the boundary is explicit, not silent.

## Anything in GATES.md/CONTRACT.md I think is wrong

Nothing. The S.2/S.3 signatures and the gate assertions are internally consistent and map cleanly to
docs/00 §3 and docs/01 §7. The one judgement call the contract *explicitly* leaves open (the
inferred/computed citation duty, and by extension `Derive`'s output for distinct non-measured mixes) I
have not routed around — I implemented the safe direction and recorded it as H2/H3 rather than freezing
a decision the docs don't own. The `services/guard` home for S.1 stands (reviewer's, accepted); the
`api/grounding` home for S.2/S.3 I also accept — governance algebra over the envelope belongs in `api/`,
Python-free, next to the data contract it reasons about.
