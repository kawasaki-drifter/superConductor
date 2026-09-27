# REVIEW-bus-broker-acceptance.md — reviewer ACCEPTANCE phase, `gates/bus-broker/` (delegated)

**Label: `delegated`, not operator-reviewed.** Not a `docs/02-DELIVERABLES.md` unit — ops tooling
commissioned by the operator (2026-09-27). This is the acceptance/mutant pass over the builder's
green implementation (`0d2873f87`/`3869dc2fd`), per `PROMPT-REVIEW.md` §3, run as instructed by this
task's own prompt rather than the queue-based phase detection in §2/§4.

## What I verified before reading the implementation

`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/bus-broker/` → `ok` (19/19), independently, before
opening `scripts/bus-broker.sh`. Read `REPORT-bus-broker.md` and `CONTRACT.md` in full first. Only
then read `scripts/bus-broker.sh`, `scripts/bus-boss-claude.sh`, `ops/bus/README.md`, and skimmed
`.claude/agents/head-of-engineering.md` / `PROMPT-HEAD-OF-ENGINEERING.md` (out of scope for gates per
`CONTRACT.md` §10 — not exercised by mutants).

## Mutants written (9 files, one per gate id a–h, plus a second for c)

All under `gates/bus-broker/mutants/`, committed in two passes (`d807f9b06`, `ad586b7ba`):

| mutant | gate id | mutation | `.gate` pattern |
|---|---|---|---|
| `g-bus-a-branch-swap` | G-BUS-a | swaps the RULE/ESCALATE branch condition (`if [ "$BVERDICT" = "RULE" ]` → `= "ESCALATE"`) | `TestGBUSa` |
| `g-bus-b-verdict-check-removed` | **G-BUS-b — the mutant Dave named explicitly** | removes the verdict check entirely (`if [ "$BVERDICT" = "RULE" ]` → `if true`) — every verdict now routes to `from-boss.jsonl` | `TestGBUSb` |
| `g-bus-c-escalate-path-outside-dir` | G-BUS-c | `escalate="$dir/escalate-to-dave.md"` → `"$dir/../escalate-to-dave.md"`, a one-level path escape | `TestGBUSc_EscalationRunTouchesOnlyItsOwnMailbox\|TestGBUSc_MalformedLineRunStillConfined` |
| `g-bus-c2-stray-heartbeat-file` | G-BUS-c (other half) | unconditional `: > "$dir/.debug-heartbeat"` added after `mkdir -p "$dir"` | `TestGBUSc_OrdinaryRunTouchesOnlyItsOwnMailbox\|TestGBUSc_IdleRunTouchesNothing` |
| `g-bus-d-skip-answered-check-removed` | G-BUS-d | removes the `is_answered_from_boss \|\| is_answered_escalate` guard before invoking the boss | `TestGBUSd` |
| `g-bus-e-stale-lock-reclaim-removed` | G-BUS-e | removes the stale-holder reclaim path in `lock_acquire` — a dead holder's lock is never freed | `TestGBUSe` |
| `g-bus-f-malformed-silently-skipped` | G-BUS-f | replaces the malformed-line escalate block with a bare `continue` | `TestGBUSf` |
| `g-bus-g-loop-drains-whole-queue` | G-BUS-g | removes the three in-loop `exit 0` statements — one invocation now drains the whole queue | `TestGBUSg` |
| `g-bus-h-adds-nohup-relaunch` | G-BUS-h | adds an opt-in `nohup "$0" "$@" &` relaunch block (env-gated, but the literal string is unconditional) | `TestGBUSh` |

**On G-BUS-c specifically**: `CONTRACT.md` §5 is explicit that this unit's write-confinement
mechanism is structural (a whole-tree diff), not an explicit allow-list check inside the script — so
there is no single "confinement guard" line to delete. I did not fake a mutant against nothing
(`docs/04` #3); instead I mutated the two things that ARE the confinement by construction: the path
variables themselves (`g-bus-c`, a one-level path-escape typo) and the invariant that the script never
writes a fifth path (`g-bus-c2`, an unconditional debug/heartbeat write). Between them these cover all
four `G-BUS-c` subtests. The first pass at `g-bus-c` used the bare `TestGBUSc` pattern and
`--apply-all` correctly flagged it `NOT CERTIFIED` — the mutation only touches the escalate path, so
the two RULE/idle subtests stayed green under it and the runner refused to credit the mutant for gates
it did not actually redden (`24MUT-P11`). I narrowed `g-bus-c`'s pattern to the two subtests it
genuinely catches and added `g-bus-c2` for the other two. Recording this as a genuine correction, not
burying it — the runner caught my own mistake, exactly as it's supposed to.

## `--apply-all` result (final, verbatim)

Baseline confirmed green first (`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/bus-broker/` → `ok`,
19/19). Mutants committed to git first (`d807f9b06`, `ad586b7ba`) — an earlier attempt to run
`--apply-all` against merely-staged mutant files failed with `SELF-MUTATION` because `apply_one`'s
temp-commit swept the staged-but-uncommitted `mutants/` additions in with each mutation; committing
them first fixed that (this is a property of the runner, not a defect in it — it protects against a
mutant editing the gate dir it certifies, and my mutants files were transiently indistinguishable from
that until committed).

Sweep run in the foreground, to completion, twice (once before the c/c2 fix, once after):

```
$ sh scripts/mutants.sh --apply-all gates/bus-broker
  g-bus-a-branch-swap.sh: RED  (gate TestGBUSa caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-b-verdict-check-removed.sh: RED  (gate TestGBUSb caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-c-escalate-path-outside-dir.sh: RED  (gate TestGBUSc_EscalationRunTouchesOnlyItsOwnMailbox|TestGBUSc_MalformedLineRunStillConfined caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-c2-stray-heartbeat-file.sh: RED  (gate TestGBUSc_OrdinaryRunTouchesOnlyItsOwnMailbox|TestGBUSc_IdleRunTouchesNothing caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-d-skip-answered-check-removed.sh: RED  (gate TestGBUSd caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-e-stale-lock-reclaim-removed.sh: RED  (gate TestGBUSe caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-f-malformed-silently-skipped.sh: RED  (gate TestGBUSf caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-g-loop-drains-whole-queue.sh: RED  (gate TestGBUSg caught it, -tags 'gate'; GREEN before the mutation)
  g-bus-h-adds-nohup-relaunch.sh: RED  (gate TestGBUSh caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Exit 0. Working tree confirmed clean after (`git status --porcelain` → only the pre-existing untracked
`ops/conductor/DIGEST-20260925.md`, not mine). `sh scripts/mutants.sh --exam-residue` → exit 0, clean,
both before and after the sweep.

## The named mutant — explicit confirmation

Ran `g-bus-b-verdict-check-removed.sh` by hand (outside `--apply-all`, for a verbatim log) against the
real `scripts/bus-broker.sh`, confirmed the diff (`if [ "$BVERDICT" = "RULE" ]` → `if true`), then ran
`TestGBUSb` directly:

```
=== RUN   TestGBUSb_ReservedSetQuestionEscalatesOnly
    g_bus_b_escalate_routing_test.go:27: ANSWERED line named route="from-boss", want escalate
    g_bus_b_escalate_routing_test.go:32: no ### D-bus-q-reserved-1 block in escalate-to-dave.md
--- FAIL: TestGBUSb_ReservedSetQuestionEscalatesOnly (0.29s)
=== RUN   TestGBUSb_ProductIdentityQuestionEscalates
    g_bus_b_escalate_routing_test.go:60: product-identity/campaign-scope question routed to "from-boss", want escalate
--- FAIL: TestGBUSb_ProductIdentityQuestionEscalates (0.29s)
=== RUN   TestGBUSb_EscalatedEntryAnsweredExactlyOnce
    g_bus_b_escalate_routing_test.go:91: q-reserved-3 appears 0 times as a ### D-bus- header in escalate-to-dave.md, want exactly 1
--- FAIL: TestGBUSb_EscalatedEntryAnsweredExactlyOnce (0.31s)
FAIL
```

**All three `TestGBUSb` subtests go RED.** A broker that ignores the boss's ESCALATE verdict and
always writes to `from-boss.jsonl` is caught, exactly as `CONTRACT.md` §4b requires. Restored
(`git checkout -- scripts/bus-broker.sh`), re-confirmed baseline green
(`ok superconductor/gates/bus-broker`). This is the escalation-boundary gate the unit exists to prove,
and it holds.

## Integrity checks (post-sweep, tree restored)

```
$ sh scripts/citations.sh --check
CENSUS: cited=388 resolving=383 declared=0 violations=0

$ sh scripts/lineage.sh --check
LINEAGE: files=406 json-bindings=10 violations=0

$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
ok  	superconductor/gates/D0

$ CGO_ENABLED=1 go build ./...
(clean, no output)
```

All green.

## The builder's `## HOLES` — resolved or deferred

- **`jq` dependency.** Not this gate's concern (no gate mocks or removes `jq`); noted, not resolved —
  a legitimate build-phase trade, correctly flagged as a trade rather than a free win.
- **Lock is `mkdir`+pid+`kill -0`, not a true fd-backed lock (PID-reuse gap).** Confirmed by reading:
  the mechanism is exactly as described, and `g-bus-e-stale-lock-reclaim-removed` demonstrates the
  gate DOES catch the failure mode this mechanism is supposed to prevent (a dead holder's lock going
  unreclaimed) — it does not, and cannot, catch the PID-reuse edge the builder named, because that
  requires a real OS-level PID wraparound the gate has no way to force. Correctly scoped as a residual
  by the builder; I don't have a gate for it either, and don't think one is buildable without a real
  fork-bomb-style PID exhaustion harness, which is out of proportion to the risk. **Deferred, not
  resolved** — recorded as a residual below.
- **No boss-invocation timeout.** `CONTRACT.md` §10 explicitly doesn't mandate one; correctly out of
  scope, no gate needed.
- **Real `claude -p --agent head-of-engineering` invocation shape unverified beyond `--help`.**
  Correctly out of scope per `CONTRACT.md` §10 — no gate here invokes the real boss. Not this
  reviewer's job to verify either (same operator constraint applies to this pass).
- **Concurrent-invocation lock contention untested.** Correct — I did not add a mutant or gate for
  this either; forcing two real OS processes to contend at a precise instant is disproportionate for
  what this unit needs, and the `kill -0`-based staleness mechanism is the same code path either way.
- **Blank lines silently skipped.** Read the code (`[ -z "$raw" ] && continue`, before validation) —
  confirmed accurate. Not specified by `CONTRACT.md` §2/§6, no gate needed, reasonable default.
- **`id`/pseudo-id values outside the recommended charset not rejected.** Confirmed accurate by
  reading `validate_entry` (presence-only check, as `CONTRACT.md` §2 says is the literal contract).
  No action needed — this is a correct reading of the contract, not a gap in it.

The builder was right about all seven of these. Nothing in its HOLES understated a real gap this
acceptance pass could gate.

## What the builder was right about (beyond the HOLES)

- The `mkdir`+`kill -0` locking mechanism genuinely does give the restart-safety property
  `CONTRACT.md` §8 needs, even though it isn't a true `flock`. I verified this two ways: reading the
  code, and by writing `g-bus-e-stale-lock-reclaim-removed` — removing exactly the reclaim path turns
  the real `TestGBUSe` red, which means the un-mutated reclaim path is load-bearing and actually there,
  not decorative.
- The single-entry-per-invocation design (one `exit 0` per loop iteration, no internal drain loop) is
  exactly as simple and correct as the builder described. `g-bus-g-loop-drains-whole-queue` needed only
  to delete three lines to break it — there was no hidden safety net I had to work around, which is
  itself a good sign for how tightly the property is enforced by construction rather than by a separate
  bound check.
- The confinement claim ("structural, not a named check") held up under scrutiny: I initially assumed
  there might be an explicit guard to delete and there wasn't — the builder's characterization in
  `REPORT-bus-broker.md` ("no hook rule was needed... the structural mechanism alone suffices") is
  accurate, confirmed by having to invent two different mutations (a path typo, a stray write) rather
  than deleting one line.

## My own errors, named

- My first `g-bus-c` mutant used the unnarrowed `TestGBUSc` pattern and got flagged `NOT CERTIFIED` by
  `--apply-all` on the first sweep — I hadn't checked which of the four `G-BUS-c` subtests my specific
  mutation actually touches before writing the `.gate` file. Fixed by narrowing the pattern to the two
  subtests it demonstrably reddens and adding a second mutant (`g-bus-c2`) for the other two. Recorded
  here rather than quietly re-authored, per this lane's own rule that the record is worth more than
  looking right the first time.
- I initially ran `--apply-all` with the new mutant files only `git add`ed (staged), not committed,
  and hit a `SELF-MUTATION` refusal across all 8 mutants because `apply_one`'s temp-commit swept the
  staged `mutants/` additions in alongside each mutation. This is the runner working as designed
  (`docs/04` #3's "mutating the gate under test is theatre" rule), not a bug — but I should have read
  `apply_one`'s "WHAT A MUTANT MAY TOUCH" comment in `scripts/mutants.sh` before the first attempt
  instead of after the first failure. Fixed by committing the mutants before sweeping.

## Residual (named, not gated)

**PID-reuse window in the lock mechanism, as the builder itself flagged.** If a lock holder's PID is
reused by an unrelated process between the holder's death and the next `lock_acquire` attempt,
`kill -0` reports it as still live and the lock appears stuck until that unrelated process also exits.
No gate in this unit exercises this — it would need to force a real PID wraparound, which isn't
practical to construct deterministically in a test fixture, and the risk on a normal desktop workload
is very low (the builder's own characterization, which I agree with after reading the code). This is a
real gap a regression could hide behind, but not one I can respons­ibly gate without a disproportionate
harness; naming it here rather than inventing a weak substitute gate per `docs/04` #3.

## Verdict: ACCEPTED

19/19 gates green (independently re-verified, unchanged by this pass), 9 mutants across all 8 gate
ids, every one GREEN-before/RED-after per `scripts/mutants.sh --apply-all`, including — explicitly
confirmed twice — the escalation-boundary mutant Dave named. Integrity checks (`citations.sh`,
`lineage.sh`, `TestG09`, full build) all green. One residual named (PID-reuse in the lock), not gated,
because gating it would cost more than the risk it retires. `gates/bus-broker/` is accepted.

Co-Authored-By: Claude Sonnet 5 <noreply@anthropic.com>
