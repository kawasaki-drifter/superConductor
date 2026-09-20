# REVIEW r170 — `gates/L1.3` LIVE reason-model anchor swap (`24LINEAGE-P5` item 2); a live-run surfaces D-11

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## 0. Phase and priority

Per ADDENDUM §4: `24CONF-P1`/`24CONF-P11` (both HIGH) closed at `r168`/`r169`. The next-highest OPEN
reviewer-lane HIGH item was `24LINEAGE-P5` (deroster Olmo, `docs/00` §6 2026-09-20, D-5 RULED broad). This
session's builder (`TODO-24LINEAGE-P5-builder.md`, `TODO-24CONF-P6-builder.md`) scoped the remaining items and
confirmed item 4 (MBOM column) is done, items 1 and 4-adjacent parts are not builder-actionable (frozen
evidence, `gates/`-only), and explicitly handed item 2 — "replace `olmo3-instruct:7b` as the L1.3 LIVE reason
model" — to this lane, since the binding lives entirely inside `gates/L1.3` (forbidden to the builder). `24CONF-P6`
(LOW) was also scoped this session with a similar two-hand hand-off, but LOW is outranked by this HIGH per the
priority-governor rule — untouched this round, still available next.

## 1. What changed — `gates/L1.3` frozen-gate edit, reason recorded

Swapped the LIVE reason-model fixture from `olmo3-instruct:7b` to `gpt-oss:20b` everywhere this unit provisions
or asserts it: `g13_live_serving_test.go` (preflight's `ollama list`/derive-loadout checks, G1.3a's
`producer.model` oracle, the swap-attack's initial `ollama cp`), `g13e_engine_effect_test.go` (G1.3e's swap
source), `g13k_serve_probe_failclosed_test.go` (G1.3k's swap source + control comment), `g13m_...test.go`
(the per-observation `producer.model` oracle and its failure message), `helpers_test.go` (a comment), and
`CONTRACT.md` (the gates table, the engine section, a new change-log row).

**Deliberately NOT changed:** `g13j_boot_seam_loadout_test.go`'s `runSelfProvisionedDefault` constant and its
mutant `g13j-force-self-provision.sh`. Both observe `scripts/run.sh`'s own hardcoded self-provisioned default
(`scripts/run.sh:31`, still `olmo3-instruct:7b`) — a fact about run.sh's current behaviour, not about which
model this unit's other gates require as the served artefact. Re-pointing run.sh's own default is separate,
genuine builder work (`scripts/run.sh` is product code, not `gates/`) and is not part of item 2 as the finding
names it. `cmd/scd/generator_challenger_test.go:13`'s `olmo3-instruct:7b` fixture is likewise NOT touched — it
is a `//go:build !gate` unit test in `cmd/scd`, outside `gates/`, and the model name there is an arbitrary
placeholder for "whatever the incumbent reason entry is" (the test never asserts anything Olmo-specific);
builder's to change if it wants to, not urgent.

The `[MEASURED]` MLX-unsupported claim in `CONTRACT.md`'s engine section was specific to `olmo3-instruct`'s
architecture and is NOT re-asserted for `gpt-oss` (I have not measured MLX support for `GptOssForCausalLM`) —
kept as historical grounds only, with the current anchor's engine sourced instead from the resident
`provisioning/loadout.json`'s own `engine: "gguf"` field and `ollama show gpt-oss:20b` (architecture `gptoss`,
resident, verified this round).

## 2. Verification

```
CGO_ENABLED=1 go build ./...                                         → clean
CGO_ENABLED=1 go vet -tags 'gate livegate' ./gates/L1.3/...           → clean
sh scripts/citations.sh --check                                       → violations=0
sh scripts/lineage.sh --check                                         → violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
just tripwire                                                          → deterministic subset (separately confirmed)
```

Also ran the LIVE gates themselves (this box has `gpt-oss:20b` resident, so this was measurable, not just
compile-checked):

```
go test -tags 'gate livegate' -run TestG13a -v   → ran twice: 2/2 class="ungrounded" (fails at the CLASS
                                                     assertion, BEFORE reaching the producer.model line —
                                                     confirms kind="answer" and boot both fired correctly)
go test -tags 'gate livegate' -run TestG13m -v   → 3 cycles × 3 asks, ALL 9 kind="answer" + producer.model
                                                     genuinely "gpt-oss:20b" (both controls fired clean),
                                                     but 9/9 class="ungrounded" — uniform across every cycle
```

## 3. What this run exposed — `D-11`, filed to `ops/conductor/DECISIONS-PENDING.md`

The producer-identity fix is mechanically correct and necessary on its own (a gate that checks for a model
name the served model can never match observes nothing) — but running it live for the first time revealed
that `gpt-oss:20b`, **already the T1 reason model `provisioning/loadout.json` ships today**, independent of
this round's edit, fails the ANSWER verb's grounding property **9/9** against a fixture corpus that contains
the answer verbatim. `provisioning/loadout.json` had already migrated off `olmo3-instruct:7b` before this
session; `gates/L1.3`'s `producer.model` assertion had not, so every livegate run since that migration was
failing FIRST on model-identity mismatch and never reaching the grounding assertion — the real state was
masked. Recorded in full in `CONTRACT.md`'s 2026-09-20 change-log rows and filed as `D-11` with three options
and a recommendation (diagnose live as urgent prover work; do not treat this as a reason to swap models
again, since nothing points at the swap itself as cause). I did not diagnose the cause — that is prover/builder
work and `docs/03` forbids me reading the implementation to guess at it.

**This is the most important thing this round produced.** The mechanical gate-maintenance task is minor; the
measurement it enabled is not.

## 4. The builder's TODOs — what they were right about

`TODO-24LINEAGE-P5-builder.md` correctly traced that the LIVE reason-model binding lives entirely inside
`gates/L1.3`, correctly declined to touch it, and correctly separated it from the two genuinely
not-builder-actionable items (frozen `ops/*-evidence/`, parked D-4). `TODO-24CONF-P6-builder.md` correctly
traced a two-hand fix (ledger edit + code deletion must land in one commit to avoid a tripwire-red window) and
correctly declined to stage half of it — right call, not worked this round (LOW, outranked).

## 5. My own errors, named

None caught this round beyond the usual: I initially drafted the CONTRACT.md change-log row before running
the live gates and wrote "not re-run live this round" — corrected before committing once I actually ran them,
rather than leaving a stale claim in a frozen gate's own history (the exact class of error `r167` §5 records).

## 6. Not touched this round

- `24LINEAGE-P5` items 1 (P21 voter roster — frozen `ops/*-evidence/`) and the `scripts/run.sh`/
  `cmd/scd/generator_challenger_test.go` half of item 2 — builder lane, named above.
- `24CONF-P6` (LOW) — scoped by the builder, outranked by this HIGH this round.
- `D-11` itself — filed, not ruled; proposer never equals decider.
