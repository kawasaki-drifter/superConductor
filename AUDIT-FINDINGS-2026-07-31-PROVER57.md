# Out-of-loop prover pass 57 — `ac708e20`

*Falsify by execution, from outside. No product code written, no `gates/` file written, no existing
`OPEN-FINDINGS` row touched, no `Status` set. Work done in disposable `/tmp/pv57` (a clone checked out at the
committed HEAD `ac708e20`), `/tmp/pv57or` (a scratch Go package used as the `go test -run` oracle) and four
throwaway scratch units `/tmp/pv57s-ctl|-p1|-p2|-p3|-p4`. Every scratch tree verified clean after every run.*

**The delta audited:** `9e79f0ec..ac708e20` — reviewer r22 accept (`G0.3n`, `G0.3p`, the `H-r21-2` citation
sweep) and builder r23 (`24MUT-P14` arm A, `run_pattern_heads`). **23 files, and not one of them is product
Go.** §4b is therefore owed but not run in full; see §5.

---

## 1. `24MUT-P15` — THE COVERAGE ROUTE JUDGES A *PROJECTION* OF A `-run` PATTERN; `go test -run` COMPILES THE WHOLE OF IT. WHATEVER THE PROJECTION DISCARDS IS INVISIBLE TO BOTH AUTOMATED OBSERVERS.

**Where** (symbols, per `H-r21-2`): `scripts/mutants.sh` — `alternatives_resolve_to_one` (the
`grep -Ec -- "${ar_a%%/*}"` line), `run_pattern_heads` (the two `${rph_a%%/*}` branches), and
`verify_coverage`'s per-gate loop (the `p="$(run_pattern_heads …)"` / `grep -Eq "${p%%/*}"` pair) ×
`apply_one` (`GATE DID NOT EXECUTE`, and the `mode = ci` livegate DEFER) × `gates/D0`
`g03p_one_decomposition_of_a_run_pattern_test.go` × `g03m_coverage_names_the_gate_test.go` (`g03mScratch`).

### The property claimed

`run_pattern_heads`'s header, landed one commit ago, says the function returns *"a `-run` pattern rewritten as
THE SET OF TOP-LEVEL TEST NAMES IT SELECTS"*, and both of the round's headers claim the residual failure
directions are safe:

- `run_pattern_heads`: *"AN ALTERNATIVE WHOSE `/` FALLS INSIDE A BRACKET OR GROUP (`A(x/y)`) is cut to an
  unparseable head, and the joined pattern is then unparseable too, so `grep -E` fails and the mutant names NO
  gate. **That is the same fail-safe direction**…"*
- `alternatives_resolve_to_one`: *"AN UNPARSEABLE ERE RESOLVES TO NOTHING… That is the fail-safe direction and
  it is also the CONSISTENT one: **`grep -Eq` on the same pattern would have failed too**…"*

Both claims are true when the malformation sits **before** the `/`. `${a%%/*}` is the operator that decides
which half is which — and `grep` is never given *the same pattern*, it is given the **head**. Put the
malformation **after** the `/` and the cut deletes it before either check can see it, and the direction
inverts from fail-safe to fail-open.

### The effect measured — ARM A, the SILENT direction

Hand-rebuilt copy of `G0.3m`/`G0.3p`'s own fixture (`/tmp/mkscratch.sh`: same two gates, same subject files,
same mutant shape, a real `git init`ed repo holding a copy of the runner under test). **Control first**, so
the harness is a real harness — `.gate` = `TestG95_ReddenedByTheMutant/whole|TestG95_LeftGreenByTheMutant`,
one mutant reddening both, i.e. `G0.3p` arm 1's post-fix expectation:

```
--verify-coverage gates/alpha   all gates in gates/alpha have a recorded mutant that still applies   RC=0
--apply-all       gates/alpha   g95-both.sh: RED (gate … caught it; GREEN before the mutation)       RC=0
```

Now move ONE character — an unbalanced `)` inside the `/`-tail, everything else byte-identical:

`.gate` = `TestG95_ReddenedByTheMutant/whole)|TestG95_LeftGreenByTheMutant`

```
--verify-coverage gates/alpha   all gates in gates/alpha have a recorded mutant that still applies   RC=0
--verify-applies  gates/alpha   all 1 recorded mutant(s) in gates/alpha still apply                  RC=0
--apply-all       gates/alpha   g95-both.sh: GATE DID NOT EXECUTE on the CLEAN tree — 0 tests ran
                                (-tags 'gate', -run 'TestG95_ReddenedByTheMutant/whole)|TestG95_…')
                                MUTANT PASS FAILED
```

**Both automated observers report the unit fully covered. The gate cannot execute at all.** The pre-pass
resolves it because it validates `TestG95_ReddenedByTheMutant` — the head — and the `)` that makes the pattern
uncompilable lives in the discarded tail. `run_pattern_heads` then hands the deciding line the same clean
head, so the two halves agree with each other perfectly and both are wrong about `go test`.

It needs no alternation. The same result, one alternative, on the two most ordinary ways to mistype a tail:

| `.gate` | `--verify-coverage` | `--apply-all` |
|---|---|---|
| `TestG95_ReddenedByTheMutant/[whole` | credits `TestG95_ReddenedByTheMutant` (only the *other* gate reaches `MISSING`) | `GATE DID NOT EXECUTE` — `MUTANT PASS FAILED` |
| `TestG95_ReddenedByTheMutant/who(le` | same | same |

**And for a livegate unit no route in the repository can ever see it.** `--apply-all` is `mode = ci` and
DEFERS livegate mutants; `apply_one` classifies the tier off `list_pattern="${pattern%%/*}"` — the same cut, at
the third site `H-r23-1` names — so classification succeeds on the head and the run never happens. The two
routes that *do* run, `--verify-coverage` and `--verify-applies`, are the two measured clean above.
`gates/L1.3/mutants/g13c-refuse-all.gate` — **the tree's only multi-alternative `.gate`, and the only covering
evidence its two gates have** — is a livegate one.

### The effect measured — ARM B, the LOUD direction, and a guard that never sees its own case

An **empty top-level alternative** (`A|`, `|A`, `A||B`) is deleted before the pre-pass can count it. Not by
`${a%%/*}` — by the `IFS`-newline word split both functions use. Newline is `IFS` *whitespace*, so empty
fields vanish:

```
top_alternatives 'A||B'                  ->  3 lines: <A> <> <B>
IFS=nl; set -- $(top_alternatives 'A||B') ->  argc=2:  <A> <B>
```

`go test -run` does the opposite: an empty alternation branch is `regexp ""`, which matches **every** test.
Measured against a compiled oracle binary (`TestA` with subtest `whole`, `TestB`, `TestC`), 70+ spellings, all
identical in kind:

```
pattern            go test -run selects      instrument credits      pre-pass
TestA||TestB       TestA,TestB,TestC         TestA,TestB             resolves
|TestA             TestA,TestB,TestC         TestA                   resolves
TestA|             TestA,TestB,TestC         TestA                   resolves
```

End to end on the scratch unit, `.gate` = `TestG95_ReddenedByTheMutant|`, one mutant reddening **both**:

```
--verify-coverage   MISSING mutants for: TestG95_LeftGreenByTheMutant       RC=1
--apply-all         g95-both.sh: RED (gate … caught it)  MUTANT PASS: every recorded mutant made its
                    gate RED                                                RC=0
```

Two routes, opposite verdicts, byte-identical input — `24MUT-P14` arm A's own shape at an input its fix does
not reach. This is the false-ACCUSATION direction, so it is loud; what makes it worth a row is **the guard
that would have caught it and never sees the input**. `alternatives_resolve_to_one`'s rule is *"each top-level
alternative must resolve to exactly one gate"*, and the empty alternative is precisely the one that resolves
to **all** of them — `printf 'TestA\nTestB\nTestC\n' | grep -Ec -- ""` → **3** → `≠ 1` → refused, loudly, with
the explanatory diagnostic. It never gets there. The rule is correct; the input is deleted upstream of it.

### Why the gate and its mutant both missed it

`G0.3p` is not vacuous — it is **narrow, in exactly one direction**. Both its arms are built from
`g03mScratch`'s two well-formed gate names, joined by a literal `|` and carrying a literal `/whole`. Every
input it drives is well-formed **on both sides of the cut**, so no arm has ever handed the pre-pass a pattern
whose malformation lives after the `%%/*`, and no arm has ever handed it an empty alternative. The gate
asserts the two things arm A's fix is *for*; it cannot assert what the fix's own header asserts about its
residuals, because the header's claim is about inputs the fixture does not construct.

`top_alternatives`'s header records ten adversarial inputs *"each read"* — and read they were, **against POSIX
ERE**. The oracle for a `-run` pattern is not POSIX ERE; it is `testing`'s own splitter, which is not a regexp
parser at all (it tracks `[` / `(` depth and knows nothing of `[]…]`, POSIX classes, or a floor under an
unmatched `)`). The parser was validated against the specification its input language nominally follows,
rather than against the consumer that will actually read it — and pass 56's seven-pattern `go test` sweep,
which *did* use the right oracle, was aimed at the `/` question only.

### Reach / blast radius — my own census, not the instrument's

446 `.gate` files at `ac708e20` (441 at pass 56; +5 this round), **all 446 with a `.sh` sibling**.

- **Arm A:** 13 carry a `/`-tail (`bounded-read` 1, `verbs-substance` 9, `zeroize-staging` 3). I compiled
  every `/`-element of every top-level alternation branch of all 13 with `grep -E`: **13/13 well-formed, 0
  live instances.**
- **Arm B:** patterns with a leading, trailing or doubled `|`: **0/446.**

So nothing is mis-certified today — the same latency profile `24MUT-P14` was filed and built under (1
multi-alternative `.gate` in 440). Graded on structure and demoted by census, and that is recorded.

**The triggers are mundane and one is prescribed by the instrument.** Arm A: rename a subtest and mistype the
replacement, or leave a bracket half-edited — the `/`-tail is the one part of a `.gate` that nothing in this
repository has ever checked, on any route. Arm B: delete one name from an alternation and leave its separator
— and the fix's own diagnostic is what sends a reviewer to write alternations (*"NAME every gate it reddens in
an explicit alternation"*).

### Fix shape — property, not code

*The pre-pass must judge a `.gate` pattern the way `go test -run` parses it — every top-level alternation
branch, and every `/`-element within a branch — not a projection of it. A pattern the runner could not
execute must never reach a COVERED verdict.*

Both arms fall out of that one property: validating every element catches the malformed tail, and counting
alternatives before the shell discards them catches the empty one (`grep -Ec ""` already refuses it).

**This is separable from `24MUT-P14` arm B and is not blocked by arm B's hard question.** `G0.3p`'s header
defers arm B because *"the coverage route CANNOT KNOW whether a subtest exists without running the gate"* —
true, and it does not extend here: whether a pattern **compiles** is decidable without running anything, and
the census above shows the check is implementable and fires **zero** times on the tree as landed.

**Anti-vacuity arms:** (1) a `.gate` whose `/`-tail is not a compilable regexp must NOT read covered on
`--verify-coverage` — and the order-independent second spelling, with the malformation in a *trailing*
alternative, must reach the same verdict; (2) a `.gate` with an empty top-level alternative must be refused by
the pre-pass, not silently narrowed to its non-empty alternatives. **Controls that must stay green:** `G0.3m`
arms 1–3 and `G0.3p` arms 1–2 verbatim, all 13 `/`-tail carriers, and `g13c`'s alternation.

---

## 2. `24PLAN-P2` — OPERATOR LANE, A QUESTION, NOT A DEFECT

**Not a gateable finding and not routed to the reviewer.** §4b's output is a question for Dave with the chain
shown.

**Measured:** the last commit touching a non-`gates/` `.go` file is `111fcac7` (2026-07-30). **66 commits ago.**
Eight builder rounds (r16–r23) and five prover passes (53–57) have landed since, and every one of them is
`scripts/mutants.sh` or `gates/D0` — the exam about the exam.

**And `111fcac7` is the commit at which `24SEC-2` was filed.** `24SEC-2` is **HIGH** (`blobPath` derives an
uncontained path while `gates/STORE` ran green), it is `OPEN · REVIEWER lane`, and in the queue published in
`REVIEW-r22-accept.md` §8 it sits at position **16 of 19**, behind fifteen instrument rows. `24COST-P8`,
`24LV-P1` and `24APPEND-P1` are behind it.

**The chain, shown:** `24MUT-P15` (this pass) → exists because `24MUT-P14`'s fix → which exists because
`24MUT-P12`'s fix → which exists because `24MUT-P11`'s fix → which exists to make `verify_coverage`'s
`MISSING` figure honest → which is load-bearing because `docs/03` §3 makes it the definition of *done*. That
chain bottoms out in the **method**, not in `docs/00`. It is a legitimate chain — an exam whose figure lies is
worth fixing — but **every link after the first is loop-introduced**, and `docs/00` §1's completion set (L5.1–
L5.6, L0.5, Docling PDF) has not moved in 66 commits while a HIGH security row filed at the last product
commit has been queued behind fifteen rows about the exam.

**The question for Dave, framed as one:** is the ordering in `REVIEW-r22-accept.md` §8 intended — the
instrument must be trustworthy before its verdicts about the product mean anything — or has the loop started
solving the problem it can see? I cannot adjudicate this from a compressed context and I am not trying to.

**Self-check first, per §4b.** I re-read `docs/00-PRODUCT.md` from the file before writing any of the above.
My working summary of the intent and the file **agree** — air-gapped single-box NATSEC appliance, three verbs,
provenance never launders, seal fails closed, no terminal ever, `never-fired` visible in the product. No drift
in my own compression that I can detect this pass. Recording that, because §4b says the prover noticing its
own drift is worth more than anything else it produces, and "I looked and found none" is the honest form of
that when it is true.

**The full §4b unit-by-unit adjudication is NOT run**, for pass 51's reason (`24PLAN-P1`: measure a drift
hypothesis **per DAY**) — passes 53–57 all fall on 2026-07-31 and the delta has been instrument-only for all
five. **Owed on the next pass following a production-Go change.** What is new this pass, and why the row is
filed now rather than left as an observation for the fifth time: the streak has crossed from "the loop is
hardening its instrument" into "a HIGH product-security row has been queued behind the instrument since the
day it was filed", and that is a routing fact, not a drift hypothesis.

---

## 3. Tripwires (§3)

| Tripwire | This pass |
|---|---|
| Seal fails closed | **unreachable-by-prover** — SE/hdiutil. Last genuinely proven: `24SEAL-P5`/`24PROV-P4` acceptance (`REVIEW-24SEAL-P5-24PROV-P4-accept.md`). |
| Sandbox denies network by enforcement | **unreachable-by-prover** as a LIVE arm; the deterministic half runs in `just gates` (below). Last proven on hardware: L1.2 spike, `docs/00` change log 2026-07-23. |
| Provenance never launders | **unreachable-by-prover** — `G13e`/`G13b` are LIVE-parked; Ollama absent here. |
| Record is append-only | deterministic arms in `just gates` (below). `24APPEND-P1` still OPEN. |
| No unauthenticated file read on the loopback API | deterministic arms in `just gates` (below). **`24SEC-2` still OPEN, HIGH, and see §2.** |

**Executed:** `just gates` in the disposable clone at the committed HEAD — **52 ok / 1 FAIL**, the one FAIL
being `gates/antipattern`'s A03 ledger at **exactly 14** exported symbols with no production caller, which is
the committed-RED ledger and not a regression. `gates/D0` is **ok** (207.6s). That reproduces the builder's
r23 figure exactly. The standing gotcha applies and is not forgotten — **a `/tmp` clone is blind to ten
gates**; nothing in this pass's rows depends on that set.

**A tripwire unreachable for many passes is itself a finding, and three of five are.** That is not new and it
is already visible in `24TRIP-P11` (eight LIVE-parked tripwires, open since pass 31) and `24SCRATCH-P1`
(**SIXTEENTH** consecutive pass with its cross-uid step unexecuted — a missing capability, not a to-do). I add
no new row for it; I record that the count did not improve.

---

## 4. Cleared — what I could NOT break

Recorded so the next prover does not re-run these blind.

- **The control arm of my own harness.** `.gate` = `A/whole|B` with one mutant reddening both: coverage
  COVERED RC=0, `--apply-all` RED RC=0. `24MUT-P14` arm A is genuinely closed at the input it was filed for,
  and the fix is not a special case — I drove `B|A/whole`, `A/who|le|B`, `A/whole`, `A|B` and plain `A` against
  the real oracle and instrument together and all five agree exactly.
- **The `%%/*`-before-the-cut cases really are fail-safe**, as the header claims: `A(x/y)|B`, `A[B|C]`,
  `A\|B`, `A)|B`, `A[]|]B|C` all leave an unparseable head → `grep` exits 2 → the mutant names NO gate, and
  the pre-pass refuses each one. I could not find a single input where the malformation sits *before* the cut
  and the direction was unsafe.
- **Zero alternatives.** An empty `.gate`, a whitespace-only first line, and a CRLF first line are all refused
  by `alternatives_resolve_to_one` as the `G0.3n`/`H-r21-1` header says. `/`-leading alternatives (`A|/sub`)
  are refused too — `grep -Ec ""` counts every gate, which is `≠ 1` in any multi-gate unit, and in a one-gate
  unit the credit is correct anyway.
- **The `H-r21-2` citation sweep is prose-only, as claimed.** Every edit in `g03j`, `g03k`, `g03m`, `g09` and
  `g09-cite-a-finding-with-no-row.sh` lands inside a Go comment, a `t.Errorf` format string, a `map` value or a
  shell comment; none touches an anchor, a `perl -0pi` pattern or a `grep -cF` subject. The
  `gates/runsh-banner/CONTRACT.md` correction is accurate — `mutant_applies` does refuse a mutant against the
  unit's own gate dir, and the `grep -v '^gates/'` rule it replaces is genuinely gone.
- **The one un-swept `.gate`.** 446 `.gate` files, 445 swept per the builder's r23 census; the difference is
  `gates/antipattern/mutants/a04-fake-control-in-script.gate`, the single mutant of `24MUT-P13`'s already-filed
  orphan directory. Confirms that row's reach at **one** mutant (memory carried "five", which is the *gate*
  count, not the mutant count) and is not a new finding.

---

## 5. Probe classes run this pass

**NEW.** **Validate a parser against its CONSUMER's parser, not against the specification its input language
nominally follows** — `top_alternatives`'s ten adversarial inputs were read against POSIX ERE; `go test -run`
is split by `testing.splitRegexp`, which is not a regexp parser, and reading the consumer's source is what
found the residual · **ask what a PROJECTION discards, then put the defect there** — every check in this route
decides on `${a%%/*}`, so the question is not "is the head valid" but "what is *not* the head" · **find the
guard's own case and check the input can reach it** (`grep -Ec ""` would have refused the empty alternative;
`IFS`-newline word splitting deletes it three lines earlier) · **enumerate a defect family by DIFFERENTIAL
SWEEP against a compiled oracle binary** — 400+ generated patterns, auto-classified over-credit vs
under-credit, which separated the silent direction from the loud one instead of my guessing · **grade the
just-landed gate for NARROWNESS rather than vacuity** — `G0.3p` is sound and its fixture is well-formed on
both sides of the cut, which is a complete description of where the residue had to be · **check whether an
unrunnable-by-hand route is the ONLY observer** (livegate DEFER + head-only tier classification = no route in
the repository can see arm A for a livegate unit) · **route a queue-ordering fact, not a drift hypothesis**
(§2: the HIGH row was filed at the last product commit).

**REPEATED.** Disposable clone at a committed HEAD · rebuild the gate's own fixture by hand and **reproduce
its control arm green before trusting anything measured in it** · own census, never the instrument under audit
· `go test` itself as the oracle, executed · grade by MEASURING reach and record it when that demotes the row
· record what could not be broken · tripwires executed or explicitly marked unreachable with a last-proven
date · verify a "prose only" claim by reading every hunk.

**NOT RUN, named.** `--apply-live` / `gates/D0` on the box · the `apply_one` abort-mid-selection direction ·
**the `g13c` alternation on hardware — and §1 raises its stake for the third pass running: it is the tree's
one multi-alternative `.gate`, its unit is livegate, and §1 arm A shows a livegate unit has no observer for a
malformed tail** · `24SCRATCH-P1`'s cross-uid step (**SIXTEENTH** pass) · the LIVE sandbox arm, `G13e`, the
ephemeral seal twins, six of eight `24TRIP-P11` entries · **the tree-wide `just mutants` census — deliberately:
the builder ran it at this exact HEAD one commit ago and set-diffed it IDENTICAL, and my rows' reach evidence
is my own 446-file census, run here** · the pass-49/50/52 product rows and every other product-lane probe,
**deliberately, and §2 is the row that says so out loud rather than for the fifth time in a paragraph.**

---

## 6. Process

Two rows appended to `OPEN-FINDINGS.md` — one `OPEN · REVIEWER lane` (`24MUT-P15`), one `OPEN · OPERATOR lane`
framed as a question (`24PLAN-P2`). Routing only; closure is Dave's. No `gates/` file, no product file and no
existing row touched. `Status` not set on either.
