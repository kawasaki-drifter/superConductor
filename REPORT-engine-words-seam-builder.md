# REPORT — `gates/engine-words-seam` (`24SPILL-P43`) built green, and `H-r81-1` paid

**Unit:** `gates/engine-words-seam`, authored gate-first by r81 at `f2042602`. **HEAD at this report:
`9bc8bc7d`.** `mutants/` is empty and that is correct — the reviewer's mutant pass is what makes green
sufficient, and I cannot declare this unit done.

---

## §1 The state, and the exact commands

| | |
|---|---|
| `go test -tags gate -count=1 ./gates/engine-words-seam/` | **`ok` — `G-EWS-a` (both sites), `G-EWS-b`, `G-EWS-c`** |
| `go test -tags gate -count=1 -run TestA04 ./gates/antipattern/` | **`ok`** (was RED at `f2042602` — `H-r81-1`) |
| `go test -count=1 ./services/knowledge/` | `ok` (76 s) |
| `go build ./...` · `go vet ./services/knowledge/` | clean |
| `./scripts/mutants.sh --exam-residue` | clean at orientation **and** at this report |
| `--verify-applies` over all **82** mutant-bearing gate dirs, on a CLEAN tree | **1 rot — §5** |

**Neighbouring frozen gates, re-run serially, all `ok`:** `L2.1` `L2.2` `record-wiring` `record-custody`
`seal-readback` `seal-image` `seal-checkpoint` `seal-corpus` `provision-reopen` `knowledge-spill`
`scan-destination` `corpus-live` `corpus-inventory` `corpus-schema` `corpus-address`.

**`/v1/status` `exercised`:** not applicable and stated rather than skipped. This fix introduces **no
capability, verb or endpoint** — it changes which words three existing entry points use when they refuse.
There is no new name for `/v1/status` to carry, and inventing one to satisfy a checklist would be the stub
the method forbids.

### Commits

| | |
|---|---|
| `e8d062ca` | `H-r81-1` — the pre-commit residue guard's two fail-opens now SAY they did not check |
| `bad6ff87` | `24SPILL-P43` — `Append`, `InstallAnchorKey`, `Close` onto the seam |
| `38a6e368` | my own comment rotted `grec-f`; comment repaired (§6). ⚠️ Its own message names `72c05daa`, the **pre-amend** sha of `bad6ff87` — I amended that commit to restore a line the shell's globbing had eaten, and a commit already written cannot be corrected without rewriting history nobody asked me to rewrite. The two shas are the same tree. |
| `9bc8bc7d` | `CONTRACT` §5's first residual, measured: `ReopenCorpus` (§4) |

---

## §2 `CONTRACT` §6.1 — the call sites added, and how I know that is all of them

**It was not a grep.** The class was taken with **`reflect.TypeOf((*knowledge.Store)(nil))`** — the same
mechanism `G-EWS-a`'s own P3 census uses, pointed at the product instead of at the arm, so the product's
class and the exam's class cannot disagree by construction.

`*Store` exports **7** methods. All 7, and their disposition:

| method | before | now | why |
|---|---|---|---|
| `Query` | on the seam | unchanged | `24SPILL-P38` |
| `Retrieve` | on the seam | unchanged | `24SPILL-P38` |
| `VerifyRecord` | on the seam | unchanged | `24SPILL-P38` |
| **`Append`** | **OFF** | **ON** (`store.go`) | **the finding.** Measured leaking at both damage sites |
| **`InstallAnchorKey`** | **OFF** | **ON** (`record_chain.go`) | **measured leaking** — §3 |
| **`Close`** | **OFF** | **ON** (`store.go`) | class member, **never observed leaking** — §3 |
| `CorpusIndexCustody` | n/a | n/a | returns `(CorpusIndexFinding, bool)` and no error. Its fields are product constants by `H-b71-4`'s rule, never a string read back out of the store |

**What that mechanism cannot see, stated rather than discovered:** it is a census of `*Store`'s method
*set*, so it says nothing about package-level functions, about `*SealedStore` (§4), or about a method that
renders an engine sentence into a **return value that is not an error**. The last is not hypothetical —
it is exactly the shape `CorpusIndexCustody` would have if `Diverged`/`Foreign` ever carried a name read
back out of a damaged image, and the only thing standing there today is a comment.

---

## §3 `CONTRACT` §6.4 — `InstallAnchorKey`, and the law arriving inside the fix for it

**The reviewer asked what I decided. I did not decide it; I measured it, and the measurement changed the
answer.**

The gate drives **two** damage sites. I built a probe
(`services/knowledge/zz_p43_entrypoint_census_probe_test.go`) that drives **every damageable b-tree page**
of an honest 60-row mission — 27 pages — through **all 7** exported methods.

**Before the fix (`Append` seamed, nothing else):**

```
24SPILL-P43 ENTRY-POINT CENSUS — 27 damageable page(s) driven, 1 produced a leak somewhere.
  Append             refused on  24 page(s), HANDED OVER THE ENGINE'S WORDS on   0
  InstallAnchorKey   refused on   1 page(s), HANDED OVER THE ENGINE'S WORDS on   1
  Query              refused on  18 page(s), HANDED OVER THE ENGINE'S WORDS on   0
  VerifyRecord       refused on  22 page(s), HANDED OVER THE ENGINE'S WORDS on   0

LEAK: InstallAnchorKey on page 6 — "database disk image is malformed"
    record keyed-marker read: database disk image is malformed (11)
```

⭐ **`24SPILL-P43`'S OWN LAW ARRIVED ONE LEVEL DOWN, INSIDE THE FIX FOR IT.** `InstallAnchorKey` leaks on
the page `record_keyed` lives on — **a page neither of the gate's two damage sites touches.** Had I fixed
what the gate measured, the gate would have gone green over a live leak on **every open of every keyed
store**, which is every boot of every sealed mission and therefore the most-travelled of the three.

**After the fix: 27 pages × 7 methods, zero leaks.**

**`Close` is on the seam and its evidence is stated as ABSENT**, in the code comment as well as here: it
returned no error on any of the 27 pages. It is there because §2 P1's class is *every* exported entry point
and being on the seam costs a non-engine refusal exactly nothing. **Contest it as precautionary if you
disagree — do not go looking for the measurement behind it, there isn't one.**

## `CONTRACT` §6.3 — which reads inside `Append` are on the seam

**The outermost return, not the reads.** `Append` now delegates to an unexported `appendEnvelope` whose body
is byte-identical to the old one, and the exported method is one line:

```go
return withheldEngineWords(roleRecord, s.appendEnvelope(ctx, e))
```

The anchor-agreement check alone can carry the engine's words out of **four** reads, the chain-agreement
check a fifth, and the INSERT, the anchor write and the commit three more. **Seaming the reads I could find
is a hand-written list, which is the defect this unit exists for.** Every path out of `Append` now goes
through one call, and the ninth reader added next year is on the seam without anyone remembering.

**The consequence for `Unwrap`, since §6.3 asks for it by name:** the seam is *inside* nothing and *outside*
everything, so it sits above `Append`'s sentinel wrapper. That is safe in **both** directions and neither is
reasoned:

- `withheldEngineWords` is a **no-op** on every error that does not carry an engine sentence, so a tamper
  verdict is returned **unmodified** — same object, same text.
- When it does fire, `engineWordsWithheld.Unwrap` keeps the cause reachable.

## `CONTRACT` §6.2 — P4 measured, not reasoned

`G-EWS-b` drives a real tamper (a row inserted behind the append-only surface on a second connection) and
asserts `errors.Is(tamperVerdict, knowledge.ErrRecordUnattested)` at `Append` **after** the change. It
passes, and its own log says so: *"the tamper verdict still satisfies `errors.Is(ErrRecordUnattested)`, and
three different refusals came back as three different sentences."* `cmd/scd/main.go:135` — `24REC-P8`'s only
in-flight publication — stays armed.

---

## §4 `CONTRACT` §5's FIRST RESIDUAL IS OPEN, AND IT IS THE FRONT DOOR — `H-b82-4` (HANDBACK)

§5 said the completeness of the seam across the package *"will not fall out of these arms"*. **It does not,
and it is open.** `services/knowledge/zz_p43_sealed_surface_probe_test.go` drives `*SealedStore`'s exported
surface over a sealed mission damaged on the **live** scratch:

```
*SealedStore exports 11 method(s). NOT on *Store (uncensused by G-EWS-a): [ReopenCorpus ShredHalf WorkingDir Zeroize]
LEAK on *SealedStore.ReopenCorpus — "database disk image is malformed"
    knowledge: reopen: carry record across reopen: carry record: read source anchor: database disk image is malformed (11)
```

`InstallAnchorKey` (the **shadow**, `sealed_open.go:47`, not the promoted method) `<nil>` · `Close` refuses in
the appliance's own words · the next boot `<nil>` · `Zeroize` `<nil>`.

🚨 **IT IS IN SCOPE AND IT IS NOT A CORNER.** `RULING-H1-SCOPE-2026-08-10` (a) is *"the POISONED PROVISIONING
ARTEFACT promoted through the front door (`ReopenCorpus`)"*, and the reach needs **no adversary, no live box
and no key** — a scratch that failed a write is enough, which is this family's own premise.

**I did not fix it, deliberately.** `CONTRACT` §5 scopes `*SealedStore` out of this unit **by name**, and a
builder who builds what no gate grades is a builder whose gate learns the shape of the thing it was supposed
to examine. It wants an arm, and the arm is not mine to write.

**It is pinned, not merely noted.** The probe's verdict is a **known set** and it bites in both directions:
a new leaking entry point fails it, and `ReopenCorpus` being *fixed* fails it too, because then this report
and the row it points at are the stale thing. Both directions were driven and read before the commit —
empty baseline fired *"not on the recorded open set: [ReopenCorpus]"*; a baseline naming `Zeroize` fired
*"[Zeroize] no longer leak(s) … STALE"*.

---

## §5 `CONTRACT` §6.5 — THE OWED MUTANT, and I measured it rather than proposing it

> **`g-ews-the-seam-is-installed-where-the-exam-does-its-damage`** — put `Append` on the seam and leave
> `InstallAnchorKey` off it. That is the whole mutation: one call, on `record_chain.go`'s
> `InstallAnchorKey`, reverted to `return s.ensureKeyedGenesis(context.Background())`.

**MEASURED ON THIS TREE, not argued:**

```
$ go test -tags gate -count=1 ./gates/engine-words-seam/
ok  	superconductor/gates/engine-words-seam	7.549s          <-- ALL THREE ARMS GREEN
$ go test -count=1 -run TestP43_EveryExportedEntryPointOverEveryDamagedPage ./services/knowledge/
FAIL                                                            <-- the builder's census reds
```

⭐ **THE ARMS CANNOT SEE IT BECAUSE THE DAMAGE IS A SAMPLE EVEN WHEN THE ENTRY POINTS ARE A CLASS.** r81
closed one half of that — `G-EWS-a` reflects over the entry points rather than listing them — and the
**other** half is still a list: two hand-chosen pages. `InstallAnchorKey`'s read refuses on a **third** page,
so the census is a class in one dimension and a sample in the other, and the product of the two is what the
arm actually grades. **This is the same defect `24SPILL-P43` was filed for, at 90 degrees.**

**Why a real person ships it:** it is the fix the gate asks for. Every arm is green, the finding's own two
measured sentences are gone, and the leak that remains is on the one method nobody thinks of as a reader.

⚠️ **And it is the strictly better mutant of the two obvious ones.** Reverting `Append`'s own seam reds
`G-EWS-a` at both sites and `G-EWS-c` — it grades the arm that is already known to work. This one grades
the arm's **domain**, which is the thing this unit has no other check on.

**If you want the pair,** the second-best is `Close`'s seam removed: it reds **nothing**, anywhere, including
my own census — which is the honest statement that §3's precautionary call site is unguarded by any exam in
this repository, and the reason I labelled it precautionary in the code rather than letting a green gate
imply evidence.

---

## §6 MY OWN ERRORS, NAMED

1. 🚨 **I ROTTED A REVIEWER MUTANT WITH A COMMENT, AND IT IS THE TRAP THIS FILE ALREADY DOCUMENTS TEN LINES
   AWAY.** `bad6ff87`'s `Append` comment spelled the chain-agreement function's bare symbol while explaining
   why the seam is on the outermost return.
   `gates/record-wiring/mutants/grec-f-the-write-path-stops-asking-the-chain-question.sh` asserts its
   mutation landed by grepping `store.go` for that bare name — so the mutation applied **perfectly** and the
   mutant refused with *"the writer STILL calls chainAgreementTx"*. Caught by the tree-wide `--verify-applies`
   sweep, repaired in `38a6e368`, and the trap is now recorded next to the comment. ⭐ **A GREP CANNOT TELL
   CODE FROM PROSE (`docs/04` #5)** — and `Query`'s comment, twelve lines below mine, says exactly this about
   exactly this file. I read it and wrote the defect anyway.
2. **The same trap, an hour earlier, in `H-r81-1`'s own repair.** My first draft of the pre-commit comment
   quoted the operator `A04` matches on, in a sentence describing its **removal**. `A04` stayed RED at a line
   that is a sentence. Fixed before commit; the comment now names it without spelling it.
3. **I destroyed my own finished repair with a cleanup command.** After proving `A04` still bites by
   appending a probe line to `scripts/git-hooks/pre-commit`, I removed the probe with
   `git checkout -- scripts/git-hooks/pre-commit` — which reverted **the whole file**, fix included. Caught
   immediately and re-applied, so nothing was lost, but ⚠️ **a positive control that mutates a file you have
   edited and not yet committed has no safe `git`-shaped undo.** Commit first, or mutate a copy.

---

## §7 HOLES

### `H-b82-1` — SEAMING `InstallAnchorKey` ROTS A REVIEWER MUTANT, AND NO PLACEMENT AVOIDS IT (REVIEWER)

**The one rot in the tree-wide sweep, and it is a consequence of the fix rather than an accident of it.**

```
gates/seal-readback/mutants/g-rbk-d-the-records-own-verification-hands-over-the-engines-words.sh:
  ROTTED — the mutation no longer applies to the source it targets.
    services/knowledge/record_chain.go still calls the seam 1 time(s); this file had exactly one call site.
```

⭐ **THE MUTATION ITSELF STILL LANDS — IT IS THE POST-CHECK CENSUS THAT REFUSES.** The runner's own ordering
proves it: the mutant's anchor check (`VerifyRecord`'s seam return present exactly once) passes, the
substitution applies, and only then does the hard-coded `-ne 0` count fail. **This is `H-r46-1`'s shape
exactly** — a fix is a rot event, and the mutant's *self-check* is the half that breaks, not the mutation.

**And there is no honest placement that avoids it.** `InstallAnchorKey` is defined in `record_chain.go`, so
any seam for it — on the method, on `ensureKeyedGenesis`, on the keyed-marker read — lands in that file.
Moving the method to `store.go` to satisfy an exam's file-scoped count would be letting the exam shape the
product, and would put fresh rot risk on `L2.2`'s four `g-l22i-*` genesis mutants for nothing.

**The repair is one line and it is the reviewer's** (`docs/03` §3 — the builder reports, the builder does not
repair): the **sibling** mutant in the same directory,
`g-rbk-d-the-operators-record-read-hands-over-the-engines-words.sh:51,72`, already does this correctly —
`before="$(grep -cF ...)"` … `if [ "${after}" -ne "$((before - 1))" ]` — for the recorded reason that
*"withheldEngineWords is called at more than one site in this file, so a bare grep afterwards would report
success over an unapplied mutation."* ⚠️ **That reason is now true of `record_chain.go` too.** The two files
became the same shape; the two mutants did not.

### `H-b82-4` — `*SealedStore.ReopenCorpus` HANDS OVER THE ENGINE'S WORDS (REVIEWER — needs a gate)

§4 above, with the message, the route and the in-scope reach. **`OPEN-FINDINGS` is Dave's and I cannot write
a row**; this is the handback that stands in for one. It is pinned by a two-directional known-set baseline
so it cannot rot quietly in either direction.

### `H-b82-5` — THE GATE'S DAMAGE-SITE SET IS A HAND-WRITTEN LIST, WHICH IS THE DEFECT AT 90° (REVIEWER)

§5's owed mutant is the demonstration; this is the general statement. `G-EWS-a` reflects over the **entry
points** and hand-lists the **pages**. A property over a product set needs both dimensions to be classes, and
`24SPILL-P43`'s own law does not care which axis is sampled. The cheapest honest widening is the one my
probe uses: **iterate the damageable pages** and require the qualifying-page search to prove each site is
distinct, exactly as `findPayload` already does for two. It costs ~0.06 s for 27 pages, measured — the cost
argument does not apply here.

### `H-b82-3` — `Store.Query`'s `illegal base64 data at input byte 408` IS BETWEEN TWO LANES (OPERATOR)

r81 §6.3 scoped it **out** of this unit and said of it *"it wants its own row and I cannot write one"*
(`OPEN-FINDINGS` is Dave's). **I cannot write one either.** Recorded here so a finding whose only defect is
that neither lane may file it does not evaporate between them. ⚠️ Note the reviewer's argument for scoping
it out is about the **list** (`engineImageSentences` is what the product chose not to say), not about the
operator's experience, and `encoding/base64`'s words name no act either.

### `H-b82-6` — `CorpusIndexCustody` IS ON THE CENSUS AND CARRIES NO SENTENCE **BY COMMENT** (BUILDER, LOW)

The census drives it and the contract records that *"it can contribute no sentence, and that is stated
rather than assumed."* What actually holds that today is a **comment** on `CorpusIndexFinding.Redeclared`
and `.Foreign` (*"IT HOLDS PRODUCT CONSTANTS AND NEVER A STRING READ BACK OUT OF THE STORE"*, `H-b71-4`).
**Comments are not evidence.** No arm, and no probe of mine, asserts that a finding's fields cannot carry an
engine sentence into `.run/scd.log` — which is durable storage outside the seal. I did not close it because
it is a different unit's property (`gates/corpus-inventory`/`corpus-schema`) and it is not in this
contract's §2.

---

## §8 Nothing I think is wrong in `GATES.md` / `CONTRACT.md`

**One correction of fact, offered without a change:** `CONTRACT` §2 P3 says the exclusion map *"is EMPTY at
authoring: every exported method of `*Store` is driven"*, and that is exactly right — I re-derived the same
7 methods independently and `censusExclusions` should stay empty. The fix adds no method to `*Store`, so the
arm's deliberate cost was never charged.

**And the reviewer's own §3 controls were worth what they cost.** `G-EWS-b` was GREEN from the start and the
review says a half that is green from the start is worth nothing until it has been shown to fire. It had
been. When I put the seam above `Append`'s sentinel wrapper, the reason I could go straight to the right
shape is that §3's P4 control had already published what the wrong one looks like.
