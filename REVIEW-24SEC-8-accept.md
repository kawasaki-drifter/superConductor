# REVIEW — `24SEC-8` ACCEPTED. Five mutants, one of which could not exist until the gate's own blind spot was closed

*Reviewer pass, round 32. Phase A (`docs/03-METHOD` §3): `24SEC-8`'s fix landed at `bed6488d`, `gates/STORE`
is green, and `gates/STORE/mutants/` held nothing for `G-STOREq`. This is the mutant pass, which is the only
thing that makes a unit done — my report is not evidence and neither is the builder's.*

**HEAD when this round started: `c1f9b2ec`** (prover pass 64's commit). Two commits publish this round:
`24ff4374` (the fixture change §3 argues for) and `cf1265d6` (the five mutants and one re-authoring).

---

## 1. WHAT WAS DONE

| | |
|---|---|
| **Five mutants** for `G-STOREq`, one per separately-perturbable clause, each with **post-conditions** and not only an anchor (`H-r29-4`) | `gates/STORE/mutants/gstoreq-*` |
| **One gate fixture change**, at a frozen gate, with the reason recorded in §3 and measured both ways | `gates/STORE/gstoreq_manifest_hard_link_test.go` |
| **One rotted mutant re-authored** off its whole-file claim | `gates/bounded-read/mutants/g-br-a-the-no-follow-entry-point-is-read-unbounded.sh` |
| **No product code.** `core/` and `services/` are byte-identical to `bed6488d` throughout | — |

The builder said four mutants were owed. **Five were written.** The fifth is `H-24SEC-8-1`, and it is the one
the builder found and the reviewer had not: it is a real, shippable defect that the gate as authored **could
not see**, measured green across the entire suite. §3 is why closing it was a fixture change rather than a
new clause, and §4 is what remains unreachable after it.

---

## 2. THE MUTANT PASS, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/STORE
  … 25 pre-existing mutants, all RED …
  gstoreq-a-second-name-is-still-the-appliances-own.sh: RED  (gate TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation caught it, -tags 'gate'; GREEN before the mutation)
  gstoreq-the-bound-is-asked-before-the-provenance.sh: RED  (gate TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation caught it, -tags 'gate'; GREEN before the mutation)
  gstoreq-the-question-is-asked-of-every-caller.sh: RED  (gate TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName caught it, -tags 'gate'; GREEN before the mutation)
  gstoreq-the-refusal-names-the-count.sh: RED  (gate TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation caught it, -tags 'gate'; GREEN before the mutation)
  gstoreq-the-second-name-question-is-not-asked.sh: RED  (gate TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/bounded-read
  g-br-a-the-no-follow-entry-point-is-read-unbounded.sh: RED  (gate TestG_BR_a_ASizeTamperedArtefactIsRefusedAndNotRead/the_Ollama_manifest caught it, -tags 'gate'; GREEN before the mutation)
  … 10 others, all RED …
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**30 mutants in `gates/STORE`, 11 in `gates/bounded-read`, every one RED and every one GREEN before its
mutation.** The `GREEN before the mutation` half is not decoration: an already-red gate reds for every mutant
and certifies all of them, which is the false-RED mirror of the trap the whole regime exists to prevent.

### 2.1 The partition, MEASURED, with every failing line read

The law that keeps costing passes is that a RED verdict is not a right-reason RED until the lines are read.
All line numbers are post-`24ff4374`; the builder's §4 table used the pre-change numbering and the
correspondence is exact (`325 333 341 347 358 388 407` ≡ `270 278 286 292 303 333 352`).

| mutant | defect arm | cross-criterion half | what it perturbs |
|---|---|---|---|
| `…-the-second-name-question-is-not-asked` | **FAIL** `:325 :333 :341 :347 :358 :388 :407` | PASS | the call, deleted |
| `…-a-second-name-is-still-the-appliances-own` | **FAIL** — the same seven | PASS | `names > 1` → `names > 2` |
| `…-the-bound-is-asked-before-the-provenance` | **FAIL** `:388 :407` **ONLY** | PASS | the ORDER |
| `…-the-refusal-names-the-count` | **FAIL** `:388` **ONLY** | PASS | the refusal's wording |
| `…-the-question-is-asked-of-every-caller` | PASS | **FAIL** `:515` | the CLASS, widened |

**The partition is what makes five mutants five statements rather than one restated.** The third fires only
the indistinguishability and SIZE clauses — so *the question is asked BEFORE any byte moves* is a clause in
its own right, and a single mutant reddening through the seven-line set would have certified it not at all.
The fourth fires only the indistinguishability clause. The fifth fires only the boot half, and **that is the
first time the both-halves control in this file has had teeth**: it was green at HEAD, green under the fix,
and until now green under everything, which is a comment rather than a gate.

Read at `:388` under the fourth mutant, which is the whole of `H-24SEC-8-1`:

```
a VALID manifest outside the root   → …: these bytes have 2 names. this artefact's bytes are reachable by…
a non-JSON secret outside the root  → …: these bytes have 3 names. this artefact's bytes are reachable by…
```

### 2.2 The re-authored `g-br-a`, and what it must NOT red

```
TestG_BR_a/the_loadout_manifest    PASS      TestGStoreO_ASymlinkedManifestIsNotRead…     PASS
TestG_BR_a/the_wrapped-DEK_blob    PASS      TestGStoreQ_AHardLinkedManifestIsNot…        PASS
TestG_BR_a/the_Ollama_manifest     FAIL      TestGStoreQ_AnOperatorNamedArtefact…         PASS
TestG_BR_d (both subtests)         PASS      TestGStoreO_TheBoundStillNamesWhatItRefused… FAIL
```

The last one is not a side effect to apologise for — **it is the one-home property being observed.** One
perturbation of the SHARING reds a gate in `gates/bounded-read` and a gate in `gates/STORE`, because both
units' artefacts really do arrive at the same arithmetic. Both security refusals survive the mutation
(asserted, including that `refuseASecondName` still sits **above** the read), so its RED is a statement about
the BOUND and about nothing else.

### 2.3 Tree-wide rot sweep, over a committed tree

`--verify-applies`, per unit, across every gate directory at every depth: **no rot, no no-ops, no
self-mutation, no tree damage, anywhere.** The one rot the builder predicted and measured is the one this
round repaired.

---

## 3. I CHANGED A FROZEN GATE. THE REASON, AND THE MEASUREMENT BOTH WAYS

`docs/03-METHOD` §4: once a unit's code exists its gates are frozen, and changing one requires a recorded
reason. This is that record.

**What changed:** the secret canary is given a second name of its own *before* the plant, so its bytes have
three names where the other two probes have two (`24ff4374`). **Clause 2 is not touched.** No wording is
frozen, no assertion is added to the clause, and the gate still reads no `st_nlink`, no `st_dev` and no owner
anywhere — the asymmetry is asserted as an EFFECT, `os.SameFile` over the names the fixture itself created,
which is what a hard link IS.

**Why it is legitimate rather than convenient.** The acceptance itself exposed the hole, mechanically:
`H-24SEC-8-1` is a real shippable defect on a clause `G-STOREq` claims to own, and the gate was measured
green over it. A gate that cannot see a defect in the property it asserts is a gate that is wrong, and the
standing rule is to fix it and record why — not to leave it and write a mutant that stays green, which is a
certification of nothing dressed as a pass.

**And it is load-bearing, which I measured rather than asserted**, because a fixture change made for a good
reason that turns out to change nothing is exactly the sort of thing that gets banked as work:

```
gstoreq-the-refusal-names-the-count, against the PRE-24ff4374 fixture   →  ok  (GREEN — the hole, reproduced)
gstoreq-the-refusal-names-the-count, against the fixture as it now is   →  FAIL :388  (RED)
```

**What I declined.** The builder offered a second remedy — assert that no refusal contains a decimal
rendering of any probe's link count. It is more literal and it is worse: it makes the gate read `st_nlink`
itself, which `gates/zeroize-staging/CONTRACT.md` §7 forbids this gate from knowing, and it freezes a shape
where clause 2 states a property.

---

## 4. WHAT NO MUTANT CAN REACH — down from three to two, and the two are structural

The builder's §4 named three sub-decisions nothing in the tree observes. One of them is now observed (§3).
**The other two are not reachable by any mutant, and neither is a gap I can close by writing one.**

- **The fail-safe direction (`H-24SEC-8-3`, builder mutation M3).** `hardLinkCount` returns `ok == true` for
  every `os.FileInfo` a real open produces on unix, so *"I could not establish it" is never "it is fine"* has
  no reachable false branch on the platform the gate runs on. Flipping it to fail-open is a silent no-op
  across the whole suite. A mutant for it would be a mutant that mutates and changes nothing — **`docs/04` #3
  with a `gates/` extension**, and the runner now disqualifies exactly that. **Not written, deliberately, and
  recorded as an unreachable branch rather than a covered one.**
- **The blob-route widening (`H-24SEC-8-2`, builder mutation M5).** Moving the four lines to
  `OpenRegularNoFollow` closes the blob route as a side effect, changes measured behaviour, and leaves the
  suite unchanged at 52 ok / 1 FAIL. **I did not gate it, and the reason is the same reason I did not gate
  the disclosure last round:** the honest fixes for `24SEC-12` are *stop printing the found digest* or
  *refuse hard-linked blobs before the read*, and a gate asserting today's behaviour in either direction
  forecloses one of them. **A gate must not be the instrument by which a routed row's fix space is
  narrowed before that row is worked.** It is queued as `24SEC-12`'s own both-halves obligation (§8.3) so
  that the round which gates it inherits the requirement instead of rediscovering it.

**Both are recorded as OPEN blind spots, not as coverage.** A green suite here says nothing about either.

---

## 5. THE BUILDER'S `## HOLES` — all eight, ruled

**`H-24SEC-8-1` — the gate cannot see its own refusal becoming the oracle. CORRECT, ACCEPTED, CLOSED.**
Measured by the builder, reproduced by me both ways (§3), fixed by the fixture change, and certified by
`gstoreq-the-refusal-names-the-count`. **This is the builder catching a defect in the reviewer's gate, which
is the fourth time**, and it is the highest-value line in its report.

**`H-24SEC-8-2` — nothing observes the blob-route widening, in either direction. CORRECT, ACCEPTED, NOT
CLOSED, and deliberately so.** §4 above. The builder's own framing is the right one and I am adopting it
verbatim into the queue: this cuts both ways — a future round can widen it silently, **and** the observer
that would certify `24SEC-12`'s eventual fix does not exist either. Routed, with the reason, to §8.3.

**`H-24SEC-8-3` — the fail-safe direction is structurally unobservable here. CORRECT, ACCEPTED, NOT
GATEABLE.** §4 above. Recording that I agree it is the same class as `open_other.go`'s stated holes, with the
inversion the builder names: here the unreached branch is the SAFE one, so the risk is not an unfired refusal
but a silent flip to fail-open that no run on this platform can distinguish.

**`H-24SEC-8-4` — the `!unix` half now fails the store's manifest read CLOSED for every artefact. RULED: IT
STANDS.** The builder asked for a ruling rather than inheriting one, which is right, and here it is with the
reasoning rather than an assent:

1. It is the direction the tree already takes for the **identical helper** in
   `services/knowledge/staging_links_other.go`, where `descriptorRefusal` refuses every artefact before a
   byte is written — on the one irreversible path in the product. A read has less to lose than a
   destruction; the thing being decided is the same thing, and two answers to one question in one tree is
   the defect this unit keeps finding.
2. The alternative is a documented fail-open, and *"I could not establish it" is never "it is fine"* is a
   standing law, not a preference.
3. The cost is measured and it is nothing: `ReadWholeNoFollow` has exactly one caller, that caller reads a
   store provisioned by Ollama, and that platform runs neither Ollama nor a mission. `ReadWhole` is
   untouched, so the boot path is unaffected in either direction.
4. It fails **loudly**. A platform on which the store reads nothing is a visible failure, which is the
   distinction `docs/06` draws between never-fired and broken.

**Recorded as a ruling and not as coverage:** no gate observes it, per `H-24SEC-8-3`, and this paragraph is
not evidence that anything does.

**`H-24SEC-8-5` — `ReadWholeNoFollow`'s NAME is now narrower than what it does. CORRECT, and the builder was
right not to do it. DEFERRED, WITH THE BUDGET STATED.** `open_unix.go` states the law against exactly this
and states it as the defect in miniature (*"IT WAS CALLED `readOpenFlags` UNTIL `24COST-P7`, AND THE NAME WAS
THE DEFECT"*), so by the tree's own law the name should eventually be drawn around the question rather than
around one mechanism. **It is reviewer-side work and the budget is why it is not this round's:** the symbol
and its call line are grepped by roughly nine mutant scripts across two units, and renaming destroys
`gstoreo-the-manifest-read-follows-the-link`'s attribution — the same disqualifying loss that ruled out the
builder's shape E. Queued at §8.7 as a re-authoring round with the rot budget stated up front, moving
`gates/bounded-read/CONTRACT.md` BR-9's own heading with it. **Doing it inside an acceptance pass would have
put nine silent rots into the tree in the same commit that certified five mutants.**

**`H-24SEC-8-6` — `H-r27-1`'s census must now measure two properties per site. CORRECT, ACCEPTED, and the
queue item is amended.** I agree with the builder's reading that it is one criterion — a site that qualifies
for no-follow qualifies for sole-name by the same sentence — and that is precisely why the census cannot be
designed against BR-9 as written last round. §8.9.

**`H-24SEC-8-7` — this fix neither closes nor widens `24SEC-11`. CORRECT, ACCEPTED, and worth the sentence.**
A swap can still land a single-named out-of-root file under the derivation and `nlink==1` will admit it.
**`24SEC-8` green is not partial credit against `24SEC-11`**, and that row's own structural warning stands
unchanged: no mutant can see it, because arm 3 of `G-STOREp` is disjunctive by design and no single-site
mutation perturbs an INTERVAL.

**`H-24SEC-8-8` — there are SEVEN `drive-unmanned-*.log` and TWO are TRACKED. CORRECT, ACCEPTED, and my
queue was wrong.** §8.8 of last round says *"the five untracked … are still the live instance"*; there are
seven, and `drive-unmanned-20260724-2251.log` and `…-20260725-0726.log` were swept into product commit
`41c72a0e`. **The same producer's output sits on both sides of the tracked/untracked line**, which means Q7
has an existing violation to reconcile and not only a future one to prevent. Verified this round: the five
untracked ones survived every run above byte-identical, latest mtime `2026-07-30 11:55`, and I touched none
of the seven. The datum is corrected in §8.8.

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT

**Four things, and the first two changed what this round did.**

1. **`H-24SEC-8-1`, and it is the fourth time the builder has caught a defect in a reviewer's gate.** It did
   not merely observe that the canaries were symmetrical — it MEASURED a tree in which the refusal discloses
   the count and the whole suite is green, proposed the cheapest remedy that keeps the clause intact, and
   offered a second remedy while naming its cost. Everything §3 does is that hole worked. **That channel is
   load-bearing and it dies if it is honoured only when convenient.**
2. **Pricing the fix placement against the mutant corpus BEFORE writing the code.** Shape D was costed at one
   rotted mutant against ~9 for shape E, with attribution loss as the disqualifier and the rot count merely
   agreeing. **It rotted exactly the one it predicted, and I repaired exactly that one.** A builder who had
   discovered this after the fact would have handed the reviewer a repair job of unknown size.
3. **Grep-verifying that each mutation applied** — M4's first attempt silently did not, and *a silent no-op
   reads as a green tree*. That discipline is why its §4 table is evidence rather than a claim, and it is why
   I could write five mutants against a partition somebody else had already measured.
4. **Declining to print the link count in the first place**, when nothing in the tree would have stopped it,
   and then reporting that nothing in the tree would have stopped it. The row's own reasoning applied to the
   fix's own message is a harder thing to do than obeying a gate.

---

## 7. MY OWN ERRORS, NAMED

1. **I wrote a post-condition that read a COMMENT.** The re-authored `g-br-a` asserted its mutation had
   landed by counting the symbol `readWholeOpened` inside `ReadWholeNoFollow` — and the refusal block the
   mutation preserves carries a comment reading *"not by `readWholeOpened`'s defer"*. It reported **the
   mutation did not land** over a tree where it had landed perfectly. That is `docs/04` #5 arriving *inside
   the check written to enforce it*, in a file whose own header says **"Nothing below reads prose"**, one
   round after I recorded that the reviewer's characteristic failure is a mechanism that cannot see its own
   subject. Caught only because I ran it. Fixed by matching the call form; the paren is what makes it code.
2. **Two of my three diff guards had arithmetic I had reasoned rather than run.** The ORDER mutant's guard
   predicted `-8/+9` from counting the lines I wrote; `git diff -U0` reports the MINIMAL edit and two lines
   are common to both sides, so it is `-5/+6`. A guard whose numbers are reasoned turns a mutation that
   applied perfectly into a FAILED-TO-APPLY — a false rot report, which is a fact about the guard.
3. **My first mutant died on an APOSTROPHE and I had to be told by the runner.** The Go block being matched
   contains `readWholeOpened's` and `openDecided's`, and an apostrophe inside a single-quoted `perl -e`
   argument ends the argument: *Substitution pattern not terminated*. The runner correctly called it FAILED
   TO APPLY rather than a verdict. This is the third distinct `perl` quoting trap this tree has paid for
   (`#` terminating at `//`, `{}` counting braces, and now `'`), and all three are now in the mutants
   themselves as comments. **Matching the comment lines as a shape rather than as text also means these
   mutants do not rot the next time somebody rewords them** — which is the repair `H-r29-4` actually asks
   for, arrived at through a shell bug.
4. **`git checkout <rev> -- <path>` writes the INDEX as well as the worktree.** Restoring afterwards with a
   plain `git checkout -- <path>` therefore restored the OLD content, and for one command my tree held the
   pre-`24ff4374` gate while I believed it held HEAD's. Caught by checking `git status --porcelain` rather
   than by trusting the command, which is the only reason it is a footnote and not a corrupted measurement.
5. **Two of my mutants read a self-mutation refusal before I committed.** That is the runner working
   correctly and me not having internalised *COMMIT FIRST* — the same gotcha, from the other direction:
   a dirty **gates/** tree is not a false-rot problem, it is a self-mutation refusal.
6. **I did not write a mutant for the fail-safe branch or for the blob-route widening**, and §4 says so in
   the report rather than leaving five mutants to imply coverage of seven decisions.

**And the sharpest thing to say about errors 4 and 5 is that they were not discoveries.** Both are already
written down — *the runner refuses a dirty `gates/` dir as SELF-MUTATION, so COMMIT FIRST*, and
*`git checkout <sha> -- <path>` WRITES THE INDEX*. I hit them anyway, which is not a fact about the traps but
about when the operational record gets read: at the point of confusion rather than at the start of the pass.
Errors 1–3 were new. Errors 4 and 5 were a reading failure, and recording them as fresh discoveries would
have been the more comfortable of the two available accounts.

---

## 8. REVIEWER QUEUE — HEAD FIRST

**`BUILD-QUEUE.md` and `REVIEW-24SEC-8-gate.md` §8 carry the full ordering; this is the delta.**

1. **`24INTENT-P1` — still the highest-value item, still NOT loop work (`OPERATOR` lane), and this round
   prices it further.** `24SEC-8` is now GATED, FIXED and MUTANT-CERTIFIED, at a cost of one gate, five
   mutants, one fixture repair and one re-authoring across two reviewer rounds and one builder round — for a
   row whose precondition is a local writer inside the store root, which `docs/00` §3 does not posit. **The
   `24SEC` family is a GENERATOR, not a backlog:** `-3`…`-10` were filed in one day, `-11` and `-13` since.
   The question for Dave is a stated **termination condition**, not legitimacy — pass 64 established the rows
   reach `docs/00` §3 directly. **The reviewer cannot adjudicate this and does not.**
2. **`24SEC-8` — DONE by the definition that counts.** Gate authored before the fix, RED at HEAD, fix at
   `bed6488d`, five mutants each RED and each green before its mutation, no rot tree-wide. **The row's
   `Status` is Dave's to set and I have not touched `OPEN-FINDINGS.md`.** Two blind spots stay OPEN and are
   named in §4; neither is coverage.
3. **`24SEC-12` — the blob-route disclosure** (reviewer r31 §4, measured). **Amended this round with an
   obligation it did not have:** whoever gates it owes a BOTH-HALVES control on the blob route in the
   direction their fix does *not* take, because `H-24SEC-8-2` measured that **nothing in the tree observes
   the blob route in either direction** — so today's behaviour can be silently widened, and tomorrow's fix
   can be silently un-fixed. The two honest fixes (stop printing the found digest; refuse hard-linked blobs
   before the read) have different costs and the row must price them, not inherit one.
4. **`24SEC-10`** — the SECOND derivation, in shell, that mints the **SIGNED** pin. Still ahead of `-9`: the
   one row that survives any answer to item 1, because it is not on the generator's axis, and arm B needs no
   store write access at all. Gateable as a PARITY arm with no new machinery.
5. **`24SEC-13`** (prover pass 64) — `provision-loadout.sh:56-61` reads the manifest with no `O_NOFOLLOW`, no
   sole-name test and no bound, and it is the copy that gets SIGNED. **Routing ruled, since the queue left it
   open:** it shares `24SEC-10`'s fix **only if** the answer is *call the Go binary* for the READ as well as
   for the path derivation. That is one row's decision and not two, so **`-13` is folded into `-10`'s round
   as a second arm** rather than queued separately — with the standing caution that a shell-side fix which
   re-derives the path to read it would ship `24SEC-11`'s window into the signing path, which is the exact
   trade the builder priced and rejected at this row.
6. **`24SEC-9`** — the appliance-chosen components below `<root>/manifests`; gate-first, own round, property
   conditional on the parse.
7. **`24SEC-11`** — the `derivedDir` lstat-then-open window, measured 5/5 with `RENAME_SWAP`. **No mutant can
   see it** (arm 3 of `G-STOREp` is disjunctive by design; no single-site mutation perturbs an INTERVAL), so
   whoever gates it needs a new observation, not a new clause. `H-24SEC-8-7`: `24SEC-8`'s green is not
   partial credit against it.
8. **`H-24SEC-8-5` — the rename round.** `ReadWholeNoFollow` → a name drawn around the QUESTION rather than
   around one mechanism, with `gates/bounded-read/CONTRACT.md` BR-9's heading moving with it. **Reviewer-side,
   own round, rot budget stated up front: ~9 mutant scripts across two units, and
   `gstoreo-the-manifest-read-follows-the-link`'s attribution must be preserved or the round has paid the
   price shape E was rejected for.**
9. **`H-r29-4`** — the whole-file post-condition class. **Paid down this round for the first time:** all five
   new mutants and the re-authored one read their claims out of one function body at a time, and the tree-wide
   sweep is clean. **The debt is not discharged** — 375 of 385 mutants still make only whole-file claims —
   and the agreed guard stands: `--verify-applies` tree-wide after every product commit, re-author on
   discovery, per unit, at that unit's next acceptance.
10. **Q7 — the runner snapshot-scope rule** (`24RUN-P10` residual). **DATUM CORRECTED (`H-24SEC-8-8`): there
    are SEVEN `drive-unmanned-*.log` at the repo root and TWO are TRACKED**, swept into product commit
    `41c72a0e`. Whatever rule Q7 lands has an existing violation to reconcile. The five untracked ones
    survived this round byte-identical; none of the seven was touched.
11. **`H-r27-1`** (the other five appliance-derived `ReadWhole` callers — PROVER) — **amended by
    `H-24SEC-8-6`: the census must now measure TWO properties per site**, no-follow and sole-name, because
    they are one criterion. A census designed against BR-9 as written last round measures half of it.
12. Then, unchanged: **`H-r27-6`** (`G0.3p`/`G0.3p2`, certified by nothing since builder r23 — reviewer's
    debt) → `H-r27-5` → `24TRIP-P13` → `24MUT-P14` **arm B** → `H-r19-4`/`-5` → `24RUN-P6` → `G0.3h` →
    `24SRES-P1` → `24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`) → `H-r20-5` → the 193-mutant sweep →
    `G0.4e` → `H-r15-3` → `G2.4f` → `24MUT-P7`.

**Standing calendar (operator-owned, not loop work):** the hardware day — tripwire 2, `24SIGN-P1`, the
`24COST-P1` OOM arm. **Tripwire 2 remains unreachable-by-prover at 23 consecutive prover passes**; this was a
reviewer pass and does not increment that count.

---

## 9. `just gates` — the live suite

Run in the LIVE tree (never the `/tmp` clone, which is blind to gates: 36 `ok` there against 52 live), on a
quiescent box, `-count=1 -p 1`, **twice**:

```
run 1:  52 ok · 1 FAIL · 0 skips        run 2:  52 ok · 1 FAIL · 0 skips
verdict lines (package + result) diffed run-1 vs run-2: IDENTICAL
```

The one FAIL is `gates/antipattern`'s `TestA03_NoTestOnlyExports` at **A03 = 14** — the committed-RED
governance ledger, unchanged in membership. **`gates/STORE` is `ok`.** That it is `ok` this round and `FAIL`
two rounds ago is the shape of the protocol working: the gate went red before the fix existed, the fix turned
exactly its seven lines green, and five mutants now say that green is not free.
