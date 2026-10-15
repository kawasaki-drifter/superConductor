# REVIEW-CODE-r1 — gate the jail half of L3.9 (CODE: the workspace agent)

**Tree:** `surface/code`. **Phase:** §4 GATE THE NEXT UNIT (`gates/L3.9` did not exist; nothing in this
tree is mid-build). **Queue:** `BUILD-QUEUE.md` Q-L3.9, worked first per this tree's scope.

## What I did

Authored `gates/L3.9/CONTRACT.md` and the executable gates for the **jail half** — C1, C2, C3, C7 — per
`docs/design/L3.9-L5.8-code-surface.md`'s own ordering ("jail before tenant"; "Units and order in this
tree," step 1). C4–C6, C8–C13 are **not gated this round** — their signatures would couple to a
tool-registry surface (C4) and a change-set/apply surface (C6) that do not exist yet; freezing them now
would repeat the exact "two speculative, mutually-coupled surfaces" mistake `gates/L3`'s own CONTRACT
recorded once and declined to repeat. Recorded as holes in `gates/L3.9/CONTRACT.md` §Holes.

New package designed: `services/codeagent` (additive, per `ops/conductor/ADDENDUM.md` §0). It is built
entirely on top of `services/sandbox` (L1.2), **unamended** — `NewCheckRunner` is a thin call to the
frozen `sandbox.NewRunner()`, and `RunCheck` gets the "read=mirror+interpreter, write=mirror" profile
C7 asks for by calling the existing `Runner.Run(code, corpusDir, scratchDir, lim)` with
`corpusDir == scratchDir == mirror.Root()` — confirmed against the real `buildProfile` source
(`services/sandbox/sandbox.go`) that passing the same directory for both arguments unions the read
allowance and keeps the one write allowance, with no new Seatbelt profile code and no reopening of
`gates/L1.2`.

Files:
- `gates/L3.9/CONTRACT.md`
- `gates/L3.9/helpers_test.go` (`//go:build gate`)
- `gates/L3.9/helpers_livegate_test.go` (`//go:build livegate`)
- `gates/L3.9/g_l39_c1_workspace_confined_test.go` (7 tests, `gate`)
- `gates/L3.9/g_l39_c2_mirror_isolated_test.go` (5 tests, `gate`)
- `gates/L3.9/g_l39_c3_no_corpus_route_test.go` (2 tests, `gate`)
- `gates/L3.9/g_l39_c7_checks_jailed_test.go` (8 tests, `livegate`; also carries C3's
  jail-enforcement witness, `TestGL39C7c_StoreReadDeniedByEnforcement`)
- `gates/L3.9/mutants/PLAN.md` (planned, not finalized — `services/codeagent` does not exist yet;
  same position `gates/L1.2`'s own PLAN.md recorded)

## Verification before freezing

`services/codeagent` does not exist, so `go vet`/`go build` against the real tree correctly reports
`package superconductor/services/codeagent is not in std` — the intended RED-by-construction state
(`gates/L3`'s own precedent: "they will not compile until the builder builds. That is correct.").

To verify the CONTRACT's signatures are internally self-consistent and that the gate files actually
type-check against them (not merely that they parse), I wrote a throwaway stub implementation of every
signature in `services/codeagent` (trivial, do-nothing bodies), ran
`go vet -tags "gate livegate" ./gates/L3.9/... ./services/codeagent/...` (clean) and
`go test -tags gate ./gates/L3.9/...` against it, then **deleted the stub** — it was never committed
and `git status` after deletion shows only `gates/L3.9/` as new. Against the do-nothing stub, 10 of 14
deterministic tests FAIL (the refusals and isolation checks the stub doesn't implement) and 4 PASS
trivially (`RootItselfServed`, `WorkspaceUntouchedBySessionEffects`, `ClosedSessionLeavesNoMirror`,
both C3 type-surface tests) — the expected mixed result for a stub that does nothing, and evidence the
gates discriminate rather than passing vacuously against an empty implementation.

## Design decisions recorded

1. **C1's containment/exclusion check must be by file IDENTITY, not resolved-string comparison.**
   `filepath.EvalSymlinks` corrects a symlink component but not a non-symlink component's casing, so on
   this product's target volume (case-insensitive, case-preserving APFS) two spellings of the same real
   directory produce two different canonical strings. `services/knowledge/staging_shred.go`'s own
   comment names this exact mistake as one "this project has now made twice" (lexical containment over
   greps and mount points); C1's gate (`TestGL39C1b`/`c`) is written so a third instance, on a surface an
   OPERATOR can aim (registering a workspace), is caught before it ships rather than measured after.
   `TestGL39C1c` (the case-folding half specifically) honestly `t.Skip()`s on a case-sensitive test
   volume rather than asserting something that volume cannot construct.
2. **Mirror takes its base directory from the caller**, exactly as `sandbox.WithWorkBase` does, for the
   same reason: the caller (cmd/scd, a later round) owns the run-dir tree that boot-sweep and zeroize
   already reach, and `Mirror` must land inside it rather than inventing a second destroyable location.
   `Mirror.Close()` itself DOES remove its tree (unlike `WithWorkBase`'s runner, which deliberately does
   not) — the two are not in tension: `Mirror` content is never mission-derived plaintext (C3 — there is
   no route for corpus text to reach it), so there is no TRACKB-SEAL-shaped secure-overwrite obligation
   on it, and "removed" (C2's own word) is satisfied by a plain `RemoveAll`.
3. **C3 is gated by two witnesses, explicitly neither sufficient alone** (CONTRACT.md §C3): a
   type-surface reflection check this round (no exported `services/codeagent` signature can carry a
   store handle or a bare `interface{}`), and the shared jail-enforcement witness in C7's livegate file.
   The full bait property — a scripted model trying every tool and path spelling — needs C4's tools and
   is recorded as a hole, not faked.

## Holes carried from the design doc / my own authoring

- C3's tool-dependent bait half (needs C4). Recorded in `CONTRACT.md` §Holes.
- C2's boot-sweep/zeroize reach (cmd/scd wiring, a later round). Recorded in `CONTRACT.md` §Holes.
- C4–C6, C8–C13 signatures: not frozen this round, reason given in `CONTRACT.md`'s header and §Holes.

## What I was not able to check

I could not run the `livegate` tests against a real Seatbelt jail this round (there is no
`services/codeagent` for them to call), so `TestGL39C7*` and the C3 jail-enforcement witness are
compile-verified only (via the stub), never executed for real. That execution happens once the builder
greens C1/C2/C3/C7 and I run the mutant pass (`gates/README.md` §3) — not before.

## Next

Builder greens C1, C2, C3, C7 against this CONTRACT. I run the mutant pass (finalizing
`gates/L3.9/mutants/PLAN.md` into runnable `.sh`/`.gate` pairs, foreground, to completion) before
calling the jail half done, then gate C4–C6, C8–C9 (the agent half), per the design doc's own order.
