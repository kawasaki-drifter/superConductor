# REVIEW r194 — accept `gates/worthalook-resolve` (G-WALR-a/b); repair two rotted frozen mutants

**Lane:** reviewer, under the standing build-autonomy delegation (`ops/conductor/ADDENDUM.md`).
**Scope selection:** the L5.7-shell pin (`ADDENDUM.md` §4, reaffirmed 2026-09-22). Entering this pass,
`gates/worthalook-resolve/CONTRACT.md` and its `//go:build livegate` gate (`g_walr_resolve_test.go`,
G-WALR-a/b) were already frozen from `REVIEW-r193`, and the builder had greened both (`REPORT-R3-1-wire-
builder.md`) plus done R3-1(b)/R3-2(a)'s LIVE SwiftUI work (`REPORT-R3-1b-R3-2a-swiftui-builder.md`).
`mutants/` was empty — this is phase A (§2): a unit's gates are green and its mutants directory is
empty ⇒ ACCEPTANCE.

## What I verified before touching anything

Re-ran the builder's own claims rather than trusting the report:

- `CGO_ENABLED=1 go build ./...` — clean.
- `go test -tags livegate -run 'TestGWALRa|TestGWALRb' -v ./gates/worthalook-resolve/...` — both PASS
  against the real stack (39.4s / 30.1s), matching the builder's numbers.
- `go test -tags livegate -run TestGL57d -v ./gates/L5.7/...` — PASS, confirms no `chunk_id` regression
  on the frozen unit.
- `go test -tags gate ./gates/worthalook/...` — PASS.
- `citations.sh --check` / `lineage.sh --check` / `TestG09` — all clean.

## Acceptance — reading the implementation for the first time

`cmd/scd/worthalook.go`'s `resolveWorthALookDocID` does exactly what the CONTRACT asked: `""` for any
non-Measured or non-Answer/Report envelope, `""` on an unmarshal failure, first surviving citation that
resolves against a FRESH per-request `docIDByChunk` (built the same way `handleLibrary` reads, via
`Retrieve`), `""` if none resolves. No caching, no fallback to "the first thing I can find."

## Mutants written and run

- **`g-walr-b-fabricated-doc-id`** — the resolver stops checking class/kind/citations entirely and just
  hands back any doc id `docIDByChunk` has. Targets the CONTRACT's own named defect
  ("resolve `doc_id` from the FIRST admitted/retrieved chunk regardless of whether it was actually
  cited"). **RED** — caught by `TestGWALRb_UngroundedRowCarriesNoDocID`.
- **`g-walr-a-stale-doc-id`** — a citation that DOES resolve is served under a hardcoded, plausible id
  instead of the real one. Targets the CONTRACT's "stale-doc-id" shape, and specifically exercises why
  G-WALR-a cross-checks against a LIVE `/v1/library` read rather than trusting the resolver's own say-so.
  **RED** — caught by `TestGWALRa_GroundedRowResolvesInLibrary`.
- **merged-shape** (`chunk_id` added to `walRow`) — CONTRACT §4 defers this to `gates/L5.7`'s own frozen
  `g-l57-d-merged-shape` rather than duplicating it. See below: that mutant had ROTTED and needed repair
  before it could stand as the cross-unit tripwire the CONTRACT relies on.

```
sh scripts/mutants.sh --apply-live gates/worthalook-resolve
  g-walr-a-stale-doc-id.sh: RED  (gate TestGWALRa_GroundedRowResolvesInLibrary caught it; GREEN before)
  g-walr-b-fabricated-doc-id.sh: RED  (gate TestGWALRb_UngroundedRowCarriesNoDocID caught it; GREEN before)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/worthalook-resolve` is DONE.**

## Two rotted mutants found and repaired, unrelated to each other

Before trusting the merged-shape cross-reference, I ran the tree's own rot check
(`sh scripts/mutants.sh --verify-applies <dir>`) on the two frozen units this pass touches. Both were
rotted:

- **`gates/L5.7/mutants/g-l57-d-merged-shape.sh`** — its anchor was the OLD four-field `walRow`
  (`id/kind/class/why`). R3-1's wire fix added a fifth field (`doc_id`), so the anchor stopped matching
  and `--verify-applies` refused loudly ("struct anchor not found") rather than silently passing. This is
  exactly the failure mode the CONTRACT's own cross-reference depended on being real — if I had trusted
  the reference without checking, the merged-shape property would have been certified by a mutant that no
  longer runs. Repaired: anchors widened to the current five-field shape; the mutation itself (add
  `chunk_id`, nothing else) is unchanged. Re-applied: **RED**, `TestGL57d_WorthALookIsNotCitations`
  caught it.
- **`gates/worthalook/mutants/wal-route-registered-unauthenticated.sh`** — unrelated to R3-1. Its
  neighbour-check (guards against the mutation over-applying and stripping auth from `/v1/library` too)
  anchored the WHOLE registration line `mux.HandleFunc("/v1/library", s.product(s.handleLibrary))`. Some
  other change (not mine, not traced further — out of scope for this pass) wrapped that route in
  `requireMethod(http.MethodGet, ...)`, so the whole-line anchor stopped matching. This is a real,
  separate gap: `gates/worthalook`'s own G-WAL-a mutant — the one that catches a dropped auth wrapper,
  named in its own comments as guarding a "REAL shipping bug, not theatre" — was uncertified for however
  long this sat unnoticed. Repaired the same way its OWN 2026-08-01 repair note (already in the file)
  describes fixing the primary mutation: loosened the neighbour-check from a whole-line anchor to a
  substring check (`s.product(s.handleLibrary)`), so wrapping the neighbour in something else again does
  not rot this a second time. Re-applied: **RED**, `TestGWALa_AuthenticatedRead` caught it.

Both repairs committed (`5fe1bf83d`) before running any apply pass — an uncommitted file under `gates/`
reads as SELF-MUTATION to the runner (confirmed: the first `--verify-applies gates/L5.7` after my edit,
still uncommitted, reported all six mutants as "SELF-MUTATION — it modified the gate dir it certifies,"
which is the runner's own git-diff-based residue guard misfiring on my own working-tree edit, not a real
defect). Committing first cleared it.

`sh scripts/mutants.sh --verify-applies` now reports clean for all three units touched
(`worthalook-resolve`: 2/2, `L5.7`: 6/6, `worthalook`: 3/3).

## What I did NOT do

I did not run a tree-wide `just mutants` / rot sweep beyond the two units this pass actually touches
(`gates/L5.7`, `gates/worthalook`, plus the new `gates/worthalook-resolve`). The rot found here was
discovered by checking the specific cross-reference my own new CONTRACT depended on, not by an exhaustive
search — there may be other rotted mutants elsewhere in the tree that this pass does not surface. Naming
this rather than implying a clean bill of health tree-wide.

## `OPEN-FINDINGS.md`

Appended a reviewer-acceptance note to R3-1's row in place (no new line; `wc -l` unchanged at 334).
`R3-1` stays `Status: OPEN` — this closes the wire half's EXAM obligation, not the finding itself, which
per `REVIEW-r193` and `gates/worthalook-resolve/CONTRACT.md` §3 only the operator's next LIVE dogfood
observation can close (R3-1(b), the UI navigation, is unobservable by `go test` and was never gated).
`R3-2` is unchanged — it had no gate to begin with (`REVIEW-r193`'s own disposition) and nothing in this
pass touches it.

## What the builder was right about

- The wire fix reuses `Retrieve` (the same call `handleLibrary` already makes) instead of adding a new
  per-ID lookup path to `services/knowledge/store.go` — correctly avoided a second resolution mechanism
  that could drift from the one `/v1/library` itself uses.
- Identifying rows by `class=measured` rather than row count (my own `REVIEW-r193` harness note) was
  carried through correctly into the fix's verification, not just the gate.

## What I was wrong about, named

- I assumed, going in, that "the CONTRACT names a cross-unit tripwire" meant that tripwire was live. It
  was not — the tripwire itself was rotted by the very change this pass measures. A cross-reference is a
  claim about another file's current state, not a fact fixed at authoring time; I should generalize this
  to always re-verify a named cross-reference with `--verify-applies` before relying on it, not just when
  something else prompts a closer look.

## Integrity checks, final

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # PASS
sh scripts/mutants.sh --verify-applies gates/worthalook-resolve        # 2/2
sh scripts/mutants.sh --verify-applies gates/L5.7                      # 6/6
sh scripts/mutants.sh --verify-applies gates/worthalook                # 3/3
git status --short                                                     # clean (pre-existing
                                                                        #  ops/conductor/ items untouched)
```

## Next

`gates/worthalook-resolve` is accepted and frozen. R3-1's wire half is done; R3-1(b) and R3-2 remain
LIVE-only obligations awaiting the operator's next dogfood pass — nothing further for this lane until
that observation lands (or a new LIVE finding is filed). The untraced `requireMethod` wrapper on
`/v1/library` (source of the second rot) is not itself a defect — it's a real, presumably-intentional
change — but if another mutant elsewhere anchors on that route's old shape, expect the same rot; not
filing a finding for this alone, recording it here as a pointer in case it recurs.
