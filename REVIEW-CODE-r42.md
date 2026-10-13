# REVIEW-CODE-r42 — re-specify G-CEVAL-a per `24CODE-P31`, RED first

**Tree:** `surface/code`. **Phase:** reviewer, round 42. **Starting point:** `49ff7cdaa` (the operator's
hand filed `24CODE-P31`, ruling `24CODE-P30`, and withdrew the `codeeval` override — ledger/TODO/ADDENDUM
edits only, no code touched).

## Why this round exists

`24CODE-P30` (prover, pass ten, HIGH) measured the `codeeval`-tagged override's own go/no-go check —
`GET /v1/code/_codeeval_models` vs `SC_CODEEVAL_MODEL` — as tautological by construction: it compared
the override's echoed value against the exact variable the override had just been set to, in the same
process, so a `code` capability mis-provisioned to the wrong resident model while still validly booting
was invisible to it, unconditionally. `24CODE-P31` ruled the fault starts in this unit's own original
`gates/code-eval/CONTRACT.md` §0, which prescribed that lever in the first place: it changes a
diagnostic route's answer and binds no engine, while the real lever — `scripts/provision-loadout.sh`,
the product's own way of binding any roster entry — already existed and nothing checked it. The ruling's
own order: **reviewer amends the CONTRACT and G-CEVAL-a RED; builder removes the lever and builds the
real check; reviewer verifies the mutants one by one; the hand sweeps; only then does the hand start the
run.** This round is the first step.

## What I did

- **`gates/code-eval/CONTRACT.md`**: replaced §0 entirely (the old build-tag/env-var override lever is
  withdrawn, not kept alongside a new section) with the model-confirmation check `24CODE-P31` specifies:
  the attach-mode driver reads `GET /v1/code`'s own `model` field — populated by a real `e.bind`/
  `router.Serve` resolution — before every row, and refuses a row whose `--model` argument disagrees
  with it, before any `/v1/code/workspace` or `/v1/code/task` call is made. §2 (row schema) gains a
  `bound_model` field (read from the instance, never copied from `--model`) and the `refused` enum entry
  is broadened to name its second cause, distinguished by comparing `model` and `bound_model`. §4
  (G-CEVAL-a) rewritten to the three-part shape the ruling names: (a) matched entrant proceeds, (b)
  mismatched entrant refuses with both names recorded and no task run, (c) the withdrawn lever's absence
  (route 404, binary bytes clean of the literal env var name) — now asserted against the ordinary,
  untagged build only, since there is no second tag to build any more. Changelog entry recorded.
- **`gates/code-eval/g_ceval_a_override_isolation_test.go`** deleted — it gated the withdrawn lever and
  has no replacement-alongside; its `repoRoot` helper moved into `helpers_test.go` (shared across all
  four gate files, not duplicated) so G-CEVAL-b/c/d keep compiling.
- **`gates/code-eval/g_ceval_a_model_confirmation_test.go`** authored: three tests —
  `TestCeval_a_MatchedModelProceeds` (the non-vacuity control: a correctly-bound entrant is not refused
  by an over-eager or inverted comparison), `TestCeval_a_MismatchedModelRefuses` (the core assertion —
  one `--model gpt-oss:20b` attach run against a `-tags gate` fixture that actually reports
  `fixture-code` must refuse before running, record both names, and leave `steps`/`tool_calls` at 0),
  `TestCeval_a_control_CodeevalLeverAbsent` (the ordinary untagged build's binary contains no
  `SC_CODEEVAL_MODEL` string and 404s the withdrawn route). Reused `bootGateFixtureCode` from
  G-CEVAL-c's file (same package) rather than redeclaring it — caught a build failure from the first
  draft (`redeclared in this block`) and fixed it before this report, not after.

## RED, verified

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestCeval_a_' -v ./gates/code-eval/...
--- FAIL: TestCeval_a_MatchedModelProceeds     (row.bound_model="", want "fixture-code" -- not implemented)
--- FAIL: TestCeval_a_MismatchedModelRefuses   (terminal="answered", want "refused" -- no comparison exists)
--- PASS: TestCeval_a_control_CodeevalLeverAbsent (already true: an untagged build never had the route)
```

Both new behavioral assertions are honestly RED against `71cec7bc5` (`b41`) for the right reason:
`eval/code_bakeoff.py`'s `run_one_task` never calls `GET /v1/code` and never compares anything against
`--model` — a mismatched entrant runs exactly like a matched one today, which is precisely `24CODE-P30`'s
finding restated as an executable gate. The absence control (c) passes already, which is expected and
correct — the untagged build never registered the diagnostic route; the ruling's required DELETION of
`cmd/scd/codeeval_models.go`/`_stub.go`/the `main.go` hook is still the builder's work, named in the
CONTRACT, not forced green by this control alone.

Full suite, unaffected:
```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...   G-CEVAL-b/c/d unaffected, still PASS
CGO_ENABLED=1 go build ./...                                       clean
sh scripts/citations.sh --check                                    violations=0 (cited=428, resolving=423)
sh scripts/lineage.sh --check                                      violations=0 (files=454, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  ok
just tripwire                                                      deterministic subset GREEN
```

## What I did NOT do

- Did not touch `cmd/scd/codeeval_models.go`, `cmd/scd/codeeval_models_stub.go`, or
  `cmd/scd/main.go`'s `registerCodeEvalRoutes` hook — their removal is named builder work
  (`24CODE-P31` item 1), and this is the reviewer lane.
- Did not touch `eval/code_bakeoff.py` — the comparison, the `bound_model` field, and the refusal path
  are builder work (`24CODE-P31` items 2/3).
- Did not run the mutant pass (`sh scripts/mutants.sh --apply gates/code-eval/mutants/...`) — there is
  nothing to verify yet; the unit is not green. Per the ADDENDUM §0 ruling on this tree, a full
  `gates/code-eval` sweep is the operator's hand's to run once the builder's work lands, not mine to
  start.
- Did not stage or touch `ops/conductor/DIGEST-20261012.md` / `DIGEST-20261013.md` (the conductor
  driver's own bookkeeping, modified by something other than this round) or the four stray
  `tmp-*-r28/r29/codek*.log` scratch files left uncommitted from an earlier round's `gates/code`
  mutant sweep — none are this round's lane, and the ADDENDUM's staging rule ("stage only your own
  lane's paths, by name") says leave them for whichever round owns them.

## The builder's HOLES from `REPORT-CODE-b41.md`

Carried forward unresolved by this round (this round's work was the CONTRACT/gate amendment, not an
acceptance pass): the untested-against-a-real-boot hole, the unbounded wall-clock hole, and the
not-CONTRACT-frozen boot-failure-row shape are all about `cmd_real_run`'s no-argument real-run path,
which `24CODE-P31` does not touch (item 1 only removes the `codeeval` tag/route; the no-argument mode's
clone→build→provision→boot sequence is unaffected). Nothing here resolves or defers them; they stand as
`b41` left them, owed to the operator's hand's first real run.

## Where I was right, and where I'd have been wrong without checking

`CLAUDE.md`'s standing instruction to verify mutants/gates mechanically rather than trust a report paid
off directly here: my first draft of `g_ceval_a_model_confirmation_test.go` redeclared
`bootGateFixtureCode` (already defined in `g_ceval_c_record_whole_test.go`, same package) — `go
vet` caught it before I ran anything, not after. Worth naming because it is exactly the kind of
self-authored gate error this role's own opening section warns about ("you are subject to the same
rule").
