# TODO — `24GROUND-P22` / `gates/grounding-negation-count` (`G-NCT`)

**Gated by `REVIEW-r138` §5. Unit is `24GROUND-P22`. Started at `980fd65b8`, tree clean.**

Read this round: `REVIEW-r138`, `gates/grounding-negation-count/CONTRACT.md`, the gate file,
`docs/00-PRODUCT.md` §2/§3 and the **2026-08-13 `24GROUND-Q1` (b)-redirect row read FROM THE FILE**,
`OPEN-FINDINGS` rows `24GROUND-P22` and `24INTENT-Q8`, `api/grounding/support.go` whole.

---

## 0. THE STATE I FOUND (measured, not quoted)

```
$ go test -tags gate -count=1 ./gates/grounding-negation-count/
FAIL — G-NCT-a 8 of 16, G-NCT-c 6 of 16; -b and -d green
```
Matches `CONTRACT` §4 exactly. The gate compiles (the package it tests already exists), which is the
expected state for a unit that buys no new surface (`CONTRACT` §2).

**Baseline sweep, 44 packages** — every package with `superconductor/api/grounding` in its
`go list -deps -test` closure, which is the honest affected frame and is 44, not the 19 direct gate
importers `REVIEW-r138` §2.3 swept. `/tmp/base-affected.txt`, `gates/D0` excluded deliberately
(`REVIEW-r136` §4: it commits, so it makes HEAD non-quiescent).

- **38 `ok`**, **3 `FAIL`**: `grounding-negation-count` (this unit, RED as gated),
  `grounding-support-per-clause` and `grounding-support-within-sentence` (the two standing FAILs),
  3 `[no test files]`.

---

## 1. THE FIX — DECIDED, WITH THE TWO CANDIDATES I REJECTED WRITTEN DOWN FIRST

The defect is `negationParity`'s `return n % 2` read by condition (2) at `support.go:138`.

### 1.1 REJECTED — clause-scoped polarity, and it is rejected by the OPERATOR, not by me

The root cause reads naturally as *"a negation marker scopes over its own clause, not over the
sentence"*, and the fix that follows is *split the sentence at its coordinators and decide polarity
per clause*. **THAT IS THE AXIS DAVE RETIRED.** `docs/00-PRODUCT.md`, 2026-08-13, read from the file
this round:

> *The lexical granularity axis (overlap→paragraph→sentence→clause, `P4`→`P9`→`P10`) is the WRONG
> axis … The clause-granularity descent (`24GROUND-P10`/`G-SPC`, and any `P11`+) RETIRES as the wrong
> axis.*

`gates/grounding-support-per-clause` is one of the two standing FAILs for exactly this reason. **I do
not build it.** (It also would not close the finding: the prover's distinguishing witness
`"no bearing seats without a shim."` is ONE clause carrying two markers.)

### 1.2 REJECTED — set-equality of the marker vocabulary, and I rejected it BY RUN, not by taste

`markers(claim) == markers(chunk)` as SETS greens all four arms **and** additionally admits the §6
conjunct projection the contract records as unreachable. It is the more attractive fix and it is
**unsafe**: it is not monotone in the refusal direction, so it can turn a REFUSAL into an ADMISSION.
Witness, to be run before this line is trusted:

```
chunk: "the bearing does not seat and the shim is fitted and the bolt is not torqued."   {not}
claim: "the shim is not fitted."                                                          {not}
```
Sets agree ⇒ condition (2) passes; coverage and the bigram pass; **ADMITTED** — a flat contradiction
of what the chunk states, and it is REFUSED at HEAD under parity (2 vs 1). A fix that buys `-c` a
green by opening a fresh `docs/00:47` hole is not a fix. **[ITEM 2 — run it, both trees.]**

### 1.3 CHOSEN — count equality: condition (2) compares COUNTS, not their parity

`if negationCount(claim) != negationCount(chunkText) { return false }`.

Three reasons, in the order they matter:

1. **IT IS WHAT CONDITION (2)'s OWN PROSE ALREADY SPECIFIES.** `support.go:135-137`: *"a claim that
   ADDS a `not` the chunk lacks, or DROPS one the chunk has, has the reversed truth value."* That
   sentence describes count agreement. `n % 2` does not implement it. The parenthetical the line
   defends — *"Parity (not mere presence)"* — is parity against PRESENCE, and count is not presence.
   **The fix makes the code say what the comment says**, and the comment is the older artefact.
2. **IT CAN ONLY EVER REFUSE MORE — a proof, not a hope.** Count equality implies parity equality, so
   every pair refused at HEAD is still refused, and no pair can move REFUSE → ADMIT. A change that
   cannot ship a fresh admission cannot ship a fabrication (`docs/00:47`), which is the asymmetry
   `support.go`'s own header reasons from. **This is the property §1.2 lacks.** [ITEM 3 — measure it,
   do not assert it.]
3. **The contract permits it and names no mechanism** (`CONTRACT` §2), and the arms cannot see which
   mechanism greened them.

**ITS COST, NAMED IN ADVANCE RATHER THAN DISCOVERED:** a legitimate projection that drops an EVEN
number of markers from elsewhere in the sentence goes ADMIT → REFUSE. Its ODD-dropping sibling is
already refused at HEAD, so this makes an existing over-refusal **uniform** rather than building a new
wall — but that is an argument and it is owed a measurement. [ITEM 4.]

### 1.4 THE NAME MOVES, AND IT ROTS TWO OF THE REVIEWER'S MUTANTS — SAID BEFORE I DO IT

A function called `negationParity` that returns a count is a lying name, and this file has already
paid for stale prose three times (`24GROUND-P19` HOLE 1 → `REVIEW-r137` §3.3 → the corrected ceiling
paragraph at `support.go:387`). So it becomes `negationCount`, and `support.go:138` is respelled.

**Two recorded mutants of OTHER units anchor on that exact line** — grepped, not guessed:

| mutant | anchor |
|---|---|
| `gates/grounding-projection/mutants/gprj-a-readmit-the-projection.sh:50,89` | `if negationParity(claim) != negationParity(chunkText) {` |
| `gates/grounding-case/mutants/gcas-c-agree-by-admitting-every-member.sh:68` | the same line, `-F`, tab-prefixed |

**I DO NOT TOUCH THEM — `gates/` is not mine, in its entirety.** They are the reviewer's to re-author
(`docs/03` §3: re-author, never delete). [ITEM 6 — run the tree-wide rot check and hand back the exact
list, per `REVIEW-r138` §3, which is the round that learned this the hard way.]

Keeping the name to protect two mutants would be choosing the exam's convenience over the product's
honesty, which is the inversion this repo exists to prevent.

---

## 2. THE ORDERED WORK

| # | item | blocks | state |
|---|---|---|---|
| 1 | Baseline: 44-package sweep at `980fd65b8`, `go test ./...`, `G-NCT` red-shape recorded | everything | **DONE** |
| 2 | RUN the §1.2 set-equality witness in both directions; record it so no later round re-derives it | 5 | **DONE — rejected by run.** REFUSED at HEAD, ADMITTED under set-equality: it is not monotone. `REPORT` §3.2 |
| 3 | Implement `negationCount` + condition (2) count equality. Run `G-NCT` | 4,5,6,7 | **DONE — 4/4, `3ade7b84d`** |
| 4 | Re-sweep the 44; **diff against baseline**; `go test ./...`; `just tripwire` solitary | 7 | **DONE — one package changed state.** `REPORT` §4.2, §4.5 |
| 5 | A cost probe that CAN produce a witness, baseline from a **worktree pinned to `980fd65b8`**, never from a re-implementation in the same package (`REPORT-24GROUND-P21` §4.2; `REVIEW-r138` §3) | 7 | **DONE — 6,677 rows, 0 REFUSE→ADMIT.** `REPORT` §4.3. The probe was scratch and was deleted; it is not a second place for tests to live |
| 5b | *(added)* the SERVED door in both trees — the finding was measured at the wire, so the fix had to be | 7 | **DONE — `measured` → `ungrounded`.** `REPORT` §4.4 |
| 6 | Tree-wide mutant rot check; hand the reviewer the exact rotted list | 7 | **DONE — 109 units swept, ROT DEBT 2, both mine, remediation PROVEN 5/5 + 5/5.** `REPORT` §5 |
| 7 | `REPORT-24GROUND-P22-builder.md` with `## HOLES` | — | **DONE — 8 holes** |

---

## HOLES

*(filled as they are found; this is the highest-value thing I produce — `PROMPT-BUILD` §7)*

1. **`24INTENT-Q8` IS LIVE AND THIS UNIT IS ROUND SIX ON A RETIRED AXIS.** The reviewer routed it
   anyway with four stated reasons (`REVIEW-r138` §5) and said the decision is reversible in a
   sentence. **I am building it because the gate is red and gated, which is the only signal I act on**
   — but the builder's own datum for Dave is this: the fix below is **one condition and no new
   mechanism**, and if `Q8` comes back *(b)-redirect only*, this commit is a two-line revert and the
   `G-NCT` arms survive unchanged as the acceptance bar the ruling itself asks for. The cost of having
   built it is small; that is worth saying because it is the thing the round cannot say for itself.
2. **THE BORROWED-NEGATION WITNESS IS LIVE AT HEAD AND NO LEXICAL FIX IN THIS FAMILY REACHES IT.**
   §1.2's witness — `"the bearing does not seat and the shim is fitted and the bolt is not torqued."`
   ⊢ `"the shim is not fitted."` — is refused by parity today only because the counts happen to
   differ by one. Its two-marker sibling is the same defect with the counts equal. **[ITEM 2 — measure
   it before writing another word about it. If it is admitted at HEAD it is a fresh finding and I mint
   no id for it.]**

   **MEASURED, AND IT IS WORSE THAN THE LINE ABOVE GUESSED.** The counts-equal sibling is ADMITTED at
   `980fd65b8`, ADMITTED after the fix, and **SERVED `class=measured` with its citation intact** —
   three witnesses including a reordered one, driven through `AssembleAnswer`. It is `SWS-1`'s family
   (a standing FAIL) but **`G-SWS`'s four arms are all NUMBER recombinations, so the POLARITY one is
   graded by nothing in the tree.** `REPORT` §6 HOLE 1. **No id minted.**
