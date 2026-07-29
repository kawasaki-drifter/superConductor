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
- **Exact means the WORDS, not the formatting.** Before matching, both sides are normalised: a leading
  comment-continuation marker (`//` always; `#` and `*` when followed by whitespace) is stripped from each
  line, and every whitespace run — the newline a wrap inserted included — collapses to one space. So
  `// foo\n// bar` and `// foo bar` are the same claim. A **paraphrase still does not match**: no word is
  altered, added or dropped, which is what keeps the floor auditable. *Amended 2026-07-29, change-log
  row 1 — see `24RET-P1`.*
- Each path is repo-relative and may be a **file or a directory**; a directory is walked (`.go`, `.md`,
  `.sh`, `.swift`, `.plist`, `.entitlements`, `.pbxproj`).
- **Every path a directive names must sweep at least one file.** Not "at least one of them" — each one,
  separately. A declared path that does not exist can only be a rename the sweep is silently skipping, and
  a declared path that resolves to nothing but the declaring change log (which is excluded, below) reads
  as populated while observing nothing. *Amended 2026-07-29, change-log row 2 — see `24RET-P2`.*
- **The declaring `CONTRACT.md` is excluded from its own sweep.** The change log must quote the retracted
  sentence — that is what makes the retraction legible — so a scan that included it would red forever, and
  a rule you cannot satisfy gets deleted rather than obeyed.

## The gates

| id | effect observed |
|---|---|
| **G-RET-a** | **No retracted string survives in any path its directive names.** The teeth. RED at authoring time: `core/bundlepath/bundlepath.go` still carries all three of `superd-resolve`'s retractions. |
| **G-RET-b** | **Every declared path must sweep something.** Each path a directive names EXISTS *and* resolves to at least one file the scan actually reads; and at least one directive exists repo-wide. Without this, the whole unit passes by declaring nothing, or by pointing at a path that was renamed — a check that checks nothing and reports success (`docs/04` #3), which is the exact defect this project has shipped twice inside its own verification machinery. |

**Both halves, mechanically.** Both gates run their scanner over a **synthesized violating tree** (must
flag) and a **synthesized clean tree** (must not) in `t.TempDir()` before either is trusted on the repo.

## What this gate cannot see

- **A claim that was never declared retracted.** The gate enforces the sweep, not the judgement. Nothing
  here notices that a sentence has quietly become false; a prover pass or a human does that, and this unit
  is what makes the *consequence* mechanical.
- **A paraphrase.** Rewording the retracted sentence rather than deleting it passes. Exact-substring is a
  deliberate floor: the alternative is a similarity heuristic that nobody can predict or audit. The
  2026-07-29 normalisation does **not** move this line — it removes formatting, not words, and G-RET-a
  asserts a paraphrase still passes as one of its negative controls.
- **A claim restored outside every declared path.** Unchanged by row 2: making each declared path prove it
  sweeps something says nothing about the paths nobody declared. G-RET-b forces the declared set to be
  real; it cannot force it to be complete.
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

## Mutants

*At authoring `mutants/` was empty and that was correct (`gates/README.md`): a mutant patches an
implementation, and the implementation here was the builder's sweep of `core/bundlepath/bundlepath.go`,
which did not exist yet. Written at acceptance 2026-07-28, extended 2026-07-29 by change-log rows 1–2.*

| mutant | gate | the defect it reproduces |
|---|---|---|
| `g-ret-a-claim-walks-back-into-the-implementation` | G-RET-a | the retracted sentence restored, on one line — the state of HEAD~1 |
| `g-ret-a-claim-wraps-across-two-comment-lines` | G-RET-a | the same sentence restored, wrapped — `24RET-P1` |
| `g-ret-a-claim-survives-in-the-second-declared-path` | G-RET-a | the sweep walks `paths[0]` and stops |
| `g-ret-b-directive-points-at-a-path-that-does-not-exist` | G-RET-b | every path of a directive dead |
| `g-ret-b-one-of-two-declared-paths-is-dead` | G-RET-b | one path dead beside a live one — `24RET-P2` |
| `g-ret-b-path-sweeps-only-its-own-change-log` | G-RET-b | a path that exists and reads no file — `24RET-P2` |
| `g-ret-b-every-directive-deleted` | G-RET-b | the convention has no producer at all |

## Change log

*Created 2026-07-28. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-29 | **1. The sweep is normalised, not line-oriented.** `violations` matched the claim against each LINE; it now matches against the file with comment-continuation markers stripped and whitespace runs (newlines included) collapsed, reporting the source line of the match. G-RET-a's negative controls gain a **wrapped positive** (two of them) and a **reworded negative**. No claim, directive or path changed. | `OPEN-FINDINGS` **24RET-P1**. Re-measured by the reviewer on a clean HEAD clone before accepting the finding: the retracted `Byte-identical to Anchors.swift's runDir` restored into `core/bundlepath/bundlepath.go` verbatim as `// Byte-identical to` + `// Anchors.swift's runDir.` → `--- PASS: TestGRetA`, `--- PASS: TestGRetB`. The only difference from the caught restoration was a newline inside a Go comment, and this codebase wraps comments at ~110 columns everywhere, so wrapping is the normal presentation of a 40-character sentence. Mutant `g-ret-a-claim-wraps-across-two-comment-lines` added and certified RED; the one-line sibling is kept, because it is what proves the scan still matches at all. |
| 2026-07-29 | **2. `unsweepable` is per-PATH, not per-directive**, and requires a path to resolve to a file the scan actually reads — not merely to exist. G-RET-b's negative controls gain **one-of-two-paths-dead** and **path-resolves-only-to-the-declaring-change-log**. | `OPEN-FINDINGS` **24RET-P2**. Re-measured before accepting: `mv core/bundlepath core/bundlepath2` with the retracted claim carried into the renamed file on ONE line → both gates PASS. The old predicate needed `live == 0` across the whole path list, and all three directives name `gates/superd-resolve` — the declaring unit's own directory, which cannot vanish while the directive inside it exists — so it could never fire. Mutants `g-ret-b-one-of-two-declared-paths-is-dead` and `g-ret-b-path-sweeps-only-its-own-change-log` added and certified RED, **alongside** the existing all-paths-dead mutant, which is not replaced. |
| 2026-07-29 | **3. G-RET-a's third negative control now builds the tree it describes.** The declaring-CONTRACT.md-is-excluded control re-ran the previous case verbatim (identical call, identical tree) and never put the declaring change log inside a declared path, so the exclusion it names was untested. The synthetic tree now mirrors the real one: the directive declares the declaring unit's own directory, which holds a contract **and** a gate file. | Found by the reviewer while fixing rows 1–2, not by a mutant — no mutant could find it, because a duplicated assertion still passes. Recorded rather than quietly deleted: this is the reviewer's own error, in the anti-vacuity half of the reviewer's own unit, which is the failure mode `docs/03` says to expect from this role. |
