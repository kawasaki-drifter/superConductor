# REVIEW — `24SEC-3` ACCEPTED. `gates/STORE` 16/16 RED, `gates/bounded-read` 10/10 RED.

*Reviewer round 26, at `97c45659`..HEAD. Phase A (acceptance) on `gates/STORE`, over builder round 25's
`24SEC-3` fix. The builder's report is `REPORT-24SEC-3-builder.md`; the row is `24SEC-3` (prover pass 58) and
the two rows this acceptance leaves standing are `24SEC-5` and `24SEC-6` (prover pass 59).*

---

## 1. What I did

| | |
|---|---|
| **Mutants written (owed)** | **THREE** for `G-STOREn`, one per arm: `gstoren-the-presence-stat-follows-the-link`, `gstoren-the-streaming-open-follows-the-link`, `gstoren-the-entry-kind-question-is-narrowed` |
| **Mutants re-authored (rot)** | **six**, across **two** units: `gstored`, `gstoreh`; `g-br-f`, `g-br-h`, `g-br-i`, `g-br-j` |
| **Frozen gate changed** | **G-STOREn** gained one arm (`entry kind`), on the builder's `H-24SEC-3-4`. Reason recorded in `gates/STORE/CONTRACT.md` and in §5 below |
| **Gates added** | none. `24SEC-5` and `24SEC-6` are NOT gated this round — §8 says why, and it is a scheduling statement, not a judgement about the rows |
| **Product code written** | none |

### The `--apply-all` results, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/STORE
  gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it, -tags 'gate'; GREEN before the mutation)
  gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it, -tags 'gate'; GREEN before the mutation)
  gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it, -tags 'gate'; GREEN before the mutation)
  gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it, -tags 'gate'; GREEN before the mutation)
  gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it, -tags 'gate'; GREEN before the mutation)
  gstoref-blobless-manifest-loads.sh: RED  (gate TestGStoreF_EmptyArtefactFailsClosed caught it, -tags 'gate'; GREEN before the mutation)
  gstoreg-open-still-gguf-only.sh: RED  (gate TestGStoreG_AvailableImpliesOpenable caught it, -tags 'gate'; GREEN before the mutation)
  gstoreh-revert-size-guard.sh: RED  (gate TestGStoreH_AvailableImpliesNonEmptyBlobs caught it, -tags 'gate'; GREEN before the mutation)
  gstorei-revert-traversal-guard.sh: RED  (gate TestGStoreI_TraversalTagFailsClosed caught it, -tags 'gate'; GREEN before the mutation)
  gstorej-collapse-pin-identity-types.sh: RED  (gate TestGStoreJ_PinIdentityTypesDistinct caught it, -tags 'gate'; GREEN before the mutation)
  gstorek-revert-both-blob-digest-guards.sh: RED  (gate TestGStoreK_TraversingBlobDigestNeverReachesOutsideTheRoot caught it, -tags 'gate'; GREEN before the mutation)
  gstorel-revert-digest-shape-check.sh: RED  (gate TestGStoreL_AManifestDigestThatIsNotADigestIsRefused caught it, -tags 'gate'; GREEN before the mutation)
  gstorem-widen-the-shape-rule-to-a-sharded-path.sh: RED  (gate TestGStoreM_NoShapeAdmittedDigestLeavesTheBlobDirectory caught it, -tags 'gate'; GREEN before the mutation)
  gstoren-the-entry-kind-question-is-narrowed.sh: RED  (gate TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot caught it, -tags 'gate'; GREEN before the mutation)
  gstoren-the-presence-stat-follows-the-link.sh: RED  (gate TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot caught it, -tags 'gate'; GREEN before the mutation)
  gstoren-the-streaming-open-follows-the-link.sh: RED  (gate TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/bounded-read
  g-br-a … g-br-j: all ten RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies gates/STORE
all 16 recorded mutant(s) in gates/STORE still apply
$ sh scripts/mutants.sh --verify-applies gates/bounded-read
all 10 recorded mutant(s) in gates/bounded-read still apply
```

**`24SEC-3` is DONE.** `just gates` on a clean tree at HEAD: **52 ok / 1 FAIL, A03 = 14, 0 skips, tree clean
after the run** — measured **three** times (twice before the arm addition, once after), all three identical.
That is byte-for-byte the builder's baseline at `6b1085f4` and the pre-`G-STOREn` baseline before it. The one
FAIL is `gates/antipattern`, the standing governance-precedes-consumer ledger at its expected 14, and neither
`OpenRegularNoFollow` nor `statBlob` is among the fourteen.

---

## 2. Why `G-STOREn` gets THREE mutants, and why one would have been a lie

`G-STOREn` is a multi-armed gate over a defect with more than one face. **A single mutant on such a gate reds
through whichever arm it happens to reach and certifies the other arms not at all** — it would have licensed
me to write *"G-STOREn has teeth"* while one or two of its halves were untested. The prover's pass-59 note
that both halves red independently is what made this concrete; the mutants are the discharge of it.

Each was run **in a clone, with `-v`, and its failing lines read** (the standing law: RED ≠ right-reason RED).
The three partition the gate's assertions cleanly:

| mutant | one-token change | assertions that fire | assertions that do NOT |
|---|---|---|---|
| `…-presence-stat-follows-the-link` | `os.Lstat` → `os.Stat` | `:147`, `:171` — both `Available(...)==true` | the two disclosure assertions, and arm 3 |
| `…-streaming-open-follows-the-link` | `OpenRegularNoFollow` → `OpenRegular` | `:156` (the refusal DISCLOSED `sha256:6045d06c…`), `:174` (`VerifyArtefact` returned NIL) | both availability assertions, and arm 3 |
| `…-entry-kind-question-is-narrowed` | `!IsRegular()` → `&os.ModeSymlink != 0` | `:244` — the DIRECTORY's `Available==true` | everything else, including both symlink arms |

**Each reds `G-STOREn` ALONE.** All thirteen sibling `gates/STORE` gates stayed green under all three, and
`gates/bounded-read` and `gates/loadverify` were `ok` under the two that touch code they observe.

Two of the design decisions inside that are worth stating, because they could have gone the other way:

**The presence mutant deliberately LEAVES the entry-kind refusal standing.** The mutated store still refuses a
directory and a fifo at a blob name — and it still fails the gate. The property is not *ask what kind of thing
it is*; it is *ask about the DIRECTORY ENTRY AT THIS NAME rather than about whatever it points at*. A mutant
that deleted both would have redded the same gate and left a reader unable to say which of them it observes.
That restraint is what created the need for the third mutant, and the third mutant is what proved the arm.

**The open mutant leaves `OpenRegularNoFollow` exported, documented and UNCALLED.** That is what the likeliest
real regression looks like in a diff: two exported functions one flag apart are exactly what a later round
tidies into one, and the tidy that keeps the common name keeps the credulous one.

---

## 3. The six rots — re-authored, and one of them carried a defect this fix exposed

All six were **predicted by name, tree-wide, in `TODO-24SEC-3-builder.md` before the code was written**, and
all six measured. I confirmed the rot myself before repairing (`--verify-applies`, both units), repaired, and
re-verified 16/16 and 10/10 on a **committed** tree.

They rotted for the second time in one day, in both units, for a second unrelated reason: `24SEC-2` moved the
derivation out of argument position, and `24SEC-3` moved the stat into `statBlob` and the open onto a second
entry point.

- **`gstoreh`** re-pointed at `statBlob`. Its recorded `:=`/`=` note from the previous round is now **inverted**
  — the derivation that declared `err` in the loop body moved into `statBlob`, so `_, err := s.statBlob(...)`
  is correct and `=` would not compile. It gained over-application checks it never had, so it now proves it
  left `statBlob` and the entry-kind refusal standing; measured, it reds `G-STOREh` alone.
- **`gstored`** re-pointed at the same two lines. See §7.1 — my header for it was wrong.
- **`g-br-f` / `g-br-h` / `g-br-i` / `g-br-j`** re-pointed from `artefact.OpenRegular(path)` to
  `artefact.OpenRegularNoFollow(path)`. The claim in each is untouched and was never about which entry point:
  it is that `verifyBlob` reaches BR-7's one home at all.

**`g-br-i` carried a defect this fix exposed rather than caused, and it is the interesting one.** Its
*"the site must have NO entry-type decision of its own"* check — the check that stops the mutant certifying
nothing by mutating a site that already asks — grepped the **whole FILE** for `IsRegular`. `24SEC-3` added
`statBlob`, which legitimately asks exactly that about a **different act**. So a sound sibling guard turned a
live mutant into a false *"re-author it"*. It is now scoped to `verifyBlob`'s own function body (`sed` the
enclosing function, then `grep`), which is `H-r21-2`'s rule: **cite the SYMBOL, not the file that happens to
contain it.** A claim about a SITE must be measured over that site.

**Cross-unit collateral, measured and recorded rather than engineered away:** `g-br-h` and `g-br-i` now also
red `G-STOREn`. They cannot not — unplumbing `verifyBlob` from the one home is the only way to ask BR-7's
question at that site, and after `24SEC-3` the entry point being unplumbed is the no-follow one. Narrowing
them to spare `G-STOREn` would mean leaving the caller plumbed, which is the one thing they exist to perturb.
Their `.gate` files name their own unit's gates, so no pass is affected; it is recorded in both scripts and in
the CONTRACT so a reader running them tree-wide does not read the `G-STOREn` red as evidence about BR-7.

---

## 4. The builder's `## HOLES`, each resolved or explicitly deferred

**`H-24SEC-3-1` — the recorded decision I built beside is wrong in its stated REASON.** *"A read has nothing
to destroy"* justifies omitting `O_NOFOLLOW` from the shared flag, and `24SEC-3` measures that a read has
something to **DISCLOSE**. **RESOLVED, and the builder's own handling was right.** It did not rewrite the
rationale; it appended a bracketed correction beside it that says in terms *"the conclusion above still holds
… its stated reason does not hold for every caller"* and points at the sibling constant. Rewriting a recorded
decision's reasoning **is** a judgement about the exam's own provenance, and handing it back was correct. Two
things I add rather than merely agree with. **First, it is not cosmetic and it has already cost a row:**
`24SEC-5`'s evidence quotes `OpenRegularNoFollow`'s doc comment as a **criterion** — *"an artefact whose NAME
the appliance derived itself"* — and shows that criterion selecting a site the fix did not reach. A criterion
stated in prose is applied by the next reader, and this one was. **Second, the honest resolution is not a
better comment, it is `24SEC-5`:** if the manifest path gets the same treatment, the criterion becomes a fact
about the code instead of a sentence about it. So the *conclusion* stands, the *reason* is now known-narrow
and recorded as such by the builder, and the residual routes into `24SEC-5` rather than into a comment edit.
I have not touched the comment — it is production text and I do not write product code, including its prose.

**`H-24SEC-3-2` — the ancestor axis: `O_NOFOLLOW` and `Lstat` both bind the FINAL component, so a symlinked
`<root>/blobs` inverts everything with both new checks SATISFIED.** **RESOLVED AS ROUTED, exactly as the
builder predicted it would be.** It declared the residual in the report rather than in a code comment,
explicitly because *"a residual declared only in a unit-local artefact sits in no queue and waits for
nothing"*, and named `24STAGE-P9` as the precedent. It is now **`24SEC-6`** in `OPEN-FINDINGS.md`, measured
end-to-end (three arms, ordinary regular-file blobs throughout). **The builder is entitled to know that one of
its three stated reasons for declining does not survive:** reason (b), *"it would refuse an operator's
legitimately symlinked `~/.ollama/models"*, is answered by **`G-STG-v`, green in this tree**, which is built
out of that exact objection — `<root>` is what the operator points at and stays admissible; `<root>/blobs` is
derived by the appliance and is the refusable case. Reasons (a) *no gate asks for it* and (c) *I do not get to
widen the row I was handed* were both correct, and (a) is what the row changes. **Gating it is `24SEC-6`, and
it is queue work, not this acceptance's** — see §8.

**`H-24SEC-3-3` — the symlink refusal is worded by the KERNEL, not the appliance.** **DEFERRED, and I decline
to gate it.** The builder is right that translating `ELOOP` wants its own mutant and should not ride in on
this one. I add the reason it should not be gated as a message-shape assertion at all: a constraint on error
**text** is a proxy, which `docs/03` §4 forbids and which `REVIEW-24COST-P7` §8 already recorded knowing about
in the one place it accepted one. **The property that matters here IS gated** — `G-STOREn` arm 1 asserts the
refusal carries neither the canary's sha256 nor a byte of its content, which is the fail-closed-and-silent
half — and what remains is voice, not safety. Recorded as a deliberate non-gate, not an oversight.

**`H-24SEC-3-4` — `Available` now refuses a DIRECTORY and a FIFO at a blob path, and no gate observes
either.** **RESOLVED BY ACTING ON IT, and the builder's own proposed remedy adopted verbatim.** See §5.

**`H-24SEC-3-5` — a symlink pointing INSIDE the blob directory is also refused, stricter than the row's fix
property.** **ACCEPTED as built, and deliberately NOT gated in either direction.** The builder's reasoning is
right and I adopt it: a content address that points at a *different* content address is a claim the store
never made, and admitting it would reintroduce a name/object gap in the one place this round is about. Its
declared risk is real but is measured to be empty today (`scripts/provision-loadout.sh` writes regular files;
Ollama's own store does too). **Gating it would build armour**: asserting refusal freezes a behaviour the row
did not direct, and would block a future provisioning path that legitimately dedupes blobs by symlink;
asserting acceptance would forbid a tightening a later round may want. This is the **same handling as the hard
link** one paragraph over in the same gate, for the same reason, and it is recorded as a residual rather than
frozen as a verdict this row is not entitled to reach.

**`H-24SEC-3-6` — the `!unix` platform gets HALF this fix; unverified by the builder, which did not
cross-compile.** **RESOLVED — I measured the half the builder could not.**

```
$ GOOS=windows GOARCH=amd64 go build ./core/artefact/ ./services/inference/   # rc=0
$ GOOS=plan9   GOARCH=amd64 go build ./core/artefact/ ./services/inference/   # rc=0
$ GOOS=windows GOARCH=amd64 go vet   ./core/artefact/ ./services/inference/   # rc=0
```

`open_other.go`'s `noFollowOpenFlag = 0` compiles and vets clean on both `!unix` targets, so the declared
state is the actual state: the **presence** half holds there (`os.Lstat` is portable) and the **content** half
does not. The builder's decision to state **which** half survives, rather than merely that a half does, is the
right one and its `open_other.go` paragraph says it precisely. **Not gated**, and the reason is `docs/00`: the
product is a macOS appliance, a gate for a platform it does not ship on cannot run on this box, and a gate
that cannot run reads `ok` (standing gotcha). Recorded as a platform hole with a name, which is what that file
already calls it.

**`H-24SEC-3-7` — `statBlob`'s refusal text is never surfaced to anyone.** **DECLINED, and the builder's own
answer is endorsed.** Do not export `kindName`. (a) `Available` returns a `bool` and that signature is frozen
in this CONTRACT, so the message cannot become reachable without a change no row asks for; (b) a second home
for entry-kind naming, to feed a message nobody reads, is the wrong trade and the builder priced it correctly;
(c) it would rot `g-br-f`, and paying a mutant casualty for unreachable prose is indefensible. **If a future
row makes the presence refusal operator-visible, the honest fix is exporting the one that exists** — which is
exactly what the builder said, and it is the reviewer's call to make then, not now.

---

## 5. The frozen gate I changed, and why

**`G-STOREn` gained one arm: `entry kind`.** This is a change to a frozen gate at acceptance, it is recorded
in `gates/STORE/CONTRACT.md` per `docs/03` §6, and it is a **strengthening** — nothing above it was weakened,
removed or relaxed, and the fix that made arms 1 and 2 green makes this arm green too.

The builder flagged the behaviour (`H-24SEC-3-4`) rather than hiding it, and its proposed remedy — *"if the
reviewer wants it observed it is an ARM on `G-STOREn`, not a new gate"* — is adopted verbatim. **The reason I
acted rather than deferring is that there is a concrete, shippable mutation no gate in the tree could see:**
narrow `statBlob`'s refusal from *not a regular file* to *is a symbolic link*. That is what an engineer who
reads `24SEC-3` as "the symlink row" writes; narrowing a broad check to the case its evidence names looks like
precision. It is strictly weaker — *not a symlink* admits directories, sockets and devices — and under it a
DIRECTORY at `blobs/sha256-<64 hex>` goes back to `Available==true` while `VerifyArtefact` refuses it, which
is `docs/04` #6 and `23STORE-F1/F2`'s *whatever is Available is Openable* broken at the blob level.

**The arm carries its own fixture self-check**, because its teeth depend on the directory entry having a
non-zero `Size()` (else the refusal would come from `G-STOREh`'s size clause and the arm would certify
nothing — `docs/04` #3 wearing a gate's clothes). **And it is honest about the fifo:** a fifo `Lstat`s as 0
bytes, so its refusal today is over-determined; the assertion stays because the behaviour is required and the
two clauses are separately perturbable, but the gate says in its own comment that the arm's teeth are the
directory rather than taking credit for the pipe.

This is the same shape, and the same handling, as the `G-STOREl` `empty-layer-digest` arm added one round ago
on `H-24SEC-2-4`: a real fail-closed behaviour change the builder named, with no observer, added as a
strengthening with the reason recorded.

---

## 6. What the builder was right about — plainly, because this channel is load-bearing

1. **The prediction was made BEFORE the code and it was exact.** Six rots, two units, each named with the
   anchor it would lose, scoped **tree-wide** — `builder r23`'s correction applied *as* a prediction this time
   rather than one step too late. I verified the rot independently before repairing anything: six, the same
   six, in the same two units. This is the discipline the last two rounds asked for, delivered.
2. **`H-24SEC-3-2` was declared as a ROW CANDIDATE and not as a code comment, with the reason stated** —
   *"a residual declared only in a unit-local artefact sits in no queue and waits for nothing"*, citing
   `24STAGE-P9`. That sentence is `24SEC-3`'s own lesson (a CONTRACT declaration is not routing), learned from
   the reviewer's failure one round earlier, and applied by the builder to its own work in the very round it
   was taught. It is now `24SEC-6`. That is the channel working exactly as intended.
3. **The three design decisions in §1 of its report are each right, and each could have gone the other way.**
   `O_NOFOLLOW` as an opt-in **sibling** rather than a widening of the shared flag; the two sites deliberately
   **not** collapsed into one check, because an `lstat`-then-open in `verifyBlob` is check-then-use on a NAME —
   `24STAGE-P6`/`-P9`'s defect in a fix's clothes; and `Available` stats rather than opens, because the frozen
   presence-and-parse semantics and `docs/01` §2.3's cost rule both say so. **Each act asks the kernel once, in
   the form its own syscall allows.**
4. **It priced the mutant casualties and CHOSE on the count** — folding the kind question into `Available`'s
   size line would have cost four casualties instead of two — and then checked, rather than assumed, that the
   survivors still red **for their own reasons** (`gstoree` under `if false && (…)` short-circuits, so the nil
   `FileInfo` is never dereferenced and the mutant reds on the property rather than on a panic standing in for
   it). That is `builder r21`'s law applied correctly and then verified.
5. **It reported both of its own incidents rather than letting them be found**, including the destruction of
   an uncommitted `AUDIT-LOG.md` edit that was not its own. The narrowing it draws from that is right and it is
   new: the standing gotcha is *don't run the exam over a dirty tree* — a **precondition**; the incident says
   the same instrument will **create** that dirty tree if interrupted, so the check belongs **after** every run
   as well as before. **A rot count is not evidence until `git status` is clean.** I have followed it: every
   figure in §1 is from a clean tree and the tree was clean after each run.
6. **It refused to repair the six rotted mutants** (`docs/03` §3) even though it had diagnosed all six
   precisely enough that repairing them would have been trivial. They are mine.

---

## 7. My own errors, named

1. **I wrote an attribution claim into `gstored`'s header before running it, and it was false.** The header
   said the mutation reds *"G-STOREd — the forbidden performance trap — and to nothing else. MEASURED at this
   acceptance."* It also reds **`G-STOREm`**. I found it by running the whole unit under the mutation, which
   is the only reason it is not shipping. **This is the second round running in which *MEASURE THE MUTATION,
   NEVER REASON IT* has caught me in a document that quotes it** — last round it was the `G-STOREk`/`G-STOREl`
   attribution in the CONTRACT, this round it is a mutant header, and the failure mode is identical: writing
   the sentence at the moment I understood the code rather than at the moment I had run it. Corrected in the
   script and in the CONTRACT. **The collateral itself is pre-existing** — the `24SEC-2` form of `gstored`
   folded the same hash into the same oracle and nobody ran the unit under it — **and it is honest**:
   `G-STOREm` reds on its own anti-vacuity self-check, in its own voice, *"FIXTURE BROKEN, not a verdict"*.
   The cause is a **coupling in `G-STOREm`, which is also mine**: it uses `Available` as its oracle for *is the
   mirrored derivation the real one*, so any mutation that changes what `Available` MEANS breaks its
   instrument rather than its property. That is the price of not trusting the mirror and it is the right price
   — a gate that cannot tell it has been unplugged is worse — but **`G-STOREm` is not an independent witness
   under mutations of `Available`**, and I have recorded that where a future round will read it.
2. **My first cut of the arm-3 mutant used `perl -0pi -e 's{…}{…}'` over a pattern and a replacement that each
   carry an unbalanced `{`** — they are the head of an `if`-block — so perl counted the brace and died with
   *"Substitution pattern not terminated"*. It failed **loudly**, which is the only good thing about it; a
   delimiter the text contained silently would have been the mutant that mutates nothing and reports success,
   which is `docs/04` #3 and which this project has already shipped once. Fixed to `#` and the reason recorded
   in the script.
3. **I drafted a "flag" about the builder's report in §8 of THIS DOCUMENT that I had not measured** — that
   `gates/loadverify` is among the units `g-br-h`/`g-br-i` now perturb tree-wide. I measured it before
   shipping: **`gates/loadverify` is `ok` under both**, so the claim was false and it is deleted. It is
   recorded here rather than quietly dropped because it is the **same reflex as error 1, in the same
   document, two sections after I named it** — I had measured `g-br-h`/`g-br-i` against `gates/STORE` and
   generalised the result to a unit I had not run. Measuring first is a habit and I do not have it yet; what I
   have is the discipline of measuring before the sentence ships, and that only caught this by one step.
4. **I nearly shipped `G-STOREn` with one mutant.** My own §4 last round said *"Reviewer owes at re-acceptance:
   G-STOREn's mutant"* — singular — and it was the prover's pass-59 observation that the two halves red
   independently that made me write two. Writing the second is what forced the restraint in the first (leave
   the kind refusal standing), and that restraint is what exposed the gap the third mutant fills. **A gate with
   N separately-perturbable clauses needs N mutants, and I did not derive that from the gate I had written; I
   was told it.**

---

## 8. Queue after this round

`24SEC-3` **CLOSED** (16/16 `gates/STORE`, 10/10 `gates/bounded-read`, all six rots repaired, all seven holes
ruled on). `24SEC-2` and `24SEC-4` remain CLOSED.

**Head of the reviewer queue is now `24SEC-5`, then `24SEC-6`.** Neither is gated this round, and that is a
scheduling statement rather than a judgement: this pass's whole subject was making `G-STOREn` mean what it
claims, and a gate authored in the same pass as the acceptance that exposed the need for it is the one thing
`docs/03` §3 says to keep separated. Both are ready to be gated first thing, and both rows already state the
fixture shape:

- **`24SEC-5`** — the MANIFEST path never got `24SEC-3`'s fix, **and the fix's own stated criterion selects
  it.** `ollama_store.go` derives exactly TWO filesystem paths; one was hardened. **The design question the
  row hands over and I must resolve before writing the gate:** `ReadWhole` sits between `manifestPath` and
  `OpenRegularNoFollow`, it is BR-3's one home for the bound, and **both** of its other callers are on the
  **operator-named** side of the criterion where `open_unix.go` argues at length that no-follow must not be
  imposed. A second `ReadWhole` entry point, or `OpenRegularNoFollow`+bound at this one site, is my call —
  and the anti-vacuity arm is load-bearing in both directions: `SC_LOADOUT` pointing at a symlink must STILL
  WORK. Note the row's arm (1): the refusal prints the **exact size it refused**, so an assertion that the
  refusal carries neither the canary's size nor a byte of its content is not optional.
- **`24SEC-6`** — the ANCESTOR axis (`H-24SEC-3-2` measured). `G-STG-v` is the template to **copy, not
  invent**, and its anti-vacuity arm is what stops the fix bricking the product on macOS (`/var` →
  `private/var`, i.e. every `t.TempDir()`). The row owes me one decision it explicitly did not make:
  `pinnedDirOpenFlags` one unit over is `O_RDONLY|O_NOFOLLOW|O_DIRECTORY`, which would refuse a symlinked
  `blobs` **outright** rather than resolve-once-then-pin — a real consequence for an operator keeping blobs on
  a second disk.

After those, unchanged from `REVIEW-r22-accept.md` §8 — read it there, do not reconstruct it: `24TRIP-P13` →
`24MUT-P14` **arm B** → `H-r19-4` → `H-r19-5` → `24RUN-P6` → `G0.3h` (`H-r17-1`) → `24SRES-P1` →
`24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`) → `H-r20-5` → the 193-mutant sweep → `G0.4e` → `H-r15-3` →
`G2.4f` → `24MUT-P7`.

### One instrument observation, measured this pass, offered as a row candidate

**`scripts/mutants.sh`'s restore failed once, non-deterministically, and the runner cannot say why.** On the
first `--apply-all gates/bounded-read` of this pass, `g-br-c`'s restore reported *"could not restore
services/knowledge/sealed_open.go from 122afc35 — CONTINUING"*, the tree-damage STOP fired correctly, the pass
aborted rather than compounding it, and the mutation was left **staged** in my checkout. I repaired
(`git reset` + `git checkout --`) and re-ran: **10/10 RED, no recurrence**, and every figure in §1 is from the
clean re-run.

**The instrument behaved exactly as `24RUN-P4` designed it to** — it detected damage it had caused, refused to
report a verdict over it, refused to mutate further, printed `git status --porcelain`, and named the
remediation. That is the stop working, and it is a point in its favour.

**The gap is diagnostic, and it is deterministic even though the failure was not.** `restore_tree` runs
`git checkout -q "${rt_base}" -- "${rt_p}" 2>/dev/null` — **git's own error message, the one thing that would
say WHY a restore of a tracked, unmodified-at-base path failed, is discarded**. So the operator is told that
the tree is damaged and given no way to find out how it happened, which for a non-reproducing failure is the
whole of the investigation. Capturing that stderr and printing it with the refusal costs nothing and turns an
unexplainable incident into a report. **Not actioned by me** — `scripts/` is not `gates/`, and this is a
change to the exam's runner that wants a finding and a mutant of its own rather than a reviewer's drive-by.

### Holes in `docs/` found this round

None new. The `just gates` process note from `REVIEW-24SEC-2-accept.md` §8 stands unchanged: `docs/03` and
`gates/README.md` describe `just gates` as *running* the exam, but D0's gates **mutate the working tree**, so
it carries the same commit-first precondition as `just mutants`. Still recorded only in the standing gotchas
and not in `docs/`.

### Nothing to flag in the builder's report

`REPORT-24SEC-3-builder.md`'s figures are re-measured and correct, including the `just gates` row that the
previous round's builder report left as an unsubstituted `JUSTGATES_RESULT` placeholder — this one carries the
real numbers and they match mine. §4's casualty table is right in both directions.
