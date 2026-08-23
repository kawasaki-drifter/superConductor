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

// RATIFIED AT ACCEPTANCE 2026-07-28 (change log row 1; builder's H-b-compose).
// Additive: Resolve's signature and Layout's fields are exactly as frozen above.
func Compose(targetExec, runDir string) []string
```

*On `Compose`: the builder flagged it because "additive" is still growth of a seam it does not own, and it
was right to. **Accepted.** G-SRES-f requires the child's `--run-dir` to be the dir that WON, so the argv
must be composable against a run dir chosen after `Resolve` ran. The two available shapes were positional
surgery on `Layout.Target[2]` — silently wrong the day the argv gains a flag — or one exported composer
used by both `Resolve` and superd. The second makes composing against the wrong dir a thing you cannot
express rather than a thing you must remember, which is the same reasoning this contract already applies
to fail-closed ordering. The mutant `gsres-f-override-after-compose` is what gives that its teeth.*

`core/bundlepath` imports stdlib only (the `core-is-the-floor` depguard rule in `.golangci.yml` holds
trivially). **`internal/` is not available**: `cmd/superd/internal/...` is importable only from under
`cmd/superd/`, so a gate could never see it — the seam must be a normal package.

### The derivation, frozen

| | |
|---|---|
| `execPath` | the running executable's own path — **`os.Executable()`, with symlinks resolved**. Not `os.Args[0]`, not `os.Getwd()`. Gated: **G-SRES-c**. |
| `homeDir` | **`os.UserHomeDir()`** (which is `$HOME` on darwin). This is what makes the gate hermetic and it is what a non-sandboxed LaunchAgent sees. |
| `RunDir` | `<homeDir>/Library/Application Support/superConductor/run` — the real, non-sandboxed rendezvous dir that superd and the scd it spawns share. **CORRECTED 2026-07-28 (change log row 3): this row originally read "byte-identical to `Anchors.swift`'s `runDir`", and that claim is MEASURED FALSE** — the shell ships `ENABLE_APP_SANDBOX = YES`, and the App Sandbox redirects `HOME` itself, so the same expression evaluated in the shell yields a path inside its container. **The derivation is unchanged and correct for superd↔scd**; what was wrong was the claim of cross-language agreement, which is a separate property this unit does not own (`24BUNDLE-P1`). |
| bundle root | `execPath` must sit at `<root>/Contents/MacOS/superd`; bundle root is that path's grandparent-of-dir. |
| `Target` | `[<root>/Contents/MacOS/scd.app/Contents/MacOS/scd, "--run-dir", RunDir]` — the same argv shape `scripts/run.sh:151` uses to launch scd (verified at acceptance). *It was also described here as "byte-identical to `Anchors.swift`'s composed `SUPERD_TARGET_CMD`"; that comparison is not load-bearing evidence and should not be read as one — the value the shell composes is fed to the `launchctl setenv` path that is measured dead, so agreeing with it proves nothing (change log row 3).* The nested `scd.app` path is not cosmetic: a **bare** `Contents/MacOS/scd` carrying the keychain entitlement is AMFI-SIGKILLed at exec (Finding A, proven). Resolving to the bare sibling ships a helper that dies on every spawn. |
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
refusal as moot when an override supplies the target (that is how `gates/superd` and `gates/superd-deploy`,
which run superd from a plain build directory, keep working — **CORRECTED 2026-07-28, change log row 2:
this originally cited `scripts/run.sh`, which does not launch superd at all**). **No gate constrains that choice** — G-SRES-i
inspects `err` only. Recorded so the ambiguity reads decided, not overlooked.*

### Overrides

`SUPERD_TARGET_CMD` and `SUPERD_RUN_DIR` remain honoured and **win** when set. They are **independent** —
setting one must not require the other, and overriding **only** the run dir must still hand the child
`--run-dir <the overridden dir>`. A derivation that composes `Target` against the *derived* run dir and
then overrides `RunDir` afterwards breaks the rendezvous **under exactly the configuration dev uses**;
that is Finding B's second half re-created one layer down. Gated: **G-SRES-f**.

`SUPERD_TARGET_ARGV` (added 2026-08-23, change log row 6) is the **additive** third override: the same target
command as a **LIST**, elements separated by ASCII US (`0x1f`), and it **wins over `SUPERD_TARGET_CMD` when both are
set** because only it is unambiguous. `SUPERD_TARGET_CMD` is whitespace-split and therefore **cannot carry a path
containing a space** — a fact that was inert only while the App Sandbox blocked the shell's `launchctl setenv`, and
that became live the day the sandbox was dropped (`docs/00-PRODUCT.md` §6, 2026-08-23). Its parsing is **unchanged**:
`scripts/run.sh` and the `gates/superd` family drive superd through it and must keep passing byte-identically.
Gated: **G-SRES-h2**.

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
| **G-SRES-h2** | **The `SUPERD_TARGET_ARGV` OVERRIDE carries a space-bearing path intact.** Added 2026-08-23 (change log row 6). superd is handed a list — binary path, `--run-dir`, `--provision-staging-dir`, `--se-custody`, separated by ASCII US (`0x1f`) — in which the binary path, the run dir and the staging dir each contain a **space**. RED unless the child really ran, `--run-dir` arrived **byte-identical**, the flags *after* the space-bearing value are still present, and the **fragment** (each path cut at its first space) appears **nowhere** in the child's argv. (h) covers the DERIVED argv; this covers the INJECTED one, which is the branch the 2026-08-23 measurement broke on. |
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
- **H-sres-appsupport — MEASURED FALSE AS WRITTEN, 2026-07-28 (change log row 3).** It read: *"`~/Library/
  Application Support` is hardcoded, not read from the platform. Go has no `applicationSupportDirectory`
  API; `Anchors.swift` uses the platform's. They agree today and the rendezvous depends on them continuing
  to. If Apple ever relocates it, the two diverge silently — the exact Finding-B shape, one platform
  release away."* **They do not agree today.** The hole dated the risk to a hypothetical future Apple
  relocation and missed a divergence already present in the shipped tree: the shell sets
  `ENABLE_APP_SANDBOX = YES`, and the App Sandbox redirects `HOME` itself, so `Anchors.swift`'s
  platform call resolves inside the shell's container while `bundlepath.Resolve` resolves to the real home.
  Measured by the prover on the box (`24BUNDLE-P1`): the container run dir exists and is empty; the real
  one does not exist. **What this unit gates is unaffected** — superd and the scd it spawns share the
  derived dir, which is what G-SRES-b observes by a real kill. What is false is the *cross-language*
  agreement, which no gate here ever observed (G-SRES-i compares the Go value to a Go literal). The
  correct reading of the hole is therefore stronger, not weaker: **the rendezvous with the shell is a
  cross-language property owned by neither side, and it is broken now.** Not this unit's to fix — the
  remedy is a design decision (`24BUNDLE-P1` fix property), and whether the Swift surface is gated at all
  is an open operator question (`24BUNDLE-P3`).
- **H-sres-g-limit — G-SRES-g cannot see a machine-specific value that is not path-shaped.** It rejects
  the two named keys and absolute paths outside the bundle; a plist that smuggled a machine identity in
  some other form would pass. Stated so the gate is not read as proving more than it does.
- **H-sres-anchors / H-sres-secustody** — above.

## Mutants — WRITTEN AND CERTIFIED 2026-07-28 (`REVIEW-Q3-superd-resolve-accept.md`)

Every mutant this section pre-registered was written, plus two the pre-registration did not name (G-SRES-e
and G-SRES-i had no mutant of their own, which would have left two of nine gates certified by nothing).
**10/10 RED, `--apply-all gates/superd-resolve`.** Each gate in the unit has at least one.
**RE-MEASURED 2026-08-23 with `gsres-h-argv-word-split` added: 11/11 RED, same command, each GREEN before its
mutation.** The 10/10 above is the 2026-07-28 record and is left as it was measured.

| mutant | gate that must red | the defect, in one line |
|---|---|---|
| `gsres-a-bare-sibling-target` | G-SRES-a | resolve to the bare `Contents/MacOS/scd` — the AMFI casualty |
| `gsres-b-rundir-from-cwd` | G-SRES-b | run dir from `<cwd>/.run` — the repo habit, shipped |
| `gsres-c-argv0-not-executable` | G-SRES-c | anchor to `os.Args[0]`, a value the launcher chooses |
| `gsres-d-generic-error-not-sentinel` | G-SRES-d | refuse without naming `ErrNotBundled` or the path examined |
| `gsres-d-mkdir-before-validate` | G-SRES-d | create the run dir before the target validates — the half-swap |
| `gsres-e-override-ignored` | G-SRES-e | Q3 read as *delete* the env override rather than demote it |
| `gsres-f-override-after-compose` | G-SRES-f | use `lay.Target` verbatim — supervisor and child split |
| `gsres-g-plist-absolute-program` | G-SRES-g | bake an absolute `Program` path into the committed plist |
| `gsres-h-shell-string-join` | G-SRES-h | flatten the argv through a shell string and re-split |
| `gsres-i-shape-is-evidence` | G-SRES-i | accept a bundle-shaped path whose nested helper is absent |
| `gsres-h-argv-word-split` | G-SRES-h2 | parse `SUPERD_TARGET_ARGV` with `strings.Fields` |

## Change log

*Created 2026-07-28. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

**Rows 1–5 changed no gate ASSERTION. Rows 1–3 correct contract prose (two of them my own
measured-false claims); row 4 corrects the same stale justification where it is quoted inside two gate
failure MESSAGES. The mutant pass was re-run afterwards and is still 10/10 RED. ROW 6 IS THE FIRST ROW THAT
ADDS ONE — a new arm, G-SRES-h2, on a branch of the seam that had no coverage. It is purely ADDITIVE: every
assertion, fixture, decoy and failure message of G-SRES-a … G-SRES-i is byte-identical, and the unit's mutant
pass was re-run whole afterwards (11/11 RED).**

| Date | Change | Reason |
|---|---|---|
| 2026-07-28 | **1. `bundlepath.Compose` ratified into the frozen seam** (additive; `Resolve`/`Layout` unchanged). | Acceptance ruling on the builder's `H-b-compose`. G-SRES-f requires the argv to be composed against the run dir that *won*; one exported composer makes the wrong composition inexpressible, where positional surgery on `Layout.Target[2]` would be silently wrong the day the argv gains a flag. |
| 2026-07-28 | **2. The overrides' justification no longer cites `scripts/run.sh`;** it cites `gates/superd` + `gates/superd-deploy`, the real drivers. | Builder finding **F-Q3-2**, measured and re-measured at acceptance: nothing in `scripts/` or the `justfile` launches superd. The conclusion (keep the overrides) is unaffected, but "only the gates use them" is a materially different premise from "the dev launcher uses them", and this rationale is what a future round will read when deciding whether the overrides may be dropped. My error. |
| 2026-07-28 | **3. The `RunDir`/`Target` byte-identity claims and `H-sres-appsupport` corrected: they are MEASURED FALSE, and false NOW, not one platform release away.** The derivation itself is unchanged. | Prover measurement `24BUNDLE-P1`: the shell is app-sandboxed, and the sandbox redirects `HOME`, so `Anchors.swift` resolves inside the container. My contract asserted an agreement it never gated (G-SRES-i compares a Go value to a Go literal — a tautology with respect to a cross-language claim) and dated the risk to the future. Leaving a measured-false claim in a frozen contract is the "comment asserts a property the code lacks" shape this project reds on. Correcting it forecloses no remedy; the remedy is a design decision the operator owns. |
| 2026-07-28 | **4. Four PROSE strings in `g_sres_test.go` corrected** — G-SRES-b's and G-SRES-i's failure messages no longer justify themselves by "byte-identical to `Anchors.swift`'s runDir" (row 3), and G-SRES-e's comment + message no longer name `scripts/run.sh` as an override driver (row 2). **Every assertion, fixture and decoy is byte-identical.** | The assertions are correct and stay exactly as frozen; what was wrong was the *justification* they stated. A gate that explains itself with a measured-false sentence teaches the next reader the wrong invariant, and G-SRES-i in particular needed to say out loud what it does NOT prove — it compares a Go value to a Go literal, which is no evidence at all about the Swift side. Re-certified by a full `--apply-all` re-run after the edit. |
| 2026-07-28 | **5. Rows 2 and 3 are declared MECHANICALLY, in the `gates/retraction` convention.** No prose in this contract changed; three directives were appended below. | `OPEN-FINDINGS` **24SRES-P2**, measured: rows 3 and 4 swept the retracted claims out of the contract and the gate strings, and all three survive verbatim in `core/bundlepath/bundlepath.go:55,61,88`. The sweep stopped at the boundary of the artefacts the reviewer owns, and nothing observed that it had. `gates/retraction/G-RET-a` now does, and is **RED on this unit today** — the remaining sweep is `core/bundlepath/bundlepath.go`, which is the builder's file, not mine. |
| 2026-08-23 | **6. G-SRES-h2 added: `SUPERD_TARGET_ARGV` with a space-bearing run dir.** The override branch (introduced 2026-08-23 to fix the measured word-split defect) had no gate coverage. Arm: `SUPERD_TARGET_ARGV` with a path containing a space → all argv elements arrive at the child intact; certifying mutant `gsres-h-argv-word-split` (`strings.Fields` replaces the separator-split) makes the gate RED. This is the measurement the `loadConfig` comment cites. Also declared here, because nothing else in this file would say them: the new row in **The gates**, the new `SUPERD_TARGET_ARGV` paragraph in **Overrides**, and the new row in the **Mutants** table. | **G-SRES-h** proves the DERIVED argv survives a space — it is a `[]string` and never becomes a shell word — and says nothing about the INJECTED one. MEASURED on the box 2026-08-23 from the shipped bundle: with the whitespace-split `SUPERD_TARGET_CMD`, `--run-dir` arrived as the fragment `/Users/dave/Library/Application`, `flag.Parse` stopped at the next element, both trailing flags were never parsed, and scd died six times on `mkdir …/Application: not a directory` while superd escalated. It failed LOUDLY only because an unrelated file occupied that path; on a clean box scd creates `~/Library/Application/` and serves the appliance out of the wrong directory in silence — the Finding-B shape via configuration. A branch whose defect has already been measured on real hardware and is certified by nothing is the exact state `docs/06-AUDIT.md` §3 exists to reopen a frozen unit for. |

## Retractions — machine-readable (`gates/retraction/CONTRACT.md`)

*Read by `G-RET-a`. Each line names a claim this change log retracted and the paths it must not survive in.
This file is excluded from its own sweep: the change log has to quote what it retracts.*

RETRACTED "Byte-identical to Anchors.swift's runDir" FROM core/bundlepath, gates/superd-resolve

RETRACTED "byte-identical to the command Anchors.swift composed" FROM core/bundlepath, gates/superd-resolve

RETRACTED "an override (scripts/run.sh" FROM core/bundlepath, gates/superd-resolve
