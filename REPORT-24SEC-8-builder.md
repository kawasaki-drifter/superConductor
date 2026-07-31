# REPORT — `24SEC-8` BUILT. The manifest read refuses bytes that have a second name, and six mutations of that fix are measured — two of them the gate cannot see

*Builder pass, the round after reviewer round 31. `REVIEW-24SEC-8-gate.md` gated `G-STOREq` RED at HEAD and
handed the mechanism to the builder. HEAD when this round started: `a0230d75`. The fix is `bed6488d`.*

---

## 1. WHAT WAS BUILT

One property, at one site, opt-in, on the descriptor.

| file | change |
|---|---|
| `core/artefact/read.go` | `refuseASecondName(fi, path)` — the refusal; and three lines in `ReadWholeNoFollow` that call it between the open and `readWholeOpened` |
| `core/artefact/linkcount_unix.go` | **new.** `hardLinkCount(fi) (uint64, bool)` — the platform seam |
| `core/artefact/linkcount_other.go` | **new.** the `!unix` half: it cannot answer, and says so |

No signature changed. No gate file was touched. `ollama_store.go` is **unmodified** — the call line
`raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)` is byte-identical to HEAD, which is
load-bearing and §3 explains why.

### 1.1 The three decisions, in the order they were made

**THE ANSWER COMES FROM THE DESCRIPTOR, AND THAT DECIDED EVERYTHING ELSE.** The obvious shape is an
`os.Lstat(path)` beside the open. That is check-then-use over a NAME (`24STAGE-P6`, `24STAGE-P9`), and its
window is not hypothetical in this file: **the same window at this store's other derivation is an OPEN ROW —
`24SEC-11`, which prover pass 63 measured at 5/5 with an atomic `RENAME_SWAP`, and which sits three items
below this one in the published queue.** A fix that counted links by re-deriving the path would have shipped
that row's defect inside the patch closing this one. `openDecided` already `fstat`s the descriptor and hands
the `FileInfo` back precisely so the bound is computed from the object; `st_nlink` sits in the same
`struct stat` as `st_size`. The answer was already in hand, and taking it there costs nothing and opens
nothing.

**THE MECHANISM IS `st_nlink`,** which the review made *admissible* by measurement (§1) and explicitly did not
mandate. Ownership would refuse an operator-provisioned store owned by anyone else; `st_dev` answers a
different question (WHICH filesystem, not HOW MANY names) that the row did not ask.

**THE REFUSAL NAMES NO NUMBER.** The count is a fact about the OTHER object — a target that already had three
names reads 4 — and `link(2)` needs no read permission on the source, so printing it is an oracle over a file
the linker cannot read, which is the exact class this row is. **The gate would not have caught it** (§4,
mutation M4, measured), so this is the row's own reasoning applied to the fix's own message rather than the
gate's restraint being obeyed.

---

## 2. THE GATE

```
$ go test -tags gate -count=1 -run TestGStoreQ -v ./gates/STORE/
--- PASS: TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation (0.00s)
--- PASS: TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName (0.00s)
```

**Baseline first, in the LIVE tree, and every failing line read one by one** rather than counted — the review's
§3.1 table reproduces exactly at `a0230d75`: `:270` `:278` `:286` `:292` `:303` `:333` `:352`. The seven lines
the gate fails at HEAD are the seven the fix turns green, and no others were involved.

### 2.1 The full live suite — `go test -tags gate -count=1 -p 1 ./gates/...`, quiescent, run TWICE

```
run 1:  52 ok · 1 FAIL · 0 skips        run 2:  52 ok · 1 FAIL · 0 skips
verdict lines diffed run-1 vs run-2: IDENTICAL
```

The one FAIL is `gates/antipattern`'s `TestA03_NoTestOnlyExports` at **A03 = 14** — the committed-RED
governance ledger, unchanged in membership. **`gates/STORE` is back to `ok`,** which is the inverse of the
reviewer's deliverable last round and is this round's.

`go build ./...` clean · `go vet ./...` clean · `go test -count=1 ./...` clean. `just lint` reports **14
issues, none in `core/artefact`** — measured identical at `a0230d75` in a clone, so this round adds zero.

---

## 3. WHY THE FIX IS AT `ReadWholeNoFollow` AND NOT AT A THIRD ENTRY POINT — priced, not argued

Both placements that keep the answer on the descriptor were costed against the mutant corpus, because *a
refactor that moves a gated function ROTS its mutants* (builder r14) and **a rotted mutant is silent**.

| shape | mutants rotted | attribution |
|---|---|---|
| **D — the refusal inside `ReadWholeNoFollow`'s body** (chosen) | **1**, predicted and then measured: `g-br-a-the-no-follow-entry-point-is-read-unbounded` | preserved |
| E — a third entry point, `ollama_store.go:313` re-pointed | ~9 (every mutant grepping the call line: both `g-br-a`s, three `gstoreo-*`, four `gstorep-*`) | **destroyed** |

Shape E's attribution loss is disqualifying by itself: `gstoreo-the-manifest-read-follows-the-link` mutates
*that very call line*, so under E it becomes `ReadWholeSoleName`→`ReadWhole`, which reds `G-STOREo` **and**
`G-STOREq` and certifies neither alone. The 9-vs-1 rot merely agrees.

**And the criterion says D is also the right one, not merely the cheap one.** `OpenRegularNoFollow` states who
the opt-in is for as a CRITERION — *"an artefact whose NAME THE APPLIANCE DERIVED ITSELF"* — and `G-STOREq`'s
own cross-criterion half insists on it in as many words: *"THE CRITERION IS ABOUT WHO NAMED THE ARTEFACT, NOT
ABOUT WHICH LINK PRIMITIVE IS AT IT."* A symlink at a derived name and a second name on the object at a
derived name are two symptoms of one property, and *N symptoms of ONE property need ONE clause*.

**NOT `OpenRegularNoFollow`, deliberately.** `verifyBlob` calls it, so the check would land on the BLOB
derivation — which `CONTRACT.md:166` exempts, which `24SEC-8` puts outside its own scope, and which the
reviewer routed **this round** as candidate row `24SEC-12` with two fix options it had not priced. Closing it
here would be the builder pre-empting the reviewer's routing. §4 measures what that would have looked like,
and **nothing in the tree would have stopped it.**

---

## 4. I MEASURED THE MUTATION OF MY OWN FIX — six mutations, in a clone, `-v`, failing lines read

`H-r29-1`'s lesson paid twice already, and `REVIEW-24SEC-8-gate.md` §5 records that the reviewer owes
**post-conditions** on `G-STOREq`'s mutants (`H-r29-4`). This table is that debt's input, produced before the
mutants exist rather than after the next rot sweep. Clone of `bed6488d`; each mutation applied, **grep-verified
to have applied** (M4's first attempt silently did not — a no-op mutation reads as a passing tree, which is the
whole reason the check is here), built, and run against the four STORE gates on this axis plus both suites.

| # | mutation | `G-STOREq` defect arm | `G-STOREq` boot half | `o` / `n` / `k` | `bounded-read` | seen? |
|---|---|---|---|---|---|---|
| M1 | the `refuseASecondName` call deleted | **FAIL** — `:270 :278 :286 :292 :303 :333 :352` | pass | pass | ok | ✔ |
| M2 | `names > 1` → `names > 2` | **FAIL** — same seven lines | pass | pass | ok | ✔ |
| M7 | the bound asked BEFORE the provenance question | **FAIL** — `:333 :352` ONLY | pass | pass | ok | ✔ |
| M6 | folded into `OpenRegular` (the shared home) | pass | **FAIL** — `:460` | pass | ok | ✔ |
| M3 | fail-OPEN when the count cannot be established | pass | pass | pass | ok | ✘ |
| M4 | the refusal prints the link count | pass | pass | pass | ok | ✘ |
| M5 | widened to `OpenRegularNoFollow` (blob route too) | pass | pass | pass | ok | ✘ |

**Four separately-perturbable clauses, and the reviewer needs four mutants, not one.** M1/M2 and M7 partition
cleanly — M7 fires **only** `:333` and `:352`, so **the ORDER is a clause in its own right** and a single
mutant that reds through the seven-line set would certify it not at all. That is `24SEC-3`'s two-mutant
reasoning arriving at this gate.

**M6 is the reviewer's own predicted mutant and it works.** §7.5 of the gate review says the cross-criterion
half proves nothing until its mutant exists — *"fold the link-count test into `OpenRegular`"*. Measured: it
dies at `:460`, right reason, *"LoadManifest REFUSED the operator's own loadout because it has a second name"*.
The boot half is certifiable today.

**M4 and M5 are the two that matter, and both are real.** Verified as real behaviour changes rather than
no-ops, by scratch probe:

- **M4** emits `"…: these bytes have 3 names. this artefact's bytes are reachable by ANOTHER NAME…"` — a
  genuine oracle over the out-of-root object — and **the entire tree stays green.** Clause 2 cannot catch it
  because all three of the gate's canaries reach exactly `nlink=2`, so the count does not vary across probes.
- **M5** flips the blob route from `VerifyArtefact == nil` to a refusal (measured on a real `OllamaStore` with
  a hard-linked blob at a well-formed content-addressed name) — i.e. it **silently closes candidate row
  `24SEC-12`** — and **the entire tree stays green.**

---

## 5. THE ROT, PREDICTED AND THEN MEASURED

`--verify-applies` run **per unit, tree-wide**, over a COMMITTED tree (a dirty tree reports false ROT
tree-wide):

```
gates/STORE          all 25 recorded mutant(s) still apply
gates/bounded-read   g-br-a-the-no-follow-entry-point-is-read-unbounded.sh: ROTTED — marker absent
every other unit     no rot
```

**Exactly one, exactly the one shape D predicted.** Its `perl` matches `ReadWholeNoFollow`'s three-line body as
a single block, and the body now has three more lines in the middle. It is the reviewer's file to re-author
(`docs/03` §3) and I have not touched it. **Per `H-r29-4`, the re-authored mutant is owed a post-condition and
not only an anchor** — the shape that rotted it is precisely a whole-file claim about a body that moved.

---

## HOLES

### `H-24SEC-8-1` — the gate cannot see its own refusal becoming the oracle. One line of fixture fixes it. (MEASURED, M4)

`G-STOREq` clause 2 forbids the refusal varying with what the other name holds, which is the right property.
But **all three canaries are plain files with exactly one extra name, so all three reach `nlink=2`** — a
refusal that prints the count is constant across the probe set and passes. Measured: the tree is entirely
green with a refusal that discloses `"these bytes have 3 names"`.

That is an oracle of this row's own class — the count is a fact about the OUT-OF-ROOT object, and `link(2)`
needs no read permission to obtain it. I declined to print it, but **nothing except that decision is holding
the line.**

**Proposed remedy, and it is cheap and it is an ARM on `G-STOREq`, not a new gate:** give one canary a second
name *before* the plant, so the probes' counts differ (2 vs 3). Clause 2 then bites on the count with no new
machinery and no new wording frozen. If the reviewer prefers, a separate assertion that no refusal contains a
decimal rendering of any probe's link count does the same job more literally, at the cost of freezing a shape.

### `H-24SEC-8-2` — nothing in the tree observes the blob-route widening, in either direction (MEASURED, M5)

The reviewer's §4 decision to **route** the blob disclosure as `24SEC-12` rather than gate it is, today,
protected by nothing but a builder's restraint. Moving my four lines from `ReadWholeNoFollow` to
`OpenRegularNoFollow` closes the blob route as a side effect, changes measured behaviour
(`VerifyArtefact == nil` → refusal on a hard-linked blob), and leaves **52 ok / 1 FAIL** unchanged.

This cuts both ways and both are worth saying: a future round can widen it silently, **and** when `24SEC-12`
is eventually gated, the observer that would certify its fix does not exist yet either. The declared exemption
at `CONTRACT.md:166` is a prose claim with no mechanical guard, which is the same shape as `24SEC-3`'s own
finding about a CONTRACT declaration.

### `H-24SEC-8-3` — the fail-safe direction is structurally unobservable on the platform the gate runs on (MEASURED, M3)

`hardLinkCount` returns `ok == true` for every `os.FileInfo` a real open produces on unix, so the
*"I could not establish it" is never "it is fine"* branch is **unreachable in the gate's universe**. Flipping
it to fail-open is a silent no-op across the whole suite. This is not fixable by a gate on this platform — it
is the same class as `open_other.go`'s stated holes — and I am recording it rather than letting a green suite
imply the branch is certified. It is a **refusal present but unreached** in the sense of `docs/04` #5, with
the difference that here the unreached branch is the safe one.

### `H-24SEC-8-4` — the `!unix` half now fails the store's manifest read CLOSED for every artefact

Consequent on `H-24SEC-8-3`'s choice: on `!unix`, `hardLinkCount` cannot answer, so `refuseASecondName`
refuses, so `ReadWholeNoFollow` refuses, so the store resolves nothing. **This is a behaviour change no gate
and no finding asked for** — the same shape as `H-24SEC-2-4` and `H-24SEC-3-4`, and flagged for the same
reason rather than hidden.

I believe it is right: it is the direction `derivedDir` takes for its own Lstat and the direction
`services/knowledge/staging_links_other.go` takes for the *identical helper*, where `descriptorRefusal`
refuses EVERY artefact before a byte is written on this same sentence. It costs nothing measurable —
`ReadWholeNoFollow` has one caller, that caller reads a store provisioned by Ollama, and that platform runs
neither Ollama nor a mission. `ReadWhole` is untouched, so the boot path is unaffected in either direction.
**But it is a decision, the alternative is a documented fail-open that contradicts a standing law, and the
reviewer should rule on it rather than inherit it.**

### `H-24SEC-8-5` — `ReadWholeNoFollow`'s NAME is now narrower than what it does, and I did not rename it

`open_unix.go` states the law against exactly this, and states it as *the defect in miniature*:
*"IT WAS CALLED `readOpenFlags` UNTIL `24COST-P7`, AND THE NAME WAS THE DEFECT… The class was drawn around
whole-file READS, so the constant was named for reads, so a streaming hash and an append log were outside a
rule that applies to them for exactly the same reason."* `NoFollow` is a MECHANISM name; the question is
*is this the object the appliance's own derivation put here?*, of which no-follow is now one half.

**I did not rename it, and the reason is a cost I am not entitled to impose:** the symbol and its call line
are grepped by roughly nine mutant scripts across two units, and renaming destroys
`gstoreo-the-manifest-read-follows-the-link`'s attribution (§3). If the reviewer wants the name drawn around
the question — and by the tree's own law it eventually should be — it is a reviewer-side re-authoring round
with the rot budget stated up front, and `gates/bounded-read/CONTRACT.md` BR-9's own heading
(*"A NO-FOLLOW WHOLE-FILE READ IS A SECOND ENTRY POINT"*) moves with it. **Handing it back rather than doing
it, and rather than pretending the name is fine.**

### `H-24SEC-8-6` — `H-r27-1`'s census now has to measure two properties per site, not one

`ReadWholeNoFollow` carries two obligations as of this commit. The other five appliance-derived `ReadWhole`
callers (`H-r27-1`, prover work, owed since r27) would inherit **both** on conversion. I think that is correct
— it is one criterion, and a site that qualifies for no-follow qualifies for sole-name by the same sentence —
but it changes what the census must measure, and a census designed against BR-9 as written last round would
measure half of it. Recording it now so the census round does not discover it.

### `H-24SEC-8-7` — this fix neither closes nor widens `24SEC-11`, and that is worth one sentence in the record

`manifestPath` → `derivedDir` still has the lstat-then-open window prover pass 63 measured at 5/5. My check
sits **below** it, on the descriptor of whatever was actually opened, so it asks the right question about the
object actually read and adds no second resolution of any name. It does not close `24SEC-11`: a swap can still
land a single-named out-of-root file under the derivation, and `nlink==1` will admit it. Stated so a later
round does not read `24SEC-8`'s green as partial credit against `24SEC-11`.

### `H-24SEC-8-8` — Q7: there are SEVEN `drive-unmanned-*.log`, and TWO of them are TRACKED

Incidental to this round and handed over because it is free and Q7 is in the queue. The published queue (§8.8)
says *"the five untracked `drive-unmanned-*.log` files at the repo root are still the live instance."* Censused
this round:

| file | state |
|---|---|
| `drive-unmanned-20260724-2251.log` | **TRACKED** — committed in `41c72a0e`, a product commit |
| `drive-unmanned-20260725-0726.log` | **TRACKED** — same commit |
| the other five (`…0728-0642`, `…0728-1142`, `…0728-2141`, `…0729-0633`, `…0729-2135`) | untracked |

**The same producer's output sits on both sides of the tracked/untracked line**, and the two that crossed it
did so inside a commit about docs and hardware evidence. That is `git add -A` sweeping the runner's output into
a product commit — the hazard this loop's standing discipline names, realised, and pointing the other way from
the one it warns about. Whatever rule Q7 lands, it has an existing violation to reconcile and not only a
future one to prevent. I have not touched any of the seven.

---

## Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing.** `gates/STORE` has no `GATES.md`. The gate is well constructed, its fixture self-checks are the
right ones (`os.SameFile` over `st_nlink` is the correct effect/mechanism split and it would have caught an
`EXDEV` degradation), the reference-probe choice in clause 2 avoids the trap G-STOREo hit in its own first
draft, and reusing `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` as clause 3's control rather than
copying it is the right call — I confirmed that control stays green with the fix in.

`H-24SEC-8-1` is the one thing I would change about it, and it is an **arm**, not a correction: the gate
asserts the right property and its canary set is one probe short of making the property bite on the count.

---

## The exact commands

```sh
git symbolic-ref --short HEAD                                        # main
go test -tags gate -count=1 -run TestGStoreQ -v ./gates/STORE/       # baseline at a0230d75: FAIL, 7 lines read
go build ./... && go vet ./...                                       # clean
go test -tags gate -count=1 -run TestGStoreQ -v ./gates/STORE/       # PASS + PASS
go test -tags gate -count=1 -p 1 ./gates/STORE/ ./gates/bounded-read/
go test -count=1 ./...                                               # non-gate suite, clean
go test -tags gate -count=1 -p 1 ./gates/...                         # LIVE, quiescent, TWICE: 52 ok / 1 FAIL / 0 skips
just lint                                                            # 14 issues, none in core/artefact; identical at a0230d75
git clone … /tmp/sc-bite-24sec8                                      # M1…M7, each grep-verified applied, -v, lines read
sh scripts/mutants.sh --verify-applies gates/<unit>                  # per unit, tree-wide, over a COMMITTED tree
```

Clone and scratch probes removed. No `drive-unmanned-*.log` was touched — every one of the seven at the repo
root carries an mtime predating this pass (latest `2026-07-30 11:55`), so they survived every run above
untouched. See `H-24SEC-8-8`: there are **seven**, not five.

**I cannot declare this done.** Green plus a builder's report is not the definition — the reviewer's mutant
pass is, and §4 above says which four mutants that pass needs and which three sub-decisions no mutant can
reach.
