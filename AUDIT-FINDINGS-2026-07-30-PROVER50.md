# PROVER PASS 50 — out-of-loop falsification at `7e92a9d6`

*Prover role (`PROMPT-PROVE.md`). Writes no product code and no `gates/`. Measures, records, routes.*

**HEAD:** `7e92a9d6` · **previous prover pass:** 49 (`111fcac7`, recorded at `b9378bde`)
**Range examined:** `b9378bde..7e92a9d6` — `ef465662`, `92d93358`, `d569f1fc`, `f66d6c22`, `61df65ef`,
`02ecd94c`, `8a7f5bc0`, `5f5cefad`, `7e92a9d6`.

---

## 0. THE FACT THAT SHAPED THIS PASS

**Not one line of production Go changed in this round.**

```
$ git diff --stat b9378bde..HEAD -- '*.go' ':(exclude)gates'
(empty)
```

The entire 1699-line diff is `gates/` plus three reports. The round was `24COST-P7`'s mutant pass and
acceptance: five new observers (`G-BR-h`, `G-BR-i`, `G-BR-j`, `G-LVc`, `G-LVd`), three re-anchored mutants,
and a builder frontier-DRY report.

Two consequences, both of which I took as the pass's starting conditions:

1. **All four rows I filed at pass 49 stand unchanged, by construction.** `24SEC-2`, `24COST-P8`, `24LV-P1`
   and `24APPEND-P1` name production lines that did not move. I did not re-measure them; the empty diff above
   is the measurement, and re-running probes against identical bytes would have bought a number I already
   have.
2. **The subject of this pass is the OBSERVERS, not the product.** So §1's move — *is the observation the
   effect, or a proxy for it?* — got pointed at the evidence the round produced about itself.

---

## 1. `24HOME-P1` (MED) — BR-3's "one home" is frozen as a SYMBOL and observed as a SYMBOL, so five production call sites can leave it with every mechanism in the tree still green

### Where

| | |
|---|---|
| The five unobserved sites | `core/capability/capability.go:122` (capability **ledger**) · `cmd/scd/main.go:279` (operator **public key** file) · `cmd/scd/provision_refresh_dark.go:87` · `cmd/superd/main.go:315` (`probe.json`) · `cmd/superd/main.go:444` (the **deploy** file) |
| The observer being leaned on | `gates/antipattern/antipattern_test.go:107-177` (`TestA03_NoTestOnlyExports`) |
| The claim | `gates/bounded-read/CONTRACT.md` BR-3 — `core/artefact.ReadWhole` is the ONE HOME for the class |
| The round's own evidence | `REPORT-frontier-dry-5f5cefad.md` §3, `F-r15-1` |

### The property claimed

BR-3 freezes `core/artefact.ReadWhole` as the single home for whole-file reads of artefacts the process did
not produce — the bound and the entry-type decision live there and nowhere else. The round's own evidence
(`F-r15-1`) offers **A03** as the mechanical, non-proxy observer that production still routes through it:
*"A grep would be a proxy. A03 is not a grep"* — it is a `go/parser` walk resolving references by
(home-package-dir, name), and `package main` files count as production.

That is true, and it is not the property. **A03's predicate is *at least one* production caller.** It is a
ledger of zero-caller symbols. A symbol with 11 callers has 10 free reverts.

### The effect measured

`core/artefact.ReadWhole` has **11 production call sites**. I reverted them to unbounded, entry-type-undecided
`os.ReadFile` and bisected to find which are actually observed.

**Reverting all but one → the tree DOES bite** (this is the cleared half, §4 C2):

```
go test -tags gate -count=1 -p 1  →  49 ok, FAIL antipattern + bounded-read + zeroize-staging
  --- FAIL: TestG_BR_a … TestG_BR_b … TestG_BR_e … TestG_BR_f … TestG_BR_g
  --- FAIL: TestG_STG_t … TestG_STG_u
```

**Per-site screen** (each site reverted alone, against the two units with teeth):

| site | failing tests |
|---|---|
| `core/dekblob/dekblob.go:140` | **4** — observed |
| `services/inference/ollama_store.go:127` | **2** — observed |
| `core/capability/capability.go:122` | **0** |
| `cmd/scd/main.go:279` | **0** |
| `cmd/scd/provision_refresh_dark.go:87` | **0** |
| `cmd/superd/main.go:315` | **0** |
| `cmd/superd/main.go:444` | **0** |

**All five zero-sites reverted together, committed, clean build, `go vet` clean:**

```
$ go test -tags gate -count=1 -p 1 $(go list -tags gate ./gates/... | grep -v '/gates/D0$')
  51 ok
  --- FAIL: TestA03_NoTestOnlyExports          ← the recorded ledger, 14 symbols
  A03 ledger size: 14                          ← ReadWhole NOT among them
$ just tripwire
  TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.   exit 0
$ for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done
  0 rot
```

**Byte-identical to HEAD's verdict** (HEAD: 51 ok, 1 FAIL, A03 at 14).

**And the defect at those sites is real, two-arm control, same probe, same fifo:**

```
reverted   capability.NewRegistry(ledger=FIFO)   DID NOT RETURN within 3s
HEAD       capability.NewRegistry(ledger=FIFO)   RETURNED err=<nil>
```

### Why the gate and its mutant both missed it

Structural, and it is the same shape twice:

- **`gates/bounded-read` drives `ReadWhole` and the two observed callers directly.** A gate that calls the
  one home cannot observe whether anyone else does. The three sites it does reach (loadout, sealed store,
  staged corpus) it reaches because they are on a path some *other* gate already drove for another reason —
  coverage by coincidence, not by construction.
- **Every mutant in the unit is anchored inside `core/artefact`.** A caller-side regression changes no line
  any mutant copies, so `--verify-applies` reports no rot — confirmed above, 0 rot with five sites gone.
- **A03 is a zero-caller ledger being read as a wiring observer.** It answers *"is this symbol dead?"* and
  the question BR-3 needs is *"does site N route through it?"* Those coincide only at N=1.

### Reachability / blast radius

Each site needs a FIFO or an unbounded file at a path in the run directory — the same precondition the whole
`24COST` family runs under, and the same one `F-r15-1` accepts for the append side. What the five sites carry:

- **`core/capability/capability.go:122` — the capability ledger.** `docs/00` §3's last bullet: *"Every
  capability records its first successful execution against real input. `never-fired` is a runtime state,
  visible in the product."* `load()`'s refusal path is deliberately pessimistic (unreadable ⇒ all
  never-fired), so the bound is the only thing between a planted entry and a wedged registry — measured above.
- **`cmd/scd/main.go:279` — the operator public key file**, read on the operator-auth path.
- **`cmd/superd/main.go:315` and `:444`** — `probe.json` and the deploy file, both on the **supervisor**, which
  is where `24COST-P4`'s and `F-r15-1`'s own argument lands: under launchd `KeepAlive` a hang is no crash, no
  restart, no exit code and no log line, and `docs/00` §5 leaves no terminal to find it with.

**Severity MED, and the grading is deliberate.** The measurement is real and the reach is same-privilege —
someone who can plant a FIFO in the run directory already has local write there. This is an **evidence**
defect: nothing today is broken, and nothing in the tree would say so if it broke tomorrow. Grading it HIGH
would spend the exam's credibility exactly as a gate that reds 4 times in 5 does.

### Relationship to `F-r15-1` — this GENERALISES it, it does not re-find it

The builder found this on `OpenAppend` and recorded it honestly and completely
(`REPORT-frontier-dry-5f5cefad.md` §3, including *"One of two reverting is invisible"*). Two additions:

1. **I measured the direction he did not.** He unwired `cmd/scd` and left `cmd/superd` correct. I unwired
   **`cmd/superd/main.go:200` only** — the BOOT path, `flight.jsonl` — and left `cmd/scd` correct:
   A03 ledger **14, unchanged**; `gates/bounded-read` **ok** (including `G-BR-j`, the gate authored for this
   very hole); `gates/superd`, `gates/superd-deploy`, `gates/superd-resolve`, `gates/wire` all **ok**;
   `just tripwire` **exit 0**; `--verify-applies` **0 rot**; full suite **51 ok / 1 FAIL**, identical to HEAD.
   Effect control: the reverted line **DID NOT RETURN within 3s** against a fifo, wired control
   `RETURNED err=... device not configured`. His *"realistic regression"* sentence is now measured in the
   worse of its two directions.
2. **The class is not the append side.** `OpenAppend` has 2 callers, so it is A03's best case. `ReadWhole`
   has 11, and BR-3 is the frozen claim that leans hardest on the one-home idea. `F-r15-1` reads as a
   residual on one function; it is a property of the observer.

### The shape of the fix — a property for the reviewer, not code

**Routing through the one home must be observable PER SITE, not per SYMBOL.** An observer that names the
enumerated call sites of BR-1's class and reds when any ONE of them stops resolving to `core/artefact` — the
A03 walk already resolves references to (home-package-dir, name), so the mechanism exists and only its
predicate is wrong for this question. Anti-vacuity arm: adding a legitimate new site must red it too, so the
enumeration is maintained rather than silently outgrown — which is `H-r10-2`'s *"the ninth site, found by
firing the grep at the whole tree"* arriving as a standing obligation instead of a lucky round.

Note for whoever writes it: `core/capability/capability.go:110-120` already carries the site's own comment
recording that it is *"the ninth, found by firing the round's own grep at the whole tree rather than at the
eight the row listed (builder hole `H-r10-2`)"*. The tree knows the enumeration is the fragile part. Nothing
observes it.

---

## 2. `24MUT-P8` (LOW) — `--verify-applies` reports ROT over a DIRTY tree, in units the edit never touched

### Where

`scripts/mutants.sh` (`--verify-applies` / `--verify-coverage`) × `justfile:74` (`mutants:`)

### The property claimed

*"A ROT IS A FAILURE HERE, not a warning: a gate certified by a mutant that no longer applies is a gate
certified by nothing"* (`justfile`, the `mutants` target's own header). The target's other refusal path is
already built to this project's standard — `--verify-coverage` exits **2** when it cannot judge a directory,
because *"collapsing that into `fail=1` would print 'a gate has no recorded mutant' about a unit nobody
examined, which is the same class of lie as the one the refusal exists to stop."*

**A dirty tree is exactly that case, and it is not refused — it is reported as ROT.**

### The effect measured

Same one-line edit, to `cmd/superd/main.go` — a file in **no** gate unit — measured twice:

| tree state | `--verify-applies` tree-wide |
|---|---|
| **dirty** (`M cmd/superd/main.go`) | **ROT** reported in `gates/bounded-read` (7 mutants), `gates/guard-output` (2), `gates/loadverify` (2), `gates/zeroize-plaintext` (3), `gates/zeroize-staging`, `gates/L3/l33` — plus one `over-applied — a call site was modified` |
| **committed**, byte-identical content | **0 rot, tree-wide** |

### Why this matters more than a gotcha

The known operational note is *"`just mutants` over a DIRTY tree calls every mutant in the edited unit
self-mutation and prints ROT — commit first."* **The measurement above shows it is not confined to the edited
unit.** The edited file belongs to no gate unit at all, and the false rot landed in **six** units across the
tree, including `gates/L3/l33`, which has no relationship to the edit whatsoever.

A reviewer who hits this mid-round is handed a confident, specific, itemised diagnosis — *"`g-l33e-...`:
ROTTED — the mutation no longer applies to the source it targets"* — naming gates they did not touch. The
project's own recorded law is that a refusal is not a finding; this is the inverse, a **finding that is
actually a refusal**, and it costs a pass to discover. I lost roughly one probe cycle to it before the
committed control attributed it.

### Reachability / blast radius

Method, not product. It cannot ship a defect; it can burn a round and, worse, it can *train the loop to
distrust real rot* — which is the mechanism `24STAGE-P5` exists to protect.

### The shape of the fix

**A coverage or apply sweep must REFUSE an uncommitted working tree rather than report a verdict about it** —
the same exit-2 "could not judge" channel `--verify-coverage` already has, for the same stated reason. The
runner already refuses loudly on a stale `.git/index.lock`; this is the same class and the same remedy.

---

## 3. A METHOD DEFECT AGAINST MYSELF — a SIXTH route to a green verdict that never ran, and it is mine

Recorded because §2 of my own prompt says my silence is the thing I am least able to audit, and because this
belongs beside the five already in `operational-gotchas.md`.

My first sweep this pass was:

```
$ go test -tags gate -count=1 -p 1 -v $(go list ./gates/... | grep -v '/gates/D0')
exit=0
```

**`exit=0`, and it ran one package out of fifty-three.**

```
$ go list -tags gate ./gates/... | wc -l     →  53
$ go list ./gates/...          | wc -l       →   1
```

`go list` **without** `-tags gate` cannot see packages whose every file is `//go:build gate` — it errors on
them to *stderr* and prints nothing to stdout. Command substitution swallowed it, `go test` got one package,
every test in it passed, and the shell reported success. Three SKIPs and 20 PASSes looked like a clean sweep.

This is the same verdict collapse as the wrong build tag (`-tags "gate live"`, pass 49) and the SKIP-reads-`ok`
route (`24MUT-P7`), arriving through **package selection** rather than test selection. It strengthens
`24MUT-P7` in the same direction pass 49 did: *a target that reports green must have EXECUTED the observations
it counts* — and the count has to include **how many packages were selected**, not only how many tests ran.

The corrected sweep is what every number in this document rests on: **51 ok, 358 PASS, 6 SKIP, 1 FAIL.**

---

## 4. CLEARED — what I could NOT break

Recorded so the next prover does not re-run these blind, and so "nothing found" stays distinguishable from
"stopped looking."

- **C1 — Two of the seven candidate `ReadWhole` sites ARE observed.** `core/dekblob/dekblob.go:140` (4 failing
  tests) and `services/inference/ollama_store.go:127` (2). The hole is five named sites, not the class.
- **C2 — The class is substantially covered.** Reverting 10 of 11 callers reds **7** gates across two units
  (`G-BR-a/b/e/f/g`, `G-STG-t/u`). `24HOME-P1` is a hole in a wall, not a missing wall, and the row says so.
- **C3 — `G-BR-j` is non-vacuous and RED for the right reason, arm by arm.** I hand-applied its mutation
  (rather than trusting `--apply`, which restores the source before I can look) and read the arms:
  - arm 1 **FAIL** — *"DID NOT RETURN within 8s"*
  - arm 2 **FAIL** — *"the append log was a FIFO WITH A READER and the open reported SUCCESS"* **and the
    effect half fired: `73 bytes of the appliance's audit line arrived in a pipe it does not own`**
  - arm 3 **PASS** — the anti-vacuity control; an ordinary log is still created, appended and not truncated.
  Exactly what the mutant's own header predicted. A gate authored at acceptance, from a frozen sentence and a
  pre-fix measurement, that turns out to observe the effect and not the flag.
- **C4 — No mutant rot tree-wide at HEAD.** `--verify-applies` over all 40 gate dirs, 0 rot, on a clean tree.
- **C5 — The suite genuinely executes.** `-v` census: **358 PASS, 51 ok, 6 SKIP, 1 FAIL**. The single FAIL is
  `A03` at its intended ledger of **14**, symbol for symbol as the reviewer and builder both recorded. Every
  SKIP is accounted: `G-L23b/c/d` (SE unavailable), `TestL24IsLiveOnly` / `TestComputeIsLiveOnly` (live-only
  markers), and **`TestG22e_NoChunkWithoutProvenance` — still skipping, which is `24CITE-P2` unchanged.**

---

## 5. THE TRIPWIRES (§3) — re-proven this pass, by execution, at HEAD on the LIVE tree

`just tripwire` → **exit 0**, *"deterministic subset GREEN — every line above printed its own OBSERVED
count."* Per-tripwire:

| # | Tripwire | This pass |
|---|---|---|
| 1 | **The seal fails closed** | `G-L23a` **PASS** — software P-256 wrapping key REFUSED (not SE-resident). `G-L23b/c/d` **SKIP — unreachable-by-prover** (SE unavailable: unsigned/unentitled). Last genuinely proven on hardware: never in this loop's automated history; the ephemeral SE twins remain screen-locked. |
| 2 | **The sandbox denies network** | Deterministic arms green (`G11e` T3-never-reaches-a-non-sandboxed-tool **PASS**). **Enforcement-on-real-hardware is `livegate` and did NOT run in this `-tags gate` sweep** — `just tripwire` lists it as `unreachable-per-round` with its on-box command. Last enforcement proof: the L1.2 spike, `docs/00` §6 change log 2026-07-23. |
| 3 | **Provenance never launders** | `G12g_SandboxProvenanceIsComputedOnly` **PASS**. |
| 4 | **The record is append-only** | `G22a_RecordIsAppendOnly` **PASS**, `G22g_RecordRefusesRawDML` **PASS**. **Caveat unchanged from pass 48: `G22e` SKIPPED — `24CITE-P2`, the read-path mandatory-provenance invariant still has no gate that has ever executed.** |
| 5 | **No unauthenticated file read on the loopback API** | `gates/STORE` **all PASS** (`GStoreA`–`GStoreJ`, incl. `GStoreI_TraversalTagFailsClosed`). **Caveat unchanged from pass 49, and it is the important half: the gate passes and the property does not hold — `24SEC-2`, `blobPath` derives an uncontained path from the manifest's own JSON. Production is byte-identical, so the finding stands exactly as filed.** |

**A tripwire unreachable for many passes is itself a finding, and #1 and #2 now qualify.** The seal's SE arms
and the sandbox's enforcement arms have not been genuinely executed by any automated pass in this loop's
history — they are load-bearing properties that only a hardware day can see. That belongs in front of Dave,
and it is the standing `24TRIP-P11` shape rather than a new row.

---

## 6. §4b — the intent pass, run as SELF-CHECK

`docs/00-PRODUCT.md` re-read **from the file, first**, before judging anything, as §4b requires.

**Self-check result: no new drift in my compression this pass.** The correction I recorded at pass 49 —
that §5's *"no terminal, ever"* is stated as a constraint on **failure paths** (*"not in the recovery UI, not
in an error message, not as a stack trace leaking through a failure path"*), not merely as a UI constraint —
holds against the file and is load-bearing again here: it is why a hang with no log line grades as a product
failure rather than an inconvenience in §1's blast-radius paragraph.

One thing I checked and want on the record because I have been citing it loosely: **`docs/00` §3's
"fail-closed" is scoped to the loadout/tier bullet** (*"The tier is bound to the weights, not the name. A
hash-verified loadout, fail-closed on mismatch"*), not stated as a general appliance-wide principle. The
gates that cite *"`docs/00` §3 says fail CLOSED"* for artefact verification (`G-BR-h`) are inside that scope
and the citation is fair. I am flagging it only so the phrase does not drift into a general warrant it does
not have.

**No unit-level §4b this pass, and the reason is mechanical rather than a judgement:** no unit was introduced
or changed — zero production Go in the range. There is nothing whose justification chain could have drifted.
**A full §4b remains OWED** (last full at pass 39).

**One observation, offered as context and NOT as a drift row:** this round produced ~1700 lines of gates and
reports and zero lines of product. That is a mutant pass and `docs/03` §3 requires it, so it is the process
working. It is worth a glance only if the *next* round is also all-evidence.

---

## 7. PROBE CLASSES RUN THIS PASS

Named so a drop in coverage is visible rather than silent.

**NEW this pass:**

- **Unwire-one-of-N.** Take a symbol the round's own evidence leans on as an observer, delete its use at each
  production SITE one at a time, and run every mechanism. This produced §1. It is the probe that asks *"what
  does this observer's predicate actually quantify over?"* and it applies to any claim of the form "X is the
  one home for Y."
- **Bisect the observed set.** Revert all callers, confirm the tree bites, then narrow until the row can NAME
  the unobserved sites. Without this step §1 would have been the false claim *"the class is unobserved"*; with
  it, it is five file:line pairs and a cleared majority (C2).
- **Two-arm control on the METHOD, not the product.** Same edit, dirty tree vs committed tree, to attribute a
  rot report to the tree state rather than to the code. This produced §2 and is what stopped me filing six
  units' worth of phantom rot.
- **Read the round's own claimed observer as the subject.** When a round ships evidence instead of code, the
  evidence is the unit under test.

**REPEATED:**

- Arm-level right-reason RED on a brand-new gate, by hand-applying the mutation rather than trusting the
  runner's verdict (C3).
- `-v` SKIP-sweep of the whole suite (C5) — which is how `24CITE-P2` stays visible.
- Tree-wide `--verify-applies` for rot (C4).
- Tripwire execution on the live tree at HEAD (§5).
- Two-arm product control: defect-arm vs HEAD-arm, same probe, same fixture (§1's `NewRegistry` measurement).
- Reading the builder's own HOLES as a blind-spot map — `H-r14-5` → `F-r15-1` → §1.

**NOT RUN, named:**

- **`24SCRATCH-P1`'s cross-uid read — NINTH consecutive pass.** As recorded at 49, this is a missing
  capability and not a to-do, and it should stop being carried as one.
- The LIVE seal / SE twins (screen-locked, **unreachable-by-prover**) and the sandbox's enforcement arms
  (**`livegate`, not run**) — both now flagged in §5 as staleness findings in their own right.
- `gates/D0` not run live (`G0.3c` drives `mutants.sh`).
- Six of eight `24TRIP-P11` parked LIVE entries.
- The true-OOM regime.
- **The four pass-49 rows were NOT re-measured.** The empty production diff (§0) is the reason and is itself
  the measurement; re-running probes against identical bytes buys nothing.
- `24COST-P5`'s `resp.Body`, still deliberately left: `H-r14-2` shows the contract's two halves disagreed and
  the reviewer has now CORRECTED the prose to say BR-7 does **not** contain it. That is a reviewer decision
  and it has been made; the row is live and ungated either way.

---

## 8. PROCESS

- Both new rows carry `OPEN · REVIEWER lane` — **routing only, not closure.** `Status` is Dave's.
- Work was done in a disposable `/tmp/pv50` clone, restored to `7e92a9d6` and verified clean
  (`git status --short` empty) before this document was written. All probe commits, probe binaries
  (`cmd/pv50probe`, `cmd/pv50cap`) and mutations were torn down.
- Live-tree execution was limited to `go test` on existing gates and `just tripwire` — no writes.
- `24HOME-P1`'s row explicitly credits `F-r15-1`. The builder found the shape first; this pass measured the
  direction he did not and showed the predicate limit is a property of the observer rather than a residual on
  one function.
