# REVIEW r231 — `24RETR-P21` Phase 1 CLEARS on the clean roster; `HOLE-1` closes, Phase 2 unblocked

**Lane:** reviewer, under the standing P21 pin (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4). Picks up from
`a40ae79f7` (PROVER PASS 199, `24CONF-P26` filed — HIGH, not this round's work per the pin). Directly
answers `REPORT-20260924-round15-builder-HOLE1-results-read.md`'s "What's next": reconcile which
criterion governs Phase-1 leg (a), rule whether it clears.

## Phase check

§2 case A-adjacent: the round-15 builder report finished the run `HOLE-1` was blocked on and handed the
reviewer lane a specific, bounded question (not a code-gate acceptance, but the same discipline: verify,
don't trust). Not a fresh D-item — `D-18` (`ops/conductor/DECISIONS-LOG.md`, RULED 2026-09-23, re-derived
independently after `24CONF-P21`'s compromise finding) already settled the *interpretive* question this
report re-raised (which instrument satisfies Finding 2 leg (a) — the 120-control wrong-value instrument
specifically, not the spot-check's smaller negative arm). What's left is applying that already-ratified
threshold to a newly-measured number, which is ordinary reviewer acceptance work, the same shape as
`REVIEW-r206`/`REVIEW-r215`'s mechanical re-verification of Item 1.

## What I verified (independently, not read off the report)

Evidence: `ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` (`EXIT: 0`, `END:
2026-09-24T08:52:25Z`, 944 live ollama calls, produced by `eval/wrongvalue_control_p21.py` via the
sanctioned runner, committed at `8b5527575` before the grading invocation — EV2 discipline).

- `INPUT-SET` blob `eddad1c36cb484c63e8ea3c775527c812d5634a7` == `git rev-parse
  HEAD:ops/24RETR-P20-evidence/wall-characterisation-raw.json` — byte-for-byte match, re-run this round.
- `MODEL` digests in the header (`gpt-oss:20b`=`17052f91a42e`, `gemma4:26b`=`08ae7ec1744b`) match `ollama
  list` at check time — the run used the clean pair, not a stale or aliased model.
- `LINEAGE: violations=0` in the header — independently re-run this round (`sh scripts/lineage.sh
  --check`), matches.
- AND-ensemble control false-accept **0/120 (0.00%, all 3 classes)** is arithmetically forced, not just
  read off the printed line: an AND-ensemble accept requires BOTH models to say YES on the same task, and
  `gemma4:26b`'s own solo line is 0/120 (never says YES to any of the 120 constructed negatives) — that
  alone caps the intersection at zero regardless of `gpt-oss:20b`'s solo 3/120. The printed "dropped
  4/120" is consistent with `gpt-oss:20b`'s 3 solo false-accepts landing as disagreements (gemma4 says NO)
  plus up to one unparseable verdict falling inside the control set (6 unparseable total across 472
  tasks).
- Registry entry (`eval/registry.json`, id `24retr-p21-wrongvalue-control-clean-pair`) matches the
  evidence file's header verbatim (script, input_set, models, decode).

## The ruling

**`24RETR-P21` Phase 1 CLEARS on the clean `gpt-oss:20b` + `gemma4:26b` roster, under the `D-4`-ratified
labelling-precision reframe (`REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2).** All three legs:

| leg | criterion | measured | verdict |
|---|---|---|---|
| (a) | ≤2% false-accept, constructed negatives | 0.00% (120-control, AND-ensemble, all 3 classes) | CLEARS |
| (b) | ≥95% accuracy, human-spot-check 100-pair | 97.0% raw / 100.0% precision-where-labeled (already accepted, `REVIEW-r206`/`REVIEW-r215`) | CLEARS |
| (c) | labels the Phase 2 set inside a week | ≈6.13s/pair combined → 30k≈2.1d, 80k≈5.7d | CLEARS |

The round-15 report's flagged ambiguity — the AND-ensemble `wall-recovery` true-claim recall (24.1%)
failing the literal `≥85%` figure — is not a live disagreement once `D-4`'s own resolution text is read
in full: `≥85%` recall was the **original** off-ramp criterion for using the ensemble *as the verifier
itself*; Finding 2's reframe (what `D-4` actually ratified 2026-09-22) replaces that use case with
*labelling training data for a distilled student*, and states explicitly why recall on the wall cohort
does not apply to that use: "the wall cohort is the EVAL, not the training supply" for Phase 2. Carrying
`≥85%` forward as if it still gated Phase-1 acceptance — which round 14's TODO entry did, and round 15
correctly declined to silently resolve — is stale language surviving from before the reframe, not a
second criterion in genuine tension with the first. I record the low wall-cohort YES-coverage as a
**Phase-2 design note** (this teacher config will supply sparse training signal from the wall cohort
specifically; the distilled student's real Phase-2 exam is the frozen `eval/goldset/verifier/cases.json`
134-case set plus the adversarial wrong-value set, per the ledger amendment, not this figure) rather than
re-litigate it as a criterion `D-4` already retired.

**Why this is reviewer-lane, not a fresh D-item:** the only judgment call in this chain — which instrument
Finding 2 leg (a) actually names — was already made, by a genuine `PROMPT-DECIDE.md` adjudicator context,
in `D-18` (2026-09-23, re-derived after the compromised-draft finding `24CONF-P21`). That ruling's own
binding text names the exact next step ("re-run the 120-control wrong-value instrument... against the
clean pair using the same frozen thresholds") and this round is exactly that instrument, that pair, that
threshold, now measured. Applying an already-ratified number to a freshly-measured result is ordinary
acceptance.

## `OPEN-FINDINGS.md`

Appended a reviewer note to the `24RETR-P21` row (delegated) recording the above — verification detail,
the three-leg table, the `D-18`/`D-4` grounding, and the wall-recovery non-gating explanation. Row stays
**OPEN**: Phase 1 clearing starts Phase 2, it does not close the multi-phase campaign. Line count
unchanged (375, checked before and after); `sh scripts/citations.sh --check` → `violations=0` both before
and after.

## What the builder was right about

Round 15's report was right not to pick a criterion silently — the round-14 TODO entry's "≥85%/≤5%"
framing genuinely reads as live tension until `D-4`'s full resolution text (not just its headline) is
read, and flagging precisely rather than resolving unilaterally is exactly what `docs/03` asks of a
lane that hits a reconciliation it isn't sure is its call. That discipline is why this round had a clean
question to answer rather than a silently-picked number to audit.

## What I did not do

No new gate, no mutant — this round's work is evidence reconciliation and acceptance, not a code
exam. Did not touch `TODO-24RETR-P21-builder.md` (builder's memory). Did not touch the fresh
`24CONF-P26` (HIGH, prover pass 199) — the P21 pin overrides ordinary severity-first selection this
cycle and P21 had live, actionable reviewer work this round; `24CONF-P26` is next in queue once P21
next idles. Did not start or scope Phase 2 itself — that is builder-lane kick-off work, named as "next"
above, not performed here.

## Integrity checks

- `sh scripts/citations.sh --check` → `cited=381 resolving=376 violations=0`
- `sh scripts/lineage.sh --check` → `files=393 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Hazard: the run's own evidence file is still uncommitted, and reviewer lane cannot commit it

`git add ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` was attempted this round (to
stop it being one `git clean` from gone, `docs/03` §6) and the mechanical rail correctly refused it —
`guard-bash.sh` restored the file, citing "role reviewer may not write... (evidence)" — `ops/*-evidence/`
is read-only for every conductor lane by the standing rail (`ADDENDUM.md` §3), not just builder/prover as
I'd assumed going in. That is the rail working as designed, not a bug; recorded per this round's own "say
so in your report" instruction rather than routed around. **The evidence file this ruling rests on is
still untracked on disk.** Builder lane (the role that generated it) should `git add` it on its next
round, or it stays exposed to loss.

## Next, per the pin

Builder lane: first, commit `ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` (see hazard
above — reviewer lane cannot). Then kick off Phase 2 (train the distilled student verifier) from the
AND-ensemble's labelled output, per the ledger amendment — frozen 134-case
`eval/goldset/verifier/cases.json` eval, adversarial wrong-value set authored by a separate context (not
self-authored), one phase per fresh builder context.
The 120-control run's own labelled pairs (85/352 true-claim, plus the unlabelled-dropped majority) are
raw material, not yet a committed training set — that assembly is Phase-2 kick-off work, not done here.
