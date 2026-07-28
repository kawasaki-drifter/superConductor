# REPORT — Q3: superd self-resolves its supervised target and run dir

**Date:** 2026-07-28. **HEAD at authoring:** `5916606`. **Unit:** `BUILD-QUEUE.md` Q3 / `gates/superd-resolve`.
**Gate authored by the reviewer at `c09049c`, RED at HEAD before this round** (`core/bundlepath` absent).

---

## 1. What I built

Two files. Nothing under `gates/` was touched — `git status --short gates/` is empty, and the committed
LaunchAgent plist is byte-unchanged (G-SRES-g is a regression-lock, not work).

### `core/bundlepath/bundlepath.go` — the seam

`Layout{RunDir, Target}`, `ErrNotBundled`, `Resolve(execPath, homeDir) (Layout, error)`, exactly as frozen
in `CONTRACT.md`, plus one addition flagged below (`H-b-compose`).

- `RunDir` = `<home>/Library/Application Support/superConductor/run` — the string that must stay
  byte-identical to `Anchors.swift`'s `runDir`, because nothing at runtime detects them diverging.
- bundle shape: `execPath` must sit at `<root>/Contents/MacOS/`; the target is the **nested**
  `scd.app/Contents/MacOS/scd` in that same `MacOS` dir — never the bare sibling, which AMFI SIGKILLs at
  exec when it carries the keychain entitlement (Finding A).
- refusal wraps `ErrNotBundled` with `%w` **and names the path examined**, for both the wrong-shape case and
  the bundle-shaped-but-no-helper case. The contract's own words drove the second: *"the shape is not the
  evidence, the target existing is."*
- `RunDir` is populated **on the error return too**. The contract permits this explicitly and no gate
  constrains it; it is what keeps a superd driven entirely by overrides (the `gates/superd` family) working
  from a plain build directory.

### `cmd/superd/main.go` — the wiring

- `resolveLayout()` anchors to `os.Executable()` **with symlinks resolved**. Not `os.Args[0]`, not
  `os.Getwd()`.
- `loadConfig()` derives first; `SUPERD_RUN_DIR` / `SUPERD_TARGET_CMD` are now **overrides**, no longer
  required. The cadence trio (`SUPERD_TICK`, `SUPERD_HYST_N`, `SUPERD_HYST_WINDOW`) stays required — not
  install-location-specific, so it stays in the plist, which is what keeps the plist honestly governed.
- **The ordering is the unit.** The run dir is resolved *before* the target argv is composed, and the
  composition consumes the resolved value (`bundlepath.Compose(lay.Target[0], c.runDir)`). The other
  order — compose against the derived dir, then overlay the override — is Finding B re-created inside one
  process, and it passes almost everything (see §3).
- `os.MkdirAll(cfg.runDir)` moved to `main`, **after `loadConfig` returns nil**. Fail closed *before* the
  side effect (the no-half-swap ordering ratified at 24PROV-P3). A refusal now exits non-zero having
  spawned nothing and created nothing.
- The env-override path keeps its existing `strings.Fields` parse, untouched — see `H-b-fields`, which is
  the one place that decision is still visibly sharp.

## 2. Gate state and the exact commands

```
$ go test -tags gate -count=1 -p 1 -v ./gates/superd-resolve/
--- PASS: TestGSResA_BundleResolvesNestedScdAndNothingElse (1.83s)
--- PASS: TestGSResB_RunDirIsTheSharedRealOneNotCWD          (0.44s)
--- PASS: TestGSResC_AnchoredToRealExecutableNotArgv0OrCWD   (1.83s)
--- PASS: TestGSResD_NotBundledFailsClosedNamedAndInert      (0.34s)
--- PASS: TestGSResE_EnvOverridesWinInsideABundle            (2.14s)
--- PASS: TestGSResF_PartialRunDirOverrideKeepsRendezvous    (0.44s)
--- PASS: TestGSResG_CommittedPlistIsPathAgnostic            (0.00s)
--- PASS: TestGSResH_BundlePathWithSpaceIsNotWordSplit       (1.83s)
--- PASS: TestGSResI_ResolveDerivesFrozenLayoutOrRefuses     (0.00s)
ok  superconductor/gates/superd-resolve  9.034s        (9/9)
```

**Acceptance obligation 2 — supervision unmodified:**

```
$ git status --short gates/                     # empty: nothing under gates/ was touched
$ go test -tags gate -count=1 -p 1 ./gates/superd/ ./gates/superd-deploy/
ok  superconductor/gates/superd         14.594s
ok  superconductor/gates/superd-deploy   5.352s
```

**Stop-checks:**

```
$ go build -tags gate ./gates/...        exit 0
$ just tripwire                          TRIPWIRE: deterministic subset GREEN
$ go test -tags gate -count=1 -run TestA03 ./gates/antipattern/
                                         13 rows — the measured floor, unchanged.
                                         bundlepath.Resolve and .Compose both have production callers.
```

`-count=1` throughout: these gates boot an external binary and are invisible to the Go test cache (the
runner fix recorded at COMPUTE acceptance).

## 3. I did not take green for evidence

Nine gates passing on the first run against a brand-new process harness is exactly the shape that has
lied here before, and the reviewer's §3 proof was run against a *scratch reference*, not against my code.
So I ran two throwaway defects against **my** implementation — the two that attack decisions I actually
made — and reverted each from git afterwards (`git diff` is empty; the gate is green again at HEAD):

| defect I applied to my own code | result |
|---|---|
| `resolveLayout` anchored to `os.Args[0]` instead of `os.Executable()` | **G-SRES-c RED**, naming the lying argv[0] and the CWD. G-SRES-a stayed **green** — so (c) is discriminating the anchor specifically, not just re-observing (a). |
| `c.targetCmd = lay.Target` (compose against the derived dir, override applied after) | **G-SRES-f RED**, naming both dirs. G-SRES-b stayed **green** — confirming the contract's own claim that (f) is the only observer of that ordering, and that the sharp defect is invisible to every other gate here. |

**This is not the acceptance mutant pass** and does not substitute for one; `mutants/` is the reviewer's
and is correctly empty until acceptance. It is only evidence that the gates observe my wiring rather than
passing regardless of it.

## 4. FINDINGS — things I believe are wrong, with the argument

### F-Q3-1 — the committed plist's comment now describes a mechanism that is both impossible and superseded. Parked, not fixed.

`packaging/launchagents/com.superconductor.superd.plist` still says:

> *superd's two install-location-specific inputs — `SUPERD_RUN_DIR` and `SUPERD_TARGET_CMD` (the bundled
> scd it spawns and keeps alive) — **are injected into the launchd user domain by the shell at
> registration (Anchors.swift)**, so this committed artifact stays path-agnostic.*

Both halves are now false. The injection is **measured impossible** (Finding B: the app-sandboxed shell
cannot spawn `launchctl setenv`), and after Q3 the artifact stays path-agnostic because superd *derives*
the two values — not because anything injects them. The file's prose is the only surviving explanation of
a mechanism that Q3 exists to replace, and an operator reading it would conclude the plist depends on
`Anchors.swift` running successfully.

**G-SRES-g cannot see this** — it strips XML comments before scanning, correctly and deliberately
(`docs/04` #5). So this is precisely a "comments are not evidence" residue, in a **governed, committed**
artifact, of exactly the class that has cost this project findings before.

**I did not fix it.** `BUILD-QUEUE.md`'s NOT-QUEUED list defers "the app bundle / packaging" to Track B,
and `packaging/` is bundle material; editing it to tidy prose during a resolution unit is scope drift of
the shape `docs/00` §6 exists to stop, and it would be a builder editing an artifact a gate reads. Parked
here for the reviewer or the operator. The correction is one comment paragraph; the decision is not mine.

### F-Q3-2 — the contract's rationale names `scripts/run.sh` as an env-override driver. It is not one.

`CONTRACT.md` twice justifies keeping the overrides by citing `scripts/run.sh` (*"that is how `scripts/run.sh`
and `gates/superd`, which run superd from a plain build directory, keep working"*). Measured:

```
$ grep -rn "superd" scripts/*.sh justfile     # no matches
```

Nothing in `scripts/` or the `justfile` launches superd at all. The **only** drivers of the override path
in the repo are `gates/superd` and `gates/superd-deploy`. The *conclusion* is unaffected — those two gates
are reason enough, and both are green unmodified — but the stated evidence is wrong, and this contract's
rationale is what a future round will read to decide whether the overrides may be dropped. If the answer
is "only the gates use them", that is a materially different decision from "the dev launcher uses them".
Not a gate defect; a change-log row at acceptance.

## 5. HOLES

- **H-b-compose — I added one exported function to the frozen seam, and the reviewer owns whether that is
  allowed.** `Resolve` returns a `Target` composed against the **derived** `RunDir`. Under a partial
  `SUPERD_RUN_DIR` override, superd must hand the child the **overridden** dir (G-SRES-f). Two shapes were
  available: superd reaches into `lay.Target[2]` and rewrites it (positional surgery on a frozen struct,
  and silently wrong the day the argv gains a flag), or the argv shape lives in exactly one exported place.
  I took the second — `bundlepath.Compose(targetExec, runDir) []string`, used by `Resolve` itself and by
  superd — so that composing against the wrong dir becomes a thing you cannot express rather than a thing
  you must remember. **`Resolve`'s signature and `Layout`'s fields are exactly as frozen; this is additive.**
  Flagged because "additive" is still growth of a seam I do not own.
- **H-b-fields — the override path still word-splits, and only the derived path is gated for it.**
  G-SRES-h proves a bundle at `superConductor 2.app` is supervised correctly *when derived*. Set
  `SUPERD_TARGET_CMD` to a path containing a space and `strings.Fields` still shreds it into a command that
  cannot exist. `CONTRACT.md` explicitly freezes that parse as unchanged ("superd's env override keeps
  whatever parsing it has today"), so this is deliberate and I left it alone — but it is a live defect on
  the dev path, invisible to every gate in this unit, and post-Q3 the only remaining users of that path are
  the two supervision gate packages. Recorded rather than silently preserved.
- **H-b-homeerr — if `os.UserHomeDir()` fails, the returned error is not `ErrNotBundled`.** `RunDir` is
  underivable, so `Resolve` is never reached. Nothing gates this. Chosen behaviour: return the error, let an
  override still satisfy both values, otherwise fail closed with a named startup error. Recorded so it reads
  decided rather than overlooked.
- **H-b-appname — `Resolve` does not require the bundle root to end in `.app`, nor the executable to be
  named `superd`.** It requires the `Contents/MacOS` shape **plus the nested target existing**. A stricter
  `.app` check would also pass all nine gates; I did not add it because it would refuse a correctly-shaped
  install for a cosmetic reason, and the contract names target-existence as the evidence. If the reviewer
  wants the stricter rule it is a two-line change and a contract row.
- **H-sres-appsupport, confirmed from the build side.** `"Library", "Application Support"` is a Go string
  literal that merely *agrees* with `Anchors.swift`'s platform API. Nothing in the repo makes the two fail
  together, and nothing at runtime detects the divergence — the rendezvous simply stops happening, silently,
  which is the Finding-B shape one platform release away. I could not close it from Go and did not pretend
  to. The reviewer's hole stands, now with a second measurement behind it.
- **What this unit still does not observe.** SMAppService registration, KeepAlive-does-not-thrash, and
  recovery-survives-app-death remain **unproven** — they are the hardware day. Q3 removes the *reason* they
  could not be observed; it does not observe them. Nothing here should be read as "the crash-loop is fixed
  on the box", only as "the configuration that caused it is no longer required."

## 6. Not done, deliberately

- **Q4 (`scripts/run.sh:214`)** — next in queue, a separate unit, not gated yet.
- **`Anchors.swift`'s now-dead `launchctl setenv` calls** (reviewer's `H-sres-anchors`) — Track B / L5,
  NOT-QUEUED. Still dead weight after this commit; still not mine to remove.
- **`-se-custody` as the shipped default** (`H-sres-secustody`) — unqueued, and it carries a real security
  consequence. superd composes `scd --run-dir <dir>`, byte-identical to what was injected before.

---

**Done is not mine to declare.** Green here plus the two probes in §3 is necessary and not sufficient: the
unit is done when `sh scripts/mutants.sh --apply-all gates/superd-resolve` reds every gate against **this**
code, which is the reviewer's pass.
