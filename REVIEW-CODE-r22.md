# REVIEW-CODE-r22 — close `24CODE-P10`'s stale ledger row; gate `24CODE-P3` item 3 (G-CODEr/G-CODEs)

**Tree:** `surface/code`. **Phase:** reviewer, round 22. **Starting point:** `cd435775c` (the auditor's
third conformance pass) at `HEAD`, dirty only with the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`AUDIT-CONFORM-2026-10-12C-CODE.md` found `24CODE-P10`'s own `OPEN-FINDINGS.md` row was never closed
even though both rulings it asked for completed in full inside `r17`/`r18` (gate RED, builder green,
mutant pass accepted, `H-code-j` discharged) — filed as `24CODE-P13` (MED, ledger hygiene), with the
auditor naming explicitly that "the reviewer lane holds `24CODE-P10`'s own status cell." That is
reviewer-lane bookkeeping, done first (§2 below). With no unit mid-build and no mutant sweep pending,
the phase for new work is §4 (gate the next unit): `r21`'s own "Next actionable work" named `24CODE-P3`
items (3)/(6) and `24CODE-P9`, all still ungated as of `b19`'s independent confirmation.

Read `gates/L3.9/CONTRACT.md` fresh (not from memory) before gating anything: its `§Holes` item 6 shows
`24CODE-P9`'s DETERMINISTIC half is already gated and accepted (`G-L39-C6h`, `r14`/`r15`/`b13`) — this
was not visible from `OPEN-FINDINGS.md`'s own `24CODE-P9` row text alone, which still reads as if nothing
had moved. The remaining RACE half is explicitly, and correctly, left ungated there: the prover's own
20000/500-trial goroutine races never reproduced it, and "this file does not invent a gate that cannot
be shown RED against the unfixed code" is the right call, not a thing to re-litigate with no new
reproduction this round. So `24CODE-P9` is not this round's gate. `§Holes` item 2 of the same file names
exactly where the remaining obligation goes: `24CODE-P3` item 3 ("the mirror root is in the boot sweep
and in zeroize's set"), "carried to `gates/code`." That is this round's gate.

## 2. `24CODE-P10`'s ledger row — closed

Independently re-verified before touching the row (not taken on `r17`/`r18`'s or the auditor's word
alone): `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v` —
`GCODEm_workspace_refuses_the_model_store_root`, `_refuses_the_app_root`, `_accepts_a_fresh_directory`,
`GCODEo_task_result_carries_the_open_session_id` all PASS against the current handler. (An initial
narrower `-run` against only those two subtests produced a FALSE FAIL on `GCODEo` — it compares against
a session id minted inside an earlier `t.Run` that the narrow pattern skipped, exactly the INCONCLUSIVE
shape `gates/code/CONTRACT.md`'s own change-log already warns about for this subtest; re-run with the
full `TestCode$` anchor, as the CONTRACT prescribes, and it passes clean. Noted here as my own near-miss,
not silently corrected.) Closed the row: `CLOSED 2026-10-12 (delegated, reviewer lane)`, citing `r17`/
`r18`'s commits and this round's re-verification. This is the third independent re-verification of the
same fact (`r21`'s incidental confirmation, the auditor's pass, now this one) — `24CODE-P13`'s substance
is discharged by this edit; its process-level recommendation (a mechanical commit-message/ledger check)
is not — that stays a `D-item` for whoever picks it up, not something this edit can mechanize.
`OPEN-FINDINGS.md` line count unchanged (408 before and after); `citations.sh --check` still
violations=0.

## 3. Gated: `24CODE-P3` item 3 — the mirror root in the boot sweep and in zeroize's set (C2)

Two new gates in `gates/code/CONTRACT.md`, each against the real, unmodified `cmd/scd/main.go` —
**no implementation read beyond what the existing C2/CONTRACT text already names** (`computeRoot`/
`ComputeHalf`'s own pattern, cited as the thing this unit must mirror):

- **`G-CODEr`** (`gates/code/g_code_sweep_test.go`, `//go:build gate`, no sealed mission needed — the
  boot sweep for the compute root runs before any mission is provisioned, so this one can too): plants
  an orphaned `<run-dir>/code/mirror-*` directory with a canary file (exactly what a SIGKILLed `scd`
  leaves — `closeSession`/`Mirror.Close` never ran), boots a fresh, plain `scd` against the SAME run
  dir, and asserts the canary is gone afterward. A control subtest (no orphan planted) asserts the boot
  is otherwise unaffected.
- **`G-CODEs`** (`gates/code/g_code_zeroize_test.go`, `//go:build gate && livegate` — a sealed mission
  needs a real RAM scratch, same split `gates/operator-runtime`'s `G-OPRT-a` already draws): boots a
  sealed `scd` with an operator pubkey (copying `bootSealedWithOperator`'s own shape rather than
  importing across gate packages), plants real content in a mirror directory AFTER boot (an open
  session's edits), fires a valid `/v1/operator/zeroize` grant over the real runtime trigger, and
  asserts the content is gone afterward — the EFFECT, never the `200` status alone.

Neither needs a race: both plant state deterministically and observe a single boot/zeroize, unlike
`G-CODEq`'s own named calibration risk.

```
CGO_ENABLED=1 go vet -tags gate ./gates/code/...                      clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...           clean
gofmt -l gates/code/g_code_sweep_test.go gates/code/g_code_zeroize_test.go   clean
go test -tags gate -run TestGCoder -v ./gates/code/
  an_orphaned_mirror_is_gone_after_a_fresh_boot:         FAIL (canary survives — RED, as intended)
  a_boot_with_no_orphaned_mirror_is_unaffected:          PASS (control)
go test -tags "gate livegate" -run TestGCodes -v ./gates/code/
  TestGCodes_ZeroizeDestroysAnOpenMirror:                FAIL (canary survives a 200 zeroize — RED)
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$'   ok, no rot
CGO_ENABLED=1 go build ./...                                           clean
sh scripts/citations.sh --check                                        violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                          violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

No mutant written this round — both are RED gates against already-shipped, unmodified code, nothing to
grade yet (`G-L39-C6h`'s own first round, `r14`, is the precedent for this exact shape).

## 4. The builder was right about

Not applicable this round — no builder report landed between `r21` and this round (`b19` is "no new
work," independently confirmed by the auditor's own re-run).

## 5. My own errors, named

The `GCODEo` false-fail from an over-narrow `-run` pattern, described in §2 — caught before it reached
any written conclusion, but worth naming per this role's own discipline rather than quietly re-running
until green.

## Next actionable work (named, not started this round)

- **`24CODE-P3` item 6** — `refs[]`/`check_id` carrying real values or the field absent (C8). Still
  ungated. Unlike item 3, this one touches the model boundary's own proposal shape and needs a decision
  about whether v1 ships without `refs[]` at all (CONTRACT already names this fork) — worth a `D-item`
  framing before gating, not a mechanical mirror of an existing pattern the way items 3/4/5 were.
- **The builder's fix for `G-CODEr`/`G-CODEs`** — most likely a `codeagent.MirrorHalf`-shaped function
  paralleling `knowledge.ComputeHalf`, wired into `main()`'s boot sweep and `shredHalves` composition
  alongside the existing compute-root calls. Not designed here — that is the builder's call; the gates
  above name the property, not the implementation.
- **The acceptance mutant pass for `G-CODEr`/`G-CODEs`** — reviewer instrument, blocked on the fix above
  landing green.
- **`24CODE-P9`'s race-only half** — correctly left ungated (see §1); re-check with a race detector if
  the eventual `G-CODEr`/`G-CODEs` fix happens to route mirror reads through `Mirror`'s own lock, per
  `gates/L3.9/CONTRACT.md §Holes` item 6's own suggestion.

## Commits

- `OPEN-FINDINGS.md` — closed `24CODE-P10`'s row (§2).
- `gates/code/CONTRACT.md` — added `G-CODEr`/`G-CODEs` entries, change-log row (§3).
- `gates/code/g_code_sweep_test.go`, `gates/code/g_code_zeroize_test.go` — the two new gates.
- This report.
