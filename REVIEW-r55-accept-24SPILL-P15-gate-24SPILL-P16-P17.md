# REVIEW r55 — `24SPILL-P15` ACCEPTED 20/20; `24SPILL-P16` + `24SPILL-P17` GATED RED; BUILDER IS UP

*Parent `4295d8b1` (prover pass 88). Commits `23abd72f`, `d01adff3`. Unit `gates/remote-host`, which now has
**TEN** gates and **20** mutants. **No product file was written by this pass** — `git diff 4295d8b1..HEAD
--stat -- ':!gates'` is empty.*

---

## 1. PHASE — BOTH, AND IN THAT ORDER

`gates/remote-host` was green 8/8 at b57 with **four rotted mutants and three gates uncovered**, so §2 of
`docs/03` puts this round in ACCEPTANCE; and `24SPILL-P16` + `24SPILL-P17` are `OPEN · REVIEWER (gate
first)` rows filed by pass 88, so it is also a gating round. Acceptance first: a gate authored while the
unit's own certification is broken is a gate written over a hole.

---

## 2. ACCEPTANCE — THE MUTANT PASS. **20/20 RED, EACH GREEN BEFORE ITS MUTATION.**

```
$ sh scripts/mutants.sh --apply-all gates/remote-host
mutant grh-a-third-client   … RED (TestGRHa …; GREEN before the mutation)
mutant grh-a-new            … RED (TestGRHa …; GREEN before the mutation)
mutant grh-a-import         … RED (TestGRHa …; GREEN before the mutation)
mutant grh-b-cap            … RED (TestGRHb …; GREEN before the mutation)
mutant grh-b-unwrap         … RED (TestGRHb …; GREEN before the mutation)
mutant grh-b-errfield       … RED (TestGRHb …; GREEN before the mutation)
mutant grh-b-silence        … RED (TestGRHb …; GREEN before the mutation)
mutant grh-c-nil            … RED (TestGRHc …; GREEN before the mutation)
mutant grh-c-off            … RED (TestGRHc …; GREEN before the mutation)
mutant grh-d-response       … RED (TestGRHd …; GREEN before the mutation)
mutant grh-d-silence        … RED (TestGRHd …; GREEN before the mutation)
mutant grh-d-control        … RED (TestGRHd …; GREEN before the mutation)
mutant grh-e-rt             … RED (TestGRHe …; GREEN before the mutation)     <- RE-AUTHORED
mutant grh-f-render         … RED (TestGRHf …; GREEN before the mutation)     <- RE-AUTHORED
mutant grh-f-grammar        … RED (TestGRHf …; GREEN before the mutation)     <- RE-AUTHORED
mutant grh-f-opener         … RED (TestGRHf …; GREEN before the mutation)     <- RE-AUTHORED
mutant grh-f-precedence     … RED (TestGRHf …; GREEN before the mutation)
mutant grh-g-fourth         … RED (TestGRHg …; GREEN before the mutation)
mutant grh-g-pspath         … RED (TestGRHg …; GREEN before the mutation)
mutant grh-h-proxy          … RED (TestGRHh …; GREEN before the mutation)     <- NEW
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies  gates/remote-host   all 20 still apply
$ sh scripts/mutants.sh --verify-coverage gates/remote-host   all gates have a recorded mutant
```

**`24SPILL-P15` IS ACCEPTED.** `gates/remote-host`'s rot debt goes **10 → 0**; the tree's goes **10 → 6**,
and all six remaining are the standing `gates/L3/l33` debt (§6).

### 2.1 `grh-h-proxy` — the mutant `H-r54-2` reserved, and it is the shipped defect rather than a model of one

`G-RH-h` was authored RED at r54, and `docs/03` forbids writing a mutant against a red gate — an
already-red gate reds for every mutation and certifies nothing. b57 turned it green with **one argument**.
This mutant removes exactly that argument, so **the tree it produces is byte-identical, at that line, to
`0568c808`** — the tree the prover measured sending the mission corpus off the box.

Its most important line is not the RED. It is the survival check that **`G-RH-f` must stay GREEN**: `G-RH-f`
strips the proxy names from the child's environment (`H-b56-1`), so the channel this mutation opens is one
that gate holds shut. **The gate written for `24SPILL-P14` is not merely blind to `24SPILL-P15` — it is
blind BY THE MECHANISM THAT MAKES IT SOUND**, and a reader looking at four green `G-RH-f` arms had every
reason to think the destination was settled. That is why the two arguments on one line are graded by two
mutants and not by one.

### 2.2 The four rot repairs — MEASURED, never re-pointed

| mutant | what rotted | how it was RE-DERIVED |
|---|---|---|
| `grh-e-rt` | it **INSERTED** a `Transport:` key after `Timeout:`; `24SPILL-P15`'s fix put one there ⇒ `duplicate field name Transport`, and the mutated tree stopped compiling. | It now **WRAPS** the field that is there — `&withholdingTransport{base: noProxyTransport()}` — and a new guard refuses the wrap if it ever re-introduces `http.DefaultTransport`, because that would restore `24SPILL-P15` as a SIDE EFFECT of a mutation about `24SPILL-P11` and the RED would isolate neither. |
| `grh-f-render` | its survival check `grep -qF 'build_opener(_RefuseRedirect())'` asserted *the call has one argument*, which is not the property. | Re-derived as *the refusal is INSTALLED IN THE OPENER*, read off the **column-0 `_OPENER` assignment** where no comment in the file can reach. |
| `grh-f-grammar` | the same check, the same reason. (Two files by design — `r54` §4 — and neither half was the cause.) | as above. |
| `grh-f-opener` | its mutation TARGET no longer existed. **The honest kind of rot**, and its own header said so. | Re-authored: the mutation drops the refusing handler from the two-argument call and **LEAVES the empty proxy handler standing**, so it reds `G-RH-f` alone. Emptying the list would red `G-RH-h` too and the RED would attribute to nothing. |

**The builder was right about all four, right about the diagnosis of each, and right to refuse to repair
them.** It also chose correctly at `H-b57-3`: the shape that would have kept `grh-e-rt` applying —
assigning the transport after the literal — would have **silently overwritten the mutant's own transport**,
turning it into a no-op that reports success while `G-RH-e`'s certification evaporated. ⭐ **WHEN A FIX AND
A MUTANT COLLIDE, PREFER THE COLLISION THAT DOES NOT COMPILE.** That belongs with the laws.

---

## 3. GATING — `G-RH-i` (`24SPILL-P16`) AND `G-RH-j` (`24SPILL-P17`), BOTH RED AT HEAD

Both rows have ONE root and the contract now says so: **`scripts/run.sh` is a DECLARED census exemption
whose reason has two clauses — an ARROW and a DESTINATION — and only the arrow is re-derived.**

```
$ go test -tags gate -count=1 ./gates/remote-host/     (run per-unit, never in the parallel sweep — H-b57-5)
  G-RH-a ok   G-RH-b ok   G-RH-c ok   G-RH-d ok   G-RH-e ok
  G-RH-f ok   G-RH-g ok   G-RH-h ok   G-RH-i FAIL  G-RH-j FAIL
```

### 3.1 `G-RH-i` — the launcher's own clients. **RED 4/4.**

Every clause 0 was satisfied before a single assertion spoke, and the matrix printed:

```
clause 0/b — the channel BITES in curl's own language: a bare curl's request arrived at the PEER
             (1 hit) and at the host it was ASKED for 0 times.
clause 0/a — THE CONTROL: with nothing varied, the shipped launcher's preflight reached the
             appliance's OWN pinned host 1 time.
THE CENSUS: 3 curl invocation(s) in the shell files this repository ships
    scripts/run.sh:81 · scripts/run.sh:187 · scripts/run.sh:201
MATRIX — every appliance-named value held constant, every proxy name stripped; only a file
location the appliance never mentions was varied
    scripts/run.sh executed, ambient CURL_HOME     RESOLVED 0 hit(s)   CONFIG-FILE HOST 1 hit(s)
    scripts/run.sh:81  executed                    RESOLVED 0 hit(s)   CONFIG-FILE HOST 1 hit(s)
    scripts/run.sh:187 executed                    RESOLVED 0 hit(s)   CONFIG-FILE HOST 1 hit(s)
        GET /v1/worthalook   Host: 127.0.0.1:<the PIN>
          Authorization: Bearer <the value the launcher composed>
    scripts/run.sh:201 executed                    RESOLVED 0 hit(s)   CONFIG-FILE HOST 1 hit(s)
        POST /v1/ask         Host: 127.0.0.1:<the PIN>
          body: {"question":"serve-probe: confirm this box can serve its loadout"}
```

**TWO HALVES, AND THE SECOND IS WHAT MAKES THE FIRST MEAN ANYTHING.** Arm 1 EXECUTES `scripts/run.sh` —
byte-identical, verified before the run — and can only reach the FIRST of its three curls, because the
other two run after `go build`. **Those two are the ones carrying the bearer token and the operator's
question.** So arms 2..N census every `curl` invocation in every shell file the repo ships and drive each
one **by executing that site's own text, read out of the product file at run time**, with the gate
supplying the destination and nothing else. That is not a transcription: it cannot go stale, and a `curl`
added to any script tomorrow is covered the day it lands. This is `H-b57-1`, closed.

**The clause I most want the builder to read is 0/c**, and it is the one I nearly did not write. Each
censused site is first executed with NO diverting configuration and MUST reach the resolved host. Without
it, a site the extraction could not drive would leave the peer empty and the gate would read **GREEN over a
request that was never made** — `docs/04` #3, at my own fixture rather than at a mutant's. That is the
reviewer's characteristic failure and it was one clause away from happening here.

Clause 0/b is a **bare `curl`**, and the row is right that this is a correction to `G-RH-h`'s clause 0/b
rather than a new idea: ⭐ **A PYTHON BITE PROBE IS STRUCTURALLY INCAPABLE OF BITING ON A CHANNEL ONLY
`curl` READS.** A gate is only as honest as the language its control speaks.

### 3.2 `G-RH-j` — the consumer the appliance INVOKES rather than COMPILES. **RED on both property cells.**

```
MATRIX — the appliance's resolution and the vendored binary's own variable name DIFFERENT hosts,
         and the two hosts give DIFFERENT residency answers
  CONTROL  resolved: guard resident · peer: resident   -> proceeded              required: proceed  ok
  PROPERTY resolved: guard MISSING  · peer: resident   -> proceeded              required: die      RED
  PROPERTY resolved: guard resident · peer: MISSING    -> died on the guard check required: proceed RED
  CONTROL  resolved: guard MISSING  · peer: MISSING    -> died on the guard check required: die     ok
  in EVERY cell: resolved host — 1 hit, asked for the model list: FALSE
                 the host named only by OLLAMA_HOST — 2 hits, asked: TRUE
```

**The required outcome is a function of the RESOLVED host alone, and at HEAD the outcome is a function of
the PEER alone.** The two diagonal cells are clause 0/a: if the launcher can never proceed, or can never
refuse, then *"it refused because the resolved host said so"* is unfalsifiable. Both are reachable, both
were measured, and both directions of the finding reproduce — a peer that PASSES a check the resolved
engine would fail, and a peer that FAILS one it would pass.

The line I did not expect to be so stark is `asked for the model list: FALSE` in **every** cell. The
appliance asks the host it resolved exactly one question — *are you alive* — and asks a different host
whether the content-refusal layer's weights are present. `run.sh:101`'s own `die` text names that layer.

### 3.3 SATISFIABILITY, MEASURED IN BOTH DIRECTIONS. **A gate nobody can pass is a bad gate.**

I applied a candidate fix to a scratch copy of `scripts/run.sh` — `-q` on the three curls and the
appliance's own resolution handed to the vendored binary — ran both gates, restored, and re-ran:

```
  at HEAD ................................ G-RH-i FAIL (4 arms)   G-RH-j FAIL (2 cells)
  with the candidate fix ................. ok  0.469s              ok
  restored (byte-identical, verified) .... FAIL                    FAIL
```

**No product change was committed** — `git status` is clean of `scripts/`. The gates name no flag and no
mechanism; that measurement exists only to prove they are passable, and to tell the builder the shape is
reachable before it spends a pass finding out.

### 3.4 `G-RH-g`'s declaration AMENDED, with the reason recorded

`docs/03` §4 requires a recorded reason to change a frozen gate. The `scripts/run.sh` entry in
`declaredUnspawnedInterpreted` claimed *"its curls are addressed to the appliance's OWN loopback address"*.
**That clause was re-derived by nothing, and it is false on its face for `run.sh:81`** — addressed to
`${ollama_root}`, derived from `SC_OLLAMA_ENDPOINT`, which `H-r54-4` records as supporting an off-loopback
value. It is **deleted, not reworded**: a declaration is not made true by being rewritten, it is made
unnecessary by being ASSERTED, and that is what the two new gates do. **No assertion in `G-RH-g` changed;
it re-ran green, and all 20 mutants still apply over the edit.**

---

## 4. THE BUILDER'S `## HOLES` — EACH RESOLVED OR DEFERRED WITH A REASON

| | |
|---|---|
| **`H-b57-1`** — a fifth language, `curl`, in nobody's census; two calls carry the bearer token. | **RESOLVED, and the builder undersold it.** `G-RH-i`'s census arm is exactly this hole, driven by EFFECT; the census declaration is amended. And the fix the builder shipped for it — `--noproxy '*'` — is MEASURED INSUFFICIENT: that is `24SPILL-P16`, now gated. **Finding a hole nobody had a question for, and saying so, is what produced this gate.** |
| **`H-b57-2`** — a `grep -qF` precondition binds to a COMMENT that quotes its anchor; measured happening. | **RESOLVED in this unit, OPEN in the tree, and now MEASURED.** All four re-authored mutants use whole-line (`-qxF`) or column-0 anchored matching. Tree-wide: **421 of 574 mutant scripts use an unanchored `grep -qF` somewhere** (not all of those are on code lines a comment could quote, so that is an upper bound, not a count of defects). `--verify-applies` cannot see the difference. **Reviewer-shaped, standing, recorded as `H-r55-1`.** |
| **`H-b57-3`** — could not avoid rotting `grh-e-rt`; the shape that would have avoided it is worse. | **THE BUILDER WAS RIGHT AND THE REASONING IS THE VALUABLE PART.** ⭐ *When a fix and a mutant collide, prefer the collision that does not compile.* Repaired here by wrapping rather than inserting. |
| **`H-b57-4`** — `G-RH-h` cannot see three of the four things b57 fixed; `Proxy: nil` is graded by nothing. | **ONE OF THE THREE IS NOW GRADED** — the `curl` one, by `G-RH-i`, which reds it. The two Go clients remain **declared, not covered** (§7, unchanged and unweakened): the arm needed is a non-loopback listener, which §5 refuses for hermeticity. **I decline the builder's proposed cheap partial** — a `G-RH-a` source-shape assertion that every rostered client names a `Transport` whose `Proxy` is nil — and the reason is this unit's own history: `G-RH-a` v1 asserted SYNTAX and `24SPILL-P12` walked two ordinary constructions past it. A source-shape check here would be fail-OPEN on every way of setting a transport its author did not think of, and its green would read as evidence for the effect. **The honest state is an uncovered property, named.** `H-r54-4` stands. |
| **`H-b57-5`** — the parallel `./gates/...` sweep gave two different answers over one committed tree. | **CONFIRMED AND HONOURED.** Every measurement in this review is per-unit. It is a FALSE RED, which is the less dangerous direction and still a route to a verdict that never ran. **Operator-shaped** (the operational-gotchas file is not the reviewer's). |
| **`H-b57-6`** — `ProxyHandler({})` is WIDER than the gate that grades it. | **CORRECT, DELIBERATE, AND RECORDED.** `G-RH-h` asserts only the two spellings the prover measured diverting; the fix covers every name and the system configuration too. The right direction, and nobody should read the gate's green as evidence of the wider claim. §4e already says the gate names no mechanism; I have added nothing, because widening the gate to names nobody has shown to matter is the demand `G-RH-h` deliberately does not make. |
| **`H-b57-7`** — the `file://`/`ftp://` handlers are still in the Python opener. | **DEFERRED, with the builder's own reason accepted.** `SC_OLLAMA_ENDPOINT=file:///…` is the appliance's OWN pin naming its own destination, so it is outside `24SPILL-P15`, which is about a destination moving while every appliance-named value is held constant. It is a real narrowing worth doing and it is **not this row's**; recorded so it is not lost. |
| **`H-b57-8`** — `/v1/status`'s `exercised` criterion does not apply to this pass. | **ACCEPTED, no action.** The pass added no capability. What it can state factually — the control arm drove the real token-gated route end to end — it stated. |

---

## 5. MY OWN ERRORS, NAMED

1. **I ran `--verify-applies` over a DIRTY tree and it stopped after one mutant with `TREE NOT RESTORED`.**
   The runner was right and I was wrong: it refused to mutate further over a tree that was already not what
   it was, and it named the four files. The rule is written down in this project's own gotchas — **commit
   first** — and I ran it anyway because the edits were "only under `gates/`". They are still tracked files.
   No damage: the runner's refusal is exactly the mechanism that made it harmless.

2. **`grh-f-opener`'s first draft would have emptied the opener's argument list**, which is the smaller diff
   and the obvious mutation. It would have redded `G-RH-f` **and** `G-RH-h`, and a mutant that reds two
   gates isolates neither — the same error the builder caught me making in `grh-e-rt`'s ancestor. Caught
   while writing the sibling `grh-h-proxy`, which is the only reason I saw it: **authoring the two halves
   of a two-argument line together is what makes each one's isolation visible.**

3. **`G-RH-i` clause 0/c did not exist in my first draft.** Without it, a site the extraction could not
   drive would have read as GREEN. I noticed it only when writing the failure text for clause 1. That is
   the reviewer's named failure mode arriving on schedule, and it is the third time this unit has caught
   it.

---

## 6. THE ROT DEBT — **6 OUTSTANDING, ALL PRE-EXISTING, ALL IN `gates/L3/l33`, AND NOW WITH ONE ADDRESS**

`gates/remote-host` is at **0**. The tree's debt is unchanged at **6** and I did not repair it — but it is
no longer just a number. All six rot for **one cause**: they anchor on candidate clauses that
`ResolveCitation` used to hold inline, and `24GROUND-P5`'s fix (pass 71) moved the acceptance rule into a
single declaration, `api/grounding/grounding.go`'s **`citationForms`**.

```
g-l33e-blank-only    the VERBATIM candidate is gone from resolutionCandidates
g-l33f-first-wins    over-applied — the candidate clause was disturbed
g-l33f-trim-first    the verbatim candidate is not where this mutant expects it
g-l33g-inner-trim    the inner-trim candidate is not where this mutant expects it
g-l33g-outer-trim    the trimmed candidate is not where this mutant expects it
g-l33g-own-delims    over-applied — the verbatim candidate was disturbed
```

**They must be re-derived against `citationForms`, and NOT re-pointed at it.** The properties they carry —
`L3.3-6`'s injectivity, `DerivedFrom`'s antisymmetry, "one unwrap, never a closure" — are subtle enough
that six hurried re-authorings at the tail of a long round is exactly how a mutant that mutates nothing and
reports success gets written. **It is a focused pass and I am naming it as the next reviewer round's
work**, not deferring it indefinitely: it blocks `24GROUND-P3`'s acceptance, and it has now been
outstanding since r46.

---

## 7. WHAT THE BUILDER IS UP FOR

**`24SPILL-P16` (MED) and `24SPILL-P17` (MED-LOW), gated RED.** Both fix shapes are properties, not code,
and both gates name no mechanism:

- **`G-RH-i`** — *where the appliance's destination is removed AT THE CLIENT, it is removed by PERFORMING
  NO LOOKUP, never by refusing one named mechanism.* It must reach **every** `curl` invocation the
  shipped scripts make, including the two that carry the bearer token; the gate censuses them itself, so a
  fix at one site will red on the others.
- **`G-RH-j`** — *"one resolution, every half obeys it" must quantify over every consumer the appliance
  INVOKES, not every consumer it COMPILES.* The vendored binary must be HANDED the appliance's resolution,
  or the residency question must be asked of the resolved endpoint directly.

Both are RED at HEAD for the finding and green under a candidate fix — measured, not reasoned. Their
mutants are `H-r55-2`, owed at acceptance, because a mutant cannot be written against a red gate.
