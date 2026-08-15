# REPORT — `24TRIP-P20` / `gates/citation-routing` (`G-CIT`), builder

**HEAD at start:** `d70e73d3` (REVIEW r133). **Landed:** `19bf8fa3`.
**Unit:** taken from `REVIEW-r133` §8 queue item 1 — *"`24TRIP-P20` → the builder. `scripts/citations.sh` +
the two justfile seams. Gate is RED and frozen."* `BUILD-QUEUE.md` does not list it NOT-QUEUED; it is a
REVIEWER-lane `OPEN` row gated at r133.

---

## 1. WHAT I BUILT

| file | what |
|---|---|
| `scripts/citations.sh` | **the census.** `--check [--root <dir>]`. The window, the ledger-row parser, the id scanner (`G0.9`'s shape, with Go's `\b` semantics done by hand because POSIX ERE has none), the declaration reader for the form frozen in `CONTRACT.md` §2, the five classes, the three anti-vacuity floors, the summary line. POSIX `sh` + `awk`, `LC_ALL=C` so the 24-**byte** floor is bytes. |
| `justfile` → `citations` | the census on demand, honouring `SC_CITATIONS_ROOT`. |
| `justfile` → `tripwire` | the census **first**, and it **aborts** — before `det=0`, before the `obs()` definition, before the first `echo`. Nothing else prints until the tree's citations resolve. |

Nothing else changed. No file under `gates/` was touched, in any way, at any point — including the probes,
which patched only `scripts/citations.sh` and the `justfile` and were reverted by `git checkout`.

## 2. THE GATE'S STATE

```
$ go test -tags gate -count=1 ./gates/citation-routing/
ok      superconductor/gates/citation-routing   0.479s          # 8 arms, 16 subtests, all PASS
```

Every arm and subtest confirmed to have **run**, not merely to have not failed (`-v`, listed one by one):
`a`, `b`, `c`, `d`(4 subtests), `e`, `f`(3), `g`(2), `h`.

**`G-CIT-h` costs 0.455s, not 36s** — because the abort is first. The arm points `SC_CITATIONS_ROOT` at a
tree it planted, the census refuses it, and `just tripwire` stops before running a single gate. A seam wired
at the bottom would have made this arm the most expensive thing in `just gates`.

## 3. VERIFIED BY RUN — including the direction the gate cannot see

**The census over the live tree** (the half no `G-CIT` arm observes, because every arm drives a constructed
fixture on purpose):

```
$ sh scripts/citations.sh --check ; echo $?
KNOWN 24MUT-P3 45 site(s), first at gates/D0/g09_finding_routing_test.go:5 — declared unrouted by the exam control …
KNOWN 24RUN-P3 43 site(s) … / 24GROUND-P11 23 / 24REC-P20 13 / 23L24-P1 10
CENSUS: known-unrouted=5 id(s) over 134 site(s), sourced from gates/D0/g09_finding_routing_test.go …
CENSUS: cited=270 resolving=265 declared=0 violations=0
0                                                            # 0.72s over 3029 files
```

270 = 265 resolving + the 5 the exam declares. The census and `G0.9` agree on the tree, exactly and by
construction.

**The seam, both directions.** A green `G-CIT-h` proves the abort. It does not prove the tripwire still
works, and nobody had run that:

```
$ time just tripwire ; echo $?
<the 7 census lines above, FIRST in the transcript>
== TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) ==
…
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
0                                                            # 36.0s total
```

**Seven probes — I did not trust a green I had not tried to break.** Each patched the census (or the
justfile), ran the predicted arm, and ran **`G-CIT-a` as a control**: if a probe had merely broken the awk
program, every arm would red and the "detection" would mean nothing. `G-CIT-a` came back GREEN under all six
census probes, so each red below is the arm discriminating, not the script dying.

| probe (the shape the contract §5 owes) | predicted | measured |
|---|---|---|
| the declaration is read at FILE granularity | `e` RED | **RED** (and `g` RED too — the DIRECTION and DISTANCE near-misses both become covered) |
| the coexistence check is dropped | `c` RED | **RED** |
| the subject floor is dropped, a bare marker declares | `d` RED | **RED** |
| the marker is matched case-insensitively | `g` refuse-half RED | **RED** |
| the separator set narrowed to the em dash alone | `g` admit-half RED | **RED** |
| an anti-vacuity floor is removed | `f` RED | **RED** |
| the tripwire swallows the census exit code | `h` RED | **RED**, and I read the quote: *"`just tripwire` exited 0 while the census refuses its root."* |

Six of six, plus the seam. **These are probes, not mutants** — they are not recorded, they are the builder's
own check that the arms bite on *this* implementation, and they do not substitute for the reviewer's pass.
The one owed shape I did **not** probe is *the census step MOVED below the other sections* (as opposed to its
exit being swallowed); it exercises `h`'s third clause, the `deterministic subset GREEN` check, and it is a
40-line relocation rather than a one-token edit.

**The remedy, end to end, on the live tree** — the thing the whole unit exists for, which no arm can show
because no arm touches the real tree. A throwaway id, cited in a builder-owned file, reverted immediately:

| | census | `G0.9` |
|---|---|---|
| citation alone | `UNROUTED … TODO-…:132`, `violations=1`, **exit 1** | **RED** |
| the same citation with `PROSPECTIVE: <id> — <subject>` on the line above | `declared=1 violations=0`, **exit 0** | **GREEN** |

The third remedy is reachable by the party that trips it, and the control and the census agree in both
directions.

**Everything my justfile edit could break:**

```
$ go test -tags gate -count=1 -run 'TestG09_|TestG10_|TestG11_|TestG12_|TestG13_|TestG06' ./gates/D0/   → ok 2.878s
$ go test -tags gate -count=1 -run 'TestA04_NoFakeControls|TestA01_|TestA02_|TestA05_' ./gates/antipattern/ → ok 0.267s
$ bash scripts/mutants.sh --verify-coverage gates/citation-routing → MISSING (all 8), exit 1
```

The last is the correct state: *"the reviewer writes the mutants at acceptance, against the now-existing
implementation."* `git status` was empty before the tripwire run and after every probe.

**Not run:** `just gates`, for the reason `24GATE-P1` gives — its verdict is 0 true / 3 false / 3 intended
reds and is not evidence either way. One thing about it did change and is worth a line: `gates/citation-routing`
was r133's **fourth intended red** in that target and is now green, so the count goes back to three.

---

## 4. WHAT THE CONTRACT DID NOT DECIDE — deviations, argued

### DEVIATION 1 — the census exempts the five backlog ids, by reading the exam's list and keeping none of its own

**The contract, implemented exactly as frozen, makes `just tripwire` red at HEAD and no builder edit can
clear it.** `G0.9` is green only because of `knownUnrouted`: five ids cited with no row, declared in the exam
with reasons, capped at 5, shrink-only. Measured, they are cited at **134 sites** — in `gates/D0/*`,
`gates/guard-output/CONTRACT.md`, `gates/grounding-support-per-clause/CONTRACT.md`, `gates/D0/mutants/*.sh`,
`scripts/mutants.sh`, `drive.sh`, the `justfile`, and ~20 `REVIEW-*`/`REPORT-*` files.

The builder may not write in `gates/` at all, and the `REVIEW-*` files are the reviewer's record. **So the
declaration — the builder-reachable mechanism this whole unit exists to provide — cannot reach one single
site that would red the census.** And it would be a lie at them anyway: `24MUT-P3` and `24RUN-P3` are not
prospective findings, they are findings **owed a row by the operator**; `23L24-P1` is a typo; the other two
are hypothetical devices explicitly NOT owed rows. None of the five is "a finding that does not exist yet".

Wired into `tripwire` with no equivalent, the census reds the verdict target at HEAD — **`24TRIP-P20`'s own
disease, reproduced by its own fix, on the target whose text says "unrecoverable-in-field. STOP".** That is
the sentence `REVIEW-r133` §3 wrote about `G0.9` and the amendment it landed to prevent; the same trap sits
one artefact over, in the census, and was not amended for.

**What I did:** `scripts/citations.sh` exempts an id **iff the exam's own control declares it**. It parses
the keys of `knownUnrouted` out of `<root>/gates/D0/g09_finding_routing_test.go` and **keeps no list of its
own**. Refused alternatives, each for the tree's own stated reason:

- *a second list inside the census* — two hand-maintained lists that must agree is `24TRIP-P6` in miniature,
  which this unit's contract §1 invokes to refuse a registry file and `G0.9`'s own `walkTextFiles` comment
  invokes to refuse a second exclusion list;
- *no hatch* — a permanently-red verdict target, whose cost is measured in this tree (`A04`/`A05` regressed
  silently for nine commits behind `gates/antipattern`'s standing red);
- *declaring the five at their sites* — impossible and false, above.

**What it preserves:** the builder still cannot exempt anything. Growing the exemption remains a `gates/`
edit, capped by `maxKnown`, reviewer-only, and `G0.9` still reds the moment one of them gets a row. **What it
costs:** on those five ids the census is exactly as lenient as the control instead of stricter — the
contract §3 asymmetry held with equality on five declared ids and strictly everywhere else. Failure
directions are the safe ones: a renamed control, an unparseable map, or a moved file empties the hatch and
the tripwire reds **loudly, naming the ids**; and if more ids parse than `maxKnown` allows the census
refuses to answer rather than guessing leniently.

**It ships ungated, and I am saying so rather than leaving it to be found.** No `G-CIT` arm observes the
hatch, because every arm drives a constructed tree with no `gates/D0/` in it. It is the reviewer's to gate,
to re-shape, or to reject. The `KNOWN` lines and the `CENSUS: known-unrouted=` line exist so that it cannot
be silent while it stands.

### DEVIATION 2 — `MALFORMED` requires an id-shaped token after the marker

Contract §3 lists *"missing id"* among the `MALFORMED` cases. Implemented literally, the census reports a
violation at **`gates/D0/g09_finding_routing_test.go:276`** — the remedy text `G0.9` prints to the builder,
`PROSPECTIVE: <the id> — <what the finding is…>` — and at **`gates/citation-routing/CONTRACT.md:81`**, the
contract's own worked example. **The census would red on the two files that teach the form**, which is the
trap the contract names one paragraph earlier (*"a well-formed declaration written here would be a REAL
declaration in the standing corpus"*), and the contract's choice of a deliberately-not-id-shaped placeholder
is itself evidence that it expects the census to key on the id being id-shaped.

So a marker with no id-shaped token immediately after it reads as *nothing this census can judge*. No arm
tests one: all three `G-CIT-d` malformed cases carry the id. Measured: **30 `PROSPECTIVE:` occurrences in the
tree and not one carries an id-shaped token** — every one is an assembled Go string, a placeholder, or prose
about the mechanism. Under the literal reading, two of them are violations.

### DEVIATION 3 — the id pattern's upper bound

`G0.9` uses `[A-Z0-9]{1,9}`; the census uses the same, and the interval is **measured supported** by this
box's `awk` (version 20200816). If it were not, the fallback is `[A-Z0-9][A-Z0-9]*` — unbounded, i.e. the
census matching *more* tokens than the control, which is the stricter direction. Recorded so the next reader
does not have to re-derive which way the drift would be safe.

---

## HOLES

**1 — the backlog hatch ships ungated, and the contract has no slot for it.** Deviation 1 above, in full.
The narrowest question for the reviewer: is *"the census defers to the exam's declaration and keeps no list"*
the right shape, and if so does it want an arm (a fixture containing a `gates/D0/g09_…_test.go` with a
declared id, asserting the exemption is read and that a NON-declared id is still `UNROUTED`)?

**2 — `MALFORMED` with no id.** Deviation 2 above. If the contract's literal reading is meant, the two
teaching files need the same assembly discipline every gate fixture already uses, and that is a `gates/`
edit — mine to report, not to make.

**3 — `cited` / `resolving` / `declared` are not defined anywhere, and two of them are pinned by arms.**
`G-CIT-d` requires `declared == 1` where one declaration covers two citation sites, and `G-CIT-g` requires
`declared == 9` over nine one-declaration files — so `declared` **cannot** be a count of covered sites. I
made it *the number of well-formed declarations*, `cited`/`resolving` *distinct-id* counts (matching the
contract's own "fewer than 20 **distinct** ids" floor), and `violations` a count of violation **lines**. A
later reader could reasonably have picked site counts for all four and would then read `G-CIT-d`'s green as
evidence of something else.

**4 — the census is not observed per round, and cannot be by the existing index.** `G0.10`'s `declaredIndex`
is a list of `obs` lines and the census step is not one (it is not a `go test`). Deleting the census step
from `tripwire` is caught by `G-CIT-h` under `just gates` and by **nothing** in `just tripwire` itself —
which is the `24TRIP-P16`/`P17` camouflage shape, one artefact over: the watcher this unit adds is itself
unwatched by the per-round target it protects. Not repairable here; the index is `gates/`.

**5 — `gates/citation-routing` is the first gate package that RUNS `just tripwire`, and `-p 1` is still
mandatory and ungated (HOLE 7 in `REVIEW-r133`, the tenth request).** With the seam correct this costs 0.5s
because the census aborts first — but a broken seam makes `G-CIT-h` run the whole 36s tripwire *inside*
`just gates`, and that nested run does `git clone`s and boots. Under `just gates` (`-p 1`) it is serialised
and safe; under a bare `go test -tags gate ./gates/...` it is a new instance of the `.git/index.lock`
contention this tree has already measured. The failure would look like a flaky `G-CIT-h`.

**6 — the census resolves `find`, `awk` and `sh` from the ambient `PATH`.** That is the same class as
`24PROV-P7` (*an appliance owns its interpreter*), `24SBOX-P3`/`P4` and prover passes 141/143. It is exam
apparatus rather than product, and pinning it needs a decision about what the exam is allowed to assume
about the box — which is not mine to make. Named because the class is a repeat offender here.

**7 — a literal declaration written into any tracked file is a REAL declaration in the standing corpus.**
The contract says this about ids in `gates/`; it is equally true of `scripts/`, of a mutant `.sh`, of a
`REVIEW-*.md`, and of this report. A mutant of this unit that writes a well-formed declaration of an
id-shaped token into a tracked file, and is interrupted before reverting, leaves a live licence behind. The
existing discipline (*assemble id-shaped tokens at run time; never write one as a literal*) covers it — I
followed it in the probes, and my throwaway probe id was assembled with `printf '24PRO%s' 'BE-P1'` for
exactly this reason — but it is now load-bearing for `scripts/` too, and nothing states that outside this
paragraph.

**8 — no declaration exists in the tree, so the mechanism ships with `declared=0`.** The census's
declaration path is exercised by 16 fixture subtests and by one throwaway probe that was reverted. It has
never run against a declaration a person wrote and kept. I did **not** manufacture one to change that: the
only honest way to write a declaration is to actually be naming a successor finding, and coining an id for
the sake of a demonstration is `24TRIP-P17`'s hypothetical-device trap (`24GROUND-P11`, `24REC-P20` — two
ids in the exemption list I just deferred to, put there by exactly that act).

---

## What I think is right about the gate, since I spent a day inside it

`G-CIT-d`'s fourth case (**a subject AT the floor is admitted**) and `G-CIT-f` are the two arms that made me
implement the thing rather than satisfy it. A floor tested only from below can be arbitrarily too strict; a
census that scans nothing reports success forever. Both are cheap to omit and neither would have been missed
by anything else in the file. `G-CIT-g`'s five near-misses did real work too: **DIRECTION** and **DISTANCE**
are the two my first reading of §2 would have got wrong, since "covers its site" reads naturally as "is
nearby".
