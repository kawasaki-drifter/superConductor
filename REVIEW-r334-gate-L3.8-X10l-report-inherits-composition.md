# REVIEW r334 — gate `gates/L3.8` X10l: report inherits composition, mutant written and run

*Arc 5, reviewer slot 2 ("the reviewer session that runs immediately before the builder"). Acceptance
debt check first (`ops/conductor/ADDENDUM.md` §2 for this slot, step 1): `gates/L3.8`'s own mutant
inventory matched its gate count going into this round (18 mutants, 18 gates excluding X10k, which
r333 correctly left unmutanted — no debt there). Step 2: only ONE unit was RED-and-waiting for the
builder (X10k, from `REVIEW-r333`). Fewer than two, so this round authors another — `CONTRACT.md` §3's
own recorded hole, "X10's own report-inheritance... not separately gated here," on code that already
exists.*

## What I did

Closed `gates/L3.8/CONTRACT.md` §3's "X10's own report-inheritance" hole, recorded when X10 was first
authored (2026-10-11 evening): X7 proves `/v1/report` inherits the base span shape and the bait-it
property for the GENERIC question, but nothing re-points X7's check at the compose-triggering question
through `/v1/report` specifically — so a compose-step regression reachable only through `streamReport`'s
own `agent.AssembleExplanation` call site (`cmd/scd/verbs.go:1118-1119`) would not be caught by any gate
in this unit.

1. **Wrote `gates/L3.8/g_l38_x10l_report_inherits_composition_test.go`** —
   `TestGL38X10l_ReportInheritsComposition`, a real `/v1/report` round trip with `l38ComposeQuestion`
   (the same compose-triggering question X10a-k already use), asserting X10(a)'s composition-happened
   check (span count below claim count) and X2/X3's bait-it check, both on the report verb specifically.
2. **Amended `gates/L3.8/CONTRACT.md`**: new §2 table row (X10l), §3 hole closed (with the reasoning for
   why it's measured GREEN rather than RED — see below), a real mutant recorded in §5 (not a shape — see
   below), §7 change log.
3. **Measured, not assumed, before freezing anything**: ran the new test against the unmutated tree
   first. It is GREEN today — `streamReport` and `streamAnswer` already share one `composeFunc` wiring
   (`cmd/scd/verbs.go:987` and `:1119` both call `e.composeFunc(ctx, model)`), so this is **acceptance on
   already-built code**, the same precedent X10d/X10e recorded ("real regression guards for the
   composed-output state, not required to start red").
4. **Because the code already exists, wrote and ran a REAL mutant this round**, not a deferred shape
   (`gates/L3.8/mutants/x10l-report-composition-disabled.sh`/`.gate`): passes `nil` as `streamReport`'s
   own `ComposeFunc` argument only, leaving `streamAnswer`'s call site untouched —
   `services/agent/compose.go:30`'s own documented contract ("nil ComposeFunc disables composition
   entirely") turns this into exactly the "wired into `/v1/ask`, forgotten on `/v1/report`" regression
   shape the hole named — a realistic bug (two independent call sites, nothing forces them to stay in
   sync), not theatre.
5. **Verified the mutant correctly, via a temp commit and revert (never left on HEAD)**: the unit's own
   harness clones from `HEAD` (`l38CloneHEAD`), so a working-tree-only edit is invisible to it. Committed
   the mutation, ran the tests, then reverted with a second commit restoring the original line byte-for-
   byte (confirmed via `git diff` against the pre-mutation commit — empty). Both temp commits are local,
   unpushed (this repo is 2846 commits ahead of `origin/main` and none of this session's commits have been
   pushed).

## Verified, foreground, to completion

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGL38X10l_' -v ./gates/L3.8/...       PASS (unmutated tree)
# temp-commit the mutant, then:
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGL38X10l_|TestGL38X10a_|TestGL38X7_' -v ./gates/L3.8/...
    --- FAIL: TestGL38X10l_ReportInheritsComposition   (5 spans for 5 claims — no merge, report verb)
    --- PASS: TestGL38X10a_CompositionHappensAtScale   (unaffected — /v1/ask sibling)
    --- PASS: TestGL38X7_ReportCarriesSpansAndBaitStillCaught (unaffected — report's OWN pre-existing gate)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.8/...                               17 PASS, 2 FAIL
    (X10k — pre-existing, unbuilt, r333's own recorded state; X10l — this mutant. No other gate moved.)
# revert the mutant (second commit, verbs.go confirmed byte-identical to before), then:
gofmt -l gates/L3.8/g_l38_x10l_report_inherits_composition_test.go                       clean
CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...                                          clean
CGO_ENABLED=1 go build -tags gate ./gates/...                                             clean
CGO_ENABLED=1 go build ./...                                                              clean
sh scripts/citations.sh --check                                                           violations=0
sh scripts/lineage.sh --check                                                             violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                        ok
just tripwire                                                                             deterministic subset GREEN
```

**Note on `just tripwire`:** it reported RED once mid-round (`gates/L2.3`'s orphan-scratch/SE-custody
tests, resource contention from what the process list shows is at least one OTHER live `scd`/gate-probe
process on this box right now — `pgrep -fl scd` turned up five extra, unrelated runs in `/tmp`). This
was not caused by anything in this round's own diff (a Go source one-liner cannot mount or orphan a
disk image) and cleared on its own; re-run some minutes later came back GREEN, reproducing `justfile`'s
own documented precedent for this exact failure mode ("the reviewer on `gates/D0` and the builder on
`gates/wire`, two different packages, same cause... diagnosable at all because the runner refused loudly
rather than misreading the lock as a failing mutant"). Named here rather than silently waited past,
per this file's own discipline against treating a flake as nothing.

## Builder's HOLES

No new builder round since `REVIEW-r333`/`fec6e3e34` — this slot runs immediately before the builder,
per the arc-slot-2 shape. Nothing new to resolve or defer this round.

## Where the builder/prior reviewer was right

`REVIEW-r333`'s discipline of recording a mutant as a SHAPE rather than a runnable file when the
baseline gate is not yet green (X10k) is the reason this round's own X10l mutant is written AS a runnable
file rather than deferred the same way: X10l's gate is green on the UNMUTATED tree (unlike X10k), so
writing and running its mutant now carries none of the INCONCLUSIVE-baseline risk r333 named — the two
cases are genuinely different, and r333's own reasoning is what let me tell them apart without having to
re-derive it from scratch.

## My own errors, named

**I briefly left an uncommitted mutation sitting in the shared working tree** (`cmd/scd/verbs.go`,
between discovering that `l38CloneHEAD` clones from `HEAD` — so a working-tree-only mutation is invisible
to the harness — and committing it so the clone would see it). This repo's own build log is explicit that
concurrent sessions share this exact working directory (the `scd`/gate-probe processes `pgrep` turned up
mid-round were not mine), so an uncommitted product-code mutation sitting in the tree for any length of
time is a real hazard to whatever else is reading it, not a hypothetical one. Caught and reverted before
it could matter, but the sequencing should have been: commit the mutant immediately after writing it,
never author-then-pause with it only in the working tree. Recorded so the next person doing a same-tree
mutant verification (rather than `scripts/mutants.sh --apply-all`'s own isolated sequencing) commits
first, checks second.

**First attempt at verifying the mutant used `go test` without `-count=1`** and got a stale cached PASS
even with the mutation committed — the exact caching failure mode `justfile`'s own `gates` target comment
already documents ("any gate whose referent is an artefact outside its own package's dependency graph...
is cacheable-STALE") for precisely this unit's own clone-and-boot-a-subprocess tier. Re-ran with
`-count=1` and got the true, correct RED. Named because it is the same mistake that comment already warns
about, by name, and I made it anyway on the first pass.

## Next

The builder has one unit waiting (X10k — add the `"crossmerge"` scripted-canary branch
`CONTRACT.md` §2a case 3 already freezes). Once X10k is green, the next acceptance pass writes
`x10k-any-passage-backs-admitted.sh`/`.gate` (shape frozen, §5) and runs the full `--apply-all gates/L3.8`
sweep, now 19 gates deep with X10l's real mutant folded in (20 mutant files once X10k's lands).
