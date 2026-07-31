# AUDIT FINDINGS — prover pass 63, out-of-loop, HEAD `578a326f` (2026-07-31)

*`PROMPT-PROVE` §1–4. No product code, no `gates/` file, no existing row edited. Work in a disposable
`/tmp/pv63` clone at the committed HEAD; every probe file deleted afterwards.*

**ONE FINDING: `24SEC-11` — the `H-r29-1` window is REACHABLE, measured 5/5 at the shipped entry points,
with the `ENOENT` branch structurally excluded from the experiment.** The reviewer routed this to the
prover lane by name and stated the promoting measurement. This pass made it.

**Everything else this pass touched was CLEARED, including the round's own certification arithmetic.**

---

## 0. Why this pass looked where it did

Reviewer round 30 (`22f18f43`, `2ef84152`, `578a326f`) certified `G-STOREp` with six new mutants and
re-authored one rotted one. `REVIEW-24SEC-6-24SEC-7-accept.md` §5 then ruled builder hole `H-r29-1`
**PROVER lane** and — unusually, and to the reviewer's credit — named the exact measurement that would
promote it:

> *"what would promote it is one measurement — a swap landing between `derivedDir`'s Lstat and
> `ReadWholeNoFollow`'s open, on a real store, at the shipped entry points"* … *"the way `24STAGE-P9`
> was measured 5/5"*

That is a reachability question asked as a measurement (pass 58's law), assigned to the role that owns
it. It is the highest-value thing available to this pass, so it is what this pass did.

---

## 1. THE FINDING — `24SEC-11`

### 1.1 Where

| | |
|---|---|
| `services/inference/ollama_store.go:150` | `fi, err := os.Lstat(dir)` inside `derivedDir` — the check |
| `services/inference/ollama_store.go:455` | `manifestsDir, err := s.derivedDir("manifests")` — caller 1 |
| `services/inference/ollama_store.go:180` | `blobsDir, err := s.derivedDir("blobs")` — caller 2 |
| `services/inference/ollama_store.go:313` | `artefact.ReadWholeNoFollow(path, …)` — **the use** |
| `services/inference/ollama_store.go:417` | `artefact.OpenRegularNoFollow(path)` — the use, blob side |
| `gates/STORE/gstorep_derived_directory_ancestor_test.go` | arm 3, **deliberately disjunctive** for this reason |

### 1.2 The property claimed

`derivedDir`'s own doc comment states the residual honestly and in advance — this is not a hidden defect,
it is a **recorded, deliberately-accepted residual of a shipped fix, whose reachability had never been
measured**:

> *"the window between this Lstat and the open below it. The relocation both rows measured is closed …
> but a swap landing INSIDE that window is not"*

`G-STOREp` arm 3 (`TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse`) asserts **disjunctively** —
"asks the kernel at every use" *or* "holds the directory open" both satisfy it — precisely so the gate
does not freeze a mechanism. The reviewer declined to gate the window because *nothing had measured that
it was reachable*, which was the correct call on the evidence then available.

### 1.3 The effect measured

A racer thread that does nothing but flip `<root>/manifests` between the real directory and a symlink to
an out-of-root directory, against the **shipped entry points** `inference.Open` / `Resolve` /
`VerifyArtefact`. Five independent trials, 3 s each, at HEAD **with the r29 fix in**.

**The racer uses `unix.RenameatxNp(AT_FDCWD, …, RENAME_SWAP)` — an ATOMIC exchange of the two directory
entries.** This is not a convenience: it means `<root>/manifests` is at every instant *either* the real
directory *or* the symlink, and **NEVER ABSENT**. That removes `derivedDir`'s `ENOENT`-tolerance branch
from the experiment entirely, so no hit below can be attributed to the absence that
`REVIEW-24SEC-6-24SEC-7-accept.md` §5's `H-r29-3` ruling discusses. Every hit rode the
**directory → symlink** window and nothing else. It is the same primitive as `gates/zeroize-staging`
`G-STG-w`, one unit over, on the sibling axis.

```
trial 1: Open OUT-OF-ROOT=421  Resolve OUT-OF-ROOT identity=381  VerifyArtefact==nil vs OUT-OF-ROOT pin=381 | legit=25743 refusals=241317 totalOpen=267481
trial 2: Open OUT-OF-ROOT=392  Resolve OUT-OF-ROOT identity=396  VerifyArtefact==nil vs OUT-OF-ROOT pin=378 | legit=25914 refusals=243179 totalOpen=269485
trial 3: Open OUT-OF-ROOT=359  Resolve OUT-OF-ROOT identity=384  VerifyArtefact==nil vs OUT-OF-ROOT pin=349 | legit=25899 refusals=245113 totalOpen=271371
trial 4: Open OUT-OF-ROOT=387  Resolve OUT-OF-ROOT identity=360  VerifyArtefact==nil vs OUT-OF-ROOT pin=353 | legit=25808 refusals=242463 totalOpen=268658
trial 5: Open OUT-OF-ROOT=386  Resolve OUT-OF-ROOT identity=365  VerifyArtefact==nil vs OUT-OF-ROOT pin=344 | legit=25927 refusals=243125 totalOpen=269438

TRIALS IN WHICH THE SWAP LANDED IN THE WINDOW: 5/5
```

**Three separate shipped acts fall, not one read:**

1. **`Open` returned the out-of-root manifest's bytes** — `Open` is the seam `router.NewVerifying` is
   wired with (`cmd/scd/verbs_prod.go`, `compute_prod.go`), so this is a read primitive at the shipped
   API boundary.
2. **`Resolve` returned the out-of-root manifest's own sha256 as the artefact's IDENTITY**, `err == nil`.
   The manifest is the Merkle root `docs/01` §2.3 hangs the whole identity chain from.
3. **`VerifyArtefact` returned `nil` against the OUT-OF-ROOT manifest's pin.** The out-of-root manifest
   was constructed to name the *same* blob digests as the legitimate one but with different bytes
   (compact vs indented JSON), so every blob still resolved *inside* the root and the **only** thing that
   came from outside was the attested identity. This isolates the attestation claim from any question
   about blob reachability: **the load-time act (`docs/01` §2.3, "verification is a load-time act")
   certified an identity whose bytes the appliance does not hold.**

**Hit rate ≈ 0.14 % of `Open` calls** (≈ 386 in ≈ 269 000) under an unoptimised single racer goroutine.
A racer is not rate-limited by anything; ~130 successful out-of-root identity reads per second is not a
theoretical window.

**Secondary measurement, reported with its caveat.** A *non-atomic* racer (`rename` away → `symlink` →
`remove` → `rename` back), which does pass through `ENOENT`, hit ≈ **1.6 %** of `Open` calls — roughly
ten times the atomic rate. **I am NOT attributing that factor to the `ENOENT` branch alone**: the two
racers also differ in cycle length (four syscalls vs one) and therefore in the duty cycle of
"symlink present". The honest, load-bearing statement is the narrow one: **with `ENOENT` structurally
impossible, the window still lands 5/5.** The `ENOENT` tolerance is not what makes this reachable.

### 1.4 Why the gate and its mutants both missed it

**Structurally, and by design rather than by oversight — `docs/06` §0.** `G-STOREp` arm 3 is
**disjunctive on purpose**: it accepts "asks at every use" *or* "holds the descriptor open". A gate whose
clause is satisfied by either of two mechanisms cannot observe the difference between them, and the
window is exactly that difference. All six mutants anchor on *whether the question is asked* and *where*
— none can perturb *the interval between asking and using*, because that interval is not a line of code
any mutant can point at. This is `24STAGE-P9`'s shape one unit over: a check-then-use window is invisible
to any single-site mutation, and the sibling row needed a prover measurement for the same reason.

**The reviewer saw this and said so.** This finding is not a correction of the round; it is the
measurement the round asked for.

### 1.5 Reachability and blast radius

**Precondition: write access inside the store root** (`~/.ollama/models`) on a running box — the ability
to rename entries in that directory. **This is the SAME precondition every `24SEC` row from `-3` onward
carries, and it is the precondition `24INTENT-P1` puts in front of Dave.** See §1.7; I am not going to
file this row as though I had not raised that question myself last pass.

**Blast radius, given the precondition:** identity substitution at the seam the router verifies against,
and the load-time attestation returning `nil` for it. Bounded by: the attacker must win a ~microsecond
window (cheaply, by looping), and the substituted identity is only served on the calls that land in it —
so this is intermittent, not persistent. That intermittency cuts **both** ways and I record the direction
that cuts against the row: an intermittent identity flip is *more likely to be noticed* by a router that
hashes every stream than a persistent one, because the same tag yields different bytes call to call.

**Grade: MED** — the same adversary class and therefore the same reach ceiling as `24SEC-5`/`-6`/`-7`.

**Stated fairly, because it cuts against my own grade:** the sibling `24STAGE-P9`, measured 5/5 by the
same method, became a **HIGH** row. The difference I rely on is that `24STAGE-P9` **destroyed an operator
artefact** (irreversible, silent), where this **substitutes an identity on a fraction of reads**
(recoverable, and observable to a hashing consumer). If Dave or the reviewer reads that distinction the
other way, HIGH is defensible and I would not argue.

### 1.6 The shape of the fix — a PROPERTY, not code

**For the reviewer to gate, not for me to design.** The property: *the object `derivedDir` asked the
kernel about, and the object the open below resolves through, are the SAME OBJECT — not the same NAME.*
This is the project's own standing law (*check-then-use must be the same OBJECT not the same NAME*,
`gate-mutant-exam-laws.md`) applied to the one site that currently satisfies only the name half.

The mechanism already exists in-tree at `services/knowledge/staging_links_unix.go` (obligation 17's
shape), and `derivedDir`'s own doc comment already names it. **I record two things the reviewer will
need and neither is a recommendation:**

- **The builder priced this at four mutants re-anchored across two units** (`H-r29-1`), and that estimate
  was made before this measurement, so it is not inflated by it.
- **`G-STOREp` arm 3's disjunction becomes a live decision.** If the fix holds a descriptor, the arm's
  second disjunct is what is satisfied; the arm stays green either way, which means **arm 3 cannot
  certify the fix for this row**. A gate that would go RED on the window is new work, not an arm bolted
  onto a frozen gate — the same call the reviewer made for `24SEC-9`.

### 1.7 THE DISCLOSURE I OWE, because I filed the question this row is subject to

Last pass I filed **`24INTENT-P1`**, asking Dave whether the `24SEC` family gets a stated termination
condition, and I disclosed then that it indicted my own `24SEC-9`. **It indicts this row too, and I say
so before anyone has to point it out.** `24SEC-11` shares the family's precondition exactly — a local
writer inside the store root — and if Dave draws the boundary `24INTENT-P1` asks about, **this row should
close as declared-out-of-scope rather than be built.**

**Two things distinguish it from `-8`/`-9`, offered as facts and not as a case for building it:**

1. **It is not a new application of the generator's move.** `-3`→`-5`→`-6`→`-7`→`-8`→`-9` each took the
   previous axis to an adjacent site. This is the **known residual of the fix that just landed**, on the
   *same* site, explicitly recorded by the builder and explicitly routed to me by the reviewer. It does
   not extend the family sideways.
2. **It was requested work with a pre-stated promotion criterion.** The reviewer named the measurement in
   advance; running it and reporting the result is the prover doing its assigned job, not the prover
   finding one more thing.

**Neither of those makes it in scope if the boundary is drawn.** `24INTENT-P1` remains the question that
governs it.

---

## 2. CLEARED — the round's own certification arithmetic, checked rather than taken

This is the part of the pass I expected to produce a finding and did not. Recording it so the next prover
does not re-run it blind.

### 2.1 The §3.2 attribution table reproduces CELL FOR CELL

All six mutants applied in the clone, all five `TestGStoreP` arms run under each
(`go test -tags gate -count=1 -p 1 ./gates/STORE/ -run TestGStoreP -v`). **30 cells, all 30 match the
reviewer's published table.**

### 2.2 …AND EVERY RED IS A RIGHT-REASON RED — the failing LINES read, which §3.1/§3.2 never published

**This was the probe I expected to break the round.** The reviewer read the failing lines for the ONE
re-authored mutant (§3.3) and published only exit codes and a pass/FAIL table for the SIX new ones. Since
every arm drives `gstorepBothHalves` **first**, a mutant that merely broke the ordinary store would show
FAIL and read as certification — the project's own `REVIEW-Q4` failure ("RED ≠ right-reason RED").

**It holds.** Every one of the 8 FAIL cells died on a defect/control clause naming the property, with no
`FIXTURE BROKEN` abort and no accidental both-halves kill. Verbatim anchors:

| mutant × arm | failing line |
|---|---|
| manifests-unasked × arm 1 | `:454` `Available("probe-manifests-dir-valid")==true`, `:461` out-of-root IDENTITY, `:470` `Open` 470 bytes, `:476` `VerifyArtefact` nil, `:519` refusal-varies oracle, `:531` exact-size oracle |
| blobs-unasked × arm 2 | `:615` `Available==true`, `:622` `VerifyArtefact` nil, `:630`, `:636` sha256 disclosure |
| both × arm 3 | `:712` post-swap disclosure, `:765` post-swap identity |
| checked-once × arm 3 | `:712`, `:765` — and arms 1/2 pass **via `gstorepConstructionRefusalIsAVerdict`**, the documented escape hatch, which is the designed decomposition |
| above-the-root × control 4 | `:830` BOTH HALVES — **and here that IS the arm's clause**, correctly |
| construction-demands × control 5 | `:863` `NewOllamaStore` failed on a not-yet-provisioned root |
| provisioning-cached × control 5 | `:886` `Available==false` on the SAME object after provisioning |

**`G-STOREp`'s certification is sound. So is the re-authored `gstoren` mutant.**

### 2.3 The "comment only" claim on a frozen gate file is TRUE

`git diff 2be41c2a..HEAD -- gates/STORE/gstorep_derived_directory_ancestor_test.go` — 24 lines, **every
one of them a `//` line**. No assertion added, removed or weakened, exactly as §2 and §7.2 claim. The
corrected text also matches what I measured in pass 62.

### 2.4 ZERO ROT tree-wide — the gap I named as NOT RUN last pass, now closed

Last pass I recorded that builder r29's corpus arithmetic *"stands unchecked by me"*. Checked this pass,
per unit, over the whole tree:

```
37 units swept, 386 recorded mutants, ALL STILL APPLY, 0 ROT
```

### 2.5 Census reconciliation — two off-by-ones in the acceptance doc, neither disturbing its ruling

`REVIEW-24SEC-6-24SEC-7-accept.md` §5 publishes **385 recorded mutants, 10 function-scoped**. I count
**386** `mutants/*.sh` (and 386 matching `.gate`), and **11** containing a `sed -n '/^func …/' `-scoped
predicate — the eleventh being
`gates/bounded-read/mutants/g-br-i-o-nonblock-alone-is-not-a-decision.sh`.

**Not filed as a finding.** The total is a hard count and is a slip; the function-scoped count may differ
by regex. Both errors run in the direction of **understating** the exposed population by one, so the
`H-r29-4` ruling (*no blind sweep; `--verify-applies` tree-wide after every product commit; re-author on
discovery*) is unaffected. Noted here only so the number is right when someone next quotes it.

---

## 3. TRIPWIRES (§3) — checked this pass

| # | Property | Verdict |
|---|---|---|
| 1 | **The seal fails closed** | **GREEN** on its deterministic arms — `gates/provision-dek`, `gates/provision-reopen`, `gates/zeroize-plaintext`, `gates/zeroize-shred` all `ok` in this pass's own live-tree suite run. **SE arm unreachable-by-prover** (no SE custody on this box). |
| 2 | **The sandbox denies network by enforcement** | **UNREACHABLE-BY-PROVER — 22nd consecutive pass.** Requires LIVE hardware. Last genuinely proven: the L1.2 spike, `docs/00` §6 2026-07-23. **This is itself a standing finding**, already on the operator's calendar as a hardware day (`BUILD-QUEUE.md:75`). Twenty-two passes is long enough that I restate it rather than let it decay into routine. |
| 3 | **Provenance never launders** | **GREEN** — `gates/verb-cite`, `gates/verbs-substance`, `gates/worthalook`, `gates/guard-output` all `ok`. **Measured on this pass's own new route:** under the race, the substituted manifest's identity is still the sha256 of the bytes actually served, so no tier promotion was constructible — §1 is an identity **substitution**, not a laundering. |
| 4 | **The record is append-only** | **GREEN** — `gates/retraction`, `gates/operator` `ok`. |
| 5 | **No unauthenticated file read on the loopback API** | **PARTIAL, and this pass moves the line again.** Confined by NAME at both Go derivations; closed for symlinks at both final components and both derived directories **when the check and the use see the same state**. **Now OPEN on five measured routes:** `24SEC-8` (hard link), `24SEC-9`'s three intermediate components, and **`24SEC-11` — the check-then-use window at the derived directory itself, which defeats the containment that is otherwise intact.** Absent entirely in the provisioning derivation (`24SEC-10`). |

---

## 4. CLEARED / COULD NOT BREAK

- **`G-STOREp` is sound and its six mutants certify what they claim** — §2.1, §2.2. The strongest probe I
  brought this pass, and it held.
- **The `ENOENT` branch is not the way in.** The atomic-swap racer excludes it by construction and the
  window still lands 5/5. `H-r29-3`'s ruling (*`ENOENT` admits nothing; the one residual it leaves is
  `H-r29-1`'s window, not a second property*) is **confirmed by measurement** — the residual it named is
  precisely the one that landed, and no second property appeared.
- **`derivedDir` refuses the STATIC relocation in both directions**, re-confirmed: the legitimate store
  served ~26 000 successful reads per trial *while* the racer ran, and every symlink-present call was
  refused (~243 000 per trial). **The fix is not brittle and does not fail open under contention** — it
  fails correctly on every call where the check and the use agree.
- **0 ROT tree-wide** (§2.4); **baseline `just gates` in the LIVE tree: 52 ok / 1 FAIL / 0 skips**, the
  FAIL being `gates/antipattern` (the expected A03 governance ledger), **A03 = 14** entries enumerated.

---

## 5. NOT RUN — named so the gap is visible rather than silent

- **The LIVE arms of tripwires 1 and 2.** Hardware day.
- **The blob-side window was not separately raced.** `blobPath` → `statBlob`/`verifyBlob` has the
  identical shape (`derivedDir` at `:180`, open at `:417`) and I assert by inspection that it carries the
  same window — **reasoned, NOT measured, and flagged as such.** §1 is measured on the manifest side only.
- **Ollama's real on-disk `st_nlink`**, a PRECONDITION for `24SEC-8` — **still unverified, fourth
  consecutive pass.**
- **`24SCRATCH-P1`'s cross-uid step — 21st consecutive pass.** A missing capability, not a to-do.
- **The `/tmp` clone is blind to gates** — hit again this pass: `just gates` in the clone reports 36 ok
  where the live tree reports 52. The clone was used for mutation work only; **every baseline number in
  this document is from the LIVE tree.** Recorded because it is an operational gotcha that has cost
  passes before.

---

## 6. PROBE CLASSES RUN THIS PASS (§2's guard on my own blind spot)

1. **RUN THE MEASUREMENT THE REVIEWER NAMED AS THE PROMOTION CRITERION.** When a round routes a hole to
   the prover lane *and states what would promote it*, that is the highest-value probe available and it
   should pre-empt free-ranging search. It did here.
2. **EXCLUDE THE CONFOUND STRUCTURALLY, NOT STATISTICALLY.** The first racer passed through `ENOENT`, a
   branch the round had just ruled on — so the result would have been arguable. Re-running with an
   **atomic** primitive made the confounding state *impossible* rather than *unlikely*, and turned a
   suggestive number into a clean one. **A probe whose result a ruling could explain away has not
   measured the thing.**
3. **RE-READ THE FAILING LINE OF EVERY CELL A ROUND REPORTS AS A PASS/FAIL TABLE.** A table of verdicts
   is a projection that discards *which clause* died (pass 57's law). Where a round reads the failing
   lines for one artefact and publishes only verdicts for six, the six are where to look.
4. **RE-RUN THE ARITHMETIC A PRIOR PASS RECORDED AS NOT RUN.** My own §5 from pass 62 was the work-list.
5. **VERIFY A "COMMENT ONLY" CLAIM ON A FROZEN FILE BY DIFF**, never by the claim.
6. **RECOUNT A PUBLISHED CENSUS.** Two off-by-ones found, neither material — reported as reconciliation.
7. **DISCLOSE WHEN A NEW ROW IS SUBJECT TO A QUESTION THE PROVER ITSELF FILED** (§1.7). The failure mode
   this guards is a prover that raises a scope question and then quietly keeps filing rows inside it.

**Coverage note, honestly stated:** this pass ran ONE novel probe (class 1–2) and five verification
probes (3–7). That ratio is lower on novelty than passes 58–62, and the reason is structural rather than
fatigue: the round under audit was a *certification* round that shipped no product code, so there was one
new mechanism to attack and it was the one the reviewer had already identified. **If the next pass also
runs mostly verification probes, that is the signal §2 warns about and should be read as such.**

---

## 7. ROUTING

- **`24SEC-11`** appended to `OPEN-FINDINGS.md` as **`OPEN · REVIEWER lane`**, MED — **explicitly
  subordinate to `24INTENT-P1`** (§1.7).
- **No existing row edited. No `Status` set. No gate written, no fix made.**
- `H-r29-1` should now be read as **discharged into `24SEC-11`** — the reviewer's stated promotion
  criterion was met.
