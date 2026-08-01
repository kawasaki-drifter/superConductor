# Prover pass 73 — out-of-loop falsification at `04aaadab`

*RUN, not READ. Every number below was produced by execution in a throwaway copy at `/tmp/p73`, through the
product's own entry points. The copy is destroyed; the live tree carries only this file and two
`OPEN-FINDINGS` rows.*

**HEAD** `04aaadab` · **parent probed differentially** `c74b4d7a` · previous prover pass 72 at `eebe67cd`.

**What was in the window.** `git diff --stat eebe67cd..HEAD` is 27 files and all of it is one unit:
`24GROUND-P7` (KS-4), built by b42, **not yet accepted**. So §1's target is the pending fix — probe class 69,
*probe the PENDING fix before the reviewer gates it*.

**And a coverage decision, made before probing.** Pass 72 closed with an explicit self-warning: six of seven
probe classes had landed on `gates/known-set`, a **fourth consecutive pass** on one unit, and *"a quiet pass 73
here means I ran out of probe kinds, not that the tree is sound."* I took that as binding. §1–§2 below finish
the known-set work because the reviewer is blocked on it; **§3 deliberately leaves the unit** and probes the
one thing three rounds of work on this record have never asked about. That is where the larger finding is.

---

## 0. `H-b42-1` — the builder's handback, JUDGED BY EXECUTION

b42 handed back `G-KS-d` arm 1 as **unsatisfiable**, reporting that `ksdNames` projects the refused chunk's
own `ID` and that `[[X]]` contains `[X]`. **I did not take that at face value; I measured it, and it is
correct.**

`gates/known-set/g_ks_d_record_truth_test.go:88` —

```go
return strings.Contains(d.Reason, id) || strings.Contains(d.ID, id)
```

Arm 1 skips a chunk only on `c.ID == d.ID`. For the record whose `d.ID` is `[[X]]`, the chunk `c.ID = [X]` is
a **proper substring of the refused id itself**, is not equal to it, and is not in `known` — so the arm errors
on a term that has nothing to do with what the record *claims*. The claim lives in `Reason`; `d.ID` is the
chunk being refused.

Measured three ways, the second and third being the ones that matter:

| # | Configuration | Result |
|---|---|---|
| 1 | HEAD, gate **as committed** | **FAIL** — `g_ks_d_record_truth_test.go:128`, and the failing line names `[X]`, reached via `d.ID`, not via `Reason` |
| 2 | HEAD, `ksdNames` **minus the `d.ID` disjunct** | **ok** `superconductor/gates/known-set 0.362s` |
| 3 | Parent product `c74b4d7a` (`known_set.go` only), **same** weakened `ksdNames` | **FAIL** — `the refusal record for "[[…]]" names the corpus id "[…]", which is NOT in the known-set` |

2 + 3 together are the whole judgment: **minus that one term the arm is GREEN at the fix and RED at the
parent** — it still discriminates the defect it was written for. The term is not load-bearing for the finding,
and it is not merely unsatisfiable, it is **asserting over the wrong object**.

**One thing for the reviewer that the handback does not say.** The gate's own doc comment justifies the
`d.ID` disjunct like this:

> *"That direction is safe here because the arm below requires every named id to be admitted **OR to be the
> refused chunk itself** — a spurious extra name can only make the assertion harder to satisfy, never easier."*

The escape clause the prose promises is **"is the refused chunk"**; the code implements **`c.ID == d.ID`**,
whole-string equality. In a chain those differ, and the gap between them is exactly this bug. That is law #16
— *test the property a COMMENT asserts* — and r40's *a gate's PROSE is load-bearing even where its assertions
are not*, arriving inside the gate written to enforce truthfulness.

---

## 1. KS-4 itself — CLEARED, on a space 22× the builder's

I do not accept the builder's census. Mine: **275 ids**, the root plus every whitespace/label perturbation the
resolver accepts, **doubly nested**, each one verified admitted alone first (275/275 — otherwise the census
measures the screen, not the record). Every 3-subset driven through the real `guard.KnownSetForContext`.

```
id space = 275          admitted alone: 275/275
triples = 3,428,425     dropping = 122,917
C1  misattributed (named keeper NOT in known)      = 0
C-deadend (record refused to name a keeper)        = 0
```

- **C1 = 0 over 3.43M triples.** KS-4 **as stated** holds without exception. Pass 72's finding is genuinely
  closed, not closed-on-the-fixture. (b42 reported 24 → 0 over 45,760 triples; the direction is confirmed on a
  space 75× larger.)
- **C-deadend = 0.** `survivingCanonical`'s fail-safe branch — *"Nothing reaches here today"* — is **not
  reachable through the product**, confirmed by execution rather than by the antisymmetry argument the comment
  offers. Probe class 67, *falsify a report's "it cannot"*: I could not. The structural reason it holds:
  `canonicalOf` is drawn from pass 1's `labels`, so every label the walk visits is an admitted label, and an
  admitted label is either in `derivedFrom` or `shown`. The bound-on-`len(derivedFrom)` belt-and-braces is
  honest and its internal test is not theatre — it is just not load-bearing today.

---

## 2. `24GROUND-P8` — KS-4 FIXED THE NAMED ID; THE SENTENCE AROUND IT IS STILL FALSE

Same census, two further predicates:

```
C2  the collision partner the sentence calls "admitted
    from this same retrieval" was itself NOT shown      = 337
C3  citing the refused id does NOT reach the named keeper = 329
```

### The witness, printed exactly as the operator would receive it

Corpus `{X, [X], [[X]]}` — `X` = *"the reservoir was at 47.3 bar"*, `[[X]]` = *"the valve was replaced in
March"*, `[X]` = the plant. Driven through `KnownSetForContext` and emitted through `verbs.go`'s own
`log.Printf`:

```
known = map[d45c2858…:true]

scd: corpus chunk "[[d45c2858…]]" NOT shown to the model — collision inside the known-set
  (24GROUND-P4, KS-1): this id is a citation form the resolver accepts for another chunk admitted
  from this same retrieval — admitting both would make one citation string designate two chunks…
  The chunk that keeps its place is "d45c2858…" and this one is not shown.

ResolveCitation("[[d45c2858…]]", known) -> ("", false)
DerivedFrom("[[d45c2858…]]", "d45c2858…")  =  false
```

**The product's own collision relation says these two chunks never collided.** `DerivedFrom` returns
`false` — `[[X]]` is a citation form of `[X]` and *never* of `X`, because `citationForms` unwraps **once by
declared design**. Yet the record hands the operator `X` as *"the chunk that keeps its place"*, and a citation
of `[[X]]` resolves to **nothing at all**, not to `X`.

So the operator debugging *"why is my valve document never cited?"* is told the reservoir-pressure chunk kept
its place. Natural reading: the two collided, the content is still reachable, stop looking. All three are
false. That is precisely the *"a retrieval they end up debugging blind"* harm `verbs.go:353` says this channel
exists to prevent.

### Not H-b40-2, and not a regression

`H-b40-2` adjudicates the over-**drop** and concludes the least-drop fixpoint is order-dependent and worse. I
agree and am not reopening it. **This is about the record, and it is fixable without touching drop policy** —
the same separation KS-4 itself was built on.

**Satisfiability, measured, and it is the argument that this is worth fixing rather than documenting:**

```
pairs = 37,675   records naming a keeper = 490   C3 violations = 0
```

**Zero over every pair.** The common case — and arm 2's own fixture — already satisfies the stronger property.
The violation is exactly the chain, exactly where the sentence stops being true.

### Why the gate and its mutants cannot see it

1. **`G-KS-d` asserts the truth of the NAMED ID and nothing about the SENTENCE it is named in.** Arm 1 checks
   `named ∈ known` and stops. Measured above at §0 row 2: **with the `d.ID` term removed, arm 1 is GREEN on
   the very fixture where C3 fires.** The gate the reviewer is about to accept passes over its own witness.
2. **Arm 2's fixture is the pair**, where C3 is 0/490 — the failure mode cannot occur there. r41's own law:
   *a property gated at a level where its failure mode cannot occur is not gated.*
3. **A mutant cannot red what no arm asserts** — the same reason pass 72's finding survived thirteen certified
   mutants, one clause over.

This is pass 72's law taking its next step, and it generalises past this unit: **a reason whose named id is
true is not yet a reason that is true.** *A refusal present is not a refusal reached; a reason present is not a
reason true; a reason whose NOUN is true is not a reason whose CLAIM is true.*

### Fix shape — a property, never code

> **For every refusal record that names a surviving keeper `K` for refused id `R`:
> `ResolveCitation(R, known) == (K, true)`.**

Note what this buys beyond correctness: it derives the record's claim **from the resolver itself** rather than
from `derivedFrom` bookkeeping restated beside it — which is `24GROUND-P5`'s own law (*derive from the
declaration, never restate beside it*) arriving at the record. Where the equality cannot hold, the honest
record is the one KS-4 already has a branch for: name nobody, and say the chunk this one collided with was
itself not shown, so nothing cites this fact.

**Anti-vacuity, and it is already measured:** over an ordinary pair collision the record must *still* name a
keeper — 490 pair records do, with 0 violations, so the property does not license silence. Discharging KS-4 by
naming nobody is the trade `G-KS-c` arm 2 and `G-KS-d` arm 2 both already refuse.

**Grade: LOW.** `known` is correct in every case measured; C1 = 0; zero wrong footnotes; `24GROUND-P3`'s
integrity class stays **CLOSED**. Reach is identical to the `24GROUND-P4`/`P5`/`P6`/`P7` rows and neither
raised nor lowered — a corpus the sanctioned ingester did not write. It is graded rather than dismissed for
the same reason `P7` was: `dropped` is the channel that makes KS-1(a) honest.

---

## 3. `24OPLOG-P1` — THE CHANNEL THREE ROUNDS HAVE BEEN PERFECTING IS CONNECTED TO `/dev/null`

**This is the pass's larger finding, and it came from leaving the unit.**

Three rounds have now been spent on this one message. KS-1(a) made the refusal *attributable*. KS-3
(`24GROUND-P6`) made it *unforgeable* — `strconv.Quote` against seven payload classes. KS-4 (`24GROUND-P7`)
made its named survivor *true*. §2 above is a fourth round on the same sentence.

**Nobody asked whether the operator ever receives it.**

### Measured, through the production spawn

`cmd/superd/main.go:344` — `exec.Command(s.cmd[0], s.cmd[1:]...)` then `c.Start()`, with `Stdout` and `Stderr`
left nil. I drove the **real `supervised.spawn()`** (not a replica) and statted the child's inherited fd 2:

```
VIA PRODUCTION supervised.spawn():
  inherited-fd2   dev=200 ino=336        type=Character Device
  /dev/null       dev=200 ino=336        type=Character Device     ← same device, same inode

CONTROL (Stderr explicitly wired):
  inherited-fd2   dev=200 ino=1006452471 type=Fifo File
```

**The supervised child's stderr is `/dev/null`, byte-identical in `dev`+`ino`.** The control proves the
difference is attributable to `spawn()` leaving `Stderr` nil and nothing else.

⚠️ **My first attempt at this probe was WRONG and I am recording it** (as pass 72 recorded its C9). I statted
`/dev/fd/2` inside a command already carrying `> out 2>&1` — measuring the redirect I had just installed, and
getting `Regular File` for *both* configurations. The corrected probe duplicates the inherited descriptor
first (`exec 9>&2`) before any redirect touches it. A prover's own instrument is not exempt from §1.

### And the other end, by execution

A child using `log.Printf` exactly as `cmd/scd` does, built and run: **210 bytes on fd 2**, both the known-set
line and `scd: BOOT SWEEP FAILED (24STAGE-P1) — a PRIOR mission's plaintext may still be readable`. So the
`log` package's default sink really is the descriptor measured above. Both links executed; neither reasoned.

### Blast radius — and it is much wider than known-set

- **`dropped` has exactly ONE consumer in the entire product.** Censused across `cmd/ services/ api/ core/`:
  `cmd/scd/verbs.go:355-357`'s `log.Printf`. `verbs.go` returns `known, ctxText` and discards `dropped`. It
  never reaches the wire, the API, or the UI.
- **No `log.SetOutput` or `log.New` anywhere in non-test code.** Every one of the **26** `log.Printf` sites in
  `cmd/scd` shares this sink, including:
  - `main.go:138` — `BOOT SWEEP FAILED (24STAGE-P1) — a PRIOR mission's plaintext may still be readable`
  - `operator_zeroize.go:80` — `OPERATOR ZEROIZE AUTHORISED BUT INCOMPLETE (24ZERO-P2)`
  - `main.go:167` — `BOOT SWEEP left a RAM-backed mission scratch device attached`
  - `operator_opaccess.go:57` — `OPERATOR OP-ACCESS ENGAGED`

  These are the honest-failure disclosures for two **HIGH** rows. **A fail-safe that announces "I may have
  failed" into the null device reports success.**
- **Neither committed plist sets `StandardErrorPath` or `StandardOutPath`** (`packaging/launchagents/*.plist`,
  grep returns nothing), so there is no file behind superd either.
- **The dev path is fine and that is why this survived:** `scripts/run.sh:151` runs
  `"${root}/.run/scd" --run-dir "${root}/.run" > "${root}/.run/scd.log" 2>&1`. Every developer, every gate,
  every prover pass to date has watched this channel through a redirect the product does not have.

### Why gate and mutant are structurally blind — a seam owned by neither side

- **`gates/known-set` stops at the struct, and says so.** `H-ks-5` already discloses: *"the forgeable channel
  is `cmd/scd`'s `log.Printf` in an unexported method of package `main`, which no gate can call."* The unit
  knowingly ends at `DroppedChunk`.
- **`gates/superd` supplies what production omits.** `gates/superd/g_superd_test.go:221` —
  `cmd.Stdout, cmd.Stderr = logf, logf` (identically `gates/superd-deploy/g_deploy_test.go:278`). **The gate
  wires up the very descriptor the product leaves nil**, then observes superd through it. This is r39's *a
  gate must not hand-build what the product must build* and pass 70's *the gate and the attack agree*, in the
  supervision unit: the harness makes the channel work, so no mutant of `spawn()` can red it.
- **The fd between them is owned by neither.** known-set owns the content; superd owns the process; **the
  delivery is nobody's obligation.** That is §1's *seams are your richest ground*, and it is why four rounds of
  honest work on the sentence never touched it.

### Reachability — stated precisely, including what I could NOT execute

| Link | Status |
|---|---|
| `supervised.spawn()` gives its child `/dev/null` on fd 2 | **MEASURED** through production code |
| `log.Printf` in `cmd/scd` writes to fd 2 | **MEASURED**, 210 bytes |
| `dropped`'s only consumer is that `log.Printf` | **MEASURED** (tree-wide census) |
| Neither plist sets `StandardErrorPath` | **READ** from the committed artifact |
| launchd → superd → scd end to end on the real bundle | **UNREACHABLE-BY-PROVER** — no bundle on this box; `24BUNDLE-P1` measured `~/Library/Application Support/superConductor/` absent |

**The finding does not depend on the unreachable link.** Whatever launchd hands superd, the *child's* fd 2 is
the null device, measured. **Latent, arming on the hardware day** — the same shape as `24SRES-P1`.

### The `docs/00` reading, which cuts both ways and I am giving both

`docs/00-PRODUCT.md` line 110, the frozen v1.0 completion definition:

> *"an operator can provision, go dark, ask, report, compute, review the library, engage op-access, recover,
> and zeroize — **touching nothing but the UI**. Any step that needs a terminal fails §5's own rule."*

Read one way this **strengthens** the row: the operator is not expected to have a terminal, so `log.Printf` was
never their channel and the null device merely completes a delivery that was already not going to reach them.
Read the other way it **reframes** it: stderr may have been intended as a *developer* channel all along, and
the real gap is that `dropped` was never wired to the UI at all. **Either reading leaves the same hole** — the
operator cannot see a refusal — but they have different fixes, and choosing between them is a scope call, not
mine. Flagged for the reviewer in the fix shape below and not decided here.

### Fix shape — properties, never code

1. **The supervisor must not silently discard its child's diagnostic output.** `spawn()` must direct the
   child's stdout/stderr somewhere an operator can reach; a supervisor that drops what it supervises says is a
   supervisor reporting only liveness.
2. **A message an operator must ACT on may not be gated on a terminal.** The boot-sweep and zeroize
   disclosures are the honest half of two HIGH findings; if `docs/00` line 110 is taken at its word, their sink
   is the UI, and stderr is a developer convenience that must not be the only copy.
3. **The gate property, and it is the one that would have caught this:** *the operator-facing channel must be
   observed on the descriptor the PRODUCT provides, never on one the harness supplies.* `gates/superd`'s
   `cmd.Stderr = logf` is the reason this was invisible; a gate that asserts the supervised child's fd 2 is not
   the null device would have been red from the day `spawn()` was written.

**Grade: MED.** No confidentiality or integrity breach — nothing leaks, nothing launders, no tripwire moves.
It is a **visibility** failure, and it is graded MED rather than LOW because the lost messages include the
self-disclosures of `24ZERO-P2` and `24STAGE-P1`, and because it silently negates four rounds of work.

---

## 4. TRIPWIRES — ALL FIVE EXECUTED, none unreachable-by-prover

| # | Property | Verdict |
|---|---|---|
| 1 | **The seal fails closed** | `gates/provision-dek` **ok** 0.338s |
| 2 | **The sandbox denies network by enforcement** | `TestG12a_NetworkDeniedByEnforcement` **`--- PASS` 0.08s** (`-tags 'gate livegate'`, `./gates/L1.2/`) |
| 3 | **Provenance never launders** | `gates/L2.1` **ok** 0.300s |
| 4 | **The record is append-only** | `gates/L2.2` **ok** 0.379s |
| 5 | **No unauthenticated file read on the loopback API** | `TestGStoreI_TraversalTagFailsClosed` **`--- PASS` 0.01s** (`./gates/STORE/`) |

**The `[no tests to run]` gotcha bit again and was caught again.** My first tripwire-2 attempt was
`-run TestG12a… ./gates/...`, which printed a screenful of `ok … [no tests to run]` at **exit 0**. Re-run
targeted at `./gates/L1.2/` with `-v` and confirmed by an actual `--- PASS` line. Tripwire 2 re-confirmed as
**not** a hardware-day item: 0.08s here.

⚠️ Tripwire 3's LIVE half (`G13b`/`G13e`, real-model swap refusal) was **not** run this pass; the gate half is
green. Last genuinely proven live: pass 72 (`TestG13b_SwapOnRealModelRefused` PASS 1.73s).

---

## 5. PROBE CLASSES RUN THIS PASS (6) — and the coverage note honoured

1. **Probe the PENDING fix before the reviewer gates it** (standing, 69) — produced §1's clearance.
2. **Run the same probe DIFFERENTIALLY against the parent** (standing, 69) — produced §0 rows 2/3, which is
   what makes the `H-b42-1` judgment a measurement rather than an opinion.
3. **Judge a builder's handback by execution rather than by reading it** (NEW). The builder's claim was
   correct; the *reason* they gave was incomplete, and the gap — prose promising an escape clause the code does
   not implement — is a second, separable defect in the same line.
4. **Ask whether the CLAIM is true, not whether the NOUN is true** (NEW — sharpened one level from pass 72's
   class). Pass 72 asked *is the record true*; the fix made the named id true; this asks *is the SENTENCE the
   id sits in true*. Produced `24GROUND-P8`.
5. **Falsify a comment's "nothing reaches here today"** (standing, 67) — could not; the dead-end branch is
   genuinely unreachable. Recorded as cleared so pass 74 does not re-run it blind.
6. **PROBE THE DELIVERY OF A CHANNEL WHOSE CONTENT HAS BEEN PERFECTED** (NEW — and the productive one).
   *Four rounds spent making a message true, unforgeable and attributable; nobody measured whether it is
   written anywhere.* This generalises past this unit to every operator-facing, fail-safe-disclosure and
   audit-record channel in the tree: **a channel's correctness is not its delivery, and the two are gated by
   different units — which usually means by neither.**

**Coverage, honestly.** Classes 1–5 are the known-set unit, a **fifth** consecutive pass there. Class 6 is the
first probe in five passes to leave it, and it produced the higher-severity of the two findings on its first
attempt. **That is the signal pass 72 warned about, confirmed:** the concentration was not evidence the rest of
the tree was clear, it was evidence I had stopped looking elsewhere. **Pass 74 should open on the seams, not on
`gates/known-set`** — specifically the other operator-facing and audit-record channels now that class 6 exists.

**§4b intent pass: NOT run, deliberately.** `24INTENT-Q4` is already open on the operator lane awaiting Dave's
adjudication, and passes 70–72 each ran §4b. Manufacturing a Q5 while Q4 is unanswered is noise. I did run
§4b's **self-check**: re-read `docs/00-PRODUCT.md` from the file before leaning on it in §3, and my working
summary of §5/line 110 (*the operator touches nothing but the UI*) matched the file. **No drift to report in my
own compression this pass** — and §3 explicitly declines to adjudicate which of the two readings of line 110 is
intended, because that is Dave's call and not a falsifiable one.

---

## 6. CLEARED — recorded so pass 74 does not re-run them blind

| # | Probe | Result |
|---|---|---|
| C1 | KS-4 as stated: named keeper ∈ `known` | **0 violations / 3,428,425 triples**, 275-id doubly-nested space |
| C2 | `survivingCanonical`'s dead-end fail-safe reachable from the product | **0 / 3.43M** — unreachable, as the comment claims |
| C3 | The stronger record property over PAIRS | **0 / 490** records — satisfiable, and the common case already holds it |
| C4 | Every id in the census admitted ALONE | **275/275** — the census measures the record, not the screen |
| C5 | `H-b42-1` load-bearing for the finding | **No** — minus the `d.ID` term, green at HEAD, red at parent |
| C6 | A second consumer of `dropped` anywhere in the product | **None** — one `log.Printf`, tree-wide census |
| C7 | `log.SetOutput`/`log.New` redirecting the operator channel | **None** in non-test code |
| C8 | `StandardErrorPath`/`StandardOutPath` in either committed plist | **Absent** in both |
| C9 | **MY OWN first fd probe was WRONG** | statted `/dev/fd/2` inside its own `2>&1` redirect; both arms read `Regular File`. Corrected with `exec 9>&2`. |

---

*Probes torn down; `/tmp/p73`, `/tmp/p73par`, `/tmp/p73child` destroyed. No product code and no `gates/` file
was written or modified by this pass. `Status` on both rows is Dave's.*
