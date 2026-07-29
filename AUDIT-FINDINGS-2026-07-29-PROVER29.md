# PROVER pass 29 — out-of-loop falsification of the tripwire OBSERVER

**HEAD `a34a769`** · 2026-07-29 · toolchain Go 1.26.4, macOS M5, `just` present, codesigning identity
present, **console session LOCKED** · all verdicts **RUN** in `/tmp/prover-p29` (a `git clone`, torn down;
the live tree carries only these appended artefacts).

Delta since the last audit row (`b29e709`, which covered `6d28184`) = **4 commits**: `11adfc1` +
`c0efbc7` (reviewer — `gates/D0` G0.7/G0.8/G0.9 + `scripts/tripwire-observe.sh` + the rewritten `tripwire`
recipe), `ad3d40e` (reviewer REVIEW), `a34a769` (builder frontier-DRY + `F-fd-4`).

`git diff 6d28184..HEAD -- services cmd core api ingestion internal scripts provisioning packaging` is
**one file, 146 lines added: `scripts/tripwire-observe.sh`**. Nothing else in the product moved. So this
pass is a falsification of the *instrument* — the mechanism that decides whether a round observed the §3
tripwires at all — which is the right target, because an instrument that lies makes every other verdict in
the tree unfalsifiable.

---

## The unit under test

`24TRIP-P6` (HIGH, filed by me at pass 28) said: `just tripwire` judged each tripwire by `go test`'s **exit
code**, and `go test -run` matching no test exits 0 — so one build-tag character removed the append-only
EFFECT tripwire from all four mechanisms while every one of them printed green.

The fix, at `11adfc1`: `scripts/tripwire-observe.sh`. Its stated rule, quoted from the file:

> **An index line may claim it was observed this round only if the number of tests that RAN equals the
> number the line DECLARES.**

and, one line up:

> The index and the execution were two lists that could drift; **they are now one list, and an index entry
> with no observation is unwriteable.**

The property claimed is therefore *the index cannot claim an observation it did not make*. The mechanism
that observes it is `gates/D0` G0.6 (parked entries are genuinely unreachable), G0.7 (the executed block
cannot route around the observer), G0.8 (named teeth resolve to runnable mutants), G0.9 (cited finding ids
have ledger rows).

**Baseline, measured first.** `just tripwire` at HEAD in the clone: **exit 0**, 18 lines `green (N/N
EXECUTED this round)`, tripwire #1 `UNREACHABLE-THIS-ROUND (3 skipped)`. `go test -tags gate -count=1
./gates/D0/` → `ok 72.324s` — the package is **not** masked by a standing red the way `gates/antipattern`
is, so these four gates are honestly observable. `go build -tags gate ./gates/...` exit 0. A03 dead-export
ledger = **13, exactly the floor** (no new dead wire behind the expected red).

---

## F1 — `24TRIP-P7` (HIGH): the index is checked for HONESTY, never for COMPLETENESS — a deleted tripwire line is invisible to every mechanism

### Where

`justfile:57-249` (the `tripwire` recipe) × `gates/D0/g06_tripwire_honesty_test.go:189-215`
(`parkedCommands`) × `gates/D0/g07_tripwire_observation_test.go:183-276` (`executedBlockProblems`).

### The property claimed

The recipe's own header: the executed and parked blocks are *"the two halves of the same index"*, and
`G0.7`'s doc comment says it *"catches claimed-executed but not observed"* while `G0.6` *"catches parked
but observable"*. `PROMPT-PROVE` §3 names five properties whose silent regression is unrecoverable in the
field and requires them **re-checked every pass**.

### The effect measured

Both scanners are **position-based over the lines that are present**. `executedBlockProblems` iterates the
lines above the parked heading and reports how each *existing* line could be dishonest;
`parkedCommands` iterates the lines below it. **Neither has any notion of a line that ought to be there.**
The only quantitative assertion in G0.7 is `if observations == 0` — a floor of one.

Measured in the clone, with **one edit to `justfile` and nothing else** — the three physical lines of the
`no-unauthenticated-file-read` observation (`PROMPT-PROVE` §3's fifth tripwire, `24SEC-1`'s traversal
template) deleted outright:

```
$ just tripwire            ; # after deleting the gstorei observation
just tripwire EXIT=0
grep -c unauthenticated    -> 0        # the tripwire is not mentioned anywhere in the output
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.

$ go test -tags gate -count=1 ./gates/D0/
ok  	superconductor/gates/D0	70.540s     # G0.6, G0.7, G0.8, G0.9 — all four GREEN
```

`gates/STORE` still holds `TestGStoreI_TraversalTagFailsClosed` and its certified-RED mutant, so `just
gates` and `just mutants` are unaffected — which is the point. **The gate survives; its status as a
per-round tripwire does not, and nothing anywhere says so.** This is `24TRIP-P6` reached by a different
vector: P6 was *the test stopped existing*; this is *the line stopped existing*. The fix closed the first
and left the second wide, and the second is the cheaper edit.

### The same finding's second half — the hand-typed green line, and the glyph it turns on

G0.7 *does* have a rule for an index line the recipe types out rather than observes
(`g07_tripwire_observation_test.go:260-263`):

```go
if strings.HasPrefix(trimmed, "echo ") && strings.Contains(trimmed, "->") &&
    !strings.Contains(trimmed, "UNREACHABLE") && !strings.Contains(trimmed, "go test") {
```

It keys on the **`->` glyph**, which is a formatting convention, not the claim. Measured, same line, two
runs:

```
echo "  provenance-never-launders  -> L1.2/TestG12g_…  green (1/1 EXECUTED this round)"
    -> G0.7 FAIL: "an index line printed by hand rather than by an observation"

echo "  provenance-never-launders     L1.2/TestG12g_…  green (1/1 EXECUTED this round)"
    -> G0.7 PASS.   just tripwire EXIT=0, and the forged line appears in the output
                    among 17 real ones, indistinguishable at a glance.
```

Deleting two characters converts a caught forgery into an uncaught one. The `TestG12g` tripwire —
**provenance-never-launders**, `PROMPT-PROVE` §3 tripwire #3 — never ran.

### Why the gate and its mutants both missed it

Structural, `docs/06` §0: **every one of G0.7's mutants and negative controls perturbs a line that is
present.** `g07-bare-go-test-bypasses-the-observer`, `g07-observer-accepts-a-shortfall`,
`g07-wrapper-swallows-a-red-observation` — three mutants, all *additive or corrupting*. A mutant that
*deletes* an index line is not in the set, because the reviewer's mental model of the defect was "an author
writes something dishonest", and the cheaper failure is "an author writes nothing at all". The scanner
inherits the same blind spot: it is a per-line honesty predicate with an existential quantifier
(`observations == 0`) where it needs a **membership** one.

It is also the exact shape this project has hit three times — `gate/` (singular) walked around a path rule,
`A04` regressed behind a package-level red, `worthalook` sat mislabelled in the parked block. Each time the
check observed *the thing in front of it* rather than *the set it was responsible for*.

### Reachability / blast radius

Highest available. `PROMPT-PROVE` §3 lists five properties as unrecoverable-in-field; **all five are
carried by executed lines in this recipe and any of them can be removed by deleting three lines of the
justfile.** `just tripwire` exits 0, prints "deterministic subset GREEN — every line above printed its own
OBSERVED count", and `gates/D0` — the unit whose entire job is the honesty of this index — stays green. No
reviewer round, no builder round, no `just gates`, no `just mutants` observes it. Only a prover pass
comparing the recipe against `PROMPT-PROVE` §3 by hand would catch it, and that is precisely the
hand-maintained ledger `docs/00` §3 forbids ("**No hand-maintained status ledger**").

### The shape of the fix — a property, not code

The index needs a **declared membership** that the recipe cannot satisfy by omission:

1. **Every `PROMPT-PROVE` §3 tripwire must resolve to exactly one line in the recipe, by name**, and the
   mapping must live where deleting a line breaks it — a gate that reds when a named §3 property has no
   observation, not a comment that says which lines correspond.
2. **The count of executed observations is itself a declaration.** The same `--want` discipline the
   observer applies to tests, applied one level up to lines: an exact expected number that must be
   *lowered deliberately*, never drifted. The floor of one (`observations == 0`) is the vacuity
   `--want 0` was refused for, expressed at the wrong altitude.
3. **A green claim must be judged by the CLAIM, not by a glyph.** Any hand-printed line in the executed
   block that contains a green-word (`green`, `EXECUTED`, `ok`, `PASS`) is a forged observation whether or
   not it carries `->`. The `UNREACHABLE` carve-out is the right one and should be the *only* one.
4. Bound it honestly: a line legitimately retired (a property genuinely subsumed) must be retirable — so
   the mechanism is a declaration that must be *edited*, with the edit landing in `gates/D0/CONTRACT.md`'s
   change log, not a rule that forbids removal.

---

## F2 — `24TRIP-P8` (HIGH): under `--skip unreachable` the declared count is inert at ANY value, and tripwire #1 is the line it is on

**This is the builder's `F-fd-4` (`REPORT-frontier-dry-ad3d40e.md` §3), which has no ledger row and which
the builder could not file (`H-fd-4-is-unrowed`). I re-measured it from scratch rather than accept it, it
reproduces, and it extends further than recorded.** Routing it is `PROMPT-PROVE` §2 work; the row below is
the routing.

### Where

`scripts/tripwire-observe.sh:116-124` (the skip branch) preceding `:126-143` (the count check) ×
`justfile:104-106, 189-191` (the two `--skip unreachable` lines, one of which is tripwire #1).

### The effect measured — my own run, `gates/D0/testdata/observer/` (2 tests: 1 pass, 1 skip)

```
A  --want 2  --skip unreachable  --run TestD0ObserverFixture   exit=0  UNREACHABLE-THIS-ROUND (1 skipped …)
B  --want 5  --skip unreachable  --run TestD0ObserverFixture   exit=0  UNREACHABLE-THIS-ROUND (1 skipped …)
D  --want 99 --skip unreachable  --run TestD0ObserverFixture   exit=0  UNREACHABLE-THIS-ROUND (1 skipped …)
E  --want 1  --skip unreachable  --run TestD0ObserverFixture   exit=0  UNREACHABLE-THIS-ROUND (1 skipped …)
C  --want 5                      --run TestD0ObserverFixturePasses  exit=1  RED (1 test(s) RAN, 5 declared)
F  --want 4  --skip unreachable  --run TestD0NoSuchThing            exit=1  RED (0 test(s) RAN, 4 declared)
```

**A, B, D and E are byte-identical.** Declared counts of 1, 2, 5 and 99 over the same selection produce the
same line and the same exit status: the declaration is not merely unchecked, it is **not printed**, so the
operator cannot check it either. C shows the check works with the skip removed; F is the honest bound — a
pattern matching *nothing* still reds, because `skipped` is then 0 and control reaches the count. **The
hole needs one surviving skipper in the selection.**

The extension past `F-fd-4`: the builder measured under- and over-count; **`--want 99` shows there is no
upper bound either — the value is fully inert, not merely permissive.** And `skipped` is counted by
`grep -c -- '--- SKIP'` **without** the `^` anchor while `ran` uses `grep -c '^--- PASS'` **with** it, so a
single *sub*test skip anywhere in the selection is enough to disarm the count for the whole line.

### This is live at HEAD, on this box, on the worst line in the file

```
seal-fails-closed (§3 #1) -> l23seal.test  TestG_L23[abcd]_  [g-l23a-software-key-accepted]
                             UNREACHABLE-THIS-ROUND (3 skipped — a SKIP is NOT a pass)
```

Declared 4. Three skipped. **One ran, and the output does not say so.** `docs/00` §3 makes the seal the
whole product. So today the `--want 4` on tripwire #1 is decoration, and `just tripwire` exits 0 having
neither observed it nor checked its declaration.

### Why the gate and its mutants missed it

G0.7's control table **asserts this behaviour as correct**: `{"a test that SKIPS, declared unreachable",
… --skip unreachable …, want 0}`. The gate blesses the branch, so no mutant can reach past it. The
reviewer's model was "a skip must not read as green" — true, and implemented — and the count check was
placed *after* it, which silently made "not green" also mean "not counted". The two rules are independent
and the ordering conflated them.

### Reachability / blast radius

Two lines today (`G-REOPEN-e`, and the seal family). `G-REOPEN-e` is `--want 1` with a single test, so it
is bounded by F above. **The seal family is not**: it is a four-member selection where three members skip
on this host every round, so any of the four could be renamed, deleted or retagged and the line would
print exactly what it prints now. Sixth consecutive round with tripwire #1 unobserved.

### The shape of the fix

The two rules are independent and must be evaluated independently: **(a)** a skip is not a pass — already
right; **(b)** the declared count must equal what the selection *contains*, whether or not it ran. Property
for the reviewer: *an UNREACHABLE verdict must still state, and still check, that `ran + skipped == want`*
— unreachability is a statement about execution, never about membership. An honestly-unreachable line
should read `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared)`, and a shortfall in that arithmetic
must red even when the round could not execute. Secondary: anchor the `--- SKIP` grep the way `--- PASS` is
anchored, so a subtest skip cannot disarm a top-level declaration.

---

## F3 — `24TRIP-P9` (MED, latent): the `ran` counter is a grep over stdout the observed test controls

### Where

`scripts/tripwire-observe.sh:100` — `ran="$(printf '%s\n' "${output}" | grep -c '^--- PASS')"`.

### The effect measured

A one-test package whose test writes two `--- PASS: …` lines to **stdout at column 0**:

```
--want 3 --run TestP29Inflate   ->  green (3/3 EXECUTED this round)     exit 0
--want 1 --run TestP29Inflate   ->  RED (3 test(s) RAN, 1 declared)     exit 1
```

One test satisfies a declaration of three. The counter measures *text in the transcript*, not *tests that
ran* — a proxy for the effect, which is the class this whole role exists for.

### Reachability — stated honestly, because it is what grades this

**No tripwire-selected test prints such a line today**, and I could not construct a path to one without
editing a gate. It is a latent hazard, not a live defect, and it is graded MED for that reason. What makes
it worth a row rather than a note: **gate tests in this tree routinely capture and echo `go test -v`
transcripts** — `gates/D0` G0.6's `runsGreenHere`, G0.7's `runObserver`, G0.3's mutant-runner gate all
shell out to `go test` and print its output on failure; `gates/L1.3`'s livegates print `just run` output.
The day a §3 tripwire's gate prints a captured transcript on the success path, its own declaration inflates
to cover a member that was removed — and the `TestG_L22h_` family (`--want 5`) is exactly the selection
where that would matter.

### The shape of the fix

Count tests, not lines of text: `go test -json` and count `"Action":"pass"` events at `"Test"` depth 0, or
cross-check the `-run` selection against `go test -list` before executing it. Either makes the count a
property of the *test binary's* report rather than of the *test's* output stream. `--bin` runs need the
same treatment (`-test.v` has the identical exposure).

---

## §3 TRIPWIRES — this pass

| # | tripwire | verdict | evidence |
|---|---|---|---|
| 1 | **seal fails closed** | **UNREACHABLE-BY-PROVER — 6th consecutive round** | binary built + signed as `Apple Development: dave@davehill.org (DUQ6HW6GK5)`; `TestG_L23[abcd]_` → 1 ran, **3 SKIPPED**. `ioreg -n Root -d1 -a \| grep -c CGSSessionScreenIsLocked` = **1** — the console session is LOCKED and the SEP will not issue a key. Capability is present; the *schedule* is the blocker. Last genuinely proven: **2026-07-27 pass 13** (SE available, tampered blob refused, 94 KB ciphertext at rest). Seal sources byte-identical since `191377d`. **See F2: the `--want 4` on this line is inert.** |
| 2 | **sandbox denies network** | unreachable-by-prover (LIVE, Seatbelt) | parked correctly under the LIVE heading; last LIVE-proven round-5 `f86de7b`. `services/` byte-identical since. |
| 3 | **provenance never launders** | **GREEN by execution** | `TestG12g_SandboxProvenanceIsComputedOnly` 1/1 EXECUTED, teeth `g12g-launder-measured` (runnable, `.gate` pattern verified to select exactly this test). TIER half (`G1.3e`) parked LIVE, last-proven round-8 `8870a95`. |
| 4 | **the record is append-only** | **GREEN by execution** | surface `TestG22a_` 1/1, EFFECT `TestG22g_` 1/1, tamper-evidence `TestG_L22h_` **5/5**, reopen-unsealed `TestGReopenG_` 1/1, reopen-sealed `TestGReopenE_` 1/1 (hdiutil present — ran, not skipped). |
| 5 | **no unauthenticated file read** | **GREEN by execution** | `TestGStoreI_TraversalTagFailsClosed` 1/1, teeth `gstorei-revert-traversal-guard`. **This is the line F1 deleted in the clone without any mechanism noticing.** |

Also executed green this round: A04 + A01/A02/A05 (the green-lie detector, 1/1 and 3/3), worthalook
pull-only / empty-not-null, all four guard-output content tripwires, the zeroize canary and orphan-scratch
sweep. `just tripwire` exit 0; `go build -tags gate ./gates/...` exit 0; A03 = 13 = floor.

**Verified, not assumed:** for all 13 tripwire lines carrying a runnable mutant name, I read the mutant's
`.gate` file and confirmed its `-run` pattern is **byte-identical** to the tripwire line's `--run`. The
teeth point at the test the line actually observes. (Cleared — this was the first thing I tried to break.)

---

## CLEARED — what I could not break

- **C1. G0.8's teeth check, both directions.** A name marked `NO RUNNABLE MUTANT` while the mutant exists
  reds; a name with no `.sh`+`.gate` pair and no marking reds; a marked name resolving to no file at all
  reds. Executed against the real recipe and against synthesized ones. No escape found.
- **C2. `mutantIndex` is tree-wide (a name is satisfied by a mutant in *any* unit's `mutants/`).** I looked
  for a collision that would let one unit's mutant vouch for another's line. All 269 recorded names are
  gate-id-prefixed; no collision exists. Recorded so the next pass does not re-run it blind — the
  weakness is real but currently unexploitable.
- **C3. `gates/D0` is not masked.** The failure mode that hid `A04` for nine commits (a package-level
  standing red) does **not** apply here: `go test -tags gate ./gates/D0/` is `ok`, so G0.6–G0.9 are
  honestly observable. Checked because it is the first place I expected the new gates to be hiding.
- **C4. A `-run` pattern matching nothing.** Still reds under `--skip unreachable` (F above). The 24TRIP-P6
  fix genuinely closed the rename/retag vector on all 16 default-policy lines.
- **C5. `--want 0` and a missing `--want`.** Refused at exit 3 by the observer and flagged by G0.7's
  scanner. The obvious neutering path is shut.
- **C6. G0.9's row parser.** Keys on the ledger row's FIRST COLUMN, so a row body *mentioning* an unrouted
  id does not satisfy it; the `knownUnrouted` list is checked in both directions and capped at
  `maxKnown = 3`. I tried to make a mention read as a row and could not.
- **C7. Moving the parked heading upward** to swallow the executed block. The `obs` calls still *execute*
  (it is a bash recipe; the heading is an `echo`), so the observations still happen and still red. Not an
  escape.
- **C8. A03 dead-export ledger = 13**, exactly the floor. No new dead wire slipped in behind the expected
  red across the 4-commit delta.

---

## Probe classes run this pass (§2 — so a drop in coverage is visible, not silent)

1. **Instrument falsification by deletion** — remove the mechanism's *input*, not corrupt it. (→ F1)
2. **Proxy-vs-effect on a scanner's key** — is the rule keyed on the claim or on a formatting glyph? (→ F1
   second half)
3. **Declaration-inertness sweep** — vary a declared parameter across its whole range (1, 2, 5, 99) and
   check the output *changes*. (→ F2; found the unbounded case the builder's pass did not)
4. **Counter-forgery** — can the observed party write the observer's evidence? (→ F3)
5. **Seam: teeth-name → mutant `.gate` → tripwire `-run`** — does the named proof observe the same test the
   line does? (→ cleared, all 13)
6. **Masking check** — is the new gate's package permanently red like `gates/antipattern`? (→ cleared, C3)
7. **Anchor-asymmetry reading** — `^--- PASS` vs unanchored `--- SKIP`. (→ folded into F2)
8. **Ledger-parser falsification** — mention-vs-row, exemption-list growth. (→ cleared, C6)
9. **§3 tripwire re-execution** + teeth verification. (→ table above)
10. **§4b self-check against the frozen file.** (→ below)

**Not run this pass, and named so the gap is visible:** no probe of the product's *serving* path (byte-
identical since `6d28184`, last falsified at pass 28); no LIVE hardware probe (screen locked, no Ollama
round); no fresh `--apply-all` mutant sweep (269/269 cleared at pass 28 over a product that has not moved).

---

## §4b — self-check

I re-read `docs/00-PRODUCT.md` **from the file**, all 114 lines, before judging anything. My working
summary did **not** materially disagree with it: three verbs (ANSWER cited-or-explicitly-ungrounded ·
REPORT every-line-cited-or-`UNKNOWN`, confabulation the worst failure · COMPUTE sandbox-returns-the-answer-
not-the-code); tier bound to the weights, fail-closed on hash mismatch; injection defence scoped to
external data, not the operator's query; provenance classes never launder; op-access lifts content refusals
and redaction **and nothing else**; one SE-wrapped DEK sealing both stores, passive capture-response, no
automatic trigger; bounded self-healing, no free-form shell; "the system reports its own truth", never-fired
a visible runtime state, **no hand-maintained status ledger**; and §5's hard rule, no terminal ever.
**No prover self-drift to record.**

A **full** §4b intent pass is not due: the delta is four commits, one of them a 146-line script, and no
tier landed. The last full pass ran at `ffb2e1e` (`24INTENT-Q2`) and the product is byte-identical since.

One §4b-adjacent observation, recorded rather than filed as a question: **F1 and F2 are both drift *toward*
intent, not away from it.** The whole `24TRIP-P6`→observer→G0.7/G0.8/G0.9 chain traces directly to `docs/00`
§3's *"The system reports its own truth … no hand-maintained status ledger"* — the index was a
hand-maintained ledger wearing a target's clothes, and the round removed one hand-maintained property from
it. F1 says the *membership* of that ledger is still hand-maintained. That is the same sentence, one level
up, and it needs no operator adjudication.

---

## Routing

| id | sev | lane | one line |
|---|---|---|---|
| `24TRIP-P7` | HIGH | REVIEWER | the index is checked for honesty, never for completeness — a deleted tripwire line is invisible to `just tripwire`, G0.6, G0.7, G0.8 and G0.9 |
| `24TRIP-P8` | HIGH | REVIEWER | `--skip unreachable` returns before the count check, so `--want` is inert at any value — live on tripwire #1 |
| `24TRIP-P9` | MED | REVIEWER | the `ran` counter greps the observed test's own stdout; latent, no live instance, named because gate tests here print `go test` transcripts |

`24TRIP-P8` supersedes and routes the builder's unrowed `F-fd-4`; the builder's `H-fd-4-is-unrowed` is
discharged by that row existing.
