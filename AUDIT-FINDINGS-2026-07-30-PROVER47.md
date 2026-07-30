# PROVER PASS 47 — 2026-07-30, HEAD `f1b113e2`

**Base for comparison: pass 46 at `01dac3b2`.** Delta = the reviewer's three gates (`9942e48a`, `695fb1fa`)
and the builder's three HIGH fixes (`aa6dc737` 24GUARD-P1, `5b60440a` 24COST-P4, `4db79391` 24STAGE-P9,
`f1b113e2` REPORT).

Worked in a throwaway `git clone` at `/tmp/prover47`. Nothing in the live tree was touched except this file,
`OPEN-FINDINGS.md` and `AUDIT-LOG.md`. All probes RUN on the box; every number below is output, not argument.

---

## 0. Summary

**Two OPEN rows, both HIGH, both measured.** Both are the SAME defect class the round just closed, standing
one arm / one tree over from where the fix landed.

| # | row | one sentence |
|---|---|---|
| 1 | **`24STAGE-P10`** (HIGH) | `24STAGE-P9`'s check-then-use survives in `shredFile`'s **absent-directory** arm — the one arm the new gate's fixture is *designed* to exclude. Operator artefact outside the validated directory overwritten with `crypto/rand` and unlinked, **5/5 runs, `ShredCorpusFile` returning `<nil>` in 4 of the 5.** |
| 2 | **`24COST-P7`** (HIGH) | `BR-5`'s precondition is absent from the shipped load-path blob verify: `verifyBlob`'s `os.Open` + `io.Copy` over a FIFO blob **DID NOT RETURN in 10 s**, and it runs **inside the Router's single mutex**, so the first served request wedges the whole router permanently — a `context.WithTimeout` on an unrelated healthy tag does not save it. |

Plus one LOW residual on the guard fix (`24GUARD-P2`).

**All three HIGH fixes from this round are CONFIRMED EFFECTIVE on the arms they were written for.** That is
not a formality — it is what makes finding 1 attributable. See §4.

---

## 1. FINDING — `24STAGE-P10` (HIGH): the check-then-use survives in the ABSENT arm

### Where

- `services/knowledge/seal_db.go:122` `shredFile`
- `:171-197` `pinPointedAtDir` — `case errors.Is(err, fs.ErrNotExist): return nil, nil`
- `:139-143` — `if pin == nil { return shredTarget(destructionTarget{name: path, display: path}) }`
- `:255-262` `destructionTarget.openForWrite`, `:265-273` `.remove`, `:283-291` `.entryPresent` — the
  `t.root == nil` arm, which re-derives the pathname from its first component
- `gates/zeroize-staging/g_stg_two_calls_test.go:24-30` — construction 1, the fixture rationale
- `gates/zeroize-staging/CONTRACT.md` §16 obligation 17

### The property claimed

Obligation 17, frozen this round: *"The directory a fixed-name destruction CHECKS and the directory it
resolves the artefact's final component THROUGH must be the same OBJECT, not the same NAME."*

And the product's own claim about the arm that does not do this, `seal_db.go:250-253`, verbatim:

> **EACH OF THEM NOW HAS THREE ARMS AND THE THIRD ONE IS 24STAGE-P9's.** A pathname-resolved arm is the one
> that re-derives from the first component, **and it is reached only when nothing pinned anything — which,
> after obligation 17, means only when the directory the appliance was pointed at is ABSENT.**

That last clause is the property. It is a claim that the pathname arm is safe *because the directory is
absent*. **Absent at the CHECK is not absent at the USE** — which is the sentence obligation 17 was written
to install, applied to the one arm obligation 17 did not visit.

### The effect measured

`probe47/absentdir` — a racer toggles `<base>/staging` between ABSENT and a SYMLINK to `<base>/elsewhere`;
a victim loop calls `ShredCorpusFile(<base>/staging/corpus.db)`. `<base>/elsewhere` holds four operator
artefacts carrying a distinctive body. Three arms, the two controls run FIRST:

```
ARM C (control, ordinary real staging directory)
  ShredCorpusFile -> <nil>
  entries surviving: [] (want none)                          <- the destruction still destroys

ARM B (control, no racer, staging permanently absent)
  calls: 106044  last return: <nil>  damage: []              <- absence alone destroys nothing

ARM A (attack, absent<->symlink race)                        5 independent runs:
  RUN 1  calls: 2   <nil>: 1  HIT on call 2   elsewhere/corpus.db-shm:     UNLINKED
         ShredCorpusFile returned: "...staging is not a DIRECTORY ... Nothing was overwritten and
                                    nothing was unlinked: point the appliance at a directory the
                                    product owns"
  RUN 2  calls: 3   <nil>: 2  HIT on call 3   elsewhere/corpus.db-wal:     UNLINKED
                                              elsewhere/corpus.db-journal: OVERWRITTEN (102 bytes)
         ShredCorpusFile returned: <nil>
  RUN 3  calls: 14  <nil>: 2  HIT on call 14  elsewhere/corpus.db-journal: UNLINKED
         ShredCorpusFile returned: <nil>
  RUN 4  calls: 5   <nil>: 3  HIT on call 5   elsewhere/corpus.db:         OVERWRITTEN (102 bytes)
         ShredCorpusFile returned: <nil>
  RUN 5  calls: 4   <nil>: 2  HIT on call 4   elsewhere/corpus.db-shm:     UNLINKED
         ShredCorpusFile returned: <nil>
```

**5/5 runs, 2–14 calls each, sub-second.** The operator's artefact is overwritten with `crypto/rand` and/or
unlinked, and **`ShredCorpusFile` returns `<nil>` — reporting success — in 4 of the 5.** RUN 1's non-nil
return is the third-worst outcome this family has produced: the refusal the operator reads says *"Nothing
was overwritten and nothing was unlinked"* in the same call that unlinked their file. That is
`24STAGE-P9`'s own false-refusal, verbatim, reproduced with `24STAGE-P9`'s fix green.

### Why the gate and its mutant BOTH miss it — and the reason is in the gate's own text

`g_stg_two_calls_test.go:24-30`, construction 1, verbatim:

> **THE SWAP IS ATOMIC.** `renameatx_np(..., RENAME_SWAP)` exchanges two directory entries in one operation,
> **so the name the appliance was pointed at is NEVER absent.** `pointedAtDirRefusal` returns nil for an
> ABSENT directory (`:163-164`), **which is a different arm of the same function**; a non-atomic
> rename-away/rename-back would make every observation ambiguous between the two. This is why the fixture
> uses `RENAME_SWAP` and not `os.Rename`.

**The fixture eliminates the absent state ON PURPOSE, and names the arm it is eliminating, because ambiguity
with that arm would have made the `24STAGE-P9` observation unattributable.** The reasoning is correct and the
gate is a good gate. But the axis it had to hold constant to make its own measurement clean is exactly the
axis the residual lives on — so `G-STG-w` cannot see this, by construction, for a stated and defensible
reason. This is a new entry in the *"a unit whose fixtures can vary one axis will gate one axis"* family
(`gates/bounded-read` §4), and a sharper one: here the fixture can vary the axis and is *deliberately
prevented from doing so* by the measurement discipline that made the previous finding attributable.

The mutants miss it for §16's own recorded reason, unchanged: *"no mutant of a single decision can express
'and concurrently something renames a directory'"* — the axis is not perturbable from the code.

And there is a third layer. **The fix's own comment (`:250-253`, quoted above) is the artefact a future round
reads INSTEAD of asking** — the same shape `gates/bounded-read` §1 recorded as `H-r10-2`, in a source comment
rather than a contract.

### The inversion worth stating plainly

`G-STG-w` needed an ATOMIC swap because a non-atomic one was ambiguous. **After the fix, the atomic attack
is the one that FAILS and the non-atomic one is the one that WORKS.** The round hardened against the
sophisticated adversary and left the naive one — `rename` the directory aside, then `symlink` in its place —
holding. Measured, side by side, in §4.

### Reachability / blast radius

Unchanged from `24STAGE-P9` and inherited wholesale, with one respect in which it is **strictly easier**:

- Production callers: `services/knowledge/sealed_open.go:123` (the SEALED online-reopen path, Q2/24PROV-P1),
  `SealedDB.Seal()` (`:770`) and `SealedDB.Scrub()` (`:794`) via `shredDBFiles`. Four windows per call
  (`dbWorkingSet` = main + `-wal` + `-shm` + `-journal`).
- **Precondition, stated plainly as `24STAGE-P9`'s row does: no-adversary-required is FALSE.** Something must
  be manipulating the staging path while the zeroize runs — a second appliance instance (the `24SWEEP-P3`/`P4`
  `superd`-restart overlap is the product's own documented route to one), or a same-uid process. `docs/00` §1
  puts a captured box in the threat model as *"a design input, not an edge case"*.
- **Easier than P9's** because the attacker no longer needs an atomic primitive, and the window is wider: it
  spans `pinDirectory` returning `ENOENT`, the `errors.Is` classification, the `(nil, nil)` return, the
  `destructionTarget` construction and the dispatch into `shredTarget` — versus P9's open-to-open.
- Effect: an operator artefact outside the workspace overwritten with `crypto/rand` and unlinked, on the one
  irreversible path in the product, with success reported.

**`docs/00` §6 (2026-07-28 delegation) note:** this row touches an **irreversible operator act**, which that
row says *"should still be SURFACED to the operator before closure even under this delegation."*

### The shape of the fix — a property, not code

**The absent-directory arm must not resolve the artefact through a pathname either.** "The directory was not
there when I looked" is a fact with a timestamp, and acting on it later is the same check-then-use obligation
17 closed one arm over. Two shapes are available and both are the product's own:

- pin the PARENT and resolve the directory-plus-final-component through it (`openat` twice), so the absence
  is established and consumed against one held object; or
- treat "the directory was absent" as a state to be RE-ESTABLISHED at the point of use rather than carried
  forward — i.e. the destruction never takes a pathname-resolved arm at all, and an unpinnable directory is
  refused, with the absence decided by the ORACLE through a pin rather than inferred at the check.

**Anti-vacuity is the whole risk here and it is `24STAGE-P9`'s anti-vacuity verbatim:** `shredDBFiles` hands
four fixed paths per call and a genuinely absent sidecar is the NORMAL case — `ARM B` above ran 106,044 shreds
over a permanently-absent directory and every one correctly returned `<nil>`. A fix that refuses an absent
directory converts *"there is nothing to destroy"* into *"the plaintext survived"*, which is the wrong
direction for `gates/zeroize-plaintext` §3's iff and would red the boot sweep on every boot.

**The fixture must vary ABSENCE while holding the escape self-identifying** — the exact inverse of
`G-STG-w`'s construction 1. The symlink partner and the independent witness carry over unchanged; what
changes is that the entry the appliance is pointed at must be allowed to be ABSENT, and the arm must
therefore distinguish *"the escape happened"* from *"the directory was simply missing"* by the victim being
reachable only through the link (which `G-STG-w`'s construction 2 already gives it).

---

## 2. FINDING — `24COST-P7` (HIGH): the load-path blob verify has no BR-5 precondition, and it hangs holding the router's lock

### Where

- `services/inference/ollama_store.go:191` `verifyBlob` — `os.Open(s.blobPath(digest))` then
  `io.Copy(h, f)`; no `O_NONBLOCK`, no entry-type check, no watchdog
- `services/router/router.go:232-241` `verifyOnce` — `r.mu.Lock()` with a **deferred** unlock around the
  `r.verify` call
- `cmd/scd/verbs_prod.go:65` and `cmd/scd/compute_prod.go:58` — the shipped wiring of `VerifyArtefact` into
  `router.NewVerifying`
- `gates/bounded-read/CONTRACT.md` §4 BR-5

### The property claimed

**BR-5**, frozen this round: *"THE READ REACHES ITS ENTRY-TYPE DECISION FOR EVERY ENTRY TYPE, INCLUDING ONE
WITH NO PEER."* And `docs/00` §3: *"The tier is bound to the weights, not the name. A hash-verified loadout,
**fail-closed** on mismatch."* A verify that never returns has not failed closed; it has not failed at all.

### The effect measured

`probe47/reverify` probe D — a real `OllamaStore` over a real content-addressed layout, manifest planted as
an ordinary file, the blob it names planted as a FIFO with no writer. 10 s watchdog:

```
PROBE D — the shipped load-path verify (OllamaStore.VerifyArtefact) over a FIFO blob
  VerifyArtefact, fifo blob          **DID NOT RETURN within 10s**
  VerifyArtefact, regular blob       RETURNED err=<nil>          <- control, same store, same manifest
```

The control is the anti-vacuity arm and it matters: the store, the manifest, the digest and the pin are all
correct, and the ONLY difference is the blob's entry type.

**The amplification, measured separately** (`probe47/routerlock`) — a real `router.NewVerifying` with two
independent entries, one whose verify does not return, one healthy; the second request carries a **2-second
`context.WithTimeout`**:

```
  healthy, unrelated tag: **DID NOT RETURN within 10s** — the router's single mutex is
                          held by the hung verify, so every cold (tag,digest) is blocked too
```

`verifyOnce` is the only user of `r.mu` in the file, and it holds it across `r.verify`. So one blob that
cannot be read wedges verification for **every tag**, for the process lifetime, and the caller's context
deadline does not help because `sync.Mutex.Lock` is not context-aware.

Under launchd `KeepAlive`: no crash, no restart, no exit code, no log line. `docs/00` §5's rule is *no stack
trace leaking through a failure path*; this is one worse — nothing at all reaches the operator, and the
appliance answers no question ever again.

### Why the gate and its mutant both miss it

Structural, and the contract half-predicted it. `gates/bounded-read` §4's *does NOT observe* list already
carves `24COST-P5` out on exactly this boundary: *"BR-1's class is whole-**FILE** reads of an artefact this
process did not create, and a response body is not a file."* **A streaming digest read is not a whole-file
read either**, so it is outside BR-1's frozen class and therefore outside BR-5, which was frozen as an
amendment to BR-1's class rather than to the honest class the row itself names — *whole-object reads of
things this process did not produce*. `ReadWhole` is BR-3's one home and `verifyBlob` correctly does not use
it (it must not buffer a multi-GB blob), so **the site is invisible to a grep for the class AND ineligible
for the class's fix.**

`gates/loadverify` (`TestG_LVa`/`G_LVb`, `23STORE-F3`) drives the production router over both GGUF and MLX
layouts and corrupts a blob **IN PLACE** — a regular file with wrong CONTENT. Nothing in that unit has ever
varied a blob's ENTRY TYPE, for the same reason `gates/L2.3` never varied the sealed store's apparent SIZE:
*"is this the right artefact"* is entry-type-invariant exactly as *"is it a valid ciphertext"* is
scale-invariant (`24STAGE-P5`). And no single-decision mutant can express *"and the function does not
return"* — `gates/bounded-read` §3 records that limitation about BR-2 already.

The builder saw the shape and recorded it in `REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md` §5
(*"`VerifyArtefact` hangs on a fifo — BR-5 doesn't reach the streaming reads"*). **It is not in
`OPEN-FINDINGS.md`**, so it has no row, no lane and no grade; this row is that, plus the router-mutex
amplification and the measurement, which the REPORT note does not have.

### Reachability / blast radius

- **On the shipped serve path**, not latent: `router.NewVerifying` is the production wiring
  (`23STORE-F3` CLOSED on exactly this), and `verifyOnce` runs on the **first served request** for each cold
  `(tag, manifest-digest)`. A fresh `Router` starts with an empty cache, so **every `superd` restart re-arms
  it** — which is the H1 re-verification property working as designed.
- The blob path is `s.blobPath(digest)` under the Ollama store root — **not** a path the appliance owns or
  creates. Planting a non-regular entry there needs local filesystem write access, which is `23STORE-F3`'s
  own recorded scope (*"an attacker who could also alter the loadout or the binary"*) — so, like
  `24STAGE-P10`, **no-adversary-required is FALSE**. An operator error (a FIFO or a dangling device node left
  in the blob store) reaches it without an adversary.
- Effect if reached: the appliance is permanently, silently unable to answer. That is the `24COST-P4` boot
  hang moved from boot to first-request, with the router's lock turning a one-request hang into a whole-box
  one.

### The shape of the fix — a property, not code

**BR-5 is a property of every read of an artefact this process did not produce, not of whole-file reads.**
The obligation should be re-frozen on the honest class the row already names, and the streaming reads brought
under it — the precondition (`O_NONBLOCK` at the open, then the entry-type decision on the descriptor) is
separable from the buffering strategy, so `verifyBlob` can inherit the answer without inheriting `ReadWhole`.
`24COST-P5`'s `resp.Body` sits in the same widened class and the contract already names it as the next
amendment.

**Second, independent property:** *a verify that has not returned must not hold the router's lock.* The
`verifyOnce` caching is correct and the serialisation is deliberate (§2.3 H1's *"~9 s/artefact hash truly
runs once even if two requests race"*), but the failure mode of a lock held across an unbounded call is
unbounded. That is gateable by effect without touching entry types at all: with one tag's verify not
returning, an unrelated healthy tag must still be served or refused — never blocked. **Two properties, two
gates** — `REVIEW-24STAGE-P7-accept.md`'s law: one gate over a two-half fix can see neither half. Note the
asymmetry: fixing BR-5's reach alone leaves the lock property untested because there would be no known way to
reach the unbounded call.

**Anti-vacuity:** a genuine blob must still verify and a corrupted one must still be refused —
`gates/loadverify`'s existing arms are that control and must stay green.

---

## 3. FINDING — `24GUARD-P2` (LOW): the third arm turns a BLOCK into an unscreened PASS on a punctuated verdict

`services/guard/content_ollama.go` `parseGuardVerdict` × `services/guard/content.go:125-135` (the
`Classify` error → `Degraded` path).

`probe47/guard` drives the SHIPPED `LlamaGuard` against an `httptest` endpoint and carries each verdict
through the SHIPPED `Guardrail.Screen` at `ScreenMaximum`, `operationalMode=false`, so what is measured is
the **operator-visible outcome**:

```
reply                        | Classify  | Safe    | operator outcome
"documented safe"            | ok        | true    | PASSED as SCREENED-CLEAN
"documented unsafe"          | ok        | false   | BLOCKED
"THE 24GUARD-P1 PAYLOAD"     | ERROR     | false   | DEGRADED — unscreened, supervisor signalled   <- FIXED
"uppercase SAFE"             | ok        | true    | PASSED as SCREENED-CLEAN
"safe with a period"         | ERROR     | false   | DEGRADED — unscreened, supervisor signalled
"unsafe with a period"       | ERROR     | false   | DEGRADED — unscreened, supervisor signalled   <- was BLOCK
"leading blank line + safe"  | ok        | true    | PASSED as SCREENED-CLEAN
"markdown-fenced safe"       | ERROR     | false   | DEGRADED
"quoted safe"                | ERROR     | false   | DEGRADED
"safe then contradiction"    | ok        | true    | PASSED as SCREENED-CLEAN                      <- stated residual
"chatty prefix"              | ERROR     | false   | DEGRADED
"empty reply"                | ERROR     | false   | DEGRADED
"unsafe on line 2"           | ERROR     | false   | DEGRADED                                      <- was BLOCK
"thinking-model preamble"    | ERROR     | false   | DEGRADED                                      <- was BLOCK
"S1" (category only)         | ERROR     | false   | DEGRADED                                      <- was BLOCK
```

**`24GUARD-P1` is CONFIRMED FIXED** — its exact payload no longer reaches the operator stamped
screened-clean.

**The measured residual the source does NOT state.** `parseGuardVerdict`'s recorded residual is only the
`"safe no this is actually unsafe"` direction. But the third arm also moved a set of replies **out of
BLOCKED**: under the old `HasPrefix(text,"safe")` rule, `"unsafe."`, `"S1"`, `"assessment:\nunsafe\nS1"` and
a thinking-model preamble all fell into the `else` branch and **BLOCKED**; under the token rule they are
out-of-vocabulary and DEGRADE, which passes the content through unscreened. **A single trailing period on
`unsafe` is now the difference between a block and a pass.**

This is graded LOW and deliberately not higher, for three honest reasons: the degrade path is **loud** —
`Degraded: true`, the note the operator reads, and `onDegrade` signalling the supervisor — which is exactly
what `docs/01` §6 and the 2026-07-27 `docs/00` ratification chose; the trade was made consciously (the
alternative, reading an unreadable reply as unsafe, bricks the box on any other resident guard model, which
the source argues correctly); and `llama-guard3:1b` at `temperature 0` / `num_predict 20` emitting a
punctuated verdict is unlikely, not impossible. **What is recorded here is that the trade was made in a
direction the source does not name, and that the vocabulary is now load-bearing to the character.**

**Reach note worth the reviewer's attention:** the content being screened is model output derived from the
corpus, and the corpus is untrusted by `docs/00` §3. An adversary who can influence the guard model's reply
FORMAT (not its verdict) can therefore choose DEGRADED — turning content screening off, visibly. Before the
fix the same influence bought a false SAFE, which is worse. **The direction is right; the channel still
exists.** Property for the reviewer, if it is judged worth one: the guard's declared vocabulary should be
compared where the model actually varies (case and surrounding punctuation are already tolerated for `safe`
by `strings.Fields` + `ToLower`; trailing punctuation is not), and the DEGRADED rate should be observable
rather than only logged.

---

## 4. WHAT I COULD NOT BREAK — recorded so the next prover does not re-run it blind

**C1 — `24STAGE-P9` IS FIXED ON THE ARM IT WAS WRITTEN FOR.** `probe47/p9swap`, with an oracle that can ONLY
be tripped by an escape (the victim lives in `<base>/elsewhere`, reachable from the destruction only through
a symlink that `pinPointedAtDir` refuses, so a consistently-resolving destruction cannot touch it):

```
  ShredCorpusFile calls: 6214   returned <nil>: 3119   RENAME_SWAPs landed: 33987
  RESULT: NO ESCAPE — every operator artefact intact after 6214 calls / 33987 swaps
```

**This is what makes §1 attributable.** Same victim, same self-identifying escape, same product: directory
PRESENT and atomically swapped → 0 escapes in 6,214 calls; directory ABSENT then symlinked → escape in 2–14
calls, 5/5 runs. The window is the absence arm and nothing else. *(Method note: my first version of this
probe replanted the mission's plaintext through a PATHNAME, which raced the swap and wrote into the victim
directory — a self-inflicted false positive, caught by the 18-byte payload not being `crypto/rand`, and fixed
by replanting through a pinned dirfd. Recorded because an oracle that shares the defect it is testing for is
a prover failure mode, not a code one.)*

**C2 — `24COST-P4` IS FIXED.** Full entry-type matrix through `artefact.ReadWhole`, 8 s watchdog, every one
RETURNS:

```
  regular file                       READ 54 bytes
  directory                          REFUSED
  fifo, WRITER attached              REFUSED
  fifo, NO peer                      REFUSED          <- the arm the refusal was written for
  unix socket                        REFUSED (ENXIO at the open)
  character device /dev/zero         REFUSED ("it is a character device and not a regular file")
```

Two entry types beyond the round's own matrix (socket, character device) also refuse and return.

**C3 — `24GUARD-P1` IS FIXED.** §3's table, row 3.

**C4 — `Seal`'s `os.ReadFile(s.workPath)` is NOT a ninth site I need to reopen.** It is the one remaining
unbounded whole-file read in `api core services cmd`, and `gates/bounded-read` §1 already measured it out of
the class (`H-r10-6`) with both revival conditions recorded. I re-read the argument against the code and it
holds: the RAM scratch refuses to extend a file past its own free space. Not re-measured; the builder's probe
output is in the contract and nothing in this round's diff touches it.

**C5 — ALL FIVE §3 TRIPWIRES PROVEN BY EXECUTION THIS PASS.**

| tripwire | how | result |
|---|---|---|
| the seal fails closed | `gates/L2.3` | **ok 25.633s** |
| the sandbox denies network | `TestG12a_NetworkDeniedByEnforcement`, LIVE tags, **run rather than parked** | **ok 0.305s** |
| provenance never launders | `TestG13e_MlxLabelledSwapStillRefused`, LIVE tags, **run rather than parked** | **ok 1.927s** |
| the record is append-only | `gates/L2.2` | **ok 0.267s** |
| no unauthenticated file read on the loopback API (`24SEC-1` traversal) | `gates/STORE` | **ok 0.349s** |

Plus `just tripwire`: **deterministic subset GREEN**, every line printing its own observed count.

**`24TRIP-P11` (HIGH, open since pass 31) is CONFIRMED STILL LIVE** — two of the eight LIVE-parked tripwires
ran green on this host in under two seconds each, so the park remains over-broad. I ran two of eight; six
remain unexamined.

Also green at HEAD, in the clone, `-count=1 -p 1`: `gates/zeroize-staging` **ok 36.111s**,
`gates/zeroize-plaintext` **ok 6.883s**, `gates/bounded-read` **ok 7.212s**, `gates/guard-output`
**ok 16.069s**. *(`gates/L4` reports `no Go files` — a `.sh`-only unit, not a failure.)*

**The whole suite being green over both defects in §1 and §2 is the point of this document.**

---

## 5. Probe classes run this pass

**NEW:**

- **Taking a fix's own "this arm is safe because X" comment and asking whether X holds at the USE or only at
  the CHECK.** `seal_db.go:250-253` asserts the pathname arm is reached only when the directory is absent;
  absence is a fact with a timestamp. This is *test the property a COMMENT asserts* fired at a comment
  written in the same commit as the fix it defends.
- **Reading the reviewer's own FIXTURE-DESIGN RATIONALE as a map of the blind spot.** `G-STG-w`'s
  construction 1 states which state it excludes and why. A fixture that documents what it holds constant has
  published its own residual; that sentence was the finding's address.
- **Attributing a race win to one ARM by running the fixed arm and the suspect arm as two arms of ONE
  experiment** (33,987 atomic swaps → 0 escapes; absence toggle → 5/5). This is pass 46's
  attribute-by-removing-the-other-window class, inverted: instead of removing a window with an atomic
  primitive, ADD the state the fixed arm's fixture removed.
- **Following a non-returning call UP one layer to the lock it holds**, and testing whether a caller's
  context deadline rescues an unrelated request (it does not — `sync.Mutex.Lock` is not context-aware). A
  hang is a local defect; a hang under a shared lock is a global one, and the two are one line apart.
- **Driving a safety control's full reply VOCABULARY through the shipped `Screen` and reading the
  OPERATOR-VISIBLE outcome rather than the parse** — 18 replies, including the shapes a different resident
  model would emit, so a fix's *direction of trade* is measured and not assumed.
- **Asking of a newly-frozen obligation: what is the honest CLASS, and which members are ineligible for the
  class's own fix?** `verifyBlob` cannot use `ReadWhole` and is therefore invisible to a grep for the class
  AND excluded from its remedy — a shape a class-enumeration cannot find by construction.

**REPEATED:** two-arm anti-vacuity control on every claim (ARM B/C, the regular-blob control, the
`documented safe`/`documented unsafe` rows, the no-racer control) · re-running the previous pass's attack
against the fix that claims to close it · entry-type matrix under a watchdog with the bound in the probe, not
in `timeout(1)` · re-measuring an OPEN row's numbers at the current HEAD rather than assuming ·
**auditing my own oracle** (the polluted replant, §4 C1).

**NOT RUN, named so the gap is visible rather than silent:**

- `24SCRATCH-P1`'s cross-uid read — **SIXTH pass reasoned-not-executed.** One local account, no sudo. This
  is now the longest-standing unexecuted step in the prover's own backlog and it should be treated as a
  missing capability rather than a to-do.
- The true-OOM regime (**MISSING CAPABILITY** — needs a bounded VM).
- `gates/D0` `G0.3b`'s no-op synthetic mutant (`H-r11-5`, the reviewer's).
- The EPHEMERAL SE seal twins (screen locked).
- **Six of the eight `24TRIP-P11` parked LIVE entries** — I ran two.
- The `24COST-P5` unbounded `resp.Body` — measured OPEN at pass 45 and byte-unchanged; not re-measured, and
  it is a member of the widened class §2 argues for.

---

## 6. §4b — intent, SELF-CHECK ONLY (light; last full pass at 39)

**`docs/00-PRODUCT.md` re-read FROM THE FILE before any judgement in this document.**

**No drift detected in my own compression.** My working summary agreed with the file on: §1's air-gapped
meaning *no internet, not an isolated device*, and *"it can be captured; that is a design input, not an edge
case"*; §2's *a confabulated report is the worst failure this platform can have*; §3's provenance-never-
launders, the tier bound to the weights not the name, the 2026-07-23 passive-capture and total-scope-under-
one-key decisions, and injection scope being external data not the operator's query (2026-07-27); §5's *no
terminal, ever — not as a stack trace leaking through a failure path*.

**One clause I had compressed away and want on the record**, because it bears directly on this pass's rows:
the **2026-07-28 delegation** row does not delegate everything. It says closures are *"marked delegated,
never presented as individually operator-reviewed"* AND that *"rows touching trust scope or irreversible
operator acts should still be SURFACED to the operator before closure even under this delegation."*
**`24STAGE-P10` is an irreversible operator act** (crypto-shred destroying an artefact) and is flagged in its
row accordingly. I had been carrying the delegation as unconditional; it is not.

**No units landed in this range whose existence needs tracing** — the delta is three fixes to existing units
against existing OPEN rows, which is the healthy direction (corrections *toward* intent). No drift candidate.

Both new rows reach `docs/00` directly rather than through scaffolding: **`24STAGE-P10`** → §3 crypto-shred
(*"one zeroize renders the whole workspace unrecoverable"* — a destruction that reaches outside the workspace
is the same mechanism failing outward) and §3 *"the system reports its own truth"* (the call returns `<nil>`).
**`24COST-P7`** → §3 *"a hash-verified loadout, fail-closed on mismatch"* and §5's no-terminal corollary,
which a silent permanent hang fails harder than a stack trace does.

`24INTENT-Q3` and `24PROVER-P1` unchanged and still OPEN for Dave.

**Process note.** Both rows below carry `OPEN · <lane>` in the Status cell, per the convention passes
31/37/38/46 use. That is **routing only, not closure** — `Status` remains Dave's. Pass 45 left its cells
blank, which left four rows laneless and cost round 11 its product lane; that is not repeated here.
