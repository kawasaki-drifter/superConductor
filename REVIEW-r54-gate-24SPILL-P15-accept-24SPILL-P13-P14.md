# REVIEW r54 — `24SPILL-P13`/`P14` ACCEPTED 19/19; `24SPILL-P15` GATED RED at `G-RH-h`; `H-b56-1` LANDED

*Parent `fbf097c2` (REPORT b56) + `bde11028` (prover pass 87). Unit `gates/remote-host`. No product code
touched: `git status` over `services/ cmd/ core/ api/ ingestion/ scripts/` is clean at every point below.*

---

## 1. PHASE, AND WHAT THIS PASS OWED

Two live items, and both were reviewer work:

- **ACCEPTANCE (§3).** b56 fixed `24SPILL-P13`/`P14` and `G-RH-f` went GREEN 4/4. `G-RH-f` was RED when it
  was authored at r53, so it has **no mutants**, and `H-r53-1` says the acceptance pass owes at least four.
- **`24SPILL-P15` (HIGH) — `OPEN · REVIEWER` (gate first; then BUILDER).** An `OPEN` row whose lane is
  REVIEWER is frontier work.

## 2. `H-b56-1` — THE BUILDER WAS RIGHT, AND I MEASURED IT BOTH WAYS BEFORE AND AFTER

`G-RH-f` arms 0–3 configured the fake embed host by exporting **`OLLAMA_HOST`** and nothing else. That knob
is the SUBJECT of `24SPILL-P14` (2). b56 built the tightest fix the row's own words read as — *nothing reads
`OLLAMA_HOST`* — ran the gate, and measured it RED at clause 0/a: the seam went to the box default, the
fixture was reached zero times, and the test `t.Fatalf`'d before a single arm ran.

⭐ **A GATE'S CONFIGURATION CHANNEL IS PART OF ITS PERIMETER, AND IT CAN BE THE DEFECT'S.** A gate that can
only be satisfied while the defect's knob still works has taken a side on the fix.

**LANDED** (`docs/03` §4 amendment, recorded reason — this section):

- arms 0–3 configure through `SC_OLLAMA_ENDPOINT`, exactly as `scripts/run.sh:149` configures the field
  (`rhPin`). **Arm 4 still names both knobs**, because arm 4's whole assertion is about what happens when
  they disagree. No assertion changed; only what the gate holds constant.
- `runIngest` now also strips the **proxy names** (`rhProxyVars`). Until r54 it did not carry them, so on a
  box with an ambient `http_proxy` every arm went to the proxy and clause 0/a reported the fixture reached
  zero times — `24SPILL-P15`'s row names this, and it is `H-b56-1`'s shape at a second channel. **A gate
  must hold constant every channel it does not vary**, and the one it does not vary is `G-RH-h`'s subject.

**RE-MEASURED, NOT REASONED.** I rebuilt b56's rejected shape (ii) — `applianceEndpoint()` reduced to
`SC_OLLAMA_ENDPOINT`-or-the-constant, nothing reads `OLLAMA_HOST`, tree builds — and ran the gate:

```
$ go test -tags gate -count=1 -run TestGRHf ./gates/remote-host/     ok  2.219s
```

**`G-RH-f` is now GREEN under the fix that reded it at b56.** `H-b56-1` is discharged and `H-b56-2`'s
"the fallback becomes deletable" is now true in the exam as well as in the argument. **The gate no longer
takes a side: (ii) and (iii) are both green, and which one ships is the builder's call.**

## 3. `G-RH-h` — THE NEW GATE (`24SPILL-P15`), RED AT HEAD ON ALL THREE ARMS

`gates/remote-host/g_rh_proxy_test.go`; `CONTRACT.md` §4e is the specification; §7 gains two declared
non-assertions and §8 the change-log rows.

**THE PROPERTY, MECHANISM-FREE:** with every value the appliance NAMES held constant and only a name the
appliance NEVER MENTIONS varied, the host that receives the appliance's outbound bytes is the host its own
resolution named — **at both shipped spawn sites**.

I reproduced the row at my own hand, through the product, and the matrix is printed pass or fail:

```
G-RH-h MATRIX — every appliance-named value held constant; only a name the appliance never mentions was varied
  the shipped route, ambient http_proxy                     HTTP 200, staged=true
      the appliance's PINNED host: 0 hit(s)   the host named only by an
      ambient proxy variable: 1 hit(s), 220 body byte(s), mission text present: true
  the shipped route, ambient HTTP_PROXY                     HTTP 200, staged=true
      the appliance's PINNED host: 0 hit(s)   ... 1 hit(s), 220 body byte(s), mission text present: true
  scripts/ingest.sh directly (run.sh's spawn site), ambient http_proxy   exit 0, staged=true
      the appliance's PINNED host: 0 hit(s)   ... 1 hit(s), 220 body byte(s), mission text present: true
```

**The mission text is in the POST BODY at a host the appliance never named, the pinned host receives
NOTHING, and the run reports SUCCESS.** This is worse than `24SPILL-P14`'s redirect arm on every axis: that
one converts POST to GET and drops the body; a proxy forwards the body verbatim. It is a **MOVE, not a
tee**, so no observer on the appliance's own side sees a missing request.

**Three things about how it is built, because each is where this gate could have been worthless:**

- **Clause 0/b is the whole gate.** Whether an ambient proxy variable diverts a **loopback** request is a
  property of the interpreter and the box, not of this repository — **Go's `useProxy` exempts loopback and
  Python's does not**. A reader who assumed otherwise would author a gate that is green everywhere and
  measures nothing. So a bare interpreter, no product code, is driven at each arm's own engine URL under
  that arm's own environment, and the PROXY must be the listener that hears it. It bit 1/1 on all three
  arms here. `G-RH-d` clause 0's law, pointed at the channel instead of at the fixture.
- **Clause 1 is keyed on EITHER listener, deliberately.** At HEAD the pinned host receives nothing and
  **that is the finding**; a clause 1 keyed on the pinned host would `t.Fatalf` over the defect and report
  it as the exam's own breakage. `G-RH-f` arm 4 makes the identical split.
- **Arm 3 is what makes the fix shape gateable.** Arms 1 and 2 go through the route whose handler composes
  the child's environment — so both are satisfied by adding proxy names to that site's strip list. That fix
  is a curated list of the values the client might read, which the row refuses by name; it is
  `24SPILL-P12`'s law pointed at an environment; and it is FALSE at `scripts/run.sh:139`, which composes
  nothing. Arm 3 drives `scripts/ingest.sh` directly. **This also closes `H-b56-8`'s ungated spawn site —
  for this property, and only for this property.**

**TWO SPELLINGS, AND THE SECOND IS NOT PADDING.** `http_proxy` and `HTTP_PROXY` were both measured live by
the prover and both are asserted. `ALL_PROXY`/`all_proxy` were measured NOT to divert and are **not**
asserted — the gate does not demand a fix against names nobody has shown to matter, but two spellings is
what makes *strip the one I know* fail.

⭐ **A COMPLETE CENSUS OF ORIGINS SAYS NOTHING ABOUT DESTINATIONS.** `G-RH-g` is correct, complete and green:
`embed.py` is a known, rostered, outbound-capable seam. Membership was the r51–r53 lesson three times over;
this is the axis at right angles to it. ⭐ **A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES**
— pass 85's C7 cleared this channel *correctly*, for the two Go clients, and nothing re-runs a prover's
CLEARED column.

## 4. THE MUTANT PASS — `G-RH-f` 4/4, THE UNIT 19/19

Four mutants, one per property, each a defect somebody could argue for in review:

| mutant | the defect | reds |
|---|---|---|
| `grh-f-render` | `_failure` renders `({detail})` instead of `{withheld(detail)}` — *"the error message is useless"*, and `H-b56-7` is the builder's own record of why someone will want this back | arms 1 **and** 2 |
| `grh-f-grammar` | `except Exception` narrows to an enumerated list at **both** levels; `BadStatusLine` escapes and the traceback's last line becomes the operator's 422 | arm 2 |
| `grh-f-opener` | `build_opener(_RefuseRedirect())` → `build_opener()`. The class, its docstring, its `except` arm all survive; it is not installed | arm 3 |
| `grh-f-precedence` | `applianceEndpoint()` consults `OLLAMA_HOST` **before** `SC_OLLAMA_ENDPOINT`. Nothing deleted, one resolution, still logged — and it resolves to the wrong one | arm 4 |

**`grh-f-grammar` IS TWO FILES, AND THAT IS THE MEASUREMENT IT REALLY MAKES.** I applied each half alone
and ran the gate:

```
embed.py's clause enumerated, ingest.py's left broad   ->  G-RH-f GREEN  (ok 2.235s)
both enumerated                                        ->  G-RH-f RED    (arm B, both canaries)
```

`24SPILL-P13` was fixed **in depth**, and the outer clause absorbs the inner one's loss into a withheld
message. **No single-file mutation of the grammar is observable by this gate**, so a one-file mutant would
have been a no-op reporting success — `docs/04` #3, the defect this project has shipped inside its own
mutants three times. Split into two, neither reds; recorded as one, with the measurement in its header.

**`grh-f-precedence` is only writable because of §2's amendment**, and that is worth stating: at r53 arms
0–3 configured the fixture through `OLLAMA_HOST` itself, so inverting the precedence would have left every
arm pointed correctly and reded nothing.

Verbatim, from a **committed** tree:

```
$ sh scripts/mutants.sh --apply-all gates/remote-host
  …
  grh-f-a-the-operator-needs-to-know-what-actually-happened.sh: RED  (gate TestGRHf_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-f-b-an-enumerated-grammar-at-both-levels.sh: RED  (gate TestGRHf_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-f-c-the-opener-keeps-its-default-handlers.sh: RED  (gate TestGRHf_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-f-d-the-more-specific-variable-wins.sh: RED  (gate TestGRHf_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies  gates/remote-host   all 19 recorded mutant(s) still apply
$ sh scripts/mutants.sh --verify-coverage gates/remote-host   all 19 apply; MISSING: TestGRHh_…
$ sh scripts/mutants.sh --exam-residue                        clean (rc 0)
$ go test -count=1 ./...                                      ok
```

**19/19 RED, none rotted.** `G-RH-h` is reported MISSING and that is correct: **a mutant cannot be written
against a RED gate** (`H-r38-4`). The pass after the fix owes them — `H-r54-2`.

## 5. THE BUILDER'S HOLES

| | |
|---|---|
| **`H-b56-1`** | **RESOLVED**, §2, measured both directions. The builder's highest-value item and it was right. |
| **`H-b56-2`** | **RESOLVED AS A BLOCKER**, not as a decision. The adoption fallback's deletability was conditional on `H-b56-1`; that condition is now met and measured. Which shape ships is the builder's. ⚠️ **`grh-f-precedence` must be RETIRED, not re-pointed, if `OLLAMA_HOST` is deleted** — its own precondition says so (`H-r54-3`). |
| **`H-b56-3`** | **DEFERRED, with its home named.** A vector of the wrong dimension committed as the retrieval index is a corpus-integrity property (`docs/02` L2.4 (d)), not a remote-host one: this unit asserts where the bytes go and what an error says, and `G-RH-f`'s own control host returns a 3-vector *deliberately*. Gating it here would red clause 0/a. It belongs to an ingest/knowledge unit and it is real. **Not gated by me, and I am not calling that done.** |
| **`H-b56-4`** | **DEFERRED, and sharpened.** `SCD_EMBED_MODEL` cannot move the destination, so it is outside `24SPILL-P14`/`P15` and outside this unit. But `G-RH-h` arm 3 shows why the builder's instinct was right to note where a pin would go: **the spawn site is not the only way the seam is reached**, so a pin composed there is not a pin. Same for a model pin. |
| **`H-b56-5`** | **PARTIALLY ANSWERED — `grh-f-render` IS THIS HOLE MADE MECHANICAL.** The builder wrote that the discrimination is carried by the CALL SITE and that *"nothing stops a future line in `embed.py` from formatting the exception directly"*. That line is now a recorded, certified mutant, so a regression to it is RED. **What still stands is the product half**: there is no Python `core/opaque`, the discrimination is not carried by a TYPE, and a NEW disclosing line in a path `G-RH-f` does not drive is still invisible. Gate ≠ mechanism. |
| **`H-b56-6`** | **HONOURED, AND NOT RELAXED.** Nothing was loosened; clause 0/a's `ctrlHits == 0 \|\| !ctrlMission` is untouched and `G-RH-h`'s clause 0/a carries the same second check for the same reason. The amendment in §2 makes it *stronger*: with arms 0–3 on `SC_OLLAMA_ENDPOINT`, a fix that ignored the appliance's own pin would send the seam to the box default and the second check is what would catch it. |
| **`H-b56-7`** | **DEFERRED TO THE OPERATOR, deliberately.** *"That detail is now written nowhere a developer can read it"* is a consequence of `24SPILL-P1`'s resolution, which routed the disclosure choice to Dave. A gate demanding a diagnostic channel would foreclose that decision by cheapest-green. Recorded, not acted on. |
| **`H-b56-8`** | **PARTIALLY RESOLVED, precisely.** `G-RH-h` arm 3 DRIVES `scripts/ingest.sh` — the `scripts/run.sh:139` spawn site — **for the proxy property only**. `24SPILL-P13`/`P14`'s properties are still not driven there, and the two spawn sites are still pinned by different mechanisms with only one of them gated. See `H-r54-1`. |

## 6. WHAT THE BUILDER WAS RIGHT ABOUT

**Three things, and the channel is load-bearing.**

1. **`H-b56-1`.** Right, and right in the way that costs something to say: it found the defect in the
   *reviewer's* gate, measured it rather than asserting it, built the remediation, and then **did not land
   it** because `gates/` is not its file. That is the discipline working in the direction it is hardest.
2. **§4's refusal to write a curated environment allow-list for the child.** *"A mechanism that fails
   CLOSED in the worst way on every name its author did not think of."* `G-RH-h` arm 3 is the mechanical
   proof of the same instinct in the other direction: a curated **strip** list is fail-OPEN on every name
   its author did not think of, **and it does not even run at the other spawn site.**
3. **§5's diagnosis that the contract's property row is PRECEDENCE while the row's fix shape is PINNING.**
   Correct. I did **not** widen the contract row, and the reason is `H-r54-1` below — I measured that the
   wider property is not observable through this gate's fixture. That is a limit I am recording, not an
   argument that the builder was wrong.

## 7. MY OWN ERRORS, NAMED

1. **`grh-f-grammar`'s over-application guard counted its own diff wrong** — it demanded 3 removed lines
   where the `urllib.error` import is a pure INSERT that removes none. The mutant **failed to apply** on its
   first run and the runner said so loudly. Fixed and re-certified. It failed in the safe direction, which
   is the only reason it cost minutes rather than a round.
2. **I ran a measurement over a tree that did not compile and nearly read the result as a measurement.**
   Cutting `provision_ingest.go`'s environment composition left `"strings"` imported and unused; my command
   piped `go build` through `head`, so `&& echo BUILD_OK` printed **BUILD_OK over a failed build**, and
   `go test` then reported `--- FAIL … (0.16s)`. **A compile-failure red is indistinguishable from a mutant
   kill if you only read the verdict** — the 0.16s was the only tell. I redid it properly with an
   `if out=$(go build ./...)` guard and got the opposite answer (GREEN), which is the answer §H-r54-1 is
   built on. Had I not redone it I would have shipped a false claim in this file. **This belongs in the
   operational gotchas: it is a ninth route to a verdict that never ran, and it points the other way from
   the eight already recorded — a false RED, not a false green.**

## HOLES

**`H-r54-1` — `G-RH-f` ARM 4 MEASURES THE SEAM'S HALF OF THE PIN AND NOT THE SPAWN SITE'S, AND I MEASURED
THAT RATHER THAN ASSUMING IT.** I deleted `cmd/scd/provision_ingest.go`'s **entire** child-environment
composition — b56's item 7, the half that hands the seam `SC_OLLAMA_ENDPOINT` and strips the alias — built
it, and ran the gate:

```
$ go test -tags gate -count=1 -run TestGRHf ./gates/remote-host/     ok  (PASS, 2.03s)
    environment arm: the PINNED host received 1 request(s); the drift host received 0
```

**GREEN.** The two mechanisms are belt-and-braces and arm 4 cannot see either one alone: it always exports
`SC_OLLAMA_ENDPOINT` into the daemon's environment, which the child inherits whether or not the handler
composes anything. The contract states this as a FREEDOM (*"THE GATE DOES NOT SAY WHERE THE PIN IS
APPLIED… Both green"*); **measured, it is a COVERAGE BOUND.** The distinguishing case is the **unpinned
box** — no `SC_OLLAMA_ENDPOINT`, ambient `OLLAMA_HOST`, which is `scd` under launchd rather than under
`scripts/run.sh`: at HEAD both halves follow the alias; with the composition removed the Go half follows
the alias and the seam falls to its own default, **the two halves disagree again, and `24SPILL-P14` (2) is
alive with nothing noticing.** That is the builder's §5, confirmed.

**WHY I DID NOT GATE IT, SAID PLAINLY.** The property is an **EQUALITY BETWEEN TWO HALVES' DESTINATIONS**,
and observing the Go half's destination requires the Go half to make an engine call — which
`/v1/provision/ingest` does not. Every absolute formulation I tried is the `H-b56-1` trap again: *"host A
must receive it"* locks in `OLLAMA_HOST` adoption and reds under the tightest fix; *"host A must receive
nothing"* reds under the shipped one. **The gate shape needed is one daemon, one configuration, and an
observation of BOTH halves' destinations in the same run** — a fixture kind this unit does not have, and a
bigger lift than this pass could land honestly. **This subsumes `H-b56-8` for `24SPILL-P14`.** Reviewer- or
prover-shaped; I could not close it and I am not pretending otherwise.

**`H-r54-2` — `G-RH-h` HAS NO MUTANTS AND CANNOT HAVE ANY WHILE IT IS RED.** `--verify-coverage` reports it
MISSING, correctly. The acceptance pass owes **at least three**, and one of them must be **a strip-list at
`provision_ingest.go`** — the cheapest green on this finding — because that is the only thing that proves
arm 3 is load-bearing rather than decorative. A second must be the switched-off direction (refuse to run
when a proxy variable is present), which clause 2 exists to refuse.

**`H-r54-3` — `grh-f-precedence` IS RETIRED, NOT RE-POINTED, IF `OLLAMA_HOST` IS DELETED.** Its precondition
says so in its own words. ⭐ **IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION** — and here the
correct repair is removal with a reason, because there would be no precedence left to invert. Named so the
rot census does not "fix" it by re-pointing a grep.

**`H-r54-4` — THE TWO GO CLIENTS UNDER AN AMBIENT PROXY ARE DECLARED, NOT COVERED** (`CONTRACT.md` §7, with
the measured reason). Go's `httpproxy` exempts loopback, so at the endpoint this appliance is configured
with by default the property holds *by the standard library* and an arm asserting it would be **green by
construction**. The row's LATENT EXTENSION is real: point `SC_OLLAMA_ENDPOINT` off-loopback — a
configuration `endpoint.go:11` supports — and **all three clients proxy, Go included**. Gating it needs a
non-loopback listener, which depends on the machine's routing and is exactly the un-hermeticity §5 refuses
for `away`. **A fix at the CLIENT in all three languages discharges this; a fix that satisfies `G-RH-h`'s
three arms does not.**

**`H-r54-5` — THE DARWIN SYSTEM-CONFIGURED PROXY IS ASSERTED BY NOTHING, AND NO `cmd.Env` CAN REACH IT.**
`getproxies()` falls back to `getproxies_macosx_sysconf()`, and the prover measured
`proxy_bypass_macosx_sysconf('127.0.0.1') -> False` against this box's real exceptions list — **loopback is
not in macOS's default bypass list.** That arm was reasoned from measured components and never run end to
end, because configuring a system proxy is a persistent change to the operator's box and this exam does not
make those. `G-RH-h` therefore covers the ENVIRONMENT channel only. **It is the sharpest argument for
fixing at the client**: a client-level fix covers both channels; a spawn-site fix covers neither this one
nor arm 3.

**`H-r54-6` — `G-RH-h`'s CONTROL ARM WOULD GO INCONCLUSIVE ON A BOX THAT ALREADY HAS A SYSTEM PROXY.**
`runIngest` strips the environment names; nothing can strip a system configuration. On such a box clause
0/a reports the fixture reached 0 times and the gate `t.Fatalf`s. **That is the correct fail-closed
behaviour and it is not a green** — recorded so nobody "fixes" it by relaxing clause 0/a, which is exactly
what `H-b56-6` warns against one gate over.

**`H-r54-7` — THE BUILDER IS UP, AND THE ROW IS `24SPILL-P15`.** `gates/remote-host` is **RED at
`G-RH-h`** and green everywhere else in the unit. The fix shape is the row's: *the destination is the
SOCKET, for every outbound client, in every language, removed at the CLIENT by construction and never by
curating the values it might read.*
