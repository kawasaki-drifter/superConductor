# PROVER PASS 59 — out-of-loop falsification at `04c33534`

*Disposable clone `/tmp/pv59`, `git clone` of the live tree, checked out at the committed HEAD `04c33534`.
Every figure below was RUN on this box, not reasoned to. Probes deleted; the live tree carries only this file
and two appended `OPEN-FINDINGS.md` rows.*

**Units accepted since my last recorded pass (`980c75c9`, pass 58):** `24SEC-2` accepted 13/13 with
`G-STOREk`/`G-STOREl`/`G-STOREm`; `24SEC-3` built with `G-STOREn` green. Two rounds of production Go — the
first since `111fcac7` (2026-07-30) — which is also what makes the §4b intent pass, deferred by `24PLAN-P2`
on exactly that condition, due this pass. It is §5 below.

---

## 0. Summary

| | |
|---|---|
| **NEW ROWS** | **`24SEC-5`** (MED) — the MANIFEST path is still resolved credulously; **`24SEC-6`** (MED) — the ANCESTOR axis, `H-24SEC-3-2` measured |
| **CLEARED** | C1 relative-symlink blob · C2 `G-STOREn` guard SYMMETRY (both halves independently observed) · C3 `H-24SEC-3-6`'s `!unix` claim (cross-compiled) · C4 the `24SEC-3` fix itself against my own pass-58 exploit |
| **§4b** | **my own compression HAS drifted, and I am recording that first** (§5.1). `24PLAN-P1` re-measured and three days older; no new drift row filed |
| **TRIPWIRES** | 1 ✔ (deterministic arms; LIVE twins skipped) · 2 unreachable-by-prover (`livegate`, standing) · 3 ✔ · 4 ✔ · **5 ✔ as worded, but STILL NARROWER THAN IT READS — two further routes measured this pass**. Exam run **3×**: **52 ok / 1 FAIL, A03 = 14**, 5 skips all identified |

**The shape of both new rows is one sentence, and it is the project's own law:** *a fix at one site is a
hypothesis about a CLASS.* `24SEC-3` installed the rule *resolve the OBJECT, not the NAME* and applied it to
the blob path. `services/inference/ollama_store.go` derives **exactly two** filesystem paths (its own comment
at `:371` says so: *"This is the single tag→filesystem-path derivation"*, beside `blobPath` at `:119`). One of
the two learned the rule. The other, in the same file, reached by the same four public methods, still
resolves the name. And **both** of them are judged against a LEXICAL root that one symlink at an intermediate
component relocates.

---

## 1. `24SEC-5` — the manifest path never got the fix its own criterion selects

### Where

`services/inference/ollama_store.go:226` (`manifestPath`) × `:235` (`artefact.ReadWhole`) ×
`core/artefact/read.go:105` (`OpenRegular` — **follows**) × `:111-117` (the size-disclosing refusal) ×
`core/artefact/open.go:76-78` (`OpenRegularNoFollow`, the entry point that exists and is not used here).

### The property claimed

`OpenRegularNoFollow`'s own doc comment states the criterion for who it is for, and it is a criterion, not a
list:

> *"OpenRegularNoFollow is OpenRegular for an artefact whose NAME the appliance derived itself … An artefact
> the OPERATOR named — a loadout, a pubkey, a config on the boot path — is the opposite case."*

`manifestPath` derives `manifests/<registry>/<namespace>/<name>/<version>` **by the appliance**, defaulting
the registry to `registry.ollama.ai` and the namespace to `library` itself. The operator names a *tag*; the
appliance names the *file*. By the fix's own stated criterion this site is on the first side of the line, and
it is on the second side of the code.

### The effect measured

Real `OllamaStore`, shipped entry points, symlink planted at the derived manifest path, canary outside the
store root. **Four arms, all four measured:**

**(a) An EXACT-SIZE oracle over any path the box can stat, with NO precondition on the target's content.**

```
canary = 3,000,017 bytes, outside the root
Resolve("probe-a-oversize") ->
  inference: no Ollama manifest for "probe-a-oversize" (looked in …/manifests/…/probe-a-oversize/latest):
  …/probe-a-oversize/latest: it claims 3000017 bytes and this read is bounded at 1048576, so reading it
  is not something this box can be asked to carry out and it was NOT read.
```

The exact byte count of a file outside the store, in an operator-facing refusal. `ReadWhole`'s bound refusal
is *correct* — `24COST-P2`'s fix, doing exactly what it was built to do — and it reports the size it refused.
That is a virtue over a contained path and a disclosure over an uncontained one.

**(b) A first-byte oracle, and an existence oracle beside it.**

```
canary starts "OPERATOR-SECRET…" ->
  inference: Ollama manifest for "probe-a-notjson" is not JSON: invalid character 'O' looking for beginning of value
absent tag ->
  … no such file or directory
```

`json.Unmarshal`'s error names the first non-whitespace byte of the file. The two refusals are textually
distinguishable, so present-vs-absent is answerable for any path.

**(c) `Available` true, `Resolve` returning the OUTSIDE file's own sha256, `Open` returning its BYTES.** With
a canary that parses as a manifest (valid JSON naming ≥1 shape-valid digest — the blobs need not even exist
for `Open`, which does not check them):

```
Available("probe-a-json")             = true
Resolve(...).ManifestDigest           = sha256:6dcdb55910226011862dccbce98f2b32b2c328e91c6956795ca5fdb073d6b26a
true sha256 of the OUTSIDE file       = 6dcdb55910226011862dccbce98f2b32b2c328e91c6956795ca5fdb073d6b26a
Open(...)                             = 240 bytes, byte-identical to the OUTSIDE file
```

`Open` is the **production seam** — `cmd/scd/compute_prod.go:56` and `cmd/scd/verbs_prod.go:63` inject
`store.Open` into `router.NewVerifying` as the artefact-identity stream. **Stated precisely and not
overclaimed:** the router hashes those bytes and compares, so this arm is a read primitive at the API
boundary, not an operator-visible exfiltration; arms (a) and (b) are the operator-visible ones.

**(d) The load-time act certifies an artefact whose manifest was never under the root.**

```
VerifyArtefact("probe-a-json", <the OUTSIDE file's own hash>) = <nil>
```

This is `G-STOREn` arm 2, verbatim, one path element over: *"the LOAD-TIME act reported SUCCESS for an
artefact whose bytes were never under the store root."* The gate asserts it about the blob. Nothing asserts
it about the manifest — and the manifest is the **Merkle root** the whole §2.3 identity chain hangs from.

### Why the gate and its mutant both miss it

`G-STOREn`'s own header names the blind spot and then draws it one element too narrow: *"no fixture in
gates/STORE has ever varied the LINK KIND of a blob — every one writes a regular file."* **Censused
tree-wide this pass:** the files that plant a symlink at all are `gates/zeroize-staging` (7),
`gates/zeroize-plaintext`, `gates/provision-dek`, `gates/superd-resolve`, and — since this round —
`gates/STORE/gstoren_blob_link_resolution_test.go`. **No fixture anywhere in `gates/` varies the link kind of
an Ollama MANIFEST.** A mutant cannot red an arm no fixture builds, and `G-STOREn`'s mutant (owed) will be
written against `G-STOREn`'s fixture, which plants at the blob.

### Reachability / blast radius

**Same adversary class as `24SEC-3`, and graded the same way for the same reason.** It needs a symlink
planted inside the store — write access to `~/.ollama/models`. There is **no no-adversary arm**: a hostile
registry can put any string in a `digest` field (which is what made `24SEC-2` HIGH) but cannot make the
client create a symlink. **MED, not HIGH, on measured reach** — the same demotion I applied to my own
`24SEC-3`.

What is *stronger* than `24SEC-3` and belongs in the grading text rather than the grade: arm (a) has **no
precondition at all** on the target. `24SEC-3`'s blob-route oracle required the manifest to name the digest;
the manifest-route size oracle requires only that the file exist.

### The shape of the fix — a property, not code

> **The manifest is read from an OBJECT at the path the appliance derived, not from a NAME that spells one.**

The instrument already exists and is already the tree's own: `artefact.OpenRegularNoFollow`. `ReadWhole` is
the caller between them, and *that* is the design question this row hands the reviewer and does not resolve:
`ReadWhole` is BR-3's one home for the bound, has one flag-set today, and both of its other callers
(`services/knowledge/staged_read.go`, `LoadManifest` over the operator's `SC_LOADOUT`) are on the
**operator-named** side of the criterion, where `open_unix.go` argues at length that no-follow must **not**
be imposed. So it is a caller's opt-in exactly as at the open — and whether that arrives as a second
`ReadWhole` entry point or as an `OpenRegularNoFollow`+bound at this one site is the reviewer's call, not
mine.

**Gateable by effect, as an arm on `G-STOREn` or a sibling:** canary outside the root, symlink at the derived
**manifest** path, assert `Available==false`, `Resolve!=nil`, `VerifyArtefact!=nil`, and — the assertion arms
(a) and (b) need — **the refusal carries neither the canary's size nor a byte of its content**.
**Anti-vacuity, and it is load-bearing:** an ordinary regular-file manifest in the same store must still
resolve, be available, open and verify; and `SC_LOADOUT` pointing at a symlink must **still work**, because
that is the operator's own configuration and refusing it is `open_unix.go`'s stated brick-the-boot case.

---

## 2. `24SEC-6` — the ancestor axis. `H-24SEC-3-2`, measured

### Where

`services/inference/ollama_store.go:120` (`filepath.Join(s.root, "blobs")`, re-derived every call, pinned
never) × `:148-161` (`statBlob`'s `Lstat` — **final component**) × `:339` (`OpenRegularNoFollow` — `O_NOFOLLOW`
binds the **final component**) × `REPORT-24SEC-3-builder.md` `H-24SEC-3-2` × **`gates/zeroize-staging/g_stg_ancestor_test.go`
(`G-STG-v`) and `services/knowledge/staging_links_unix.go:57,84,115,138` — the same finding, already gated and
already fixed, one unit over.**

### Standing of this row, stated first so it is not read as a discovery claim

**The builder DECLARED this, honestly and in detail, as `H-24SEC-3-2`, and named `24STAGE-P9` as the
precedent for a declared residual becoming the next round's row.** This row does not dispute the declaration.
It adds three things the declaration does not have: **the measurement**, **the fact that `G-STOREn`'s own two
arms both invert on this route**, and **a green gate in this tree that dissolves the reason given for
declining it**. It is filed as a row for `24SEC-3`'s own census argument, unchanged: `OPEN-FINDINGS.md` says
it is the only audit artefact the reviewer reads, and `H-24SEC-3-2` appears in **0 rows** of it.

### The effect measured

**(a) Static — one `mv` and one `ln -s`, no symlink at any blob name, both new checks satisfied.**
`<root>/blobs` replaced by a symlink to a directory outside the root, holding **ordinary regular-file**
blobs:

```
Available("probe-b")     = true      (Lstat says: regular file)
VerifyArtefact("probe-b") = <nil>    (O_NOFOLLOW satisfied: the final component is not a link)
```

**(b) The content oracle survives, so `G-STOREn` arm 1's central assertion is false here too.** Manifest
naming a digest the out-of-root file does not hash to:

```
inference: artefact "probe-b-mismatch": named blob content mismatch:
  file hashes to sha256:d491352e4943853f743e764cee93555fa0f93aa7077895f07be2174aff505af4,
  manifest states sha256:abab…
```

This is exactly what pass 58 measured about `G-STOREk` — *a gate's own assertion can be true on the route it
tests and false on the route beside it* — now true of `G-STOREn`, the gate written to close that very
recursion, on the day it went green. I record it as the recursion and not as a reproach: it is the honest
consequence of a fix scoped to the final component, which the builder said in writing that it was.

**(c) The SWAP arm — the same store object, after it had already answered correctly.** Not an operator
misconfiguration; the adversary is the one `24SEC-3` already accepts.

```
pre-swap   Available=true  Verify=<nil>   (legitimate blob, inside the root)
   mv <root>/blobs <root>/blobs.real ; ln -s <outside> <root>/blobs
post-swap  Available=true  Verify=<nil>   (bytes read from <outside>, Lstat AND O_NOFOLLOW both satisfied)
post-swap mismatched refusal DISCLOSES sha256:3564c886975d8dd43760c6483fc42637a7ef9a302dc18480e7f52b1b9093a692
```

Nothing is pinned: `blobPath` re-derives `filepath.Join(s.root, "blobs")` on every call, so there is not even
a window to race — the relocation is simply obeyed from the next call onward.

### Why the gate and its mutant both miss it

`G-STOREn`'s fixture holds the ancestor constant and varies the final component; that is its whole
construction, and it is the correct construction for `24SEC-3`. This is the diagnostic
`gates/zeroize-staging` produced for itself at `24STAGE-P8` — *"nothing holds the final component constant
while varying an ANCESTOR"* — arriving in `gates/STORE`, which has no ancestor fixture at all.

### The reason for declining it does not survive the tree's own precedent

`H-24SEC-3-2` gives three reasons; (a) *no gate asks for it* is true and is what this row changes, and (c)
*I do not get to widen the row I was handed* is correct process. **(b) is the one that does not hold:**

> *"it would refuse an operator's legitimately symlinked `~/.ollama/models`, which is a behaviour change
> nothing authorised."*

`G-STG-v` — green, in this tree, gating `24STAGE-P8`'s fix — is built out of exactly that objection and
answers it with two arms:

> *"`/var` is a symlink to `private/var` on macOS, so EVERY `t.TempDir()` … already has a symlinked ancestor.
> A fix that refuses a symlink anywhere in the path bricks the appliance on its own operating system. What
> obligation 15 asks about is the directory the appliance was POINTED AT — everything above it is the
> operator's own configuration."*

Mapped onto the store: `<root>` is what the operator points at, so `~/.ollama/models` being a symlink stays
admissible and the feared behaviour change does not occur; `<root>/blobs` is **derived by the appliance**, and
a symlink *there* is the refusable case. The instrument is already written and already gated
(`pinDirectory` → held dirfd → `unix.Openat` / `unix.Fstatat(…, AT_SYMLINK_NOFOLLOW)`).

**One caveat I owe, because I did not measure it:** `pinnedDirOpenFlags` one unit over is
`O_RDONLY|O_NOFOLLOW|O_DIRECTORY`, which would refuse a symlinked `blobs` outright rather than resolve it
once. Whether the store wants that stricter form, or a follow-once-then-pin, is a real decision with a real
consequence for an operator who keeps blobs on a second disk — and it is the reviewer's, not mine. The claim
I am making is narrower than "use those flags": **the instrument exists, and the objection that no instrument
could avoid the behaviour change is answered by a gate already standing.**

### Reachability / blast radius

Same adversary class as `24SEC-3` and `24SEC-5` — write access inside the store. **MED.** Strictly *cheaper*
to execute than `24SEC-3` (no crafted digest, no symlink at a content-addressed name, no manifest control:
`mv` + `ln -s` relocates every blob at once) and it defeats both checks the round just installed rather than
evading one. It does not raise the grade because the reach ceiling is the same access. **Provenance is NOT
laundered on either of my two routes** — the bytes still hash to what the manifest states and the manifest
still hashes to the pin; the broken property is containment, and `docs/01` §3 tripwire 3 is intact.

### The shape of the fix — a property, not code

> **The blob directory is the one the appliance resolved when it was pointed at the store, not whatever
> `<root>/blobs` names at the moment of each call.**

**Gateable by effect, and `G-STG-v` is the template to copy rather than invent:** arm 1 — `<root>/blobs`
replaced by a symlink to an out-of-root directory holding ordinary regular-file blobs; assert
`Available==false`, `VerifyArtefact!=nil`, and the refusal carries no sha256 of anything out there. Arm 2,
**the anti-vacuity arm that stops the fix bricking the product on macOS** — an ordinary store under a
symlinked ANCESTOR (`/var` → `private/var`, i.e. every `t.TempDir()`) must still be available, resolve and
verify.

---

## 3. What I could NOT break — cleared, with the measurement

**C1 — the relative-symlink variant of `24SEC-3`.** `../../OUTSIDE/c.txt` planted at a well-formed blob
name: `Available=false`; `VerifyArtefact` → *"cannot be hashed: open …: too many levels of symbolic links"*.
Refused at the open, nothing read, no digest in the refusal. The `24SEC-3` fix holds against my own pass-58
exploit and against the relative form of it, which the gate does not plant.

**C2 — `G-STOREn`'s two guards are SYMMETRIC.** This is the question pass 58 turned into `24SEC-4`, asked
again here and answered the other way. Two arms, one mutation each, clone at the committed HEAD, tree
verified clean after both:

| mutation | `G-STOREn` | which assertions red |
|---|---|---|
| `Available` reverted to `os.Stat` (`O_NOFOLLOW` at the open KEPT) | **FAIL** | `:147`, `:171` — both `Available` arms |
| `verifyBlob` reverted to `OpenRegular` (`Lstat`+`IsRegular` KEPT) | **FAIL** | `:156`, `:174` — disclosure + the nil-verify |
| neither (baseline) | ok | — |

Each half is independently observed, on its own assertion lines, for its own reason. **This is not
`24SEC-4`'s shape** and the gate earns its name on both halves. **Recommendation for the mutant the reviewer
owes, offered because the measurement is already in hand: write TWO, one per half.** A single mutant
reverting both would red, and the RED would attribute to neither — `24MUT-P10`'s shape at a gate that does
not deserve it.

**C3 — `H-24SEC-3-6`'s `!unix` claim, which the builder flagged as unverified by them.**
`GOOS=windows GOARCH=amd64 go build ./core/artefact/ ./services/inference/` — **builds clean**;
`open_other.go` sets `noFollowOpenFlag = 0` and `Available`'s `os.Lstat` is portable, so the half that
survives is the presence half and the content oracle is the half that does not, exactly as the file says.
**The builder's statement is accurate.** It is a hole with a name.

**C4 — the `24SEC-3` fix against the exploit that produced it.** Re-run verbatim from pass 58: `Available`
false, refusal is the kernel's ELOOP at the open, the canary's sha256 does not appear, the canary is unread.
Closed.

**Not cleared, not filed, recorded so the next prover does not re-run it blind:** the **hard link** at a
well-formed blob path, with its source outside the store, gives `Available=true` and `VerifyArtefact=nil`.
That is `G-STOREn`'s header's explicitly ruled case — a hard link IS a directory entry in the blob directory
— and the CONTRACT already records it as deliberately ungated in both directions with the reason. I measured
it and I am not re-litigating it.

---

## 4. Tripwires (§3) — executed this pass, not inherited

Full deterministic exam in the clone at the committed HEAD, **three times**.

| run | conditions | result |
|---|---|---|
| 1 | box loaded (my greps / `git log` loops / cross-compile running concurrently) | 51 ok / **2** FAIL — A03, **plus `gates/zeroize-staging` `G-STG-w`** |
| 2 | quiescent | **52 ok / 1 FAIL, A03 = 14** — the builder's and reviewer's baseline exactly |
| 3 | `-v`, quiescent | 52 ok / 1 FAIL, **5 skips** (below) |

`OpenRegularNoFollow` is **not** among A03's 14 — it has a production caller, as the builder claimed.

**Run 1's extra failure is load-sensitivity, not a defect, and I am recording it rather than filing it.**
`G-STG-w` failed its own FIXTURE SELF-CHECK — *"no attempt of 150 was ADMITTED — every call refused at the
directory check and the destroying open was never reached … A run in which the destruction never ran cannot
certify how it resolves."* Re-run in isolation: **3/3 ok**. It fails **LOUD** rather than green when its race
does not get admitted, which is the correct design and worth saying plainly. The reason it earns a line: a
FAIL that clears on re-run trains the loop to re-run until green, and that habit would also clear a real
regression. Four observations, one failure, all under a condition I created.

**`-v` SKIP SWEEP — the standing `24MUT-P7` gotcha (`just gates` counts a SKIP as `ok`). FIVE skips, all
five identified, none masking a deterministic property.** A static grep is not sufficient here — there are
**80** `t.Skip`/`t.Skipf` sites in `gates/` — so this was run, not inferred.

| skipped | reason | benign? |
|---|---|---|
| `TestG_L23b_SESealRoundTrip` | *"SE unavailable (unsigned/unentitled/non-Apple-Silicon)"* | tripwire 1's LIVE twin — long-standing |
| `TestG_L23c_TamperFailsClosed` | same | same |
| `TestG_L23d_CryptoShred` | same | same |
| `TestL24IsLiveOnly` | livegate marker | by design |
| `TestComputeIsLiveOnly` | livegate marker | by design |

**The deterministic arms of tripwire 1 DID execute and pass in the same run** —
`TestG_L23e_ZeroizeCanaryScan` (*"canary written, zeroized, whole-volume scan (DB+WAL+all files) = ZERO
plaintext hits"*) and `TestG_L23f_RealStoreSealedNoPlaintext` against the REAL knowledge store on a mounted
volume. So the clone was **not** blind to the hdiutil-dependent gates this pass, which the standing gotcha
warns it can be.

**DISCREPANCY RECORDED, NOT ADJUDICATED:** pass 58 reported *"0 skips in either arm"* at `980c75c9`, and none
of these five files changed between that HEAD and this one. One of the two sweeps did not see what the other
did. I am not resolving it from here — flagged for the next pass, and the figure above is what I measured.

1. **The seal fails closed** — ✔ **deterministic arms executed and green** (`G-L23e`, `G-L23f`, above). LIVE
   twins SKIPPED, unreachable on this host (the SEP will not issue a key), standing.
2. **The sandbox denies network** — **PARTIAL / unreachable-by-prover.** The enforcement arm is `livegate`
   and has been unreachable for this loop's entire automated history. Repeated, not re-filed: it is
   `24PLAN-P1`'s substance and belongs there.
3. **Provenance never launders** — ✔ executed, **and probed directly on all three of this pass's routes**
   (manifest symlink, blobs-dir symlink, ancestor swap). On every one the bytes still hash to what the
   manifest states and the manifest still hashes to the pin. Containment broke; attestation did not.
4. **The record is append-only** — ✔ executed.
5. **No unauthenticated file read on the loopback API** — ✔ executed, **and this pass is the second
   consecutive one to narrow it.** `24SEC-3` closed the blob-name route; §1 and §2 measure the same primitive
   family surviving on the manifest path and on the ancestor. **Precisely stated, because the distinction
   matters and I do not want the row read as bigger than it is:** neither new route is reachable from the
   loopback API by an unauthenticated caller — both need a symlink planted inside the store — so tripwire 5
   *as worded* is intact. What is narrower than it reads is the containment property underneath it.

---

## 5. §4b — the intent pass, owed since `24PLAN-P2` and run here

*`docs/00-PRODUCT.md` re-read from the file, in full, before judging anything.*

### 5.1 Checking myself first, and this is the part worth most

**My compression HAS drifted, and in a direction that would bias every §4b judgement I make.** Pass 57
recorded *"my working summary of the intent and the file AGREE"*. Re-reading `docs/00` cold today, that is
half true and the missing half is the load-bearing one.

My working context is a 28-line index. **Roughly 25 of those lines are about the gate/mutant exam** —
mutant rot, anchors, `--verify-applies`, vacuity, coverage deltas, which instrument lies about what.
`docs/00` is about a box that **answers, reports and computes** for **operators who cannot build software**,
whose completion is *"an operator can provision, go dark, ask, report, compute, review the library, engage
op-access, recover, and zeroize — **touching nothing but the UI**"*. On the security and method half my
summary and the file agree closely. **On the product half — the three verbs, the UI, Docling, the UAT
sentence — my summary is very nearly empty.**

That asymmetry is not neutral. It is exactly the compression that would make me rate instrument-hardening as
obviously sound (it is adjacent to everything I hold) and never notice the completion set standing still (it
is adjacent to nothing I hold). **A prover in that state cannot detect drift toward the instrument, because
drift toward the instrument is drift toward its own context.** Recorded as the first finding of this pass,
per §4b's own rule, and it is the reason §5.3 is a re-measurement handed to Dave rather than a verdict.

### 5.2 The units accepted this pass — the chain traced, and it is SOUND

`24SEC-2`, `24SEC-3`, `G-STOREk`/`l`/`m`/`n`:

- *containment of an appliance-derived path in the model store* → `docs/01` §2.3 (the artefact is the
  manifest and every blob it names; verification is a load-time act) → **`docs/00` §3: *"The tier is bound to
  the weights, not the name. A hash-verified loadout, fail-closed on mismatch."*** Two links, bottoming out
  in a frozen doc.
- and the **disclosure** half reaches `docs/00` in **one** link, which is worth stating because it is the
  strongest justification in the round and nobody has written it down: **§5's hard rule — *"no terminal,
  ever. Not in the recovery UI, not in an error message, not as a stack trace leaking through a failure
  path."*** A refusal that fails closed and prints the sha256 of a file outside the store **is** a leak
  through a failure path. `G-STOREk`'s and `G-STOREn`'s central non-disclosure assertion is a `docs/00` §5
  sentence, directly.

**Not drift. Nothing loop-introduced in either chain.** These two rounds are product-security work on a
shipped unit, justified by frozen text, and my own two new rows are continuations of the same chain.

### 5.3 `24PLAN-P1` re-measured — not a new row, an aged one

`24PLAN-P1` (OPEN · OPERATOR) already asks Dave the allocation question. Its own methodology says measure
**per DAY**, never per prover-window. Re-run with that methodology, extended to today:

| day | commits | touching non-gate `.go` |
|---|---|---|
| 2026-07-26 | 28 | 10 |
| 2026-07-27 | 45 | 17 |
| 2026-07-28 | 90 | 7 |
| 2026-07-29 | 126 | 15 |
| 2026-07-30 | 130 | 20 |
| **2026-07-31** | **52** | **2** |

The first five rows reproduce `24PLAN-P1`'s figures exactly, so the instrument is the same one. **Today is
2 of 52 — the lowest ratio in the series — and both of the two are `24SEC-2` and `24SEC-3`**, hardening of an
already-shipped unit.

And the frozen v1.0 completion set, measured rather than recalled:

- **L5.1–L5.6 (the UI):** last commit touching any `*.swift` / `superConductor/**` is **`af62877b`,
  2026-07-28** — three days ago, and it is the bundle/packaging skeleton, not the six UI deliverables.
- **Docling PDF ingestion:** **zero commits.** The last `ingestion/**` commit is `d86b83ce`, 2026-07-25, the
  deterministic **text-only** pipeline. `docs/00`'s 2026-07-27 row puts Docling IN, with its reason
  (*"a real classified corpus is overwhelmingly PDFs; a 1.0 that ingests only text fails the first field
  corpus it meets"*).
- **L0.5 A/B slots + the launchd anchor:** last touched **2026-07-28**.

`BUILD-QUEUE.md` standing obligation 2 puts the remainder behind a **hardware day** — *"SE persistence
re-proven inside the ACTUAL shipped bundle, Docling-PDF ingestion livegates"* — which is operator-owned and
which no role in the loop can schedule.

**I am NOT filing a new row.** `24PLAN-P1` is open and asks precisely this question; a second row would be
the same question wearing a new number, and the honest contribution is the measurement, not the restatement.
**What is new and belongs in front of Dave: the ratio has fallen to its lowest, the UI has not moved in three
days, and the one completion-set item that needs no hardware — Docling PDF ingestion — has never started.**
That last clause is the part `24PLAN-P1` does not contain, and it matters because it is the one item where
"hardware-blocked" is not the explanation.

**And the caveat that §5.1 obliges me to attach:** a prover whose context is 25/28 exam machinery is the
worst-placed observer in the loop to judge whether that is patience or drift. The numbers are measured; the
adjudication is Dave's.

---

## 6. Probe classes run this pass

**NEW:**
- **Apply the FIX'S OWN STATED CRITERION as a census over the file it landed in** — `OpenRegularNoFollow`'s
  comment defines *who it is for*; enumerate every site that satisfies the definition and diff against the
  sites that got it. This is what produced `24SEC-5` and it needed no imagination, only reading the fix's
  own words as a specification.
- **Count the DERIVATIONS in the unit, not the call sites of the fix.** Two paths are derived in
  `ollama_store.go`; the round hardened one. A census of derivations is cheap and is the natural unit for
  "a fix at one site is a hypothesis about a class".
- **Hold the FINAL component constant and vary an ANCESTOR** — imported wholesale from
  `gates/zeroize-staging`'s own diagnostic. Any unit whose containment is a final-component check has this
  arm unwritten.
- **Read a DECLINED residual's stated REASON and test the reason against the tree's own precedents** — not
  the residual, the *reason*. `H-24SEC-3-2`(b) is answered by a green gate two units away.
- **Pre-measure the mutant the reviewer OWES, as a symmetry question** — two arms, one per half of the fix,
  before the mutant is written, so the owed mutant's shape is decided by measurement.
- **Cross-compile to verify a declared `!unix` hole** rather than inheriting the declaration.

**REPEATED:** disposable `git clone` at a committed HEAD, tree verified clean after every mutation arm ·
reproduce my OWN prior exploit against the fix before judging it · anti-vacuity control in the same run ·
seam probe across the two acts (`Available` × `VerifyArtefact` × the production wiring in `cmd/scd`) ·
entry-type and link-kind variation · name-vs-object containment · tripwires executed, not inherited ·
**`-v` skip sweep** (and this pass is why it must be RUN and not statically grepped — 80 `t.Skip` sites,
5 fired) · **the exam run more than once, with the box's LOAD as the varied condition** ·
**grade by MEASURING reach even when it demotes my own row** · record what could not be broken ·
`24PLAN-P1`'s per-DAY instrument rather than the diff since my own last pass.

**NOT RUN, named:**
- **`just mutants` / the `MISSING` census — deliberately.** The reviewer's own declared owe at this HEAD is
  `G-STOREn`'s mutant plus re-authoring six rotted ones; a census now would measure the instrument's
  known-incomplete state, not a delta. My C2 arms are the pre-measurement instead, and they are flagged as
  a *recommendation*, not a verdict on a mutant that does not exist.
- The LIVE arms of tripwires 1 and 2.
- `24SCRATCH-P1`'s cross-uid step — **SEVENTEENTH** consecutive pass. A missing capability, not a to-do.
- Any probe of the **hard-link** ruling, beyond measuring it: the CONTRACT rules it deliberately, in both
  directions, with the reason.
