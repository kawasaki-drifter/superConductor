# REVIEW r59 — the owed mutant, the arm that observes destruction, and eight rotted mutants re-authored

**HEAD at start:** `002046f1` · **HEAD at end:** see §7 · branch `main`, tree clean at both ends.
**Directed by:** `REPORT-TRACKB-SEAL-S2.md` (its four `## HOLES`, all resolved below) and three `OPEN ·
REVIEWER` rows filed by prover pass 92 at `002046f1` — `24SPILL-P18` (HIGH, tripwire-class), `24REST-P1`
(MED), `24REST-P2` (LOW).

**Phase.** Two at once, which the protocol allows and this round needed: **§3 ACCEPTANCE** for
`gates/scan-destination` (green 4/4, `G-CELL-b`'s mutant MISSING and — since `da262d3c` — writable), and
**§4 GATE THE NEXT UNIT** for the three prover rows, which are one defect at one seam.

---

## 1. `gates/scan-destination` — ACCEPTED, 4/4

### 1.1 The owed mutant

`gcell-b-the-third-reader-goes-back-to-int64`. `Store.Query`'s `var seq intCell` → `var seq int64`. One
word; `seq` is only ever used as `%d` in the unmarshal error, so the product compiles and the record reads.

**It is not a hypothetical defect: it is what the tree shipped until `da262d3c`, yesterday.** `85ccaf3b`
routed the record path's stored cells through `intCell` at `walkChainFrom`, `carryRecord` and both anchor
reads — and stopped at the file boundary. This reader lives in `store.go`, and it stayed a `*int64` through
a fix, a report and a review that each believed the class had been swept.

```
$ sh scripts/mutants.sh --apply-all gates/scan-destination
  gcell-a-a-column-that-reads-as-a-flag.sh: RED                    (GREEN before the mutation)
  gcell-b-the-third-reader-goes-back-to-int64.sh: RED              (GREEN before the mutation)
  gcell-c-a-scanner-that-delegates-to-database-sql.sh: RED         (GREEN before the mutation)
  gcell-c2-a-new-exported-read-nobody-drives.sh: RED               (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**And the claim in the mutant's own header was MEASURED, not reasoned** — the half that makes the widening
load-bearing rather than decorative:

```
$ sh gates/scan-destination/mutants/gcell-b-the-third-reader-goes-back-to-int64.sh
$ go test -tags gate ./gates/scan-destination/ -run TestGCELLa
ok  	superconductor/gates/scan-destination	0.216s        ← G-CELL-a GREEN over a disclosed cell
```

`G-CELL-a`'s census asks its question only of functions whose SQL names a CORPUS table; `Store.Query`
selects from `record`. Run this mutant against `a` and the unit reports clean. That is the entire reason `b`
exists, and it is now certified rather than argued.

**`gates/scan-destination` is DONE.**

### 1.2 `H-S2-1` — the builder was right, and this is the round's most important correction

The contract, `REVIEW-r58` §2.3, and `G-CELL-b`'s own failure text all said the same thing:

> *"`cmd/scd/worthalook.go:36` is the **only** production caller of `Store.Query`, and it **drops** the
> error … so nothing composed here reaches a channel today."*

`cmd/scd/main.go:719` (`handleTransparency`) is a second caller and does `http.Error(w, err.Error(), 500)`.
The builder measured it through `httptest` against a real store — status 500, body `knowledge: query: sql:
database is closed` — rather than reading it.

**That sentence is mine.** I wrote it at r58 while authoring the gate, and I computed a severity bound from
an enumeration of callers that `grep -rn '\.Query(' cmd/ services/ api/` falsifies in one line. The verdict
it supported (rule finding, not live spill) survives — but on the SCHEMA, which the builder also measured
(`record.seq` is a rowid alias; an INSERT of a corpus-shaped string returns `datatype mismatch (20)`), and
a schema property one `ALTER TABLE` from ending is exactly the position the safe-side rule exists to refuse.

> ⭐ **A DELIVERY PROBE IS A CENSUS, AND A CENSUS OF ONE IS THE SHAPE THIS UNIT EXISTS TO CATCH.** §8.4's own
> law — *a census whose predicate excludes a member reports the class clean* — applied to the SEVERITY
> ARGUMENT instead of to the perimeter. This is the third time in three rounds that this unit's subject
> matter has produced *a wrong reason under a right conclusion*, and the first two are already in its
> change log.

**Landed (`CONTRACT.md` amendment 2 + the gate's failure text):** the sentence is struck rather than edited,
with the measurement that killed it beside it, because the provenance of a corrected claim is the only thing
that stops it being re-corrected back. **No assertion changed** — this is prose that was load-bearing on
severity, not on a check.

It also promotes `G-CELL-c`, correctly: *no stored cell reaches the error text of any exported read* is
indifferent to which channel exists this week, so it is the only arm of the unit whose reach does not depend
on a caller census being complete. **A destination census plus a channel-specific severity argument are two
things that can each be right while the pair is wrong.**

### 1.3 `H-S2-4` — adopted

`any` was marked `clean` in the matrix, alongside `string`. It is clean **by never failing**, not by
withholding: the cell lands in the destination and what a later frame does with it is outside the census.
The mark now reads `accepted it — CLEAN BY NOT FAILING (⚠️)` with a note saying so. The builder's own
mitigating argument is right and is recorded: `G-CELL-c` drives every exported read by effect, so the unit
is not blind — the census arm is, and it cleared with a reason that read stronger than it was.

---

## 2. `gates/rest-plaintext` `G-REST-d` — the new arm (AMENDMENT 1)

Three OPEN rows, one seam. Gated together because their remediations differ but their gate does not.

**The property:** *the last writer to touch mission-derived bytes must be a destroyer that OVERWRITES them.*

**Why the unit needed it (`24REST-P1`).** All three existing arms sweep with `filepath.Walk`, and **a
`filepath.Walk` cannot observe an inode with no name.** So the unit grades every zeroize half on EXISTENCE
and cannot distinguish *removed the NAME* from *destroyed the BYTES* — which is the entire content of
`24STAGE-P2` and the entire reason `ShredStagingDir` exists rather than `os.RemoveAll`. This is **not**
§3's declared limitation (that one is about *which halves* are composed, and G-REST-b and G-REST-c answer
it); the blindness is shared by all three arms.

**The mechanism.** Hold an OPEN DESCRIPTOR across the destruction, read the bytes back through it. Not a
hardlink — a second name raises `st_nlink` and `ShredStagingDir` correctly refuses to overwrite a
multi-linked file, so a hardlink instrument would manufacture the failure it was hunting. (The prover's
first probe draft tripped exactly that defence; it is recorded in the arm so the next person does not.)

**It drives the real runner on a run that SUCCEEDS** — `sandbox.NewRunner` → `WithWorkBase(runRoot)` → a
real Seatbelt run → `knowledge.ComputeHalf(computeRoot).Destroy()`.

### 2.1 RED at HEAD, reproduced rather than read off the row

```
G-REST-d: a REAL Seatbelt run completed "ok"; generated code at …/compute/run-1/l12run-2376922542/job.py
G-REST-d: compute working plaintext — Destroy() err=<nil> · Gone()=true (err=<nil>)
G-REST-d CONTROL OK: …/run-1/scratch/result.txt was OVERWRITTEN in place
G-REST-d FAILED: THE MODEL-GENERATED CODE'S BYTES SURVIVED THE APPLIANCE'S OWN DESTRUCTION.
```

`24SPILL-P18`, independently. `services/sandbox`'s `defer os.RemoveAll(work)` fires when `Run` returns —
before the caller's destroyer walks the tree — so every mechanism `compute.go:317-318` and
`sandbox.go:215-218` name walks a tree the work dir has already left. Both sentences are individually true
and the composition is false.

⭐ **WHEN A FIX HANDS THE DESTRUCTION OF A TREE TO A CALLER, ASK WHAT THE CALLEE'S OWN TEARDOWN DOES TO THE
SAME BYTES IN THE MEANTIME.** There is **no wrong line for a mutant to express** — the defect is the ORDER
of two correct ones — which is why it had to arrive as a gate.

### 2.2 Both halves, and a third the arm owes itself

1. the marker IS readable through both descriptors before the destruction, else INCONCLUSIVE;
2. **the adjacent control** — a file in the same tree, reached by the same call, in the same second — must
   come back OVERWRITTEN, or the instrument cannot see an overwrite at all and says so;
3. **and the control's two failure modes are kept apart by its path.** This is the part I got wrong on the
   first draft and it matters: under `24REST-P1`'s own named mutation the control is unlinked, so the naive
   check would have reported *"this instrument cannot observe an overwrite"* — inviting the instrument to
   be fixed and the finding to be lost. Bytes survive + path GONE is now a **product** failure; bytes
   survive + path PRESENT is a broken precondition.

**MEASURED, both directions, with the mutation applied to the product and then restored:**

```
ComputeHalf.Destroy → os.RemoveAll(dir)          (24STAGE-P2 in one character)
  G-REST-a + G-REST-b   ok  2.558s     ← GREEN over it, exactly as 24REST-P1 says
  G-REST-d              FAIL           ← "THE DESTRUCTION IS AN UNLINK, NOT A DESTRUCTION"
```

### 2.3 `24REST-P2` — the contract said an arm drives the real runner, and none did

`CONTRACT.md` §3: *"…the real staging tree, **the real `services/sandbox` runner**"*. Measured false:
`grep -c sandbox gates/rest-plaintext/*.go` → `0, 0, 0`. What G-REST-a does is `os.WriteFile` a `job.py`
into a directory it names `l12run-1` — a hand-drawn likeness, placed where a **crashed** run would have left
one.

**And the false sentence was the one that would have caught `24SPILL-P18`.** Had the arm really driven the
runner, `l12run-*` would have been absent at sweep time and the plant would have failed. `r40`'s law — *a
gate's prose is load-bearing* — with the prose describing an arm that does not exist. §3 now says what
G-REST-a does; §7 makes the claim true somewhere in the unit.

### 2.4 The mutant is OWED, and NAMED

`H-r38-4`: a mutant cannot be written against a RED gate. It is owed at the acceptance that follows the
fix, and §6 names it rather than leaving it to be re-derived — `ComputeHalf.Destroy` → bare `os.RemoveAll`.
⭐ **MUTATE A NEW DETECTOR TOWARD ITS FAMILY'S OWN HISTORICAL DEFECT, VERBATIM.**

### 2.5 What `G-REST-d` does NOT cover — stated now, not discovered later

`24REST-P1`'s reach is all five halves. This arm calibrates on the compute root only; `ShredHalf` and
`StagingHalf` are still graded on existence alone by every arm here, so either could be reduced to an
unlink with this unit green. Extending the descriptor instrument to them is smaller than authoring it was,
and **it is not done.**

---

## 3. The rot debt — 8 found by the builder, 8 re-authored, tree-wide rot now ZERO

`H-S2-2`. The builder swept the committed tree one unit per invocation, and — this is the part worth
honouring — **did not conclude the eight were or were not its own; it cloned to `/tmp`, checked out the
parent, ran the identical sweep and diffed the sets.** 8 at HEAD, 8 at `fea9ceaf`, IDENTICAL. Two of them
sit on files it had edited that session, which is exactly the case where "it appeared after my commit"
would have been plausible and wrong.

Re-authoring is `gates/`, so it is mine. All eight re-derived and each **EXECUTED**:

| mutant | why it rotted |
|---|---|
| `STORE/gstorep-construction-demands-a-provisioned-store` | counted `return nil, fmt.Errorf` in `NewOllamaStore`; the home-dir refusal was extracted into `ResolveStoreRoot` so the line became `return nil, err` |
| `STORE/gstorep-the-unprovisioned-answer-is-cached-at-construction` | same cause, other direction (expected 1, got 0) |
| `artefact-binding/g-ab-a-the-engine-holds-the-tag` | `24LOADOUT-P6` split the two ends onto two clocks: `engineBinding.verify` → `ArtefactBinding.EstablishAtEngine`. The comparison it deletes never moved |
| `artefact-binding/g-ab-a-unwire-the-binding` | same commit: `NewVerifying(…, bound)` → `NewAttesting(…, VerifyOnDisk, EstablishAtEngine)` |
| `compute/g-compd-unsandboxed` | TRACKB-SEAL S1 put the per-run rebase in front, so `e.runner.Run` → `runner.Run` |
| `record-wiring/grec-f-the-writer-gets-its-own-cheaper-walk` | the recompute probe copied an argument list verbatim; `85ccaf3b` routed `seq`/`timeNS` through `intCell` so the locals became `seqN`/`timeNSN` |
| `verbs-substance/gvsub-e-crossprompt-stamp` | anchor ended in `known)`; the assemble calls were re-wrapped and it is `known,` |
| `zeroize-staging/g-stg-c-the-fourth-half-observes-nothing` | **the mutation never broke.** TRACKB-SEAL S1 added a FIFTH half using the same idiom legitimately, so the "still wired in" grep matched the fifth after the fourth was mutated |

⭐ **IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION** — **six of the eight**, measured. And
every one rotted because a real fix landed *correctly*: `H-r46-1` producing its next instance.

**Two repairs are worth reading, because the obvious version of each is wrong.**

- `gvsub-e`: the natural did-it-apply check `grep -qF 'e.reportPrompt.Text, toClaims(proposed), known,'` is
  satisfied **before the mutation runs**, by `streamReport`'s own perfectly correct call. A self-check a
  clean tree already passes is a self-check that reports success over a mutation that did nothing — the
  reviewer's own historic mutant #3. Both sites are now counted, before and after.
- `g-stg-c`: repaired by anchoring on the half's own `Name` and **counting** how many halves lost their
  observation, so a sixth half cannot rot it the same way. Loosening the grep would have been the cheap fix
  and would have let the mutant apply to the wrong half.

```
tree-wide rot sweep, one unit per invocation over every gates/*/mutants:   TREE-WIDE ROT: 0

$ sh scripts/mutants.sh --apply-all gates/<unit>
  gates/STORE             MUTANT PASS: every recorded mutant made its gate RED (each GREEN before)
  gates/artefact-binding  MUTANT PASS: …
  gates/record-wiring     MUTANT PASS: …
  gates/verbs-substance   MUTANT PASS: …
  gates/zeroize-staging   MUTANT PASS: …
  gates/compute           DEFERRED to the box (livegate) — mutation still APPLIES; RED unverified here
```

⚠️ **`gates/compute`'s `g-compd` is certified as APPLYING, not as REDDING.** It is livegate; its RED is owed
on the hardware day. Saying otherwise would be the exact false-green the runner's own header warns about.

---

## 4. The builder's `## HOLES`, each resolved

| | |
|---|---|
| **`H-S2-1`** the delivery probe is a census of one | **RESOLVED, §1.2.** Correct, measured, and the finding of the session. Contract + gate text corrected; the withdrawn sentence kept with what killed it. |
| **`H-S2-2`** eight rotted mutants, none this session's | **RESOLVED, §3.** All eight re-authored; rot tree-wide is 0. The differential method it used to establish they were pre-existing is the right method and I have adopted its conclusion rather than re-deriving it — I did re-measure the count at HEAD (8) before starting. |
| **`H-S2-3`** every exported store read's error text is wired to an HTTP body, not only `target.log` | **RESOLVED as a contract amendment, §1.2.** Adopted into §8.5 as the argument for `G-CELL-c` being the load-bearing arm. **Not** gated further: `24SPILL-P9` already owns the SSE composition, and a 34-site channel census is a new unit, not an amendment. Recorded as a deliberate boundary, not an oversight. |
| **`H-S2-4`** `any` is clean for a reason that does not generalise | **RESOLVED, §1.3.** Matrix mark and note changed; no assertion touched. |
| **`H-S2-5`** zsh does not word-split `$var`, so `go test` got 64 paths as ONE argument and printed something that reads like a build failure | **ACKNOWLEDGED, and it is a genuinely new entry.** The gotchas already carry `no packages to test` reading as `ok`; that a mis-quoted sweep can **manufacture a plausible-looking failure report out of a run that never happened** is not there. I used `$(cat file \| tr '\n' ' ')` for this round's sweep for exactly that reason. Operator's file to update; recorded here. |

---

## 5. What the builder was right about

**All four substantive holes, and one of them is a correction of my own gate's prose.** Specifically:

- **`H-S2-1` is the best single piece of work in the session.** It did not read the contract's claim and
  agree with it; it ran `grep -rn '\.Query('`, found the second caller, and then **measured what the caller
  does with the error through `httptest`** rather than reasoning from the source. It then measured the
  thing that actually bounds the severity (the rowid alias) and reported that the verdict survived **for a
  different reason than the one recorded** — which is a harder and more useful sentence than either "it's
  fine" or "it's broken".
- **It did not edit `gates/`.** The finding is against the gate unit's contract and it wrote the argument
  down and left the pen alone. That is the separation working in the direction it is hardest to hold.
- **`H-S2-2`'s method**: it did not conclude the rot was pre-existing, it measured it differentially against
  the parent commit.
- **`H-S2-4`** is the builder disclosing a weakness in a gate that was passing over its own code, in its
  favour. That channel is load-bearing and this is the seventh-plus time it has paid.

---

## 6. My own errors, named

1. **The false severity bound in `gates/scan-destination` §8.5 and in `G-CELL-b`'s failure text is mine**
   (r58). I computed a delivery bound from a caller enumeration of one, wrote it into three places, and did
   not run the one-line grep that falsifies it. The unit I was authoring exists to catch censuses whose
   predicate excludes a member; I did it to the severity argument in the same file.
2. **`G-REST-d`'s first draft collapsed a product failure into an instrument failure.** Under `24REST-P1`'s
   own named mutation the control check would have printed *"this instrument cannot observe an overwrite"*
   — armour over the blind spot, and an invitation to fix the instrument instead of the product. Caught by
   asking what the gate would say under the mutation it is being written for, and fixed before the commit;
   the discrimination is now measured in both directions (§2.2).
3. **I ran `git checkout -- .` to restore a product file mid-repair and reverted my own in-progress mutant
   edits with it.** No loss beyond redoing them, and the rule it violates is already written down (*edit
   tracked files only when quiescent*). Recorded because the next person will reach for the same command.
4. **I ran the tree-wide sweep from `go list` without `-tags gate` and got a green `ok` over 1 package
   instead of 64** (§7). Exit 0, no error, nothing to notice unless you count the packages — **and it was
   already in the operational record, filed by prover pass 50, which I did not consult before running the
   sweep.** The error is not the mistake; it is that I treated a written-down hazard list as reference
   material rather than as a pre-flight check.
5. **I started `gates/D0` with this review file `git add`ed but not committed, and D0 aborted with `THE
   WORKING TREE WAS NOT RESTORED`.** The gotchas already say *commit first* for `--verify-applies` /
   `--apply-all`; D0 runs the same machinery from inside a test and the rule is the same. **The abort is the
   mechanism working** — `git status`, `git log` and `--exam-residue` all confirmed nothing was lost — but
   for a few minutes the loudest failure in the tree was one I had manufactured, and that is precisely how a
   real one gets read as noise. Committed, re-ran on a clean tree, `ok 294.872s`.

---

## 7. The tree-wide sweep, and a false result I nearly reported as one — from a hazard already on file

**64 gate packages, ONE serial `-p 1` invocation** (`H-b60-12`: two concurrent `./gates/…` runs manufacture
failures), `gates/D0` excluded from it because it is tree-mutating and run separately below.

```
$ go list -tags gate ./gates/... | grep -v '/gates/D0' > /tmp/gatepkgs.txt   # 64
$ go test -tags gate -count=1 -p 1 $(cat /tmp/gatepkgs.txt | tr '\n' ' ')
ok lines: 62
--- FAIL: TestA03_NoTestOnlyExports          gates/antipattern      ← the standing expected-RED ledger
--- FAIL: TestGRestD_…NotMerelyUnlinked      gates/rest-plaintext   ← this round's new gate, RED by design
```

**A03 counted from the failure body, not assumed: 14 entries. Unmoved.**

⚠️ **AND THE FIRST RUN OF THAT SWEEP WAS A FALSE RESULT, IN THE SHAPE `H-S2-5` DESCRIBES AND ONE STEP
EARLIER.** I wrote `go list ./gates/...` — **without `-tags gate`**. Every gate package is entirely
`//go:build gate`, so `go list` finds no buildable files in them and reports **1** package instead of 64.
`go test` then ran that one package, printed `ok`, and **exited 0**. The tell was a package count of 1 in a
tree with 64 gate directories; there was no error message anywhere.

**AND THE HONEST VERSION OF THIS, WHICH IS WORSE AND MORE USEFUL: IT WAS ALREADY WRITTEN DOWN.** Prover pass
50 recorded it verbatim — *"`go list ./gates/...` WITHOUT `-tags gate` returns ONE package of fifty-three;
packages whose every file is `//go:build gate` error to stderr and print nothing to stdout; command
substitution swallows it, `go test` gets one package, and the shell exits 0. Always `go list -tags gate
./gates/...`."* It sits in the operational record between two other false-green routes.

So this is not a ninth route. **It is a recorded route, walked into, by the party whose own prompt says to
read that record before running the exam.** The builder's `H-S2-5` is the same hole one step later (at the
word-splitting) and it also found it by walking into it. Two consecutive sessions have now manufactured a
sweep that never ran, in adjacent ways, with the answer already on file.

That is a finding about the *record's reachability*, not about either of us: an eleven-entry list of
false-green routes is consulted after the fact, when you are already suspicious, and never before. **The
durable fix is mechanical, not mnemonic** — a sweep should print its package count, which this round's
command now does, because a number you can compare against `ls -d gates/*/` needs no one to have read
anything.

## 8. State at the end

- **`gates/D0` GREEN** — `ok superconductor/gates/D0 294.872s`, run last, alone, on a committed tree. The
  standing ⚠️ carried since `fea9ceaf` is cleared. Tree clean after; `--exam-residue` rc 0; no `temp-mutant`
  in `git log`.
- **`gates/scan-destination` DONE** — 4/4 recorded mutants RED, contract amended, no debt outstanding.
- **`gates/rest-plaintext` `G-REST-d` RED at HEAD by design** — `24SPILL-P18` is the builder's to fix; its
  mutant is owed at that acceptance and is named in §6 of the contract.
- **Tree-wide mutant rot: 0.** All 8 re-authored; 5 units re-pass `--apply-all`, `gates/compute`'s is
  livegate-DEFERRED.
- Three OPEN reviewer-lane rows now have gates: `24SPILL-P18`, `24REST-P1` (an arm that distinguishes
  overwrite from unlink), `24REST-P2` (contract corrected + the claim made true).
- `OPEN-FINDINGS.md` untouched — Dave sets `Status`.
- **Next for the builder:** `24SPILL-P18`. The fix property is stated without naming an implementation in
  `CONTRACT.md` §7 and in the gate's failure text; the seam is `services/sandbox`'s `defer os.RemoveAll(work)`
  against `cmd/scd`'s `cleanup()`.
