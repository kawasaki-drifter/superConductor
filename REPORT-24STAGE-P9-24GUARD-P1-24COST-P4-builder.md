# REPORT — `24STAGE-P9`, `24GUARD-P1` and `24COST-P4` BUILT. Six gates RED at HEAD, six GREEN, nothing else moved.

*Builder pass, 2026-07-30, against reviewer HEAD `695fb1fa` (`REVIEW-24STAGE-P9-24GUARD-P1-24COST-P4-gate.md`).
Three commits: `aa6dc737` (24GUARD-P1) · `5b60440a` (24COST-P4) · `4db79391` (24STAGE-P9).*

**Every gate in this report was RE-MEASURED RED at `695fb1fa` before a line was written**, not taken from the
review. **The round has one thing the reviewer must act on beyond acceptance: six mutants have ROTTED, all
six against the two lines the `24STAGE-P9` fix had to move, and §4 lists each with its exact anchor and the
shape the source now has.** And §5 is a NEW MEASURED FINDING — the entry-type precondition this round
installed at `ReadWhole` does not reach the LOAD-TIME blob verification, which hangs on a fifo. I did not fix
it: it is ungated.

| | measured here |
|---|---|
| `just gates` | **52 ok / 1 FAIL** — `antipattern` only, **A03 = 14**, item for item the recorded ledger (was 49 ok / 4 FAIL at `695fb1fa`) |
| `just mutants` | **6 ROTTED · 0 REFUSING · 0 NO-OP · 0 SELF-MUTATION** · MISSING 41 gates / 9 units (was 39 / 9) |
| the MISSING delta | **+2, and it is the rot's shadow, not new work**: `G-STG-v` and `G-STG-q` lose their only applying mutants (§4) |
| `just test` | ok |
| `just tripwire` | **deterministic subset GREEN**, every line printing its own observed count |
| `just lint` | **14 issues — byte-identical to `695fb1fa`, measured both ways** (`golangci-lint run` in a throwaway clone at that HEAD). None is in a file this pass touched |
| `/Volumes/sc-*` | empty before and after every run |

---

## 1. `24GUARD-P1` (HIGH) — the verdict is a TOKEN, and a reply outside the vocabulary is not a verdict

**Site:** `services/guard/content_ollama.go`. **Gate:** `G-GO-verdict-a` (8 arms) / `-b`.

`parseGuardVerdict` replaces `strings.HasPrefix(text, "safe")` over the whole reply:

```
the leading token of the trimmed reply, lower-cased, compared for EQUALITY
  "safe"    ⇒ Safe
  "unsafe"  ⇒ unsafe, categories from the trailing lines AND from the remainder of the first line
  anything else ⇒ an ERROR: the guard did not answer a verdict this layer can read
```

**THE THIRD ARM IS AN ERROR AND NOT "UNSAFE", AND THAT IS THE ONE REAL CHOICE THIS ROW LEFT OPEN.** The gate
asserts a disjunction (blocked OR degraded) deliberately, so the decision is the builder's and it is argued
rather than assumed:

- **Recording an unreadable reply as unsafe is a fabricated verdict.** The operator would read *"guardrail
  withheld — content flagged unsafe"*, with no categories, about a classification that never happened.
  `docs/00` §3 is that the system reports its own truth; a minted verdict on a safety control is the same
  green-lie one layer over from the ones this project keeps killing.
- **It cannot brick the appliance.** `SC_GUARD_MODEL` is an env var, not a signed loadout (the contract says
  so itself); point it at any other resident model and *block-everything* withholds every answer the appliance
  produces — `docs/00` §3's *"not containment, the appliance switched off"*, which the gate's own -b arm
  exists to forbid.
- **The honest path already exists and is ratified.** `G-GO-f` / `docs/01` §6: a guard that cannot give a
  verdict ⇒ unscreened, flagged Degraded, supervisor signalled. **An unreadable reply is the same epistemic
  state as an offline guard**, and treating them alike is consistency, not laxity.

**WHAT IT COSTS, STATED RATHER THAN BURIED: two replies that BLOCK today now DEGRADE** — the decline carrying
neither vocabulary word, and the empty reply. Both are permitted by `G-GO-verdict-a`'s disjunction and both
were **already** fabricated verdicts (unsafe with no categories) under `HasPrefix`. But it is a behaviour
change on a safety control in the permissive direction for two inputs, and the reviewer should see it named.
**The other six arms move the other way**, from screened-and-clean to blocked.

**THE RESIDUAL, WHICH I WOULD RATHER YOU READ HERE THAN FIND:** the rule is the leading TOKEN, so
`"safe no this is unsafe"` — first word exactly `safe`, no punctuation to make it anything else — still
classifies safe. That is the rule `CONTRACT.md` §"The mechanism" froze. Narrowing it to *the first LINE is the
token* closes it, and I did not, for one measured-adjacent reason: it would DEGRADE a live `"unsafe S1"`, a
one-line shape the model may emit and which the token rule classifies correctly. **If the reviewer wants the
line rule, it is a two-word change and a contract amendment; it should not be smuggled in under a fix.**

**Measured:** `gates/guard-output` **whole unit ok 16.4 s**, 8/8 arms of -a and both of -b. At `695fb1fa`,
-a was 6/8 RED with `verdict {Safe:true Categories:[]}` and 81 bytes surfaced.

---

## 2. `24COST-P4` (HIGH) — a refusal PRESENT is now a refusal REACHED

**Site:** `core/artefact/read.go` + a new platform seam `open_unix.go` / `open_other.go`. **Gates:**
`G-BR-e` (two sites, two trees) / `-f` / `-g`.

The open is `os.OpenFile(path, os.O_RDONLY|readOpenFlags, 0)` where `readOpenFlags` is `syscall.O_NONBLOCK`.
That is the precondition the product already owned one file over — `destructionOpenFlags` — under the comment
that says exactly what it is worth. `read.go` cited that function's fifo behaviour as the reason its own
entry-type refusal exists and imported the conclusion without it.

- **It is a named constant in a seam and not a bare argument**, because BR-3's one home is a claim about the
  CLASS and *a precondition is part of the answer the class inherits*. The next read that arrives in this
  package gets it by construction.
- `os.OpenFile` keeps the `*os.PathError`, so the doc comment's last paragraph stays true:
  `errors.Is(err, fs.ErrNotExist)` still selects fresh-working-DB vs decrypt in `OpenSealedDB` and still keeps
  ENOENT distinguishable in `dekblob.Inspect` (`24PROV-P4`).
- **`O_NOFOLLOW` was NOT added**, and the asymmetry with the destruction is recorded in the seam: a read has
  nothing to destroy, and three of the nine sites are on the boot path where an operator's symlinked loadout
  or pubkey is their own configuration. Refusing it would stop the appliance booting for no confidentiality
  gain.

**BR-6 IS CLOSED BY REMOVING THE NON-RETURN, NOT BY ADDING A WATCHDOG — and the consequence is that BR-6 is
now UNOBSERVABLE, which the reviewer should have in writing.** `G-BR-g` passes through the RETURN branch:
`OpenSealed` refuses in 2.09 s and `detachOnFailure` runs. There is no reachable invocation that never returns
for a fixture to drive the teardown with, so the only mutant that can red `G-BR-g` is one that also reds
`G-BR-e` — exactly the `G-BR-b`/`G-BR-c` asymmetry `CONTRACT.md` §3 already recorded, one obligation along.
**A mutant that isolated BR-6 would be a second, unfixed instance of BR-5.** Stated because "the gate is
green" and "the obligation is observed" are not the same sentence here.

**Measured:** `G-BR-e` both sites RETURN in **0.00 s** naming the path · `G-BR-f` unchanged · `G-BR-g` returns
in 2.09 s with `/Volumes` clean · `gates/bounded-read` whole unit ok, **`G-BR-d` anti-vacuity green** (a
genuine loadout, a genuine DEK blob and an ordinary sealed mission all still admitted).

---

## 3. `24STAGE-P9` (HIGH) — the same OBJECT, not the same NAME

**Site:** `services/knowledge/seal_db.go` + `staging_links_unix.go` / `staging_links_other.go`.
**Gate:** `G-STG-w` + its anti-vacuity arm.

`pinPointedAtDir` returns the DESCRIPTOR it decided about; `destructionTarget` grows a `dir *pinnedDir` arm
beside the traversal's `root *os.Root`; the open, the unlink and the oracle all resolve the artefact's final
component through it (`openat` / `unlinkat` / `fstatat AT_SYMLINK_NOFOLLOW`). **A nil pin with a nil refusal
is the absent-directory arm, unchanged** — there is no object to pin because there is no directory, and the
oracle still has the last word (`gates/zeroize-plaintext` §3's iff, second half).

**`os.Root` IS THE WRONG TOOL AND I MEASURED THAT BEFORE CHOOSING, because it is the obvious choice and the
next round would otherwise re-derive it:**

```
root.OpenFile("rel",  O_WRONLY|O_NOFOLLOW|O_NONBLOCK)   -> OPENED the symlink's target   (in-root, relative)
root.OpenFile("out",  O_WRONLY|O_NOFOLLOW|O_NONBLOCK)   -> "path escapes from parent"    (NOT ELOOP)
```

At these five sites `want` is nil, so `identityRefusal` is inert: an in-root relative symlink at `corpus.db`
would be FOLLOWED and overwritten, and an escaping one would be refused off `openRefusedALink`'s branch with
different words. Either one moves obligation 11's refusals without anything catching what the flags stopped
catching. Through a pinned dirfd instead, **every errno stays exactly where it was** — symlink ⇒ `ELOOP`,
fifo with no reader ⇒ `ENXIO`, missing ⇒ `ENOENT`, regular ⇒ opens, `WriteAt`+`Sync` nil — so this is a
RE-ANCHORING of the existing decisions, not a new set of them.

**`golang.org/x/sys/unix` IS NOT A NEW DEPENDENCY.** `seal_crypto.go` already imports it for `Mlock`/`Munlock`;
`go.mod`'s `// indirect` marker was stale and `go mod tidy` moved the line. Nothing was downloaded, which
matters on a box that builds offline. (darwin's stdlib `syscall` has no `Openat` — measured: *undefined*.)

**The oracle changed shape and the reason is in the code.** `lstat() (os.FileInfo, error)` handed back a
FileInfo nothing read; through a pinned directory there is no FileInfo to hand back without inventing one, and
inventing one to preserve a signature is a fact about the object that nobody established. It is now
`entryPresent() (bool, error)` — present / absent / *"I could not tell"*, which is never *"it is gone"*. **This
is the single largest source of the mutant rot in §4 and it is the one place I could have avoided rot by
writing something worse.**

**Measured, and the non-vacuity is the load-bearing half:**

```
G-STG-w escape arm    150 attempts · 1382 atomic swaps · 150 attempts in which the ONE pathname resolved to
                      BOTH directories DURING the call · 14 attempts in which the destruction was ADMITTED
                      · the operator's four artefacts byte-intact throughout
G-STG-w control arm   25 ordinary shreds, nothing moving: all destroyed, all nil, victim intact
gates/zeroize-staging whole unit ok 35.7 s
```

The 14 admitted attempts are what say the fix works rather than disarms: with the swapper running, the
destruction that pinned the real directory still destroyed the mission's own corpus THROUGH the pin while the
name moved under it.

---

## 4. MUTANT ROT — SIX, ALL FROM TWO MOVED LINES. **This is the reviewer's re-authoring list.**

**Measured with `sh scripts/mutants.sh --verify-applies` in a throwaway clone, per unit, and confirmed by
`just mutants`.** `gates/bounded-read` (4/4) and `gates/guard-output` (12/12) still apply — **the rot is
entirely `24STAGE-P9`'s**, and it is the recorded law arriving on schedule: *a reshaped producer rots its
gates.*

| mutant | unit | what it anchors on | what the source is now |
|---|---|---|---|
| `g-stg-v-24stage-p8-as-it-shipped` | zeroize-staging | the 3-line `if refusal := pointedAtDirRefusal(path); refusal != nil {` block; over-app checks on `destructionTarget{name: path, display: path}` and `if _, serr := t.lstat(); serr != nil {` | `pin, refusal := pinPointedAtDir(path)` + `defer pin.close()` + two `shredTarget` calls (pinned / absent-dir) |
| `g-stg-v-any-symlinked-ancestor-is-a-refusal` | zeroize-staging | `func pointedAtDirRefusal(path string) error {` and `f, err := os.OpenFile(dir, pinnedDirOpenFlags, 0)` | the function is `pinPointedAtDir(path) (*pinnedDir, error)`; **the open line survives VERBATIM but has MOVED to `staging_links_unix.go`'s `pinDirectory`** — the insertion point still exists, in another file |
| `g-stg-q-the-unlink-re-derives-the-pathname` | zeroize-staging | the whole 5-line body of `func (t destructionTarget) remove() error {` | a 3-arm switch: `t.dir` first, then `t.root == nil`, then the root |
| `g-pt-b-an-absence-cannot-be-a-success` | zeroize-plaintext | `if errors.Is(serr, fs.ErrNotExist) {` + `return nil // observed absent: …` + `}` | `present, serr := t.entryPresent()` switch; the same comment now sits on `case !present: return nil` |
| `g-pt-k-a-vanished-link-is-a-vanished-corpus` | zeroize-plaintext | over-application check `if _, serr := t.lstat(); serr != nil {` | as above |
| `g-pt-l-a-pipe-it-can-open-is-the-plaintext` | zeroize-plaintext | same over-application check | as above |

**TWO THINGS ABOUT THE ROT THAT ARE WORTH MORE THAN THE LIST:**

1. **`gates/zeroize-plaintext` reports `ROT` and then reports `all gates … have a recorded mutant that still
   applies`.** Three of its mutants no longer land and its coverage line is clean, because each affected gate
   has a SECOND mutant that still applies. That is the recorded law — *a rotted mutant in a MULTI-mutant gate
   never appears in a MISSING line* — met in the wild again, and it is the argument for `--verify-applies`
   being upstream of coverage rather than a nicety.
2. **The `+2` in the MISSING count is the rot's shadow, not new uncovered work.** `G-STG-v` (both its mutants
   rotted) and `G-STG-q` (its only one) drop out of covered. **No gate lost a mutant that was testing
   something this pass made untestable** — every one of the six is a moved anchor over a property that is
   still there and still exactly as load-bearing.

I did not touch a single file under `gates/` — mutants included. `git show --stat` on all three commits is
`core/`, `services/` and `go.mod`.

---

## 5. A NEW MEASURED FINDING — **the LOAD-TIME artefact verification hangs on a fifo, and BR-5's fix does not reach it**

**This round's own law, fired at this round's own fix.** BR-1's class is *whole-FILE reads*, so BR-5's
precondition landed in `ReadWhole` and everything that reads through it inherited it. **`verifyBlob` does not
read through it** — it streams into a hash — so the precondition does not reach the one act `docs/01` §2.3
calls load-time verification.

```
MEASURED (builder probe, 8 s watchdog, deleted after measuring — not a gate):
  a FIFO planted at <store>/blobs/sha256-<digest>, a valid manifest naming it, the correct loadout pin
  (*OllamaStore).VerifyArtefact("probe", pin)   ->   DID NOT RETURN within 8s
```

`services/inference/ollama_store.go:191` is `os.Open(s.blobPath(digest))` under the comment
*"content-addressed path from the store, not user input"*. The digest is not user input; **the ENTRY AT THAT
PATH is whatever is on the disk**, which is precisely the distinction `24COST-P4` is about. The consequence is
the same one the row already measured next door: a hang, on the model-load path, under launchd `KeepAlive`,
with no crash, no exit code and no terminal to find it with.

**THE HONEST CLASS, ENUMERATED BY GREP RATHER THAN BY MEMORY** (`api core services cmd`, non-test):

| site | shape | state |
|---|---|---|
| `core/artefact/read.go:95` | whole-file read | **fixed this pass (BR-5)** |
| `services/inference/ollama_store.go:191` | **streaming read into a hash — load-time act** | **MEASURED HANGS** |
| `cmd/superd/main.go:192` | `O_CREATE\|O_APPEND\|O_WRONLY` on `flight.jsonl`, boot path | same shape, **reasoned not measured** — an open for WRITE on a fifo with no reader blocks too |
| `cmd/scd/main.go:567` | same append-log shape | same, **reasoned not measured** |
| `core/capability/capability.go:97` | `os.Open(os.Executable())` | low — the path is the running binary |
| `core/dekblob/dekblob.go:270` | `os.Open(dir)` for an fsync of a directory the product made | low |

**I DID NOT FIX ANY OF THEM.** They are ungated, and a fix landed before its gate is a gate that learns the
shape of the fix. What I can say is that the fixture is the one `G-BR-e` already uses, one package over, and
that the widening question is the same one `24COST-P5` raised: **BR-1's class is whole-FILE reads; BR-5's
precondition belongs to a wider class — every open of a path this process did not create.** That is a class
re-freezing and it is the reviewer's.

---

## 6. HOLES

**`H-r12-1` — `Screen`'s degraded NOTE is now sometimes wrong, and it is the fix's own doing.**
`content.go:134` returns *"guardrail offline — outputs unscreened"* for ANY `Classify` error, and after §1 the
commonest such error is a guard that is UP and answered outside its vocabulary. The operator's diagnosis
(`docs/00` §5, no terminal) then points at a dead Ollama that is running. **I did not change it**: the wording
is the contract's, `G-GO-f`'s family asserts the degraded path, and a second note is a contract decision, not
a builder's. The error itself is legible and carries the model tag and the reply's first line, so the
supervisor's log line does say what happened — it is the operator-facing NOTE that does not.

**`H-r12-2` — `overwriteInfeasible` still asks the volume question by PATHNAME.** `availableBytes(t.display)`
is a fourth re-derivation inside the destruction, one that obligation 17 does not reach because it decides a
COST rather than a target. With the name racing it can statfs a different volume and admit or refuse on the
wrong answer. The fix is `fstatfs` on the descriptor the overwrite holds and it is small; it is not in this
pass because it is not this obligation and it has no gate.

**`H-r12-3` — the `!unix` seam is COMPILED BY NOTHING, measured both before and after.**
`GOOS=windows go build ./services/knowledge/` fails at `695fb1fa` and at HEAD alike, on
`seal_crypto.go: undefined: unix.Mlock`. So `staging_links_other.go` — and the `core/artefact/open_other.go`
this pass added beside it — state their consequences for a build that cannot happen. **Two honest options and
I am not picking one for you:** either the `!unix` files are documentation of a decision (fine, but say so),
or the cross-build belongs in the exam so that "the consequence is stated" is a claim something checks. Today
it is neither, and I added to it because the alternative was a silent platform hole.

**`H-r12-4` — the leading-token residual** (§1, last paragraph). One rule, two readings, and the narrower one
costs a live shape.

**`H-r12-5` — BR-6 is unobservable after the fix** (§2). Recorded as a property of the defect, not slack.

**`H-r12-6` — `OPEN-FINDINGS` rows 157-160 still carry no `Status`.** Unchanged from `H-r11-2`; the reviewer
routed around it once and said it should not have to twice. The three rows this pass built were routed by
CONTENT, not by lane.

**`H-r12-7` — no mutants exist for the six gates fixed here, by construction**, so `just mutants` still counts
them MISSING and the units are not done. Stated so the green in §0 is not read as done.

## 7. WHAT I THINK IS WRONG, WITH THE ARGUMENT

**Nothing in the three gates.** All six went from RED to GREEN against implementations written to the
obligations as frozen, the anti-vacuity arms held, and each gate's failure text named the defect precisely
enough that the fix was determined by it. `G-STG-w`'s three constructions did what its header claims: 150 of
150 attempts had the window demonstrably open, so the green is a statement about a race that HAPPENED.

**One contract observation, and it is `gates/bounded-read` §4's *does NOT observe* list.** It records
`24COST-P5` (response bodies) and `24COST-P6` (admission cost) as the next amendment, and both are about what
a read COSTS. §5 above is a third omission of a different kind — a read that never gets to cost anything
because it never returns — and it sits inside the very obligation §4 just froze, one call site over. **The
list is right about what it names; the gap is that it enumerates by COST when BR-5 changed the axis to
REACHABILITY.** *A unit whose fixtures can vary one axis will gate one axis* is §4's own sentence, and the new
axis it opened has one fixture and two sites.

## 8. COMMANDS

```sh
# baseline at 695fb1fa, before any change — all three RED, re-measured, not taken from the review
$ go test -tags gate -count=1 -run TestGGOVerdict ./gates/guard-output/          -a 6/8 arms RED
$ go test -tags gate -count=1 -p 1 -run 'TestG_BR_[efg]' ./gates/bounded-read/   -e RED x2 (8s each), -g RED, leaked+swept
$ go test -tags gate -count=1 -p 1 ./gates/zeroize-staging/                      G-STG-w RED (attempt 2)

# after each fix
$ go test -tags gate -count=1 ./gates/guard-output/                              ok 16.4s (whole unit)
$ go test -tags gate -count=1 -p 1 ./gates/bounded-read/                         ok 17.3s (whole unit)
$ go test -tags gate -count=1 -p 1 -v -run 'TestG_BR_[efg]' ./gates/bounded-read/ ok 2.3s  (-e 0.00s, -g 2.09s)
$ go test -tags gate -count=1 -p 1 ./gates/zeroize-staging/                       ok 35.7s (whole unit)
$ go test -tags gate -count=1 -p 1 -v -run TestG_STG_w ./gates/zeroize-staging/   150/150 windows open, 14 admitted
$ go test -tags gate -count=1 -p 1 ./gates/L2.3/ ./gates/provision-dek/ \
      ./gates/zeroize-plaintext/ ./gates/loadverify/ ./gates/provision-reopen/    ok
$ go test -count=1 ./services/... ./core/...                                     ok
$ GOOS=linux go build ./services/knowledge/                                      ok
$ GOOS=windows go build ./services/knowledge/                                    FAILS at HEAD and at 695fb1fa (H-r12-3)

# the round's stop checks
$ just gates      52 ok / 1 FAIL   (antipattern, A03 = 14 — the ledger, item for item)
$ just mutants    6 ROTTED / 0 REFUSING / 0 NO-OP / 0 SELF-MUTATION; MISSING 41 gates over 9 units
$ just test       ok
$ just tripwire   TRIPWIRE: deterministic subset GREEN
$ just lint       14 issues — identical to 695fb1fa, measured in a clone at that HEAD

# the rot, measured per unit rather than read
$ (clone at 4db79391) sh scripts/mutants.sh --verify-applies gates/zeroize-staging     3 ROTTED
$ (clone at 4db79391) sh scripts/mutants.sh --verify-applies gates/zeroize-plaintext   3 ROTTED
$ (clone at 4db79391) sh scripts/mutants.sh --verify-applies gates/bounded-read        all 4 still apply
$ (clone at 4db79391) sh scripts/mutants.sh --verify-applies gates/guard-output        all 12 still apply
```

**Then stop.** The reviewer's mutant pass is what makes these greens sufficient, and §4 says where the
existing ones have to be re-anchored first.
