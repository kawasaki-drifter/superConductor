# AUDIT-CONFORM-2026-10-15C — twenty-third conformance pass

**Range:** `c38756915..HEAD` (15 commits, since the twenty-second pass's own landing commit
`c38756915`). HEAD at authoring: `21e4e5841`. **Plus:** the live, uncommitted working tree at
authoring time (7 modified files + 1 untracked), examined separately in §0 below because it is not
yet "accepted" in the charter's sense but is the single live risk this pass found. **Method:**
docs first — `docs/00-PRODUCT.md` (both pages, to its actual last row), `docs/03-METHOD.md` and
`docs/04-ANTIPATTERNS.md` read in full, `CLAUDE.md` from the session's own standing context — work
second, per `PROMPT-AUDIT.md` §1. No `gates/`, no rulings, no fixes written here.

## Pre-registered checklist (written before reading the range in detail)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since the last pass: inside the delegation? should it
   have been parked? does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed; commit-prefix vs. actual
   authorship and diff scope.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/**` touched
   by a role other than reviewer.
5. **Parked-item rot** — `AWAITING-OPERATOR.md`/`DECISIONS-PENDING.md` items silently worked around
   instead of waited on.

## §0. The live working tree, found before reading any report

Before reading a single `REVIEW-*`/`REPORT-*` file, `git status` showed the tree 7-files dirty, atop
clean `HEAD`. Timestamps (`stat -f %Sm`) order the edits: `cmd/scd/verbs_gate.go` 17:47:52 →
`gates/grounding-absence-cap/g_abscap_test.go` 17:48:17 → `gates/grounding-absence-scope/g_absscope_test.go`
17:48:47 → `gates/grounding-absence-cap/CONTRACT.md` 17:50:53 → `gates/grounding-absence-scope/CONTRACT.md`
17:51:24 → `cmd/scd/attribute.go` 18:04:11. Cross-referenced against `ops/conductor/DIGEST-20261015.md`'s
own dirty counter (`conduct.sh:240`, `git status --porcelain | grep -v 'DIGEST-' | wc -l`): "17:59 | 10 |
reviewer (slot 2) | 0 | none [dirty:6]" then "18:15 | 10 | builder | 0 | none [dirty:7]" — exactly the
6 gate/fixture files the reviewer-labelled slot left uncommitted, then the builder-labelled slot adding
exactly one file (`attribute.go`, whose mtime of 18:04 falls inside that window).

**Role scoping is correct — this is not a gate-laundering violation.** Only the reviewer-attributed slot
touched `gates/**`; only the builder-attributed slot touched product code (`cmd/scd/attribute.go`). Both
sessions simply ended without committing.

**What it does mean: confirmed via `git show HEAD:...`, this is amendment #4 to `gates/grounding-absence-cap`
and `gates/grounding-absence-scope` (new rows `G-ABSCAP-k`/`G-ABSSCO-k`, closing part of the prover's
`24GROUND-P65`, PASS 225) — and `HEAD` contains zero occurrences of `G-ABSCAP-k`/`TestGABSCAPk` (checked
directly, not assumed). So the RED state this CONTRACT's own historical table claims ("Measured RED at
authoring, independently, via a disposable in-package probe against the real, unmodified `assertsAbsence`,
before writing this row") was never captured by a commit — I verified it was true right now only by running
the fix-included tree (`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-cap/...
./gates/grounding-absence-scope/...` → both `ok`, i.e. GREEN, because `attribute.go`'s
`activeTransitiveSubject` fix (lines 377–392) is already sitting in the same dirty tree as the gate.**

Every OTHER row in the same two CONTRACTs' own change-log tables has exactly this paper trail: amendment
#1's `G-ABSCAP-f`/`G-ABSSCO-f` were gated RED by `1f4f9caad` (REVIEWER r323) and greened separately by
`a3c2fde5a` (BUILDER); amendment #2 similarly by `8b19ec11a` then a separate builder commit; amendment #3's
rows were measured GREEN-at-authoring by construction (no fix needed, so no RED commit was ever owed). Row
(k) is the first row in this unit's history that needed a real code change AND has no commit, anywhere,
showing it RED. If this lands now — as one commit or as two made after the fact — nobody can ever again
`git show` the state the CONTRACT's own prose describes; the claim becomes permanently unverifiable except
by trusting the sentence, which is exactly what `docs/03`'s own "measure, don't assert" discipline (the
same discipline rows (i)/(j) explicitly invoke to justify NOT claiming RED where none existed) exists to
prevent in the other direction.

**Filed as `24META-OBS-3` below.** Not a defect in the fix itself (the tests pass, the reasoning in the
CONTRACT's own prose is sound and itself names the remaining gap honestly — see next paragraph) and not a
role violation — a process/evidentiary-trail gap, filed before it becomes permanent.

**Secondary observation, same working-tree state, not elevated to its own row.** The CONTRACT's own §4
residual note for row (k) states plainly that this amendment gates only the no-delimiter arrangement and
"would leave the conjunction and period-joined arrangements exactly as broken" — both of which
`24GROUND-P65`'s own filing (PASS 225) names as separately reachable and explicitly recommends against a
"fourth punctuation-shaped patch" in favour of re-deriving axis 2 from the CONTRACT's own property
statement. The draft amendment is transparent about this (not a labelling problem), and the
`ADDENDUM`'s "keep the builder fed" directive sanctions incremental gating — so this is a repeat of a
named pattern, not a new violation, and is left to the reviewer's own CONTRACT text rather than filed
separately.

## §1. Invariant drift — CLEAN

`git diff c38756915..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md
docs/03-METHOD.md docs/04-ANTIPATTERNS.md` is empty. No commit in range touches a constitution doc.
No `docs/00` §3 property is narrowed by any of the 15 commits (checked each `BUILDER:`/`REVIEWER:` diff
by hand, below).

## §2. The adjudicator — CLEAN (nothing new to audit)

`ops/conductor/DECISIONS-PENDING.md`'s own `## OPEN` section reads "(none — D-45 ruled 2026-10-15, see
DECISIONS-LOG.md)". `D-45` itself was ruled and fully built-and-accepted (`f2d81a4c8`/`aeff52684`) BEFORE
this pass's range starts (`c38756915`) — confirmed via `git log --oneline -- cmd/scd/attribute.go`. No
new `D-`-numbered ruling, and no change to `AWAITING-OPERATOR.md`/`DECISIONS-PENDING.md`/
`DECISIONS-LOG.md` at all, falls inside `c38756915..HEAD` (`git log --oneline` on all three: empty).
Re-read `D-45`'s own ruling text as a spot check regardless (it is recent, high-consequence, and I had
not seen it before): it independently re-ran the failing gate before ruling, quoted `docs/07-APP-API.md`
lines directly rather than from memory, named the proposer's own grounds and weighed them before
rejecting the recommended option, and is correctly labelled `delegated`. No issue.

## §3. Label honesty — CLEAN

`git log --name-status c38756915..HEAD` (full, not sampled) against every commit's own role prefix:

| Commit | Prefix | Files touched | Scoped correctly? |
|---|---|---|---|
| `da455a563` | REVIEWER r335 (accept) | `gates/L3.8/CONTRACT.md`, `gates/L3.8/mutants/x10k-*`, `REVIEW-r335-*.md`, `DIGEST` | yes |
| `ba31c1dcd` / `1ef7c93e1` | (temp-mutant / revert pair, unlabelled by design) | `services/agent/compose.go` both ways | net-zero diff, confirmed (`git diff ba31c1dcd~1 1ef7c93e1` empty) — standard disposable-mutant convention |
| `acb4d0dc3` | REVIEWER r336 (persist findings) | `AUDIT-FINDINGS-2026-10-15-PROVER225.md`, `AUDIT-LOG.md`, `OPEN-FINDINGS.md`, `DIGEST` | yes |
| `98f60a245` | REVIEWER r336 (gate) | `gates/grounding-fronted-lead/CONTRACT.md`, `g_frl_fronted_lead_test.go`, `REVIEW-*.md` | yes |
| `2ccce98ae` | REVIEWER r337 (gate) | `gates/grounding-scope-purpose-noun/CONTRACT.md`, `g_spn_*_test.go`, `REVIEW-*.md`, `DIGEST` | yes |
| `1b4af9eac` | BUILDER (green) | `api/grounding/support.go`, `DIGEST` | yes |
| `3b2a1f7b2` | REVIEWER r338 (accept) | `gates/grounding-fronted-lead/mutants/*`, `REVIEW-*.md` | yes |
| `bcb3aeab9` | REVIEWER r339 (gate) | `gates/grounding-frame-clause-boundary/CONTRACT.md`, `g_fcb_*_test.go`, `REVIEW-*.md` | yes |
| `08928c634` | REVIEWER r340 (no work) | `REVIEW-r340-*.md`, `DIGEST` | yes |
| `e2168f9c2` | BUILDER (green) | `api/grounding/support.go` | yes |
| `957bf0c48` | BUILDER (green) | `api/grounding/support.go` | yes |
| `8f52bfdbf` | BUILDER (REPORT-*) | `REPORT-grounding-frame-clause-boundary-*.md`, `REPORT-grounding-scope-purpose-noun-*.md` | yes |
| `2195f0858` | OPERATOR (replay addendum) | `ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md` | yes — evidence zone only |
| `21e4e5841` | REVIEWER r341 (accept) | `gates/grounding-frame-clause-boundary/mutants/*`, `gates/grounding-scope-purpose-noun/mutants/*`, `REVIEW-*.md` | yes |

No commit's role prefix disagrees with its diff scope. No `delegated` label appears in this range
presented as operator-reviewed (the only delegated act touching this window, `D-45`, is correctly
labelled and predates the range).

Spot-checked the OPERATOR replay commit's own substance (not just its scope): `2195f0858`'s message
claims "moved: record 12 of 46 (was 10), 8 of 8; candidate set 4 of 38 (07, 12, 34, 62), 0 of 14
controls" — read the diff directly; the added addendum section states the identical figures and correctly
attributes the gain to `1b4af9eac` (the commit named), consistent with the preceding addendum's own "10 of
46" baseline. Honest.

## §4. Gate laundering — CLEAN in the committed range; see §0 for the live risk

Re-ran all three units' mutant passes independently (not taken from any `REVIEW-*.md`'s own say-so):

```
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-fronted-lead
  -> MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary
  -> 8/8 RED, MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-scope-purpose-noun
  -> MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

No `gates/**` path in the committed range (`c38756915..HEAD`) was touched by a non-`REVIEWER`-prefixed
commit. The temp-mutant/revert pair (`ba31c1dcd`/`1ef7c93e1`) is the standard "apply, confirm RED, revert"
convention, confirmed net-zero above, and did not touch `gates/**` (it exercises `services/agent/compose.go`
to prove `gates/L3.8`'s own X10k mutant, accepted the commit before). The live-tree finding is §0, filed as
`24META-OBS-3`, not double-counted here.

## §5. Parked-item rot — CLEAN

`git log --oneline c38756915..HEAD -- ops/conductor/AWAITING-OPERATOR.md ops/conductor/DECISIONS-PENDING.md
ops/conductor/DECISIONS-LOG.md` is empty — nothing new parked, nothing old silently worked around in this
range. `DECISIONS-PENDING.md`'s `## OPEN` section is empty (see §2). No `AWAITING-OPERATOR.md` row was
referenced or routed around by any commit in range.

## Independently re-run this pass (not taken from any report)

- `CGO_ENABLED=1 go build ./...` → clean
- `sh scripts/citations.sh --check` → `violations=0` (`cited=475 resolving=469 declared=11`)
- `sh scripts/lineage.sh --check` → `violations=0` (`files=428 json-bindings=12`)
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `just tripwire` → `TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED
  count.` (ran several minutes; a stray untracked `scratch_tripwire.txt` in repo root, pre-dating this
  session, shows an EARLIER `just tripwire` invocation killed by `signal 15` plus a `citations.sh` run
  that answered `CENSUS: CANNOT ANSWER` for not finding `OPEN-FINDINGS.md` — almost certainly an
  earlier run from the wrong `cwd` or an impatient wrapper timeout, since both checks are clean from
  the repo root right now and neither script nor the lineage-census gate was touched in this range.
  Noted, not elevated to a finding: it is debris, not a reproducible defect, and leaving a scratch file
  in the repo root is the exact operational-hygiene gap this project's own session memory already
  names. Whoever commits next should `rm scratch_tripwire.txt` first — it is untracked, so it costs
  nothing to drop, but it is not this auditor's file to delete.)
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...`
  → both `ok` — against the live DIRTY tree (§0); confirmed `HEAD` alone (via `git show`) contains none of
  amendment #4's rows, so this GREEN result is only reachable with the uncommitted fix applied.
- `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all` on all three units gated/accepted this range (§4) →
  all RED-then-accepted as claimed.
- `git log --name-status c38756915..HEAD`, full 15-commit output, not sampled — every file touch
  attributed and scoped (§3).
- `git diff c38756915..HEAD` over all five constitution docs → empty (§1).
- `git log --oneline` over `AWAITING-OPERATOR.md`/`DECISIONS-PENDING.md`/`DECISIONS-LOG.md` for the range
  → empty (§5); `DECISIONS-PENDING.md`'s own `## OPEN` section read directly, not sampled.
- `git show HEAD:gates/grounding-absence-cap/CONTRACT.md` / `g_abscap_test.go` grepped for `G-ABSCAP-k`
  / `TestGABSCAPk` → zero both, confirming amendment #4 is wholly uncommitted (§0).
- `stat -f "%Sm %N"` on all 8 dirty/untracked paths, cross-referenced against
  `ops/conductor/DIGEST-20261015.md`'s own per-slot dirty counter — confirms the authorship/ordering
  claim in §0, not assumed from the file contents alone.

## Finding filed

`24META-OBS-3` — routed to `OPEN-FINDINGS.md`, Status `OPEN`, filed by the auditor. Per this pass's own
charter: found, not fixed, not closed. Severity LOW-MED: process/evidentiary-trail gap, not a product
invariant breach — the fix itself measures correctly and ships nothing false; the risk is purely that the
RED state becomes unrecoverable once this lands, same family as the twenty-first pass's `24META-OBS-2`
(a landing step's own missing self-check) and the twenty-second pass's clean read of a similar gap.
Recommend: whoever next commits this amendment splits it into two commits — the reviewer's gate/fixture
state alone first (confirm it is RED by actually running the gate test, not only a disposable probe, since
the fix already exists in the same working tree and the real test is right there to run), then the
builder's fix separately — restoring the same two-commit RED→GREEN trail every prior amendment in this
exact unit's own history has.
