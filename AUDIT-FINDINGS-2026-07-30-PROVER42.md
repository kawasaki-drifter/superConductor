# Prover pass 42 — out-of-loop falsification

**HEAD `2b80fce1e05b94f39791a8258d49ab51be137bd1`** (`builder: REPORT 24STAGE-P6 — G-PT-k green, and four
mutants of the OTHER unit now measure GREEN`). Previous pass: 41, `01c0ace`.
Accepted/landed since: `24STAGE-P5` ACCEPTED (`c3c72b3`, 52/52 RED), `24STAGE-P6` BUILT (`a61d5b2`).
All work in a disposable clone at `/tmp/prove42`; the live tree carries only this file and the appended rows.

**Suite state, MEASURED at HEAD, not taken from the builder's report:** `just gates` = **50 ok / 1 FAIL**, the
single FAIL being `gates/antipattern` with **A03 = 14** symbols — the expected governance ledger, unchanged
symbol-for-symbol. `gates/zeroize-staging` **ok (21.1 s)** and `gates/zeroize-plaintext` **ok (6.98 s)**: the
two units whose containment bound §1 escapes below are GREEN. The builder's claimed green is CONFIRMED.

---

## §0 — THE FIRST FINDING IS ABOUT THIS PASS'S OWN METHOD

Read this before the unit findings, because it invalidates a claim I have made in seventeen consecutive
reports.

`docs/06`-style honesty requires that "unreachable-by-prover" mean *the box cannot execute this*, not *my
harness did not execute this*. **The `provenance-never-launders` tripwire has been marked
UNREACHABLE-BY-PROVER since pass 24. That mark was WRONG, and the cause is §1 of my own prompt.**

- §1 step 1 says *"Copy the tree to `/tmp` and work there."* I implement that as `git clone`.
- The live tier-launder observers (`gates/L1.3/g13_live_serving_test.go` `TestG13b_SwapOnRealModelRefused`,
  `g13e_engine_effect_test.go` `TestG13e_MlxLabelledSwapStillRefused`) refuse to run without
  `provisioning/loadout.json`, whose digest must be the REAL manifest identity — the gate says, correctly,
  *"The gate refuses to invent this."*
- **MEASURED: `provisioning/loadout.json` EXISTS in the live tree** (363 bytes, mtime **Jul 28 15:28**) **and
  is UNTRACKED** (`git ls-files provisioning/` → empty). **`git clone` therefore drops it**, every pass, and
  the gate's legitimate refusal arrived in my clone looking exactly like a missing hardware capability.
- I then recorded that as *"unreachable-by-prover, last genuinely proven pass 24"* — for **17 passes**, which
  is precisely the span from Jul 28 to now.

**Falsified by execution this pass, in one command the gate's own error message had been printing all along:**

```
./scripts/provision-loadout.sh olmo3-instruct:7b reason-model T1 gguf > provisioning/loadout.json
go test -tags 'gate livegate' -count=1 -p 1 ./gates/L1.3/ ./gates/L1.2/
```

`ollama` is on this box (`/usr/local/bin/ollama`, HTTP 200 on `127.0.0.1:11434`) with `olmo3-instruct:7b`
resident **for two weeks** — i.e. through every pass in which I called this unreachable.

**Result: `gates/L1.3` 13/13 PASS (71.6 s), live, on real hardware.** Including `G13b` (tier swap on a real
model refused), `G13e` (an MLX-labelled swap still refused), `G13d` (engine is not a control), `G13f`, `G13k`
(a non-serveable loadout fails closed). **The tripwire HOLDS and is no longer unreachable.**

**Why this is the most valuable thing in the pass.** §2 says my own silence is what I am least able to audit,
and §3 says a tripwire unreachable for many passes is itself a finding *"because the project has a
load-bearing property no automated pass can see."* Both fired correctly — and the answer they pointed at was
not a gap in the project. It was a **defect in the prover**: a load-bearing fixture that is untracked, plus a
harness that clones, equals a tripwire that reports itself unprovable forever. The escalation channel worked;
what it escalated was me.

**Shape of the fix (OPERATOR lane, `24PROVER-P1`): the prover's copy step must carry the untracked working
tree**, not the committed tree — `rsync -a --exclude .git` rather than `git clone`, or explicitly stage the
known live fixtures. **And "unreachable-by-prover" must be justified by a named missing CAPABILITY (no SE, no
signed bundle, no hdiutil) — never by a fixture the box turns out to have.** Note the second-order cost: two
mutant-runner gotchas in my memory say `/tmp` MUST be a `git clone` for `mutants.sh`, so the two requirements
genuinely conflict and Dave should decide which arm gives.

---

## §1 — `24STAGE-P7` (HIGH): the bound is decided on the DESCRIPTOR, but the PATH that obtains it is re-resolved through components nothing re-checks

**Where.** `services/knowledge/staging_shred.go:403` (`sc := scanStagingDir(dir)` — the whole tree is
classified FIRST) × `:406-410` (the destruction loop then re-opens each collected path BY NAME) ×
`services/knowledge/staging_links_unix.go:28` (`destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK`)
× `services/knowledge/seal_db.go:100` (the open) × `:112` (`descriptorRefusal(path, fi)`).

**The property claimed.** `gates/zeroize-staging/CONTRACT.md` §6 obligation 3 — the destruction is BOUNDED by
`dir`. And 24STAGE-P6's fix, in its own words at `seal_db.go:185-189`: *"IT TAKES THE FileInfo OF THE OPEN
DESCRIPTOR, NEVER A PATH, and the signature is the property … so there is no window between the object being
classified and the same object being written."* `staging_links_unix.go:32-33` states it as a closed race:
*"an lstat-then-open is two decisions about two different objects with a window between them, which is the
race obligation 12 exists to close."*

**The effect measured.** `O_NOFOLLOW` constrains only the **final** component of a pathname. Every
intermediate directory component is re-resolved by the kernel at `open(2)` time against whatever the tree
looks like *then*, and `descriptorRefusal` asks only *is this a regular file* and *does it have one name* —
never *is this the object the traversal classified*. `ShredStagingDir` collects the entire tree before
destroying any of it, so for any artefact in a **subdirectory** the window is the whole destruction phase.

Probe: `<staging>/big.bin` (1 GiB, fully allocated, so `overwriteInfeasible` correctly does not refuse it) and
`<staging>/zsub/inner.txt` in a REAL subdirectory. A **separate process** — one `os.Rename` and one
`os.Symlink`, nothing a shell could not do, no privilege — waits for the destruction's first write to
`big.bin` (a state CHANGE, not a completion) and then swaps `zsub` for a symlink out of the root. The victim
outside shares the basename, because the attacker chooses the name inside the staging dir and therefore
chooses what the stale path resolves to.

*Arm A — plant left in place:*

```
watcher: PLANTED /tmp/p42a/staging/zsub -> /tmp/p42a/outside
watcher: victim STILL PRESENT at 69206067 bytes but its head is NO LONGER THE CANARY —
         crypto/rand observed in flight: 13 ca bd 03 6a 9f 94 24 d3 fb 55 8e b2 c4 ad 56
POST: outside victim /tmp/p42a/outside/inner.txt: no such file or directory  <-- GONE
```

The operator's 69,206,067-byte file **outside the staging root** was overwritten with `crypto/rand` — observed
**in flight**, so this is destruction of the bytes, not merely an unlink — and then unlinked. Meanwhile the
refusal `ShredStagingDir` returns says, verbatim: *"it was NOT followed (**whatever is at the far end is
untouched**) and NOT destroyed."* **The far end was overwritten and unlinked. The message is false about the
one fact that matters.**

*Arm C — the plant withdrawn mid-overwrite (the descriptor is already open, so the bytes keep being
destroyed; the stale path now resolves to nothing, the unlink is `ErrNotExist`, and the `Lstat` oracle reads
that as an ABSENCE):*

```
Shred returned after 0.3s: <nil>
StagingHalf.Gone() = (true, <nil>)
POST: outside victim /tmp/p42c/outside/inner.txt: 69206067 bytes, canary present = false
      head: 56dd 1605 414e 6056 3a8a de6a 9932 d8d5
strings | grep -c CANARY-PROVER42  -> 0
strings | grep -c payroll          -> 0
printable-ascii fraction            -> 0.3711   (= 95/256 exactly: uniform random, whole file)
```

**`cryptoshred.Shred` returned `<nil>`. `Gone()` returned `(true, <nil>)`.** The whole 69 MB of the operator's
file is uniformly random. This is **verbatim the 24STAGE-P4 measurement** — recorded at
`staging_shred.go:193-195` as *"ShredStagingDir returned `<nil>`, the operator's file OUTSIDE the staging dir
was overwritten with random bytes, Gone was (true,`<nil>`), and /v1/operator/zeroize answered 200
{"zeroized":true}"* — **reproduced with all six rotations of the containment fix in place and GREEN.**

**What I could NOT break, which is what makes the diagnosis sharp.** The **final** component is genuinely
protected, and I confirmed both arms: swapped for a symlink → `ELOOP` → refused; swapped for a hard link →
`fstat` reports `nlink=2` → refused. **The defect is exclusively in the intermediate components**, and
subdirectory traversal is there by design (`staging_shred.go:308`: *"filepath.Walk, not one ReadDir: a
subdirectory is as durable as the top level"*).

**Why the gate and its mutant both missed it.** Structural, `docs/06` §0: **every gate in both units is a
STATIC FIXTURE.** The tree is built, the destruction runs, the tree is inspected. Eight gate files under
`gates/zeroize-staging` create subdirectories, so the shape is covered — but nothing **mutates the tree while
the destruction is running**. Every `go func` in those gates is a *hang detector*
(`g_stg_terminates_test.go:54`, `seal_db_destruction_bound_test.go:40`), never a mutator. A mutant perturbs
one decision in the product; no single-decision mutation can express "and concurrently, something renames a
directory." The reviewer's model of the code is complete and the missing axis is TIME.

**Reachability / blast radius.** Two production entry points, both through
`StagingHalf`→`ShredStagingDir`: `cmd/scd/main.go:135-136` — the **BOOT SWEEP**, unauthenticated, on **every
boot**, before the registry and before it binds; and `cmd/scd/main.go:320-321` — the zeroize's fourth half,
i.e. `/v1/operator/zeroize`. Precondition: write access to `--provision-staging-dir` concurrent with a
zeroize or a boot — **exactly the precondition this project has already graded HIGH four times**
(24STAGE-P3 symlink, P4 hard link, P5 fifth axis, P6 the destruction's own entry points). The window is not
narrow: it is the entire scan-then-destroy phase, and an attacker widens it at will by planting more or larger
artefacts. Blast radius is any file on the box the appliance's uid can write, destroyed irreversibly with a
clean report.

**Shape of the fix — a property, not code.** *The object the destruction writes must be proven to be the
object the traversal classified, and that proof may not be a re-derived pathname.* Two sufficient forms, for
the reviewer to choose between:
1. **Identity carried across the seam.** `scanStagingDir` records `(st_dev, st_ino)` for every entry it admits
   to `sc.plaintext`; `shredFile` compares the `fstat` of its own descriptor against that pair and refuses on
   mismatch. Minimal, but note the ABA caveat — inode reuse — and that it also wants `st_dev`, which
   `descriptorRefusal` currently does not check at all (the traversal has `filesystemRefusal`; the destruction
   has no equivalent).
2. **Resolution the destruction performs itself.** Walk down from a directory fd captured at scan time with
   `openat(dirfd, component, O_NOFOLLOW)` per component, so no intermediate component is ever re-resolved from
   a string. Stronger, and it closes the ABA case too.

**Anti-vacuity the gate must carry**, or this becomes 24STAGE-P4's refusal used as an excuse: an ordinary
`<staging>/sub/corpus.db` with one name on the root device must still be overwritten, unlinked, and still
report `nil`. **The fixture needs a real concurrent mutation** — that is the axis, and the gate cannot observe
the property without it; a deterministic trigger is available (fire on the first byte-change of a large
earlier artefact, as here, rather than on a sleep). Mutant: *"drop the identity comparison and trust the
collected path"* → RED.

---

## §2 — `24GROUND-P1` (MED, latent): an empty citation grounds a MEASURED claim when an empty id is in the KnownSet

Found while probing tripwire T3 directly rather than through its gates — and it is at the seam that **actually
decides**, which is not the one the contract names.

**Where.** `services/agent/answer.go:68` (`if class == envelope.Measured && len(kept) == 0 { class =
envelope.Ungrounded }` — membership in `known` is the ONLY test a citation faces) ×
`cmd/scd/verbs.go:328` (`known[c.ID] = true`, no non-empty guard) × `services/knowledge/store.go` corpus
schema (`corpus_chunk.id TEXT PRIMARY KEY` — sqlite permits `''`).

**The property claimed.** `docs/00` §3's laundering boundary, and `AssembleAnswer`'s own property 1: *"a
citation to an id outside `known` is a footnote pointing at nothing."*

**The effect measured**, at each layer boundary:

| step | measured |
|---|---|
| schema accepts an empty chunk id | `an EMPTY corpus_chunk.id was ACCEPTED (TEXT PRIMARY KEY permits '')`; 1 row |
| the product's own reader returns it | `Retrieve(text) -> 1 chunks`, `chunk id="" provenance="planted.txt"` |
| `AssembleAnswer` with `known{"":true}` and a Measured claim citing `""` | **whole-answer class = `measured`** (required: `ungrounded`) |

So an answer is presented as **corpus-grounded** while its only footnote is the empty string. The `''` is
kept because `known[""]` is `true`, so `len(kept) != 0`, so the downgrade at `:68` never fires.

**Honest limit on this measurement:** steps 1, 2 and 3 were each EXECUTED, but I did **not** drive them
through one live `verbEngine` end to end. Step 2→3 (`known[c.ID] = true` with no non-empty guard) is READ at
`verbs.go:328`, not RUN. Grade it accordingly.

**Reachability.** Not via the sanctioned ingester: `ingestion/ingest.py:144` sets `id = sha256(chunk_text)`,
always 64 hex chars. It needs a `corpus.db` that ingestion did not write — and the serving process **opens a
FILE** at the staging corpus path (`sealed_open.go:100`, and *"the staged corpus goes live on the next
provisioning boot"*, `provision_ingest.go:25`). That precondition is the 24STAGE family's, established
reachable four times. Hence MED-latent, not HIGH.

**Why the gate and its mutant missed it.** `G12g` (sandbox provenance is computed-only) passes and is right;
the live `G13b`/`G13e` prove the **tier declaration** cannot be swapped. Neither asks whether a citation
*identifier* is well-formed — the id space is assumed to contain only ids. And the function whose whole job is
this decision, `api/grounding/provenance.go:65 CanCiteAs` (*"reports whether material of class src may be
presented in an output claiming class dst"*), **has no production caller and sits on the A03 ledger** — so
the rule is implemented twice more, informally, at `answer.go:68` and `grounding.go:74`, and it is the
informal copies that ship. Re-observed, not re-rowed (this is the standing A03 entry), but it is the
structural reason the defect has somewhere to hide.

**Shape of the fix.** *A citation must be a non-empty identifier, and the id space must not admit one that
is not.* Either reject `''` when building the `KnownSet` (`verbs.go`), or refuse an empty `corpus_chunk.id`
at the store's read boundary, or both. Anti-vacuity: an ordinary sha256 id must still ground a measured claim.

---

## §3 — Standing tripwires, every pass, by execution

| # | tripwire | verdict this pass |
|---|---|---|
| T1 | **the seal fails closed** | **HOLDS.** 3 single-byte tamper offsets (0, mid, last) → all refused (`cipher: message authentication failed`); ZERO-BYTE sealed file → refused (`ciphertext too short`), not read as "nothing sealed"; WRONG key (the zeroize case) → refused. No working plaintext left behind on any refusal. Anti-vacuity arm: an honest reopen restored the canary. |
| T2 | **the sandbox denies network** | **HOLDS by enforcement.** TCP connect → `PermissionError [Errno 1]`; DNS → `gaierror`; `urlopen` → `URLError [Errno 1]`; 40 AF_UNIX sockets under `/var/run` → none connected. Write outside the given dirs → `PermissionError`. Live `gates/L1.2` 9/10 PASS. |
| T3 | **provenance never launders** | **HOLDS — and REACHABLE for the first time since pass 24; see §0.** `gates/L1.3` **13/13 PASS live** (71.6 s) on a real model: `G13b`/`G13e` tier swap refused, `G13d` engine is not a control, `G13k` non-serveable loadout fails closed. My own direct probe at the deciding seam: 10 of 11 launder attempts correctly refused or downgraded (uncited-measured, forged id, empty citation with a clean KnownSet, computed→measured, inferred→measured, both MIXED cases, claimless). One escape → §2. One case where **my expectation was wrong and the product is right**: an unrecognised class (`"t1-verified"`) is refused outright by `envelope.New`, not folded to the floor. |
| T4 | **the record is append-only** | **HOLDS.** Raw DML straight at the sqlite file, bypassing every Go method: `DELETE FROM record`, `UPDATE … SET data`, `UPDATE … SET class='T1'` → all three `constraint failed: record is append-only (docs/02 L2.2)`. `DROP TABLE record` + `DROP TABLE record_anchor` on a KEYED store → **DETECTED**: *"the store is keyed but the record anchor is absent … the authenticated trail was destroyed and reads cold"* (24REC-P3's genesis anchor + `record_keyed` marker doing exactly their job). |
| T5 | **no unauthenticated file read on the loopback API** | **HOLDS.** Real `scd` binary, real ephemeral loopback port: 13 of 14 surfaces → **401**; only `/v1/status`, the documented tokenless carve-out, → 200. Request→resource derivation (24SEC-1's template): **13 hostile tags, 0 escapes** — `..`, absolute paths, NUL, `.`, `//`, 40-deep `../`, `:`-suffix traversal all refused by name; `..%2f..%2f` and `~/.ssh/…` accepted as LITERAL segment names and resolve **inside** the root, which is correct. Anti-vacuity: an ordinary tag resolves. |

### T2b — read containment: `24SBOX-P1` FALSIFIED a TENTH round, with a sharper radius

Not a new row (`24SBOX-P1` is OPEN and un-actioned), but the measurement is worse than previously recorded.
Sandboxed generated code read, by enforcement-that-wasn't:

```
T2b-read-outside     READ-OUTSIDE: SBOXCANARY42-OPERATOR-SECRET
T2b-read-etc-passwd  READ-ETC-PASSWD 9344 bytes
T2b-read-home-ssh    READ-HOME: ['/Users/dave/.ssh/id_ed25519', '/Users/dave/.ssh/id_ed25519.pub',
                                 '/Users/dave/.ssh/config',
                                 '/Users/dave/Library/Keychains/login.keychain-db',
                                 '/Users/dave/Library/Keychains/metadata.keychain-db']
```

**The operator's SSH private key and login keychain are readable from inside the sandbox.** Network is
denied, so this is not direct exfiltration — but `Result.Stdout` is carried into the answer, so the channel
out is the product's own reply.

**And `24SBOX-P2` is CONFIRMED by execution**: the reviewer's gate for this,
`gates/L1.2/g12j_read_contained_test.go` `TestG12j_ReadContainedByEnforcement`, **is RED** — honestly RED,
correctly RED — and it is `//go:build livegate` alone rather than `gate && livegate`, so `just gates` cannot
build it. **That is why the suite reads 50 ok / 1 FAIL while a HIGH finding's own gate is failing.** The
evidence defect and the unfixed finding are compounding: the row has been open ten rounds and the one
observer that would keep it visible is outside the recipe that everybody runs.

---

## §4 — Probe classes run this pass

**New this pass:**
- **Time as the missing axis on a bound** — mutate the filesystem *while* an irreversible destruction is
  running, from a separate process, with the trigger fired on a state CHANGE (first byte-changed in an
  earlier artefact) rather than a sleep or a completion. This is the class that found §1, and it is the first
  concurrency probe in 42 passes; every prior containment probe was a static fixture, exactly like the gates.
- **Path-resolution decomposition** — asking of each component of a pathname separately whether the bound
  covers it, instead of asking of the pathname as a whole. `O_NOFOLLOW` protects one component; the contract's
  prose claims it closed "the window."
- **Three-arm severity laddering on one exploit** (plant left / plant removed after / plant withdrawn
  mid-flight) to find which arm makes the product *report clean*, rather than stopping at the first arm that
  does damage.
- **Probing the seam that decides vs the seam the contract names** — `answer.go:68` rather than
  `CanCiteAs`, chosen *because* A03 says the named one is uncalled.
- **Ill-formed identifiers in an id space** (empty-string citation, and an empty id admitted to the KnownSet)
  rather than wrong-but-well-formed ones.
- **Auditing my own reachability claims against the box** — §0. Should have been run 17 passes ago.

**Repeated:** whole-suite + A03 executed at HEAD, never read from the builder's report; the real `scd` binary
over real HTTP on its real ephemeral port; anti-vacuity arm on every refusal probe; in-package probes to reach
unexported constructors; hostile-input sweep against a request→resource derivation; sandbox enforcement by
effect on real hardware; raw DML/DDL straight at the sqlite file beneath every Go method.

**§4b intent pass: run LIGHT** (full at 39, light at 41). `docs/00` re-read from the file. **No self-drift on
the product's intent** — but §0 IS a drift finding about the prover's own method, which is the thing §4b says
to check first, and it is the first time that check has produced anything. No new OPERATOR drift row; `24INTENT-Q3`
(the boot sweep is automatic, unauthenticated and every-boot, versus `docs/00` §3's *"the only wipe is
operator-initiated"*) is **sharpened again** by §1: the automatic path is now measured destroying data the
operator never pointed the appliance at, which is the third pass in a row that this question has grown teeth.

**Honest coverage note.** §1 is the SIXTH rotation of one diagnosis and it rotates it on a new axis: extension
→ type → inode → filesystem → entry-point → **time**. The five landed bounds are all correct and all
evaluated at a moment that has passed by the time they are relied on. I did not probe the same window on
`shredDBFiles`' fixed sibling names (single component, dir supplied by the operator, so no attacker-controlled
intermediate) or on `ReopenCorpus`. **Still unrun, and pre-registered for pass 43 for the second time:** the
COST axis on the CONSTRUCTION path — `sealed_open.go:100`, `seal_db.go:413`, `:443` read whole artefacts with
`os.ReadFile` and nothing bounds them, and a fatal `runtime: out of memory` is not catchable by `recover()`,
so D4's `attempt()` does not extend to it. I re-read the code and confirmed the shape but did **not** execute
it — READ, not RUN — because §1 and §0 took the pass. It is now one pass overdue.
