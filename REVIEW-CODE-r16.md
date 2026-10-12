# REVIEW-CODE-r16 — gate `24CODE-P3` item 5 (`G-CODEn`, C12 apply-capability truthfulness);
attempt and withdraw item 4's remaining half, recorded as `H-code-j`

**Tree:** `surface/code`. **Phase:** reviewer, round 16. **Starting point:** `0f565c2fb` (b14) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`gates/L3.9` and `gates/code` are both green and mutant-certified (confirmed fresh:
`gates/L3.9/mutants/` and `gates/code/mutants/` hold a `.sh`/`.gate` pair for every accepted
gate, none uncertified; `REVIEW-CODE-r15.md` reswept both `--apply-all`/`--apply-live` this same
line of HEAD). `b14` built SwiftUI from `TODO-L5.8.md` under the ADDENDUM §0 exception (no gated
L3.9 work that round) — nothing for acceptance. Phase C: gate the next unit. Per
`ops/conductor/ADDENDUM.md` §4, the highest-severity actionable OPEN finding in this tree's lane
is `24CODE-P3` (HIGH) — `r15`'s own "next actionable work" named items (3)–(6) as the remaining
sub-items (items 1–2 are built/gated). This round worked item 5 to a real gate, and spent real
effort on item 4 before withdrawing it honestly.

## 2. `G-CODEn` (C12) — item 5, `/v1/status` reports `apply` truthfully

Read `cmd/scd/code.go`'s `registerCodeCapability`, `handleCodeApply`, and `core/capability.go`'s
`Registry.Status`/`Invoke` — all already-accepted code, so reading it at this phase is sound (the
discipline against reading is for a unit that doesn't exist yet; this is a gap in existing,
shipped code, the same shape `24CODE-P5`/`P9` were found in). **Confirmed exactly what
`gates/code/CONTRACT.md`'s own `H-code-c` already named as deferred, now dischargeable: `apply` is
not a separate capability at all.** `registerCodeCapability` registers only `"code"`; nothing
anywhere calls `capability.New("apply", ...)` or `reg.Invoke(ctx, "apply", ...)`. Since
`Registry.Status()` only reports the union of registered and ever-exercised names, `/v1/status`
cannot report `apply` AT ALL today — a sharper breach than "wrong state" (`docs/04` #3, the mirror
image: nothing points at the name, rather than a name pointing at nothing).

Added three subtests extending the existing `TestCode` harness (one boot, same fixture task,
mirroring `G-CODEf`'s own before/after pattern for `code`):

- `GCODEn_apply_capability_registered_and_never_fired_before_use` — the `apply` key must be
  *present* in `statusBefore` (not just absent-and-therefore-vacuously-"not exercised"), reading
  `"never-fired"`.
- `GCODEn_apply_not_exercised_by_an_all_refused_call` — placed between the two existing `GCODEk`
  apply subtests, so it reads status strictly *between* the all-refused apply (zero `Applied`) and
  the next, successful one. `docs/04` #14 ("it executed" ≠ "it worked") applied to `apply` the same
  way `G-CODEf` already applies it to `code`'s `Finished:true` requirement — a call that reaches
  the handler and returns 200 but writes nothing must not flip the capability.
- `GCODEn_apply_capability_exercised_after_a_real_apply` — after the apply that actually writes
  `a.py`, status must read `"exercised"`.

**Verified RED against the real, current handler**, not assumed:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  -> 17 pre-existing subtests PASS (no rot), 3 new GCODEn subtests FAIL:
     "status has no `apply` key at all" / status="" (want never-fired) / status="" (want exercised)
```

`gofmt -l`, `go vet -tags "gate livegate"` both clean on the changed file.

Amended `gates/code/CONTRACT.md`: added the `G-CODEn` row to the gate table, marked `H-code-c`
**DISCHARGED** (with the reasoning above), added the Change-log row. No existing gate's assertion
was touched — this is additive, same shape the Amendment 2026-10-12 round already used for
G-CODEh–l.

## 3. Item 4 (store path / app bundle path, C1) — attempted, measured infeasible with this
harness, withdrawn rather than faked

`cmd/scd/code.go:852`'s own comment names the gap honestly: `applianceForbiddenPaths` takes only
`runDir`/`loadoutPath`; neither the appliance's Ollama model-weight store
(`applianceStoreRoot()`/`cmd/scd/store.go` — a location SEPARATE from the knowledge store, which
sits inside `runDir` and so is already covered by construction) nor any app-bundle ancestor is
ever in the forbidden set. I tried to gate the model-store half through `gates/code`'s existing
real-binary harness and withdrew it after two concrete, measured failures, not a guess:

1. **Redirecting `OLLAMA_MODELS` to a throwaway temp dir before boot breaks the boot itself.**
   `scripts/run.sh`'s loadout provisioning step reads `OLLAMA_MODELS` *before* `scd` starts
   (`provision-loadout.sh`'s manifest lookup) — measured: `just run` exits 1, "no Ollama manifest
   for gpt-oss:20b at /tmp/.../manifests/...". This harness cannot boot ANY fixture without a
   real, populated store, so the probe's own forbidden-path target cannot be a throwaway fixture
   directory.
2. **Targeting the box's real, resident store directly is a proxy trap.** `du -sh ~/.ollama/models`
   measured 118 GB. `NewWorkspace`'s forbidden check does run first (confirmed by reading
   `openWorkspace`'s call order: `codeagent.NewWorkspace` before `e.sessions.Open`/`NewMirror`),
   but the CURRENT, unfixed code falls through to `Mirror`'s own independent 256 MiB size cap
   (`codeMaxMirrorBytes`) — which refuses a 118 GB registration today for a reason that has
   nothing to do with the property I was trying to gate. A gate asserting only the HTTP status
   would read GREEN right now for the wrong reason, and could not distinguish "fixed" from
   "unfixed" without parsing two different internal Go error strings against each other — exactly
   the proxy shape `docs/04` and this role's own prompt warn against ("an import check… went green
   over a regression"). It also needed a tree-size walk of a directory this session's own sandbox
   required manual approval to even `du`/`find` against.

The app-bundle half has no real `.app` to target at all — a `just run`/gate-tag boot is a built Go
binary, never a bundle, the same "no lever exists without a product-code seam" shape this
CONTRACT already records for `H-code-d`.

**Recorded as `H-code-j`** (new hole, `gates/code/CONTRACT.md`) rather than silently dropped or
faked with a vacuous status check. Named discharge condition: a future round adds a genuine seam
(builder work — e.g. `applianceForbiddenPaths` taking the store root as an overridable parameter,
or a gate-only knob that skips `scripts/run.sh`'s provisioning for tests that don't need a live
model) that this harness can then drive. Inventing that seam is not this round's to do.

## 4. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=405 resolving=400)
sh scripts/lineage.sh --check                                          violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

## Where prior rounds were right

- `r15`'s naming of `24CODE-P3`/`P4` as "next actionable work... correctly next round's work, not
  something to rush into the tail of this one" held — this round is exactly that follow-through,
  on item 5 cleanly and item 4 honestly short of a real gate.
- `H-code-d`'s own precedent ("no lever exists without a product-code seam this role does not
  write") generalized correctly to the app-bundle half of item 4 without needing to re-derive the
  argument from scratch.

## My own errors, named

- My first attempt at item 4 (not committed, caught before verification) set `OLLAMA_MODELS` to an
  empty temp dir and assumed the boot would still succeed because `code_gate.go`'s fixture
  `wireCode` never calls `applianceStoreRoot()` — true, but irrelevant: `scripts/run.sh` itself
  reads `OLLAMA_MODELS` for loadout provisioning regardless of build tag, a layer I hadn't read
  before writing the test. Caught by actually running it (RED for the wrong reason — a boot
  timeout, not a registration refusal) rather than trusting the design on paper, which is the
  whole discipline this role exists to apply to itself.
- My second attempt (targeting the real store) would have been a vacuous gate (right status, wrong
  mechanism) if I had not traced `openWorkspace`'s call order and `NewMirror`'s own error text
  before writing an assertion — caught before any commit, not after.

## Next actionable work (named, not started this round)

`24CODE-P3` items 3 (boot-sweep/zeroize reach for the mirror root, C2) and 6 (real `refs[]`/
`check_id` values, C8) remain fully ungated. `24CODE-P4` (HIGH, the session-close/in-flight-task
race in `streamTask`) also remains, per `24CODE-P7`'s still-unrouted fork (a `DECISIONS-PENDING.md`
entry for whether its gated-mechanism/ungated-residual split is CLOSED-with-residual or stays
OPEN as a whole — still nobody's filed it). `H-code-j`'s discharge condition (a seam for item 4) is
builder work, not reviewer work, and is not this round's to invent.

## Commits

This round's `gates/code/CONTRACT.md` and `gates/code/g_code_test.go` changes, committed together
before this review document (gates edits committed first, per ADDENDUM's standing rule against an
aborted `--apply*` over a dirty `gates/` tree — though no `--apply*` runs this round, since `G-CODEn`
is RED, not yet accepted).
