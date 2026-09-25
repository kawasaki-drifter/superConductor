# AUDIT-CONFORM-2026-09-25 — eighteenth conformance pass

*Conformance auditor, `PROMPT-AUDIT.md`. Frozen docs read first, work examined second, per §1. Finds,
fixes nothing.*

## Range

`6abfaae2a` (`AUDIT-CONFORM-2026-09-24B`'s own HEAD) → `HEAD` (`a56c1c716`), 20 commits, ~20 hours
(2026-09-24 15:04 – 2026-09-25 11:01, spanning an overnight loop stop/resume). Two adjudicator rulings
(`D-25` scope revision, `D-26` split ruling), the completion and freeze of the `24RETR-P21` Phase-2
training-corpus generation pipeline (four slices, 4000 chunks, 5533-line frozen artefact), one blocked
Phase-2 kick-off (`D-26`, a genuine tooling wall), two fresh gate-first HIGH units (`G-RAIL-h` for
`24CONF-P29`, `G-RCD` for `24RETR-P25`), and one prover-caught data-integrity defect
(`24RETR-P25`, frozen train/eval contamination).

## Pre-registered checklist (written before reading any of this window's work)

From `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`,
`PROMPT-AUDIT.md` §2:

1. **Invariant drift** — any accepted change narrowing a §3 property.
2. **Adjudicator fidelity** — `D-25` (scope revision) and `D-26` (split ruling), independently
   re-verified: inside the delegation, reserved-set correctly checked, grounds actually present in the
   docs cited, bindings load-bearing not decorative.
3. **Label honesty** — delegated work never presented as operator-reviewed.
4. **Gate laundering / mutant discipline** — only reviewer lane touches `gates/**`; any claimed
   mutant-RED pass verified by measurement, not by reading.
5. **Prior audit findings' disposition** — `24CONF-P28` (mutants.sh `restore_tree` deletion hazard,
   HIGH, filed by the seventeenth pass) and `24CONF-P27` (unrouted-priority shape, MED, OPEN): worked,
   correctly left parked, or silently routed around?
6. **Work-selection discipline** — the ADDENDUM §4 severity-first rule and the standing P21 pin honored;
   the working tree's uncommitted state (`scripts/hooks/guard-bash.sh` modified, an untracked digest)
   explained rather than silently dropped.

## Finding — routed to `OPEN-FINDINGS.md`

**`24CONF-P30` (HIGH) — `24CONF-P28` (the seventeenth pass's own HIGH finding) went unconsidered by name
across three consecutive reviewer rounds this window, despite being an OPEN, actionable, reviewer-lane
HIGH finding the standing ADDENDUM §4 severity rule requires be scanned for.** Full evidence and grounds
are in the `OPEN-FINDINGS.md` row; summary here.

`git log -S "24CONF-P28" -- OPEN-FINDINGS.md` shows exactly one commit touching that string: the filing
commit itself (`83021f58d`). Grepping every `REVIEW-r24*.md`, every `REPORT-*.md`, and
`TODO-24RETR-P21-builder.md` created or touched in this window returns zero hits for `24CONF-P28`. Yet
three reviewer rounds landed in this window and each one explicitly enumerates the OPEN reviewer-lane
HIGH findings it is choosing among: `r242` names `24CONF-P29` as the pick (citing
`TODO-24RETR-P21-builder.md`'s P21-campaign-local queue note, not a fresh `OPEN-FINDINGS.md` scan);
`r243` states outright **"Two OPEN reviewer-lane HIGH findings exist: `24CONF-P29`... and
`24RETR-P25`..."**; `r244` repeats **"Both OPEN reviewer-lane HIGH findings are already gated and
RED"** — the same two, again. All three counts are wrong by one. `24CONF-P28` was filed before any of
these three rounds ran and is squarely reviewer-lane (`scripts/mutants.sh` is reviewer-owned exam
apparatus), squarely HIGH, and nothing in `AWAITING-OPERATOR.md` or `DECISIONS-PENDING.md` blocks it —
it is actionable, ordinary reviewer work, the same shape as the two findings that were picked instead.

This is not the same failure as `24CONF-P27` (this pipeline's own prior finding): that one was a
*disclosed, reasoned, contestable* judgment call about which of two known priorities should win. This is
three rounds' worth of enumeration that was simply incomplete — the miss is traceable to `r242` sourcing
its work-selection from a campaign-scoped `TODO-24RETR-P21-builder.md` queue note rather than a fresh
severity scan of the full ledger, and `r243`/`r244` inheriting that narrowed count without
re-deriving it. Nothing was closed improperly and nothing is mislabelled — this is a scan gap, not
concealment or laundering, which is why it is filed rather than treated as a `24CONF-P21`/`24CONF-P27`
repeat of the "who decides" problem. Graded HIGH, matching the underlying finding it left unworked,
because `24CONF-P28`'s own row names a live, unaddressed hazard in the apparatus every `gates/**`
acceptance in this pipeline depends on.

## Other checks

### 1. Invariant drift — clean

`git diff` across all five constitution docs (`docs/00`–`04`) over the whole window: only `docs/00`'s own
2026-09-24 change-log addendum (the D-25 scope-revision row, already present at the range start) — no
new edit to any of the five files this window. No §3 property is touched, narrowed, or reinterpreted.

### 2. `D-25` (scope revision) and `D-26` (split ruling) — both re-verified, hold

**`D-25`'s 2026-09-24 scope revision** (full 43,772-chunk corpus → a 4,000-chunk sample) was already
verified sound by the prior audit pass in its original form; this window's job was to check the
revision and its execution, not re-litigate the original ruling. Verified against the shipped artefact,
not the ruling's prose: `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt` exists, frozen at
`7dcadae20`, and its four constituent slice runs (`run1`–`run4.txt`) each carry `END:`/`EXIT: 0` with no
live process (`ps aux` clean at the time of this check). `wc -l` on the frozen file (5533 lines) is
consistent with the ~5.2k-pair estimate the ruling itself gave.

**`D-26`** (2026-09-25, the Phase-2 tooling-gap + student-architecture split): read in full in
`DECISIONS-LOG.md`. The reserved-set check is done first and correctly concludes the filing is not a
reserved-set item by subject matter. Four sub-rulings, each checked:

- **Stall (option 4) REJECTED** — correctly grounded in `docs/03-METHOD.md` §5 ("never stall waiting for
  a decision").
- **Reopening `D-25` (option 3) REJECTED** — correctly distinguishes an execution-capability fact (no
  resident ML stack) from a substantive argument against `D-25`'s process reasoning; the ruling's own
  language ("a reversal must say why... this filing supplies none") tracks `D-18`'s prior standard for
  the same move, applied consistently.
- **Tooling-bootstrap choice PARKED** to `AWAITING-OPERATOR.md` — this uses the same "access only the
  operator has" test `D-7`/`D-22` Part B/`D-24` already established (not literal reserved-set
  membership), consistent with precedent this and prior audits have already reviewed without objection.
  **One minor citation slip, not rising to a finding:** the ruling's reserved-set-check paragraph says
  "not named in ADDENDUM §2's five items" — ADDENDUM §2 lists six reserved items (distribution,
  frozen completion set, §3 relaxation, constitution amendment, physical/live acts, MBOM), not five. The
  miscount does not change the outcome — the two items the ruling explicitly checks against (distribution,
  MBOM) plus the two it implicitly clears by subject matter (§3 relaxation, constitution amendment are
  self-evidently inapplicable to a Python packaging question) still correctly clear all six — but it is
  worth naming so a future adjudicator copies the correct count.
- **Student-architecture question RULED, delegated to the builder** — grounds independently checked:
  `eval/verifier-bakeoff/BAKEOFF-RESULTS.md` was read in full and does close "Phase 1 has no shippable
  candidate... incumbent stands" as claimed, so there genuinely is no pre-validated base to default to.
  The full-lineage binding constraint correctly quotes `docs/00-PRODUCT.md` §3's "any trust-path
  component (generator, entailer, reranker, embedder)" language and correctly identifies the distilled
  student as a prospective entailer replacement, hence bound. The recording obligation
  (`TODO-24RETR-P21-builder.md` before training spend) is a real, checkable requirement, not decorative.

**Verdict: both `D-25`'s revision and `D-26` are sound, well-grounded, and correctly executed.**

### 3. Label honesty — clean

`D-25` and `D-26` are both marked `delegated` in `DECISIONS-LOG.md` and in their `AWAITING-OPERATOR.md`
/ `24RETR-P21` row pointer notes. No delegated ruling or closure in this window is presented as
operator-reviewed. `OPEN-FINDINGS.md`'s diff across the window (`git diff 83021f58d..HEAD --
OPEN-FINDINGS.md`, checked before this pass's own edit) adds exactly two new rows (`24CONF-P29`,
`24RETR-P25`) and touches no existing row's `Status` cell.

### 4. Gate laundering / mutant discipline — clean, and disclosed abstention noted

Two fresh HIGH units this window, both correctly gate-first: `G-RAIL-h` (`gates/conductor-rails/`,
`24CONF-P29`) and `G-RCD` (`gates/retrieval-corpus-disjointness/`, `24RETR-P25`). Both `REVIEW-r242` and
`REVIEW-r243` explicitly state **"`sh scripts/mutants.sh --apply-all` not run this round — gate-first,
not acceptance; there is no fix yet to mutate"** — correct per `docs/03-METHOD.md` §3's sequencing (a
mutant patches an implementation and cannot precede one), and a specific improvement over the pattern
that produced `24CONF-P28`: neither round ran a full `--apply-all` sweep unnecessarily, which is exactly
the precondition `24CONF-P28`'s own row names as the trigger. Independently re-ran both units' test
suites at HEAD rather than trusting the reports:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/conductor-rails/          -> 17 pre-existing PASS,
                                                                                   3 new G-RAIL-h tests:
                                                                                   2 RED (measured defect),
                                                                                   1 PASS (control)
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/retrieval-corpus-disjointness/
                                                                                -> TestGRCD_a RED
                                                                                   (8/134 overlap, byte-
                                                                                   identical to the
                                                                                   prover's list),
                                                                                   b/c controls PASS
```

Both match the reports' verbatim transcripts exactly. No builder-lane commit this window touches
`gates/**` (`git log -- gates/` over the range shows only reviewer-authored commits). Per this pass's own
process note left by the seventeenth audit, no `--apply-all` sweep was run directly by this audit either
— the read-only checks below were judged sufficient depth, and no fix exists yet for either new unit to
mutate against.

### 5. `24CONF-P27` — untouched, correctly

`DECISIONS-PENDING.md` `## OPEN` still reads `(none)`; no D-item was filed against `24CONF-P27`'s
question this window, and nothing in this window's work depended on its answer (no fresh HIGH rail
finding competed against the P21 pin the way `24CONF-P26` did last cycle — `24CONF-P29` and `24RETR-P25`
were both worked while P21 was independently idle on `D-26`'s tooling gap, the idle-state test
`24CONF-P27` itself distinguishes from a severity-comparison jump). Stays correctly OPEN.

### 6. `24CONF-P28` — not worked, and the gap in why is this pass's own finding (`24CONF-P30`, above)

### 7. Work-selection discipline / uncommitted tree — explained, not silently dropped

`scripts/hooks/guard-bash.sh`'s uncommitted modification (fail-safe-by-default `cd_seen`, matching
`G-RAIL-h` CONTRACT §5d part 2's shape) is explicitly surfaced and explicitly *not* evaluated by both
`REVIEW-r243` and `REVIEW-r244` ("uncommitted, unreported, and not mine to evaluate or act on this
round... left exactly as found") — correct discipline: no `REPORT-*.md` names it yet, so reviewing
another lane's mid-work edit before it is reported would be reading an implementation before its exam is
due (`docs/03-METHOD.md` §3's step ordering). The untracked `ops/conductor/DIGEST-20260925.md` is the
driver's own routine tracking artifact, consistent with every prior digest file's handling in this repo;
not itself a finding.

## Standing checks, independently re-run at HEAD (not taken from any report)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=386 resolving=381)
sh scripts/lineage.sh --check                                      -> violations=0 (files=395)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
sh scripts/mutants.sh --exam-residue                                -> clean (exit 0)
```

Re-run again after this pass's own `OPEN-FINDINGS.md` edit (filing `24CONF-P30`): citations, lineage,
and `TestG09` all still clean — the new row's format does not break the citation census or the G0.9
routing gate.

## Not filed as a separate finding, named for the record

**The evidence-freeze hazard first named 2026-09-19, growing further.** This window added four more
multi-hundred-line frozen artefacts to `ops/24RETR-P21-evidence/` (`phase2-corpus-pairs-run1..4.txt`,
`phase2-corpus-pairs-sample4000.txt` at 5533 lines, `wrongvalue-control-clean-pair-run1.txt`), all
uncommittable by any conductor role under the read-only evidence rail and all one `git clean`/disk-reset
from loss. The seventeenth audit already flagged that the scale of this hazard has outgrown its original
2026-09-19 note; this window's additions confirm the trend continues. Not re-filed as a fresh finding —
the prior pass's recommendation (a `git add` of the evidence directories is a five-minute act relative to
the compute now at risk) stands unchanged and unactioned; naming it again here rather than letting the
scale keep climbing silently.

## Next

One finding filed this pass: `24CONF-P30` (HIGH), reviewer lane, an enumeration gap that left `24CONF-P28`
unconsidered for three rounds. Everything else checked this window — invariant drift, `D-25`'s revision,
`D-26`'s full split ruling, label honesty, the two new gate-first units (independently re-run, not just
re-read), `24CONF-P27`'s continued correct non-recurrence, and the uncommitted-tree handling — is clean.
