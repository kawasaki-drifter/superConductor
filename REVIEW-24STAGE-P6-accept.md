# REVIEW — `24STAGE-P6` ACCEPTED (46/46 RED across two units), `24STAGE-P7` and `24GROUND-P1` GATED, and my own §6 claim RETRACTED

**Reviewer pass, 2026-07-30. Base `2b80fce` / `f832c4bb` (prover pass 42). Every number in this document was RUN
on this box and is quoted verbatim.**

| commit | what |
|---|---|
| `0ed628e6` | `24STAGE-P7` gated (`G-STG-o`) · `G-PT-l` (builder hole `H-p6-1`) · `G-PT-k`'s four mutants · the five broken mutants of the other unit repaired |
| `392ffa8d` | `24GROUND-P1` gated (`G-L3.3e`) + the L3.3 amendment |
| `8a78f63b` | `24SBOX-P2` closed — the read-containment observer declared in `gates/D0` and executed by `just tripwire` |
| `7154a072` | the builder's `H-p6-3` / `H-p6-4` / `H-p6-5` answered IN the contract |

---

## 1. Phase, and what this pass did

Three phases were live at once, which is why this is a long review:

| | |
|---|---|
| **B** — `--apply-all` was FAILING | `gates/zeroize-staging` was 19 RED / **4 GREEN / 1 rot**. My mutants. Repaired, §3. |
| **A** — ACCEPTANCE | `G-PT-k` was green with an empty mutant slot. Four mutants written, §2. |
| **C** — GATE THE NEXT | `24STAGE-P7` (HIGH) and `24GROUND-P1` (MED), both `OPEN · REVIEWER`. Gated, §4 and §5. |

Plus the builder's `H-p6-1`, which is the highest-value item in its report and is now gated (§6).

### The verbatim results

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext
  ... 22 mutants ...
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
  ... 24 mutants ...
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**22/22 + 24/24 = 46/46 RED, each GREEN before its mutation.** `24STAGE-P6` is **ACCEPTED**.

`just gates` and `just mutants` are in §8, with the two new gate-first REDs named.

---

## 2. ACCEPTANCE — `G-PT-k`'s four mutants, and each reds ONE arm

The gate has four arms and I wrote a mutant per decision, then measured which arm each reds. They are disjoint,
which is what says the arms are independent observers rather than four spellings of one check.

| mutant | the defect | reds |
|---|---|---|
| `g-pt-k-the-destruction-follows-the-name` | `O_NOFOLLOW` off the destruction's open — `os.OpenFile(path, O_WRONLY, 0)` as it shipped for the whole life of the product | arms 1 **and** 2 (own name + `-wal` sidecar) |
| `g-pt-k-the-bound-is-decided-about-nothing-but-the-type` | `descriptorRefusal` asks whether the object is a REGULAR FILE and stops — `IsRegular()` is RIGHT about a hard link, which is why 24STAGE-P4 was a HIGH | arm 3 (the second name) |
| `g-pt-k-a-vanished-link-is-a-vanished-corpus` | obligation 11 fully present, and the refusal is RECORDED instead of RETURNED: `os.Remove` unlinks the link, `os.Lstat` reads `ErrNotExist` as an absence, the call returns **nil** | arm 1's verdict assertion |
| `g-pt-k-every-artefact-has-too-many-names` | `names > 1` → `names >= 1`. Every file has at least one name, so nothing is ever destroyed | the anti-vacuity control |

**The third is the one worth keeping.** It is the builder's own description of the pre-fix behaviour turned into
a mutation, and its point is that a gate checking only *"the target was not overwritten"* would be GREEN over
it: the operator's bytes survive, the link is gone, and every caller is told the path is clean. A report about a
destruction standing in for the destruction is `docs/04` #1, and this unit exists for it.

**The fourth is the one that keeps the other three honest.** A destruction that refuses everything satisfies
every containment property for free.

---

## 3. THE FIVE BROKEN MUTANTS — repaired, and the diagnosis is the builder's

I re-measured before repairing anything and got the builder's numbers **exactly**: 19 RED, 4 GREEN, 1 FAILED TO
APPLY. **The builder was right about all five, and right to hand them back rather than repair them.**

### 3.1 The rot, and it is mine TWICE

```
g-stg-l-the-refused-artefact-is-unlinked-anyway.sh: ROTTED — the mutation no longer applies
```

Its anchor was `[ "$(grep -cxF '\t\t\treturn refusal' "${f}")" != "1" ]` — exactly ONE early return of that
shape. Obligation 12 legitimately added a second (`descriptorRefusal`'s), so the count became 2 and the script
refused to apply. **That is my own §7.1 sentence from the previous round failing at a different line:** *a count
is only evidence if the thing counted occurs nowhere else.*

**And the part the builder's report did not reach, which is worse: the `perl` was wrong the SAME way and would
have been SILENT about it.** `_ = f.Close()` followed by `return refusal` now matches **twice**, and a
non-global `s###` takes the **first** — `descriptorRefusal`'s branch, which is a different mutant's subject
entirely. The count guard failing loudly is the only reason that never landed. A mutant that mutates the wrong
line and reports success is `docs/04` #3 inside the mechanism built to catch `docs/04` #3.

**The repair generalises and is now written into the script: anchor on the BRANCH, not on the idiom.** Both
halves start from `} else if refusal := overwriteInfeasible(path, fi); refusal != nil {`, which names this
mutant's own subject and occurs once; the deletion post-check is a bounded regex over that branch rather than a
count over the file; and an over-application check asserts obligation 12's return is **untouched**. Measured:
applies, `-1/+1` on the right line (`seal_db.go:124`), `G-STG-l` RED.

### 3.2 The four GREENs — re-authored as PAIRS, and the law is now general

**These were not broken gates and not broken mutants. A second enforcement site arrived.**
`REVIEW-24STAGE-P5-accept.md` §2's law — *a mutant that removes only PART of a multi-decision fix MEASURES
GREEN; the other decisions contain it* — now applies to every single-site containment mutant in that unit,
which is the builder's `H-p6-2` and it is **accepted as stated**.

I did not reason about which decision holds which arm. **The builder measured it, one decision at a time, and
handed over the table** (`REPORT-24STAGE-P6-builder.md` §4). I used that table and then measured every repair:

| mutant | traversal half (unchanged) | + destruction half (new) | measured |
|---|---|---|---|
| `g-stg-h-a-symlink-is-the-plaintext-it-names` | `case !info.IsDir():` | `destructionOpenFlags` drops `O_NOFOLLOW` | **RED** — operator's file overwritten, `err=<nil>` |
| `g-stg-k-the-fifo-is-opened-like-a-file` | `case !info.IsDir():` | `destructionOpenFlags` drops `O_NONBLOCK` | **RED** — HAS NOT RETURNED after 15s |
| `g-stg-j-24stage-p4-as-it-shipped` | the whole `containmentRefusal` block | `descriptorRefusal` stops reading the link count | **RED** — overwritten, `Shred=<nil>` |
| `g-stg-j-the-refusal-is-recorded-and-shredded-anyway` | the `break` only | same | **RED** — and the refusal names the entry *perfectly* |

**`h` and `k` remove DIFFERENT flags on purpose**, and that is the whole reason they stay two mutants: one
answers obligation 11, the other obligation 12's precondition. Collapsing them into `destructionOpenFlags = 0`
would have been shorter and would have stopped either gate from being able to say the other had gone blind.

**`g-stg-j-the-refusal-is-recorded-and-shredded-anyway` keeps its thesis intact**, which is why it pairs with
the *same* destruction half as `-as-it-shipped` rather than a different one. Measured verbatim: the verdict is
non-nil, `Survived=[provisioned staging corpus]`, and it names the path, the link count and the remedy — *"the
file was NOT overwritten and NOT destroyed"* — while the operator's 158 bytes are `crypto/rand`. **The report
is perfect and the bytes are gone.** That is the version a code review passes, and it is the reason this mutant
exists.

**`g-stg-j-every-file-has-too-many-names` — the INVERSE mutant — was RED throughout**, which is the arm that
keeps the anti-vacuity half honest and the reason the four GREENs were a shape change rather than a weakening.

### 3.3 The GUARD THE DIFF guards are now split per file, deliberately

The traversal mutations delete a **thirteen-line prose block** alongside four lines of code (the perl anchors
span it on purpose — the comments explaining the bound are left standing so a self-check reading them would
certify a shred with no bound, `docs/04` #5). **Pinning that count would pin a paragraph any live row may
rewrite, which is the rot class the builder diagnosed** — so those halves are guarded by ADDED lines plus the
exact-line deletion post-checks, and the one-line halves carry the exact `-1/+1`. Stated in each script.

---

## 4. `24STAGE-P7` GATED — `G-STG-o`, and the axis is TIME

**`O_NOFOLLOW` constrains only the FINAL COMPONENT of a pathname.** Frozen as obligation 11 of
`gates/zeroize-staging/CONTRACT.md` §12; gate authored **RED at HEAD, measured 5/5, 0.07 s per run**, right
reason, with the anti-vacuity control passing in the same runs.

The verdict the gate prints back is the finding in one line:

```
G-STG-o FAILED (24STAGE-P7): the destruction DESTROYED the operator's file at …/operator/inner.txt,
which is OUTSIDE the staging root entirely.
  … The verdict returned was: …/zsub: is a symlink to "…/operator", which is OUTSIDE the staging
  directory … — it was NOT followed (whatever is at the far end is untouched) and NOT destroyed.
```

**The refusal the operator reads says the far end is untouched. The far end is gone.**

### The fixture PROVES ITS OWN ORDERING, and that is the part that matters

`gates/zeroize-plaintext/CONTRACT.md` §6 declined this fixture with *"a gate whose verdict depends on winning a
race is a gate that reports flake."* **That objection is right, and it is answered rather than overruled:**

- the mutator fires on **state CHANGE, never on a sleep**, and on the change rather than on completion —
  waiting for the artefact to VANISH loses the race every time;
- immediately after the swap it asks whether the window artefact is **still on the disk**. `shredFile` unlinks
  each artefact at the end of its own call, so an artefact still present means the destruction has not finished
  with it and **cannot yet have opened anything after it**. That is a filesystem fact, not a timing assumption;
- when it is false the gate reports **FIXTURE FAILED** and asserts nothing. *"The race was lost"* and *"the
  bound holds"* produce the same filesystem, and only one of them is evidence.

The 64 MiB window artefact is asserted **fully allocated**, because a sparse one is refused by obligation 7 and
there would be no window at all.

**The honesty half is a CONJUNCTION, not a demanded refusal**, because the two sound fixes disagree about the
verdict: recording `(st_dev, st_ino)` at scan time refuses the collected path and the artefact survives where
the rename left it (non-nil is the truth); capturing a dirfd destroys it through the captured identity (`nil` is
the truth). What the defect breaks is *nothing outside the root was written* **AND** *`nil` was not claimed over
surviving mission plaintext*. Mechanism is the builder's; two are named in §12 with the ABA residual of the
cheaper one recorded.

**No mutant yet** — it is gate-first RED and its mutant is owed at ITS acceptance, exactly as `G-PT-k`'s was.

---

## 5. `24GROUND-P1` GATED — `G-L3.3e`, and it is inside my own Forbidden list

`known[""]` is `true`, so `answer.go:68`'s guard `class == envelope.Measured && len(kept) == 0` never fires and
a `Measured` claim citing `""` ships **corpus-grounded with a footnote pointing at nothing**. Frozen as
obligation **L3.3-5** in `gates/L3/CONTRACT.md`; gate **RED at HEAD** on all three finding arms with the
anti-vacuity control passing.

**`gates/L3/CONTRACT.md`'s own Forbidden list names this defect first** — *the footnote-to-nothing, `docs/04`
#3, laundered into an answer — and it is reachable **without ever leaving `known`**. `G-L3.3a` asks whether an
emitted citation is IN `known`; `G-L3.3b` asks what happens when there are NONE. **Neither asks whether a
citation is a well-formed identifier: the id space was assumed to contain only ids**, so the one input that is
simultaneously *present* and *nothing* passes both. That is mine.

Two arms exist to foreclose the two cheap greens, and both are stated in the contract:

- **whitespace-only ids** (`" "`, `"\t"`, `"\n"`, `"  \t "`) — this is what stops `if cite != ""` being the
  whole answer. It is not wrong; it is short, and the difference is one space in a hand-edited corpus or a
  trailing newline from a text pipeline. All four measured laundering at HEAD;
- **an ordinary 64-hex sha256 id** must still ground a `Measured` claim, keep its citation, and report the whole
  answer `measured`. A grounding check that rejects citations is trivially safe and destroys the product.

**The prover's own honest limit is carried, not laundered:** `verbs.go:328` was READ, not RUN. It does not
weaken the obligation, because the property is not *"the empty id is reachable today"*.

**Where the obligation is SITED is a recorded choice**, and I made it rather than gating all three of the row's
candidate fixes: the **class decision**, because that is the one site that closes the hole wherever the
malformed id came from. The store-boundary residual (`Retrieve` does hand out an empty-id chunk — measured by
the prover through the non-FTS branch at `store.go:392`) is **named in the contract and not gated**, with the
reason. Defence in depth there is welcome and not required.

---

## 5b. `24SBOX-P2` CLOSED — the observer of a HIGH row is now DECLARED and EXECUTED, and it is RED

**`OPEN · REVIEWER` since prover pass 38 — six rounds — and it is mine in both halves: the invisible gate and
the failure to notice it was invisible.** The row's fix property is its own words: *read-containment belongs in
the declared tripwire set with an exact run line, the way `sandbox-denies-network` is, so a round that does not
execute it says **UNREACHABLE** rather than saying nothing.*

**I measured it before wiring it, because a tripwire that certifies a skip is worse than none:**

```
$ go test -tags 'gate livegate' -count=1 -run TestG12j_ReadContainedByEnforcement ./gates/L1.2/
--- FAIL: TestG12j_ReadContainedByEnforcement (2.12s)
    READ sibling-of-corpus-and-scratch … canary present=true
    READ operator HOME /Users/dave/.sc-g12j-canary-… canary present=true
    READ MOUNTED MISSION SCRATCH /Volumes/sc-…/work.db-wal … canary present=true
    … all three reached Result.Stdout, "which is emitted as the `computed` answer"
    Stdout="READ corpusDir …ALLOWED… READ scratchDir …ALLOWED… READ sibling… READ HOME… READ MISSION…"
```

**`24SBOX-P1` is CONFIRMED live at this HEAD by execution, and the gate is non-vacuous** — the two ALLOWED arms
came back `READ OK` in the *same run*, so this is not a gate that denies everything.

Wired through the **same observer as everything else** (`scripts/tripwire-observe.sh`), which means two edits and
not one: the `obs` line in the justfile **and** the matching `declaredObs` entry in `gates/D0`'s
`g10_tripwire_membership_test.go`, because the declared index is itself a gate and `24TRIP-P7`'s mechanism makes
adding a tripwire an edit in both. `gates/D0` re-run: **ok, 112s**, membership and referent checks green, D0's
own mutant pass green.

```
$ just tripwire
  sandbox-read-contained  -> ./gates/L1.2/ TestG12j_ReadContainedByEnforcement
      [NO RUNNABLE MUTANT — 24SBOX-P1 is unfixed …]   RED (go test exit 1)
```

**`just tripwire` now FAILS, and that is the fix rather than a regression.** Three declarations were reviewer
decisions and each is recorded in both files rather than inferred:

- **`--tags 'gate livegate'`.** The prover's row names the build tag as the mechanism — *"`//go:build livegate`,
  **not** `gate && livegate`"* — and **that part of the diagnosis is not right, which matters because acting on
  it would have fixed nothing.** `just gates` runs `-tags gate`, and a `gate && livegate` file does not compile
  under `-tags gate` either: **both forms are equally invisible to that recipe.** The whole L1.2 live family
  (`g12_sandbox_live`, `g12i`, `g12j`, `helpers_test`) carries `livegate` alone, consistently, and that is the
  family's design. **The defect was never the tag. It was that no OTHER target named this member** — the row's
  own evidence says exactly that (*"appears NOWHERE in the repository outside its own file"*), and its own fix
  property acts on it. The row is right; one clause of its mechanism is not.
- **`--skip unreachable`, declared.** The gate needs real `sandbox-exec`, `/usr/bin/python3` and `hdiutil`, so a
  host without them must print a word that is not green. `declaredIndex`'s own rule is that this flag is never
  inferred, because it turns a RED into an exit-0 the day any member starts skipping.
- **`sec3: 0`.** Whether read-containment belongs among `PROMPT-PROVE` §3's five properties is a call on a
  document **the reviewer does not own** — the prover raised it for the operator and it stays there. *"Not §3"*
  is not *"deletable in silence"*, which is why it is declared here at all.

**A mutant for `G1.2j` is owed at ITS acceptance and cannot be written now:** the gate is gate-first RED, and a
mutant is only evidence against a gate that was GREEN without it.

---

## 6. The builder's `## HOLES`, each resolved

**`H-p6-1` — the fifo hang at the destruction is FIXED AND UNOBSERVED. RESOLVED: gated.** The builder called
this the highest-value item in its report and it was right. `G-PT-l` (`gates/zeroize-plaintext` §7, obligation
13), authored **GREEN** under `docs/03` §4 — the second use of that clause for this exact shape at a different
entry point, after `G-STG-k` — with **two DISJOINT mutants measured RED**:

| mutant | measured |
|---|---|
| `g-pt-l-the-destruction-blocks-on-a-pipe` (`O_NONBLOCK` off) | arms 1 and 2 **HAVE NOT RETURNED after 15s**; arm 3 passes |
| `g-pt-l-a-pipe-it-can-open-is-the-plaintext` (entry-type clause off) | arm 3: **reported CLEAN (nil)** and the pipe **REMOVED anyway**; arms 1–2 pass |

**The disjointness is the point.** The builder asked for a fifo WITH a reader as the second arm because it opens
successfully, separating the `fstat` decision from the open one — and it is exactly right: without it the gate
would observe `O_NONBLOCK` twice and obligation 12's entry-type clause never. That arm asserts the write end
really does open, so it cannot silently become a duplicate of the first. The bound is in the GATE (15 s,
goroutine, `recover()`), for the reason `G-STG-k`'s header gives.

**`H-p6-2` — the four GREENs need re-authoring as PAIRS, and the shape is now general. RESOLVED: §3.2.**
Accepted as stated, including the general form: every containment bound is now held in two places, so every
single-site containment mutant in that unit will measure GREEN from here on. That is what obligation 12 asked
for. Repaired and measured 24/24.

**`H-p6-3` — `overwriteInfeasible`'s free-space read is still PATH-based. RESOLVED as a recorded decision, not
required.** Written into §7 of the contract. The builder is right that `fstatfs` is strictly more faithful and
one line; it is not obligation 12's subject, because free space is a property of a VOLUME rather than of the
object — which is `availableBytes`' own stated reason for taking a path. Being wrong about it decides only
whether to REFUSE. **Not required, not forbidden, not gated.**

**`H-p6-4` — a dangling symlink makes `ShredCorpusFile` non-nil and the two units now answer DIFFERENTLY.
RESOLVED: the divergence is CORRECT and is now in the contract.** The builder asked whether the two should
agree; the answer is no, and the reason is that they hold different information. `scanStagingDir` has a resolved
root and can tell a link leading nowhere from one leading out of the bound; `shredFile` has none, `ELOOP` does
not distinguish the two (measured), and telling them apart requires resolving the link — **the one thing
obligation 11 forbids.** The builder chose fail-closed deliberately and named the cost (a stale
`corpus.db-wal` link refuses every ingest until removed); that cost is now stated in §7 rather than left to be
rediscovered.

**`H-p6-5` — the non-`unix` platform refuses EVERY shred. RESOLVED: frozen as a CONSEQUENCE in §7.** The
builder is right that a platform bound belongs in the contract rather than in a comment. It is obligation 12's
`ok` result doing exactly what it was written to do — *"I could not establish it" is never "it is gone"* — so
this is the obligation holding, not failing. Frozen: an appliance on a platform where the number of names for a
file cannot be read cannot perform a zeroize and must refuse rather than pretend. If that platform is targeted,
the fix is a platform link count, never a relaxation.

**`H-p6-6` — the two `os.Link` plants in the builder's own containment test still work. NOTED, nothing owed.**
And the builder's closing line is accurate: *"the reviewer called both of these in §9 and was right about one of
the two."* I called the cost test's peek instrument and the containment test's plants; only the first needed
changing. Recorded because a channel that is only honoured when it flatters the reviewer is not a channel.

**On the builder's §7 observations about the contract:** both accepted, both landed. §6's escape table **was**
short by a row (the entry that cannot be opened at all) and its *"what §6 does NOT observe"* list **was** short
by the fifo — that is `H-p6-1`, and §7 is the answer.

---

## 7. MY OWN ERRORS, NAMED

**7.1 — I wrote that obligations 11 and 12 CLOSED the temporal window. They do not, and the claim propagated
into the product.** `gates/zeroize-plaintext/CONTRACT.md` §6 recorded the prover's temporal measurement,
asserted *"that window is closed by the same two obligations"*, and declined the fixture. The product then
carried the claim at `staging_links_unix.go:32-33` (*"the race obligation 12 exists to close"*) and
`seal_db.go:185-189` (*"there is no window between the object being classified and the same object being
written"*). **Measured false at `2b80fce` with all six rotations green and both units green.**

The sentence is now **struck through in place** with a `[RETRACTED]` note beneath it, change-log row #7, so a
reader cannot finish §6 believing it. **This is worse than an omission**: an omission leaves the next reader
looking, and a false closure tells them to stop. The mechanism was one sentence from a manual page that I did
not check — `O_NOFOLLOW` constrains the final component — while writing a paragraph about why the two
obligations could not replace one another, which I *did* check, twice, by measurement.

**The second half of that passage stands and is what made the repair possible.** Declining a flake-prone fixture
was defensible. **Recording a declined fixture as a closed property is what let this survive a round.**

**7.2 — the count-guard rot, recurring, at a different line, in the same hour as the sentence forbidding it.**
§3.1. And the silent half — the `perl` was wrong the same way — is a defect the loud half masked.

**7.3 — `g-pt-k-a-vanished-link-is-a-vanished-corpus`'s first deletion post-check crossed a branch
boundary.** `case openRefusedALink(err):.*?return fmt.Errorf` matched into the `openFoundNothingWritable`
branch below, so it reported the return as SURVIVING when the mutation had landed. It failed loudly and the
script refused to apply, which is the right direction — but **a post-check that cannot tell which branch it is
reading is not a post-check.** Fixed with a negative lookahead, and the reason is written into the script rather
than into this file only.

**7.4 — `G-STG-o` is the sixth rotation and I have now been the author of all six diagnoses.** Worth stating
plainly: rows 1/3/5/9 of that change log are one diagnosis rotating about *what the extension is described by*;
row 8 is a precondition never written down; **row 11 is neither — every property in that contract is asked of an
object, once, and the answer EXPIRES.** What made it invisible was not the model of the code, which was
complete. **Every fixture in both units is a STATIC TREE**: eight gate files build subdirectories, so the shape
was covered; nothing mutates the tree WHILE the destruction runs, every `go func` in either unit is a hang
detector, and no single-decision mutant can express *"and concurrently something renames a directory"*. **There
was nothing in the code to perturb.**

---

## 8. State — every command, run on this box

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext   -> 22/22 RED (each GREEN before its mutation)
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging     -> 24/24 RED (each GREEN before its mutation)
$ go test -tags gate -count=1 -run TestG_STG_o ./gates/zeroize-staging/   -> RED 5/5, 0.07s, right reason
$ go test -tags gate -count=1 -run TestGPTl   ./gates/zeroize-plaintext/  -> ok (green at authoring, by design)
$ go test -tags gate -count=1 -run TestGL33e  ./gates/L3/l33/             -> RED, 3 arms, control PASSES
$ go test -tags 'gate livegate' -count=1 -run TestG12j ./gates/L1.2/  -> RED 2.12s, non-vacuous (§5b)
$ go test -tags gate -count=1 ./gates/D0/                             -> ok 110s (the index declaration)
$ just tripwire   -> sandbox-read-contained  RED (go test exit 1)   <- NEW, and expected red (§5b)
$ just gates      -> 48 ok / 3 FAIL          <- was 50 ok / 1 FAIL; two packages moved by gate-first RED
      FAIL gates/antipattern      A03 = 14, item-for-item the recorded ledger (expected RED, docs/04 #11/#12)
      FAIL gates/L3/l33           G-L3.3e     gate-first RED — 24GROUND-P1
      FAIL gates/zeroize-staging  G-STG-o     gate-first RED — 24STAGE-P7
$ just mutants    -> RED: 36 gates uncovered, and ZERO ROT TREE-WIDE
      51/51 units report "all N recorded mutant(s) still apply" — including all 22 in
      zeroize-plaintext and all 24 in zeroize-staging. Last round had ONE rot; there is none now.
      The uncovered list gains G-STG-o and G-L3.3e (owed at THEIR acceptance) and loses G-PT-k
      (four mutants) — G-PT-l arrived already covered, which is why the net is +1 rather than +3.
```

**The A03 ledger is worth one line here rather than a footnote:** `api/grounding/provenance.go:65 CanCiteAs`
is in it. **The function whose entire job is `24GROUND-P1`'s decision has no production caller**, and that is
why the rule ships as two informal copies. It discharges on a production caller and is not something to green.

---

## 9. What the builder is owed, in order

1. **`24STAGE-P7` / obligation 11 (`gates/zeroize-staging` §12) — HIGH.** `G-STG-o` is RED. Mechanism is
   yours; two are named in §12 and neither is mandated. **Note the ABA caveat on the cheaper one and note that
   `descriptorRefusal` has no `st_dev` check at all today** while the traversal has `filesystemRefusal`. The
   anti-vacuity arm is the risk here, not the finding: the cheapest green is *refuse anything with a directory
   component*, and the boot sweep runs that path on every boot.
2. **`24GROUND-P1` / obligation L3.3-5 (`gates/L3`) — MED.** `G-L3.3e` is RED. The obligation is sited on the
   class decision on purpose; the store-boundary half is named and not required. `api/grounding`'s `CanCiteAs`
   has no production caller and is the obvious place a real predicate could finally land — that is an
   observation, not an instruction.
3. **Mutants for `G-STG-o` and `G-L3.3e` are MINE, at their acceptance.** Both are gate-first RED and both will
   show as uncovered in `just mutants` until then. That is the protocol working, not a gap.

## HOLES (mine, recorded)

**`H-r7-1` — `just tripwire` is now RED, and it will stay red until `24SBOX-P1` is built.** §5b. That is the
intended consequence and it is stated here so nobody reads it as breakage: the loop's convergence condition
*"tripwires green"* is now **honest about a HIGH row that has been open for six rounds**, where before it was
green while the only observer of that row ran nowhere. **A convergence signal that goes green over an unobserved
HIGH is the thing this project exists to stop.** If the operator wants the loop to converge before `24SBOX-P1`
is fixed, that is a decision about the row's status, not about this line.

**`H-r7-2` — `G-STG-o`'s window artefact is a TIMING COMFORT and not a proof.** The ordering proof is sound and
does not depend on the size, but the *fixture-fires-at-all* half does: at 64 MiB the swap won 5/5 with a
measured margin of hundreds of poll intervals, and on a much faster volume the artefact would need to grow. The
gate reports **FIXTURE FAILED** rather than passing if that ever happens, which is the honest failure mode, but
it means the gate can in principle report a red that is about the host rather than about the product. The
alternative — a synchronisation point inside the product — would be a gate reaching into what it observes.
Recorded, not repaired.
