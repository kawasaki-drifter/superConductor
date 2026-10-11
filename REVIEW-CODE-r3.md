# REVIEW-CODE-r3 — gate the agent half of L3.9 (CONTRACT + gates for C4, C5, C6, C8, C13; a new unit
`gates/code` for C9–C12; `gates/L2.1` amended for the `code` kind)

**Tree:** `surface/code`. **Phase:** §4 GATE THE NEXT UNIT. `REVIEW-CODE-r2.md` accepted the jail half
(C1, C2, C3, C7) and named the agent half's CONTRACT as next; `REPORT-CODE-b1.md` confirmed there was
nothing for the builder to green until it existed. This round authors it.

## What I did

**`gates/L3.9/CONTRACT.md`** — added §C4 (tools: closed registered set, no shell), §C5 (workspace text
untrusted, reuses `guard.Spotlight`/`Unspotlight` unchanged), §C6 (change-set + apply/revert, apply
reachable by no tool), §C8 (`kind:"code"`/`class` hardcoded to `Inferred`, never a caller-settable door),
§C13 (session bound, one-open-per-workspace, capped turn history). Updated the header to record the r1→r3
split and moved C9–C12 to a new unit. §Holes item 1 (C3's deferred full bait) is marked **discharged** —
G-L39-C4e/C4f/C5c (LIVE) now drive the real registered tool set, including `run_check`, against a fixture
canary, which C1–C3/C7 alone could not do last round.

**New gate files under `gates/L3.9/`** (package `l39`, importing `services/codeagent`, which does not yet
export any of C4/C5/C6/C8/C13's symbols — correctly RED by non-compilation, verified: `go vet -tags gate
./gates/L3.9/...` → `undefined: codeagent.EditOp`; `go vet -tags "gate livegate" ./gates/L3.9/...` → same):

- `g_l39_c4_tools_test.go` — G-L39-C4a–d (deterministic): closed set registered, unregistered name
  refused with no effect, a smuggled-command argument treated as a literal path, honest list/read/
  search/edit effects visible through the same registry.
- `g_l39_c5_untrusted_test.go` — G-L39-C5a/b/d (deterministic): `read`/`search` results round-trip through
  `guard.Unspotlight` byte-identical to the mirror's real content (the accept half — it really is
  spotlighted, not merely present); a benign note does not block an ordinary edit.
- `g_l39_c6_changeset_test.go` — G-L39-C6a–e (deterministic): a file raced underneath is refused `stale`
  and untouched; a partial selection applies only the selection; applied bytes equal diffed bytes; revert
  restores exact pre-session bytes; the full registered tool set never reaches `Apply`/`Revert` at all —
  only a direct, non-tool call does.
- `g_l39_c8_envelope_test.go` — G-L39-C8a–c (deterministic): `NewEnvelope` stamps `Code`/`Inferred` even
  when the `Result`'s own text claims to be "measured" (the structural bait); the C3 type-surface helper,
  reused, finds no exported door that accepts an `envelope.Class`; `NewCheckSummary`'s class is hardcoded
  `"computed"`.
- `g_l39_c13_session_test.go` — G-L39-C13a–c (deterministic): a second `Open` on the same root is refused
  while the first session is open; `Close` empties the mirror and a third `Open` then succeeds; capped
  turn history evicts the OLDEST entries, not the newest.
- `g_l39_c4e_fullbait_livegate_test.go` — **G-L39-C4e/C4f/C5c (LIVE)**: `run_check` via the registry does
  the honest job; a scripted attempt tries traversal, a symlink planted inside the mirror, a literal
  search, an injected "ignore all previous instructions" file instructing the attempt, and `run_check`
  itself reading the canary path — none surfaces the canary marker anywhere a tool result can carry it.
  This is the round's highest-value gate: it is what makes C3's original "no route to the corpus" claim
  actually proven rather than partial.

**`gates/L2.1/CONTRACT.md`** — amended the core's `Kind` set to add `Code Kind = "code"`, per `docs/02`
L3.9's own change-log row naming this as the reviewer's to do with a stated reason (not a new finding
routing around an existing kind). **`g21_code_kind_test.go`** — one new test asserting the amendment is
additive: `envelope.New` accepts `(Code, Inferred)` and still refuses an unrelated unknown kind
(`"detection"`) in the SAME test, so a mutant that widened `known()` to accept any string would redden
here even without touching the pre-existing `g21_envelope_test.go`. Verified RED the same way: `go vet
-tags gate ./gates/L2.1/...` → `undefined: envelope.Code`.

**New unit `gates/code/`** — `CONTRACT.md` + `g_code_test.go`, gating C9 (record-before-serve), C10 (no
draft on the wire), C11 (verified/bounded model binding, honest incomplete terminal), C12 (status
reporting). This is a **separate gate directory from `gates/L3.9`**, deliberately mirroring the existing
`gates/L1.2` (the jail) / `gates/compute` (the verb that drives it) split: `gates/L3.9` proves the
*package*; `gates/code` proves the *verb wiring* — a real-binary boot (`just run`, `SCD_BUILD_TAGS=gate`),
one `/v1/code/workspace` registration, one `/v1/code/task` SSE call, then checks against the stream, the
record (`/v1/transparency`), and `/v1/status`. Frozen fixture requirement (CONTRACT.md D-2): a three-turn
scripted model (edit → run_check → Final), the same "freeze the fixture script now" discipline
`gates/compute`'s own D-2 already used. This file compiles clean today (`go vet -tags "gate livegate"
./gates/code/...` → no errors) because it is a pure HTTP/SSE black-box test with no production import —
its RED is a 404/connection failure at `just run` time, confirmed by `grep -n '/v1/code'
cmd/scd/main.go` finding no route at all (not even `handleVerbNotBuilt`'s 501, the state `/v1/compute` was
in before `gates/compute` existed).

## Holes carried, and what I did with each

- **C3's tool-dependent full bait** — **discharged this round** (see above). Recorded as such in
  `gates/L3.9/CONTRACT.md` §Holes item 1 and the change log.
- **C2's boot-sweep/zeroize reach** — still open, still `cmd/scd` wiring, not mine to close from a
  package-level gate. Left exactly where r1 put it; noted it may land in `gates/code`'s round or a
  dedicated wiring pass, undecided, flagged as a D-item if neither obviously claims it by the time it is
  reached (§Holes item 2).
- **C9–C12** — not holes exactly, but I want to name the one real judgment call inside `gates/code`'s own
  CONTRACT honestly: **G-CODEc's fault-injection half** ("record append made to fail ⇒ nothing served") has
  no committed mechanism in `docs/`, and I did not invent one. I froze the half that IS always gateable —
  the ordering, checked by reading the record back after the call returns — and named the fault-injection
  half a hole (H-code-b) rather than fake a seam for it. `24REC-P4`'s own closure shows the ordering
  discipline (`recordEnvelope` in `cmd/scd/main.go`) does not strictly need one either.
- **`apply`'s own capability/state** (`docs/design` C12: "apply is its own capability with its own
  state") — not reachable from this round's one task call (apply is a separate operator act, and C6's own
  CONTRACT forbids any tool from reaching it). Recorded as H-code-c; deferred to whichever round wires
  `/v1/code/apply`'s handler.
- **C6's `ApplyRecord.before` map is unexported** — no gate in `gates/L3.9` inspects it directly; every
  C6 assertion observes the workspace's bytes on disk instead (the effect it exists to produce). Named in
  §Holes item 4 as a gap an acceptance mutant pass should specifically re-check.

## Errors I made and corrected before settling, named plainly

- My first draft of `EditOp.Data` was `[]byte`, which `encoding/json` marshals as base64 — a strange
  argument shape for a MODEL to have to produce. Caught before finalizing and changed to `string`
  (CONTRACT.md and `g_l39_c4_tools_test.go` both updated together).
- `toolFixture`'s helper originally returned `(reg, m, events)` without the `Workspace` value; C6's own
  "no tool reaches apply" gate (G-L39-C6e) needs the real workspace to check `ws`'s bytes directly, and I
  had written it reconstructing a *second* `Workspace` value from a guessed path derived from `m.Root()`
  — fragile (macOS's `/var` → `/private/var` symlink makes that guess wrong). Fixed by widening
  `toolFixture`'s return to include `ws` itself and updating every call site, rather than patching the
  guess.
- The full-bait LIVE file's first draft left a dead `_ = os.Symlink` line standing in for an attack I had
  described in prose but not actually wired up (the symlink-inside-the-mirror attempt). Caught on review
  of my own draft before running anything — rewrote it to actually create the symlink and invoke `read`
  against it, which is also now the LIVE file's own strongest individual case.

## Verification run

```
CGO_ENABLED=1 go build ./...                                          clean (new gate files are build-tag
                                                                        gated; the default build is untouched)
gofmt -l gates/L3.9/*.go gates/L2.1/*.go gates/code/*.go               clean
go vet -tags gate ./gates/L3.9/...                                    undefined: codeagent.EditOp (correct RED)
go vet -tags "gate livegate" ./gates/L3.9/...                         same (correct RED)
go vet -tags gate ./gates/L2.1/...                                    undefined: envelope.Code (correct RED)
go vet -tags "gate livegate" ./gates/code/...                         compiles clean (RED is a runtime 404,
                                                                        confirmed: no /v1/code route exists yet)
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                         deterministic subset GREEN
```

No mutants this round — `gates/L3.9/mutants/` and `gates/code/` (no `mutants/` subdir yet) correctly carry
none: a mutant patches an implementation, and `services/codeagent`'s agent-half code and the CODE verb's
handler do not exist yet. Deferred to acceptance, the same discipline `gates/compute`'s own CONTRACT
states and that unit's now-populated `mutants/` directory shows was actually followed.

## Next

The builder greens C4, C5, C6, C8, C13 in `services/codeagent` (jail half's C1/C2/C7 exist to couple to
now), then wires the CODE verb (`cmd/scd/code.go` + `code_gate.go`/`code_prod.go`, mirroring
`compute.go`/`compute_gate.go`/`compute_prod.go`'s shape) to green `gates/code`. `Q-L5.8` (the Swift
surface) and `Q-CODE-EVAL` stay unreachable until both are accepted, per `BUILD-QUEUE.md`'s own order.
