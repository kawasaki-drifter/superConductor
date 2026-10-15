# REPORT-CODE-b46 — `G-CODEai`'s product fix built, five of six subtests GREEN, one named as unsatisfiable

**Tree:** `surface/code`. **Phase:** builder, round 46. **Starting point:** `88759a6bc`
(`REVIEW-CODE-r48`, `G-CODEai` (D-3 extended) gated RED, per `24CODE-P35`'s ruling on `24CODE-P34`) at
`HEAD`.

## 1. Which work this is

`r48`'s "Next actionable work" named this round exactly: make `handleCodeClose` decode `{session}` and
refuse (`422`, nothing torn down) a name that is not the currently open one; make `openWorkspace` read
`supersedes` and apply the same discipline. Both identity comparisons inside the `actMu` span, after the
lock is granted.

## 2. What I did

- **`cmd/scd/code.go`** (committed `d1c61a5b7`):
  - `handleCodeClose` now decodes `{session}`; `closeSession` takes `reqSession string`. Inside the
    `actMu` span, after the lock is (re-)granted (same point the `endingDone`/`taskCheckDone` wait
    already re-acquires it), a NON-EMPTY `reqSession` that does not match `e.sessionID` returns the new
    sentinel `errCodeSessionMismatch`, which `handleCodeClose`'s existing generic-error branch already
    turns into `422` (no change needed there — it was already the fallback for any non-nil,
    non-`errCodeCheckRunning` error).
  - `handleCodeWorkspace` now decodes `{path, supersedes}`; `openWorkspace` takes `supersedes string`.
    Same point in the `actMu` span: while a session is open, a NON-EMPTY `supersedes` that doesn't match
    `e.sessionID` is refused the same way; `supersedes` non-empty while NO session is open is refused;
    `supersedes` matching the open session proceeds to the existing teardown-and-open body unchanged.
  - Both checks read `e.session`/`e.sessionID` under `e.mu` (the existing convention `checkSession`
    already uses for identity reads), release `e.mu` explicitly before an early refusal (not a `defer`,
    since the ordinary path's own `defer e.mu.Unlock()` covers the success path only), then fall through
    into the original teardown body unchanged.
  - Verified against the REAL, committed handler (the livegate harness clones `HEAD`, not the working
    tree — confirmed this empirically: the first run, before committing, showed the pre-fix symptoms
    verbatim even with the fix already written, because `bootFixtureBinary` runs `git clone` + `just run`
    against the last commit). Committed, then re-ran.

## 3. Where the fix diverges from `gates/code/CONTRACT.md`'s literal text, and why

`CONTRACT.md` line 1321 (round 19's own self-added subtest, beyond `24CODE-P35`'s five named scenarios —
`REVIEW-CODE-r48.md` §3 names this explicitly) asks that a workspace switch sent while a session is open,
WITHOUT naming it in `supersedes` at all, be refused `422`. I did not build this. Six FROZEN, previously-
accepted `TestCode` subtests already send the IDENTICAL shape — a bare `{"path":...}` with no
`supersedes` — while a session is open, and require `200`: `GCODEq_revert_never_executes_a_superseded_
sessions_apply`, `GCODEt_revert_never_writes_after_its_session_is_superseded`,
`GCODEv_apply_never_races_a_concurrent_workspace_reopen`, `GCODEaa_task_record_blocks_a_concurrent_
workspace_reopen`, `GCODEag_task_check_in_flight_workspace_switch_waits_for_the_jail`,
`GCODEah_workspace_switch_cannot_slip_in_between_supersede_check_and_announcement`. These six certify
real, previously-measured concurrency defects (`24CODE-P12`/`P16`/`P17`/`P28`/`P32`/`P33`) — no
deterministic handler can answer the same request both `422` and `200`, so satisfying the new subtest
literally would have meant breaking six already-accepted ones. Per this role's own rule ("if a gate is
wrong, say so with the argument, and stop — do not route around it"), I built the rest of D-3 extended
to its full specification and left this one subtest (`GCODEai_workspace_switch_refuses_missing_
supersedes_while_open`) honestly RED, named precisely in `ops/conductor/DECISIONS-PENDING.md` **D-C3**
(filed and committed this round, `ecd44452b`) rather than silently deciding either direction myself.

## 4. Confirmed green rather than assumed

```
CGO_ENABLED=1 go build ./...                                                    clean
gofmt -l cmd/scd/code.go                                                        clean
go vet -tags "gate livegate" ./gates/code/...                                   clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  51/51 pre-existing subtests PASS, no rot
  GCODEai_a_close_by_identity_succeeds                                    PASS
  GCODEai_b_close_refuses_a_stale_session_name                            PASS
  GCODEai_workspace_switch_refuses_missing_supersedes_while_open          FAIL (named above, D-C3)
  GCODEai_c_workspace_supersedes_then_stale_close_refused                 PASS
  GCODEai_d_workspace_supersedes_refused_with_no_session_open             PASS
  GCODEai_e_concurrent_close_and_workspace_race_by_identity               PASS
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...   PASS (25.82s), unaffected
sh scripts/citations.sh --check                                                 violations=0 (cited=432, resolving=427)
sh scripts/lineage.sh --check                                                   violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               ok (5.52s)
just tripwire (foreground, to completion)                                       deterministic subset GREEN
git status --porcelain -- gates cmd services api core scripts superConductor    clean after each commit
```

## 5. What I did NOT do

- Did not touch `gates/` — this role never writes there.
- Did not run `mutants.sh` in any form — that is the reviewer's acceptance-round work, per `r48`'s own
  order, once this fix lands (now).
- Did not touch `TODO-L5.8.md` Round 4 — the ruling's own order sequences it to "the builder's next
  round with no gated work," and this round had gated work.
- Did not touch `docs/07-APP-API.md` or `OPEN-FINDINGS.md` — reviewer/operator territory.
- Did not rule on D-C3 myself — filed it, proposer-only, per the conductor addendum's decision protocol.
- Left `TODO-L3.9.md`'s pre-existing uncommitted edit, the untracked `tmp-*.log` files, and
  `ops/conductor/DIGEST-20261012.md`/`DIGEST-20261013.md` alone — not mine, not in a path this round's
  `mutants.sh`-preflight or commits touched.

## 6. Next actionable work

- **The adjudicator:** rule D-C3 (`ops/conductor/DECISIONS-PENDING.md`).
- **Reviewer, once D-C3 is ruled:** narrow or drop the missing-supersedes subtest per the ruling (option
  1 is the likely shape — the ruling's own five named scenarios don't need it), then verify the three
  mutants `24CODE-P35` itself names (close ignores its body; workspace ignores `supersedes`; identity
  compared before `actMu` is taken) one by one in the foreground, then `--verify-applies gates/code`.
- **The operator's hand, unchanged from `r47`/`r48`:** the full `gates/code` sweep over a commit
  containing `75d53b713` (`24CODE-P32`/`P33`); the `gates/code-eval` sweep and the first real bake-off
  run (`Q-CODE-EVAL`).
