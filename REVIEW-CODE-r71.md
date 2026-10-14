# REVIEW-CODE-r71 (surface/code) — gate `D-C11` items (2)/(3): `G-CEVAL-g`, `G-CEVAL-h`

**Tree:** `surface/code`. **Phase:** reviewer, round 71. **Starting point:** `9d6f4b58b` (BUILDER b69,
no new gated work — named `D-C11` items (2)/(3) as the next reviewer-first work, per
`ops/conductor/ADDENDUM.md`'s own stated order: "`D-C11` (2)+(3), then `P51`, then the hand halts,
re-sweeps and starts run-3").

## 1. What I did

### `G-CEVAL-g` — `24CODE-P50`/`D-C11` item 2 (status/detail rows, unconditional close)

Before writing anything, reproduced the named defect against the real, unmodified driver rather than
assuming it: a disposable probe (`gates/code-eval/zz_probe_ceval_test.go`, written, run, deleted before
any commit — `git status --porcelain` confirmed clean before and after) ran `G-CEVAL-f`'s own two-task
shape (a `codePauseMarker` task that the driver's own `--task-timeout 2` watchdog cuts off, followed by
an ordinary quick probe) and found the follow-up row's `terminal` is `"refused"` — `run_one_task` only
closes a session via its own terminal `result`, so a task whose result never arrives (this watchdog
path, but also any non-200 at the `/v1/code/task` POST, or an `error` SSE event) leaves the session
open and the next task's workspace POST finds it still there with nothing naming it in `supersedes`.
Same shape run-2 measured, reachable with no live model and no 503.

Also confirmed the NEGATIVE control: without the client-side watchdog, letting `codePauseMarker`'s own
10s server-side bound fire instead, the follow-up task succeeds fine — because in that path the task's
own terminal `result` DOES arrive (`finished:false`, a `reason`, but still a `result` event per docs/07:
"a result, never an error event"), so `session_id` gets set and today's close-only-via-result logic
already fires. This scoped the defect correctly: it is specifically "a task whose result never arrives
at all," not "any task that ends badly."

Wrote `gates/code-eval/g_ceval_g_status_detail_and_close_test.go`
(`TestGCevalG_ErroredTaskIsClosedBeforeTheNextWorkspacePOST`), reusing `G-CEVAL-f`'s own helpers
verbatim (`writeCevalFTasks`/`runCevalFDriver`/`writeOllamaStopShim`) rather than reinventing the shape.
**Verified RED for the correct reason**: `followUp.Terminal == "refused"` today, and the new `status`/
`detail` keys are absent (`nil` via the gate's own `*int`/`*string` pointer fields, which distinguish an
absent key from a zero value). Amended `gates/code-eval/CONTRACT.md`: §1 gains the unconditional-close
rule (close after every task — success, error, refusal or timeout — before the next workspace POST) plus
the `supersedes` defensive fallback, named a HOLE rather than independently gated (it is unreachable
through the driver's own normal flow once the close is unconditional — exercising it would mean
injecting a fault the driver itself never produces); §2 gains the `status`/`detail` row fields with
their exact semantics; §4 gains `G-CEVAL-g`'s own description; §6 the changelog entry. Amended
`TODO-CODE-EVAL.md` with the builder-facing spec. No mutant — nothing built yet to mutate.

### `G-CEVAL-h` — `24CODE-P50`/`D-C11` item 3 (provisioning digest, multi-layer manifest)

**Measured before gating anything, and the measurement changed what I gated.** `D-C11`'s own repro
reported `scripts/provision-loadout.sh` computing the wrong digest for `gemma4:31b-it-qat` (a
multi-layer manifest, `model`+`projector`) against what "Ollama's own manifest id" reports. Before
writing a gate that assumed this was a script bug, I reproduced it: a disposable probe
(`gates/code-eval/zz_probe3_test.go`, same discipline — written, run, deleted before any commit) built a
synthetic multi-layer manifest under a temp `OLLAMA_MODELS` root, ran the REAL `scripts/provision-
loadout.sh` against it, and fed its own emitted digest to the REAL `inference.(*OllamaStore).
VerifyArtefact` over the same fixture. **It was ACCEPTED.** The script and the Go verifier already agree,
end to end, for a multi-layer manifest, via the whole-manifest-file-sha256 convention the script's own
header comment already documents ("Generalised from the old single image.model-layer digest...").

So the hypothesis "the script computes the wrong digest for a multi-layer manifest" does not reproduce
inside this sandbox. I did not fabricate a defect to gate. Instead, wrote
`gates/code-eval/g_ceval_h_provisioning_multilayer_digest_test.go`
(`TestGCevalH_MultiLayerProvisioningDigestRoundTrips`) as a **frozen CONTROL** — the already-correct,
previously-UNGATED property (nothing in this tree drives `provision-loadout.sh` as a subprocess against
a multi-layer fixture; `gates/STORE/gstorea_multilayer_test.go`, the OTHER tree's unit, tests the Go
resolver only and never shells out to the script) — with a real non-vacuity mutant built in: the OLD
per-layer convention (hash only the `model` layer's blob) is asserted REJECTED by `VerifyArtefact` on
the multi-layer fixture, where that value genuinely differs from the whole-file hash. Verified GREEN,
including the embedded mutant assertion, on the first run. Amended `CONTRACT.md` §4/§5/§6 and
`TODO-CODE-EVAL.md` to record exactly what was measured and what this gate does NOT reach: `24CODE-P50`'s
own repro compared the script against the LIVE Ollama daemon's own reported id for the real tag on the
real box — a value this sandbox cannot read (no filesystem access to `~/.ollama`, no reachable running
Ollama outside this repo; confirmed by trying and being told plainly by the harness that paths outside
the working directory are blocked, not merely gated behind an approval prompt). Named as a HOLE in both
documents, pointed at whoever has real-box access, rather than closed on an unverified mechanism.

## 2. `--apply-all` / `--verify-applies` result

Not run. No product commit (`cmd/`, `services/`, `api/`, `core/`) landed this round — `ops/conductor/
ADDENDUM.md` §0's per-round sweep rule triggers on a builder commit touching those paths, and none
happened here (reviewer-only round, no builder work). Per the same addendum, the reviewer no longer runs
the full `gates/code` sweep at all; this round touched only `gates/code-eval/`, not `gates/code/`.

## 3. The builder's prior holes

`REPORT-CODE-b69.md` named exactly the three items this round and the next one address: `24CODE-P51`'s
null subtest, `D-C11` (2), `D-C11` (3) — all reviewer-first, nothing for the builder to do ahead of
them. This round did (2) and (3), per the ADDENDUM's own stated order ("`D-C11` (2)+(3), then `P51`").
`24CODE-P51`'s `data:null` subtest (`D-C10`) is next, not attempted this round.

## 4. Verification

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...       # G-CEVAL-g RED (correct reason), everything else (incl. new G-CEVAL-h) GREEN
```

## 5. My own errors, named

None caught this round that I know of — but naming the discipline rather than the absence of error:
both new gates were measured against the REAL script/driver/verifier BEFORE being written, specifically
because `24CODE-P50`/`D-C11`'s own stated mechanism for item 3 turned out not to reproduce. Gating the
ops-hand's hypothesis unmeasured would have shipped a gate asserting a digest-computation fix that was
never actually broken — exactly the "gate learned the implementation's shape" failure mode this role
exists to avoid, just aimed at a ruling's prose instead of a builder's code.

## 6. Next actionable work

- `24CODE-P51`/`D-C10`: `G-CODEax`'s `data: null` subtest + mutant (per `ops/conductor/ADDENDUM.md`'s
  own order, this comes after `D-C11` (2)/(3), both now done).
- Whoever has access to the real box: compare the live Ollama daemon's reported digest for
  `gemma4:31b-it-qat` directly against `sha256(<that tag's real manifest FILE bytes>)`. If those two
  disagree, it is a live Ollama question (its own `D-C` item), not this product's script — `G-CEVAL-h`
  already proves the script and this product's own verifier agree with each other.
- The hand's re-sweep + run-3, after `24CODE-P51` lands, per the ADDENDUM's own order.
