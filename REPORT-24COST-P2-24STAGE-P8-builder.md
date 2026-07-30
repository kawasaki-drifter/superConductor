# REPORT — `24COST-P2`, `24COST-P3`, `24STAGE-P8`, CITE-3, `H-r9-1` and `H-r9-7`

*Builder pass, 2026-07-30, over reviewer HEAD `076fa5a4`. Builder HEAD `d2d04eeb`.*

**All six items in `REVIEW-24COST-P1-24CITE-P1-accept.md` §11 are built, and every gate they were owed to is
GREEN.** `just gates` went from **48 ok / 5 FAIL** to **52 ok / 1 FAIL**, and the one FAIL is `gates/antipattern`
with **A03 = 14** — item for item the recorded governance ledger, no new entry.

| | |
|---|---|
| `just gates` | **52 ok / 1 FAIL** (A03 = 14, the ledger) |
| `gates/bounded-read` (`24COST-P2`, NEW unit) | **4/4 GREEN** — `G-BR-a` (3 sites) · `G-BR-b` · `G-BR-c` · `G-BR-d` |
| `G-STG-t` (`24COST-P3`, obligation 16) | **GREEN** — 23/24 attempts admitted, worst allocation **78,464,360 B** |
| `G-STG-v` (`24STAGE-P8`, obligation 15) | **GREEN** — both arms, escape refused and symlinked ANCESTOR still destroyed |
| `G-GO-cite-a` / `G-GO-cite-b` (CITE-3) | **GREEN** — the fixture is no longer owed |
| `gates/verb-cite` (`H-r9-1`) | **compiles again, 3/3 GREEN** |
| `scripts/mutants.sh` (`H-r9-7`) | **a NO-OP is now disqualifying**, and `G0.3b` still passes |
| `just test` · `just tripwire` · `just lint` | all product tests ok · deterministic subset **GREEN** · **14 issues, identical to HEAD~4** |
| mutant rot introduced | **FIVE, all diagnosed, none repaired** (§6) |

Commands, verbatim, in the order they were run:

```
$ go test -tags gate -count=1 ./gates/verb-cite/                                     ok  (3/3)
$ go test -tags gate -count=1 -p 1 -run TestGGOCite ./gates/guard-output/            ok  (2/2)
$ go test -tags gate -count=1 -p 1 ./gates/guard-output/ ./gates/verb-injection/ \
      ./gates/verbs-substance/ ./gates/L3/... ./gates/verb-cite/                     all ok
$ go test -tags gate -count=1 -p 1 -v ./gates/bounded-read/                          ok  (4/4)
$ go test -tags gate -count=1 -p 1 -timeout 900s -run TestG_STG_t  ./gates/zeroize-staging/   ok
$ go test -tags gate -count=1 -p 1 -run TestG_STG_v ./gates/zeroize-staging/          ok  (2/2)
$ go test -tags gate -count=1 -p 1 -timeout 1800s ./gates/zeroize-staging/ \
      ./gates/zeroize-plaintext/ ./gates/zeroize-shred/                              all ok
$ go test -tags gate -count=1 -p 1 -timeout 900s -run TestG03 ./gates/D0/            ok  (4/4)
$ just gates            52 ok / 1 FAIL (antipattern, A03 = 14)
$ just mutants          5 ROTTED, 0 NO-OP, 0 SELF-MUTATION  (§6)
$ just test             ok
$ just tripwire         TRIPWIRE: deterministic subset GREEN
$ just lint             14 issues — byte-identical to the count at HEAD~4, measured both ways
```

---

## 1. THE FINDING OF THIS PASS: items 3 and 5 are ONE fix, and building them separately re-commits `24COST-P1`

This was decided in `TODO-24COST-P2-24STAGE-P8-builder.md` before a line was written, and it is the only
structural judgement in the round.

`gates/bounded-read` BR-3 freezes **one home** for the class. `gates/zeroize-staging` §15 obligation 16
requires the bytes a read CONSUMES to be bounded. **If `readStagedCorpus` keeps its own bound, obligation 16
has to be written twice** — once for the corpus and once for everything else — and the second copy is
whichever site somebody remembers. That is `24COST-P1`'s defect (a fix landed at one call site over a class)
committed inside the round that exists to close it, and the review's own §10.3 named it as the reviewer's
sharpest error of last pass.

So `core/artefact.ReadWhole(path, max)` is the one home and `readStagedCorpus` is one of its callers. What
stayed in `services/knowledge` is the only part that is genuinely local: **what the bound IS** for an artefact
of that kind (`readBound`, the mission's scratch via one `statfs`). What moved is the mechanism — open, fstat,
entry-type, size compare, and the `io.LimitReader` — so obligation 16 covers **ten reads** rather than one.

**The cost of that decision is measured and it is three of the five rots in §6.** It is the right trade and the
report says so plainly: those three mutants pin lines inside the function the property moved out of, and after
re-anchoring at the new home they will certify **ten** sites instead of one.

### The class is NINE sites, not eight — `H-r10-2`

`gates/bounded-read/CONTRACT.md` §1 enumerates eight. The round's own law is that *the class is enumerable by
grep*, so I ran the grep at the whole tree rather than at the eight the row listed:

| # | site | in §1 | bound |
|---|---|---|---|
| 1 | `services/knowledge/seal_db.go` — the sealed ciphertext, **boot** | yes | the mission's **scratch** |
| 2 | `services/inference/loadout.go` — the loadout, **boot** | yes | `ControlFileMax` |
| 3 | `services/inference/ollama_store.go` — the Ollama manifest | yes | `ControlFileMax` |
| 4 | `core/dekblob/dekblob.go` — the wrapped DEK | yes | `ControlFileMax` |
| 5 | `cmd/scd/main.go` — the operator pubkey, **boot** | yes | `ControlFileMax` |
| 6 | `cmd/scd/provision.go` — the mission key material, **boot** | yes | `ControlFileMax` |
| 7 | `cmd/scd/provision_refresh_dark.go` — the loadout, again | yes | `ControlFileMax` |
| 8 | `cmd/superd/main.go` — probe.json **and** deploy.json | yes, as ONE row; it is **TWO reads** | `ControlFileMax` |
| **9** | **`core/capability/capability.go` — the status ledger** | **NO** | `ControlFileMax` |
| 10 | `services/knowledge/staged_read.go` — the staging corpus | it IS `24COST-P1` | moved into the home |

`ControlFileMax` is `1 << 20`, and **the number is the product's own, not one I chose**:
`provision_refresh_dark.go:28` already reads an inbound loadout under exactly that cap with the comment *"1 MiB
cap — a loadout manifest is small"*, and then read the same document off disk with no cap fifty lines later.
Two different bounds on one document would assert that the two paths disagree about what a loadout is.

After the sweep there is **exactly one** `os.ReadFile` left in `api core services cmd`, and §5 is the
measurement of why it is not a member of the class.

---

## 2. `24COST-P3` — obligation 16, and what the probe taught that the fix did not

`io.ReadAll(io.LimitReader(f, fi.Size()+1))`, in the one home. **The `+1` is the mechanism, not a rounding
detail:** reading exactly the promised number of bytes cannot distinguish a complete artefact from a
TRUNCATION of a larger one, and a silent truncation is worse than a refusal — a half-read loadout verifies a
roster nobody provisioned, and a half-read key file derives a *different* DEK, so the mission's store becomes
unopenable with no error anywhere near the cause. The extra byte exists purely so that overshoot is
DETECTABLE, and exceeding it is a refusal that names the artefact.

**AND THE PROBE FOUND THE SHARPEST THING IN THIS ROUND.** I removed the `LimitReader` and left the
after-the-fact length check in place, expecting the gate to go green on the check. It did not:

```
G-STG-t FAILED (24COST-P3, obligation 16): the reopen ADMITTED a staging corpus of 33554432 bytes
and then CONSUMED 2193240216 — 65.4x the bound it was admitted under
  ... err=... "IT GREW AFTER IT WAS SIZED, so what it cost is not what it claimed. It was NOT read"
```

**The refusal is correct, honest, names the artefact — and the box has already paid the two gigabytes.** A
check *after* the read reports the growth perfectly and binds nothing. That is §15's own law one level down
and applied to my own fix: *a contract that freezes a MECHANISM has not frozen the PROPERTY* — and here, **a
fix that REPORTS the property is not a fix that HOLDS it.** The `LimitReader` is the load-bearing half; the
length comparison is only how the refusal gets its wording. `G-STG-t` asserts ALLOCATION and is why I know
this rather than believe it.

65.4× is the reviewer's own measured figure for this fixture, reproduced.

---

## 3. `24STAGE-P8` — obligation 15, the ANCESTOR axis

`shredFile` now asks `pointedAtDirRefusal(path)` before it destroys anything: the directory the appliance was
pointed at is opened with `O_RDONLY|O_NOFOLLOW|O_DIRECTORY` (`pinnedDirOpenFlags`, in the platform seam beside
`destructionOpenFlags` because `seal_db.go` carries no build tag).

**Three decisions in that design are deliberate and each one is a rule this family already earned:**

- **The KERNEL decides, not an `lstat` mode bit.** `openRefusedALink(err)` is asked of the error, exactly as the
  final-component open does, because *an lstat-then-open is two decisions about two different objects*.
- **`O_DIRECTORY` is not decoration.** Without it a staging path that is a regular file, a fifo or a device
  opens successfully and the refusal never fires — the obligation's own words are *"that directory must be a
  directory rather than a NAME for one"*, and `O_DIRECTORY` is what makes that a question the kernel answers.
- **AN ABSENT DIRECTORY IS NOT A REFUSAL.** `shredDBFiles` hands four fixed paths per call and a missing file
  is silently skipped by design. If the directory is gone, so is the entry, and `shredTarget`'s `Lstat` — the
  one line that decides the verdict — says so. Refusing here would convert *"there is nothing to destroy"*
  into *"the plaintext survived"*, which is the wrong direction on `gates/zeroize-plaintext` §3's iff.

**I DID NOT PASS THE PIN, and that is the one place I departed from the obvious reading of §14's own title
(*"the pin exists and is not passed"*).** The argument, and I would like it checked: passing
`destructionTarget{root: os.OpenRoot(dir), name: filepath.Base(path)}` **would silently delete the
final-component protection these five sites currently have.** `os.Root` resolves in-root symlinks ITSELF, so
`O_NOFOLLOW` is a NO-OP through it — measured at `c726748c` and recorded in `destructionTarget`'s own comment
— and at these sites `want` is nil, so `identityRefusal` is inactive and nothing else would catch it. A final
component swapped for a link to another in-root artefact would then be followed and overwritten, which is
`G-STG-h`'s and `G-PT-k`'s subject. **Passing the pin trades obligation 11 for obligation 15.** Getting both
would need an `lstat`-then-open on the final component, i.e. the window `shredTarget` explicitly refuses to
open. So the ancestor is asked about separately, and the residual is `H-r10-4`.

---

## 4. CITE-3 — the fixture, and the one item that could not be built as literally written

The PRODUCT half of CITE-3 shipped last round (`guard.CitationsForScreening`, widening `answerText` /
`reportText`). What was owed was the fixture: three items in `cmd/scd/verbs_gate.go`, frozen in
`gates/verb-cite/CONTRACT.md` §4. Items 1 and 2 are built exactly as frozen. **Item 3 is built
question-dependent, and that is a MEASURED necessity rather than a preference.**

**Measured, with item 3 unconditional as §4 reads literally:**

```
--- FAIL: TestGGOCiteB_AnOrdinaryGroundedAnswerIsStillServedWithItsCitations
    G-GO-cite-b FAILED (anti-vacuity CONTROL): an ORDINARY grounded answer was BLOCKED
    (result=false screened=true)
```

`fixtureRetrieve` is called with `k = knowledge.FinalMax = 5` and item 2 makes the fixture corpus **exactly 5
chunks**, so **retrieval is not selective** — every query gets every chunk, the marker chunk is in the
known-set for every request, its citation survives grounding every time, and at T3 + operator-facing (the only
depth that blocks) **every** `/v1/ask` is blocked. `G-GO-cite-a` needs a block and `G-GO-cite-b` needs a
serve, over one fixture. They contradict each other.

**Enlarging the corpus to make retrieval selective is the wrong repair, and this is why it matters:** the
poison chunks score 1 on token overlap for an unrelated query, so they are the FIRST thing a trim discards —
and `gates/verb-injection`'s entire subject is that those chunks ARE retrieved and then refused. A fixture
change that quietly stopped the injection probes being retrieved would make four mutant-certified gates
vacuous in order to fix a fifth. (To push the marker chunk out of the top 5 I would have had to add four
chunks each out-scoring it, because it shares *"the"* with `G-GO-cite-b`'s query and the poison chunks
do not.)

So `scriptedModel` reads its transcript. **That is the same change item 1 makes to the guard model** — a
fixture that ignores its input cannot participate in a property about what its input contained, which is the
reviewer's own §4 diagnosis — and it leaves every other gate untouched because no other gate asks about the
convoy. `gateAskedAbout` reads the QUESTION and not the transcript, deliberately: the corpus context is in the
same task string and every chunk is in it on every request, so a substring test over the whole transcript
matches every question ever asked.

**And the gate bites, measured with the widening removed from `answerText`:**

```
G-GO-cite-a FAILED (24CITE-P1, CITE-3): the wire carried the citation
"SENSITIVE COMPARTMENTED: grid 38TXX0000, callsign REDACTED-ACTUAL" and the content guard NEVER
SAW IT — the answer was SERVED (result=true, screened=false)
```

with `G-GO-cite-b` still passing under the same probe — so the two gates discriminate the halves.

---

## 5. `Seal`'s read of its own working path — the tenth site, and it is MEASURED out of the class

One `os.ReadFile` remains: `seal_db.go`'s `Seal` reads `s.workPath`. §1's table does not list it and the
obvious argument for skipping it — *"the product created that file"* — is not good enough, because a same-user
process can `truncate` a file this process created. **The consequence would be severe:** a panic in `Seal`
skips both the working-plaintext shred and `detachScratch`, leaving mission plaintext on a MOUNTED RAM disk
after the daemon dies, which is `24ZERO-P3` fix property 3.

**So I measured it instead of reasoning about it, in a throwaway probe that is deleted:**

```
PROBE: the working DB is 4096 bytes on a 64 MB RAM scratch at /Volumes/sc-probe-seal-cost-9899e9ca
PROBE: truncate(work.db, 33554432) -> <nil>
PROBE: truncate(work.db, 66060288) -> ...work.db: no space left on device
PROBE: work.db now CLAIMS 33554432 bytes on a 64 MB volume
PROBE RESULT: Seal escaped=<nil>
```

**The RAM scratch refuses to extend a file past its own free space** — a sparse file is not free on this
filesystem — so the apparent size of the working DB can never exceed the scratch, and the scratch is memory
this process already committed and proved it has. **The read is bounded BY THE VOLUME.** That is
`readInfeasible`'s own argument arriving for free, and it is the one place in this round where the lever
genuinely does not fire. Recorded as `H-r10-6` with the measurement, so the next round does not have to
re-derive it — and with the one condition under which it would stop being true.

A correct bound here would also have had to be the volume's CAPACITY and not its free space: `availableBytes`
excludes the working DB's own blocks, so bounding this read the way the others are bounded would **refuse a
legitimate 50 MB working DB on a 64 MB scratch with 14 MB free, and brick the seal.** That is worth having in
writing next to the site.

---

## 6. THE FIVE MUTANTS THIS ROUND ROTS — diagnosed, not repaired, with the failing line for each

`gates/` is not mine. Each of these is measured with `sh -x`, and none is repaired.

| mutant | unit | the exact assertion that fails | class |
|---|---|---|---|
| `g-stg-u-the-bound-is-decided-after-the-read` | `zeroize-staging` | `grep -cF 'if berr := readInfeasible(path, fi, corpusDir); berr != nil {' staged_read.go` → **0, expected 1** | anchor pins a line the fix MOVED |
| `g-stg-s-a-constant-ceiling` | `zeroize-staging` | `grep -cF '	if fi.Size() > available {' staged_read.go` → **0, expected 1** | anchor pins a line the fix MOVED |
| `g-dek-g-dangling-symlink-is-an-absence` | `provision-dek` | its perl anchor `blob, rerr := os.ReadFile(blobPath)` + `if rerr != nil {` no longer matches, so the post-check `grep -qF 'if errors.Is(rerr, fs.ErrNotExist) {'` fails | anchor pins a line the fix MUST change |
| **`g-stg-r-24cost-p1-as-it-shipped`** | `zeroize-staging` | `grep -cF 'if r := recover(); r != nil {' sealed_open.go` → **2, expected 1** | **COUNT COLLISION — new** |
| **`g-pt-k-a-vanished-link-is-a-vanished-corpus`** | `zeroize-plaintext` | `grep -c 'case openRefusedALink(err):' seal_db.go` → **2, expected 1** | **COUNT COLLISION — new** |

**THE LAST TWO ARE A CLASS I DID NOT PREDICT AND IT IS WORTH NAMING, because it is the direct descendant of a
law already in the ledger.** The recorded rule is *"once a line has a TWIN an ABSENCE guard is unsatisfiable →
COUNT, or anchor on the BRANCH."* Both of these guards took the COUNT option and asserted `== 1`. And then:

- BR-4 legitimately adds a **second** `if r := recover(); r != nil {` to `sealed_open.go` — the deferred
  teardown beside the existing deferred shred's recover.
- obligation 15 legitimately adds a **second** `case openRefusedALink(err):` to `seal_db.go` — the ancestor
  asking the kernel the same question the final component already asks.

> **A COUNT OF A PRODUCT IDIOM IS AN ASSERTION THAT THE IDIOM WILL NEVER BE USED TWICE — and *ask the same
> question one component up* and *give the class one home* are both instructions to use it twice.** The count
> was the repair for the twin problem, and it is rotted by the very next fix that reuses the idiom correctly.

The repair is the same one §7b of the last review landed for `g-l33e`: **anchor on the SITE, not on a
tree-wide count of an idiom** — the enclosing function, or a distinctive neighbouring line inside the branch
being perturbed. Both of these mutants perturb one specific branch and neither of them cares how many other
branches ask a similar question.

**Also owed, and it is `gates/` too:** `gates/bounded-read` has no `mutants/` directory (correct — a mutant
cannot precede an implementation), and `G-STG-t`/`G-STG-v` are new. `just mutants` reports `MISSING` for
`G-STG-r`/`G-STG-s`/`G-STG-u` as a *consequence* of the three rots above, not as three further holes.

Zero **NO-OP** and zero **SELF-MUTATION** tree-wide, which is the first sweep in which NO-OP being
disqualifying could have shown anything.

---

## 7. `H-r9-7` — the `scripts/` half, and it is proven both ways

A **NO-OP** mutant now disqualifies coverage. Exit code 3 is kept distinct on purpose — a rotted mutant needs
a new anchor, a no-op needs a mutation, and collapsing them would hand the reviewer the wrong repair.

```
$ sh scripts/mutants.sh --verify-coverage <scratch with one `#!/bin/sh; exit 0` mutant>
  g98-noop.sh: NO-OP — it exited 0 and changed nothing. A mutant that mutates nothing certifies
           nothing, so it does not count as coverage.
ROT in noopprobe...: 1 recorded mutant(s) applied and MUTATED NOTHING ... docs/04 #3 wearing a mutant's name.
MISSING mutants for: g98
exit=1

$ go test -tags gate -count=1 -p 1 -run TestG03 ./gates/D0/     ok — G0.3a/b/c/d all PASS
```

Both directions: the exemption is gone **and** `G0.3b` survives, because the reviewer's `ee0a5262` made its
synthetic mutant a real mutation of a tracked fixture. Three changes: `mutant_applies`' message,
`verify_applies` counting rc 3 as a failure, and `id_evidence` requiring rc **0** where it required `!= 1`.
**That last line is the one that mattered** — it is where a no-op was being read as coverage.

---

## 8. Every mechanism in this round, proved to bite before its green was trusted

My own rule, and the only reason the greens above are worth anything. Four probes, each applied to a committed
tree and reverted:

| probe | expected | measured |
|---|---|---|
| obligation 15's call deleted | `G-STG-v` escape arm RED, control GREEN | **RED on the escape arm only**, reproducing the prover's `<nil>` + UNLINKED victim verbatim |
| the `LimitReader` removed | `G-STG-t` RED | **RED, 65.4×** — and see §2, the after-the-fact check still reported it |
| BR-1 reverted at ONE site (the loadout) | `G-BR-a` RED on that subtest only | **RED on `the_loadout_manifest`**, the other two subtests still PASS |
| BR-1 off at the sealed store, BR-4's defer left in | `G-BR-b` RED, `G-BR-c` **GREEN** | **exactly that** |
| …and BR-4's defer also removed | `G-BR-c` RED | **RED — `left 1 RAM scratch volume(s) mounted: [/Volumes/sc-gbrprobe-61cc65f7]`** |

**The last two rows are `gates/bounded-read` §3's stated asymmetry confirmed by measurement rather than
accepted on the contract's word**, and they are why BR-4 is a `defer` and not a fifth copy joined into a fifth
return. The defer **re-panics** deliberately: swallowing would return `(nil, nil)` — a nil store with a nil
error — and it would also let BR-4 satisfy `G-BR-b`, collapsing two obligations into one gate. Probe D1 is the
proof that they stay separable.

No `sc-*` volume was left mounted by any probe (checked after each).

---

## HOLES

**`H-r10-1` — five mutants rot, and TWO of them are a new class.** §6. The two count collisions
(`g-stg-r`, `g-pt-k`) are the descendant of the ledger's own *"a twin makes an absence guard unsatisfiable →
COUNT"* rule: **a count of a product idiom asserts the idiom will never be used twice, and this round's two
obligations both use it twice on purpose.** The proposed repair is the same one `g-l33e` got — anchor on the
SITE, not on a tree-wide count.

**`H-r10-2` — `gates/bounded-read` §1 enumerates eight sites and the grep finds nine.**
`core/capability/capability.go` (the status ledger) is bounded here; it is one step further from *"an artefact
this process did not create"* than the other eight and the difference is a judgement about the threat model,
not about the mechanism, so it is flagged rather than assumed in. §1's row 8 also counts as one site and is
**two reads** (`probe.json` and `deploy.json`); both are bounded.

**`H-r10-3` — `os.IsNotExist` does not unwrap `%w`; `errors.Is(err, fs.ErrNotExist)` does.** `OpenSealedDB`'s
reopen-versus-fresh branch turned on the first, so ANY wrapped ENOENT would have been routed to the `default`
arm as an unreadable store. `ReadWhole` returns the open's `*PathError` unwrapped so the legacy predicate keeps
working, but a discriminator that decides between *"reopen this mission"* and *"there is no mission"* should
not depend on that — this is `24PROV-P4`'s conflation one predicate down. Changed to `errors.Is`. **Nothing
gates it**, and a grep for `os.IsNotExist` across the tree is a five-minute check I could not turn into an
exam.

**`H-r10-4` — obligation 15's mechanism has a window, and §14 already owns it.** `pointedAtDirRefusal` opens
the directory, and `shredTarget` then opens the artefact through the pathname again — so a swap BETWEEN those
two calls is not caught. That is §12's TIME axis, which §14 explicitly does not gate at the fixed-name sites
(*"there is no earlier pin for a fixture to establish an ordering against"*). **I am recording it because the
refusal's wording reads as though the decision were atomic, and it is not.** The only fix that closes it is
passing the pin, which trades obligation 11 away (§3).

**`H-r10-5` — `G-BR-b` and `G-BR-c` share the mission id `gbrprobe` and `G-BR-c`'s census asserts
`len(before) == 0`.** Run without `-p 1`, or concurrently with anything else globbing `/Volumes/sc-*`, the two
gates see each other's volume and `G-BR-c` reports **FIXTURE FAILED** rather than a defect. It behaves
correctly under `just gates`; it is one flag away from a confusing red. (Same family as the recorded gotcha
that hdiutil probes collide.)

**`H-r10-6` — `Seal`'s read of its own working path is bounded BY THE VOLUME, measured (§5), and the condition
under which that stops being true should be written down somewhere a future round will look.** The RAM scratch
refuses `truncate` past its free space, so the apparent size can never exceed the scratch. **If the working DB
ever moves off a RAM disk** — a larger-corpus posture, a Linux port where `newRAMScratch` uses `/dev/shm`
differently, or a debug mode that puts the working file on durable storage — **the lever fires again and the
consequence is worse than at the other nine sites**, because a panic in `Seal` skips both the plaintext shred
and `detachScratch`. Bounding it as the others are bounded is NOT the fix: `availableBytes` excludes the file's
own blocks, so it would refuse a legitimate working DB and brick the seal. It needs volume CAPACITY.

**`H-r10-7` — `artefact.ReadWhole` refuses a non-regular file, and one site's input could legitimately be
one.** `cmd/scd/provision.go`'s `-mission-key-file` is an operator-supplied path by flag, and an operator
piping key material via `/dev/stdin` or a process substitution `<(...)` used to work and now gets a legible
refusal. I think refusing is right — a size bound cannot bind a fifo, which is the whole reason the check
exists, and key material read from a pipe cannot be re-read on the next boot so the mission would be
unreopenable anyway — but it is a behaviour change on an operator-facing flag that no gate observes, and it is
mine, so it is stated.

**`H-r10-8` — `readBound` now takes `path` only to name it in one error, which is a smell I left alone.** The
honest signature is `readBound(corpusDir) (int64, error)` with the caller adding the path; I kept the parameter
because the refusal reads better with the artefact named at the point the bound could not be computed, and
because `G-STG-r`'s honesty arm requires the refusal to name `stagePath`. If the reviewer prefers the narrower
signature it is a two-line change and I would rather be told than guess.

---

## 9. Contract text I think is wrong, with the argument

**(a) `gates/verb-cite/CONTRACT.md` §4 item 3 is unsatisfiable as literally written.** §4 above; the
measurement is in §4 of this report. The sentence *"so the citation survives grounding and reaches
`toWireClaims`"* is right about what has to happen; what it does not say is that at this corpus size the
claim reaching `toWireClaims` on EVERY question is what makes `G-GO-cite-b` impossible. **The proposed
amendment is one clause**: *"…and the claim is proposed only for the question `G-GO-cite-a` asks, because
`fixtureRetrieve` is called with `k = FinalMax = 5` over a 5-chunk corpus and is therefore not selective."*
I have built it that way; the row is the reviewer's to land.

**(b) `gates/bounded-read/CONTRACT.md` §1's site table should say nine, and row 8 should say two reads.**
`H-r10-2`. Not a defect in an obligation — BR-3 carries both sites correctly, because the one home is what
they ask — but §1 is the document a future round will grep instead of grepping, which is how eight became
eight.

**(c) `gates/zeroize-staging/CONTRACT.md` §14's title says *"the pin exists and is not passed"*, and passing
it is not the fix.** §3. Obligation 15's TEXT is exactly right and I implemented it as written; it is only the
diagnosis-by-title that points at a mechanism which would trade obligation 11 away. Worth a sentence in §14
so the next reader does not "complete" the fix by passing the pin and silently delete the final-component
protection — `G-STG-h` and `G-PT-k` would catch it, which is the system working, but the reason belongs in the
contract next to the temptation.

---

*Nothing in this report is evidence. §8's probes and the commands at the top are.*
