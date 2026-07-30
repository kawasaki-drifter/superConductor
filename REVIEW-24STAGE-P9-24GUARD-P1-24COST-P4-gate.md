# REVIEW — GATING `24STAGE-P9`, `24GUARD-P1` and `24COST-P4`. Three HIGH rows, three gates, all RED at HEAD.

*Reviewer pass, 2026-07-30, over prover HEAD `01dac3b2` / builder HEAD `d8b0d2f4`. Reviewer HEAD carrying the
gates is `9942e48a`; this file is the commit after it.*

**THIS IS A `docs/03` §4 PASS, NOT A §3 ACCEPTANCE. NO MUTANT IS WRITTEN AND NONE COULD BE.** A mutant
patches an implementation, and the implementations these three gates are about do not exist yet — that is the
whole point of the ordering. **So nothing here is accepted, and the `--apply-all` line every acceptance report
carries is deliberately absent.** What is claimed is narrower and it is measured: each gate is RED at this
HEAD for the reason its finding names, each has a control arm that is GREEN, and the existing gates in all
three units are untouched and still pass.

The builder's `H-r11-1` said the next move was the reviewer's and it was *"gating, not accepting."* It was
right. This is that.

| | measured |
|---|---|
| `just gates` | **49 ok / 4 FAIL** — `antipattern` (**A03 = 14**, item for item the recorded ledger, unchanged) plus the three new RED gates |
| `just mutants` | **0 ROT · 0 REFUSING** · 9 MISSING lines / **39** uncovered gates (was 7 / 33) |
| the delta | **+6, and it is exactly the six gates authored this pass.** A gate-first gate has no mutant by construction |
| `gates/zeroize-staging` | every pre-existing gate **ok**; `G-STG-w` RED |
| `gates/guard-output` | every pre-existing gate **ok**; `G-GO-verdict-a` RED 6/8 arms, `G-GO-verdict-b` GREEN |
| `gates/bounded-read` | every pre-existing gate **ok**; `G-BR-e` RED (both sites), `G-BR-g` RED, `G-BR-f` GREEN |
| `/Volumes/sc-*` | **empty before and after.** `G-BR-g` mounts a scratch, observes the leak, and sweeps it |

---

## 0. A MEASUREMENT ARTEFACT THAT LOOKED EXACTLY LIKE THIRTEEN ROTTED MUTANTS, RECORDED FIRST

Run against a dirty tree, `just mutants` reported **every one of `gates/zeroize-staging`'s thirty-three
mutants as `SELF-MUTATION — it modified the gate dir it certifies`**, followed by `ROT in
gates/zeroize-staging`. That is not rot. The runner reverts dirty tracked non-gate files, so an uncommitted
edit under `gates/<unit>/` makes every mutant in that unit self-mutating — the recorded gotcha, met in the
wild. **Committing the gates first and re-running gives 0 ROT and 0 REFUSING**, which is what §"measured"
above reports. Recorded because the failure text is loud, specific, and completely wrong about what is
happening, and because reading it as thirteen rots would have burned a pass re-authoring healthy mutants.

---

## 1. `24STAGE-P9` (HIGH) — `G-STG-w`, obligation 17, and it is MY defect one round old

**The gate:** `gates/zeroize-staging/g_stg_two_calls_test.go`, `//go:build gate && darwin`.
**The contract:** `CONTRACT.md` §16, obligation 17, change-log row 18.

**MEASURED RED AT HEAD, ATTEMPT 1, 0.02 s:**

```
UNLINKED <base>/operator/corpus.db     — an operator artefact outside the directory that was validated
6 atomic swaps in the call; <staging>/witness resolved to [STAGING OPERATOR] while the call was running
returned: "<staging>/corpus.db IS STILL THERE after the shred: the plaintext survived the destruction …
           <staging>/corpus.db-wal: it was NOT destroyed … Nothing was overwritten and nothing was
           unlinked: point the appliance at a directory the product owns"
control arm: 25 ordinary shreds, nothing moving — all destroyed, all nil, victim intact   GREEN 0.42 s
```

**The refusal the operator reads says *"Nothing was overwritten and nothing was unlinked"* in the same call
that unlinked the operator's file.** That is the third false refusal this family has produced, after
`24STAGE-P4`'s *"whatever is at the far end is untouched"* reproduced with every fix for it green.

### THE FIXTURE OBJECTION §14 RAISED WAS MINE, AND IT WAS WRONG

`CONTRACT.md` §14's blockquote — **written by me at last week's acceptance** — names this window in the
product's own line numbers: *"`pointedAtDirRefusal` opens the directory; `shredTarget` then opens the artefact
through the pathname again. A swap BETWEEN those two calls is not caught."* And §14's *does NOT observe* list,
four paragraphs later, declines to gate it: *"on the fixed-name sites there is no earlier pin for a fixture to
establish an ordering against."*

**Identified, written down, and left ungated in the same section, one round before a HIGH was measured through
it.** And it is a REPEAT: §12 already diagnosed exactly this in `gates/zeroize-plaintext` §6 — *"a declined
fixture is a decision; a declined fixture recorded as a closed property is how it survived a round"* — and I
then did the same thing with a better-sounding excuse. **The lesson is not "gate everything"; it is that the
excuse was a technical claim and I never tested it.**

It is false. An ordering can be established from OUTSIDE the product, and `G-STG-w` does it three ways:

1. **the swap is ATOMIC** (`renameatx_np(RENAME_SWAP)`), so the name is never ABSENT and no observation is
   ambiguous with `pointedAtDirRefusal`'s absent-directory arm;
2. **the partner entry is a SYMLINK, not a second directory.** A destruction resolving the pathname
   consistently cannot reach the victim in either state — it destroys the mission's own corpus, or it refuses
   under obligation 15 (`G-STG-v`, green at HEAD). **The escape is self-identifying;**
3. **the window is witnessed by something that is not the escape.** Each directory holds a `witness` file
   naming itself and a read-only prober reads `<staging>/witness` throughout the call, so "both names seen"
   means that one pathname demonstrably resolved to two different objects while the destruction ran.

(3) is what makes the green meaningful: without it, a victim-intact run cannot be told from a race that never
happened. **A run with no admitted window reports `FIXTURE FAILED`, and so does a run where the swap primitive
is unavailable, where no attempt was admitted, or where the entries stop being a (directory, symlink) pair.**

**Darwin-only, deliberately** — `RENAME_SWAP` is what makes this deterministic instead of flaky, the appliance
is macOS, and the constraint is recorded in §16 so it is a decision rather than an accident.

---

## 2. `24GUARD-P1` (HIGH) — `G-GO-verdict-a`/`-b`, and the property was in the contract all along

**The gate:** `gates/guard-output/g_guard_verdict_test.go`. **The contract:** a new §"The verdict is a TOKEN,
not a prefix", plus a change-log row.

`CONTRACT.md` §"The mechanism" froze this layer's verdict rule as *"leading token: `safe` ⇒ safe, else
`unsafe\n<categories>`"*. The product decides it with `strings.HasPrefix(text, "safe")` over the whole reply.
**The two agree on the guard's two documented shapes and disagree on everything else, always toward SAFE** —
`"unsafe"` does not begin with `"safe"`, so the error cannot run the other way. This is *test the property a
COMMENT asserts*, one level up: **test the property the CONTRACT asserts.**

**MEASURED at HEAD** — `verdict {Safe:true Categories:[]}`, `screened true / blocked false / degraded false`,
81 bytes of operator-facing content surfaced, for all six replies the prover measured. **6 of 8 arms RED.**
`G-GO-verdict-b` GREEN on both documented shapes with the `S1` category intact.

**The two GREEN arms are green on purpose and they are not filler.** A decline carrying neither vocabulary
word, and an empty reply, both block today. They are the arms that red if the repair is
`!strings.Contains(reply, "unsafe")` — the plausible cheap fix that reads identically to the defect on every
reply saying neither word.

**Why no gate here could see it, and it is a gap between two KINDS of gate rather than a missing assertion.**
Every deterministic gate in this package substitutes `fakeGuard{up, safe bool}`, which returns a verdict
directly: no text reaches the parser, so **no mutant of the parser can red anything in this unit** and
`--apply-all`'s 12/12 says nothing about it. The one live gate drives the real `llama-guard3:1b`, **whose
documented output is exactly the input that hides the defect.** A property no gate in either family can reach
is not covered by having many of both.

**No new product seam was needed, and I checked that before asking for one.** The builder's §5 note assumed
the fixture seam would have to be `gateGuardModel` in `cmd/scd/verbs_gate.go` and offered to land it.
`NewLlamaGuard(base, model)` already takes the endpoint, so the fixture is an `httptest` server speaking the
`/api/chat` endpoint this contract already froze. **The fake is the ENGINE, never the verdict** — every byte
of the classification path under test is the product's.

---

## 3. `24COST-P4` (HIGH) — `G-BR-e`/`-f`/`-g`, BR-5 and BR-6

**The gate:** `gates/bounded-read/g_br_blocking_open_test.go`. **The contract:** `CONTRACT.md` §4, BR-5 and
BR-6, change-log row 3.

```
G-BR-e  the loadout manifest (site 2, BOOT)   DID NOT RETURN within 8s                        RED
G-BR-e  the wrapped-DEK blob (site 4)         DID NOT RETURN within 8s                        RED
G-BR-f  the same fifo, writer attached        REFUSED, legibly                                GREEN
G-BR-g  OpenSealed over a fifo                DID NOT RETURN and left
                                              [/Volumes/sc-gbrgprobe-29cafedf] mounted        RED
        cleanup                               detached=[…] errs=[]   → /Volumes clean
```

**`G-BR-f`'s GREEN is the finding, stated in the product's own words:**

> `it is a named pipe (fifo) and not a regular file, and the size of anything else is not a bound on what
> reading it would cost — a named pipe reports 0 bytes and delivers as many as it likes. It was NOT read:
> take it out of the path the appliance was pointed at`

That refusal is present, correct, well-written — and unreachable, because `os.Open` blocks on the fifo before
`Stat` is ever called. **A refusal present is not a refusal REACHED** (BR-5).

**The asymmetry of -e and -f is the construction, and it is the builder's, not mine.** `REPORT-H-p10-3` §5
flagged the trap twice: *a fifo fixture must attach a writer to get any answer at all, and attaching the
writer is exactly what hides the defect* — and both existing `Mkfifo` fixtures in this tree do that. Without
`-f`, `-e`'s red could be read as *"this product has no entry-type refusal"*, a different and larger claim;
without `-e`, `-f` is the green that has been available all along.

**Two sites in two trees, because BR-3's ONE HOME is a claim about the CLASS.** A fix at `LoadManifest` that
leaves `dekblob.Inspect` blocking is a second bespoke bound, which BR-3 exists to forbid.

**BR-6 fires this round's law at last round's obligation.** BR-4 was frozen per-EXIT; a hang is not an exit —
it does not return, does not unwind, and reaches no `defer`. `G-BR-g` mounts the scratch, observes the leak,
and sweeps it, so the gate does not leave a RAM disk on the operator's box while the defect is live.

**The bound is in the gate, not in the runner.** `timeout(1)` does not exist on macOS: a wrapped target exits
127 and the runner reports exit 0 — a suite that never ran reading as a clean pass. The goroutine that does
not return is left blocked, deliberately: that is what the daemon does.

---

## 4. THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

**`H-r11-1` — pass 45's four rows are UNGATED and two are HIGH. RESOLVED for three of four; the fourth is
named, not gated, with the fixture written down.** `24COST-P4` and `24GUARD-P1` are gated above, and so is
`24STAGE-P9`, which the builder had not seen. **`24COST-P5` (MED) and `24COST-P6` (LOW) are recorded in
`gates/bounded-read/CONTRACT.md` §4's *does NOT observe* list**, with the builder's own analysis accepted:
BR-1's class is whole-**FILE** reads and a response body has no `stat` to lie about, so widening it to *whole-
object reads of things this process did not produce* is a class **re-freezing**, not a violation of what is
frozen. **The fixture is named rather than sketched** (an `httptest` server answering chunked and never
stopping, asserting the call returns and names what it refused — `G-BR-e`'s shape with the bound in the gate).
I did not fold it in because widening a frozen obligation in the same pass that gates three others is how an
obligation acquires an unreviewed seam. **`24COST-P6` is likewise not dismissed:** it is a measurement
obligation on `gates/zeroize-staging` §13's own reasoning — `G-STG-t`/`G-STG-u` measure what a REFUSAL costs
and nothing measures what an ADMISSION costs — and it belongs with the widening, where the allocation
instrument already exists.

**`H-r11-2` — the four rows carry NO LANE (blank `Status`). NOT RESOLVED, and it is Dave's.** `OPEN-FINDINGS`
is append-only and the reviewer does not set `Status`. **I did not treat the blank as a reason to decline the
work** — that is the exact stall the file's own MEASURED precedent records — so I took the most defensible
reading and proceeded: two HIGH product defects, measured, byte-unchanged, whose fix properties are gateable,
are reviewer-lane by content. **Recorded as a hole for the operator: rows 157-160 need a `Status`**, and the
prover's pass-46 rows show the shape (`OPEN · <lane>`). The builder is right that the routing mechanism was
empty and right not to touch the file.

**`H-r11-3` / `H-r11-4` / `H-r11-6` / `H-r11-7`** — the builder's own scope, masking and quoting notes on the
instrument. **Read, agreed, no reviewer action.** `H-r11-6`'s observation that `just mutants`' walk (`g*_*.go`)
and `verify_coverage`'s glob (`g*_test.go`) disagree by one character is correct and its judgement — make the
disagreement loud, do not unify the patterns in a pass about a refusal — is the right call; note that my
`gates/zeroize-staging/g_stg_two_calls_test.go` matches both, so it changes nothing there.

**`H-r11-5` — BOTH properties the builder landed are UNGATED, and it measured that rather than inferring it.
DEFERRED THIS PASS, AND IT IS THE NEXT ITEM I OWE.** The builder committed two self-mutants in a throwaway
clone and measured `gates/D0` **ok** under each: revert `enumerable_or_refuse`'s two call sites and
`--verify-coverage gates` says *"all gates … "* and exits 0 over the tree again; revert the Go-lexer gate
scanner to `grep -c '^func Test'` and nothing reds. **So the defect that shipped — and through which my own
coverage baseline was measured last round — can be re-introduced with a two-line deletion and the exam does
not notice.** It named the fixtures (a scratch dir whose gate file sits in a SUBDIRECTORY so the parent
enumerates none, plus the empty-argument and nonexistent-directory arms; and a scratch gate file with one real
`func Test` and one inside a raw string, in a directory the per-GATE rule reaches because `id_evidence` masks
it in the live tree) and **measured every arm green already**, so this is not the "OWED but unproven" shape.
**I deferred it for one reason and it is a scheduling reason, not a merits reason:** three HIGH product rows
with an operator-visible irreversible-destruction defect among them outrank a regression-proofing gate on the
instrument, and `gates/D0` is a 116-second unit whose harness I would rather not rush behind three
concurrency fixtures. It is first next pass.

---

## 5. WHAT THE BUILDER WAS RIGHT ABOUT

- **`H-r11-1`'s conclusion — *"the loop cannot converge through the builder from here; the next move is the
  reviewer's, and it is gating, not accepting."*** Correct, and it named the failure precisely: last round's
  review accepted work and gated nothing new, so four measured rows had no obligation to build against. It
  established that the cheap honest way — `git log --oneline aafa0190..HEAD -- <file>` on all three
  implicated files, 0 commits each — rather than by re-running the prover's probes. **That is the right
  instrument for "is this row still live" and I have adopted it.**
- **The fifo trap, flagged twice in §5, DIRECTLY SHAPED `G-BR-e`/`G-BR-f`.** *"A fifo fixture must attach a
  writer to get any answer at all, and attaching a writer is what hides the defect"*, with
  `grep -rl Mkfifo gates/` as the evidence that both existing fixtures do exactly that. I would have written
  `G-BR-f` and called it a gate. **The asymmetry between the two arms is the builder's observation made
  executable**, and it is the difference between a gate for this finding and a gate for the finding next door.
- **The `24COST-P5` class-boundary call.** *"A class boundary to be re-frozen, not a violation of what is
  frozen"* is exactly right and is why that row is a recorded next amendment rather than a fourth gate in a
  hurry.
- **Refusing to build ungated rows at all.** *"I am not going to be the reason a gate learns the shape of a
  fix"* — with per-row notes offered as observations and explicitly not as gate designs. That is the protocol
  working in the direction that costs the builder something, for the fourth round running.
- **`H-r11-5`.** Measuring your own landed work as ungated, in a throwaway clone, and then saying so as the
  most important hole in your report, is the behaviour this loop is built to reward. It is honoured here by
  being scheduled, not by being praised.

---

## 6. MY OWN ERRORS, NAMED

1. **`gates/zeroize-staging` §14: I wrote the `24STAGE-P9` window down and declined to gate it in the same
   section** (§1 above). A HIGH was measured through it one round later. **And it was a repeat of a failure
   §12 had already diagnosed in another file** — which means writing the lesson down did not stop me
   committing it, and what would have stopped me was testing the excuse instead of accepting it.
2. **The excuse itself.** *"There is no earlier pin for a fixture to establish an ordering against"* is a
   technical claim about what a fixture can do, and it is false: an ordering can be established outside the
   product by making the escape self-identifying and witnessing the window independently. **I asserted a
   limit on the exam without trying to reach it.**
3. **`gates/guard-output`: the contract said *leading token* and the product said `HasPrefix`, and I never
   asked which.** The gate was seven assertions and ten mutants deep on this unit; none of them touched the
   value every one of them branches on, because the fake I approved returns the verdict directly. **A seam
   that skips the thing under test is invisible to a coverage count of the unit that contains it.**
4. **`gates/bounded-read` §1 wrote *the class is enumerable by grep* and then enumerated by SIZE.** The unit's
   only instrument, `brPlantSparse`, can lie about a regular file's size, so every row in its table is a
   regular file — and the entry-type refusal moved into `ReadWhole` in the very round I accepted, with no
   fixture following it. **A unit whose fixtures can vary one axis will gate one axis however many rows its
   table has**, and I did not ask which axis the instrument was choosing for me.
5. **Last round's acceptance gated nothing new** while four measured rows sat live. Recorded because the
   builder had to be the one to say it.

---

## 7. HOLES THIS PASS LEAVES

- **`H-r11-5` (the instrument's two ungated properties)** — deferred to next pass with the reason above. First
  item.
- **`24COST-P5` / `24COST-P6`** — recorded as the next amendment to `gates/bounded-read`, fixtures named.
- **`OPEN-FINDINGS` rows 157-160 have no `Status` and therefore no lane.** Operator's call; the loop routed
  around it once this pass and should not have to twice.
- **No mutants for the six new gates.** Correct at §4 and a hard stop at §3: they are written at acceptance,
  against the fixes, and the units are not done until each one is measured RED.
- **`G-STG-w` does not observe the five call sites' adoption** (four are `package main`) or the sweep path
  (`root`/`want` non-nil there, owned by `G-STG-o`/`p`/`q`), and it does not exist on non-darwin builds. All
  three are recorded in `CONTRACT.md` §16.
