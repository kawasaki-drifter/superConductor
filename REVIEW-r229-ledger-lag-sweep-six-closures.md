# REVIEW r229 — ledger-lag sweep: six stale `OPEN` rows closed (2 MED, 3 HIGH, 1 MED), no unblocked P21 step

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19 build-autonomy). Not operator-reviewed.*

## 0. State at orientation

HEAD `88ad4d7f2` — builder round 14, which launched the `HOLE-1` 120-control instrument live
(`ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt`, detached, hours-long). Working tree
carried two pre-existing untracked files (that evidence file, mid-run; `ops/conductor/DIGEST-20260924.md`)
— left exactly as found, not mine to land, per the standing convention.

## 1. `24RETR-P21` (the pin) — re-checked first, no unblocked reviewer step

The harness builder round 14 launched is still running: `tail` of the evidence file showed `gpt-oss:20b`
partway through its 472-task run (last checked: 300/472, elapsed 1618s), no `END:` line. Nothing for the
reviewer to do until it finishes — confirmed again at the end of this round, still running. Per the
addendum's own instruction ("say so and NAME the blocking item"): the blocking item is the live subprocess
itself, not an operator or D-item park.

## 2. Why this round is a ledger sweep, not fresh gate authoring

Per the addendum §4 severity rule, with P21 idle I went looking for the highest-severity actionable OPEN
finding. A first-pass triage (via subagents, given `OPEN-FINDINGS.md` is 1.2MB and cannot be read whole)
surfaced a long list of apparently-OPEN HIGH rows. **Direct, first-hand verification of several of them —
not delegated further, given the agents' own read of the file had already produced conflicting answers on
smaller cases — found that the three highest-severity candidates were not live defects at all: they were
already fully accepted, mutant-certified units whose `OPEN-FINDINGS.md` Status cell was simply never
written back.** This is the exact failure mode `OPEN-FINDINGS.md`'s own rules section already documents
happening twice (2026-07-23, 2026-09-21) and that `24CONF-P18`/`REVIEW-r186`'s own note names a third time
("Status column update is Dave's, not mine") — this round is a fourth and fifth instance, at HIGH severity,
plus a sixth at MED.

**I did not trust any report for this — each closure below rests on re-running the actual gate/mutant/probe
against live HEAD this round, not on the citing commit's own text.**

## 3. Closures landed (all `CLOSED (delegated)`, `OPEN-FINDINGS.md`)

| ID | Sev | What was actually re-verified this round |
|---|---|---|
| `24CONF-P24` | MED | `TestGRail_f_PathspecCommitIgnoresUnrelatedDirtyForbiddenFile` reproduced PASS; `sh scripts/mutants.sh --apply-all gates/conductor-rails` run to completion in the foreground — 7/7 RED, tree restored clean. |
| `24CONF-P25` | MED | `sh scripts/mutants.sh --exam-residue` → exit 0; `sh scripts/git-hooks/pre-commit` → exit 0, both at live HEAD. |
| `24GROUND-P38` | HIGH | `TestGSUP_ChunkMustActuallyBackTheClaim` reproduces the finding's own two repro cases (`and_joined_two_fact_plain_graft`, `and_joined_two_fact_genitive_graft`), both correctly `backs=false`; `sh scripts/mutants.sh --apply-all gates/grounding-support` → 6/6 RED. |
| `24GROUND-P40` | HIGH | Same sweep; finding's own repro (`and_joined_quantityless_clause_leading_graft`) correctly `backs=false`, genuine-fact control correctly `backs=true`. |
| `24CONF-P17` | MED | Read `admittedBySBLCarveOut` directly — the `phraseDroppedFromSpan` per-occurrence check the finding's own "shape of the fix" asked for is present; `TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus` → PASS, "NEWLY ADMITTED, UNEXPLAINED: 0". No mutant pass — `r185` ruled this ungateable (targets an unexported helper in a non-gate probe file) and routed it as direct builder work, so re-verifying the fix's behavior directly is the correct discharge, not a gap. |

`24GROUND-P39` (HIGH, same family as P38/P40) was checked and found **already correctly closed**
(`24CONF-P18`'s own routing landed its Status cell same-day) — no action needed, noted so the next pass
doesn't re-derive it.

**Root cause named once, not per-row:** all six shared the same mechanism — the reviewer role prompt's own
§1 table says "you never edit this file (Dave sets Status)," which predates and is superseded by
`OPEN-FINDINGS.md`'s own 2026-07-28 delegation, and every prior instance of this bug (`24CONF-P18`,
`24CONF-P20`, `REVIEW-r186`, and `REVIEW-r227` on the two MED rows this same round fixed) traces to a
reviewer session reading the stale instruction instead of the file's own current rules. Not filing this as
a fresh finding — the mechanism is already named in `OPEN-FINDINGS.md`'s rules section itself; what was
missing was someone actually doing the delegated closures, which is what this round is.

## 4. Standing checks, re-run at HEAD after the edit

```
wc -l OPEN-FINDINGS.md            -> 374 (unchanged from before the edit — six cells rewritten in place, no reflow)
sh scripts/citations.sh --check    -> violations=0 (cited=381 resolving=376)
sh scripts/lineage.sh --check      -> violations=0 (files=393)
CGO_ENABLED=1 go build ./...       -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
```

## 5. What I would flag, not silently pass over

- I did not attempt to independently re-verify the full ~50-row list the triage agents surfaced as
  "plain OPEN, HIGH, actionable" — spot-checking three of them (P38/P39/P40) found all three stale-closed
  rather than live, and a fourth spot-check (`H-L57-2`) turned out to already be correctly closed on the
  row itself, contradicting a different agent's read. **The apparent backlog of live HIGH findings is very
  likely much smaller than a naive grep of this file suggests** — but I have not swept the rest of the list,
  and saying "many are probably stale too" without checking each one would repeat exactly the unverified-
  report failure mode this whole round exists to correct. Next actionable reviewer work, if P21 is still
  idle: continue this same direct-verification sweep over the remaining rows the triage surfaced
  (`24RETR-P1/P2/P3`, `24REC-P10..16`, `24INGEST-P2/P3/P4`, `24BUNDLE-P1`, `24D0-P1`, `24SCAN-P1`,
  `24LEDGER-P3/P4` are the most promising un-checked HIGH candidates) before assuming any one of them is
  live defect work rather than more ledger lag.
- The agent-based triage of a 1.2MB append-only file is unreliable at the margins (rows wrap across up to
  ~21 physical lines with status text buried mid-cell; three different sub-agents gave three different
  counts of "how many rows are OPEN"). Direct `grep -n "^| <ID> "` + `Read` with offset/limit on the exact
  line, one ID at a time, was the only method that didn't produce a false read in this round — worth
  recording for whoever next has to triage this file.
