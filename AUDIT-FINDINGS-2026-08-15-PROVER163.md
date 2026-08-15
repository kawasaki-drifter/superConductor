# Prover pass 163 — out-of-loop falsification, HEAD `df455de1`

*Role: `PROMPT-PROVE.md`. Wrote no product code, no `gates/`, no fix. Every verdict below is RUN, in a
disposable `/tmp` clone, unless it says otherwise.*

**Units accepted since the last pass (`6608c17b`, pass 162):** `24TRIP-P20` / `G-CIT` — the citation census
(`scripts/citations.sh`), accepted at `r134` `d1cb957d` with twelve recorded mutants; and the builder's
`G0.7` clear (`c2165f6f`) with its `--apply-all` re-certification (`df455de1`, 102/102 RED).

**Two findings, both measured. `F1` is the headline.**

---

## F1 — THE CENSUS CANNOT SEE A CITATION THAT BEGINS AT COLUMN 1

`scripts/citations.sh:137` (`idsOn`'s hand-rolled word boundary) — one `substr` argument.

### The property claimed

`gates/citation-routing/CONTRACT.md` §1: *"A citation of a finding id that has no ledger row is legitimate
exactly when it is DECLARED PROSPECTIVE at the site that makes it."* And the census's own header
(`scripts/citations.sh:17-19`), which is the standing justification for shipping this mechanism **alongside**
`G0.9` rather than replacing it:

> *"`G0.9` … reads the same form at FILE granularity; this resolves PER SITE and is therefore **the stricter
> of the two**. Where they differ, the census refusing what `G0.9` admits is the census doing its job."*

The comment at `:104-108` makes the tokeniser half explicit: *"The id shape is `G0.9`s, character for
character. The two scanners must not drift into recognising two different kinds of token."*

### The effect measured

**The census does not recognise an id-shaped token that starts at the first byte of a line.** It is not
reported as a violation, and it is not even counted in `cited`.

Constructed fixture (60 ledger rows + 60 resolving citations, so both anti-vacuity floors are cleared), the
**same** undeclared, unrouted citation written twice:

```
=== the citation mid-line ===
UNROUTED 24GHOST-P7 docs/mid.md:1
CENSUS: cited=61 resolving=60 declared=0 violations=1          EXIT=1

=== the identical citation at column 1 ===
CENSUS: cited=60 resolving=60 declared=0 violations=0          EXIT=0
```

**Tree-wide, at HEAD.** Both extractors reimplemented byte-for-byte and run over the live corpus, same
window, emitting `(id, path:line)`:

| | sites |
|---|---|
| `G0.9`'s `findingID.FindAllString` (Go, `\b`) | **12 252** |
| the census's `idsOn` (awk) | **12 217** |
| in `G0.9`, **not** in the census | **35** |
| in the census, not in `G0.9` | **0** |

All 35 are a citation at column 1, and all 35 are divergences in the direction the header sentence forbids —
**the census admits, `G0.9` reds.** 25 distinct ids; a sample:

```
23META-M1     REVIEW-Q2-24PROV-P2-P3-accept.md:78
24GROUND-P2   BUILD-QUEUE.md:17
24LOADOUT-P1  REPORT-24LOADOUT-P2.md:8
24MUT-P2      REVIEW-24MUT-P2.md:8
24L24-F4      memory/24rec-p1-g22g-effect-gate-nonforeclosing.md:37
```

**The verdict at HEAD is unaffected**: every one of those 25 ids has a ledger row, so the census's `0
violations` is honest today. `65` lines tree-wide begin with an id at column 1 — this is house style in
`REVIEW-*`, `REPORT-*` and `memory/`, written by the very party the census exists to serve.

### The cause, and the guard that was written for it

```awk
if (!wordchar(substr(line, start - 1, 1)) && !wordchar(substr(line, start + RLENGTH, 1))) {
```

At `start == 1` this is `substr(line, 0, 1)`. On this host's awk it returns **the first byte of the match
itself**:

```
$ awk 'BEGIN{ printf "substr(\"abc\",0,1)=[%s]\n", substr("abc",0,1) }'
substr("abc",0,1)=[a]
$ awk --version        # /usr/bin/awk — awk version 20200816 (BWK awk, macOS)
```

So every candidate at column 1 is judged as though preceded by `2` — a word character — and rejected.

**The author knew the case existed and wrote the guard for it.** `wordchar()` opens with `if (c == "")
return 0`, which has no purpose except start- and end-of-line. It fires correctly on the **trailing** side
(`substr` past the end returns `""`) and never on the leading side. The check is asymmetric by one argument.

**Portability, stated as a limit not a claim:** no `gawk`, `mawk`, `nawk` or `busybox` exists on this host,
so I could not measure a second implementation. POSIX's wording for `substr` with `m < 1` does not settle it.
That is itself worth the reviewer's attention: **a census that gates the round should not have a verdict that
may depend on which `awk` is installed.**

### Why the gate and its twelve mutants both missed it (`docs/06` §0)

The recogniser — the half that decides what *is* a citation — **is uncertified in every direction.** Four
mutations of that one line, each run against the whole `G-CIT` gate:

| mutation | `go test -tags gate ./gates/citation-routing/` |
|---|---|
| leading boundary check DELETED | `ok` |
| trailing boundary check DELETED | `ok` |
| **both** checks deleted | `ok` |
| the leading check **CORRECTED** (`start == 1 ||` guard) | `ok` |

Twelve arms and twelve recorded mutants cannot tell the correct census from one with no word-boundary rule at
all, in either direction.

**The structural reason is in the contract, and it is not carelessness.** §2 forbids writing a literal
id-shaped token anywhere in the unit — *"assemble id-shaped tokens at run time; never write one as a
literal"* — because `gates/*/CONTRACT.md` is inside the census's own scan window and a literal there would be
a real citation in the standing corpus. So every fixture id arrives as `+g+` or `%[1]s` **inside** a Go
string, and the idiomatic way to write that is with a prose lead-in. Every citation line in every arm:

```go
"carried forward from %[1]s\n"                                        // G-CIT-g, all nine admit forms
"an undeclared citation of `"+g+"` that has no row anywhere\n"        // G-CIT-b
"I am saying so now rather than leaving it for `"+g+"`.\n"            // G-CIT-a
"A later paragraph, written by someone else, cites `"+g+"` …\n"       // G-CIT-e
```

**Not one cited id in any of the twelve arms sits at column 1** — including `G-CIT-g`, the arm authored
specifically to vary the grammar across nine admit forms and five near-misses, whose every citation line
begins with the words *"carried forward from"*. **The rule that stops the gate citing itself is the same rule
that guarantees no arm ever tests the first column.** `24GATE-P5`'s law — *no mutant varies the grammar the
census matches, because every mutant is written by someone reading the extractor* — with a new mechanism: here
the *contract* fixes the grammar the fixtures can use, one axis before the extractor is even read.

### Blast radius — and the composite where BOTH mechanisms go green

Not live. The exposure is the next undeclared or unrouted citation written at column 1, and the consequence
is worse than a missed report, because the two mechanisms are not redundant at that position.

`G-CIT-e`'s own scenario — the PER-SITE scope, which the contract calls *"silent inheritance — the shape of
every scope defect this project has paid for"* — with the second, undeclared citation at column 1:

```
--- census (the builder-reachable mechanism, PER SITE) ---
CENSUS: cited=272 resolving=266 declared=1 violations=0        EXIT 0
--- G0.9 (the exam's own control, FILE granularity) ---
ok  superconductor/gates/D0

--- the same file, the same citation, indented by ONE SPACE ---
CENSUS: cited=272 resolving=266 declared=1 violations=1
```

**Both green.** `G0.9` admits it because one declaration anywhere in the file licenses the whole file; the
census — the mechanism that exists to be *stricter* than that — cannot see the line. Per-site scope, the
unit's actual added value over `G0.9`, is unenforced at column 1. One byte of leading whitespace is the
difference.

And where `G0.9` *does* backstop (a citation of an id with no row anywhere), the failure is `24TRIP-P20`'s own
disease with the polarity reversed: **the builder-reachable diagnostic — `just citations`, and the
abort-first census inside `just tripwire` — reports clean, while the exam reds.** The three-remedy help text
that the whole unit was built to deliver never prints, because the census exited 0.

### A second, latent instance of the same claim (recorded, NOT filed as a row)

The same "identical to `G0.9` by construction" sentence is false in the **window** as well as the token, in
the same forbidden direction. `find … -type f` does not match a symlink; `G0.9`'s `filepath.WalkDir` +
`os.ReadFile` follows one. Measured — a citation reachable only through a symlink whose target is outside the
root: census `violations=0` EXIT 0; `G0.9 FAILED`. **The live tree contains zero symlinks**, so reachability
is nil and this does not justify a builder cycle on its own; it is recorded here so the next pass does not
re-run it blind, and because it is evidence for the same fix property (3) below.

### The shape of the fix — properties for the reviewer to gate, never code

1. **A citation at the first byte of a line is a citation** — an arm whose fixture places a cited id at
   column 1 in **both** directions (admitted when declared, `UNROUTED` when not), and the same at the last
   byte of a line, which today works only by accident of the other `substr`.
2. **The recogniser must be certified.** A mutant that removes either half of the word-boundary check must
   red an arm. Today neither does, nor does removing both. An extractor no mutant can reach is `docs/04` #3
   one level below the verdict.
3. **The two "identical to `G0.9`" claims are checkable by execution, not by comment.** An arm that runs both
   extractors over one constructed tree and requires the token sets — and the file sets — to be **equal**, or
   at minimum requires every divergence to lie in the census-is-stricter direction the header asserts. Two
   hand-maintained implementations that must agree is the `24TRIP-P6` shape the unit's own contract invokes
   to refuse a registry file; the answer there was one copy, and where there cannot be one copy the answer is
   a gate that compares them.

---

## F2 — `G0.7`'s GREEN-CLAIM RULE KEYS ON THE PRINTING VERB'S POSITION, NOT ON THE CLAIM

`gates/D0/g07_tripwire_observation_test.go:528-531` (`handPrinted`) × `:463-472` (the `greenWord` rule it
gates) × `justfile` (the `tripwire` recipe's executed block).

### The property claimed

`24TRIP-P7`'s second half, in the gate's own words (`:456-462`): the `->` glyph rule *"keys on a formatting
convention rather than the claim … Two characters convert a caught forgery into an uncaught one. Judge the
CLAIM: **any** hand-printed line in the executed block carrying a green-word is asserting an observation."*

### The effect measured

`greenWord` is only consulted for lines `handPrinted` accepts, and `handPrinted` is an enumeration of two
verbs **at the start of the line**. Nine forged index lines fed to the real `executedBlockProblems`, all
carrying `green (n/n EXECUTED this round)` for a real `PROMPT-PROVE` §3 tripwire:

```
BASELINE bare echo (the caught shape)      problems=1   ← caught
one-line conditional echo                  problems=0
echo inside a one-line if                  problems=0
echo in a brace group                      problems=0
echo behind a leading redirect             problems=0
heredoc via cat                            problems=0
a here-string                              problems=0
printf via a variable-held line            problems=0
tee (caught — but only because the line happens to START with `echo `)
```

`[ "$det" -eq 0 ] && echo "…green…"` — nine characters — converts a caught forgery into an uncaught one.
That is the same sentence the gate writes about the rule this one replaced.

### The asymmetry worth naming

The rule as built binds honest prose maximally and forgeries minimally. It has one measured live instance,
and it is the honest direction: the `24TRIP-P20` landing put *"a summary it cannot make is not green"* — a
**negation**, help text, on its own `echo` — inside the executed block, red `G0.7` for four commits, made all
eight `g07-*` mutants `INCONCLUSIVE`, and reddened `G0.3c` behind them (`c2165f6f`, and the receptacle at
`gates/citation-routing/CONTRACT.md` §7). A forged green claim behind `[ x ] &&` costs nothing.

### Why the gate and its mutants missed it (`docs/06` §0)

All eight `g07-*` mutants were re-run at `df455de1` and certify `G0.7` (102/102 RED, 0 INCONCLUSIVE). None
varies the printing verb, because each is written by someone reading `handPrinted` — `24GATE-P5`'s law again,
in a second mechanism. The negative-control table has seven forged-line rows and every one of them begins
with `echo ` or `printf `.

### Blast radius, and the precedent that probably governs it

**Not live** — the justfile contains no heredoc and no one-line conditional echo, measured. The residual is
narrower than `24TRIP-P7`'s was: `G0.10`/`G0.13` now carry membership, so a forged line cannot substitute for
a **deleted** observation. What remains is a hand-printed green claim about anything `declaredIndex` does not
carry.

**Flagged rather than pressed:** `24TRIP-P7` and `24TRIP-P10` are both **RETIRED-MOOT (operator-authorised,
Dave, 2026-08-02)** on the grounds that the graded risk was the unmanned loop forging its own verification and
the acting agent is removed. This finding is in that class and would presumably inherit that disposition. It
is filed because the disposition is Dave's and because the honest-prose direction above is a cost the loop is
paying *today*, not a hypothetical — but it should not cost a builder cycle if the precedent applies.

### The shape of the fix — a property, not code

Judge the line's **effect**, not the verb that produces it: any line in the executed block that writes to
`stdout`/`stderr` by any means carries the rule, with `UNREACHABLE` the single carve-out — or, terminating
the enumeration entirely, **only the observer may print in the executed block**, which is what the block
already means and would make `handPrinted` unnecessary rather than incomplete.

---

## Tripwires (`PROMPT-PROVE` §3) — EXECUTED this pass, and a standing record CORRECTED

`just tripwire` at HEAD in a clean clone: **EXIT 0**, census ran FIRST and green (`cited=271 resolving=266
declared=0 violations=0`), clone clean afterwards.

| # | property | this pass |
|---|---|---|
| 1 | **the seal fails closed** | shipped family's refusal direction **GREEN by run** (`TestG_L23j_` 1/1, `TestG_L23m_` 3/3, `TestG_L23n_` 2/2, zeroize `TestG_L23p_` 2/2, `TestGPT[a-f]_` 6/6). EPHEMERAL twins **1 ran / 3 skipped** — screen locked, the SEP will not issue a key. **A SKIP IS NOT A PASS.** |
| 2 | **the sandbox denies network** | **PROVEN BY ENFORCEMENT.** `TestG12a_NetworkDeniedByEnforcement` — `=== RUN` … `--- PASS (0.08s)`, no skip. It stands up a live listener, **fatals if that listener is not reachable directly** (so denial cannot be confused with absence), then runs real Python through the production Runner and reads what the probe wrote. |
| 3 | **provenance never launders** | deterministic half `TestG12g` GREEN in the recipe; **tier half PROVEN LIVE** — `TestG13e_MlxLabelledSwapStillRefused` `--- PASS (1.94s)`. |
| 4 | **the record is append-only** | surface (`TestG22a`), EFFECT (`TestG22g`), tamper-EVIDENT DDL 5/5 (`TestG_L22h_`), reopen-carry unsealed + sealed — all GREEN by run. |
| 5 | **no unauthenticated file read on loopback** | `TestGStoreI_TraversalTagFailsClosed` GREEN by run. |

🚨 **CORRECTION TO A STANDING RECORD.** Tripwire #2 has been logged **unreachable-by-prover for ten
consecutive passes**, and passes 160 and 161 both wrote that it *"needs a hardware hour rather than another
log line."* **It needed one command.** It runs on this host, in 0.08s, by enforcement, with its own
anti-vacuity precondition. Tripwire #3's LIVE tier half is the same story at 1.94s.

**The method lesson, and it is about this role, not the recipe.** `just tripwire` parks both under *"TRIPWIRES
— unreachable-per-round (LIVE hardware / unbuilt)"* and **prints the exact command to run** underneath each.
That parking is honest — the default target cannot run `livegate`-tagged tests, so it must not claim them.
Ten passes copied the recipe's parking into the audit log instead of running the line it printed directly
beneath. **A tripwire marked unreachable BY THE RECIPE is not thereby unreachable BY THE PROVER**, and the
prover is the one role whose whole warrant is measuring what the loop only asserts. `PROMPT-PROVE` §3's
staleness rule fired correctly — *"a tripwire unreachable for many passes is itself a finding"* — and the
finding turned out to be about the auditor.

Not attempted: the EPHEMERAL seal twins (SE entitlement, screen locked) and the four remaining LIVE/hardware
lines (`TestGOprtA`, `TestGProvA/B/C`, `TestGOPRTb/b2` — resident embedder / hdiutil seal).

---

## §4b — the intent pass

`docs/00-PRODUCT.md` **re-read from the file, first, before judging anything.** My working summary and the
file agree: one air-gapped MacBook, three verbs (ANSWER / REPORT / COMPUTE), *"Everything else in this
platform exists to make those three trustworthy"*, provenance classes never launder, crypto-shred under one
key, *"the system reports its own truth … no hand-maintained status ledger."* **No self-drift to record.**

`24INTENT-Q7` **NOT re-filed.** Its standing observation — that pass after pass produces findings entirely
about the exam and the method rather than the product — holds for a sixth: `F1` and `F2` are both
exam-integrity, and this delta carries no product code. But it is **partly discharged by execution rather
than by another log line this pass**: two `docs/00` §2/§3 product invariants — the COMPUTE sandbox's network
denial and provenance-never-launders across tiers — were proven **by enforcement on real hardware** for the
first time in eleven passes, and the reason they had not been was the auditor's, not the product's.

`24TRIP-P20`'s justification chain, traced as §4b requires: it reaches `docs/00` §3 (*"the system reports its
own truth"*) only through the loop's own routing apparatus, which is loop-introduced. That is the same chain
`24GATE-P1`/`P2`/`P4`/`P5` and `24LEDGER-P2` already sit on and it is Dave's fork, not a new question.

---

## Probe classes run this pass

Named so a drop in coverage is visible rather than silent (`PROMPT-PROVE` §2).

1. **Two-implementations-one-set, executed and diffed** — reimplement both scanners byte-for-byte and compare
   the SETS over the live corpus, rather than reading the two sources for agreement. **[produced F1]**
2. **Position as a grammar axis** — where a mechanism has been probed for what a token *is*, probe **where it
   sits**: first byte, last byte, only occurrence on the line. [NEW; the axis `G-CIT-g` did not have]
3. **Certify-the-certifier by mutation from outside** — mutate the unit under test in all directions
   (defect, and **the correct fix**) and ask whether the accepted gate can tell them apart. **[F1]**
4. **Fixture-grammar archaeology** — read what the arms' fixtures *can* express, and find the axis the
   contract's own authoring rule forbids them from varying. [NEW; it is the structural cause of F1]
5. **Enumeration-behind-a-generalisation** — a rule sold as judging a CLASS, gated by an enumeration one
   level down (here, two printing verbs at line start). **[F2]** (`prover-pass155`'s law, on a new axis)
6. **Contract-sentence verification** — run each sentence a unit writes about itself. Falsified: *"the
   stricter of the two"*, *"the id shape is `G0.9`s, character for character"*, *"the window identical to
   `G0.9`s"*.
7. **Window enumeration by file TYPE, not extension** — symlinks, unreadable files, and what each walker does
   with them.
8. **Tripwire execution — including the lines the recipe itself parks.** [NEW as a discipline; it is what
   corrected the ten-pass record above]

**Cleared — probes that did NOT break the unit, recorded so the next pass does not re-run them blind:**

- **The two ledger-row parsers agree exactly on the live ledger.** Reimplemented both (`G0.9`'s
  `strings.Trim`/`≥3 cells`/no-shape-check vs the census's `gsub`/`^IDRE$`) and diffed: **273 census rows,
  273 id-shaped `G0.9` rows, 0 divergences in either direction.** They *can* diverge — a 2-cell pipe line is
  a row to the census and not to `G0.9`; internal spaces or backticks (`| 24X - P1 |`) likewise — but no such
  line exists in `OPEN-FINDINGS.md`. Latent, not reachable today.
- **The census fails closed on its own machinery**: absent/unreadable script → non-zero → the tripwire
  aborts; `find` losing its input trips the `cited < 20` floor (exit 2, no summary line). The `$?` capture
  after the `if/fi` in both the `citations` and `tripwire` recipes is correct.
- **`COLLIDES` does not depend on the broken recogniser** (it is emitted from the declaration map), so
  property (ii) — *a row filed later may not silently satisfy a declaration* — holds at column 1 too.
- **`readdecl` is stricter than `G0.9`'s regex in all three axes I could vary** (mismatched backticks; a
  second marker later on the same line; a marker with no id-shaped token) — all in the permitted direction.
- **`idsOn`'s multi-match index arithmetic is correct** across three iterations; the trailing word-boundary
  check is correct at end-of-line. The defect is the leading side alone.
- **`G0.7`'s comment-skip is deliberate, not an accident.** The builder's new comment at `c2165f6f` survives
  because `executedBlockProblems` skips `#`-prefixed lines by design (`:419`), not because of the
  case-sensitivity carve-out. The fix does not survive by the accident it dodged.
- **The floors are a long way from the corpus** — `cited ≥ 20` against a live 271, `rows ≥ 50` against 273.
  They catch catastrophic blindness, not partial. Recorded as a distance, not filed: the numbers are frozen
  in the contract and `24GATE-P1`/`P2` already own the "signal nobody reads" question.

**Not run:** tree-wide `just mutants` / `just gates` (carried; `24GATE-P1`/`P2` are the open rows); the
EPHEMERAL seal twins and the four hardware LIVE lines above.
