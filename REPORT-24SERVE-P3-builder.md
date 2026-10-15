# REPORT-24SERVE-P3-builder.md

## What I built

`gates/posture` amendment `G-POST-model-server-body-realistic` (24SERVE-P3), gated RED at `5d90c2c52`
(r321), greened at `2197a331e`.

`probeModelServer`'s `/api/generate` leg (`cmd/scd/model_server_probe.go`) sent a literal `{}` body —
no `model` field — which the reviewer's reopened amendment measured a real Ollama rejects outright
(404, `{"error":"model '' not found"}`) on an otherwise-healthy server. That made `model_server` read
`"unresponsive"` on every healthy appliance, unconditionally, the exact "always-red verdict" failure
the row names.

Fix: the probe now sends `{"model": modelServerProbeModel(), "prompt": "", "stream": false,
"options": {"num_predict": 1}}`. `modelServerProbeModel()` resolves `SCD_EMBED_MODEL` (default
`nomic-embed-text`) — the SAME env var and default `verbs_prod.go`'s embedder already uses, not a
second knob. Chose the embed model, not the roster's generator model (`loadout.json`'s `reason` entry,
`"resident": false`), because the embed model is the one this appliance already keeps `keep_alive`-pinned
resident (`docs/05-REPO.md` §3.1) — naming a model that might need a cold load risks the probe failing
the budget for a reason unrelated to the thing `24SERVE-P1` measures (server health), and the CONTRACT's
own text names this exact precedent as one candidate. `num_predict: 1` + `stream: false` keep the call
itself cheap regardless of which model answers.

4-line diff in `probeModelServer`, one new ~12-line helper (`modelServerProbeModel`); no new file, no
test-file change (the gate's fixture was already widened by the reviewer at r321).

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/posture/...
--- PASS: TestGPOSTModelServerOK
--- PASS: TestGPOSTModelServerUnresponsiveGenerate
--- PASS: TestGPOSTModelServerUnresponsiveDown
--- PASS: TestGPOSTModelServerLive
--- PASS: TestGPOSTAuth
--- PASS: TestGPOSTCold
--- PASS: TestGPOSTSealed
--- PASS: TestGPOSTDarkReadback
PASS
ok  	superconductor/gates/posture	76.646s
```

7/7 green, including the two rows (`-ok`, `-live`) that were RED at authoring against the shipped probe.
The two unresponsive arms and the four unrelated auth/cold/sealed/dark-readback rows were already green
and stayed green — confirms the fix widens only what it needed to.

## Exact commands run

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/posture/...       # 7/7 PASS (above)
sh scripts/citations.sh --check                                        # violations=0
sh scripts/lineage.sh --check                                          # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
just tripwire                                                          # TRIPWIRE: deterministic subset GREEN
```

Committed as `2197a331e`, one file (`cmd/scd/model_server_probe.go`) — `ops/conductor/DIGEST-20261014.md`
was already modified (dirty) at session start from prior rounds' own log entries, not by this round's
work, and was left out of the commit (added paths explicitly, not `git add -A`).

## HOLES

- **No mutant pass yet.** Stopping here per the loop (`docs/03-METHOD.md` §... / this unit's own rule
  5): the reviewer's mutant pass is what makes this green sufficient, not my report.
- **Not installed/deployed.** This changes runtime behaviour `/v1/posture` serves, which the operator
  may look at — but installing requires `codesign`/`notarytool`/`launchctl`, all denied under the
  standing conductor delegation (`ops/conductor/ADDENDUM.md` §3). Not a workaround candidate; the
  reviewer/operator installs when ready.
- **Still open, same as the CONTRACT's own residual (unchanged by this fix):** which *specific* resident
  model the probe names is still not pinned to a guaranteed roster entry beyond "the embed model,
  whatever `SCD_EMBED_MODEL` resolves to" — if a future loadout ships without `nomic-embed-text` resident
  (or without any embed model at all), this probe would need a different anchor. Not gated today; named
  as a residual, same as the CONTRACT's own text anticipates ("a fresh, separately-measured finding").
- **Whether a real Ollama actually answers `/api/generate` cleanly for an embedding-only model** (as
  opposed to merely accepting the body) was not independently measured by me — this sandbox has no
  network/process access to a live Ollama (confirmed: `which`/`curl` both denied). I relied on the
  CONTRACT's own text naming the embed model as a reasonable candidate and on the gate fixture's
  explicit requirement (non-empty `model` field only) rather than a live check. If a real server treats
  an embedding model as invalid for `/api/generate` specifically (not just slow), that would be a fresh
  finding on the same shape this row already named as possible and not pre-judged.

## Anything I think is wrong in GATES.md/CONTRACT.md

Nothing — the amendment's own text was explicit that the model name is the builder's call, bounded only
by budget and a non-empty field, and the fixture matches that exactly.
