# REVIEWER ADDENDUM 2 (mid-Phase-1) — PROVENANCE CORRECTION: qwen is excluded from any teacher/voter role. This supersedes Addendum 1's option framing and the kick-off prompt's silence on lineage.

The project's ruled model-provenance invariant (superConductor brief; MBOM is a deliverable): **full-lineage
— no Chinese-origin model anywhere in a trust-path model's lineage. Qwen was dropped from this project
under that ruling.** The P21 verifier is a trust-path model; teacher labels enter its lineage. Therefore:

1. **qwen3:14b is EXCLUDED from every labelling, teacher, and voter role in Phase 2 onward.** Its probe
   results (71% cliff recovery, 20% false-accept; the agreement-join in Addendum 1) remain valid as
   DIAGNOSTIC evidence — a capability existence proof that the cliff yields to LLM-class judgment —
   and nothing more. The in-flight few-shot qwen k=3 run may complete for the diagnostic record, but its
   outcome cannot select the teacher. Likewise qwen3.5:35b-a3b (also Qwen lineage) is out.
2. **The candidate roster for the fast liberal voter is therefore: `gpt-oss:20b` and `olmo3-instruct:7b`**
   (resident); the conservative voter remains the olmo family (olmo3-think:32b measured at 0.8%
   false-accept). Run both candidates through judge_probe2.py on the same 472 tasks; the selection tests
   are unchanged (low control false-accept; how many of the 24 known wrong-value acceptances the
   candidate vetoes when paired) — with the qwen column read as diagnostic reference only.
3. **Decorrelation caveat on gpt-oss:20b:** it is the champion GENERATOR. A teacher sharing the
   generator's lineage weakens the verifier-fails-differently argument (the AlignScore bake-off lesson:
   component accuracy does not predict system behaviour). If gpt-oss becomes the liberal voter, the
   conservative voter MUST be olmo-family, and the bake-off's safety axis carries the burden of proof.
4. **P21 inherits the banked fine-tune assets:** the fine-tune-verifier ledger queued as the richest in
   the campaign backlog (12 execution-attributed FalseRefused specimens banked during Phase A) and the
   preserved AlignScore paired-run calibration data are Phase 2/4 inputs — do not rebuild what the
   project already banked.
5. **Every Phase 2 artefact records lineage in the data manifest** (teacher model digests, voter
   configuration, perturbation recipes) — this feeds the MBOM deliverable, not just the loadout.

Reviewer's note for the record: the qwen-as-teacher-base direction in Addendum 1 and the chat lane was
the REVIEWER'S error — the provenance ruling predates this campaign and was checked too late. The
builder's Phase 1 comparison table should be judged against the roster in (2).

— reviewer (chat lane), 2026-09-18.
