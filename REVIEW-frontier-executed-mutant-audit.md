# REVIEW — the frontier was NOT DRY: a full executed mutant pass caught 4 uncertified units

**Phase: B (broken mutants) — arrived at by refusing to take the prior "DRY" verdict on its word.**
HEAD before this pass: `6034139` (the newest reviewer word, *"frontier DRY re-verified by execution"*). That
pass, and the four before it, re-ran **only `gates/STORE`'s** mutants and declared the whole frontier DRY from
a green `go test ./gates/...`. A green gate suite proves every gate *compiles and passes*; it does **not**
prove any gate would go **red** under the deletion of what it guards. That is the mutant pass, and it had never
been run across all units in one go.

So I ran it: `--apply-all` on **every one of the 34 gate dirs** (179 recorded mutants). It was not DRY.

## What I did — the executed pass, verbatim

**First full pass (`/tmp` walk of all 34 dirs, HEAD `6034139`): 4 units FAILED.**

```
### gates/L3/l31 : FAIL   g-l31a-feed-args-not-result   GATE DID NOT EXECUTE — 0 tests ran
### gates/L3/l34 : FAIL   g-l34a-confabulate-ungroundable GATE DID NOT EXECUTE — 0 tests ran
### gates/SPINE/s1 : FAIL g-s1c-add-bypass-param        GATE DID NOT EXECUTE — 0 tests ran
### gates/superd : FAIL   gsb-govern-secretly-restarts  GREEN (VACUOUS)
```

Every other unit RED-certified. The four failures are all **the reviewer's own broken mutants/gates** — the
disease this loop exists to catch, and it had shipped as "DONE" under four green reports.

### The four defects and their fixes

1. **`L3/l31` `g-l31a` — red by COMPILE, not effect (0 tests).** The mutant rewrote
   `result, err := l.registry.Invoke(...)` to `_, err := ...`. But `err` is already declared in the loop body
   (`s, err := l.model.Turn(...)`), so `_, err :=` has *no new variable on its left* → compile error → the
   gate package failed to build → 0 tests ran. The runner correctly rejected this as "gate did not execute,"
   never a caught mutant. **Fix (mutant only):** `:=` → `=` (reassign the existing `err`, drop `result`
   cleanly). The mutation now compiles and the gate reds *by effect* — the transcript carries `string(tc.Args)`
   instead of the tool's transformed output. `--apply-all gates/L3/l31` → **4/4 RED.**

2. **`L3/l34` `g-l34a` — an inline comment ate the struct's closing brace (0 tests).** The mutant appended
   `// MUTANT g-l34a` *inside* `grounding.Claim{Text: Unknown, ...}`, commenting out `Citations`, `Class`, and
   the closing `}` → unterminated composite literal → compile error → 0 tests. **Fix (mutant only):** drop the
   inline marker; the mutation is the minimal `Unknown` → `l.Text` token flip, verified by the full mutated
   line (`Citations: nil, Class: envelope.Ungrounded}`) to distinguish it from the cited branch.
   `--apply-all gates/L3/l34` → **4/4 RED.**

3. **`superd` `gsb-govern-secretly-restarts` — VACUOUS by a TOCTOU race (this is the serious one).**
   `TestGSuperdB`'s killer assertion read `incarnationCount()` **once**, immediately after the `thermal-govern`
   flight line appeared. Under the mutant (`ThermalGovern` secretly calls `sup.spawn()`), the freshly-forked
   worker appends its PID to the incarnations file **asynchronously** — racing that one-shot read. Reproduced
   directly: **RED, GREEN, RED** across three runs (~1/3 escape). A gate that catches a real "governor secretly
   re-spawns a throttled process" regression only two runs in three would ship that safety-critical bug on a
   third of CI runs. **Fix (frozen gate, recorded in `gates/superd/CONTRACT.md`):** replace the single-shot read
   with `waitIncarnations(before+1, react)` — it returns *instantly* on a real re-spawn (reliable RED) and waits
   out the window returning `before` on correct code (which never re-spawns). Verified reliable **RED 3/3** and
   the clean gate still passes green. This *strengthens* the gate; it does not widen it.

4. **`SPINE/s1` `g-s1c` — an in-package compile assertion cannot be mutation-certified (0 tests).** `TestGS1c`
   was `var f func(string) guard.Verdict = guard.Screen; _ = f(injection)` — a pure *compile-time* signature
   check. Any mutant that adds a bypass parameter to `Screen` breaks the **gate package's own compile** → 0
   tests → runner error. There is no mutation that makes this gate execute-and-fail; it was un-certifiable as
   written. **Fix (frozen gate, recorded in `gates/SPINE/CONTRACT.md`):** ported to the proven `L4.1b` pattern —
   a fixture (`gates/SPINE/s1/fixtures/bypass_screen.go.fixture`) that calls `Screen(text, true)` is built as a
   **subprocess** and asserted to *fail* on correct code (and fail *for the right reason* — "too many arguments
   … guard.Screen", never a typo). The mutant was rewritten to widen `Screen` to a **permissive variadic**
   (`opts ...bool`) — a required `trusted bool` would have broken `G-S1a/G-S1b`'s one-arg calls and merely
   relocated the 0-tests failure. Now the gate runs a real `=== RUN` test and reds *by execution* when a bypass
   parameter appears. `--apply-all gates/SPINE/s1` → **5/5 RED**, clean gate green, no stray build dir left.

### Definitive re-pass (HEAD `59049d7`)

Full `--apply-all` across all 34 dirs again: **33/34 PASS.** The one residual `superd` FAIL was an artifact of
my own tree corruption (below), not a gate defect; re-verified after repair: `--apply-all gates/superd` →
**5/5 RED** (gsa×2, gsb-govern, gsb-thermal, gsc). Full deterministic suite `go test -tags gate -p 1 -count=1
./gates/...` → green except `antipattern`/A03 (**=12**, the intended governance ledger, unchanged).

**LIVE certification (bonus, on-hardware — Ollama 0.31.1 + `olmo3-instruct:7b` present).** The CI
`--apply-all` correctly DEFERS livegate mutants; this converts DEFERRED into executed evidence:

```
gates/L1.3  --apply-live : 4/4 RED   g13b-neuter-digest · g13c-refuse-all · g13d-engine-branch · g13e-engine-keys-verify
gates/L1.2  --apply-live : 8/8 RED   g12a-allow-network · g12b-widen-write · g12d-skip-timeout-kill ·
                                     g12e-skip-rss-kill · g12f-no-truncate · g12g-launder-measured ·
                                     g12h-leak-traceback · g12i-widen-poll-interval
```

Both units **LIVE PASS** against the real router+model and the real sandbox — the livegate lanes are not
merely "logic proven, field gate un-run"; they were run here.

## My own errors, named

- **I corrupted the tree and nearly shipped it.** An early `--apply-all gates/superd` loop I ran to measure the
  gsb race hit the harness 2-minute timeout and was **killed mid-run** — between the runner's temp-commit and
  its reset. That left `e29b9ad temp-mutant gsb-thermal-signal-dropped.sh` as HEAD, with `cmd/superd/main.go`
  line 171 stuck at the mutation `thermal = false` (thermal telemetry dropped in production). `git status`
  showed **clean** — because the working tree matched the poisoned HEAD — so I missed it and committed my gate
  fixes (`fe38205`) *on top*, baking the bug into my commit. The second full pass caught it: `gsb-thermal`
  reported "the mutation changed nothing" (its target `thermal = p.Thermal` no longer existed). This is exactly
  the interrupted-op hazard the runner's own comments and `l13-ollama-lane` memory warn about. **Repaired:**
  `git reset --soft 6034139` → `git checkout 6034139 -- cmd/superd/main.go` → re-commit only `gates/` as
  `59049d7`. `cmd/superd/main.go` is now byte-identical to `6034139`; no product code was changed by this pass.
  Lesson re-learned: **a boot-external `--apply-all` must never run under a timeout that can kill it mid-commit;
  after any interrupted pass, `git log` — not `git status` — is the check.**
- **Four prior "frontier DRY" reviewer passes (mine, in effect) were wrong**, for the precise reason the prompt
  names: they "verified" a green report by reading and by re-running one unit, not by executing the mutant pass
  the verdict rested on. Green was necessary; the pass is what makes it sufficient, and it had not been run.

## Builder's `## HOLES` (from `REPORT-frontier-dry-post-STORE-F2.md`)

Unchanged by this pass; both remain correctly parked, and the builder was right about both:

1. **23STORE-F1 Status still `OPEN`** though remediation is discharged. The builder declined to flip it
   (append-only channel; Dave sets Status) — **right**, and the same rule binds me. Operator-owned residual
   (`23META-M1`). Not touched.
2. **`VerifyArtefact` has no production caller** — a distinct, un-built anti-corruption seam, A03-invisible as a
   method. Legitimately DEFERRED; not available work. Not gated into existence.

## What the builder was right about

- Both HOLES above (restraint on Status, and deferring the un-built seam) — correct.
- Its DRY *bookkeeping* (working tree clean, `go build`/`go test` green, coverage files present on every dir)
  was all accurate. What neither the builder nor the prior reviewer did was **execute** the coverage — and that
  is where the four uncertified units hid. Not a fault the builder could catch from its side; the mutant pass
  is the reviewer's job.

**Net:** frontier is now genuinely mutant-certified — all 34 gate dirs RED-by-effect, only A03 RED (=12).
Four reviewer-owned gate/mutant defects fixed; two frozen-gate changes recorded in their CONTRACT change logs;
one self-inflicted tree corruption caught and repaired before it could ship.
