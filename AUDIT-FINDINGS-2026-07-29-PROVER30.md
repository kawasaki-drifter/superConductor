# AUDIT FINDINGS — PROVER pass 30 (out-of-loop falsifier)

**HEAD audited:** `dbc5c77`
**Last prover row:** pass 29 at `a34a769` (`7750c38`)
**Delta:** 6 commits — `7e03747` (reviewer: G0.10 + the 24TRIP-P7/P8/P9 fixes), `2a8af40` (7 mutants),
`a8442fa` (2 mutant repairs), `bce6292` (G0.7 control ordering), `eb9a411` (REVIEW + change logs),
`dbc5c77` (builder frontier-DRY report). **No product `*.go` changed** —
`git diff 7750c38 dbc5c77 --name-only | grep '\.go$' | grep -v '^gates/'` is EMPTY. The whole delta is
the tripwire-observation mechanism this role's last three passes opened.

**Verdicts RUN, not read.** Toolchain Go 1.26.4 darwin/arm64, codesigning identity present
(`Apple Development: dave@davehill.org (DUQ6HW6GK5)`). All probes executed in a throwaway
`git clone` at `/tmp/pv30`, torn down; the live tree carries only this file, one `OPEN-FINDINGS.md`
row and one `AUDIT-LOG.md` row.

---

## Baseline at `dbc5c77`, measured before any probe

| Mechanism | Result |
|---|---|
| `go build ./...` | exit 0 |
| `go build -tags gate ./gates/...` | exit 0 |
| `just gates` | 46 `ok`, `gates/antipattern` FAIL — `TestA03_NoTestOnlyExports` **only**, **13 symbols = exactly the floor** (grounding.Validate/CanCiteAs, prompts.Names, agent.NewTool, guard.Unspotlight, MakeOrphanScratchForTest, plugin.Load/NewManifest, seal NewSEKey/NewSoftwareKey/SealDEK/UnsealDEK/NewSealedStore). No new dead wire behind the expected red. |
| `just mutants` | exit 0 |
| `just tripwire` | exit 0, 18 deterministic lines green, seal line `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared)` |
| `go test -tags gate -count=1 ./gates/D0/` | `ok 98.394s` |

The 24TRIP-P8 fix is confirmed field-real: the seal line now prints the arithmetic
`(1 ran, 3 skipped, 4 declared)` where at `a34a769` it printed `(3 skipped)` and the declared count was
inert. The 24TRIP-P9 fix is confirmed by construction at `scripts/tripwire-observe.sh:100,98` — both
counters now read `go test -json` `Action` events.

---

## F1 — **24TRIP-P10 (HIGH): a tripwire index line declares its NAME and its COUNT, but not WHAT IT OBSERVES. Repointing `--run` at any other test with the same test-count keeps every mechanism green while the §3 property leaves the round.**

### Where

- `gates/D0/g10_tripwire_membership_test.go:63-67` — `type declaredObs { label string; want int; sec3 int }`.
  There is no field for the test pattern or the package.
- `gates/D0/g10_tripwire_membership_test.go:76-96` — `declaredIndex`, the 19-entry declaration that
  24TRIP-P7's fix makes load-bearing.
- `gates/D0/g10_tripwire_membership_test.go:301-330` — `observedIndex`, the parser that turns the recipe
  into the observed set. Its `switch` has exactly two arms: `"--label"` and `"--want"`. `--run`, `--pkg`,
  `--tags`, `--skip` and `--bin` are read off the line and discarded.
- `justfile:57-252` — the `tripwire` recipe; the affected lines measured below are `:86-88`
  (`record-append-only (EFFECT)`, `PROMPT-PROVE` §3 #4) and `:107-109`
  (`provenance-never-launders`, §3 #3).
- `scripts/tripwire-observe.sh:100` — `go test -json -tags "${tags}" -count=1 -run "${run}" "${pkg}"`.
  The observer faithfully counts whatever selection it is handed; it has no way to know the selection is
  the wrong one.

### The property claimed

`justfile:44-46`: *"the properties whose SILENT regression is unrecoverable in the field — re-checked
EVERY round, unconditionally"*. `gates/D0/g10_...:28-31`: *"Deleting a recipe line reds this gate;
deleting the declaration too is a deliberate retirement that edits a FROZEN gate."* And the line the
recipe prints — `record-append-only (EFFECT) -> ./gates/L2.2/ TestG22g_RecordRefusesRawDML
[g22g-drop-triggers] green (1/1 EXECUTED this round)` — is a claim that *that named test* ran *this
round* and *those teeth* prove it.

### The effect measured

**Repro A — the minimal one. ONE token changed in `justfile`, nothing else in the tree touched:**

```
-        --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \
+        --run 'TestG22a_RecordIsAppendOnly' --pkg ./gates/L2.2/ \
```

Measured:

```
$ just tripwire ; echo $?
  record-append-only (surface)  -> ./gates/L2.2/ TestG22a_RecordIsAppendOnly  [g22a-add-delete-method]  green (1/1 EXECUTED this round)
  record-append-only (EFFECT)   -> ./gates/L2.2/ TestG22a_RecordIsAppendOnly  [g22g-drop-triggers]      green (1/1 EXECUTED this round)
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
0

$ go test -tags gate -count=1 ./gates/D0/
ok  	superconductor/gates/D0	97.804s
```

Two index lines now point at the *same* test. `TestG22g_RecordRefusesRawDML` — the EFFECT half of §3 #4,
the one gate that observes the append-only triggers rather than the absence of a Go `Delete` method — did
not run, and the line that says it did is still printed, still carries its teeth, still says
`EXECUTED this round`. G0.6, G0.7, G0.8, G0.9 and G0.10 are all green over it.

**Repro B — the composite, i.e. the finding with its consequence attached.** On top of Repro A, one
build-tag character on the now-unobserved gate (`gates/L2.2/g22g_raw_dml_test.go:1`,
`//go:build gate` → `//go:build gate && livegate` — the exact edit prover pass 28 used to open
24TRIP-P6), then the certified mutation applied to the *product*
(`sh gates/L2.2/mutants/g22g-drop-triggers.sh`, which removes `record_no_update` and `record_no_delete`
from `services/knowledge/store.go:129-130`):

| Mechanism | Verdict |
|---|---|
| `just tripwire` | **exit 0**, `record-append-only (EFFECT) … green (1/1 EXECUTED this round)` |
| `just gates` | **unchanged from baseline** — 46 ok, `--- FAIL: TestA03_NoTestOnlyExports` only |
| `just mutants` | **exit 0** — `all gates in gates/L2.2 have a recorded mutant` |
| `sh scripts/mutants.sh --apply-all gates/L2.2` | **exit 0**, `MUTANT PASS (PARTIAL): 12 mutant(s) made their gate RED. 1 livegate mutant(s) DEFERRED` → `g22g-drop-triggers.sh: DEFERRED to the box (livegate…)` |
| `go test -tags gate -count=1 ./gates/D0/` | **ok 99.321s** |

And the property is genuinely gone. Temporarily restoring only the build tag and running the gate that
is supposed to catch this:

```
$ go test -tags gate -count=1 -run TestG22g_RecordRefusesRawDML ./gates/L2.2/
    g22g_raw_dml_test.go:63: G2.2g FAILED — a raw UPDATE against the record SUCCEEDED. The append-only
    guarantee is enforced by the record_no_update trigger (store.go), and it is gone. store.go:99 claims
    'even raw SQL against the file is refused'; it is not. An audit trail you can edit is a diary.
--- FAIL: TestG22g_RecordRefusesRawDML (0.01s)
```

The gate works. It is simply not in the round any more, and the index says it is.

**Repro C — generality: the hole is not same-package, and it reaches other §3 properties.** `§3 #3`
(*provenance never launders* — a `docs/00` §3 bullet in its own right) repointed **across packages**:

```
-        --run 'TestG12g_SandboxProvenanceIsComputedOnly' --pkg ./gates/L1.2/ \
+        --run 'TestGStoreD_AvailableIsCheap' --pkg ./gates/STORE/ \

$ just tripwire ; echo $?
  provenance-never-launders  -> ./gates/STORE/ TestGStoreD_AvailableIsCheap  [g12g-launder-measured]  green (1/1 EXECUTED this round)
TRIPWIRE: deterministic subset GREEN
0
$ go test -tags gate -count=1 ./gates/D0/
ok  	superconductor/gates/D0	97.586s
```

Note what that line now reads: a `gates/STORE` test, carrying teeth (`g12g-launder-measured`) that live
in `gates/L1.2/mutants/`. G0.8 resolves teeth names against a tree-wide index, so even the
teeth↔package binding is unchecked — the two halves of the line can name different units and nothing
objects.

**The bound, stated so the reviewer does not over-build.** The repoint cannot point at *nothing*: a
`--run` matching no test gives `ran=0` against `want=1` and the observer reds — that is 24TRIP-P6's fix
working. The hole is exactly: **any `--run`/`--pkg`/`--tags` combination that yields precisely `want`
passing top-level tests is accepted, whatever those tests observe.** In a tree of 46 green gate packages
that is a large supply of substitutes, and the cheapest one is always a neighbour in the same package.

**One accidental detector, worth naming so it is not mistaken for the mechanism.** Repointing the
`no-unauthenticated-file-read` line (§3 #5) *does* red `gates/D0` — but not by any membership rule. It
reds because `gates/D0/mutants/g10-delete-a-tripwire-line.sh:29-32` anchors on that line's full three
physical lines *including the `--run` value*, so the edit rots the mutant and `--apply-all` reports
`FAILED TO APPLY — the mutation did not take`. One line out of nineteen is covered, by coincidence of
where a mutant author happened to put an anchor, and the coverage is a rot report rather than a
membership verdict. The other eighteen are open.

### Why the gate and its mutants both missed it (`docs/06` §0)

24TRIP-P6 unified index and execution. 24TRIP-P7 made *membership* a declaration. Both corrections moved
one level up the same axis — **how many observations are there** — and the axis they did not move on is
**what each observation is of**. The declaration is `{label, want, sec3}`: a name, an arity, and a
category. The name is prose typed by the same author who types the `--run`, so the binding between them
is an author's intention, not a checked fact — which is the hand-maintained status ledger `docs/00` §3
forbids, surviving inside the mechanism built to abolish it.

The seven new mutants inherit the model exactly. `g10-delete-a-tripwire-line` removes a line;
`g10-lower-a-declared-count` changes a `--want`; `g10-drop-the-parked-sec3-entry` removes a parked
marker; the four G0.7 mutants perturb the observer's logic or forge a printed line. Every one of them
perturbs a field the declaration *declares*. A mutant that changes `--run` was not written because the
model of the defect is *"the index loses an entry"* and this defect is *"an entry keeps its name and
changes its meaning"* — the same shape as 24TRIP-P7's own diagnosis one turn earlier (*"an author writes
something dishonest"* vs *"an author writes nothing at all"*), rotated once more.

G0.7 cannot see it either: it judges whether a green claim in the executed block was *produced by an
observation* rather than typed by hand. Here it was produced by a real observation. The observation was
just of the wrong thing, and "the wrong thing" is not a category G0.7 has.

### Reachability / blast radius

**Live at HEAD, all five `PROMPT-PROVE` §3 properties, no gate edit required.** Every §3 property is
carried by an executed line in `justfile:57-252` and every one of those lines is repointable by editing
a quoted string in a `just` recipe — the file the loop touches most often and the one file in the tree
that no gate treats as frozen. Two of the five (#3, #4) measured above; #1 and #5 are the same shape
(#5 has the accidental mutant-rot detector described above, #1 additionally carries `--bin`, which is
also undeclared); #2 is parked, not executed.

The realistic arrival is not sabotage, it is the **lazy green**: a tripwire line goes red because a test
was renamed, split, or moved, and the cheapest repair — repointing `--run` at the neighbour that is
still green — is indistinguishable from the correct one in every mechanism, in review, and at a glance
in the recipe's output. The composite in Repro B is then one ordinary build-tag edit away, and at that
point the append-only record is editable by any raw connection to the file while `just gates`,
`just mutants`, `--apply-all` and `just tripwire` are all green.

### Fix property — for the reviewer to gate, not code

1. **The declaration must name the observation, not just the line.** `declaredObs` needs the `--run`
   pattern and the `--pkg` (and for tripwire #1, the `--bin` route) as declared fields, compared exactly,
   so changing what a tripwire observes is an edit to a frozen gate with a `gates/D0/CONTRACT.md` change-
   log entry — the identical bound 24TRIP-P7 established for *adding and removing* lines, extended to
   *repointing* them. This is a field addition to an existing mechanism, not a new one.
2. **Two index lines must not select the same tests.** The duplicate `--run`/`--pkg` pair in Repro A is
   the tell that survived every check and is cheap to forbid outright.
3. **The teeth must live in the unit the line observes.** A `--teeth` name resolving into a different
   unit's `mutants/` directory than the `--pkg` (Repro C) is a broken claim on its face; G0.8 already
   builds the index it needs to see this.
4. **`--skip` and `--tags` belong in the declaration too** — same argument, same one-line cost. (The
   builder independently reached the `--skip` half; see F-fd-6 in `REPORT-frontier-dry-eb9a411.md`.)
5. **The mutant that certifies this must change `--run`, not delete a line.** A `g10-repoint-` mutant on
   a line *other than* `no-unauthenticated-file-read`, because that one is already incidentally covered
   by `g10-delete-a-tripwire-line`'s anchor and would certify the wrong thing.

---

## Confirmed, not mine: the builder's F-fd-5 has no ledger row

`REPORT-frontier-dry-eb9a411.md` (builder, `dbc5c77`) records **F-fd-5 (HIGH, live)**: G0.6/G0.7/G0.8/
G0.10 are all predicates over the recipe's *text*, and **nothing in the repository executes
`just tripwire`**. I confirmed the mechanical half by inspection —
`grep -rn tripwire drive.sh scripts/*.sh justfile` returns no invocation outside the recipe's own body
and its comments — and it is consistent with everything measured above.

**It has no `OPEN-FINDINGS.md` row.** That is `24LEDGER-P1` (HIGH, already open) recurring on a live
HIGH: a finding recorded only in a role's own report does not reach the ledger, so it does not reach the
reviewer's lane. I am not writing the builder's row for them; I am recording that the gap is now
carrying real load, which is what 24LEDGER-P1 predicted.

**24TRIP-P10 is orthogonal to F-fd-5, and this is the discriminator that matters:** F-fd-5 says the
round never asks the question. 24TRIP-P10 says that **even when the question is asked, the answer is
green** — every measurement above is `just tripwire` actually executed, exit 0. Fixing F-fd-5 (wiring
the recipe into the round) would not touch this finding.

---

## §3 TRIPWIRES — re-proven this pass

| # | Property | This pass |
|---|---|---|
| 1 | **The seal fails closed** | **UNREACHABLE-BY-PROVER, SEVENTH CONSECUTIVE ROUND.** Binary built and codesigned (identity present), `TestG_L23[abcd]_` → **1 ran / 3 skipped / 4 declared**; `ioreg -n Root -d1 -a \| grep -c CGSSessionScreenIsLocked` = **1**. The SEP will not issue a key while the console is locked. Capability is present; **schedule is the blocker**, unchanged since pass 24. Last genuinely proven 4/4: `2026-07-28`, Q4 acceptance (`a508f00`). See the OPERATOR-lane note below. |
| 2 | **The sandbox denies network** | unreachable-by-prover (LIVE Seatbelt, `//go:build gate && livegate`). Last LIVE-proven round 5 (`f86de7b`); `services/` byte-identical since — no product `*.go` in this delta. |
| 3 | **Provenance never launders** | GREEN by execution — `TestG12g_SandboxProvenanceIsComputedOnly` 1/1. The tier half (`G1.3e`) remains LIVE/unreachable. **Caveat: this line is repointable — F1 Repro C.** |
| 4 | **The record is append-only** | GREEN by execution — surface (`G22a`) 1/1, EFFECT (`G22g`) 1/1, DDL tamper-evidence (`TestG_L22h_`) 5/5, reopen unsealed (`G-REOPEN-g`) 1/1, reopen sealed (`G-REOPEN-e`) 1/1. **Caveat: F1 Repro A/B.** |
| 5 | **No unauthenticated file read on the loopback API** | GREEN by execution — `TestGStoreI_TraversalTagFailsClosed` 1/1. |

Plus, executed and green this round: `injection-tag-at-ingest`, `no-fake-controls (A04)`,
`antipattern-live-set (A01/A02/A05)` 3/3, worthalook pull-only + empty-not-null, the four guard-output
content-guard lines, zeroize canary, orphan-scratch sweep.

**OPERATOR-lane, and `PROMPT-PROVE` §3 requires me to put it in front of you:** tripwire #1 — the seal,
which `docs/00` §3 makes the whole capture story — has been unobservable for seven consecutive automated
passes, and **the cause is not a hardware limit.** The box has the identity, the binary signs and runs,
and one of the four members (`G-L23a`, which needs no SE) executes every round. The other three skip
because the unmanned round fires against a **locked console**. A property this load-bearing being
visible only when a human happens to be at the box is a standing gap in the automated regime, and the
remedy is a scheduling decision, not a code one.

---

## Cleared — probes that failed to escape, recorded so the next pass does not re-run them blind

- **C1 — forging `Action` events through a test's stdout.** Confirmed closed. Everything a test prints
  arrives inside an `Output` event with the inner quotes backslash-escaped, so
  `"Action":"pass",[^}]*"Test":"[^"/]+"` cannot match it. The 24TRIP-P9 fix holds on both paths;
  `-test.v=test2json` is load-bearing on the `--bin` path exactly as the REVIEW states.
- **C2 — pointing `--run` at nothing.** Reds correctly (`ran=0` vs `want`). 24TRIP-P6's fix is intact.
- **C3 — lowering a declared `--want`.** Reds — `g10-lower-a-declared-count` certified, and the
  declaration in `declaredIndex` is compared both directions.
- **C4 — the `--skip unreachable` short-circuit (F-fd-4 / 24TRIP-P8).** Re-verified FIXED by execution:
  the seal line now prints `(1 ran, 3 skipped, 4 declared)`, and membership is checked under every
  policy at `scripts/tripwire-observe.sh:126`.
- **C5 — a new dead-wire export slipping in behind the permanent A03 red.** A03 = **13, exactly the
  floor**; symbol list identical to the recorded ledger.
- **C6 — the mutant runner leaving a mutation live.** `--apply-all gates/L2.2` was run to completion
  (never piped — 24RUN-P3), and `git status --porcelain` was empty at teardown of every probe.
- **C7 — `--pkg` pointing at a package that fails to build or has a red neighbour.** Reds via the
  observer's `rc` check; the antipattern lines demonstrate the intended behaviour (a `-run` selection
  that excludes A03 is green in a permanently-red package).

## Probe classes run this pass

1. **Declaration-completeness** — for each argument the observer accepts, ask whether any gate declares
   it. Produced F1. (`--label` ✓, `--want` ✓, `--sec3` ✓, `--run` ✗, `--pkg` ✗, `--tags` ✗, `--skip` ✗,
   `--bin` ✗.)
2. **Substitution rather than deletion** — where the last two passes deleted and corrupted, this one
   *swapped*: same name, same arity, different referent. This is the class that found F1 and it is the
   class the loop's own mutants do not contain.
3. **Composite-with-consequence** — never stop at the green lie; carry it through to a live product
   mutation and re-measure all four mechanisms (Repro B).
4. **Cross-unit binding** — does a claim that spans two units (`--teeth` in unit X, `--pkg` in unit Y)
   get checked at the join? (Repro C: no.)
5. **Accidental-detector isolation** — when a probe reds, re-read the *reason*. Repro A on line #5 reds
   for mutant rot, not membership; treating that as coverage would have hidden the finding.
6. **Forgery-channel re-test** — re-attack the channel a fix just closed (C1).
7. **Standing-state re-measurement** — A03 floor, tripwire staleness, tree cleanliness.

**Not run this pass, and named so the gap is visible rather than silent:** no probe of the product
itself (there was no product delta — the last five passes have all landed in the tripwire mechanism);
no LIVE hardware probe (sandbox enforcement, tier swap, SE seal); no ingestion/corpus probe; no loopback
API surface sweep. If the next several passes also produce findings only in `gates/D0`, that is a
signal about where this role is looking, not evidence that the product is sound.

---

## §4b — intent pass

**Self-check first, per §4b.** I re-read `docs/00-PRODUCT.md` from the file before judging anything.
My working summary — air-gapped single-box NATSEC appliance; three verbs ANSWER/REPORT/COMPUTE; the
§3 bullets are the product and not tradeable; crypto-shred under one SE key, passive capture-response;
no terminal ever; the system reports its own truth with `never-fired` as a runtime state — matches the
file. **No prover self-drift to record this pass.**

**Drift candidate examined and DISMISSED, recorded because the examination is the point.** The loop has
now spent five consecutive rounds (24TRIP-P1…P9, G0.6…G0.10, `scripts/tripwire-observe.sh`, twelve
mutants) on machinery that gates the *method* rather than the product, while the builder has run four
consecutive measure-report-stop passes with the queue exhausted. That looks like drift, and I checked
it two ways before dismissing it:

- The justification chain reaches `docs/00` directly, not via scaffolding: G0.10 → the `tripwire` recipe
  → `PROMPT-PROVE` §3 → the `docs/00` §3 bullets (append-only record, provenance never launders,
  crypto-shred seal) and `docs/00` §3's *"no hand-maintained status ledger"*. Each link is a property
  the product genuinely has to hold.
- The reason the loop has no product work is **by design, not by drift**: `BUILD-QUEUE.md:83` records
  the operator decision that *"L5 (all units) + the app bundle / packaging"* are Track B, human-led,
  explicitly *"do not scaffold SwiftUI"*; `docs/00` §6 (2026-07-27) puts the v1.0 completion set there;
  and Docling PDF ingestion is LIVE-laned. The loop is off product because the remaining v1.0 work is
  not the loop's to do.

So: **no OPERATOR-lane drift question this pass.** The one thing I would put in front of you is not
drift but the staleness note above — tripwire #1, seven passes, schedule not capability.

---

## Teardown

`/tmp/pv30` removed. Every probe reverted before the next; `git status --porcelain` empty in the clone
at teardown. The live tree carries this file, one `OPEN-FINDINGS.md` row (24TRIP-P10) and one
`AUDIT-LOG.md` row, and no other change.
