# AUDIT FINDINGS — 2026-07-23 (META) — the reopen channel

Out-of-loop audit, third pass, HEAD `3274ab8`. **Scope: not a unit.** This pass asks whether the *previous*
passes' findings became anything. Triggered by an operator question ("did the prior findings land?") during
the L1.2/COMPUTE audit, and answered mechanically rather than from memory.

**Remit note, stated up front.** `docs/06-AUDIT.md` §4 defines the audit as *one question, asked from outside:
does each frozen gate observe the effect it claims to?* A finding about `docs/06`'s **own** mechanism is
outside that. It is recorded here anyway, addressed to Dave as the owner of `docs/06`, because the alternative
— an auditor who notices the audit is inert and says nothing, on remit grounds — is the `docs/04` #11 posture
in the one place it is least affordable. **It is a proposal, not a change.** No prompt, contract, or gate was
modified. This is also, unavoidably, a finding about the value of the report it is attached to.

---

## M1 — SEVERE — every audit finding to date is unresolved and untracked; `docs/06` §3's reopen channel has no receptacle anywhere it is needed

**The claim, verified at HEAD.** Eight findings across two prior audits (`AUDIT-FINDINGS-2026-07-21.md`,
`AUDIT-FINDINGS-2026-07-23.md`). **All eight are live.** Each checked against source, not inferred:

| Finding | Sev | Verified state at `3274ab8` | Evidence |
|---|---|---|---|
| 21-F1 — A03 discharges self-heal seams on a `main` the appliance never launches | HIGH | live | `scripts/run.sh:15,17` still builds only `./cmd/scd` |
| 21-F2 — `just mutants` enforces coverage for `gates/D0` only | HIGH | live | `justfile:22` byte-identical: `--verify-coverage gates/D0` |
| 21-F3 — G-VSUB-e accepts *any* committed prompt version, not the one served | MED | live | `gates/verbs-substance/g_verbs_substance_test.go` — `valid := committedPromptVersions()`; `if !valid[pv]` |
| 21-F4 — `operator.NewShell` has zero production callers | LOW | live | `services/operator/operator.go:41`; no non-test caller; still listed in today's A03 red |
| 23-F1 — G1.3d observes a token (regex), not the effect | HIGH | live | `gates/L1.3/g13d_engine_not_control_test.go:31` — `\bengine\b\s*(==\|!=)` over `services/router`, `services/inference` |
| 23-F2 — G1.3a accepts `class:"ungrounded"` against its own contract | MED | live | `gates/L1.3/g13_live_serving_test.go:72` |
| 23-F3 — the mutant pass is wired into no target | MED | live | same `justfile:22` as 21-F2 |
| 23-F4 — G1.3b's refusal oracle is any non-200 | LOW | live | `gates/L1.3/g13_live_serving_test.go:113-118` — `if code == http.StatusOK` |

**Nothing was recorded, and nothing was independently caught.** `git log -i --grep` finds no reopen commit for
any of the eight. Grep across every `REVIEW-*.md` / `REPORT-*.md` finds **zero** references to the
`verify-coverage gates/D0` gap; the only G1.3d discussion (`REPORT-L1.3.md:58`,
`REVIEW-L1.3-livemutants-verified.md:82`) argues about whether the gate *exists*, never whether it observes
anything. The loop did not silently fix these, and did not silently reject them. It never saw them.

**Root cause — structural, not negligence.** Two independent breaks in the same channel:

1. **The mandated receptacle does not exist.** `docs/06` §3: a reopen is legitimate only when *"recorded with
   its reason in the unit's `CONTRACT.md` change log."* **19 of 21 contracts have no change-log section at
   all.** The two that do (`gates/L2.5`, `gates/L2.6`) carry a single `Created` row each. Every unit named by
   the eight findings — `L1.3`, `verbs-substance`, `operator`, `antipattern` — has nowhere for a reopen to
   land. The rule is unexecutable as written.
2. **The findings are posted where nothing reads.** `PROMPT-REVIEW.md` and `PROMPT-BUILD.md` contain **no**
   occurrence of *audit*, *finding*, or *reopen*. The reviewer's state-read is
   `ls REPORT-*.md REVIEW-*.md` — `AUDIT-*.md` is not listed and not read. By design the bridge is Dave
   (`docs/06` §3: findings "go to Dave"), which is correct for decisions but makes the channel a human
   memory with a three-week half-life and no persistence.

**The one counter-example confirms the diagnosis.** The G2.1g reopen *did* land (`c474cd2`, `7985c39`) — from
the audit predating this series, while Dave was personally holding it. Even that was never recorded in a
change log, because `gates/L2.1/CONTRACT.md` has none. The mechanism has worked exactly once, informally, and
left no trace in the place `docs/06` designates.

**Why this outranks the eight.** Two of the unresolved findings corrupt the loop's own instruments:
21-F2/23-F3 mean **every unit's mutant pass except `gates/D0` is mechanically unenforced** — it rests on
pasted terminal output. That is the mechanism `docs/03` §3 makes load-bearing for *done*, and it silently
weakens the acceptance evidence for L1.2 and COMPUTE certified today. 23-F1 leaves the T3 tier-laundering
defence — the defect that motivated `docs/01` §2.3 — resting on a regex.

**And it voids this audit too.** Today's F1 (the RSS memory bound), the G1.2i proposal, and this finding enter
the same dead-letter box unless the channel is repaired first. An audit whose output has no path to action is
a cost with no product — `docs/04` #11's "a lie with a timestamp," committed by the mechanism built to catch
it. **This finding is subject to its own diagnosis.**

---

## Recommendation (Dave's; none of it is a reviewer or builder act)

1. **Triage the eight before Phase 4 opens.** Priority is not severity order — it is instrument-first:
   **21-F2/23-F3** (`justfile:22`) is a one-line change that restores mechanical enforcement of the mutant
   pass tree-wide, and it should precede any further acceptance. **23-F1** next (the tier defence). The two
   LOW findings can be deferred *with a recorded reason*, which is a different act from being forgotten.
2. **Give the channel a receptacle.** Add `## Change log` to every `gates/*/CONTRACT.md`, empty where nothing
   has changed. This is what makes `docs/06` §3 executable rather than aspirational, and it is a precondition
   for the F1 reopen (`AUDIT-F1-REOPEN-PROPOSAL.md` §1 already has to create the section by hand).
3. **Make the bridge durable without dissolving it.** Do **not** wire `PROMPT-REVIEW.md` to read `AUDIT-*.md`
   directly: the audit is out-of-loop by design, and some findings (the memory ceiling; the advisory-bound
   downgrade) need an operator decision the builder must not make by default. Instead: a single curated
   `OPEN-FINDINGS.md` — audits append, **Dave decides what is live**, and `PROMPT-REVIEW.md` gains one line
   pointing at it. Dave stays the filter; the channel stops depending on recall. A closed finding is struck
   with its resolving commit, so `never-fired` and `fixed` stop looking alike.
4. **Consider whether `docs/06` should say this.** §3 currently mandates a receptacle it never required to
   exist, and names a bridge with no persistence. If (3) is adopted, §3 is the place it belongs — a
   `docs/06` §5 change-log entry.

## What this pass did not do

It did not re-verify the eight findings' *original* reasoning — only that each named defect is still present
at HEAD, at the cited file and line. A finding could in principle have been correctly rejected on its merits;
if so, that rejection was never written down either, which is the same defect from the other side.
