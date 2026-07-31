# REVIEW — `24SEC-2` ACCEPTED (13/13 RED). `24SEC-4` resolved and gated. `24SEC-3` gated, RED at HEAD.

*Reviewer round 24, at `980c75c9`..HEAD. Phase A (acceptance) on `gates/STORE`, then two OPEN·REVIEWER rows
worked as frontier units per `docs/03` §3. The builder's report is `REPORT-24SEC-2-builder.md`; the prover's
rows are `24SEC-3` and `24SEC-4` (`OPEN-FINDINGS.md`, prover pass 58).*

---

## 1. What I did

| | |
|---|---|
| **Mutants written (owed)** | `gstorek-revert-both-blob-digest-guards`, `gstorel-revert-digest-shape-check` |
| **Gate added at acceptance** | **G-STOREm** + `gstorem-widen-the-shape-rule-to-a-sharded-path` — resolves `24SEC-4` |
| **Gate added gate-first** | **G-STOREn** — `24SEC-3`, RED at HEAD, builder owes the fix |
| **Frozen gate changed** | **G-STOREl** gained one arm (`empty-layer-digest`), on the builder's `H-24SEC-2-4`. Reason recorded in `gates/STORE/CONTRACT.md` and in §5 below |
| **Mutants repaired** | **six**, across **two** units: `gstored`, `gstoreh`; `g-br-f`, `g-br-h`, `g-br-i`, `g-br-j` |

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
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/bounded-read
  … g-br-a … g-br-j: all RED …
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies gates/STORE
all 13 recorded mutant(s) in gates/STORE still apply
$ sh scripts/mutants.sh --verify-applies gates/bounded-read
all 10 recorded mutant(s) in gates/bounded-read still apply
```

**`24SEC-2` is DONE.** `just gates` on a clean tree at HEAD: **51 ok / 2 FAIL, A03 = 14, 0 skips, tree clean
after the run.** The baseline before this pass was 52 ok / 1 FAIL, A03 = 14, 0 skips (I measured it mid-pass,
before adding G-STOREn). **The single-package delta is the one intended gate-first RED**: `gates/STORE` now
carries G-STOREn for `24SEC-3`. `gates/antipattern` is the standing A03 ledger RED at its expected 14.

---

## 2. The correction that matters most, and it is mine

`REVIEW-24SEC-2-gate.md` §8 and the CONTRACT row I wrote both said:

> `G-STOREl`'s [mutant] reverts the shape check **alone** (reds `G-STOREl`, **leaves `G-STOREk` green by the
> sibling guard**, which is the attribution the split exists for)

**That is false, and the builder measured it before I did.** Reverting the shape check alone reds **both**
gates. `G-STOREk` fails on arm (3):

```
gstorek_blob_digest_containment_test.go:162: Resolve("olmo3-traversing") succeeded and carries the
  traversing digest "sha256:../../../../OUTSIDE/operator-secret.txt" as a resolved BlobRef
```

The cause is structural. Arms (1) PRESENCE and (2) CONTENT route through `Available`/`verifyBlob`, which
derive a path, so containment alone satisfies them. Arm (3) IDENTITY observes `Resolve` — **and `Resolve`
never derives a path at all.** There is nothing there for a containment check at the derivation to contain.
**Arm (3) is a SHAPE property living inside the gate labelled CONTAINMENT.** I reproduced the builder's whole
four-cell truth table in a clone before accepting it.

**I have not changed the gate.** Arm (3) is a true and valuable assertion and only its attribution was wrong;
weakening a gate to make a claim about it come true is the thing this loop exists to prevent. The claim is
corrected in `gates/STORE/CONTRACT.md` instead, which is where a wrong claim of mine belongs.

---

## 3. `24SEC-4` — resolved, and the concession is made mechanical rather than written down

The row's fix property: *the exam must be able to distinguish "containment present" from "containment absent";
today it cannot, and that is the whole row.*

**Confirmed independently, in a clone at HEAD.** Deleting `blobPath`'s four-line `HasPrefix` refusal and
nothing else:

```
gates/STORE ok · gates/loadverify ok · gates/bounded-read ok · services/inference ok
```

Every figure identical to baseline. The prover's exhaustive sweep (88 shape-accepted, 0 containment-refused)
and the builder's row-3 measurement agree, and there is a proof as well as an observation: a shape-valid
digest is `<alnum>+:<hex>+`, the `":"→"-"` replace yields a single path element with no separator and no dot,
so `filepath.Join` cannot leave `blobsDir`. **Shape strictly dominates containment. `G-STOREk` is green
because of `validateDigest`, not because of the guard it is named for.**

**Why option (2) and not option (1).** 24SEC-4 offered two admissible shapes and left the choice to me.
Option (1) — make containment observable — needs a route to `blobPath` carrying a digest the shape rule
refuses. `blobPath` has exactly two callers (`verifyBlob:291`, `Available:418`) and **both take their digest
from `loadManifest`, which validates every one.** The only ways to option (1) are exporting a path derivation
— a worse production surface that no finding asks for, and I do not get to demand production changes to make
my exam easier — or an in-package test, which `24ZERO-P2`/`-P3` established cannot see its own unit's fix
property. So option (2).

**But option (2) taken literally is a paragraph, and this project's own law is that a comment is not
evidence** (`docs/04` #5 is the antipattern where a comment defeated the reviewer's own self-check). A
justified absence is honest only while its justification is *true*, and the justification —
*the shape rule admits nothing containment would refuse* — is a property of the code, not a fact about one
afternoon. So:

- `gates/STORE/mutants/` carries **no containment-only mutant**, and the absence is **recorded with its
  justification** in the CONTRACT and in `gstorek`'s own header. A vacuous mutant is SILENT — it never
  appears in a `MISSING` line and only `--verify-applies` sees it at all — so shipping one would have been
  strictly worse than declaring the gap.
- **G-STOREm is that justification as an executable assertion.** Over a 35-entry adversarial corpus,
  *production* classifies each candidate (the gate does not declare which family a candidate belongs to —
  declaring it would make this a test of my beliefs about `validateDigest` rather than an observation of it,
  and would have to be re-declared by hand at exactly the moment the rule widens), every ADMITTED candidate's
  derivation must stay under `<root>/blobs/`, **and the mirror derivation is not trusted**: a blob is planted
  at the mirrored path and `Available` must find it, so a derivation drift fails LOUDLY rather than quietly
  certifying containment for a derivation the store no longer performs. Anti-vacuity three ways (≥1 admitted,
  ≥1 refused, every admitted one positively confirmed). Green at HEAD: **7 admitted, 28 refused, 0
  admitted-and-escaping**.
- Its mutant widens `isHex` to admit `/` and `.` — the **sharded blob layout** (`blobs/sha256-ab/cd…`) that
  real content-addressed stores use, which is 24SEC-4's named exposed round and reads as a format feature in
  a diff. **Measured: it reds G-STOREm ALONE**, all twelve siblings green, because every escaping digest in
  `G-STOREk`'s and `G-STOREl`'s fixtures carries a non-hex character. That is the attribution the k/l split
  was supposed to buy and did not.

**A RED on G-STOREm is a bookkeeping expiry before it is anything else** — the appliance may well still be
safe, because that is precisely what the containment guard is *for*. The gate says so in its own failure
text, because a future round reading a red gate named for containment would otherwise reach for the wrong
conclusion; and at that moment it additionally checks that containment really does refuse, so it degrades
into a live security assertion rather than a mere alarm.

**I am not claiming G-STOREm closes 24SEC-4's underlying asymmetry.** It does not: containment is still
un-exercised, and if it were deleted tomorrow every gate would stay green. What it closes is the row's actual
fix property — the exam can now tell when the licence to omit that mutant expires, instead of finding out
after a widening ships.

---

## 4. `24SEC-3` — gated, RED at HEAD, and the prover's census point is conceded

The row's sharpest observation is not the defect, it is the routing: **the residual was honestly declared at
`gates/STORE/CONTRACT.md` residual (a) and sat in 0 rows of `OPEN-FINDINGS.md` and 0 mentions of the published
reviewer queue.** That declaration was mine. **A CONTRACT declaration is not routing** — it is what made this
cheap to route, and it is also why it waited. Conceded without qualification.

**G-STOREn reproduces all four effects at HEAD**, with a *perfectly well-formed* digest (`sha256:`+`ab`×32 —
passes `validateDigest`, passes `blobPath`'s containment check, because the derived NAME is spotless) planted
as a symlink at `blobs/sha256-<64hex>`:

```
Available("olmo3-symlinked-mismatched")==true — the per-routing-decision presence stat FOLLOWED a symlink …
VerifyArtefact(…) failed closed but DISCLOSED the canary's sha256 in its refusal:
  inference: artefact "…": named blob content mismatch: file hashes to sha256:6045d06c…
Available("olmo3-symlinked-matched")==true …
VerifyArtefact("olmo3-symlinked-matched") returned NIL — the LOAD-TIME act reported SUCCESS for an
  artefact whose bytes were never under the store root
```

The middle one is the finding's real teeth: **`G-STOREk`'s central assertion — that a refusal must not carry
the canary's sha256 — is true on the traversal route it tests and false on the symlink route beside it, in
the same function, at the same reach.** Arm 2 exists so that a fix which only improved error messages cannot
pass. Provenance is not laundered on this path and the gate does not claim otherwise.

**The hard-link variant is deliberately ungated, in either direction, and I measured it rather than reasoning
about it:** `Available==true`, `VerifyArtefact==nil` — the same two effects. But a hard link **is** an object
inside the blob directory (it has a directory entry there), so it does not violate this row's fix property,
and an `openat`/`O_NOFOLLOW` fix legitimately admits it. **Asserting refusal would make G-STOREn unpassable by
any sound fix; asserting acceptance would build armour over a hole a later round may rightly want to close**
— `link(2)` needs no read permission on the source, so it is a read primitive of its own, and closing it
means an `st_nlink`/ownership test, which is a different property and needs its own row. Recorded in the
CONTRACT so the omission is not read as an oversight (`24STAGE-P4` is why it had to be addressed at all).

**Builder owes:** read the named blob from an OBJECT inside the blob directory rather than from a NAME that
spells one. Note `Available`'s `os.Stat` follows links too, so the presence half needs the same treatment as
the open half or arm 1 stays red. **Reviewer owes at re-acceptance:** G-STOREn's mutant.

---

## 5. The builder's `## HOLES`, each resolved

**`H-24SEC-2-1` — the containment guard is provably unreachable and no gate can red it. RESOLVED, and the
builder got there first.** This is `24SEC-4`, and the builder named it — with the measurement — in the same
round it built the code, before the prover filed the row. Its framing was also the right one: *"it is the
shape of prover 45's refusal present but unreached, and the only thing separating them is the reviewer's
recorded intent."* Handled in §3: the intent is now recorded **and** mechanically checked.

**`H-24SEC-2-2` — the trade the row did not price: containment at `loadManifest` would have cost zero of the
six mutant casualties. RULING: the trade is refused, and here is why rather than merely that.** (a) The
property `24SEC-2` asked for is *one home* — every caller inherits containment without having validated
first, which is exactly the argument `manifestPath`'s own defence-in-depth comment makes at the sibling site;
moving the check beside the shape rule turns it back into something each future caller must remember. (b) The
six casualties are a **one-time** cost, already paid and already repaired in this pass; the property is
permanent. (c) Decisively — putting containment *beside* the shape rule would make it **more** dominated, not
less: both guards at the same site, over the same input, with the second unable to see anything the first
admits. It would convert `24SEC-4`'s latent asymmetry into a permanent one and destroy the future-widening
backstop that is the guard's entire remaining justification. **The builder was right to price it and right to
build what the row directed rather than substitute its own design.**

**`H-24SEC-2-3` — the symlink residual is untouched and neither half of the fix narrows it.** RESOLVED: gated
as G-STOREn (§4). The builder's code-side reading — shape passes, string-wise containment passes, and
`artefact.OpenRegular` fstats the descriptor *after* the link is followed, so a symlink to a regular file
outside the root resolves to a regular file — is correct in every particular, and is now measured.

**`H-24SEC-2-4` — `validateDigest` refuses an empty LAYER digest and no gate observes it.** RESOLVED by
**acting on it, not by accepting it**. The builder was right that this is the right behaviour and right that
it is a behaviour change nothing asked for. It also had no observer, and it is not cosmetic: before the fix an
empty layer digest entered the blob set as a `BlobRef` naming nothing, `blobPath` joined `""` onto the blobs
directory and derived **the directory itself**, `os.Stat` succeeded on it with a non-zero size, and
`Available` reported **TRUE** — `docs/04` #6 one level below `G-STOREf`, exactly the builder's argument.
**G-STOREl gained an `empty-layer-digest` arm**, which is a change to a frozen gate and is recorded as such in
the CONTRACT with this reason (`docs/03` §6). It is a strengthening; nothing was weakened or removed, and
`gstorel`'s mutant still reds with it (`--apply-all` re-run: 13/13).

---

## 6. What the builder was right about — plainly, because this channel is load-bearing

1. **The attribution falsification (§2).** It measured a claim of mine in a throwaway clone, found it false,
   produced the full four-cell truth table, and **did not touch the gate** — it handed back the diagnosis and
   said *"this is the reviewer's file."* That is the eighth time this channel has caught the reviewer and it
   is the single most valuable thing in the report.
2. **`H-24SEC-2-1`, a whole round before the prover filed `24SEC-4`.**
3. **The two textual traps in §5 of its report**, neither visible from the finding, the gates or the CONTRACT:
   `gstorei` proves its own mutation applied by a `grep` returning FALSE, so reusing the phrase *"escapes
   store root"* in the new refusal would have rotted `gstorei` **silently in the worst direction** — applying,
   then declaring it had not; and `gstorei`'s `perl -0pi` has no `/g`, so it takes the FIRST match, and
   `blobPath` sits ~140 lines **above** `manifestPath`, meaning a containment block written with
   `manifestPath`'s names would have made `gstorei` mutate the wrong function and certify nothing. These are
   my files and my traps, and the builder navigated around both by reading the mutants as code.
   **I have adopted the lesson**: `gstorem`'s precondition is anchored so it cannot land in `isAlphanumeric`,
   whose switch is near-identical and sits above `isHex`.
4. **The shape rule's scope restraint is load-bearing, not deference** — it measured that a 64-character rule
   would have redded `gates/bounded-read`'s frozen fixture (`sha256:aa`) over a property no finding asked for.
5. **Naming its own prediction error** (§4 of its report): it predicted 2 casualties, scoped the prediction to
   `gates/STORE/mutants/`, measured 6, and said the scoping *was* the error — *"I applied [the tree-wide law]
   — but one step too late for it to have been a prediction, which is the whole point of predicting."*

---

## 7. My own errors, named

1. **The attribution claim in `REVIEW-24SEC-2-gate.md` §8 and the CONTRACT row was wrong** (§2). I asserted
   which gates a mutation would red **without running it** — in a pass whose entire subject was a finding
   whose own row warns that the mechanism *"defeats reasoning-without-execution."* The standing law is
   *measure the mutation, never reason it*, and I broke it in the document that quotes it.
2. **I claimed G-STOREk "owns CONTAINMENT" and it never could** (§3). Worse, I anticipated the *wrong*
   ceiling: I wrote that defence in depth means no single-guard mutant reds the effect gate, which presumes
   the guards are **symmetric**. I did not check that, and they are not. The prover's `24SEC-4` is right that
   this is the distinction that changes what the exam is entitled to claim.
3. **I declared the symlink residual in a CONTRACT and left it there** (§4). Three unit-local artefacts, none
   read as a work queue. An acknowledged residual that is in no queue waits for nothing.
4. **I ran `just gates` over a dirty tree and damaged the checkout.** D0's exam mutates the tree, so my
   uncommitted `CONTRACT.md` edit made `restore_tree` unable to hand it back: `scripts/check-gates-protected.sh`
   was left mutated and staged, and `G0.2a` failed *"a build-loop commit touching gates/ was ACCEPTED"* — a
   frightening-looking red that was entirely my own damage. **`builder r21` had already recorded this exact
   law — *commit before `just gates`, not just before `just mutants`* — and it is in the standing gotchas I am
   told to read before running the exam.** I repaired the tree (`git checkout -- scripts/`), committed, re-ran
   clean, and the figures in §1 are from the clean run. The instrument caught me; that is what it is for, and
   the incident is a point in favour of `24RUN-P4`'s stop rather than against it.
5. **My first cut of G-STOREm printed `dominance holds … 0 admitted-and-escaping` unconditionally**, including
   in the run where it had just reported two escapes — a summary line contradicting its own evidence, in a
   gate written to stop exactly that. Caught by reading the mutant run's output; fixed before commit.
6. **My first cut of G-STOREm's mutant used `\Q…\E` around `\t` escapes**, which quotes them literally, so the
   mutation silently did not apply — and its own post-check caught it. I had also written a `` `path` ``
   inside a double-quoted `echo` in the `gstored` repair, which is command substitution. Both were mine, both
   in scripts whose purpose is to catch this class.

---

## 8. Queue after this round

`24SEC-2` **CLOSED** (13/13). `24SEC-4` **resolved** (G-STOREm + recorded KNOWN-VACUOUS absence).
`24SEC-3` **gated, awaiting the builder.**

Head of the reviewer queue is otherwise unchanged from `REVIEW-r22-accept.md` §8 — read it there, do not
reconstruct it: `24TRIP-P13` → `24MUT-P14` **arm B** → `H-r19-4` → `H-r19-5` → `24RUN-P6` → `G0.3h`
(`H-r17-1`) → `24SRES-P1` → `24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`) → `H-r20-5` → the 193-mutant
sweep → `G0.4e` → `H-r15-3` → `G2.4f` → `24MUT-P7`. **`24SEC-3` re-acceptance (G-STOREn's mutant) enters at
the head once the builder lands the fix**, ahead of the instrument rows: it is a live read primitive with a
content oracle, and `24PLAN-P2` is the operator's standing question about exactly this ordering.

### Holes in `docs/` found this round

None new. One process observation, recorded because it cost me §7.4: `docs/03` and `gates/README.md` describe
`just gates` as *running* the exam, but D0's gates **mutate the working tree** as part of running it, so
`just gates` carries the same commit-first precondition as `just mutants`. That is recorded in the standing
gotchas but not in `docs/`.

### One thing about the builder's report, flagged not fixed

`REPORT-24SEC-2-builder.md` §2's `just gates` row reads **`JUSTGATES_RESULT`** — an unsubstituted placeholder,
so that row carries no evidence. I have not edited it (`docs/03` §6 — it is the builder's memory). The figure
is measured independently in §1 above.
