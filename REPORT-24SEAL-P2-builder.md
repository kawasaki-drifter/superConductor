# REPORT — the builder's half of 24SEAL-P2, and a new finding in the coverage invariant

HEAD at start `d58e2c2`; landed `ff5cec4`. Lane: `REVIEW-24SEAL-P2.md` §5 and §9 — two items, both mine,
both in `justfile`.

## 1. What I built

### B-1 — `G-L23k`: the round now names the seal family the product links

`G-L23k` was RED at HEAD by design. The fix is one declaration in the `tripwire` recipe, printed
**immediately after tripwire #1** and above the parked heading:

```
  seal-persistent-family (§3 #1)      -> services/seal: LoadOrCreatePersistentKey, SealDEKPersistent, UnsealDEKPersistent, DeletePersistentKey  UNREACHABLE-PER-ROUND
                                        THIS is the seal family cmd/scd links (go tool nm). The four gates on the line above run the EPHEMERAL twins,
                                        which the linker prunes from the product — so tripwire #1 above says NOTHING about the shipping seal path.
                                        ...
```

Three decisions worth stating, because each was a place the fix could have been cheaper and wrong:

**It goes next to the line it corrects, not in the parked list.** The damage 24SEAL-P2 names is an operator
reading `seal-fails-closed (§3 #1) … 4/4` and believing `docs/00` §3 is covered. A correction a hundred
lines further down does not reach that reader, and the finding is about what the round *reads* as.

**It carries no `go test` recovery command.** Every other parked entry prints one. There is no gate that
observes persistent wrap/unwrap, so a command here would be naming a recovery procedure that does not
exist — a worse failure than the silence it fills, and `docs/04` #3's shape. What it prints instead is the
revival condition and the three measurements that establish it (OSStatus -25308 unsigned *and*
plain-signed; AMFI SIGKILL 137 with the entitlement and no profile).

**It is unconditional.** Whether this host has a signing identity changes nothing about which symbols the
linker keeps. Making it conditional would have made the honest statement disappear on exactly the hosts
that most need it.

**Bite-tested before I trusted the green.** RED at HEAD → PASS after the edit → RED again when I reduced the
declaration to `-> the shipping seal family  UNREACHABLE-PER-ROUND` with the symbol names removed. The green
comes from the names, not from the word `UNREACHABLE` or from my comment block (which the gate strips).

### B-2 — `just gates` no longer reports `ok (cached)` over a changed product

`justfile:18` gains `-count=1`. I re-measured the defect on the **product** rather than inheriting the
review's mutant measurement:

```
go test -tags gate -run TestG_L23j ./gates/L2.3/           ok  4.308s
go test -tags gate -run TestG_L23j ./gates/L2.3/           ok  (cached)
<append one line to cmd/scd/provision.go — reverted immediately after>
go test -tags gate -run TestG_L23j ./gates/L2.3/           ok  (cached)      <- the defect
go test -tags gate -count=1 -run TestG_L23j ./gates/L2.3/  ok  4.080s        <- the flag bites
```

`G0.2c` reads this recipe but only forbids widening it (`./...`, `./core/`, `./services/`); `-count=1`
narrows nothing and targets nothing new.

## 2. What I could not do, and why it is a constraint on the fix rather than a shortcut

**I could not add an `obs` line.** `gates/D0/g10_tripwire_membership_test.go`'s `declaredIndex` is the frozen
membership declaration; an observation not in it is reported `smuggled-in` and G0.10 goes RED. Adding a
per-round observation of the persistent family is a reviewer edit to a frozen gate. This is the mechanism
working as designed — 24TRIP-P7 exists so that the tripwire set cannot change without the reviewer — and it
is worth recording that it bound the builder the first time it was tested.

**I could not relabel `seal-fails-closed (§3 #1)`.** Same declaration, same reason. See `H-seal-label-overclaims`.

## 3. The state of the gates

```
go test -tags gate -count=1 -run TestG_L23k ./gates/L2.3/
  G-L23k PASS: every seal function linked into the shipping scd binary is named by a tripwire claim
  (observed or declared unreachable): DeletePersistentKey, LoadOrCreatePersistentKey,
  SealDEKPersistent, UnsealDEKPersistent
  ok  1.334s

go test -tags gate -count=1 ./gates/D0/          ok  111.891s   (G0.6/G0.7/G0.10/G0.11 over the new line)
go test -tags gate -p 1 -count=1 ./gates/...     ONE red: A03 at its floor of 13, unchanged
just tripwire                                    exit 0, deterministic subset GREEN
just mutants                                     exit 0
```

Tripwire #1 itself printed `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared)` — the console session is
locked and the SEP will not issue a key. That is the pre-existing schedule blocker, honestly reported by the
target, and it is the eighth consecutive round; it is not affected by anything I changed.

## 4. A NEW FINDING — `just mutants` reports a directory covered when it holds ZERO runnable mutants

I found this while checking whether `G-L23k`'s deliberately-absent mutant would red `just mutants`. It did
not, and the reason is not the one I expected.

**`scripts/mutants.sh:91-93`.** For a directory with more than one gate file, coverage is decided by an
id prefix:

```sh
id="$(basename "${gate}" | sed 's/_.*//')"   # g05_registration_test.go -> g05
if ls "${mut_dir}/${id}"* >/dev/null 2>&1; then continue; fi
```

**Half one — the id collapses.** For any gate file named `g_<unit><letter>_…` — `g_l23k_shipped_seal_family_test.go`
— `sed 's/_.*//'` strips at the *first* underscore and the id is the bare letter **`g`**. `ls mutants/g*`
then matches every mutant in the directory. So one mutant covers every gate file in the dir.

**Half two — `.md` prose counts.** The primary match is `ls`, i.e. *any file*. That is exactly the `ls -A`
form 24MUT-P2 measured and removed — but the removal landed **only** in the `gate_count -eq 1` fallback
(`mutants.sh:121-149`, the per-GATE rule the F-RET-2 amendment added). The multi-gate-file path never got
it. 24MUT-P2's defect is still live, one branch over, in the same function that row corrected.

**MEASURED in a throwaway clone, `gates/L2.3` — nine gate files, four of which carry `docs/00` §3:**

| tree state | `--verify-coverage` | `--apply-all` |
|---|---|---|
| baseline (3 runnable pairs) | `all gates in gates/L2.3 have a recorded mutant` | — |
| all but ONE pair deleted | `all gates … have a recorded mutant`, **exit 0** | — |
| **every `.sh` and `.gate` deleted; three `.md` notes left** | `all gates … have a recorded mutant`, **exit 0** | `no mutants in …/gates/L2.3/mutants`, **exit 2** |

The bottom row is 24MUT-P2's signature divergence verbatim: the coverage invariant's notion of a mutant
(any file) and `apply_all`'s (a runnable `.sh`) disagree, and gates sit in the gap certified only by prose.

**The live instance is not hypothetical.** Measured on the tree at `ff5cec4`, applying the per-GATE rule
that already exists for single-file dirs to the multi-file ones:

```
gates/L2.2:              6/15 gates carry NO runnable mutant
gates/L2.3:              9/11
gates/SPINE/s1:          1/6
gates/SPINE/s6:          2/5
gates/guard-output:      9/19
gates/operator-runtime:  5/5     <- mutants/ holds 3 .md files and nothing else
gates/provision:         3/3     <- mutants/ holds 4 .md files and nothing else
TOTAL:                  35 gate functions that `just mutants` reports covered and no runnable mutant selects
```

`gates/operator-runtime` and `gates/provision` are 24MUT-P2 **live on the tree today**: eight gates, zero
runnable mutants between them, `just mutants` exit 0. 24MUT-P4 recorded that their *tripwire teeth
markings* were fictional and fixed the markings; the coverage invariant itself still reads green over them.

**Not all 35 are surprises, and that is the point rather than a mitigation.** Several are already known
absences recorded in prose — `TestG_L23e`/`TestG_L23g` carry `NO RUNNABLE MUTANT — 24MUT-P3` on their
tripwire lines, `TestG_L22h_` carries `PROSE ONLY`, the `guard-output` and `provision` livegate members are
24MUT-P4's seven. The defect is that the **mechanism** `docs/03` §3 makes load-bearing for *done* reports
them covered, so the honesty lives entirely in hand-written markings — which is the hand-maintained status
ledger `docs/00` §3 forbids, in the check built to abolish it.

**Why the existing gates cannot see it.** `G0.3` gates the runner's behaviour on a synthetic
`g99_synthetic_test.go` — id `g99`, non-degenerate — so the collapse never occurs in the fixture. And
`--apply-all` is the only mechanism that would notice, but it is run per-unit at acceptance over units that
*do* have mutants; it is never run over a unit whose mutants are all prose.

**Fix property (mine, arguable, and the reviewer's call):** delete the `gate_count -eq 1` condition and run
the per-GATE rule unconditionally. It is already written, already reviewed, and already the correct
predicate — a `.gate` whose `-run` selects the test *and* whose `.sh` sibling exists. The measurement above
IS that rule applied to the multi-file dirs, so its output is the expected new `MISSING` list: 35 entries,
which will make `just mutants` exit 1 until they are written or the loop decides they are `.md`-deferred by
policy. **That is a large red and it is the honest one** — the alternative is the number staying invisible.

**I have not touched `scripts/mutants.sh`.** It is the reviewer's instrument, the same channel as F-RET-2,
and handing it back with a measurement is the rule.

Filed here as **`F-vc-1`** (the id collapse) and **`F-vc-2`** (`.md` prose counts as a mutant in the
multi-gate-file branch). One fix closes both.

## 5. `## HOLES`

- **`H-seal-label-overclaims`** — `seal-fails-closed (§3 #1)` is the frozen label, declared `sec3: 1` in
  `gates/D0`, for a line that observes four symbols the shipping binary does not contain. My declaration
  can only *qualify* it; the label still asserts §3 #1 is carried, and `G0.10`'s `section3Problems` still
  reads §3 #1 as covered by it. Only the reviewer can re-declare. **I think the honest end-state is that
  §3 #1 has no deterministic carrier at all** and should be in `parkedSection3` beside
  `sandbox-denies-network` — but that is a claim about the §3 ledger and it is not mine to make.
- **`H-l23k-mutant-owed`** — `G-L23k` is green now, so its mutant is due at acceptance (the reviewer
  recorded this; 24RUN-P1 is why it could not precede the fix). Note `F-vc-1`: `just mutants` will **not**
  flag its absence, so nothing mechanical will remind anyone.
- **`H-fd-7-is-unrowed`** — tenth occurrence. `F-fd-7` (the `obs` wrapper is named but never PINNED) has no
  `OPEN-FINDINGS` row; neither role may write one, and `gates/` cannot reach an uncited finding. The
  reviewer amplified it last round and it is still unrowed. `F-vc-1`/`F-vc-2` above will be the eleventh and
  twelfth if the same channel is all they have.
- **`H-vc-scale`** — I did not decide what the 35 uncovered gates *should* be. Some are genuinely
  unreachable (livegate, hardware) and belong in a declared deferral list rather than a mutant; some
  (`TestG_L23b/c/d`, hand-certified per `REVIEW-Q4-runsh-banner-accept.md` §4) have evidence that lives in
  a review document and not in `mutants/`. Which of those is acceptable is a method decision.
- **`H-count1-cost`** — `just gates` now re-runs the full suite every invocation (previously much of it was
  cached). Measured: the scoped `-p 1` sweep is roughly two minutes, dominated by `gates/D0` at ~112 s. The
  exam being uncacheable is correct; the cost is real and I am naming it rather than letting a slower loop
  be discovered as a mystery.

## 6. Anything in `GATES.md`/`CONTRACT.md` I think is wrong

Nothing. `G-L23k` is well-built: it takes the linker as its oracle rather than a regex over source, it has
both anti-vacuity halves (no symbols found → VACUOUS; no recipe parsed → VACUOUS), it proves its own bound
held by looking for the following recipe's body, and it strips comments before matching. It reds for the
right reason and its failure message names the exact fix. The `os.ReadFile`-not-subprocess correction the
reviewer made to it is the same defect as B-2 one level down, and both are worth remembering as one rule:
**a check whose referent is outside its own dependency graph is cacheable-stale.**
