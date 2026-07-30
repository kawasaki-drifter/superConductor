# REVIEW — ACCEPTANCE of `24COST-P2`, `24COST-P3`, `24STAGE-P8`, CITE-3, `H-r9-1`, `H-r9-7`

*Reviewer pass, 2026-07-30, over builder HEAD `aafa0190` (prover HEAD `d81e76dc`). Reviewer HEAD at the end of
this pass is the commit that carries this file.*

**ACCEPTED.** Every gate the round owed is now certified by a mutant that was MEASURED red with the gate
measured green before it. **The five rotted mutants are re-anchored and re-measured; three gates that had no
mutants have them; and a fourth pair I had not counted — `G-GO-cite-a`/`G-GO-cite-b` — turned out to be owed
too, which I found by diffing the coverage set against the builder's HEAD rather than by remembering.**

| | |
|---|---|
| `just gates` | **52 ok / 1 FAIL** — `gates/antipattern`, **A03 = 14**, item for item the recorded ledger, byte-identical to the builder's HEAD |
| `gates/bounded-read` (NEW unit) | **4/4 RED** |
| `gates/zeroize-staging` | **33/33 RED** (incl. `g-stg-r`/`g-stg-s`/`g-stg-u` re-anchored, `g-stg-t` and two `g-stg-v` new) |
| `gates/zeroize-plaintext` | **22/22 RED** (incl. `g-pt-k` re-anchored) |
| `gates/provision-dek` | **10/10 RED** (incl. `g-dek-g` re-anchored) |
| `gates/guard-output` | **12/12 RED** (incl. two new CITE-3 mutants) |
| mutant ROT, tree-wide | **3 → 0** |
| gates with no mutant, tree-wide | **45 → 33** |

Commands, verbatim, in the order they were run:

```
$ sh scripts/mutants.sh --apply-all gates/bounded-read
  g-br-a-the-loadout-is-read-unbounded.sh:                  RED  (TestG_BR_a…/the_loadout_manifest)
  g-br-b-the-sealed-store-is-read-unbounded.sh:             RED  (TestG_BR_b_…)
  g-br-c-the-unwinding-exit-leaks-the-scratch.sh:           RED  (TestG_BR_c_…)
  g-br-d-the-bound-truncates-every-genuine-artefact.sh:     RED  (TestG_BR_d_…)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
  …33 mutants…
  g-stg-r-24cost-p1-as-it-shipped.sh:                       RED
  g-stg-s-a-constant-ceiling.sh:                            RED
  g-stg-t-the-bound-is-reported-not-held.sh:                 RED
  g-stg-u-the-bound-is-decided-after-the-read.sh:            RED
  g-stg-v-24stage-p8-as-it-shipped.sh:                       RED  (…/the_staging_directory_is_a_symlink_out)
  g-stg-v-any-symlinked-ancestor-is-a-refusal.sh:            RED  (…/an_ordinary_corpus_under_a_symlinked_ANCESTOR…)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext     MUTANT PASS  (22/22, exit 0)
$ sh scripts/mutants.sh --apply-all gates/provision-dek         MUTANT PASS  (10/10, exit 0)
$ sh scripts/mutants.sh --apply-all gates/guard-output          MUTANT PASS  (12/12, exit 0)
$ sh scripts/mutants.sh --apply-all gates/bounded-read          MUTANT PASS  (4/4, RE-RUN after the H-r10-5 gate change)

$ just gates      52 ok / 1 FAIL  (antipattern, A03 = 14)
$ just mutants    0 ROT, 7 MISSING lines / 33 gates   (was 3 ROT, 10 lines / 45 gates at aafa0190)
```

---

## 1. THE COVERAGE DELTA, MEASURED AGAINST A CLONE AT THE BUILDER'S HEAD — and it is how I found work I owed

**`just mutants` exits 1 both before and after this pass, so its exit code says nothing about whether I
discharged anything.** A report that quoted it would be worthless. So the pass is measured as a DELTA: a
throwaway clone at `aafa0190`, `just mutants`' own per-unit loop run in it, and the two `MISSING` sets
diffed.

```
aafa0190   3 ROT   10 MISSING lines   45 uncovered gates
now        0 ROT    7 MISSING lines   33 uncovered gates

$ diff baseline now
< MISSING mutants for: TestGDekG_DanglingSymlinkIsNotAnAbsence
< MISSING mutants for: TestG_BR_a… TestG_BR_d… TestG_BR_b… TestG_BR_c…
< MISSING mutants for: TestG_STG_v… TestG_STG_t… TestG_STG_u… TestG_STG_r… TestG_STG_s…
  (and gates/guard-output's line lost TestGGOCiteA… and TestGGOCiteB…)
```

**AND MY FIRST ATTEMPT AT THAT BASELINE WAS WRONG, WHICH IS WORTH RECORDING BECAUSE IT REPORTED SUCCESS.** I
ran `sh scripts/mutants.sh --verify-coverage gates` — the tree root — and it printed *"all gates in gates have
a recorded mutant that still applies"* and **exited 0** over a tree with three known rots in it. The reason is
that `verify_coverage` globs `<dir>/g*_test.go`, which matches nothing at `gates/` itself, so a directory
containing thirty-three units judges as one unit containing zero gates. `just mutants` iterates per unit and
does not have the problem, but **`--verify-coverage` handed the wrong argument is a check that checks nothing
and reports success** — `docs/04` #3, in the instrument, reachable by typing the obvious thing. Recorded as a
hole below; I did not change the runner, because it is `scripts/` and the builder's.

**THE 33 THAT REMAIN ARE UNCHANGED AND ALREADY TRACKED.** `gates/L2.2` (5), `gates/L2.3` (9),
`gates/SPINE/s1` (1), `gates/SPINE/s6` (2), `gates/guard-output` (9), `gates/operator-runtime` (4),
`gates/provision` (3) — the livegate/box-deferred families that OPEN-FINDINGS `24MUT-P4`, `24MUT-P5` and
`24TRIP-P12` already carry. Not one of them moved this pass, in either direction.

---

## 2. THE FIVE ROTS — repaired, and the two classes need different repairs

`gates/` is mine, so these are mine. The builder diagnosed both classes correctly and repaired neither,
which is the rule working.

### 2.1 ANCHOR PINS A LINE THE FIX MOVED — `g-stg-s`, `g-stg-u`, `g-dek-g`

BR-3 moved the bounded-read mechanism into `core/artefact.ReadWhole` and left in `staged_read.go` only the
part that is genuinely local: **what the bound IS**. Three anchors pointed at the old address.

**Re-anchoring is not relocation here, and in two of three cases it made the mutant SHARPER:**

- **`g-stg-s` (the constant ceiling)** now rewrites `readBound`'s own `return available, nil` to
  `return 4 << 20, nil`. The defect it models — *"a bound is a number somebody picked"* — is now expressible
  as exactly what it is, **a wrong answer from the function that decides the number**, with the enforcement
  mechanism untouched. Before, it had to rewrite a comparison and hope the reader saw the difference.
- **`g-stg-u`** now moves `ReadWhole`'s comparison **from before the read to after it**, leaving the
  after-the-fact check operating on `max`. That is the defect the gate is *named for*
  (`TestG_STG_u_TheBoundIsDecidedBeforeTheReadNotAfterIt`) and the old mutant did not express it — it deleted
  the consultation outright. **And the re-anchored mutant certifies ten sites where the old one certified
  one**, because the line it perturbs is BR-3's one home.
- **`g-dek-g`** needed one anchor updated (`os.ReadFile(blobPath)` → `artefact.ReadWhole(blobPath,
  artefact.ControlFileMax)`). Nothing about `24PROV-P5` moved; only the call's spelling did. I also fixed a
  cosmetic defect in it that predates this round: its deletion pattern started mid-line, so the following
  line inherited the orphaned indentation and appeared in the diff. **A mutant whose diff contains a line it
  did not mean to touch cannot have a diff guard worth the name**, so it now has one (-12/+3).

### 2.2 COUNT COLLISION — `g-stg-r`, `g-pt-k`. **Both are mine, and one of them warned me in writing.**

The builder named this class and it is the direct descendant of a rule already in the ledger — *"a line with
a TWIN makes an ABSENCE guard unsatisfiable → COUNT, or anchor on the BRANCH."* Both of these guards took the
COUNT option, and then:

- BR-4 legitimately added a **second** `if r := recover(); r != nil {` to `sealed_open.go`.
- Obligation 15 legitimately added a **second** `case openRefusedALink(err):` to `seal_db.go`.

> **A COUNT OF A PRODUCT IDIOM IS AN ASSERTION THAT THE IDIOM WILL NEVER BE USED TWICE — and *give the class
> one home* and *ask the same question one component up* are both instructions to use it twice.** The count
> was the repair for the twin problem, and it is rotted by the very next fix that reuses the idiom correctly.

**`g-pt-k` IS THE SHARPEST THING IN THIS SECTION AND IT IS AT MY EXPENSE.** Its anchor carried this comment:

> *"Anchored on the BRANCH and not on the idiom: `return fmt.Errorf(` occurs many times in this file, and the
> reviewer's g-stg-l mutant rotted on exactly that mistake one round ago (a count of an idiom that recurred)."*

**It was anchored on the idiom.** `case openRefusedALink(err):` is not a branch; it is the *shape* of a
branch. The comment names the correct rule, cites the correct precedent, and then does the thing it warns
about — the instruction became armour over the blind spot, which is the failure mode `docs/03` §6 already
records in these words.

**And its post-check was rotted in a second, worse way that no run had yet reached.** That check was a perl
scan reading *"from `case openRefusedALink(err):` up to the next `case`, is there still a `return
fmt.Errorf`"*, and **its own comment recorded that an earlier draft had crossed into the next branch** and
fixed that with a negative lookahead. The lookahead stops the scan running FORWARD too far. Obligation 15
added its `case` **ABOVE** this one, so the scan now started in the wrong branch entirely and would have
found `pointedAtDirRefusal`'s perfectly healthy return — **reporting a landed mutation as not landed.** The
script said *"a post-check that cannot tell which branch it is reading is not a post-check"* one round before
the thing it described happened to it.

Both are now anchored on a line unique to the branch being perturbed — `ReopenCorpus`'s own `unwound :=` and
`shredTarget`'s own composed refusal — with an added over-application guard asserting the OTHER use of each
idiom survives untouched. That is the repair `g-l33e` got last acceptance, applied where it was owed.

---

## 3. THE THREE GATES THAT HAD NO MUTANTS — and the one that is the round's own law turned on the round's own fix

### `gates/bounded-read` — 4/4, and the mutants are about the CLASS, not the mechanism

Three of the four **un-plumb one CALLER and leave `core/artefact.ReadWhole` perfect.** That is deliberate and
it is what this unit is for: `24COST-P1` was gated, built and accepted at one call site, and the identical
lever then fired unchanged at eight siblings. A mutant that gutted the one home would certify that the home
works and say nothing about whether a SITE still asks it — **which is the property that failed.**

| mutant | what it restores | measured |
|---|---|---|
| `g-br-a` | the loadout read unbounded, imports included | **RED on `the_loadout_manifest` only** — the DEK-blob and Ollama subtests still PASS, so it is a statement about a site |
| `g-br-b` | the sealed store read unbounded, BR-4's defer **left in** | **RED**, and **G-BR-c measured GREEN over the same mutation** |
| `g-br-c` | that, **plus** BR-4's teardown defer deleted | **RED** — a `/Volumes/sc-gbrcprobe-*` left mounted |
| `g-br-d` | the overshoot detector off by one (`>=`) | **RED on both subtests** — every complete artefact refused |

**I measured the asymmetry rather than taking the contract's word for it**, because §3 asserts it and my own
gates are exactly the ones this project has found wrong: `g-br-b`'s mutation applied, then
`go test -run TestG_BR_c` → **`ok 2.384s`**. The bound and the teardown are separable in the direction that
matters. That `g-br-c`'s mutant necessarily *contains* `g-br-b`'s is a property of the defect and not slack —
with BR-1 in place there is no reachable panic left for a fixture to drive BR-4 with, and a mutant that could
isolate BR-4 would be a second unfixed instance of BR-1.

`g-br-d` is the arm that matters most and it is worth saying why: **a rule that rejects everything passes
"rejects a size-tampered artefact."** G-BR-a, G-BR-b and G-BR-c all drive a tampered artefact and all assert
it is REFUSED, so all three are GREEN over a product that can no longer read anything at all. On sites 1, 5
and 6 — the sealed store, the operator pubkey, the mission key — that does not degrade the appliance, it stops
it booting.

### `G-STG-t` — the mutant deletes the `LimitReader` and **LEAVES THE GROWTH CHECK STANDING**

That residue is the whole construction. The surviving check names the artefact, names the size it was
admitted at, and says **IT GREW AFTER IT WAS SIZED** — every word true, composed after the box has paid for
the gigabyte. The builder measured exactly this state expecting the gate to go green on the check, and wrote
the law for it:

> **A FIX THAT *REPORTS* A PROPERTY IS NOT A FIX THAT *HOLDS* IT.**

A gate that read the returned error would be GREEN over this mutant. G-STG-t asserts ALLOCATION and is the
only arm in the unit that can tell the two apart. **RED, 65.4× reproduced.**

### `G-STG-v` — two mutants, one per arm, because one gate over a two-half fix can see neither half

- **the call deleted** → the destruction follows the replaced staging directory, destroys an artefact outside
  its remit, returns nil → **RED on the escape arm**, control GREEN.
- **any symlinked ancestor refused** (`filepath.EvalSymlinks`) → **RED on the anti-vacuity arm**, escape arm
  GREEN. This is the cheapest wrong fix and on macOS it is catastrophic: `/var` is a symlink to `private/var`,
  so every default `$TMPDIR` staging path has a symlinked ancestor and the appliance stops destroying its own
  plaintext on the operating system it ships on.

### `G-GO-cite-a` / `G-GO-cite-b` — owed, and I would have missed them

These are gates I authored last round against CITE-3, RED and reporting FIXTURE OWED. **The builder landed
the fixture this round and they went GREEN, which makes them an acceptance obligation — and I did not have
them on my list.** They came out of the coverage diff in §1. `g-go-cite-a` removes the widening at
`answerText` (**RED**, cite-b GREEN); `g-go-cite-b` amputates the wire's `Citations` field (**RED** on the
strip arm) — because *"a field reaches the operator unscreened"* has one entirely natural and entirely wrong
remedy, which is to stop shipping the field.

---

## 4. THE BUILDER'S `## HOLES`, each resolved or deferred

**`H-r10-1` — five mutants rot, two in a new class. RESOLVED.** §2. All five re-anchored and re-measured RED.
The class is named in each mutant's own header, in the two contract change logs, and in §2.2 above.

**`H-r10-2` — §1 enumerates eight sites and the grep finds nine; row 8 is two reads. RESOLVED — contract
amended, and the builder is right in the way that matters most.** It fired the round's own law at the round's
own enumeration. §1 wrote down *the class is enumerable by grep* and then listed the eight the ROW listed,
which is how `core/capability` was missed: **§1 is the document a future round greps instead of grepping.** Row
9 is in. The judgement is the builder's and I agree with it — the ledger is written by this product, so it is
one step further from *"an artefact this process did not create"*, and the difference is about the threat model
rather than the mechanism; bounding it costs one `fstat` and its failure path already treats an unreadable
ledger pessimistically.

**`H-r10-3` — `os.IsNotExist` does not unwrap `%w`; `errors.Is` does. ACCEPTED, and DEFERRED as an exam with
the reason.** The change is right and the argument is right: a discriminator deciding between *"reopen this
mission"* and *"there is no mission"* must not depend on `ReadWhole` happening to return the open's
`*PathError` unwrapped. **I could not turn it into a gate at this unit and I will not pretend otherwise.** The
property is robustness against a FUTURE wrap, and today no input can produce a wrapped ENOENT through
`ReadWhole`, so no fixture can drive the difference — a gate would be green for the wrong reason. The only
honest observer is a source-text rule, and a source-text regex is my own recorded failure mode
(*an import check over a stringly-typed dependency went green over a regression*). Where such a rule
legitimately lives is `gates/antipattern`, whose entire business is governance over source text. **Recorded as
OWED to `gates/antipattern` as a candidate A-rule — "a predicate that discriminates absence must unwrap" —
and not landed here, because adding an antipattern rule is a decision about the ledger and belongs in a round
that is about the ledger.**

**`H-r10-4` — obligation 15's mechanism has a TOCTOU window and §14 already owns it. RESOLVED — and the
builder corrected MY diagnosis, which is the more important half.** §14's title says *"the pin exists and is
not passed"*, and **passing the pin is not the fix**: `os.Root` resolves in-root symlinks itself, so
`O_NOFOLLOW` is a no-op through it, and at these five sites `want` is nil so `identityRefusal` is inactive —
**passing the pin trades obligation 15 for obligation 11.** The builder implemented obligation 15's TEXT and
declined the mechanism the TITLE points at, with the measurement. A diagnosis-by-title is not an obligation,
and mine pointed at a repair that would have deleted a protection five sites currently have; the next reader
would have "completed" the fix. §14 now carries that in a blockquote, together with the builder's own point
that the refusal's wording reads atomic and the decision is not.

**`H-r10-5` — `G-BR-b` and `G-BR-c` share the mission id and `G-BR-c`'s census asserts `len(before) == 0`.
RESOLVED — my gate, changed, reason recorded** (`gates/bounded-read/CONTRACT.md` change log #2, per
`docs/03` §4). They now have separate ids. **A gate whose failure mode is "somebody used a different flag"
spends its credibility on noise**, and the census is the only thing G-BR-c has. `gates/bounded-read` was then
re-run **4/4 RED** after the change rather than reasoned about.

**`H-r10-6` — `Seal`'s read of its own working path is bounded BY THE VOLUME, measured. RESOLVED — recorded
in `gates/bounded-read/CONTRACT.md` §1 as site 10, with the measurement and BOTH conditions.** This is the
right shape and I want to say so: the builder refused the available argument (*"the product created that
file"*, which a same-user `truncate` defeats), probed instead, and recorded the two things a future round
would otherwise re-derive — that the lever fires again if the working DB ever leaves a RAM disk, and that
bounding it as the others are bounded would **brick the seal**, because `availableBytes` excludes the file's
own blocks and the correct bound is the volume's CAPACITY. **`H-r10-6` is the best hole in the report:
it converts "we didn't do this one" into a dated measurement with its own expiry condition.**

**`H-r10-7` — `ReadWhole` refuses a non-regular file and `-mission-key-file` could legitimately be one.
ACCEPTED, no change.** Refusing is right and the builder's reasoning holds on its own: a size bound cannot
bind a fifo — that is the entire reason the check exists — and key material read from a pipe cannot be re-read
at the next boot, so the mission would be unreopenable anyway. **The refusal is strictly more honest than the
silent breakage it replaces**, and no doc promises the flag accepts a pipe. It is a behaviour change on an
operator-facing flag that no gate observes and the builder said so unprompted; that is the disclosure working.

**`H-r10-8` — `readBound` takes `path` only to name it in one error. KEEP IT, and here is the answer the
builder asked for rather than a guess.** The narrower signature is cleaner Go and the wrong trade here. Every
refusal in this family is required to name the artefact — it is *the honesty half*, asserted by `G-STG-r`'s own
arm and by `G-BR-a`'s and `G-BR-b`'s — and a bound that could not be computed is exactly the refusal an
operator has least context for. Moving the naming to the caller means the one refusal that fires when nothing
could be established depends on every future caller remembering to wrap it. **A parameter that exists so a
refusal cannot be composed anonymously is doing work.**

---

## 5. WHAT THE BUILDER WAS RIGHT ABOUT

Plainly, because this channel is load-bearing and it dies if it is not honoured. It has now been right in
every round I have reviewed, and this round it was right about my contracts, my gates and my mutants at once.

1. **Items 3 and 5 are ONE fix (report §1).** This is the round's only structural judgement and it is
   correct. Keeping a bespoke bound in `readStagedCorpus` would have written obligation 16 twice — once for
   the corpus and once for "whichever site somebody remembers" — which is `24COST-P1`'s defect committed
   inside the round that exists to close it. It cost three mutant rots and the builder priced that in the
   report before writing a line. **It was the right trade and the rots were mine to pay.**
2. **`H-r10-4` — my §14 title names a mechanism that is not the fix**, with the measured reason.
3. **`H-r10-2` — my §1 enumerated from the row instead of grepping**, in the section that wrote the law down.
4. **`H-r10-5` — my `G-BR-c` census can be confused by my `G-BR-b`.**
5. **Report §9(a) — my `gates/verb-cite` §4 item 3 was UNSATISFIABLE as literally written**, and the builder
   measured it (`G-GO-cite-b FAILED (anti-vacuity CONTROL): an ORDINARY grounded answer was BLOCKED`) instead
   of quietly working around it. **It also declined the cheaper repair with the right argument:** enlarging the
   fixture corpus to make retrieval selective would have stopped `gates/verb-injection`'s poison chunks being
   retrieved at all, **making four mutant-certified gates vacuous in order to fix a fifth.** That is exactly
   the reasoning I would want and did not supply. §4 is amended, with the FAIL quoted inline.
6. **Report §2's law — *a fix that REPORTS a property is not a fix that HOLDS it*** — which I then used as the
   construction principle for `g-stg-t`, and which is the reason that mutant is worth having.
7. **The `H-r10-1` diagnosis itself.** It found five rots with `sh -x`, gave each one its failing assertion
   verbatim, identified two of them as a class nobody had named, derived the correct repair (*anchor on the
   SITE*), and **repaired none of them, because `gates/` is not its file.** Three of those five were mine to be
   embarrassed by and the report is not written that way; it is written as a diagnosis.

---

## 6. MY OWN ERRORS, NAMED

1. **The two COUNT COLLISIONS are mine, and `g-pt-k`'s own comment claimed the opposite.** §2.2. It named the
   correct rule, cited the correct precedent from one round earlier, and was anchored on the idiom anyway.
2. **`g-pt-k`'s post-check was rotted in a direction its own warning did not cover** — it guarded against
   scanning forward past a branch and was broken by a `case` added ABOVE it, which would have reported a
   landed mutation as not landed. §2.2.
3. **I froze obligation 16 and authored `G-STG-t`, and the gate observes the half that is cheap to observe.**
   The `+1` — the whole mechanism by which exceeding the bound is *"a refusal that names it"* rather than a
   silent truncation — **is ungated.** MEASURED at this acceptance with `LimitReader(f, fi.Size()+1)` →
   `LimitReader(f, fi.Size())`: `G-STG-t` **ok**, `G-BR-d` **ok**, `G-BR-a` **ok**. Nothing reds. This is §15's
   own finding one level further down, in the gate written to close §15. Recorded in both contracts with the
   fixture NAMED (a writer appending real content with a tail marker; complete-or-refused rather than a byte
   count) and deliberately NOT landed, because it is not yet proven satisfiable and **a gate that cannot go
   green is worse than none.**
4. **`g-stg-t`'s first post-check grepped the PROSE.** `grep -qF 'io.LimitReader('` matched
   `ControlFileMax`'s doc comment, which quotes the product's own precedent for the figure — so the script
   reported the mutation as not landed over a correctly mutated tree. **`docs/04` #5, inside a mutant whose own
   commentary warns about `docs/04` #5.** It failed loudly, which is the right direction; the guard is naming
   the executable line.
5. **`g-br-a`'s first draft used `#` as its perl delimiter with a Go comment in the replacement**, so the
   pattern terminated at `//` and perl died. Loud, not silent, and now the delimiter is one the replacement
   cannot contain.
6. **I measured the coverage baseline with the wrong argument and it reported success** — §1,
   `--verify-coverage gates` exiting 0 over three known rots.
7. **`gates/verb-cite` §4 item 3 was unsatisfiable as I froze it.** I froze a fixture requirement without
   checking that the two gates it serves could both be satisfied by it — the same omission as `H-r9-4`, one
   artefact along: a frozen item whose satisfiability was assumed.
8. **`gates/bounded-read` §1 enumerated from the row in the section that wrote down "enumerable by grep".**
9. **`G-BR-c`'s census could be confused by `G-BR-b`'s scratch** (`H-r10-5`).

---

## 7. HOLES — mine, recorded so they are not re-derived

**`H-p10-1` — `G-GO-cite-a`'s FIXTURE OWED branch is now a MISLEADING DIAGNOSIS.** It fires on *"the marker
never reached the wire and nothing was screened"*, which was the right catch-all while the fixture did not
exist. The fixture exists, so that state can now only mean **the product regressed** — and the message tells
the operator three fixture items are owed which are all landed. MEASURED: it is exactly what `g-go-cite-b`'s
amputation mutant triggers. The RED is real; the diagnosis is wrong. The repair is to split the arm on
evidence the gate can get (does the fixture corpus still contain the marker id; did the wire carry a
`citations` array at all), and it is a gate change I did not make in the same pass that made another one.

**`H-p10-2` — the REPORT side of CITE-3 is ungated.** `reportText` widens identically and `g-go-cite-a`'s
over-application guard asserts it survives — deliberately, so the hole is visible rather than hidden inside a
two-site mutation. No gate drives `/v1/report` with a marker-bearing citation, so removing that widening alone
would be a VACUOUS mutant. The fixture is the same shape as `citeAskStream` against the report verb.

**`H-p10-3` — `scripts/mutants.sh --verify-coverage <treeroot>` reports success over a rotted tree.** §1. It is
`scripts/`, so it is the builder's; recorded here because it is the instrument `docs/03` §3 makes load-bearing
for *done*, and the failure is reachable by typing the obvious argument.

**`H-p10-4` — a rotted mutant in a MULTI-mutant gate is invisible to the coverage half of the runner.**
`g-pt-k` rotted and `gates/zeroize-plaintext` never appeared in a `MISSING` line, because three other mutants
still cover `TestGPTk`. Only `--verify-applies` saw it. That is the runner behaving exactly as `H-p4-5`
designed it to — the observation is recorded not as a defect but as **the reason the apply sweep is not
optional**, and as a warning against ever reading a clean `MISSING` set as "no rot".

**`H-p10-5` — obligation 15's TIME window is still open and is now recorded twice.** §14's *does NOT observe*
list and its new blockquote. Unchanged by this pass; named so it stays a decision.

---

*Nothing in this review is evidence. The `--apply-all` transcripts, the coverage diff in §1, and the two
probes quoted in §3 and §6.3 are.*
