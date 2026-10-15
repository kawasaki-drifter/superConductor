# REPORT-CODE-b10 — the five `24CODE-P3` item 1 routes wired to `gates/code/CONTRACT.md`'s Amendment
2026-10-12; commit blocked on a reviewer-owned `a03Ledger` update (same shape as `REPORT-CODE-b2.md`)

**Tree:** `surface/code`. **Phase:** builder, round 10. **Starting point:** `REVIEW-CODE-r11.md`
(`1530efb4e`) — the `gates/code/CONTRACT.md` Amendment and ten new `TestCode` subtests (G-CODEh–l),
verified RED against the unmounted routes.

## What I built

`GET /v1/code`, `POST /v1/code/check`, `GET /v1/code/file`, `POST /v1/code/apply`, `POST
/v1/code/revert` — all five in `cmd/scd/code.go`, mounted in `cmd/scd/main.go` alongside the existing
three. Nothing in `services/codeagent` (`gates/L3.9`, frozen) changed.

- **D-3 session identity.** `codeEngine` gains `sessionID string`, minted via the existing `e.newID()`
  seam at `openWorkspace` and cleared alongside the session at `openWorkspace`/`closeSession`. A new
  `checkSession(reqSession)` helper refuses any request whose `session` does not name the currently
  open one — the backstop every route below (except `/v1/code/revert`, keyed by `apply_id` instead)
  goes through before touching anything.
- **`GET /v1/code`** (`status`) — probes `serving`/`model` via the same `bind()` every task call makes
  (`router.Serve` is documented "every Serve, never cached," so a repeated call here costs a blob hash,
  not a generation); reports `workspace`/`session` from the engine's current state, nil/nil before
  registration.
- **`POST /v1/code/check`** (`runCheck`) — calls `codeagent.RunCheck` directly (the same function the
  `run_check` tool already calls), a second door into the same real jail; stamps a `computation`/
  `computed` envelope per docs/07's shape. The off-enum refusal is `RunCheck`'s own allow-list check,
  unchanged.
- **`GET /v1/code/file`** (`readFile`) — workspace side reads through the already-frozen
  `Workspace.Resolve` directly. **Mirror side has no exported read accessor in `gates/L3.9`'s frozen
  Mirror type** (`Root`/`WriteFile`/`Remove`/`Close` only — see HOLES), so it goes through the real,
  already-gated `read` tool (`codeagent.RegisterTools` + `agent.ToolRegistry.Invoke`, built fresh per
  call with a no-op `emit`) and recovers the exact bytes via `guard.Unspotlight` (the documented inverse
  of `guard.Spotlight`, exported for exactly this). This reuses the package's own confinement rather than
  growing a second one at the wiring layer, and reuses an already-gated code path rather than inventing
  a new one.
- **`POST /v1/code/apply`** (`apply`) — calls `codeagent.Apply` (per-file stale/outside-root/not-in-
  change-set refusal, frozen at the package level, C6) and mints an `apply_id` on any non-empty
  `Applied`, holding the completed record in a new `e.applies map[string]codeApplyRecord`, cleared with
  the session.
- **`POST /v1/code/revert`** (`revert`) — looks up `e.applies[apply_id]` (absent ⇒ refused; this is also
  how an ended session's apply_id becomes unresolvable, C13, since `e.applies` is cleared with the
  session). **Before calling `codeagent.Revert`, this wiring performs its own byte-mismatch staleness
  check** — see HOLES, this is load-bearing and not redundant.

## A design choice I want flagged, not just made silently: `codeApplyRecord`

`services/codeagent.ApplyRecord`'s own doc comment, and `gates/L3.9/CONTRACT.md`'s `Revert` row, both
say Revert "refuses (returns an error, touches NOTHING) if ws's current bytes at any applied path no
longer match what Apply itself wrote." Reading `changeset.go`'s actual `Revert` body: it only
`os.Stat`s each applied path for existence before writing — **it never compares content**, and
`ApplyRecord`'s only private field (`before`) holds PRE-apply bytes, with no "after" counterpart to
check against. So the documented property is not implemented by the frozen function.

G-CODEl needs exactly this property ("a second concurrent edit after apply is itself refused"), so I
built it at the wiring layer instead: `apply()` captures the bytes actually written per path right
after `codeagent.Apply` returns (`codeApplyRecord.after`), and `revert()` compares current workspace
bytes against that capture, all-or-nothing, **before** ever calling `codeagent.Revert`. This makes
G-CODEl's observable behavior correct regardless of which layer ends up owning the check permanently. I
did **not** touch `services/codeagent/changeset.go` to fix `Revert` itself — that function is frozen
(`gates/L3.9`, reviewer-owned) and the fix would need an unexported struct field CONTRACT.md explicitly
enumerates (`// unexported: before map[string][]byte`), the same kind of surface change r7/r9 handled as
a CONTRACT amendment before any implementation touched it. Flagging it as a finding rather than silently
fixing it or silently leaving G-CODEl broken.

## Verified — in-process, not via the real LIVE clone (see "Commit status")

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go vet ./cmd/scd/...                                     clean
gofmt -l cmd/scd/code.go cmd/scd/main.go                               clean
sh scripts/citations.sh --check                                       violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...   ok
```

`just tripwire`: everything green except `gates/antipattern`'s `TestA03Ledger_TheStandingSetIsFrozen`
(see "Commit status" — the expected, named-in-advance discharge).

**I could not run the real `gates/code` `TestCode` LIVE harness against this round's code** — it clones
HEAD (`bootFixtureBinary`: `git clone --quiet --no-hardlinks root clone`), and a plain local clone
checks out committed refs, not the working tree or the index. This round cannot commit (below), so the
clone would only ever see `r11`'s unmounted-route state regardless of what I built — confirmed empirically:
ran it once before staging anything further, got the same ten 404s `r11` already recorded. Re-running it
again now would reproduce exactly that, not test my code.

**So, same discipline as `REPORT-CODE-b2.md`: I wrote a scratch, in-process test exercising the real
`codeEngine` methods directly** (constructed a `codeEngine` with a scripted `agent.Model`/fixture
`router.Router`, the real `sandbox.NewRunner()`, the real `services/codeagent` package — no HTTP, no
clone, no mux), drove `openWorkspace` → `streamTask` (one real tool-driven edit through the real
pipeline) → `status`/`runCheck`/`readFile`(mirror+workspace+traversal)/`apply`(stale+accept)/
`revert`(refuse-second-edit+accept), asserted each step, then **deleted the file before this commit —
never part of the exam**. All assertions passed on the first run after the implementation above (one
earlier run caught and I fixed a `recordFunc`/`capability.NewRegistry` scratch-harness-only mistake,
not a product bug). Observed directly, not inferred:

- `status()`: nil/nil before registration; workspace+non-empty session after.
- `streamTask`'s real edit landed in the mirror (`a.py` → `print('SCRATCH_OK')`), change-set noted.
- `runCheck("python.run")` on the edited mirror file: `outcome:"passed"`; `runCheck("bash.run")`: refused.
- `readFile(..., "mirror")` showed `print('SCRATCH_OK')`; `readFile(..., "workspace")` showed the
  original `print('placeholder')` — unapplied, byte-identical to before the task ran; a `../../../etc/passwd`
  workspace-side read was refused.
- `apply` against a tampered workspace file: 0 applied, one `stale` refusal, file left as the tamperer's
  bytes; `apply` after restoring the original: 1 applied, non-empty `apply_id`, workspace bytes became
  exactly the diffed content.
- `revert` against a SECOND tamper made after apply: 0 applied, refused, tamperer's bytes untouched;
  `revert` again after restoring what apply wrote: 1 applied, workspace bytes back to the exact
  pre-apply original.

This is the same ten properties `G-CODEh`–`G-CODEl` gate, driven through the real handlers rather than
through HTTP/SSE — I am confident the real `TestCode` run will go green once it can see this commit, but
that confirmation is the next round's to make (or mine, once unblocked), not asserted here as done.

## Commit status — blocked, staged, not committed (the `REPORT-CODE-b2.md` → `REVIEW-CODE-r4.md` shape)

`scripts/hooks/guard-bash.sh` runs `just tripwire` before any command that advances HEAD and refused the
commit:

```
A03-LEDGER FAILED — 3 entry/entries are NO LONGER in the standing set:
  REMOVED
    services/codeagent/Apply
    services/codeagent/Revert
    services/guard/Unspotlight
The ledger went from 29 to 26.
```

This is **exactly the discharge `gates/antipattern/g_a03_ledger_test.go`'s own `Apply`/`Revert` row
text predicts**: *"it discharges only when `/v1/code/apply`'s handler is wired... per H-code-c."* That
handler is wired, this round, for the first time. `services/guard/Unspotlight` is a third, unanticipated
discharge — a side effect of the mirror-file-read design above (its row was general-added 2026-08-25,
not specific to this tree).

I did not use `--no-verify` (forbidden), did not touch `gates/antipattern/g_a03_ledger_test.go`
(forbidden — reviewer-owned), and did not invent a workaround to avoid calling `Apply`/`Revert`/
`Unspotlight` in production (would be building the wrong thing to dodge a correctly-firing governance
check).

**Every file is staged (`git add`) but NOT committed** — `git status --short`:

```
M  cmd/scd/code.go
M  cmd/scd/main.go
M  ops/conductor/DIGEST-20261012.md
```

**What unblocks this:** a reviewer round removes three rows from `a03Ledger`
(`gates/antipattern/g_a03_ledger_test.go`) — `services/codeagent/Apply`, `services/codeagent/Revert`,
`services/guard/Unspotlight` — with the reason (this report + `H-code-c`'s own prediction). After that,
`just tripwire` should go green against exactly the state staged above, and the very next builder round
should commit it unchanged before doing anything else (same instruction `REPORT-CODE-b2.md` left, which
`REPORT-CODE-b3.md` followed).

## HOLES

- **`gates/L3.9`'s `Revert` doesn't implement the staleness check its own CONTRACT/doc comment
  describes** (see above) — not fixed there (frozen), worked around at the wiring layer. Flagging for
  the reviewer to decide whether `gates/L3.9/CONTRACT.md` should gain a `G-L39-C6g` (an `after`-bytes
  field + the comparison, inside the package) now that a real caller (`gates/code`) depends on the
  property, or whether the wiring-layer check this round added is where it should permanently live.
- **No exported Mirror read accessor exists in `gates/L3.9`'s frozen surface.** Worked around via the
  real `read` tool + `guard.Unspotlight` rather than adding one — see the design-choice section above.
  If the reviewer would rather `gates/L3.9/CONTRACT.md` grow a `Mirror.ReadFile`/`Resolve`-equivalent
  (mirroring `Workspace.Resolve`, which is already frozen), this round's `readMirrorFile` helper in
  `cmd/scd/code.go` would become a one-line replacement; recorded, not done, since adding it myself
  would be exactly the "builder extends a frozen package contract without a reviewer amendment" shape
  r7/r9 avoided for `ChangeSet.ID`.
- **`change_set` on `POST /v1/code/apply`'s request is decoded but not validated against the session's
  current `cs.ID(mirror)`.** D-3 only names `session`/`apply_id` as identities every route refuses a
  stale value for; it does not name `change_set`, and `§Holes` item 5 (`TODO-L3.9.md`, `r9`) explicitly
  defers "the apply-time id-mismatch refusal" without saying this round must add it. Left as received
  rather than inventing a refusal `gates/code/CONTRACT.md` does not yet name (its own Amendment text:
  "never to invent a second reason set").
- **Carried, unchanged:** `H-code-f` (OPEN, reviewer's to re-litigate or not), `H-code-g` (apply/revert's
  record-ordering, the record row shape still unnamed anywhere in `docs/`), `H-code-i` (partial
  multi-file apply/revert, the fixture has one file). None of this round's work discharges any of them;
  none needed to, per `r11`'s own scope.
