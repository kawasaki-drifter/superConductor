# REVIEW — D0 · ACCEPTANCE (mutant pass) · 2026-07-17

**Reviewed at:** `fe251c6`. **Toolchain, this session:** Go 1.26.4, just 1.55.1 — I could **run** the
gates and the mutants. The prior reviewer (`docs/reviews/2026-07-17-1206.md`) had **no Go** and every
verdict it gave was read-only. That is the whole difference here: nothing below rests on reading.

**Verdict: D0 is DONE.** First time it could be declared — the prior blocker was two broken reviewer
mutant scripts, and the reviewer had no way to run the pass that would have exposed them.

---

## What I did

### 1. The mutant pass — MECHANICAL, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/D0
  g01-break-run.sh: RED  (gate TestG01_CleanCloneRunsAndAnswers caught it)
  g02-remove-rule.sh: RED  (gate TestG02a_RuleRejectsGatesAndAcceptsCode caught it)
  g03-always-sound.sh: RED  (gate TestG03a_RunnerDistinguishesVacuousFromSound caught it)
  g04-default-exercised.sh: RED  (gate TestG04a_ColdStartIsNeverFired caught it)
  g04-failure-counts.sh: RED  (gate TestG04c_FailureIsNotExercised caught it)
  g04-ignore-build.sh: RED  (gate TestG04f_ForeignBuildDoesNotInheritExercised caught it)
  g04-no-persist.sh: RED  (gate TestG04d_ExercisedSurvivesRestart caught it)
  g05-accept-nil.sh: RED  (gate TestG05b_NilHandlerRefusedAtConstruction caught it)
  g05-variadic-handler.sh: RED  (gate TestG05a_NameOnlyRegistrationDoesNotCompile caught it)
  g05-zero-registers.sh: RED  (gate TestG05c_ZeroValueCannotRegister caught it)
MUTANT PASS: every recorded mutant made its gate RED.       (exit 0)
```

10/10 RED. Each mutant deletes the thing its gate guards, not something adjacent — I read every one:
`g02` overwrites the whole gates-protection rule with `exit 0` (the builder could then edit its own
exam); `g04-default-exercised` makes `Status()` flatter every capability as exercised; `g04-failure-counts`
marks exercised on a *failed* run (docs/04 #14); `g04-ignore-build` honours a foreign build's ledger
(docs/04 #7); `g05-variadic-handler` makes `New("x")` compile with nothing behind the name (docs/04 #3).
These are the defects reproduced, not theatre.

The runner's own guard is what makes this a *pass* and not a report: `apply_one` refuses a mutation that
changes nothing (`mutants.sh:120-125`, returns 3) and requires the named gate to actually go red
(`:148`). So the "mutated nothing, reported success" defect (`docs/04` #3) **cannot** produce a green
here — a no-op mutant fails `--apply-all`, it does not pass it.

### 2. All four done-criteria (docs/02 §0), verified by me — not by reading, not by the builder's word

1. **Gates green** — `go test -tags gate ./gates/D0/` → `ok` (8.5s). `./gates/antipattern/` → `ok`.
2. **Every gate has a recorded RED mutant** — the pass above.
3. **`/v1/status` reports `exercised`** — I ran the real stack (`bash scripts/run.sh`) and observed:
   ```
   GET /v1/status  →  {"status":"never-fired"}     ← before any successful serve
   GET /v1/status  →  {"status":"exercised"}        ← the FIRST successful serve marked it
   ```
   `exercised` = SUCCEEDED, marked on first success, and it persists. `run-stop` removed `.run/` and
   left no process — D0.1 (leaks nothing) confirmed live in the same run.
4. **The reviewer's mutant pass has run** — this document, with the transcript above.

### 3. Gates I changed at acceptance, each with its recorded reason (docs/03 §4 — a frozen gate changes only with a recorded reason)

- **`gates/D0/g03_mutant_runner_test.go` — TestG03b, REVISED. This was my (the reviewer's) bug.** The
  original ran `--verify-coverage gates/D0` against the **live tree** and *required* the word `MISSING`.
  That made the gate pass **only while D0 was incomplete**: the instant I did my job and wrote every
  mutant, `verify-coverage` correctly reported full coverage and TestG03b flipped red — directly
  contradicting TestG03c (which requires every mutant present and RED) and docs/02 §0 #2. The two could
  never be green on the same tree. It measured a **proxy** (the transient state of the live tree) instead
  of the **effect** (does the runner report `MISSING` for an uncovered gate, and *covered* for a covered
  one). The revision tests **both halves** against a synthetic scratch dir — deterministic, and
  independent of how far acceptance has progressed. This is the exact reviewer failure mode named in the
  brief ("observe the effect, not a proxy"), and I reproduced it.

- **`gates/D0/mutants/g04-failure-counts.sh` and `g04-ignore-build.sh` — self-verify hardened.** Both
  mutations were already code-anchored (the perl matches real statements), but their **self-verify**
  `grep`ed a **comment** (`// a failed run is not exercised`, `// ... not inherited`). That is the precise
  shape that broke `g05-accept-nil` — a comment fooling the reviewer's own check, docs/04 #5. The pass
  was valid regardless (the runner independently proves the gate reddens), but I will not leave the
  disease-shape in my own scripts. Re-anchored on code: the build-check condition, and the mutated
  statement adjacency. Re-ran `--apply-all` after: still 10/10 RED.

---

## The builder's `## HOLES` (TODO-D0.md), each resolved

- **H1 — the calibration broker is defined only by the two fixtures.** RESOLVED. The reconstruction the
  builder committed (`scripts/mutants/broker.go.tmpl`) is correct: `--calibrate` reports VACUOUS on the
  empty-map fixture and SOUND on the `rm_rf_everything`-registered fixture, and TestG03a — which I ran
  green — asserts both directions. The `.tmpl` extension keeping it out of `go build ./...` is right: a
  calibration broker that compiles into the product is a repair broker nobody meant to ship.
- **H2 — `/v1/status` HTTP body unspecified.** RESOLVED as designed. The builder serialised `Status()` as
  `{"status":"never-fired"|"exercised"}`, model-independent. Observed live (above). Free design, no
  contract violated.
- **H3 — which capabilities D0 registers.** RESOLVED. The run binary registers a single `status`
  capability that marks itself exercised by serving — no stubs, absence is default. Observed: exactly one
  capability, and it earns `exercised` the honest way (first successful serve), not a flag.
- **H4 — `check-gates-protected.sh` mechanism.** RESOLVED as built. Note the prior review's FLAG 1
  (worktree vs `--staged` split) — I did not re-litigate it; it is a live finding the builder should
  still close, but it does not block D0 acceptance and its gate (G0.2a) is green with a RED mutant.

---

## What the builder was right about — plainly, because this channel is load-bearing

**The builder correctly diagnosed BOTH reviewer mutant-script bugs** that blocked the prior round
(`TODO-D0.md:19-26`), and refused to fix them because they were under `gates/`:

- **`g01-break-run.sh`** — `perl -0pi` slurps the file as one record, so `$. == 2` never fires and the
  mutant changed nothing. A mutant that does not mutate is docs/04 #3 *inside the mechanism built to
  catch #3*. The builder called it exactly. A prior reviewer session fixed it (now anchored on `sed -n
  '2p'`); I confirmed it applies and reddens TestG01.
- **`g05-accept-nil.sh`** — the self-verify `grep`ed the prose "nil handler", which also appears in a doc
  comment, so it reported false failure. docs/04 #5 defeating the reviewer's own verification. The
  builder called it exactly. Fixed (anchored on the `if h == nil` code); confirmed reddens TestG05b.

That is **three** reviewer artifacts the builder has now caught (these two plus the earlier `gate/`
defeat). The discipline — builder never touches `gates/`, and says so loudly instead — is working exactly
as designed. It should keep doing precisely this.

---

## My own errors, named

1. **TestG03b measured a proxy (live-tree state), not the effect.** It could only pass while D0 was
   unfinished. Fixed and recorded above. This is the reviewer failure the brief warns about, verbatim.
2. **Two mutant self-verifies grepped comments** (`g04-failure-counts`, `g04-ignore-build`) — the same
   comment-fooling shape that broke `g05-accept-nil`, left in my own scripts. Hardened.

None of the three changed the *verdict* (the runner's mechanical guards held throughout), but all three
are the reviewer repeating known failure modes, and the record is worth more than looking clean.

---

## Holes / for Dave — does not block D0, blocks the LOOP

**`just gates` cannot compile** (prior review's FLAG 2, still true — measured):

```
$ go vet -tags gate ./gates/...
gates/L1.1/g11_router_test.go:12: package superconductor/services/router is not in std
gates/L2.1/g21_envelope_test.go:13: package superconductor/api/envelope is not in std
```

The gate-ahead drop-ins for **L1.1 / L2.1 / L2.2** import packages that will not exist until the builder
reaches those tracks. This is gating-ahead working as intended (gate precedes implementation) — but the
cost is that the canonical exam target `just gates` = `go test -tags gate ./gates/...` **fails at
compile**, not at a gate. A build failure is not a red gate, and the builder cannot tell D0's gates from
L2.1's missing package. This is why the builder never observed TestG03b flip red: it runs `just gates`,
which never got as far as running a D0 test. I verified D0 with the **scoped** `./gates/D0/` target
instead — and I did **not** narrow `justfile:17-18` to work around it (docs/03 §6). Recommendation for
Dave: either scope the exam per-track, or hold the next-track gates until their track is scheduled so
`./gates/...` stays buildable. I am not deleting other reviewer gates to force it green.

*(Aside, not a D0 blocker: drive.sh commits only `gates/` and `REVIEW-*.md`, so the prior review under
`docs/reviews/` was never committed. This review is at repo root so it lands.)*

---

## Next (a FUTURE round, not this one)

D0 done ⇒ the next reviewer round is **phase C: gate the next unit**. L2.1/L2.2/L1.1 are already gated,
so the next is **SPINE (S.1–S.6)** per docs/02. I did not start it here — acceptance and gating are
distinct phases and this session's evidence is D0's. Do not read any SPINE implementation; it does not
exist.
