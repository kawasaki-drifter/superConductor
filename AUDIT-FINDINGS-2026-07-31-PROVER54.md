# PROVER PASS 54 — HEAD `7753bac9`, 2026-07-31

**Base for comparison:** pass 53 at `b495aacb`. **Range `b495aacb..7753bac9`** — the reviewer's `G0.3i`/`G0.3j`/
`G0.3k` (the gates for `24MUT-P10`/`24MUT-P11`/`24MUT-P6`) and the builder's r19, which landed all three fixes.

**The whole executable delta is `scripts/mutants.sh` plus three new `gates/D0` files and one re-authored L2.3
mutant pair.** Zero production Go for the fourth pass running. So this pass went at the round's own subject:
**three findings were fixed; the question a fix-round cannot ask itself is whether the fix reaches every route
the defect lives on.** Two of the three do. One does not, and the same granularity error is sitting one layer
up, in the tripwire index, where nobody has looked.

**Everything below was RUN, in a disposable `/tmp/pv54` clone, on committed trees.**

---

## 1. `24MUT-P12` (MED) — the `24MUT-P11` fix landed on the route the ledger does not read

### Where

`scripts/mutants.sh:690` (`printf '%s\n' "${t}" | grep -Eq "${p%%/*}"` — the per-GATE rule's pattern match,
**unchanged by this round**) × `:1292-1327` (the new transcript check, `apply_one`) × `justfile:74-86` (the
`mutants:` target — `--verify-coverage` and nothing else) × `gates/D0/g03j_certifies_what_it_reddens_test.go:53-57`
(the composition argument) × `PROMPT-REVIEW.md:71` (`--apply-all gates/<unit>`) × `scripts/mutants.sh:1061-1066`
(livegate mutants are DEFERRED in CI mode).

### The property claimed

`24MUT-P11`'s fix property: *a mutant certifies the gates it makes red.* The finding offered two forms and the
round chose (b) — read the `-v` transcript in `apply_one` and certify only PASS → FAIL. `G0.3j` requires (b) and
explicitly declines to touch the coverage side, at `:53-57`:

> *"WHAT THE COVERAGE SIDE DOES ABOUT IT: nothing, deliberately… once the runner refuses to credit a gate it
> left green, the `.gate` pattern gets narrowed to the gate it really reddens, and the narrowed pattern makes the
> other gate reach `MISSING`… The two findings compose; neither needs the other's mechanism."*

That is a **composition argument**, and its first link is *the runner refuses*. This section tests that link.

### The effect measured

**The two routes give opposite verdicts on byte-identical input.** I restored the pre-fix L2.3 state in the clone
(`g-l23p-present-key-reads-absent.gate` back to the bare family prefix `TestG_L23p_`, the new `g-l23p2` pair
removed) and committed it, then ran both routes against it.

`--apply` — the route the round fixed:

```
g-l23p-present-key-reads-absent.sh: NOT CERTIFIED — TestG_L23p_ANeverMintedTagIsAbsentWithoutError
       was GREEN before this mutation and is GREEN (or SKIPPED) under it, while other gates
       its `-run` pattern selects went red. … for the gate above this mutant is VACUOUS and the
       pass may not count it.
```

`--verify-coverage gates/L2.3` — the route `just mutants` runs, on the same commit:

```
all 18 recorded mutant(s) in gates/L2.3 still apply
MISSING mutants for: TestG_L23b_… TestG_L23c_… TestG_L23d_… TestG_L23e_… TestG_L23f_… TestG_L23g_…
                     TestG_L23h_… TestG_L23i_… TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob
RC=0
```

**Nine MISSING, and `TestG_L23p_ANeverMintedTagIsAbsentWithoutError` is not among them.** The gate the runner
had just refused to certify reads COVERED.

**The control pins it to the pattern and nothing else.** Same tree, same mutant, same production code; the only
edit is the `.gate` file's contents:

| `.gate` contents | `--verify-coverage gates/L2.3` MISSING count | is `…ANeverMintedTag…` listed? |
|---|---|---|
| `TestG_L23p_PresenceAndAbsenceAreDistinguished` (narrow, as shipped) | 10 | **YES** |
| `TestG_L23p_` (wide, pre-fix) | 9 | **NO** |

**Deleting characters from a `.gate` file moves a gate out of the MISSING set.** No mutant is written, nothing is
certified, and the figure this project's standing instruction says to diff improves by one.

### Why the gate and its mutant both missed it

`G0.3j`'s two arms both drive `--apply-all` (`:160`, `:198`). Neither drives `--verify-coverage`. The finding's
own requested anti-vacuity arm was phrased as a **coverage** claim — *"a synthetic two-gate unit with one mutant
reding only the first must not report the second **covered**"* — and the delivered gate observes the apply route
instead. The round is internally consistent: it chose fix (b), gated fix (b), and measured fix (b).

The composition argument is what carries the coverage side, and it is **a ritual, not a mechanism**:

- `justfile:74-86` is the only automated invocation of `mutants.sh` in the repo, and it runs `--verify-coverage`
  per directory. **No `just` target runs `--apply-all` at all.** The refusal fires only when a human types it.
- `PROMPT-REVIEW.md:71` does mandate `sh scripts/mutants.sh --apply-all gates/<unit>` at acceptance, so for a
  deterministic unit the link genuinely closes — at acceptance, for that unit, once.
- **For a `livegate` unit it never closes.** `--apply-all` DEFERS livegate mutants (`:1061-1066`); only
  `--apply-live`, on the box with Ollama, reaches them. Per this project's entire automated history the LIVE arms
  are unreachable-by-prover.

### Reachability / blast radius — measured, and it demotes this row

I ran my own census with a `go/parser` oracle over every gate directory (**431 `.gate` files with a runnable
`.sh`, 372 top-level gates, 54 dirs**):

- **425 of 431 patterns are exactly a gate name.** The reviewer convention is strong.
- 5 of the remaining 6 are `gates/compute`'s `TestCompute$` — anchored, selecting exactly one.
- **Exactly one pattern tree-wide selects more than one gate:** `gates/L1.3/mutants/g13c-refuse-all.gate`'s
  alternation `TestG13a_LiveAskReturnsGroundedAnswer|TestG13c_GenuineModelServes`.
- Both gates it selects are declared in `g13_live_serving_test.go`, which is `//go:build livegate`, and that
  alternation is **their only covering evidence**.

So the one surviving instance sits precisely where the compensating link is deferred to hardware. The claim that
it reddens both gates — asserted in `g03j`'s own header, *"gates/L1.3's refuse-all mutant says so on purpose"* —
has never been executed by any automated pass and cannot be executed here.

**I graded this HIGH on the structural argument and the census demoted it to MED**, which is recorded because
the opposite was available and would have been wrong. Nothing is mis-certified in the tree today. What is open is
a regression channel: the natural way to write a `.gate` is a prefix, `TestG_L23p_` *was* written that way by a
reviewer three days ago, and the check that would have caught it statically — fix shape (a) — was declined in
favour of one that runs on a route `just mutants` never takes.

### Shape of the fix (property, not code)

*The route that decides coverage must decide it at the granularity the certification route decides it at.* Two
observable forms, reviewer's choice, and both are cheap because neither runs a gate:

1. **`verify_coverage` requires a `.gate` pattern to resolve to exactly one gate**, with an explicit opt-out for
   a mutant that genuinely reds several (`g13c` declares one, and the declaration is the evidence). This is the
   shape `24MUT-P11` offered as (a) and `G0.3j` correctly refused *as a substitute for* (b) — it is not the same
   thing as refusing it *alongside* (b), and (b) does not cover this route.
2. **Or: the certification verdict is persisted where the coverage route can read it** — a mutant that
   `apply_one` last refused as NOT CERTIFIED for gate G stops counting as evidence for G.

**Anti-vacuity arm, the one this round did not write:** the synthetic two-gate unit `G0.3j` already builds, with
one mutant reding only the first, must report the second **MISSING from `--verify-coverage`** — and must red on
today's code. The control is the narrowed pattern, which already reports it. A second control is `g13c`'s
declared multi-gate alternation, which must stay covered.

---

## 2. `24TRIP-P13` (MED) — the tripwire index declares teeth per LINE, and a line can select six gates

### Where

`justfile:392-394` (the `zeroize-observes-the-key-is-GONE` line: `--want 2 --run 'TestG_L23p_' --teeth
'g-l23p-present-key-reads-absent'`) × `justfile:350-351` (`seal-persistent-loader-fails-closed`: `--want 2`, **no
`--teeth` at all**) × `gates/D0/g08_tripwire_teeth_test.go:52` (`TestG08_IndexTeethResolveToRunnableMutants`) ×
`:6` (the index's own claim) × `scripts/tripwire-observe.sh:143` (`line="${line}  [${teeth}]"`).

### The property claimed

`G0.8`'s header quotes the index verbatim: *"A bracketed [name] in the index below is the mutant that proves the
line has teeth."* `G0.8` checks that claim **in both directions** — a named mutant must resolve to a runnable
`.sh`+`.gate` pair, and a line carrying the `NO RUNNABLE MUTANT` marker must be telling the truth.

That is a claim about a **line**. A line's `--run` is a `-run` pattern, and a `-run` pattern selects gates.

### The effect measured

Census of every `obs` line in the `tripwire` recipe, `--run` resolved against the package's real top-level gates
with a `go/parser` oracle, teeth taken verbatim from `just tripwire`'s own output this pass:

| tripwire line | gates selected | teeth named | gates whose own mutant the index does not name |
|---|---|---|---|
| `record-tamper-EVIDENT (DDL)` | 5 | prose-only marker (`24MUT-P3`) | 0 — all five genuinely have none, and all five are in the MISSING set. **Honest.** |
| `seal-persistent-fails-closed (§3 #1)` | 3 | 1 | 1 (`…ForeignBlob` has `g-l23m-persistent-unseal-degrades-to-open`; `…EmptyBlob` has none and is in MISSING) |
| `seal-persistent-loader-fails-closed (§3 #1)` | 2 | **0** | **2** (both have their own mutant; the line names neither and carries no marker) |
| `zeroize-observes-the-key-is-GONE (§3 #1)` | 2 | 1 | **1** — and see below |
| `zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1)` | 6 | 1 | 5 (seven mutants exist across the six gates) |

**Five §3 tripwire lines select 18 gates between them and name 3 teeth.** Twelve of those gates have a mutant of
their own that the index does not mention. `just tripwire` prints each line as `green (N/N EXECUTED this round)`
with a single bracket.

**The sharpest instance was created by this round.** `justfile:394` names
`g-l23p-present-key-reads-absent` as the teeth for a line that runs `TestG_L23p_` — both gates, `--want 2`.
Commit `b0c56b3d` **narrowed that mutant's `.gate` to a single gate precisely because it does not redden the
second one**, and authored `g-l23p2-absent-reads-present` for the gate it leaves green. The justfile line was not
updated. Measured directly, on the pre-fix wide pattern, the runner says so itself: *"NOT CERTIFIED —
TestG_L23p_ANeverMintedTagIsAbsentWithoutError was GREEN before this mutation and is GREEN … under it."*

So the index's teeth claim for a §3 tripwire is, as of this round, **false by the round's own measurement**, and
`G0.8` passes because the named mutant still resolves to a runnable pair.

### Why the gate and its mutant both missed it

`G0.8` observes **resolution**, not **redness**, and resolution is a fact about a filename. This is verbatim
`24MUT-P11`'s structure — *pattern arity is a fact about a filename; redness is the property* — living one layer
up, in the mechanism that certifies the tripwires rather than the one that certifies the gates.

And its asymmetry is verbatim `24MUT-P10`'s. `G0.8` is fail-safe for a **named** tooth that does not exist and
fail-**open** for a tooth that is never named: `teethSpecs` (`:129`) produces no spec for a line with no `--teeth`
and no bracket, so `seal-persistent-loader-fails-closed` — two gates, §3 — is outside `G0.8`'s reach entirely. A
genuinely toothless line and a well-covered undeclared one are indistinguishable in the output. `24MUT-P3`
introduced the explicit `NO RUNNABLE MUTANT` marker so that absence would be *declared*; nothing requires the
declaration.

### Reachability / blast radius

**No property is silently uncertified by this today** — I checked, and that is why this is MED and not HIGH.
Post-fix `verify_coverage` reports the per-gate truth honestly: every gate in the table above with no naming
mutant does appear in a `MISSING` line. The defect is in the **index's claim**, which is the artefact a reader of
`just tripwire` trusts and the artefact `docs/06`/§3 treats as the standing evidence that the unrecoverable
properties have teeth. The blast radius is the five §3 lines above, four of them in the seal/zeroize family.

Distinct from `24TRIP-P12`, which is about a marking's stated **reason** going stale on a single-gate line; this
is about **arity** — the claim is per-line and the property is per-gate.

### Shape of the fix (property, not code)

*A tripwire's teeth are declared per gate it observes, not per line.* Observable form: for each `obs` line, every
gate its `--run` selects either names a runnable mutant in `--teeth` or carries an explicit per-gate
`NO RUNNABLE MUTANT` marker; `--want N` with fewer than N accounted-for gates reds. The mutant: delete one name
from a multi-gate line's `--teeth` and require `G0.8` to red. The control — and it matters, because a guard that
flags everything is this project's twice-shipped failure — is `record-tamper-EVIDENT`, which honestly declares
prose-only teeth for all five of its gates and must stay green.

---

## 3. CLEARED — what I could not break

Recorded so the next prover does not re-run these blind.

- **C1 — the `24MUT-P6` anchor fix is sound, under my own oracle, not the builder's.** I wrote an independent
  `go/parser` census (top-level `FuncDecl`, `Recv == nil`, name prefixed `Test`) and diffed it against
  `gate_tests` extracted from `mutants.sh` and run standalone over all **156** gate files: **372 names, 372
  names, byte-identical, zero disagreement.** The widening added no phantom, which is the direction a widening
  fails in.
- **C2 — the residual the builder recorded is real, and it is in the fail-open direction.** Measured: for
  `func\nTestSplitDecl(t *testing.T)`, `go/parser` and `go test -list` both return it, `gate_tests` does not. In a
  file with sibling gates `ngates` is non-zero so the refusal never fires and the gate reads COVERED. **Already
  routed as `H-r19-4`**; I add only that no gate file in the tree contains one today (checked all 156).
- **C3 — the baseline cache is keyed on the pattern.** My first hypothesis against the new certification code was
  that `base_green` could be served from a different `-run` pattern's transcript, making the PASS→FAIL comparison
  apples-to-oranges. `:1120` includes `${pattern}` in the key alongside `${gate_pkg}`, `${run_tags}` and
  `${pre_sig}`. Not a defect.
- **C4 — the transcript parser cannot currently be poisoned from column 0.** `post_red`/`post_live`/`base_green`
  parse `^--- PASS:`/`^--- FAIL:`/`^--- SKIP:` unindented, and a test's own `fmt.Print`/`os.Stdout` writes land
  unindented too — so a gate that streams a nested `go test -v` transcript would inject foreign names into the
  certification set. `gates/D0` runs the runner over synthetic units and is where this would bite. Grepped all
  gate `_test.go` files tree-wide: the only `fmt.Print`/`os.Stdout` is in
  `gates/D0/testdata/observer/observer_fixture_test.go`, a fixture. **Latent, not live** — recorded, not filed.
- **C5 — the `ngates == 0` carve-out added this round is not reachable in the tree.** It reads COVERED for a
  one-gate-file directory whose file declares no enumerable gate. Only one gate file tree-wide declares zero
  top-level tests, `gates/L2.3/g_l23i_helper_test.go`, and its directory holds fifteen — so `gate_count -eq 1`
  is false and the carve-out does not apply to it.
- **C6 — `G0.3i`/`G0.3j`/`G0.3k` are genuinely green at HEAD.** Run independently before filing against this
  unit: 7/7 PASS, `ok superconductor/gates/D0 6.361s`, RC=0.
- **C7 — the eight `24MUT-P10` gates are now reported.** Confirmed by the L2.3 measurement above, which lists
  `TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob` and the rest honestly.

---

## 4. TRIPWIRES (§3)

`just tripwire` executed in the clone at HEAD. **The deterministic subset is GREEN**, 26 lines.

- **No unauthenticated file read** — `gates/STORE` `TestGStoreI_TraversalTagFailsClosed`, green, teeth applied.
  **`24SEC-2` remains open and load-bearing under it.**
- **Record is append-only** — surface and EFFECT arms both green; the tamper-evident (DDL) arm green 5/5 with
  **prose-only teeth**, honestly marked (`24MUT-P3`), all five gates in the MISSING set.
- **Provenance never launders** — `TestG12g_SandboxProvenanceIsComputedOnly` green, teeth applied.
- **Sandbox denies network / read contained** — `TestG12j` green; `24TRIP-P12` still stands against its marking.
- **The seal fails closed** — the persistent family (`L23j`/`L23m`/`L23n`/`L23p`) green. **The EPHEMERAL SE twins
  are UNREACHABLE-THIS-ROUND**: 1 ran, 3 skipped of 4 declared — *"the screen is LOCKED — the SEP will not issue
  a key"*. A SKIP is not a pass, and the runner says so.
- **Unreachable-by-prover, as for this loop's entire automated history:** the LIVE seal/SE twins, sandbox
  enforcement on real hardware, `G13e`, and — new this pass and directly relevant to §1 — **`g13c-refuse-all`,
  the tree's only multi-gate `.gate`, whose claim to redden both `TestG13a` and `TestG13c` has never been
  executed.** The standing staleness finding stands.

---

## 5. §4b — NOT RUN THIS PASS, deliberately

Pass 53 ran it one commit range ago, re-read `docs/00` from the file first, found no drift in its own working
summary, and produced no new row; `24PLAN-P1` stands. The delta since is three gate files and one instrument
change. Re-running it here would measure the same thing twice inside one day, which is exactly the error
`24PLAN-P1`'s own instrument corrects (**measure a drift hypothesis per DAY, not per context window**). Next
§4b is owed on the next pass that follows a production-Go change or a whole-tier landing.

---

## 6. Probe classes run this pass

**NEW:**

- **Ask which ROUTES a fix reaches, then check whether the route that REPORTS is one of them.** A finding names
  its sites; diff the sites the finding named against the sites the fix touched. `24MUT-P11` led with `:615` and
  the fix landed at `:1266+`; `:615` is untouched and still decides.
- **Test a composition argument by testing its FIRST LINK.** When a fix declines to cover a route because
  "the other mechanism forces the correction", the argument is only as good as whether that mechanism executes.
  Grep the justfile for the invocation. Here: no automated route runs it at all, and for livegate it is deferred.
- **Take the fixed defect's SHAPE and search one layer up.** `24MUT-P10` (report-vs-decide granularity) and
  `24MUT-P11` (pattern-vs-gate) were fixed in the coverage instrument; both are intact in the tripwire index,
  which is the higher-assurance mechanism. A fix at one site is a hypothesis about a class.
- **Resolve every `--run`/`-run` selector in a declaration file against the real gate set** and tabulate
  selected-vs-declared. It turns a prose index into a coverage matrix.
- **Two routes, one input, diff the verdicts.** Reproduce the pre-fix artefact on a committed tree and run every
  route that consumes it; disagreement is the finding and needs no theory.

**REPEATED:** independent `go/parser` oracle rather than the instrument under audit · reproduce PRE-FIX code
inline as a control arm · one-byte control to pin a verdict to a single cause · committed-tree discipline before
any `--verify-*` · disposable `/tmp` clone · tripwire execution · grade by MEASURING the reach, and record when
the measurement demotes your own row.

**NOT RUN, named:**

- **`--apply-all` tree-wide.** I ran `--apply` on one mutant and `--verify-coverage` on one unit. A full pass
  costs minutes per unit and the round's own r19 report covers it.
- **The `apply_one` panic/abort direction.** The new rule takes positive evidence on both sides, so a mutation
  that aborts the test binary after gate A fails leaves gate B with no result line and B is silently credited.
  Reachable only through a multi-select pattern, so it composes with §1's population of one, and that one is
  livegate. Named, not measured.
- The other four multi-gate tripwire lines were counted, **not graded** — I measured that their gates have
  mutants, not that those mutants redden them.
- `24SCRATCH-P1`'s cross-uid read — **THIRTEENTH** pass. A missing capability, not a to-do.
- The LIVE seal/SE twins, sandbox arm, `G13e`, six of eight `24TRIP-P11` entries, `gates/D0` under
  `--apply-live`, the `g13c` alternation.
- The pass-49/50/52 rows, **deliberately** — production Go is byte-identical since `111fcac7`.
- Tree-wide `just gates`/`just mutants`: the reviewer ran both across this range and r19 reports the coverage
  delta (33 → 41 reported, the eight `24MUT-P10` named). I verified the three new gates and the L2.3 unit
  directly instead.
