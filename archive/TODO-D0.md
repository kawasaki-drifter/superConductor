# TODO-D0 — build plan + memory

*Written for someone who has read none of the conversation. Read first, every pass:*
*`docs/README.md` · `docs/00-PRODUCT.md` (outranks all) · `docs/03-METHOD.md` · `docs/05-REPO.md` ·*
*`docs/02-DELIVERABLES.md` · `gates/README.md` · `gates/D0/CONTRACT.md` · `gates/D0/GATES.md` ·*
*`docs/04-ANTIPATTERNS.md`. **`gates/` decides done — not this file, not any prompt.***

**Branch `main`, fresh repo** (commits: `37d0efb` init, `283a218` spec+gates). **v1 is dead — NO code
carries over** (`00-PRODUCT.md`). Only `docs/` + `gates/` survive, both reviewer-authored. Everything
else is a fresh build from the (complete) spec. There is **no port plan** — that idea died with v1.

> **STATUS 2026-07-17 — D0 BUILT + all five gates GREEN. Mutant pass 8/10 RED; BLOCKED on 2 reviewer
> mutant bugs (not code/gate bugs).** `mutants.sh` now has `--apply`/`--apply-all` (mechanical pass,
> commit `e99968b`; robust restore anchored to an absolute recorded sha, never `HEAD~1` — a relative
> reset on a silently-failed commit ate 5 real commits once; recovered via reflog). `sh scripts/mutants.sh
> --apply-all gates/D0` → 8 of 10 turn their gate RED. TWO fail to APPLY, both proven to be bugs in the
> reviewer's mutant SCRIPTS under `gates/D0/mutants/` (do NOT edit — they're the reviewer's):
> - **g01-break-run.sh**: `perl -0pi -e '… if $. == 2'` — the `-0` slurp reads the whole file as record 1,
>   so `$. == 2` never matches and `run.sh` is untouched. PROVEN: the intended no-op mutation reddens TestG01.
> - **g05-accept-nil.sh**: the perl applies fine (nil check removed), but its self-verify `grep -q 'nil
>   handler'` matches my doc COMMENT ("A nil handler is refused here") → false `exit 1`. PROVEN: the
>   applied mutation reddens TestG05b.
> Until the reviewer fixes those two scripts, `--apply-all` exits 1 and reviewer gate **TestG03c** (which
> shells `--apply-all`) is RED. The builder cannot declare done and must not edit the mutants. **Reported;
> waiting on reviewer.** Commits: `b221e13` (skeleton + core/capability + scd), `2f7356a` (gates-protection
> + mutant runner), `e99968b` (mutants `--apply`). `/v1/status` shows `status` `exercised` after a run
> (done-#3). NOTE: reviewer's future gates `gates/L1.1 L2.1 L2.2` are untracked and make `just gates` (all)
> red because their packages don't exist yet — expected; do not touch them.

**Toolchain (confirmed installed):** Go 1.26.4, just 1.55.1, git 2.50.1. Module: **`go mod init
superconductor`** — exact; `.golangci.yml` depguard keys off that prefix (`05-REPO.md` §1).

**Rules that bind me** (`03-METHOD.md`): I build to green; **my own tests never decide done** (`just
gates` reads `gates/` only); I **cannot declare D0 done** (green + recorded red mutant + `/v1/status`
`exercised` + the reviewer's mutant pass). **Absence is the only honest representation of absence.**
**Prove each gate I write bites before trusting its green.** Commit at every green; **commit this file**
(an uncommitted memory is one `git clean` from gone — it happened twice).

---

## D0's five units → their gates (definition of done is `gates/D0/GATES.md` + `CONTRACT.md`, not restated)

| Unit | What | Gate (executable, `//go:build gate`) |
|---|---|---|
| **D0.5** | registration primitive — a capability cannot exist as a name | `g05` — a–d; **imports `core/capability`** |
| **D0.4** | status ledger — `exercised`/`never-fired`, **keyed by sha256 of the executable** | `g04` — a–f (f: a foreign build's ledger is not inherited) |
| **D0.1** | `just run` from a clean clone → `/v1/status` 200 in ≤10 s of start; `run-stop` leaks nothing | `g01` (reads `.run/address`, `.run/pids` per `05-REPO.md` §4) |
| **D0.2** | only `gates/` decides done; loop can't write it | `g02` — a rule rejects `gates/` diff + accepts code diff · b no 2nd gate dir · c `just gates` targets only `gates/` |
| **D0.3** | mutant runner, calibrated on the two real broker fixtures | `g03` — a VACUOUS/SOUND on the fixtures · b `--verify-coverage` reports MISSING when a gate has no mutant |

**Tree-wide forever** (`gates/antipattern/`, must stay green): A01 no `Built/Stub/Placeholder bool`; A02
no exported bool func with a constant body; A03 no exported **func** (non-method) with no production
caller — *methods exempt; `New` exempt; so `NewRegistry` must be called by the run binary*; A04 no `||
true`/`|| exit 0` in justfile/pre-commit/scripts; A05 no `.py` outside `ingestion/`, `sandbox/`, `eval/`.

---

## Build order (top unblocked first; what blocks what)

```
1. repo skeleton  ── go.mod (module superconductor) + .gitignore + justfile + .golangci.yml
   + .pre-commit-config.yaml + LICENSE + pyproject.toml  (05-REPO.md §2/§3)  ── blocks EVERYTHING
       └─► 2. core/capability (D0.5+D0.4) ─► g04,g05 compile+green
               └─► 3. cmd/run binary + scripts/run.sh/run-stop.sh + justfile run/run-stop (D0.1)
                     serves /v1/status from Registry.Status(); registers+exercises D0's own caps
                     (satisfies A03 caller for NewRegistry, and done-#3) ─► g01 green
4. scripts/check-gates-protected.sh  (D0.2)   ── independent; build early ─► g02 green
5. scripts/mutants.sh + calibration broker    (D0.3)   ── independent ─► g03 green
```

**Sequencing note for A03:** `core/capability`'s exported package-funcs must have a production caller or
the antipattern gate goes red. `New` is exempt (entrypoint); **`NewRegistry` is not** — so build the run
binary (step 3) in the same stretch as `core/capability`, or A03 is transiently red. Methods (`Register`,
`Names`, `Invoke`, `Status`, `Name`) are exempt from A03.

## `core/capability` — implement CONTRACT.md verbatim. The three things an impl misses:
1. `exercised` = **SUCCEEDED**: `Invoke` records the name only on `err == nil` (G0.4c; #14).
2. **Durable + hash-keyed** ledger file `{"build":"<sha256 hex of os.Executable>","exercised":[...]}`,
   atomic temp+rename; absent/unparseable/foreign-build ⇒ all `never-fired`, **never an error that stops
   the process** (G0.4d/f). `build` = sha256 of the running executable, computed once in `NewRegistry`.
3. **Zero value unregisterable**: `Register(Capability{})` fails (handler is nil) (G0.5c). Unexported
   fields `name`+`h`; `New` refuses empty name / nil handler.

---

## HOLES (things the docs did not fully answer — park-and-log, do not stall)

- **H1 — the mutant runner's calibration broker is defined only by the two fixtures.** They reference
  `PlaybookID`, `Playbook`, `RepairRequest{PlaybookID, FailureClass}`, `ClassDown`, a result with
  `.Refused`, `fakePlaybook{verifyOK, dryRuns, execs}`, `testBroker(map) *Broker`, `Broker.Repair(ctx,
  req)`. Reconstruct from the fixtures (they ARE the surviving spec). Required shape for calibration to
  hold: `Repair` does **(1) allow-list check [the mutation target] → refuse if id ∉ a FIXED safe
  allow-list that excludes `rm_rf_everything`; (2) map lookup → refuse if absent; (3) dry-run→exec→verify**.
  Then empty-map (vacuous) stays refused-by-lookup under the mutant ⇒ green ⇒ VACUOUS; rm_rf-in-map
  (sound) executes under the mutant ⇒ red ⇒ SOUND. This broker is calibration-only, not the real L0.3.
- **H2 — `/v1/status` HTTP body is unspecified.** G0.1 checks only 200; G0.4 checks `Registry.Status()`
  directly. Free to design — serialise `Status()` as JSON. Keep it model-independent (answers with no
  model runtime).
- **H3 — which capabilities D0 registers (done-#3) is not enumerated.** Plan: the run binary registers a
  `status` capability whose successful serve marks it `exercised`; add others only if the binary genuinely
  does the work (no stubs — absence is default). Revisit when the run binary exists.
- **H4 — `check-gates-protected.sh` mechanism.** The gate runs `sh rule` in a scratch repo with an
  **uncommitted** change (no commit). So inspect the working tree: reject if any changed path (`git
  status --porcelain`, staged+untracked) is under `gates/`, else accept. Runs with `SC_GATE=1` in env.

---

## Standing discipline (law — `03-METHOD.md` §5)
- Report is not evidence. Prove each gate bites before trusting green.
- Absence = absence: no stubs, no `Built:false`, no name with no handler.
- Red gate = hard stop + named remediation. No `|| true`, no fake controls.
- **No modifying `gates/`. Do not create a second gate dir** (that was #10, the `gate/` defeat).
- Python only in `ingestion/` and the sandbox. **No terminal, ever.** Park-and-log; never stall.
