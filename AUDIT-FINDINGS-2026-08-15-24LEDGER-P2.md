# AUDIT — PROVER PASS 162 · `24LEDGER-P2`

**Pass:** out-of-loop falsifier, pass 162, at `865733c4` (previous pass: 161 at `ecf4b1b0`).
**Delta audited:** `ecf4b1b0..HEAD` — `REVIEW-r133` gating `24TRIP-P20` as `G-CIT`, the `G0.9` amendment, and
the builder's `scripts/citations.sh` + `just citations` + the `tripwire` census seam.
**Method:** clone to `/tmp/sc-p162`, probes constructed there, live tree touched only by this file, the
ledger row, and `AUDIT-LOG.md`.

---

## THE FINDING — one number, two findings, and every mechanism that reads the ledger is a SET

**Where.** `scripts/citations.sh:219` (`if (s ~ ("^" IDRE "$") && !(s in rows))`) ×
`gates/D0/g09_finding_routing_test.go:318-338` (`ledgerRows` returns `map[string]bool`) ×
`gates/citation-routing/CONTRACT.md:117-125` (the verdict table) × `OPEN-FINDINGS.md` lines
72/109, 103/138, 104/199, 145/315, 202/286, 214/305.

**The property claimed.** `gates/citation-routing/CONTRACT.md` §1:

> *A citation of a finding id that has no ledger row is legitimate exactly when it is DECLARED PROSPECTIVE at
> the site that makes it — and a row filed later at that number does not silently satisfy it.*

The unit exists because a number acquired a referent nobody chose: *"a prover filed an unrelated
`24GROUND-P17`, the number collided, the tripwire went **green by coincidence**, and the two citations now
resolve to the wrong subject."* `COLLIDES` is the mechanism that stops that — **along the declared path.**

**The effect measured.** The ledger today assigns **six numbers to two different findings each**, and the
census reports every one of them `resolving`.

```
$ awk '<first-cell row parse, identical to the census>' OPEN-FINDINGS.md
DUP 24INTENT-P1 2      DUP 24GROUND-P4 2      DUP 24TRIP-P4 2
DUP 24RET-P1 2         DUP 24EXAM-P1 2        DUP 24SWEEP-P4 2
distinct rows: 272     duplicated ids: 6
```

They are not restatements. Measured, cell by cell:

| id | row A | row B | both open? |
|---|---|---|---|
| `24GROUND-P4` | :214 **MEDIUM** — a planted corpus row silently deletes a chunk's citability | :305 **HIGH** — the `docs/00` §2 model-independent fabrication invariant | **YES — both `OPEN · REVIEWER lane`** |
| `24SWEEP-P4` | :145 **MED** — `hdiutil detach` as a liveness observation | :315 **LOW** — the `24SBOX-P3/P4` PATH-substitution class | **YES — both `OPEN · REVIEWER lane`** |
| `24EXAM-P1` | :202 HIGH — the graded property is not a product property (`RETIRED-MOOT`) | :286 HIGH — `main` is parked on an applied mutant | one open, `Status` **empty** |
| `24RET-P1` | :72 HIGH — served `/v1/ask` grounds QUERY-BLIND | :109 MED — `G-RET-a`'s sweep is LINE-oriented | both CLOSED |
| `24TRIP-P4` | :103 LOW — `seal-fails-closed` classed unreachable | :138 MED — `seal-orphan-scratch-swept` | both RETIRED-MOOT |
| `24INTENT-P1` | :104 §4b, pass 25 | :199 §4b, pass 62 | both CLOSED |

**`24GROUND-P4` and `24SWEEP-P4` each carry two simultaneously-OPEN findings, in the same lane, at different
severities.** A reviewer told *"gate `24GROUND-P4`"* cannot know whether the subject is a MEDIUM
corpus-citability defect or a HIGH `docs/00` fabrication invariant. That is the routing failure the ledger
exists to prevent, and it is live.

**Blast radius, measured** — citation sites in the census window for the six ambiguous ids:

```
24GROUND-P4 98   24EXAM-P1 53   24SWEEP-P4 50   24RET-P1 45   24TRIP-P4 28   24INTENT-P1 15
                                                                       total: 289 sites
```

All 289 are reported `resolving` by the census, and green by `G0.9`. Live tree, HEAD:

```
$ sh scripts/citations.sh --check
CENSUS: cited=270 resolving=265 declared=0 violations=0        EXIT=0
```

### Falsified by execution, with a control arm

The real census, driven over a constructed tree (`--root`, the contract's own gate discipline — no arm may
read the live tree's answer). 60 filler rows to clear `MINROWS=50`, 25 distinct cited ids to clear
`MINCITED=20`, and `24FIX-P7` given a **second, unrelated row**:

| arm | ledger state for `24FIX-P7` | census output | exit |
|---|---|---|---|
| **PROBE** | **two rows, different subjects** | `cited=25 resolving=25 declared=0 violations=0` | **0** |
| **CONTROL B** | one row | `cited=25 resolving=25 declared=0 violations=0` | 0 |
| **CONTROL A** | no row | `UNROUTED 24FIX-P7 docs/notes.md:2` / `:9`, `violations=2` | 1 |

**CONTROL A proves the fixture is live** — the census is genuinely reading it and reds correctly at zero rows.
**CONTROL B proves the blindness** — the output at one row and at two rows is **byte-identical**. The census
distinguishes 0 from 1 and **cannot distinguish 1 from 2**.

### Why the gate and its mutants both miss it — the structural reason (`docs/06` §0)

**The dedup is written into the parser, not into the verdict.** `citations.sh:219` reads
`!(s in rows)` before it will count a row; `G0.9`'s `ledgerRows` returns `map[string]bool`. By the time any
verdict logic runs, *"two"* is already unrepresentable — the answer type is a **set**, and a set cannot
carry a cardinality. The contract's §3 verdict table has five classes and **every one of them is keyed on
the predicate "a ledger row of that id exists"**; there is no cell whose truth depends on *how many*.

So the six mutants owed at §5 cannot reach it **by construction**. Every one of them patches the verdict —
granularity (1), coexistence (2), the subject floor (3), the grammar axis (4), an anti-vacuity floor (5), the
seam (6). None patches the parser, because from inside the unit's model the parser is not where judgement
happens. This is pass 161's law one artefact over: *no mutant varies what every mutant's author read as
settled.* Here what was settled is the **shape of the answer**, decided before the first arm was authored.

And `COLLIDES` — the mechanism built for exactly this disease — cannot fire, because **it requires a
declaration.** The second row lands at a number that already resolved, so no citer ever had cause to declare,
so nobody is asked to look. Property (ii) is enforced **only along the declared path**, and the tree measures
`declared=0`. The unit closed the door on a number acquiring a referent it did not have, and left open the
door on a number acquiring a **second** referent alongside the one it already had.

### The shape of the fix — a property, not code

> **A finding id names at most one row.** Every mechanism that resolves a citation must distinguish three
> states — *no row*, *exactly one row*, *more than one row* — and report the third as a violation naming the
> id and **both** row line numbers.

Observed by: a constructed tree in which one cited id carries two rows must **RED**, with the one-row tree as
its control arm (the two outputs must differ — that is the whole property, and CONTROL B above is the arm
that would have caught this).

**Two things the reviewer needs before freezing anything, both measured this pass:**

1. **The standing-corpus cost is exactly 6 ids.** This is the trap `G-CIT` itself hit — a gate-first contract
   that was unsatisfiable because of the live tree (134 sites / 5 backlog ids), which is why `just tripwire`
   could not go green until the builder deferred to `G0.9`'s existing list. **Run the check over the live tree
   before wiring it into the verdict.** Six is small and the remedy is a person renumbering one row of each
   pair — but it is not zero, and four of the six sit in CLOSED/RETIRED rows where renumbering rewrites
   history that other files cite.
2. **The remedy must be "someone looks", not "dedupe".** Deduping silently is the same act the unit already
   refuses for `COLLIDES`. The two `24GROUND-P4` rows are different findings at different severities; a
   machine may not pick.

**Reachability.** Live now, not latent. No product-invariant breach — this is method/routing integrity, the
`24GATE-P4`/`24GATE-P5` class — hence MED and not HIGH. Graded MED and not LOW because two of the six carry
**simultaneously-open reviewer work at different severities**, because 289 citation sites resolve to an
ambiguous referent, and because the mechanism built this round to prevent precisely this outcome reports
`violations=0` over all of them.

---

## Recorded, not filed as rows

**The exemption ceiling silently disarms — evidence for the builder's disclosed HOLE 1.** The census reads
its exemption list *and* the bound on that list from `gates/D0/g09_finding_routing_test.go`. The bound is
parsed by `index(line, "const maxKnown = ") == 1` and enforced by `maxknown >= 0 && nknown > maxknown`
(`citations.sh:243`, `:336`) — so **if the constant does not parse, `maxknown` stays `-1` and the check is
skipped while the list is still honoured.** Measured: a control file carrying ten exempt ids and **no**
`maxKnown` const granted all ten, `violations=0`, **EXIT 0**.

The realistic trigger is an ordinary Go refactor — folding `const maxKnown = 5` into a grouped
`const ( … )`, which makes the line `\tmaxKnown = 5` and unparseable. **This very commit introduced that
idiom two dozen lines away** (`declSubjectMinBytes`/`declSubjectMinWords`). Bounded today because `G0.9`
enforces `len(knownUnrouted) > maxKnown` itself in Go (`:141`), so the exam's own ceiling holds — the census's
is defence-in-depth. **Not filed as a row: the builder disclosed the hatch as ungated in HOLE 1 and asked the
reviewer whether it wants an arm. This is the concrete answer — if it gets one, the arm should drive a
control file whose ceiling does not parse and require CANNOT ANSWER, because the lenient direction is how an
exemption list becomes permanent.**

**The scan window excludes live citing files — latent.** The census window is identical to `G0.9`'s *by
design*, so both are blind to the same files. Measured, five files outside it cite 13 ids today:

```
ingestion/ingest.py    24L24-F1 24L24-F3C 24SPILL-P13
ingestion/embed.py     24SPILL-P12 24SPILL-P13 24SPILL-P14 24SPILL-P15
ingestion/withhold.py  24SPILL-P1 24SPILL-P11 24SPILL-P13 24SPILL-P6
ingestion/corpus.py    24L24-F1 24L24-F3C
scripts/git-hooks/pre-commit  24EXAM-P1 24EXAM-P4 24EXAM-P5 24RUN-P11
```

**All 13 resolve to rows**, so there is no live violation — latent only. Recorded because four of the five are
**product source** and the justfile's `citations` recipe advertises *"one question over the whole tree"*,
which is measurably not the window. `.py` is not in the extension set; `pre-commit` has no extension.

**`G0.9` reads declarations tree-wide, not at FILE granularity.** `declaredProspective` returns
`map[id]firstSite` and the unrouted loop does `if _, isDeclared := declared[id]; isDeclared { continue }`
(`:229-233`) — **one declaration anywhere exempts that id everywhere.** Both the code comment
(`"reads the same form at FILE granularity"`) and `CONTRACT.md` §3 say FILE. Harmless to the verdict today —
the census is per-site, stricter, and aborts the tripwire first — so this is a **false sentence in a frozen
contract**, not a live hole. Recorded for the reviewer because the contract's "the census is the stricter of
the two" is the standing justification for keeping both, and it is stated against a granularity `G0.9` does
not have.

---

## Cleared — what I could NOT break

- **C1 — the seam is real, by execution.** `SC_CITATIONS_ROOT` pointed at a violating tree: `just tripwire`
  printed the census violations **first**, then the abort banner, **EXIT 1**, **19 lines total**, and never
  reached its own verdict line. `G-CIT-h` re-proven independently of its own fixture.
- **C2 — the two id regexes do not drift.** The census's hand-rolled word boundary (`wordchar` on the bytes
  either side) and `G0.9`'s Go `\b` were probed on the cases that separate them — `24FOO-P12XY` (trailing word
  char), `X24FOO-P1` (leading word char), `2024ABC-P1` (an id embedded in a longer number), and a rejected
  match immediately followed by a real one. **Identical verdicts on all four.** The census's resume-after-a-
  rejected-match does not lose a following id.
- **C3 — the declaration form is stricter in the census than in `G0.9`, in every direction I could vary.**
  `G0.9`'s regex accepts an unbalanced backtick (`` `24FOO-P1 `` with no closer) and takes the leftmost
  *successful* marker on a line; the census requires the backtick to balance and reads **only the first**
  marker. Both asymmetries run census-stricter, which is the direction the contract claims.
- **C4 — the anti-vacuity floors fire.** `MINROWS=50` and `MINCITED=20` both drove **exit 2 / CANNOT ANSWER
  with no summary line** in the fixtures, and the summary is genuinely suppressed on the CANNOT-ANSWER path.
- **C5 — no ledger-row-uniqueness check exists anywhere.** Swept `gates/`, `scripts/`, `justfile` for
  `duplicat|uniqu|twice|two rows|already has a row` against `row|ledger|finding id`. Every hit is about
  record rows, mutant anchor uniqueness, or contract prose. **Nothing checks it** — so the finding above is
  not a second implementation of an existing control.
- **C6 — `G-CIT` is green at HEAD.** `go test -tags gate ./gates/citation-routing/` → `ok 0.735s`.

---

## Tripwires (§3) — `just tripwire` EXECUTED at HEAD, **EXIT 0**, deterministic subset GREEN, clone clean after

| tripwire | this pass |
|---|---|
| the record is append-only | **PROVEN** — surface (`TestG22a`) **and** EFFECT (`TestG22g_RecordRefusesRawDML`), 1/1 executed each |
| no unauthenticated file read on loopback | **PROVEN** — `TestGStoreI_TraversalTagFailsClosed`, 1/1 executed |
| provenance never launders | **PROVEN on the deterministic half** (`TestG12g_SandboxProvenanceIsComputedOnly`); the tier half (`TestG13e`) LIVE-unreachable |
| the seal fails closed | **PROVEN on the shipped family's refusal direction**; the EPHEMERAL twins UNREACHABLE-THIS-ROUND (1 ran, 3 skipped — a SKIP is not a pass), SE-entitlement-blocked |
| **the sandbox denies network** | 🚨 **UNREACHABLE-BY-PROVER — TENTH consecutive pass** |

🚨 **`sandbox-denies-network` (`L1.2/TestG12a_NetworkDeniedByEnforcement`) has now been unreachable for ten
consecutive passes.** It is a `docs/00` §2 COMPUTE property — *"runs it in a **sandbox**"* — and **no
automated pass has ever proven it by enforcement; only its profile text has ever been read.** Passes 160 and
161 both said this needs a hardware hour rather than another log line. This is the tenth log line. Per §3,
a tripwire unreachable for many passes is itself a finding and belongs in front of Dave.

---

## §4b — intent self-check

`docs/00-PRODUCT.md` re-read **from the file, first**. My working summary and the file agree: three verbs
(ANSWER / REPORT / COMPUTE), one air-gapped box, *"everything else in this platform exists to make those
three trustworthy."* **No self-drift to record this pass.**

`24INTENT-Q7` already asks the units' question and is **NOT re-filed**.

**Recorded per §4b, because a busy apparatus must not be read as a quiet product:** this is the **fifth
consecutive pass (158–162)** whose findings are entirely about the exam and the method rather than product
code. The delta this pass contains one new shell script, one gate package, a justfile seam and a gate
amendment — **no product code moved**, for the second pass running. Today's finding is method-integrity, but
it is method-integrity of the *routing spine*: `24GROUND-P4`'s HIGH row cites a `docs/00` §2 IMMUTABLE
(*"no input yields a measured, cited fabrication"*) and shares its number with a MEDIUM, which is how a
product invariant's finding gets worked at the wrong severity. The call is Dave's.

---

## Probe classes run this pass

1. **cardinality-of-the-answer-type** — where a mechanism answers a membership question, ask what it does at
   *two* [NEW; produced the finding];
2. **constructed-fixture falsification with a mandatory control arm** — three arms (0 / 1 / 2 rows), each run
   to a measured verdict; the 0-row arm exists solely to prove the fixture is live;
3. **byte-identity as the evidence of blindness** — not "it passed", but "the output is unchanged", which is
   the only form that separates *tolerated* from *unseen*;
4. **window enumeration** — extension-census the tree, then grep every out-of-window file for the token the
   in-window scanner looks for [NEW; produced the latent `.py`/`pre-commit` note];
5. **two-scanners-one-property drift** — probe the census and its independent control on the cases that
   separate their regex dialects (C2, C3);
6. **guard-disarm-by-refactor** — for a guard parsed out of another file's source text, ask what an ordinary
   reformatting of that file does to it [NEW; produced the `maxKnown` measurement];
7. **contract-sentence verification** — take each claim the contract makes about itself and run it (found the
   FILE-vs-tree granularity sentence false);
8. **seam execution, not seam inspection** — drive the consumer over a planted root (C1);
9. **tripwire execution.**

**Not run:** tree-wide `just mutants` / `just gates` — carried; `24GATE-P1`/`24GATE-P2` are the open rows.
Any LIVE-hardware probe.
