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
drill, field provisioning) · MBOM sign-off, including any model licence verification. · changes to the
loop's own INSTRUCTIONS — any role prompt (`PROMPT-*.md`), any agent definition (`.claude/agents/*`), or
this addendum: a lane may PROPOSE such a change (a finding row or a prepared diff); only the operator
applies it. (Added 2026-10-11, `24BUS-P3`. This codifies practice — since the 2026-09-19 delegation only
the operator has edited these files. Rails CODE — `conduct.sh`, `scripts/hooks/*` — is not instructions
and stays gated dual-hand work as before; permission grants in `.claude/settings*.json` were already the
operator's, `D-7`.)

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

**GUARD MODEL DECIDED (operator word in chat, 2026-10-13 08:35: "go with Granite Guardian 8b"; written by the
operator's session hand).** The content guard becomes `granite3-guardian:8b` (IBM, Apache-2.0; Ollama digest
`c8d7d5c76685d5fcb6f85421ff676c12fe7c7614cbe8139ff4158cf95bbd53c8`), replacing `llama-guard3:1b`, whose
licence's Acceptable Use Policy prohibits military use. `docs/01` §2's `guard` row already names Granite
Guardian, so this is inside the ratified architecture. The work is ledger row `24GUARD-P2`; the measurement and
its limits are `ops/24MBOM-P2-guard-candidates-evidence/README.md`. Two things are the session hand's reading
and his to overrule in one line: (1) ORDER — this blocks shipping, not dogfood, so it ranks after `24THREAD-P1`
and does not displace `24GROUND-P53`; (2) `llama-guard3:1b` STAYS the resident guard until the Granite adapter
is gated green and read LIVE on the fixtures — no role changes the default tag before that. `docs/00`'s
2026-07-27 decision row names the old model; its successor row is staged at
`ops/conductor/prepared-diffs/GUARD-docs00-granite-guardian.md` and is applied on his word once proven.

**MODEL SERVER: OWNED AND RESTARTABLE (operator word in chat, 2026-10-14 09:16: "Can I have options 2 and 3?";
written by the operator's session hand).** After the 07:11–09:07 starvation (a foreign job on the host's shared
Ollama wedged generation; Recovery's Restart cannot reach Ollama because it is not ours), the operator was offered
(1) detect-and-say, (2) a lifeboat "Restart model server" action, (3) an appliance-owned Ollama instance, and asked
for 2 and 3. Rows `24SERVE-P2` (own instance, do first) and `24SERVE-P1` (verdict on `/v1/posture`+`probe.json`,
lifeboat lever that kickstarts ONLY the owned agent). Evidence and design:
`ops/24SERVE-P1-model-server-starvation-evidence/README.md`. docs/00 row staged at
`prepared-diffs/SERVE-docs00-owned-model-server.md`, his to apply. The session hand's readings, his to overrule
in one line: (1) is subsumed by (2) — a lever needs a verdict; P2 before P1 because the lever is only safe against
a process we own; these rank with the dogfood fixes (HIGH for dogfood), below nothing currently gated.

**REPORT FROM NAMED DOCUMENTS, SHAPED BY A TEMPLATE (operator word in chat, 2026-10-15 11:51: "You are correct
about the way I want an example/template doc to be treated. Make it so." — on the session hand's framing that a
template SHAPES a report and never SOURCES it; written by the operator's session hand).** Three rows, in order:
`24REPORT-P1` (scoped retrieval, `documents: [doc_id…]`, before fusion), `24REPORT-P2` (the template input —
outline only; never a candidate, never citable, never in the known set; instruction-shaped content inert;
`template: {name, sha256}` on the envelope), `24REPORT-P3` (per-section composition on the existing `/v1/report`
verb, cited-or-`UNKNOWN` per line as docs/00 §2 already rules, `doc_id` on each citation). Design and gates by
mechanism: `ops/24REPORT-design/DESIGN.md`. docs/00 and docs/07 rows staged at
`prepared-diffs/REPORT-docs00-template-shapes-never-sources.md` and `REPORT-docs07-scoped-and-templated-report.md`,
his to apply — the reviewer may gate P1 now (additive, inside the ratified API's own scope rule for `/v1/library`)
and author P2/P3 CONTRACTs now, but the builder wires P2/P3's wire fields only once docs/07 rev 5 is applied. The
hand's readings, his to overrule in one line: cross-document inference NOT ruled, stays refused; order P1 → P2 →
P3; these rank as FEATURE below any HIGH finding and do not displace `24GROUND-P53`, `24SERVE-P1`'s lever or the
`com.superconductor.ollama` registration.

**V1 LINE ACCEPTED (operator word in chat, 2026-10-12 18:14: "accept the v1 line"; written by the operator's
session hand. He had been given the line with four recommended changes at 18:12 and replied with those four
words; the session hand reads that as accepting the recommendation as given. The reading is the session
hand's and his to overrule in one line).** The line itself: `ops/V1-LINE-PROPOSAL-2026-10-12.md`.

- **What v1 is: "v1-dogfood".** The operator's own Mac, public documents. It is NOT a statement that the
  appliance is fit for anyone else's data or for real mission material: the 28 "blocks a real deployment"
  rows (bucket B) are the next milestone and stay OPEN at their severity. No role downgrades, closes or
  re-words a bucket B row because of this pin.
- **What is in v1:** the grounding over-refusal stream; `L3.7` (thread memory); `24PERF-P1`; `R3-5`;
  `24WALR-P3`; `24INGEST-P7`; `24DISP-P4` reduced to "a calculation-shaped question fails politely, no 503";
  and `24INGEST-P2`/`P3`/`P4` ONLY after a re-check shows each still reproduces (they were sorted by
  reading; `P3` looks partly done).
- **Out of v1, still OPEN:** `24SELF-P2`, `24RETR-P1` (asking the appliance about itself), and the full fix
  for `24DISP-P4`.
- **Pulled forward from bucket B:** pin the guard model (`24MBOM-P2`), and carry name/origin/licence for
  every model on the loadout (values researched: `ops/24MBOM-P2-model-provenance-2026-10-12.md`). The guard
  model's licence question in that file is the operator's to pursue, not a role's.
- **Pulled forward from bucket C:** `24CONF-P37` and `24CONF-P28`, because they cost product time.
- **How the grounding stream ends — a measured bar, not "no rows left".** The session hand measures after
  each accepted fix (`ops/24GROUND-P41-LIVE-evidence/`): 13 of 13 true claims admitted and 3 of 3 refusals
  kept on the original set; `gates/L3.8` X10d/X10i green; at least 41 of the 46 plainly supported claims
  from the appliance's record admitted and all 8 unsupported ones refused (`P48-record-replay.md`). When the
  bar is met the stream is done FOR V1 and the builder moves to `L3.7`. The gates stay the reviewer's; this
  bar does not replace a mutant pass and does not make an over-admission acceptable. A new over-admission
  finding (the unsafe side, e.g. `24GROUND-P49`) still preempts; a new over-refusal finding found after the
  bar is met is filed and queued behind `L3.7`, not in front of it.
- **Work selection under this pin:** among HIGH rows, v1 rows first, in the order of the `L3.7` pin below.
  The prover and auditor keep filing whatever they find, at its true severity. A HIGH row outside v1 does
  not preempt a v1 row unless it is an integrity defect on the path the operator is dogfooding (a wrong
  claim served as measured, a citation that does not resolve, corpus loss).
- **One hygiene pass (adjudicator or reviewer, once):** re-status the 18 "reads OPEN, looks done" rows of
  bucket D after checking each row's own closing evidence. Check first; several were sorted by reading only.

**PIN ADDED (operator word in chat, 2026-10-12 14:44: "pin L3.7"; written by the operator's session hand —
the ORDER below is the session hand's call, his to overrule): `L3.7` — thread memory, "thread, not chat" —
is the NEXT PRODUCT UNIT.** Spec and gate properties T1–T8: `docs/design/L3.7-thread.md`; unit row `docs/02`
L3.7; queue entry `BUILD-QUEUE.md` Q-L3.7. It is no longer "queued behind Q-L3.6": nothing in T1–T8 depends
on export, and the operator asked for this one. Order from here: (1) the grounding over-refusal work already
in flight (`24GROUND-P45`/`P46`/`P47`/`P48`, `D-32`) keeps its place — an accepted gate is red on main and
the dogfood build cannot take the `24GROUND-P41` hoist until it closes; (2) **`L3.7`** — reviewer authors
`gates/L3.7` CONTRACT-first, T1–T8 red with their mutants (T2, the bait, is the one that matters: prior
ANSWER text never enters the citable set or the premises); builder greens; mutant pass accepts; (3) then the
order already pinned below (`24WALR-P3`, `R3-5` server half, `24ROSTER-P1`, `/v1/posture`, `24PERF-P1`).
While (1) is waiting on a role or a ruling, the reviewer gates `L3.7` rather than idling (KEEP THE BUILDER
FED, below). `/v1/ask` gaining an optional `thread` is a wire change: the `docs/07` row goes through the
prepared-diff channel like every other. The Ask surface's scrolling thread view (L5.7 P13) is the session
hand's once the verb exists — not the builder's, and not before.

**PIN CONTINUED AGAIN (2026-10-11 night — operator's standing directive, repeated at 21:24: "do not pause
to ask me questions — make the calls yourself and complete the app"; written by the operator's session hand,
not read by him first, his to overrule): `24L38-P2` FIRST.** `918efef17` met X10 by concatenating claims;
there is still no composed prose. The X10 MECHANISM is now fixed in `docs/design/L3.8-explainer.md`
("X10 MECHANISM"): the composer is the generator model, every composed sentence passes `backing.backs`
against every passage it cites or its claims render verbatim, and the concatenation is removed. In order:
(1) reviewer amends `gates/L3.8/CONTRACT.md` and authors gates X10(f)–(j) with their mutants — (f) is RED
at HEAD by construction; (2) builder builds exactly that mechanism, including the scripted compose branch
the CONTRACT names; (3) the mutant pass accepts. A structural shortcut that turns the gates green without
a model-composed sentence on the wire is a FAILED round, not a green one — say so in the report instead.
**AND `24L38-P3` (added 23:30, same hand, same directive):** the composer as built at `a5477ad3b` could not
compose on the real model — `Turn` locks replies to the claims schema. The session hand fixed it out of lane
(`599980ad3`: `ComposeText`, plain text, `reasoning_effort` low, 60 s deadline) and LIVE-read it on a
development instance: composed, vetoed prose is served. The reviewer gates that fix AFTER `D-29` is ruled and
X10 is settled: a stub engine host that honours `response_format` (schema-locked JSON through `Turn`, plain
text otherwise), so a composer wired back through `Turn` goes RED; then its mutant pass. The builder does not
route the composer back through `Turn` and does not remove `ComposeText`. For `D-29` the session hand's read,
for the adjudicator to weigh, not a ruling: activating the real entailer in the L3.8 harness is the option
that tests what ships — the lexical veto is not what the appliance runs.

**KEEP THE BUILDER FED (added 2026-10-12 01:35, same hand, same directive).** Arc 5's builder had nothing to
build (`3bbd471b7`): seven pinned items, every one waiting for a gate. Until the queue below is gated, a reviewer
round that finishes its first unit's gate goes on to the NEXT unit's gate in the same session rather than
stopping at one — in the pinned order, each still CONTRACT-first with its recorded red — so the builder always
has at least one gated unit ahead of it. Acceptance (mutant pass) of what the builder has greened still comes
first in a round; breadth never replaces it.

**`24GROUND-P41` GOES AHEAD OF THE LIBRARY READS (added 2026-10-12 00:55, same hand, same directive).** The
reviewer found the frame / adjunct guards inert under the real entailer — the appliance's normal mode. That is
the immutable invariant, it is live on the installed build, and composed prose (which rewords) leans on it
harder than the claim list did. Gate-first, then build, then the mutant pass — before `24LIB-P1`. `24PERF-P1`
(the entailer asked claims × chunks one at a time) follows the library reads; nothing in it may loosen the veto.

**Then, REORDERED (operator's session hand, 2026-10-11 night, same directive): the library reads come
BEFORE `R3-5`.** (i) `24LIB-P1` + `R3-4` server half — the two scoped reads `docs/07` §3 rev 2 already
specifies (`GET /v1/library?view=documents` and `?doc_id=…&after=…`), gate-first, including a gate at MORE
than `MaxLimit` chunks; (ii) `24WALR-P3` — worth-a-look resolves the cited chunk ids BY ID; (iii) `R3-5`
server half; (iv) `24ROSTER-P1`; (v) `/v1/posture` (`H-L57-1`, `docs/07` rev 2). Reason: the operator can
live with a quiet progress line (the shell counts seconds and waits 600 s); he cannot browse his corpus or
open a footnote's source, and L3.8's X4 LIVE half depends on exactly that. The shell side of (i), (ii) and
(v) is the operator's session hand's, built against the frozen wire with a fallback to the bare route —
the loop does not edit `superConductor/*.swift` for them.

**PIN CONTINUED (2026-10-11 evening — made under the operator's standing directive "make your best call,
record it and move on"; this wording was written by the operator's session hand and NOT read by him first —
his to overrule): L3.8 is NOT done. `24L38-P1` — the form accepted at `348e2b2f1` has no prose in it — is
worked FIRST, ahead of everything in the pin below except a HIGH that blocks it.** In order:

1. **Reviewer amends `gates/L3.8/CONTRACT.md` for X10** (`docs/design/L3.8-explainer.md`, added this date)
   and authors its gates and mutants — X10 (a)–(e), including the summary-length gate that makes the
   behaviour accepted at `348e2b2f1` RED. X1–X9 stay as accepted; nothing is relaxed.
2. **Builder builds the compose-then-verify step to green; the mutant pass accepts.** Composition happens
   AFTER grounding, from measured claims only: the grounding pipeline, the entailer and the champion
   drafting prompt are NOT changed to get there. If it cannot be done without touching them, that is a
   `DECISIONS-PENDING` entry, never a silent change.
3. **`R3-5` server half** next, as the pin below already orders — the compose stage lengthens the silent
   stretch, so it matters more.
4. **NOT the loop's this cycle: the shell's rendering of `summary`/`body`.** The operator's session hand
   does it on a release branch against the frozen wire shape (CONTRACT §1), as it did `R3-7`, so two hands
   do not edit the same files. The loop does not touch `superConductor/AskView.swift` or
   `superConductor/Answer.swift` until that work is on main.

The pin below is otherwise unchanged and in force (X4's prerequisites `24WALR-P3`, `R3-4`, `24LIB-P1`
alongside; nothing here grants a deploy).

**PIN RE-SET (operator word, 2026-10-11): `L3.8` — the Explainer — is worked FIRST, ahead of ALL open
findings and ahead of the remaining L5.7 shell work.** Operator LIVE read on the build at `b7dd019df`: "I
wanted natural language replies with a summary of the information and citations. Right now, the answers
are just citations from the corpus." and "There's no point in my dogfooding the app as it stands."
**Dogfood is PAUSED until L3.8 is on the glass.** The 2026-09-27 shell pin (preserved below) is SUSPENDED,
not lifted — its findings stay OPEN and two of them are now L3.8's own prerequisites. `24RETR-P21` stays
CLOSED (`docs/00` §6, 2026-09-27); nothing here reopens it. This cycle, in order:

1. **Reviewer authors `gates/L3.8/` — CONTRACT first, then X1–X9** (`docs/design/L3.8-explainer.md`; X9, the
   leading summary, was added 2026-10-11), each with a recorded red and a recorded mutant. X2 (bait-it
   through prose) is the unit: if the classifier-relaxing mutant cannot be made RED, L3.8 does not ship.
   Gates take live-shaped input per `24COND-GATELIVE-1` — a real `/v1/ask` round-trip against a fixture
   corpus, never a hand-built envelope.
2. **X4's prerequisites, worked alongside, never ahead of step 1:** `24WALR-P3` (worth-a-look
   chunk→document lookup dead at corpus scale — gate-first, no operator block) and `R3-4` (the document
   reader — blocked on the operator applying `prepared-diffs/R3-4-docs07-library-chunk-order.md`; the
   reader-assembly gate is reviewer work the round after it lands).
   **Updated 2026-10-11 (same day, operator word): the R3-4 diff is APPLIED, amended — `docs/07` §8 rev 2 —
   so R3-4 is no longer operator-blocked; and `24LIB-P1` joins this step: the bare `/v1/library` is a
   `MaxLimit` sample at corpus scale, so the reader and the footnote path use the new document-scoped
   read (`?doc_id=`), gated against a fixture corpus larger than `MaxLimit`.**
3. **Builder builds L3.8 to green; the mutant pass accepts.** No verb's existing gate is relaxed to get
   there; REPORT inherits the form (X7).
4. **`R3-5` server half** (a liveness event while a stage is in flight) once step 1's gates exist — the
   explainer drafts longer, so the silent stretch grows. Its `docs/07` shape routes through a prepared
   diff, as `H-L57-1` and `R3-4` did.

Not worked this cycle unless HIGH *and* blocking the above: the `24BUS-*` rows (the file-bus stays unused
until they close), the remaining L5.7 placeholders (`H-L57-1`), and lower-severity ledger hygiene. L3.8's
acceptance is the operator's LIVE read, per its spec; nothing in this pin grants a deploy — that stays
the operator's word.

<details>
<summary>Suspended 2026-09-27 shell pin (resumes after L3.8; superseded for this cycle by the 2026-10-11 pin above)</summary>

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

</details>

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
