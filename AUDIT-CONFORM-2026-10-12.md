# AUDIT-CONFORM-2026-10-12 — nineteenth conformance pass

*Conformance auditor, `PROMPT-AUDIT.md`. Frozen docs read first, work examined second, per §1. Finds,
fixes nothing.*

## Range

`ecff7aca6b200014494f336d00e1c74f230edef8` (`AUDIT-CONFORM-2026-09-25`'s own HEAD) → `HEAD` (`3bbd471b7`),
91 commits, 2026-09-25 11:32 → 2026-10-12 00:57. The widest range any pass in this series has covered: it
spans the close of the `24RETR-P21` verifier campaign (RULED NEGATIVE RESULT, incumbent entailer stands),
the file-bus broker's first build and first attended run, the entire L3.8 Explainer campaign (gate →
accept → three operator-filed holes `24L38-P1/P2/P3` → a fourth, `24L38-P4`, found and closed by the
reviewer lane itself), three adjudicator rulings (`D-27`, `D-28`, `D-29`), a shell control-audit and
release-branch cut, two reserved-set extensions, and six `docs/00` §6 rows.

## Pre-registered checklist (written before reading any of this window's work)

From `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`,
`PROMPT-AUDIT.md` §2:

1. **Invariant drift** — any accepted change narrowing a §3 property of `docs/00`.
2. **Adjudicator fidelity** — every `delegated` ruling since `D-26` (`D-27`, `D-28`, `D-29`): inside the
   delegation, reserved-set checked first, grounds actually present in the docs cited, bindings
   load-bearing not decorative.
3. **Label honesty** — delegated work never presented as operator-reviewed; `Status` cells correctly
   labelled.
4. **Gate laundering / mutant discipline** — only reviewer lane touches `gates/**`; any claimed
   mutant-RED pass verified by measurement, not by reading.
5. **Parked-item rot** — the prior pass's own finding (`24CONF-P30`) and other OPEN findings
   (`24CONF-P27`/`28`/`29`/`31`): worked, correctly parked, or silently routed around? Plus the
   newly-reserved "loop's own instructions" set (`docs/00` §6, 2026-10-11): any lane edit a `PROMPT-*.md`,
   agent definition, or `ops/conductor/ADDENDUM.md` itself, rather than proposing it?

## Finding — routed to `OPEN-FINDINGS.md`

**`24CONF-P33` (HIGH) — a seam edit silently decertified two already-accepted `gates/` units while a
third unit's own "19/19 green" check-in and the ledger's own `24L38-P4`/`24GROUND-P41` rows cite a
reviewer-round record that was never committed.** Full evidence and grounds are in the `OPEN-FINDINGS.md`
row; summary here, with the measurement commands.

Independently run (not taken from any report), tree restored clean, `git status --short` re-checked after:

```
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/L3.8
  x10h-unknown-tag-admitted.sh: GREEN (gate STAYED GREEN under this mutant — VACUOUS)
  x7-report-forces-measured.sh:  FAILED TO APPLY (anchor pre-dates AssembleExplanation's new args)
  x9-summary-from-draft-directly.sh: FAILED TO APPLY (anchor pre-dates assembleSummary's new arg)
  MUTANT PASS FAILED

CGO_ENABLED=1 sh scripts/mutants.sh --verify-applies gates/grounding-projection
  gprj-c-refuse-the-world.sh: ROTTED
  gprj-w-suppress-the-witness-instead-of-downgrading-it.sh: ROTTED

CGO_ENABLED=1 sh scripts/mutants.sh --verify-applies gates/grounding-frame-class
  gfrc-w-suppress-the-witness.sh: ROTTED

CGO_ENABLED=1 sh scripts/mutants.sh --verify-applies gates/grounding-support
  all 6 recorded mutants still apply   <- clean, narrows the blast radius
```

`x10h` was re-run in isolation a second time (`--apply gates/L3.8/mutants/x10h-unknown-tag-admitted.sh`)
and reproduced identically. The root cause of the two `gates/L3.8` apply-failures and the three
cross-unit rots is the same commit chain: `8e8a5951d` ("shared span/classifier infrastructure wired into
ask+report") and `a5477ad3b`/`918efef17` (the X10(f)-(j) composer work) changed
`AssembleExplanation`'s/`assembleSummary`'s signatures and touched the shared `api/grounding/support.go`
surface that `gates/grounding-projection`'s and `gates/grounding-frame-class`'s mutants anchor on — those
two units' own test files were never edited, so nothing in this window's reviewer rounds had reason to
look at them, and nothing did. `gates/grounding-support`, checked for comparison, is untouched and clean.

This is the third occurrence of the identical class in this project's own history (`docs/04` #10 and #3,
the meta-antipatterns — *"a gate that measured a proxy,"* *"a name that points at nothing"*; the
`gprj-c-refuse-the-world.sh` mutant's own comment already records being *"ROTTED AGAIN by the same
defect its own repair note names"* at r128, 2026-08-14, after a first rot at r127). It recurred this
window specifically because the one discipline that would have caught it — a `--verify-applies` sweep
over any unit whose underlying file a round just edited — was not exercised across the seam, even though
the SAME reviewer lane, SAME window, got this right for a different unit: `24CONF-P31`'s acceptance
(`4f378cc8d`) explicitly re-ran the full `gates/conductor-rails` mutant sweep and recorded that none of
eight prior mutants rotted despite the fix touching the same file. The miss here is an omission, not a
different standard — named so the next reviewer round copies the `P31` shape, not this one.

The dangling citation is a second, smaller instance of the same disease class riding alongside the rot:
`OPEN-FINDINGS.md`'s own `24L38-P4` row (line 398) says "detail in `REVIEW-r251-...md`" and the
`24GROUND-P41` row (line 401) cites "(`REVIEW-r251`, `24L38-P4`)" — but `git log --diff-filter=A
--name-only -- 'REVIEW-r251*'` returns nothing; no such file was ever committed. The round's actual
narrative (the diagnosis that the frozen record's backend attribution, not its numbers, was wrong; the
correction to `l38ComposeMeasuredTexts`/`wantRefused`; the mutant-authoring decision) lives only in the
commit message of `652a39b43` and in these two dense ledger paragraphs — every other round in this window
(`r246` through `r250`) produced its own committed `REVIEW-r25N-*.md`; this one, despite being named
"r251" four times across the ledger and the commit message, did not.

**Graded HIGH, not MED, for three reasons stated together:** (1) the blast radius crosses unit
boundaries — the seam mandate's own failure shape, not a self-contained slip; (2) it lands on exactly the
two units (`grounding-projection`, `grounding-frame-class`) whose behavioral certification `24GROUND-P41`
— a HIGH, live-reachable, IMMUTABLE-invariant finding filed in this SAME window — already says is
backend-conditional; their mutant-pass certification being simultaneously unsound makes that finding's
"accepted" units doubly uncertified right now, not merely stale; (3) nothing has yet mislabelled the
result — no round has called the L3.8 X10 set or the two grounding units "ACCEPTED" post-rot — so this
is filed while it is still a measurement gap and before it becomes a false acceptance claim, which is the
preventive case this lane exists to make.

**Not gate laundering, not label dishonesty.** No lane closed anything improperly; the final builder
commit's own claim ("L3.8 X10 gate green, 19/19") is narrowly true — the tests do pass — and is not
itself a mutant-pass or acceptance claim. This is a verification gap caught before use, the same
distinction the eighteenth pass drew for `24CONF-P30`.

## Other checks

### 1. Invariant drift — clean

Every commit touching the five constitution docs this window touches only `docs/00-PRODUCT.md`, and only
as additive §6 change-log rows (six: `D-26`/`D-27` cap ruling, `24RETR-P21` closure, X9/L3.8-first pin,
reserved-set extension + `docs/07` rev 2, shell-control-audit practice, X10/`24L38-P1`). Read each row in
full (reproduced in this pass's own context from the live file): none narrows, relaxes, or reinterprets a
§3 property. The reserved-set EXTENSION (adding "changes to the loop's own instructions") *tightens* the
delegation, which is the opposite direction from drift. `docs/01`–`04` are untouched this window entirely
(`git log` over the range against all four returns nothing).

### 2. `D-27`, `D-28`, `D-29` — all three re-verified, hold

All three read in full from `ops/conductor/DECISIONS-LOG.md`, not summarized from any report.

- **`D-27`** (regenerate a clean Phase-2 corpus rather than hand-edit frozen evidence): reserved-set check
  done first and correct (not distribution, not the v1.0 set, not a §3 relaxation, not a constitution
  amendment, not a physical act, not MBOM); grounds are `guard-paths.sh`'s own header comment and
  `docs/00`'s 2026-08-27 generalizable-form row, both independently legible in the files named; a
  consideration against the ruling is stated (two divergent corpus files in the tree) and weighed, not
  waved away. Execution verified: `gates/retrieval-corpus-disjointness`'s `TestGRCD_a` independently
  re-run GREEN against the real committed replacement file; original contaminated file confirmed
  untouched.
- **`D-28`** (seed `gates/L3.8`'s X4 fixture by direct SQL into the sqlite file, not a `knowledge.Store`
  API addition): reserved-set check done first; explicitly declines to resolve the harder generalization
  question (`docs/08` §3's fixture-isolation precedent extended to `Store`) because an alternative that
  never raises it is cheaper and fully in-delegation — a deliberate, stated scope narrowing, not an
  oversight. `knowledge.Store`'s exported surface confirmed untouched by the actual commit (`eb1ec0ec1`).
- **`D-29`** (activate the real on-box entailer in `gates/L3.8`'s own harness): the most load-bearing of
  the three. Grounds are `docs/03-METHOD.md` §5 ("field-real means the input comes from the real
  producer," "a gate must observe the effect, not a proxy for it") — both phrases verified present,
  verbatim, in this pass's own direct read of `docs/03` §5 before reading this ruling. The ruling
  explicitly separates the operator-session-hand's `ADDENDUM.md` note ("the option that tests what
  ships") from its own grounds — "cited here as corroborating input, not as the grounds for the verdict" —
  which is the adjudicator correctly refusing to let the proposer's own preferred framing substitute for
  independent reasoning, exactly the proposer-never-equals-decider property this lane exists to protect.
  A consideration against the ruling is stated (the unit stops being self-contained; a fresh clone without
  the resident entailer artifacts now fails closed) and weighed rather than dismissed. Execution verified
  directly: `l38Boot` now sets the four `SC_ENTAIL_*` vars from the exact pinned paths the ruling names
  (read in `gates/L3.8/harness_l38_test.go`); the predicted effect (X10f, the forcing property, goes from
  RED to GREEN) is independently reproduced in this pass's own `--apply-all` run above.

**Verdict: all three hold — well-grounded, reserved-set-checked, and each argues at least one
consideration against itself, which is the form the role requires and not merely a formality here (D-29's
self-distancing from the operator note is real work, not boilerplate).**

### 3. Label honesty — clean

Every ruling in `DECISIONS-LOG.md` this window is marked `delegated` and "reopens at operator word."
`AWAITING-OPERATOR.md`'s entries for `D-26`/`D-27` correctly show RESOLVED-by-operator-word, not silently
closed. The repeated `ADDENDUM.md`/`docs/00` phrase for the 2026-10-11 night pins — "written by the
operator's session hand, not read by him first, his to overrule" — is applied consistently everywhere an
OPERATOR-prefixed commit drafts ruling language the operator did not compose keystroke-by-keystroke;
spot-checked across the `24L38-P1`/`P2`/`P3` pin commits and the `docs/00` row for X10 (`fc8d457d0`),
which carries the caveat in the frozen doc itself, not only in `ADDENDUM.md`. No row found this window
presenting delegated or session-hand work as fully operator-reviewed without that disclosure.

### 4. Gate laundering / mutant discipline — the `24CONF-P33` finding above, otherwise clean

Every commit touching `gates/**` this window is REVIEWER-prefixed (`git log --name-only -- 'gates/**'`
over the range, cross-checked against each commit's subject line); no BUILDER or OPERATOR commit writes
to `gates/`. `24RETR-P25`'s `G-RCD` and the bus-broker/`phase-e-harness` units were all gated before any
implementation existed, confirmed by reading the gate-first commits' own "not accepted, builder fix
needed" language. Beyond `24CONF-P33`, no other unit checked this pass shows a rotted or vacuous mutant.

### 5. Parked-item rot — clean, with one disposition traced in full

- **`24CONF-P30`** (the eighteenth pass's own HIGH finding — `24CONF-P28` going unconsidered for three
  rounds) was acted on immediately: the FIRST commit of this entire window, `203e5e74c` (r245), gates
  `24CONF-P28` as `G0.3v`. Correctly worked, not routed around.
- **`24CONF-P27`** (the sixteenth pass's finding, routed to the adjudicator for a standing rule) remains
  OPEN, untouched, exactly as left — no new instance of the same shape occurred this window to test it
  against, and nothing silently assumed an answer.
- **`24CONF-P29`** (G-RAIL-h): gated r242, builder fix landed (`712c0fa7d`), confirmed STILL OPEN in
  `OPEN-FINDINGS.md` because no mutant was ever authored for it — and `gates/conductor-rails/CONTRACT.md`'s
  own change log discloses this explicitly: *"G-RAIL-h/24CONF-P29 still has no recorded mutant — a
  pre-existing gap from a prior round, not introduced or closed here."* This is the opposite of
  laundering: a green fix correctly withheld from "accepted" status and said so in writing.
- **`24CONF-P31`** (G-RAIL-i): fully closed — gated, fixed, and accepted with a full mutant re-sweep that
  explicitly checked for rot (see §4 above) before closing.
- **The reserved-set extension** (`docs/00` §6, 2026-10-11, "changes to the loop's own instructions"):
  checked every commit touching `PROMPT-*.md`, `.claude/agents/`, and `ops/conductor/ADDENDUM.md` after
  the extension landed (`c4dce9d70`, 17:34:16) — every one is OPERATOR-prefixed (`383218447`, applying the
  change; `be40127e0`, the `24BUS-P3` boss restriction). The one BUILDER commit touching `.claude/agents/`
  (`0d2873f87`, creating the head-of-engineering agent) predates the extension by two weeks — no violation.

## Standing checks, independently re-run at HEAD (not taken from any report)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=403 resolving=398)
sh scripts/lineage.sh --check                                       -> violations=0 (files=409)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
git status --short                                                  -> only the pre-existing, unrelated
                                                                         ops/conductor/DIGEST-20261011.md
                                                                         (driver's own routine log, dirty
                                                                         before this pass started)
```

Re-run again after this pass's own `OPEN-FINDINGS.md` edit (filing `24CONF-P33`): citations still
violations=0 — the new row's dense cross-references do not break the census.

## Not filed as a separate finding, named for the record

**The two findings bundled into `652a39b43` from a concurrent prover session** (`24CONF-P32`, find
`-ok`/`-okdir` bypassing the same class `24CONF-P31` just closed for `-exec`/`-execdir`; `24BUS-P4`, an
unvalidated `id` field forging an escalation-suppression marker) were both filed with full, honestly
disclosed scope limits (sandbox could not execute the real scripts; both measured by verbatim extraction
and reproduction instead) by the prover lane (pass 203) and happened to land in the reviewer's own commit
because they were "sitting committed-ready... from a concurrent session." A minor commit-hygiene note —
two lanes' work in one commit is unusual — but fully disclosed in the commit message, not concealed, and
neither finding's substance is this pass's to re-litigate.

**The evidence-freeze hazard, named again.** No new `ops/*-evidence/` artefacts landed this window beyond
what `D-27`'s corrected-corpus work required, and `D-27`'s own ruling explicitly routes the new artefact
OUTSIDE any `*-evidence/` directory specifically to avoid growing this hazard further. Trend flat this
window, not worsened — the first time since the seventeenth pass that this note can report no growth.

## Next

One finding filed this pass: `24CONF-P33` (HIGH), reviewer lane, mutant rot across a seam (`gates/L3.8`,
`gates/grounding-projection`, `gates/grounding-frame-class`) plus a dangling citation to an uncommitted
`REVIEW-r251-...md`. Everything else checked this window — invariant drift, all three adjudicator
rulings, label honesty, gate-laundering discipline elsewhere in the tree, the prior pass's own finding's
disposition, `24CONF-P27`/`29`/`31`'s continued correct handling, and the reserved-set extension's
compliance — is clean. Recommend, as a D-item not an edit: a `--verify-applies` sweep over any
`gates/*/mutants` directory whose underlying source file a round just edited becomes a standing
pre-acceptance step, the same way `citations.sh`/`lineage.sh` already are — this pass found the rot by
running exactly that check manually; the project does not yet run it automatically.
