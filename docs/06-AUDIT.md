# superConductor — the out-of-loop audit

**Status: IMMUTABLE.** The one review the drive loop cannot perform on itself. Changes land in §5.

---

## 0. Why this exists — and why it cannot be inside the loop

The drive loop has a reviewer that writes gates and a builder that sits them. It is self-correcting on a wide
class of defects: the builder has caught reviewer bugs and handed them back seven times, and the mutant pass
catches vacuous gates mechanically.

**It cannot catch one thing: a gate that observes a proxy instead of an effect, when the reviewer who wrote the
gate shares the blind spot.** The proof is structural, not incidental:

- The reviewer authors the gate **and** its mutant. A mutant is the reviewer's own guess at how the guarded
  thing could break. **The reviewer cannot guess the mutation their own blind spot hides** — so the mutant
  dodges exactly the hole the gate has.
- Once a unit is accepted its gates freeze. A proxy that slipped through is now permanent debt, green forever.

Observed, live: **G2.1g** (L2.1) greped for a `Set…` method and was green over `e.Class = X`, a one-line
provenance-laundering path — in an *accepted* unit. The reviewer wrote that gate, accepted it, and wrote a
mutant that added a `Set…` method (which the gate catches) rather than a field assignment (which it missed).
Only a pass from **outside the loop** found it.

**So the audit is not optional polish. It is the only mechanism that closes the one hole the loop has by
construction.** The residual named when the loop was automated — *"the mutant rule proves a gate isn't vacuous
against the mutation its author chose; nothing proves sufficiency"* — is precisely what this closes.

## 1. When it runs

**Event-triggered — mandatory. These are hard gates; the loop does not proceed past them un-audited:**

1. **A tier's units are all accepted.** (L2 · L1 · SPINE · L3 · L0 · L5 · L4.) Audit the tier as a batch —
   units within a tier share context and a shared blind spot, so batch review sees the pattern a per-unit pass
   would miss.
2. **Before any LIVE unit is gated** — the sealed store / SE custody (L2.3), the appliance track (L0.1–L0.6).
   A proxy gate on crypto-shred or Enclave custody is **unrecoverable in the field**. These get an audit
   *before* their gates freeze, not after.
3. **Whenever a builder `## HOLES` touches a governance-spine unit** (auth, grounding, provenance, injection,
   op-access). A hole waved through there is a laundering path in waiting.

**Time-triggered — the backstop.** A scheduled pass on a cadence, **gated on progress**: if no unit has been
accepted since the last audit, it reports *"nothing new to audit"* and does nothing else. This is the §2.6
discipline applied to the audit itself — **it surfaces only when it has something, so it never trains the
reader to ignore it.** Crying wolf is the failure mode of a proactive control, including this one.

## 2. The fixed checklist

Every audit runs this, in order. It is fixed so the pass is repeatable, not the auditor's mood.

1. **Contract vs implementation.** Does the code do what `CONTRACT.md` says, or what a marketing report says?
   Name every divergence at `file:line`. (Found: the L2.1 exported-field-vs-"no field write path"
   contradiction.)
2. **Every gate: effect or proxy?** For each gate, ask *"what would a defect look like that this gate cannot
   see?"* — then check whether that defect is reachable. A gate that greps for a name, asserts a field is set,
   or checks a method exists is a proxy until proven otherwise. (Found: G2.1g.)
3. **Mutant sufficiency — the adversarial mutation.** For each accepted gate, the auditor invents a mutation
   the *reviewer would not have* — the nastiest reachable defect — and checks the gate reds on it. If it stays
   green, the gate is insufficient even though its recorded mutant passed. This is the step no in-loop actor
   can perform.
4. **Dead wiring.** Cross-check A03: any exported symbol whose only callers are tests, any producer that
   exists but is never invoked by production. (Found: `envelope.New` had zero production callers; the A03 gate
   itself was masking three dead exports.)
5. **Enforcement scope.** Is every mechanical rule actually wired tree-wide? (Found: `just mutants` verified
   coverage for `gates/D0` only — every other unit's mutant pass rested on pasted terminal output.)
6. **The holes ledger.** Read every open `## HOLES` across `REPORT-*.md`. Any resolved by assertion rather
   than by a gate is still open.

## 3. What the audit may and may not do

- **It writes findings, never fixes.** Like the reviewer, an auditor that patches what it audits has learned
  the shape. Findings go to Dave and become recorded reopens.
- **A reopen of an accepted unit is legitimate only from an audit finding**, recorded with its reason in the
  unit's `CONTRACT.md` change log. That is the one path that reopens frozen gates.
- **It runs from outside the drive loop** — a separate session, ideally with the Go toolchain so verdicts are
  *run* not *read*. The loop must be idle or on a different unit while it runs.

## 4. What it is not

Not a substitute for the mutant pass (that stays, per unit, at acceptance). Not a code review for style. Not a
scope debate — scope is `docs/00`–`02`, immutable. **It is one question, asked from outside: does each frozen
gate observe the effect it claims to?**

## 5. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-19 | Created. | An out-of-loop audit found a proxy gate (G2.1g) and an enforcement gap (`just mutants` scope) that two automated sessions could not, because the loop's reviewer shares the loop's blind spots. Made the pass a scheduled, checklisted process rather than a one-off. |
