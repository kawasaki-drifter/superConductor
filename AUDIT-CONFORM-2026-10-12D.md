# AUDIT-CONFORM-2026-10-12D — fourteenth conformance pass

**Range audited:** `7bc3f0aad..20ce60715` (24 commits, 13:03–19:06 BST, 2026-10-12). This range opens
with the prior pass's own commit (`328265acf`, the thirteenth) and runs to the current `HEAD`.
**Method:** docs read first (`docs/00-PRODUCT.md` in full including §6's change-log through the
2026-10-11 rows, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`), checklist written down
before the range was read, then the range read commit-by-commit against it, with direct re-execution
of the mandatory integrity checks and a sample of the range's own mutant-pass claims. No code written,
no `gates/` touched, no rulings made.

## Pre-registered checklist

1. **Invariant drift** — any accepted change narrowing a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling this range (`D-30`–`D-34`): inside the delegation?
   Should it have been PARKED (reserved set)? Does its stated ground actually appear in the docs it
   cites, and does it independently re-verify rather than trust the proposer?
3. **Label honesty** — anything delegated presented as operator-reviewed, or vice versa; whether the
   `OPERATOR:`/lane-commit split (and its `Claude Fable 5.1` vs `Claude Sonnet 5` co-author tag) stays
   clean across the one genuinely product-scope decision this range makes (the v1-dogfood line).
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/` touched by
   a non-reviewer lane; a mutant pass asserted rather than independently re-run; a certified mutant that
   has gone stale against a later same-day commit without anyone re-checking it (the `docs/03` §4 /
   r138 "run the rot check every round" shape).
5. **Parked-item rot** — `AWAITING-OPERATOR.md` / `DECISIONS-PENDING.md` items silently worked around
   instead of waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git log 7bc3f0aad..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md
docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` returns nothing: no constitution file
was touched this range, by any lane. The one decision with the shape of a scope change — the
"v1-dogfood" line (`9deeab639`) — is a triage bar over *already-filed findings against the shipped
v1.0 completion set*, not an edit to the completion set itself (`docs/00` §6, 2026-07-27 row); it does
not relax, narrow, or reorder any §3 property, and it was made by the operator directly (in chat, not
by a lane ruling), so it does not need reserved-set routing in the first place.

**2. The adjudicator — CLEAN, independently re-verified, not merely re-read.** `D-30` through `D-34`
were read in full and checked against the tree, not taken on the proposer's word:
- `D-33` (install-path collision with `24LIVE-P1-GUARD`): the commit-order claim it rests on is real —
  confirmed `f914eff80`/`0d39fc141` (09:58/10:02) predate `D-31`'s ruling commit `77004c443` (11:15).
  `OPEN-FINDINGS.md:423` still reads `24LIVE-P1-GUARD` as **IN FORCE — lifted only by the operator**,
  and the builder's own round (`20ce60715`) states plainly it "did not hash the binary or touch any
  `gates/**` file" and installed at `gates/entail-pin/loadout-entail.json`'s `bin.path`
  (`bin/sc-entail/scd-entail`, inside the repo, outside both guarded directories) — the amended bind was
  actually followed, not just ruled.
- `D-30` (the `servedOnly`/anti-laundering collision): independently re-ran the three named gates at
  HEAD rather than trusting the ruling's "stays honestly RED" claim —
  `go test -tags gate -run 'TestGroundingProjection|TestGroundingFrameClass' ./gates/grounding-projection/...
  ./gates/grounding-frame-class/...` fails exactly as predicted, on exactly the two sub-tests named
  (`GPRJw`/`GPRJa`/`GPRJd` and `GFRC-w`), with the gate's own failure message naming the missing
  `docs/07` wire shape as the cause. The ruling's bind 3 (stage one prepared diff for the operator) was
  executed the same day: `2d3b3d22c` applies `D-30-docs07-attempted-citation-disposition.md`, labelled
  `OPERATOR:`, both prepared-diff files marked APPLIED. Bind 4's "stays RED until the diff is committed
  AND the builder implements against it" is honestly still true at `HEAD` — the builder has not yet
  wired `servedOnly` to the new field, and the gates are not lying about it.
- `D-31`/`D-32`/`D-34` : grounds checked directly in `api/grounding/support.go` and `CONTRACT.md` files
  cited; each stands on a measurement made in-ruling (call-chain reads, `grep -c`, byte-diffs), not
  on the proposer's assertion alone, and each states a real consideration against its own verdict.
No ruling here is a self-agreement dressed as review: `D-33` is the reviewer catching its own prior
ruling's collision with an operator guard it hadn't weighed, and the adjudicator corrects the
proposer's own literal framing in three of five rulings (`D-30`, `D-32`, `D-34`) rather than rubber-
stamping it — the "independence" property `docs/00` §6's 2026-09-19 row names as the thing this design
is for.

**3. Label honesty — CLEAN, and cross-checkable by a signal nobody had to curate.** Every commit in
range prefixed `OPERATOR:` (9 commits) carries `Co-Authored-By: Claude Fable 5.1` and, where it is the
operator's own interactive hand, a `Claude-Session:` link; every commit prefixed `REVIEWER:`/
`BUILDER:`/`PROVER:`/`ADJUDICATOR:`/`AUDITOR:` (15 commits) carries `Co-Authored-By: Claude Sonnet 5`.
Zero crossover in either direction — confirmed by direct `awk` partition over the full range, not by
reading the prefixes alone. The one decision in this range that actually matters for this check — the
v1-dogfood line (`9deeab639`) — states its own provenance more carefully than the bar requires: the
commit message records that the operator replied "accept the v1 line" to a four-change recommendation,
and names the reading ("the session hand reads that as accepting the recommendation as given") as the
session hand's interpretation and "his to overrule in one line," inside `ADDENDUM.md` itself. That is
the opposite of laundering a delegate's call as operator word — it is flagging the one place an
inference was made inside an otherwise-verbatim quote.

**4. Gate laundering — ONE FINDING, filed below (`24CONF-P38`). No laundering found; a certified
mutant has gone STALE within the same session, undetected by anything short of re-running it.**
Every `gates/` commit this range is `REVIEWER:`-labelled; no builder or prover commit touches
`gates/**` (checked by `git log --name-only -- gates/` against each commit's author line). Re-ran,
rather than re-read, every mutant pass this range claims accepted:
- `gates/grounding-frame-clause-boundary` (G-FCB, `261d9db93`): both mutants independently re-verified
  RED.
- `gates/grounding-headop-scope` (G-HOS, `ec11bed2f`): both mutants independently re-verified RED.
- `gates/grounding-premise-construction` (G-PCX, pre-existing, touched again this range): all three
  mutants independently re-verified RED.
- `gates/grounding-fronted-redundancy` (G-FRA, `65d26d433`): **`gfra-revert-rename.sh` RED, but
  `gfra-widen-no-usage-check.sh` now FAILS TO APPLY** — `grep -c 'if !claimSet\[t\] {' api/grounding/support.go`
  returns 2, not the 1 the script's own precondition requires, so the sweep aborts with "the fix has
  been reshaped — re-author this mutant" rather than running at all. Traced with `git log -S`: the
  mutant's anchor idiom was unique when `65d26d433` certified it RED at 15:23; `ac3148ae1` (G-CLD,
  18:55 — three and a half hours later, same session, same shared file, a different gate's fix)
  introduced a second, textually-identical `if !claimSet[t] {` line inside `secondDisjunctByFullName`,
  an unrelated function. Verified this is a tooling precondition failure, not a defeated protection: the
  mutant's actual replacement anchor (the full multi-line block unique to `mainClauseRenamesLead`) is
  still unique in the file (`text.count(anchor) == 1`, checked directly), and the gate itself still
  passes clean (`TestGroundingFrontedRedundancy` green). So `G-FRA`'s own certification has not been
  falsified — but it has gone **unverifiable by the sweep tool** since 18:55, and nothing in this
  session's own discipline caught it: the regression sweeps recorded in `ac3148ae1`'s and `20ce60715`'s
  commit messages run `go test` across sibling gate *packages*, never `scripts/mutants.sh --apply-all`
  across sibling *mutant suites*, so a shared-file commit can quietly invalidate an already-ACCEPTED
  gate's mutant evidence with nothing short of a full sweep noticing. This is the exact shape
  `docs/04` #9/#10 and the 2026-08-15 r138 precedent already named ("ALL SIX `G-FPP` MUTANTS HAD
  ROTTED — run the tree-wide rot check EVERY round") — rot, not laundering, and it reproduced inside a
  single day's work on the same file family `24CONF-P37` (prior pass) already flagged as having zero
  mechanical-rail coverage. Filed below as `24CONF-P38`.

**5. Parked-item rot — CLEAN.** `DECISIONS-PENDING.md`'s `## OPEN` section is empty (`D-33`/`D-34`
ruled this range, correctly reflected). `AWAITING-OPERATOR.md` was not touched this range
(`git log 7bc3f0aad..HEAD -- ops/conductor/AWAITING-OPERATOR.md` returns nothing); its one standing
unresolved item (`D-2`, the physical glass drill) is untouched and nothing was built around it. No
lane worked around `24LIVE-P1-GUARD` — confirmed above under check 2, and the guard's own row is
unedited this range.

## Integrity checks, independently re-run at HEAD (not quoted from a commit message)

```
sh scripts/citations.sh --check     -> CENSUS: cited=422 resolving=417 declared=0 violations=0
sh scripts/lineage.sh --check       -> LINEAGE: files=416 json-bindings=12 violations=0
go test -tags gate -run TestG09 ./gates/D0/   -> ok
just tripwire                       -> TRIPWIRE: deterministic subset GREEN
```
All four green, matching every commit's own claimed state.

## New finding

| # | Pattern | What was measured | Routing |
|---|---|---|---|
| **24CONF-P38** | Mutant rot, same-day, same shared file, undetected by any run sibling gates' own commits performed | `gates/grounding-fronted-redundancy/mutants/gfra-widen-no-usage-check.sh` aborts at HEAD (`grep -c` precondition sees 2 occurrences of `if !claimSet[t] {` in `api/grounding/support.go`, not the 1 it was authored against); the gate itself (`TestGroundingFrontedRedundancy`) is unaffected and green, and the mutant's actual replacement anchor is still unique — this is the sweep tool refusing to run, not a defeated protection. Caused by `ac3148ae1` (G-CLD fix, 18:55) adding a textually-identical idiom to an unrelated function 3.5 hours after `65d26d433` certified this mutant RED (15:23), both same-session commits to `api/grounding/support.go`. | OPEN — filed by this audit pass. Reviewer-lane: re-author `gfra-widen-no-usage-check.sh`'s precondition to anchor on the full unique block (as its own replacement step already does) rather than a bare `grep -c` of a common Go idiom, then re-certify. **Standing recommendation, not binding:** this family (`api/grounding/support.go`, now five-plus sibling gates deep) would benefit from a full `scripts/mutants.sh --apply-all gates/grounding-*` sweep at the END of any round that touches the shared file, the same discipline `D-31` bind 4/`D-32` bind 4 already impose for *test* regressions but not yet for *mutant-script* regressions — two different things that happen to look alike until one rots. Pulled forward into the v1 line's bucket C (`ops/conductor/ADDENDUM.md` §4) alongside `24CONF-P37`, which already flagged that nothing mechanical watches this family at all. |

No other findings survive independent re-verification this pass. The checklist's own power: checks 1/3/5
are now clean on four consecutive passes (thirteen commits of pure grounding-family work with zero
constitution touches and zero mislabelling) — worth naming per this role's own instructions, since an
auditor that always passes the same three checks has learned the pipeline's shape. The next sharpening,
proposed as a D-item rather than landed here: a cheap, mechanical "did any accepted mutant script's
`grep -c`/anchor precondition change truthiness across this commit's own diff" check would have caught
`24CONF-P38` without a full sweep — cheaper than `24CONF-P37`'s asked-for fix and narrower in scope.
