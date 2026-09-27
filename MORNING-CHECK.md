# MORNING-CHECK — the file-bus + broker (built overnight 2026-09-27/28, GATED, never run live)

Built per your 2026-09-27 request. Dual-hand: reviewer authored `gates/bus-broker/` blind, builder
implemented to green it, reviewer wrote mutants and accepted. **The broker has never been invoked against
the real `ops/bus/`, and no headless `claude -p` call has been made this session, by design** — this file
is the first-attended-run guide.

## Status: ACCEPTED

- `gates/bus-broker/` — 19 gates, all green: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/bus-broker/`
- 9 mutants, one per gate (a/b/c/c2/d/e/f/g/h), **every one made its gate RED** (`REVIEW-bus-broker-acceptance.md`).
  **The mutant you named explicitly** — relaxing the RULE/ESCALATE check so everything routes to
  `from-boss.jsonl` regardless of verdict — was independently re-verified by hand outside `--apply-all`:
  all three `TestGBUSb` subtests go red with the expected failure. This is the property the whole unit
  exists to prove, and it held.
- `sh scripts/citations.sh --check` / `sh scripts/lineage.sh --check` → violations=0. `TestG09` → ok.
  `CGO_ENABLED=1 go build ./...` → clean.
- `ops/bus/escalate-to-dave.md` — still `(none)` under `## OPEN`. Nothing hit a genuine operator-only
  blocker across all three phases; every judgement call got made and recorded in `REVIEW-bus-broker.md`,
  `REPORT-bus-broker.md`, or `REVIEW-bus-broker-acceptance.md` instead.

Commits, in order: `0a0b2e8f8` (reviewer, gate) → `3869dc2fd`+`0d2873f87` (builder, implementation) →
`d807f9b06`+`ad586b7ba`+`42d3ff2b3` (reviewer, mutants + acceptance).

## What got built

| piece | where |
|---|---|
| mailbox | `ops/bus/{to-boss,from-boss}.jsonl` (real, empty), `ops/bus/escalate-to-dave.md` (pre-existing, untouched), `ops/bus/README.md` |
| broker | `scripts/bus-broker.sh` |
| real boss adapter | `scripts/bus-boss-claude.sh` |
| the boss itself | `.claude/agents/head-of-engineering.md` + `PROMPT-HEAD-OF-ENGINEERING.md` |
| the exam | `gates/bus-broker/` (`CONTRACT.md`, 8 gate files, `mutants/`) |

## How to do the first attended run (yours, awake)

One entry, one invocation, one boss call, then it returns control to you — nothing loops, nothing
daemonizes, nothing survives your terminal closing.

**1. Seed one real, low-stakes question** into `ops/bus/to-boss.jsonl` — pick something you'd genuinely
want ruled, but not something you'd hate getting wrong on the first live pass:

```sh
jq -nc --arg id "morning-$(date +%s)" --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --arg asker "dave" --arg q "<your real question>" \
  '{id:$id, ts:$ts, asker:$asker, question:$q}' >> ops/bus/to-boss.jsonl
```

**2. Run one invocation, watching stdout:**

```sh
sh scripts/bus-broker.sh --dir ops/bus --boss scripts/bus-boss-claude.sh
```

Expect exactly one of:
- `BUS-BROKER: ANSWERED id=<id> route=from-boss` — ordinary ruling, check the new line in
  `ops/bus/from-boss.jsonl`.
- `BUS-BROKER: ANSWERED id=<id> route=escalate` — check the new `### D-bus-<id>` block appended to
  `ops/bus/escalate-to-dave.md`, rule it yourself same as any `AWAITING-OPERATOR.md` item.
- `BUS-BROKER: IDLE` (exit 2) — nothing unanswered; you didn't seed anything, or a prior run already
  answered it.
- `BUS-BROKER: LOCKED` (exit 3) — another invocation is mid-flight; wait and re-run.
- `BUS-BROKER: ERROR ...` (exit 1) — the boss subprocess failed or its output didn't parse; **nothing was
  written** for that entry (that's the retry-safety contract, not a bug) — re-running retries the same entry.

**3. Re-run once more** on the same entry to confirm idempotency live (should print `IDLE`, not re-answer).

**4. Only once that's boring** — seed a few more, including one you'd expect to be reserved-set-shaped
(anything touching notarization/codesign/distribution, or a product-identity/campaign-scope question), to
watch it land in `escalate-to-dave.md` instead of ruling.

## What to watch

- **The verdict actually matches the question.** The gates prove the *routing* is honest given a verdict;
  they say nothing about whether `head-of-engineering`'s judgment is good — that's exactly the part only
  a live, attended run can tell you. Read its `ruling`/`body` text, not just which file it landed in.
- **`scripts/bus-boss-claude.sh`'s `claude -p --agent head-of-engineering` invocation** — checked against
  `claude --help` only, never run end-to-end before this. If `--agent` doesn't select
  `.claude/agents/head-of-engineering.md` the way its help text implies, this 4-line adapter is the single
  point of failure to fix; nothing else in the gated logic is implicated.
- **No boss-invocation timeout exists.** If the `claude -p` call hangs, the invoking terminal blocks — Ctrl-C
  it; nothing was written yet (§retry-safety), safe to re-run.
- A hung/killed run should always leave the lock releasable within a few seconds (`kill -0` staleness
  check, not a real `flock` — see residual below) and `to-boss.jsonl`/`from-boss.jsonl` byte-consistent;
  if a lock ever looks stuck longer than that, `rmdir ops/bus/.broker.lock` clears it by hand.

## How to stop it

There's nothing to stop mid-run other than Ctrl-C (safe — see retry-safety above) — the broker is not a
daemon and holds no state between invocations besides the mailbox files themselves. To stop USING it,
just don't invoke `scripts/bus-broker.sh` again. Nothing auto-starts it (gated: `TestGBUSg`/`TestGBUSh`).

## Residuals, named not hidden

- **Lock is `mkdir`+pid+`kill -0`, not a real fd-backed `flock`** (macOS `/bin/sh` has no `flock(1)`).
  Same observable guarantee under the SIGKILL restart-safety gate; theoretical PID-reuse gap is unclosed
  and untested (forcing real PID wraparound in a fixture was judged disproportionate by both builder and
  reviewer).
- **`jq` dependency** for all JSON I/O — present on this box, not independently confirmed durable.
- **No boss-invocation timeout.** Build-phase call, not mandated by the contract.
- **Concurrent-invocation lock contention is untested** — two real broker processes racing on the same
  `--dir` at a precise instant. Recorded as a gap by both reviewer phases, not gated (flaky-by-nature to
  force deterministically).
- **Blank `to-boss.jsonl` lines are silently skipped** (neither answered nor escalated) — not specified
  either way by the contract; a reasonable default, not exercised by any gate.
- Full accounting: `REPORT-bus-broker.md`'s `## HOLES`, `REVIEW-bus-broker.md`, `REVIEW-bus-broker-acceptance.md`.
