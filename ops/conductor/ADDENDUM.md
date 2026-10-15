# CONDUCTOR ADDENDUM — appended to every role prompt by `conduct.sh`

*You are running under the standing build-autonomy delegation (docs/00 §6, 2026-09-19, operator-decided).
Your role prompt stands unchanged; this addendum adds the decision protocol it used to lack.*

## 0. HISTORICAL — the `surface/code` tree's own pins (merged into main 2026-10-15, D-46; NOT main's pins)

You are in the worktree `/Users/dave/code/ai-root/superConductor-code`, on branch `surface/code`. It exists
to build ONE thing in parallel with the main tree: the CODE verb (L3.9) and the Code surface (L5.8),
`docs/design/L3.9-L5.8-code-surface.md`. The main tree (`../superConductor`, branch `main`) is building L3.8
at the same time under its own conductor. The two trees share one git object store and one machine.

**Reviewer: every round that follows a builder commit touching `cmd/`, `services/`, `api/` or `core/`,
run `sh scripts/mutants.sh --verify-applies gates/code` (after the pre-flight above; it applies every
mutation and runs no gate, so it is short and stays in the foreground). Repair any mutant it reports as
failing to apply in that same round and verify it individually. When you add a top-level `Test…`
function to `gates/code`, anchor the first element of every slash pattern in `gates/code/mutants/*.gate`
(`^TestCode$/…`). Both lessons are `OPEN-FINDINGS.md` `24CODE-P29`: the 12:11 sweep of 13 Oct found
nineteen of fifty-one mutants certifying nothing.**

- **STOP before every `mutants.sh` command — one check, every time.** Run
  `git status --porcelain -- gates cmd services api core scripts superConductor`. If it prints ANYTHING,
  commit those paths first, then run `mutants.sh`. Any `--apply`, `--apply-live`, `--apply-all` or
  `--verify-applies` over uncommitted gate or product edits reads your own edits as a self-mutation,
  leaves the `exam-worktree-active` marker, and from then on NO lane can commit until the operator's hand
  clears it. This tree lost about four hours to exactly that on 12 Oct (07:00, 21:57, 22:43, 23:37) — and
  each time the lane had read rule (b) below. Do not hand-edit product code to "try" a mutation either:
  the live gates clone committed state, so the edit proves nothing and only dirties the tree.
- **Ending your turn ENDS this session. Nothing wakes you, nothing "follows up".** You are a headless
  one-shot process: when you write a final message the process exits, any command still running is
  orphaned and then killed by the driver, and whatever you had not committed stays uncommitted. Arc 1 of
  this tree lost both its commits exactly this way ("waiting on `just tripwire` … will follow up", "I'll
  check back once the wakeup fires"). So: `just tripwire` takes three to four minutes here — run it in
  the FOREGROUND with the Bash tool's `timeout` set to 600000 and wait for it. If any command ends up in
  the background, poll it until it has finished. Commit your work BEFORE your final message. If you truly
  cannot finish, say exactly what is uncommitted and why — never "I will check back".
- **Nobody answers a question, and three habits jam this tree.** (a) A final message that asks for
  approval ("OK to use --no-verify?", "can you approve the unstage?") is read by no one; the arc is simply
  lost. Decide inside your lane, or report what is blocked and stop. (b) Commit your own `gates/` edits
  BEFORE running any `mutants.sh --apply*`: an apply aborted over a dirty gate directory leaves the
  `exam-worktree-active` marker, and the pre-commit hook then refuses EVERY commit in this tree for as long
  as anything is uncommitted. That cost four sessions on 2026-10-12 until the operator's hand verified the
  marker stale and cleared it. Never use `--no-verify`; if you meet the marker and cannot commit, say so in
  your report and stop. (c) Stage ONLY your own lane's paths, by name, in the same command that commits
  them (`git add <paths> && git commit ...`), so the index never holds another lane's half-finished
  staging. Never `git add` a path your role may not commit.
- **Reviewer: you no longer run the full `gates/code` sweep. The operator's hand does (2026-10-13 01:15).**
  Do NOT run `mutants.sh --apply-live` or `--apply-all` over `gates/code`. (`--verify-applies gates/code` stays YOURS, per the `24CODE-P29` rule at the head of this section — the two sentences were reconciled by the operator's hand 2026-10-15 02:06, closing `24CODE-P52`: only the two full-sweep modes caused the named incidents.) Three of
  those were lost in one night, and a sweep cannot share the machine with another lane's fixture boot.
  Your acceptance work is now: (1) commit your gate and mutant files; (2) verify each NEW or repaired
  mutant on its own, in the FOREGROUND, one Bash call each with `timeout` 600000:
  `sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh` — it must report RED, GREEN before;
  (3) look at the newest `ops/conductor/SWEEP-CODE-*.md`. If the commit it names already contains your
  mutants and its verdict is PASS, cite it and record the acceptance. If not, write "full sweep pending —
  operator's hand" in your report and go on to the next gating work; the sweep is run in a paused loop at
  the operator's next check and you record the acceptance in the round after. Never wait for it.
- **A mutant sweep is never left running (2026-10-12 22:43).** `mutants.sh --apply-all` / `--apply-live`
  over `gates/code` now outlasts a single Bash call, and it temp-COMMITS each mutation. A sweep started in
  the background and then abandoned by a final message is killed mid-mutation and leaves a broken
  `temp-mutant` commit as HEAD: `ff27f6d5e` did exactly that and hung every Code route until the builder
  repaired it forward (`3166b141a`). You have no scheduled check-in and nothing resumes you. So either
  start the sweep in the background writing to a log and then POLL it in the foreground — `sleep 540`,
  read the log, again and again — until the process has exited AND `git log -1` is not `temp-mutant`; or
  run the unit mutant by mutant in the foreground. Never write a final message while a sweep you started
  is alive. If you meet a `temp-mutant` commit at HEAD, repair forward the way `3166b141a` did and say so.
- **Builder: `TODO-L5.8.md` is operator-directed work (2026-10-12 09:30).** In any round where you have
  no gated L3.9 work, build the Code surface's SwiftUI from that file instead of ending "no new work".
  This is the ONE exception in this tree to "never start an ungated unit", made because no Go gate can
  run SwiftUI: the views' acceptance is the operator's LIVE read, as L5.7's was. Gated L3.9 work, when
  it exists, still comes first. Reviewer: unchanged — `gates/L5.8` (the wire half, real binary) is
  authored after `24CODE-P3` items (1) to (5) are accepted, and L5.8 is not done before it.
- **The branch is correct.** `git symbolic-ref --short HEAD` prints `surface/code` here; where a role
  prompt says "must be: main", read "must be: surface/code". Never check out or switch to another branch;
  never merge, rebase, cherry-pick or pull from `main`; never push. Integration is the operator's word
  (reserved set, §2).
- **RUN-4 ENDED (hand, 2026-10-15 19:30) — `ops/CODE-EVAL-evidence/run-4.txt` (from `15c798447`) + `SUMMARY-run-4.md`: gpt-oss:20b 7/8 tasks (32/40 runs, mean 95 s), gemma4:26b 7/8 (35/40, mean 28 s), gemma4:31b-it-qat NEVER SERVED — `24CODE-P67` (HIGH, main-tree: §2.3 identity vs Ollama ≥ 0.40 manifest shape; carried to main via the merge prompt). `no-change-needed` 0/10 on both (reviewer: read its `check.py` against a hand session before calling it a model failure). Run-3 was 0/120. Rails LIFTED: lanes may use `eval/` and run sweeps again; Ollama stays the hand's. Reviewer order in this relaunch: (1) ACCEPT or refuse `D-C15` (b83, `f856e52a7`: `<applied: N bytes to path>` reference value + the tool-less summary turn at the step cap) with its gates, together with the live end-to-end gate `24CODE-P62` item 3 (the real model finishing `fix-failing-test` is now MEASURED — `ops/CODE-LIVE-evidence/`, `15c798447` — so the gate pins that path: edit → run_check ok → `finished:true`); (2) `24CODE-P66` (re-anchor `g-codeap`; decide whether `g-codee` or `G-CODEe` moves after D-C15; fold the three INCONCLUSIVE into `P63`); (3) `24CODE-P65` (name the signal: scan for `^\w+(Error|Exception):`; set + short-list fixtures); (4) `24CODE-P63`. Builder follows each accepted gate. Prover on arcs 3/6 as usual. Every reviewer round after a product commit ends with `--verify-applies gates/code`.
- **RUN-3 ENDED (hand, 2026-10-15 03:45) — `ops/CODE-EVAL-evidence/run-3.txt` (caeeb2ef2) + `SUMMARY-run-3.md`: 0/120. Instruments fixed by D-C11 all worked (status/detail on every row, no 503, sessions close, 0 invalid tool calls). Product: both served entrants hit `codeMaxSteps=8` on every task with repeated tool calls — `24CODE-P54` (HIGH) — plus a deterministic turn-1 engine 500 on two-file-consistency. Instrument: gemma4:31b-it-qat never served — the driver's bind check does not wait for the model — `24CODE-P55` (HIGH). Lanes may use `eval/` and run sweeps again. Reviewer order: `P54` (built b72, accept it), then `24CODE-P56` (HIGH; b73's build 717d0d22a is NOT enough — the hand measured 2026-10-15 05:50 that the key name `op` is still never spoken and gpt-oss sends `type` — see the row's second measurement; the reviewer widens D-22's gate to a literal example object with exact key names in the description AND in the missing-`op` error reply, and does not accept until the builder rebuilds — b74 is on it), then `24CODE-P57` (HIGH, RULED `D-C13` 2026-10-15 06:35: windowing + pre-send bound, both; gated r78, b75 building), then `24CODE-P58` (HIGH, hand 2026-10-15 07:20 — `run_check`'s contract is invisible exactly as `edit`'s was: `script` is a mirror-relative PATH, the check ids are unnamed, errors hide stderr; the first real edit LANDED in this probe, so this is the last gap before a task completes end to end; D-24 items 1+2 gated r79, b76 building; item 3 = `D-C14` RULED 2026-10-15 08:40 option 1 — sanitized type+message diagnosis, never raw stderr — gate it after items 1+2 — gated r80 as D-25/G-CODEbg), then `24CODE-P60` (HIGH, hand 2026-10-15 09:25 — the checks themselves fail in the jail: `python.unittest` cannot import mirror siblings (`sys.path[0]` is the work dir) and `python.syntax` writes `__pycache__` into the mirror; the model did everything right in the re-probe of b76 and was failed by the tool — built b78, gated r82 G-CODEbh), then `24CODE-P62` (HIGH, hand 2026-10-15 11:25 — the unittest now PASSES in the jail but D-23's windowing blanked every tool's arguments, not only `edit` `data` as D-C13 ruled, so the model loses track and loops; plus the success reply carries no counts; `P61` closed r83). **Hand 12:40: r83 split P62 into three gates and deferred all of them; the next reviewer round gates P62 items 1 (G-CODEbc widened: non-`edit` arguments and `edit` `op`/`path` survive windowing byte-for-byte; placeholder is a value) AND 2 (success-path diagnosis on the wrapper) AND `P55`'s driver bind-wait gate in the SAME round — three small gates in three different files, each with its own CONTRACT row and RED measurement; the live end-to-end gate (item 3) comes the round after the builder lands them. Do not spend the round on anything else.** **Hand 13:58: r84 gated them (2675293a3). b81 BUILT them but never committed — it tried to "schedule a check-in" and its lane ended; the work sits UNCOMMITTED in the worktree (`services/agent/loop.go`, `services/codeagent/check.go`, `eval/code_bakeoff.py`; a copy is at `/tmp/hand-probe/b81-uncommitted.patch`). Builder b82: that is YOUR work in progress — run the gates, finish it, write the report, COMMIT in this round. Never discard it. Reviewer r85: do not restore or stash those three files; review what is at HEAD and name b81's uncommitted state in your report. A lane that cannot finish in its round commits what is green and says so; it never defers to a check-in that does not exist.** **Hand 2026-10-15 14:10: `D-C15` RULED (DECISIONS-LOG) — two more loop properties measured on b81's build: the edit reference reads `<applied: N bytes to <path>>` (the model read "omitted" as "not done"), and one tool-less summary turn at the step cap finishes a task whose work is done. Reviewer r85/r86: gate both (fake engine) right after accepting b82's commit; builder next; THEN the live end-to-end gate.** The hand's LIVE session and integration D-C12 wait for `P54`. No run-4 until P54 is built.**
- **`24CODE-P51` (prover pass 19, HIGH: `data: null` passes the D-19 presence check and truncates the file) is covered by `D-C10` as written — a JSON `null` value is ABSENT for the purpose of the presence check (operator's hand, 2026-10-14 22:30). Reviewer: G-CODEax gains the `null` subtest (refused, bytes unchanged, nothing applied) and its mutant (treat null as present → RED); builder: the raw-JSON probe treats `null`, and any non-string value, as missing. Before run-3, together with `D-C11` items (2) and (3) — those two are still ungated/unbuilt and run-3 needs them (driver close/supersedes/status+detail → G-CEVAL-g; multi-layer-manifest provisioning digest). Order for the next rounds: D-C11 (2)+(3), then P51, then the hand halts, re-sweeps and starts run-3. **Hand note 2026-10-15 02:06: `P51` SLIPPED past arc 6 — r72 spent its round on G-CEVAL-g's acceptance mutant and b71 had nothing gated; the first reviewer round of the relaunched loop gates the `data: null` subtest + mutant on `G-CODEax` and its builder builds it. Run-3 proceeds without waiting: the hazard is silent truncation on a model-emitted `data: null`, which in a bake-off task is a scored failure, not a crash, and run-3 is diagnostic; the LIVE session and integration D-C12 wait for `P51` to be built and swept.**
- **`Q-CODE-EVAL` run-2 ENDED 2026-10-14 19:41 and is VOID (`24CODE-P50`): every live task 503s at HEAD — `wrapCodeToolsForCheckID` drops the D-17 schemas and the Code-bound provider refuses to construct. Freeze on `eval/**` LIFTED. `24CODE-P50`/`D-C11` is the tree's FIRST obligation:** reviewer gates G-CODEay (the real `/v1/code/task` path carries all five tool schemas to the endpoint), G-CEVAL-g (driver closes the session after every task; rows carry `status`/`detail`) and a multi-layer-manifest provisioning fixture; builder builds all three per `DECISIONS-LOG.md` `D-C11`; prover falsifies. `24CODE-P49` (five rotted mutants) stays the reviewer's in the same rounds. `24CODE-P48` prover falsification and `D-18` follow. No lane runs a real-model bake-off; run-3 is the hand's after the re-sweep.
- **`24CODE-P49` (filed 2026-10-14 19:39): five `gates/code` mutants are rotted anchors after today's rewrites — `g-codea-token-leak`, `g-codeae-zeroize-skips-close`, `g-codeag-zeroize-skips-wait`, `g-codeak-drop-max-tokens`, `g-codes-zeroize-half-dropped`.** Reviewer re-anchors (same mutation intent), verifies each RED, `--verify-applies gates/code` clean. Every reviewer round that follows a product commit ends with `--verify-applies gates/code` — this is the `24CODE-P29` rule, now broken twice.
- **`D-C10` RULED 2026-10-14 17:52 (operator's hand) — `24CODE-P48` (HIGH, `edit` without `data` empties the file) is the tree's FIRST obligation, one arc: reviewer gates G-CODEaw (frozen nested `ops[]` schema) + G-CODEax (absent `data` key on create/modify → tool error, bytes unchanged, nothing applied; explicit "" truncates), builder builds per `DECISIONS-LOG.md` `D-C10`.** The hand halts after that arc, re-sweeps and starts run-2; the prover falsifies on its next pass. `D-18` (`D-C8`) is built AFTER — note builder b65 (17:02) produced nothing ("I don't see a specific task"), so D-18 is still gated-RED and unbuilt. Still no lane runs a real-model bake-off.
- **`D-C9` RULED 2026-10-14 15:20 (operator's hand) — `24CODE-P47` (HIGH) is the tree's FIRST obligation, ahead of run-2 and the LIVE session:** reviewer gates G-CODEat (real per-tool schemas with `required`, frozen table in CONTRACT), G-CODEau (tool-handler error → `role: tool` result, loop continues), G-CODEav (`confine(root, "")` refused); builder builds per `DECISIONS-LOG.md` `D-C9`; prover falsifies. `D-C8` (`24CODE-P41`) comes AFTER it. Still no lane runs a real-model bake-off.
- **`D-C8` RULED 2026-10-14 15:20 (operator's hand) — `24CODE-P41` (MED): narrow `actMu` to the code-mirror half and add the `zeroizing` refusal flag on `openWorkspace` (D-17); gates G-CODEar/as.** Reviewer then builder, in the loop's next rounds; it does NOT precede run-2, the LIVE session or integration.
- **`D-C7` RULED 2026-10-14 12:53 (operator's hand) — `24CODE-P46` (HIGH: the real `Turn` never returns a tool call; live `code` sessions end after one turn) joins `24CODE-P44` as the obligations ahead of run-2:** reviewer gates G-CODEap/aq (scripted endpoint: Code-bound request carries native `tools` and no `response_format`; a `tool_calls` answer becomes a `ToolCall` step and the tool message goes back), builder builds the Code-bound Turn per `DECISIONS-LOG.md` `D-C7`, prover falsifies. `D-C5`/`D-C6`/`D-C7` are all in `DECISIONS-LOG.md` now (`24CODE-P45` closed). Still no lane runs a real-model bake-off.
- **`D-C6` RULED 2026-10-14 12:08 (operator's hand) — `24CODE-P44` is now the tree's FIRST obligation, ahead of run-2:** reviewer gates the shape (G-CODEan: `num_ctx` + `reasoning_effort` present, non-default, identical across calls; G-CODEao: the re-derived `maxTurnTokens` ≥ 8192 recorded), builder derives and records D-15 in docs/07 (`reasoning_effort` `"high"`; `num_ctx` measured, default 32768; `maxTurnTokens` re-derived, default 16384), prover falsifies. `D-C5` is landed in `DECISIONS-LOG.md` (`24CODE-P42` closed). Still no lane runs a real-model bake-off; run-2 is the hand's after the re-sweep.
- **`Q-CODE-EVAL` run-1 ABORTED 2026-10-14 09:23 by the operator's hand (freeze on `eval/**` LIFTED).** Its second entrant held the inference slot for ~100 minutes on one unbounded turn after the driver had already timed it out (`24CODE-P40`, HIGH, ruling D-14 inside the row). `24CODE-P40` is now the FIRST obligation in this tree, ahead of everything else: reviewer gates G-CODEak/al/am and G-CEVAL-f; builder lands `max_tokens`/`maxTurnTokens` in `services/inference/ollama.go`, the `finish_reason:length` → Turn-error rule, the driver's reset-after-timeout, docs/07 D-14 and the `TODO-CODE-EVAL.md` amendment; prover falsifies. NO lane starts a real-model bake-off run — run-2 is the hand's, after a green re-sweep. `ops/CODE-EVAL-evidence/run-1.txt` and `run-1-ABORTED.md` are the verbatim record of the defect and are not edited.
- **`24CODE-P39` (filed 2026-10-14 07:02) is the reviewer's next obligation in this tree:** `GCODEai_e` must pin its close/switch ordering so `g-codeai-openworkspace-identity-before-actmu` is RED 5/5 consecutive `--apply` trials, recorded trial-by-trial in `gates/code/CONTRACT.md`; a mutant that is RED on some runs and VACUOUS on others is deleted, not kept. The hand re-sweeps after.
- **`Q-CODE-EVAL` is OPEN (operator's hand, 2026-10-13 15:30) and is this tree's gated work now.** `Q-L3.9`
  was closed by the reviewer in r39; `Q-L5.8`'s wire half is gated and built, and what is left of it is the
  operator's LIVE read, which no lane waits for. Reviewer: `TODO-CODE-EVAL.md` — the contract, the four
  gates and the task set, RED first. Builder: the same file, after the gates; `TODO-L5.8.md` only in a
  round with no gated work. No lane starts the bake-off run.
- **`ops/conductor/STOP` is the operator's hand's, and it is read by the driver between arcs, not by you.**
  If it appears while your session is running, finish your work as you would have: it means only that no
  new arc starts after you. Do not cut a pass short for it, do not remove it, do not commit it. (Prover
  pass ten ended early on seeing it, 2026-10-13.) **Prover, pass eleven:** `24CODE-P28`'s fix — ending a
  session waits for the jail (`81c5ac535`, `G-CODEag`) — and `24CODE-P27`'s (`4c34cee43`, `G-CODEaf`) have
  had no completed pass. They come first, before the bake-off instrument.
- **The queue in this tree is exactly `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`** (`BUILD-QUEUE.md`, TREE SCOPE).
  Every other queued unit, every existing `OPEN-FINDINGS.md` row, and L3.8 with its half-built
  `gates/L3.8/` belong to the main tree. Do not gate, build, prove, fix or "finish" any of them here, even
  if red, even if HIGH. If this tree's queue is blocked or empty, write the one-line report and stop; do
  not go looking for main-tree work. The prover falsifies L3.9 / L5.8 work only; the auditor audits the
  commits on `surface/code` since the branch point `ce5a91aab` only.
- **Reports from before this tree existed are history.** When a prompt says "the newest report", it means
  the newest one named per the next bullet. If there is none, this tree is at its beginning: the reviewer
  starts `gates/L3.9/` from the spec.
- **Names, so the eventual merge is mechanical.** Reports: `REVIEW-CODE-r<n>.md`, `REPORT-CODE-b<n>.md`,
  `AUDIT-FINDINGS-<date>-CODE-<unit>.md`, `AUDIT-CONFORM-<date>-CODE.md`, `TODO-L3.9.md`, `TODO-L5.8.md`,
  numbered from 1. Decisions: `### D-C<n>` (D-C1, D-C2, …), never the main series' next number. New
  finding ids: `24CODE-P<n>`. Gates: `gates/L3.9/` and `gates/L5.8/`, plus the two amendments the queue
  entry names. In the shared ledgers (`OPEN-FINDINGS.md`, `DECISIONS-PENDING.md`, `DECISIONS-LOG.md`,
  `AWAITING-OPERATOR.md`) only APPEND this tree's own entries; never edit, re-order or re-status a
  main-tree entry.
- **Additive code.** New files and packages wherever possible (`services/codeagent/`, `cmd/scd/code*.go`,
  `superConductor/Code*.swift`). Touch a shared file (`cmd/scd/main.go` wiring, `Shell.swift`'s rail,
  `api/wire`, the Xcode project) by the smallest possible hunk. Do not refactor, rename or reformat
  anything the main tree also edits.
- **One machine, two loops.** The main tree's live gates use the same Ollama and the same GPU. Run
  deterministic gates freely. Run a LIVE model gate only when a unit's acceptance needs it, once, never in
  a sweep or a retry loop. Never touch `/Applications/superConductor.app`, `~/.superconductor`, the running
  appliance or its launchd agents. Every `xcodebuild` passes `-derivedDataPath "$PWD/build/dd"`, so this
  tree's app can never be the one a deploy window finds.
- **The code model is `gpt-oss:20b`** (resident; operator word 2026-10-11) for this tree's LIVE gates and
  dev loadout. Any other code model is the operator's pull, licence sighting and MBOM word. The evidence is
  `docs/reviews/2026-10-11-code-model-lineage-review.md`; a lane that wants a challenger files a `D-C` item
  and continues on gpt-oss:20b. `gemma4:31b-it-qat` is resident for `Q-CODE-EVAL` ONLY (operator word on the
  review, same day): a bake-off entrant, never a served model, never a LIVE gate's model.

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

**HISTORICAL (surface/code, merged 2026-10-15 — this paragraph no longer applies to any live tree): IN THE `surface/code` TREE THE PINS IN THIS SECTION DO NOT APPLY (operator word, 2026-10-11).** The pin
here is §0's: `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`, in the order `docs/design/L3.9-L5.8-code-surface.md`
gives under "Units and order in this tree". The L3.8 pin and the suspended shell pin below are the MAIN
tree's, kept only so this file merges cleanly. The severity rule at the end of this section selects among
this tree's own work and nothing else.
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
