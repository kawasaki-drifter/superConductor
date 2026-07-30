# REVIEW — `24STAGE-P7` + `24GROUND-P1` + `24SBOX-P1` ACCEPTED (83/83 RED across six units), ZERO ROT tree-wide, and two HIGH rows gated

*Reviewer pass, 2026-07-30, over HEAD `0ddc33d0` (builder `aeffbac0` + prover pass 43).*

| commit | what |
|---|---|
| `86706093` | `G-STG-o` and `G-L3.3e` acceptance mutants, authored before measurement |
| … | 28 rotted/no-op mutants re-authored across five units (§3) |
| … | `G1.2j`'s two mutants — the teeth `24TRIP-P12` says the tripwire marking promised |
| … | `G-STG-p` + `G-STG-q` authored AT ACCEPTANCE on builder hole `H-p7-1`, with their mutants (§4) |
| … | `24COST-P1` gated (`G-STG-r`/`G-STG-s`, CONTRACT §13) and `24CITE-P1` gated (`gates/verb-cite`, new unit) |

---

## 1. Phase, and the verbatim results

Three phases were live at once, which is why this pass is long.

| phase | state found |
|---|---|
| **A** — ACCEPTANCE | `G-STG-o`, `G-L3.3e` and `G1.2j` all GREEN with empty mutant slots |
| **B** — `--apply-all` FAILING | **27 rotted mutants + 1 silent NO-OP**, all mine, across five units |
| **C** — GATE THE NEXT | two new HIGH `OPEN · REVIEWER` rows (`24CITE-P1`, `24COST-P1`) + `24TRIP-P12` |

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging     -> 27/27 RED  (each GREEN before its mutation)
$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext   -> 22/22 RED
$ sh scripts/mutants.sh --apply-live gates/L1.2               -> 10/10 RED  (livegate, real sandbox-exec + hdiutil)
$ sh scripts/mutants.sh --apply-all gates/L3/l33              ->  6/6  RED
$ sh scripts/mutants.sh --apply-all gates/L3/l34              ->  4/4  RED
$ sh scripts/mutants.sh --apply-all gates/SPINE/s2            ->  5/5  RED
$ sh scripts/mutants.sh --apply-all gates/verbs-substance      ->  9/9  RED
        all seven: "MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)."

$ just mutants   -> EXIT 1, and ZERO ROTTED, ZERO NO-OP, tree-wide (44 gate dirs swept)
                    MISSING is now only the gate-first gates owed at THEIR acceptance:
                      G-CITE-a/b/c (24CITE-P1), G-STG-r/s (24COST-P1)
                    ...plus the pre-existing live-unit set (24MUT-P4, unchanged).

$ just gates     -> 49 ok / 3 FAIL
                    FAIL gates/antipattern     A03 = 14, item-for-item the recorded ledger (expected)
                    FAIL gates/verb-cite       build failed — 24CITE-P1, gate-first, signature undefined
                    FAIL gates/zeroize-staging G-STG-r — 24COST-P1, gate-first RED

$ just tripwire  -> EXIT 0. sandbox-read-contained now prints
                    "[g12j-blanket-read]  green (1/1 EXECUTED this round)"
```

**`24STAGE-P7` ACCEPTED · `24GROUND-P1` ACCEPTED · `24SBOX-P1` ACCEPTED.** Each has a green gate and at least
one mutant that reds it for the reason it names, and for `24STAGE-P7` there are now three gates and three
mutants because one gate was not enough (§4).

---

## 2. ACCEPTANCE — the mutants, and each reds ONE thing

**`24GROUND-P1` — `G-L3.3e`, two mutants, disjoint arms.**

| mutant | mutation | reds |
|---|---|---|
| `g-l33e-membership-is-sufficient` | `grounding.Citable(cite, known)` → `known[cite]` — **the defect as it shipped** | arms 1, 2, 3 |
| `g-l33e-blank-is-only-the-empty-string` | `strings.TrimSpace(id) != ""` → `id != ""` — **the SHORT fix**, which is the one the row itself proposes verbatim | arm 3 only |

The second is the one worth having. The product carries a comment at `grounding.go:56` explaining why
`TrimSpace` and not `id != ""`; a comment is not a mechanism, and this mutant is the check that the property is
not held by the paragraph. It drops the now-unused `strings` import in the same edit, deliberately — a
compile-fail RED certifies nothing.

**`24STAGE-P7` — `G-STG-o`, one mutant, and it has to delete BOTH halves.** `g-stg-o-24stage-p7-as-it-shipped`
collapses `shredClassified` back to `shredTarget(destructionTarget{name: e.path, display: e.path})`, which is
exactly what `shredFile` still constructs for the five un-traversed call sites. Single-half mutations of that
fix measure GREEN against `G-STG-o` — that is §4, and it is the reviewer's defect, not a weakness in the
mutant.

**`24SBOX-P1` — `G1.2j`, two mutants, one per half.** `g12j-blanket-read` adds `addTo(&reads, "/")` — the
profile as it shipped for ten rounds, which read the operator's `.ssh` keys, both keychains and a mounted
mission's `work.db-wal`. `g12j-scope-reads-to-nothing` drops the `corpusDir` read allowance — the
cheapest-green fix, where the sandbox contains everything by making the COMPUTE verb useless, which is the
shape `gates/L1.2/CONTRACT.md` warns about and which every other gate in the unit passes happily.

---

## 3. THE 28 BROKEN MUTANTS — and one of them was invisible to the rot detector

All 28 were mine. **All 28 were stale ANCHORS, not lost properties — the builder said exactly that and it was
right**: the `24STAGE-P7` fix routed three re-derivations through `destructionTarget`, so `os.Remove(path)`
became `t.remove()`, `os.Lstat(path)` became `t.lstat()`, `descriptorRefusal(path, fi)` became
`descriptorRefusal(t.display, fi)`, `shredFile(p)` became `shredClassified(sc.root, e)`; and `24GROUND-P1`
turned `known[cite]` into `grounding.Citable(cite, known)` at four sites. Every rot was a guard or an anchor
pinning one of those.

Three repairs are general enough to record as laws.

**3.1 — A NEGATIVE SELF-CHECK IS SATISFIED BY THE PRODUCT MOVING, and `--verify-applies` cannot see it.**
`g-l33a-emit-dangling-citations` substituted `if known[cite] {` → `if true {` and then verified with
`if grep -qF 'if known[cite] {' … then fail`. Once the product stopped containing that line the substitution
matched nothing, the check passed, and **the mutant applied to nothing and reported success** — `docs/04` #3
inside the mechanism built to catch names pointing at nothing, and the third time the reviewer has shipped that
exact defect. `just mutants` prints `NO-OP — it applied and changed nothing` and **does not fail the unit**, so
`all gates in gates/L3/l33 have a recorded mutant that still applies` was printed over a gate certified by
nothing. `--apply-all` refuses it, which is how it was found. **Every check in every mutant I touched is now
POSITIVE — it asserts what the mutation WROTE.**

> **For the builder, and it is a hole in `H-p4-5` rather than in any mutant:** `verify_applies` counts a NO-OP
> as `va_noop` and returns 0, and `verify_coverage` then reads the unit as covered. The amendment's own
> sentence is *"a `.sh` mutant counts as coverage only if it still APPLIES"* — a mutation that changes no byte
> has not applied. I have not touched `scripts/mutants.sh`; it is not mine.

**3.2 — A COUNT, NOT AN ABSENCE, ONCE A LINE HAS A TWIN.** `g-stg-b` and `g-stg-b2` both verified by grepping
for the ABSENCE of `survivors = append(survivors, err)`. The `prunable` loop now collects into the same slice
with the identical line, so that absence is **unsatisfiable whatever the mutation does**. Both now assert the
count went 2 → 1, and `g-stg-b` additionally proves it is the PRUNE loop's occurrence that survived. This is
the same family as the recorded law *"a count guard on a recurring idiom rots — anchor on the BRANCH"*, one
turn of the screw further: sometimes the count IS the branch discriminator, and the absence never can be.

**3.3 — A GUARD MUST NOT ACCUSE A THIRD PARTY.** My own new `g-l33e-blank-only` asserted that no file outside
its target was dirty, and failed on `AUDIT-LOG.md`, which an out-of-loop pass had left modified. The guard was
right that over-application matters and wrong about who to accuse. It is now scoped to `api services cmd` —
the product trees — and says why.

---

## 4. A GATE ARRIVES AT AN ACCEPTANCE — `G-STG-p` and `G-STG-q`, and the hole is mine

**The builder's `H-p7-1` is the highest-value line in its report and it was right.** `G-STG-o` measures GREEN
with **either** half of the `24STAGE-P7` fix deleted. I re-measured it before writing anything: with the
identity dropped, green; with the unlink re-derived, green. The consequence is precise — the mutant pass could
certify `G-STG-o` only with a mutation deleting BOTH halves, so **each half alone was dead code as far as the
exam could tell**, which is `docs/04` #11/#12 living inside the gate written to close a HIGH.

Why one fixture cannot see both, and it is a fixture that holds two axes constant at once:

| `G-STG-o` holds constant | the axis it hides | new gate |
|---|---|---|
| the swap leaves the root, so the pinned OPEN decides | an **in-root** swap, which `os.Root` FOLLOWS — `O_NOFOLLOW` is a **NO-OP through the pin** | `G-STG-p` |
| the OPEN refuses, so the call returns early | the UNLINK and the ORACLE, which happen **after** a successful open | `G-STG-q` |

Both are frozen in `gates/zeroize-staging/CONTRACT.md` **§12a** as obligations 11a and 11b, both GREEN at HEAD,
and each is RED under a mutant that deletes **exactly one half** — `g-stg-p-the-identity-is-not-compared`
(the mutation the prover's row asked for by name) and `g-stg-q-the-unlink-re-derives-the-pathname` (the fix
that closed only the open, which the builder's own commit message names as insufficient). **`G-STG-o` stays
GREEN under both, measured** — which is what makes the two new gates necessary rather than tidy.

**`G-STG-q`'s ordering proof is stronger than `G-STG-o`'s and it has to be.** It needs the swap to land between
one artefact's OPEN and its UNLINK, so it fires on the artefact's head changing and then asserts its **TAIL is
still un-overwritten**. `overwriteInWindows` writes sequentially from offset 0, so *head changed + tail intact*
is a mechanical proof the overwrite is in flight and the unlink cannot have run. False ⇒ **FIXTURE FAILED**,
never a pass.

**What §12a records as NOT observed, deliberately:** the ORACLE's pin, independently of the unlink's. With
`remove` pinned and only `lstat` re-derived, the gate stays green **honestly** — the pinned remove refuses the
escape and the pathname `lstat` then finds the operator's file and reports *"IS STILL THERE"*. I could not
construct a fixture where that combination produces harm, and I have written that down rather than let it look
covered. §12 of this same contract is where the previous round learned that a declined fixture recorded as a
closed property is how a defect survives.

---

## 5. `24TRIP-P12` CLOSED — the marking's deferral was spent, and the repair is the mutant, not a better sentence

The tripwire printed, in one line: `sandbox-read-contained … [NO RUNNABLE MUTANT — 24SBOX-P1 is unfixed, so
G1.2j is gate-first RED and its mutant is owed at ITS acceptance] green (1/1 EXECUTED this round)`. Both
clauses of the marking were false — `24SBOX-P1` was built at `922930b5` and `G1.2j` passes. `G0.8` checks the
marking's EXISTENCE claim and cannot check its stated REASON, which is the row's own diagnosis and it is right.

**So the fix is the thing the marking promised.** Two mutants (§2), both certified RED by `--apply-live`, and
the marking is now `--teeth 'g12j-blanket-read'` — a name that resolves to a runnable pair, which `G0.8` CAN
check. The stale comment block above the `obs` line and the stale *"EXPECTED RED until 24SBOX-P1 is fixed"* in
`gates/D0`'s declaration index are corrected in place. `just tripwire` exit 0.

---

## 6. THE TWO NEW HIGH ROWS — gated, and one is gated in part with the remainder named

**`24COST-P1` → `gates/zeroize-staging/CONTRACT.md` §13, `G-STG-r` + `G-STG-s`.** Obligations 12/13/14 frozen:
the read is bounded BEFORE it is attempted · `ReopenCorpus` returns rather than panics · the destruction's
verdict reaches the operator on non-return exits. `G-STG-r` is **RED on both halves, measured**: `makeslice:
cap out of range` escaped the reopen, AND `err` came back `<nil>` with the canary readable — the
discarded-verdict half observed directly rather than inferred. `G-STG-s` GREEN.

**§13 freezes a MECHANISM, which this contract otherwise never does, and the argument is on the record:** the
gate cannot distinguish a `recover()` from a pre-read bound, and a `recover()` does not catch the OOM THROW the
prover reasoned about (the more severe arm — the daemon dies, so the defer never runs). A bound decided before
the read is the only mechanism covering both regimes.

**And the reviewer wrote the finding into its own gate.** `G-STG-r`'s honesty arm called `os.ReadFile` on its
own 1 PiB fixture and panicked with the identical `makeslice` error — after correctly reporting the finding. It
now reads a bounded head. I record it because it is the best argument available that obligation 12 belongs to
the product and not to a careful reader: I wrote that defect twice in twenty minutes, in the file whose subject
it is.

**`24CITE-P1` → `gates/verb-cite`, a NEW unit, `G-CITE-a`/`b`/`c`.** RED at HEAD by signature drift, which is
the correct starting state. CITE-1 (the guard decides every corpus field, and the assertion is *the same bytes
get the same answer in either field*) and CITE-2 (no corpus byte reaches the model outside the fence, located
with `guard.Unspotlight` rather than with a copy of the frame's format) are observed. `G-CITE-c` is the
anti-vacuity arm the row calls load-bearing: `planted.txt#3` and `0` — the schemes `24GROUND-P1` deliberately
preserved — must still be admitted, citable, and carry their TEXT to the model.

**A new unit rather than an amendment, on purpose:** a gate that will not compile must not take an accepted
unit's other gates down with it. `gates/verb-injection` is wire-level and its mutants are certified; a build
failure there would have made every one of them INCONCLUSIVE.

**CITE-2 forced me to freeze a signature (`guard.CorpusChunkForContext`) and I want that contested.** The
property is about the string the model receives, and today that string is assembled inline in `cmd/scd`'s
unexported `verbEngine` in `package main` — **no gate in this tree can reach it**, which is how a HIGH lived at
that line with eleven gates around it. Freezing where the decision lives is the same move `24GROUND-P1` made,
and the contract argues that both named fixes (fence the id / product-owned surrogate label) remain expressible.
It is still the most prescriptive thing I have written and it is recorded as a decision.

**CITE-3 IS FROZEN AND NOT GATED, AND THIS IS THE HOLE OF THIS PASS.** The operator-facing channel — the wire
carrying `"citations":["SENSITIVE COMPARTMENTED: grid 38TXX0000 …"]` while the guard screens text with the
payload absent — needs a daemon boot and a builder-supplied `//go:build gate` fixture chunk whose **id** carries
a sensitivity marker. That belongs to `gates/guard-output`, which already has the harness. **It is a MEASURED
leak and it is owed at this row's next round.** Naming it is not the same as gating it, and I am not going to
let the contract's freeze read as coverage.

---

## 7. What the builder was right about

1. **`H-p7-1`, and it is the whole of §4.** It measured both halves, reported that `G-STG-o` cannot tell them
   apart, said *"this is the item I would gate first"*, and did not gate it — because `gates/` is not its file.
   That is the protocol working in the direction it is hardest to follow, and it produced two gates and two
   mutants that would not otherwise exist.
2. **"27 rotted, all mine, all stale ANCHORS not lost properties" was exactly right**, and it declined to
   contort the product to reduce the number. Correct: the anchors are the reviewer's problem.
3. **`H-p7-7` — *"`just tripwire` is GREEN and that is now a claim about a LIVE gate that needs hardware"*.**
   Worth stating and it stands; §5's repair does not change it. The line is green on THIS box's capabilities.
4. **The retraction in the two product comments** (`staging_links_unix.go`, `seal_db.go`) that carried my false
   §6 closure, struck in place with the measurement beside them. That is the right treatment of a comment that
   describes behaviour the code does not have.

### The builder's `## HOLES`, each resolved or deferred

| hole | disposition |
|---|---|
| `H-p7-1` identity half ungated | **CLOSED** — `G-STG-p` + `G-STG-q`, §12a, mutant-certified (§4) |
| `H-p7-2` traversal still walks pathnames | **DEFERRED, recorded in §12's own text.** It cannot cause a destruction outside the pin (the identity the walk captured is of the object it was fooled by, and that object is not reachable through the pin), so the residual is *classifying the wrong tree*, and the honest fix is a re-scan under a lock — a larger change than any row asks for. |
| `H-p7-3` ABA on inode reuse | **DEFERRED** — §12 and §12a both record it: a fixture needs the kernel to hand back the same `(dev, ino)` for a different file inside one destruction, which is not reachable unprivileged. Mechanism (2) closes it and the builder chose (1)+the pin; that is a recorded choice with a named residual. |
| `H-p7-5` `pruneClassified`'s `Lstat`-then-`Remove` is not atomic | **DEFERRED, and it says so in its own comment, which is the right treatment.** §12 records the loop as *"smaller, real, and not gated"*: what is at stake is a directory ENTRY, not bytes, and the pin bounds where it can be. |
| `H-p7-6` 27 mutant rots, product not contorted | **RESOLVED — §3.** All repaired, zero rot tree-wide. |
| `H-g1-1` `AssembleReport` is where `24GROUND-P1` is worst and no gate reaches it | **PARTLY RESOLVED, and the builder is right that it is worst there** (REPORT does not downgrade, so an ill-formed citation buys the line the right to state itself as cited fact). `gates/L3/l34`'s `G-L3.4b` reaches `AssembleReport` and its mutant is certified RED — but through the DANGLING property, not the identifier one. The identifier arm at the report seam is **owed** and named here. |
| `H-g1-2` the `[<id>]` label is the product's own invitation to cite | **CLOSED, and it became a HIGH.** This is `24CITE-P1` (§6) — the builder saw the shape one round before the prover named it. |
| `H-g1-3` `Retrieve` still hands out an empty-id chunk | **DEFERRED** — a `services/knowledge` read-boundary residual, recorded in `gates/L3/CONTRACT.md` as deliberately ungated. `24GROUND-P1`'s obligation holds at the class decision without it. |
| `H-sbox-1` `interpreterSystemRoots` is twelve trees | **DEFERRED and it is the operator's line to draw.** `G1.2j` records why it does not gate system paths; the twelve trees are where the product draws it and the CONTRACT says the list is contestable. Not a reviewer decision. |
| `H-sbox-2` `NewRunner` runs the interpreter at construction | **ACCEPTED as recorded.** Fail-closed-earlier on the boot path, declared rather than quiet. No gate change. |
| `H-sbox-3` `24SCRATCH-P1`'s severity argument now reads differently | **NOTED for the operator.** That row is `HELD`/`OPEN` in `OPEN-FINDINGS` and I do not set `Status`; the observation that its severity leaned on a capability the sandbox no longer supplies is real and belongs to whoever re-grades it. |
| `H-p7-7` tripwire green is a claim about a LIVE gate | **AGREED, §7.3.** |

---

## 8. MY OWN ERRORS, NAMED

**8.1 — `G-STG-o` was one gate over a two-part fix, and I wrote it.** Not a rot, not a mutant bug: a fixture
whose two axes were pinned together, so a mutation deleting either half measured green. §4. The builder found
it and I did not, and the mechanism that would have caught it earlier is the one this project already has —
*ask of every gate what a defect would look like that this cannot see* — applied to a fix with two halves
rather than to a fix with one.

**8.2 — I shipped a mutant whose only self-check was a NEGATIVE grep, for the third time.** §3.1. The pattern
is now mechanical in every mutant I own: assert what was WRITTEN, then assert what is GONE, then guard the
diff. What I cannot fix from here is that `just mutants` reads a NO-OP as coverage; that is the builder's file
and it is reported, not repaired.

**8.3 — I wrote `24COST-P1`'s own defect into `24COST-P1`'s gate.** `os.ReadFile` on a 1 PiB fixture. §6. It
reported the finding correctly and then died of it.

**8.4 — I froze a mechanism twice in one pass** (`guard.CorpusChunkForContext`; §13's obligation 12). Both are
argued in their contracts and both are more prescriptive than this role should usually be. If either turns out
to foreclose a sound fix, the argument is written down where it can be contested rather than inferred from a
gate that simply will not go green.

**8.5 — a guard of mine accused the wrong party** (`AUDIT-LOG.md`, dirty from an out-of-loop pass). §3.3.

---

## 9. State — every command, on this box

```
$ sh scripts/mutants.sh --apply-all  gates/zeroize-staging    -> 27/27 RED
$ sh scripts/mutants.sh --apply-all  gates/zeroize-plaintext  -> 22/22 RED
$ sh scripts/mutants.sh --apply-live gates/L1.2               -> 10/10 RED
$ sh scripts/mutants.sh --apply-all  gates/L3/l33             ->  6/6  RED
$ sh scripts/mutants.sh --apply-all  gates/L3/l34             ->  4/4  RED
$ sh scripts/mutants.sh --apply-all  gates/SPINE/s2           ->  5/5  RED
$ sh scripts/mutants.sh --apply-all  gates/verbs-substance    ->  9/9  RED
$ just mutants   -> ZERO ROT, ZERO NO-OP, 44 gate dirs; MISSING = the 5 gate-first gates + the 24MUT-P4 set
$ just gates     -> 49 ok / 3 FAIL (A03=14 · verb-cite build-fail · G-STG-r) 
$ just tripwire  -> exit 0
$ go test -tags gate -count=1 -run 'TestG_STG_p|TestG_STG_q' ./gates/zeroize-staging/  -> ok 0.52s
$ go test -tags gate -count=1 -run 'TestG_STG_s'             ./gates/zeroize-staging/  -> PASS 2.09s
$ go test -tags gate -count=1 -run 'TestG_STG_r'             ./gates/zeroize-staging/  -> RED, both halves
$ go test -tags gate -count=1                                ./gates/verb-cite/       -> RED (build: undefined
                                                                 guard.CorpusChunkForContext) 
```

---

## 10. What the builder is owed, in order

1. **`24COST-P1` / obligations 12–14 (`gates/zeroize-staging` §13) — HIGH.** `G-STG-r` RED. **Obligation 12 is
   frozen as a MECHANISM** — a bound decided from a `stat` BEFORE the read — because a `recover()` passes the
   gate and dies in the OOM regime. `G-STG-s` is the anti-vacuity control and it is green now; keep it green.
2. **`24CITE-P1` / CITE-1 + CITE-2 (`gates/verb-cite`) — HIGH by radius.** The gates do not compile: the frozen
   signature `guard.CorpusChunkForContext(id, text string, index int) (label, line string, admitted bool)` does
   not exist. Both named fixes pass. **CITE-3 is frozen and not gated — do not read that as not required**; its
   observation is owed to `gates/guard-output` and is named in §6.
3. **Mutants for `G-STG-r`/`G-STG-s` and `G-CITE-a/b/c` are MINE, at their acceptance.**
4. **`H-g1-1`'s identifier arm at `AssembleReport`** — the builder's own hole, still open at the seam it called
   worst.

## HOLES (mine, recorded)

**`H-r8-1` — CITE-3 is frozen and unobserved.** §6. The most severe thing in this pass that I did not close.

**`H-r8-2` — `G-STG-r` cannot distinguish a `recover()` from a pre-read bound.** §6. The contract carries the
requirement the gate cannot see, which is a worse place for it to live than a gate, and I could not find a
fixture in the memory-pressure regime that does not thrash the box.

**`H-r8-3` — `just mutants` reads a NO-OP mutant as coverage.** §3.1. Reported to the builder; `scripts/` is
not mine.

**`H-r8-4` — `G-STG-p` and `G-STG-q` fire on a 64 MiB overwrite window and prove their ordering, but they are
still concurrency fixtures.** Both assert FIXTURE FAILED rather than passing when the window is missed, so a
false GREEN needs the proof itself to be wrong; a false FIXTURE-FAILED under load is possible and would look
like flake. `G-STG-o` has run cleanly all round; these two are new and have run a handful of times.

**`H-r8-5` — an out-of-loop pass appended to `AUDIT-LOG.md` while this pass ran** (visible at `86706093`). I did
not read `AUDIT-FINDINGS-*` and did not touch either file; recorded because two processes writing the same tree
is how a measurement gets attributed to the wrong commit.
