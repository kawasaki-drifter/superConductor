# Prepared: docs/01-ARCHITECTURE.md §2.2a T1-anchor row + §5.2 change-log, for `24LINEAGE-P5` item 3

`docs/01-ARCHITECTURE.md` is mechanically denied to every conductor role (`docs/00` §6 / ADDENDUM §2) — this
stages the diff for the operator to apply; it does not touch the live file. Grounds: `docs/00` §6's
2026-09-20 full-lineage ruling (BROAD, D-5) excludes the Olmo family — Olmo 3's post-training is distilled
from QwQ-32B/DeepSeek-R1 (Think-SFT traces) and Qwen3-32B (DPO chosen responses), sighted at arXiv
2512.13961 + Ai2 sources — so `docs/01`'s §2.2a table naming "Olmo 3 / Olmo 3-Instruct" as the **T1 anchor**
is now stale: it still points at a rostered-excluded model as the architecture's own auditability anchor.

**Deliberately does NOT propose a replacement model.** T1 is defined (`docs/01` §2.1) as "open weights, open
data lineage, permissive licence" — Olmo held that slot because it was, per the existing §5.2 changelog's own
words, "the only fully-open-*data* model" on the roster; that is a **stronger** bar than lineage-clean
alone (Gemma 4, sighted clean per D-1, publishes weights and a permissive licence but not its training
data, so it does not clear the T1 bar on the same grounds Olmo did — asserting it as a T1 replacement here
would repeat the exact category error `24LINEAGE-P1`/`24LINEAGE-P5` were filed to name: solving a lineage
question with a name substitution rather than checking the property the name was standing in for). Picking
the next T1 anchor is a model-portfolio decision, reserved to whoever holds `docs/01` — recorded as a gap
here, not resolved.

## Row change, §2.2a table (line 68)

Replace:

```
| **`reason`** (T1 anchor) | **Olmo 3 / Olmo 3-Instruct** | **T1** | The auditability anchor — open weights *and* open data lineage. **[MEASURED] Serve as GGUF: the MLX engine does not support `Olmo3ForCausalLM`. Bind to Instruct, never Think.** The 7B measured **100% faithful, 0 fabrications over 6 reports, ~60 tok/s**; the 32B's GGUF conversion is a **deterministic converter defect**, so the 7B is the operative model and the 32B is a quality upgrade, never a correctness prerequisite. |
```

With:

```
| **`reason`** (T1 anchor) | **VACANT — Olmo 3 / Olmo 3-Instruct EXCLUDED** | **T1** | **[EXCLUDED 2026-09-20]** Full-lineage rule ruled BROAD (`docs/00` §6, D-5): Olmo 3's post-training is distilled from QwQ-32B/DeepSeek-R1 (Think-SFT) and Qwen3-32B (DPO) — excluded teacher lineage, sighted arXiv 2512.13961 + Ai2 sources (`24LINEAGE-P5`, `OPEN-FINDINGS.md`). The prior measurement (7B: 100% faithful, 0 fabrications/6 reports, ~60 tok/s; 32B GGUF converter defect) stands as a historical record of the EXCLUDED model, not a live recommendation. **No replacement is proposed here** — T1 requires open data lineage as well as open weights, a bar the next-best lineage-clean candidate (Gemma 4, D-1) does not clear on published-data grounds; selecting a new T1 anchor is an open model-portfolio decision. |
```

## §5.2 change-log row (append, do not edit the 2026-07-20 row's text)

```
| 2026-09-20 | **Olmo 3 / Olmo 3-Instruct EXCLUDED as the `reason` T1 anchor; slot VACANT.** | Full-lineage rule (`docs/00` §3, ruled BROAD by D-5, `docs/00` §6 2026-09-20) excludes any rostered model with an excluded distillation teacher anywhere in its lineage. Olmo 3's post-training teachers (QwQ-32B, DeepSeek-R1, Qwen3-32B) are excluded families — sighted arXiv 2512.13961 + Ai2 sources, `24LINEAGE-P5`. The 2026-07-20 row above ("Olmo 3 remains the T1 anchor") is superseded by this ruling, not retroactively false: the exclusion is dated to the 2026-09-19 rule, not to when Olmo was chosen. No replacement selected — Gemma 4 (D-1, lineage-clean) does not meet T1's open-data bar, only open-weights/open-licence; the T1 anchor slot is open pending a model-portfolio decision. Delegated (D-5), not operator-reviewed; reopens at operator word. |
```
