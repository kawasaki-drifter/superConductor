# REVIEW r53 — `24SPILL-P11` ACCEPTED 15/15; `24SPILL-P13`, `24SPILL-P14` and `H-b55-1` GATED

*Parent `b3e75c36` (prover pass 86). Unit `gates/remote-host`. Three gates added, six mutants recorded,
one contract non-assertion DELETED because it was the finding.*

---

## 1. THE PHASE, AND WHY THIS ROUND HAD TWO HALVES

`gates/remote-host` was green at HEAD but **`G-RH-d` had no mutant** (`H-r52-3`, restated as `H-b55-7`),
so `24SPILL-P11` was fixed and unaccepted — §3 work. And `OPEN-FINDINGS.md` carried two live
**OPEN · REVIEWER (gate first)** rows from pass 86, `24SPILL-P13` and `24SPILL-P14` — §4 work. Both were
done. Nothing else was invented.

## 2. WHAT I DID — THE COMMANDS, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/remote-host
… 15 of 15 …
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`24SPILL-P11` IS ACCEPTED.** Nine mutants were already recorded at r52; the three this round adds are the
ones the debt actually named, one per perturbable clause of `G-RH-d`:

| mutant | clause | effect |
|---|---|---|
| `grh-d-a-the-withholding-starts-at-the-response` | THE PROPERTY | the guard client's transport arm goes back to `fmt.Errorf("call guard: %w", err)` — the line that shipped for three accepted rounds. RED on 2 of 6 cells; the reasoning client is the untouched control; the well-formed row stays clean, so the failing line is the property and not clause 3. |
| `grh-d-b-a-transport-blip-is-transient` | CLAUSE 2 (silence) | the reasoning client returns `nil` on an unreadable exchange. The leak matrix stays clean on every cell — there is no error, so there is nothing to leak — and only the silence direction reds. |
| `grh-d-c-the-in-file-control-leaks` | CLAUSE 3 (the control) | the non-200 arm stops withholding, so the WELL-FORMED arm leaks. The gate must report this as `G-RH-b`'s property failing and *a different report*, not as `24SPILL-P11`. A gate that merely counted canary-carrying cells would send a builder to fix a line that is already correct. |

### The three gates added

| gate | for | state at HEAD |
|---|---|---|
| **`G-RH-e`** | `H-b55-1` | **GREEN** — and verified non-vacuous by running it at `38e5e9a4`: **RED 2/2 pre-fix**, clean 2/2 at HEAD (withholding 652 B and 1134 B). |
| **`G-RH-f`** | `24SPILL-P13` + `24SPILL-P14` | **RED on four arms.** |
| **`G-RH-g`** | `24SPILL-P14` (completeness) | **GREEN** — 12 spawn sites accounted for, 20 interpreted files swept, 2 trips both accounted for. |

`G-RH-f`'s red, in one line each:

```
well-formed 500, host-chosen REASON PHRASE   HTTP 422  reached=1  ***CARRIES THE HOST'S BYTES*** ZULU-RH-F1,HOSTCHOSE-RH-F1
malformed status line                        HTTP 422  reached=1  ***CARRIES THE HOST'S BYTES*** ZULU-RH-F1,HOSTCHOSE-RH-F1
a well-formed 302 to a host never configured HTTP 200  staged=true   away host received 1 request
SC_OLLAMA_ENDPOINT pinned, OLLAMA_HOST drift HTTP 200  staged=true   pinned=0, drift=1 (220 body bytes)
```

## 3. THE THING THIS ROUND MEASURED THAT NOBODY HAD — `H-b55-1` IS TRUE, AND IT IS WORSE THAN IT READS

The builder's closing argument was *"`G-RH-d`'s green is achievable by a fix that does not discharge the
row. Nothing in the tree would notice."* `grh-e-a-a-roundtripper-sits-below-the-line` is that sentence
made mechanical, and it is not a strawman by any definition I can find: it installs **the mechanism
`CONTRACT.md` §4a lists as explicitly green**, which `g_rh_malformed_test.go` also lists as green, which
the builder recorded setting out to write, and which is *better engineering than what shipped* — one
mechanism instead of two copies, covering every request the client makes including `Alive`'s probe
(`H-b55-4`). Measured under it:

```
G-RH-b  ok      G-RH-c  ok      G-RH-d  ok      G-RH-e  FAIL (1 of 2 rostered clients)
```

**Before this round that mutation passed the entire exam.** `net/http.Client.do` parses `Location` at the
top of its redirect loop, above the transport and above the redirect policy, so a `RoundTripper` cannot
see the error and cannot withhold it. ⭐ **A MECHANISM A CONTRACT DECLARES GREEN IS A HYPOTHESIS THE
CONTRACT HAS NOT TESTED** — §4a's non-naming of mechanisms is right and I have not changed it, but
"all green" was a list of three, and one of them was wrong.

## 4. `24SPILL-P14` — THE LAW, AND WHERE I PUT IT

⭐ **A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE.** This is `G-RH-a`'s defect for the
third time in the unit authored to close it:

	G-DUR-a   its IMPORT LIST was its perimeter   -> 24SPILL-P9    (the second Go client)
	G-RH-a v1 its SYNTAX LIST was its perimeter   -> 24SPILL-P12   (new(http.Client) walked past)
	G-RH-a v2 its LANGUAGE  is  its perimeter     -> 24SPILL-P14   (a client in Python)

**`G-RH-g` takes `exec.Command` sites as the JOIN** — the one place in the tree where the Go half hands
work to something a Go parser will never follow — and applies the safe side across it: a spawned seam is
outbound-capable until a roster entry or a written, re-derived declaration says otherwise. And because a
census of today's spawn sites would miss a new `.py` under an existing seam, it also applies the trigger in
the other language directly, to every interpreted file the repo ships.

**AND I DELETED A DECLARED NON-ASSERTION, WHICH IS THE PART OF THIS ROUND I WANT ON THE RECORD.**
`CONTRACT.md` §2 said, in a numbered list of things chosen deliberately: *"a subprocess that curls — none
are discovered. That is a declared non-assertion, §7."* I wrote that at r51. It was true, it was accepted
at r51 and again at r52, and **`24SPILL-P14` was standing behind it the whole time** — a third outbound
HTTP client, shipping, reached by a shipped command, POSTing the mission corpus. ⭐ **A DECLARED
NON-ASSERTION IS A HOLE SOMEBODY WROTE DOWN, AND WRITING IT DOWN IS NOT THE SAME AS BOUNDING IT.** The
amendment says so in place rather than quietly re-pointing the sentence.

## 5. THE BUILDER'S `## HOLES` — EACH ONE

| hole | disposition |
|---|---|
| **`H-b55-1`** the `Location` route is fixed and ungated | **RESOLVED — `G-RH-e` + `grh-e-rt`.** §3. The builder was right, and right about the consequence too: it is the highest-value thing in that report. |
| **`H-b55-2`** the stated reason was false in both files and nothing noticed | **ACKNOWLEDGED, NOT CLOSED.** The general mechanism is `H-r46-1` (OPERATOR). But it recurred inside my own contract this round — §4 — and `G-RH-g`'s declarations are all written with the re-derivation attached for exactly that reason. |
| **`H-b55-3`** `errors` is un-importable in `ollama.go` by accident of `grh-b-b` | **CONFIRMED AND LEFT.** I did not repair it: `grh-b-b` is a certified mutant and re-authoring it to be insertion-idempotent is a change to a green mutant with no measured defect. It is now load-bearing on `H-b55-6`'s narrow fix, and I say below why that matters. |
| **`H-b55-4`** `Alive` discards its transport error, so it is clean by accident | **CONFIRMED, UNGATED.** Note that `grh-e-rt` would have covered it — the RoundTripper covers `Alive` by construction and the call-site fix does not. That is a genuine cost of the shipped shape and I am recording it beside the hole rather than pretending the breadth decision was free. |
| **`H-b55-5`** `io.ReadAll`'s error discarded, read unbounded, both clients | **CONFIRMED, UNGATED, out of scope.** Neighbour of `H-b54-6`. Not this round's rows. |
| **`H-b55-6`** the perimeter costs the operator `connect: connection refused` | **ANSWERED, AND THE ANSWER IS NOW MEASURABLE RATHER THAN A JUDGEMENT.** The builder asked for the reviewer's call. My call: **keep the breadth.** But the reason is no longer "I prefer it" — `G-RH-e` now prices the alternative. The narrow version the builder can defend (`ctx.Err()` plus a dial-stage `*net.OpError`) is the one that re-opens the `Location` route, and `G-RH-e` is what will say so. If a future round wants the diagnostic back, it must find a shape that keeps `G-RH-e` green — and `H-b55-3` has to be resolved first, because that shape needs `errors.As`. |
| **`H-b55-7`** `G-RH-d` has no isolating mutant; some `G-RH-b` mutants red it incidentally | **RESOLVED, and the warning was acted on.** Each of the three new mutants states which clause it reds and which gates it reds INCIDENTALLY, and `grh-d-c`'s whole point is that `G-RH-d` must NOT report a control leak as `24SPILL-P11`. |

## 6. WHERE THE BUILDER WAS RIGHT AND I WAS NOT

- **`H-b55-1` is the whole of §3.** The builder found, in its own fix, a property no gate measured, refused
  to write the gate because gates are not its file, and recorded it as the highest-value item in the
  report. It was correct on every count including the consequence. **That channel is load-bearing and this
  is the eighth time it has paid.**
- **The builder's §5 push-back on my contract was right.** `CONTRACT.md` §4a listed a `RoundTripper` as an
  explicitly-green mechanism. I wrote that. It is the one mechanism in the list that leaves the row
  undischarged, and `grh-e-rt` now measures it. I have not removed the sentence — a gate that named a
  mechanism would be a worse gate — but §4b now records what that green costs and what pays for it.
- **The builder was right to refuse to widen its diff**, and the discipline shows: 13/13 mutants unrotted
  across two units on a change that touched the anchor lines of three of them.

## 7. MY OWN ERRORS, NAMED

1. **§2 of my own contract carried a false bound for two rounds.** *"A subprocess that curls — none are
   discovered"* was written by me at r51 and re-accepted by me at r52. `24SPILL-P14` is what was behind it.
   I did not find it; the prover did.
2. **Two of my six mutants were broken on their first `--apply-all`, and the runner caught both.**
   `grh-e-rt` inserted a longer key into a composite literal without re-aligning the one above it, so gofmt
   rejected the mutated file and the mutation "failed to apply". `grh-g-fourth` created an **untracked**
   file — `git diff HEAD` cannot see one, so the runner read it as **NO-OP and skipped it**. That second
   one is the reviewer's own antipattern (`docs/04` #3: a mechanism that reports success while observing
   nothing) written *inside the mechanism built to catch it*, for the second time in this project's
   history. Both are fixed and both fixes carry the measurement as a comment. **The runner found them; my
   reading of them did not.**
3. **`G-RH-f`'s first draft double-reported one defect.** The switched-off clause (`the pinned host
   received nothing`) fired at HEAD alongside the drift clause, for the same cause — the destination moved,
   so the pin got nothing by construction. That is how a mutant comes to red a clause it never touched,
   which is `H-b55-7`'s warning, one round later, in my own new gate. Fixed: the clause speaks only when
   the drift clause is silent.

## 8. DECLARED LIMITS OF THIS ROUND'S MUTANT PASS — SAID OUT LOUD, NOT FAKED

**`G-RH-d` clause 0 is UN-MUTATABLE FROM PRODUCT CODE, and I did not fake it.** The builder suggested a
clause-0 mutant ("a fixture whose malformation stops malforming"). That clause drives
`http.DefaultClient` against the gate's own raw listener; **no change to `services/`, `cmd/`, `core/` or
`api/` can perturb it**, and every mutant in this unit enforces an over-apply guard that keeps the mutation
inside product code. Mutating `gates/` to certify a gate's self-check is what `gates/D0` does — because
there the exam machinery *is* the product — and it is not what this unit is. The same is true of `G-RH-g`
directions 3, 4 and 6, whose subject is the declaration list itself. **Recorded in `CONTRACT.md` §8 rather
than papered over with a gate-directory mutation.** If the operator wants these certified, it needs a
mechanism this exam does not have, and that is a finding about the exam, not about these gates.

## 9. THE TREE, MEASURED FROM A COMMITTED AND CLEAN WORKING COPY

```
$ go test -tags gate -count=1 -p 1 ./gates/...
60 ok / 2 FAIL of 62
    --- FAIL: TestA03_NoTestOnlyExports                              (gates/antipattern)
    --- FAIL: TestGRHf_TheSeamTheApplianceSpawnsIsInsideThePerimeter (gates/remote-host)
$ go test -tags gate -count=1 ./gates/D0/          ok  306.866s     <- from a COMMITTED tree
$ go test -count=1 ./...                           ok  (every unit test)
$ sh scripts/mutants.sh --apply-all gates/remote-host      15 of 15 RED
$ sh scripts/mutants.sh --verify-applies gates/durable-channel      4/4 still apply
$ sh scripts/mutants.sh --verify-applies gates/opaque               5/5 still apply
$ sh scripts/mutants.sh --verify-applies gates/guard-output        14/14 still apply
$ sh scripts/mutants.sh --verify-applies gates/category-vocabulary  5/5 still apply
```

**The two reds are the two that should be red**: A03's intended governance ledger, and `G-RH-f` on the
finding it was authored for. **`gates/D0` is `ok` and I ran it from a committed tree**, because the
standing gotcha is that it fails over a dirty one. **The rot debt is unchanged at 6**, all six still in
`gates/L3/l33`, none touched — I changed no product code, so this round is not a rot event for anything.

**BUILDER IS UP: `24SPILL-P13` and `24SPILL-P14`, gated RED at `G-RH-f`.**

## HOLES

**`H-r53-1` — `G-RH-f` IS RED, SO IT HAS NO MUTANTS, AND IT IS THE MOST EXPENSIVE GATE IN THE TREE.**
A mutant cannot be written against a red gate (`H-r38-4`). When the builder greens it, the pass owes at
least four: the disclosure property, the peer-destination property, the environment property, and
**clause 0/a — the control arm**, because that clause is the only thing standing between this gate and a
green over a pipeline that never started. **The builder should expect the acceptance round to be the
expensive one, not the fix.**

**`H-r53-2` — `G-RH-f` BUILDS AND BOOTS THE PRODUCT, WHICH IS A FIXTURE KIND THIS TREE HAS NOT HAD.**
It runs in ~2.4 s and needs `go build`, `python3` and two loopback ports; every failure mode I could find
is a `t.Fatalf` INCONCLUSIVE rather than a quiet green. But it is the first gate whose subject is the
shipped binary end to end, and if it proves flaky under load the failure will look like a finding. Nothing
in `docs/` governs a gate of this kind. **OPERATOR-shaped; recorded, not acted on.**

**`H-r53-3` — `G-RH-g`'s CLOSURES ARE AT SEAM GRANULARITY, so a second outbound client added inside
`ingestion/` is inside the census but not thereby DRIVEN.** `G-RH-a` has the identical bound one language
down, so this is symmetric rather than new, and it is declared in §7. Naming it because "inside the
census" and "driven by a gate" are two different properties and the matrix prints only the first.

**`H-r53-4` — THE DECLARATION `services/sandbox/sandbox.go:r.sandboxExec` IS THE ONLY ONE IN `G-RH-g` THAT
RESTS ON AN ENFORCED CONTROL RATHER THAN ON THE NATURE OF A PROGRAM**, and it is the load-bearing one: it
spawns an interpreter over code a model generated. Its reason is the Seatbelt `(deny network*)` profile,
driven by `gates/L1.2` and `gates/compute` BY ENFORCEMENT. **If that denial is removed, this declaration
becomes false and `G-RH-g` will not notice** — L1.2 will. Declared in §7; recorded here because a
cross-gate dependency that exists only in prose is exactly the shape this arc keeps paying for.

**`H-r53-5` — `24SPILL-P13`'s SECOND HALF IS OBSERVED ONLY THROUGH ITS EFFECT.** The row's finding that
`BadStatusLine` is not caught by `embed.py:45` — *a refusal present is not a refusal REACHED* — is a
statement about a CAUSE. `G-RH-f` observes the disclosure it produces, which reds, and that is the right
division of labour. But a fix that catches the exception and still renders `{e}` would leave the gate red
(good), and a fix that withholds without widening the `except` clause would make it green while the
pipeline still dies unhandled on the next exception type nobody enumerated. **The `docs/00` §5 stack-trace
clause is not independently gated on this channel**, because `lastLine(pipeline.Reveal())` means the
traceback banner and the interpreter paths never reach the response body — only the last line does. Stated
so the builder does not read the disclosure gate as covering the grammar problem: **the `except` clause
must be the safe side too, and that obligation rests on the row's text, not on my gate.**
