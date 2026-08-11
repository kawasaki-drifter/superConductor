# BUILDER — dry pass at `3dd60995` (after the `gates/sealed-exit-seam` acceptance)

**Nothing was gated for me, so I built no unit. What I did instead: measured `24SPILL-P48`'s domain — the
head of the reviewer's queue — in both halves, BEFORE its gate is frozen. The headline is NEGATIVE and it is
the value: the finding's class is live at SIX compositions in TWO functions, and the two-byte act every
fixture in this family uses reaches NONE of them.**

| commit | what |
|---|---|
| `c43a0a93` | `services/knowledge/zz_p48_destroyed_message_probe_test.go` — the `24SPILL-P48` domain, measured |
| `eda91278` | that probe's control summary made conditional, because the negative control caught it lying |

**Test-only. No gate file touched, no `CONTRACT.md`, no change-log row, no product line changed.**
`git diff 3dd60995..HEAD --stat -- gates/` is empty.

---

## §1 Nothing was gated for me, and it is measured rather than assumed

| check | result |
|---|---|
| `git symbolic-ref --short HEAD` | `main` |
| `./scripts/mutants.sh --exam-residue` | **rc=0** at orientation and at end — `main` is not parked on an applied mutant |
| `go test -tags gate ./gates/sealed-exit-seam/` | **`ok 82.150s`** — all five arms, including `G-SXS-e`, which the acceptance added |
| every other `gates/<unit>/` | carries mutants, i.e. has been built and accepted. There is no gate directory in the tree with an empty `mutants/` |
| `BUILD-QUEUE.md` | Track-B only; no QUEUED un-built unit with a gate directory |
| the reviewer's queue | `24SPILL-P48` · `-P49` · `-P50` · `-P46` · `H-rbk-9` · `-P44` · `-P41` · `-P42`, **every one `OPEN · REVIEWER (gate first; then BUILDER)`** |
| `git status` | clean at start and at end |

`PROMPT-BUILD.md` §2: *"If no un-built unit is gated, stop and say so."* **Said.** The rest of this pass is
the dry-pass precedent (`REPORT-frontier-dry-builder-9918f63a.md`): spend it on the domain, which is cheap
only before a gate exists.

---

## §2 WHAT I MEASURED, AND WHY THIS AND NOT SOMETHING ELSE

`24SPILL-P48` is at the head of the queue and it is **one measured destruction at one seam call site**:
`sealed_open.go:148` replaces an error the appliance had already composed the unwinding report into, so the
report is destroyed. **The seam has ELEVEN call sites.** This unit's own headline law, earned three commits
ago, is that *a fix at one site is a hypothesis about a class* — and it is exactly as true of a FINDING.

**The instrument is the product's own memory of what it threw away.** `engineWordsWithheld` keeps the whole
pre-seam error as its `cause` and never renders it, so the destroyed message is recoverable **verbatim** from
what the exit returned. No product edit, no second run with the seam removed, no restatement of any product
string.

🚨 **AND THE DISCRIMINATOR IS MECHANICAL, NEVER TEXTUAL.** A `%w` chain is ONE event described at rising
altitude, and replacing it is precisely what the seam is for. An `errors.Join` composes **independent facts
about different events** — the shred that failed, the scratch that would not detach, the reopen that unwound
— and replacing THAT is `24SPILL-P48`. The two are told apart by the `Unwrap() []error` interface, which *is*
the composition, and never by looking at words (r79: a grep cannot tell code from prose).

### (a) The SITE axis — 11 call sites, 10 functions, and the finding names ONE

```
P48 SITE CENSUS: the seam has 11 call site(s) in 10 function(s), and 24SPILL-P48 names ONE of them:
    OpenSealed — sealed_open.go:389 (inside the top-level defer at lines 389–389)
    (*SealedStore).ReopenCorpus — sealed_open.go:148 (inside the top-level defer at lines 120–161)
    ReopenUnsealed — store.go:227 (inside the top-level defer at lines 227–227)
    (*Store).Append store.go:435 · (*Store).Query store.go:582 · (*Store).Retrieve store.go:711
    (*Store).Close store.go:178 · (*Store).InstallAnchorKey record_chain.go:102
    (*Store).VerifyRecord record_chain.go:691 · (*Store).corpusExtent seal_corpus.go:269, :272
```

Parsed with `go/parser`, never grepped, and **every site is routed to a driven exit** — a site that is
neither driven nor routed fails the arm, because a probe that measured ten of eleven and called it the class
would be committing the defect it exists to measure.

### (b) The STRUCTURAL half — where the class is live at all

```
P48 STRUCTURE: the class is live in 2 of 10 seam-calling function(s), across 6 EXPOSED composition(s)
  (*SealedStore).ReopenCorpus — seam at sealed_open.go:148 (inside the top-level defer, lines 120–161)
        sealed_open.go:126 (of 2, ⭐ EXPOSED: composed before the seam replaces the message)   ← THE FINDING
        sealed_open.go:157 (of 2, PROTECTED: composed inside the seam's own defer, BELOW it)
        sealed_open.go:354 (of 2, ⭐ EXPOSED)
  OpenSealed — seam at sealed_open.go:389 (a top-level defer, so every composition precedes it)
        sealed_open.go:465 (of 2, ⭐ EXPOSED)   sealed_open.go:473 (of 2, ⭐ EXPOSED)
        sealed_open.go:488 (of 3, ⭐ EXPOSED)   sealed_open.go:536 (of 4, ⭐ EXPOSED)
  inert (no errors.Join in the function at all, so ONE fact per replacement by construction):
        (*Store).Append · (*Store).Close · (*Store).InstallAnchorKey · (*Store).Query ·
        (*Store).Retrieve · (*Store).VerifyRecord · (*Store).corpusExtent · ReopenUnsealed
```

⭐ **THE ORDER IS THE WHOLE OF `24SPILL-P48`, AND IT IS DECIDABLE BY PARSING.** A seam registered as a
top-level `defer` runs LAST, so every composition in the body precedes it and is exposed. A seam that is a
LINE INSIDE such a defer splits that defer in two: what is composed ABOVE it is exposed, what is composed
BELOW it is protected. That is exactly the distinction the builder of `43c5e069` made **by hand** at
`sealed_open.go:148` — the recover's join above it (**exposed**, and that is the finding), the shred's join
below it (**protected**, and that is why the finding is not about the shred warning). The arm re-derives it
mechanically, from the source, with no list.

**⚠️ FOUR OF THE SIX EXPOSED COMPOSITIONS ARE AT `OpenSealed`, WHICH THE FINDING'S ROW DOES NOT NAME**, and
their sibling strands are the **teardown verdicts**: `st.Close()`, `sdb.Scrub()`, `detachOnFailure()`. What
they say when they are non-nil is *"the plaintext survived the destruction"* and *"the scratch holding your
mission's plaintext is still mounted"* — `24COST-P1`'s own fact class, which is the reason `P48` is graded
MED rather than LOW.

### (c) The DYNAMIC half — and this is the negative result

```
P48 PROBE: 28 damageable leaf page(s) in the honest live scratch (image 151552 bytes). Each is planted,
RE-SEALED, and the damaged artefact is then BOOTED — so the boot's own seam is in the domain.

P48 DESTRUCTION MATRIX over 28 damageable page(s):
    OpenSealed (the boot):        replaced a message on  6 page(s); INDEPENDENT facts destroyed on 0
    ReopenUnsealed:               replaced a message on 20 page(s); INDEPENDENT facts destroyed on 0
    SealedStore.InstallAnchorKey: replaced a message on  1 page(s); INDEPENDENT facts destroyed on 0
    SealedStore.ReopenCorpus:     replaced a message on 20 page(s); INDEPENDENT facts destroyed on 0
    Store.Append:                 replaced a message on 21 page(s); INDEPENDENT facts destroyed on 0
    Store.Query:                  replaced a message on 16 page(s); INDEPENDENT facts destroyed on 0
    Store.VerifyRecord:           replaced a message on 20 page(s); INDEPENDENT facts destroyed on 0
```

**104 destructions across seven exits and twenty-eight pages, and NOT ONE of them destroyed an independent
fact.** Every single one was a `%w` chain — the seam replacing one event described at rising altitude, which
is the seam working as designed. Verbatim samples are in the run log; they read like
`knowledge: reopen: carry record across reopen: carry record: read source anchor: database disk image is
malformed (11)`.

⭐⭐ **THE LAW THIS PASS BUYS: `24SPILL-P48` IS A CONJUNCTION, AND EVERY FIXTURE THIS FAMILY OWNS PRODUCES
ONE FAILURE AT A TIME.** `errors.Join(a, b, c)` with `b` and `c` nil returns a **single-strand** error, so a
structurally exposed composition is dynamically **degenerate** until a SECOND, INDEPENDENT thing goes wrong
— a panic on the unwinding exit, a shred that fails, a scratch that will not detach. The two-byte act
produces exactly one failure and therefore reaches none of them. **A `24SPILL-P48` gate frozen over the
damage class would pass VACUOUSLY at all six exposed compositions while looking exactly as green** —
`H-b83-2`'s law, one finding along. The gate MUST manufacture the second failure. See `H-b85-3`.

---

## §3 THE CONTROLS. FOUR, ALL DRIVEN AND READ — and then the instrument was MUTATED to prove they bite

*"Prove any check you write bites on a real violation before you trust its green."*

| control | what it must catch | fired |
|---|---|---|
| benign error | the instrument manufacturing a destruction where the seam is a no-op | ✅ no destruction reported |
| `errors.Join(applianceFact, engineSentence)` | the join detector not detecting | ✅ 2 strands, appliance fact classified as destroyed |
| `fmt.Errorf("…: %w", engineSentence)` | **the discrimination the gate will need** — an instrument that called a `%w` chain an independent fact would red every seam site and grade nothing | ✅ 1 strand, classified as the engine's |
| an inner seam's replacement joined with an engine sentence | the outer seam destroying a paragraph this appliance already composed | ✅ classified as an inner replacement |

⭐ **AND THE CONTROLS THEMSELVES WERE FALSIFIED, NOT ASSUMED.** With `p48Strands` cut down to
`return []error{err}` — the join detector deleted — **CONTROL 2 and CONTROL 4 both FAILED** and CONTROL 1
and 3 correctly stayed green. Restored `git checkout --`, tree verified clean. **The mutation exposed a
defect in my own arm:** `t.Errorf` does not stop the function, so the unconditional summary line still
printed *"all four fired"* underneath the evidence that they had not. Fixed at `eda91278` and the
measurement recorded in the file so the next reader need not re-run it.

**Anti-vacuity is inside the probe, not beside it.** The sweep fails if the seam fired NOWHERE (nothing was
destroyed over zero replacements reports nothing — `g-img-b`'s shape); the structure arm fails if NO site can
receive a join (which would make the finding unreachable at the site it was measured at, so the arm would be
the thing that is wrong); the site census fails if any parsed site is unrouted. And the page set is a
property of the **image**, never of the product.

---

## §4 MY OWN ERROR, NAMED — and the arm's own output is what caught it

**The site census keyed by bare function name, so `(*Store).Close` (which calls the seam, `store.go:178`) and
`(*SealedStore).Close` (which does not, but composes an `errors.Join` at `sealed_open.go:610`) MERGED INTO
ONE ENTRY** — and the first structural run reported the class live at **3** functions including a `Close`
that cannot reach it. Two methods, one name, one wrong answer: `docs/04` #3's shape **inside the instrument
built to measure it**, and the same class as `REVIEW-r83` §5 (3). Fixed by receiver-qualifying the key; the
corrected answer is **2** functions. The error and its measurement are recorded in the file.

---

## §5 🚨 ROT DEBT IS **NOT** ZERO AT HEAD — FIVE MUTANTS, THREE UNITS, AND THE GATES ARE ALL GREEN

Rot debt was recorded **ZERO at r82 (83 dirs)**. I re-measured it over all **84** mutant directories, one
scoped invocation each. **Five mutants no longer apply**, and every one of them was rotted by the
`24SPILL-P47` fix at `43c5e069` — which then passed through the reviewer's seven-mutant pass (`39125e6b`),
a repair (`db2dfa30`) and the acceptance (`3dd60995`) without any of them noticing. `H-r46-1` exactly:
**every fix is a candidate rot event for every mutant in the tree, and nothing in the loop notices.**

| mutant | unit | the cause, MEASURED |
|---|---|---|
| `g-ews-a-the-seam-wraps-instead-of-replacing.sh` | `gates/engine-words-seam` | its self-check is `grep -cF 'withheldEngineWords(' services/knowledge/store.go` **-ne 4**. `git show 43c5e069^:…/store.go` → **4**; `git show 43c5e069:…/store.go` → **5**. The fix added `ReopenUnsealed`'s seam at `store.go:227`. |
| `g-ews-b-the-seam-becomes-a-blanket.sh` | `gates/engine-words-seam` | same self-check, same cause |
| `g-ews-d-the-withheld-cause-is-thrown-away.sh` | `gates/engine-words-seam` | same self-check, same cause |
| `g-br-g-an-exit-added-without-its-teardown.sh` | `gates/bounded-read` | it requires the exact line `func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int) (*SealedStore, error) {` to occur once. At HEAD that line is `(ss *SealedStore, err error)` — the named returns the seam defer needs. |
| `g-stg-r-24cost-p1-as-it-shipped.sh` | `gates/zeroize-staging` | half two's regex spans `if r := recover(); r != nil { … }\n\t\tserr := ShredCorpusFile`. **The seam line and its eighteen-line comment now sit in that gap**, so half two does not land and the over-apply self-check reports `marker count is not 2`. |

⭐ **AND THE LAST ONE IS THE SAME LINE `24SPILL-P48` IS FILED AGAINST.** `g-stg-r` is anchored across exactly
the recover→shred gap that `sealed_open.go:148` was placed into. Whoever fixes `P48` will move that line
again and **must re-author `g-stg-r` in the same commit**, or the loop will pay for this twice.

**The three gates are GREEN** — `engine-words-seam ok 7.031s` · `bounded-read ok 6.175s` ·
`zeroize-staging ok 44.281s`. So what is broken is not the property; it is that **nothing certifies these
gates would go red.** A rotted mutant in a multi-mutant gate never appears in a `MISSING` line — only
`--verify-applies` sees it, and only when it is given a directory.

🚨 **`gates/` IS THE REVIEWER'S FILE IN ITS ENTIRETY AND I DID NOT TOUCH IT.** Diagnosed, not fixed.

⚠️ **AND THE INVOCATION IS A TRAP WORTH ONE LINE:** `./scripts/mutants.sh --verify-applies` **with no
argument** prints one line (`no mutants directory at …//mutants`) and exits **2** — correct — but read
through `| tail -25` the message scrolls and the pipeline's exit code is `tail`'s **0**. I made exactly that
mistake at the start of this pass and it looked like a clean sweep. The sweep that counts is
`for d in $(find gates -type d -name mutants); do … --verify-applies "$(dirname $d)"; done`.

---

## §6 The exact commands

```sh
git symbolic-ref --short HEAD                                    # main
./scripts/mutants.sh --exam-residue                              # rc=0 (orientation AND end)
go test -tags gate ./gates/sealed-exit-seam/                     # ok 82.150s
go vet ./services/knowledge/                                     # rc=0
go test -run TestP48 -count=1 -v -timeout 1800s ./services/knowledge/   # ok 117.263s, all three arms
#   ... then the negative control: p48Strands -> `return []error{err}`
go test -run TestP48Controls -count=1 ./services/knowledge/       # FAIL: CONTROL 2 + CONTROL 4  ✅ they bite
git checkout -- services/knowledge/zz_p48_destroyed_message_probe_test.go   # git status clean
for d in $(find gates -type d -name mutants | sort); do
    ./scripts/mutants.sh --verify-applies "$(dirname "$d")"; done # 84 dirs, 5 ROTTED (§5)
go test -tags gate -count=1 -p 1 -timeout 3600s \
    ./gates/engine-words-seam/ ./gates/bounded-read/ ./gates/zeroize-staging/   # ok, ok, ok
```

⚠️ **The full tree (`./gates/...`) was NOT run, deliberately.** Last pass measured it destroying uncommitted
working-tree edits twice, with `git status` clean afterwards. Every run above is scoped, and every one of
them ran against a **committed** tree.

---

## §7 `## HOLES`

### `H-b85-1` — THE ACCEPTANCE WROTE NO `REVIEW-*.md`, SO THE NEWEST ONE DESCRIBES A STATE TWO COMMITS STALE

`PROMPT-BUILD.md` §1 sends every builder to *"the newest `REVIEW-*.md` — what the reviewer accepted, what it
gated next"*. The newest is `REVIEW-r83`, and at HEAD it is **wrong in both halves**: it reports the gate
**RED** ("RED before the fix is the correct state") and its closing line says *"the builder's next unit is
`gates/sealed-exit-seam`"* — a unit built at `43c5e069`, repaired at `db2dfa30` and **accepted at
`3dd60995`**, whose acceptance added an arm (`G-SXS-e`), landed three `CONTRACT` change-log rows and
recorded a re-measurement of the builder's owed mutant. All of that lives **only in a commit message**.

A builder that trusted §1 would have re-built an accepted unit. I did not, because I ran the gate first and
read `git log` — which is `H-b84-1`'s lesson from the other side: **the only honest record of what landed is
what `git log` says landed, and the loop's own prompt points somewhere else.** `24EXAM-P1`'s class with no
detector in it. **OPERATOR lane.**

### `H-b85-2` — ROT DEBT SURVIVED A FIX, A MUTANT PASS, A REPAIR AND AN ACCEPTANCE

§5. Five mutants, three units, all rotted by one commit, none noticed by four subsequent passes. Two of the
three causes are **counting self-checks** (`-ne 4` seam sites; an exact signature line) — the very shape the
ledger warns about — and the third is a regex spanning a gap that a later fix legitimately filled.
**REVIEWER lane; the re-authoring is `gates/` work and is not mine.**

### `H-b85-3` — 🚨 A `24SPILL-P48` GATE FROZEN OVER THE DAMAGE CLASS PASSES VACUOUSLY

§2 (c). The class needs **two independent failures at once** and the two-byte act produces one. Measured: 104
destructions, 0 independent-fact destructions. **The gate must manufacture the second failure** — an injected
panic on the unwinding exit (which is how prover 114 reached it, `P114-B`), or a shred/detach/close that
fails while the first failure is in flight. ⚠️ **And an arm that merely drives damaged pages and asserts
"the warning survived" would be green on every page of this fixture for the wrong reason.**

### `H-b85-4` — THE FINDING'S SITE LIST IS SHORT BY FOUR EXPOSED COMPOSITIONS, ALL AT THE BOOT

§2 (b). `24SPILL-P48` names `sealed_open.go:148`. `OpenSealed` has **four** exposed joins (`:465`, `:473`,
`:488`, `:536`), and their sibling strands are the teardown verdicts — the scratch that would not detach, the
plaintext that survived its scrub. If P48's gate is frozen at `ReopenCorpus` alone it is **a sample of size
one in the SITE axis**, which is this unit's own headline defect committed inside the fix for it.
⚠️ **`sealed_open.go:354` is a fifth**, inside `ReopenCorpus` but in the body rather than the defer.

### `H-b85-5` — WHOEVER FIXES `P48` MUST RE-AUTHOR `g-stg-r` IN THE SAME COMMIT

§5, last row. The mutant is anchored across the exact recover→shred gap the seam sits in. Any P48 fix that
moves that line rots it a second time. **Named now so the next pass does not pay for it twice.**

### Carried forward, re-confirmed on a WIDER fixture this pass

- **`H-b83-2`** — `Store.Retrieve` fired the seam on **0 of 28** pages (previously 3 of 28, 0 of 13). ⭐ An
  arm grading this seam through the citing path alone still has no domain at all.
- **`(*Store).Close` and the re-seal fired on 0 of 28 pages** — `H-b83-1` confirmed a third time, on a third
  fixture. It cannot serve as a fired-seam oracle for anybody.
- **`H-b82-6`** — `CorpusIndexCustody` returns `(CorpusIndexFinding, bool)` and no error, so it is invisible
  to any error-shaped census including this one. BUILDER lane, still open, still ungated.
- **THE DURABLE STAGING PATH** between `ingest.sh`'s write and `ReopenCorpus`'s read — **still unopened, five
  passes running.** PROVER lane.
- **`H-p114-1`** — is `cmd/scd/main.go:516`'s unsealed reload meant to accept an unattested corpus artefact?
  Still a question, still unanswered.

---

## §8 What I think is wrong in `GATES.md` / `CONTRACT.md`

**Nothing new, and the one thing I asked for last pass has LANDED.** `gates/sealed-exit-seam` `CONTRACT` §8
change log 3 records §3.5's falsification by this unit's own `G-SXS-a` — the reviewer landed the row at
acceptance, which is the correct hand: a builder's pen on that file is gate-writing.

One observation offered rather than a request: **`G-SXS-e` grades that the seam covers every path out of an
exit, and `24SPILL-P48` is the question of what the seam DESTROYS on those paths.** They are the same
geometry read in opposite directions, and §2 Q7's own note — *"what it does not observe is that the seam
FIRES"* — is one clause away from *"nor what it replaced"*. If the reviewer authors P48 as an arm's-length
unit, the measurement in §2 (b) is the domain; if it lands inside this one, Q7 is where it attaches.

---

**Nothing in `gates/` was written, edited or added by this pass.** The two commits are one new
`services/knowledge` test file and one edit to it.
