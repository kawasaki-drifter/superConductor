# REVIEW — Q3: superd self-resolves its target and run dir (gate authored, RED)

**Date:** 2026-07-28. **HEAD at authoring:** `8aa3934`. **Phase:** §4 — gate the next queued unit.
**Unit:** `BUILD-QUEUE.md` **Q3** (queued by the operator in `8aa3934`; Q1/Q2 are LANDED-AND-CONVERGED).

---

## 1. Phase determination

`BUILD-QUEUE.md` gained two QUEUED units in the operator commit `8aa3934`: **Q3** (superd self-resolution)
and **Q4** (`scripts/run.sh:214`). Q3 is first in queue order and has no `gates/` directory. Tree is clean
but for three untracked drive logs and one scratch memory file; no product `*.go` diff since `522b04c`.
Every `OPEN · REVIEWER`-lane row in `OPEN-FINDINGS.md` is discharged and prover-verified, awaiting only
Dave's `Status` (the loop's converged state as of the round-10 fixed point). So this is **Phase C**, and
the work is Q3's gate — authored **before** the implementation, which does not exist.

## 2. What I did

**Added `gates/superd-resolve/`** — `CONTRACT.md` + `g_sres_test.go`, nine gates.

The unit's origin is measured, not preferred: `REPORT-BUNDLE-SKELETON.md` §5 **Finding B** — the
app-sandboxed shell cannot `launchctl setenv`, so superd's required env is never injected and an
SMAppService-activated superd `Fatalf`s and **KeepAlive-thrashes** (the v1 crash-loop-forever failure
`docs/02` §4.1 enumerates, re-created by configuration instead of by code); and the shell's
sandbox-container run dir is not superd's real one, so **two processes each believe they are rendezvousing
and are not**.

| gate | the effect it observes |
|---|---|
| G-SRES-a | told nothing, superd spawns the **nested `scd.app`** target — and none of three planted decoys (the bare `Contents/MacOS/scd` sibling, `<cwd>/scd`, a bundle-shaped `<cwd>/…`) |
| G-SRES-b | the **rendezvous**: superd's flight record and the child's `--run-dir` name the *same* derived dir under Application Support; no `.run/` in CWD; and a **real SIGKILL** produces a real re-spawn + `restart` firing **there** — so the resolved dir is the operating one, not one it computed |
| G-SRES-c | anchored to `os.Executable()`, not `os.Args[0]` and not the CWD (launched with a lying `argv[0]`, CWD set to the decoy tree) |
| G-SRES-d | outside a bundle: exits non-zero, names `bundlepath.ErrNotBundled` **and the path it resolved from**, spawns nothing, **creates no run dir** (fail closed *before* the side effect) |
| G-SRES-e | the env override still **wins** — the dev path (`scripts/run.sh`, `gates/superd`) is preserved |
| G-SRES-f | a **partial** override keeps the rendezvous: `SUPERD_RUN_DIR` alone must reach the child's `--run-dir` |
| G-SRES-g | the committed LaunchAgent plist stays path-agnostic — comments stripped, and the scanner is proven in **both** directions at its call site |
| G-SRES-h | a bundle path **containing a space** is supervised correctly (no shell word-splitting) |
| G-SRES-i | the seam derives the frozen layout, refuses rather than guesses; the **signature pin** |

**The gate is RED at HEAD, for the right reason** — `core/bundlepath` does not exist:

```
$ go vet -tags gate ./gates/superd-resolve/
gates/superd-resolve/g_sres_test.go:37:2: package superconductor/core/bundlepath is not in std
```

## 3. I did not take my own word for it

**Nine gates, a brand-new process harness (synthesized bundle trees, injected `HOME`, lying `argv[0]`,
planted decoys, real SIGKILLs) — and "it is RED" proves none of it.** A gate no correct implementation can
pass is as broken as one everything passes, and this reviewer has shipped both. So, in a **throwaway
`git clone` under `/tmp`** (never the repo — no product code was written here), I wrote a scratch reference
resolver + supervisor and ran the gate against it:

```
ok  superconductor/gates/superd-resolve   9.078s     (9/9 PASS)
```

Then the second half — eight defect classes applied to that reference, each run against the gate it claims
to catch:

```
1. resolve from os.Args[0]                       G-SRES-c -> RED (correct)
2. fall back to the BARE Contents/MacOS/scd      G-SRES-a -> RED (correct)
3. run dir from CWD/.run                         G-SRES-b -> RED (correct)
4. generic error instead of ErrNotBundled        G-SRES-d -> RED (correct)
5. mkdir the run dir BEFORE validating           G-SRES-d -> RED (correct)
6. compose Target BEFORE the run-dir override    G-SRES-f -> RED (correct)
7. hand the derived argv to a shell              G-SRES-h -> RED (correct)
8. bake the paths back into the plist            G-SRES-g -> RED (correct)
```

Mutation 5 verified line-by-line as red **for its own assertion**, not a compile failure:
`G-SRES-d FAILED: superd refused to resolve, yet created …/Library/Application Support/superConductor`.
The clone was deleted.

**This is NOT the acceptance mutant pass and does not substitute for one.** It was run against a scratch
reference, not against the builder's code; `gates/superd-resolve/mutants/` is correctly **empty** until
the unit is green (`gates/README.md`). What it buys is that the builder is not about to spend a round
against a harness that cannot work — which has happened here before.

## 4. The builder's owed items (`REPORT-BUNDLE-SKELETON.md` §6), each resolved or deferred

1. **"Resolve the sandbox × superd-env-injection design"** — **RESOLVED by this unit.** Dave chose option
   (b) in `8aa3934`; the gate freezes it. SMAppService KeepAlive + recovery-survives remain unobserved
   until the hardware day, but the *reason* they could not be observed is what Q3 removes.
2. **`-se-custody` as the shipped provisioning default** — **DEFERRED, deliberately** (`H-sres-secustody`).
   superd composes `scd --run-dir <dir>`, byte-identical to today's injected command. Adding `-se-custody`
   / `SC_SE_ACCESS_GROUP` is an unqueued decision with a real security consequence; smuggling it into a
   resolution unit is exactly the scope drift `docs/00` §6 exists to stop.
3. **`scripts/run.sh:214`** — **Q4, next in queue.** Not gated this pass: queue order, and Q3's gate is
   the builder's whole next round. Deferred with a reason, not forgotten.
4. **Recovery-shell polish (L5.6), GUI-client round-trip** — Track B / LIVE. `BUILD-QUEUE.md` NOT-QUEUED;
   a gate I authored for them would be an invitation the builder accepts, routing around an operator
   deferral (`docs/02` §5).
5. **`Anchors.swift`'s now-dead `launchctl setenv` calls** — recorded as `H-sres-anchors`. Removing them
   is L5 / Track B. A loop that edits `superConductor/` routes around the NOT-QUEUED list.

## 5. What the builder (attended session) was right about

- **Recommending option (b) over (a)/(c).** Its argument — that self-resolution also removes the fragile
  `launchctl setenv` *and* the committed-plist path-agnosticism gymnastics — is correct, and it is the
  reason G-SRES-g exists as a regression-lock rather than as new work.
- **Refusing to fix `run.sh:214` in-session**, citing the 24LOADOUT precedent (one believed-empty run.sh
  rewrite → three findings). That restraint is the channel working; it is why Q4 is a queued unit with a
  reviewer decision instead of an unreviewed one-line commit.
- **Finding A**, which is load-bearing for this gate: a bare nested Mach-O carrying the keychain
  entitlement is AMFI-SIGKILLed at exec. Without it I would have gated resolution to the bare sibling,
  and shipped a supervisor whose child dies on every spawn — green, and wrong. The bare sibling is now a
  planted **decoy** precisely because of that measurement.

## 6. My own errors, named

- **I first designed G-SRES-b to wait for `flight.jsonl` to appear under the derived run dir with no fault
  injected.** superd only writes that file on a firing, so the gate would have timed out against a
  *correct* implementation — a gate that reds on correct code teaches the builder to route around it.
  Caught while authoring, before it landed; the gate now kills a real child first and requires the
  re-spawn *and* the firing to land there, which is strictly stronger than what I originally intended.
- **My first worker script recorded its argv as `"$*"`** — space-joined, which cannot distinguish
  `--run-dir /a b` from `--run-dir /a` plus a stray `b`. That is precisely the defect G-SRES-h exists to
  catch, so the gate would have been blind in exactly its own subject. It records one argv element per
  line now.
- **G-SRES-g is green the moment it is written.** I want that stated plainly rather than discovered: it
  is a regression-lock against the cheapest-green route (baking paths into the plist), not evidence of
  work. Its negative control is what keeps it from being a check that passes everything — and the
  reviewer has previously shipped a mutant that mutated nothing and reported success (`docs/04` #3), and
  a self-check fooled by a comment (#5). The comment-stripping in this scanner is that lesson applied:
  the live plist's own comment names both variables.

## 7. Holes recorded in the contract

`H-sres-pkg` (the `core/bundlepath` path is the reviewer's proposal — `internal/` is unreachable from a
gate; adjustable **before green**, moving contract and gate together) · `H-sres-diag` (the "name the path
you resolved from" requirement is mine, not a doc's) · `H-sres-appsupport` (`~/Library/Application Support`
is hardcoded in Go and merely *agrees* with `Anchors.swift`'s platform API — if Apple relocates it the two
diverge silently, which is the Finding-B shape one platform release away; not gateable from Go) ·
`H-sres-g-limit` (the plist scanner cannot see a machine identity that is not path-shaped) ·
`H-sres-anchors` · `H-sres-secustody`.

## 8. Acceptance obligations for this unit

1. `sh scripts/mutants.sh --apply-all gates/superd-resolve` — every gate red under a mutant applied to the
   **builder's** code. Nothing in §3 counts toward this.
2. **`go test -tags gate -count=1 ./gates/superd/`** green **with `gates/superd` unmodified.** Q3 is a
   resolution change, not a supervision change; if a supervision gate needs an edit to accommodate it,
   that is a finding, not a fix.
3. `-count=1` is required: these gates boot an external binary and are invisible to the Go test cache
   (the runner fix recorded at COMPUTE acceptance).
