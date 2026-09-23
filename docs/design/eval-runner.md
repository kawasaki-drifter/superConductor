# scripts/eval-run.sh — the sanctioned eval runner (tooling + gate)

Filed 2026-09-22 at the operator's word ("spec and queue that eval-runner"). P21 is eval-heavy and keeps
stalling: a lane tried to run the 120-control instrument inline and hit the sandbox wall (HOLE-1), and a
separate context built AND graded a test set in one pass (`24CONF-P21`, HIGH — the self-verification
breach). Both are the SAME missing thing: a blessed way to RUN a registered eval that a lane invokes but
does not host, and that structurally forbids grading your own uncommitted construction.

## It does not loosen the sandbox — it narrows eval-running into one auditable path

Lanes ALREADY have `sh scripts/*`, `python3 *`, `ollama run *`. So this needs NO settings change. Its whole
value is constraint: instead of a lane improvising model-orchestration (where it self-grades, hits walls,
or could run an excluded model), it calls ONE gated command that enforces every rule mechanically.

    sh scripts/eval-run.sh --eval <registered-id> --out <ops/*-evidence/new-file>

## Properties to gate (EV1–EV8)

- **EV1 — REGISTERED evals only.** `<id>` must resolve in a committed `eval/registry.json` that names the
  eval script, its FROZEN input-set path, and the allowed model tags. An unregistered id is refused. The
  runner runs no arbitrary code — only a registered, reviewed eval script. GATE: unregistered id refused.
- **EV2 — GRADE ONLY A COMMITTED TEST SET (the `24CONF-P21` fix).** The runner refuses to grade against an
  input set that differs from its committed (HEAD) version — a working-tree-modified or untracked test set
  is REFUSED. So a context cannot build a test set and grade it in the SAME UNCOMMITTED pass; an
  intervening `git commit` — a separate, `git log`-observable act — is required before grading can touch
  it. GATE: a modified/untracked input set is refused; the committed one runs. **Corrected 2026-09-23
  (D-20, `24EVAL-P2`, prover pass 194):** this bars the *uncommitted* single-pass shape `24CONF-P21` found.
  It does **not** prove the committing actor or session differs from the one now grading — measured live:
  the accepted positive control (`TestGEV2_CommittedIdenticalRunsControl`) commits and grades inside one
  uninterrupted test function, and every commit in this repo today shares one git identity, so a naive
  committer-identity check would currently reject nothing. "Mechanically impossible" is retired language;
  actor/session independence is enforced procedurally today (a separate context per phase, ADDENDUM §4),
  not by EV2 itself. A bounded mechanical improvement (a minimum commit-age gap) is a separate, optional,
  honestly-scoped follow-on unit — it would not restore "mechanically impossible" either, since a session
  can wait out any fixed threshold.
- **EV3 — RESIDENT + LINEAGE-CLEAN models only.** Every model the eval will call is checked resident
  (`ollama list`) AND clean (`scripts/lineage.sh` against the roster). An excluded-lineage model (olmo,
  qwen, …) or a non-resident one is REFUSED — the runner never pulls. GATE: an excluded/absent model tag
  is refused; a resident clean one runs. (Note: this is why P21's qwen-baseline comparisons cannot run
  here — correct; that baseline is disqualified.)
- **EV4 — NO NETWORK beyond local ollama.** The runner makes no call off the box except to the local
  ollama endpoint. GATE: a registered eval that attempts any other host is refused/fails closed.
- **EV5 — WRITES NEW EVIDENCE ONLY.** Output is a NEW file under `ops/*-evidence/`; the runner never edits
  an existing frozen-evidence file (the guard-paths rail still holds; this is belt-and-braces). GATE: an
  --out that names an existing file is refused.
- **EV6 — AUDITABLE HEADER.** Every evidence file the runner writes begins with: eval id, each model tag +
  its resident digest, the input-set path + its committed blob hash, the roster lineage-census result,
  start/end timestamps. An auditor can reconstruct exactly what produced the numbers. GATE: header present
  and its hashes match the committed inputs.
- **EV7 — OWN PROCESS, not the lane's session.** The runner detaches (writes progress to a status file);
  a lane STARTS it and a later lane READS the finished evidence, so a multi-hour eval is not bounded by one
  session's watchdog (the likely HOLE-1 cause). GATE: the runner returns promptly with a run id; the
  evidence file appears when done; killing the starting shell does not kill the run. **Corrected 2026-09-23
  (`24EVAL-P3`, prover pass 195):** as shipped, this is true only for a kill of the single starting PID —
  measured live, `sh -c '...' &` backgrounds the eval in the SAME process group as the starting shell (none
  of the named mechanisms below are actually used), so a kill of the WHOLE process group — the shape a real
  session/sandbox watchdog is plausible to use, and this codebase's own `services/sandbox.killGroup`
  precedent for job teardown — still takes the eval down with it. "Not bounded by one session's watchdog" is
  the claim this bullet makes; only the narrower "survives a single-PID kill of the starting shell" is
  gated and true today. `gates/eval-runner/CONTRACT.md` §9(c) is the new, RED gate for the group-kill case;
  it stays red until the builder lands one of `gates/eval-runner/CONTRACT.md` §9's own named mechanisms
  (`setsid`, `disown`, a double-fork).
- **EV8 — DETERMINISM recorded.** Fixed decode params (temp 0 where the eval allows); the header records
  them; the same registered eval on the same inputs + digests yields the same verdicts. GATE: two runs
  agree, or the header explains the documented non-determinism (e.g. a thinking-mode model) and the eval
  accounts for it (as the gemma4 spot-check already learned).

## Registry (`eval/registry.json`) — committed, reviewer-owned

Each entry: `{ id, script, input_set, models[], decode }`. Adding/altering an entry is a reviewer gate
change (it defines what may run). The first entries are P21's: the 120-control instrument and the 100-pair
human-spot-check re-grade, each pointing at their now-frozen input sets.

## What this unblocks immediately (P21, this pin)

1. **Re-derive the compromised `D-18` chain cleanly:** the impersonated ruling is quarantined; a fresh
   adjudicator re-rules `D-18` (done, `476768209`), and anything downstream is re-derived by fresh
   contexts. The spot-check that was built-and-graded in one pass is RE-GRADED by the runner (EV2) against
   the now-committed test set — a different context, mechanically enforced.
2. **Run the 120-control instrument via the runner** on the clean gpt-oss+gemma4 roster (EV3), clearing
   Phase-1 leg (a) that HOLE-1 stalled on.
3. Then Phase 2 (train the distilled student verifier) has clean, separately-graded labels to build on.

## Acceptance
Reviewer gates EV1–EV8 RED with recorded mutants (EV2 is the one that matters — the breach must be
mechanically impossible); builder greens; mutant pass accepts. Then the runner is used to re-grade the
spot-check and run the 120-control instrument, and P21 proceeds on evidence no single context both made
and marked.
