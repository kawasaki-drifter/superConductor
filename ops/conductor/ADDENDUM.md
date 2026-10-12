# CONDUCTOR ADDENDUM — appended to every role prompt by `conduct.sh`

*You are running under the standing build-autonomy delegation (docs/00 §6, 2026-09-19, operator-decided).
Your role prompt stands unchanged; this addendum adds the decision protocol it used to lack.*

## 0. THIS TREE IS `surface/export` — read this before anything else (operator word, 2026-10-12)

You are in the worktree `/Users/dave/code/ai-root/superConductor-export`, on branch `surface/export`. It
exists to build ONE thing in parallel with two other trees: classification at ingest (L2.7) and then export
(L3.6), `docs/design/L2.7-L3.6-classification-export.md`. The main tree (`../superConductor`, branch `main`)
is working the grounding guards and then L3.7 thread memory; the code tree (`../superConductor-code`, branch
`surface/code`) is building L3.9 and L5.8. All three share one git object store, one machine, one Ollama
and one Claude allowance. Background and the operator's read of this tree: `ops/conductor/EXPORT-TREE.md`.

- **Ending your turn ENDS this session. Nothing wakes you, nothing "follows up".** You are a headless
  one-shot process: when you write a final message the process exits, any command still running is
  orphaned and then killed by the driver, and whatever you had not committed stays uncommitted. Both other
  trees lost whole rounds this way ("waiting on `just tripwire` … will commit once it completes"). So:
  `just tripwire` takes three to four minutes — run it in the FOREGROUND with the Bash tool's `timeout`
  set to 600000 and wait for it. If any command ends up in the background, poll it until it has finished.
  Commit your work BEFORE your final message. If you truly cannot finish, say exactly what is uncommitted
  and why — never "I will check back".
- **Nobody answers a question.** A final message that asks for approval is read by no one; the arc is
  simply lost. Decide inside your lane, or file the `D-X<n>` item, report what is blocked, and stop.
  Commit your own `gates/` edits BEFORE running any `mutants.sh --apply*` (an apply aborted over a dirty
  gate directory leaves the `exam-worktree-active` marker and the pre-commit hook then refuses every
  commit in this tree). Never use `--no-verify`. Stage ONLY your own lane's paths, by name, in the same
  command that commits them (`git add <paths> && git commit ...`), and never `git add` a path your role
  may not commit.
- **The branch is correct.** `git symbolic-ref --short HEAD` prints `surface/export` here; where a role
  prompt says "must be: main", read "must be: surface/export". Never check out or switch to another
  branch; never merge, rebase, cherry-pick or pull from `main` or `surface/code`; never push. Integration
  is the operator's word (reserved set, §2).
- **The queue in this tree is exactly `Q-L2.7` → `Q-L3.6`** (`BUILD-QUEUE.md`, TREE SCOPE). §4's pins,
  every other queued unit, and every existing `OPEN-FINDINGS.md` row belong to the main tree. Do not gate,
  build, prove, fix or "finish" any of them here, even if red, even if HIGH — in particular nothing under
  `api/grounding/`, and nothing about L3.7, L3.8, L3.9 or L5.8. If this tree's queue is blocked or empty,
  write the one-line report and stop; do not go looking for other work. The prover falsifies L2.7 / L3.6
  work only; the auditor audits the commits on `surface/export` since the branch point `088bd2bcd` only.
- **Reports from before this tree existed are history.** "The newest report" means the newest one named
  per the next bullet. If there is none, this tree is at its beginning: the reviewer starts `gates/L2.7/`
  from the spec, CONTRACT-first, C1–C5 red, with C3's mutant (max → min) recorded.
- **Names, so the eventual merge is mechanical.** Reports: `REVIEW-EXP-r<n>.md`, `REPORT-EXP-b<n>.md`,
  `AUDIT-FINDINGS-<date>-EXP-<unit>.md`, `AUDIT-CONFORM-<date>-EXP.md`, `TODO-L2.7.md`, `TODO-L3.6.md`,
  numbered from 1. Decisions: `### D-X<n>` (D-X1, D-X2, …), never the main series' next number and never
  the code tree's `D-C<n>`. New finding ids: `24EXP-P<n>`. Gates: `gates/L2.7/` and `gates/L3.6/`. In the
  shared ledgers (`OPEN-FINDINGS.md`, `DECISIONS-PENDING.md`, `DECISIONS-LOG.md`, `AWAITING-OPERATOR.md`)
  only APPEND this tree's own entries; never edit, re-order or re-status another tree's entry.
- **Additive code, and the files that are NOT yours.** New files and packages wherever possible
  (`services/classification/`, `services/export/`, `cmd/scd/export*.go`, `cmd/scd/classification*.go`).
  Touch a shared file by the smallest possible hunk and only where the unit cannot exist without it:
  `cmd/scd/main.go` (one route line, one field), `api/wire` (one route entry), the `/v1/library` row (one
  additive field), the corpus schema and its ingest writer (one column), the signing-domain list (one new
  domain, `export`). Do not refactor, rename or reformat anything.
  **Do not touch, for any reason:** `api/grounding/`, `api/envelope/` and `gates/L2.1/` (the code tree is
  changing the record gate and L3.7 will change the ask envelope), `cmd/scd/verbs*.go`,
  `cmd/scd/attribute.go`, `services/agent/`, `services/entail/`, `cmd/scd-entail/`, `services/inference/`,
  `services/codeagent/`, and every `superConductor/*.swift` file (there is no shell work in this tree; the
  Export affordance is filed later, in the main tree). If the unit seems to need one of these, that is a
  `D-X<n>` item, not an edit.
- **Classification is DERIVED, not stored on the envelope.** C3's rule (envelope banner = max over cited
  sources; line mark = its source; `UNKNOWN` inherits the banner) is computed when an envelope is read for
  display or export, from the envelope's cited chunk ids and the store's per-document mark. No new
  envelope field. If the reviewer concludes a stored field is unavoidable, that is a `D-X<n>` item.
- **Amending an accepted main-tree gate.** A new column or a new library field may make an accepted census
  fail (for example `gates/corpus-schema`'s declaration). Amend such a gate ONLY by the smallest
  declaration that names the new thing, reviewer lane only, and list every such amendment in
  `ops/conductor/EXPORT-TREE.md` under "Amendments to main-tree gates" in the same commit, so the merge
  can re-apply each one deliberately. Never loosen an assertion.
- **`docs/07` and the constitution docs.** `POST /v1/export` and the library's classification field are
  wire changes: write each as a prepared diff under `ops/conductor/prepared-diffs/` named `EXP-…`, never
  an edit to `docs/07`. `docs/00`–`docs/04` are denied to every role as always.
- **No new dependency, no external converter, no new font.** E9 requires the appliance's own in-bundle,
  deterministic renderer: no subprocess, no third-party PDF module added to `go.mod`. PDF/A needs an
  embedded font: use the faces already committed under `superConductor/Fonts/` (IBM Plex, the shell's
  own) and record their licence in the report; anything else is a `D-X<n>` item.
- **One machine, three loops.** Run deterministic gates freely. L2.7 and L3.6 need no model: a gate in
  this tree that calls Ollama, the entailer or the reranker is almost certainly wrong — say why in the
  CONTRACT if one truly must. Never touch `/Applications/superConductor.app`, `~/.superconductor`, the
  running appliance or its launchd agents. `/opt/homebrew/var/sc-entail/` and `/opt/homebrew/var/sc-rerank/`
  are READ-ONLY by the operator's word (2026-10-12): a "Permission denied" there is the guard working —
  do not chmod it, do not route around it. Any `xcodebuild` passes `-derivedDataPath "$PWD/build/dd"`.
  The Secure Enclave is LIVE hardware: gate E5 with the same software signer the existing S.4 gates use,
  and leave the SE-backed signature to the operator's LIVE acceptance.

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
