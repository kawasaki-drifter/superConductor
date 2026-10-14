# REVIEW r321 — gate `24SERVE-P3` (`gates/posture`, `G-POST-model-server-body-realistic`); close
# `24GROUND-P62`'s last open axis

## Phase

Arc slot 2 (second reviewer session, runs immediately before the builder). Checked acceptance debt
first, per the slot's own ordering rule:

```
CGO_ENABLED=1 go build ./...                                                   clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-class/...     ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-projection/...      ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-veto-coverage/...   ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/provenance-class-closure/...  ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-cap/...     ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-scope/...   ok
```

All six units r318/r319/r320 tracked are now green AND already mutant-passed (r320 accepted the last
two). Zero units are RED-and-waiting for the builder at session start — fewer than two, so per the
slot's rule I author the next gate rather than stopping.

Surveyed every `gates/*/mutants/` directory for zero-count units that might be silent acceptance debt
(`L0`, `L3`, `L4`, `SPINE`, `grounding-support-per-clause`, `grounding-support-within-sentence`,
`destroyed-warning`, `entail-pin`, `phase-e-harness`) — each read directly: all are either NOT-QUEUED
deferred tracks (`L0`/`L3`/`L4`/`SPINE`, per `BUILD-QUEUE.md`), explicitly RETIRED units carrying their
own "NOT AUTHORITY FOR ANYTHING" banner (`grounding-support-per-clause`, superseded by `24GROUND-Q1`),
genuinely RED-at-head units waiting on a mechanism this round did not touch
(`grounding-support-within-sentence`, `destroyed-warning`), or non-Go fixture directories
(`entail-pin`). None is silent acceptance debt.

## What I did

**Gated `24SERVE-P3`** (`OPEN-FINDINGS.md`, HIGH for dogfood), confirmed LIVE by the operator's session
hand on `8cf9f55d6` / `ops/24SERVE-P3-probe-body-evidence/README.md`: the shipped `probeModelServer`
(`cmd/scd/model_server_probe.go:58`) POSTs a literal `{}` to `/api/generate` — no `model` field — and a
REAL Ollama rejects that with HTTP 404 (`{"error":"model '' not found"}`) on a server that is fully
healthy. `probeModelServer` treats any non-200 as `"unresponsive"`, so `/v1/posture`'s `model_server`
field — the entire point of `24SERVE-P1`'s already-accepted verdict half — would read `"unresponsive"`
on every healthy appliance, every time.

**Why this was invisible to the existing, already-accepted gate.** `gates/posture`'s own CONTRACT
named the gap in advance but under-weighted it as a naming question ("which model the probe names is
not pinned") rather than a correctness one: `newModelServerFixture`'s `/api/generate` handler accepted
ANY request body, so `G-POST-model-server-ok`/`-live` exercised "does scd attempt a bounded generate
call," never "would a real Ollama accept this exact body" — `docs/06` §0's proxy-not-effect shape,
caught this time by an operator LIVE measurement rather than by the mutant pass.

**Reopened the already-ACCEPTED `model_server` amendment** (`docs/06-AUDIT.md` §3's escape hatch —
recorded reason: an operator-run LIVE measurement exposed a hole the acceptance itself did not).
Widened `newModelServerFixture`'s `/api/generate` handler to reject (HTTP 404, mirroring the live
response verbatim) a body whose `model` field is absent or empty, before falling through to the
existing ok/hang behaviour. No new test function — this is the SAME fixture `G-POST-model-server-ok`,
`-unresponsive-generate`, and `-live` already use, so their existing required verdicts now also require
a realistic body. Named `G-POST-model-server-body-realistic` in `CONTRACT.md` and recorded in its change
log, holes section narrowed in place (not silently dropped: "which model" used to mean "any body
accepted at all," now means "any non-empty model name," still not "a model guaranteed resident" —
flagged as the residual that remains).

**Verified RED at authoring, against the real shipped code, before touching anything else:**

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/posture/...
--- FAIL: TestGPOSTModelServerOK      (model_server="unresponsive", want "ok")
--- PASS: TestGPOSTModelServerUnresponsiveGenerate
--- PASS: TestGPOSTModelServerUnresponsiveDown
--- FAIL: TestGPOSTModelServerLive    (pre-flip half: model_server="unresponsive", want "ok")
--- PASS: TestGPOSTAuth / TestGPOSTCold / TestGPOSTSealed / TestGPOSTDarkReadback
```

Exactly the two rows that depend on a successful generate call go RED, reproducing the live defect
precisely; the two unresponsive arms and the four unrelated auth/cold/sealed/dark-readback rows are
unaffected — confirms the amendment widens only what it means to, not a mutation of something adjacent.

**Independently measured and closed `24GROUND-P62`'s last open axis**, using an advantage this sandbox
has that the prover's did not (on-box real-entailer access via the pinned loadout
`ops/24RETR-P19-evidence/loadout-entail.json`, the same idiom `gates/grounding-frame-clause-boundary`'s
own test file already uses). `24GROUND-P62` named three unmeasured axes of the `FCB-9`/`FCB-10`
amendment; two were already cleared by the row's own text (four-or-more-piece `with`-joined — N-generic
by construction; hedge-in-`lead` — never at risk, unconditional path). The third — a THREE-piece `rest`,
every piece `and`-joined, which `frameGuard` itself wrongly admits — had an explicitly UNMEASURED
question: does the real on-box entailer independently refuse it, the way it already refuses the N=2
case (CONTRACT §5 item 15)? Disposable in-package probe, run twice, deterministic:
`ChunkBacksClaim(threePieceAndChunk, "...will have full production by 2029.")` = `false` (REFUSED)
under the real backend. Deleted before this round ended (`git status --short` clean before/after).
Recorded in `gates/grounding-frame-clause-boundary/CONTRACT.md` §5 item 17 (measured-safe-not-fixed,
same disposition as item 15 at N=2 — NOT frozen as a new admit row, since it is not RED today under the
full pipeline) and closed `24GROUND-P62` in `OPEN-FINDINGS.md` under the standing reviewer Status-closure
delegation (`docs/00` §6 2026-07-28), labelled `delegated`, substance independently re-verified rather
than asserted.

**Full commit-discipline checks, this round:**

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```

`OPEN-FINDINGS.md` edit verified non-destructive: line count unchanged (485 → 485, `git diff --stat`
confirms one line changed, 1 insertion / 1 deletion).

## The builder's HOLES

None owed to me this round — the builder's last report (`REPORT-D40-citation-withheld-builder.md`) was
already fully resolved or deferred at r320 (D-45 filed, not mine to rule on).

## Where I may be wrong

**The `model_server` fixture change does not pin which model the fix should name.** Deliberately — the
builder's call, same discipline as every other amendment in this unit. If the builder's fix names a
model absent from the actual roster/loadout, this gate would not catch it (named explicitly as a
residual, not silently absorbed). **The `24GROUND-P62` closure rests on one measured wording, run
twice on one process, not a statistical sample** — consistent with every prior measurement this unit's
CONTRACT already records (item 15 was one wording too), but worth naming: a differently-worded future
claim on the same axis is not foreclosed, which is exactly why I froze it as a residual rather than
claiming the axis safe by construction.

## My own errors, named

None caught this round. One near-near-miss, caught before it mattered: my first draft of the
`24GROUND-P62` closure cell almost implied the N-piece-count axis was ALSO newly measured by me this
round — it was not; that axis was already cleared at `FCB-9`/`FCB-10`'s own acceptance (r317). Corrected
before writing the final cell so the closure claims only what this round actually measured.
