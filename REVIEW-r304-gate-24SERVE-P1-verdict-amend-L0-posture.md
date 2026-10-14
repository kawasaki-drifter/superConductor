# REVIEW r304 — gate `24SERVE-P1`'s verdict half; amend `gates/L0` + `gates/posture`

## Phase determination (arc slot 2)

**Acceptance debt: none found.** No unit reads green-with-empty-mutants, and no `--apply-all` is
failing on any accepted unit — independently re-confirmed this session (`gates/posture`'s four pre-
existing tests, `gates/heal`, `gates/superd` all still `ok`; see below).

**Count of RED units already waiting for the builder, authored and untouched:** re-examined, because the
prior round's count was wrong (see "Correction" below) — **one**, not two: `gates/model-server-isolation`
(`24SERVE-P2`, gated RED at r302, confirmed still `FAIL` both `G-MSI-endpoint`/`G-MSI-plist` this
session). `gates/grounding-frame-clause-boundary` (`24GROUND-P53` group A, FCB-5/FCB-6) is RED at the
committed `HEAD` but is NOT untouched — `api/grounding/support.go` carries the builder's own uncommitted,
in-progress fix for it (confirmed again this session: `git diff` shows the identical single dirty file
r303 found, `frameRestSubclauses` + the per-sub-clause loop), so it is mid-build, not waiting. **Per the
arc slot 2 rule ("if there are fewer than two [RED-and-waiting units], author the next one"), this round
gates a second unit** so the builder has two waiting once either in-flight item lands.

## Correction to r303

`REVIEW-r303-no-gate-work-file-D-41.md` stated `gates/ask-liveness` (`24R3-5` part (a)) was "gated at
r277, still unbuilt." **This is wrong — it was ACCEPTED at r278** (`dde75b3cd`, "3/3 mutants RED"),
confirmed again this session: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/ask-liveness/...` →
`ok`. r303's own count of "two RED units already wait" was therefore accidentally right for the wrong
reason — it cited an accepted unit as if it were still RED. No action was lost because of the error (r303
correctly took no gate action either way), but the count itself was false and is corrected here so the
next round does not inherit it. Flagging per this role's own discipline: "say so when you are wrong" —
this is r303's error, named, not mine to leave silently standing.

## What this round gates

**`24SERVE-P1`** (`OPEN-FINDINGS.md`, HIGH for dogfood; operator word 2026-10-14 09:16, "Can I have
options 2 and 3?"), ranked by `ops/conductor/ADDENDUM.md`'s MODEL SERVER pin as the item after
`24SERVE-P2` ("a lever needs a verdict... P2 before P1 because the lever is only safe against a process
we own"). **This round gates the verdict half only** — classification + the operator-visible wire field —
never the lifeboat lever itself: that is SwiftUI (Track B, not loop work, `docs/00` §6) and structurally
depends on `24SERVE-P2` existing, both named explicitly as holes below rather than silently assumed.

Two already-accepted, frozen gates are reopened, each with a recorded reason in its own CONTRACT change
log (`docs/06-AUDIT.md` §3's only legitimate path):

### 1. `gates/L0/CONTRACT.md` — new section "L0.2a — Model-server-unresponsive classification"

Amends the frozen L0.2 signature, additively: `core/supervisor.Signal` gains `ModelServerDown bool`;
`core/supervisor.Class` gains `ModelServerUnresponsive`. `Classify`'s amended rule: `CanaryOK` held AND
`ModelServerDown` ⇒ `ModelServerUnresponsive`, never `Healthy` — the measured incident shape (a foreign
job wedged a shared Ollama for ~2h while `scd`'s own canary, a separate probe, kept reporting fine).
Explicitly additive: a `Signal` that never sets the new field classifies exactly as before, which matters
because `gates/heal` and `gates/superd` each construct `Signal{..., CanaryOK: true, ...}` literals in
their own already-accepted, frozen tests and must not regress.

New gate file: `gates/L0/l02/g_l02_model_server_test.go` — `G-L02d` (the incident shape), `G-L02e` (the
additive control — zero-value `ModelServerDown` stays `Healthy`), `G-L02f` (precedence — the new field is
not consulted once the canary has already failed, so it cannot smuggle an ordinary throttle through the
new class instead of `DegenerateByThrottle`).

**Verified RED by construction**, by non-compilation (the field/const do not exist yet — exactly the
`gates/L3.7`/`gates/model-server-isolation` precedent, "will not compile until the builder builds. That
is correct"):

```
gates/L0/l02/g_l02_model_server_test.go:31:58: unknown field ModelServerDown in struct literal of type supervisor.Signal
gates/L0/l02/g_l02_model_server_test.go:39:23: undefined: supervisor.ModelServerUnresponsive
gates/L0/l02/g_l02_model_server_test.go:67:55: unknown field ModelServerDown in struct literal of type supervisor.Signal
FAIL	superconductor/gates/L0/l02 [build failed]
```

**Verified NOT a regression to the already-accepted units whose fixtures this amendment's safety claim
depends on**, independently re-run this session (not taken on the amendment's own word):
`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/heal/... ./gates/superd/...` → both `ok`
(`gates/superd` 15.0s, the real-process integration suite, unaffected since `core/supervisor` itself is
untouched — only the CONTRACT and a new, separately-compiled test file changed).

**Deliberately NOT gated this round** (named in the CONTRACT's own Holes, not silently assumed):
`repair.Select`'s response to the new class — today's `Select` defaults to `Restart` for anything but
`DegenerateByThrottle`, so an unamended `Select` would restart `scd` for a wedged *shared* model server,
which fixes nothing; the correct remedy (kickstart the appliance's OWN agent) needs `24SERVE-P2` to exist
first, and pinning "not Restart" without a real alternative to name would force the builder to invent a
placeholder playbook ahead of the lever's own design. A follow-on unit gates `Select` once `24SERVE-P2`
lands and the lever is decided. Also not gated: `probe.json`'s own consumption of this signal — no
production writer of `probe.json` exists yet for *any* field (confirmed by grep: only `cmd/superd`
*reads* it; the real golden-answer canary against a live model is itself still LIVE/L0.6, per
`core/supervisor.Canary`'s own doc comment) — requiring this amendment to also build that channel would
be scope beyond "the verdict," which is what this pin asked for.

### 2. `gates/posture/CONTRACT.md` — new section "Amendment (2026-10-14): the `model_server` field"

Amends the frozen `GET /v1/posture` contract, additively: the response gains `model_server`,
`"ok"` \| `"unresponsive"`. Pins the mechanism from `24SERVE-P1`'s own text — a budgeted
`GET {root}/api/ps` AND a budgeted `POST {root}/api/generate`, both within a new
`SC_MODEL_SERVER_PROBE_BUDGET` override (production default 5s, reusing `gates/ask-liveness`'s
`maxSilenceSeconds` bound rather than inventing a second "how long is too long" number); `root` is
`applianceEndpoint()` — the one resolution `24SPILL-P14` fixed — with its trailing `/v1` stripped, never
a second endpoint knob.

New gate file: `gates/posture/g_posture_model_server_test.go` — `TestGPOSTModelServerOK` (both paths
fast ⇒ `"ok"`); `TestGPOSTModelServerUnresponsiveGenerate` (**the measured incident shape**: `/api/ps`
fast, `/api/generate` hangs past budget ⇒ `"unresponsive"` — a probe checking only `/api/ps` passes this
exact incident, which is the regression this gate exists to catch); `TestGPOSTModelServerUnresponsiveDown`
(connection refused on both paths ⇒ `"unresponsive"`); `TestGPOSTModelServerLive` (polled, not single-
read, mirroring `gates/superd`'s own change-log fix for the identical TOCTOU shape — proves the field
tracks the model server live, not only at boot).

**Verified RED by construction**, by runtime assertion failure against the real `scd` binary and a real
fixture HTTP server (never a hand-built response):

```
--- FAIL: TestGPOSTModelServerOK (2.02s)          model_server="", want "ok"
--- FAIL: TestGPOSTModelServerUnresponsiveGenerate (1.65s)   model_server="", want "unresponsive"
--- FAIL: TestGPOSTModelServerUnresponsiveDown (1.58s)       model_server="", want "unresponsive"
--- FAIL: TestGPOSTModelServerLive (1.57s)        model_server="", want "ok"
FAIL	superconductor/gates/posture	7.129s
```

**Verified NOT a regression**: the four pre-existing, already-accepted tests in the same package
(`TestGPOSTAuth`, `TestGPOSTCold`, `TestGPOSTSealed`, `TestGPOSTDarkReadback`) re-run independently this
session, all `PASS` (9.0s total) — the new file adds its own local decode type and its own helpers
(`newModelServerFixture`, `getModelServer`, etc.) rather than touching the existing file, so there was no
shared-symbol risk to begin with, but running them together is the actual evidence, not an inference from
not having edited the file.

**Deliberately NOT gated this round**: which model the `/api/generate` probe names (no fixed roster model
exists anywhere in `docs/` to pin against — same absence `gates/model-server-isolation`'s
`OLLAMA_MAX_LOADED_MODELS` hole already names for a different knob); `probe.json`'s wiring (see unit 1);
the Recovery lifeboat lever (SwiftUI, Track B, needs `24SERVE-P2`).

### Staged, not applied

`ops/conductor/prepared-diffs/SERVE-P1-docs07-posture-model-server.md` — the additive `docs/07-APP-API.md`
§3 row for `model_server`, same channel `R3-5`/`L3.7`/`R3-4`/`H-L57-1` already used ("a gate may exist
before its own wire-spec row is formally applied, provided the CONTRACT states the field shape itself").
Mechanically denied to every conductor role; operator applies.

## Integrity checks (this session, at this diff)

```
sh scripts/citations.sh --check   → CENSUS: cited=460 resolving=454 declared=2 violations=0
sh scripts/lineage.sh --check     → LINEAGE: files=426 json-bindings=12 violations=0
go test -tags gate -run TestG09 ./gates/D0/   → ok (5.9s)
```

## What is NOT touched by this round

`api/grounding/support.go` and `ops/conductor/DIGEST-20261013.md` carry the SAME uncommitted, in-progress
builder diff r303 found (`24GROUND-P53` group A) — confirmed unchanged this session, not committed here,
not read beyond what r303 already traced. `gates/` is otherwise untouched outside the two amendments
above. No product code written by this round, anywhere — both new gate files import or black-box-call
only already-existing, already-built surfaces (`core/supervisor`'s pre-amendment package for the
compile-red proof; the real `scd` binary + a real fixture HTTP server for the runtime-red proof).

## Errors in this round

r303's "`gates/ask-liveness`... still unbuilt" miscount, corrected above. No other prior-round errors
touched by this pass.
