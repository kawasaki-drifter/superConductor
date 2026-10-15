# AUDIT-FINDINGS-2026-10-13-CODE-codeeval-confirmation-tautological.md

**PROVER PASS 10 (surface/code).** Delta since pass 9 (`f7a100991`): builder b34/b35 + reviewer
r35/r36/r37 closed `24CODE-P27`/`24CODE-P28` (both mutant-verified, `G-CODEaf`/`G-CODEag`); reviewer
r37/r38/r39 closed `24CODE-P13`/`24CODE-P26`/`24CODE-P29`, repaired the 01:13 sweep's rotted mutants,
cited the 14:01 full-sweep PASS (51/51); reviewer r39/r40 gated and accepted `G-WIRE-e`/`G-L58-a`;
builder b36/b37/b38 landed the L5.8 route-manifest/re-probe work; the operator opened `Q-CODE-EVAL`
(`TODO-CODE-EVAL.md`); reviewer r41 authored `gates/code-eval/CONTRACT.md` + four gates RED; builder
b40/b41 greened all four and wrote `eval/code_bakeoff.py`'s real-run mode. Falsified: the one piece of
this range with no gate, no mutant, and no prior falsification pass over it — the real-run harness's
own go/no-go safety check for "did the right model actually get provisioned."

## Where

- `cmd/scd/codeeval_models.go:40-64` — `handleCodeevalModels`. Reads the manifest's real `code` entry
  (`e.Name`, which `services/inference/loadout.go:256` maps from the loadout's `ollama_tag` — the
  genuine provisioned tag), then **unconditionally overwrites it** with `os.Getenv("SC_CODEEVAL_MODEL")`
  whenever that env var is non-empty and a `code` entry exists at all (lines 56-60: no comparison, no
  equality check against what was just read — a pure overwrite).
- `eval/code_bakeoff.py:567-590` (`run_entrant`) — the ONLY caller of this route outside its own gate.
  Lines 573-574 set `SC_LOADOUT` to a freshly `provision-loadout.sh`'d loadout **and**
  `SC_CODEEVAL_MODEL = tag` in the same function, independently of each other. Lines 582-585 then GET
  `/v1/code/_codeeval_models` and refuse to proceed (`boot_failure_row`) unless the response's `code`
  key equals `tag` — the harness's own stated go/no-go check that "the codeeval override reports that
  tag for `code`" (`TODO-CODE-EVAL.md` "The run", step 2).
- `cmd/scd/code.go:780-796` (`codeEngine.status`, `/v1/code`'s GET substance) — carries a second,
  **independently grounded** field, `Model: sess.Model.Name`, populated by a real `e.bind()` call
  (`code.go:1394-1404`) that runs the genuine `e.rtr.Serve(ctx, router.Code, e.class)` — the actual
  digest-verified router resolution, not an env-var echo. `run_entrant` (lines 587-590) GETs this same
  route and checks only `serving`; it never reads `model`.

## The property claimed

`TODO-CODE-EVAL.md` ("The run", step 2): the real-run harness "confirms `GET
/v1/code/_codeeval_models` reports that tag for `code` and that the Code surface reports serving"
before driving any task — i.e., this is load-bearing as the one check standing between a provisioning
bug and five runs × N tasks of silently mislabelled data. `gates/code-eval/CONTRACT.md` §0 / `G-CEVAL-a`
claims the override lever makes "the capability bind the named model" under `-tags codeeval`.

## The effect measured

MEASURED through the real, unmodified `handleCodeevalModels`, called directly (via `httptest`, no
mocks) from a disposable `//go:build codeeval` test file in `cmd/scd/` — deleted before filing, tree
confirmed clean after (`git status --porcelain -- cmd services api core gates scripts superConductor`
empty before and after). Built the exact package the real binary ships (`go build -tags codeeval
./cmd/scd` also confirmed clean). Two hand-built loadouts, both with real, independently-computed
sha256 digests of genuine resident Ollama manifests (`gpt-oss:20b`, `nomic-embed-text:latest` — no
model pulled, both already resident):

1. **`loadout-mis-provisioned.json`**: a `code` capability entry whose `ollama_tag` is
   `nomic-embed-text:latest` — standing in for an ordinary provisioning bug (stale cache, a leftover
   loadout from the previous entrant's run dir, a resolved-wrong-tag in `provision-loadout.sh`) that
   binds `code` to the wrong resident model while still producing a validly-digested entry.
2. Booted `handleCodeevalModels` with `SC_LOADOUT` = that file and `SC_CODEEVAL_MODEL=gpt-oss:20b` —
   **exactly** `run_entrant`'s own two independent assignments (lines 573-574), with the "intended" tag
   and the "actually provisioned" tag deliberately set to disagree.

**Result: `{"code":"gpt-oss:20b"}`.** The endpoint reports the intended tag, not the real one. Three
arms, all RUN:

- **Masked arm** (above): report = `gpt-oss:20b`. The real manifest said `nomic-embed-text:latest`;
  nothing in the response names it, hints at it, or differs in shape from a correct run.
- **Control — override absent**: same mis-provisioned loadout, `SC_CODEEVAL_MODEL` unset → report =
  `nomic-embed-text:latest`, the true value. The manifest-reading half is honest **on its own**; the
  mask is produced entirely by layering the override on top, which is exactly what `run_entrant` always
  does.
- **Control — honest loadout**: `code` entry genuinely `gpt-oss:20b`, override also `gpt-oss:20b` (a
  correctly-provisioned boot) → response **byte-identical** to the masked arm (`{"code":"gpt-oss:20b"}`
  both times). There is no field, status code, or value in this endpoint's response that could ever
  distinguish a correct boot from this specific mis-provisioned one, because both arms feed the
  identical string into the identical overwrite.

**The check is tautological by construction, not merely weak.** `run_entrant`'s assertion
(`models_body.get("code") != tag`) compares the override's own output against the exact variable the
override was unconditionally set to three lines earlier, in the same function, in the same process. The
only way this check can ever fail is if the route 404s, errors, or the `code` key is entirely absent
(e.g., the manifest has NO `code` entry at all — `codeeval_models.go:57`'s `ok` guard does correctly
leave the override unapplied in that one case). Any scenario where `code` exists but is bound to the
wrong model — the only scenario this check exists to catch — is invisible to it, unconditionally.

**The real ground truth sits one route over, unread.** `/v1/code`'s own GET (`code.go:780-796`)
already carries `Model: sess.Model.Name`, populated by a genuine `e.bind()`/`router.Serve` call — in
the mis-provisioned scenario this would read `nomic-embed-text:latest`, the true bound model.
`run_entrant` (lines 587-590) fetches this exact response and discards the one field that would have
caught the defect, checking only `serving` (a bool that is true whenever ANY model answers, right or
wrong).

## Why the gate and its own CONTRACT both missed it

`gates/code-eval/g_ceval_a_override_isolation_test.go`'s `TestCeval_a_OverrideIsolation` is the only
gate that drives this route, and its fixture (`fixtureLoadoutJSON`) never varies the manifest's base
`code` tag independently of the override tag in a way that tests DETECTION — `wantCodeTag` is simply
`overriddenTag` whenever the override is set, by definition of what the gate is asking ("does the
override apply"), not "can a caller tell an override from a lie." The CONTRACT's own framing
(`G-CEVAL-a`: "the capability binds the named model") describes the lever as if setting the env var
makes the real engine bind that model — true for `run_entrant`'s real flow, because it *also*
re-provisions a fresh loadout whose `ollama_tag` happens to equal the same tag — but the gate and the
CONTRACT prose never separate "the override cosmetically relabels the report" from "the report
confirms the underlying provisioning succeeded," and `TODO-CODE-EVAL.md`'s own step 2 asks the
harness to use it for the second, unbuilt property. No mutant in `gates/code-eval/` could surface this
either: a mutant that makes the override NOT apply would be caught (that is `G-CEVAL-a`'s own
scope), but there is no mutant shape for "the override applies but the thing it is supposed to confirm
is independently false," because the CONTRACT never named that as a property to hold.

## Reachability / blast radius

Zero attacker effort — this is not a security boundary, it is the bake-off's own measurement
integrity. Reached by any ordinary provisioning fault that still produces a validly-digested `code`
entry: a stale `loadout.json` left in a run dir from a prior entrant (the harness creates a fresh
`tempfile.mkdtemp` per entrant and removes it in `finally`, but a crash before that `finally` runs, or
an operator rerun pointed at a reused directory, reintroduces exactly this shape), a
`provision-loadout.sh` bug in its tag→manifest-path resolution (the script's own namespace-defaulting
logic, read this pass, has several branches), or simply three entrants sharing one `OLLAMA_MODELS`
store under concurrent/sequential runs where a race leaves a stale resident pointer. Any of these would
produce a bake-off summary table (`print_summary`, `code_bakeoff.py:611-634`) that reports per-model
`solved=`/`mean_wall=`/`peak_mem=` rows under the WRONG model's label, with the harness's own named
safety check reporting all-clear throughout. `Q-CODE-EVAL`'s whole stated purpose
(`TODO-CODE-EVAL.md`'s opening sentence: "through THIS agent, as served on THIS machine, which resident
model finishes more tasks, and at what cost?") is exactly the sentence this defect can falsify without
leaving a trace in the evidence file.

**Not yet fired for real** — the operator's hand has not yet run `cmd_real_run`/`scripts/eval-run.sh`
against real entrants (`TODO-CODE-EVAL.md`: "no lane starts the bake-off run"), so no existing evidence
under `ops/CODE-EVAL-evidence/` is implicated. This is a finding against the harness ahead of its first
real use, not a correction of a result already taken as measured.

## Cleared

- The override's SCOPE is genuinely sound: confirmed (same test run) that a `reason`-capability
  control entry never moves when the `code` override is set — `G-CEVAL-a`'s own scoping claim holds.
- The absence case (`code` entry entirely missing from the manifest) correctly leaves the override
  unapplied — `codeeval_models.go:57`'s `ok` guard behaves as designed; this is not a second instance
  of the same defect.
- The byte-absence half of `G-CEVAL-a` (the env var name physically compiled out of an untagged
  binary) was not re-falsified this pass — it is a `strings`/`grep`-shaped check with no execution
  surface a mismatch could hide behind, and pass 9 did not flag it either; left as the loop's own
  evidence, not re-run.
- `eval/code_bakeoff.py`'s other two frozen entry points (`--selfcheck`, `--prep-workspace`) are
  untouched by this finding and were not re-probed this pass — scoped out, not cleared.

## Shape of the fix (for the reviewer to gate, not code)

`run_entrant`'s go/no-go check should assert against a value the override cannot itself have written —
i.e., against `/v1/code`'s own `model` field (`sess.Model.Name`, the real `router.Serve` resolution),
not against `/v1/code/_codeeval_models`' `code` field. A gate for this property needs a fixture that
deliberately disagrees the two ways this pass measured (manifest says A, intended tag says B) and
asserts the harness's own check refuses to proceed — the shape `G-CEVAL-a`'s current fixture never
takes. Whether `/v1/code/_codeeval_models` is worth keeping at all once a real-binding check exists is
a CONTRACT question, not resolved here.

## Probe classes run this pass

(1) orientation — compared the last `surface/code` prover commit (`f7a100991`, PROVER PASS 9) against
HEAD, read every commit in the range before choosing a target. (2) read the full `Q-CODE-EVAL` spec
(`TODO-CODE-EVAL.md`) and the builder's own report (`REPORT-CODE-b40.md`) before touching code, per
this role's charter — found the target because the builder's own report plainly describes the lever as
reporting "what the override WOULD bind," which is the tell. (3) traced the override's actual
consumers (`grep` for the env var name tree-wide) to confirm it is read in exactly one production file
and nowhere the real engine binding path touches. (4) direct execution of the real, unmodified handler
via `httptest`, not reasoned about from the diff — three arms (masked, override-absent control,
honest-match control) with real sha256 digests of genuinely resident models, no model pulled. (5) traced
the ONE caller of this route outside its own gate (`eval/code_bakeoff.py`) to confirm what it actually
checks, byte for byte, against what the measured response contains. (6) read the gate's own fixture
(`g_ceval_a_override_isolation_test.go`) to state structurally why it could not have caught this — the
fixture never varies base-tag-vs-override independently in a disagreement direction.

## NOT run, gap visible, standing

Did not drive a live `cmd_real_run`/full three-entrant boot sequence (no model-serving task was issued
to a live agent loop) — this pass's measurement is confined to the HTTP handler and the one field
`run_entrant` reads, which is sufficient to prove the check vacuous without needing a live generation.
Did not audit `provision-loadout.sh` itself for the KIND of bug that would trigger this (this pass
names plausible classes — stale run-dir reuse, the namespace-defaulting branches, concurrent-run races
— without picking one as confirmed-likely; that is future work, not claimed here). Did not re-falsify
`24CODE-P27`/`24CODE-P28`'s own accepted mutants (`G-CODEaf`/`G-CODEag`) — both are freshly
mutant-verified by the reviewer this round with no prior-pass suspicion attached; re-running the loop's
own gates would be agreement, not independent falsification, and this pass's budget went to the
unscrutinized new surface instead, per this role's own standing guidance. `gates/L5.8`'s SwiftUI half
remains outside this role's execution surface (no screencapture/osascript on this box — standing
constraint, not new this pass).

## Tripwires (§3)

`sh scripts/citations.sh --check` → `violations=0` (`cited=426 resolving=421`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=454 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1
-run TestG09 ./gates/D0/` → `ok`. `just tripwire` → deterministic subset GREEN, full transcript read,
no anomaly. The five standing LIVE/unbuilt tripwires (seal-fails-closed ephemeral SEP twins,
sandbox-denies-network by enforcement, provenance-never-launders tier, zeroize-runtime-trigger,
provision-ingest/refresh/dark) are **unreachable-by-prover in this sandboxed session** — named per §3,
not assumed clear; this tree's own prior passes have not independently proven them either, so this is
not a new regression in coverage.

## Teardown

Disposable test file `cmd/scd/zz_prover_codeeval_test.go` and scratch directory
`build/prover-codeeval-probe/` (gitignored, never staged) deleted before filing; `git status
--porcelain` confirmed clean on every tracked path both before and after. No `scd` process was ever
started by this pass (the earlier attempt to boot the real binary for an HTTP-level repro was blocked
by this session's own sandbox — binary execution requires an approval this headless pass cannot
obtain; the measurement was taken at the handler-function level instead, which exercises the identical,
unmodified code and is sufficient to prove the property). No resident Ollama model was pulled, started,
or stopped; only two already-resident manifests were hashed (read-only).
