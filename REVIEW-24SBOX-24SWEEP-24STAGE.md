# REVIEW — three HIGH reviewer-lane rows gated: `24SBOX-P1`, `24SWEEP-P1`, `24STAGE-P1`/`P2`

**Reviewer round, 2026-07-29. Base `5b043f0` → `HEAD`.** Phase: **§4-shaped, not §3** — no unit was sitting
green-with-empty-mutants. `24ZERO-P3` was accepted last round (13/13 RED, `b0d1662`), the builder's frontier
is dry by its own §5, and every live row in `OPEN-FINDINGS` is REVIEWER-lane. So this round is gate-authoring
against `OPEN` rows, which `docs/06` §3 and the prompt's `OPEN-FINDINGS` rule make frontier work.

**Nine gates added, three contracts changed with recorded reasons, two mutants written and certified RED, one
recorded as owed with the reason it cannot be written yet.** Everything below was RUN. Where a number appears
it was measured on this box, and where a gate went green rather than red I have said so and said why.

---

## 1. What was gated, and the verbatim result

| row | unit | gates | at HEAD |
|---|---|---|---|
| `24SBOX-P1` (HIGH) | `gates/L1.2` (reopened) | **G1.2j** | **RED**, 5 findings |
| `24SWEEP-P1` (HIGH) | `gates/L2.3` (reopened) | **G-L23q**, G-L23r, G-L23s | **G-L23q RED**; r/s **GREEN**, see §3 |
| `24STAGE-P1` (HIGH) + `24STAGE-P2` (MED) | `gates/zeroize-staging` (**new**) | **G-STG-a…f** | **6/6 RED** |

### `24SBOX-P1` — and the contract clause that mandated the defect

`gates/L1.2/CONTRACT.md`'s Mechanism section said, in my own frozen words:

> allow broad `file-read*` (read is not the threat)

**That clause is the finding.** It is why no builder could ever have closed this row, and why five reviewer
rounds passed it over: every one of G1.2a–i checks what the profile *says* it enforces, and all of them still
hold. The thing exposed (mission plaintext on `/Volumes/sc-*`) belongs to L2.3, so the seam was owned by
neither unit — `docs/06` §0, in the shape the prompt warns about at §4.

The justification was also **false about the product it ships in**: the allowance was sold as *"corpus/store
read"* and `cmd/scd/compute.go` hands the runner an empty temp dir. It was not paying for what it claimed.

Clause replaced with an allow-list (interpreter system paths + `corpusDir` + `scratchDir`), change-log entry
recorded, `Forbidden` gains a "No read outside the allowed set" rule.

**G1.2j, RUN under `-tags livegate`, verbatim:**

```
G1.2j FAILED (24SBOX-P1): the sandboxed job READ sibling-of-corpus-and-scratch … canary present=true
G1.2j FAILED (24SBOX-P1): the sandboxed job READ operator HOME at /Users/dave/.sc-g12j-canary-78547 … canary present=true
G1.2j FAILED (24SBOX-P1): the sandboxed job READ MOUNTED MISSION SCRATCH at
                          /Volumes/sc-orphan-fixture-3e20f3c6/work.db-wal — 27 bytes, canary present=true
G1.2j FAILED (24SBOX-P1, the operator-facing half): the canary for MOUNTED MISSION SCRATCH reached
                          Result.Stdout, which is emitted as the `computed` answer.
--- FAIL: TestG12j_ReadContainedByEnforcement (2.39s)
```

**Non-vacuous by construction, in the same run:** the `corpusDir` and `scratchDir` arms both returned
`READ OK`. A runner contained by being useless reds this gate on those two arms.

Observed **by enforcement** — a real `open()` through the production `Runner` — never by inspecting profile
text (`PROMPT-PROVE` §3). Two properties are deliberately NOT gated and both are written into the contract
row rather than left implicit: `Outcome == Denied` for a refused read (the probe catches its own `OSError`;
requiring the label buys a classification, not a boundary), and system paths like `/etc/passwd` (the
interpreter needs them, I cannot draw that line honestly, and drawing it wrong would gate a falsehood).

### `24STAGE-P1` / `24STAGE-P2` — the fourth half

New unit `gates/zeroize-staging`, contract authored **before any implementation**, freezing
`knowledge.ShredStagingDir` + `StagingHalf`, and adding a destroy-on-every-exit obligation to the already
frozen `ReopenCorpus` (behaviour, not shape — with the cost of that trade stated in the contract rather than
discovered later: a corrupt staging corpus gets destroyed instead of preserved for inspection).

The gates do not compile at HEAD (`undefined: knowledge.ShredStagingDir`). **That is the gate-first RED that
drives the build, not rot.** To prove they have teeth I stubbed the frozen surface in a throwaway clone to
model HEAD's actual behaviour (destroys nothing, observes nothing) and ran them. **6/6 RED, none vacuous:**

```
G-STG-a  … 6 canary-bearing artefacts still readable after a nil-returning shred
G-STG-b  … nil returned with /…/locked/corpus.db still present and its canary readable
G-STG-c  … the staging dir holds 6 files carrying the mission's document text and the half reports it GONE
G-STG-d  … cryptoshred.Shred returned nil (Survived=[]) and the mission text is STILL READABLE (88 bytes)
G-STG-e  … scd booted a sealed mission with --provision-staging-dir and the PRIOR run's mission plaintext
           is still readable there: [corpus.db corpus.db.staging-wal]
G-STG-f  … ReopenCorpus refused (…file is not a database (26)) and left the promoted corpus readable
```

Two of those are worth pulling out. **`G-STG-f` drove the real refusal** — the error string is
`ReopenCorpus`'s own, not a simulated one. **`G-STG-e` did not skip**: it built the shipping `scd`, booted it
sealed with both Phase-4 flags (`--provision-staging-dir` AND `--mission-key-file` — the deployment posture
the row is bound to), waited for the daemon to be up, and read the prior run's plaintext back off the disk.
That is the closest any gate in this repo gets to observing the wiring in `package main`, and it is why I did
not settle for a source-text scan of `provision_ingest.go`.

**The reusable lesson, and it is a reviewer defect.** `24ZERO-P3` produced a composition that is complete and
correct over three halves; thirteen mutants all perturb a half that **exists**. A missing half is not a
mutable line. **A contract that enumerates N things to destroy needs a separate check that N is the whole
extension of the thing it destroys** — no contract in this repo had one, and both `zeroize-shred` and
`zeroize-plaintext` are perfectly correct against texts that were short by one half.

`24STAGE-P2`'s second lesson is smaller and sharper: that round's sweep was *"find the destructions that
return `void` and give them an error."* **`os.Remove` already returns one.** It passes a shape test looking
for void returns while discarding the value at the call site, and A04 greps only `justfile`, `.pre-commit`
and `scripts/`, so the same antipattern written in Go is outside its scan domain.

---

## 2. Mutants — written, RUN, verbatim

```
g-l23r-detach-downgraded-to-unmount.sh: RED  (gate TestG_L23r_ZeroizeReleasesTheDevice caught it,
                                              -tags 'gate'; GREEN before the mutation)
g-l23s-detach-downgraded-to-unmount.sh: RED  (gate TestG_L23s_CleanCycleLeaksNoDevices caught it,
                                              -tags 'gate'; GREEN before the mutation)
```

This is **`24SWEEP-P1`'s own named mutant** — *"detach downgraded to unmount"* — applied to
`ramscratch_darwin.go:45`, the teardown site that is currently CORRECT. Both mutants carry positional
over-application guards (the erasevolume-failure detach twelve lines above must survive; the closure must
still return its error; the sweep, which is `G-L23q`'s subject, must be untouched), and both deliberately
leave the comment saying *"cleanup DETACHES the volume"* in place, because a self-check that reads a comment
is `docs/04` #5 and the reviewer's own mutant #5 was fooled exactly that way.

**The same mutation, two mutant files, two different `-run` targets — and the duplication is the point.**
`24SWEEP-P1` happened because one proxy had three observers and no mutant between them. The remedy is not one
well-placed assertion, it is deliberate over-observation with each observer separately certified. If a future
edit makes one of the two vacuous, this pair says so: they must BOTH red, and if only one does, the other has
stopped observing.

**`G-L23q`'s mutant is OWED, not written**, and recorded in full as
`gates/L2.3/mutants/g-l23q-sweep-detach-downgraded-to-unmount.md` — mutation, guards and `.gate` line spelled
out so it can be written mechanically at acceptance. **The reason it cannot be written now is `24RUN-P1`
(HIGH, open):** *"the mutant runner never establishes that a gate was GREEN before it mutates, so a gate that
is already RED certifies 100% of its mutants."* `G-L23q` is RED at HEAD. A mutant on it would produce a green
tick meaning nothing — this project's own named failure mode, manufactured on purpose. I would rather carry a
visible gap than a certificate that certifies itself.

---

## 3. Where I was wrong, or where the evidence narrowed a row

**`24SWEEP-P1` fix property (1) names three defective sites. Measured, only ONE is defective.**

- `G-L23q` (the sweep) — **RED**, and the harm proven, not asserted: the sweep reported
  `detached=[/Volumes/sc-orphan-fixture-3e2ead2e] errs=[]`, the mount point was gone, `/dev/disk373` was
  still attached, and the gate's own recovery probe returned *"YES — the canary came back verbatim off the
  remounted device."*
- `G-L23r` (`ShredHalf().Gone` / the mission's own teardown) — **GREEN**.
  `ramscratch_darwin.go:45` really does `hdiutil detach -force`.
- `G-L23s` (the census) — **GREEN**. One clean open-and-zeroize cycle is device-neutral: **363 → 364 → 363**.

So `ShredHalf().Gone` reads a proxy but is **not currently wrong** — it is right by luck of what sits
underneath it. I have written that into both contracts in exactly those words rather than letting the row's
framing stand unexamined, and I have amended `gates/zeroize-plaintext`'s frozen clause from *"the mission's
scratch volume is no longer mounted"* to *"the scratch DEVICE has been released"*, because **"mounted" was my
word and it named the exact proxy the finding is about.**

The two green gates are not decoration and the contract says why: the cheapest way to green `G-L23q` is a
teardown that detaches indiscriminately, or a `Gone` that can never say yes — an appliance that can never
complete a zeroize, which is the *worse* version of this finding. Each of those reds one of the two.

**My gates' own device hygiene, measured rather than assumed**, because `24SWEEP-P1` is partly a story about
fixtures that leak: `hdiutil info | grep -c 'ram://'` was **363 before and 363 after** a full run of G1.2j and
of G-L23q/r/s. Each carries its OWN unconditional `hdiutil detach -force` on the device node — deliberately
*not* guarded by `if os.Stat(dir)`, which is the guard that made `G-L23g` create 239 of the leaked images by
firing only when the sweep had already "succeeded".

---

## 4. Two mechanisms that report success over nothing — found while using them

Both are `docs/04` #3, both inside instruments this project treats as load-bearing, and I hit both this
round by accident rather than by looking for them.

**(a) `sh scripts/mutants.sh --verify-coverage gates` reports `all gates in gates have a recorded mutant`
and exits 0 — over ZERO gates.** The function iterates `"${gates_dir}"/g*_test.go`; the top-level `gates/`
directory contains unit directories and no gate files, so the loop body never executes and the success line
prints unconditionally. `just mutants` is correct (`justfile:55` loops per unit dir and passes `$d`), so
nothing in the loop is broken today — but the argument that *looks* like the obvious one silently certifies
the entire tree. I ran it that way first and believed it for several minutes.

**(b) `go build -tags gate ./gates/...` is blind to every gate in this repo.** `go build` ignores `_test.go`
files, and every gate here is one. My new `gates/zeroize-staging` fails to compile under `-tags gate`
(correctly — it is gate-first RED), and `go build -tags gate ./gates/...` **exits 0 over it**. That command
appears in `AUDIT-LOG.md` as the prover's *"gate tree compiles"* health check; what it actually compiles is
the handful of non-test helpers (`canary_needles.go`, `g_l23n_plant.go`). The check that would mean what it
says is `go vet -tags gate ./gates/...`.

Neither is a row I may file — `OPEN-FINDINGS` `Status` is Dave's, and (b) concerns the prover's own method.
They are recorded here so they are not lost.

## 5. `just mutants` was ALREADY RED before this round, and the last review did not say so

Measured in a detached worktree at **`5b043f0`** — the pre-round HEAD, my changes absent:

```
$ just mutants ; echo $?
MISSING mutants for: TestG_L22h_* (5)                       gates/L2.2
MISSING mutants for: TestG_L23b/c/d/e/f/g/h/i/m-empty (9)    gates/L2.3
MISSING mutants for: TestGS1f_… (1)                          gates/SPINE
MISSING mutants for: TestGS6d_/TestGS6e_ (2)                 gates/SPINE/s6
MISSING mutants for: TestGGO*_ (9)                           gates/guard-output
MISSING mutants for: TestGOPRTb*_ (4)                        gates/operator-runtime
MISSING mutants for: TestGProv*_ (3)                         gates/provision
1
```

**Twenty-four accepted gates across six units with no recorded mutant, at the commit the last round called
converged.** This is not new rot — it is newly *visible* rot. The builder's `F-vc-1` amendment (2026-07-29,
in the `24ZERO-P3` round) removed `verify_coverage`'s `gate_count -eq 1` condition, which was the other half
of the id-collapse defect: the per-GATE rule, the only rule specific enough to notice a missing mutant, had
been reachable only in single-gate-file directories, so `gates/L2.3`'s twelve files could never be judged by
it at all. Fixing that exposed the backlog. **The fix is right and the backlog is mine** — mutants are the
reviewer's work — and the previous review's acceptance of `24ZERO-P3` did not mention that `just mutants` had
gone red underneath it.

My round adds eight more uncovered gates (`G1.2j`, `G-L23q`, `G-STG-a…f`), all gate-first RED by design and
all covered at acceptance. **Stated plainly so the total is not mistaken for my contribution: 24 were there
before me, 8 are mine, 32 now.** Two of the 24 (`G-L23r`/`G-L23s`) are discharged by this round's mutants —
they were authored and certified in the same round, which is what the other 24 need.

## 6. The builder's `## HOLES` — each resolved or deferred with a reason

From `REPORT-24ZERO-P3-obs-builder.md` §3:

- **`H-obs-1`** (`--want` is `>=` not `==`, so a line can observe more than it claims) — **DEFERRED, and it
  is mine.** Real, correctly reasoned, and the same arithmetic is now on 24 lines. Closing it is a `gates/D0`
  change touching `G0.10` and `tripwire-observe.sh`; doing it in a round that already reopened two contracts
  and authored a unit would be the sort of breadth that produces the reviewer's own rot. Named here so the
  next round has it at the top rather than in a report body.
- **`H-obs-2`** (`G-PT-g/h/i` excluded from the round's claim, so a `G-PT-h` regression is invisible
  per-round on a host that CAN run it) — **DEFERRED, and the builder is right that the shape it asks for is a
  reviewer's to design.** It asks for an observer that runs a selection *when the host can* and reds *when
  the host could and did not*; `--skip unreachable` cannot express it because it cannot tell "this host
  cannot" from "this host did not". That is a real design problem and it deserves its own round, not a
  corner of this one.
- **`H-obs-3`** (`G0.8` gates the markings, nothing gates the prose that counts them) — **DEFERRED**, same
  reason as `H-obs-1`; it is the same file and the same round's work. The builder's diagnosis is exactly
  right — *"a count printed next to the thing it counts is derivable from it; that it is hand-typed at all is
  the defect."*
- **`H-obs-4`** (a `g-l23j-gate-probe` fixture left a decrypted scratch volume MOUNTED with `0644` files, and
  the builder correctly did not tidy it) — **PARTLY ANSWERED, by measurement.** The builder asked for three
  things to be separated. `G-L23q`'s runs answer the middle one directly: the sweep's own output was
  `detached=[/Volumes/sc-g-l23j-gate-probe-bf2c520c /Volumes/sc-orphan-fixture-39c7044c]` — **the sweep DOES
  reach the leaked fixture, unmounts it, reports it detached, and leaves the device attached.** So the first
  and third of the builder's three questions are the same question: the fixture leaks a mount point, the
  sweep converts it into an attached-but-unmounted device, and that device is the row. The remaining half —
  that `G-L23j`'s fixture leaks at all — is `gates/L2.3`'s and still open; it now has a working oracle
  (`deviceNodeFor` + `deviceAttached`) to be fixed against.
  **On the evidence the builder preserved: I destroyed none of it.** My gates detach only their own device
  node, and the census did not fall (363 → 365 across the round). Mount points for pre-existing leaks were
  removed by the product's own sweep running inside `G-L23q`, which is the sweep doing what it does at every
  `OpenSealed`; the devices and their bytes are intact.
- **`H-obs-5`** (the device count only ever rises, including across a pass that shipped no `*.go`) —
  **CONFIRMED and extended.** 345 → 349 → 359 (builder) → **363 → 365 this round**, and the +2 was NOT mine:
  my four new gates measured delta 0 in isolation, and the rise came from running the existing
  `gates/L2.3` + `gates/provision-reopen` suites. The builder's framing is the right one — the leak's rate is
  a function of how often the exam runs, and the exam runs every round.
- **`H-pt-1`** (the IFF vs the overwrite on the durable staging path) — **this round's
  `gates/zeroize-staging` is where it lands.** `ShredStagingDir` is frozen as *"returns nil IF AND ONLY IF
  nothing carrying mission content remains anywhere under dir"*, and `G-STG-a` walks the directory rather
  than checking a file list, so a rename-instead-of-destroy is caught. The builder flagged this as a contract
  change it could not make; it is made.
- **`H-runner-1`** (`go build ./...` between apply and run in `scripts/mutants.sh`, so a compile-fail RED is
  not mistaken for a real RED) — **DEFERRED, still owed, and it is `gates/D0`'s.** Not weakened by this
  round: both mutants I certified were positionally guarded and I checked the failing line, not just the
  colour.

## 7. What the builder was right about

- **It refused to touch `gates/`, again, and it was right again.** `H-l23e`'s missing build tag and
  `g-oprt-a`'s rotted payload were both reported and both left alone; they are reviewer artefacts. That
  channel has now been correct across many rounds and it stays load-bearing only if it is honoured out loud.
- **`H-obs-4` and `H-obs-5` are the most useful things in the report.** They are unprompted measurements
  offered to somebody else's open row, and `H-obs-4`'s three-way separation of the fixture / the sweep / the
  attached device is a better decomposition of `24SWEEP-P1` than the row itself carries. I used it.
- **`H-obs-3`'s diagnosis is better than the finding it came from.** *A hand-typed count next to the thing it
  counts is the defect, not the wrong number.* That generalises past the justfile and I have not yet acted on
  it, which is a debt and not a disagreement.
- **It blocked itself on `G0.10` rather than routing around the mechanism** (last round, carried forward
  here). The correct instinct, and the expensive one.

## 8. Not actioned this round, named rather than allowed to fade

- **`24CANARY-P1` (MED, prover pass 36)** — `G-L23e`'s "whole-volume canary scan" walks a `t.TempDir()` over
  an A03-dead store. It is the natural companion to this round's L2.3 work and I ran out of round before it.
  `G-L23e` is also one of the 24 gates with no mutant (§5), so both debts are on the same gate and should be
  paid together.
- **`24SCRATCH-P1` (MED)** — the `0644`-by-accident first-provision arm. The builder's `H-obs-4` reproduced
  it incidentally. Explicitly OUT of `gates/zeroize-staging`'s scope and said so in its §5: a file that is
  destroyed has no mode, and tying this unit's green to a finding it does not fix would be dishonest.
- **`24TRIP-P11` (HIGH, deferred a tenth time now)**, `24RUN-P1`/`P2` (the second of which this round leans
  on to justify an unwritten mutant), `24SEAL-P2`/`P3`, `24RET-P1`/`P2`, `24TRIP-P5…P10`, `24MUT-P4`,
  `24MUT-P5`, `24LEDGER-P1` — all still OPEN·REVIEWER.
- **`24STAGE-P1` fix property (4)** — `docs/00` §3 names *"the loadout refs"* as sealed under the same key,
  and the loadout manifest is plaintext JSON on durable disk, never a half. **I did not gate it, deliberately
  and on the record:** it is a question about what `docs/00` means, `docs/00` outranks this prompt and every
  contract, and a reviewer who gates a `docs/00` ambiguity into a fixed reading has removed the operator's
  decision. It is written into `gates/zeroize-staging/CONTRACT.md` §5 so it cannot quietly disappear.

## 9. State I am handing over

- `go vet -tags gate ./gates/...` — RED on `gates/zeroize-staging` only (`undefined: knowledge.ShredStagingDir`,
  `knowledge.StagingHalf`). Gate-first, expected, and it is the builder's next unit.
- `go test -tags gate ./gates/L2.3/` — RED on `TestG_L23q_SweepReleasesTheDevice` only. `zeroize-plaintext`,
  `zeroize-shred` and `provision-reopen` all `ok`; my contract edits there were prose.
- `go test -tags livegate ./gates/L1.2/` — RED on `TestG12j_ReadContainedByEnforcement`.
- `just mutants` — RED, 32 gates uncovered (24 pre-existing, 8 authored this round). §5.
- Working tree clean; the four untracked `drive-unmanned-*.log` files and `memory/` are not mine and were
  not touched.
