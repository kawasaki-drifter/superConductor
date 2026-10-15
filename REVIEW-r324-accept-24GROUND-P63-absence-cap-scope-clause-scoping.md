# REVIEW r324 — accept `24GROUND-P63` amendment #1 (`gates/grounding-absence-cap`/
# `gates/grounding-absence-scope`, `G-ABSCAP-f`/`G-ABSSCO-f`, leading-clause combined control)

## Phase

**A (ACCEPTANCE).** Both units' CONTRACT amendments are frozen (r323, `1f4f9caad`) and both gates are
green (builder, `a3c2fde5a`/`213ec9325`, `REPORT-24GROUND-P63.md`). Mutant pass owed.

## What I found before writing a single new mutant

Listing `gates/grounding-absence-cap/mutants/` and `gates/grounding-absence-scope/mutants/` showed each
already held four mutants (a/b/c/d) plus the `citation_withheld`-wiring one (e) from prior acceptances —
none yet for the new (f) row. Ran `--apply-all` on `grounding-absence-cap` BEFORE writing anything, as a
sanity check of what already existed: **a/b/c/d all reported `FAILED TO APPLY`**, not green, not red —
broken. Read why: the builder's own fix for this amendment (`a3c2fde5a`) factored the old
`assertsAbsence(claim string)` into `assertsAbsence` (the clause loop) + `clauseAssertsAbsence(clause
string)` (the two-axis check, moved here) + `absenceClauses` (the split) — and renamed the parameter from
`claim` to `clause` in the process. Every one of (a)-(d)'s mutant scripts grepped for an anchor line
containing the literal substring `claim` (e.g. `absenceScopeNounRE.MatchString(claim)`), which no longer
exists anywhere in the file — the rename rotted all four, silently, until actually run. This is exactly
`docs/03`'s own named failure mode (a mutant whose anchor stops matching after a legitimate refactor) and
exactly why `--verify-applies`/`--apply-all` exist rather than trusting the mutant author's memory of the
file's shape.

## What I did

**Repaired (a)/(b)/(c)/(d) in both units** — six files total (`grounding-absence-scope`'s a/b/c never
referenced `claim`/`clause` at all; they target `absenceScopeNounRE`'s regex text directly and were
unaffected by the rename, confirmed by reading each before touching it rather than patching by pattern-
match alone). Changed only the anchor/replacement literal (`claim` → `clause`); the mutation each one
performs — drop the passive marker, drop bare-negation, drop existential, force axis-2 to always pass —
is unchanged, because the refactor moved the code, not its logic.

**Authored one new mutant per unit** targeting the amendment's own mechanism, not a repeat of (d)'s
mutation:

- `g-abscap-f-collapse-clause-split.sh` / `g-absco-f-collapse-clause-split.sh` — both mutate
  `absenceClauses` itself: `return strings.FieldsFunc(claim, ...)` → `return []string{claim}`. This
  collapses clause-splitting entirely, restoring the exact whole-claim-containment proxy `24GROUND-P63`
  measured against the pre-amendment code. Chose this over re-targeting (d)'s axis-2-disablement mutant
  (which also reds (f), confirmed below, but certifies nothing about THIS amendment's own mechanism —
  clause-scoping — since it would red (f) even if clause-scoping had never been added). A mutant must
  delete the thing the gate guards, not something adjacent (§3 of this role's own prompt); the thing (f)
  specifically guards against (d) does not) is clause-scoping, so that is what the mutant deletes.
  (a)-(d) in both units stay green under this mutant — none of their fixtures carries a comma/semicolon,
  so whether `absenceClauses` splits or not makes no observable difference to them, confirming the
  isolation the CONTRACT's own §3 table asks for ("(f) alone cannot see whether axis 2 exists at all...
  (f) is only meaningful alongside (a)-(c)").

**Ran `--apply-all` in the foreground to completion, both units, after committing the mutant-dir changes
first** (the fixed a/b/c/d plus the new f, `955dd2a02`) — committing before running is required here: an
uncommitted file under `gates/<unit>/` reads as SELF-MUTATION, not as "the gate's own fixture," and the
first attempt (before committing) correctly refused on exactly that ground for all six mutants in the cap
unit.

```
$ sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
  g-abscap-a-drop-passive-marker.sh: RED  (gate TestGABSCAPa_... caught it; GREEN before the mutation)
  g-abscap-b-drop-barenegation.sh: RED  (gate TestGABSCAPb_... caught it; GREEN before the mutation)
  g-abscap-c-drop-existential.sh: RED  (gate TestGABSCAPc_... caught it; GREEN before the mutation)
  g-abscap-d-drop-selfreference.sh: RED  (gate TestGABSCAPd_... caught it; GREEN before the mutation)
  g-abscap-e-drop-citationwithheld-wire.sh: RED  (gate TestGABSCAPa|b|c caught it; GREEN before)
  g-abscap-f-collapse-clause-split.sh: RED  (gate TestGABSCAPf_... caught it; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
  g-absco-a-drop-these-determiner.sh: RED  (gate TestGABSSCOa_... caught it; GREEN before the mutation)
  g-absco-b-drop-source-qualifier.sh: RED  (gate TestGABSSCOb_... caught it; GREEN before the mutation)
  g-absco-c-drop-supplied-qualifier.sh: RED  (gate TestGABSSCOc_... caught it; GREEN before the mutation)
  g-absco-d-drop-selfreference.sh: RED  (gate TestGABSSCOd_... caught it; GREEN before the mutation)
  g-absco-e-drop-citationwithheld-wire.sh: RED  (gate TestGABSSCOa|b|c caught it; GREEN before)
  g-absco-f-collapse-clause-split.sh: RED  (gate TestGABSSCOf_... caught it; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

12/12 across both units; none INCONCLUSIVE, none VACUOUS, none a runner error. `git status --short`
confirmed clean (the runner's restore) both before and after each pass, modulo the pre-existing
`OPEN-FINDINGS.md`/`ops/conductor/*` dirt already present at session start.

**Full commit-discipline checks, this round:**

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```

**`OPEN-FINDINGS.md` edited per discipline**: backed up to a repo-root scratch file (`cp` to `/tmp` refused
by this sandbox, same as the builder's own workaround), appended an acceptance note to `24GROUND-P63`'s
`Status` cell — row stays `OPEN` (two of its three named clause arrangements remain ungated, named in both
CONTRACTs' §4), line count unchanged (488 before, 488 after), scratch file removed,
`citations.sh --check` re-run clean.

## The builder's HOLES, resolved or deferred

The builder's `REPORT-24GROUND-P63.md` named three holes:

- **The two other clause arrangements (trailing self-reference; independent preceding clause) stay
  open.** Correct as named — this amendment, and my mutant pass, cover ONLY the leading-clause shape
  gated. Deferred, not silently dropped; recorded in both CONTRACTs' §4 and in `OPEN-FINDINGS.md`'s row,
  which stays OPEN rather than closing.
- **The comma/semicolon split is a syntactic proxy for "clause," not a real parse** — a comma-separated
  appositive that isn't actually a different clause could still false-positive-join. The builder is right
  not to have invented a test case nothing in the frozen CONTRACTs asks for; I did not add one either —
  this is a residual for a future finding, not something either CONTRACT's §3 table currently requires.
- **§5's real-entailer gap** — unchanged, correctly out of scope for this amendment (both units' §5
  already name it; nothing in (f) touches it).

The builder's prediction that its fix "should already handle (i) and (ii) correctly... by construction"
because clause-splitting is general, not leading-clause-specific, is plausible but UNVERIFIED by anything
I ran this round — I did not author fixtures for the trailing or independent-preceding-clause shapes, so
this stays a builder hypothesis, not a reviewer-confirmed fact. Worth flagging explicitly rather than
letting a plausible-sounding claim read as measured.

## Where the builder was right

The builder's choice to keep `absenceClauses` as a simple, general split (never special-cased to "leading
clause") rather than hand-fitting the fix to exactly the one fixture gated is the right call, confirmed
independently by this round's own mutant: I did not need to write a leading-clause-specific mutant because
there is nothing leading-clause-specific in the implementation to target — the general split IS the
mechanism, and `g-abscap/absco-f-collapse-clause-split`'s mutant (delete the split, not "delete the
leading-clause special case") is the natural one precisely because no special case exists.

## My own errors, named

Nearly ran `--apply-all` against uncommitted mutant-dir edits once, before remembering r138's own recorded
lesson (an uncommitted file under `gates/<unit>/` reads as SELF-MUTATION) — caught it on the first attempt
(it refused loudly, correctly) rather than being surprised by it, but I should have committed the repair
before running the first pass rather than finding this out by hitting the refusal.
