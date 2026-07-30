# REPORT — `24COST-P1` + `24CITE-P1` BUILT

*Builder pass, 2026-07-30, over reviewer HEAD `b337ddb5`. Implementation at `a11bb02d`.*

Both HIGH rows the reviewer gated in `REVIEW-24STAGE-P7-accept.md` §10 are built. **`just gates` = 51 ok /
1 FAIL — and the one FAIL is `antipattern` with A03 = 14, the recorded ledger.** `just tripwire` exit 0.

```
$ just gates      -> exit 1;  51 ok / 1 FAIL   (was 49 ok / 3 FAIL)
                     FAIL gates/antipattern    A03 = 14, item-for-item the recorded ledger (expected)
                     gates/verb-cite           ok 0.173s   (was: build failed, signature undefined)
                     gates/zeroize-staging     ok 26.243s  (was: G-STG-r gate-first RED)
$ just tripwire   -> EXIT 0
$ just mutants    -> exit 1; 5 ROTTED (all the reviewer's, all stale ANCHORS — §4, each property
                     PROVEN intact by measurement) + MISSING for G-STG-r/G-STG-s (owed at acceptance)
$ go test -tags gate -count=1 -run 'TestG_STG_r|TestG_STG_s' ./gates/zeroize-staging/  -> ok 4.598s
$ go test -tags gate -count=1                                ./gates/verb-cite/        -> ok 0.369s
$ go build ./... && go test ./...                                                      -> all ok
```

---

## 1. `24COST-P1` — the eighth exit, and the bound decided before the read

**Obligation 12 — the read is BOUNDED BEFORE IT IS ATTEMPTED.** New `services/knowledge/staged_read.go`:
`readStagedCorpus` opens the staging path, takes `f.Stat()` **on the open descriptor**, and asks
`readInfeasible` before a byte is read. `ReopenCorpus`'s `os.ReadFile` call is gone.

The bound is **`availableBytes()` of the volume the corpus must be WRITTEN ONTO** — the mission's RAM
scratch. Four reasons, and the third is the one that matters:

1. It is literally `overwriteInfeasible`'s instrument (`syscall.Statfs`) asked of the read instead of the
   write, which is §13's own sentence.
2. It is not a constant ceiling, so §9's anti-vacuity argument carries over unchanged.
3. **The scratch is a RAM disk this process already made, so "it fits on the scratch" PROVES "it fits in
   this box's memory."** That is what makes one `statfs` refuse the OOM-THROW regime as well as the
   `maxAlloc` regime — the arm the prover reasoned about and deliberately did not execute, and the arm
   `H-r8-2` says no fixture can reach. A scratch is orders of magnitude below the
   available-memory-to-`maxAlloc` window on any box that can run this appliance.
4. It is the true precondition anyway: the corpus is `os.WriteFile`'d onto that scratch forty lines later,
   so an artefact that does not fit was never servable. Refusing before allocating is strictly more honest
   than allocating first and failing at the write.

A **non-regular** artefact is refused, and that is part of obligation 12 rather than an extra: **no size
bound binds a FIFO** — apparent size 0, content unbounded, every arithmetic check above it passing.
Precedent is measured and mine: `ShredCorpusFile` over a FIFO never returns (`REPORT-24STAGE-P6`).
`descriptorRefusal` already takes this same answer on the destruction side of the same artefact class.

**Obligations 13 + 14 — it RETURNS, and the verdict survives a non-return exit.** The existing shred
`defer` now `recover()`s **before** it shreds. That ordering is the mechanism: `err = survived` writes to a
NAMED RETURN, and a named return is only returned if the function returns, so recovering first is what
makes the rest of that defer mean anything. The shred's verdict then joins onto the unwinding report rather
than the reverse — what the operator most needs is not that the reopen unwound, it is whether their
plaintext is still on the disk. `served` needs no correction: it is assigned only by a `return` statement,
so on any unwinding exit it is already nil.

The function's doc comment said *"this function has seven of them"*. It now says seven **RETURNS**, and
names the exit the enumeration was short by, in place.

## 2. `24CITE-P1` — the identifier is untrusted corpus data

`guard.CorpusChunkForContext` built to the frozen signature in new `services/guard/citation.go`.

**CITE-1** — `Screen` decides the **id** exactly as it decides the **text**; either verdict drops the chunk
ENTIRELY. Two calls rather than one over the concatenation, so a payload cannot be assembled across the
boundary between the fields and so the reason a chunk was dropped stays attributable to the field it
arrived in. `grounding.CitableID` is **called, not copied** — `api/grounding` owns one copy of that rule
and `services/guard` → `api/grounding` is downhill and acyclic (nothing in `api/` imports `services/`).

**CITE-2** — the whole rendered line, **citation bracket included**, is composed FIRST and `Spotlight`ed
SECOND: `Spotlight(citationLine(id, text))`. **The order is the mechanism**, and it is worth saying why:

- Framing the text and prepending `[` + id + `] ` puts product bytes AFTER corpus bytes, which is the
  defect verbatim. That variant is measured RED against `G-CITE-b` (§3).
- Composing first also extends `freshFenceToken`'s guarantee over the id — the token is chosen to be absent
  from the string it fences, so once the id is inside that string the id cannot contain the token either.
  The fence stays unforgeable **from the field the finding came in on**, structurally rather than by care.

**Label = the corpus id, not a product-owned surrogate.** §2 offers both. The id keeps the KnownSet keyed
by what the corpus supplies, so `24GROUND-P1`'s class decision, its one-home `Citable` rule and every L3
gate over them keep meaning; and the operator's footnote still resolves to a source they can follow. A
surrogate needs the caller to map it back **after** assembly — the class then decided over labels and the
operator shown ids — and a bug in that map attributes a footnote to the wrong source, which is a worse
failure than the one being fixed. This is also why `index` is unused (`H-r9-1`).

**CITE-3 — frozen, ungated, and built.** `answerText`/`reportText` now include
`guard.CitationsForScreening(c.Citations)`, so `screenAndMaybeBlock` screens the field `toWireClaims`
emits. It only ever WIDENS the screened text, so 24REDACT-P2/P3's `screened ⊇ streamed` is preserved rather
than traded. **No gate observes it** — that is the reviewer's `H-r8-1` and it is still open (`H-r9-6`).

`cmd/scd/verbs.go`'s `retrieveKnown` no longer renders a context line. **The comment claiming the `[%s]` id
label is *"trusted system text"* is struck with the measurement in its place**, not quietly deleted — the
same treatment last round's false §6 closure got, for the same reason.

## 3. EVERY HALF MEASURED SEPARATELY — and one of the two fixes fails that test

Last round's law was *one gate over a two-half fix can see neither half*. I applied it to both fixes before
claiming either.

**`24CITE-P1` passes it.** Each half is independently observed:

| half deleted | measured |
|---|---|
| `Screen(id)` dropped (the defect as it shipped) | **`G-CITE-a` RED** — *"the IDENTICAL BYTES refused in Text were ADMITTED in the id"* |
| compose-then-fence reversed to `citationLine(id, Spotlight(text))` | **`G-CITE-b` RED** — *"corpus-supplied bytes appear in the model-facing line OUTSIDE the fence"* |

**`24COST-P1` FAILS it, and this is the headline of the pass.**

| state | `G-STG-r` |
|---|---|
| both halves (HEAD) | GREEN |
| bound present, `recover()` deleted | **GREEN** |
| **`recover()` present, THE FROZEN MECHANISM DELETED** (`readInfeasible` neutered, `os.ReadFile` restored) | **GREEN** |

**Obligation 12 is dead code as far as the exam can tell.** §13 froze it in prose *because* the gate cannot
distinguish it from a `recover()` — that is `H-r8-2`, and it is now **measured rather than reasoned**. With
the bound gone the panic escapes the body, the defer recovers it, `err` names the staging path, the canary
is readable, and all three arms pass. I have not touched `gates/`; the separating fixture is `H-r9-4` below
and I measured it so the hand-back is not a suggestion.

## 4. THE FIVE ROTTED MUTANTS — all the reviewer's, all stale ANCHORS, every property PROVEN intact

I did not repair any of them and I did not contort the product to reduce the number. Each diagnosis is
backed by a measurement, because *"the property is fine, only the anchor moved"* is exactly the claim a
builder should not be believed on.

**(a) The four `g-inj-a` mutants** (`gates/verb-injection/mutants/`) all anchor on the literal
`if guard.Screen(c.Text).Tainted {` in `cmd/scd/verbs.go`. That decision moved into
`services/guard/citation.go` as `if Screen(id).Tainted || Screen(text).Tainted {`. Every mutation is still
expressible there, and **the two that matter are measured RED at the new site** — which required committing
each one, since `verb-injection` boots from a clone of HEAD:

| mutation, transposed to the new site | measured |
|---|---|
| `if false {` (`screen-not-called`) | **`G-INJ-a` RED** — reject half, `g_inj_verb_test.go:101` |
| `if id == "fixture-poison-1" {` (`screen-hardcoded-to-poison-1`) | **`G-INJ-a` RED** — **via the H-inj-b poison-2 half**, `:129` |

The second is the one worth having and it still discriminates exactly as designed: a screen hardcoded to a
literal drops poison-1 and leaks poison-2, and the real shape-screen catches both. `blanket-taint`
(`if true {`) and `invert-verdict` (`if !(…) {`) are strictly cruder than the first and are not separately
measured.

**(b) `g-l33e-blank-is-only-the-empty-string`** does not rot on its anchor at all —
`api/grounding/grounding.go` is untouched. It rots on its **over-application guard**:

```sh
if ! grep -qF 'if !grounding.CitableID(c.ID) {' cmd/scd/verbs.go; then
    echo "... over-applied — the KnownSet builder's drop was disturbed"
```

That call now lives inside `guard.CorpusChunkForContext`, which still makes it. **The property is intact and
now has one home instead of two.** Measured: with `CitableID` mutated to `id != ""` as the mutant does,
`G-L3.3e` is RED on exactly its arm 3, all four whitespace ids (`" "`, `"\t"`, `"\n"`, and the fourth).
Worth noting where it lands: this guard was re-scoped last round for accusing the wrong party
(`AUDIT-LOG.md`, §3.3 of the review) and it now accuses the builder for moving a call it still makes. **A
guard that pins a call SITE cannot survive the rule moving to one home, which is the direction this project
keeps choosing on purpose.**

---

## 5. On `GATES.md` / `CONTRACT.md` — nothing I think is wrong, one thing I think is unobservable

I am not contesting either contract. §13's freeze of a mechanism is argued and I think the argument is
right; what §3 above shows is that the freeze is currently the ONLY thing holding obligation 12, and
`H-r9-4` is a fixture that would let a gate hold it instead.

---

## HOLES

**`H-r9-4` — `G-STG-r` CANNOT SEE OBLIGATION 12, MEASURED (§3), AND HERE IS A FIXTURE THAT CAN, ALSO
MEASURED.** This is the highest-value line in the report and it closes the reviewer's `H-r8-2` with an
executable answer rather than an argument.

**The discriminator is ALLOCATION, not the return value.** A bound decided before the read allocates
nothing; `os.ReadFile` allocates the artefact's APPARENT size. It needs an apparent size in the **middle
regime** — below `maxAlloc` so it does not panic (which is all `G-STG-r`'s 1 PiB fixture can observe) and
above the scratch so the bound refuses it. **2 GiB apparent / 4096 bytes allocated, a real sealed mission,
64 MB scratch**, `runtime.ReadMemStats().TotalAlloc` delta across `ss.ReopenCorpus(stagePath)`:

| state | `TotalAlloc` delta | verdict |
|---|---|---|
| bound present (HEAD) | **1,059,576 B (1.01 MiB)** | the read was NOT attempted |
| bound deleted, `recover()` only | **2,148,555,472 B (2049.02 MiB)** | **the read WAS attempted — the apparent size was allocated** |

A **2000×** separation, mechanical, with no wall-clock heuristic and no memory-pressure regime — it costs
one 2 GiB read of mostly-zero pages once. And it is genuinely a NEW arm rather than a stricter one: in the
bound-deleted state `err` is non-nil (ENOSPC onto the scratch), it names the staging path, and the canary is
readable, **so every existing arm of `G-STG-r` passes**. The assertion is *the read was not attempted*:
`delta < apparent`. Probe deleted; it was mine and it is not a gate. `2 << 30` is the size to freeze.

**`H-r9-1` — `index` is a parameter of a frozen signature that no mechanism reads.** It exists for the
surrogate-label fix; I chose to fence the id, with the argument in §2 and in the code. The signature is the
reviewer's and I have not edited it, but a frozen parameter nothing consumes is a hole in the freeze: either
the surrogate is what §2 wants (say so, and the KnownSet re-key and the map-back become the row's work), or
the parameter comes out. Leaving both the choice open and the parameter mandatory is the one state that
teaches nothing.

**`H-r9-2` — the scratch bound refuses a corpus larger than `scratchSizeMB`, and §13's anti-vacuity text
says *"an ordinary multi-gigabyte corpus must still reopen and serve"*.** With a 64 MB scratch it never
could: `os.WriteFile` onto that scratch was always going to fail. The bound makes a pre-existing limit
VISIBLE and EARLY; it does not introduce one, and `G-STG-s` is green. Recorded because the contract's
sentence and the product's design disagree, and the disagreement is older than this row — the honest reading
is that "what this box can hold" for a corpus IS the mission's scratch, and an operator who wants a
multi-gigabyte corpus configures a multi-gigabyte scratch.

**`H-r9-3` — obligation 14 holds for `recover()`-able exits only.** `runtime.Goexit` and the OOM throw still
discard the verdict, and no mechanism inside this function can change that. Obligation 12 removes the
trigger the row measured. Nothing observes the general property and I do not think anything can.

**`H-r9-5` — the five rots are the reviewer's and are diagnosed with measurements (§4), not repaired.** The
`g-l33e` one is the interesting class: **an over-application guard that pins a call SITE rots when the rule
moves to one home**, which is the direction this project keeps choosing deliberately. Pinning the guard on
*"`CitableID` is still called on the path that builds the KnownSet"* rather than on the file and line it was
called from would survive that.

**`H-r9-6` — CITE-3 is built and unobserved.** The reviewer's `H-r8-1`, unchanged by my building it: the
observation belongs to `gates/guard-output` with a `//go:build gate` fixture chunk whose **id** carries a
sensitivity marker. I have not supplied that fixture, because a fixture supplied to a gate that does not
exist yet is a builder teaching a gate its shape. **Say the word and the fixture chunk is one commit.**

**`H-r9-7` — `H-r8-3` (`just mutants` reads a NO-OP as coverage) IS MINE AND I CANNOT FIX IT FROM
`scripts/`, and the blocker is one line in a gate.** The behaviour is deliberate and already documented at
`scripts/mutants.sh:115-124`: making NO-OP disqualifying **reds `gates/D0`'s `G0.3b`**, which certifies the
covered direction of `--verify-coverage` using a synthetic mutant that is literally
`#!/bin/sh\nexit 0` — `gates/D0/g03_mutant_runner_test.go:145` — in an **untracked** scratch dir, so no
mutation written there could appear in `git diff HEAD` either. `gates/` is not mine.

This is now the third recording of one item (`H-p5-6`, then the reviewer's `H-r8-3`, now this), so here is
the concrete unblock rather than another pointer: **`G0.3b`'s `g99-synthetic.sh` has to perform a real
mutation of a TRACKED file** — one `perl -0pi` against a product file, which `restore_tree` already undoes —
and then `verify_coverage` can treat NO-OP as disqualifying and `--apply-all`'s existing `return 3` and the
coverage sweep finally agree. Until that line changes, `--apply-all` is the only place the class is
enforced, and the reviewer found the `g-l33a` no-op exactly there. I will make the `scripts/` half the
moment the gate half exists.

**`H-r9-8` — GOTCHA, and it cost me a full sweep and nearly a wrong attribution: a killed `mutants.sh` does
not leave a dirty tree, IT LEAVES A `temp-mutant` COMMIT AS `HEAD`, and `git status` reads CLEAN.** I
stopped a background `just gates` (it was a redundant duplicate) while `G0.3c`'s runner had the justfile
mutated. What survived was a commit — `temp-mutant g07-wrapper-swallows-a-red-observation.sh` — on top of
mine, flipping `|| det=1` to `|| det=0` in the tripwire recipe. Consequences worth recording:

- `just gates` then reported **`gates/D0` FAIL** with `G0.7` accusing the `obs` wrapper of swallowing a red
  observation — an accurate report about a mutated product, indistinguishable at a glance from a regression
  I had caused. The recorded gotcha says *"a SIGTERM'd `mutants.sh` does NOT restore — it left a mutation in
  the justfile"*; the sharper form is that **`git diff` and `git status` cannot see it, because it is
  committed.** `git log --oneline -3` is the check, and `git show HEAD:justfile` is what settled it.
- It also swept the out-of-loop `AUDIT-LOG.md` modification into itself. `git reset --hard` therefore
  discarded work that was not mine; I restored it from the temp commit as an uncommitted modification, which
  is the state the pass started in. The reviewer's `H-r8-5` is exactly right that two processes writing one
  tree is how a measurement gets attributed to the wrong commit — this is that, one turn further on.
- **Do not stop a `just gates` or `just mutants` run. Let it finish.** A clean-clone re-measurement
  (`git clone . /tmp/x && git checkout <sha>`) is what proved the commit was innocent, and it is the cheap
  way to attribute anything suspicious.
