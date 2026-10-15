# REVIEW-CODE-r17 — accept `G-CODEn` (mutant pass); gate `24CODE-P10` (`G-CODEm`, `G-CODEo`)
on the operator's ruling that discharges `H-code-j`

**Tree:** `surface/code`. **Phase:** reviewer, round 17. **Starting point:** `39806089a` (b15) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`b15` greened `G-CODEn` (r16's gate, C12: `apply` is its own registered capability) but
`gates/code/mutants/` had no mutant for it — Phase A, acceptance. While that work was in flight, the
operator's session hand committed `af1d59e0a`, filing `24CODE-P10` and ruling `H-code-j` (r16's own
withdrawn hole, item 4 of `24CODE-P3`) gateable, with the standing order "reviewer gates RED, builder
builds, mutant pass." That makes `24CODE-P10` the highest-severity actionable item the instant it
exists (`ops/conductor/ADDENDUM.md` §4) — HIGH, not merely actionable through a sub-step, with its gate
half named explicitly by the ruling. This round does both: accept `G-CODEn`, then gate `24CODE-P10`.

## 2. `G-CODEn` acceptance — mutant pass

Three mutants, `gates/code/mutants/g-coden-*`, against `b15`'s fix (`cmd/scd/code.go`
`registerCodeCapability`/`apply()`):

- `g-coden-apply-never-registered.sh` — reverts `registerCodeCapability` to registering only `"code"`,
  reproducing the ORIGINAL defect (`/v1/status` has no `apply` key at all). Narrow gate pattern
  (`TestCode/GCODEn_apply_capability_registered_and_never_fired_before_use$`) — `statusBefore` is read
  before any `t.Run`, so this subtest needs no earlier subtest's closure state.
- `g-coden-all-refused-marks-exercised.sh` — hoists the `Invoke` call out of the
  `len(rec.Applied) > 0` guard, so an all-refused call wrongly flips `apply` to `exercised`
  (`docs/04` #14, one level down from where `G-CODEf` already draws it for `code`).
- `g-coden-real-write-never-exercised.sh` — drops the `Invoke` call entirely, so a real write never
  exercises the now-registered capability.

The latter two use `TestCode$`, matching `g-codek`/`g-codel`'s own recorded reason (CONTRACT.md): their
subtests read status after earlier `t.Run`s mint `sessionID`/`changeSet.ID`/`applyID`, which a
narrower `-run` pattern would skip, producing an INCONCLUSIVE baseline rather than a real RED.

```
sh scripts/mutants.sh --apply-live gates/code   (foreground, to completion)
  g-coden-apply-never-registered.sh:        RED (GREEN before)
  g-coden-all-refused-marks-exercised.sh:   RED (GREEN before)
  g-coden-real-write-never-exercised.sh:    RED (GREEN before)
  [+ 10 pre-existing mutants, all RED, GREEN before — no rot]
MUTANT PASS: every recorded mutant made its gate RED.
```

`G-CODEn` is DONE. `CONTRACT.md`'s Change log records this pass.

## 3. `24CODE-P10` — gating `H-code-j`'s discharge

The operator's ruling (`af1d59e0a`, `OPEN-FINDINGS.md` row `24CODE-P10`) gives the two concrete
fixes r16's `H-code-j` could not gate on its own measured obstacles, and this round writes both as
real-binary gates against the current, unfixed handler — no code read beyond what G-CODEa–n already
read plus the two named sites (`applianceForbiddenPaths`, `streamTask`'s `Session: ""` stamp, both
already cited in `H-code-j`'s own text).

**`G-CODEm` (C1)** — `POST /v1/code/workspace`'s `422` carries `{error, refusal}`; posting the model
store root (`inference.ResolveStoreRoot()` — the same derivation the appliance itself uses, called
directly by the gate, no throwaway fixture store and no probe of the real one) is refused
`refusal:"appliance-path"`; posting the app root (this harness's fixture binary has no `.app`
wrapper, so the gate exercises the fallback leg — the directory holding the running `scd` executable,
which is the git clone `bootFixtureBinary` already builds into) is refused the same way; a fresh temp
dir is the accept control. This is exactly the discharge the operator's ruling names for `H-code-j`:
the appliance-path check in `codeagent.NewWorkspace` already runs BEFORE any tree/size walk (confirmed
by reading `openWorkspace`'s call order, unchanged by this round) — once the forbidden set names the
store root and app root explicitly, the gate never needs to walk either directory, which is what made
r16's two attempts dead ends.

**`G-CODEo` (C12, D-3)** — the terminal `result` event's `session` field equals the open session id
`GET /v1/code` reports, never empty.

**Verified RED against the real, current handler**, not assumed:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  -> 20 pre-existing subtests PASS (no rot: all of a/b/c/e/f/g/h/i/j/k/l/n)
  -> GCODEo_task_result_carries_the_open_session_id: FAIL
       ("the terminal result's `session` field is empty" — cmd/scd/code.go:820, Session: "" hardcoded)
  -> GCODEm_workspace_refuses_the_model_store_root: FAIL
       (422 expected, got the UNRELATED mirror-size-cap plain-text 422: "workspace is 135686123309
       bytes, exceeds the 268435456 byte cap" — exactly H-code-j's own named proxy failure, now MEASURED
       instead of reasoned about)
  -> GCODEm_workspace_refuses_the_app_root: FAIL
       (same shape, "workspace is 827057571 bytes, exceeds the 268435456 byte cap" for the clone dir)
  -> GCODEm_workspace_accepts_a_fresh_directory: PASS
       (the accept control already works today — confirms this gate does not reject everything)
```

The two refusal failures are the useful measurement: today's registration call for either forbidden
target DOES reach the mirror's size walk (it is not short-circuited anywhere), which is precisely what
a future fix removes — once the forbidden set names these paths, `NewWorkspace`'s existing
appliance-path check (which already runs first) refuses before `e.sessions.Open` is ever called, and
neither a 135 GB nor an 827 MB walk happens. The gate measures that transition without itself ever
walking either directory (`os.Stat` only).

**Harness change (test-only, not product code):** `bootFixtureBinary`'s signature is extended to also
return the clone directory, so `G-CODEm`'s app-root case has a real path to post. `gofmt -w` applied
after the edit (the indentation round-trip through several nested edits had drifted); `go vet -tags
"gate livegate" ./gates/code/...` clean.

Amended `gates/code/CONTRACT.md`: added the `G-CODEm`/`G-CODEo` rows, extended the "both halves"
sentence to name the new accept/refuse arms, discharged `H-code-j` with the reasoning above, added a
new "cannot see" bullet (the `.app`-ancestor leg of the app-root rule has no lever inside a `just run`
boot — only the fallback leg is exercised), and added the Change-log row. No existing gate's assertion
touched.

## 4. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
gofmt -l gates/code/g_code_test.go                                    clean (after -w)
sh scripts/citations.sh --check                                       violations=0 (cited=407 resolving=402)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

## Where prior rounds, and the operator, were right

- r16's withdrawal of `H-code-j` rather than faking a status-only gate was the right call — this
  round's own measurement (`GCODEm`'s two FAILs, showing the UNRELATED size-cap error) confirms r16's
  reasoning was correct, not merely cautious: a gate asserting only HTTP status would have passed
  vacuously today, for the wrong reason, exactly as r16 predicted without being able to walk the real
  store to prove it.
- The operator's ruling gave the reviewer the one ingredient r16's own two attempts couldn't supply —
  a closed refusal CODE to assert instead of a parsed error string — which is what makes `G-CODEm`
  gateable without ever touching the 118 GB store's contents.

## My own errors, named

- First pass at `G-CODEm`'s app-root case assumed the directory holding `.run.bin.scd` would be small
  enough that positing it as a workspace path would hit the forbidden check cleanly either way; it is
  in fact an 827 MB git clone (the whole repo), which is what surfaced the mirror-size-cap RED instead
  of a quick appliance-path RED — a useful accident, since it is the SAME proxy failure `H-code-j`
  named for the model store, now demonstrated on the app-root case too, not merely asserted to apply
  there as well.
- Ran `gofmt -w` only after `go vet` had already passed on the unformatted file — vet does not check
  formatting, so this was caught by the standard integrity pass, not by accident; re-ran the full
  `TestCode$` suite after reformatting to confirm the reformat changed no behavior (same two new FAILs,
  same 20 pre-existing PASSes).

## Next actionable work (named, not started this round)

Builder work: fix `applianceForbiddenPaths` to take the store root and app root as explicit arguments
and return `{error, refusal}` JSON from `handleCodeWorkspace`'s 422 path (`G-CODEm`); stamp
`streamTask`'s result event with the real session id (`G-CODEo`). `24CODE-P3` items 3 (boot-sweep/
zeroize reach for the mirror root, C2) and 6 (real `refs[]`/`check_id` values, C8) remain ungated,
named by r16 and unchanged this round. `24CODE-P4`'s `H-code-f` residual and `24CODE-P7`'s unrouted
fork both remain open, per r16 and earlier rounds — not re-litigated here.

## Commits

This round's `gates/code/CONTRACT.md` + `gates/code/mutants/g-coden-*` (the acceptance pass) landed as
`d89c1b896`, before this round's `24CODE-P10` gate work began (the operator's `af1d59e0a` landed
between `b15` and that commit, concurrently). This round's `24CODE-P10` gate amendment
(`CONTRACT.md`, `g_code_test.go`) is committed together with this review document, since no `--apply*`
runs over a new, not-yet-implemented gate (RED is the correct state to commit, not a green to certify).
