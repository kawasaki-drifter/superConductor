# PROVER PASS 44 — HEAD `0fad42d6`, 2026-07-30

*Out-of-loop falsification pass. RUN, not READ: every verdict below was executed on this box. Probes were
written in disposable clones (`/tmp/p44`, `/tmp/p44b`) and torn down; the live tree carries only this file
and the appended rows.*

**Delta audited:** `86706093..0fad42d6` — the reviewer ACCEPTED `24STAGE-P7` + `24GROUND-P1` + `24SBOX-P1`
(`b337ddb5`), gated `24COST-P1` + `24CITE-P1` (`5764bf65`), and the builder BUILT both (`a11bb02d`).
`24COST-P1` and `24CITE-P1` are prover-pass-43 findings, so this pass is partly a verification of my own
prior round's fixes.

**Both fixes are wired at real production sites, not orphans** — checked first, because an unreachable fix is
the cheapest way for a round to look green: `guard.CorpusChunkForContext` at `cmd/scd/verbs.go:341`, and
`guard.CitationsForScreening` at `cmd/scd/verbs.go:483` and `:491`.

---

## 1. `24COST-P2` (MED) — the fix was made at ONE call site; the defect is a CLASS, and two more instances are on the BOOT path

**Where:** `services/knowledge/seal_db.go:560` (`ct, err := os.ReadFile(sealedPath) // #nosec G304 --
loadout-configured path`) × `services/inference/loadout.go:53` (`raw, err := os.ReadFile(path) // #nosec G304
-- operator-provisioned loadout path (SC_LOADOUT)`) × `services/knowledge/sealed_open.go:196-231`
(`OpenSealed`'s `detachOnFailure` joined into every RETURN) × six further sites listed below.

**Property claimed.** Two annotations, each asserting a property about the artefact rather than testing one.
`seal_db.go:560`'s `#nosec` says the path is *"loadout-configured"*; `loadout.go:51` says a
*"missing/garbage file fails LOUDLY at boot rather than serving an empty roster that silently answers
nothing."* And above both sits the §3 tripwire: **a tampered/absent sealed store refuses, never degrades to
open.**

**Effect measured.** The identical lever `24COST-P1` was found and fixed with — an artefact of **1 PiB
apparent (1125899906842624 bytes) and 0 blocks allocated (`du` = `0B`)** — applied to the two reads the fix
did not visit:

```
OpenSealedDB(sealed, work, key)   ->  PANIC: runtime error: makeslice: cap out of range
LoadManifest(loadout.json)        ->  PANIC: runtime error: makeslice: cap out of range
```

Neither refused. Neither opened. **Both UNWOUND** — which is the eighth-exit shape `24COST-P1` exists to
close, unlearned in the sibling functions in the same commit that closed it. `LoadManifest`'s comment claims
it *"fails loudly"*; measured, it does not fail at all, it panics.

And the unwinding exit is not free, because **`OpenSealed` has already mounted the mission's RAM scratch by
the time it calls `OpenSealedDB`.** Every return-based refusal in that function joins `detachOnFailure()`.
The panic exit joins nothing. Measured, with the volume census taken before and after:

```
MEASURED OpenSealed verdict = PANIC: runtime error: makeslice: cap out of range
volumes before: []
volumes after:  [/Volumes/sc-p44probe-f0e1fc74]
SCRATCH LEAKED on the unwinding exit (nobody holds a handle to it)
  contents: [.fseventsd]        <- empty: the panic precedes decryption, so NO plaintext leaked in this arm
  prober teardown: "disk10" ejected.
```

That is `OPEN-FINDINGS` `24ZERO-P3` fix property 3 — *"a mission that could not be opened AND whose scratch
is still mounted is a mounted volume nobody now holds a handle to"* — unmet on the one exit the enumeration
does not have. **Stated honestly: the leaked volume is EMPTY.** The panic happens at the read, before
`Decrypt`, so this arm leaks a mounted device and not mission plaintext. The confidentiality half of the
tripwire holds; what fails is the refusal being a refusal.

**The class, enumerated.** Whole-file reads of a path the process did not itself create, none bounded:

| Site | Artefact | Path |
|---|---|---|
| `services/knowledge/seal_db.go:560` | sealed ciphertext at rest | loadout-configured | **boot** |
| `services/inference/loadout.go:53` | loadout manifest | `SC_LOADOUT` | **boot** |
| `cmd/scd/main.go:274` | operator public key | `-op-pub-file` | **boot** |
| `cmd/scd/provision.go:224` | mission key material | `-mission-key-file` | **boot** |
| `core/dekblob/dekblob.go:127` | wrapped-DEK blob | mission path | boot/reopen |
| `cmd/scd/provision_refresh_dark.go:81` | loadout | operator-provisioned | request |
| `services/inference/ollama_store.go:120` | model manifest | store-root-confined | request |
| `cmd/superd/main.go:303`, `:429` | `probe.json`, deploy file | run dir | supervisor |

**The product already knows the idiom.** `cmd/scd/provision_refresh_dark.go:28` reads the HTTP body as
`io.ReadAll(io.LimitReader(r.Body, 1<<20))` — *"1 MiB cap — a loadout manifest is small"* — and then reads
the loadout FILE, fifty lines later, with no cap at all. The bound exists in the codebase; it is applied to
the network input and not to the file input.

**Why the gate and its mutant both missed it.** `G-STG-r`/`G-STG-s` were authored against `24COST-P1` and
are scoped to `ReopenCorpus` — correctly, since that is the finding they were written for. Nothing in the
tree asks the question one file over. `gates/L2.3`'s seal fixtures tamper with sealed-store **CONTENT** (my
own C1 below covers seven such arms, all refusing correctly); **no fixture has ever varied the sealed store's
apparent SIZE**, because *"is it a valid ciphertext"* is scale-invariant in exactly the way `24STAGE-P5`
recorded *"is it gone"* to be. A single-decision mutant cannot express *"and the function panics rather than
returns."*

**Reachability / blast radius.** MED, and the grade is about availability and honesty, not confidentiality.
Four of the eight sites are on the **boot path**, and `superd` runs `scd` under launchd `KeepAlive` — which
is the self-sustaining crash loop prover pass 40 already measured on the destruction side, with the same
character: *the one artefact that kills the process is the one the process would have had to read to stop
killing itself.* Trigger does not require an adversary: a truncated/corrupt write, a wrong path in the
loadout, or a `.sparseimage`-style artefact left at a configured path. A captured-box adversary with write
access to durable storage gets a permanent denial. And per `docs/00` §5 — *"no terminal, ever … not as a
stack trace leaking through a failure path"* — the operator's diagnosis of a tampered store is a Go panic
trace in a launchd log.

**Shape of the fix (property, not code).** (1) **A whole-file read of an artefact this process did not create
is bounded BEFORE it is attempted** — the question `readInfeasible` already answers, asked at the other sites;
the natural home is one helper the sites call, so the next such read inherits it rather than remembering.
(2) **A refusal is a RETURN, not an unwind** — a tampered sealed store must produce the same legible refusal
its content-tamper arms already produce (`"cannot decrypt sealed store (wrong or destroyed key)"`), and the
boot must fail closed with a message an operator can act on. (3) **`OpenSealed`'s scratch teardown must cover
the non-return exit**, which is `24COST-P1`'s own lesson (`recover()` before the destruction) applied to the
function next door. **Anti-vacuity:** an ordinary sealed store must still open and a genuine loadout must
still load — a bound achieved by refusing real artefacts is `24STAGE-P4`'s refusal-used-as-an-excuse.
**Mutants:** *"drop the size bound and `ReadFile` directly"* → RED; *"remove the scratch teardown from the
unwinding exit"* → RED.

---

## 2. `24COST-P3` (LOW) — the bound is decided from a `stat` and the read that follows is unbounded: the CONTRACT froze the MECHANISM, not the PROPERTY

**Where:** `services/knowledge/staged_read.go:47` (`corpus, rerr := io.ReadAll(f)`) × `:37-41` (the
`f.Stat()` the bound is computed from) × `gates/zeroize-staging/CONTRACT.md` §13 obligation 12 ×
`gates/zeroize-staging/g_stg_reopen_cost_test.go` (`G-STG-r`).

**Property claimed.** `G-STG-r`'s header states the requirement the gate cannot see: *"The bound has to be
decided BEFORE the read, from a `stat`; this gate observes the executed arm and the contract carries the
requirement the gate cannot see."* The builder implemented exactly that. `staged_read.go:43-46` then argues
the read is safe: *"`io.ReadAll` rather than a single `make([]byte, fi.Size())` deliberately: it grows
incrementally, so if the bound above were ever wrong the cost is paid gradually and observably instead of in
one refused allocation."*

**Effect measured.** The mechanism is satisfied and the property is not. `readStagedCorpus` passed its bound
on a 4096-byte artefact and then read **2,155,876,352 bytes into memory — 526,336× the size the bound was
computed from**:

```
availableBytes(corpusDir) = 364947730432 (339.9 GiB), ok=true
BOUND WAS DECIDED ON 4096 bytes; the read consumed 2155876352 bytes (2056.0 MiB)
```

There is no `io.LimitReader`. `fi.Size()` bounds a **decision**; nothing bounds the **read**. And the
comment's defence is itself false in both halves: the growth is bounded by nothing, and it is observed by
nobody — no counter, no cap, no log.

**Why the gate and its mutant both missed it.** `G-STG-r` drives the REFUSAL arm (1 PiB apparent), where the
read never starts, so every assertion in it is satisfied by a bound that binds only the decision. The gate's
own header anticipates being unable to separate mechanisms and hands the requirement to the contract in prose
— and **the prose froze "decided before the read, from a stat", which is a MECHANISM, while the property is
"bytes consumed ≤ the bound"**. A mechanism can be satisfied without its property; that is the whole reason
this project measures mutations instead of reasoning them. This is also the builder's own open hole `H-r9-*`
from the other side: they observed that `G-STG-r` measures GREEN with its own frozen mechanism deleted and
proposed **ALLOCATION** (`TotalAlloc` delta) as the separating axis — **that axis would see this too**, because
`TotalAlloc` over the admitted arm is what distinguishes a bounded read from an unbounded one.

**Reachability / blast radius.** LOW, and I want to be exact rather than generous. Through the shipped
handler the writer is **sequenced**: `cmd.CombinedOutput()` waits for the ingestion program to exit,
`os.Rename(tmpPath, stagePath)` promotes atomically, and only then does `reopenStore(stagePath)` read
(`cmd/scd/provision_ingest.go:83-129`). So there is no concurrent writer on the shipped path, and this is a
latent mechanism defect, not a live hole. It becomes the exact defect `24COST-P1` closed the moment anything
appends to the staging path — an ingestion script that backgrounds its writer, a staging dir on a shared or
operator-mounted volume, or a future streaming ingest. Recorded because the *bound* is the load-bearing
mechanism of a HIGH that was just closed, and it is one `io.LimitReader(f, fi.Size())` from being real.

**Shape of the fix (property, not code).** **The bytes the read CONSUMES are bounded, not merely the number
it was decided from** — the artefact may not cost more than the bound whatever it does after the `stat`; a
read that would exceed it is a refusal that names it, not a larger allocation. **Anti-vacuity:** an ordinary
corpus of the admitted size must still read completely and serve — an off-by-one bound that truncates the
corpus is worse than the unbounded read. **Gateable by effect on the ADMITTED arm** (the arm `G-STG-r` cannot
reach): assert allocation over a read whose artefact grows past its stat size, or assert the refusal;
mutant *"restore the unbounded `io.ReadAll`"* → RED.

---

## 3. `24STAGE-P8` (LOW) — the pin exists and is not passed: at all five `ShredCorpusFile` sites `O_NOFOLLOW` is the only containment, and it binds only the FINAL component

**Where:** `services/knowledge/seal_db.go:109-115` (`shredFile` → `shredTarget(destructionTarget{name: path,
display: path})` — **`root` nil, `want` nil**) × `:122-142` (the `destructionTarget` the pin lives in) ×
`:180-200` (`identityRefusal`, inactive when `want` is nil) × the five production sites
(`cmd/scd/provision_ingest.go:74/90/111`, `cmd/scd/main.go:305`, `services/knowledge/sealed_open.go`'s
deferred shred).

**Property claimed.** `seal_db.go:110-113`, in the comment that justifies passing no pin: *"The five
ShredCorpusFile production sites: a fixed name under the operator's staging path, reached with no traversal
on the way. There is no classification for a re-derived pathname to contradict here … and on the FINAL
component they are exactly right."*

**Effect measured.** The assertion is true about the final component and false about the path. With the
staging **directory** replaced by a symlink — the ancestor axis, which no fixture varies — the destruction
followed it out of the directory the appliance was pointed at, overwrote and unlinked a file it never
classified, and **reported success**:

```
victim before: <base>/elsewhere/corpus.db, 262 bytes (outside the staging dir)
staging -> symlink to <base>/elsewhere
MEASURED ShredCorpusFile(<base>/staging/corpus.db) returned: <nil>
PIN BYPASSED: the victim OUTSIDE the staging dir was UNLINKED by the destruction
...and the destruction reported SUCCESS
```

`O_NOFOLLOW` constrains the final component only — this project's own recorded lesson (`24STAGE-P7`) — and
`identityRefusal`'s error text describes this exact scenario as the thing the pin is for: *"a directory
ANYWHERE above this artefact being replaced points the same name at somewhere else entirely."* At these five
sites there is no pin and no `want`, so nothing asks.

**Why the gate and its mutant both missed it.** The unit's fixtures vary the symlink at the **final
component** — `g_stg_entry_type_test.go:178` (`os.Symlink(outside, …/corpus.db.staging)`) and
`g_stg_staging_path_survives_test.go:154` — and `G-STG-p`/`G-STG-q`, authored at this acceptance, exercise the
**sweep** path where `root` and `want` are non-nil. **Nothing holds the final component constant while
varying an ANCESTOR**, which is the diagnostic this family has now produced seven times: *a fixture that
holds the next axis constant.* The axis sequence extension → type → inode → filesystem → cost → time gains
**depth**.

**Reachability / blast radius.** LOW, and the caveat is the point rather than a footnote. `scd` runs as the
operator (a LaunchAgent, never root — `docs/00` §6, 2026-07-28), so a local process able to replace the
staging directory's parent already runs with the appliance's own privileges and can delete those files
directly: **this is not a privilege gain for a same-user adversary.** What it is: a containment claim that a
comment asserts and the code does not hold, on the irreversible path, with the pin already built and one
argument away — and a destruction that returns `<nil>` while having destroyed something outside its remit is
a false report on a `cryptoshred` half, which is the class `24ZERO-P2`/`P3` exist to stop accepting. I did
**not** find a lower-privileged principal that reaches it; if one appears (a future non-loopback provisioning
surface, a differently-owned staging mount), the grade moves.

**Shape of the fix (property, not code).** **The destruction is confined to the directory the appliance was
pointed at, on EVERY component of the path, not only the last** — the mechanism already exists
(`destructionTarget.root` + `want`), so the property is that the fixed-name sites pass it rather than assert
they do not need it; an artefact reached through a replaced ancestor is a refusal that names it, and an
escape must not read as an absence (the rule `24STAGE-P7` already chose). **Anti-vacuity:** an ordinary
staging corpus at a legitimate path must still be destroyed and still report `nil` — a containment achieved
by refusing the normal path bricks every ingest. **Gateable by effect, holding the final component constant
while varying an ancestor:** a victim outside the staging dir, the staging dir a symlink, assert the victim's
bytes are INTACT and its directory entry present and the shred REFUSED and named it; mutant *"pass no pinned
root at the fixed-name sites"* → RED.

---

## 4. Tripwires (§3) — all five re-proven BY EXECUTION this pass, and two revived from parked

| Tripwire | This pass | Evidence |
|---|---|---|
| **The seal fails closed** | **CONFIRMED for content tampering; one arm FAILS (finding 1)** | My own 8-arm probe, executed: bit-flip in ciphertext body / GCM tag / nonce, truncated-by-one, zero-byte, garbage-of-plausible-length, prefix-only → **all seven REFUSE** with `cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed`, and **no working plaintext DB left in any arm**; absent sealed store **removes** stale working plaintext rather than serving it. **Anti-vacuity arm passed** — a genuine sealed store opens and a 45-byte canary round-trips, so the probe can succeed. The **size**-tamper arm is finding 1. |
| **The sandbox denies network** | **EXECUTED — PASS. Not unreachable this pass.** | `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → PASS (0.09s). The tripwire index lists this as LIVE/unreachable-per-round; it needs no model and it ran. |
| **Provenance never launders** | **EXECUTED LIVE — PASS. Not unreachable this pass.** | `go test -tags 'gate livegate' -p 1 -run 'TestG13e\|TestG13b' ./gates/L1.3/` → `TestG13b_SwapOnRealModelRefused` PASS (1.56s), `TestG13e_MlxLabelledSwapStillRefused` PASS (1.58s), against the real loadout artefact. **Operational note, pass 43's lesson re-applied:** `provisioning/loadout.json` is UNTRACKED, so a `git clone` probe tree cannot see it and the gate refuses to invent it — restoring it is what makes this tripwire reachable at all. |
| **The record is append-only** | CONFIRMED | `just tripwire` deterministic subset GREEN, exit 0, at HEAD `0fad42d6` — `TestG22a_RecordIsAppendOnly` among the lines that printed their own observed count. |
| **No unauthenticated file read on the loopback API** | CONFIRMED | Same run: `TestGStoreI_TraversalTagFailsClosed`, teeth `gstorei-revert-traversal-guard`. |

`just tripwire` = **exit 0**, every deterministic line printing its own OBSERVED count. **Operational
gotcha worth recording:** `timeout` does not exist on macOS, so a first `timeout 900 just tripwire` exited
**127 and was reported as exit code 0** by the runner — a tripwire target that never ran, reading as a clean
pass. I caught it because the output was one line long.

---

## 5. Cleared — what I could NOT break

- **C1 — the seal under content tampering.** Seven arms, all refusing, with an anti-vacuity arm. See §4.
- **C2 — `24CITE-P1`'s field coverage (CITE-3).** I went looking for the SAME divergence a third time, since
  `CitationsForScreening`'s own comment says the repair should *"make the screened text be what is emitted
  rather than add another site that remembers to look"* while the call site does exactly the latter
  (`parts = append(parts, c.Text, guard.CitationsForScreening(c.Citations))`). **Enumerated the wire against
  the screen and found no third field:** `wireClaim` carries `Text`, `Citations`, `Class`; both
  corpus-derived fields are now screened, and `Class` is a product-owned enum (`measured`/`inferred`/
  `computed`), not corpus bytes. `wireAnswer`/`wireReport` add `Kind`, `Class`, `Producer{Model, Tier,
  PromptVersion}` — loadout/router-derived, not corpus. **The seam is closed on the answer and report
  paths.** The per-field shape remains a structural hazard for a FUTURE field, which is a design note, not a
  finding.
- **C3 — citation-label collision as a provenance launder.** The label `CorpusChunkForContext` returns is the
  raw corpus id, and `known[label] = true` is keyed by it, so I probed whether two chunks could share an id
  and thereby attribute poisoned text to a legitimate source — a *measured*+cited fabrication, which
  `docs/00` §2 calls the worst failure this platform can have. **CLEARED by schema:** `corpus_chunk.id` is
  `TEXT PRIMARY KEY` (`services/knowledge/store.go:180`), so two chunks cannot share an id within one corpus.
- **C4 — both new functions being unreachable.** Checked before probing anything: `CorpusChunkForContext` and
  `CitationsForScreening` are each called from real production sites in `cmd/scd/verbs.go`.
- **C5 — plaintext on the leaked scratch (finding 1's worse arm).** The panic precedes `Decrypt`, so the
  leaked volume was empty (`[.fseventsd]`). I looked for an arm that panics AFTER plaintext lands on the
  scratch and did not find one: `Open(sdb.WorkPath())` returns errors on a corrupt DB rather than panicking,
  and its refusal already joins `Scrub()` + `detachOnFailure()`.

---

## 6. Probe classes run this pass

*Named so a drop in coverage is visible rather than silent (§2).*

**New this pass:**
- **Applying THIS ROUND's fix as a probe against its own siblings** — taking the lever that produced
  `24COST-P1` (sparse artefact, apparent size above `maxAlloc`) and firing it at every *other* whole-file
  read in the tree. Two of the three findings came from it. The generalisation that matters: **a fix landed at
  one call site is a hypothesis about a class**, and the class is enumerable by grep.
- **Enumerating the WIRE against the SCREEN, field by field, to look for the same divergence a THIRD time**
  (C2) — the probe that cleared rather than found, and the one worth repeating whenever an envelope grows.
- **Separating a frozen MECHANISM from its PROPERTY and asking whether the mechanism is satisfiable without
  it** (finding 2). A contract that freezes prose because no gate can see the mechanism is exactly where this
  is worth asking.
- **The ANCESTOR axis on a path-containment claim** — holding the final component constant and varying a
  directory above it (finding 3), against a fixture set that varies only the final component.
- **Volume census before/after an unwinding exit** — measuring a resource leak on a non-return exit rather
  than reasoning about it (finding 1).
- **Enumerating a fix's call sites before probing its behaviour** (C4) — cheap, and it is how an orphaned fix
  would have been caught.

**Repeated:** testing the property a COMMENT or `#nosec` asserts (three annotations tested, **all three false
about the code they ship in** — `seal_db.go:560`, `loadout.go:51`, `seal_db.go:110-113`) · anti-vacuity arm on
every refusal probe · whole-suite/tripwire executed at HEAD · in-package probes for unexported seams
(`missionKeyFromRaw`, `readStagedCorpus`, `availableBytes`) · sandbox containment by effect · driving the
LIVE tier-launder observers rather than accepting their parked status.

**Not run, named so the gap is visible:**
- **The true-OOM regime** — an apparent size between available memory and `maxAlloc` produces a
  `runtime: out of memory` THROW no `recover()` catches. Unchanged §2 limit from pass 43: it commits real
  memory on the operator's box and **Darwin ignores `setrlimit` AS/DATA**, so it cannot be bounded cheaply.
  Both findings 1 and 2 have a more severe un-executed arm there. **Marked unreachable-by-prover, and it is a
  MISSING CAPABILITY (a bounded VM), not a fixture this box has.**
- **Concurrency probes on the fixed destruction** — pass 43 named this gap and I have now half-closed it: I
  probed the destruction's path re-derivation (finding 3) **deterministically, without a race**, which is
  strictly better evidence. What is still not run is a genuine concurrent swap between the overwrite and the
  `remove`/`lstat` oracle. My reading says the fail-safe direction holds there (a file re-created at the name
  makes the oracle report NOT gone), but **that is READ, not RUN**, and it stays on the list.
- **`24SCRATCH-P1`'s first-provision mode question** — third pass unexamined.
- **`gates/D0` `G0.3b`'s no-op synthetic mutant** (`just mutants` reads a NO-OP as COVERAGE) — the builder's
  `H-r9-7`, still blocked on one line, and still nobody's lane.

---

## 7. §4b intent pass — LIGHT (full at pass 39)

**`docs/00-PRODUCT.md` re-read FROM THE FILE before judging any unit**, per §4b, because the agent running
this pass is the thing most subject to the drift it is hunting.

**Self-check first: no drift in my own compression this pass.** My working summary of §1–§6 matched the file,
including the two clauses that bear on this round — §3's *"prompt-injection defence is always on, in every
mode; the corpus is untrusted text"* and §5's *"no terminal, ever … not as a stack trace leaking through a
failure path."*

**No new drift candidate.** All three units accepted this round reach a `docs/00` §3 sentence directly
(`24SBOX-P1` → the COMPUTE sandbox; `24GROUND-P1` → *"grounding and citation are structural"*; `24STAGE-P7` →
crypto-shred). And **all three of my findings are the product's own stated invariants unmet, not drift** —
finding 1 is §5's no-stack-trace rule plus the fail-closed seal; finding 2 is the mechanism behind a closed
HIGH; finding 3 is the containment `24STAGE` has been reopened for seven times.

`24INTENT-Q3` and `24PROVER-P1` are unchanged and still OPEN for Dave.

---

*Probes: `/tmp/p44`, `/tmp/p44b` — disposable clones, torn down. One RAM disk created by probe P44-C was
detached by the probe itself (`"disk10" ejected`); volume census confirmed clean.*
