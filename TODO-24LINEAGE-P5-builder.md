# TODO — `24LINEAGE-P5` (deroster Olmo) — builder lane, delegated

*Memory for this arm. Read fresh; assume nothing carried over.*

## Round 1 (item 4: MBOM teacher-lineage column) — builder, delegated, 2026-09-20

**Starting state:** `REVIEW-r166`/`REVIEW-r167` both confirm items (1)/(2)/(4) of `24LINEAGE-P5` are
builder/operator work, untouched. `ops/conductor/MBOM-ATTESTATION.md` (created at r166, D-10's mechanism)
already carries "Teacher-lineage:" prose inline in each `ATTESTED:` row, but r166's own accounting still
lists item 4 as outstanding — so the finding wants a genuine structured, queryable per-model column, not
prose embedded in a row.

**Scoped all three remaining items before touching anything:**

- **Item 4 (MBOM column) — builder-actionable, did this round.**
- **Item 2 (replace `olmo3-instruct:7b` as the L1.3 LIVE reason model + `cmd/scd/generator_challenger_test.go`)
  — NOT builder-actionable.** Traced every live reference: the actual "L1.3 LIVE reason model" binding is
  baked into `gates/L1.3/g13_live_serving_test.go`, `g13e_engine_effect_test.go`,
  `g13j_boot_seam_loadout_test.go`, `g13k_serve_probe_failclosed_test.go`, and `gates/L1.3/CONTRACT.md`
  itself (the manifest digest fixture, the `ollama cp` swap-attack comment, G1.3a/d/j's named subject) —
  entirely inside `gates/`, forbidden to this lane in its entirety (`CLAUDE.md`, `docs/03`). The shipped
  production config (`provisioning/loadout.json`, `ops/loadout-champion-merged.json`) already rosters
  `gpt-oss:20b`, not Olmo — nothing to change there. `cmd/scd/generator_challenger_test.go:13`'s
  `Name: "olmo3-instruct:7b"` fixture is builder-writable in isolation, but changing it alone while the
  gate files that actually drive the LIVE hardware test still name Olmo would just create a second,
  inconsistent source of truth — the reviewer needs to move both together. Recommend the reviewer pick the
  replacement model (T1/reason-capable, lineage-clean — `gpt-oss:20b` is already the rostered T1 reason
  model per the champion loadout, so the LIVE gate's fixture should likely just follow the production
  roster it exists to verify) and land the `gates/L1.3` + `generator_challenger_test.go` changes together.
- **Item 1 (remove `olmo3-think:32b` from the P21 voter roster) — NOT builder-actionable.** The only place
  `olmo3-think:32b` is actually "rostered" outside `gates/` fixtures is inside `ops/24RETR-P21-evidence/`
  and `ops/24RETR-P20-evidence/` — both FROZEN (`guard-paths.sh` freezes every `ops/*-evidence/` zone for
  every conductor lane, confirmed in `scripts/lineage.sh`'s own exemption banner and D-4's own text: "no
  lane can commit them"). There is no live, mutable roster config to edit — D-4 (parked, unratified) is
  explicit that "parking authorises nothing — Phase 2 has no kick-off and does not start; no ensemble
  containing an Olmo voter is committed to a multi-week run before D-5 lands." D-5 has since ruled (broad,
  Olmo excluded), but D-4 itself (the reframe ratification + throughput question) is still parked to the
  operator, unruled. Nothing for this lane to remove until D-4 lands and a fresh Phase 2 roster is
  actually built.

**Built (item 4):** added a "## Teacher-lineage index" table to `ops/conductor/MBOM-ATTESTATION.md` —
columns `model | origin | licence | teacher-lineage | sighted | status` — covering both attested rows
(`gpt-oss:20b`, `gemma4:26b`) and, deliberately, the EXCLUDED `olmo3-instruct:7b`/`olmo3-think:32b` pair
(sighted teacher-lineage: QwQ-32B + DeepSeek-R1 for Think-SFT, Qwen3-32B/0.6B for DPO, arXiv 2604.16027
§3.1) so the reason for its continued absence from the `ATTESTED:` rows is auditable in the same table,
not just asserted in prose elsewhere. **Deliberately does not touch any `ATTESTED: <name>` marker line** —
`scripts/lineage.sh`'s census parses only those lines (line-anchored, `^ATTESTED:[[:space:]]`, name to
first whitespace); the new table lives in its own section, after them, and changes nothing the census
reads.

**Verified:**
```
sh scripts/lineage.sh --check                                       → violations=0, un-attested=0 (unchanged)
sh scripts/citations.sh --check                                     → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/lineage-census/... → ok, 19/19
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
CGO_ENABLED=1 go build ./...                                        → clean
just tripwire                                                        → deterministic subset GREEN
```

**No HOLES filed this round** — item 4 is complete as scoped; items 1/2's blockers are structural
(gates/-only edit surface, frozen evidence, D-4 parked) and are named above rather than worked around.

**Files touched:** `ops/conductor/MBOM-ATTESTATION.md` only. `gates/` untouched. No product code.

## Round 2 (item 2's builder half: run.sh + generator_challenger_test.go) — builder, delegated, 2026-09-20

**Starting state:** `REVIEW-r170` landed the `gates/L1.3` half of item 2 (LIVE reason-model anchor
`olmo3-instruct:7b` -> `gpt-oss:20b`) and explicitly named the remainder as "separate, genuine builder
work (`scripts/run.sh` is product code, not `gates/`)": (a) `scripts/run.sh:31`'s hardcoded
self-provisioned default, (b) `cmd/scd/generator_challenger_test.go:13`'s fixture (non-urgent, "builder's
to change if it wants to").

**Checked before touching anything:** `provisioning/loadout.json` and `ops/loadout-champion-merged.json`
both already roster `gpt-oss:20b` as the T1 reason model — `run.sh`'s hardcoded default was the one place
in product code still naming the derostered model, and only takes effect when the caller sets no
`SC_LOADOUT` (self-provision path).

**Built:**
- `scripts/run.sh:31` — `model="olmo3-instruct:7b"` -> `model="gpt-oss:20b"`. Verified `run.sh:167`'s
  `olmo3` mention is prose (fix-history comment about a past regression), not a fixture — left alone.
- `cmd/scd/generator_challenger_test.go:13` — `baseManifest()`'s reason entry `Name` field
  `"olmo3-instruct:7b"` -> `"gpt-oss:20b"`. Read `TestApplyGeneratorChallenger_BothSet_ReplacesReasonEntry`
  first: the swap is keyed on `Capability == router.Reason`, not on name equality/inequality with the
  challenger's own tag (also `"gpt-oss:20b"` in that test, digest `"deadbeefdeadbeef"` vs the base's
  `"aaaa"` — distinguishable by digest) — confirmed the rename does not collide with any assertion.

**HOLE — flagging for the reviewer, not fixing (gates/ is out of scope for this lane):**
`gates/L1.3/g13j_boot_seam_loadout_test.go:49`'s `const runSelfProvisionedDefault = "olmo3-instruct:7b"`
is now a stale fact about `run.sh`'s behaviour (its own doc comment, and `CONTRACT.md`'s 2026-09-20 row,
both said this rename was owed and deliberately deferred). Traced the actual effect on the gate before
flagging it, since `//go:build livegate` means it never runs under `just gates`/`just tripwire` so this
round's own checks can't surface a break: `TestG13j_JustRunHonorsCallerLoadout` has TWO checks — (1)
`resp.Producer.Model == runSelfProvisionedDefault` (the specific "boot seam discarded the caller loadout"
message) and (2) `resp.Producer.Model != sentinelTag` (the general failure). With the constant stale, (1)
can never fire again (run.sh will never serve `"olmo3-instruct:7b"`), but (2) still fires correctly on the
identical real regression (served model would be `"gpt-oss:20b"`, still `!= sentinelTag`) — so the gate's
PASS/FAIL correctness is intact, only its failure message's specificity degrades. Separately,
`sentinelLoadout()` (line 107) does `ollama cp runSelfProvisionedDefault sentinelTag` — with the constant
stale this copies `olmo3-instruct:7b` weights (derostered lineage) to manufacture the sentinel identity,
inside a livegate fixture; `gates/L1.3/mutants/g13j-force-self-provision.sh` was checked too and does not
depend on the model name (anchors on the `if [ -n "${SC_LOADOUT:-}" ]` branch text), so it is unaffected.
Recommend the reviewer re-point the constant to `"gpt-oss:20b"` in the same pass that next touches
`gates/L1.3` — named here rather than routed around.

**Verified:**
```
CGO_ENABLED=1 go build ./...                                              → clean
CGO_ENABLED=1 go test ./cmd/scd/ -run TestApplyGeneratorChallenger -v     → 5/5 PASS
sh scripts/citations.sh --check                                          → violations=0
sh scripts/lineage.sh --check                                            → violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/       → ok
just tripwire                                                             → deterministic subset GREEN
```

**Files touched:** `scripts/run.sh`, `cmd/scd/generator_challenger_test.go`. `gates/` untouched.
