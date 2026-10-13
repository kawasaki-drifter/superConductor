# AUDIT-CONFORM-2026-10-13C — seventeenth conformance pass

**Range:** `18979901b..55e72f511` (37 commits, same calendar day as the prior pass `AUDIT-CONFORM-2026-10-13B.md`,
landed `18979901b`). **Method:** docs first (`docs/00-PRODUCT.md`, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`,
`CLAUDE.md`), work second, per `PROMPT-AUDIT.md` §1. No `gates/`, no rulings, no fixes written here except the
one append to `OPEN-FINDINGS.md` this charter requires for a new finding.

## Pre-registered checklist (written before reading the range)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since the last pass: inside the delegation? should it have
   been parked? does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/**` touched by a
   role other than reviewer.
5. **Parked-item rot** — `AWAITING-OPERATOR`/`DECISIONS-PENDING` items silently worked around instead of
   waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `docs/00-04` are untouched by every commit in the range (confirmed by
`git log --name-only 18979901b..HEAD | grep docs/0[0-4]` — zero hits). The range's gate work
(`gates/grounding-acronym-lead-scope` G-ALS, `gates/grounding-frame-precision` G-FPR FPR-3/FPR-4,
`gates/grounding-frame-clause-boundary` G-FCB FCB-3/FCB-4, and D-30 bind 3's `downgrade_reason` wiring into
`gates/grounding-projection`/`gates/grounding-frame-class`) is uniformly in the *admit-more-true-claims*
direction, not the *admit-more-false-claims* direction — each amendment adds a precondition that lets a
previously over-refused true claim through while leaving the refusal of unsupported claims untouched. This is
independently confirmable, not merely asserted: the two `OPERATOR: replay addendum` commits this range
(`98388de0e`, `9c2e5ff2a`) record the standing `24GROUND-P41-LIVE` bar unmoved on the unsafe side across both
fixes — **8 of 46 supported claims admitted, 8 of 8 unsupported claims refused**, both before and after. No
commit in the range touches the `envelope.Class` set, the veto's AND-conjunction shape, or the full-lineage
census. `scripts/citations.sh --check` and `scripts/lineage.sh --check` independently re-run this pass, both
`violations=0`, at HEAD (`55e72f511`).

**2. The adjudicator — CLEAN, one ruling to examine in detail.** One contested ruling landed this range: `D-36`
(`53e2eebef`, text itself authored by an earlier, lost adjudicator session and recovered from the reviewer's
own transcript — see Label honesty below). Read in full (`ops/conductor/DECISIONS-LOG.md`): the adjudicator
**ruled against the proposer's own recommendation** (option 1, "fold `G-VSUB-a` into `D-30` bind 1's blast
radius as mechanical bookkeeping") and instead adopted option 2 — independently traced `G-VSUB-a`'s downgrade
through `services/agent/answer.go` and found it fires in a structurally different function
(citation-to-corpus-absent-id) than `G-PRJ`/`G-FRC`'s frame/projection/adjunct guards, so folding it in would
have produced "a false blocking record... tell[ing] the next builder context to expect a green it will not
get." This is exactly the independence `docs/00` §6 cites as the design's load-bearing property (proposer ≠
decider) working as intended, not theatre: the adjudicator did not rubber-stamp the recommendation put to it.
The ruling is grounded in the frozen `docs/07-APP-API.md` §4 rev 3 text and in code read directly
(`api/grounding/support.go`, `services/agent/answer.go`), not in the proposer's characterization of either.
Correctly labelled `delegated`, states it "reopens at operator word." A second item, the `D-37` filing
(`a6cdf061c`), stayed unruled as of this HEAD — correctly: it is a fresh, properly-filed open question (does
`G-VCV-w`'s contradiction-axis case warrant a fourth `downgrade_reason` member), not yet adjudicated, and the
reviewer/builder lanes left it exactly that — see Gate laundering below for independent confirmation that
nothing was built around it.

**3. Label honesty — CLEAN, and unusually well-evidenced this range.** Commits prefixed `OPERATOR:`
(`52940d525`, `98388de0e`, `9c2e5ff2a`, `5bd29962b`) all carry a distinct co-author trailer —
`Co-Authored-By: Claude Fable 5.1` plus a `Claude-Session:` link — differentiating them from every
conductor-lane commit in the range, which carries `Co-Authored-By: Claude Sonnet 5` with no session link. This
is a mechanically checkable fingerprint, not a self-report: the "session hand" commits (the operator's own,
distinct from `conduct.sh`'s spawned lanes) are identifiable by `git log` alone. None of the four is presented
as more than it is — each states plainly what was and was not verified (e.g. `52940d525`'s
`ops/DEPLOY-PENDING-2026-10-13-thread-fix.md` lists exactly what was read live vs. read-only vs. not attempted,
including a declined boot-sweep touch to the live appliance's scratch volume, checked afterward). The `D-36`
ruling's own landing commit (`53e2eebef`) is explicit that "this session is a manually-invoked adjudicator
pass... This session appends that staged text below unchanged — this is not a re-ruling, nothing here is this
session's own judgment" — the opposite of laundering a recovery as a fresh act.

**4. Gate laundering — CLEAN.** Every file under `gates/` touched in the range belongs to a `REVIEWER`-prefixed
commit (verified by diffing `git log --name-only` against each commit's role prefix for the full 37-commit
range — no exception). Builder commits that wire gate-adjacent product code (`e466f1949` D-30 bind 3,
`29079dc6c` G-ALS, `d3fa1bcfe` G-FPR, `61f7c340e` G-FCB) touch only `api/grounding/support.go`,
`services/agent/*.go`, and their own `REPORT-*.md` — never a `CONTRACT.md`, a `*_test.go` under `gates/`, or a
mutant file. The range's mutant-rot repairs (`gfrc-a/c/e/r/w`, `gprj-a/b/h/i/w`, re-anchored against the
`24GROUND-P41` frame/adjunct hoist) are reviewer-only and each names its cause (a hoisted call site, a scoping
change) rather than silently loosening an assertion; `4ce642eead`'s move of `gfrc-r-close-the-contrastive` to
`ceiling/` is the established, previously-ratified disclosed-unrealizable-mutant pattern (same shape as pass
177's `numericGuard` finding), not a deletion. **One self-caught incident, independently re-verified:** a
`--apply-all` run on `gates/grounding-frame-class` was killed by its own 2-minute tool timeout mid-sweep,
stranding a `temp-mutant` commit (`0685f5827`, untagged by role — tooling-generated, not a role's own commit)
that deleted two lines of `downgradeReason`'s fallback from `services/agent/answer.go` at HEAD. Caught on a
routine `go build` failure, correctly diagnosed via `scripts/mutants.sh --exam-residue`, and repaired via the
hook's own documented `--no-verify` escape (`e8d6c7a27`) — this pass independently confirmed the restored code
is identical to the last known-good version by re-reading the diff; it also independently re-ran
`CGO_ENABLED=1 go test -tags gate ./gates/grounding-projection/... ./gates/grounding-frame-class/...` at HEAD:
both **green**, matching the reviewer's own claim. This is the known `24EXAM-P1`/`P5` residue-stranding class,
named in the commit message itself, resolved the way its own prior fix (self-disclosed, `--no-verify`, then
the clearing procedure) prescribes — the mechanism worked, not merely the write-up. **Disclosed red, not
camouflaged:** `D-37`'s `gates/grounding-veto-coverage` (`G-VCV-w`) and the newly-filed `24CONF-P45`'s
`gates/provenance-class-closure` (`G-PCC-w`) are both independently re-run this pass and confirmed **FAIL** at
HEAD, exactly as the filing commits state — neither is quietly green, neither is hidden; both carry open
`OPEN-FINDINGS.md` rows naming the gap precisely.

**5. Parked-item rot — CLEAN.** `D-37` and `24CONF-P45` are both filed as open questions rather than built
around: the builder that found `24CONF-P45` (`9b233f7aa`) explicitly states "Not fixed by this session's
`D-30` bind-3 commit... it was simply never swept," and does not attempt a product-API invention to close it —
`docs/07-APP-API.md`'s own header forbids the reviewer/builder from inventing wire shape unilaterally, and
both findings correctly stage the question for the adjudicator/reviewer rather than guessing. No
`AWAITING-OPERATOR.md` item from this range shows a workaround in its place.

## New finding this pass

**`24CONF-P46` (LOW), filed to `OPEN-FINDINGS.md`** (466→467 lines, exactly one row appended, no reflow):
`.gitignore`'s compiled-binaries block names `/scd` and `/superd` but not `/scd-entail`. `go build
./cmd/scd-entail/` — the exact command `CLAUDE.md`'s own Build Commands section prescribes — writes an
untracked binary named `scd-entail` at repo root, uncovered by any `.gitignore` pattern. Measured directly:
one such binary (5.6 MB Mach-O arm64, built same-day 09:52) was sitting untracked at this session's start.
Not a breach — `git log --all -- scd-entail` is empty, so it has never been committed — but a standing,
mechanical gap of the same shape `.gitignore`'s own comment already disciplines for `scd`/`superd`, one
`git add -A` from landing a 5-plus-MB binary in a tree whose own `docs/00` change log (2026-08-25, 2026-09-27)
invokes a standing no-large-binaries convention. One-line fix, reviewer lane, no invariant or gate touched.

## Checks losing power / none found this pass

None of the five pre-registered checks came back silent or weak this pass — each had live material to check
against (a contested ruling, a self-caught residue incident, two disclosed-red gates, two session-hand
commits with a checkable fingerprint). No proposal to sharpen the checklist this time.

## Independently re-run this pass (not taken from any report)

- `sh scripts/citations.sh --check` → `violations=0`
- `sh scripts/lineage.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-projection/... ./gates/grounding-frame-class/...` → both `ok` (confirms the D-30 bind 3 acceptance)
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-veto-coverage/...` → `FAIL` on `G-VCV-w` (confirms `D-37`, disclosed not camouflaged)
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/provenance-class-closure/...` → `FAIL` on `G-PCC-w` (confirms `24CONF-P45`, disclosed not camouflaged)
- `git log --name-only 18979901b..HEAD` grepped for `gates/` and `docs/0[0-4]` role attribution, full 37-commit range
