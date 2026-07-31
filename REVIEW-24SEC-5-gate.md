# REVIEW — `24SEC-5` gated: `G-STOREo`, the store's OTHER derivation

*Reviewer round 28. Gate authored at `d4fec4e1`, committed at `67ee3a9d`, BEFORE either candidate fix
exists. No product code was written. `OPEN-FINDINGS.md` was not edited.*

---

## 1. Phase, and why this was the work

`REVIEW-24SEC-3-accept.md` §8's queue head is **`24SEC-5`**, and builder r27 was a **DRY PASS** precisely
because nothing was gated (`REPORT-r27-dry-builder.md` §1, correct and recorded as correct for the fourth
time). `docs/03` §4: the reviewer authors the gate first. That is this pass.

The row hands over a design decision it deliberately does not resolve. **Both halves of this pass are
therefore owed: the OBSERVER, and the CALL.**

---

## 2. What was added

| | |
|---|---|
| `gates/STORE/gstoreo_manifest_link_resolution_test.go` | **`G-STOREo`**, three test functions, `//go:build gate`. RED at HEAD. |
| `gates/STORE/CONTRACT.md` | change-log row: why the gate exists, what it does NOT observe, and the reviewer error below. |
| `gates/bounded-read/CONTRACT.md` | **§6 + BR-9** — the design call, resolved, with the two things it leaves unobserved said out loud. |

**No existing gate was changed. Nothing was weakened, re-pointed or removed.** `G-STOREn` is frozen and
accepted; the row offers *"an arm on `G-STOREn` or a sibling"* and a **sibling** is right here — an arm would
have edited a frozen gate and disturbed three accepted mutants for a defect on a different derivation.

### The gate, and the one thing about it worth reading

The row measures **three** operator-visible oracles — exact SIZE, FIRST BYTE, EXISTENCE. The obvious gate is
three token matches over three error strings, which freezes wording and gates a proxy. **All three assert one
property: *the store did not read what the link pointed at*.** So the gate plants **four** symlinks at derived
manifest paths differing ONLY in their target — a valid manifest, a secret, an oversized file, nothing — and
requires the four refusals to be **INDISTINGUISHABLE once tag, derived path and target are elided**. A store
that did not read the target cannot tell them apart. One clause, no wording frozen, all three oracles closed.

The literal *no SIZE in the refusal* clause is asserted beside it because the row makes it non-optional. **The
indistinguishability clause is the one with teeth today.**

---

## 3. The measurements, verbatim

**All five in a throwaway clone at `/tmp/gstoreo`, discarded. Nothing but the gate and two CONTRACTs is in
this tree.**

| # | tree | `go test -tags gate -run TestGStoreO ./gates/STORE/` |
|---|---|---|
| 1 | **HEAD** (`d4fec4e1`) | **RED.** `Available==true`, `Resolve` returned the OUTSIDE file's own sha256, `Open` returned **470 bytes byte-identical to the outside file**, `VerifyArtefact` returned **NIL**; and the indistinguishability clause fired **twice**, once on the SIZE oracle (*"it claims 3000017 bytes and this read is bounded at 1048576"*) and once on the FIRST-BYTE-vs-EXISTENCE pair (*"is not JSON: invalid character `'O'`"* vs *"no such file or directory"*). Both controls **GREEN**. |
| 2 | **shape B** — `ReadWholeNoFollow` in `read.go` sharing one bound, pointed at `ollama_store.go:235` | **GREEN.** `gates/{STORE,bounded-read,loadverify}` **all `ok`**. |
| 3 | **shape A** — `OpenRegularNoFollow` + the bound inline at the one site | **GREEN.** `gates/{STORE,bounded-read}` **all `ok`**. |
| 4 | **the CHEAP WRONG FIX** — `O_NOFOLLOW` inside `ReadWhole` for the whole class | **every defect clause GREEN**, and `TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink` **RED**: *"LoadManifest REFUSED the operator's own symlinked loadout: … too many levels of symbolic links"*. |
| 5 | **the CHEAT** — leave the read following links, delete `read.go:112-117`'s size figure | the SIZE clause **GREEN**, the indistinguishability clause still **RED**, and `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` **RED**. |

**Rows 2 and 3 are what make this a gate and not armour.** Both candidate shapes pass it, so it observes the
EFFECT and not the reviewer's design preference. G-STOREn's header records the same discipline about hard
links; asserting something no sound fix can satisfy is the failure mode.

**Row 4 is the both-halves half, and it is not decorative — it is measured.** The cheapest fix passes every
defect clause in the file and dies on the operator's own loadout. `cmd/scd/verbs_prod.go:44` `log.Fatalf`s on
that error under launchd `KeepAlive`, so the shape that "closed the row" would have shipped a crash loop.

**Row 5 is the one that would have been missed** (prover pass 60's law: *assert the CONTROL that makes a
finding shape-independent*). *The refusal must not name the size* is satisfiable by **deleting the message** —
`24COST-P2`'s virtue removed, dressed as a security fix — and **no gate in this tree would have caught it**:
`G-BR-a` asserts the PATH half of that refusal and nobody ever asserted the SIZE half. The control now fires
the identical oversized artefact at an ORDINARY REGULAR FILE inside the root and requires the size to be
named. It is GREEN at HEAD on purpose: **its job is not today's defect, it is to make one class of tomorrow's
fix impossible.**

### Tree state at the publishing commit

```
just gates       51 ok / 2 FAIL / 0 skips        (run TWICE, quiescent, byte-identical verdicts)
  FAIL 1         gates/antipattern  TestA03_NoTestOnlyExports — A03 = 14, the standing ledger
  FAIL 2         gates/STORE        TestGStoreO_… — THIS GATE, RED at HEAD, which is the point
mutants.sh --verify-applies gates/STORE          all 16 recorded mutant(s) still apply
mutants.sh --verify-applies gates/bounded-read   all 10 recorded mutant(s) still apply
just mutants     451 swept / 53 units / ZERO ROT tree-wide / 44 MISSING   (git status clean after)
```

r27 measured **52 ok / 1 FAIL**; `gates/STORE` moving to FAIL is this gate going RED and nothing else.
A03 counted **entry-for-entry at 14**, not by arithmetic (pass 60's law).

**The mutant delta is 41 → 44 and it is confirmed BY NAME, not by arithmetic** — the `gates/STORE` MISSING
line reads `TestGStoreO_ASymlinkedManifestIsNotReadThroughToOutsideTheRoot
TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot
TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink`. **451 and 53 are unchanged from r27 and rot is still
ZERO tree-wide**, which is the check that matters after touching a unit that six mutants were re-authored
against last round (`REVIEW-24COST-P7`: rot crosses unit boundaries). `git status` is clean of modifications
before and after the sweep — without that, a rot count is not evidence.

---

## 4. THE DESIGN CALL — shape B

The row: *"Second `ReadWhole` entry point, or `OpenRegularNoFollow`+bound at this one site, is the reviewer's
call."* **The call is shape B**, frozen as **BR-9** in `gates/bounded-read/CONTRACT.md` §6 — recorded there
rather than only in `gates/STORE` because that is the package both shapes touch.

Three reasons, in the order of their weight, and **the casualty count is the weakest of them**:

1. **BR-3 is why `core/artefact` exists, and shape A puts a second copy of the bound arithmetic in the tree.**
   `24COST-P7`'s own fix note says it: *"the fix that created the second copy would have re-armed the finding
   it was closing."*
2. **`open.go` has already made this decision once.** `OpenRegularNoFollow` is *"A SECOND ENTRY POINT AND NOT
   A SECOND HOME"* — one bit in the direction of travel, everything below it shared. The read side takes the
   same shape for the same reason. This is precedent, not analogy.
3. **1 casualty against 4**, measured by the builder and reproduced. Shape A's three extra are the
   over-application checks **firing correctly** on a second `OpenRegularNoFollow(` appearing in
   `ollama_store.go` — evidence FOR those checks and AGAINST the shape.

**The criterion is carried UNWIDENED.** `ReadWhole` keeps following links. Six of its eleven production
callers read artefacts the OPERATOR named, and row 4 above is what stops that being forgotten.

---

## 5. The builder's `## HOLES`, each ruled on

| | ruling |
|---|---|
| **`H-r27-1`** — shape B points a new entry point at one of six appliance-derived callers, re-arming the reading that produced this row | **CORRECT, ACCEPTED, and it does not change the call** — shape A has the identical class problem *plus* the duplicated bound, so it is not an argument between the shapes. Recorded in `gates/bounded-read/CONTRACT.md` §6 under *what §6 does NOT observe*, and carried to §7 below as a **row candidate**, because the other five need a census with a MEASUREMENT each and that is prover work. **The gate must not invent that clause and this one does not.** |
| **`H-r27-2`** — `g-br-a` rots under every shape that closes this row | **CORRECT, and predicted before the code exists, which is the standard `REVIEW-r19-accept` asked for.** Reviewer debt, discharged at acceptance: `g-br-a`'s over-application check asserts `artefact.ReadWhole(path, artefact.ControlFileMax)` is still in `ollama_store.go`, and shape B makes that `ReadWholeNoFollow`. **Re-expressed, not weakened, not deleted** (`H-p4-5`). One casualty, named in advance. |
| **`H-r27-3`** — `24SEC-6`'s pin has THREE placements, not the two the row offers; `NewOllamaStore` makes no filesystem call and cannot fail | **CORRECT and not this row's.** DEFERRED to the `24SEC-6`/`-7` round with the decision named as the reviewer's: refuse-outright, resolve-once-and-pin at construction, or **pin at first USE** — the third has neither boot property and the row does not mention it. Both production sites call `NewOllamaStore("")` at boot on a possibly-unprovisioned box, so this is a boot-path question in two `package main` files, not a detail. |
| **`H-r27-4`** — the manifest-side ancestor axis is four components deep and partly operator-named (`parseTag` lets the TAG supply registry/namespace/name) | **CORRECT, and prover pass 60 turned it into `24SEC-7`** — the row credits r27 by name. DEFERRED to that round. **Its lesson is the one this pass acts on: a declaration in a REPORT is not routing.** It is in §7 below, in a queue, not only in a report. |
| **`H-r27-5`** — a pinned-dirfd fix introduces the first platform split into `services/inference`; the `!unix` half gets half the property | **CORRECT.** DEFERRED to `24SEC-6`/`-7`. It does not touch shape B, which needs no `unix` import. |
| **`H-r27-6`** — `G0.3p`/`G0.3p2` green and certified by nothing since builder r23; 2 of the 41 MISSING | **CORRECT, and it is the REVIEWER'S debt, not the builder's.** Standing in §7. |
| **`H-r27-7`** — no gate in the tree observes either candidate fix | **RESOLVED BY THIS PASS.** `G-STOREo` is that gate; rows 2 and 3 of §3 are the measurement that it observes both. This hole is the reason the row could not be built before it was gated, and the builder was right to refuse. |

---

## 6. What the builder was right about, plainly

**Four things, and two of them changed this gate's design.**

1. **The size oracle closes because the refusal PRECEDES the size** (§3 of its report). `O_NOFOLLOW` fails the
   `open(2)`, so no `fstat` is reached and there is no size to print — *"any shape that refuses AFTER opening
   has to suppress `read.go:112-117`'s message to satisfy the row, which is a weakening of a gated behaviour
   dressed as a security fix."* **That sentence is why `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot`
   exists.** The one correction I owe it is that the behaviour was **not** gated: `G-BR-a` asserts the path,
   never the size. The builder's inference was right and its premise was generous; the control makes the
   premise true.
2. **`ReadWhole` has ELEVEN production callers, not the two the row asserts.** Re-censused independently this
   pass: eleven non-test call sites plus the definition. The row's *"both of its other callers"* is wrong.
   **I cannot amend `OPEN-FINDINGS.md` — that file is Dave's** — so the correction is recorded in
   `gates/bounded-read/CONTRACT.md` §6 and here, with the command that produces it.
3. **Shape A's three extra casualties are over-application checks FIRING, not anchor rot.** Correct reading,
   and the right conclusion drawn from it: evidence *for* the checks.
4. **Refusing to build anything was correct** (`PROMPT-BUILD` §2), for the fourth time — and reading the three
   `OPEN · BUILDER lane` markers to the END of their status cells is the `H-r18-1` discipline working.

---

## 7. My own errors, named

**THE GATE'S STRONGEST CLAUSE SKIPPED ITSELF.** The first draft anchored the indistinguishability comparison
on probe 0 and guarded it with `if refusals[i] == "" || refusals[0] == "" { continue }`. **Probe 0 produces no
refusal at HEAD — that is the finding** — so the loop skipped every comparison and the clause never ran, on
exactly the tree it exists to judge. The gate was still RED (clause 1 fired), so **the pass/fail told me
nothing**; I caught it reading the `-v` output line by line. Fixed to anchor on the first probe that refused,
plus a `ref < 0` arm so the silence is a verdict rather than an absence, and re-measured: the clause now fires
**twice** at HEAD.

`docs/04` #3 is *a name pointing at nothing, reporting success*. It does not stop being #3 because the thing
pointing at nothing is a loop bound. **Three of the first ten mutants in this project were the reviewer's and
were broken the same way. This is the fourth.** Recorded in `gates/STORE/CONTRACT.md` as well as here.

**A second thing, smaller and worth saying:** I considered adding this as an ARM to `G-STOREn`, which is what
the row's first suggestion reads like. That would have edited a frozen, accepted gate and disturbed three
certified mutants, for a defect on a **different derivation**. A sibling gate was right, and the row's own
wording (*"or a sibling"*) permitted it.

---

## 8. Reviewer queue — HEAD FIRST

**Read `REVIEW-r22-accept.md` §8 and `REVIEW-24SEC-3-accept.md` §8 for the full ordering; this is the delta.**

1. **`24SEC-5` — BUILDER'S NOW.** `G-STOREo` is RED, the shape is called (**B**, BR-9), and the casualty is
   named in advance (`g-br-a`, `H-r27-2`). Reviewer owes at acceptance: **three mutants** for `G-STOREo`
   (the defect and the two controls are separately perturbable — that is `REVIEW-24SEC-3-accept`'s *N clauses
   need N mutants*, and the two controls are precisely the clauses a single mutant would not red), plus
   `g-br-a` re-expressed.
2. **`24SEC-6` + `24SEC-7`, READ TOGETHER, and the routing question answered before the gate is written.**
   Same axis, same fix property, two derivations (`<root>/blobs`, `<root>/manifests`). `24SEC-7` says plainly
   it may be a WIDENING of `24SEC-6` rather than its own row, **and it is** — one gate with two arms, because
   *a fix at one site is a hypothesis about a CLASS* and `24SEC-6` as written selects one derivation. Copy
   `G-STG-v`, do not invent. **The reviewer owes `H-r27-3`'s placement decision (THREE placements, not two)
   and must not resolve `H-r27-4` by widening below `<root>/manifests` — that is brick-the-boot.**
   `24SEC-5`'s fix does NOT close either; measured.
3. **`H-r27-1` — the other five appliance-derived `ReadWhole` callers.** Not gateable by invention; needs a
   census with a measurement each. **This is the prover's, and it is written here rather than only in a
   CONTRACT for the reason `24SEC-3` and `24SEC-7` both taught: a declaration that is not in a queue is not
   routed.**
4. **`H-r27-6`** — `G0.3p`/`G0.3p2`, green and certified by nothing since builder r23.
5. Unchanged after that: `24TRIP-P13` → `24MUT-P14` **arm B** → `H-r19-4`/`-5` → `24RUN-P6` → `G0.3h` →
   `24SRES-P1` → `24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`) → `H-r20-5` → the 193-mutant sweep →
   `G0.4e` → `H-r15-3` → `G2.4f` → `24MUT-P7`. Standing: `H-r12-6`, `24PLAN-P2`.

`24SEC-2`/`-3`/`-4` remain CLOSED. `G0.3c` remains permanently-MISSING.
