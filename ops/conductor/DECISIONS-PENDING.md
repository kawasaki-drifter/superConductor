# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-11 — gpt-oss:20b (the shipped T1 reason model) measured 9/9 ANSWER-verb grounding failures live — halt/rollback, or diagnose in place?

**Context:** while doing reviewer-lane cleanup on `gates/L1.3` (correcting its `producer.model` fixture assertion
from the derostered `olmo3-instruct:7b` to `gpt-oss:20b`, per `24LINEAGE-P5` item 2 / D-5), the corrected gate
was re-run live for the first time against the model `provisioning/loadout.json` already ships as the T1
reason anchor. `TestG13a` alone: 2/2 `class="ungrounded"`. `TestG13m` (3 independent fresh-ingest-and-boot
cycles × 3 asks each): **9/9 UNGROUNDED**, uniform across every cycle — against a corpus that contains the
answer verbatim (`coolant-spec.txt`: "nominal pressure of 47.3 bar"), on a plain, unambiguous question. The
stack, boot, and model-identity controls all fired clean (`kind="answer"`, `producer.model` genuinely
`gpt-oss:20b`, corpus genuinely ingested) — this is not a masked-oracle or boot failure, it is the ANSWER
verb's core grounding property (`docs/00` §2) apparently failing on demand. Full detail: `gates/L1.3/CONTRACT.md`
change log, 2026-09-20 (two rows), and `REVIEW-r170-lineage-L1.3-anchor-swap.md`.

**Why this was never seen before:** `provisioning/loadout.json` already migrated to `gpt-oss:20b` as champion
before this round (unrelated to `24LINEAGE-P5`), but `gates/L1.3`'s own `producer.model` assertion still
checked for the substring `"olmo3"` — so every L1.3 livegate run since that migration would have failed FIRST
on model-identity, before ever reaching the grounding assertion, masking whatever the grounding property was
actually doing. Correcting the fixture (mechanically necessary regardless of this finding — a gate that
can't identify the model it served observes nothing) is what exposed this.

**Not diagnosed here.** Measuring the cause (a `waitStatus` ingest/index race specific to a fresh box state,
a prompt-template/parsing mismatch against `gpt-oss`'s output shape the attribution turn does not expect, a
genuinely broken retrieval path, or something else) is prover/builder work, not reviewer's, and I have not
guessed at one. The one fact the gate's own discriminator gives: uniform ACROSS cycles (not mixed within a
cycle) points away from the per-ask sampling cause the 2026-08-01 finding measured (`guard.Spotlight`'s
per-call fence token) and toward something per-boot or per-provisioning — the opposite shape.

**Options:**
1. **Leave `gpt-oss:20b` serving as-is; route this to the prover as urgent (HIGH-or-above) work to diagnose
   before anything else.** Cheapest, but the shipped default configuration is answering every grounded
   question dishonestly-safe (refusing to cite rather than fabricating, per the FAIL-SAFE design) in the
   meantime — better than fabrication, but the product's core claim ("answers are grounded or say so") is
   currently failing 100% of the time on this fixture, live.
2. **Roll the T1 reason model back to a model with a measured-working grounding path (e.g. `olmo3-instruct:7b`,
   pre-deroster) until diagnosed**, accepting a direct conflict with `docs/00` §6's full-lineage exclusion for
   the duration — a reserved-set collision (relaxing a §3 invariant) that only the operator may authorize, and
   likely the wrong trade (re-admitting excluded lineage to work around an unrelated defect).
3. **Something else the operator specifies** (e.g., a different lineage-clean T1 candidate already vetted —
   `gemma4:26b` is D-1's pending voter candidate, untested here as a reason model).

**Recommendation:** Option 1, with urgency — this reads as a real product defect independent of the lineage
question, not something a model swap caused, so swapping again is unlikely to be the fix and would just move
where the same defect resurfaces. Diagnosing this is squarely prover-shaped work (measure the effect, do not
guess); I am not the right lane to chase it further, and `docs/03` forbids me from reading/fixing the
implementation to find out.

**Proposer:** reviewer, 2026-09-20.

(D-10 ruled 2026-09-20, see DECISIONS-LOG.md)

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)
