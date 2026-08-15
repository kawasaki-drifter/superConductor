# REPORT — `24TRIP-P21` / `G-CPB`: the byte the census judged against itself

**Gate:** `gates/citation-position` (authored r135). **Under exam:** `scripts/citations.sh`.
**HEAD at start:** `55dcfc52`. **Landed:** `46eae093` (the fix) + `a6171336` (the TODO) + this file.
**Nothing under `gates/` was written, edited, or moved.**

**Every literal id-shaped token in this file has a ledger row** — checked mechanically before the file was
written, because `REPORT-*.md` is inside the census's own scan window. The probe's fixture ids have no rows
and are therefore masked here as `24EXAMPLE-PN`, which is deliberately not id-shaped (verified against the
frozen shape by run, not by eye). This is `REPORT-24TRIP-P20-builder.md` HOLE 7 and `REVIEW-r135` §5 error 5,
and it is one round old.

---

## 1. WHAT I BUILT — one line of the recogniser, and nothing else

`idsOn` decides whether an id-shaped match is a citation by asking what sits either side of it. At the first
byte of a line nothing sits before it, and **asking for that byte by index does not answer "nothing"**:

```
$ echo x | awk '{ s="ABC"; printf "[%s]\n", substr(s,0,1) }'    → [A]
$ echo x | awk '{ s="ABC"; printf "[%s]\n", substr(s,-1,1) }'   → [A]
$ awk --version                                                  → awk version 20200816
```

`substr(line, start - 1, 1)` at `start == 1` is `substr(line, 0, 1)`, which on this host returns **the first
byte of the line** — for a column-1 citation, the id's own leading digit. **The token was judged as though a
word character preceded it, because the character it was judged against was itself**, and it was discarded.

The fix asks only when there is a byte to ask about:

```awk
before = ""
if (start > 1) before = substr(line, start - 1, 1)
if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {
```

`wordchar("")` already returned 0. **That is the whole reason the trailing side has always been right** — an
index *past* the end genuinely does return the empty string — so the two sides are now one rule rather than
two accidents. The boundary test itself is untouched.

**I grepped for siblings before calling it one line.** The backward-indexing shape appears exactly once in
the script. The one other `- 1` (`substr(s, 1, p - 1)`, in the ledger row parser) is a *length*, not a
position, and is guarded by `p > 0`.

**The fix is in the extractor, not in the reporter.** The anti-vacuity floor counts the distinct ids this
function returns, so a fix that taught the reporter about column 1 and left the counter blind would answer
`CANNOT ANSWER` over a fully routed tree. That is the contract's §5 mutant 7 shape and it is the reason the
edit is where it is.

## 2. I PROVED THE FIX BITES BEFORE I TRUSTED ITS GREEN — both directions, and the cheap green refused

A constructed tree (60-row ledger, 25 resolving mid-line background citations), one probe line changed
between runs, the census exit code captured **from the census and not from the tail of a pipe**:

| probe line | want | got |
|---|---|---|
| ghost at column 1 | UNROUTED, exit 1 | **UNROUTED …:2, violations=1, exit 1** |
| same ghost, one leading space | UNROUTED, exit 1 | **identical answer, exit 1** |
| ghost preceded by `X` | not cited, exit 0 | **cited=25, violations=0, exit 0** |
| ghost at column 1, followed by two letters | not cited, exit 0 | **cited=25, violations=0, exit 0** |
| ghost at column 1, nothing after it at all | UNROUTED, exit 1 | **UNROUTED, exit 1** |
| a **resolving** id at column 1 | seen and routed | **cited=26 resolving=26 violations=0, exit 0** |

**And the deliberate wrong fix.** The cheapest way to make column 1 visible is to delete the boundary test.
With `if (!wordchar(before) && !wordchar(...))` replaced by `if (1)`, rows 3 and 4 above **flip to
`violations=1`** — the refuse column distinguishes my fix from the cheap one, by run. That is contract §5
mutant 1 measured against my own work before the reviewer measures it against me.

## 3. THE GATE, AND EVERY COMMAND I RAN

```
$ go test -tags gate -count=1 ./gates/citation-position/     → ok    0.641s
$ go test -tags gate -count=1 -v ./gates/citation-position/  → 6 arms / 36 subtests / 42 PASS lines / 0 FAIL
    G-CPB-a  TheVerdictDoesNotDependOnTheCitationsOffset   PASS   (was RED)
    G-CPB-b  AColumnOneCitationIsASite                     PASS   (2 of 3 subtests were RED)
    G-CPB-c  TheLeadingBoundaryIsOneRule                   PASS   (the absent-byte cell was RED)
    G-CPB-d  TheTrailingBoundaryIsOneRule                  PASS   (green before, still green)
    G-CPB-e  ThePerSiteScopeHoldsAtColumnOne               PASS   (the column-1 subtest was RED)
    G-CPB-f  TheCitedIdFloorSeesColumnOne                  PASS   (the 20-id subtest was RED)

$ go test -tags gate -count=1 ./gates/citation-routing/      → ok    0.757s   (the 12 accepted sibling arms)
$ go test -tags gate -count=1 ./gates/D0/                    → ok  356.234s   (WHOLE package, not the arm)
$ sh scripts/citations.sh --check                            → cited=273 resolving=268 declared=0
                                                                violations=0, exit 0
$ just citations                                             → same, exit 0
$ just tripwire                                              → deterministic subset GREEN, exit 0
$ git status --short                                         → clean
```

I paid the six minutes for the whole `gates/D0` package rather than the arm I touched, per this report's own
predecessor (HOLE 4 of `REPORT-g07-clear`) and `REVIEW-r135` §1. `G0.9` reads the same citation shape and the
tripwire's verdict depends on the census, so the arm I care about is not the set of arms I can affect.

## 4. THE LIVE TREE — re-derived, never carried

`REVIEW-r135` §1 measured 36 column-1 lines / 26 distinct ids, all routed. **A number quoted round after
round that nobody re-derives is `24TRIP-P6`**, and the fix is precisely the thing that changes which sites
exist, so I re-derived it after the fix with my own scanner over the census's own window:

```
column-1 SITES (lines): 36     distinct ids: 26     ids with no ledger row: 0
```

**Exact agreement, independently obtained.** No violation is added to the standing corpus.

**And the measurement I did not expect.** I reverted the recogniser in a copy and ran both over the live tree:

```
pre-fix   CENSUS: cited=273 resolving=268 declared=0 violations=0
post-fix  CENSUS: cited=273 resolving=268 declared=0 violations=0
```

**Byte-identical.** Thirty-six sites became visible and the answer did not move, because every one of the 26
column-1 ids is *also* cited mid-line somewhere else in the tree. **The live tree could never have shown this
defect, in any count, in either direction** — only a constructed tree could, which is what the gate does and
what §5 of this report is about. (The `272 → 273` step against r135's figure is my own `TODO` file adding a
distinct cited id, not the fix.)

**I verified that control was genuine before reading anything into it**, because two identical numbers are
also what a fake control produces: over the constructed probe tree the reverted copy answers `cited=25,
violations=0, exit 0` where the fixed one answers `UNROUTED …, violations=1, exit 1`. The revert is real; the
live tree simply has nothing to say.

---

## HOLES

**H1 — the divergence CLOSES, and the header's sentence is still a claim nobody checks.** The census header
asserts its recogniser is *"identical to `G0.9`'s"* and that the census is *"the stricter of the two"*. The
finding measured 35 sites `G0.9` saw and the census did not — the direction the header forbids. **Measured
here, by run, on `G0.9`'s actual pattern:** Go's `\b` admits a token at the start of a string and refuses
both word-character cases, i.e. `G0.9` gives the same five answers my fixed census now gives. **So the fix
moves the divergence toward zero rather than widening it, which is the good news and is not the same as a
check.** Contract §6 defers the two-extractor differential with a stated reason (`G0.9` resolves its root
from its own working directory), and the *symlink* half of the same false sentence is untouched and still
live at zero reachability. **After this unit the header remains a claim, and the only thing that has changed
is that it is now true in one more place.**

**H2 — the awk program is ONE SINGLE-QUOTED SHELL WORD, and nothing in the tree checks it.** One apostrophe
anywhere in it — including in a *comment* — ends the quote and turns the remainder of the census into shell.
**I did this to myself while writing the fix**: my first draft said "the token's own first byte" and `sh`
reported a syntax error on the function header below it. The existing author clearly knew (the shipped
comments write "`G0.9`s own remedy text" and "the contracts own example", apostrophes dropped) but **it is
written nowhere**, so it is a convention held in one person's head. I added the rule as a comment in the
block — which is not a check, and I cannot write the check because a check lives in `gates/`.
**The mitigating measurement, and it is good news:** a census broken this way exits **2**, prints **no**
summary line, and the tripwire's seam tests `cit -ne 0`, so it reds the round rather than passing over a dead
check. **The failure is loud. It is the authoring hazard that is silent.**

**H3 — the fix removes a dependence on undefined behaviour, and the contract deferred that deliberately.**
Contract §6 declines to gate `awk` portability, correctly, and asserts the property behaviourally instead.
Worth recording that the shipped code's first argument to `substr` **could be 0 or negative**, which POSIX
does not settle and which this host resolves in the worst available direction; after the fix that argument is
always `>= 1`, and the trailing side relies only on `m > length` returning `""`, which is settled. **So the
census's verdict no longer turns on which `awk` is installed at this seam** — the revival condition in §6 (a
second `awk` on the box) is now worth less than it was, and that is an argument for lowering its priority
rather than raising it.

**H4 — I built a fake control and the census caught me, which is evidence about the census.** My first
pre/post comparison ran the reverted copy out of `/tmp` without `--root`; it resolved its default root from
its own directory, found no ledger, and answered `CENSUS: CANNOT ANSWER — the ledger is unreadable or absent
under this root`. **A census that reported `violations=0` there would have handed me a clean pre/post diff
that meant nothing.** The anti-vacuity design that `24TRIP-P20` built is doing exactly the job it was built
for, on a builder, this round. Recorded because the same design's *other* floor (`MINCITED`) is what
`G-CPB-f` just proved was blind — **the same mechanism was load-bearing and defeated in one pass.**

**H5 — this defect was unobservable in every per-round target, which is the fourth thing to say so.** It
reds no live target (§4: the live answer is byte-identical pre and post), `just tripwire` was green over it,
`just citations` was green over it, and `gates/D0` was green over it. It was reachable **only** by a
constructed tree, and `G-CIT`'s twelve arms could not construct one because their own contract forbade the
grammar. This is `24GATE-P1` again from a new direction: not *a red nobody can see*, but **a defect no target
can produce a red for**. I have nothing to propose — it is a tree-wide signal question, not a unit — and I am
recording it because `REVIEW-r135` §7 item 6 named the signal problem and this is a fresh instance of it that
arrived while the item was still open.

**H6 — `G-CPB-d` is green and I did not make it so.** It was green at HEAD and it is green now; my fix does
not touch the trailing side. Contract §5 mutants 2 and 4 are what turn that arm into evidence, and **until
they are run, the trailing half of this recogniser is exactly as uncertified as the leading half was when the
finding was filed.** Saying so because a green arm in a passing package reads as certified and this one is
not, and because I am the party with an interest in it looking otherwise.

---

## WHAT I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`

**Nothing.** The contract is satisfiable as frozen, its §1 tables are measurements that reproduced exactly
against my independent scan, its §2 authoring rule is the reason the position was reachable at all, and its
§3 refusal to buy a new flag was right — the fix needed none. **Two smaller notes, neither a defect:**

1. **§4's `G-CPB-f` note is stronger than it claims.** It says the 19-id control is green at HEAD *"for the
   wrong reason"*. Measured: at HEAD the 20-id case fails with `only 0 distinct finding id(s) cited` — not
   19, not 20, **zero**. The floor was not merely undershot, it was reading an empty set over a tree with 20
   routed citations in it. The arm is stronger evidence than its own comment says.
2. **§5 mutant 3 asks for the shipped defect to be reproduced and its discrimination MEASURED, never
   predicted.** Recording the shape for whoever writes it, since it is the one-line inverse of my fix
   (`before = substr(line, start - 1, 1)` unconditionally): over a constructed tree it makes the census blind
   at column 1 in both the reporting and the counting direction, which is why it should reach five arms. **I
   ran that revert as my §4 control and it is a working mutant today** — but a builder having run it is not
   the same as it being recorded, and I am not the party who records it.

---

**`24TRIP-P21` / `G-CPB`: 6 arms, 36 subtests, 42 assertions, 0 FAIL. `gates/citation-routing` ok,
`gates/D0` ok (whole package), `just citations` exit 0, `just tripwire` GREEN. Live tree `violations=0`,
36 column-1 lines / 26 distinct ids, all routed, re-derived. `gates/` untouched. The reviewer's mutant pass
is what makes this green sufficient.**
