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

**PINNED UNIT (operator standing word, 2026-09-19 onward, reaffirmed 2026-09-22): the L5.7 shell is worked
FIRST, ahead of ALL other open findings regardless of their severity, until the operator lifts the pin.**
The operator is dogfooding the shell and filing LIVE findings against it; those are the highest-value work
in the tree. The pinned set is every OPEN finding whose id or file is L5.7-shell: `L5.7-R2`, `R3-1`, `R3-2`,
`H-L57-1`, `H-L57-2`, and anything in `superConductor/*.swift` or tagged L5.7. Work these before `24SCAN`,
`24CONF`, `24GROUND` or any other finding — a HIGH elsewhere does NOT preempt the pin. Only when the pinned
set is empty or wholly operator-blocked do the rules below govern. Runs that worked `24SCAN-P3`/`24CONF-P6`
while shell findings sat OPEN (2026-09-22 arc 1) are the drift this pin exists to stop. Order WITHIN the
pin: R3-1 and R3-2 (operator's newest LIVE findings) and H-L57-1 (makes the placeholders real) first.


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
