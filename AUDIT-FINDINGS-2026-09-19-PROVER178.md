# PROVER PASS 178 — 2026-09-19 — full-lineage census (`scripts/lineage.sh`) and the roster it cannot see

HEAD at pass: `ade3d0043` (436 commits since pass 177's `573b9210b`, 2026-08-16). Two findings filed:
`24LINEAGE-P1` (OPERATOR QUESTION — §4b + property-vs-proxy) and `24LINEAGE-P2` (REVIEWER lane, latent reach
gaps in the census). Detail below; the `OPEN-FINDINGS.md` rows carry the routing.

**Method note, stated first because it bounds every claim.** This pass could NOT copy the tree to `/tmp`
(sandbox: `cp`, `git clone`, `mkdir`, and `Write` outside the working directory all refused in this
non-interactive session). So no mutant was applied to any tree. Every probe below is either (a) the census's
OWN predicate (its `DENY` regex, its `find` prune expression) executed read-only over the LIVE tree or over
a candidate-name list — RUN, but of the predicate, not of an end-to-end fixture root; or (b) a read of
public model documentation via web search — READ, from secondary sources (see caveat in P1). Nothing in the
live tree was modified except the appended finding rows, this file, and the log entry.

---

## 24LINEAGE-P1 — the rule is about *teachers*; the census and the roster check *names*

**Where.** `scripts/lineage.sh:5-11` (the stated PROPERTY: "excluded lineage — Chinese-origin backbone OR
distillation teacher, anywhere in the ancestry — is never BOUND") vs `:42` (the mechanism: a 14-pattern
name denylist). Roster surfaces where the gap is live: `docs/01-ARCHITECTURE.md` §2.2 `reason` (T1 anchor) =
"Olmo 3 / Olmo 3-Instruct"; `cmd/scd/generator_challenger_test.go:13` and `gates/L1.3/*` bind
`olmo3-instruct:7b`; `ops/24RETR-P20-evidence/judge-probe/REVIEWER-ADDENDUM-2-provenance.md` (2) rosters
"the olmo family" as the P21 conservative voter; `ops/conductor/DECISIONS-PENDING.md` D-4 builds its
recommended path (option 1) on `gpt-oss:20b AND olmo3-think:32b`.

**Property claimed.** `docs/00` §3 (2026-09-19): no Chinese-origin model "anywhere in the lineage — backbone
OR distillation teacher — of any rostered model … or any teacher/voter/labelling role."

**Effect measured.**
- `sh scripts/lineage.sh --check` → `files=355 json-bindings=4 violations=0`.
- `sh scripts/lineage.sh --check --live` → same, `violations=0`, with `olmo3-instruct:7b`, `olmo3-think:32b`
  (and its alias `olmo-3:32b-think`) resident in `ollama list` (measured this pass). The census returns clean
  over exactly the weights whose published post-training lineage names Chinese-origin teachers.
- Public Olmo 3 documentation, via web search this pass (Ai2 blog, Interconnects, Cameron Wolfe's write-up,
  the Olmo 3 report summarised on alphaXiv/Medium — **secondary sources; the primary, arXiv 2512.13961, was
  not fetched because `WebFetch` was denied in this session**): (i) Dolci-Think-SFT — incomplete reasoning
  traces are completed with **QwQ-32B**, and traces/completions are also generated with **DeepSeek-R1**;
  (ii) Delta-Learning DPO — chosen responses from **Qwen3-32B**, rejected from **Qwen3-0.6B** (the Instruct
  DPO recipe, and the Think DPO stage). Those are distillation-teacher relationships in the post-training
  lineage of Olmo 3 — the exact category the rule names.
- The project already applies the rule at TEACHER depth when it looks: `ingestion/export_reranker_onnx.py:5-12`
  drops mxbai-rerank-v2 ("Qwen-backboned") and BGE/Ettin rerankers ("used Qwen-teacher distillation") and picks a
  ModernBERT fine-tune with "no teacher at all, so there is no lineage question." The Olmo family was cleared
  in `REVIEWER-ADDENDUM-2-provenance.md` by the family NAME ("the olmo family"), not by reading its teachers.
  Same rule, two different depths of check.
- Timing (file mtimes, this box): rule committed `f09b284db` 2026-09-19 13:07; `spotcheck-results-olmo3-think-32b.jsonl`
  written 2026-09-19 17:04 and `judge-results-olmo3-think-32b.jsonl` 18:35 — olmo3-think:32b ran in a
  voter/judge role after the rule landed, under the roster the provenance correction set on 2026-09-18.
- Not run: whether `gpt-oss:20b` (OpenAI; the champion loadout entry and P21's other voter) has any
  excluded teacher. Nothing public suggests it; unverified, not cleared.

**Why the gate/census missed it.** The census cannot answer this by construction: lineage is a property of
training data, and the only thing a text census can see is what a file NAMES. Its header says so ("THE FAMILY
LIST IS THE CONTROL"), but the rule is stated as the property, and every consumer (`just tripwire`, the post-
commit hook, the adjudicator reading "violations=0") reads the green as the property holding. `docs/06` §0:
the observation (a name) is a proxy for the effect (ancestry).

**Reachability / blast radius.**
- Live now: the P21 campaign's labelling roster (D-4 option 1; Phase 2 would spend 16–43 days of voter calls
  with olmo3-think:32b in the ensemble); 2 resident weights; the L1.3 LIVE gates and one non-gate test bind
  `olmo3-instruct:7b` as the reason model.
- Docs conflict, for whoever owns it: `docs/01` §2.2 (frozen, operator-pen) still rosters Olmo 3 as the T1
  anchor — and, pre-rule, `code` = Qwen3-Coder-30B-A3B, `embed` alt Qwen3-Embedding — while `docs/00` (which
  outranks it) now excludes the latter outright. `lineage.sh` never walks `*.md`, so this is invisible to it.
- The champion loadout today (`ops/loadout-champion-merged.json`) binds only `gpt-oss:20b` — so the shipped
  trust path is not affected by THIS finding; the voter/labelling roles and the docs/01 roster are.

**Shape of the fix — a QUESTION for Dave, not a lane.** (a) Does "distillation teacher" reach post-training
data teachers (SFT traces, DPO chosen/rejected generators), or only weight-level distillation/backbones? The
reranker precedent reads it broadly; the Olmo roster reads it narrowly. Either answer is a §3 interpretation
— reserved set. (b) If broad: the P21 roster, the two resident weights, the L1.3/gate reason-model fixtures,
and docs/01's T1 anchor all need a disposition, and the MBOM needs a per-model teacher-lineage column
populated from the model's own data card (the P21 Phase-2 manifest rule already asks for teacher digests —
extend it to the voters' own ancestry). (c) If narrow: say so in `docs/00` §6 so the census header's "anywhere
in the ancestry" stops over-claiming. This pass does not rule.

---

## 24LINEAGE-P2 — the census's name-list and walk have reach gaps (latent; none live today)

**Where.** `scripts/lineage.sh:42` (`DENY`), `:89-93` (the `find` prune and the walked extensions).

**Property claimed.** `:27-31`: "deliberately FAMILY-level, not tag-level"; `:7-11`: an excluded model is
never BOUND in a loadout, provisioning/export name, or tooling default.

**Effect measured (RUN of the census's own predicates).**
1. **Family members by other spellings pass the regex.** `DENY` applied to 43 candidate names: 14 caught, 29
   not. Of the 29, clean-lineage names (olmo3-*, gpt-oss, smollm3, phi4-reasoning, granite3.3) are correct
   passes; the ones that are Chinese-origin or built on Chinese-origin backbones/teachers and pass:
   `QwQ-32B`, `qwq:32b` (Qwen's own reasoning line — same family, different token), `glm:4`,
   `moonshotai/Moonlight-16B`, `yi1.5:9b`, `internvl3`, `OpenGVLab/InternVL`, `stepfun-ai/step3`,
   `MiniMax-M2`, `doubao-seed`, `Seed-OSS-36B`, `ling-mini`, `inclusionAI/Ring`, `dots.llm1`; and the
   separator variants `bge_m3`, `bge:large`, `gte_base` (the pattern requires a hyphen: `bge-`, `gte-`).
   Also passes, by name only and known from public model cards (unverified on this box): `OpenThinker-7B`,
   `DeepCoder-14B` (R1-distilled Qwen2.5/DeepSeek-Qwen bases), `Hermes-4-14B` (Qwen3 base), `Sky-T1-32B`
   (QwQ-generated data on Qwen2.5). `mxbai-rerank-v2` also passes — its exclusion lives only in a comment.
2. **The prune is name-keyed at any depth.** `-name gates -o -name archive -o -name build -o -name vendor
   -o -path '*-evidence'` prunes those names ANYWHERE under the root, not only at top level / under `ops/`.
   Measured over the live tree: today the only pruned dirs besides `gates/` and `ops/*-evidence/` are
   top-level `archive/`, `.wip-parked/`, `build/`, `vendor/` — none nested, so nothing is exempt by accident
   TODAY. It is the same shape the reviewer just tightened in A05 (r153/r154: `HasPrefix` → exact segments;
   D-3 binding 1 "exact segment match") — one tripwire over. A `services/x-evidence/…` or `cmd/x/gates/…`
   tree would be invisible to the census. (READ from the `find` expression + the enumeration; no fixture
   was created — see method note.)
3. **The walked extensions are `*.json *.sh *.py *.go`.** Not walked: `*.swift` (9 files — the app bundle),
   `justfile` (1), `*.yaml/.yml/.toml` (1 each), `*.plist` (3), `*.txt` (43), `*.jsonl` (11). Measured: a
   scan of those types outside `gates/` and `*-evidence/` finds **0** files naming an excluded family today. So
   the gap is real and unexercised. In the walked JSON, only `"ollama_tag"`/`"model"` keys are read; a
   loadout schema key the census does not know (e.g. an HF repo/`source` key) is invisible.
4. **The exempt zone is being used for NEW tooling.** `lineage.sh:23-25`: the evidence zone is "read-only
   history, never licence for new runs — new tooling lands outside it and is judged." Measured:
   `ops/24RETR-P20-evidence/judge-probe/` gained `judge_probe2_chat.py`, `judge_probe3.py`,
   `judge_probe3_chat.py` and six result/log files dated 2026-09-18/19, and `ops/24RETR-P21-evidence/` is a
   new directory with `run_spotcheck.py`, `build_spotcheck_sample.py` — harnesses, not frozen results,
   in the zone the header says new tooling must not use. None binds an excluded model today (the qwen3-14b
   few-shot probe finished 23:37 on 09-18, ~2h after the provenance correction, and the correction itself
   permitted the in-flight run to complete as diagnostic-only — **cleared**, not a violation).
   (`guard-paths` freezing `ops/*-evidence/` for every conductor lane is why the builder put them there
   or could not commit them — D-4's side note; the exemption just means the census never reads them.)

**Why the gate missed it.** There is no gate for `lineage.sh`'s reach beyond its own anti-vacuity floors
(`ntaglines ≥ 1`, `nfiles ≥ 25`). Those floors prove the walk reached the loadout; they do not prove it
reached every place a model name can be bound, and they cannot see a spelling the list lacks.

**Shape of the fix (properties for the reviewer to gate, not code).** (1) A family is caught under every
spelling the family uses in the wild — the reviewer authors the fixture set from the family's own published
names, not from this list, so the gate is not shaped to this probe. (2) The census's exemptions are exact
path shapes (`gates/` at the root; `ops/<x>-evidence/`), with a mutant per looseness, as A05 got. (3) The
walked set covers every file type that can bind a model in this repo (Swift, justfile, plist, yaml/toml),
or the census prints the un-walked types in its summary the way it prints its exemptions. (4) New harnesses
for lineage-relevant runs do not live in an exempt zone — or the exemption is narrowed to result files.

---

## Cleared this pass (recorded so the next prover does not re-run them blind)

- **Deterministic tripwire block** (`just tripwire`, full): GREEN — every line printed its own observed
  count; seal fails-closed, append-only record, traversal confinement, provenance-launder mutants all held.
- **`sandbox-denies-network`** LIVE (`go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/`): PASS 0.11s.
- **`provenance-never-launders` (tier)** LIVE (`… -run TestG13e ./gates/L1.3/`): PASS 2.21s. Sixteenth
  consecutive pass both hold (177 was the fifteenth, 2026-08-16; the 436-commit gap is not itself a pass).
- **Baseline `lineage.sh --check` / `--check --live`:** violations=0 both; `files=355`, `json-bindings=4`.
- **Loadout roster bound today:** one `ollama_tag` (`gpt-oss:20b`, OpenAI, Apache-2.0) in `ops/loadout-champion-merged.json`; entail = DeBERTa NLI; rerank = ModernBERT BCE fine-tune, whose own header documents "no teacher at all".
- **Post-rule qwen run:** the qwen3-14b few-shot k=3 probe (log final write 2026-09-18 23:37) post-dates the
  provenance correction (21:17) but was expressly allowed to finish for the diagnostic record; no
  qwen weights are resident now (`ollama list`); no new qwen run after the rule commit found by mtime.
- **Non-walked types, live exposure:** 0 hits for an excluded family in `*.swift`, `justfile`, `*.plist`,
  `*.yaml/.yml/.toml`, `*.txt`, `*.jsonl` outside the two exempt zones.

## §4b intent check

Re-read `docs/00-PRODUCT.md` from the file first, in full (129 lines) — my working summary (air-gapped
appliance; three verbs; provenance never launders; refusal is a system property; full-lineage rule 2026-09-19;
delegation row) matched the file; no drift to record against myself. P21 (teacher-distilled verifier +
narrowed `numericGuard`) reaches `docs/00` directly: the 2026-08-13 row (support veto must be meaning-aware)
and the 2026-08-27 row (refusal a system property; trust path deterministic — the distilled student is a
frozen classifier at run time, the LLM voters are offline labellers, which is why their LINEAGE is the
live question and their determinism is not). No scaffolding-only justification to flag. The one §4b
question this pass raised is `24LINEAGE-P1`, above.

## Probe classes run this pass

(1) property-vs-proxy: the census's stated property (ancestry) against its mechanism (a name list), measured
by `--check --live` over resident olmo weights; (2) census-predicate execution: `DENY` regex over a 43-name
candidate list, family-by-family; (3) exemption-shape enumeration: the `find` prune predicates run over the
live tree (the A05-tightening shape, one tripwire over); (4) un-walked-type sweep: a content scan of every
file type the census does not open; (5) roster trace: `ollama_tag` bindings, docs/01 §2.2 roster, P21 voter
roster, reranker export header — teacher-depth vs name-depth consistency; (6) mtime timeline of evidence-zone
files against the rule's commit; (7) full deterministic tripwire block + both LIVE tripwires; (8) §4b re-read
of `docs/00` from file.

**NOT RUN (gap visible):** any end-to-end fixture root for `lineage.sh` (no `/tmp` write in this session —
the reviewer should build one: a `services/x-evidence/` binding, a `qwq:32b` loadout entry, a `.swift`
binding, each expected RED); primary-source verification of the Olmo 3 teacher claims (WebFetch denied —
arXiv 2512.13961 / Ai2 model card should be sighted by whoever answers P1); `gpt-oss:20b` teacher lineage;
`just gates` tree-wide; `just mutants`/`--apply-all` (carried, `24GATE-P1`/`P2`); injection probe against the
grounding veto (carried); `cmd/scd-entail` malformed-input crash surface (carried since 172).
