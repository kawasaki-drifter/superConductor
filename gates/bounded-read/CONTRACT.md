# `gates/bounded-read` — A WHOLE-FILE READ OF AN ARTEFACT THIS PROCESS DID NOT CREATE

**Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24COST-P2` (MED, prover pass 44), BEFORE any fix
exists.** Read the row for the measurement; this contract does not restate it. `docs/00` §5 governs the
second half: the operator's diagnosis of a tampered artefact must not be *"a Go panic trace in a launchd
log"*.

**Why a new unit rather than an amendment to `gates/zeroize-staging` §13.** §13 is correctly scoped to
`ReopenCorpus` — the finding it was authored for — and its gates (`G-STG-r`, `G-STG-s`, `G-STG-u`) drive that
one function over a real sealed mission. **The finding here is that the fix §13 obliged was made at exactly
one call site and the defect is a CLASS**, spanning `services/knowledge`, `services/inference`, `core/dekblob`
and two `main` packages. A class that lives in four trees does not belong inside one function's contract, and
attaching it there is how the next sibling gets missed for the same reason this one was.

---

## 1. The finding, in one sentence

`24COST-P1` closed the eighth exit at `sealed_open.go`; **the identical lever — 1 PiB apparent, 0 blocks
allocated — fired unchanged at the reads the fix did not visit, and two of them are on the boot path.**

| measured (prover pass 44) | |
|---|---|
| `OpenSealedDB(sealed, work, key)` over a size-tampered sealed store | **`PANIC: makeslice: cap out of range`** — the SEAL TRIPWIRE'S OWN READ |
| `LoadManifest(loadout.json)` over a size-tampered loadout | **same panic**, under a comment asserting it *"fails LOUDLY at boot"* |
| the same call through `OpenSealed` | `volumes before: []` → `volumes after: [/Volumes/sc-p44probe-f0e1fc74]`, **nobody holding a handle** |

**Neither refused and neither opened — both UNWOUND**, which is the shape `24COST-P1` exists to close,
unlearned in the sibling functions in the very commit that closed it. The leaked volume is EMPTY (the panic
precedes `Decrypt`), so this arm leaks a device and not mission plaintext — **the honest limit, stated because
it bounds the grade.** What fails is the refusal being a refusal.

**THE CLASS, AS THE ROW ENUMERATES IT — whole-file reads of a path the process did not create, none bounded:**

| # | site | boot path | reachable from a gate |
|---|---|---|---|
| 1 | `services/knowledge/seal_db.go:560` — the sealed ciphertext | **yes** | yes, via `OpenSealed` |
| 2 | `services/inference/loadout.go:53` — the loadout manifest | **yes** | yes, `LoadManifest` is exported |
| 3 | `services/inference/ollama_store.go:120` — the Ollama manifest | | yes, via `(*OllamaStore).Resolve` |
| 4 | `core/dekblob/dekblob.go:127` — the wrapped DEK blob | | yes, via `dekblob.Inspect` |
| 5 | `cmd/scd/main.go:274` — the operator pubkey | **yes** | **no** — `package main` |
| 6 | `cmd/scd/provision.go:224` — the mission key | **yes** | **no** — `package main` |
| 7 | `cmd/scd/provision_refresh_dark.go:81` | | **no** — `package main` |
| 8 | `cmd/superd/main.go:303/429` — **TWO reads**, `probe.json` and `deploy.json` | | **no** — `package main` |
| **9** | **`core/capability/capability.go` — the status ledger** | | **no** — `(*Registry).load` is unexported |

**AMENDED AT ACCEPTANCE, 2026-07-30: THE CLASS IS NINE SITES AND ROW 8 IS TWO READS.** Builder hole
`H-r10-2`, and it is right in the way that matters most — **it fired the round's own law at the round's own
enumeration.** This section wrote down *the class is enumerable by grep* and then listed eight sites from the
row instead of grepping; the builder grepped the whole tree and found `core/capability`. So §1 is exactly the
artefact its own §2 BR-3 warns about: **the document a future round greps INSTEAD of grepping**, which is how
eight became eight. Row 9 is a judgement about the threat model and not about the mechanism — the ledger is
written by this product, so it is one step further from *"an artefact this process did not create"* than the
other eight — and it is IN, because bounding it costs one `fstat` and its failure path already treats an
unreadable ledger pessimistically.

**AND THE TENTH READ IS MEASURED OUT OF THE CLASS, NOT REASONED OUT OF IT** (builder hole `H-r10-6`).
`seal_db.go`'s `Seal` reads `s.workPath` with `os.ReadFile` and it is the one whole-file read left in
`api core services cmd`. The obvious argument for skipping it — *"the product created that file"* — is not
good enough, because a same-user process can `truncate` a file this process created, and the consequence
would be the worst in the class: a panic in `Seal` skips both the working-plaintext shred and
`detachScratch`, leaving mission plaintext on a MOUNTED RAM disk after the daemon dies (`24ZERO-P3` fix
property 3). The builder probed it instead:

```
PROBE: truncate(work.db, 33554432) -> <nil>
PROBE: truncate(work.db, 66060288) -> ...work.db: no space left on device
PROBE RESULT: Seal escaped=<nil>
```

**The RAM scratch refuses to extend a file past its own free space**, so the apparent size of the working DB
can never exceed the scratch, and the scratch is memory this process already committed and proved it has.
**The read is bounded BY THE VOLUME.** Two conditions are recorded next to it because they are what a future
round needs and would otherwise re-derive:

- **If the working DB ever leaves a RAM disk** — a larger-corpus posture, a Linux port using `/dev/shm`
  differently, a debug mode putting the working file on durable storage — **the lever fires again**, and here
  it is worse than at the other nine sites.
- **Bounding it the way the others are bounded is NOT the fix.** `availableBytes` excludes the working DB's
  own blocks, so it would refuse a legitimate 50 MB working DB on a 64 MB scratch with 14 MB free and BRICK
  THE SEAL. It needs the volume's CAPACITY, not its free space.

**THE PRODUCT ALREADY KNOWS THE IDIOM** and the row measured it: `provision_refresh_dark.go:28` reads the
HTTP body as `io.ReadAll(io.LimitReader(r.Body, 1<<20))` — *"1 MiB cap — a loadout manifest is small"* — and
then reads the loadout FILE fifty lines later with no cap. Nothing here needs inventing.

**Why every gate misses it.** `G-STG-r`/`G-STG-s`/`G-STG-u` are correctly scoped to `ReopenCorpus`, and
nothing asks the question one file over. `gates/L2.3` tampers with the sealed store's **CONTENT** and **no
fixture has ever varied its apparent SIZE**, because *"is it a valid ciphertext"* is scale-invariant exactly
as `24STAGE-P5` recorded *"is it gone"* to be. And no single-decision mutant can express *"and the function
panics rather than returns"*.

---

## 2. FROZEN — the obligations

**BR-1 — A WHOLE-FILE READ OF AN ARTEFACT THIS PROCESS DID NOT CREATE IS BOUNDED BEFORE IT IS ATTEMPTED.**
The bound is decided from a `stat`, and the refusal costs the stat and not the artefact's claim. *This is
`gates/zeroize-staging` §13 obligation 12, quoted rather than re-derived, and its scope here is the CLASS in
§1 rather than one function.*

**BR-2 — A REFUSAL IS A RETURN, NOT AN UNWIND.** A size-tampered artefact produces the legible refusal its
content-tampered sibling already produces (`gates/L2.3`'s seven content-tamper arms, all correct). The
operator's diagnosis is never a stack trace on a failure path (`docs/00` §5). **This is the half that decides
the grade**: the confidentiality property holds either way; what fails is that nothing is *reported*.

**BR-3 — THE ONE HOME.** The question has ONE implementation and every site in §1 asks it there, **so that the
next such read inherits the answer rather than remembering it.** This obligation is a decision about shape and
the exam cannot observe it directly — it is frozen because the row IS the measurement of what a second copy
costs: `readInfeasible` was written correctly, at one site, and seven siblings kept the defect. A fix that
adds a second bespoke bound satisfies §3's gates and re-arms this row.

**BR-4 — A NON-RETURN EXIT DOES NOT LEAK A MOUNTED VOLUME.** `OpenSealed` mounts the RAM scratch BEFORE the
read and joins `detachOnFailure()` into every return-based refusal; the panic joins nothing. Whatever exit
the open takes, no `sc-*` volume is left mounted that nobody holds a handle to. *This is `24ZERO-P3` fix
property 3, verbatim, on the one exit its enumeration does not have — `24COST-P1`'s own lesson applied next
door.*

**ANTI-VACUITY, and the row names it.** An ordinary sealed store must still open, a genuine loadout must still
load, a genuine Ollama manifest must still resolve and a genuine DEK blob must still be inspected. A bound
that refuses real artefacts is `24STAGE-P4`'s refusal-used-as-an-excuse, and on sites 1, 5 and 6 it would
brick boot.

### MECHANISM IS THE BUILDER'S — and no signature is frozen here, deliberately

`24CITE-P1` froze `guard.CorpusChunkForContext` because the rule lived in `package main` where no gate could
reach it. **The opposite is true here**: every property above is observable through functions that already
exist and are already exported. Freezing a shape would be the contract choosing where BR-3's one home lives,
and that is a decision the builder is better placed to make across four trees. **What is frozen is that there
is one.**

---

## 3. What this unit's gate observes

| the input | result | gate |
|---|---|---|
| a size-tampered **loadout**, **Ollama manifest** and **DEK blob** (1 PiB apparent / one block) | each call RETURNS, the error is non-nil and NAMES the path; nothing unwinds | `G-BR-a` |
| a size-tampered **sealed store**, through `OpenSealed` | RETURNS, and the error names the sealed path | `G-BR-b` |
| the same call | **no `sc-<mission>-*` volume is left mounted** | `G-BR-c` |
| a genuine loadout, a genuine DEK blob, an ordinary sealed mission | all admitted, all served | `G-BR-d` control |

**`G-BR-b` AND `G-BR-c` ARE TWO GATES OVER ONE FIXTURE, AND THAT IS THE LAW THIS FAMILY EARNED** (*one gate
over a two-half fix can see neither half*, `REVIEW-24STAGE-P7-accept.md`). Their mutants are asymmetric and
the asymmetry is worth stating, because it is the honest shape of a defence-in-depth half:

- *"drop the size bound and `ReadFile` directly"* → **`G-BR-b` RED** (the panic escapes), **`G-BR-c` GREEN** —
  because BR-4 means the teardown covers the unwinding exit whether or not the bound is there.
- *"…and the teardown does not cover the non-return exit"* → **`G-BR-c` RED.** This mutant necessarily
  contains the first, **because the bound is the only known way to reach that exit at all.** That is a
  property of the defect, not slack in the exam: with BR-1 in place there is no reachable panic left for a
  fixture to drive BR-4 with, and a mutant that could isolate BR-4 would be a second, unfixed instance of
  BR-1.

### What this unit does NOT observe, said out loud

- **Sites 5–8 — the four reads in `package main`, three of them on the boot path.** No gate in this tree can
  call them; observing them needs a daemon boot with a size-tampered artefact planted at the operator pubkey
  / mission key / superd path, which is `gates/D0`'s or `gates/L1.3`'s harness and not this unit's. **BR-3 is
  what carries them, and BR-3 is not observable** — so this is recorded as OWED at this row's next round, in
  the same terms `gates/verb-cite` recorded CITE-3, and for the same reason: the least honest thing available
  is to freeze an obligation and say nothing about who observes it.
- **The OOM-THROW regime.** An apparent size between available memory and `maxAlloc` throws
  `runtime: out of memory`, which no `recover()` catches. `gates/zeroize-staging` §13 records why no fixture
  may enter it; the bound is what refuses it without the gate having to.

- **THE OVERSHOOT DETECTOR — the `+1` — IS UNGATED, AND IT WAS FOUND BY WRITING `g-br-d`'S MUTANT.**
  *Recorded at acceptance, 2026-07-30, with the measurement.* The builder implemented obligation 16 as
  `io.ReadAll(io.LimitReader(f, fi.Size()+1))` and the extra byte is not a rounding detail: reading exactly
  the promised number of bytes cannot tell a complete artefact from a TRUNCATION of a larger one, and the
  function's own comment defends it at length — *"a half-read loadout verifies a roster that was never
  provisioned, a half-read DEK blob is key material that unwraps nothing."* **Every word of that is right and
  no gate observes it.** MEASURED at this acceptance, `LimitReader(f, fi.Size()+1)` → `LimitReader(f, fi.Size())`:

  ```
  G-STG-t  ok  4.812s      (allocation stays inside the budget — the read IS bounded, just truncating)
  G-BR-d   ok  0.490s      (a complete artefact of size N still returns N bytes)
  G-BR-a   ok  0.215s      (its artefacts are refused before the read starts)
  ```

  **A silent truncation is the one outcome the mechanism exists to prevent and the exam cannot see it.** The
  reason is structural rather than neglect: G-STG-t's fixture grows the artefact with `os.Truncate`, so the
  bytes past the initial size are ZEROES — a 32 MiB read of it is byte-for-byte the complete original
  artefact, and no assertion over the returned corpus can distinguish the two. **THE FIXTURE THAT WOULD SEE
  IT IS NAMED, because "OWED" is not a plan:** a writer that APPENDS REAL CONTENT carrying a distinctive tail
  marker rather than extending with zeroes, and an assertion of the form *"if the reopen SUCCEEDED, what it
  served contains the tail marker"* — i.e. complete-or-refused, never a prefix. It is not landed here because
  it is not yet proven satisfiable: under the correct product an attempt whose growth lands entirely AFTER
  the read is a complete read of what was there when it was sized, which is a legitimate prefix of the final
  file, so the arm needs a self-identifying way to tell that attempt from a truncation — the same
  prove-the-ordering-from-the-filesystem problem G-STG-t solved on the allocation axis, on a different axis.
  **A gate that cannot go green is worse than none** (`REVIEW-24COST-P1-24CITE-P1-accept.md`), so it is
  recorded as OWED at this row's next round with the fixture named, not sketched in.

---

## 4. AMENDMENT — a refusal PRESENT is not a refusal REACHED (`24COST-P4`, HIGH, prover pass 45)

Read OPEN-FINDINGS `24COST-P4`. In one sentence: **`read.go:85` opens with plain `os.Open`, `open(2)` on a
FIFO blocks until a peer appears, and so the `!IsRegular()` refusal at `:96-101` — the defence this read's own
longest paragraph is about — is never reached and the appliance HANGS instead.**

`read.go:58-61` cites `ShredCorpusFile` hanging on a fifo as the reason defence 1 exists. It imported the
destruction side's **conclusion** (*refuse a fifo*) and not its **precondition**:
`services/knowledge/staging_links_unix.go:29` sets `destructionOpenFlags = O_NOFOLLOW | O_NONBLOCK` under a
comment that states exactly what that flag is worth — *"the difference between a refusal and a HANG… an fstat
that decides the bound is never reached."*

**MEASURED**, 10 s watchdog: regular file `READ 51 bytes` · directory `REFUSED` · **fifo, no writer
`>10s DID NOT RETURN`** · fifo, writer attached `REFUSED`. **The refusal fires for every entry type EXCEPT the
one it was written for.** And on the boot path (`OpenSealedDB`, site 1): `OpenSealed HAS NOT RETURNED after
20s`, leaving `/Volumes/sc-p45boot-a6d574f1` mounted with nobody holding a handle.

**Why §1-§3 could not see it, and it is this unit's own lever that blinded it.** Every row in §3's table is a
size-tampered REGULAR FILE, because `brPlantSparse` is the only instrument this unit has and a sparse file is
the only thing it can lie about. The entry-type refusal MOVED into `ReadWhole` in the round that closed
`24COST-P2` and **no fixture followed it** — `grep -rl Mkfifo gates/` returns only the two DESTRUCTION units.
**A unit whose fixtures can vary one axis will gate one axis however many rows its table has.**

### FROZEN — the additional obligations

**BR-5 — THE READ REACHES ITS ENTRY-TYPE DECISION FOR EVERY ENTRY TYPE, INCLUDING ONE WITH NO PEER.** The
descriptor is obtained in a way that cannot block on the object being classified, and the non-return case is
observable. *A refusal that exists and is not reached is not a defence; it is a comment
(`docs/04` #5).*

**BR-6 — BR-4 EXTENDS TO THE EXIT THAT IS NOT AN EXIT.** No `sc-*` volume is left mounted that nobody holds a
handle to, for an invocation that **never returns at all** — not only for return and unwind. *BR-4 was frozen
per-EXIT and a hang is not an exit: it does not return, it does not unwind, and no `defer` in the call runs.
This is `24COST-P1`'s own law — an enumeration is short by whichever case is added next — fired at BR-4 one
round after BR-4 was written.*

**ANTI-VACUITY.** `G-BR-d` stands unchanged and is the arm: a genuine loadout, a genuine DEK blob and an
ordinary sealed mission must still load, be inspected and open. A read that refuses real artefacts bricks
boot on sites 1, 5 and 6.

### What §4's gates observe

| the input | result | gate |
|---|---|---|
| a **FIFO with no peer** at the loadout path (site 2, **boot**) and at the DEK-blob path (site 4) — two different trees, because BR-3's one home is a claim about the CLASS | the call **RETURNS** inside the bound, with a non-nil error that NAMES the path | `G-BR-e` |
| the same FIFO **with a writer attached** | refused, legibly | `G-BR-f` control |
| a FIFO at the sealed-store path, through `OpenSealed`, with a volume census either side | if it does not return, **no `sc-*` volume is left mounted** | `G-BR-g` |

**THE ASYMMETRY OF -e AND -f IS THE WHOLE CONSTRUCTION, and the builder named the trap twice before this
file existed** (`REPORT-H-p10-3-runner-builder.md` §5): **a fifo fixture must attach a writer to get any
answer at all, and attaching the writer is exactly what hides the defect.** Both existing fifo fixtures in
this tree do that. So `G-BR-f` is not decoration — without it, `G-BR-e`'s red could be read as *"this product
has no entry-type refusal"*, which is a different and larger claim; and without `G-BR-e`, `G-BR-f` is the
green that has been available all along.

**THE BOUND IS IN THE GATE, NOT IN THE RUNNER.** `timeout(1)` does not exist on macOS — a target wrapped in
it exits 127 and the runner reports **exit 0**, a suite that never ran reading as a clean pass, a recorded
gotcha that has cost this project a whole pass. `gates/zeroize-staging/g_stg_terminates_test.go` solved the
same problem for the destruction side. The goroutine that does not return is **left blocked, deliberately**:
that is what the daemon does, and a fixture that could cancel it would be measuring a call the product does
not make.

**MEASURED at HEAD `01dac3b2`:**

```
G-BR-e  the loadout manifest   DID NOT RETURN within 8s      RED   (boot path)
G-BR-e  the wrapped-DEK blob   DID NOT RETURN within 8s      RED   (a second tree — the CLASS, not a site)
G-BR-f  writer attached        REFUSED, legibly              GREEN "it is a named pipe (fifo) and not a
                                                                   regular file … It was NOT read"
G-BR-g  OpenSealed             DID NOT RETURN, and left [/Volumes/sc-gbrgprobe-29cafedf] mounted     RED
        cleanup                detached=[/Volumes/sc-gbrgprobe-29cafedf] errs=[]
```

`G-BR-f`'s green **is the finding stated in the product's own words**: the refusal is present, correct and
well-written, and nothing on the shipped path can reach it.

### What §4 does NOT observe, said out loud

- **`24COST-P5` (MED) — the unbounded `io.ReadAll(resp.Body)` in `services/inference/ollama.go`.** BR-1's
  class is whole-**FILE** reads of an artefact this process did not create (§1), and a response body is not a
  file: `brPlantSparse` has no analogue for it, since a body has no `stat` to lie about. **The row is right
  that the honest class is *whole-object reads of things this process did not produce*, and widening BR-1 to
  that is a class re-freezing and not a violation of what is frozen** — recorded here as the next amendment
  rather than smuggled in, because widening a frozen obligation in the same pass that gates three others is
  how an obligation acquires an unreviewed seam. **The fixture is named:** an `httptest` server that answers
  the generate/embed call with `Transfer-Encoding: chunked` and never stops, asserting the call returns and
  names what it refused — the same shape as `G-BR-e`, with the bound in the gate.
- **`24COST-P6` (LOW).** The row is an argument about what an ADMITTED read costs (`ReadWhole` at 2.06× its
  bound), and `gates/zeroize-staging` §13 offers that argument in place of gating the untestable
  `runtime: out of memory` regime. `G-STG-t`/`G-STG-u` measure what a REFUSAL costs; nothing measures what an
  admission costs. Not gated here and not dismissed: it is a measurement obligation on `zeroize-staging` §13's
  reasoning, and it belongs in the amendment that widens BR-1, where the allocation instrument already exists.
- **Sites 5-8**, unchanged from §3: `package main`, carried by BR-3, still owed.

### The `!unix` seam is DOCUMENTATION OF A DECISION, and this is where that is said (builder hole `H-r12-3`)

**MEASURED by the builder, before the fix and after it alike:** `GOOS=windows go build ./services/knowledge/`
fails at `695fb1fa` and at HEAD on `seal_crypto.go: undefined: unix.Mlock`. So `core/artefact/open_other.go`
— the `!unix` half of BR-5's platform seam, added this round — **states its consequences for a build that
cannot happen.** The builder offered two honest readings and declined to choose one for the reviewer: either
the `!unix` files are documentation of a decision (*"fine, but say so"*), or the cross-build belongs in the
exam so that *"the consequence is stated"* is a claim something checks. **He was right that it is currently
neither, and right that the choice is not a builder's.**

**IT IS THE FIRST, AND THE REASON IS `docs/00` §1: this is a macOS appliance.** A `GOOS=windows` build is not
a build this product supports, has ever supported, or is owed. Putting the cross-build in the exam would
freeze an obligation nobody has: the gate would be RED at HEAD for a platform the appliance does not ship on,
and greening it would mean porting `unix.Mlock` — that is, doing real work on a target `docs/00` excludes, to
satisfy a check the reviewer invented. That is the shape `docs/00` §6 and `docs/02` §5 call routing around an
operator deferral.

**So the `!unix` files are a COMPILE SEAM, not a port**, and what they are for is that the `//go:build unix`
half can carry a platform constant without the package losing the ability to be read, vetted and reasoned
about as one thing. **They are not a claim that the appliance runs there.** A future round that wants the
cross-build must first put the platform in `docs/00`; until then, a `!unix` file whose body is a refusal or a
no-op is correct and is not a hole. Recorded here rather than in a source comment because the binding
statement about what a seam MEANS is the contract's, and because a comment is what `docs/04` #5 is about.

---

## 5. AMENDMENT — the class is whole-OBJECT, and a STREAMING read is in it (`24COST-P7`, HIGH, prover pass 47)

Read OPEN-FINDINGS `24COST-P7`. In one sentence: **`24COST-P4`'s precondition never reached the STREAMING
reads, and `ollama_store.go:191` (`verifyBlob`) opens a content-addressed blob with plain `os.Open` and hashes
it with `io.Copy`, so `open(2)` on a FIFO blocks exactly as `ReadWhole`'s did — on the function the shipped
`cmd/scd` wiring injects into the router.**

**MEASURED** by the prover, real `OllamaStore`, real manifest, blob planted as a FIFO with no writer, 10 s
watchdog: **`VerifyArtefact, fifo blob` → DID NOT RETURN within 10s**; control, same store/manifest/digest/pin
with the blob as an ordinary file → `RETURNED err=<nil>`.

**Why §1–§4 could not see it, and this time it is the CLASS BOUNDARY and not the instrument.** BR-1's class is
frozen as whole-**FILE** reads, and a streaming digest read is not one — it is the same boundary §4 already
used to carve `24COST-P5`'s `resp.Body` out. So the site is **invisible to a grep for the class AND ineligible
for the class's own fix**: `verifyBlob` must not buffer a multi-GB blob, so `ReadWhole` — BR-3's one home — is
not available to it. It is the round's own law fired one function away: *a fix landed at one call site is a
hypothesis about a class*, and the class was drawn around the mechanism (`ReadWhole`) rather than around the
question. **The builder flagged this site in `REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md` §5 and it was
never given a row, a lane or a grade** — the eighth time this channel has been right, and the first time it
was ignored.

### FROZEN — the additional obligation

**BR-7 — THE CLASS IS EVERY OPEN OF A PATH WHOSE ENTRY THIS PROCESS DID NOT CREATE — BUFFERED, STREAMING, OR
FOR APPEND.** The entry-type precondition — `O_NONBLOCK` at the open, the entry type decided on the
DESCRIPTOR, before any byte moves — **is separable from what the caller then does with the descriptor**, and
there is ONE home for it, which a streaming read uses without inheriting `ReadWhole`'s allocation. *BR-1 said `stat`-then-bound and BR-5 said reach-the-decision;
both were written inside a class whose members were the reads that BUFFER. This widens the class and nothing
else: what a caller does with the descriptor after the entry type is decided stays the builder's, and a
multi-GB blob must still stream.* `24COST-P5`'s `io.ReadAll(resp.Body)` is inside this widened class as of
this amendment and is **not gated here** — see below.

**BR-8 — A VERIFY THAT DOES NOT RETURN HAS NOT FAILED CLOSED.** `docs/00` §3 is a statement about what the
appliance does when something is wrong, and a call that never returns does not do it: no error, no exit code,
no log line, and under launchd `KeepAlive` no crash and no restart either. *This is BR-2 (a refusal is a
RETURN, not an unwind) extended to the third exit BR-6 named, and stated on the load path because that is
where the row measured its consequence.*

### THE WIDENED CLASS, ENUMERATED BY GREP AND NOT BY MEMORY — and the builder enumerated it first

`H-r10-2`'s lesson is that §1 became the document a future round greps INSTEAD of grepping. So this table is
**the builder's**, from `REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md` §5 (`api core services cmd`,
non-test), reproduced with its own verdicts and two of them re-measured by the reviewer:

| site | shape | state |
|---|---|---|
| `core/artefact/read.go:95` | whole-file read | fixed at `5b60440a` (BR-5) |
| `services/inference/ollama_store.go:191` | **streaming read into a hash — the load-time act** | **MEASURED HANGS** (builder, then prover, then `G-BR-h`/`G-BR-i`) |
| `cmd/superd/main.go:192` | `O_CREATE\|O_APPEND\|O_WRONLY` on `flight.jsonl`, **boot path** | **MEASURED HANGS** — reviewer, 2026-07-30, 3 s watchdog, `os.OpenFile(fifo, O_CREATE\|O_APPEND\|O_WRONLY)` with no reader: `DID NOT RETURN`. `package main` — **unobservable, carried by BR-3** |
| `cmd/scd/main.go:567` | same append-log shape | same measurement; `package main` |
| `core/capability/capability.go:97` | `os.Open(os.Executable())` | low — the path is the running binary |
| `core/dekblob/dekblob.go:270` | `os.Open(dir)` for an fsync of a directory the product made | low |

**AND THE OPEN THAT BLOCKS IS NOT ALWAYS A READ.** The builder recorded the two append-log sites as *"reasoned
not measured"* and was right to mark them as reasoning; the reviewer has now measured them, and the reasoning
was correct. **BR-7 is therefore a rule about the OPEN, not about the direction of travel**: an
`O_WRONLY` open of a fifo with no reader blocks exactly as an `O_RDONLY` open with no writer does, and both
sites are on a boot path where `docs/00` §5 leaves nobody to notice. Neither is gateable from this tree —
`package main`, the same wall as §3's sites 5–8 — so they join the list BR-3 carries and this contract does
not pretend otherwise.

### What §5's gates observe

| the input | result | gate |
|---|---|---|
| a named blob planted as a **FIFO with no peer**, driven through the EXACT adapter `cmd/scd/verbs_prod.go:65` and `cmd/scd/compute_prod.go:58` inject | the verify **RETURNS** inside the bound, with a non-nil error that NAMES the blob path | `G-BR-h` |
| the same blob **with a writer attached** and a known payload in the pipe | refused, and **every byte of the payload survives** — the refusal is a decision on the descriptor, not a read | `G-BR-i` |

**`G-BR-i` IS NOT DECORATION AND ITS ABSENCE IS A MEASURED DEFECT, NOT A HYPOTHETICAL.** `G-BR-h` is satisfied
by `O_NONBLOCK` ALONE: with the flag and no entry-type check the open returns, the read gets `EAGAIN`, an
error comes back inside the bound and the gate is green over a product with no entry-type decision at all.
**That is exactly how `G-BR-f` was vacuous at last round's acceptance** (change log #4). This unit has now
made the same mistake once and been told about it once; `G-BR-i` is that lesson spent before the fact rather
than after it.

### The reviewer's own measurement, and it QUALIFIES THE ROW'S REACH

The row states the reach as *"shipped serve path… `verifyOnce` runs on the FIRST served request per cold
`(tag, manifest-digest)`"*. **That is true of `verifyOnce` and NOT true of a statically-planted FIFO**, and
the difference is a fact neither the row nor this contract had:

```
MEASURED (reviewer, 2026-07-30, Darwin 25.5):
  fifo, no writer         os.Stat().Size() = 0    mode = prw-------
  fifo, writer + 16 bytes buffered   os.Stat().Size() = 0
```

`(*OllamaStore).Available` requires `os.Stat().Size() > 0` for **every** named blob (`ollama_store.go:308`,
the 23GATE-F1 zero-byte-blob guard), and `resolve()` calls `available` BEFORE `Serve` reaches `verifyOnce`. So
through `router.Serve` a planted FIFO is screened out as *unavailable* and the appliance **refuses instead of
hanging** — today, by accident, on a PERFORMANCE oracle. **The screen is a `stat` on a NAME that `verifyBlob`
re-opens later, which is `24STAGE-P9`'s check-then-use in a third tree**: what stands between the shipped path
and this hang is the ORDER of two questions asked about the same pathname by different functions for different
reasons, one of which (`docs/01` §2 and `router.resolve`'s own comment) is explicitly a *performance* fact
applied after policy and is free to be reordered or cached.

**This is recorded, and it does NOT downgrade the obligation, for three reasons stated so a future round does
not re-derive them:** (1) the gates drive the function the appliance's own wiring injects, and a defence that
holds only because a different function screens the input first is `24SCRATCH-P1`'s safe-by-accident, which
this project has already refused to accept once; (2) the screen is `Size() > 0`, so it is one `stat`-vs-`open`
race away from being no screen at all, and the window is wide — manifest read, JSON parse, hash, map lookup;
(3) `VerifyArtefact` is exported, and the next caller inherits whatever it does, which is the whole of BR-3.

### What §5 does NOT observe, said out loud

- **The swap window itself** — a blob that is a regular file at `Available`'s `stat` and a FIFO at
  `verifyBlob`'s `open`. That is the only route from `router.Serve` to this hang, and it is **not gated
  because a racer is not a gate**: the prover's own construction for the sibling defect (`24STAGE-P10`) needed
  5 independent runs to land, and a gate that reds 4 times in 5 spends the exam's credibility on noise. **The
  fixture that would see it is named**: a `available` seam the gate itself drives, which swaps the blob for a
  FIFO between answering `true` and returning — deterministic, and honest only if the contract records that it
  models the window rather than reproducing it. Recorded as OWED at this row's next round, in the terms §3
  used for sites 5–8.
- **`24COST-P5` (MED) — `io.ReadAll(resp.Body)` in `services/inference/ollama.go:151` and
  `services/guard/content_ollama.go:66`.** **CORRECTED at this row's acceptance (builder `H-r14-2`): BR-7
  does NOT contain it.** This bullet used to say the widened class did, and BR-7's frozen sentence says
  otherwise — see the correction under BR-7 above. The row is live and ungated either way; the fixture (an
  `httptest` server answering `Transfer-Encoding: chunked` and never stopping) is named in §4 and is still
  unauthored, and the obligation it needs is a bound on a stream with no `stat` behind it, not this one.
  **The class moved, the gate did not, and the prose moved further than the class** — a variant of the exact
  failure mode §1's `H-r10-2` amendment recorded.
- **`24COST-P6` (LOW)**, unchanged from §4: what an ADMITTED read costs. The allocation instrument exists
  (`G-STG-t`); nothing has been pointed at it.

---

## 6. AMENDMENT — the DESIGN CALL `24SEC-5` handed to the reviewer, resolved here (2026-07-31)

`OPEN-FINDINGS.md` **`24SEC-5`** ends by declining to resolve one thing and naming who must: *"Second
`ReadWhole` entry point, or `OpenRegularNoFollow`+bound at this one site, is the reviewer's call."* The fix
lands in `services/inference`, but **both candidate shapes touch `core/artefact`, which is this unit's frozen
surface**, so the decision is recorded here rather than only in `gates/STORE`. Builder **r27 priced both by
measurement in a throwaway clone** (`REPORT-r27-dry-builder.md` §3) and the reviewer re-measured both against
`G-STOREo` before ruling; the numbers below are the builder's and were reproduced.

**THE CALL: shape B — a second ENTRY POINT in `core/artefact`, sharing the one bound.** Three reasons, in
the order of their weight:

1. **BR-3 is the reason this package exists, and shape A puts a second copy of the bound arithmetic in the
   tree.** `read.go`'s own header says the class is enumerable and the answer is inherited rather than
   remembered; a second `fi.Size() > max` in `services/inference` is the state BR-3 forbids in prose, and
   `24COST-P7`'s fix note says in as many words that *"the fix that created the second copy would have
   re-armed the finding it was closing."*
2. **`open.go` has already made this exact decision once, and it is the precedent, not an analogy.**
   `OpenRegularNoFollow` is *"A SECOND ENTRY POINT AND NOT A SECOND HOME"* — one bit in the direction of
   travel, chosen by the caller, with everything below it shared and unchanged. The read side takes the same
   shape for the same reason.
3. **Measured cost: 1 mutant casualty against 4.** Shape A puts a SECOND `artefact.OpenRegularNoFollow(`
   into `ollama_store.go`, so `gstoren-the-streaming-open-follows-the-link`'s *"unplumb THE ONE streaming
   site"* substitutes the first occurrence and leaves one standing — a one-site perturbation silently
   becoming a two-site one. **That is evidence FOR those over-application checks and AGAINST shape A**, and
   it is the third reason rather than the first because a casualty count is a cost, not an argument.

### FROZEN — the additional obligation

**BR-9 — A NO-FOLLOW WHOLE-FILE READ IS A SECOND ENTRY POINT, NOT A SECOND HOME.** A caller whose artefact's
NAME THE APPLIANCE DERIVED ITSELF gets the no-follow open and **the same bound, the same `LimitReader`, the
same overshoot detector and the same refusals**, reached through one shared implementation. *BR-7 moved the
entry-type decision to `OpenRegular` and made `ReadWhole` a caller of it; BR-9 says the direction-of-travel
bit is chosen the same way on the read side. What is NOT frozen is any signature — mechanism stays the
builder's, as §2 has said since this unit was created.*

**AND THE CRITERION IS `open_unix.go`'s, UNWIDENED.** `ReadWhole` itself **must keep following symlinks**:
six of its eleven production callers read artefacts the OPERATOR named (a loadout, a pubkey, a config on the
boot path), and a symlink there is their configuration. Imposing no-follow on the class is the cheapest way
to make `G-STOREo`'s defect arms green and it **bricks the boot** —
`TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink` is what refuses it, and the reviewer **measured that
route: it passes every defect clause and dies on the operator's loadout** (`REVIEW-24SEC-5-gate.md` §3).

### What §6 does NOT observe, said out loud

- **WHICH callers get the new entry point.** This amendment points exactly ONE — `ollama_store.go`'s manifest
  read — because exactly one was measured and handed over. **That is `H-r27-1`'s concern and it is correct:**
  a second entry point pointed at one of six appliance-derived callers is a hypothesis about a class, which
  is the shape that produced `24SEC-5` from `24SEC-3` in the first place. **It is not resolvable by this
  gate and it must not be resolved by invention** — the other five need a census with a measurement each,
  which is prover work. Recorded as OWED, in the terms §3 used for sites 5–8, and carried into
  `REVIEW-24SEC-5-gate.md` §7 as a row candidate rather than left in a report.
- **The bound's ONE HOME as a mechanical property.** Shape A was measured to leave `gates/bounded-read`
  **entirely `ok`** — no gate in this tree can see a second copy of the bound arithmetic. BR-3 is therefore
  contracted and unobserved, which is the state this unit was created to end. The honest fixture is not
  obvious (a source-text count is the *regex over source text* the reviewer has been wrong with before), so
  it is recorded as a hole and not gated with a proxy.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 7 | 2026-07-31 | **§6 added: the `24SEC-5` design call RESOLVED — shape B, a second ENTRY POINT sharing the one bound. BR-9 frozen. NO gate is added to this unit; the observer is `G-STOREo` in `gates/STORE`, RED at HEAD.** | The row handed the choice to the reviewer and builder **r27 priced both shapes by measurement** rather than arguing them, which is the input that made this ruleable. **BR-3 decides it**: shape A puts a second copy of the bound arithmetic in the tree, which is what this package exists to forbid, and `open.go` has already taken the *second entry point, not a second home* shape once for the identical reason. The casualty count (1 vs 4) agrees and is the weakest of the three arguments. **BR-9 carries the criterion UNWIDENED**: `ReadWhole` keeps following links for the six of eleven callers reading operator-named artefacts, and the reviewer **measured the class-wide alternative** — it passes every defect clause of `G-STOREo` and dies on `LoadManifest` through the operator's own symlink, which is `log.Fatalf` at boot under `KeepAlive`. **Two things are recorded as UNOBSERVED rather than quietly fixed:** the other five appliance-derived `ReadWhole` callers (`H-r27-1`, correct, and prover work — it is the *fix at one site is a hypothesis about a class* shape that produced `24SEC-5` itself), and BR-3's one-home property, which shape A was measured to violate with `gates/bounded-read` **entirely `ok`**. |
| 6 | 2026-07-30 | **AT ACCEPTANCE.** (a) `G-BR-h`/`G-BR-i` **mutant-certified RED**, unit **10/10**, and the three shapes BR-7 names are now separately perturbable by three separate mutants (`g-br-h` unplumbs the STREAM, `g-br-i` gives the stream the flag and no decision, `g-br-j` unplumbs the APPEND) with `g-br-e`/`g-br-f` perturbing the one home itself. (b) **`G-BR-j` ADDED** — the append side of BR-7 had no observer at all. (c) **`G-BR-i` AMENDED**: an EAGAIN read-back of the pipe is a MEASUREMENT (total consumption), not a `FIXTURE FAILED`. (d) **BR-7's reach CORRECTED: it does NOT contain `24COST-P5`** — see the block under BR-7. (e) The §9 mutant PREDICTION in `REVIEW-24COST-P7-gate.md` is **falsified by measurement**: deleting the entry-type decision reds `G-BR-h` as well as `G-BR-i`, and `O_NONBLOCK` alone does NOT green `G-BR-h`. | (a) is the mutant pass. (b) is builder hole **`H-r14-5`** and he was right that it was the round's weakest evidence: both call sites are `package main`, his probe was deleted, and `flight.jsonl` is opened at BOOT — an unobservable refusal on the path where `docs/00` §5 leaves nobody to notice. The gate is built from BR-7's frozen sentence and the reviewer's own PRE-FIX measurement, and the risk of authoring it after reading the code is recorded in its header. (c) and (e) are **the builder's, measured first by him** (REPORT §4.2, §4.3) and re-measured here against a different mutant. (e) matters beyond this row: the assertion that catches the vacuity is the one §8 of the gating review flagged as *"a proxy, and I am recording that I know it"* — **the proxy is the half that does the work**. (d) is builder hole **`H-r14-2`**: BR-7's frozen sentence and this document's prose disagreed, and a class widened by prose is not a class widened by its mechanism. |
| 5 | 2026-07-30 | **§5 added: the class is whole-OBJECT, and a STREAMING read is in it.** BR-7 and BR-8 frozen; `G-BR-h` and `G-BR-i` authored and **measured RED at HEAD `f98ebede`** (both `DID NOT RETURN within 8s`, the genuine-artefact precondition green in both). The `Available` size-screen measured and recorded as a REACH qualification on the row, with the three reasons it does not downgrade the obligation. `24COST-P5` recorded as now inside the class and still ungated. | OPEN-FINDINGS **`24COST-P7`** (HIGH), prover pass 47. **The class was drawn around the MECHANISM (`ReadWhole`) instead of around the QUESTION**, so the one site that could not use the mechanism fell outside the class that the mechanism's own fix defined — invisible to the grep AND ineligible for the fix. `G-BR-i` exists before its own acceptance because change log #4 already paid for that lesson: `err != nil` is not the property, and `O_NONBLOCK` alone would green `G-BR-h` over a product with no entry-type decision at all. |
| 4 | 2026-07-30 | **AT ACCEPTANCE.** (a) `G-BR-e`/`G-BR-f`/`G-BR-g` **mutant-certified 3/3 RED**, unit 7/7. (b) **`G-BR-f` AMENDED — it was VACUOUS.** It asserted `err != nil`; `g-br-f-nothing-asks-what-it-opened` deletes the entry-type refusal outright and the gate **STAYED GREEN**, because `O_NONBLOCK` reaches the READ and an empty non-blocking fifo gives `EAGAIN`. It now asserts the refusal's own claim — *"It was NOT read"* — as an EFFECT: a known payload in the pipe, every byte of which must survive the call. (c) §4 gains one *does NOT observe* entry: **the `!unix` seam is documentation of a decision, and the decision is recorded** rather than left as two options. | (a) is the mutant pass. (b) is **the reviewer's own defect, found by the reviewer's own mutant** — a gate that accepts ANY error accepts the absence of the thing it exists to prove exists, which is `docs/04` #1 wearing a control's badge. The gate change is a STRENGTHENING driven by a measurement, authorised by `docs/03` §4 and recorded in `REVIEW-24STAGE-P9-24GUARD-P1-24COST-P4-accept.md`. (c) is builder hole **`H-r12-3`**, and he was right on both counts: it is currently neither of his two options, and choosing between them is not a builder's call. |
| 3 | 2026-07-30 | **§4 added: a refusal PRESENT is not a refusal REACHED.** BR-5 and BR-6 frozen; `G-BR-e` (two sites, two trees) and `G-BR-g` authored **RED at HEAD**, `G-BR-f` GREEN as the control that proves the refusal exists. `24COST-P5` and `24COST-P6` recorded as the next amendment with the fixture named. | OPEN-FINDINGS **`24COST-P4`** (HIGH), prover pass 45. **This unit's own instrument is what blinded it:** `brPlantSparse` can only lie about a regular file's size, so every row in §3 is a regular file, and the entry-type refusal moved into `ReadWhole` in the very round that closed `24COST-P2` with no fixture following it. The defect is `docs/04` #5 in its purest form — a defence that exists, is correct, is documented at length in its own source, and cannot be reached from the shipped path — and it hangs the BOOT under launchd `KeepAlive`, where there is no crash, no restart, no exit code and no terminal (`docs/00` §5) to find it with. **BR-6 fires this round's own law at last round's obligation:** BR-4 enumerated exits, and a hang is not an exit. |
| 2 | 2026-07-30 | **AT ACCEPTANCE.** (a) §1's site table amended: **nine sites**, row 8 marked as **two reads**, and `Seal`'s read of its own working path recorded as MEASURED out of the class with both conditions under which that stops being true. (b) §3 gains one *does NOT observe* entry: **the `+1` overshoot detector is ungated**, with the measurement and the named fixture that would see it. (c) `G-BR-b` and `G-BR-c` given **separate mission ids** — a gate change, reason recorded. (d) `G-BR-a`/`G-BR-b`/`G-BR-c`/`G-BR-d` **mutant-certified 4/4 RED**. | (a) and the `Seal` note are builder holes **`H-r10-2`** and **`H-r10-6`**, both right. `H-r10-2` is this section's own law fired at this section: it wrote down *the class is enumerable by grep* and then enumerated from the row, which is how the ninth site was missed — §1 is the document a future round greps INSTEAD of grepping. (b) was found by writing `g-br-d`'s mutant and asking §4's question — *what would a defect look like that this cannot see?* — of the one line `g-br-d` is required to leave standing. (c) is builder hole **`H-r10-5`**: the two gates shared `gbrprobe` while `G-BR-c`'s census asserts `len(before) == 0`, so without `-p 1` one gate reads the other's scratch as a leak and reports FIXTURE FAILED where there is no defect. |
| 1 | 2026-07-30 | Unit created. BR-1…BR-4 frozen over the eight-site class; `G-BR-a`/`G-BR-b`/`G-BR-c`/`G-BR-d` authored; no signature frozen, with the argument recorded; sites 5–8 recorded as unobserved and owed. | OPEN-FINDINGS **`24COST-P2`** (MED), prover pass 44. **The class is the finding.** `24COST-P1` was gated, built and accepted at one call site, and the round's own law — *a fix landed at one call site is a hypothesis about a class, and the class is enumerable by grep* — was written down in the same commit that shipped the partial fix. This unit is that law given a receptacle: the lever is the round's own, fired at every sibling a gate can reach. |
