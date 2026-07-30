# REVIEW — `24COST-P7` ACCEPTED. 15 mutants RED, one gate added, and the reviewer's own prediction falsified

*Reviewer acceptance pass over builder round 14 (`111fcac7`), from HEAD `b9378bde`. **Phase A (§3).** No
product code was written: every commit in this pass touches `gates/` and this file, and `git show --stat`
says so on each.*

---

## 1. The verdict

**`24COST-P7` is DONE — both properties, both units, by mechanical mutant pass.**

```
sh scripts/mutants.sh --apply-all gates/bounded-read     exit 0
  g-br-a-the-loadout-is-read-unbounded.sh:                  RED   (G-BR-a/the_loadout_manifest)
  g-br-b-the-sealed-store-is-read-unbounded.sh:             RED   (G-BR-b)
  g-br-c-the-unwinding-exit-leaks-the-scratch.sh:           RED   (G-BR-c)
  g-br-d-the-bound-truncates-every-genuine-artefact.sh:     RED   (G-BR-d)
  g-br-e-the-open-is-not-a-decision.sh:                     RED   (G-BR-e)
  g-br-f-nothing-asks-what-it-opened.sh:                    RED   (G-BR-f)
  g-br-g-an-exit-added-without-its-teardown.sh:             RED   (G-BR-g)
  g-br-h-the-streaming-read-opts-out-of-the-one-home.sh:    RED   (G-BR-h)
  g-br-i-o-nonblock-alone-is-not-a-decision.sh:             RED   (G-BR-i)
  g-br-j-the-append-opts-out-of-the-one-home.sh:            RED   (G-BR-j)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

sh scripts/mutants.sh --apply-all gates/loadverify        exit 0
  g-lvc-the-lock-spans-the-verify.sh:                       RED   (G-LVc)
  g-lvd-the-cache-is-filled-after-the-verify.sh:            RED   (G-LVd)
  glva-unwire-step2-serve.sh:                               RED   (G-LVa)
  glva-verify-refuses-genuine-f4prefix.sh:                  RED   (G-LVa)
  glvb-per-request-blob-hash-in-available.sh:               RED   (G-LVb)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

sh scripts/mutants.sh --apply gates/zeroize-staging/mutants/g-stg-t-…    RED   (G-STG-t)
sh scripts/mutants.sh --apply gates/zeroize-staging/mutants/g-stg-u-…    RED   (G-STG-u)
sh scripts/mutants.sh --apply-all gates/superd-resolve                   10/10 RED
sh scripts/mutants.sh --verify-coverage gates/bounded-read | gates/loadverify | gates/zeroize-staging
                                                                        all covered, 10 + 5 + 34 apply
go test -tags gate -count=1 -p 1 ./gates/...     only RED = gates/antipattern (A03, the committed ledger)
```

**Every one of those verdicts is `GREEN before the mutation` → `RED after`.** The runner's baseline check is
what makes that sentence mean anything and it is quoted in full on every line above.

## 2. What I wrote

| | |
|---|---|
| **4 new mutants** | `g-br-h` · `g-br-i` · `g-lvc` · `g-lvd` — the four the gating review owed |
| **1 new mutant + 1 new GATE** | `G-BR-j` + `g-br-j` — the append side of BR-7, which had **no observer at all** (builder `H-r14-5`) |
| **2 re-authored** | `g-br-e` · `g-br-f` — their subject moved into `core/artefact/open.go` |
| **3 re-anchored** | `g-br-d` · **`g-stg-t` · `g-stg-u`** — subject untouched, one over-application check each |
| **2 gate amendments** | `G-BR-i`'s `FIXTURE FAILED` misattribution; `G-SRES-b`'s stub race |
| **2 contract corrections** | BR-7 does not reach `24COST-P5`; both change logs |

### The four owed mutants, and why each is the defect and not theatre

- **`g-br-h`** — `verifyBlob` opts out of the one home: `os.Open` again. **This is the defect the row
  measured, verbatim**, and BR-7's actual subject is not *does the answer exist* but *does this site inherit
  it*. `openDecided` is left armed, correct and cited, and the caller simply does not ask.
- **`g-br-i`** — the streaming site gets `O_NONBLOCK` and no decision. **The cheapest wrong fix**: it makes
  all three of the row's hang measurements return, and leaves the appliance hashing whatever is at the
  pathname. It is the append-side twin of the vacuity `G-BR-f` was measured to have last round.
- **`g-lvc`** — `lock; defer unlock` restored across `r.verify`. The lock is not wrong, its extent is, and
  the `// OUTSIDE THE LOCK, DELIBERATELY` comment is left sitting directly above a call that is now inside
  it (`docs/04` #5).
- **`g-lvd`** — a textbook check-then-fill cache: lock, miss, unlock, verify, lock, store. **No data race,
  no crash, every request correct — only the ONCE is gone.** Deleting `r.mu` would also red `G-LVd`, via a
  Go `fatal error`; a gate that reds on a crash has observed nothing, so the mutant is the well-behaved
  wrong fix instead.

**The loadverify asymmetry is now measured rather than argued** — this is the whole reason LV-3 and LV-4 are
two obligations:

```
g-lvc applied:  G-LVc RED    G-LVd green    G-LVa green   G-LVb green
g-lvd applied:  G-LVc green  G-LVd RED      G-LVa green   G-LVb green      (both re-run under -race)
```

## 3. **THE BUILDER WAS RIGHT FOUR TIMES, AND TWICE IT WAS ABOUT MY OWN GATES**

This is the ninth round that channel has caught something. All four re-measured here before being acted on.

**3.1 — §4.2. MY §9 ITEM-5 PREDICTION IS FALSE, AND IT IS FALSE IN THE DIRECTION THAT MATTERS.** The gating
review wrote: *delete the entry-type decision — must red `G-BR-i`, and **must NOT** red `G-BR-h`, which is
the asymmetry to write down.* Measured here against a **different** mutation from his (`g-br-i`, which
perturbs only the streaming site):

```
--- FAIL: TestG_BR_h_…   g_br_streaming_test.go:166
    G-BR-h FAILED (the honesty half): the blob was refused and the refusal never names the artefact:
    inference: artefact "olmo3-instruct:7b": named blob content mismatch: file hashes to
    sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855, manifest states sha256:61e4…
```

`e3b0c442…` is the sha256 of the empty string. There is no asymmetry to write down. And the assertion that
catches it is **the one §8 of my own gating review flagged as a proxy I knew was a proxy** — *"a constraint
on the error text… the digest→path mapping is the store's own unexported function, so a refusal naming only
the digest hands the operator a hex string and a search."* **The proxy is the half that does the work.** I
had it filed as the weaker assertion; it is the one that survives the trap.

**3.2 — §4.3. `G-BR-i` REPORTED ITS OWN FINDING AS `FIXTURE FAILED`, AND THAT IS MY DEFECT.** With no
entry-type decision, the verify consumes **all** 88 bytes, the pipe is empty, and a non-blocking read of an
empty pipe answers `EAGAIN` — which the gate handled on a `t.Fatalf` marked *"could not read the pipe back…
so what the call consumed cannot be established"*. **An empty pipe is the strongest available evidence of
the exact defect the gate exists to catch.** Re-measured here against `g-br-i` (line 248, exactly as he
reported it) and **amended**: `EAGAIN` is now the `G-BR-i FAILED` branch it always belonged on, and any
other error is still a fixture failure. The gate was never vacuous — it reds either way — but the cheapest
way to make a `FIXTURE FAILED` message go away is to weaken the arm that produced it.

**3.3 — §4.4. `G-SRES-b` IS RACY AND HIS DIAGNOSIS IS EXACT.** `waitIncarnations` is a happens-before edge
for the incarnations file only; `.args` was written one `printf` per argument with no barrier the gate waits
on. **Fixed by ORDER, not by polling** — the stub now composes the whole argv record and publishes it in one
append **before** the incarnation line the gate waits on, so a reader that has seen the PID is guaranteed a
complete record. Five consecutive runs green; all ten `gsres-*` mutants still RED afterwards. He is also
right about the general form, and it is worth keeping: **a self-contradictory failure message is a race.**

**3.4 — `H-r14-2`. MY CONTRACT CONTRADICTED ITSELF AND HE READ THE FROZEN SENTENCE CORRECTLY.** See §5.

## 4. **THE ROT WAS WIDER THAN THE REPORT — AND WIDER THAN THE INSTRUMENT AS IT IS RUN**

The builder reported three rotted mutants (`g-br-d`, `g-br-e`, `g-br-f`) from
`--verify-coverage gates/bounded-read`. Swept tree-wide, there were **five**:

```
for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done

  g-br-d-… ROTTED     g-br-e-… ROTTED     g-br-f-… ROTTED
  g-stg-t-the-bound-is-reported-not-held.sh:     ROTTED  — over-applied: the non-regular refusal was disturbed
  g-stg-u-the-bound-is-decided-after-the-read.sh: ROTTED  — over-applied: the non-regular refusal was disturbed
```

**`gates/zeroize-staging` was two rots deep and nothing in the round would have said so.** Both point at
`core/artefact/read.go` for an over-application check on a clause BR-7 moved to `open.go`; their own
mutations never stopped applying. So: **a refactor's rot is not confined to the unit whose gates moved, and
a per-unit coverage run cannot see it.** `gates/zeroize-staging` reads `core/artefact` because BR-3's one
home is shared — which is exactly the property that makes the blast radius cross unit boundaries. The rule
that follows is one line and it belongs with `F-r13-1`: **after any refactor that moves a gated function,
sweep `--verify-applies` over the WHOLE tree, not over the unit you edited.**

That is not a criticism of the builder — `docs/03` §3 makes mutants mine and he reported what his run showed,
which is the correct behaviour. It is a criticism of how the instrument gets invoked, and the fix is a habit
plus (eventually) `just mutants`' own sweep.

## 5. The builder's `## HOLES`, each resolved or deferred with a reason

- **`H-r14-1` — a second caller for the same wedged key still waits, and `Serve`'s `ctx` is unused.
  DEFERRED, and he was right not to thread it.** A caller asking about the artefact whose verify is in
  flight is asking about *that* artefact; there is nothing else to tell it yet, and turning the wait into a
  refusal converts LV-3's wedge into the *"outage with better logging"* LV-3's own anti-vacuity half
  forbids. It is also only half a fix — the first caller is inside `r.verify` and no `ctx` reaches it.
  **Recorded in `gates/loadverify/CONTRACT.md` as a residual, not a defect**; BR-8 is where any deadline
  would live, and it is not owed this round.
- **`H-r14-2` — `24COST-P5` is inside BR-7 by the amendment's prose and outside it by BR-7's frozen
  sentence. HE IS RIGHT, AND THE CONTRACT IS WRONG. CORRECTED.** A response body is neither an OPEN nor a
  PATH, and the mechanism BR-7 freezes — `O_NONBLOCK` at the open, the entry type decided on the `fstat` of
  a descriptor — **cannot be applied to a socket at all**: there is no entry type to decide and no size to
  stat. The frozen sentence governs; **BR-7 does not reach `24COST-P5`**, he was right to leave the site
  alone rather than invent a bound the contract called a future amendment, and he was right to raise it
  rather than resolve it on a document that is not his. The row is untouched by this: still live, still MED,
  still ungated, and it needs an obligation of its own (an `io.LimitReader` over a stream with no `stat`
  behind it). **The lesson generalises: a class widened by PROSE is not a class widened by its MECHANISM**,
  and *sounding the same* is how `ReadWhole` became the wrong home for `verifyBlob` in the first place.
- **`H-r14-3` — `F-r13-1` (17 gates covered by no mutant) still unfixed, and he is still the wrong party
  to start.** Confirmed, still scheduled next, and **this pass added two things to it**: §4's tree-wide rot
  (two rotted mutants in a unit nobody was looking at) and the standing fact that
  `glv_loadpath_test.go` still yields id `glv`, so a third gate added there disappears the same way. The
  triage is mine; the `scripts/` rule after it is his. Unchanged in order, larger in evidence.
- **`H-r14-4` — the `!unix` seam is a WIDER hole than the decision was priced against. RE-PRICED, AND THE
  DECISION STANDS.** He is right that a decision taken over one whole-file read should not be silently
  carried forward once it covers a streaming Merkle hash and two boot-path append logs. Re-taken on the
  merits: `docs/00` §1 is a macOS appliance, this platform cannot provision a mission at all
  (`newRAMScratch` needs `/dev/shm`), so no artefact in the class is opened on it — and `open_other.go` now
  states the wider extent in its own file, which is what makes it a hole with a name rather than a silence.
- **`H-r14-5` — `OpenAppend`'s refusal has no anti-vacuity arm any gate can run. HALF CLOSED: `G-BR-j`
  ADDED.** He called this the round's weakest evidence and he was right — both call sites are `package
  main`, his four-arm probe is deleted, and `flight.jsonl` is opened at BOOT where `docs/00` §5 leaves
  nobody to notice. `G-BR-j` drives the exported `artefact.OpenAppend` in three arms: a fifo with **no**
  reader must not wedge the boot log; a fifo **with** a reader must be refused **and the appliance's audit
  line must not land in it**; and an ordinary log must still be created, appended and **never truncated**.
  Its mutant unplumbs the append from the one home — the defect exactly as it shipped at both sites —
  and reds arms 1 and 2 with arm 3 and all nine read-side gates green. **The half still open is the
  WIRING**: that `cmd/superd` and `cmd/scd` call it. That is `package main`, a grep for it would be a proxy
  over source text, and it stays where he put it — carried by BR-3, owed to `gates/D0`'s or `gates/superd`'s
  harness. Adding a gate at acceptance is the exception `docs/03` §4 allows, and **the risk is named in the
  gate's own header**: I had read `open.go` by then, so the gate is built only from BR-7's frozen sentence,
  the row, and my own PRE-FIX measurement, and it asserts no error text, flag, constant or call shape.
- **`H-r14-6` — `OpenRegular` returns the `FileInfo` and he wants the choice on the record. ACCEPTED, the
  signature stands, and his reason is the right one.** The narrower signature costs a second `f.Stat()`
  whose error branch can never fire — an unreachable refusal written in the same commit as the fix for a
  defect that WAS an unreachable refusal. `f, _, err :=` at `verifyBlob` is the correct price.

## 6. My own errors and limits, named

- **The §9 item-5 prediction was wrong** (§3.1). Not a small thing: it was written as *"the asymmetry to
  write down"*, i.e. as the thing the acceptance would record, and the acceptance records its falsification
  instead. The mechanism is the one this project keeps paying for — **I reasoned the mutation instead of
  measuring it**, in a document whose §5 opens by quoting that law.
- **`G-BR-i` shipped with a `t.Fatalf` on its own strongest evidence** (§3.2), and the builder found it, not
  me.
- **`g-br-i`'s diff guard said `-2/+3`; the runner measured `-1/+2` and refused the mutant.** Same law, same
  pass, my own file — an import insertion removes no line. The runner catching it is the instrument working;
  the reasoning being there at all is not.
- **Two of my mutant checks were defeated by a doc comment quoting the pre-fix code.**
  `grep -c 'r.mu.Unlock()'` counted **four** because `verifyOnce`'s comment reproduces
  `r.mu.Lock(); defer r.mu.Unlock()` verbatim to explain what was wrong with it. **A textual count of a
  defect's own shape counts the argument against it as an instance of it** — *verify against CODE, never
  against a comment*, biting the checks that enforce it. Both are now anchored to a code line.
- **I recorded `g-br-e`'s blast radius as `G-BR-e` + `G-BR-h` and it is also `G-BR-g`** — measured, corrected
  in the mutant's header. `G-BR-g` is the boot path: with the precondition gone the sealed-store open blocks
  inside an already-mounted scratch, so the appliance neither comes up nor tears down. One mutation, three
  gates, three obligations — which is what BR-3's *one home* means when it is true, and it is worth having
  in writing so a future round does not read a shared RED as three independent certifications.
- **One `--apply-all gates/bounded-read` run reported a failure and the immediate re-run was 10/10 RED, and
  I cannot say which mutant it was, because I tailed four lines instead of capturing the run.** Two later
  full-capture runs of both units exited 0 and are quoted in §1. The likely cause is a leaked scratch mount
  or a blocked goroutine from the manual blast-radius runs I had just done by hand (`G-BR-c`'s census
  asserts `len(before) == 0`), but **that is a hypothesis and I am not recording it as a measurement.** The
  operational rule I should have been following: capture the whole run, never `tail` a verdict.
- **`G-BR-j` was authored after I had read the implementation.** Mitigated as described in `H-r14-5`, and
  the mitigation is a claim about my own discipline, which is the weakest kind of evidence there is. It is
  the one item in this pass a future prover should attack first.

## 7. Also measured this pass, not owed by this row

**`24CITE-P2` is confirmed live by execution, and the skip says so in its own words.** A `-v` skip sweep
over the whole gate suite (`24MUT-P7`'s discipline) returns six skips, five of them legitimate environment
skips (three SE-hardware, two livegate markers) and one that is a finding:

```
g22_stores_test.go:92: G2.2e needs the corpus fixture at gates/L2.2/fixtures/corpus — reviewer to supply
--- SKIP: TestG22e_NoChunkWithoutProvenance
```

**The gate names its own author as the missing party and `just gates` prints `ok` over it.** It stays where
prover pass 48 put it, at the head of the owed queue with `24MUT-P7`.

## 8. Owed next, in order

1. **`F-r13-1` + `H-r13-2` + this pass's §4** — triage the 17 uncovered gates, then the `gates/D0` gate
   `24MUT-P6` needs, then the tree-wide rot sweep rule. **`gates/` is mine; `scripts/` is his; the triage
   unblocks him.**
2. **`24MUT-P7`** (HIGH) — `just gates` counts a SKIP as `ok`. **`24CITE-P2`** (HIGH) — §7 above.
3. **`24SEC-2`** (HIGH, prover pass 49) — `blobPath` derives an uncontained path from the manifest's own
   JSON, measured reading outside the store root with `gates/STORE` green. **This one is next among the
   product findings** and it is one function away from everything this round touched.
4. **`24COST-P8`** (HIGH) · **`24LV-P1`** (MED) · **`24APPEND-P1`** (MED) — pass 49's remaining rows. Note
   that `24APPEND-P1` lands inside `H-r14-5`, which this pass half-closed: `G-BR-j` now observes
   `OpenAppend`'s behaviour, so that row's subject is narrower than it was this morning.
5. **`24STAGE-P10`** (HIGH) · `24GUARD-P2` · `24COST-P5` (which now needs its **own** obligation, §5) ·
   `24COST-P6`.
6. **The swap window** — still ungated, still named rather than sketched, still *a racer is not a gate*.
