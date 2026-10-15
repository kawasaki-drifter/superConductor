# REVIEW-CODE-r8 — ACCEPTANCE: `G-L39-C13d` mutant pass, `H-code-f` reviewed and left OPEN

**Tree:** `surface/code`. **Phase:** reviewer, round 8. **Starting point:** `REPORT-CODE-b6.md`
(`a81389614`) — `services/codeagent/mirror.go`'s `Mirror` gained `mu`/`closed` state, making
`G-L39-C13d` (added RED by `REVIEW-CODE-r7.md`) green; `cmd/scd/code.go`'s `streamTask` gained a
session-identity re-check before record/serve (the direction `H-code-f` names), left ungated by the
builder's own report, correctly — discharging it is this role's call.

Per `gates/README.md` §3: the gate went green this round, so grading it with a mutant is now reviewer
work. I did not read `services/codeagent/mirror.go` or `cmd/scd/code.go` until after confirming
`G-L39-C13d` was green (`REVIEW-CODE-r7.md` already did the read that matters — the gate was written
and verified RED before any fix existed).

## 1. `G-L39-C13d` verified green, unmodified

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C13 -v ./gates/L3.9/...
    --- PASS: TestGL39C13a/b/c/d, all four
```

## 2. Mutant written — `m-c13d-write-after-close-lands`

Deletes the exact thing `G-L39-C13d` guards: the `if m.closed { return error }` refusal `b6` added to
`Mirror.WriteFile`. Nothing adjacent (not the `Close` body, not `Remove`, not the lock itself) — a
write through a pre-Close handle must land once that one check is gone, reproducing 24CODE-P4's own
defect verbatim. Written and added to `gates/L3.9/mutants/`.

## 3. Rot found and repaired — `m-c2-no-close`

Running `--apply-all gates/L3.9` before committing (to see the new mutant's own verdict) surfaced a
**pre-existing** rot, caused by the same `b6` commit, unrelated to my addition: `m-c2-no-close`'s
anchor was `Mirror.Close`'s OLD body (`entries, err := os.ReadDir(m.root)` as the first line). `b6`
inserted `m.mu.Lock(); defer m.mu.Unlock(); m.closed = true` ahead of it for `G-L39-C13d`, so the
anchor no longer matched verbatim and the mutant failed to apply — silently dropping C2's own
`TestGL39C2d_ClosedSessionLeavesNoMirror` from the certified set had I not caught it. Re-anchored to
the current body; the replacement still neuters only the removal loop (a no-op `Close`), nothing in
the closed/lock state `G-L39-C13d` added. This is the exact failure mode `REVIEW-r138.md` named
("run the tree-wide rot check EVERY round") — caught by running the full unit's `--apply-all`, not by
only running the one new mutant.

Committed both (the new mutant and the repair) before re-running `--apply-all`, per
`gates/README.md`/this role's own prior note: an uncommitted file under `gates/<unit>/` reads as
SELF-MUTATION and the runner refuses to grade anything (confirmed — the first post-write run failed
every single mutant with "the mutant modified the gate dir it is certifying," naming the uncommitted
`m-c2-no-close.sh` diff as the cause; committing and re-running cleared it).

## 4. Mutant pass — verbatim

```
$ CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/L3.9
  ... 17 mutants RED (including m-c13d-write-after-close-lands and the repaired m-c2-no-close) ...
  m-c7-allowlist-vacuous.sh / m-c7-scratch-drift.sh: DEFERRED (livegate)
MUTANT PASS (PARTIAL): 17 mutant(s) made their gate RED.
  2 livegate mutant(s) DEFERRED — mutation applies, verdict NOT certified here.
```

The two deferred livegate mutants are pre-existing from `r2`, already certified once by
`--apply-live` in `REVIEW-CODE-r5.md` (18/18), unchanged by this round's edits — re-running
`--apply-live` here would be the retry-loop the ADDENDUM forbids for work it does not need
(`ops/conductor/ADDENDUM.md` §0: "never in a sweep or a retry loop"). Not run.

`G-L39-C13d` is now accepted: gated `r7`, built `b6`, mutant-certified `r8`.

## 5. `H-code-f` — reviewed against both discharge conditions, stays OPEN

`gates/code/CONTRACT.md`'s own text named two ways this hole discharges: (a) a future round adds a
mid-task pause seam (builder work), or (b) `G-L39-C13d`'s fix is **observed** to close this half as a
measured corollary. Checked both:

- (a) Not done. `b6` added a *different*, explicit fix (`streamTask`'s `e.session != session` check
  before record/serve) rather than a pause seam — the fixture harness still cannot force
  `openWorkspace`/`closeSession` to run genuinely mid-flight.
- (b) Does not apply as written. The streamTask check is a deliberate separate line of code, not an
  emergent side-effect of the mirror-level fix, so there is nothing here that "`G-L39-C13d`'s fix...
  also closed" — and in any case nothing was *measured*, only read, which is exactly what this role's
  own §6 forbids treating as done.

Considered a third path before declining it: a white-box test constructing `codeEngine` directly (same
package, `cmd/scd`) with a scripted `agent.Model` whose `Turn` calls `e.closeSession()` mid-loop would
reproduce the interleaving deterministically, no concurrency, no product-code seam — the same trick
`G-L39-C13d`'s own gate uses (capture-then-close-then-act, sequential). The reason this still does not
become a gate: `codeEngine`'s fields are unexported, so the test would have to live in `cmd/scd/`
itself, not under `gates/` — and `gates/README.md` is explicit: **"Do not create a second place for
tests to live."** That rule exists for exactly this temptation. Declined on that basis, not for lack
of a mechanism — recorded in `gates/code/CONTRACT.md`'s change log so the next round does not
re-discover the same dead end.

`H-code-f` remains OPEN, same two discharge conditions, named explicitly as still open in the
CONTRACT rather than silently carried forward.

## 6. Integrity checks, full tree

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...   ok
sh scripts/citations.sh --check                                       violations=0 (cited=401 resolving=396 declared=0)
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset GREEN
gofmt -l services/codeagent/*.go cmd/scd/code*.go gates/L3.9/*.go gates/code/*.go   clean (no output)
```

## Where this leaves the queue

`24CODE-P4` is now fully closed on the gate/mutant side: `G-L39-C13d` gated (`r7`), built (`b6`),
certified (`r8`). `H-code-f` — the HTTP-wiring half of the same finding — is not closed; it is a named,
recorded, structurally-ungateable-without-product-seam hole, same discipline as `H-code-d`/`H-code-e`
before it. Whether `24CODE-P4` itself (the `OPEN-FINDINGS.md` row) can move to CLOSED with `H-code-f`
carried forward as its own residual, or must stay OPEN until `H-code-f` discharges, is a `Status`
call — not mine to make (Dave's column). `24CODE-P3` (the five missing `docs/07` rev 3 routes,
items (1)–(6)) remains the other open HIGH, untouched this round, and is next up by the severity rule
(`ops/conductor/ADDENDUM.md` §4) once a fresh round picks up the queue.
