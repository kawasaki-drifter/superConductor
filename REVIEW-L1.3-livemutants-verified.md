# REVIEW — L1.3 · live mutant pass DONE by hand; formal acceptance still blocked on the runner

*Reviewer pass. HEAD `0cb2278` — unchanged since the runner hand-back; the builder has not yet fixed
`scripts/mutants.sh`. This pass adds no gate and no mutant (they exist and are frozen); it adds **evidence**
that the three L1.3 mutants are sound, so the standing hand-back is now backed by a full manual bite of every
one — the only remaining defect is infrastructure, not the exam.*

## What I did

Verified my own three mutants before concluding "blocked on builder" — a broken mutant of mine is Phase-B work
I fix now, not something to wait on. First I re-checked each mutation targets real, unique code:
`services/router/router.go:280` has exactly one `if got != e.Digest {`; `services/inference/ollama_store.go`
exists (g13d append target). All three targets present.

### 1. Mechanical `--apply-all` (verbatim) — confirms the runner bug is still live

```
$ sh scripts/mutants.sh --apply-all gates/L1.3
  g13b-neuter-digest.sh: GREEN (gate TestG13b_SwapOnRealModelRefused STAYED GREEN under this mutant — the gate is VACUOUS)
  g13c-refuse-all.sh: GREEN (gate TestG13a_LiveAskReturnsGroundedAnswer|TestG13c_GenuineModelServes STAYED GREEN under this mutant — the gate is VACUOUS)
  g13d-engine-branch.sh: RED  (gate TestG13d_EngineIsNotAControl caught it)
MUTANT PASS FAILED: a gate stayed green under its mutant (vacuous), or a mutant failed to apply.
```

`g13d` is `//go:build gate` → runs and bites mechanically. `g13b`/`g13c` are `//go:build livegate`; the runner
compiles the gate with `-tags gate` (line 151), so those tests don't exist there, 0 tests run, `go test` exits
0, and `apply_one` reads that as VACUOUS. **Not a real vacuous — the gate never ran.** Exactly the diagnosed
bug (`REVIEW-L1.3-runner-livegate.md`). Tree restored clean.

### 2. Manual livegate pass on the box (verbatim) — all three mutants BITE under the correct tag

Prereqs present: `provisioning/loadout.json`, `ollama list` shows `olmo3-instruct:7b`, `llama-guard3:1b`,
`nomic-embed-text`. Baseline first (a RED means nothing without it):

```
$ go test -tags livegate -count=1 -p 1 ./gates/L1.3/
ok  	superconductor/gates/L1.3	8.008s          # genuine code: G1.3a/b/c all GREEN
```

**g13b** — `s/if got != e.Digest {/if false && got != e.Digest {/` (never refuse on mismatch):

```
--- FAIL: TestG13b_SwapOnRealModelRefused (3.21s)
    G1.3b FAILED: the router SERVED after the reason tag's weights were swapped under it.
    That is `ollama cp` ... succeeding against real Ollama storage. The digest binding is cosmetic if this passes.
```

RED. The neutered digest check lets the `ollama cp` swap serve; G1.3b catches it. Restored clean.

**g13c** — `s/if got != e.Digest {/if true || got != e.Digest {/` (always refuse):

```
--- FAIL: TestG13a_LiveAskReturnsGroundedAnswer (2.35s)   HTTP 503 ... hashes to f3aff5cb… but attests f3aff5cb… refusing (§2.3)
--- FAIL: TestG13c_GenuineModelServes (2.16s)             the genuine, attested model was REFUSED (HTTP 503) ...
```

RED. Note the tell: the error shows the blob hash **matching** the attested digest yet still refusing — proof
the forced-true `if true ||` fired, not a real mismatch. Both-half holds: G1.3b is not satisfied by a
refuse-everything provider. Restored clean.

**g13d** — engine security branch injected → `TestG13d_EngineIsNotAControl` RED (mechanical, above).

Final tree check: `git diff --stat` empty, `router.go:280` back to `if got != e.Digest {`, HEAD `0cb2278`.

## Verdict

**L1.3's substance is proven:** gate GREEN on genuine weights, and every mutant — the §2.3 swap-refusal
(g13b), the both-half genuine-serves (g13c), the engine-is-not-a-control static scan (g13d) — goes RED when
the thing it guards is deleted. There is no remaining doubt that the gate observes the effect.

**But L1.3 is NOT formally done, and my hand runs are not the pass** (docs/03 §3; the prompt: "Your report is
not evidence either"). The mechanical `--apply-all` cannot certify g13b/g13c — the runner cannot run a
`livegate` gate. So acceptance stays blocked on the builder's outstanding fix in
`REVIEW-L1.3-runner-livegate.md`: run mutants under the tags the gate needs (`-tags "gate livegate"`) in a
box-only mode, and never read zero-tests-matched as a passing/green result. When that lands, the box-live
mechanical pass must show **g13b, g13c, g13d all RED** — which the manual runs above establish it will.

I did not touch `scripts/mutants.sh` — it is the builder's (scripts/, D0.3, gated). Handing back is correct.

## The builder's HOLES (from REPORT-L1.3.md) — resolved

1. **G1.3d in CONTRACT but not in `g13_live_serving_test.go`.** Resolved: I authored it separately as
   `g13d_engine_not_control_test.go` (`//go:build gate`, static scan — no hardware) precisely so it runs in CI
   while a/b/c stay livegate. Mutant g13d bites it mechanically. Closed.
2. **`engine` recorded, read by nothing at runtime; contract's "read by the provider" over-specifies.** Builder
   is right. G1.3d's whole point is that engine is descriptive — Ollama picks gguf/mlx from the model blob, so
   there is nothing legitimate to switch on. The gate asserts the *absence* of an `engine ==` branch, which is
   the correct shape whether or not the provider ever reads the string. Not a contract violation; the
   over-specification is noted and does not bind. Deferred as a doc nicety, not a defect.
3. **Entry.Name = ollama_tag, dropping the loadout nickname; roster shows served identity not "reason-model".**
   Builder is right and G1.3a forces it (`producer.model` must carry "olmo3"; `open()` needs the tag). Diverging
   roster-nickname from served-identity is a docs/07 §3 decision the builder correctly declined to make
   unilaterally. Out of L1.3 scope; deferred, no gate.
4. **corpus is a boot snapshot, not live.** Appliance limit, acceptable for the gate. Deferred (docs note), no
   gate — it is not a §2.3/laundering property.
5. **The LIVE provider compiles into `just build`.** Correct and intended (docs/08 §2 — it is the production
   engine, gated behind a real `SC_LOADOUT`, else nil → honest 501). Not a fabrication path. Acknowledged.

## The builder was right (say it plainly)

- **The runner hand-back itself** — the builder's REPORT flagged that the livegate mutants report vacuous under
  the runner. My `--apply-all` above reproduces it exactly. The channel is working.
- **HOLE 2, 3, 5** above — all correct, all honoured.
- The builder's note (REPORT "On gates/CONTRACT.md I think may be wrong") that the livegate's red was
  **behavioral, not a compile failure** — correct. `g13_live_serving_test.go` imports only stdlib and drives
  the daemon black-box, so the pre-register handoff's "the compile failure IS the gate's red" does not hold for
  this gate. It red'd from missing `SC_LOADOUT` wiring / honest 501. Noted; the CONTRACT wording is stale on
  that point but the gate is sound.

## My own error, named

In the runner hand-back (`REVIEW-L1.3-runner-livegate.md`, item 2) I called a mutant whose gate never ran "the
exact false-green the whole regime exists to prevent." **Wrong-signed.** In `--apply-all`, a zero-tests match
lands on `gate_rc=0` → prints VACUOUS → `apply_one` returns 1 → the pass **FAILS**. So it fails *safe* — it
does not falsely certify; it refuses to certify. The real defect is narrower: livegate mutants are stuck at a
permanent false-VACUOUS and can **never** be certified, because the runner won't compile their gate. The
load-bearing fix is item 1 (run under the right tags in a box mode); item 2 (distinguish "never ran" from "ran
and stayed green" with a loud runner-error) remains a worthwhile *diagnostic* refinement — collapsing both into
VACUOUS hides which one happened — but it is not fixing an unsafe green. Stated here so the builder implements
item 1 as the priority, not item 2.
