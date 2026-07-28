# `gates/superd-resolve` — superd self-resolves its supervised target and run dir from its own executable path: the frozen contract

*Written by the reviewer against `BUILD-QUEUE.md` **Q3**, `docs/00-PRODUCT.md` §6 (2026-07-27 vehicle row
as amended 2026-07-28), `docs/01-ARCHITECTURE.md` §5, `docs/02-DELIVERABLES.md` §D-L0, `docs/05-REPO.md`
§4, the frozen `gates/superd/CONTRACT.md`, and the two Track B artefacts this unit must rendezvous with
(`packaging/launchagents/com.superconductor.superd.plist`, `superConductor/Anchors.swift`) — **without
reading `cmd/superd`'s implementation.** The resolution behaviour does not exist yet; the daemon that will
host it does. Reading the host to shape the gate is the disease `docs/03` §3 names, so the seam below is
derived from the two artefacts superd must AGREE with, not from what superd currently does.*

This does not restate `gates/superd/CONTRACT.md`. That contract froze **supervision**; this one freezes
**resolution**. They compose: after Q3, the supervision effects (G-SUPERD-a/b/c) must hold **unchanged**
over a superd that was told nothing.

---

## Why this unit exists — the measured finding, not a preference

`REPORT-BUNDLE-SKELETON.md` §5 **Finding B**, measured on the box 2026-07-28:

- the app-sandboxed shell **cannot spawn `/bin/launchctl setenv`**, so `SUPERD_TARGET_CMD` /
  `SUPERD_RUN_DIR` are **never injected** → an SMAppService-activated superd `Fatalf`s on missing required
  env and **KeepAlive-thrashes** (the v1 crash-loop-forever failure `docs/02` §4.1 enumerates, re-created
  by configuration instead of by code);
- the shell's run dir is inside its **sandbox container**; superd, a non-sandboxed LaunchAgent, would use
  the real `~/Library/Application Support` — **they would not share a run dir.** Two processes that each
  believe they are rendezvousing and are not.

Operator decision (Dave, 2026-07-28, `BUILD-QUEUE.md` Q3, option (b)): **superd derives both from its own
executable path.** Environment variables become **optional dev OVERRIDES, never required.**

**This is a RESOLUTION change, not a SUPERVISION change.** `gates/superd` must stay green **unmodified** —
that is an acceptance obligation of this unit, checked mechanically at the mutant pass, not a claim.

---

## The frozen seam

`cmd/superd` is a `main`; a gate cannot import it, and a gate that only boots a binary cannot red on
signature drift. So the derivation lives in an importable L0 package:

```go
// superconductor/core/bundlepath

// Layout is superd's install-location-specific configuration, derived rather than injected.
type Layout struct {
    RunDir string   // absolute. The shared rendezvous dir. superd creates it if absent.
    Target []string // argv of the supervised process. Target[0] is an absolute path.
}

// ErrNotBundled is returned when the executable is not inside a superConductor bundle
// and no override supplies the value. Fail closed — never guess.
var ErrNotBundled = errors.New(...)   // message is the builder's; the IDENTITY is frozen

// Resolve derives the Layout from the running executable's own path and the user's
// home directory. Both are parameters so the gate can drive it hermetically.
func Resolve(execPath, homeDir string) (Layout, error)
```

`core/bundlepath` imports stdlib only (the `core-is-the-floor` depguard rule in `.golangci.yml` holds
trivially). **`internal/` is not available**: `cmd/superd/internal/...` is importable only from under
`cmd/superd/`, so a gate could never see it — the seam must be a normal package.

### The derivation, frozen

| | |
|---|---|
| `execPath` | the running executable's own path — **`os.Executable()`, with symlinks resolved**. Not `os.Args[0]`, not `os.Getwd()`. Gated: **G-SRES-c**. |
| `homeDir` | **`os.UserHomeDir()`** (which is `$HOME` on darwin). This is what makes the gate hermetic and it is what a non-sandboxed LaunchAgent sees. |
| `RunDir` | `<homeDir>/Library/Application Support/superConductor/run` — **byte-identical to `Anchors.swift`'s `runDir`.** If these two disagree the rendezvous silently fails, which is half of Finding B. |
| bundle root | `execPath` must sit at `<root>/Contents/MacOS/superd`; bundle root is that path's grandparent-of-dir. |
| `Target` | `[<root>/Contents/MacOS/scd.app/Contents/MacOS/scd, "--run-dir", RunDir]` — **byte-identical to `Anchors.swift`'s composed `SUPERD_TARGET_CMD`**, and to how `scripts/run.sh:151` launches scd. The nested `scd.app` path is not cosmetic: a **bare** `Contents/MacOS/scd` carrying the keychain entitlement is AMFI-SIGKILLed at exec (Finding A, proven). Resolving to the bare sibling ships a helper that dies on every spawn. |
| `Target` is `[]string`, not a string | superd's *env override* keeps whatever parsing it has today (unchanged — `gates/superd` must stay green). The **derived** path is an argv, so a bundle installed at a path containing a space is not word-split into a wrong command. `~/Downloads/superConductor 2.app` is the ordinary case, not the exotic one. Gated: **G-SRES-h**. |

### Fail closed — and fail closed *before* any side effect

Not bundle-shaped (or bundle-shaped but the nested `scd` is absent), and no override supplying the value
⇒ **`ErrNotBundled`**, superd exits **non-zero**, having **spawned nothing** and **created no run dir**.

*Validate before you act* is the ordering this project already ratified for a failed sealed reopen
(`24PROV-P3`: a failed reopen must leave the old state byte-intact, no half-swap). A superd that mkdirs a
run dir and then dies leaves an operator a directory that looks like a working install.

"Never guess" is the point: **there is no fallback to the bare sibling, to `$PWD`, or to `.run/`.** A
guess is how a supervisor supervises the wrong binary and reports success.

*Only the **target** can be underivable — `RunDir` is derivable from `homeDir` alone and always succeeds.
So `Resolve` may return a populated `RunDir` alongside `ErrNotBundled`, and the caller may treat the
refusal as moot when an override supplies the target (that is how `scripts/run.sh` and `gates/superd`,
which run superd from a plain build directory, keep working). **No gate constrains that choice** — G-SRES-i
inspects `err` only. Recorded so the ambiguity reads decided, not overlooked.*

### Overrides

`SUPERD_TARGET_CMD` and `SUPERD_RUN_DIR` remain honoured and **win** when set. They are **independent** —
setting one must not require the other, and overriding **only** the run dir must still hand the child
`--run-dir <the overridden dir>`. A derivation that composes `Target` against the *derived* run dir and
then overrides `RunDir` afterwards breaks the rendezvous **under exactly the configuration dev uses**;
that is Finding B's second half re-created one layer down. Gated: **G-SRES-f**.

`SUPERD_TICK`, `SUPERD_HYST_N`, `SUPERD_HYST_WINDOW` are **not** install-location-specific — they stay in
the committed plist and are out of this unit's scope.

---

## The gates

| id | effect observed |
|---|---|
| **G-SRES-a** | **Bundle-shaped, told nothing: the NESTED scd is really spawned — and nothing else is.** superd is installed at `<bundle>/Contents/MacOS/superd`, launched with **no** `SUPERD_TARGET_CMD` / `SUPERD_RUN_DIR`, `HOME` pointed at a temp home, CWD somewhere unrelated. Three **decoys** are planted, each a real executable that records its own PID if it ever runs: the **bare sibling** `Contents/MacOS/scd` (row 109's original shape, the AMFI casualty), `<cwd>/scd`, and a full bundle-shaped `<cwd>/Contents/MacOS/scd.app/Contents/MacOS/scd`. RED unless the nested target really ran **and** every decoy stayed cold. |
| **G-SRES-b** | **The rendezvous is real, and it is the dir supervision actually operates in.** superd's `flight.jsonl` appears under `<home>/Library/Application Support/superConductor/run`; the child's argv carries `--run-dir <that same dir>`; **no `.run/` is created under CWD**. Then a **real SIGKILL** of the child produces a **new incarnation** and a `restart` firing **in that flight record** — so the resolved dir is the operating one, not a path superd merely computed. |
| **G-SRES-c** | **Resolution is anchored to the real executable — not `argv[0]`, not the CWD.** Same layout as (a), but superd is exec'd with a **lying `argv[0]`** and its CWD is the directory holding the bundle-shaped decoy. The nested target must still be the one that runs. This is the gate an `os.Args[0]` or `os.Getwd()` implementation cannot pass, and both are ordinary things to write. |
| **G-SRES-d** | **Outside a bundle with no overrides: fails closed, named, having done nothing.** superd at `<tmp>/plain/superd`, decoys beside it and in CWD. Exit non-zero within budget; stderr carries `bundlepath.ErrNotBundled`'s message **and the executable path it resolved from** (an operator must learn *where it looked*); **no decoy ran**; **no run dir was created** under the temp home. |
| **G-SRES-e** | **The override still wins (the dev path is preserved).** Inside a bundle, with both env vars set, superd supervises **the env target** and records into **the env run dir**; the nested target stays cold and the derived home run dir is never created. |
| **G-SRES-f** | **A PARTIAL override keeps the rendezvous.** Inside a bundle with **only** `SUPERD_RUN_DIR` set: the nested target is still resolved and spawned, superd's flight record is in the **overridden** dir, and the child's `--run-dir` is the **overridden** dir. Compose-then-override is RED here. |
| **G-SRES-g** | **The committed superd LaunchAgent plist carries no install-location-specific configuration.** `BundleProgram` stays bundle-**relative**; no `SUPERD_TARGET_CMD` / `SUPERD_RUN_DIR` entry; no absolute machine path anywhere in the **non-comment** body. Green at authoring time **by design**: its job is to forbid the cheapest-green alternative — baking the paths into the artefact, which "solves" Q3 while re-breaking the path-agnosticism that makes a committed plist honestly governed. Carries its own **negative control** (the scanner is run over a synthesized violating plist and must flag it), because a scanner that flags nothing passes everything. Comments are **stripped before scanning**: the live plist's comment mentions both variable names, and a check fooled by a comment is `docs/04` #5, already committed once in this project's own mutants. |
| **G-SRES-h** | **A bundle path containing a space is supervised correctly.** The nested target runs and its `--run-dir` is intact — no shell word-splitting anywhere on the derived path. |
| **G-SRES-i** | **The seam derives the frozen layout, and refuses rather than guesses.** Direct on `bundlepath.Resolve`: correct `RunDir` + `Target` for a bundle-shaped exec path; `errors.Is(err, ErrNotBundled)` for a non-bundle path **and** for a bundle-shaped path whose nested `scd` is absent. This is the **signature pin** (`gates/README.md`: the gate imports the real package, so drift does not compile, and a gate that does not compile is red). It is secondary — a correct `Resolve` that superd never calls is green here and RED at (a), (b), (c). |

**What each gate cannot see, and where that is covered:** (a)/(c)/(h) prove *which* executable is spawned
but not that the run dir is the operating one — (b) does that. (b) proves the rendezvous under derivation
but not under override — (e)/(f) do that. (i) proves the derivation but not that it is wired — (a) does.
(g) is the only textual gate here; it observes a **declarative artefact launchd reads verbatim**, not code
text standing in for behaviour, and its limit is stated below.

---

## What this unit is NOT

- **Not SMAppService registration, KeepAlive, or recovery-survives-app-death.** Those are the OS keeping
  superd alive and Track B's exit criteria 3/5b — LIVE, on the hardware day. This unit removes the *reason*
  they could not be observed (Finding B); observing them is not loop work.
- **Not a supervision change.** `gates/superd` G-SUPERD-a/b/c must pass **unmodified**. If a supervision
  gate needs an edit to accommodate this unit, that is a finding, not a fix.
- **Not `Anchors.swift`.** After Q3 the shell's `launchctl setenv` calls are dead weight (they were already
  inert under the sandbox). Removing them is Track B / L5 — **not queued**, and a loop that edits
  `superConductor/` routes around `BUILD-QUEUE.md`'s NOT-QUEUED list. Recorded as **H-sres-anchors**.
- **Not the `-se-custody` default** (`REPORT-BUNDLE-SKELETON.md` §6). superd composes
  `scd --run-dir <dir>` here, byte-identical to today's injected command; adding `-se-custody` or
  `SC_SE_ACCESS_GROUP` is a **separate, unqueued** decision with a real security consequence. Widening
  this unit to smuggle it in would be exactly the scope drift `docs/00` §6 exists to stop. Recorded as
  **H-sres-secustody**.

## Holes (recorded)

- **H-sres-pkg — `core/bundlepath` is the reviewer's proposed path.** `docs/05` §2 names the layout but no
  such package; `internal/` is unavailable to gates (see above). The *derivation* is doc- and
  artefact-frozen; the package path is adjustable **before green**, moving this contract and the gate
  together (the same clause as `gates/superd` H-superd-shape). After green, frozen.
- **H-sres-diag — "stderr names the executable path it resolved from" is the reviewer's requirement**, not
  a doc's. It is defensible as the anti-guessing evidence (an operator on an air-gapped box must learn
  *where superd looked*, not merely that it refused) and it is what distinguishes a named refusal from the
  pre-Q3 `Fatalf`. Adjustable before green; flagged so it does not read as doc-derived.
- **H-sres-appsupport — `~/Library/Application Support` is hardcoded, not read from the platform.** Go has
  no `applicationSupportDirectory` API; `Anchors.swift` uses the platform's. They agree today and the
  rendezvous depends on them continuing to. If Apple ever relocates it, the two diverge **silently** —
  the exact Finding-B shape, one platform release away. Not gateable from Go; recorded, not solved.
- **H-sres-g-limit — G-SRES-g cannot see a machine-specific value that is not path-shaped.** It rejects
  the two named keys and absolute paths outside the bundle; a plist that smuggled a machine identity in
  some other form would pass. Stated so the gate is not read as proving more than it does.
- **H-sres-anchors / H-sres-secustody** — above.

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, so it cannot precede one. At
acceptance, after the unit is green, the reviewer writes and proves at minimum: **resolve from `os.Args[0]`**
(G-SRES-c red); **fall back to the bare `Contents/MacOS/scd` sibling** (G-SRES-a red); **derive the run dir
from CWD/`.run`** (G-SRES-b red); **return a generic error instead of `ErrNotBundled`** and **mkdir the run
dir before validating the target** (G-SRES-d red); **apply the run-dir override after composing `Target`**
(G-SRES-f red); **join `Target` into a shell string** (G-SRES-h red); **bake an absolute path into the
committed plist** (G-SRES-g red).

## Change log

*Created 2026-07-28. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| — | — | — |
