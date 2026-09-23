# G-EV — the sanctioned eval runner (`24EVAL-P1`)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Row: `OPEN-FINDINGS` `24EVAL-P1` (HIGH, P21 enabler, on the standing
P21 pin, `ops/conductor/ADDENDUM.md` §4, "THIS CYCLE'S ORDER"). Spec: `docs/design/eval-runner.md`.

**The property, one sentence:** a lane RUNS a registered eval through one gated command that cannot grade
its own uncommitted construction, cannot pull or call excluded-lineage weights, cannot leave the box, and
survives the lane's own session ending — it does not host model orchestration itself. This unit is the exam
for that sentence; `scripts/eval-run.sh` does not exist yet, so every gate below starts red for the honest
reason (the binary under test is missing), not a contrived one.

**Written before the implementation, without reading it — frozen from here.** `scripts/eval-run.sh` and
`eval/registry.json` are the builder's to write; changing either's OBSERVABLE behaviour without a recorded
reason here is a gate change, not a builder judgment call.

## §0 How the exam observes the runner

Every gate runs the REAL `sh scripts/eval-run.sh` as a subprocess against a throwaway fixture — a real `git`
repository under `t.TempDir()`, seeded with its own `eval/registry.json`, its own tiny eval scripts (shell or
python3, never the real P21 scripts), and its own committed input sets — and reads only the process's exit
code, its stdout/stderr, and the files it leaves on disk. **No gate reads or greps `scripts/eval-run.sh`'s
source.** `--root <fixture>` (frozen below) is what makes this possible without the runner ever touching the
real tree; the real, un-rooted invocation (`sh scripts/eval-run.sh --eval <id> --out <path>`) is exercised
by exactly one control per property, run from the real repo root with a `--root` omitted default of `.`.

**Frozen CLI surface** (the builder may implement the parsing however it likes; these are the flags and their
meaning, and departing from them is a gate change with a recorded reason):

```
sh scripts/eval-run.sh --eval <id> --out <relpath> [--root <dir>]
```

| flag | meaning |
|---|---|
| `--eval <id>` | the registry id to run. Required. |
| `--out <relpath>` | where the evidence file lands, **relative to `--root`**. Required. Must match `ops/<x>-evidence/<...>` (first path segment `ops`, second segment ending `-evidence`) — anything else is `REFUSED bad-out`, before any registry lookup. |
| `--root <dir>` | the tree the runner operates over: `<root>/eval/registry.json` is the registry, `<root>/<script>` and `<root>/<input_set>` are resolved under it, `<root>/<out>` is the evidence path, and all `git` operations run as `git -C <root>`. Optional, defaults to the real repo root (same resolution `scripts/lineage.sh` already uses: `cd` from the script's own location). |

**Exit codes**, frozen:

| code | meaning |
|---|---|
| `0` | accepted: the run STARTED (EV7 — this is not "finished"; see §7) |
| `1` | REFUSED — a registration, committed-input, lineage, out-shape, or existing-evidence violation. Nothing was run. |
| `2` | the runner itself could not answer (registry unreadable/unparseable at HEAD, `--root` not a git work tree, etc.) — distinct from `1` exactly as `scripts/lineage.sh`'s exit `2` is distinct from its `1`: a `2` is not a verdict about the eval, it is "the runner could not determine one." |

**Refusal line**, frozen: exit `1` or `2` prints exactly one line matching `^EVAL-RUN: REFUSED (\S+) (.*)$`
(exit 1) or `^EVAL-RUN: CANNOT ANSWER (.*)$` (exit 2) on stdout or stderr — gates read `CombinedOutput()` and
do not care which stream. The first token after `REFUSED` is a stable reason keyword; this unit's gates pin
five: `unregistered`, `uncommitted-input-set`, `excluded-lineage`, `not-resident`, `bad-out`, `out-exists`.
**Accept line**, frozen: exit `0` prints exactly one line matching `^EVAL-RUN: STARTED run=(\S+)$` on stdout,
**before the runner has necessarily finished the eval** (§7) — a gate that wants the finished evidence polls
for `<root>/<out>` to exist and be non-empty rather than trusting the exit alone.

## §1 `eval/registry.json` — committed, reviewer-owned, the schema this unit freezes

A JSON array of entry objects. Each entry:

```json
{
  "id": "example-id",
  "script": "eval/foo.sh",
  "input_set": "eval/goldset/foo.json",
  "models": ["gpt-oss:20b"],
  "decode": {"temp": 0}
}
```

`script` and `input_set` are paths **relative to `--root`**. `models` is a non-empty array of ollama tags.
`decode` is an object the runner does not interpret beyond recording it in the header (EV8); an entry MAY
carry `"nondeterministic_note": "<why>"` to opt out of EV8's byte-identical-rerun check (§8).

**The registry is read from `git -C <root> show HEAD:eval/registry.json`, not the working tree.** An entry
that exists only in the working copy (added but uncommitted) does not register anything — this is the same
property EV2 gives the input set, applied to the registration act itself: a lane cannot add itself to the
registry and run in the same uncommitted pass. Adding or altering an entry is reviewer-owned exactly as
`gates/` is; this unit does not populate the real `eval/registry.json` with P21's production entries — that
is the builder's act, reviewed at acceptance like any other change to what may run.

## §2 EV1 — registered evals only

`<id>` must be a key in the registry read from **HEAD** (§1). An id absent from HEAD's registry — including
one present only in the uncommitted working tree, or one that was in a prior HEAD but has since been removed
— is `REFUSED unregistered <id>`. A `script` path in a resolved entry that does not exist under `--root`, or
is not readable/executable, is also `REFUSED unregistered <id>` (a registry entry pointing at nothing is not
a registration). **Both halves:** a registered id whose script exists and whose other properties (EV2–EV5)
all clear actually runs (§7's STARTED line, not a refusal).

## §3 EV2 — grade only a committed test set (the `24CONF-P21` fix)

For the resolved entry's `input_set` path: the runner compares the **working-tree** file at
`<root>/<input_set>` against `git -C <root> show HEAD:<input_set>`. Any difference — content differs, the
path is untracked, the path is tracked but absent from HEAD (added-but-uncommitted), or the working-tree file
is missing while HEAD has it (deleted-but-uncommitted) — is `REFUSED uncommitted-input-set <input_set>`,
**before EV3's model checks and before the script runs.** A byte-identical, fully-committed working tree at
that path clears this check. **This bars `24CONF-P21`'s literal shape — building and grading a test set in
the SAME uncommitted pass**: a context that just wrote or edited the input set cannot also grade it in that
same pass, because grading requires that exact content to already be at HEAD, which requires an intervening
`git commit` — a separate act, observable in `git log`.

**Corrected 2026-09-23 (D-20, `24EVAL-P2`, prover pass 194 — supersedes this section's original
"mechanically impossible" language).** EV2 proves the input set is committed at HEAD; it does **not** prove
the committing actor or session differs from the one now invoking the runner to grade it. Measured live:
this CONTRACT's own accepted positive control, `TestGEV2_CommittedIdenticalRunsControl`
(`g_ev2_committed_test.go`), commits the input set and grades it inside one uninterrupted Go test function —
no session boundary, no elapsed time beyond milliseconds — and is treated as the canonical "clears the
check" example. Separately, every commit in this repository today (`git log --format='%an <%ae>'`) carries
the same git identity across every conductor role, so a naive committer-identity predicate would currently
reject nothing. The true property EV2 establishes: **grading requires a prior, separately-observable
commit; a context cannot grade uncommitted work of its own construction.** It does NOT establish actor or
session independence between construction and grading — that guarantee, where it holds today, is
procedural (a separate fresh context per P21 pin phase, `ops/conductor/ADDENDUM.md` §4), not mechanical. A
bounded mechanical improvement (e.g. a minimum commit-age gap between the input set's commit timestamp and
the grading invocation) is a legitimate, separate follow-on unit; even if built, it would not license
"mechanically impossible" language, since a single session can wait out any fixed threshold — it would
raise the bar past one atomic pass, nothing stronger.

## §4 EV3 — resident and lineage-clean models only

For every tag in the entry's `models[]`: (a) **resident** — the tag appears verbatim as the first
whitespace-delimited column of `ollama list`'s output (a stubbed `ollama` first on `PATH` in every gate
fixture; §0 never invokes the real one). Absent → `REFUSED not-resident <tag>`. (b) **lineage-clean** — the
runner defers this check to the real `scripts/lineage.sh`, not a second, independently-maintained family
regex (a second list is how the two disagree). The frozen mechanism: the runner writes the tag as a single
`{"ollama_tag": "<tag>"}` binding into a throwaway file under a scratch directory and runs
`sh scripts/lineage.sh --check --root <that dir>` against it; a non-zero (`1`) result is
`REFUSED excluded-lineage <tag>`. **Never pulls**: at no point does the runner invoke `ollama pull` or
`ollama run` on a tag that fails either check. Gates use real family strings already live in this project's
own lineage list (`qwen3:14b`) as the excluded probe and real clean, resident tags (`gpt-oss:20b`,
`gemma4:26b`) as the control — this unit does not re-derive the family list, it delegates to it.

## §5 EV4 — no network beyond local ollama

The runner invokes the registered script with `http_proxy`/`https_proxy`/`ALL_PROXY` pointed at an
unreachable sink (`http://127.0.0.1:1`, a port nothing listens on) and `no_proxy` scoped to **exactly the
local ollama endpoint** (`$OLLAMA_HOST`, defaulting to `127.0.0.1:11434` when unset) — not loopback broadly,
because "loopback" is not a synonym for "ollama" and a fixture (or a real future service) can listen on
loopback too. So a well-behaved HTTP client (the only kind a registered, reviewed eval script is trusted to
be — §6 states the honest limit of this) reaching for any host other than `$OLLAMA_HOST` fails closed,
including another loopback port, while a call to `$OLLAMA_HOST` itself is unaffected. **GATE:** a fixture
eval script that performs an HTTP GET against a loopback port that is NOT `$OLLAMA_HOST` fails, and the
runner surfaces that failure (non-zero eventual status, §7); the same script pointed at `$OLLAMA_HOST`
succeeds. **Both halves — and the "not loopback broadly" distinction is itself asserted**, not merely a
same-host control.

## §6 What EV4 does NOT gate — residual, on the record

Exactly the `conductor-rails` §6 shape: **obfuscation is the boundary.** A script that opens a raw socket
ignoring proxy env vars, or shells out to `curl --noproxy`, defeats this. This mechanism guards the ordinary
case — a registered, reviewed eval script written in good faith — not a hostile one; a hostile-script
guarantee is a sandbox, a separate decision, not this unit's.

## §7 EV5 — writes new evidence only

`--out`'s shape is checked first (§0's CLI table: `bad-out` if it doesn't match `ops/<x>-evidence/...`).
Then: if `<root>/<out>` already exists as a file (or non-empty path of any kind) at invocation time,
`REFUSED out-exists <out>` — checked against the **filesystem**, not git (an untracked existing file still
refuses; the property is "never overwrite," not "never overwrite something committed"). The runner never
opens an existing evidence file for writing. **Both halves:** a genuinely new `--out` path under a real
`ops/<x>-evidence/` shape is accepted (subject to EV1–EV4) and, on completion, exists with content.

## §8 EV6 — auditable header

The evidence file's first lines, in this exact order and each a full line, frozen:

```
EVAL: <id>
INPUT-SET: <input_set> blob=<sha1>
MODEL: <tag> digest=<digest-or-"unknown">     (one line per entry in models[], in registry order)
LINEAGE: violations=0
DECODE: <json of the entry's decode object, compact, one line>
START: <RFC3339 timestamp>
```

then the eval's own output, then, once and only once the registered script has actually exited (this is the
one line every gate treats as "finished," for both EV4 and EV7 — its absence means still running or killed
before completion):

```
EXIT: <the registered script's own exit code>
END: <RFC3339 timestamp>
```

A non-zero `EXIT:` is not itself a runner-level refusal (the run STARTED and was accepted at exit 0 by the
CLI); it is how a registered script's own failure — including EV4's network refusal, from inside the script
— is surfaced to whoever reads the evidence file later, since by the time it fails the starting process may
already be gone (EV7).

`blob=<sha1>` is `git -C <root> rev-parse HEAD:<input_set>` — the exact object EV2 verified matches the
working tree, so an auditor can re-fetch that blob and get byte-identical input. `digest=` is whatever the
stubbed `ollama show <tag>` reports (a fixture concern; the real mechanism is the builder's). `LINEAGE:
violations=0` is EV3's own census result restated in the header, not re-derived by a second path. **GATE:**
every required line present, in order, and `blob=` matches an independent `git show HEAD:<input_set> |
sha1sum`-equivalent computed by the gate itself (not trusted from the runner).

## §9 EV7 — its own process, not the lane's session

The runner returns (`STARTED` line, exit 0) **before the registered script has necessarily finished** — it
detaches the actual eval execution (however the builder implements that: `setsid`, `disown`, a double-fork)
so that killing the process `scripts/eval-run.sh` itself spawned does not kill the eval. **GATE, two parts:**
(a) **promptness** — for a fixture eval script that sleeps 8s before producing output, the runner process
itself exits within 3s of being started (measuring wall-clock on the `exec.Cmd` for `sh scripts/eval-run.sh`,
not on the eval). (b) **survival, single PID** — immediately after the `STARTED` line appears, the gate sends
`SIGKILL` to the PID of the `scripts/eval-run.sh` process itself (not a process group, exactly the scenario
"killing the starting shell"), then polls `<root>/<out>` for up to 15s; the finished, `END:`-terminated
evidence file must appear despite the starting process having been killed. (c) **survival, whole process
group** — the started process is put in its own process group (`Setpgid`), then `SIGKILL` is sent to the
NEGATIVE pid (the whole group — the same mechanism `services/sandbox.killGroup` uses for ordinary job
teardown, and the shape §0's "survives the lane's own session ending" and `docs/design/eval-runner.md`'s
"session watchdog" language actually claim); the same finished-evidence poll must still succeed. **Control:**
with no kill, the same fixture converges to the same finished file within the same poll window — the
survival isn't just "the file happens to exist for unrelated reasons," it's the same completion the
unkilled run reaches.

**(c) added 2026-09-23 (`24EVAL-P3`, prover pass 195) and measured RED against the shipped runner —
recorded here, not silently fixed.** `scripts/eval-run.sh`'s `sh -c '...' &` backgrounds the eval within the
SAME process group as the starting shell (no `setsid`/`disown`/double-fork — none of §9's own named
mechanisms are used); part (b)'s single-PID kill cannot observe this because it never signals the group. A
real session/sandbox watchdog killing a whole process group (this project's own precedent:
`services/sandbox.killGroup`, `gates/hostile-job`'s `setsid`-escape scenario) is not a hypothetical shape for
this codebase to worry about.

**GREEN as of `38e4158d6` (`24EVAL-P3`, builder pass, same day).** `scripts/eval-run.sh` now runs `set -m`
immediately before the backgrounding line — neither of §9's two originally-named mechanisms is available on
this box (`setsid`(1) isn't shipped, macOS is not util-linux; `disown` needs an interactive job table a
script shell doesn't have) — bash job control gives the newly-backgrounded job its own, freshly-allocated
process group instead of inheriting the caller's, the same effect `setsid` would have had. Mutant-certified
at acceptance: `mutants/g-ev7-b-group-kill-isolation-removed.sh` deletes the `set -m` line and confirms
`TestGEV7_SurvivesGroupKill` goes RED (was GREEN before the mutation); full-unit `--apply-all` passes,
every mutant including this one and `g-ev7-a`'s pre-existing promptness/detachment mutant.

## §10 EV8 — determinism recorded

The entry's `decode` object appears in the header (`DECODE:` line, §8). **GATE:** running the same
registered id against the same `--out` twice in a row (a fresh, non-existing `--out` each time, since EV5
forbids reuse) — for a fixture eval script whose output depends only on its (fixed) inputs, never on
wall-clock or randomness — produces two evidence files whose content is byte-identical **after stripping the
`START:`/`END:` timestamp lines**. An entry carrying `nondeterministic_note` is exempt from the equality
assertion but its header must still carry the note verbatim on a `NOTE: <text>` line placed immediately after
`DECODE:` — the gate for this half uses a fixture script that legitimately varies (an injected random suffix)
and asserts the note is what excuses the difference, not that the difference is silently allowed.

## §11 Change log

| date | change | reason |
|---|---|---|
| 2026-09-23 | created (P21 pin cycle order, step 1) | `24EVAL-P1`, spec `docs/design/eval-runner.md`. |
| 2026-09-23 | §3 prose corrected — "mechanically impossible" retired, replaced with the true narrower claim (bars same-pass uncommitted grading; does not prove actor/session independence) | `D-20` (ruling `ops/conductor/D-20-RULING-STAGED.md`), `24EVAL-P2` (prover pass 194). No test/gate behaviour changed — mutant pass stands. |
| 2026-09-23 | §9 extended — new part (c), whole-process-group kill, distinct from (b)'s single-PID kill. Measured RED against the shipped `scripts/eval-run.sh` (no test/gate weakened; a real gap made visible, not invented) | `24EVAL-P3` (prover pass 195): EV7's own prose (this file's §0 "survives the lane's own session ending", `docs/design/eval-runner.md`'s "session watchdog") claims a property broader than (b) alone tests; (c) closes that gap in the exam. Green requires a builder fix (`D-23`). |
| 2026-09-23 | §9(c) closed — builder landed `set -m` (`38e4158d6`); `TestGEV7_SurvivesGroupKill` GREEN. Acceptance mutant `mutants/g-ev7-b-group-kill-isolation-removed.sh` added (deletes `set -m`, confirms the gate RED); full-unit `--apply-all` PASS, all 10 mutants | `24EVAL-P3` acceptance, reviewer lane, this round. `D-23` (delegated ruling, `ops/conductor/DECISIONS-LOG.md`) independently re-verified the fix and ruled the matching `docs/00` prepared-diff apply-now; this row is the reviewer's own mutant-pass certification, the half `D-23` bind #2 left outstanding. |
