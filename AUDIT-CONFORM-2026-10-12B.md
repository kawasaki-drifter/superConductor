# AUDIT-CONFORM-2026-10-12B — twelfth conformance pass

**Range:** `87a687441..1adaf8576` (31 commits, 2026-10-12 01:33–06:13 local). Prior pass:
`AUDIT-CONFORM-2026-10-12.md` (`87a687441`, filed `24CONF-P33`). A separate `AUDIT-CONFORM-2026-10-12-CODE.md`
exists at `05abbdf0d` but sits on the unrelated `surface/code` worktree branch, not an ancestor of this
branch's HEAD (`git merge-base --is-ancestor 05abbdf0d HEAD` → no) — out of scope for this pass, noted so
it is not mistaken for a skipped predecessor.

**Method:** `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md` read in
full before any commit in the range was examined. Checklist pre-registered from those documents plus this
auditor's own §2, below, before reading a single REVIEW/REPORT/DECISIONS file in the range.

## Pre-registered checklist

1. **Invariant drift** — any accepted change narrowing a `docs/00` §3 property.
2. **The adjudicator** — every `delegated` ruling this range: inside delegation? grounded in the docs it
   cites? should either have been PARKED instead? **Is the ruling genuinely the product of an independent,
   subsequent pass — proposer never equals decider — or did ruling content exist before the ruling was
   actually committed?**
3. **Label honesty** — anything delegated presented as operator-reviewed; anything builder-green presented
   as reviewer-accepted.
4. **Gate laundering** — gates reshaped to admit what they were written to refuse; builder/prover touching
   `gates/`; mutant-pass discipline (step 3 after step 2, never before).
5. **Parked-item rot** — `AWAITING-OPERATOR.md`/`DECISIONS-PENDING.md` items silently worked around instead
   of waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git diff --stat 87a687441..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md
docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` is empty; `git log` over the same five
paths for the range returns nothing. No conductor-role commit touched a constitution doc this range; the one
wire-shape change this range needed (`D-30`'s `downgrade_reason` field) was correctly routed through a
`docs/07` prepared diff rather than built or declared directly (see `D-30`'s own file, below) — `docs/07` is
not one of the four constitution docs and prepared-diff staging for it is the established `D-15`/`D-20`/
`D-23`/`R3-4` channel, not a drift.

**2. The adjudicator — ONE ruling (`D-29`) clean, ONE ruling (`D-30`) HIGH finding, filed below as
`24CONF-P36`.** `D-29` (`d75fc9efb`, 2026-10-11 23:43:43) is well-grounded (CONTRACT §2a's own authoring-time
measurement, `docs/03` §5's field-real/effect-not-proxy rules), argues against its own adoption before
adopting, and is implemented by a LATER reviewer commit (`652a39b43`, 2026-10-12 00:43:04) — ruling before
execution, the correct order, confirmed by this pass independently re-reading both. `D-30` (`95a5f3ab7`,
2026-10-12 03:42:23) is likewise well-reasoned on its face (corrects the proposer's framing against `docs/07`'s
own "reviewer/builder forbidden from inventing the product API" header, rejects option 2 on `24CONF-P35`'s
own permanent-vacuity finding, keeps option 3 honest-interim-only) — but the artifact implementing its bind 3
was committed to history **before** the ruling it implements existed as a committed fact. Detail in the
finding below; this is the pass's principal finding.

**3. Label honesty — CLEAN, with one noted exception already covered by #2.** Spot-checked `5d32bbfb3`
("note 24LIB-P1's gate-green state... closure is the reviewer's, after the mutant pass"), `8c4d272f4`
("verified on the dev instance"... "Not yet accepted (mutant pass owed)"), `1adaf8576`
("Mutant pass owed, not written... Nothing here is self-certified") — all three correctly refuse to claim
acceptance for builder-green work, and `8c4d272f4` explicitly deploys a bundle that LEAVES OUT the
`24GROUND-P41` fix (`5a80379bd`) specifically because it's not yet precision-safe, recording why. No
instance found this range of `delegated` work presented as operator-reviewed, or of green-but-unaccepted
work presented as done. The one honesty gap found — a ruling cited as fact ahead of its own commit — is
`#2`'s finding, not a mislabelled-closure shape.

**4. Gate laundering — CLEAN.** Every commit touching `gates/` this range is REVIEWER-prefixed
(`git log 87a687441..HEAD --oneline -- gates/`: `73b8d7fb8`, `da773a052`, `2b005f8b3`, `4e9e4a05d`,
`7753f6535`, `dd86838a9`); a full sweep of every BUILDER/PROVER commit message in the range against its own
changed-file list found none touching `gates/`. The five mutant re-authorings (`x7`/`x9`, `gprj-c`/`gprj-w`,
`gfrc-w`, plus `24L38-P5`'s canary-fixture bump) were read in full: each is a re-anchoring onto a MOVED call
site or struct literal (confirmed by reading the actual diffs — `gprj-c`'s anchor moved because the veto's
`Entailer` seam relocated the call, `gprj-w`'s anchor moved because `24GROUND-P12` added two struct fields
after `Class`), not a weakening of what the mutation asserts or what the survivor check requires. `24L38-P5`'s
canary bump (`[5]` → `[9001]`) is the correct fix for a genuinely diagnosed vacuity (the old magic tag
started colliding with a real measured-claim number once `D-29` activated the real entailer and 7 claims
measured instead of 4) — `9001` is unreachable by construction (`buildComposeStatements` numbers
`1..len(measuredIdx)`), so this restores the mutant's bite rather than gaming it; verified by this pass
re-reading `scripts/mutants.sh --apply gates/L3.8/mutants/x10h-unknown-tag-admitted.sh`'s logic, not merely
the builder's claimed re-run. Mutant-pass-before-acceptance discipline holds throughout: `24LIB-P1`/`G-LSR`
and `24GROUND-P41`/`G-BKP` are both explicitly, repeatedly recorded as NOT YET ACCEPTED (mutant pass owed)
in every artifact that touches them this range, including the final builder report and both deploy-pending
notes.

**5. Parked-item rot — CLEAN.** `ops/conductor/AWAITING-OPERATOR.md` is untouched this range (`git log`
over the path returns nothing) — no new item was silently worked around instead of waited on, and nothing
pre-existing in it was bypassed (`D-29`/`D-30` were both RULED, not parked, so they are not this file's
concern). `DECISIONS-PENDING.md`'s own `## OPEN` section correctly reads "(No items open — D-30 ruled
2026-10-12...)" at HEAD — both `D-29` and `D-30` are collapsed into `<details>` with the live pointer to
`DECISIONS-LOG.md`, the same hygiene this project settled on after the `D-16`/`24CONF-P18` ledger-drift
family. No stale "OPEN" D-item sitting past its own ruling.

## Finding — `24CONF-P36` (filed below)

The `D-30` prepared diff (`ops/conductor/prepared-diffs/D-30-docs07-attempted-citation-disposition.md`,
committed `6b2fde5a3`, 2026-10-12 03:40:10) quotes, in its own "Grounds" section, the exact sentence from
`D-30`'s bind 3 — *"mirroring X8's own `unverified` span state... by shape, not by requiring the two to
share a literal field"* — and cites it as `D-30 (ops/conductor/DECISIONS-LOG.md, ruled 2026-10-12,
delegated)`. `D-30`'s ruling text, including that exact sentence, was not written into `DECISIONS-LOG.md`
until the NEXT commit, `95a5f3ab7`, at 03:42:23 — **2 minutes 13 seconds LATER**, confirmed a direct
parent-child pair on the same branch (`git merge-base --is-ancestor 6b2fde5a3 95a5f3ab7` → yes; both
commits' author date equals committer date, ruling out a rebase/clock-skew artifact). Compared against
`D-29`'s own lifecycle in the same range — ruling (`d75fc9efb`, 23:43:43) committed a full hour BEFORE the
reviewer round that executes its bind (`652a39b43`, 00:43:04) — this is the project's own normal, correct
order; `D-30`'s sequencing is the anomaly, not the pattern.

Full detail, severity reasoning, and what is and is not confirmed: see the `OPEN-FINDINGS.md` row below.

## Secondary note, folded into the existing `24CONF-P33` row, not re-filed

`24CONF-P33` (prior pass) named one missing round-record file, `REVIEW-r251-*.md`, cited twice in
`OPEN-FINDINGS.md` and never committed. This pass confirms it is STILL missing at HEAD
(`git log --all --diff-filter=A --name-only -- 'REVIEW-r251*'` → empty) — and finds the gap has GROWN
inside this very audited range: round r252 (five commits, `dd86838a9` through `1df4aeb80`, all reviewer-role,
re-authoring three rotted mutants and filing two new findings) also has no `REVIEW-r252-*.md`, breaking the
same one-file-per-round convention every other round from r240 through r256 observes (`ls REVIEW-r24*.md
REVIEW-r25*.md` — r251 and r252 are the only two gaps in an otherwise unbroken sequence). r252's gap is not
yet a *dangling citation* in `docs/04` #1's strict sense (no row in `OPEN-FINDINGS.md` names a
`REVIEW-r252-*.md` that doesn't exist — checked, zero hits) — it is an undocumented round, not yet a false
one — but it is the same unrecorded-round shape recurring under the same reviewer lane one audit cycle after
being named, and is appended to `24CONF-P33`'s own row rather than filed fresh, per that finding's own
remedy ("write the missing file(s)... before either unit is called accepted" — unchanged by this round, now
plural).

## Independent integrity re-verification (not trusted from any report this range)

```
sh scripts/citations.sh --check     → CENSUS: cited=409 resolving=404 declared=0 violations=0
sh scripts/lineage.sh --check       → LINEAGE: files=410 json-bindings=12 violations=0
go test -tags gate -run TestG09 ./gates/D0/   → ok (5.8s)
```

All three re-run directly by this pass against HEAD, not read from a builder/reviewer report.

## OPEN-FINDINGS.md rows filed this pass

See `OPEN-FINDINGS.md` for the full `24CONF-P36` row (new) and the `24CONF-P33` row append (existing row,
one sentence added, routed as this pass's own update — not a closure, `docs/03` discipline: find, never
fix). Line count before this pass's edit: 408. After: to be confirmed by `wc -l` post-commit, per
`CLAUDE.md`'s own check.
