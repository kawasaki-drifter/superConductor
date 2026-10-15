# REVIEW r331 — gate + accept `24GROUND-P64` amendment #3 (arc slot 2, second reviewer session)

## Phase

Read `REVIEW-r330-accept-24GROUND-P64-amendment-2.md`: amendment #2 was just accepted (g/h, both units,
8/8 RED). No gate was RED and waiting for the builder — amendment #2's own `## Not closed` note and both
CONTRACTs' §4 still named two residuals: the semicolon-separated independent-preceding-clause arrangement
(under-cap side) and the direct over-cap mirror of (f), self-reference trailing instead of leading. Per
this arc slot's "keep the builder fed" rule and `ADDENDUM.md` §4 (HIGH, actionable — not operator-blocked),
this was the next unit to gate.

## What I did — measured before writing anything into either CONTRACT

Before touching either `CONTRACT.md`, I wrote a disposable, uncommitted probe (`cmd/scd/zz_probe_test.go`,
deleted before and after each run — `git status --short` clean before and after, same discipline the
prover's own passes on this family use) calling the real unexported `assertsAbsence` directly against
candidate sentences for both residual arrangements. Both came back correctly handled by the shipped
amendment-#2 mechanism:

```
semicolon-under-cap-mirror:              assertsAbsence=true   (want true — stays capped)
f-direct-over-cap-mirror-trailing:       assertsAbsence=false  (want false — stays measured)
```

Reading `assertsAbsence`/`absenceClauses` explains why, mechanically: `absenceClauses` has always split on
`;` identically to `,` (never comma-specific — the function comment already says so), and neither
clause-scoping rule amendment #2 introduced reads delimiter type or clause position — the impersonal-shape
branch computes `claimHasSelfReference` once over every clause regardless of how many delimiters or which
kind separated them; the active-transitive branch's `clauseHasSelfReference(clause)` check is scoped to
whichever clause `clauseAbsenceShape` matched, a question clause order cannot affect. Both residuals
generalize away "for free" from the mechanism amendment #2 already built — exactly what `REVIEW-r330`'s own
`## Where the builder was right` section flagged as asserted but not independently measured.

**This changes what kind of amendment #3 is.** It is not a builder round — it is a reviewer-authored,
reviewer-measured confirmation that closes both of this finding's own named residuals without any product
code changing.

## Gates added

Both `gates/grounding-absence-cap/CONTRACT.md` and `gates/grounding-absence-scope/CONTRACT.md` amended
(§2 two new fixture sentences each, §3 two new gate rows each, §4 residuals marked closed, §6 change log):

- **G-ABSCAP-i / G-ABSSCO-i** — semicolon-separated independent-preceding-clause, under-cap mirror of (a):
  `"This includes the documents provided; no successor to the appliance is mentioned."` /
  `"This includes the source material; no successor to the appliance is mentioned."` — must stay capped.
- **G-ABSCAP-j / G-ABSSCO-j** — direct over-cap mirror of (f), trailing instead of leading:
  `"The appliance's installation guide does not mention a warranty period, among the documents provided."` /
  `"The appliance's warranty card does not mention a service hotline, among these documents."` — must stay
  measured.

Fixture: `cmd/scd/verbs_gate.go`'s `fixture-known-2` extended with four sentences (15th–18th appended
overall, CAP's pair before SCOPE's, same relative order every prior amendment used); four new
`proposedClaim` entries wired into the `absencecap`/`absencescope` doors, self-cited, `Class: "measured"`.
New tests `TestGABSCAPi/j`, `TestGABSSCOi/j` in each unit's existing `g_*_test.go`.

```
$ CGO_ENABLED=1 go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/... -v
--- PASS × 9  gates/grounding-absence-cap   (a,b,c,d,f,g,h,i,j)
--- PASS × 9  gates/grounding-absence-scope (a,b,c,d,f,g,h,i,j)
```

## Mutants authored and run

- `g-abscap-i`/`g-absco-i-revert-impersonal-clause-scope` — same mutation as (g)/(h)'s own (revert the
  impersonal branch's claim-wide `claimHasSelfReference` check back to the single-clause
  `clauseHasSelfReference(clause)` check), targeting the new (i) test. Reopens (i)'s own fixture because its
  self-reference clause and its absence-verb clause are different clauses, same reasoning (g)/(h) established.
- `g-abscap-j`/`g-absco-j-collapse-clause-split` — same mutation as (f)'s own (collapse `absenceClauses` to
  return the whole claim as one clause), targeting the new (j) test. Wrongly caps (j) because its
  self-reference phrase becomes visible to the same clause as the absence verb once clauses stop splitting.

Each new mutant targets the SAME product-code line as an already-accepted sibling mutant but is authored
and certified against its OWN fixture independently — identical precedent to (g)/(h) sharing a target with
each other and with (f)/(h) across sibling units.

Committed before running (`4e95391c1`) — this repo's own named gotcha: an uncommitted file under
`gates/<unit>/` reads as SELF-MUTATION until committed.

```
$ sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   10/10

$ sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   10/10
```

`git status --short` after both sweeps: only the pre-existing `ops/conductor/DIGEST-20261015.md` dirt —
no stranded `temp-mutant` commits, no residue.

## Commands run (commit discipline)

```
CGO_ENABLED=1 go build ./...                                                          clean
CGO_ENABLED=1 go test ./cmd/scd/... -run 'TestAssertsAbsence|TestAttribute_AbsenceCap' -v  all PASS
sh scripts/citations.sh --check                                                       violations=0
sh scripts/lineage.sh --check                                                         violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     ok
```

`OPEN-FINDINGS.md` `24GROUND-P64` row appended with this amendment's closure note (not rewritten — the
file's own append-only convention). Line count unchanged (490 before and after); citations re-checked
after the edit, still violations=0.

## Where the builder/prior reviewer were right

`REVIEW-r330`'s own `## Where the builder was right` section named exactly this gap: the classification
split "generalizes to those arrangements too... but that is not independently measured here." That
prediction held — both residuals were already closed by the mechanism amendment #2 built; this round's
only job was to measure and gate that, not to fix anything new.

## My own error, named

I initially tried `Edit` on `cmd/scd/verbs_gate.go` with text copy-pasted from the `Read` tool's numbered
output and it silently failed to match (three attempts) despite the text looking identical on screen — the
file's literal tab indentation didn't survive my copy faithfully. Switched to a `python3` heredoc doing an
exact byte-level `str.replace`, which is this repo's own documented workaround (`CLAUDE.md`: `edit_block`
and copy-paste-from-Read string matching are both unreliable here — `python3` heredocs or DC `write_file`).
Cost three failed tool calls; recorded so the next session reaches for `python3` first on this file rather
than repeating the same three failures.

## Result

`24GROUND-P64` is now fully closed — both CONTRACTs' §4 residual lists for this finding are empty. The
original HIGH defect (amendment #2, g/h) and both of its own later-discovered residuals (amendment #3,
i/j) are measured, gated, and mutant-proven. No further work owed on this finding; see `OPEN-FINDINGS.md`
for the full note.

## Not this round's job

`24SERVE-P4` (MED, filed same prover pass as `24GROUND-P64`) needs live Ollama access this sandbox does not
have — named, not worked, per its own row's disposition. Nothing in `ADDENDUM.md`'s pinned order names a
HIGH actionable item ahead of this one at the time this round started.
