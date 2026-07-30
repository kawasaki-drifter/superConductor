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
| 8 | `cmd/superd/main.go:303/429` | | **no** — `package main` |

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

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-07-30 | Unit created. BR-1…BR-4 frozen over the eight-site class; `G-BR-a`/`G-BR-b`/`G-BR-c`/`G-BR-d` authored; no signature frozen, with the argument recorded; sites 5–8 recorded as unobserved and owed. | OPEN-FINDINGS **`24COST-P2`** (MED), prover pass 44. **The class is the finding.** `24COST-P1` was gated, built and accepted at one call site, and the round's own law — *a fix landed at one call site is a hypothesis about a class, and the class is enumerable by grep* — was written down in the same commit that shipped the partial fix. This unit is that law given a receptacle: the lever is the round's own, fired at every sibling a gate can reach. |
