# TODO — `gates/provenance-class-closure` (`G-PCC`) — 24GROUND-P13

Unit routed by `REVIEW-r124` §5. Gate committed `ee0699cf`, RED at HEAD. Builder lane.

**The property (CONTRACT §1, `PCC-1`).** Every provenance class the product SERVES — on each claim, on the
envelope, and on the record row — is exactly one of `docs/07` §4's four canonical tokens, byte for byte. A
class token the product did not recognise is not served: the claim is served `ungrounded`, **text intact**,
**without its citation**. `PCC-2`: the citation census selects on *carries a citation*, never on
*class == measured*.

**Frozen disposition (CONTRACT §2): DOWNGRADE, never REFUSAL.** A 4xx/500/dropped claim reds `G-PCC-w`.

---

## Gap analysis (read at HEAD, before any edit)

| where | what is there today | what `PCC-1` needs |
|---|---|---|
| `cmd/scd/verbs.go:590` `envClass` | `envelope.Class(s)` — a RAW CAST. Its comment claims an unknown string "maps to the zero Class, which … envelope.New refuse[s]" — **the comment is false**: `envelope.Class("Measured")` is non-zero and unrecognised, and it survives to the wire. | nothing here; the cast is honest as a *carrier*. The rule belongs where a served surface can see it. |
| `services/agent/answer.go:105` | downgrades `Measured` + no surviving citation → `Ungrounded`. Never asks whether the class is one it recognises. | an unrecognised class must be closed BEFORE this line, so the claim reaches it `Ungrounded` and uncited. |
| `services/agent/report.go:90` | `keptCitations` then `len(kept)==0 → UNKNOWN`. | same: close the class first, citation drops, line becomes `UNKNOWN`. |
| `services/agent/backing.go:130` | veto selects `c.Class == envelope.Measured` — an unrecognised token is not `measured`, so **the veto is skipped**. | the citation must not survive an unrecognised class at all. |
| `api/grounding/provenance.go:42` `meet` | folds an unrecognised class to `Ungrounded` — so the ENVELOPE often looks legal while the CLAIM does not. That is the laundering `24GROUND-P13` measured. Also: `meet(x, "")` can yield `""` → `envelope.New` errors → **500**, the availability defect §2 forbids. | unchanged. Under `PCC-1` no unrecognised class reaches the fold (CONTRACT §5 residual 1). |
| the record | `verbs.go` records `ans.Envelope`, whose `Body` is the marshalled EMITTED claims. | so one fix at the assembly closes wire, report AND record together. |

**One home.** `envelope.Class.known()` is already the single home of "is this class canonical" — it is
unexported, so `services/agent` cannot ask it. Exporting it (`Known()`) is strictly better than a second
copy of the closed set in the agent package, which is exactly the drift this codebase forbids.

---

## STATE: DONE (built, not accepted) — `REPORT-24GROUND-P13-builder.md`

7/7 arms green at `ea060713`. Stage-2 red reproduced at `1d71a767` (fixture alone) and it matched
`REVIEW-r124`'s clone measurement item for item. All five mutant shapes hand-run and MEASURED (report §4):
**§6 item 2 reds `d`, not `b`, and cannot red `b` under §2's disposition; §6 item 3 reds `c` but not `e`.**
Replacement for item 2 measured: `gpcc-b-close-the-set-upward-past-the-veto` → `b` RED with `a` green.

## Plan — in order, each step committed at green

1. **[P0] Supply the CONTRACT §4 fixture pair FIRST, and NOTHING else** (`cmd/scd/verbs_gate.go`, scoped on
   `miscased` via the existing `gateAskedAbout` seam). Run the unit. **Expect the stage-2 matrix
   `REVIEW-r124` measured in its disposable clone: `w`/`c`/`e` PASS, `a`/`b`/`d`/`f` RED.** If it does not
   reproduce, the fixture is wrong and not the product — fix the fixture, do not touch the product.
   *(Reviewer's instruction, `REVIEW-r124` §5.)*
2. **[P1] Export the closed-set predicate.** `api/envelope`: `known()` → `Known()` (one call-site rename
   inside `Validate`). No behaviour change; `Kind.known()` left alone (nothing outside needs it).
3. **[P2] Close the set at the assembly, one home, both assemblers.** `services/agent`: a shared
   `closeClassSet(grounding.Claim) grounding.Claim` — unrecognised class ⇒ `{Text: unchanged, Citations: nil,
   Class: Ungrounded}` — applied at the head of the per-claim loop in `AssembleAnswer` and `AssembleReport`,
   BEFORE `keptCitations`. Ordering is deliberate: the veto then only ever sees a canonical class.
4. **[P3] Run the unit.** All seven arms green.
5. **[P4] Regression sweep** — every unit that boots the same fixture binary or touches the class:
   `L3`, `known-set`, `record-wiring`, `verb-cite`, `verb-injection`, `guard-output`, `verbs`,
   `verbs-substance`, `grounding-veto-coverage`, `grounding-support*`, `antipattern`, `SPINE`.
6. **[P5] Hand-run the §6 mutant shapes** before handing over (as the last round did) and report what each
   actually does — a prediction in a contract is not evidence.
7. **[P6] `REPORT-24GROUND-P13-builder.md`** with `## HOLES`.

## HOLES

- **`envClass`'s comment is false at HEAD** and has been since it was written: `envelope.Class("Measured")`
  is not the zero Class and `envelope.New` does not refuse it (that is the finding). Fixing the comment is
  builder work in a builder file; recording it here because "comments are not evidence" cut the other way
  for once — the prose described a guarantee the code never had.
- **`docs/` does not freeze what the product should do with a class token it cannot recognise.** CONTRACT §2
  freezes it (downgrade) and I implement that. It is a gate's decision standing in for a doc's, recorded.
- **CONTRACT §6 mutant 2 (`gpcc-b-select-on-class-equals-measured`) may not be available as worded** — see
  the report. Under §2's frozen disposition an unrecognised class is served `ungrounded`, and `G-PCC-b`
  EXEMPTS canonical non-`measured` classes from the backing check (§3 ceiling), so a mutant that leaves the
  class canonicalisation in place cannot make `b` red. Alternative shape proposed in the report; the reviewer
  writes the mutants, not me.
