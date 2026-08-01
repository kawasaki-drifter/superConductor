# REVIEW — `gates/operator-log` ACCEPTED (`24OPLOG-P1` fix property 1), and amendment 1 gates what the fix let through

*Reviewer pass, 2026-08-01. Phase A (`PROMPT-REVIEW.md` §2): the unit's gates were green and
`gates/operator-log/mutants/` was empty, so this was an acceptance. It became three things, in this order:
the mutant pass; the two gates the acceptance itself proved were missing; and the exam residue that had
been quietly disarming the machinery all three of them are measured by.*

**HEAD at start `208f5b28`. Commits this pass: `f4a366a6` (mutants) · `d6d01d18` (amendment 1) ·
`d42bb037` (the residue repair).**

---

## 1. THE MUTANT PASS — `gates/operator-log` is DONE

Three mutants, exactly the three `CONTRACT.md` §6 named in advance. Each patches `cmd/superd/main.go:394`
— the one line that hands the supervised child its descriptors — and each verifies against **code**, never
against the comment above it.

```
$ sh scripts/mutants.sh --apply-all gates/operator-log
  goplog-a-24oplog-p1-as-it-shipped.sh: RED  (gate TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice caught it, -tags 'gate'; GREEN before the mutation)
  goplog-a-only-stdout-is-wired.sh: RED  (gate TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice caught it, -tags 'gate'; GREEN before the mutation)
  goplog-b-a-pipe-nobody-drains.sh: RED  (gate TestGOPLOGb_TheSupervisedChildsOutputArrivesSomewhereTheProductPutIt caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Re-run after amendment 1 landed (so the certification is against the unit as it now stands, not as it was
when the mutants were written): **identical, 3/3 RED**. `--verify-applies gates/operator-log`:
*"all 3 recorded mutant(s) in gates/operator-log still apply."*

**THE PAIR, MEASURED BY HAND, BECAUSE THE RUNNER ONLY JUDGES REDS.** `CONTRACT.md` §6 asked for the pipe
mutant *"`G-OPLOG-b` red, `G-OPLOG-a` GREEN — the pair is what makes either mean anything"*, and a `.gate`
file cannot assert a greenness. So it was executed separately:

```
$ sh gates/operator-log/mutants/goplog-b-a-pipe-nobody-drains.sh
$ go test -tags gate -count=1 -run 'TestGOPLOGa_' ./gates/operator-log/
--- PASS: TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice (0.77s)
```

An undrained pipe is not the null device, so the descriptor arm is right to stay green while the delivery
arm reds. **That asymmetry is the reason this unit has two gates and not one, and it is now observed
rather than argued.**

Same for the half-fix: under `goplog-a-only-stdout-is-wired`, `G-OPLOG-a` reds **on fd 2 alone** —

```
G-OPLOG-a FAILED (24OPLOG-P1): the supervised child's fd2 IS THE NULL DEVICE.
  child fd2 : dev=3364206962 ino=336 (Character Device)
```

— and `G-OPLOG-b` loses `markerErr` while logging that `markerOut` *"arrived — the product carried it to
…/target.log"*. A gate that had asked about "the child's output" as one thing would have been green there.

**`24OPLOG-P1` fix property 1 is discharged and the unit is accepted.** Properties 2 and 3 are not this
unit's (`CONTRACT.md` §5) and are still open — see §3 below, where `24SPILL-P3` now depends on one of them.

---

## 2. AMENDMENT 1 — `G-OPLOG-c` and `G-OPLOG-d`, and why a frozen unit was reopened

`OPEN-FINDINGS` `24SPILL-P1` (HIGH) and `24SPILL-P3` (MED), REVIEWER lane, prover pass 80. Both are
regressions on the fix the mutant pass above just certified. Adding gates to a frozen unit needs the one
ground `PROMPT-REVIEW.md` §4 allows — *the acceptance itself exposed a hole in the protocol* — and this is
that case, in its purest form yet:

> **A GATE THAT ASSERTS BYTES ARRIVE CANNOT OBJECT TO THE PAYLOAD, BECAUSE THE DEFECT MAXIMISES ITS
> ASSERTION.** `G-OPLOG-b` searches *"any file `superd` created under `SUPERD_RUN_DIR`"* for its marker. A
> classified document's full path written verbatim into that file satisfies it **harder**. All three
> mutants in §1 perturb delivery *downward*; there was no mutant for *"delivers too much"* because there
> was no clause a payload could violate.

| gate | asserts | at HEAD |
|---|---|---|
| **`G-OPLOG-c`** | after the ordinary provisioning path handles an operator-supplied document, that document's IDENTITY is not readable **in the clear** from any product-written file outside the seal | **RED**, 3.3s |
| **`G-OPLOG-d`** | a diagnostic sink the daemon cannot open does not stop the appliance **silently** — it SERVES, or it SAYS WHY somewhere that survives | **RED**, 20.9s |

Both red at HEAD; `G-OPLOG-a`/`-b` unchanged, still frozen, and **green in the same run**:

```
$ go test -tags gate -count=1 -p 1 -v ./gates/operator-log/
--- FAIL: TestGOPLOGc_TheProductDoesNotWriteAMissionDocumentsIdentityIntoTheClear (3.34s)
--- FAIL: TestGOPLOGd_AnUnopenableSinkDoesNotStopTheApplianceSilently (20.88s)
--- PASS: TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice (0.70s)
--- PASS: TestGOPLOGb_TheSupervisedChildsOutputArrivesSomewhereTheProductPutIt (1.03s)
```

That last fact is the load-bearing one and it is written into the contract (§9): **a fix that reverts the
sink to `/dev/null` makes `c` green and reinstates `24OPLOG-P1`.** Delivery and non-disclosure are one
run's assertion, not two rounds' — the trade this loop made last round is now mechanically impossible.

### What `G-OPLOG-c` actually drives — no simulation anywhere in it

Real `cmd/superd` supervising real `cmd/scd`, **built with no build tags** (`-tags gate` swaps the compute
and verb surfaces; the binary whose diagnostics this reads must be the operator's), driven over its own
loopback API with its own token. The corpus is one `.pdf` — `docs/00` line 110's own case — which takes
the deterministic path's ordinary **text-only refusal**. `HTTP 422`, fail-closed, nothing promoted, and:

```
  …/superd-run/target.log
      mode=-rw-r--r--  766 bytes  (1 occurrence(s))
      first line carrying it: ingestion: FAILED (fail-closed, nothing written): …/corpus/OPLOG-C-MISSION-DOCUMENT-IDENTITY-CANARY-4b7e21d0.pdf: .…
```

**The canary is planted in the document's NAME, never its contents.** Every canary in this tree until now
was mission TEXT (`gates/zeroize-staging` plants `"sqlite pages\x00"+stgCanary+…` and greps the staging
dir); on a classified corpus a document's identity is classified independently of its body, which is
precisely why the whole existing canary discipline was blind to this. A fix that scrubbed document text
and left paths alone stays red here.

**Anti-vacuity, and it is not decoration.** *"The canary is nowhere"* is satisfiable by a channel that
carried nothing — which is `24OPLOG-P1` again, this unit's other finding. So `G-OPLOG-c` counts the
diagnostic bytes the product wrote and is **INCONCLUSIVE, never green**, if there are none.

### `G-OPLOG-d` discovers the sink; it never names it

Run 1 is an ordinary supervised run and reports which file the product chose to carry the child's output.
Run 2 makes **that** path unopenable (a directory in its place — one of the four ways the row names) and
changes nothing else. Same binary, one variable: that is also the control that stops the red being read as
*"the daemon would not start"*. The daemon's own fd 1 and fd 2 are the null device in run 2 **because that
is the shipped configuration** (`H-oplog-2`), and the run dir stays writable so a daemon that chooses to
record its refusal has somewhere to record it — which is what keeps the disjunction fair to the
fail-closed answer. Measured: no child, no file, nothing anywhere.

### Neither gate picks a resolution, and both rows say the choice is the operator's

`24SPILL-P1` offers two (sink inside the shred perimeter / producers stop emitting mission-derived
substrings) and `G-OPLOG-c` is green under either: crypto-shred destroys what is *encrypted* under the
DEK, so a sink genuinely inside the perimeter does not hold the identity in the clear, and a producer that
never emits it does not either. `24SPILL-P3`'s choice is fail-closed vs degraded-but-serving, and
`G-OPLOG-d` asserts the disjunction both answers satisfy. **What shipped satisfies neither.** That is the
only state either gate is red in, and it is the whole reason they can be authored before Dave decides.

### Three holes recorded (`CONTRACT.md` §10)

- **`H-oplog-4` — `24SPILL-P2` (the unbounded sink) is NOT gated, deliberately.** Gating a bound means
  freezing a ceiling, and the row says the behaviour **at** the bound must be chosen against
  `24OPLOG-P1`'s property (a rotation that silently deletes the older segment re-creates *"the operator
  never sees it"*) **and** against `24SPILL-P1`'s unresolved resolution (*"the bound must not leave
  un-shredded rotated segments behind"*). A ceiling frozen before those choices is a gate the `P1` fix
  would immediately reopen. **It is owed the moment `P1`'s resolution is picked.** This is the one row of
  the three I did not close, and it is the deferral I am least comfortable with — it is a real MED sitting
  ungated for at least one more round.
- **`H-oplog-5` — `G-OPLOG-c` excludes `store.db*` from its search, by name.** The gate's only assumption
  about a filename, and it errs toward NOT reporting a hit — the unsafe direction. It exists because
  `24SPILL-P1`'s *preferred* resolution sends the identity TO the sealed record on purpose; counting a hit
  there would make the gate red against its own row's fix. Whether that store is genuinely sealed is
  `gates/L2.3`'s property, and on the cold box this gate boots it is not sealed at all.
- **`H-oplog-6` — the identity also travels on the HTTP response body**, and that is asserted neither way.
  That channel is the operator's UI (`gates/guard-output`'s), not this unit's.

---

## 3. THE BUILDER'S `## HOLES`, each resolved or deferred

**`H-b49-1` — the committed temp-mutant on `main`. RESOLVED, and it was the most important thing in the
report.** The builder routed it to the reviewer and refused to touch it, correctly: unwinding a mutant
pass's residue is the exam's business. It was still applied at HEAD when this pass started.

```
$ go test -tags gate -count=1 -run 'TestG06' ./gates/D0/      →  FAIL   (before)
$ git diff 28d16c7a~1:justfile -- justfile                    →  (empty, after the repair)
$ go test -tags gate -count=1 -run 'TestG06' ./gates/D0/      →  ok  0.948s
$ go test -tags gate -count=1 -p 1 -run 'TestG03c' ./gates/D0/ →  ok  256.669s
```

Measured **both ways**, and the repair is a deletion of exactly the one fabricated line `28d16c7a`
inserted — the working justfile is now byte-identical to its parent's. `G0.3c` green is the part that
matters: **`gates/D0` had been certifying nothing since 18:01, which means the machinery that certifies
every mutant in this tree — including §1's — was disarmed while §1 ran.** §1's reds were also observed
directly (`-run` per gate, above), so they stand on their own evidence.

The second residue commit (`6fd045e4`, `g07`) was inspected and its mutation is **not** applied (`grep
det2 justfile` empty; the justfile matches `28d16c7a~1`, which is already after `g07`'s restore).
Incident closed by naming both, which is the only form `--exam-clear` accepts while the detector is red:

```
EXAM CLEAN POINT RECORDED: d42bb03789f6cc2174a2c0a18abe375d507db3d0
  DISMISSED — named by this act, and therefore declared inspected:
    28d16c7a1a2af4a22d6b7d5c863c429e92162982   temp-mutant g06-park-on-the-index-line.sh
    6fd045e476a22da1ae29d9d49f02edd70a3e5fcd   temp-mutant g07-bare-go-test-bypasses-the-observer.sh
  Nothing durable records who dismissed these, when, or why: this output is the only
  artefact there is, so keep it with the round it belongs to.
```

That last sentence is the tool telling the truth about itself, so it is kept here verbatim. **This is why
`drive.sh` could refuse to start a round: the detector was red and the clean point is per-clone and never
committed.** Whether the clear should leave a durable record is a loop-architecture question and belongs
in the operator lane (`H-r46-1`'s neighbourhood); it is not mine to build.

**`H-b49-2` — the sink choice is the builder's only because §5 declined to make it. ACKNOWLEDGED, and it
is now `24INTENT-Q5` (OPERATOR).** Nothing here forecloses property 2: `G-OPLOG-c` accepts any sink that
does not hold mission identity in the clear, including a UI channel.

**`H-b49-3` — the launcher half is still open (`H-oplog-2`). STANDS, and it is now load-bearing in a new
place:** `G-OPLOG-d` reproduces exactly that configuration rather than merely recording it, so the plist
hole is at last *observed* by something, even though closing it remains property 2/3 and Dave's.

**`H-b49-4` — `dropped` still reaches no wire (`H-r43-1`).** DEFERRED, different row, unchanged by this
pass. It is `24GUARD-P3`'s neighbourhood now, not this unit's.

**`H-b49-5` — "I have added an UNBOUNDED, CHATTY sink and there is no rotation anywhere in this product."
DEFERRED to `H-oplog-4`, and the builder deserves the credit for it — see §4.**

---

## 4. WHAT THE BUILDER WAS RIGHT ABOUT

**It found `24SPILL-P2` itself, one round before the prover measured it, and wrote it up against its own
change.** `H-b49-5` is not a hedge: it greps for `rotate|MaxSize` tree-wide, reports no hits, names
`flight.jsonl` as the precedent **and then refuses the precedent** — *"`flight.jsonl` grows only on repair
firings, which are rare; `target.log` grows with every operator interaction… a disk-exhaustion surface
that did not exist before my change."* That is the row, in the builder's words, before the row existed.

**It refused the cheap sink and proved why with the committed plist rather than by citing the contract**
(`§4`), and it went further than the contract had: *"`scripts/run.sh` contains zero references to
`superd`… the supervised topology is reachable only under launchd, where the plist supplies nothing.
Every hand-run in this project's history bypassed the code being fixed."* That is a sharper statement of
*why `24OPLOG-P1` survived* than the finding or my contract managed, and it is why `G-OPLOG-d` models the
null-device launcher rather than the file one.

**It corrected its own mid-round diagnosis in public** (`H-b49-1`'s ⚠️): it had concluded a concurrent
reviewer pass was running, wrote it up as a loop-architecture defect, then found the temp-commits were its
own `just gates` run and withdrew it — keeping the one durable lesson (*"`just gates` is not a read-only
measurement"*). The channel is honoured: that withdrawal cost it a finding and it published it anyway.

---

## 5. MY OWN ERRORS

**1. The sentence `24SPILL-P1` indicts is mine.** `CONTRACT.md` §5 — *"IT DOES NOT PICK THE SINK, because
that is not the exam's to pick"* — was written by the reviewer one round ago, and it answered a **routing**
question while silently also deciding a **confidentiality** one. It even named four holes, and not one of
them was about content. The gate had no clause a payload could violate because I never wrote one, and
`H-oplog-2` (the hole I *was* proud of) is about where the bytes fail to arrive, never about what they
are. **The builder shipped exactly what the contract licensed.**

**2. Two designs I nearly landed, both of which would have decided a question that is Dave's.**

- `G-OPLOG-c` was first drafted to require running the product's **zeroize** and asserting the bytes were
  gone afterwards. That reads the finding faithfully — but it makes the gate green only under resolution
  (A), because under (B) there is nothing to destroy and the gate would be measuring the wrong thing.
  Replaced by *"not readable in the clear"*, which both resolutions satisfy, once I noticed that
  crypto-shred destroys what is **encrypted** under the DEK — so a sink genuinely inside the perimeter
  cannot hold the path in plaintext anyway.
- `G-OPLOG-d` was first drafted to make the sink unopenable by making the **whole run dir** read-only.
  That is name-free and tidy, and it is wrong: it also removes the only place a fail-closed daemon could
  write its refusal, so the disjunction collapses and the gate silently demands the degraded-but-serving
  answer. Replaced by occupying the discovered sink path alone, leaving the run dir writable.

The check that caught both was asking, of each draft, **"which of the operator's two resolutions does this
gate forbid?"** — the same question `24SPILL-P1` had to ask of my §5.

**3. A third gate I wrote and then deleted before committing.** I had drafted `G-OPLOG-d` as *the sink is
not world-readable* (`0644` measured, versus `scd`'s own token at `0600` three directories away). It is
true, it is cheap, and **no `OPEN` row carries it** — a red gate on a property nobody has filed is the
reviewer inventing builder work, and worse, it is a cheapest-green target that looks like it addresses
`24SPILL-P1` and does not: a mode bit is nothing to a captured box. The mode is now reported as *evidence*
in `G-OPLOG-c`'s failure text and asserted nowhere.

**4. A tool slip worth one line:** I issued a `cd`-ing shell call in parallel with another that assumed
the repo root, and the second failed on a path that did not exist. No effect on any measurement; every
result in this file was re-run from an absolute root.

---

## 6. STATE HANDED ON

- **`gates/operator-log`: ACCEPTED for `24OPLOG-P1` fix property 1** (3/3 mutants RED, `--verify-applies`
  clean). **Two new RED gates**, `G-OPLOG-c` (`24SPILL-P1`, HIGH) and `G-OPLOG-d` (`24SPILL-P3`, MED).
- **THE BUILDER IS UNBLOCKED AND HAS A GATE.** Both new gates are red at HEAD, both name the row they
  serve, and neither picks a resolution. ⚠️ **`G-OPLOG-a`/`-b` must stay green through the fix** — the
  package is one run and the trade is the failure mode.
- **`gates/D0` is re-armed** (`G0.6` ok, `G0.3c` ok 256.7s) and the exam-residue incident is closed at
  `d42bb037`. Anyone baselining `just gates` against the builder's `54 ok / 2 FAIL` should expect
  **`gates/D0` ok→FAIL reversed** and **`gates/operator-log` ok→FAIL** (this pass's two intended reds);
  `gates/antipattern` (A03 = 14) is unchanged and unrelated. I did not run the tree-wide sweep myself —
  `just gates` commits temp-mutants to `main`, and I was not willing to run it in the same pass that
  repaired a temp-mutant left on `main`.
- **Still owed on this unit:** `H-oplog-4` (`24SPILL-P2`, gate it once `P1`'s resolution is chosen).
  **Unchanged elsewhere:** the ten rotted mutants, `H-b46-1`, and the rest of the reviewer queue.
