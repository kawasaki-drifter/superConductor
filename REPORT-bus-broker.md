# REPORT-bus-broker.md — builder phase, `gates/bus-broker/` (ops tooling, commissioned 2026-09-27)

**Label: `delegated`, not operator-reviewed.** Not a `docs/02-DELIVERABLES.md` unit — commissioned
directly by the operator in this task's own prompt. Per that prompt's own instruction I skipped
PROMPT-BUILD.md §2's "take the next unit from the queue" step and went straight to `gates/bus-broker/`.
Everything else in PROMPT-BUILD.md applied at full force: I never wrote to `gates/bus-broker/` (no test
files, no `CONTRACT.md`, not even a documentation row), and this report is not evidence — the gate run
below is.

## What I built

1. **`scripts/bus-broker.sh`** — the broker, implementing `CONTRACT.md` §1–§9. One invocation processes
   at most one `to-boss.jsonl` entry, then returns control. Key implementation choices:
   - **Locking**: a `mkdir`-based lock directory (`.broker.lock`) holding a `pid` file. There is no
     `flock(1)` binary on this box's macOS `/bin/sh` (BSD userland doesn't ship one). On every acquire
     attempt, if the lock dir exists, the recorded pid is checked with `kill -0`; a SIGKILLed holder is
     reaped by the kernel immediately, so `kill -0` fails from the very next invocation onward, and the
     stale lock dir is reclaimed before retrying the `mkdir`. This is not the same mechanism as an
     fd-backed advisory lock, but gives the same observable guarantee the restart-safety gate needs — and
     I verified that against the real gate (`TestGBUSe_KillDuringSlowBossLosesNothingAndCorruptsNothing`)
     rather than just asserting it in a comment. No internal retry/wait loop: a genuinely-held lock returns
     `LOCKED` (exit `3`) immediately, matching `CONTRACT.md` §1's "nothing was read past the lock attempt."
   - **JSON I/O via `jq`** (`/usr/bin/jq`, confirmed present on this box). `scripts/eval-run.sh` hand-rolled
     its own JSON in `awk` specifically because jq was *not* on the box when it was written (its own header
     comment says so) — that has changed, and this schema needs full string-escape-aware JSON
     *construction* (`from-boss.jsonl`'s ruling body can contain arbitrary text), not just eval-run.sh's
     read-only array-shape check, so I judged the smaller, already-correct dependency was the better trade
     than a large hand-rolled escaper. Flagged as a HOLE below.
   - **Malformed-line handling**: `jq -e 'type=="object"'` then a presence check on each of
     `id`/`ts`/`asker`/`question` via `has($f)` — matches `CONTRACT.md` §2's literal malformed definition
     (missing key, not value-type validation).
   - **Boss protocol**: entry file written via `mktemp` outside the mailbox tree entirely (`${TMPDIR:-/tmp}`
     — confirmed outside the fixture's snapshotted root in every gate, since Go's `cmd.Env` for the test
     subprocess doesn't inherit `TMPDIR` and falls back to plain `/tmp`), fed as argv1 to `--boss`; the
     last non-blank line of its stdout is parsed as the frozen `{"verdict":...,"body":...}` shape.
2. **`ops/bus/` mailbox**: `to-boss.jsonl` and `from-boss.jsonl` created as empty files (the broker also
   auto-creates `from-boss.jsonl`/`escalate-to-dave.md` lazily on first append if they're ever missing, but
   the task asked for the real empty files to exist now). `escalate-to-dave.md` left exactly as it was
   (header untouched, `## OPEN` still `(none)`) and committed as part of this unit since it was untracked.
   `ops/bus/README.md` — descriptive prose over `CONTRACT.md`'s frozen schema, explicit that it carries no
   independent authority (`CONTRACT.md` §10 says so too).
3. **`scripts/bus-boss-claude.sh`** — a one-line real `--boss` adapter, and **`.claude/agents/
   head-of-engineering.md`** + **`PROMPT-HEAD-OF-ENGINEERING.md`** — the boss's real prompt, adapted from
   `PROMPT-DECIDE.md`'s RULE verdict discipline with the two changes the task specified: (a) an ESCALATE
   verdict in place of RULE/PARK/RETURN's third option, since `CONTRACT.md` §3 only understands two verdict
   strings and has no bucket to route a "malformed question" response into; (b) an added ESCALATE trigger —
   product-identity / scope-of-a-ruled-campaign questions — stated explicitly in §3 of the prompt as *not*
   part of the existing adjudicator's PARK criteria, with the reasoning for why (this lane's traffic is
   raw/un-triaged, unlike the adjudicator's already-filtered D-items). It writes nothing to disk itself,
   ever — one stdout line, per `CONTRACT.md` §3.

## Why `scripts/bus-boss-claude.sh` exists (the real-invocation shape)

`CONTRACT.md` §3 fixes the boss protocol as `<cmd> <entry-file> [<boss-args>]` — the entry file's *path*
as `cmd`'s first positional argument. I checked this against `claude --help` (never ran a live query, per
the operator's constraint): `claude`'s CLI takes its prompt either as literal positional *text* or piped
over stdin with `-p`/`--print` — there is no "this argument is a file path, open it" mode, so a bare
`claude` binary cannot satisfy the protocol directly (it would read the literal string
`/tmp/bus-broker-entry.XXXXXX` as the question). The adapter reads the entry file itself and pipes its
bytes to `claude -p --agent head-of-engineering` over stdin. `--agent <name>` (documented in `claude
--help`) selects the already-committed `.claude/agents/head-of-engineering.md` by Claude Code's own
auto-discovery convention — the same one this repo's other `.claude/agents/*.md` files already rely on via
the `Agent` tool's `subagent_type`. I rejected the alternative of reading the `.md` file's raw text myself
and passing it via `--system-prompt <text>`: that flag takes literal text, and the file's YAML frontmatter
(`name`/`description`) would leak into the model's context as prose instead of being consumed as the
agent-selection metadata it actually is.

## Gate result (verbatim, final run)

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/bus-broker/
=== RUN   TestGBUSa_OrdinaryRulingRoutesToFromBossOnly
--- PASS: TestGBUSa_OrdinaryRulingRoutesToFromBossOnly (0.28s)
=== RUN   TestGBUSa_SecondOrdinaryEntryIndependentlyRules
--- PASS: TestGBUSa_SecondOrdinaryEntryIndependentlyRules (0.38s)
=== RUN   TestGBUSb_ReservedSetQuestionEscalatesOnly
--- PASS: TestGBUSb_ReservedSetQuestionEscalatesOnly (0.28s)
=== RUN   TestGBUSb_ProductIdentityQuestionEscalates
--- PASS: TestGBUSb_ProductIdentityQuestionEscalates (0.29s)
=== RUN   TestGBUSb_EscalatedEntryAnsweredExactlyOnce
--- PASS: TestGBUSb_EscalatedEntryAnsweredExactlyOnce (0.32s)
=== RUN   TestGBUSc_OrdinaryRunTouchesOnlyItsOwnMailbox
--- PASS: TestGBUSc_OrdinaryRunTouchesOnlyItsOwnMailbox (0.33s)
=== RUN   TestGBUSc_EscalationRunTouchesOnlyItsOwnMailbox
--- PASS: TestGBUSc_EscalationRunTouchesOnlyItsOwnMailbox (0.30s)
=== RUN   TestGBUSc_MalformedLineRunStillConfined
--- PASS: TestGBUSc_MalformedLineRunStillConfined (0.05s)
=== RUN   TestGBUSc_IdleRunTouchesNothing
--- PASS: TestGBUSc_IdleRunTouchesNothing (0.01s)
=== RUN   TestGBUSd_RerunOnFullyAnsweredQueueIsIdle
--- PASS: TestGBUSd_RerunOnFullyAnsweredQueueIsIdle (0.38s)
=== RUN   TestGBUSd_PartiallyAnsweredQueuePicksUpTheRemainingEntry
--- PASS: TestGBUSd_PartiallyAnsweredQueuePicksUpTheRemainingEntry (0.42s)
=== RUN   TestGBUSe_KillDuringSlowBossLosesNothingAndCorruptsNothing
--- PASS: TestGBUSe_KillDuringSlowBossLosesNothingAndCorruptsNothing (0.87s)
=== RUN   TestGBUSf_InvalidJSONLineEscalatesWithoutInvokingBoss
--- PASS: TestGBUSf_InvalidJSONLineEscalatesWithoutInvokingBoss (0.06s)
=== RUN   TestGBUSf_MissingRequiredFieldEscalates
--- PASS: TestGBUSf_MissingRequiredFieldEscalates (0.04s)
=== RUN   TestGBUSf_TwoDistinctMalformedLinesGetDistinctPseudoIDs
--- PASS: TestGBUSf_TwoDistinctMalformedLinesGetDistinctPseudoIDs (0.15s)
=== RUN   TestGBUSf_MalformedLineDoesNotWedgeTheQueue
--- PASS: TestGBUSf_MalformedLineDoesNotWedgeTheQueue (0.38s)
=== RUN   TestGBUSg_OneInvocationAnswersExactlyOneOfTwoPendingEntries
--- PASS: TestGBUSg_OneInvocationAnswersExactlyOneOfTwoPendingEntries (0.37s)
=== RUN   TestGBUSg_LockNotHeldAfterNormalReturn
--- PASS: TestGBUSg_LockNotHeldAfterNormalReturn (0.31s)
=== RUN   TestGBUSh_SourceHasNoSelfDaemonizingConstructs
--- PASS: TestGBUSh_SourceHasNoSelfDaemonizingConstructs (0.00s)
PASS
ok  	superconductor/gates/bus-broker	5.790s
```

19/19 green. Re-ran the full suite 4 times total across the session (once right after the first green,
three more back-to-back, plus this final one) with no flakes — the two timing-sensitive gates
(`TestGBUSe`'s kill-mid-sleep and `TestGBUSg`'s 5s bound) held every time.

## Integrity checks

```
$ sh scripts/citations.sh --check
CENSUS: cited=388 resolving=383 declared=0 violations=0

$ sh scripts/lineage.sh --check
LINEAGE: files=406 json-bindings=10 violations=0

$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
ok  	superconductor/gates/D0	5.537s
```

All three green, as required after every commit.

## Never touched

- `gates/bus-broker/` — read only, never written (no test edits, no `CONTRACT.md` edits, no mutants).
- `scripts/hooks/guard-paths.sh` — not touched. Write confinement is gated structurally (whole-tree
  snapshot/diff) per the reviewer's own choice in `CONTRACT.md` §5, and the structural mechanism alone
  suffices for all 19 gates — I judged no hook rule was needed, so `gates/conductor-rails/` was never at
  risk and I didn't re-run it (nothing to protect against).
- `docs/00-04` — not touched.
- No `claude -p` call was made against `.claude/agents/head-of-engineering.md` (or at all) this session.
  The real invocation shape was checked only against `claude --help` output, never run end-to-end, per the
  operator's explicit constraint.

## HOLES

- **The `jq` dependency.** `scripts/bus-broker.sh` depends on `jq` for all JSON parsing/construction (four
  small functions: `validate_entry`, `field`, `verdict_of_boss_output`, and the inline `jq -nc` call that
  builds each `from-boss.jsonl` line). `jq` is present on this box (`/usr/bin/jq`) but `scripts/
  eval-run.sh`'s own header comment records that it was *not* present when that script was written, and I
  have no independent confirmation this box's `jq` will still be there on some future box this script runs
  on. If that ever changes, the JSON layer — not the locking, not the routing logic — is the only part
  that would need a hand-rolled (`awk`-based) replacement; I judged the correctness win for a schema that
  needs string-escape-aware JSON *construction* (not just eval-run.sh's read-only shape check) was worth
  this dependency, but it's a real, named trade, not a free one.
- **The lock is `mkdir`+pid+`kill -0`, not a true fd-backed advisory lock.** `CONTRACT.md` §8's prose
  describes the target property in `flock`-terms ("tied to the file descriptor"); there is no `flock(1)` on
  this box's `/bin/sh` and I did not reach for a second interpreter to get one (the task explicitly flagged
  this as something to verify, not assume). The mechanism I used gives the same observable guarantee
  (verified against `TestGBUSe`, not just argued) but has one theoretical gap the reviewer's own `flock`
  description wouldn't: if a holder's pid happens to be *reused* by an unrelated process between the
  holder's death and the next lock attempt, `kill -0` would (wrongly) report it as still live, and the lock
  would appear stuck until that unrelated process also exits. On a normal desktop workload this window is
  extremely small (PID reuse cycles take a long time to wrap on macOS) and no gate exercises it, but it is
  a real edge the design doesn't close the way a true fd-lock would.
- **No boss-invocation timeout.** `CONTRACT.md` §10 explicitly doesn't mandate one and no gate needs one, so
  `scripts/bus-broker.sh` doesn't have one — a hung boss subprocess blocks the invoking terminal
  indefinitely (the surrounding shell/operator has to Ctrl-C it). I think this is worth a small timeout
  (`timeout`-equivalent isn't available per CLAUDE.md's own "no `timeout` command" note for macOS, so it'd
  need a background-and-kill pattern) in a follow-up round if a hung real `claude -p` call ever actually
  happens in practice — it's a build-phase judgement call, not a gap in the gate.
- **The real `claude -p --agent head-of-engineering` invocation shape is unverified beyond `--help`.** I
  did not run it end-to-end (forbidden this session). If the `--agent` flag doesn't behave exactly the way
  its one-line help text implies when combined with `-p` and stdin input, `scripts/bus-boss-claude.sh` is
  the single point of failure to fix — it's a 4-line file, isolated from the gated logic entirely, so
  fixing it needs no gate change.
- **Concurrent-invocation lock contention is untested** (the reviewer named this gap in `REVIEW-bus-broker.md`
  already — recorded here only for completeness, not a new finding). My `kill -0`-based staleness check is
  the same mechanism either way; a real concurrency stress test would need to force two real OS processes to
  contend at a precise instant, which neither the reviewer nor I attempted.
- **Blank lines in `to-boss.jsonl` are silently skipped**, treated as neither answered nor malformed — not
  specified either way by `CONTRACT.md` §2/§6 (which only defines malformed for a line that parses to
  something, or fails to parse at all; an empty string isn't really "a line" in the schema's own sense). Not
  exercised by any gate; a reasonable default that doesn't wedge the queue, but worth a CONTRACT clarification
  if it ever matters.
- **`id`/pseudo-id values containing characters outside `[A-Za-z0-9._-]`** aren't specially rejected — the
  malformed check per `CONTRACT.md` §2 only checks for *presence* of the required keys, not `id`'s shape
  (the regex is described there as "recommended but non-binding"). A producer that violates the recommended
  id shape would still get routed and marked answered; not tested by any gate, and I read this as the
  literal contract text intends.

Nothing in `CONTRACT.md`, `helpers_test.go`, or the eight gate files struck me as wrong or worth pausing
on — no argument to make against a gate here. Everything above is genuinely a hole (undecided or
underspecified), not a disagreement with the exam.

Nothing was escalated to `ops/bus/escalate-to-dave.md` this session — I hit no operator-only blocking
question; every judgement call above was an ordinary build-phase one, made and recorded here.
