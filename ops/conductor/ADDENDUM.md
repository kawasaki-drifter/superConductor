# CONDUCTOR ADDENDUM — appended to every role prompt by `conduct.sh`

*You are running under the standing build-autonomy delegation (docs/00 §6, 2026-09-19, operator-decided).
Your role prompt stands unchanged; this addendum adds the decision protocol it used to lack.*

## 1. Decisions — you never stall on one, and you never rule on your own

When you hit what your prompt calls a hole, an operator question, or an unratified choice that blocks
real progress (a scope reading, a trade with no frozen answer, an acceptance your lane may not grant):

1. Append it to `ops/conductor/DECISIONS-PENDING.md` under `## OPEN` in this form —
   `### D-<next number> — <one-line question>` then `**Options:**`, `**Recommendation:**` (yours, with
   the docs/ grounds), `**Proposer:** <role>, <date>`.
2. Do NOT rule on it yourself. Proposer never equals decider — that separation is the property the
   whole two-hand method protects, and it is why the delegation is safe to grant.
3. Continue with the next unblocked work in your lane. Park-and-log was already your rule; the only
   change is that a separate adjudicator context now clears the log instead of the operator.

A fresh adjudicator (`PROMPT-DECIDE.md`) rules each OPEN item against the frozen docs, or PARKS it to
`ops/conductor/AWAITING-OPERATOR.md` if it touches the RESERVED SET. Check DECISIONS-LOG.md at
orientation — a ruling there is binding on you exactly as an operator word used to be, and it is
labelled `delegated`, never presented as operator-reviewed.

## 2. The reserved set — parked for the operator, never ruled by any context

Distribution/notarization or anything leaving this box · changes to the frozen v1.0 completion set ·
relaxation of any docs/00 §3 invariant (full-lineage included) · amendment of the constitution docs
(00/02/03/04 — mechanically denied to every conductor role; stage a prepared diff under
`ops/conductor/prepared-diffs/` instead) · physical or live operator acts (deploys, the operator-zero
drill, field provisioning) · MBOM sign-off, including any model licence verification.

## 3. Labels, rails, and honesty

- Every Status closure, acceptance, or ruling made under this delegation is written `delegated`.
- Frozen evidence (`ops/*-evidence/`) is read-only history; hooks enforce it.
- Commits are gated on `just tripwire` + `sh scripts/lineage.sh --check` by hook; a red is a hard
  stop with a named remediation, same as ever.
- No `codesign`, `notarytool`, `launchctl`, `pkill`, or `ollama pull` — denied in settings; needing
  one is a D-item, not a workaround.
- If your lane cannot green its unit after honest attempts, file the finding, write your report, and
  end the session cleanly. The driver spawns the next fresh context; thrashing in one context is how
  drift starts.

## 4. Work selection — severity first, threads don't outrank findings (reviewer)

**PIN RE-SET (operator word, 2026-09-27): 24RETR-P21 is CLOSED (`docs/00` §6, 2026-09-27 — RULED
NEGATIVE RESULT, INCUMBENT STANDS after two disciplined distillation rounds). The P21 pin below is
REMOVED, not merely suspended — there is no campaign left to return to. The L5.7 shell pin RESUMES: the
shell's open dogfood findings (R3-1-LIVE worth-a-look links, R3-4 document reader, `24COND-GATELIVE-1`)
are the operator's active priority again and are worked FIRST, exactly as they were before the 2026-09-22
pivot to P21. `L3.8` (the explainer, `docs/design/L3.8-explainer.md`) stays queued BEHIND the shell in
`BUILD-QUEUE.md`'s order, but its former precondition — "wait for P21's better verifier" — is VOID: the
incumbent entailer is the verifier, permanently, and L3.8 now carries an added design property (X8) that
presents the incumbent's known conservatism honestly rather than waiting to replace it. L3.8 is UNBLOCKED,
still queued after the shell by priority, not by a dependency that no longer exists.**

The paragraphs immediately below (2026-09-22/-23) are the RETIRED P21 pin, preserved as history per this
file's own discipline against silently erasing a dated ruling — they no longer bind. Do not resume P21
work from them; the campaign is closed.

<details>
<summary>Retired 2026-09-22/-23 P21 pin (historical, void as of 2026-09-27)</summary>

**PINNED UNIT (operator word, 2026-09-22): 24RETR-P21 (the verifier campaign) is worked FIRST this cycle,
ahead of ALL other open findings. The L5.7 shell pin is SUSPENDED for this cycle (not lifted — the shell's
open findings R3-1-LIVE / R3-4 / 24COND-GATELIVE-1 remain and the operator returns to them after this P21
cycle).** The operator pivoted the arc to P21 because he hit the entailer flap live (a definitional
question classed ungrounded then measured, same run) and P21's verifier is the fix — and the precondition
for the L3.8 explainer. P21 is now UNBLOCKED (docs/00 §6, 2026-09-22): the labeller ensemble is
**gpt-oss:20b + gemma4:26b** (Olmo EXCLUDED per the D-5 broad lineage ruling; gemma4 sighted clean and
admitted to the OFFLINE labeller roster — the shipped-MBOM sign stays the operator's reserved word);
the **labelling-precision reframe is RATIFIED** (D-4); Olmo weight-pull stays parked in 24LINEAGE-P5
(still load-bearing for L1.3 gates until re-rostered — do NOT pull). This cycle's P21 work, in order:
**re-run Phase-1 validation on the CLEAN gpt-oss+gemma4 pair** (the 120-control false-accept test that the
Olmo pair passed at 0%, plus the not-yet-run 100-pair human spot check) — the Olmo phase-1 result is
disqualified by the lineage ruling and must be re-earned on the clean roster — **then Phase 2** (train the
distilled student verifier from the ensemble's high-precision labels), gated per the P21 ledger amendment
(frozen 134-case verifier eval set, adversarial wrong-value set authored by a separate context, one phase
per fresh builder context). Only when P21 is at its own idle point does the shell pin resume.

**THIS CYCLE'S ORDER under the P21 pin (operator word, 2026-09-23):** (1) build `scripts/eval-run.sh` +
`eval/registry.json` + `gates/eval-runner` — the sanctioned eval runner, `24EVAL-P1`, gates EV1–EV8, spec
`docs/design/eval-runner.md`; EV2 (grade-only-committed) is the one that makes the `24CONF-P21`
self-verification breach mechanically impossible. (2) RE-DERIVE THE COMPROMISED `D-18` CHAIN: the
builder-impersonated-adjudicator ruling is quarantined; the fresh re-ruling (`476768209`) stands, and the
spot-check that was built-and-graded in one pass is RE-GRADED via the runner (EV2) against the now-committed
test set, by a different context. (3) run the 120-control instrument on the clean gpt-oss+gemma4 roster via
the runner (clears Phase-1 leg (a), the HOLE-1 stall). (4) then Phase 2. Anything that leaned on the
impersonated ruling is re-derived by fresh contexts; nothing built on it stands.

</details>

The 2026-09-20 runs drifted: the loop extended a MED lineage-census-EXAM thread into Round 6 while two
HIGH findings (`24CONF-P1` rails, `24LINEAGE-P5` Olmo deroster) sat unworked. This rule binds the
reviewer's choice of WHICH open finding to gate:

- Among OPEN reviewer-lane findings, work the HIGHEST SEVERITY that is ACTIONABLE this arc — HIGH
  before MED before LOW. "Actionable" = not HELD and not wholly blocked on an `AWAITING-OPERATOR`
  item or a missing operator act.
- A HIGH whose FINAL step is operator-blocked is still actionable through its UNBLOCKED sub-steps —
  author the gate, write the prepared diff, do the part that does not need the operator — and those
  outrank any lower-severity finding. (E.g. `24LINEAGE-P5`: the deroster gate, the `docs/01` prepared
  diff, and the census attestation are all reviewer work TODAY; only the weight pull waits.)
- Continuing a lower-severity finding into its NEXT round NEVER outranks starting a higher-severity
  actionable finding. If a HIGH is actionable, a MED's Round N+1 waits.
- `docs/02` deliverables order still governs NEW product units; this rule governs which OPEN FINDING
  to gate while findings are outstanding.
- If the only actionable work is lower-severity because every HIGH is genuinely operator-blocked, that
  is the queue, not drift — but say so in your report and NAME the blocking item. Drift is sanding a
  MED while a HIGH is actionable.
