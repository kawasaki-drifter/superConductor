# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-13 — post-`SUP-2` residual: is `24GROUND-P36`'s live refusal now a correct fail-safe, or does it still need fix (b)?

`SUP-2` (`24GROUND-P37`, `gates/grounding-support` `G-SUP-i`/`G-SUP-j`/`G-SUP-k`) is accepted this round
(`REVIEW-r172`, `--apply-all` 3/3 mutants RED). D-12's binding note said this would NOT by itself close
`24GROUND-P36` — the untrimmed live pair (chunk ends "...47.3 bar **under standard load**", claim drops the
qualifier) is still refused, now by condition (6) (`dropsScopeAdjunct`, `24GROUND-P16`, already-accepted,
frozen via `gates/grounding-frame-position`'s `b1T_trailing_shipped` row), not condition (3). D-12 left open
which of two things that residual refusal IS.

**Options:**
1. **Re-classify, don't re-fix.** Condition (6) refusing a claim that silently drops "under standard load"
   is the invariant working as designed (`docs/00` 2026-08-27: *"refusal is a SYSTEM property"*, fail-safe
   over fabrication) — the value may not hold outside that operating condition, so stating it unconditionally
   IS an over-claim relative to the source. Under this reading `24GROUND-P36`'s live 9/9 was never a grounding
   defect; it was `SUP-1`'s condition (3) defect (now fixed) plus condition (6) correctly catching a REAL
   scope drop the whole time, indistinguishable from the outside until `SUP-2` isolated them. Close
   `24GROUND-P36` as DIAGNOSED-AND-RESOLVED (no further code owed), record the re-classification and its
   grounds in `OPEN-FINDINGS.md`.
2. **Treat it as still-open over-refusal.** A user asking "what pressure does the coolant loop run at"
   plausibly wants the nominal figure even without repeating the operating-condition qualifier every time —
   condition (6) may itself be too broad for a numeric-value-plus-single-trailing-qualifier shape (distinct
   from the prefix-hedge shape `24GROUND-P14`/`P16` were built against: *"Operators must X"*, *"According to
   the manual, X"*). This is a FRESH gate question against a different frozen condition (6), same shape of
   work as `SUP-2` was against condition (3) — not a re-litigation of `b1T_trailing_shipped` itself (that row
   stays exactly as accepted), a NEW narrower carve-out analogous to `SUP-2`.
3. **Defer to `BUILD-QUEUE.md` Q0 U4/U5** (NLI specialist wired into the self-provisioned loadout path,
   retiring the lexical veto family outright) instead of patching condition (6) further. U4 is flagged
   "wants operator input on model choice" in that file already; wiring scope (which script emits the entail
   block for `just run`'s self-provisioned path, digest-pinning, performance cost of the ONNX specialist in
   the default path) is genuinely larger than a `gates/grounding-support`-sized amendment.

**Recommendation:** option 1. The mechanism reading is the strongest evidence available — condition (6) is
frozen, accepted, and doing exactly the job `24GROUND-P16` built it for; nothing this diagnosis measured
shows it reaching an INcorrect verdict, only an inconvenient one for `24GROUND-P36`'s framing as a defect. A
narrower option-2 carve-out is not ruled out for the future but should wait for a fresh MEASURED over-refusal
case (a real corpus/question pair, not the same fixture pair reasoned about differently) — authoring a second
condition-(6) exception against a hypothetical is the shape `docs/04` warns against (a gate that learns from
one instance, not a class). Option 3 stays queued behind operator input regardless of how D-13 rules; not
mutually exclusive with 1 or 2, just not actionable this arc.

**Proposer:** reviewer, 2026-09-21.

(D-12 ruled 2026-09-21 — option 1 adopted (trim the trailing scope-adjunct clause from `G-SUP-i`/`G-SUP-j`),
bound to the reviewer lane; binding note that this does NOT by itself close `24GROUND-P36` — see
DECISIONS-LOG.md)

(D-11 ruled 2026-09-20 — option 1 adopted, top-priority prover work, filed as `24GROUND-P36` in
OPEN-FINDINGS.md; option 2 foreclosed outright as a reserved-set collision — see DECISIONS-LOG.md)

(D-10 ruled 2026-09-20, see DECISIONS-LOG.md)

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)
