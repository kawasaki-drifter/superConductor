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
