# `gates/retraction` — a claim a change log has RETRACTED does not survive anywhere in the unit it was retracted from: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` **24SRES-P2** (OPEN · REVIEWER lane), `docs/04-ANTIPATTERNS.md`
#5 (the comment is not the check) and #11/#12 (a stub is a lie with a timestamp), and `docs/06-AUDIT.md` §3,
which makes a `CONTRACT.md` change log the only legitimate path to reopening a frozen gate.*

---

## Why this unit exists

`24SRES-P2`, measured: `gates/superd-resolve/CONTRACT.md` change-log **row 3** ruled the `Anchors.swift`
byte-identity claim **MEASURED FALSE**, and **row 4** swept it out of the gate's own prose strings — and
the identical sentence survives verbatim in `core/bundlepath/bundlepath.go:61`, in an ACCEPTED unit, where
the next reader of the seam will learn an invariant the project has already measured false.

The row grades it LOW on reach (no runtime effect) and worth a row only because it is the **fourth**
instance of one class: `F-Q3-1` (a plist comment describing an impossible injection), `F-Q3-2` (a contract
citing a driver that does not drive), `F-Q4-1` (parked — see below), `24BUNDLE-P2` (a shipped Swift string
naming a terminal `docs/00` §5 forbids). Each was individually deferred for a good reason. Together they
say the project has no channel at all for **a claim that has become false**, and the reviewer's own
correction passes cannot supply one: they are scoped to the artefacts the reviewer owns, which have no
reach into the builder's implementation.

The row leaves the shape to the reviewer — *"gateable as a scan for retracted strings, or an acceptance
checklist item if that is more proportionate."* **Ruling: a gate.** A checklist item is prose in a report,
and `REPORT-*.md`/`REVIEW-*.md` are read by no prompt; that is exactly how the four instances accumulated.
The cost of the gate is a convention that has to be written by hand — which is the point: writing the
directive IS the retraction being taken seriously, and a retraction nobody bothered to declare was never
really a retraction.

## The convention

A change-log row that retracts a claim carries, on its own line anywhere in the unit's `CONTRACT.md`:

```
RETRACTED "<the exact string>" FROM <path>[, <path>...]
```

- The string is matched as an **exact substring**, case-sensitive. Not a regex — a regex in a governance
  file is a second language nobody proof-reads.
- Each path is repo-relative and may be a **file or a directory**; a directory is walked (`.go`, `.md`,
  `.sh`, `.swift`, `.plist`, `.entitlements`, `.pbxproj`).
- **The declaring `CONTRACT.md` is excluded from its own sweep.** The change log must quote the retracted
  sentence — that is what makes the retraction legible — so a scan that included it would red forever, and
  a rule you cannot satisfy gets deleted rather than obeyed.

## The gates

| id | effect observed |
|---|---|
| **G-RET-a** | **No retracted string survives in any path its directive names.** The teeth. RED at authoring time: `core/bundlepath/bundlepath.go` still carries all three of `superd-resolve`'s retractions. |
| **G-RET-b** | **A directive must sweep something.** Every directive names at least one path that EXISTS, and at least one directive exists repo-wide. Without this, the whole unit passes by declaring nothing, or by pointing at a path that was renamed — a check that checks nothing and reports success (`docs/04` #3), which is the exact defect this project has shipped twice inside its own verification machinery. |

**Both halves, mechanically.** Both gates run their scanner over a **synthesized violating tree** (must
flag) and a **synthesized clean tree** (must not) in `t.TempDir()` before either is trusted on the repo.

## What this gate cannot see

- **A claim that was never declared retracted.** The gate enforces the sweep, not the judgement. Nothing
  here notices that a sentence has quietly become false; a prover pass or a human does that, and this unit
  is what makes the *consequence* mechanical.
- **A paraphrase.** Rewording the retracted sentence rather than deleting it passes. Exact-substring is a
  deliberate floor: the alternative is a similarity heuristic that nobody can predict or audit.
- **Any file outside the declared paths.** By construction — see G-RET-b, which at least forces the
  declared paths to be real.

## Holes (recorded)

- **H-ret-convention-has-one-producer.** Today the only directives in the tree are the three this unit was
  created for. A convention with one producer is thin; if the next retraction does not get a directive, the
  gate is green over the same defect. The mitigation is structural rather than mechanical: `docs/03`'s
  acceptance step is where a change-log row gets written, and the row and the directive are the same act.
  Stated so it is not read as covered.
- **H-ret-textual.** This is a scan of source text — the reviewer's named, repeated failure. The defence is
  the same as `gates/runsh-banner`'s `H-q4-textual`: a comment IS text, so the text is the artefact and not
  a proxy for a behaviour elsewhere. It stops being true the moment a claim is asserted structurally rather
  than in prose, which no member of this class has been.

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, and the implementation here is
the builder's sweep of `core/bundlepath/bundlepath.go`, which does not exist yet. At acceptance the reviewer
writes at minimum: **restore one retracted sentence** (G-RET-a red); **point a directive at a path that does
not exist** and **delete every directive in the tree** (G-RET-b red, both halves of the vacuity).

## Change log

*Created 2026-07-28. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| — | — | — |
