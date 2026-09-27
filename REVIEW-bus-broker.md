# REVIEW-bus-broker.md — reviewer phase, `gates/bus-broker/` (ops tooling, commissioned 2026-09-27)

**Label: `delegated`, not operator-reviewed** — this unit is not in `docs/02-DELIVERABLES.md`; it was
commissioned directly by the operator in this task's own prompt, and per that prompt's own instruction I
skipped the "take the next unit from the queue" step. Everything else in `PROMPT-REVIEW.md` applied at
full force: gate written first, without reading any implementation (none exists), no product code
written, `gates/` is the only thing I touched under version control besides this report.

## What I authored

- `gates/bus-broker/CONTRACT.md` — the frozen mailbox schema (`to-boss.jsonl` / `from-boss.jsonl` /
  `escalate-to-dave.md`'s append shape), the frozen CLI surface and exit codes for `scripts/bus-broker.sh`,
  and the frozen boss-subprocess protocol (`<cmd> <entry-file>`, last-non-blank-stdout-line JSON verdict).
- Seven test files, package `busbroker`, all `//go:build gate`:
  `helpers_test.go` (fixture: a throwaway tree with an `ops/bus` mailbox plus sibling files standing in
  for the rest of a repo, a stub boss written in Python controlled entirely by env vars, whole-tree
  snapshot/diff machinery), `g_bus_a_rule_routing_test.go`, `g_bus_b_escalate_routing_test.go` (the named
  mutant target), `g_bus_c_write_confinement_test.go`, `g_bus_d_idempotency_test.go`,
  `g_bus_e_restart_safety_test.go`, `g_bus_f_malformed_test.go`, `g_bus_g_no_autostart_test.go`.
- `gates/bus-broker/mutants/` does not exist yet — correct: mutants are written at acceptance, against
  the real implementation, per `gates/README.md`.

## Confirmed: does not compile-equivalent, and why that's correct here

This unit ships no Go package for the builder to implement against (its three deliverables are a shell
script, two JSONL formats + a doc, and a markdown agent definition), so the usual "the gate does not
compile until the builder builds" mechanism (a Go import of a not-yet-written package) doesn't literally
apply. I recorded the substitute property in `CONTRACT.md` §0a and verified it directly:

```
$ go vet -tags gate ./gates/bus-broker/...        # compiles clean — pure Go + os/exec, no product import
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/bus-broker/...
--- FAIL (all 19 tests) ---
    …the broker under test is missing: stat …/scripts/bus-broker.sh: no such file or directory
FAIL	superconductor/gates/bus-broker	0.484s
```

19/19 red, every one for the same honest reason (`run()`'s `os.Stat` guard on `scripts/bus-broker.sh`).
That is this unit's version of "does not compile" — nothing under test exists, so nothing can pass by
accident. I did not invent a Go signature just to get a compile-time failure; I judged that would be
theatre (a package the builder is told to implement that has no bearing on the three real deliverables).

I also ran the two integrity checks CLAUDE.md requires after every commit, before committing:

```
sh scripts/citations.sh --check   → CENSUS: cited=388 resolving=383 declared=0 violations=0
sh scripts/lineage.sh --check     → LINEAGE: files=402 json-bindings=10 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
```

## Contract decisions I made and recorded (none needed an operator D-item)

These are ordinary build-phase judgement calls squarely inside this lane's delegation, not blocking
questions — I made each one, recorded the reasoning in `CONTRACT.md`, and did not park anything to
`ops/bus/escalate-to-dave.md`'s `## OPEN` (it remains `(none)`, untouched — I read it, did not rewrite its
header, and added nothing to it, since I hit no genuine blocker):

- **One invocation processes at most one entry, then returns.** The task left this open ("your contract's
  choice"). A fixed, bounded unit of work per invocation is the simplest mechanism that satisfies the
  operator's hard no-auto-loop constraint without depending on the builder correctly avoiding a loop
  construct — and it makes §9's behavioural gate trivial to write honestly.
- **"Answered" is defined structurally**, by scanning `from-boss.jsonl` for a matching `question_id` or
  `escalate-to-dave.md` for a matching `### D-bus-<id>` header — never a separate marker file or an
  in-place edit of `to-boss.jsonl`. This is the single decision the whole idempotency and restart-safety
  story rests on: there is exactly one state-mutating act (one append to one of two files), so there is
  exactly one crash window, and it's the one §8 gates.
- **Malformed lines escalate**, keyed by a content-addressed pseudo-id (`malformed-<sha256[:16]>` of the
  raw line bytes) rather than being silently dropped or retried forever — a producer bug deserves a
  visible record, and the existing escalation channel already gives Dave one for free. The boss is never
  invoked for a malformed line (nothing coherent to send it).
- **Write confinement is gated structurally** (whole-tree snapshot/diff, allowlisting exactly the three
  mailbox files + lockfile), not via a `scripts/hooks/guard-paths.sh` rule. Reasoning recorded in
  `CONTRACT.md` §5: a hook only fires inside a Claude Code session, not for the bare terminal invocation
  this script is meant to support, so the structural check is the one that's actually true regardless of
  who runs it — I judged the hook route would be coupling this unit to an unrelated file's change for a
  weaker guarantee. I did not touch `guard-paths.sh` and did not need to re-run
  `gates/conductor-rails/` — noted in `CONTRACT.md` §11 as a requirement IF the builder adds a hook rule
  anyway.
- **Boss protocol**: `<boss-cmd> <entry-file>` where the entry-file's first line is the raw `to-boss.jsonl`
  line, verbatim; boss must exit 0 and print, as its *last non-blank stdout line*, `{"verdict":"RULE"|
  "ESCALATE","body":"<text>"}`. "Last non-blank line" rather than "only line" deliberately tolerates
  incidental chatter, since the real boss is eventually a `claude -p` invocation.

## Deliberately out of scope (recorded, not silently dropped — CONTRACT.md §10)

- The real boss / `.claude/agents/head-of-engineering.md` / any live `claude -p` call. No gate here judges
  ruling quality or invokes anything but the fixture's Python stub, per this task's explicit constraint.
- A boss-invocation timeout. Not mandated; a build-phase call for the builder if a hung boss subprocess
  turns out to matter in practice.
- Concurrent-invocation lock contention (two `bus-broker.sh` processes racing on the same `--dir` at the
  same instant). I designed a lockfile mechanism into the CONTRACT (exit `3`/`LOCKED`) to make the
  restart-safety story clean, but I did not write a dedicated concurrency-race test — reliably forcing two
  real OS processes to contend on a flock-style lock at a precise instant is exactly the kind of flaky
  timing test this exam is supposed to avoid, and the task's explicit four-item "must gate" list doesn't
  ask for it. This is a real gap, named here rather than hidden: if the builder's lock implementation is
  wrong in a way that only shows up under real concurrency, nothing here catches it. A future round could
  add it with `syscall.Flock` held from the Go test itself to force contention deterministically.
- `ops/bus/README.md`'s prose is documentation of this frozen contract, not itself gated.

## For the builder

- Every gate passes `--dir <fixture>` and `--boss <stub>` explicitly; nothing here ever touches the real
  `ops/bus/`. Build for real use with sane defaults (`ops/bus`, `claude -p .claude/agents/
  head-of-engineering.md`) — no gate exercises those defaults, but real operation needs them.
- `CONTRACT.md` §1's exit codes (`0`/`1`/`2`/`3`) and §1's stdout line formats
  (`BUS-BROKER: ANSWERED id=… route=…`, `IDLE`, `LOCKED`, `ERROR …`) are frozen; departing from them without
  a recorded reason here is a gate change, not a builder judgement call.
- `g_bus_g_no_autostart_test.go`'s lexical check (`TestGBUSh_…`) is explicitly weaker than its behavioural
  sibling and is not the proof that matters — don't optimize for the grep, optimize for
  `TestGBUSg_OneInvocationAnswersExactlyOneOfTwoPendingEntries`.

## Errors I'd flag against myself, unprompted

- The restart-safety gate (`g_bus_e`) approximates "crash after the boss answers, before the append" by
  having the stub print its verdict then sleep, reasoning that any shell script capturing subprocess
  output via the ordinary mechanisms blocks in that sleep. This is an inference about *how* a bash script
  is likely to be written, not a directly observed fact about the window — if the builder's implementation
  streams or polls the boss's output rather than blocking on it, the kill could land earlier (before the
  verdict is even in the pipe) and the test would still pass, but for a narrower reason than claimed. I
  judged this an acceptable approximation (recorded honestly in `CONTRACT.md` §8) rather than a false
  claim, since either way "kill sometime during/after the boss's work, before the append" is being tested
  and passing.
