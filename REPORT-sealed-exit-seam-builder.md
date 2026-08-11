# REPORT — `gates/sealed-exit-seam` (`24SPILL-P47` + `H-b82-4`)

> 🚨 **THIS REPORT IS A RECONSTRUCTION, AND THAT IS THE FIRST FINDING OF THIS PASS.** The fix landed at
> `43c5e069` and `TODO-sealed-exit-seam.md` marked step 8 — *"write `REPORT-sealed-exit-seam-builder.md`"* —
> **`[DONE]`** in the same commit. **The report was never committed.** `git log --all --diff-filter=A --
> 'REPORT-sealed-exit-seam*'` returns **nothing**: it is in no commit, on no branch, in no reflog. The
> reviewer then authored seven mutants at `39125e6b` **with no `## HOLES` to read**.
>
> Everything below is either **quoted from the committed evidence** (the fix diff, the TODO's
> `## MEASUREMENTS`, `CONTRACT`) or **measured fresh this pass** and labelled as such. §5's owed mutant is
> **measured on this tree at this HEAD**, not proposed. What cannot be recovered is whatever the fixing
> builder found and did not commit; §7 `H-b84-2` says so rather than papering over it.

---

## 0. THE TREE WAS PARKED ON AN APPLIED MUTANT — FOURTH INCIDENT, REPAIRED FIRST

`--exam-residue` at orientation, before anything else:

```
EXAM RESIDUE: an interrupted exam's temp-commit is IN THIS REPOSITORY'S HISTORY.
  commit:  3a409cecebf0a901d8e6aa29b054c2fc7d74c228   (and it is HEAD)
  mutant:  g-sxs-a-the-boot-comes-off-the-seam.sh
```

**HEAD was the mutant.** `git status` clean, `go build` clean, `go vet` clean — and
`services/knowledge/sealed_open.go` was carrying `24SPILL-P47`'s own defect, live: `OpenSealed`'s seam defer
deleted and replaced by the mutant's two comment lines. The reviewer's acceptance run died between
`apply_one`'s temp-commit and its reset.

**Repair, `db2dfa30`:** `git checkout 3a409cec^ -- services/knowledge/sealed_open.go`. `git diff 3a409cec^`
is **empty tree-wide** — the restoration is byte-identical to `39125e6b` and nothing else moved. Gate
re-run after the repair: `ok superconductor/gates/sealed-exit-seam 81.803s`. Incident closed by naming it:
`sh scripts/mutants.sh --exam-clear --dismiss 3a409cec…`; clean point now `db2dfa30`; `--exam-residue` rc=0.

### ✅ AND `24EXAM-P1`'s ENFORCEMENT HALF IS LIVE AND IT WORKED — RECORD THIS, IT IS LISTED AS OPEN

`OPEN-FINDINGS`'s live `24EXAM-P1` row still reads *"enforced by no hook, no gate, no pre-commit"* and is
**`OPEN · OPERATOR`**, and `REPORT-EXAM-RESIDUE-g-rbk-b-2026-08-10.md` still closes with *"the enforcement
half is the work."* **Both are stale: it landed** (`7e7d600e`,
hardened at `e8d062ca`; `core.hooksPath = scripts/git-hooks`). **It refused my repair commit** — correctly,
loudly, with the four-step remedy in the refusal text — and I completed it with `--no-verify`, which is the
path the hook itself prints. The third incident's lesson was *"the detector worked and nothing ran it."*
This time something ran it, twice: once at orientation, once at the commit that would have buried it.

⚠️ **What it does NOT do is stop the residue happening** — this is the fourth (`g02h` live; `g04`
builder-reverted; `g-rbk-b` power-cut; this). The hook is a burial guard, not a survival guard; an
interrupted exam still strands its mutation in the working tree of whatever runs next.

---

## 1. What was built (committed at `43c5e069`, verified present at this HEAD)

Three operator-facing exits of `services/knowledge` took the seam, each on a **defer over whatever exit the
function takes**, never a wrapper per return:

| exit | file | shape |
|---|---|---|
| `OpenSealed` | `sealed_open.go:389` | signature widened to `(ss *SealedStore, err error)`; `defer` **registered first so it runs last**, after the teardown defer |
| `ReopenUnsealed` | `store.go:227` | signature widened to `(served *Store, err error)`; `defer` registered first |
| `SealedStore.ReopenCorpus` | `sealed_open.go:148` | one line **inside the existing defer**, after the recover, **before** the shred join |

Plus **one constant**, `roleMission = "WHAT THIS MISSION IS MADE OF"` (`engine_words.go`). `engineImageSentences`
is **untouched** — `CONTRACT` §3.1 forbids growing it and the sentence was already on it. The role is
`withheldEngineWords`'s **parameter**, which is not a fork of the seam.

**Why a third role, and it is a measurement and not an argument.** `CONTRACT` §3.5 says *"the role is the
CORPUS's, not the record's"*, reasoning from the single leak prover 113 measured (`corpus_index.go`, at the
boot). `G-SXS-a` then measured **three** leaking exits on **one** fixture, and two of them leak through
`carryRecord` — *"knowledge: reopen (unsealed): carry record: carry record: read source anchor: …"* — which is
the **RECORD**. All three exits read **both** halves of a mission, so either single-half role is a **lie on the
other half's page**, and telling the operator the wrong half of their mission is unreadable is exactly the
truthfulness defect §3.5 warns about. **This is a recorded disagreement with the contract, answered with a
measurement; the reviewer's row is owed either way.**

---

## 2. `CONTRACT` §6.1 — THE CALL SITES, AND HOW I KNOW THAT IS ALL OF THEM

**Eleven, measured at this HEAD.** The method was a **call-expression grep**, and here it is verbatim:

```sh
grep -rn "withheldEngineWords(" --include="*.go" services/ cmd/ | grep -v _test.go | grep -v engine_words.go
```

```
record_chain.go:102   roleRecord   InstallAnchorKey            ─┐
record_chain.go:691   roleRecord   VerifyRecord                 │
store.go:178          roleRecord   Store.Close                  │ EIGHT pre-existing,
store.go:435          roleRecord   Append                       │ gates/engine-words-seam
store.go:582          roleRecord   Query                        │
store.go:711          roleCorpus   Retrieve                     │
seal_corpus.go:269    roleCorpus   corpus checkpoint            │
seal_corpus.go:272    roleCorpus   corpus checkpoint (shred)   ─┘
store.go:227          roleMission  ReopenUnsealed              ─┐
sealed_open.go:148    roleMission  SealedStore.ReopenCorpus     │ THREE added by 24SPILL-P47
sealed_open.go:389    roleMission  OpenSealed                  ─┘
```

**WHAT THAT GREP CANNOT SEE, STATED BECAUSE §6.1 DEMANDS IT:**

1. ⭐ **An exit that leaks through a returned VALUE rather than an error.** `CorpusIndexCustody` returns
   `(CorpusIndexFinding, bool)` and **no error** (`H-b82-6`, still open, BUILDER lane). No seam can be greped
   for on a path that has no error to seam. `G-SXS-b` drives it and reads `Operator()`, which is the first arm
   in this family to look at a rendering that is not an error at all — but a finding it **declines to publish**
   is invisible to the grep and to the arm.
2. **A call site in another package that re-renders `knowledge`'s error.** The grep covers `services/` and
   `cmd/`; `cmd/scd/main.go:210` renders what it is handed, which is a **model** of the last hop and not the
   hop (`H-r83-1`).
3. 🚨 **It cannot tell code from prose** (r79's law). Here it happens to be a call expression with an open
   paren, so a comment quoting the idiom would be a false positive — there are none in the output above,
   checked by eye — but a grep is not what establishes the class.

**WHAT DOES establish the class is `G-SXS-b`, and it is the reviewer's instrument, not mine:** `go/ast` over
`services/knowledge`'s non-test files, enumerating **exported error-returning exits**, cross-checked against
the arm's own `drivenExits` list so a name pointing at nothing is caught (r83 §5.3 found exactly that in its
own draft). It is deliberately narrower than the claim in precisely the way (1) names.

---

## 3. `CONTRACT` §6.2 — WHICH READ INSIDE THE BOOT WENT ON THE SEAM

**Neither. The OUTERMOST return of `OpenSealed` did**, and §6.2 asks for that to be said plainly, so:
`corpusIndexSeamOpen` (`seal_corpus.go:412`) and `corpusIndexSeamPromotion` (`sealed_open.go:263`) —
the two seams that compose the *same* `fts5Rebuild` failure — **were not touched.** The defer at
`sealed_open.go:389` is the whole fix at that exit.

**The consequence §6.2 asks about, and it is the reason:** a seam on the composition would have covered the
composition. The property this unit exists to assert is *"whatever exit this function takes, the operator gets
this appliance's words"* — and **only a defer says that**. `24COST-P1` paid for the other spelling once
already: a destruction enumerated per-exit is short by whichever exit is added next. **§5 below is what that
costs when you get it wrong, measured rather than argued.**

**One consequence that is NOT free, and it is recorded in the fix's own comment:** `fts5Rebuild`'s error
reaches `takeCorpusIndexCustody`'s refusal through **`%s`, not `%w`** — so before this fix the engine's cause
was in the **text** and **not reachable through `Unwrap`**. The seam at the exit is what makes it reachable,
which is why Q5's firing count for `OpenSealed` is 4 and not 0. A seam at the composition would have left that
`%s` where it is.

---

## 4. `CONTRACT` §6.3 — YES, THE PROMOTION HALF CHANGED

`SealedStore.ReopenCorpus` is seamed (`sealed_open.go:148`). Prover 113 cleared the promotion as fail-closed
(0 of 14 damaged staging artefacts accepted) **but its refusal carried the same sentence**, and `G-SXS-a`
measured it: `knowledge: reopen: carry record across reopen: carry record: read source anchor: database disk
image is malformed (11)`, 4 of 13 pages. This is `RULING-H1-SCOPE` (a) — the front door — by name.

🚨 **AND THE PLACEMENT IS LOAD-BEARING, WHICH IS THE SHARPEST THING THIS FIX LEARNED.** The seam sits **after
the recover and before the shred join**. `withheldEngineWords` **REPLACES** a message rather than editing it,
so at the **bottom** of that defer one engine sentence anywhere in the reopen's own error would **DELETE** the
shred's verdict — *"the promoted plaintext corpus SURVIVED its shred, the mission's content is readable in the
clear on durable storage"* — which is this appliance's own words about the operator's most urgent fact. That is
`24COST-P1`'s lesson (a fail-closed path losing the thing the seal exists for) arriving through a different
finding's fix.

⚠️ **The same property read in the other direction is a hole and it is `H-b84-3` below:** because the seam is
*before* the join, an engine sentence entering `err` **from the shred path** is never seamed. `ShredCorpusFile`
is file I/O and speaks `os`/syscall, not sqlite, so nothing leaks there today — but that is a fact about
`ShredCorpusFile`, not a property, and no arm asserts it.

---

## 5. `CONTRACT` §6.4 — THE OWED MUTANT, **MEASURED ON THIS TREE, NOT PROPOSED**

> **`g-sxs-a-the-seam-is-a-return-and-not-the-exit`** — delete `OpenSealed`'s defer and put the seam on the
> one return the damage actually takes:
>
> ```go
> -	defer func() { err = withheldEngineWords(roleMission, err) }()
> ...
> -		return nil, errors.Join(err, cerr, serr, scratchErr)                              // :536
> +		return nil, withheldEngineWords(roleMission, errors.Join(err, cerr, serr, scratchErr))
> ```
>
> (The named returns stay. `(ss *SealedStore, err error)` compiles perfectly with nothing referring to them —
> the same property `g-sxs-a-the-boot-comes-off-the-seam` relies on.)

**MEASURED AT `db2dfa30`, applied and then reverted:**

```
$ go build ./...                                              BUILD_OK
$ go test -tags gate -count=1 -p 1 -timeout 1800s ./gates/sealed-exit-seam/
ok  	superconductor/gates/sealed-exit-seam	82.570s        <-- ALL FOUR ARMS GREEN
```

⭐ **THE ARMS CANNOT SEE IT BECAUSE THE EXITS ARE A CLASS AND THE EXIT *PATHS WITHIN AN EXIT* ARE A SAMPLE.**
`G-SXS-b` censuses the package's exported exits by parsing — a genuine class. But the *act* is one two-byte
cell-count inflation, and **every one of the 13 pages it damages leaves `OpenSealed` through the same
`checkSealedMission` return at `sealed_open.go:536`.** `OpenSealed` has **six** returns. Seam that one and Q1
is satisfied, Q5 still counts its 4 firings with the cause reachable, Q6's three refusals are unchanged, Q3's
schema floor is untouched. This is r82's law — *a census is a class in one axis and a sample in the other* —
arriving at 90 degrees to where `24SPILL-P47` filed it: **P47 is about a class of exits; this is about a class
of paths, inside one exit, and it is the same defect.**

🚨 **AND A REAL PERSON SHIPS IT BECAUSE THE FILE ALREADY CONTAINS THAT EXACT SHAPE, TWO SCREENS UP.**
`sealed_open.go:488` is `return nil, errors.Join(unopenableSealedMission(sealedPath, err), serr, derr)` — a
**hand-installed per-return seam**, on one return, installed by `24SPILL-P36` after it measured that one
return leaking `database disk image is malformed: malformed database schema … (11)` verbatim. So the diff
reviews as *"spell it the way the function already spells it, one screen up"*, it is smaller, it needs no
signature change, and the gate says yes. **This function's own history IS the defect: per-return seams get
installed one finding at a time, one return at a time, and `24SPILL-P47` is the bill for the previous three.**

⚠️ **THE RESIDUAL, NAMED RATHER THAN CLAIMED.** What I measured is **blindness** — the gate is green over the
mutant. I did **not** measure a live leak through one of the other five returns at this HEAD:
`sealed_open.go:473` (`OpenSealedDB` failed) is the interesting one, and reading `seal_db.go:912–938` its
error sources are appliance-worded (`unreadableStoreRefusal`, the certification refusals), so it probably
carries no engine sentence **today**. That is a fact about `OpenSealedDB`'s current spelling, not a property —
and it is precisely the fact a future edit changes without anyone noticing, which is the whole argument for the
defer. **A mutant that demonstrates blindness is worth writing even when the latent leak is latent.**

---

## 6. Gates, and the exact commands

```
$ ./scripts/mutants.sh --exam-residue                     RED at orientation (§0), rc=0 after the repair
$ git checkout 3a409cec^ -- services/knowledge/sealed_open.go
$ git diff 3a409cec^ --stat                               (empty — byte-identical tree-wide)
$ go build ./cmd/scd                                      BUILD_OK
$ go vet ./services/knowledge/                            rc=0
$ git commit --no-verify …                                db2dfa30   (the hook refused the plain commit — §0)
$ go test -tags gate -count=1 -p 1 -timeout 1800s ./gates/sealed-exit-seam/
  ok  	superconductor/gates/sealed-exit-seam	81.803s
$ sh scripts/mutants.sh --exam-clear --dismiss 3a409cec…  clean point = db2dfa30
$ ./scripts/mutants.sh --verify-applies gates/sealed-exit-seam
  all 7 recorded mutant(s) in gates/sealed-exit-seam still apply
```

**The unit's own measurement, from `TODO-sealed-exit-seam.md` at `43c5e069` (quoted, not re-run):** `ok
82.318s`, **26 seam firings**, **13/13 pages refused**, **0 leaks** — against the gated baseline at `18d30852`
of 3 leaking exits × 4 of 13 pages.

⚠️ **I did NOT re-run the full tree.** `TODO-sealed-exit-seam.md` records, measured twice, that
**a full-tree `go test -tags gate ./gates/...` DESTROYS uncommitted working-tree edits** (`gates/D0`/`gates/wire`
bind and boot a clone and restore the tree) and leaves `git status` clean over the loss. Given §0 — a pass that
began by discovering a *different* silent-loss incident, and §5 which required an uncommitted edit — running it
was the wrong risk. **This is a stated gap, not a claim of coverage.**

---

## 7. `## HOLES`

### `H-b84-1` — 🚨 A UNIT'S REPORT CAN BE MARKED `[DONE]` IN A COMMIT THAT DOES NOT CONTAIN IT, AND NOTHING LOOKS

The whole reason for this file. `43c5e069` committed the fix, committed the TODO, and the TODO said
*"8. **[DONE]** `REPORT-sealed-exit-seam-builder.md` incl. `CONTRACT` §6's four obligations and `## HOLES`"* —
and the report is in **no commit**. The reviewer opened its mutant pass with the builder's `## HOLES`
**missing** and had no way to know: `git status` was clean, the gate was green, the TODO said done.

⭐ **THIS IS `24EXAM-P1`'s CLASS WITH NO MUTANT IN IT.** The residue detector exists because a mutation can
survive an interrupted pass; **nothing detects that a pass's highest-value deliverable did not survive it.**
`PROMPT-BUILD.md` §7 calls `## HOLES` *"the highest-value thing you produce and the only signal the reviewer
cannot get any other way"*, and it is the one artefact with no check on it — no hook, no gate, no `drive.sh`
step. **The cheapest honest fix is the one that worked for the residue:** a check that refuses to hand a unit
to the reviewer while `gates/<unit>/` has arms, a green run, and no `REPORT-<unit>.md` in `HEAD`. **OPERATOR
lane** — it is loop machinery, and I will not build a check that grades my own lane's output without the
reviewer authoring it.

### `H-b84-2` — WHAT THE FIXING BUILDER FOUND AND DID NOT COMMIT IS GONE, AND §6.4 IS WHERE IT SHOWS

`CONTRACT` §6.4 asks for *"one defect these arms could not see, **that you found while fixing this**"*, and
notes *"the best mutant of this unit will be the builder's — the last two were."* §5's mutant is measured on
this tree and I stand behind it, but it was found by **reading the committed fix**, not by writing it. If the
original pass found a different and better one, it died with the report. **Named so the reviewer weighs §5 as
what it is.**

### `H-b84-3` — `ReopenCorpus`'s SEAM IS BEFORE THE SHRED JOIN, SO THE SHRED PATH IS OUTSIDE IT

§4 above. Load-bearing in the direction it was chosen for, unasserted in the other. Nothing leaks today
because `ShredCorpusFile` speaks `os` and not sqlite — a fact about a function, held by nothing. ⚠️ **And note
its sibling:** prover 114's `24SPILL-P48` is the *same line* read a third way (the seam **replaces**, so it
destroys the unwinding report). One line, three properties, one of them now filed. **REVIEWER lane, and it is
already at the head of the queue as P48.**

### Carried forward, unresolved, from the passes this unit sits on

- **`H-b82-6`** — `CorpusIndexCustody` returns `(CorpusIndexFinding, bool)` and **no error**. Driven by
  `G-SXS-b`, `Operator()` read — but a finding it **declines to publish** is invisible to every census.
  BUILDER lane, still open, and §2 (1) above is the same hole seen from the grep's side.
- **`H-b83-1`** — `SealedStore.Close` refuses with the engine's cause reachable on **0** pages, so it cannot
  serve a fired-seam oracle. Confirmed independently by r83 on a different fixture (4 refusals, 0 causes).
  No arm depends on it. Closed as a hole, kept as a fact.
- **`H-b83-2`** — `Store.Retrieve` refused on **0 of 13** pages in this unit's fixture (3 of 28 in the r82
  probe's). ⭐ **An arm grading the seam through the citing path alone would have had no domain at all and
  would have looked exactly as green.**
- **THE DURABLE STAGING PATH** between `ingest.sh`'s write and `ReopenCorpus`'s read is **still unopened, four
  passes running.** r83 deferred it with a reason and said so rather than letting the deferral look like
  coverage. It is a poisoned-artefact *window* and not a damaged-image question; `os.Rename` promotion vs.
  `ReopenCorpus` re-resolving the **name**, and `wal_checkpoint(TRUNCATE)` on the clean-success path, are the
  reading-level starting points. `24SPILL-P45` occupies part of it. **PROVER lane.**
- **`H-p114-1`** (prover 114, a question and not a finding): is `cmd/scd/main.go:516`'s unsealed reload meant
  to accept an **unattested** corpus artefact? Measured: `ReopenUnsealed` refused **0 of 17** damaged incoming
  artefacts. This unit seamed that exit's **words** and says nothing about its **judgement**.

---

## 8. What I think is wrong in `GATES.md` / `CONTRACT.md`

**One thing, and it is §3.5.** *"AND THE ROLE IS THE CORPUS'S, NOT THE RECORD'S"* is **false on this unit's own
fixture**, and the unit's own `G-SXS-a` is what falsifies it: two of the three leaking exits leak through
`carryRecord`, which is the record. The contract reasoned from prover 113's single measured leak and
generalised one page too far. The fix answered it with `roleMission` and said so in the code
(`engine_words.go`, 15 lines of comment naming §3.5 and the measurement that contradicts it).

⚠️ **I am not asking for the arm to change** — §3.5 correctly pins no role string, and it should not start.
**I am asking for the change-log row**, because §3.5 as written instructs the next author to spell a role that
this unit measured to be wrong, and `CONTRACT` change logs are the only place that correction can live. **The
reviewer lands it; a builder's pen on that file is gate-writing.**

---

**Nothing in `gates/` was written, edited or added by this pass.** `git diff 39125e6b..HEAD --stat -- gates/`
is empty. The one product file this pass touched was restored byte-identical to its pre-mutant state and the
`§5` experiment was reverted before the commit that carries this report.
