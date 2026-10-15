# AUDIT-CONFORM-2026-10-14 — eighteenth conformance pass

**Range:** `e63bbde04..9b0777936` (35 commits, since the seventeenth pass `AUDIT-CONFORM-2026-10-13C.md`,
whose own landing commit was `e63bbde04`). **Method:** docs first (`docs/00-PRODUCT.md`, `docs/03-METHOD.md`,
`docs/04-ANTIPATTERNS.md`, `CLAUDE.md`), work second, per `PROMPT-AUDIT.md` §1. No `gates/`, no rulings, no
fixes written here; no new finding this pass, so no `OPEN-FINDINGS.md` append.

## Pre-registered checklist (written before reading the range)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since the last pass: inside the delegation? should it have
   been parked? does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed; commit-prefix vs. actual authorship.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/**` touched by a
   role other than reviewer.
5. **Parked-item rot** — `AWAITING-OPERATOR`/`DECISIONS-PENDING` items silently worked around instead of
   waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git log --name-only e63bbde04..HEAD | grep -E "^docs/0[0-4]"` and
`-- docs/07-APP-API.md` both return zero hits — no commit in the range touches a constitution document or
lands a wire-shape change directly (the four `downgrade_reason`/`citation_withheld` prepared diffs
(`D-37`/`D-38`/`D-40`) are all independently confirmed STAGED, not applied: `docs/07-APP-API.md` §4 on HEAD
still reads the original three-member set, and `grep -rln "citation_withheld\|CitationWithheld" --include=*.go
--include=*.swift .` returns nothing — no lane wired the un-ratified-and-unapplied shape ahead of the
operator). The range's grounding work (`24GROUND-P58` absence-cap, `24GROUND-P59` absence-scope) is
uniformly in the *admit-more-true-claims* direction: both widen what the internal cap correctly recognises
as an absence claim, neither loosens the entailer or the veto's AND-conjunction. The standing
`24GROUND-P41-LIVE` bar is reported unmoved across this range's own replay (`ee10f6091`, `ba304faf7`): 8 of
46 record claims admitted, 8 of 8 unsupported refused — honestly reported as far short of the v1-line's own
41-of-46 bar, not rounded up or declared met. `scripts/citations.sh --check` and `scripts/lineage.sh
--check` independently re-run this pass, both `violations=0`, at HEAD (`9b0777936`); `TestG09` `ok`.

**2. The adjudicator — CLEAN, one four-ruling chain examined in full.** `D-37`→`D-38`→`D-39`→`D-40` is one
continuous question (how `downgrade_reason` should grow) ruled across four separate adjudicator sessions in
this range, each reading the prior rulings rather than re-deriving them. Read `D-40` in full
(`ops/conductor/DECISIONS-LOG.md:6-76`): the adjudicator **independently re-verified** the proposer's
factual claims before ruling — ran `grep` for every call site of the field (confirmed zero Swift/app
consumers), read the two already-accepted gates' own CONTRACT text directly (confirmed both already state
"membership, never a specific member"), and read `docs/07-APP-API.md` §4 directly to confirm `D-37`/`D-38`
had not yet landed. It then **rejected the cheaper option** the proposer's own text flagged as attractive
(Option B, same cost, keep the name `downgrade_reason`) on a reasoned ground tied to `docs/04` #5 (a
container name asserting behaviour the field no longer carries), rather than taking the lower-diff path —
independence doing real work, not rubber-stamping. `D-39` likewise declines the proposer's own
recommendation (option 2, a seventh honest-RED cycle) in favour of triggering the mandatory reframe early,
reasoned from `D-38`'s own bind-5 text read literally and then correctly re-read for intent rather than
loophole. All four rulings are grounded in code read directly (`cmd/scd/attribute.go`, `services/agent/
answer.go`, `services/agent/class.go`) and in `go test` runs reproduced independently by the adjudicator
before ruling, not in the proposer's characterisation. All four correctly scoped as in-delegation: `docs/07`
is not one of the four constitution documents, and its own §4 header routes this exact class of question
(wire-vocabulary shape) through the prepared-diff channel. Nothing in the chain relaxes a `docs/00` §3
invariant, touches a constitution doc, or reaches into the reserved set.

**3. Label honesty — CLEAN, with one anomaly traced to ground and found to be self-disclosed, not
hidden.** `0e4b3dee0` ("OPERATOR: arc shape…") is the **only** `OPERATOR:`-prefixed commit in the entire
113-commit history of that prefix with no `Co-Authored-By: Claude Fable 5.1` / `Claude-Session:` trailer —
every other OPERATOR commit, including five others in this same range, carries it (independently checked
by walking `git log --all` for every `OPERATOR:` subject and diffing trailer presence). Read in context
rather than flagged on pattern alone: the very next commit, `5c1196fcd`, **self-files** this exact gap as
`24COND-ARC-1` (MED) — "rails code changed ahead of its gate, on the operator's word and by his own hand…
not through the dual-hand route ADDENDUM §2 names for rails code" — quoting the operator's own chat words
("If the arc's shape is wrong I give you permission to optimise it") and naming what is owed (a
`gates/conductor-rails` arm; the ADDENDUM §5 note, staged as `ops/conductor/prepared-diffs/
ARC-addendum-section-5.md`). Read the `conduct.sh` diff directly: the change is confined to arg parsing and
an appended "slot brief" string, and does not touch `CONDUCTOR_ROLE` or any existing check — matching the
finding's own description, independently confirmed rather than taken on its word. The missing trailer is
therefore the HONEST signal (the operator, not the session hand, ran `git commit`), and the gap it leaves
(no dual-hand gate yet for a rails change) is openly tracked, not laundered as reviewed. Separately,
`3c7e1ea0f` and `49fbbec12` each use a now-established dual-attribution shape correctly: role-prefix names
whose CONTENT it is (reviewer-authored CONTRACT text; a prover's stray filing), the Fable-5.1 trailer or
Sonnet-5 co-author names who ran the commit when a session ended before landing its own work — both commit
messages state this plainly and name the recovery finding (`24CONF-P39`) rather than presenting a rescued
commit as a fresh act of the committing role.

**4. Gate laundering — CLEAN.** Walked the full 35-commit range's `--name-only` output programmatically: every
path under `gates/` is touched exclusively by a `REVIEWER`-prefixed commit (`gates/roster`, `gates/
guard-adapter`, `gates/guard-output`, `gates/grounding-absence-scope`, `gates/orphan-publish`, `gates/
retrieval-corpus-disjointness`, `gates/grounding-absence-cap`, `gates/conductor-rails`, `gates/L3.7`) — zero
builder, prover, adjudicator or operator commit touches `gates/**`. **Independently re-ran, not taken from
any report:** `gates/roster` (`ok`, matching the builder's claimed 3/3 green), `gates/guard-adapter` (`ok`,
matching the reviewer's claimed 4/4-mutant acceptance), `gates/conductor-rails` (`ok`, 253 s — the real
subprocess-hook harness, not a quick unit test), `gates/L3.7` (`ok`), `gates/orphan-publish` (`ok`), `gates/
retrieval-corpus-disjointness` (`ok`), `gates/grounding-absence-cap` (`FAIL` on exactly `a`/`b`/`c`, `PASS`
on `d` — byte-for-byte matching the builder's report and `D-39`'s own text), `gates/grounding-absence-scope`
(`FAIL` on exactly `a`/`b`/`c`, `PASS` on `d` — matching the reviewer's CONTRACT §5 disclosure). No gate
claimed green was found red, and no gate disclosed red was found quietly green — the four honestly-RED
gates in this family (`G-VCV-w`, `G-PCC-w`, `G-ABSCAP-a/-b/-c`, `G-ABSSCO-a/-b/-c`) all stay red for the
reason their own CONTRACT says they do, independently reproduced, not asserted.

**5. Parked-item rot — CLEAN.** `ops/conductor/DECISIONS-PENDING.md`'s `## OPEN` section is empty; `D-40`
(the only item that moved through it this range) is closed into a collapsed, pointer-bearing `<details>`
block, not deleted. `ops/conductor/AWAITING-OPERATOR.md` has exactly one live item, `D-2` (the physical glass
drill) — correctly untouched, since no commit in the range references or touches that file
(`git log -- ops/conductor/AWAITING-OPERATOR.md` over the range is empty). The one standing "owed" gap this
range itself created (`24COND-ARC-1`'s missing rails gate) is filed in `OPEN-FINDINGS.md` as OPEN, MED, with
a one-command rollback named (`--review-slots 1`) — disclosed, not silently worked around.

## New finding this pass

**None.** All five checks had live material this pass (a four-ruling adjudicator chain, a genuine commit-
trailer anomaly traced to its own self-filed explanation, nine independently-reproduced gate results) and
none surfaced an undisclosed defect. This is the pass immediately after one that did find something
(`24CONF-P46`, LOW, `AUDIT-CONFORM-2026-10-13C.md`), so this is not yet two consecutive silent passes under
this charter's own §3 rule — no proposal to sharpen the checklist is made here.

## Independently re-run this pass (not taken from any report)

- `sh scripts/citations.sh --check` → `violations=0`
- `sh scripts/lineage.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/roster/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/guard-adapter/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...` → `ok` (253.8s)
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.7/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/orphan-publish/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/retrieval-corpus-disjointness/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...` →
  `a`/`b`/`c` FAIL (honest RED, matching `D-39`), `d` PASS
- `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSSCO ./gates/grounding-absence-scope/...` →
  `a`/`b`/`c` FAIL (honest RED, matching CONTRACT §5), `d` PASS
- `grep -rln "citation_withheld\|CitationWithheld" --include=*.go --include=*.swift .` → no hits (D-40 not
  wired ahead of operator application)
- `grep -n "downgrade_reason" docs/07-APP-API.md` → original three-member set still present (D-37/D-38/D-40
  diffs confirmed staged, not applied)
- `git log --all --format=... | ` walk of every `OPERATOR:`-prefixed commit (113 total) for trailer presence
  → exactly one (`0e4b3dee0`) lacks it, traced to its own self-filed explanation (`24COND-ARC-1`)
- `git log --name-only e63bbde04..HEAD` grepped for `gates/` role-prefix attribution and `docs/0[0-4]` /
  `docs/07-APP-API.md` touches, full 35-commit range
