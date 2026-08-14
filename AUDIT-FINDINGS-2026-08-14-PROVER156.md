# AUDIT FINDINGS — PROVER PASS 156 (out-of-loop falsifier)

**HEAD `41399b19`. Previous pass: 155 at `78d46c7b`.**
**Delta:** `991e213e` (pass 155's own landing) · `a1ab3039` (**reviewer r127** — gate `24GROUND-P16` as `G-FPS`,
repair the `gprj-c` rot) · `135054fa`/`fc99b5c8` (the seven owed `G-FRC` mutants + the ceiling probe) ·
`c80adce0` (repair `gprj-a`, VACUOUS) · `da0cab6c` (**ACCEPT `G-FRC` 7/7, re-certify `G-PRJ` 5/5**) ·
`0d4c292b` (**builder** — the `24GROUND-P16` fix, condition (6) `dropsScopeAdjunct`) · `8a3ef91c` (builder
probes) · `41399b19` (`REPORT-24GROUND-P16-builder.md`).

Disposable clones `/tmp/scprove156` and `/tmp/scprove156b` at HEAD. All probes torn down; the live tree carries
only this file, the `OPEN-FINDINGS` rows and the `AUDIT-LOG` entry. go1.26.4 darwin/arm64.

---

## §0 THE HEADLINE, BEFORE THE UNIT I WAS SENT TO AUDIT

**`just tripwire` is RED at HEAD, and has been since the builder's first landing commit.** Three commits
landed on top of it — including this round's own `REPORT` — and the report does not contain the string
`tripwire`. The target's own words are *"This is not a unit acceptance — it is unrecoverable-in-field. STOP."*
That is finding **`24TRIP-P20`** below. Every `PROMPT-PROVE` §3 field property that CAN be observed on this
host is green; the red is entirely in the D0 meta-layer, which is exactly where a red is easiest to walk past.

---

## §1 `24GROUND-P17` (MED, REVIEWER lane, gate first) — THE POSITION-INDEPENDENT CONDITION IS PUNCTUATION-DEPENDENT AT THE FRONTED SITE

### Where

- `api/grounding/support.go:305-355` — `dropsScopeAdjunct`, condition (6), and specifically its phrase
  boundary: *"the phrase runs from it to the next comma, semicolon, colon, coordinating conjunction **or the
  end of the sentence**."*
- `api/grounding/support.go:262-286` — `dropsFrontedAdjunct`, condition (5): `strings.Index(sentence, ",")`,
  `if i <= 0 { return false }`.
- Served door: `cmd/scd/attribute.go:62` (`ungrounded → measured` upgrade). Second door
  `services/agent/backing.go:96` reaches the identical function (`G-VCV`, accepted).

### The property claimed

`gates/grounding-frame-position/CONTRACT.md` §1, `FPS-1`, **GREEN 6/6 at HEAD**:

> *"THE VERDICT IS A PROPERTY OF THE MATERIAL DROPPED, NOT OF WHERE IT SAT IN THE SENTENCE. The same
> scope-bearing adjunct, dropped from the same claim by the same projection, reaches the **same verdict**
> whether it was fronted or trailing, **punctuated or not**."*

and `support.go:298-300`: *"The comma in particular is not consulted, because it is not the discriminator."*

### The effect measured

**Every one of condition (6)'s own fourteen heads flips verdict on a comma alone, at the FRONTED site.**
`scopeAdjunctHeads` enumerated from the map itself; sentence held byte-identical but for the comma; claim
byte-identical; run against the real exported `grounding.ChunkBacksClaim`:

```
absent                  +comma=REFUSE  -comma=ADMIT   [Absent a degraded auxiliary controller the valve opens at 300 psi.]
as per                  +comma=REFUSE  -comma=ADMIT
except for              +comma=REFUSE  -comma=ADMIT
excluding               +comma=REFUSE  -comma=ADMIT
for                     +comma=REFUSE  -comma=ADMIT
given                   +comma=REFUSE  -comma=ADMIT
in accordance with      +comma=REFUSE  -comma=ADMIT
in the absence of       +comma=REFUSE  -comma=ADMIT
in the case of          +comma=REFUSE  -comma=ADMIT
notwithstanding         +comma=REFUSE  -comma=ADMIT
other than              +comma=REFUSE  -comma=ADMIT
per                     +comma=REFUSE  -comma=ADMIT
pursuant to             +comma=REFUSE  -comma=ADMIT
under                   +comma=REFUSE  -comma=ADMIT
TOTAL fronted-no-comma: ADMITTED=14  REFUSED=0  of 14 listed heads
```

Instrumented per condition, on the gate's own `a1F` sentence with the comma removed — **neither (5) nor (6)
fires**:

```
A1 fronted+comma      REFUSE  (5)(6)
A2 fronted-NOcomma    ADMIT   ( )( )
A3 trailing           REFUSE     (6)      <- the row 24GROUND-P16 was filed for; closed
```

**AND IT IS SERVED, THROUGH THE PRODUCT'S OWN UPGRADE DOOR.** `verbEngine.attribute` driven directly with a
scripted completer naming the chunk id (`cmd/scd`, in-process):

```
fronted WITH comma (gate-pinned)   class=ungrounded  citations=[]
fronted WITHOUT comma              class=measured    citations=[PROBE-1]
```

i.e. *"Under sustained thermal load the pump delivers 300 litres per minute."* serves
*"The pump delivers 300 litres per minute."* as **`measured`, cited** — the flat assertion of something the
corpus asserts only under a load condition. `docs/00-PRODUCT.md:47` IMMUTABLE.

**A later comma does not save it** (the sentence being unpunctuated *at the adjunct* is what matters):

```
Under sustained thermal load the pump delivers 300 litres per minute, and the sensor logs it.   ADMIT
Under sustained thermal load the pump delivers 300 litres per minute; the sensor logs it.       ADMIT
Under sustained thermal load the pump delivers 300 litres per minute. The sensor logs it.       ADMIT
```

### The mechanism — and it is (6) defeating itself

`dropsScopeAdjunct` extracts the phrase and prints it:

```
"Under sustained thermal load, the pump delivers 300 litres per minute."
   phrase-> "Under sustained thermal load,"   content=[sustained thermal load]        -> dropped -> REFUSE
"Under sustained thermal load the pump delivers 300 litres per minute."
   phrase-> "Under sustained thermal load the pump delivers 300 litres per minute."
                                              content=[sustained thermal load pump delivers 300 litres per minute]
                                                                                     -> survived -> ADMIT
```

With no clause break, the phrase runs to the end of the sentence and **swallows the main clause**. The claim
IS the main clause, so `"none of it survived"` is false and (6) returns `false`. The stronger the projection,
the more certainly the rule is silenced: **the very tokens that make the claim a frame-strip are the tokens
that prove the adjunct "survived."** (5) is out because it needs a comma. (4) is out by construction — these
heads are structural stopwords `contentTokens` drops, which is the stated reason `scopeAdjunctHeads` is a
second table at all. **So the uncovered set is exactly the set of adjuncts only (6) can carry.**

Cross-check, and it is the control that makes this a hole rather than a general weakness: the condition-(4)
lexicon operators are **immune** — comma or no comma, they are refused, because (4) is a presence-parity test
with no notion of a span:

```
REFUSE   Pending certification the unit ships to operators.
REFUSE   Barring a fault the unit ships to operators.
REFUSE   Subject to operator approval the unit ships to operators.
REFUSE   Where redundancy is fitted the unit ships to operators.
```

### NOT A REGRESSION — the code did not move, the claim did

Measured at `78d46c7b` (pass 155's HEAD, before the P16 fix):

```
REFUSE  Under sustained thermal load, the pump delivers 300 litres per minute.
ADMIT   Under sustained thermal load the pump delivers 300 litres per minute.
ADMIT   For factory acceptance builds the valve opens at 300 psi.
ADMIT   Per Annex C of the vendor submission the coolant is rated to 47 bar.
```

Identical. **What `0d4c292b` changed is not this behaviour but the assertion made about it.** Before the fix
nobody claimed punctuation-independence; now a green 6/6 unit does, in its property text, and a landed product
comment says the comma "is not consulted."

### Why the gate and its five mutants both missed it — the structural reason

**THE FRONTED COLUMN OF EVERY FROZEN TABLE HAS EXACTLY ONE PUNCTUATION VALUE.** `a1F`, `a2F`, `a3F`, `a4F`,
`a5F`, `b1F`, `r4` — seven fronted rows, seven commas, no exceptions. The reviewer *did* vary punctuation, and
varied it deliberately: `a5T` is *"the same adjunct as `a1` in the trailing site **with a comma**, because
'the comma is the discriminator' and 'the site is the discriminator' are different claims and only one of them
is true"* (§4). But it was varied **in the trailing column only**, and §5's conclusion —
*"The comma is not the discriminator — the SITE is"* — was drawn from that half. The 2×2 of
{fronted, trailing} × {comma, no comma} has one empty cell, and `FPS-1` is asserted over it *by name*
("punctuated or not").

This is `REVIEW-r96`'s law — **the axis no arm varied** — with the twist that the axis WAS varied, at one of
its two sites, and the partial variation is what made the conclusion feel measured. The five §7 mutants cannot
reach it either: every one of them perturbs the RULE (narrow to the leading site, drop the position-
independent half, refuse every trailing drop, close the medial site, refuse the whole sentence). **No mutant
edits a fixture, so no mutant can move a comma.** A defect that lives in the exam's data is invisible to a
mutation of the code the exam runs.

### Reachability / blast radius

- **No adversary, no unusual corpus shape.** The optional comma after a short introductory adjunct is a style
  choice, not an error; *"Under normal operation the valve remains closed."* is ordinary specification English.
  The corpus is operator-supplied and, per `docs/00`, untrusted text.
- **Both doors.** `attribute()` demonstrated above; `services/agent/backing.go:96` is the same function
  (`G-VCV`, accepted).
- **Not in the shipped fixture corpus** — I checked all three files; `coolant-spec.txt` line 3 carries the
  adjunct trailing, `shutdown-procedure.txt` and `torque-table.txt` have no comma-less fronted scope adjunct.
  So this is a census finding against a real corpus shape, not a shipped-row finding. Graded MED for that
  reason, and because I obtained no LIVE model draw emitting such a span.

### The shape of the fix — a property, not code

> **The verdict must be closed under punctuation that English leaves optional.** Adding or removing a comma at
> a site where the writer may legitimately choose either must not move the verdict — for the same reason, and
> at the same strength, as `FPS-1` requires of position. Condition (6)'s phrase boundary currently uses
> "end of sentence" as a fallback terminator, and that fallback is the mechanism: **a rule that finds a phrase
> by its head must bound it by something that is present whether or not the writer punctuated.**

Explicitly **not** the fix shape: "also treat a sentence-initial span as an adjunct." That is `24GROUND-P16`
again, one round on, with punctuation as the enumerated variable instead of position.

**A warning for whoever gates this, measured:** the cheapest wrong fix — bound the phrase at the first
retained token — will interact with `G-FPS-e`'s six floor rows, two of which are claims the product serves
today (`verbs_gate.go:240`, `:357`/`:375`). That cost belongs in the new unit's arms, as `FPS-2` put it there.

### ⚠️ ID COLLISION — read before routing

`REPORT-24GROUND-P16-builder.md:143` and `TODO-24GROUND-P16-builder.md:147` cite `24GROUND-P17`
**prospectively**, meaning the head-SET enumeration ceiling the builder recorded in the landed comment ("I am
saying so in the commit that lands it rather than leaving it for `24GROUND-P17`"). **That is not this
finding.** Filing this row as `24GROUND-P17` is the next free id and it greens `G0.9` as a side effect — but
those two citations now resolve to the wrong subject. This is stated here, and in `24TRIP-P20`, so the
accident is on the record rather than discovered later as a mis-route.

---

## §2 `24TRIP-P20` (MED, REVIEWER lane) — THE TRIPWIRE HAS BEEN RED SINCE THE LANDING COMMIT, AND A PROSPECTIVE ID IS WHAT REDDED IT

### Measured

`just tripwire` in a clean clone at HEAD:

```
finding-routing-integrity (24LEDGER-P1 meta-gate) -> ./gates/D0/ TestG09_CitedFindingIdsHaveLedgerRows
  [g09-cite-a-finding-with-no-row]  RED (go test exit 1)

  G0.9 FAILED: 1 finding id(s) are cited in the tree with NO row in OPEN-FINDINGS.md:
    `24GROUND-P17` cited in REPORT-24GROUND-P16-builder.md, TODO-24GROUND-P16-builder.md

TRIPWIRE FAILED: a load-bearing property regressed, or a line the index claims was observed was
NOT observed. This is not a unit acceptance — it is unrecoverable-in-field. STOP.
error: recipe `tripwire` failed with exit code 1
EXIT=1
```

Bisected across the delta, `G0.9` alone:

```
da0cab6c  (reviewer r127)                      ok
0d4c292b  (builder, the P16 fix)               FAIL   <- goes red here
8a3ef91c  (builder probes)                     FAIL
41399b19  (REPORT-24GROUND-P16-builder.md)     FAIL
```

`grep -i tripwire REPORT-24GROUND-P16-builder.md` → **no match**. The round's report claims `G-FPS` green 6/6
and says nothing about the target that says STOP.

### AND IT CASCADES — the red disarms the machinery that would certify it

Full `go test -tags gate -count=1 -p 1 ./gates/...` in the clone. `gates/D0` fails **twice**, and the second
failure is the interesting one:

```
G0.3c FAILED: --apply-all did not pass for gates/D0.
  g09-cite-a-finding-with-no-row.sh: INCONCLUSIVE — the gate was already failing on the UNMUTATED tree;
        this mutant certifies nothing. … a RED-before-mutation gate goes red for any mutant, including
        one that mutates the wrong thing entirely.
```

So one un-filed id produces three effects: `just tripwire` STOPs; **`G0.9`'s own certifying mutant goes
INCONCLUSIVE, leaving the routing gate uncertified**; and `G0.3c` — the meta-gate whose whole job is
"every recorded mutant makes its gate RED" — goes red carrying it. **A gate that is red for a content reason
cannot be mutation-certified while it stays red**, which is the mirror image of `r127`'s law this round
(a mutant that keeps applying and stops redding). Here the mutant still applies, still reds, and certifies
nothing.

### Why this is structural and not just housekeeping

**`G0.9` has no notion of a PROSPECTIVE id, and naming your successor's finding is GOOD practice.** The
builder's sentence — *"(6) closes a head set, and I am saying so in the commit that lands it rather than
leaving it for `24GROUND-P17`"* — is the loop at its best: refusing to defer a known ceiling to a future
round, and naming the round it is refusing to defer to. `G0.9` cannot tell that from a real citation, and its
own remedy text offers only two readings — *"file the row"* or *"fix the typo"* — neither of which fits.

**And the accidental remedy is worse than the disease.** The gate is satisfied by ANY row named
`24GROUND-P17`. The next prover to file any finding in the `24GROUND` series greens it by coincidence and the
builder's two citations silently re-point at an unrelated subject. **That is not hypothetical — it happens in
this pass** (§1's ⚠️ block). `G0.9`'s own contract warns that *"rewriting the sentence makes this gate green
and loses the finding, which is strictly worse than the state it is complaining about"*; the coincidental-file
path is the same hazard through a door the gate does not watch.

**MEASURED, not predicted.** After appending §1's `24GROUND-P17` row — a finding about punctuation, not about
the head-set ceiling the builder's citations mean:

```
before the row:  TestG09_CitedFindingIdsHaveLedgerRows   FAIL      just tripwire  EXIT=1
after the row:   TestG09_CitedFindingIdsHaveLedgerRows   ok        just tripwire  EXIT=0
                 "TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count."
```

The tripwire is green again and **the citations in `REPORT-24GROUND-P16-builder.md:143` and
`TODO-24GROUND-P16-builder.md:147` now point at the wrong finding.** That is the hole, demonstrated by the
only pass that could demonstrate it.

### Reachability

The tripwire is the project's declared unrecoverable-in-field verdict. It has been unavailable as a signal
for the whole builder phase of this round. Nothing in the pre-commit path stopped three commits landing on a
red tripwire.

### The shape of the fix — a property

> **A finding id may be cited PROSPECTIVELY, and the exam must be able to tell that from a citation.** The
> routing gate should distinguish "this id names work that exists" from "this id names work I am declining to
> defer to" — by an explicit marker the author writes, so that the prospective use is a positive declaration
> and not the absence of a row. Second property, independent of the first: **a row filed later must not be
> able to satisfy a prospective citation by number alone.**

Separate and smaller, for whoever picks this up: the pre-commit path does not run the tripwire, so a commit
can redden it. Whether that should change is a cost question, not mine to decide — but the *measurement* that
three commits landed on a red tripwire this round is the evidence for it.

---

## §3 `24GROUND-P18` (LOW–MED, REVIEWER lane) — FIVE LANDED PLACES CALL A PERMANENTLY-RED, NEVER-ACCEPTED, NEVER-MUTATED UNIT "ACCEPTED, MUTANT-CERTIFIED"

### Measured

`gates/grounding-support-per-clause/` contains exactly two files:

```
CONTRACT.md
g_spc_a_sentence_is_not_one_fact_test.go
```

**There is no `mutants/` directory.** The unit is **RED at HEAD**, in the live repo and in a clean clone:

```
summary: 6 recombination(s) admitted as backed, 0 genuinely-stated clause(s) refused
FAIL  superconductor/gates/grounding-support-per-clause
```

It was gated **RED-by-assertion** at `2b32d8bc` (r105) against `24GROUND-P10` and has never been green. And
its finding is **SUPERSEDED**: `OPEN-FINDINGS:309` reads *"SUPERSEDED 2026-08-13 (Q1 (b)-redirect) —
clause-granularity axis retired; a meaning-aware veto replaces it, no clause splitter is built."* `docs/00`'s
own `24GROUND-Q1` row says the same: *"The clause-granularity descent (`24GROUND-P10`/`G-SPC`, and any `P11`+)
RETIRES as the wrong axis."* **So the unit will never be built, never accepted, and is permanently red.**

Five landed places assert the opposite:

| where | what it says |
|---|---|
| `api/grounding/support.go:197` | condition (5)'s LEADING-ONLY asymmetry — *"`gates/grounding-support-per-clause`'s accepted, mutant-certified control requires a claim taking one such clause to be ADMITTED"* |
| `api/grounding/support.go:305` | condition (6)'s COORDINATOR BOUNDARY — *"the same one `gates/grounding-support-per-clause`'s accepted, mutant-certified control requires"* |
| `gates/grounding-frame-class/CONTRACT.md:172` | `G-FRC-e2`'s warrant |
| `gates/grounding-frame-position/CONTRACT.md:216` | `G-FPS-e6`'s warrant |
| `REVIEW-r127-...md:140` | repeated in the acceptance |

**The verdict cited is correct today** — `ctl_neg_single_clause_stated` returns `backs=true want=true`. What is
false is the warrant: it is not accepted, it has never had a mutant run against it, and nothing has ever
proven that control row is load-bearing rather than vacuous. Two live conditions of the shipped veto rest an
asymmetry decision on it.

### Why nothing catches it

**No gate observes the truth of a contract's claim about another unit's status.** `G0.9` resolves finding ids
against `OPEN-FINDINGS`; nothing resolves "accepted" or "mutant-certified" against the ledger or against the
presence of a `mutants/` directory. The epithet propagated by copy across three rounds — `G-FRC`'s contract
(r126) → `support.go` (P15) → `support.go` (P16) → `G-FPS`'s contract (r127) → `REVIEW-r127` — each author
reasonably trusting the last. This is the memory's own recurring law in a new place: **a premise assertion is
only as wide as what its author checked**, and none of the four checked.

### Second, smaller effect — the camouflage the project has already written down

`TODO-A04-runsh.md:22`: *"A04/A05 failures are invisible in day-to-day runs because the antipattern PACKAGE is
permanently red."* `gates/grounding-support-per-clause` is now a second such package, for a different reason,
and the same consequence follows: a future regression in its control arms cannot change the package's verdict.
The package holds one arm, so the blast is small — but the law is the same one, so it is named.

### The shape of the fix — a property

> **A unit may not cite another unit's certification status unless that status is mechanically resolvable.**
> The routing property `G0.9` already enforces for finding ids should hold for certification claims: a
> contract or comment asserting a named unit is "accepted" / "mutant-certified" must resolve against the
> ledger and against that unit's `mutants/`, or the assertion is prose.

Separate, and it is a disposition question rather than a defect: **`G-SPC`'s status is unresolved.** Its
finding is SUPERSEDED but its directory is live and red. Retire the unit with its finding, or keep it and
record why a permanently-red package is acceptable — but the current state lets a retired unit function as
cited authority.

---

## §4 CLEARED — recorded so the next prover does not re-run these blind

- **C1 — the medial site is genuinely closed, and by condition (3), not by (6).** `r1`/`r2` are refused; a
  medial-adjunct drop is not a contiguous projection, so the bigram condition refuses it before (6) is
  reached. The `G-FPS-r` pin is doing real work but the reason recorded there ("does not know why it is
  refused") is answerable: it is (3).
- **C2 — the trailing site is genuinely closed for the listed heads.** `a1T`–`a5T`, `b1T` all REFUSE at HEAD.
  `24GROUND-P16`'s own rows are fixed; I replayed them.
- **C3 — the condition-(4) lexicon is punctuation- AND position-independent.** Four operators, fronted with
  no comma, all REFUSED. The hole in §1 is specific to the heads only (6) can carry, which is why it is a
  finding about (6) and not about the frame family generally.
- **C4 — the head-SET enumeration ceiling is NOT an unrecorded hole.** The builder recorded it in the landed
  comment with its measured boundary (`under sustained thermal load` refused; `from the Denver depot`,
  `in a star pattern`, `of the initiating alarm` admitted) and named it a list rather than a class. I re-read
  it and did not re-measure it; it is honest and it is `24INTENT-Q7`'s subject, not a fresh finding.
- **C5 — the shipped fixture corpus contains no instance of §1's shape.** All three files read; the one
  scope-adjunct row (`coolant-spec.txt` line 3) is trailing and is now refused.
- **C6 — `dropsScopeAdjunct`'s "every occurrence, not the first" claim holds.** The `per minute` / `under …`
  two-head sentence extracts both phrases; the rate reading survives into the claim and the scope reading does
  not, exactly as the comment says.

---

## §5 TRIPWIRES (`PROMPT-PROVE` §3) — 4 of 5 observable halves GREEN; the AGGREGATE VERDICT IS RED

| # | property | this pass |
|---|---|---|
| 1 | **seal fails closed** | **PARTIAL / UNREACHABLE-BY-PROVER, same as 155.** Shipped PERSISTENT family GREEN by run: `TestG_L23j_` 1/1, `TestG_L23m_` 3/3, `TestG_L23n_` 2/2, `TestG_L23p_` 2/2, `TestG_L23e_` 1/1, `TestG_L23g_` 1/1, `TestGOpE_` 1/1, `TestGPT[a-f]_` 6/6. The SE-resident EPHEMERAL twins `TestG_L23[abcd]_`: **1 ran, 3 SKIPPED** — *"the screen is LOCKED — the SEP will not issue a key"*. A SKIP is not a pass. **Last genuinely run: pass 152.** Four consecutive passes now. |
| 2 | **sandbox denies network** | **UNREACHABLE-PER-ROUND (LIVE).** `G12a` is a `livegate` hardware arm. The deterministic containment half — `G12j` read-contained-by-enforcement — is GREEN by run. |
| 3 | **provenance never launders** | **GREEN** deterministic (`G12g` sandbox-provenance-is-computed-only, 1/1). The TIER half (`G13e` MLX labelled swap) is LIVE, unreachable-per-round. |
| 4 | **record is append-only** | **GREEN by run.** Surface (`G22a`), EFFECT (`G22g` raw-DML refusal), tamper-EVIDENT (`G_L22h_` 5/5), and both reopen-carry arms (`GReopenG`, `GReopenE`). |
| 5 | **no unauthenticated file read on loopback** | **GREEN by run.** `GStoreI_TraversalTagFailsClosed` 1/1. |

**AGGREGATE: `just tripwire` EXIT=1 as found at HEAD**, and **EXIT=0 after this pass appended its ledger rows**
(§2 — coincidentally, which is the finding). The five field properties above are not what failed; the D0
meta-layer is — and a red that sits in the meta-layer is precisely the one a round walks past, which is the
argument for treating it as a finding rather than as a chore.

**FULL GATE SUITE, for the record** (`go test -tags gate -count=1 -p 1 ./gates/...`, clean clone at HEAD).
`EXIT=1`, **94 packages ok, 6 FAIL**, and five of the six are accounted for:

| package | why | disposition |
|---|---|---|
| `gates/antipattern` | `A03_NoTestOnlyExports`, ledger size **14**; `TestA03Ledger_TheStandingSetIsFrozen` is GREEN so the standing set has not moved | the committed-RED governance ledger — **expected** |
| `gates/D0` | `G0.9` + `G0.3c` carrying it | **`24TRIP-P20`, this pass** |
| `gates/grounding-support-per-clause` | `G-SPC`, 6 recombinations admitted | **`24GROUND-P18`, this pass** — RED-by-assertion since r105, finding SUPERSEDED |
| `gates/grounding-support-within-sentence` | `G-SWS` | the `24GROUND-Q1` (b)-redirect's driving gate, **BLOCKED since pass 151** — known |
| `gates/remote-host` | `G-RH-g` — 8 undeclared spawn sites | `24SPILL-P14` (HIGH, OPEN), gate-first — known |
| `gates/corpus-address` | `G-ADR-e` hostile-5/6/7, SETUP: `hdiutil detach -force /dev/disk4: No such file or directory` | **ARTEFACT — re-run alone: `ok 158.665s`.** A stale `/Volumes/sc-*` mount and two attached images were left by the long suite run. Recorded so it is not chased. |

**Nothing here is a fresh product regression.** But it is worth writing down plainly: **`just gates` cannot be
green at HEAD and has not been for some time**, because three of the six reds are gate-first units whose
builders have not come (one of which never will). That is the loop's designed rhythm, not a defect — and it is
also the reason `24TRIP-P20`'s red went unnoticed for three commits. The tripwire is the target that was
supposed to be green, and it is the one nobody ran.

---

## §6 §4b — THE INTENT PASS. `docs/00` RE-READ FROM FILE BEFORE JUDGING ANY UNIT

**Self-check first, per the section's own order.** Pass 155 recorded that I had compressed away the SCOPE of
the `24GROUND-Q1` retirement. Re-reading `docs/00-PRODUCT.md:116` from the file this pass, the operative
sentence is: *"`grounding.ChunkBacksClaim` is REDIRECTED off the bigram/adjacency axis onto a meaning-aware
entailment check the air-gap can host."* Conditions (4), (5) and (6) are not bigram/adjacency conditions, so
they are not literally what that clause redirects — my pass-155 correction stands and I did not re-drift.

**But the reinforcing evidence for `24INTENT-Q7` is now stronger than when I filed it, and it comes from the
builder rather than from me.** `24INTENT-Q7` (already OPEN, operator lane) asks whether three rounds of
lexical hardening on the function `docs/00:116` redirected is drift. This round makes it a **fourth**, and
this time the landed product comment says it in its own voice:

> *"The class boundary it approximates … is a fact about which SENSE a preposition is carrying … No syntactic
> rule separates them … **What separates them is meaning, which is `docs/00:116`'s (b)-redirect and not this
> heuristic.**"* — `api/grounding/support.go`, condition (6), landed `0d4c292b`

The loop is now explicitly building heuristics it records as unable to reach the property, while `G-SWS` — the
(b)-redirect's driving gate — has been **BLOCKED since pass 151**. I am **not** filing a new operator row:
`24INTENT-Q7` is the right row and duplicating it is noise. This is logged as new evidence on it, for Dave.

**One more for the same row, found this pass:** `gates/grounding-frame-position/CONTRACT.md` §6 residual 4
records *"FOUR consecutive product invariants living only in gate contracts"* and §6 residual 3 records the
LIVE over-refusal cost unmeasured for a **third** consecutive round. Both are the reviewer saying, in the
gate, that the axis is running past what the frozen docs govern.

---

## §7 PROBE CLASSES RUN THIS PASS (7)

1. **The empty cell of the exam's own 2×2 (NEW — the one that found `24GROUND-P17`).** Where a unit's property
   names two independent variables ("fronted or trailing, punctuated or not"), tabulate the frozen rows by
   BOTH and look for the cell with no row. 151 asked which CALLERS reach the door; 152 which INPUTS it
   recognises; 155 WHERE the input may stand; **156 asks which cell of the exam's own cross-product is empty
   — and it is sharper than "the axis no arm varied" because the axis here WAS varied, at one of its two
   sites, and the partial variation is what made the conclusion feel measured.**
2. **Boundary-fallback census.** For a rule that finds a span by a start marker and an end marker, ask what
   happens when the end marker is ABSENT — the fallback terminator is where the span over-reaches, and an
   over-reaching span inverts a "none of it survived" test into a guaranteed pass.
3. **Before/after differential against the pre-fix commit**, to separate "the fix broke it" from "the fix
   asserted it away". (Here: the latter — byte-identical behaviour at `78d46c7b`.)
4. **End-to-end at the served door**, driving `verbEngine.attribute` with a scripted completer rather than
   stopping at the exported helper.
5. **Whole-suite execution as a probe, not as a formality** — running `./gates/...` and `just tripwire` in a
   clean clone found two states (`G-SPC` red, tripwire red) that no per-unit read would have shown.
6. **Warrant resolution** — taking every "accepted, mutant-certified" claim in a landed contract or comment
   and resolving it against the ledger and the filesystem.
7. **Fix-verification replay** of `24GROUND-P16`'s own ten rows against the landed fix.

---

## §8 STANDING RESIDUAL, rotated a fifth time

- 151: *ask the coverage question of every one-place-this-lives.*
- 152: *for every rule guarded by an equality against a constant, ask what the equality does NOT match.*
- 153: *for every rule that is a conjunction of necessary conditions, ask what operation preserves all of them
  at once.*
- 155: *for every rule that reads a POSITION in a string, ask what the string looks like when that position is
  not there.*
- **156: for every property a unit asserts over TWO OR MORE variables, tabulate its frozen rows by all of them
  and find the empty cell. A property stated over a cross-product is only tested on the cells the fixture
  instantiates, and the author who varied one axis deliberately is the LEAST likely to notice the other —
  because the deliberate variation is what makes the conclusion feel measured.**
