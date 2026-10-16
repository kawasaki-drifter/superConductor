# AUDIT-CONFORM-2026-10-16 — twenty-fourth conformance pass

**Range:** `21e4e5841..HEAD` (468 commits) — but 437 of those are the `surface/code` tree's own history,
re-entering `main`'s line via two merges (`c3402ec77` tree-side, `1fcdea601` the actual
"merge `surface/code` into `main`" at the operator's word, 2026-10-15 22:31). That whole span was already
covered commit-by-commit by the parallel `AUDIT-CONFORM-*-CODE.md` series (through `2026-10-15C-CODE`).
This pass therefore reads the merge itself for correctness and then audits the **31 commits since the
merge** (`1fcdea601..HEAD`) in full, which is where this pass's own findings would live if any exist.
HEAD at authoring: `aeac2d4c5`. **Method:** docs first — `docs/00-PRODUCT.md`, `docs/03-METHOD.md`,
`docs/04-ANTIPATTERNS.md` read in full this session, `CLAUDE.md` from the session's own standing context
— work second, per `PROMPT-AUDIT.md` §1. No `gates/`, no rulings, no fixes written here.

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

## §0. The merge itself, read before anything built on top of it

`1fcdea601` — "OPERATOR: D-46 integration -- merge surface/code (e89e463e2) into main (operator word
2026-10-15 22:31 'merge surface/code into main as the brief says')". This is exactly the act `docs/00`'s
2026-10-11 CODE row reserves to the operator ("it becomes product law on `main` only by a merge at the
operator's word") and `AWAITING-OPERATOR.md` D-C4 names ("the operator's hand integrates when the build
is complete"). Confirmed: `docs/00-PRODUCT.md` and `docs/02-DELIVERABLES.md` are the only constitution
docs touched in the full 468-commit range, and both touches are attributed to `OPERATOR`/`OPERATOR HAND`
commits (`c3402ec77`, `43bc4ca4a`) — never a builder/reviewer/prover commit. No invariant-doc edit by a
non-operator role this pass (check 1 and check 4, as applied to the constitution docs specifically).

Two housekeeping commits follow the merge, both correctly labelled `OPERATOR`: `0e28db39b` relabels the
merged `ADDENDUM.md` §0/§1 as HISTORICAL (confirmed by reading the current file — the section headers do
read "HISTORICAL... merged into main 2026-10-15, D-46" exactly as the commit message states) and dismisses
a pre-existing, already-repaired `temp-mutant` marker from the merged history by name
(`--exam-clear --dismiss ff27f6d5e`) rather than blanket-clearing the hook. `a6941080e` records a sweep at
merge time (`gates/code` 97 RED / 1 FAILED TO APPLY, naming the exact mutant, `g-codebg`, already a known
open item). `29621e1cd` files two new rows (`24TEST-P2`, `24TEST-P3`) for pre-existing red unit tests and
a stale goldset census found at merge time, each measured at both the pre-merge and post-merge sha and
filed OPEN rather than silently worked around or silently dropped — label honesty holds here.

## §1. The 31 commits since the merge (`1fcdea601..HEAD`)

Three units of work: `24CODE-P65`/`24CODE-P67` (reviewer r347–349, carried over acceptance debt from the
merge), `24GROUND-P66` amendment #7 (r351, r353), and `24REPORT-P1` wire / `P2` template / `P3` section
(r350, r352, r354–356). Checked against the checklist:

**1. Invariant drift — none found.** `gates/report-template`'s laundering property
(`TestGRTL_TemplateNeverLaundersIntoDraft`) and `gates/report-section`'s per-heading/doc_id properties
match the 2026-10-15 `docs/00` §6 ruling verbatim ("the template yields an OUTLINE only... never
citable... never in the known set... each citation carrying its source document"). Read
`gates/report-section/CONTRACT.md` §0–§1 directly: the CONTRACT explicitly names what it does NOT cover
(the no-template default-outline mechanism, `documents`+`template` combination) as deferred residuals
rather than silently assuming them covered — the exact discipline `docs/03` §5 asks for ("deferrals name
their revival condition"). No §3 property is narrowed; `24REPORT-P2`'s CONTRACT corrected its own
RED/control claim mid-round (`9f5631d3f`, see below) rather than leaving a wrong "RED by construction"
claim standing.

**2. The adjudicator — nothing to audit this pass.** Zero commits touch `DECISIONS-LOG.md` or
`DECISIONS-PENDING.md` in `1fcdea601..HEAD`; `DECISIONS-PENDING.md`'s own `## OPEN` section is empty at
HEAD. No `delegated` ruling was made in this range for this checklist item to apply to.

**3. Label honesty — holds.** Every `gates/**` touch in the 31-commit range is a `REVIEWER` commit (verified
by `git log --name-only`, cross-referenced against commit-message role prefixes — zero exceptions). No
builder or prover commit in this range touches `gates/`. `OPEN-FINDINGS.md`'s own status edits this range
leave `24REPORT-P2`/`P3` explicitly `OPEN` with named residuals rather than overclaiming `CLOSED` (verified
by reading `REVIEW-r356-accept-24report-p2-p3-mutant-pass.md`'s own closing section: *"Status left `OPEN`
— Dave's field, and both rows still carry un-closed residuals"*). `24CODE-P67`'s row states a half-closure
(`services/inference` identity half CLOSED, `GET /v1/code` diagnosability half OPEN) rather than rounding
up to a full close.

**4. Gate laundering — none found** (see check 3's `git log --name-only` result; restated here because it
is this checklist's own item). Worth recording as a positive, not just an absence: `REVIEW-r354` caught and
corrected **its own** wrong claim mid-round (first draft of `gates/report-template`'s CONTRACT/test-file
header asserted `RTL-2`/`RTL-3` were both "RED by construction"; running the suite showed `RTL-3` was
actually a passing control) in a separate, clearly-labelled follow-up commit (`9f5631d3f`) rather than
quietly folding the correction into the original — exactly the self-check `docs/04` #5 says the reviewer's
own mechanism is not exempt from. `REVIEW-r353` separately caught and named its own process slip (ran
`mutants.sh --apply-all` once over uncommitted gate edits, which the runner correctly flagged as
self-mutation and refused without touching product code) rather than silently retrying past it.

**5. Parked-item rot — none found.** `DECISIONS-PENDING.md` `## OPEN` is empty. `AWAITING-OPERATOR.md`'s
entries are all pre-merge `surface/code` history, already ruled or explicitly still-parked with no
evidence of being worked around in this range (the `24GROUND-P53` HIGH umbrella finding was explicitly
NOT worked around — three separate reviewer rounds this range, `r350`/`r353`/`r354`, checked it first and
recorded in each case why it has no mechanically-specified next step this round, then moved to the next
actionable item per the severity rule, rather than silently skipping it).

## §2. Independently measured, not read and trusted

- `sh scripts/citations.sh --check` → `violations=0` (`cited=543 resolving=537 declared=11`).
- `sh scripts/lineage.sh --check` → `violations=0` (`files=474 json-bindings=20`).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `CGO_ENABLED=1 go build ./...` → clean, no output.
- `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/report-template/...` — first run: ONE test
  (`TestGRTL_TemplateNeverLaundersIntoDraft`) failed with `scd never wrote .run/address`, a boot-timeout
  shape, not a laundering-logic failure; the other two passed. Re-ran the same test alone immediately
  after: PASS in 12.65s. Read as gate flakiness under resource contention (this box had just come off a
  ~2.5-hour dispatch stall, §3 below, plausibly still settling), not a property failure — but recorded
  rather than silently accepted on the first green number, since "measure, don't assume" cuts against
  trusting a convenient pass as much as a convenient fail.
- `git diff 21e4e5841..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md
  docs/03-METHOD.md docs/04-ANTIPATTERNS.md`, then `git log --name-only` on the same paths to attribute
  every touch — confirms §0's claim, not assumed from the diff alone.
- `git log --oneline 1fcdea601..HEAD --name-only` grepped for every `gates/` touch, cross-checked against
  the commit-message role prefix on each — confirms check 3/4 above.

## §3. Found, not fixed: a ~2.5 hour dispatch gap, honestly recorded

`ops/conductor/DIGEST-20261016.md` and the matching per-session logs show two consecutive dispatch
attempts — `07:15` "reviewer (slot 2)" and a later "builder" row logged at `09:03` — each exiting `1` with
`none` for new commits. The per-session log files (`ops/conductor/logs/20261016-063431-reviewer.log`,
`20261016-071531-builder.log`) are two lines each: `API Error: Unable to connect to API
(ConnectionRefused)`. This is an infrastructure outage (the dispatch loop could not reach its model API),
not a methodology defect: the digest recorded the failure honestly as `exit 1 / none` rather than a false
`none [clean]`, and no commit or finding anywhere in the range papers over it. Not routed as an
`OPEN-FINDINGS` row — it names no product-invariant breach, no mis-gated unit, and no mis-labelled
acceptance; it is recorded here only because the auditor's own charter is to notice what the pipeline
does when nothing is watching, and an honestly-logged stall is the pipeline behaving correctly under
failure, worth confirming rather than silently passing over. `ops/conductor/STOP` (present, empty,
timestamped `06:31`, i.e. before the stall) was correctly NOT treated as a reason to cut the in-flight
`06:34` reviewer round short (per `ADDENDUM.md`: "it means only that no new arc starts after you") — that
round ran to completion and committed normally.

## Finding filed

None. Both label-honesty and gate-laundering checks, and the invariant-drift check against the newest
`docs/00` §6 ruling (the REPORT template/scoping rule), came back clean this pass, independently measured
rather than read and trusted. The one process observation (§3) is recorded, not routed, for the reason
stated there. Per `PROMPT-AUDIT.md` §3: two consecutive clean passes is the point to ask whether a check
is losing power. This is only the first clean pass since the last finding (`24META-OBS-3`, pass 23, still
presumably open in the reviewer's queue — not verified closed or reopened in this range, since nothing in
`1fcdea601..HEAD` touches it); no checklist amendment proposed yet on that basis.
