# TODO — Q3: superd self-resolves its target and run dir (`gates/superd-resolve`)

*Builder memory. Unit selected per `PROMPT-BUILD.md` §2: `REVIEW-Q3-superd-resolve.md` is the newest
reviewer word, `BUILD-QUEUE.md` Q3 is QUEUED and first in queue order, `gates/superd-resolve/` exists and
is RED at HEAD (`core/bundlepath` does not exist — the correct starting state).*

## Gap analysis vs `GATES.md`/`CONTRACT.md`

`gates/superd-resolve/` ships `CONTRACT.md` + `g_sres_test.go` (nine gates, no `GATES.md` — the contract's
gate table is the definition of done here). Everything the gates need except two things already exists:

| owed | state |
|---|---|
| `core/bundlepath` package: `Layout{RunDir,Target}`, `ErrNotBundled`, `Resolve(execPath, homeDir)` | **ABSENT** — build it |
| `cmd/superd` calls it: env demoted to optional overrides, fail closed before side effects, mkdir the run dir | **ABSENT** — `loadConfig` hard-requires both env vars today (`main.go:53-61`) |
| `packaging/launchagents/com.superconductor.superd.plist` path-agnostic (G-SRES-g) | **ALREADY GREEN** — `BundleProgram`, no `SUPERD_TARGET_CMD`/`SUPERD_RUN_DIR`, only TICK/HYST_N/HYST_WINDOW. Regression-lock, not work. Do not touch it. |
| `gates/superd` + `gates/superd-deploy` stay green **unmodified** | both set BOTH env vars → the override path. Must not regress. |

## Order (what blocks what)

1. **`core/bundlepath/bundlepath.go`** — blocks everything. Stdlib only (`core-is-the-floor` depguard).
   - `RunDir = <home>/Library/Application Support/superConductor/run` (byte-identical to `Anchors.swift`).
   - bundle shape: `execPath` at `<root>/Contents/MacOS/<exe>`; target is the **nested**
     `scd.app/Contents/MacOS/scd` sibling-dir path — never the bare `Contents/MacOS/scd` (Finding A: AMFI
     SIGKILLs a bare nested Mach-O carrying the keychain entitlement).
   - refuse with `%w`-wrapped `ErrNotBundled` naming `execPath` when not bundle-shaped **or** when the
     nested target does not exist (contract: "the shape is not the evidence, the target existing is").
   - `RunDir` is populated even on refusal (contract explicitly permits; no gate constrains it) — that is
     what keeps the dev override path working from a plain build dir.
2. **`cmd/superd/main.go` `loadConfig`** — the wiring. Ordering is the whole unit:
   - resolve **run dir first** (override wins), **then** compose the target against the *effective* run
     dir. Compose-then-override is exactly what G-SRES-f kills.
   - `SUPERD_TARGET_CMD` set ⇒ existing `strings.Fields` parse, untouched (dev path, G-SRES-e).
     Unset **and** not bundled ⇒ return the resolve error ⇒ `log.Fatalf` ⇒ non-zero, named, path named.
   - `SUPERD_TICK`/`HYST_N`/`HYST_WINDOW` stay **required** — not install-location-specific, out of scope.
3. **`os.MkdirAll(cfg.runDir)` in `main`, AFTER `loadConfig` succeeds** — fail closed *before* the side
   effect (G-SRES-d; the no-half-swap ordering ratified at 24PROV-P3).
4. Run `go test -tags gate -count=1 ./gates/superd-resolve/` (`-count=1`: boots an external binary,
   invisible to the test cache — the COMPUTE runner fix).
5. Re-run `gates/superd` + `gates/superd-deploy` **unmodified** (acceptance obligation 2).

## Traps already known, so I do not re-learn them

- **`os.Executable()`, not `os.Args[0]`, not `os.Getwd()`** (G-SRES-c launches with a lying argv[0] via
  `exec.Cmd{Path,Args}` and CWD in the decoy tree). Resolve symlinks — `t.TempDir()` is `/var/folders/…`
  which is a symlink to `/private/var/…`; the gate's `canon()` compares resolved forms.
- **`Target` is an argv, never a shell string** (G-SRES-h: `superConductor 2.app`). The env override keeps
  `strings.Fields` — that is the *dev* path and it is unchanged by design.
- **Only mkdir the EFFECTIVE run dir.** G-SRES-e/f both assert the derived dir is *not* created when
  overridden.
- Commit paths explicitly — `git add -A` has swept reviewer gates into builder commits twice.

## HOLES

*(carried into `REPORT-Q3-superd-resolve.md`; nothing here blocks the build)*

- **H-b-compose** — the contract freezes `Resolve(execPath, homeDir) (Layout, error)` and a `Layout` whose
  `Target` is composed against the *derived* `RunDir`. Under a partial `SUPERD_RUN_DIR` override superd
  needs the same argv composed against the *overridden* dir. Two shapes were available: superd rewrites
  `Target[2]` (positional, fragile — a caller reaching into an index of a frozen struct), or the argv shape
  lives in one exported place. I took the second: `bundlepath.Compose(targetExec, runDir) []string`, used
  by `Resolve` itself and by superd. It is **additive** to the frozen seam, not a change to it — `Resolve`'s
  signature and `Layout`'s fields are exactly as frozen. Flagged because the reviewer, not I, owns whether
  the seam may grow.
- **H-b-homeerr** — if `os.UserHomeDir()` fails, `RunDir` is underivable, so `Resolve` is never reached and
  the returned error is *not* `ErrNotBundled`. G-SRES-d only exercises the not-bundled path, so nothing
  constrains this. Behaviour chosen: return the error, let an override still satisfy both values (that is
  the dev path), fail closed otherwise. Recorded so it reads decided.
- **H-b-appname** — `Resolve` does **not** require the bundle root to end in `.app`, nor the executable to
  be named `superd`. The evidence it requires is the `Contents/MacOS` shape **plus the nested target
  existing**, per the contract's own words. A stricter `.app` check would also pass every gate; I did not
  add it because it would refuse a correctly-shaped install for a cosmetic reason.
- **H-b-appsupport** (reviewer's `H-sres-appsupport`, confirmed from the build side) — the
  `Library/Application Support` segment is a Go string literal that merely *agrees* with `Anchors.swift`'s
  platform API. Nothing in the repo makes them fail together. Not solvable from Go; not solved here.

## Status

- [x] 1. `core/bundlepath`
- [x] 2. `cmd/superd` wiring
- [x] 3. mkdir-after-validate
- [x] 4. `gates/superd-resolve` green — 9/9
- [x] 5. `gates/superd` + `gates/superd-deploy` green unmodified
