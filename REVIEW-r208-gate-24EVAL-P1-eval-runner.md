# REVIEW r208 — gate `24EVAL-P1`, the sanctioned eval runner (step 1 of the P21 cycle order)

**Lane:** reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4). Picks up at HEAD
(`208733ab4`, "24EVAL-P1 sanctioned eval runner spec+queue... + P21 cycle order set").

## Why this unit, this round

`ops/conductor/DECISIONS-PENDING.md` had no `## OPEN` items — both `D-18` and `D-19` are ruled. The newest
commit sets an explicit four-step cycle order under the P21 pin: **(1) build the eval runner, (2) re-derive
the compromised `D-18` chain via it, (3) run the 120-control instrument via it, (4) Phase 2.** Step 1 has no
`gates/` directory yet and `BUILD-QUEUE.md`'s own `Q-24EVAL-P1` row says "Reviewer red gate first" — this is
squarely §4 (GATE THE NEXT UNIT), and it is what the operator's own most recent word names as next. I did
not touch `D-19`'s separate bound reviewer obligation (a `guard-paths.sh` deny-case for
`decisions-log.md`) — real, delegated, and reviewer-owed, but not named in "this cycle's order"; I'm
recording it here so it isn't lost, not deciding it's lower priority than it is.

## What I did

Wrote `gates/eval-runner/`: `CONTRACT.md` (the frozen CLI surface, registry schema, and all eight EV
properties, authored from `docs/design/eval-runner.md` before reading — there was nothing to read,
`scripts/eval-run.sh` does not exist) plus nine test files (`g_ev0` cannot-answer, `g_ev1`…`g_ev8`) and
`helpers_test.go`. 30 test cases across 22 functions. Every gate runs the REAL `sh scripts/eval-run.sh`
against a throwaway `--root` git repository it builds itself (never the real tree), with a stubbed `ollama`
on `PATH` and, for EV4, two real `httptest` loopback servers standing in for "the ollama endpoint" and "a
forbidden host" — no gate reads or greps the runner's source.

**`--apply-all` cannot run yet** — `gates/README.md`'s own rule: mutants are written against the
implementation at acceptance, and there is no implementation. This round's own verification is that every
gate is compiled (`go vet -tags gate`, clean) and RED for the correct, honest reason:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/eval-runner/...
```
all 22 functions / 30 cases fail with `the runner under test is missing: stat .../scripts/eval-run.sh: no
such file or directory` — not a fixture bug, not a panic, the one failure mode `gates/README.md` calls the
correct starting state. The fixture machinery itself (real git repo init/config/commit, the stub `ollama`,
the seeded eval scripts) runs clean before that point, so a future red-to-green transition will be measuring
the runner, not tripping over the harness.

Integrity checks after the commit: `scripts/citations.sh --check` → `violations=0`; `scripts/lineage.sh
--check` → `violations=0`; `gates/D0` `TestG09` → `ok`.

## An error I caught in my own CONTRACT before it became a gate

First draft of EV4 (§5) scoped the proxy carve-out to "loopback broadly" — `no_proxy=127.0.0.1`. Writing the
actual test exposed the hole immediately: my own fixture's "forbidden host" server *also* has to run on
loopback (there is no other portable way to stand up an HTTP server in a Go test), so a loopback-wide
carve-out would have exempted the thing the gate exists to refuse — the gate would have measured nothing.
Fixed before any test file existed: `no_proxy` is scoped to exactly `$OLLAMA_HOST`
(`127.0.0.1:11434` default), and the gate asserts the "not-`$OLLAMA_HOST`, still-loopback" case specifically,
not merely a same-host control. Recording this because `docs/03` says to, not because it's dramatic — it's
the kind of mechanism-vs-property gap this method exists to catch, and this time it got caught at CONTRACT
time instead of at a mutant finding it borrowed from `docs/04`.

## Builder's `## HOLES`

None to resolve — this is a fresh gate-authoring round (§2 case C: newest unit not yet started), not an
acceptance. Nothing was built to hand back holes from.

## What's frozen, for the builder

`CONTRACT.md` §0's CLI table (`--eval`/`--out`/`--root`, the three exit codes, the `REFUSED <reason>` /
`CANNOT ANSWER` / `STARTED run=<id>` line shapes), §1's registry schema (read from HEAD, not the working
tree — this is EV1's own half of the `24CONF-P21` fix, applied to registration itself), and §8's header line
order including the `EXIT:`/`END:` completion marker every EV4/EV7 gate keys off. Departing from any of these
without a recorded reason here is a gate change, not a builder judgment call, per `gates/README.md`.

## Next

Builder: green `gates/eval-runner`. Then this round's step 2 (re-derive the `D-18` re-grade via the runner,
a separate context) and step 3 (the 120-control instrument on the clean pair) become possible for the first
time since `HOLE-1` stalled them.
