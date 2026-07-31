# PROVER PASS 58 — `980c75c9` (2026-07-31) — the guard that cannot be reached, and the residual that was named but never routed

**Base for comparison:** prover pass 57 at `5d897768`. **Delta:** three commits — `79f0a5d9` (reviewer gates
`24SEC-2`: G-STOREk + G-STOREl, both RED at HEAD), `fe032745` (reviewer pass round 20), `980c75c9` (builder
builds `24SEC-2`: shape at the source + containment at the derivation).

**Subject:** `24SEC-2` — the HIGH row this prover filed at pass 49 (`111fcac7`), now gated and built. It sits
directly on §3 tripwire 5 (*"the tag→path and any future request→resource derivation stays confined"*), so the
whole of this pass went to falsifying the fix by execution rather than reading it.

All work in a disposable clone `/tmp/pv58` at the committed HEAD `980c75c9`. Live tree untouched except the two
appended rows and this file. Probes torn down; clone verified `git status` clean after every mutation arm.

---

## 0. HEADLINE

**The fix works.** `24SEC-2`'s measured primitive is CLOSED end-to-end through the shipped entry point — I
re-ran my own pass-49 exploit and it is refused, the canary is not read, and its sha256 is not disclosed. Two
things survive it, and both are about what the exam can SEE rather than about what the code does:

1. **`24SEC-4` — the containment half of the fix is unreachable, and its deletion is invisible tree-wide.**
   `blobPath`'s containment guard is strictly dominated by `validateDigest`: over an exhaustive sweep, **88
   digests passed the shape rule and ZERO were refused by containment.** Deleting the containment guard
   outright leaves the entire deterministic exam byte-identical (**52 ok / 1 FAIL, A03 = 14, both arms**). The
   guard the CONTRACT says *"holds even if a future format widens digest syntax"* is precisely the guard no gate
   can tell is present — so on the day the shape rule widens, it may already be gone.

2. **`24SEC-3` — the symlink residual is real, MEASURED, and in no queue.** The reviewer *declared* it
   (`gates/STORE/CONTRACT.md:164` residual (a)) — honestly, and that declaration is why this is a routing
   finding and not an accusation. But it is recorded ONLY in unit-local artefacts: **0 rows in
   `OPEN-FINDINGS.md`** (the file's own header: *"the only audit artefact the reviewer reads"*) and **0
   mentions in the published reviewer queue** `REVIEW-r22-accept.md` §8. Measured this pass, it reproduces
   `24SEC-2`'s primitive verbatim — including the content oracle **G-STOREk exists to forbid**.

---

## 1. CLEARED — `24SEC-2` IS CLOSED (measured, not inherited)

Probe `TestPV58_P2`, real `OllamaStore`, real manifest under the store root naming one traversing layer
digest, pin set to the manifest's own true hash so step (1) passes and the blob loop is REACHED — the same
construction as my pass-49 exploit:

```
P2 Resolve err=inference: Ollama manifest for "probe:v1": named blob digest
     "sha256:../../../operator-secret.txt" is not a content address:
     "../../../operator-secret.txt" is not hex
P2 Available=false
P2 VerifyArtefact err=<same refusal>
P2 canary sha256=9d4f7b39b19981be26099a4a35abd665790b816566caf2040680f43cc12eb350
     disclosed-in-refusal=false
P2 canary intact=true
```

Anti-vacuity control, same run (`TestPV58_P1`): a genuine content-addressed artefact still resolves
(`Resolve err=<nil>`), is available (`Available=true`) and verifies (`VerifyArtefact err=<nil>`).

**The read primitive is gone and the content oracle is gone on this route.** `24SEC-2`'s substantive claim is
discharged. That is the finding of this pass that matters most and it is a negative one.

**Bonus, unasked-for and worth recording** (`TestPV58_P7`): the shape rule incidentally closed a second defect
nobody filed. Pre-fix, a manifest with a layer whose digest was the empty string derived
`filepath.Join(root,"blobs","")` = **the blobs directory itself**, which stats non-empty
(`size=64`) — so `Available` returned **TRUE** on the strength of the directory's own stat. Post-fix it is
refused at `loadManifest` (*"no `:` separating an algorithm from its hex"*).

---

## 2. `24SEC-4` (MED) — THE CONTAINMENT GUARD IS UNREACHABLE, AND THE EXAM CANNOT TELL IT IS THERE

**Where.** `services/inference/ollama_store.go:119-126` (`blobPath`'s `HasPrefix` containment refusal) ×
`:139-153` (`validateDigest`) × `:209`/`:215` (the two `loadManifest` call sites that make shape the FIRST
guard on every route) × `gates/STORE/gstorek_blob_digest_containment_test.go` (the gate NAMED for containment)
× `gates/STORE/CONTRACT.md:164`.

**The property claimed.** `ollama_store.go:113-118`, in the builder's own words: *"validateDigest at the
loadManifest source is the first, and it is the one that is REACHED today … This guard is what keeps
containment true if that shape rule is ever widened for a new digest format."* And the CONTRACT row: **G-STOREk
"owns CONTAINMENT at the derivation (holds even if a future format widens digest syntax)"**.

**The effect measured.**

*(a) Containment refuses nothing the shape rule admits.* Exhaustive sweep over every 1-, 2- and 3-token
concatenation of a 24-token adversarial alphabet — `. .. / \ : - a 0 f F NUL z % ~ sha256 ..%2f \n SPACE \t é 。
sha256: 0x` (`TestPV58_P3`):

```
P3 exhaustive 1..3-token sweep over 24 tokens:
   shape-ACCEPTED=88, of which containment-REFUSED=0
P3 escapers=[]
```

The mechanism is provable from the sweep and not merely observed in it: a shape-valid digest is
`<alnum>+ ":" <hex>+`; the `":"→"-"` replace yields `<alnum>+-<hex>+`, a single path element containing no
separator and no dot, so `filepath.Join(blobsDir, …)` cannot leave `blobsDir`. **The two guards are not
symmetric — shape strictly dominates containment.** The converse arm confirms the guard is not simply inert
code (it does refuse `""` → derives `blobsDir` itself, and `".."` → derives the store root) — but **both of
those are already refused by shape, one function earlier, on every route that reaches the derivation.**

*(b) Its deletion is invisible to the entire deterministic exam.* Two-arm control, same clone, same commit,
mutation = delete the four-line `HasPrefix` refusal from `blobPath` and nothing else:

| arm | `gates/STORE` | `loadverify` | `bounded-read` | `services/inference` | `just gates` | A03 symbols | SKIPs |
|---|---|---|---|---|---|---|---|
| baseline `980c75c9` | ok | ok | ok | ok | **52 ok / 1 FAIL** | 14 | 0 |
| containment guard DELETED | ok | ok | ok | ok | **52 ok / 1 FAIL** | 14 | 0 |

**Byte-identical.** G-STOREk — the gate named for containment — is green *because of `validateDigest`*.

**Why the gate and its mutant both miss it.** The reviewer anticipated a *ceiling* and stated it at
`CONTRACT.md:164`: *"an effect gate over a doubly-guarded escape stays green while either guard survives, so no
single-guard mutant reds it."* That statement presumes the two guards are **symmetric** — each independently
able to refuse the escape. Measured, they are not: there is **no input in the language shape admits that
containment refuses**, so this is not defence-in-depth-with-a-gating-ceiling, it is **one live guard plus dead
code**. The distinction is not pedantic, because it changes what the exam is entitled to claim. Note also that
`gates/STORE/mutants/` today holds `gstorea…gstorej` and **no `gstorek`/`gstorel` mutant has been written yet**
— the reviewer owes them at acceptance and has declared the plan as *"G-STOREk's reverts BOTH"*. When that
mutant is written it will RED, and the RED will attribute to the **shape** guard while being recorded against
the gate named **CONTAINMENT** — a coverage line certifying a guard it cannot observe. That is
`24MUT-P10`'s shape (*fail-safe for ROT, fail-OPEN for ABSENCE*) arriving at a security guard.

**This is the project's own recurring law, twice.** Pass 45's `24COST-P5`/`-P6` — *a refusal PRESENT but
UNREACHED*. And `core/artefact/open.go:44-47`, which condemns exactly this in its own voice: *"a second refusal
branch that can never fire — an unreachable defence written in the same commit as the fix for a defect that WAS
an unreachable defence."*

**Reachability / blast radius.** **No live security consequence today** — `validateDigest` genuinely holds, as
§1 measured, and I could not get past it. Graded MED on that basis, not HIGH; the exposure is entirely in the
FUTURE round the guard was written for. It is the round in which the shape rule widens (a new algorithm, a
longer digest, a multihash suffix) that inherits an un-backstopped containment guard whose presence, absence or
correctness no gate in the tree has ever been able to distinguish. `G-STOREl`'s header already records the
shape rule as *deliberately* permissive and *not* frozen on length/case/algorithm, which makes a future
widening likelier than not.

**Fix property (REVIEWER, not code).** *The exam must be able to distinguish "containment present" from
"containment absent."* Today it cannot, and that is the whole row. Two admissible shapes, and the choice is the
reviewer's:

- **Make it observable.** The containment guard needs an arm that reaches the derivation with a digest the
  shape rule refuses — i.e. an observation of `blobPath` that does not transit `loadManifest`. Then a
  containment-only mutant REDs and G-STOREk earns its name. Note the tension the reviewer must resolve: the
  derivation is unexported, so the natural home is the unit's own in-package test — and `24ZERO-P2`/`-P3`
  established that a unit's own exam cannot see its own fix property. That tension is the real design question
  and I am deliberately not resolving it.
- **Or record the ceiling honestly and stop claiming the gate owns containment.** If the guard is to stay
  deliberately unreachable defence-in-depth, then `CONTRACT.md` must say that G-STOREk observes the SHAPE guard
  and that the containment half is **unobservable by construction**, with the reason — and the absent
  containment-only mutant must be recorded as KNOWN-VACUOUS with its justification, not silently missing. A
  future round widening the shape rule then reads a contract that tells it the backstop is un-exercised.

**Anti-vacuity for whichever is chosen:** a genuine content-addressed digest must still resolve, be available
and verify (`TestPV58_P1`'s arm), and the shape guard must stay independently RED-able — G-STOREl already
carries that half and must not be collapsed into the same fixture.

---

## 3. `24SEC-3` (MED) — THE DECLARED SYMLINK RESIDUAL: MEASURED REAL, ROUTED NOWHERE

**Where.** `services/inference/ollama_store.go:119-126` (containment judged LEXICALLY, on the NAME) ×
`:295` (`artefact.OpenRegular`, which follows the link) × `core/artefact/open.go:87`
(`os.OpenFile` with `entryTypeOpenFlags`, **no `O_NOFOLLOW`**) × `:415-420` (`Available`'s `os.Stat`, which also
follows) × `gates/STORE/CONTRACT.md:164` residual (a).

**The property claimed.** The reviewer named this residual and named it accurately: *"a **symlink** at a
well-formed blob path (`blobs/sha256-<64hex>` → outside the root) defeats a string-wise containment check …
named here so it is not mistaken for covered."* **This row does not dispute that. It disputes only where it
lives** — and adds the measurement the declaration did not have.

**The effect measured** (`TestPV58_P4`, `P4b`). A perfectly well-formed digest (`sha256:` + `ab`×32 — passes
every shape rule), with `blobs/sha256-abab…` planted as a symlink to a canary outside the store root:

```
P4  Available=true
P4  VerifyArtefact err=inference: artefact "probe:v1": named blob content mismatch:
      file hashes to sha256:8edc7c06fbbd0beb71dae215010f4043ee030c1bf40e61c120f6b2b2ddd71d59,
      manifest states sha256:abababab…
P4  canary sha256=8edc7c06…  DISCLOSED-in-refusal=TRUE
```

and with the manifest stating the target's TRUE hash:

```
P4b Available=true
P4b VerifyArtefact err=<nil>   <- the load path ACCEPTED an out-of-root blob
```

**Three things the declaration did not state, all measured:**

1. **The content oracle is back, and it is the exact one G-STOREk exists to forbid.** G-STOREk asserts, in its
   own words, that a refusal *"must not carry the canary's sha256"*, because *"failing closed after reading is
   not the property."* That assertion is **TRUE on the traversal route the gate tests and FALSE on the symlink
   route, in the same function, at the same reach.** The gate's central non-disclosure property holds on one of
   the two routes into its own subject.
2. **`Available` becomes an existence-and-size oracle over any path the link reaches** — the same
   per-routing-decision primitive `24SEC-2` was graded HIGH for.
3. **`VerifyArtefact` returns `nil` over a blob outside the store root.** Not merely a read primitive: the
   load-time act reports success for an artefact whose bytes were never under the root. (Provenance is *not*
   laundered — the bytes still hash to what the manifest states and the manifest still hashes to the pin — so
   tripwire 3 is intact. The broken property is containment, not attestation.)

**Why the gate and its mutant both miss it.** `Clean`+`HasPrefix` judges the **NAME**; `os.OpenFile` and
`os.Stat` resolve the **OBJECT**. This is the `24STAGE` saga's recurring shape at a new site — *a destruction
(here, a read) bounded by PATH when the bound it needs is by INODE* — and it is `24STAGE-P4`'s hard-link lesson
one axis over. No fixture in `gates/STORE` varies the LINK KIND of a blob; every one writes a regular file.

**Why this is a row and not a note.** `OPEN-FINDINGS.md`'s header: *"This is the only audit artefact the
reviewer reads."* Measured this pass: the residual appears in **0 rows** of `OPEN-FINDINGS.md` and **0
mentions** in the published reviewer queue `REVIEW-r22-accept.md` §8. It exists in `gates/STORE/CONTRACT.md`,
`REVIEW-24SEC-2-gate.md` and `TODO-24SEC-2-builder.md` — three unit-local artefacts, none of which any role
reads as a work queue. **An acknowledged, now-measured security residual that is in no queue waits for
nothing** — structurally the same state `G0.3c` is recorded as being in, but carrying a live read primitive.
Routing it is the entire purpose of this row; the reviewer's declaration is what makes it cheap to route.

**Reachability / blast radius — graded DOWN, and the demotion is the honest part.** The precondition is write
access under the store root to create a symlink: the same class `24COST-P7`'s accepted row scoped its fifo at,
and the same class `24SEC-2` required. **But it is strictly narrower than `24SEC-2` on one axis that matters
and I am recording it because it demotes my own row:** `24SEC-2` was additionally reachable **with no adversary
on the box at all**, via a corrupt or hostile manifest pulled during the briefly-online provisioning window
(`docs/00` §1) — a registry can put any string in a manifest's `digest` field. **A registry cannot make the
client create a symlink.** So the no-adversary arm that made `24SEC-2` HIGH does not exist here. MED, on
measured reach, not on structure.

**Fix property (REVIEWER, not code).** *A named blob must be read from an object inside the store's blob
directory, not merely from a name that spells one* — the derivation's containment must survive resolution, not
only construction. The reviewer's own note already identifies the instrument (`os.Root`/`openat` in the blob
path) and correctly recorded that `24SEC-2`'s row did not authorise it; this row is the authorisation request,
for Dave. Gateable by effect exactly as G-STOREk already is: plant the canary outside, the symlink at a
**well-formed** blob path inside, assert `Available==false`, `VerifyArtefact!=nil`, **the refusal does not
carry the canary's sha256**, and the canary is unread; anti-vacuity arm = the ordinary artefact beside it still
resolves, is available and verifies. **Fixture anti-vacuity: vary the LINK KIND, which is the axis every
existing `gates/STORE` fixture holds constant** — and note `24STAGE-P4` proves the hard-link variant must be in
the same fixture family or it will be the next round's finding.

---

## 4. CLEARED — what I could NOT break

- **C1. `24SEC-2`'s traversal, every form.** `sha256:../…`, bare relative, absolute, `sha256-` prefixed. All
  refused at `loadManifest`; canary unread, undisclosed, intact. §1.
- **C2. Escaping the shape rule.** 88 shape-accepted values across an exhaustive 3-token adversarial sweep
  including NUL, backslash, `..%2f`, newline, tab and non-ASCII — **none** derived a path outside
  `<root>/blobs`. §2(a).
- **C3. `Available` over a non-regular blob is backstopped in production.** A blob planted as a **directory**
  gives `Available=true` (`os.Stat` size 96) — `Available` never asks the entry type — but `VerifyArtefact`
  refuses (*"it is a directory and not a regular file"*), and both production wirings are
  `router.NewVerifying` (`cmd/scd/compute_prod.go:56`, `cmd/scd/verbs_prod.go:63`), so §2.3 step 2 always runs.
  `router.New` (step-1 only) appears solely under the `gate` build tag. A blob planted as a **fifo** gives
  `Available=false` (size 0) and does not hang — `24COST-P7`'s fix holds. **Fails closed; not a finding.**
- **C4. Uppercase hex.** `validateDigest` accepts `sha256:AABB…` and this box's filesystem is case-insensitive,
  so `Available=true` resolves to the lowercase blob — but `verifyBlob` composes lowercase and compares
  literally, so `VerifyArtefact` refuses. A denial of service against one's own artefact, fail-closed. Not a
  finding; recorded so the next prover does not re-run it.
- **C5. Multiple `:` in a digest.** `strings.Cut` splits on the FIRST, leaving the remainder to `isHex`, which
  refuses. No second separator survives into the derivation.
- **C6. The gate-side private copies of the derivation.** `gates/bounded-read/g_br_streaming_test.go:52` and
  `gates/loadverify/glv_loadpath_test.go:73` each reimplement the digest→path join rather than using
  production's (which is unexported and now returns an error). They agree with production for every shape-valid
  digest, and a future divergence would make their blobs unfindable and RED the gate loudly rather than
  silently. Checked because `blobPath`'s comment claims "ONE home"; the claim is true of production callers.
  Not a finding.
- **C7. Provenance laundering via the symlink route.** Even at `P4b`'s green verification, the bytes hash to
  what the manifest states and the manifest hashes to the pin — no tier promotion, no footer acquisition.
  Tripwire 3 intact on this path.

---

## 5. TRIPWIRES (§3) — executed this pass

Full deterministic exam run twice in the clone at `980c75c9` (baseline and mutated arms): **52 ok / 1 FAIL**,
the FAIL being `gates/antipattern` `TestA03_NoTestOnlyExports` at **14** symbols — the expected committed-RED
governance ledger, unchanged. **`-v` SKIP sweep: 0 skips in either arm**, so the standing "a SKIP reads `ok`"
gotcha does not bite this pass.

| # | tripwire | this pass | note |
|---|---|---|---|
| 1 | seal fails closed | **executed** (deterministic) | `gates/L2.3`, `provision-dek`, `provision-reopen` all ok, 0 skips. Ephemeral-seal LIVE twins remain **unreachable-by-prover**. |
| 2 | sandbox denies network | **PARTIAL — enforcement arm unreachable-by-prover** | `gates/L1.2` ok deterministically; real-hardware network denial is `livegate`. Last genuinely proven on hardware: not this pass, and not by any pass since the LIVE-parked set was recorded. **Standing staleness item.** |
| 3 | provenance never launders | **executed** | `gates/verb-cite`, `guard-output`, `L4/l41`, `L4/l42`, `verbs-substance` ok. Additionally probed directly at `P4b` — intact (C7). |
| 4 | record is append-only | **executed** | `gates/retraction`, `L2.4` ok. |
| 5 | no unauthenticated file read on the loopback API | **executed, and this pass is its deepest probe in the tree's history** | `24SEC-2` closed end-to-end (§1); `gates/operator` ok. **BUT `24SEC-3` shows the same read primitive surviving one resolution step over** — tripwire 5 is *narrower than it reads* until the symlink route is closed. |

**Tripwire 2 remains the standing staleness finding** — a load-bearing property no automated pass can see. It
belongs in front of Dave and is repeated here rather than re-filed.

---

## 6. PROBE CLASSES RUN (§2 — the guard on my own blind spot)

**NEW this pass:**
- **Exhaustively search for an input that reaches guard B past guard A** — the reachability question asked as a
  measurement rather than an argument. This is what turned "defence in depth" into "one live guard plus dead
  code", and it is the class I would re-run on any two-guard fix.
- **Delete guard B alone and diff the WHOLE exam, two arms** — not the unit's own gates. The finding is the
  identity of the two figures, not either figure.
- **Grade a DECLARED residual by executing it, then check which QUEUE it is in.** A declaration in a unit's
  CONTRACT is honest and is not routing. The census (`0` rows in `OPEN-FINDINGS.md`, `0` in the queue) is the
  finding, not the mechanism.
- **Test a gate's own central assertion on the OTHER route into its subject** — G-STOREk's non-disclosure
  property holds on the route it tests and fails on the route beside it.
- **Ask what a fix incidentally closed** (`P7`'s empty digest → the blobs directory itself) — a fix's
  un-claimed wins are evidence about the defect class's true extension.

**REPEATED:** disposable clone at a committed HEAD · reproduce my own prior exploit against the fix before
judging it (§1) · anti-vacuity control in the same run · seam probe (`Available` × `VerifyArtefact` ×
`router.Serve`'s wiring) · entry-type and link-kind variation · name-vs-object (lexical vs resolved)
containment · tripwires executed not inherited · `-v` skip sweep · **grade by MEASURING reach and record it
when that demotes my own row** (`24SEC-3` demoted to MED on the no-adversary arm that `24SEC-2` had and it does
not) · record what could not be broken (§4, seven items).

**NOT RUN, named:** `just mutants` / the `MISSING` census — **deliberately**: no production Go outside
`services/inference/ollama_store.go` moved, `gates/STORE/mutants/` gained no file, and the two new gates have
no mutants yet by the reviewer's own declared owe, so a census this pass would measure the instrument rather
than the delta · the `gstorek`/`gstorel` mutants themselves (not written yet — §2's claim about their
attribution is a **prediction from the reviewer's declared plan**, explicitly flagged as such, and is owed a
measurement the round they land) · the LIVE arms of tripwires 1 and 2 · `24SCRATCH-P1`'s cross-uid step
(**SIXTEENTH** consecutive pass — a missing capability, not a to-do) · the `§4b` intent pass, for `24PLAN-P1`'s
recorded reason (measure a drift hypothesis **per DAY**; passes 53–58 all fall on 2026-07-31) — **but note it
is now OWED and no longer deferrable on that ground: `24PLAN-P2` made "no production Go in 66 commits" the
reason to defer, and this pass is the first production-Go change since `111fcac7`, which is precisely the
trigger `24PLAN-P2` named for the next full §4b adjudication.**

**Process:** two rows appended to `OPEN-FINDINGS.md`, both `OPEN · REVIEWER lane` — routing only; `Status` is
Dave's. No `gates/` file, no product file, and no existing row touched.
