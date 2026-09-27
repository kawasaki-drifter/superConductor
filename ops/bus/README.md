# ops/bus/ — the file-bus mailbox

Ops tooling (commissioned by the operator, 2026-09-27), not a `docs/02-DELIVERABLES.md` unit. Lets a
builder/reviewer/prover/tooling context ask the headless adjudicator ("the boss",
`.claude/agents/head-of-engineering.md`) an ordinary build-phase question without the full
`conduct.sh`/`ops/conductor/DECISIONS-PENDING.md` loop — routed by `scripts/bus-broker.sh`.

**This file is prose describing the schema for a human reader. It is NOT the frozen source of truth —
`gates/bus-broker/CONTRACT.md` is, and if the two ever disagree, that is a bug in this README, found by
reading, not by any gate.** Nothing here is mechanically checked.

## The four files in this directory

| file | who writes it | shape |
|---|---|---|
| `to-boss.jsonl` | any asker (builder/reviewer/prover/tooling) | append-only, one JSON object per line, one question per line |
| `from-boss.jsonl` | `scripts/bus-broker.sh` ONLY | append-only, one JSON object per line, one ordinary ruling per line |
| `escalate-to-dave.md` | `scripts/bus-broker.sh` (appends), Dave (rules on it) | append-only markdown; header/`## OPEN` block never rewritten |
| `.broker.lock` | `scripts/bus-broker.sh` | transient — a directory holding the current holder's pid; appears and disappears around each invocation |

## Asking a question

Append ONE line to `to-boss.jsonl` in a single write (one `printf`/`echo`, not built up across several
redirects — see "concurrency" below):

```json
{"id":"<token>-<unix-seconds>","ts":"2026-09-27T12:00:00Z","asker":"builder-L5.7","question":"..."}
```

Required fields: `id` (non-empty, `[A-Za-z0-9._-]{4,64}`, recommended recipe `<random-token>-<unix-seconds>`
so concurrent askers don't collide), `ts` (when asked), `asker` (who/what asked), `question` (the text).
An optional `context` field (any JSON value — doc pointers etc.) is passed through opaquely; the broker's
routing never reads it. Any other field is tolerated, unrouted.

Then, at some point, run the broker (by hand, or from a future scheduled task — the broker itself never
schedules anything):

```sh
sh scripts/bus-broker.sh --dir ops/bus --boss scripts/bus-boss-claude.sh
```

One invocation answers at most one pending entry and returns — see "why one at a time" below. Run it
again (loop it yourself, from a terminal or cron, if you want the whole queue drained) to pick up the
next one.

## Reading the answer

- **Ordinary ruling** → a line appears in `from-boss.jsonl` with `question_id` equal to your `id`:
  `{"question_id":"...","ts":"...","verdict":"RULE","ruling":"...","label":"delegated"}`. `verdict` is
  always the literal string `RULE` here — an escalation never produces a line in this file, under any
  circumstance. `label` is always `delegated`, matching the rest of this repo's delegated-authority
  convention.
- **Escalation** → a block appears at the end of `escalate-to-dave.md`, keyed `### D-bus-<id>`, carrying
  `**Verdict:** ESCALATE` and the boss's reasoning. It sits there until Dave rules on it directly (or in
  a session) — the bus never blocks waiting for that; the entry already counts as "answered" the moment
  it's escalated.
- **Malformed input** (your own line didn't parse, or was missing a required field) → also escalated,
  under a content-addressed pseudo-id (`### D-bus-malformed-<first 16 hex chars of
  sha256(raw line bytes)>`) rather than silently dropped, so a producer bug leaves a visible trace.

"Answered" has exactly one definition, and it's structural: a `from-boss.jsonl` line with a matching
`question_id`, OR an `escalate-to-dave.md` block with a matching `### D-bus-<id>` header. There is no
other marker, no separate index, no in-place edit of `to-boss.jsonl` — `to-boss.jsonl` is append-only and
the broker never rewrites or truncates it.

## Why one at a time, and why it never auto-starts

The operator's hard constraint: the first attended run of the live relay is Dave's, awake. Nothing under
`ops/bus/` or `scripts/bus-broker.sh` is allowed to start itself, background itself, or register with any
scheduler — the broker processes at most one entry per invocation, then returns control to whoever ran
it. This is a design choice for the no-auto-loop guarantee, not an accident: draining the whole queue
inside one invocation would need either a loop (which someone has to remember never to background) or
correctly refusing to ever hold that loop open — a bounded "one entry, then stop" contract is the version
of this that doesn't rely on anyone getting a loop construct right.

## Who answers ("the boss")

`.claude/agents/head-of-engineering.md` + `PROMPT-HEAD-OF-ENGINEERING.md` — a fresh, headless context
per invocation, no memory of previous questions (state lives in the mailbox files and
`ops/conductor/DECISIONS-LOG.md`, not in its own context). It rules ordinary build-phase questions
against the frozen docs exactly like `ops/conductor/`'s existing adjudicator, and **escalates** instead of
ruling anything touching `ops/conductor/ADDENDUM.md` §2's reserved set, or any product-identity /
scope-of-a-ruled-campaign question. It never writes anything except its one verdict line on stdout — the
broker, not the boss, is what appends to `from-boss.jsonl` or `escalate-to-dave.md`.

The real default boss command is `scripts/bus-boss-claude.sh` (a one-line adapter — see that file's own
header for why a bare `claude` invocation can't be `--boss` directly). No gate in `gates/bus-broker/`
invokes a real `claude -p` call; every gate there drives the broker against a small deterministic fixture
stub standing in for the boss.

## Concurrency (what this mailbox does and doesn't guarantee)

The broker holds a lock (`.broker.lock`) around each invocation so two broker runs never race on the same
mailbox — a second invocation that finds the lock held returns immediately (exit `3`, nothing read or
written), rather than waiting. What this directory does NOT itself guarantee: that a producer's single
append to `to-boss.jsonl` is atomic. That's on whoever appends — always write one line with one `write()`
call (one `printf '%s\n' "$line" >> ops/bus/to-boss.jsonl`, never building a line up across multiple
redirects), so two concurrent askers' lines can interleave file-position-wise without ever corrupting
either line's own content.

## Files this README does not cover

`gates/bus-broker/CONTRACT.md` is the frozen contract (CLI surface, exit codes, exact JSON/markdown
shapes, the boss-subprocess protocol) — read it, not this file, for anything this README is ambiguous or
silent about.
