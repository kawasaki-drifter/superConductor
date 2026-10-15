# REPORT-CODE-b82

**Tree:** `surface/code`. **Phase:** builder, round 82. **Starting point:** `HEAD` at `79fc0163d`
(`REVIEW-CODE-r85.md`), working tree dirty with b81's uncommitted build in `services/agent/loop.go`,
`services/codeagent/check.go`, `eval/code_bakeoff.py` (originals backed up at `.wip-parked/b81-backup/`
by the operator's hand). Committed this round as `ef023218d`.

## Assignment, per the ADDENDUM and `REVIEW-CODE-r85.md`

"Builder b82: that is YOUR work in progress — run the gates, finish it, write the report, COMMIT in
this round. Never discard it." The work in progress is `24CODE-P62` items 1+2 (gated r84, `gates/code/
g_code_bc_bd_test.go` widening + new `gates/code/g_code_bi_test.go`) and `24CODE-P55` (gated r84,
`gates/code-eval/g_ceval_i_boot_wait_test.go`).

## What b81 had built, and what this round finished

- **loop.go** — `windowEditArgs`/`editDataWindowRef`: windowing an older exchange now touches only an
  `edit` op's own `data` field, leaving `op`/`path`, the `ops` array shape, and every non-`edit` tool's
  arguments untouched. Complete as b81 left it — verified correct by direct inspection and a disposable
  scratch unit test (`services/agent/zzscratch_test.go`, written, run, and deleted before commit;
  `git status --porcelain -- services/agent` confirmed clean after) that calls `windowEditArgs`
  directly on a non-edge, "middle" case and confirms `path`/`op` survive byte-for-byte while `data` is
  replaced.
- **check.go** — `wrapperFor`'s three success branches (`python.syntax`, `python.unittest`,
  `python.run`) each gained one `print` before `sys.exit(0)`, so a passing check's reply carries a real
  diagnosis instead of silence. Complete as b81 left it.
- **code_bakeoff.py** — b81 had added `wait_for_code_serving` (the function `G-CEVAL-i` gates) but
  **had not wired it into `run_entrant`** — the real-run boot path at line ~736 still ran the old
  one-shot `GET /v1/code` query, i.e. `24CODE-P55`'s own regression was still live even with the new
  function sitting unused beside it. This round wired it in: `run_entrant` now calls
  `wait_for_code_serving(base, token, tag, CODE_SERVE_WAIT_BUDGET_S)` in place of the single query, and
  a `_boot_failure` row's note now names both the elapsed wait and the last body observed, per
  `CONTRACT.md` §0b. `CODE_SERVE_WAIT_BUDGET_S = 300` is a new constant — a generous, explicitly
  unmeasured bound (no recorded measurement of gemma4:31b-it-qat's actual cold-load time exists in
  `ops/CODE-EVAL-evidence/`), consistent with §0b's own text that `budget_s`'s real-run value is left to
  the builder.

## Gates run

```
$ CGO_ENABLED=1 go build ./...                                               clean
$ gofmt -l services/agent/loop.go services/codeagent/check.go                clean
$ CGO_ENABLED=1 go vet ./services/agent/... ./services/codeagent/...         clean
$ python3 -c "import ast; ast.parse(open('eval/code_bakeoff.py').read())"    clean
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCodebi -v ./gates/code/...        3/3 PASS
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalI -v ./gates/code-eval/...   3/3 PASS
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...                       ok (35.7s), no rot
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/...                 see below
```

`24CODE-P62` item 2 (`G-CODEbi`) and `24CODE-P55` (`G-CEVAL-i`), full subtests and full
`gates/code-eval` suite: **all green, no rot.**

`24CODE-P62` item 1 (`G-CODEbc` widening): **one subtest fails** —
`TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte`. Analysed below; not a product
defect.

## A gate defect found, not routed around (per this role's §3)

`TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte` sends three successive `edit`
calls (paths `nc-file-a.txt`, `nc-file-b.txt`, `nc-file-c.txt`). Its verification switch over the final
request's `edit` tool calls has an explicit `case` only for the newest path (`ncEditPath[2]`) and the
very oldest (`ncEditPath[0]`); any other path value — which is exactly where the untouched, correctly-
windowed **middle** edit (`ncEditPath[1]`, `"nc-file-b.txt"`) lands — falls to `default` and is reported
as `FAILED ... windowing changed an edit's own "path" to an unrecognized value`.

Measured, not assumed, that the product is correct: a disposable scratch test
(`services/agent/zzscratch_test.go`, written and deleted this round, see above) calling
`windowEditArgs` directly on `{"op":"create","path":"nc-file-b.txt","data":"XXXXXXXXXX"}` returns
`path` and `op` byte-for-byte unchanged and `data` replaced by the reference marker — i.e. the exact
property the widening is supposed to certify holds for the middle edit too; the gate's own switch
statement simply never added a case for it. Per this role's rule 3 ("if a gate is wrong, say so with
the argument, in your report, and stop — do not route around it"), **this gate's switch is not mine to
edit**, and I made no product change to force it green (there is no correct product behavior that would
make a correctly-preserved `"nc-file-b.txt"` match a case the switch doesn't have). Left RED, named here
for the reviewer: the fix is adding `case ncEditPath[1]:` (or treating any non-newest, non-corrupted
path the same as `ncEditPath[0]`'s branch) to the switch in `gates/code/g_code_bc_bd_test.go`.

This is the only gate failure attributable to this round's work. `TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth`
and the rest of `G-CODEbc`/`G-CODEbd` (the pre-widening subtests) remain green.

## Pre-existing, unrelated failures observed in the same full-suite run (not this round's)

Running the full `./gates/code/...` with `gate livegate` also surfaced two already-known-RED tests from
r85's own widening of `24CODE-P65` (`TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue`,
`TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue`) — r85's own report records these as
intentionally RED, unfixed, unrelated to b81/b82's diff (confirmed: this round's `check.go` diff only
touches the three success branches, never the failure-extraction reverse-scan `24CODE-P65` exercises).

Also observed once: `TestGCodes_ZeroizeDestroysAnOpenMirror` failed with "scd did not come up (sealed
mission + op-pubkey)" / a scratch volume busy and in use by another process — this is the shared-machine
contention the ADDENDUM names ("one machine, two loops... a sweep cannot share the machine with another
lane's fixture boot"), not a regression from this round's three-file diff (nothing touched seals,
mounts, or zeroize). `just tripwire` itself FAILED once on the same kind of contention and then ran
clean GREEN on an immediate retry with no code change in between — recorded as an observed flake, not
investigated further (out of this round's scope, matches precedent already named in the ADDENDUM).

## Post-commit checks

```
$ sh scripts/citations.sh --check                                    → violations=0 (cited=460 resolving=455)
$ sh scripts/lineage.sh --check                                       → violations=0 (files=453 json-bindings=9)
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
$ just tripwire                                                       → deterministic subset GREEN (second run; first run hit the
                                                                          scratch-volume contention noted above)
```

Per `ops/conductor/ADDENDUM.md` §0's `24CODE-P29` rule: no mutant was added or edited this round (none
of the three files touched are `gates/**`), so `sh scripts/mutants.sh --verify-applies gates/code` is
not owed by this commit — that stays the reviewer's next-round obligation once it reviews this one.

## What this round did NOT do

- **Fix the `G-CODEbc` widening gate's switch bug** — not builder's to touch; named above for the
  reviewer.
- **`D-C15`'s two new gates** (edit-reference-text shape; tool-less summary turn at step cap) — the
  hand's own ordering puts these after b82's commit lands, i.e. next round's, and they are ungated
  (reviewer work).
- **`24CODE-P62` item 3** (the live one-task gate) and **run-4** — both still wait on items 1+2 being
  reviewed/accepted, not merely built.
- **Deleting `.wip-parked/b81-backup/`** — the three `.bak` files are now redundant (their contents are
  committed, improved, and verified), but removing another lane's parked artifact wasn't asked of this
  round; left untouched.

## HOLES carried forward (unchanged from `REVIEW-CODE-r85.md`)

- **`python.run` sibling-import parity**, **`python.syntax`'s own raise shape under D-25's sanitizer**,
  and **b79's multi-line-exception-message limitation**.
- **`G-CEVAL-i`'s own scope** — froze and gated only `wait_for_code_serving` itself; this round supplied
  the wiring `run_entrant` needed (§0b named this as explicitly left to the builder), not a widening of
  the gate.
- **The new `G-CODEbc` widening subtest's switch bug** (above) — reviewer's to fix.
- **`D-C15`** — two new loop properties ruled on this build, not yet gated.
