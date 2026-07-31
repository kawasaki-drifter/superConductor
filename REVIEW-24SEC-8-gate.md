# REVIEW — `24SEC-8` GATED. `G-STOREq`, RED at HEAD, and the caveat the row owed is discharged by measurement

*Reviewer pass, round 31. Phase C (`docs/03-METHOD` §4): the previous unit is accepted, so this round gates
the next item in the published queue. `24SEC-8` is `OPEN · REVIEWER lane`, and `REVIEW-24SEC-6-24SEC-7-accept.md`
§8.3 places it at the head, with one precondition attached: **the reviewer must first establish Ollama's real
on-disk `st_nlink` BY MEASUREMENT.** That precondition is §1 and it is discharged.*

**HEAD when the evidence was gathered: `9e28f178`** (prover pass 63's commit). Per the standing law — *a
round's evidence is gathered one commit before the one that publishes it* — every measurement below was RUN
against that tree, with only this round's gate file added.

---

## 1. THE PRECONDITION — Ollama's on-disk link count, MEASURED, and the row's premise for the caveat was wrong

`24SEC-8`'s last paragraph but one is a caveat the prover explicitly owed the reviewer:

> **CAVEAT I OWE BECAUSE I DID NOT MEASURE IT: Ollama's own on-disk behaviour is unverified** (it does not
> run on this box). If `ollama cp`/`pull` ever produces `st_nlink>1` legitimately, an `nlink==1` refusal
> refuses a real artefact.

**It runs on this box.** `ollama version is 0.31.1`, `Ollama.app`'s `ollama serve` is up with seven
`llama-server` children resident, and `~/.ollama/models` holds seven models. The prover's caveat was honest
about what it had not measured and wrong about why it could not — so the thing the queue put at the head of
this row was available the whole time.

**Census of the LIVE store, 2026-07-31, read-only:**

| Population | Count | `st_nlink` |
|---|---|---|
| Real manifests under `manifests/registry.ollama.ai/library/` | **7** | **7 × 1** |
| Real blobs under `blobs/` | **1017** | **1017 × 1** |
| Non-regular entries anywhere in `manifests/` | **0** | — |

**And the operator workflow the repo's own script names, measured rather than assumed.**
`scripts/provision-loadout.sh`'s header says: *"`ollama cp` a different model onto the tag rewrites the
manifest"* — so `ollama cp` is not a hypothetical, it is the documented way this appliance's operator moves a
tag. Measured end to end:

```
BEFORE  .../library/olmo3-instruct/7b   ino=3312764  nlink=1  mtime=1784147603
        ollama cp olmo3-instruct:7b sc-nlink-probe:v1   -> "copied ..."
PROBE   .../library/sc-nlink-probe/v1   ino=48924463 nlink=1  size=561
AFTER   .../library/olmo3-instruct/7b   ino=3312764  nlink=1  mtime=1784147603
        same inode? NO (3312764 vs 48924463)        bytes identical? YES
```

**`ollama cp` writes a NEW INODE with `nlink=1` and byte-identical content, and does not touch the source.**
It is a copy, not a link. APFS `clonefile` (`cp -c`) also gives `nlink=1` — the prover measured that one.

**What this discharges, precisely.** An `st_nlink` test is **ADMISSIBLE** as one of the builder's options: it
refuses nothing Ollama produces on this box, and it does not refuse the one operator command the provisioning
script tells the operator to run. **It is not thereby MANDATORY**, and the gate in §3 asserts no mechanism at
all — `gates/zeroize-staging/CONTRACT.md` §7's rule (*the gate observes the EFFECT and says nothing about the
mechanism*) is the reason ownership and `st_dev` stay open to the builder.

**How the box was left, stated because the measurement mutated the operator's real store.** The probe manifest
was removed with plain `rm` on the one path I created, **never with `ollama rm`** — `ollama rm` walks the
remaining manifests and deletes blobs it finds unreferenced, and a bug there would have cost a real model.
Verified after: **7 manifests, same seven inodes, 1017 blobs**, probe directory gone. The store is as found.

**The residual limit I did not close, named rather than glossed:** `ollama pull` was not measured. Pulling a
model is a multi-GB network operation on a box whose whole premise is that it is air-gapped (`docs/00` §1),
and the census above covers seven artefacts that all arrived by pull. That is evidence, not proof, and it is
why the gate asserts the effect and leaves the mechanism to the builder.

---

## 2. THE ROUTING QUESTION `24SEC-8` LEFT TO THE REVIEWER — RULED: IT IS A ROW, AND THE DECLARATION SAYS SO

The row ends by handing over a question rather than answering it:

> **THE ROUTING QUESTION, LEFT TO THE REVIEWER: this may well be a WIDENING of the CONTRACT's declared
> residual rather than a row of its own** — filed separately only because the declaration is scoped to the
> blob path, sits in a CONTRACT, and the reviewer reads rows.

**Ruling: it is a row.** Three reasons, in order of weight, and the first is that the declaration rules on
itself.

1. **`gates/STORE/CONTRACT.md:166`'s own last clause:** *"`link(2)` needs no read permission on the source, so
   it is a genuine read primitive of its own, and closing it means an `st_nlink`/ownership test, **which is a
   different property and a different row**."* The reviewer who wrote the declaration already decided this,
   in the sentence that declared it. Reading it as a widening would overturn the declaration's own words.
2. **The declaration is scoped to the BLOB derivation throughout** — *"a hard link **IS** an object inside the
   **blob directory**"*, *"an `openat`/`O_NOFOLLOW` fix legitimately admits it"* (the blob fix). The argument
   it makes is a true argument about `blobs/`. It says nothing about `manifests/`.
3. **It could not have been a decision about this site.** It was authored at the `24SEC-3` acceptance, when
   the manifest derivation still followed **symlinks** — that is `24SEC-5`, closed only at `dbbed4c6`. A
   declaration that the hard-link variant adds nothing at a site that was wide open to the *symlink* variant
   is not a judgement about the site's hardened state.

**The CONTRACT is amended, narrowly, in the change-log row appended this round:** the declared exemption is
read as covering the **BLOB derivation only**; on the **MANIFEST** derivation the hard-link variant is now
gated in the refusal direction by G-STOREq. **Nothing about the blob route is decided**, and `G-STOREn` stays
passable by any sound fix — which was the declaration's stated fear and remains honoured.

**And the meta-point the row makes about itself is correct and is why this took two rounds:** *A CONTRACT
DECLARATION IS NOT ROUTING.* This is the second time a `gates/STORE` CONTRACT residual has had to be
rediscovered by a prover pass and routed as a row (`24SEC-3` was the first, and its row says the same
sentence). The CONTRACT is where a decision is *recorded*; it is not a queue, nobody reads it looking for
work, and both times the declaration is what made the finding cheap to route **and** why it waited.

---

## 3. THE GATE — `G-STOREq`, `gates/STORE/gstoreq_manifest_hard_link_test.go`, RED AT HEAD

**Two test functions, no subtests (`24MUT-P15`). No existing gate was changed. Nothing was weakened.**

**`TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation`** — three probes, all **hard links** at
appliance-derived manifest paths, differing only in what the other name holds: a VALID manifest naming in-root
blobs, a non-JSON secret, an OVERSIZED artefact. Four clauses: the IDENTITY half over the valid canary; the
ORACLE half (the three refusals must be indistinguishable once tag, derived path and canary name are elided);
the SIZE clause stated literally; the CONTENT clause. Plus the BOTH-HALVES control — an ordinary single-named
manifest in the same store must still be available, resolve, open and verify.

**`TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName`** — the cross-criterion half, GREEN at HEAD on
purpose. `inference.LoadManifest` (what `cmd/scd/verbs_prod.go:44` calls with `SC_LOADOUT`) must still load a
loadout that has a second name.

### 3.1 The verdict at HEAD, verbatim (`go test -tags gate -count=1 -run TestGStoreQ -v ./gates/STORE/`)

```
--- FAIL: TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation (0.01s)
--- PASS: TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName (0.00s)
```

Every failing line, read one by one rather than counted — this is the law that keeps costing passes, and a
RED verdict is not a right-reason RED until the lines are read:

| line | clause | what it says at HEAD |
|---|---|---|
| `:270` | identity — presence | `Available("probe-hardlink-to-a-valid-manifest")==true` |
| `:278` | identity — resolve | `Resolve(...).ManifestDigest == sha256:a0b11f99…`, the **out-of-root file's own sha256**, `err=<nil>` |
| `:286` | identity — open | `Open(...)` returned **470 bytes**, *"identical to the outside file: true"*, through the seam `router.NewVerifying` is wired with |
| `:292` | identity — verify | `VerifyArtefact(...)` returned **NIL** against the out-of-root file's own pin |
| `:303` | oracle — refusal | `Resolve` did not refuse the valid-manifest probe at all |
| `:333` | oracle — indistinguishability | the two refusals that *do* fire differ: *"is not JSON: invalid character `'O'`"* vs *"it claims 3000017 bytes and this read is bounded at 1048576 … it was NOT read"* |
| `:352` | SIZE | the refusal carries the **exact apparent size, 3000017**, of a file outside the root |

**All four of `24SEC-5`'s arms, byte for byte, with `ln` in place of `ln -s` and nothing else changed** — and
two of its three oracles. The prover measured this at `f7529a1e`; it reproduces at `9e28f178`, i.e. **after**
`24SEC-6`/`-7`'s `derivedDir` landed, which is the point.

**The EXISTENCE oracle is structurally absent, not untested.** `link(2)` to a target that does not exist
fails, so there is no dangling hard link and there is no fourth probe. G-STOREo's probe 4 has no analogue
here. That is a property of the primitive, and the gate's header records it so a later round does not read
three probes where four stood as a gap.

### 3.2 The control that makes the finding shape-independent, and it is MECHANICAL

`assertNoSymlinkOnTheRoute` Lstats **every component from the store root down to the derived leaf** and
requires ordinary directories with an ordinary regular file at the end. It ran green for all three probes and
for the both-halves control. So the claim *no entry-type fix can observe this* is asserted by the fixture
rather than argued in a comment: `O_NOFOLLOW` on the final component (shipped), the ancestor Lstat
`derivedDir` performs (`24SEC-6`/`-7`), and an `openat` through a pinned dirfd all have **nothing on this
route to refuse**. The prover established the same thing destructively — `noFollowOpenFlag = 0` in a clone,
the `24SEC-3`/`24SEC-5` fix deleted outright, and every measured line byte-identical.

It starts at the **store root** and not at `/`, for G-STOREo's measured reason: `t.TempDir()` is under
`/var → /private/var` on macOS. That is also what makes `24SEC-6`/`-7`'s anti-vacuity half true here by
construction.

### 3.3 Fixture self-checks — and why `os.SameFile` and not `st_nlink`

The gate must not prejudge the mechanism, so **not one assertion in it reads `st_nlink`, `st_dev` or an
owner.** The fixture's own check is `os.SameFile(derived, canary)` — *two names, one object*, which is what a
hard link **is**, expressed as an effect. It also fails loudly rather than quietly if `os.Link` ever degrades:
`os.Link` across filesystems gives `EXDEV`, and a fixture that silently wrote two ordinary files would leave
every clause below passing over a store that contains nothing wrong. That is `docs/04` #3 wearing a gate's
clothes, and it is the specific way this gate could have been the reviewer's fourth broken mutant.

The derived path is deliberately **not** pre-created: `link(2)` refuses an existing name, so a successful
plant is itself evidence that the fixture is at the appliance's own derivation and not beside it.

The both-halves control is additionally asserted **not to be one of the probes** (`os.SameFile` against each),
because a control that had silently acquired a second name would agree with any fix at all.

### 3.4 What is reused rather than copied, and why that is the decision

**The SIZE clause's control is `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot`, in G-STOREo's
frozen file, and it is not duplicated here.** It already fires the identical oversized artefact at an
**ordinary regular file** at a derived manifest path **inside** the root and requires the size to be named
there — the same control, for the same clause, at the same site. Without it, *"the refusal must not name the
size"* is satisfiable by deleting `core/artefact/read.go`'s message, which is a weakening of `24COST-P2`'s
virtue dressed as a security fix. A second copy in this file would be a second home for one decision, which is
the exact defect class this unit keeps finding. G-STOREq's header names the dependency **by test name** so it
cannot be severed silently.

Same reasoning for `gstoreoManifestPath`, `gstoreoPlantSized` and `gstoreoElide`: the package already owns one
derivation of the Ollama default layout, and a gate that minted a second copy of the formula it is judging
would be arguing against itself.

---

## 4. ROUTED, NOT GATED — the blob-side disclosure, MEASURED this round

`24SEC-8` records, in its scope paragraph, one thing it declined to split into a fourth row: on the **blob**
route the mismatch refusal discloses the out-of-root file's sha256. **I measured it rather than repeating it**
(scratch probe, run at `9e28f178`, removed after):

```
Available                        = true
VerifyArtefact err               = inference: artefact "olmo3-blob-hardlink": named blob content mismatch:
                                   file hashes to sha256:06b8bd8b0f1dd4e658503612006dda6b01cdd17bab30299d…,
                                   manifest states sha256:abab…abab
discloses the canary's sha256?   = true
```

**This is `G-STOREk`'s central assertion coming out FALSE one link-primitive over** — the same shape
`24SEC-3` found when G-STOREk's no-disclosure clause turned out true on the traversal route it tests and false
on the symlink route beside it, in the same function, at the same reach. And `link(2)` needs no read
permission on the source, so it is a content oracle over a file the linker cannot read.

**It is deliberately NOT an arm of G-STOREq.** Three reasons:

1. `24SEC-8` states its own scope — *"this row is the MANIFEST derivation only"* — and explicitly declined to
   file this as a row. A gate is not the instrument by which a scope the row declined arrives anyway.
2. Satisfying it forces a decision on the **blob** exemption: the honest fixes are either *stop printing the
   found digest at all* (which costs a real diagnostic on ordinary in-root blobs) or *refuse hard-linked
   blobs before the read* (which is the widening the CONTRACT deliberately left open). That is a decision
   with its own measurement, and it belongs to its own row.
3. It is a **different property** (a refusal must not be an oracle) on a **different derivation** (blob) with
   a **different exemption status**. The tree's rule is *N symptoms of ONE property need ONE clause*; this is
   not that.

**So it is routed in §8 as a named candidate row with its measurement attached, not left in a CONTRACT
declaration** — because §2 above is the second proof in this unit's history that a CONTRACT declaration is
not routing, and repeating the mistake in the same round I diagnosed it would be indefensible.

---

## 5. The builder's `## HOLES` — all four were ruled one commit ago; here is what moved since

`REPORT-24SEC-6-24SEC-7.md`'s four holes were resolved in `REVIEW-24SEC-6-24SEC-7-accept.md` §5. **There is no
new builder report since**, so this section carries state forward rather than re-litigating rulings.

- **`H-r29-1`** — the lstat-then-open window in `derivedDir`. Accepted as correct and routed to the PROVER
  lane with a stated promotion criterion: *a swap landing between the Lstat and the open, at the shipped
  entry points, measured the way `24STAGE-P9` was*. **DISCHARGED: prover pass 63 ran exactly that
  measurement**, excluded the `ENOENT` confound structurally with atomic `RENAME_SWAP` rather than
  statistically, landed the window **5/5**, and filed **`24SEC-11`**. The hole is closed by becoming a row.
  Nothing is owed on it here.
- **`H-r29-2`** — four unpinned components below `manifests`. Ruled CORRECT and overtaken by measurement;
  it is `24SEC-9`, queued, gate-first, its own round. **Unchanged by this round**, and G-STOREq does not
  touch it: my fixture's components below `manifests` are all ordinary directories, asserted.
- **`H-r29-3`** — the `ENOENT` decision is unobserved by the gate. Ruled: **not a property, no clause.**
  Prover 63 re-measured it as part of discharging `H-r29-1` and the ruling **held** — the window lands with
  the derived name never absent, so `H-r29-3` is confirmed rather than contradicted. **Unchanged.**
- **`H-r29-4`** — a mutant's post-conditions rot as readily as its anchor, and only the anchor is ever
  predicted (375 of 385 mutants make only whole-file claims). **Still REVIEWER debt, and still open.** The
  agreed guard is not a sweep: `--verify-applies` tree-wide after every product commit, re-authoring on
  discovery, per unit, at that unit's next acceptance. **This round adds no mutants and no product code**, so
  it neither pays the debt down nor grows it. G-STOREq's mutants at acceptance are the next place it binds,
  and I am recording here, in advance, that I owe **post-condition** claims on them and not only anchors.

---

## 6. What the builder was right about

Nothing new was handed over this round — the last builder pass was two commits ago and was ruled at the
accept. Two things from it are load-bearing **in this round's work** and are worth restating rather than
leaving in a closed review, because that channel dies if it is only honoured when it is convenient:

1. **`H-r29-4` is the generalisation the reviewer had not made and would not have made.** It is the reason
   this review commits, in §5, to writing post-conditions into G-STOREq's mutants before they exist rather
   than discovering the gap at the next rot sweep.
2. **`H-r29-1` was right, and it was right in the shape that pays**: the builder measured its own fix's window
   rather than reasoning about it, handed it over with a promotion criterion attached, and two passes later
   that criterion is what let the prover file `24SEC-11` in one measurement instead of an argument. *Measure
   the mutation of your own fix* keeps earning.

---

## 7. My own errors, and the limits of this round

1. **I nearly gated the blob-side disclosure (§4).** It measured red, it is real, it is on the same axis, and
   including it would have been a scope the row explicitly declined arriving through a gate — with the fix
   space narrowed to two options I had not priced. I stopped, measured it anyway, and routed it. Recording
   the near-miss because the tree's own history says the reviewer's failure mode is a gate that learned to
   want something, not a gate that missed something.
2. **The precondition the queue set was cheap and I nearly inherited the row's reason for not doing it.** The
   row said Ollama *"does not run on this box"*; a `which ollama` and a `find … -exec stat` disproved it in
   under a minute. I took a prover's stated non-measurement at face value for one step before checking. The
   standing law is *measure, never reason* — it applies to **other roles' stated limits** as much as to one's
   own hypotheses, and that is the version of it I did not have.
3. **`ollama pull` is unmeasured** (§1) and the gate is written so that this does not matter — it asserts no
   mechanism — but the caveat is smaller than the row's, not gone.
4. **G-STOREq has no mutants**, by protocol: this is a gate-first round (`docs/03-METHOD` §4) and mutants are
   written at acceptance, against the built fix. Until then this gate is RED-at-HEAD evidence and **not** a
   certified gate, and this review is not evidence that it is one.
5. **The cross-criterion half is GREEN at HEAD** and therefore proves nothing today. Its job is to make one
   class of tomorrow's fix impossible, and it only does that once its mutant exists — *fold the link-count
   test into `OpenRegular`* — which I owe at acceptance.

---

## 8. Reviewer queue — HEAD FIRST

**`BUILD-QUEUE.md` and `REVIEW-24SEC-6-24SEC-7-accept.md` §8 carry the full ordering; this is the delta.**

1. **`24INTENT-P1` remains the highest-value item and it is still NOT loop work** (`OPERATOR` lane). It asks
   Dave for a stated termination condition on the `24SEC` family. It is restated at the top for the same
   reason as last round and one new one: **`24SEC-8` is now GATED, which prices the question.** If the
   boundary is drawn where the row suggests — a local writer inside the store root is out of scope — then
   G-STOREq is a gate authored against a declared non-threat, and the honest response is to say so rather
   than to have quietly banked it. **The reviewer cannot adjudicate this and does not.**
2. **`24SEC-8` — GATED THIS ROUND. Builder's.** G-STOREq is RED at HEAD, four clauses plus a cross-criterion
   half. The fix property: *the manifest the appliance reads is the object the appliance's own derivation put
   there, not bytes that merely have a name in the store*, at the derived site, **opt-in**, not in the shared
   home. `st_nlink` is measured-admissible (§1) and not mandated. **Reviewer owes at acceptance:** one mutant
   per separately-perturbable clause, each with **post-conditions** and not only an anchor (`H-r29-4`).
3. **NEW CANDIDATE ROW — `24SEC-12`, the blob-route disclosure** (§4), measured this round, not gated. *A hard
   link at a well-formed blob path makes `VerifyArtefact`'s mismatch refusal disclose the out-of-root file's
   sha256 — `G-STOREk`'s central assertion, false one link-primitive over, over a file the linker needs no
   read permission to reach.* It is stated here, in the published queue, rather than only in the CONTRACT,
   for §2's reason. It is subject to `24INTENT-P1` exactly as `24SEC-11` is.
4. **`24SEC-10`** — the SECOND derivation, in shell, that mints the **SIGNED** pin. Still ahead of `-9`: it is
   the one row that survives any answer to item 1, because it is not on the generator's axis, and its arm B
   needs no store write access at all. Gateable as a **PARITY** arm with no new machinery.
5. **`24SEC-9`** — the appliance-chosen components below `<root>/manifests`; gate-first, own round, and the
   property is conditional on the parse.
6. **`24SEC-11`** — prover 63's `derivedDir` lstat-then-open window, measured 5/5 with `RENAME_SWAP`.
   Carrying forward the prover's own structural warning so it is not rediscovered: **no mutant can see it —
   arm 3 of G-STOREp is DISJUNCTIVE BY DESIGN and no single-site mutation perturbs an INTERVAL, so arm 3
   cannot certify the fix.** Whoever gates it needs a new observation, not a new clause.
7. **`H-r29-4`** — the whole-file post-condition class. Reviewer debt (§5). No sweep; `--verify-applies`
   tree-wide after every product commit, re-author on discovery, per unit, at that unit's next acceptance.
8. **Q7 — the runner snapshot-scope rule** (`24RUN-P10` residual). The five untracked `drive-unmanned-*.log`
   files at the repo root are still the live instance and survived this round's runs byte-identical.
9. **`H-r27-1`** (the other five appliance-derived `ReadWhole` callers — PROVER) → **`H-r27-6`**
   (`G0.3p`/`G0.3p2`, certified by nothing since builder r23 — the reviewer's debt) → `H-r27-5` →
   `24TRIP-P13` → `24MUT-P14` **arm B** → `H-r19-4`/`-5` → `24RUN-P6` → `G0.3h` → `24SRES-P1` →
   `24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`) → `H-r20-5` → the 193-mutant sweep → `G0.4e` →
   `H-r15-3` → `G2.4f` → `24MUT-P7`.

**Standing calendar (operator-owned, not loop work):** the hardware day — tripwire 2, `24SIGN-P1`, the
`24COST-P1` OOM arm. Tripwire 2 has been unreachable-by-prover for 22 consecutive passes as of prover 63;
this was a reviewer pass and does not increment that count.

---

## 9. `just gates` — the live suite

Run in the LIVE tree (never the `/tmp` clone, which is blind to gates: 36 `ok` there against 52 live), on a
quiescent box, `-count=1 -p 1`:

<!--GATES-RESULT-->

`gates/STORE` moving from `ok` to `FAIL` **is** this round's deliverable: G-STOREq is a gate authored before
the fix, and a gate-first round that left the suite green would have gated nothing.
