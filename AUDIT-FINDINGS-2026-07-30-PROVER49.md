# PROVER PASS 49 — out-of-loop falsification of `24COST-P7` (builder round 14)

*HEAD `111fcac7`. Previous prover pass: 48 (`f98ebede`). Range audited: `24fb1ce5` (reviewer gated `24COST-P7`)
through `111fcac7` (builder REPORT). Work done in a `/tmp` git clone; the live tree carries only this file,
the `OPEN-FINDINGS.md` rows and the `AUDIT-LOG.md` entry.*

**Four OPEN rows, all MEASURED BY EXECUTION, each with a two-arm anti-vacuity control. The round's fix is
sound in the property it names and the pass did not falsify BR-7's central claim — the entry-type decision
does now travel to the streaming caller and to both append sites. What it did not travel with is everything
else that made `ReadWhole` safe.**

The shape of this pass, stated once because all four rows are instances of it:

> **`24COST-P7` split ONE function into a PRECONDITION and a STRATEGY, and moved the precondition to a new
> home. Three separate defences that were incidentally co-located with that precondition did not move, and
> one of them was DELETED in the move. A refactor that relocates a safety property relocates only the
> property it is thinking about.**

---

## 1. `24SEC-2` (HIGH) — `blobPath` derives an UNCONTAINED path from file-supplied data, and the `#nosec` that said otherwise was deleted this round without ever being tested

### Where

- `services/inference/ollama_store.go:104-106` — `blobPath`
- `services/inference/ollama_store.go:191` **at `f98ebede`** — the deleted annotation
- Contrast: `services/inference/ollama_store.go:243-254` (`manifestPath`) + `:261-281` (`validateTag`)

### The property claimed

The line this round replaced was:

```go
f, err := os.Open(s.blobPath(digest)) // #nosec G304 -- content-addressed path from the store, not user input
```

That annotation is a claim with two halves: the path is **content-addressed**, and its input is **not user
input**. `docs/06` §0 and the prover brief §1 both say the same thing about such a comment — *where a `#nosec`
asserts a property, test the property*. It had never been tested. `24SEC-1` established containment for the
SIBLING derivation (`manifestPath`) and is cited across the repo as "the template"; the template was never
applied here.

### The effect MEASURED

`blobPath` is `filepath.Join(s.root, "blobs", strings.Replace(digest, ":", "-", 1))`. There is no
`validateTag` equivalent and no containment check. `digest` is read out of the manifest FILE's JSON
(`m.Config.Digest`, `l.Digest`) — it is **data from a file**, not a value the store derives.

**Derivation, measured** (`TestProbeD2_PlainDotDotTraversal`):

```
digest "sha256:../../../../../../etc/passwd"  -> /var/folders/64/f4wgkk2x0p536kq4z8l_tlmm0000gn/etc/passwd   contained=false
digest "sha256-../../../../../../etc/passwd"  -> /var/folders/64/f4wgkk2x0p536kq4z8l_tlmm0000gn/etc/passwd   contained=false
digest "../../../../../../etc/passwd"         -> /var/folders/etc/passwd                                     contained=false
```

**End-to-end through the SHIPPED entry point, measured** (`TestProbeD_BlobPathIsNotContained`): a real
`OllamaStore`, a real manifest planted under the store root naming one layer whose digest is a traversal, and
the pin set to the manifest's own hash so step (1) passes and step (2) is reached:

```
store root : …/TestProbeD_BlobPathIsNotContained1778266635/001
victim     : …/TestProbeD_BlobPathIsNotContained1778266635/002/operator-secret.txt
             (sha256 cf5b1c845b8ad44f06fb4adac936b91a0a24008b9f8b109195200bf589fd29ed)

blobPath("sha256:../../../../002/operator-secret.txt")
      = …/001/002/operator-secret.txt        <-- OUTSIDE the store root

VerifyArtefact error: inference: artefact "probe:v1": named blob content mismatch:
  file hashes to sha256:cf5b1c845b8ad44f06fb4adac936b91a0a24008b9f8b109195200bf589fd29ed,
  manifest states sha256:../../../../002/operator-secret.txt
```

**`VerifyArtefact` opened, read and hashed a file outside the store root, and printed that file's sha256 into
the operator-facing refusal.** That is a confirmed read primitive plus a **content oracle**: the refusal
discloses the exact sha256 of any path the derivation can reach. Anti-vacuity control in the same run: an
ordinary digest lands inside the root (`…/001/blobs/sha256-ababab…`), so the probe measures the traversal and
not the fixture.

Note the mechanism detail that makes this non-obvious and that cost me two iterations: `strings.Replace(digest,
":", "-", 1)` welds `sha256-` onto the first path element, so `sha256:../x` yields the LITERAL directory name
`sha256-..` and NOT a traversal. **One extra `../` pays for that and the escape proceeds.** A reviewer
reasoning about this without executing it would plausibly conclude the prefix defeats traversal. It does not;
it costs one level.

### Why the gate and its mutant both missed it

`gates/STORE`'s `G-STORE-i` is the `24SEC-1` traversal gate and it is pointed at **`manifestPath`** — the tag
→ path derivation. Nothing has ever varied the **digest** → path derivation, because the digest is modelled
throughout the exam as a *content address*: an opaque hex identifier the store itself produced. That model is
correct for a store the appliance populated and false for the file the appliance reads. The gate's own header
records the 23STORE-F1 lesson about `#nosec G304` asserting *"safe"* when the true property was merely
*"unreached"* — and then the exam did not re-apply that lesson to the sibling call one function away.

`gates/loadverify` varies blob **content** (a blob corrupted in place) and `24COST-P7` varied blob **entry
type**. Neither varies the **name the manifest asks for**. Every fixture in the exam writes its manifest with
a well-formed digest, so no corpus the exam can produce contains the row this defect needs.

### Reachability / blast radius

The traversing digest must appear in a manifest file under the ollama store root. That is the same write
access `24COST-P7`'s own accepted row scoped its fifo at (*"planting a non-regular entry needs local write
access"*), so this row inherits that reach exactly — **and it is strictly more powerful than the fifo**: the
fifo denied service, this reads. It is also reachable without an adversary by a **corrupt or hostile manifest
pulled from a registry** during the briefly-online provisioning window (`docs/00` §1), since `ollama pull`
writes these files and nothing between the registry and `verifyBlob` validates the digest's SHAPE.

`docs/00` §1 states capture is a design input. `docs/00` §3's tripwire — *"no unauthenticated file read … the
tag→path and any future request→resource derivation stays confined; `24SEC-1`'s traversal is the template"* —
names this exact class. **`gates/STORE` passed green in this same pass while the property it names is broken
one derivation over.** That is the honest statement of the gap.

### Fix shape (property, for the reviewer — not code)

The property: **a digest is an identifier, not a path fragment, and the path derived from it must be proven
contained before it is opened.** Two independent halves, and the reviewer should note they fail differently:

1. **Shape validation at the source** — a digest that is not `algo:hex` (or bare hex) is not a digest and the
   manifest naming it is malformed; refuse at `loadManifest`, where the manifest is already being judged for
   zero-blob-ness. This is the `validateTag` half.
2. **Containment at the derivation** — `blobPath` must return `(string, error)` and apply the same
   `filepath.Clean` + `HasPrefix(root+sep)` check `manifestPath:250` already performs. This is the half that
   holds even if a future format legitimately widens digest syntax.

**Anti-vacuity:** a genuine content-addressed digest must still resolve and verify — `gates/loadverify`'s
existing passing arms are that control and must stay green.

**And the annotation is part of the fix.** See §5 below: the site-specific `#nosec` that made this claim was
replaced by a central one that makes a weaker claim on behalf of all callers.

---

## 2. `24COST-P8` (HIGH) — the streaming caller inherited the ENTRY-TYPE decision and not the BOUND, at the exact site the split was performed for

### Where

- `core/artefact/open.go:48-50` (`OpenRegular`) — returns `(f, fi, err)`
- `services/inference/ollama_store.go:190` — `f, _, err := artefact.OpenRegular(...)`, the `FileInfo` **discarded**
- `services/router/router.go:378-381` — `Serve`'s own unbounded `io.Copy(h, rc)`

### The property claimed

`gates/bounded-read` exists for one question, stated at `read.go:1`: *"what does it cost to read the whole of a
file this process did not create?"* `open.go`'s refusal text says a fifo is refused because *"nothing about it
bounds what using it would cost."* BR-7's amendment widened the class to *"every OPEN of a PATH whose entry
this process did not create."*

### The effect MEASURED

**A sparse regular file passes the entry-type decision and there is no bound behind it.**
(`TestProbeC_StreamingCallerHasNoBound`)

```
planted blob: apparent 1125899906842624 bytes (1024 TiB), occupied on disk 0 bytes
OpenRegular ADMITTED it; the FileInfo it hands back says Size()=1125899906842624
  — the streaming caller discards this value

PROBE C POSITIVE: verifyBlob's unbounded io.Copy consumed 14841413632 bytes (14153.9 MiB)
  in 5.001s = 2830 MiB/s and was still going when the probe stopped it.
  At that measured rate the FULL artefact takes 105h23m7s (= 4.4 DAYS).
  The load path does not return, the operator gets no refusal,
  and the artefact occupies 0 bytes on disk.
```

**Anti-vacuity control, same file, same class** (`TestProbeC_Control_ReadWholeStillRefusesIt`): `ReadWhole` —
the BUFFERING caller, which kept the bound — refuses the identical artefact **in 31µs** with a refusal whose
text explicitly names the sparse case. So the asymmetry is exact and measured: **one caller of `OpenRegular`
is bounded and the other is not, over the same artefact.**

This is the same *observable outcome* as the fifo `24COST-P7` graded HIGH and this round fixed — the load path
does not return, no error reaches the operator, and under launchd `KeepAlive` there is no crash and no restart.
The mechanism differs (a slow return rather than no return) but 4.4 days on a field appliance is not a
distinction an operator can perceive.

The sharpest part: **`OpenRegular` already computed and RETURNS the `os.FileInfo` that answers this**, and
`open.go:43-47` justifies returning it precisely so that *"the bound must be computed from"* it. The streaming
caller writes `f, _, err :=`. The value that would fix this is handed to the site and dropped on the floor.

### Why the gate and its mutant both missed it

Structural, and it is the same boundary that hid `24COST-P7` itself: **`gates/bounded-read`'s bound obligations
(BR-1, BR-2) are frozen against `ReadWhole`**, because when they were written `ReadWhole` was the only member
of the class. BR-7 widened the class to every OPEN and moved the *entry-type* half into the widened home — but
BR-1/BR-2 still name the buffering function. So the widened class has an obligation that covers its entry type
and **no obligation at all covering its cost**, which is the question the unit is named for.

`gates/loadverify` verifies blob content and would need a multi-GB or sparse fixture to see this; every fixture
it has is small by design. No mutant expresses *"and the function takes four days"* — the same recorded limit
(`§3` of the bounded-read contract) that stopped BR-2's non-return from being mutant-expressible.

### Reachability / blast radius

Identical to `24SEC-2` and to the accepted `24COST-P7`: a file in the blob store the appliance did not write.
**No adversary is required** — `read.go:16` makes exactly this argument for the sparse case (*"a truncated
write or a stray `.sparseimage` does it"*), and an interrupted `ollama pull` leaves a partial blob. The
manifest states the size Ollama expects; nothing compares it to the file.

Reach is the shipped serve path: `verifyOnce` runs on the first served request per cold `(tag,
manifest-digest)` and is re-armed on every `superd` restart.

### Fix shape (property, for the reviewer — not code)

The property: **a streaming caller is bounded too; streaming changes where the bytes GO, not how many the
appliance may be asked to carry.** The obligation the reviewer should gate is that **the class's cost question
has an answer at every member of the class, buffered or not** — for a buffered read the answer is `max`, for a
streaming read the answer is a ceiling on bytes consumed (an `io.LimitReader` over the stream, or a refusal
computed from the `FileInfo` `OpenRegular` already returns).

Two sites, and the reviewer should decide whether they are one obligation or two: `verifyBlob`
(`ollama_store.go:190`) and `Router.Serve`'s own `io.Copy` (`router.go:379`), which reads through the injected
`open` seam and is equally unbounded.

**Note this row overlaps `H-r14-2`** (the builder's hole on `24COST-P5`'s `resp.Body`) and should be triaged
with it: the builder read BR-7's frozen sentence as not reaching a response body and left it. This row says the
frozen sentence does not reach the *cost* question at any streaming member, which is the same disagreement one
level up. **The two halves of §5 that the builder flagged as contradictory need resolving before either can be
built.**

**Anti-vacuity:** the real 21 GB NVFP4 shard the product actually ships must still verify. A bound tuned so
finely that a legitimate artefact grows into it is `24STAGE-P4`'s refusal-used-as-an-excuse — `read.go:38-41`
already records that law and it governs here.

---

## 3. `24LV-P1` (MED) — the new `verifyOnce` PERMANENTLY poisons a key if its verify panics, where the code it replaced recovered

### Where

`services/router/router.go:269-288` (`verifyOnce`), specifically `:285-287`:

```go
v.err = r.verify(name, pinnedDigest)
close(v.done)
return v.err
```

### The property claimed

LV-3/LV-4 and the function's own header: *"a wedge is not a fail-closed (`docs/00` §3): no error, no exit code,
no log line."* The round's whole purpose was to stop one artefact's verify wedging the appliance.

### The effect MEASURED

The map entry is inserted **before** the verify and the channel is closed **after** it, with **no `defer`**. If
`r.verify` does not return normally, `close(v.done)` never executes and the entry stays in the map forever.
Every later caller for that key blocks on `<-v.done` with no context and no timeout.

`TestProbeA_PanicPoisonsTheKeyForever`, real `router.NewVerifying`, two independent entries:

```
request 1 (modelA): returned=true panic=boom: a panic inside VerifyArtefact
PROBE A POSITIVE: the second request for modelA DID NOT RETURN within 5s —
  the key is permanently wedged by a panic in a PRIOR request (verify calls so far: 1)
request 3 (modelB, unrelated): returned=true err=<nil>
```

Note `verify calls so far: 1` — the second request never reached the verifier at all; it is parked on the dead
channel.

**Two-arm control against the PRE-FIX shape** (`TestProbeA_Control_OldShapeSurvivesThePanic`), reproduced
inline from `f98ebede`'s `verifyOnce` (`r.mu.Lock(); defer r.mu.Unlock()`, map written AFTER the verify):

```
CONTROL (pre-fix shape): second call RETURNED err=<nil> after 2 verify calls —
  the panic was transient, the key retried and succeeded
```

**So this is a REGRESSION introduced by round 14, not a pre-existing condition.** The old code was
panic-safe by accident of its `defer`; the new code is panic-unsafe by accident of its restructuring. The
round converted a **global, transient** wedge into a **per-key, permanent** one.

Row 3 confirms LV-3's actual property holds: the unrelated tag serves. The fix works. This row is about what
the fix's new shape costs on a path nobody gated.

### Why the gate and its mutant both missed it

`gates/loadverify`'s `G-LVc`/`G-LVd` observe the property under a verify that **blocks** and a verify that
**returns**. Neither observes a verify that **panics**, because the exam's model of "a verify that misbehaves"
is the one the finding was written about — a call that does not come back. A panic returns control while
skipping the completion, which is a third state the fixture vocabulary has no word for. `G-LVd` is the
green-on-purpose arm and would not be expected to catch it.

`-race` was run by the builder and is clean; this is not a race, it is a missing `defer` on an error path.

### Reachability / blast radius

**Stated honestly: I did not find a panic reachable in the SHIPPED `VerifyArtefact` today.** I traced the
production path — `cmd/scd/compute_prod.go:56` and `verbs_prod.go:63` inject
`store.VerifyArtefact` → `loadManifest` → `ReadWhole` (bounded) → `json.Unmarshal` → `verifyBlob` →
`OpenRegular` + `io.Copy` — and `blobPath` uses `strings.Replace`, not indexing, so there is no
index-out-of-range. That is why this row is **MED and not HIGH**.

What makes it a row rather than a note:

- The seam is **exported and injected**: `NewVerifying` takes an arbitrary `func(name, pinnedDigest string) error`,
  so the panic-safety of `verifyOnce` is a property of the router, not of today's one verifier.
- `Serve` is called from request-handling paths (`cmd/scd/compute.go:187`, `verbs.go:358`); a panic recovered
  by `net/http`'s per-connection recovery leaves the **process alive and the tag permanently unserviceable**,
  which is the diagnosis-free outage `docs/00` §3 and the function's own header forbid.
- `docs/00` §5's hard rule — *"no terminal, ever … not as a stack trace leaking through a failure path"* —
  makes an unrecovered panic on the load path a product-definition violation in its own right, independently
  of the wedge.

### Fix shape (property, for the reviewer — not code)

The property: **an in-flight verification always reaches a terminal state.** However `r.verify` leaves — return,
panic, or any future early exit — the key's waiters must be released with a definite answer, and a key whose
verification did not complete must not be indistinguishable from one still in flight.

The reviewer should decide the policy question this exposes, which is genuinely open and is **not** the
builder's to pick: on abnormal termination, does the key cache a **failure** (fail-closed, consistent with
`docs/00` §3, but one transient panic makes a good artefact permanently unservable until restart) or does it
**evict** so the next request retries (what the pre-fix code did by accident)? `H-r14-1` is the neighbouring
decision and the two should be settled together.

**Anti-vacuity:** the once-per-key property must survive the fix — a healthy racing burst must still produce
exactly one verify per key, which is what the builder's own 6-key × 32-racer probe measured.

---

## 4. `24APPEND-P1` (MED) — `entryTypeOpenFlags` was extended to two WRITE paths, and the recorded reason for omitting `O_NOFOLLOW` is a statement about READS

### Where

- `core/artefact/open_unix.go` — the `WHY NOT O_NOFOLLOW TOO` paragraph
- `core/artefact/open.go:66-69` (`OpenAppend`)
- `cmd/superd/main.go:200` (`flight.jsonl`, **boot**) · `cmd/scd/main.go:567` (`appendPID`)

### The property claimed

`open_unix.go` records the omission of `O_NOFOLLOW` as a **decision**, and gives its reason verbatim:

> *"the two functions are answering different questions. The destruction's obligation is that a NAME is not the
> plaintext it names, on the one irreversible path in the product. **A read has nothing to destroy**, and three
> of these nine sites are on the boot path where an operator's symlinked loadout or pubkey is their own
> configuration — refusing it would stop the appliance booting for no confidentiality gain. Recorded so the
> asymmetry is a decision."*

Every clause of that justification is about **reads**. `24COST-P7` then made the same constant govern
`OpenAppend`, which **writes**.

### The effect MEASURED

`TestProbeB_OpenAppendFollowsASymlink`, four arms:

```
ARM 1 POSITIVE: OpenAppend followed the symlink and APPENDED THROUGH IT.
  victim.txt now contains:
    PRE-EXISTING OPERATOR CONTENT
    {"appliance":"flight record line"}

ARM 2 POSITIVE: a DANGLING symlink at the log name made OpenAppend CREATE
  the target it pointed at: created-by-the-appliance.txt (6 bytes, mode -rw-r--r--)

arm 3 control: ordinary append works (as it must)
arm 4: symlink->fifo REFUSED (entry-type decision survives the link): device not configured
```

Arm 3 is the anti-vacuity control and arm 4 confirms the entry-type decision itself is not weakened by a
symlink — the defect is scoped exactly to `O_NOFOLLOW`, nothing wider. Arm 2 is the one worth naming: with
`O_CREATE`, a **dangling** symlink at the log's name is a **file-creation primitive at the link's target**.

### Why the gate and its mutant both missed it

No gate observes either append site — the builder says so himself in `H-r14-5`, and it is the round's weakest
evidence by his own account: both sites are `package main`, his four-arm probe is deleted, and `flight.jsonl`
is on the BOOT path where a wrong refusal means the appliance does not boot and no gate in the tree would say
so. The exam has no observation of `OpenAppend` at all, so it has nothing to be blind *with*; this row is
inside `H-r14-5`'s hole rather than beside it.

### Reachability / blast radius — deliberately graded DOWN

**This is MED, not HIGH, and I want the reason on the record so the reviewer does not price it as an escalation
primitive.** `cfg.runDir` comes from `SUPERD_RUN_DIR` or the bundle layout, `superd` is a **LaunchAgent** and
not a root daemon (`docs/00` §6, 2026-07-28 vehicle amendment 3: *"scd must never run as root"*), and
`MkdirAll(runDir, 0o755)` makes the directory owner-writable. So planting the symlink and running the appliance
are the **same privilege**. There is no crossing of a trust boundary here today.

What is real is narrower and still worth a row: **a decision's recorded justification no longer covers the
decision's scope.** The builder re-priced the `!unix` seam when BR-7 widened it (`H-r14-4`, and he updated
`open_other.go` to say so) — the `O_NOFOLLOW` asymmetry was widened in the same commit and was not re-priced.
A future reader of `open_unix.go` finds a paragraph that says "a read has nothing to destroy" attached to a
constant that governs two writes, and that is how an unpriced decision becomes an inherited one.

### Fix shape (property, for the reviewer — not code)

Not necessarily a code change — **the reviewer should decide whether the asymmetry still holds for writes, and
the recorded justification must match whatever is decided.** If it holds, the paragraph needs a clause that
says why it holds for an append (and `H-r14-4`'s re-pricing note is the model). If it does not, the property to
gate is that **an append to an appliance-owned log writes to the file the appliance named, not to a file
something else named** — which is `O_NOFOLLOW` on the append path only, leaving the read sites' operator-symlink
latitude intact, since that latitude is the whole content of the original decision.

**Anti-vacuity:** both boot-path appends must still work on an ordinary file, or the fix stops the appliance
booting — the failure `read.go:38-41` and the builder's own arm 4 both warn about.

---

## 5. Structural note attached to `24SEC-2`: the `#nosec` posture got weaker in this round, centrally

Not a separate row — the reviewer should fold this into `24SEC-2`'s fix, because it is why that row's property
will not be re-caught by tooling if it regresses.

**Before** (`f98ebede`), three call sites each carried their own suppression with their own site-specific,
falsifiable justification:

```
cmd/scd/main.go:567                  // #nosec G304
core/artefact/read.go:95             // #nosec G304 -- BOUNDING a caller's artefact path IS this function's purpose
services/inference/ollama_store.go:191  // #nosec G304 -- content-addressed path from the store, not user input
```

**After** (`111fcac7`), all three are gone and one central suppression covers every caller:

```
core/artefact/open.go:87  // #nosec G304 -- DECIDING a caller's artefact path IS this function's purpose
```

Two things happened in that move and both matter:

1. **The claim that was falsifiable was deleted.** *"content-addressed path from the store, not user input"* is
   a testable statement about `verifyBlob`'s input. §1 of this document falsifies it. It is now gone from the
   tree, so the false claim is no longer even visible to be re-tested.
2. **The surviving claim is unfalsifiable and inherited.** *"deciding a caller's artefact path IS this
   function's purpose"* is true of `openDecided` — it is about ENTRY TYPE — and says nothing about
   **containment**, which is the property G304 exists to flag. Every present and future caller of
   `OpenRegular`/`OpenAppend` now inherits a suppression none of them had to earn, and gosec will not flag the
   next one either. The word change from *"bounding"* to *"deciding"* is itself the tell: the bound left, and
   §2 of this document is the bound leaving.

This is the `23STORE-F1` lesson (`gates/STORE/gstorei_tag_traversal_test.go:10`: *"a `#nosec G304` that asserted
'safe' when the true property was merely 'unreached'"*) recurring one level up — **an annotation that asserted
'safe' at a site, replaced by one that asserts 'safe' for a CLASS.**

---

## 6. CLEARED — what I could not break

Recorded so the next prover does not re-run these blind and so "nothing found here" is distinguishable from
"not looked at".

- **C1 — BR-7's central claim is SOUND.** The entry-type decision genuinely does travel now. Measured against
  `verifyBlob` (fifo blob refused, no hang), and arm 4 of Probe B confirms it survives a symlink to a fifo. The
  round did what it said it did.
- **C2 — `OpenRegular` does not leak the descriptor on refusal.** Both refusal branches `Close()` before
  returning; exercised by every refusal arm across Probes B, C and D with no fd growth.
- **C3 — the unwrapped-open-error compatibility obligation holds.** `openDecided` returns the raw `*os.PathError`,
  so `errors.Is(err, fs.ErrNotExist)` still selects fresh-working-DB in `OpenSealedDB` and keeps ENOENT
  distinguishable for `dekblob.Inspect` (`24PROV-P4`). Observed directly in Probe D's `no such file or
  directory` arm before I corrected the traversal depth.
- **C4 — LV-3's actual property is SOUND under the new lock extent.** An unrelated tag serves while another
  key's verify is wedged (Probe A row 3), and the builder's `-race` result reproduces clean. The lock-extent
  fix is correct; §3 is about a state its fixture has no word for, not about the fix.
- **C5 — `manifestPath` containment is intact.** `validateTag` + the explicit `HasPrefix(root+sep)` check both
  present and both correct; `24SEC-1` has not regressed. That is precisely the contrast that makes §1 a finding.
- **C6 — all five §3 tripwires PROVEN BY EXECUTION** on the live tree — see §7.

---

## 7. §3 TRIPWIRES — all five executed this pass

| Tripwire | Observation | Verdict |
|---|---|---|
| The seal fails closed | `gates/L2.3` | **ok 25.656s** |
| The sandbox denies network | `TestG12a_NetworkDeniedByEnforcement`, `-tags "gate livegate"`, **not parked** | **PASS 0.09s** |
| Provenance never launders | `TestG13e_MlxLabelledSwapStillRefused`, `-tags "gate livegate"`, **not parked** | **PASS 1.58s** |
| The record is append-only | `gates/L2.2` | **ok 0.366s** |
| No unauthenticated file read on loopback | `gates/STORE` | **ok 0.434s** |

**AND A METHOD DEFECT IN MY OWN FIRST ATTEMPT, RECORDED BECAUSE IT IS THE `24MUT-P7` TRAP IN A NEW COSTUME.**
I first ran the two LIVE tripwires with `-tags "gate live"`. The build tag is **`livegate`**, not `live`, so
neither file compiled, no test ran, and `go test` printed:

```
ok  	superconductor/gates/L1.2	0.285s [no tests to run]
ok  	superconductor/gates/L1.3	0.275s [no tests to run]
```

**`ok`, for a tripwire that did not exist in the build.** `24MUT-P7` is about `just gates` reading a SKIP as
`ok`; this is the same verdict collapse reached through a *wrong build tag* rather than a skip, and the
`[no tests to run]` suffix is the only thing distinguishing it. A prover in a hurry records "tripwire green."
**I record it as a near-miss against myself**, and it strengthens `24MUT-P7`: the fix property should be *a
target that reports green must have EXECUTED the observations it counts*, which covers both the skip and the
empty-selection routes. `-run` regex typos land in the same hole.

**Tripwire 5 caveat, stated plainly:** `gates/STORE` is green and §1 of this document is a violation of the
property that tripwire names, at a derivation the gate does not cover. The tripwire passed; the property did
not hold.

---

## 8. §4b — INTENT PASS (self-check + the two units in range)

`docs/00-PRODUCT.md` **re-read from the file** before judging anything, as §4b requires.

**Self-check first.** My working compression of the intent matched the file on §2 (citation/no-fabrication),
§3 (tier bound to weights, hash-verified, fail-closed; provenance never launders) and §1 (air-gapped, capture
is a design input). **One thing I had under-carried and am recording as required:** §5's corollary is sharper
than my summary of it — *"**no terminal, ever.** Not in the recovery UI, not in an error message, **not as a
stack trace leaking through a failure path**."* I had carried "no terminal" as a UI constraint. It is an
explicit constraint on **failure paths**, which is why §3's unrecovered panic is a product-definition
violation and not merely an availability concern. That correction is load-bearing for this pass's grading and
I would have graded `24LV-P1` lower without it.

**Justification chains for the two units in range — both reach `docs/00` directly, no drift candidate.**

- **`core/artefact` / BR-7** → `docs/00` §3 *"The tier is bound to the weights, not the name. A hash-verified
  loadout, fail-closed on mismatch"* — the artefact read is how the hash gets computed — **and** §5's
  failure-path clause. One link, no scaffolding.
- **`services/router` `verifyOnce` / LV-3, LV-4** → same §3 bullet, plus §1's single-box constraint (a wedge on
  one box is the whole product down). One link.

Neither unit's CONTRACT justifies itself by citing only another unit's CONTRACT. **No OPERATOR-lane drift row
from this pass.** Last full §4b was pass 39; this is a partial (self-check + in-range units), and a full one
across the whole tier remains owed.

---

## 9. PROBE CLASSES — logged so a fall in yield is visible rather than silent

**NEW this pass:**

- **Read a REFACTOR as a set of things that did NOT move.** When a round splits one function into a
  precondition and a strategy, enumerate every defence that was incidentally co-located with the precondition
  and check each one independently for whether it travelled. Three of the four rows here came out of that one
  question.
- **Diff the `#nosec`/safety-annotation set across the round and test every DELETED claim.** A deleted
  annotation is a deleted hypothesis; nobody re-tests it because it is no longer visible. `git grep` at both
  shas, then falsify the text of each removed comment. This produced `24SEC-2`.
- **Test the SIBLING derivation of a hardened one.** `24SEC-1` hardened `manifestPath`; `blobPath` is the same
  shape, the same file, the same class of input, and had neither of its two defences.
- **Grade a finding DOWN when the measurement is real but the reach is same-privilege**, and say so in the row
  (`24APPEND-P1`). A prover that grades everything HIGH spends the exam's credibility exactly as a gate that
  reds 4 times in 5 does.
- **Reproduce the PRE-FIX code inline as a control arm** to establish that a defect is a REGRESSION of this
  round rather than a pre-existing condition (`24LV-P1`'s `oldRouter`). "This round introduced it" is a much
  stronger claim than "this is broken" and it needs its own measurement.

**REPEATED:** two-arm anti-vacuity control on every claim (all four rows) · executing the shipped entry point
rather than the helper (Probe D goes through `VerifyArtefact`, not `blobPath` alone) · asking what corpus a
fixture COULD NOT contain · all five §3 tripwires by execution · reading the builder's own HOLES as a
blind-spot map (`H-r14-5` is where `24APPEND-P1` lives).

**NOT RUN, named, so the gap is explicit:**

- `24SCRATCH-P1`'s cross-uid read — **EIGHTH pass** not run. This is a missing capability, not a to-do, and it
  should stop being listed as if it were one.
- The true-OOM regime (needs a bounded VM).
- `gates/D0` **not run against the live tree** — `G0.3c` drives `mutants.sh`, which leaves a `temp-mutant`
  commit as `HEAD` if interrupted. The reviewer's own `just gates` should produce D0's verdict, not mine.
- The EPHEMERAL SE seal twins (screen locked) — **unreachable-by-prover**.
- Six of eight `24TRIP-P11` parked LIVE entries.
- `24COST-P5`'s `resp.Body` — deliberately left to the reviewer, since `H-r14-2` shows the contract's two halves
  disagree about whether it is in the class, and that is a reviewer decision, not a measurement.
- **A mutant pass.** `24COST-P7` is built but NOT accepted — the reviewer still owes the mutant round, and the
  builder reported three ROTTED mutants (`g-br-d/e/f`) plus a wrong §9 item-5 prediction and a racy `G-SRES-b`.
  None of that is prover work and none of it is discharged by this pass.

---

## 10. Process

Work was done in `/tmp/p49`, a `git clone` of the live tree at `111fcac7`, with `provisioning/loadout.json`
copied in (untracked, absent from a fresh clone). All probe files were created there and the clone is removed.
The live tree carries only this file, the four `OPEN-FINDINGS.md` rows and the `AUDIT-LOG.md` entry —
`git status --short` is otherwise byte-identical to its state at the start of the pass. Live-tree execution was
limited to `go test` on existing gates (the five tripwires), which writes nothing.

All four rows carry `OPEN · REVIEWER lane` — that is **routing, not closure**. `Status` is Dave's.
