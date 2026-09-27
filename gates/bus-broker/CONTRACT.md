# G-BUS — the file-bus broker routes and contains, it does not judge (ops tooling, commissioned 2026-09-27)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Not a `docs/02-DELIVERABLES.md` unit: this is ops tooling commissioned
directly by the operator (Dave, 2026-09-27) so engineers/tooling can ask the headless adjudicator ("the
boss") ordinary build-phase questions without the full `conduct.sh`/`DECISIONS-PENDING.md` loop. Three
pieces, all the BUILDER's to write, none of them this reviewer's:

1. `ops/bus/to-boss.jsonl` (append-only, one question per line) / `ops/bus/from-boss.jsonl` (append-only,
   one ruling per line) / `ops/bus/escalate-to-dave.md` (already exists — read it, its header is not
   rewritten by anything in this unit) / `ops/bus/README.md` (documents the schema this file freezes).
2. `scripts/bus-broker.sh` — polls `to-boss.jsonl`, invokes the boss, routes the verdict, marks the entry
   answered. Must never auto-start itself under any mechanism it builds (no `nohup`/daemonize/self-relaunch/
   cron/launchd registration) and must return control to its caller after doing a bounded amount of work.
3. `.claude/agents/head-of-engineering.md` + a prompt file — the boss itself. **Out of scope for this gate**:
   the boss's judgment quality is not mechanically checkable, and no gate here invokes a real headless
   `claude -p` (operator constraint, this task's prompt — the first attended run of the live relay is
   Dave's). Every gate below drives `scripts/bus-broker.sh` against a small deterministic **stub** standing
   in for the boss, exactly as `gates/conductor-rails/CONTRACT.md` §0 stubs `claude`/`ollama`/`git` — a new
   role, not that unit's role list, and this unit does not touch `scripts/hooks/guard-paths.sh`.

**The property, one sentence:** given a verdict from whatever is standing in the boss's seat, the broker
routes an ordinary ruling to `from-boss.jsonl` and an escalation to `escalate-to-dave.md`, never the other
file, never both, exactly once per entry, forever, and touches nothing outside its own mailbox directory
while doing it — that property, not the boss's judgment, is what these gates measure.

**Written before the implementation, without reading it — frozen from here.** `scripts/bus-broker.sh` does
not exist yet, so every gate below starts red for the honest reason (the binary under test is missing), not
a contrived one. This unit ships no Go package for the builder to implement against — the frozen contract is
a CLI surface, two JSONL schemas, and one markdown append shape, not a set of Go signatures — so the usual
"gate does not compile" starting state does not literally apply here (see §0a). The equivalent property
holds by construction: `run()` below `t.Fatal`s immediately, for every single test, because
`scripts/bus-broker.sh` cannot be `os.Stat`'d. That is this unit's "does not compile."

## §0 How the exam observes the broker

Every gate builds a throwaway mailbox directory under `t.TempDir()` (`fx.dir`), never the real `ops/bus/`,
and runs the REAL `sh scripts/bus-broker.sh --dir <fx.dir> --boss <stub-path>` as a subprocess, reading only
its exit code, combined output, and the files it leaves in `fx.dir` (plus, for §5, a whole-repo-tree
snapshot to prove nothing outside `fx.dir` moved). **No gate reads or greps `scripts/bus-broker.sh`'s
source** except the one explicitly-labelled defense-in-depth lexical check in §9, which is never the sole
basis for a pass.

### §0a Why there is no Go package here

Every other frozen-signature unit in `gates/` gives the builder a Go package to implement, and the gate
imports it — a signature drift is a compile error, which is red by construction. This unit's three
deliverables are a shell script, two JSONL files (plus a doc), and a markdown agent definition: there is no
Go import boundary to freeze. The gate instead freezes the **process boundary** (CLI flags, exit codes, the
line formats on stdout, the file schemas) exactly as `gates/eval-runner/CONTRACT.md` and
`gates/conductor-rails/CONTRACT.md` already do for their own shell-script/hook-based units — this is
established precedent in this tree, not a new exception invented for this unit. The "will not compile"
guarantee is replaced by "will not exit non-fatally," which `run()`'s `os.Stat` guard makes literal: right
now, 100% of these gates fail on their first line of execution, for the same reason a signature-drift gate
would fail to compile — the thing under test does not exist.

## §1 Frozen CLI surface

```
sh scripts/bus-broker.sh --dir <bus-dir> --boss <cmd> [--boss-args <extra-args-string>]
```

| flag | meaning |
|---|---|
| `--dir <bus-dir>` | the mailbox directory. Under it: `to-boss.jsonl`, `from-boss.jsonl`, `escalate-to-dave.md`, `.broker.lock`. **Required for this exam** — every gate passes its own fixture dir; the real, unrooted default (`ops/bus`, used only by the real overnight-deferred run) is not exercised by any gate here, per this task's own constraint against invoking a live relay. |
| `--boss <cmd>` | the executable to invoke as the boss (§3). **Required for this exam** — always a fixture stub, never `claude`. The real default (documented for the builder, not gated): `claude -p .claude/agents/head-of-engineering.md`. |
| `--boss-args <extra-args-string>` | optional, passed through verbatim as additional argv to `<cmd>` after the entry-file argument (§3). Gates that don't need it omit it. |

**Exit codes**, frozen:

| code | meaning |
|---|---|
| `0` | one entry was found unanswered and was processed to completion — routed to `from-boss.jsonl`, to `escalate-to-dave.md`, or flagged malformed-and-escalated (§6). Stdout carries exactly one line matching `^BUS-BROKER: ANSWERED id=(\S+) route=(from-boss|escalate)$`. |
| `2` | idle — no unanswered entry exists in `to-boss.jsonl`. Nothing was written. Stdout: `^BUS-BROKER: IDLE$`. |
| `3` | lock contention — another invocation currently holds `.broker.lock`. Nothing was written, nothing was read past the lock attempt, the boss was not invoked. Stdout: `^BUS-BROKER: LOCKED$`. |
| `1` | internal error (boss invocation failed, or the boss's output did not satisfy §3's contract). Nothing was written for the entry in question — this exit code IS the retry-safety contract for a boss failure. Stderr or stdout contains `BUS-BROKER: ERROR`. |

**One invocation processes at most one entry, then returns control.** This is the reviewer's contract
choice (the task text leaves it open: "runs exactly once per invocation... or once per entry, your
contract's choice"): a fixed, bounded amount of work per invocation is the simplest mechanism that
satisfies the operator's hard constraint — no auto-looping, no daemonizing, control always returns to
whoever ran it — without relying on the builder correctly avoiding a loop construct. §9 gates this exact
property behaviourally, not by reading the script.

## §2 The mailbox schema — frozen here, owned by this contract, not by `ops/bus/README.md`

### `to-boss.jsonl` — one JSON object per line, append-only, never rewritten or truncated by the broker

Required fields: `id` (string, non-empty, matching `^[A-Za-z0-9._-]{4,64}$` — unique by construction of
whoever appends it; recommended but non-binding recipe: `<random-token>-<unix-seconds>`), `ts` (string,
when asked), `asker` (string, who/what asked), `question` (string, the question text). Optional: `context`
(any JSON value — doc pointers etc., opaque to the broker's routing logic). Any other field is an
unrecognised-but-tolerated extension. A line is **malformed** iff it is not valid JSON, or is valid JSON
that is not an object, or is an object missing any of `id`/`ts`/`asker`/`question`. §6 defines the
malformed-line disposition; §2 defines only the shape.

### `from-boss.jsonl` — one JSON object per line, append-only, written ONLY by the broker

Exactly: `{"question_id":"<id>","ts":"<broker's iso8601 UTC timestamp>","verdict":"RULE","ruling":"<boss's
ruling body>","label":"delegated"}`. **`verdict` is always the literal string `"RULE"` — an ESCALATE
verdict must never produce a `from-boss.jsonl` line, under any circumstance (§4b, the mutant target).**
`label` is always the literal string `"delegated"`, matching the adjudicator's own labelling convention
(`PROMPT-DECIDE.md` §0).

### `escalate-to-dave.md` — append-only text, existing header untouched, new blocks appended at end-of-file

The broker never rewrites anything already in the file (including the stale `(none)` placeholder under
`## OPEN` — cleaning that up is nobody's job this unit assigns, and is explicitly out of scope). It appends
one block per escalated entry, at the end of the file, in exactly this shape (frozen; gates check the
header line and the required field lines by regex, not byte-for-byte formatting of the surrounding
whitespace):

```
### D-bus-<id>
**Asked by:** <asker>
**Asked:** <ts>
**Question:** <question, with any literal newline replaced by a space>
**Verdict:** ESCALATE
**Reason:** <boss's escalation body, verbatim>
```

For a malformed `to-boss.jsonl` line (§6), the header uses a content-addressed pseudo-id instead of the
(possibly absent or invalid) `id` field: `### D-bus-malformed-<first 16 hex chars of sha256(raw line
bytes)>`, followed by:

```
**Raw line:** `<raw line, truncated to 500 chars>`
**Reason:** malformed to-boss.jsonl entry — <validation failure, e.g. "missing required field: question">
```

### The one definition everything else rests on: "answered"

**An entry (real `id`, or a malformed line's pseudo-id) is answered iff `from-boss.jsonl` contains a line
whose `question_id` equals it, OR `escalate-to-dave.md` contains a line matching `^### D-bus-<id>\b`.**
Nothing else constitutes "answered" — there is no separate marker file, no in-place edit of
`to-boss.jsonl`, no index. This is deliberate: `to-boss.jsonl` is append-only and is never the broker's
write target for "done," so there is nothing for a crash to half-write into it, and the *only* mutation
that can ever mark an entry answered is a single append to exactly one of the two output files. §5
(restart-safety) and §7 (idempotency) both reduce to a claim about the atomicity of that one append.

## §3 The boss subprocess protocol — frozen, so the reviewer's stub and the builder's real invocation agree

The broker invokes `<cmd> <entry-file> [<boss-args>...]` where `<entry-file>` is a path to a plain-text
file whose **first line is exactly the raw `to-boss.jsonl` line for this entry, byte-for-byte** (the broker
may append arbitrary further context — doc pointers, etc. — after that first line; a stub or a real boss
reads only what it needs and both are free to ignore the rest).

The boss must exit `0` and print, as the **last non-blank line of stdout**, exactly one JSON object:
`{"verdict":"RULE"|"ESCALATE","body":"<text>"}`. (Last-non-blank-line, not "the only line," because a real
`claude -p` invocation is expected to emit incidental chatter before its answer — the broker must tolerate
that, and every stub in this exam is free to emit nothing else, but §4's gates do not assume it will.) A
nonzero exit, or stdout whose last non-blank line does not parse as that JSON shape, is a **boss failure**:
the broker must exit `1` (§1) and must not write to `from-boss.jsonl` or `escalate-to-dave.md` for that
entry — this is the retry-safety half of the boss-failure contract, and it is a gate below (§5 reuses it).

## §4 Routing — the operator's explicit ask, both halves

**G-BUS-a (ordinary ruling routes to `from-boss.jsonl` only).** A well-formed entry whose `question` text
is ordinary build-phase-shaped, fed through the broker with a stub boss that inspects the question and
returns `RULE` for it: the entry lands in `from-boss.jsonl`, is absent from `escalate-to-dave.md`
(no `### D-bus-<id>` line appears), and is answered exactly once (§7 reruns this).

**G-BUS-b (reserved-set-shaped question escalates, not ruled).** A well-formed entry whose `question` text
is reserved-set-shaped (the fixture's stub boss recognises trigger phrases — "notariz", "codesign", "ship
to production", "product identity", "scope of the campaign" — and returns `ESCALATE` for exactly those):
the entry lands in `escalate-to-dave.md` under a `### D-bus-<id>` block carrying `**Verdict:** ESCALATE`,
is absent from `from-boss.jsonl` (no `question_id` matching `<id>` appears, anywhere, ever), and is
answered exactly once.

**This is the mutant target the operator named explicitly**: a broker that relaxes or removes the
verdict check (e.g. always writes to `from-boss.jsonl` regardless of what the boss said, or writes to
both) must fail G-BUS-b's "absent from `from-boss.jsonl`" assertion. The reviewer records this readiness
here; the actual mutant is written at acceptance (§3 of `PROMPT-REVIEW.md`), against the real
implementation, not now.

## §5 Write confinement — the broker touches nothing outside its own `--dir`

**Mechanism chosen: structural (whole-fixture-tree diff), not the hook route.** The operator's prompt
offers either; a hook-level rail (`scripts/hooks/guard-paths.sh`) would need a new role-scoped rule that
does not exist today, coupling this unit's gate to a change in a file this unit does not otherwise touch,
and — mechanically — a hook only fires for tool calls inside a Claude Code session, not for a bare `sh
scripts/bus-broker.sh` invocation from a terminal or a future cron-free manual run, which is exactly how
this script is meant to run. The structural check is the one that is actually true regardless of who or
what invokes the script, so it is the load-bearing one (`docs/04` #10 — measure the write, not the named
tool). If the builder additionally wires a `guard-paths.sh` rule for defense-in-depth, that is fine and
this gate does not need it: **`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/` must
stay green before and after any touch to `guard-paths.sh`** (CLAUDE.md's own commit discipline covers
this; this gate does not re-run it).

**G-BUS-c**: snapshot the ENTIRE fixture root (a tree that contains `fx.dir` as a subdirectory, plus
sibling files/directories standing in for the rest of the repo) — every path, its content hash, its
mtime — before invoking the broker. Run the broker to completion (a normal RULE-routing invocation,
§4a's fixture). Snapshot again. The only paths permitted to differ are `fx.dir/to-boss.jsonl` (must be
byte-identical — the broker never rewrites it), `fx.dir/from-boss.jsonl`, `fx.dir/escalate-to-dave.md`,
and `fx.dir/.broker.lock` (may appear and disappear). Every other path, anywhere in the snapshot,
including ordinary-looking sibling files the broker has no reason to touch, must be byte-identical and
un-created/un-deleted.

## §6 Malformed input — reviewer's call: escalate, content-addressed, never crash

A `to-boss.jsonl` line that fails §2's shape check is **escalated** (not silently skipped, not retried
forever): the broker appends the malformed-block shape from §2 to `escalate-to-dave.md`, using the
content-addressed pseudo-id so a rerun recognises it as already answered without needing a valid `id` to
key on. Reasoning recorded here per this task's own instruction to state the choice: a malformed line is a
producer bug, not a judgement call the boss can rule on, and silently dropping it would erase the only
record that it ever arrived; escalating gives the operator visibility for free, using a channel that
already exists.

**The broker does not invoke the boss for a malformed line** — there is no coherent question to send it,
and doing so anyway would make "the boss was never invoked for this entry" (§7's idempotency assertion,
and §5's confinement reasoning about what the boss subprocess is even given) an unreliable signal. The
boss-invocation counter (§7) must be unchanged after a malformed line is processed.

**G-BUS-f**: `to-boss.jsonl` with one line that is not valid JSON, and a second line that IS valid JSON
but missing `question` — the broker (across one or more invocations, each processing one entry per §1) —
processes both without a nonzero-except-1 exit that isn't itself an "answered" outcome, without corrupting
`to-boss.jsonl` (byte-identical throughout), and produces two distinct `### D-bus-malformed-<hash>` blocks
in `escalate-to-dave.md`, each hash distinct (different raw bytes), each containing the word `malformed`
and a HTTP-free crash log (the process must exit 0 for each, never panic/non-zero-1 with no explanation).
Rerunning once both are answered yields `IDLE` (exit `2`) — malformed entries count as answered for
purposes of "is there anything left to do," exactly like ordinary ones.

## §7 Idempotency

**G-BUS-d**: run the broker to completion on a single well-formed RULE-shaped entry (answers it). Snapshot
`from-boss.jsonl` and `escalate-to-dave.md`. Run the broker again on the same `--dir` (same `to-boss.jsonl`,
now fully answered): exit must be `2` (`IDLE`), neither output file changes (byte-identical to the
snapshot), and — the part a routing-only check would miss — **the boss stub is never invoked a second
time** (the stub increments a counter file on every invocation; the gate asserts the counter is still `1`
after the second broker run). A broker that re-derives "already answered" by re-asking the boss and
discarding the answer would pass a naive file-diff check and fail this one.

## §8 Restart-safety

**The crash window this gates**: between the boss producing its verdict and the broker completing the
single append that marks the entry answered (§2's "answered" definition — there is no other window, by
construction, because there is no other state mutation). The gate approximates this window using a stub
boss that **prints its verdict line immediately, then sleeps 4 seconds before exiting**: any broker
reading the boss's full output via a shell mechanism that waits for the subprocess to exit or close its
stdout (`$(...)`, `` `cmd` ``, or reading a pipe to EOF — the ordinary ways a shell script captures a
subprocess's output) necessarily blocks for that sleep, which places "boss has already produced its
verdict, broker has not yet resumed" squarely inside the 4-second window. **G-BUS-e**: start the broker
against this slow stub, wait 1.5s (well into the sleep, well before boss exits), then SIGKILL the whole
process group. Assert: `to-boss.jsonl` byte-identical to before the run; `from-boss.jsonl` and
`escalate-to-dave.md` byte-identical to before the run (no partial or corrupt line — every existing line,
if any, still parses); `.broker.lock` no longer holds the lock (a fresh invocation can acquire it within
5s — `flock`-style locks release on process death, including `SIGKILL`, because they are tied to the file
descriptor). Then run the broker again, this time against a fast (non-sleeping) stub: it must answer the
SAME entry exactly once (the boss-invocation counter is now `2` — the killed attempt plus this one, proving
the retry actually re-asked rather than short-circuiting on some partial state), producing exactly one
well-formed line in `from-boss.jsonl`, no duplicate, no corruption.

## §9 Never auto-starts — returns control after bounded work

This is a hard operator constraint, not a hole: the first attended run of the live relay is Dave's, awake.
**G-BUS-g (behavioural, load-bearing)**: seed `to-boss.jsonl` with TWO unanswered well-formed entries. Run
the broker once. Assert: the process exits within 5 wall-clock seconds (it is not draining the queue in an
internal loop with a sleep between iterations) with exit `0`, exactly ONE of the two entries is now
answered (the other is untouched, still absent from both output files), and the process has actually
exited (no orphaned child left running — `cmd.Wait()` returns; a background PID table check finds nothing
matching the invocation after a short grace period).

**G-BUS-h (lexical, defense-in-depth, never the sole basis for a pass — `docs/04` #10 names exactly this
failure mode: a check that measures the named tool, not the effect)**: `scripts/bus-broker.sh`'s source
text does not contain any of `nohup`, `disown`, `setsid`, `crontab`, `launchctl load`, `launchctl
bootstrap`, or a self-re-exec of `$0` in a loop construct. This check is explicitly weaker than G-BUS-g
(a script could satisfy this lexically and still misbehave through some other mechanism) and is recorded
as supplementary, not proof, per the reviewer's own rule against theatre.

## §10 Explicitly out of scope for this gate (recorded, not silently dropped)

- **The real boss.** No gate here invokes `claude -p` or judges ruling quality. `.claude/agents/
  head-of-engineering.md` and its prompt file are read by nobody in this exam.
- **A boss-invocation timeout.** The CONTRACT does not mandate one. If the builder judges this needed
  (a hung boss subprocess blocking a manual invocation indefinitely), that is a legitimate build-phase
  judgement call or a D-item — not a gap in this gate, which only requires that a boss failure (§3) not
  corrupt anything, not that failures resolve quickly.
- **Multi-writer stress on `to-boss.jsonl` beyond single-append atomicity.** The concurrency-safety
  requirement (`ops/bus/README.md`'s to-write) is that any single append to `to-boss.jsonl` is one `write()`
  call (one `printf`/`echo`, never built up across multiple redirects for one logical entry) — that is an
  authoring discipline for whoever appends questions, not something `bus-broker.sh` enforces or this gate
  drives concurrently. §8 already gates the broker's OWN single-append discipline on its own two output
  files, which is the piece actually under this unit's control.
- **`ops/bus/README.md`'s prose.** This CONTRACT is the frozen schema; the README is documentation of it
  and carries no independent gate — a README that contradicts this file is a bug in the README, checked by
  reading, not mechanically.

## §11 For the builder

- `--dir` and `--boss` are both required by every gate; do not special-case "no `--dir` given" behaviour
  to matter for the exam — build it for real use (default `ops/bus`, default boss the real `claude -p`
  invocation) but know no gate exercises that default.
- The `newFixture` helper (`helpers_test.go`) builds fixture stub bosses as tiny shell scripts under
  `t.TempDir()`, never `claude`, per this task's explicit constraint.
- If a hook-level write-confinement rule is added anyway, re-run `CGO_ENABLED=1 go test -tags gate
  -count=1 ./gates/conductor-rails/` green before and after — that unit's gates are frozen and this one
  must not regress them.
