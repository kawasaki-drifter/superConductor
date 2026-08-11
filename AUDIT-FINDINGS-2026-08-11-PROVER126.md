# PROVER PASS 126 — out-of-loop falsifier

**HEAD at pass:** `e43f1ce7` (REPORT b96).
**Accepted since pass 125 (`f16d6c04`):** `gates/record-fault-performable-act` (r95, `180feeb6`) and its
discharge — `services/knowledge/record_repair.go` + `cmd/scd/record_repair.go` (b96, `d802aa98`, `69a38af6`,
`180ef28d`), the new `scd -repair-record-anchor <store>` capability.

**Orientation:** `--exam-residue` rc 0 before any run, and again after (below). Tree clean apart from the
untracked `.wip-parked/`. All probing in a `git clone` at `/tmp/p126`; the live tree carries only this file
and the appended row.

---

## 1 FINDING — `24REC-P17` (HIGH · REVIEWER lane, gate first)

### ⭐⭐ THE LAW: **AN ACT THAT CAN CREATE THE ARTEFACT IT ADJUDICATES CANNOT REPORT ON IT.** `RepairRecordAnchor` opens the store with a constructor whose contract is *"opens (creating if absent)"*, and asks `VerifyRecord` **before** it asks anything else — so a path that named nothing a moment ago answers **"this store's record attests as it stands"**, exit 0, at the one surface the operator is holding when they decide whether their mission is still there.

### WHERE

- `services/knowledge/record_repair.go:101` — `s, err := Open(storePath)`.
- `services/knowledge/store.go:136-140` — `Open`'s own contract: *"Open opens (**creating if absent**) the one
  file … It initialises the SCHEMA — record, corpus, and the append-only triggers."*
- `services/knowledge/record_repair.go:110-115` — the `VerifyRecord(ctx) == nil` early return, **above the
  whole refusal ladder**, returning `Acted:false, err:nil` and the sentence *"nothing to do — this store's
  record attests as it stands. If the appliance is still refusing its surfaces, it has not looked at the record
  since it was put right: RESTART it."*
- `services/knowledge/record_repair.go:134-139` — the guard that **is** written for this hazard and **cannot
  fire**: `!present` ⇒ decline, *"writing one here would mint an anchor over rows nothing attests, which is the
  wiped-reads-as-cold case the anchor exists to defeat (24REC-P2)"*.
- `cmd/scd/record_repair.go:146-149` — `!out.Acted` ⇒ log the note, **`return 0`**.
- `cmd/scd/record_repair.go:96-102` — the compose-failure branch that tells the operator to point the flag at
  *"this box's store file"* and supplies **no path**.
- There is **no `os.Stat`, no `IsNotExist`, no existence check of any kind** in either file (grepped, rc 1).

### THE PROPERTY CLAIMED

`gates/record-fault-performable-act/CONTRACT.md` §5 and the shipped comments: the act *"re-derives what the
record holds, asks the surviving half of the anchor whether that is what the anchor signed for, and puts back
ONLY the cell that could not be read"*; it **"DECLINES — non-zero, saying why — rather than papering over a
trail it cannot honestly put right"**; exit 0 means *the repair is done or there was nothing to do*; and
`record_repair.go:29` — **"THIS ACT AUTHENTICATES BEFORE IT WRITES, AND IT WRITES ONE CELL."**

The refusal ladder is genuinely careful. It refuses a short record, it refuses a replaced tail, it refuses a
missing anchor, it refuses a keyed store, and it re-asks the appliance's own verifier after it writes. **Every
one of those guards is below a branch that has already created the thing it is guarding.**

### THE EFFECT MEASURED

All four runs are the shipped binary built from `e43f1ce7` with no `-tags gate`, invoked from a neutral temp
CWD, exactly as the unit's own harness invokes it.

**RUN A — a path that names nothing (zero destruction, no adversary, no live box).**

```
$ ls /tmp/p126probe            # empty
$ scd -repair-record-anchor /tmp/p126probe/typo.db
scd: RECORD REPAIR — adjudicating the append-only record at "/tmp/p126probe/typo.db". …
scd: record repair: nothing to do — this store's record attests as it stands. If the appliance is still
     refusing its surfaces, it has not looked at the record since it was put right: RESTART it.
EXIT=0
$ ls -la /tmp/p126probe
-rw-r--r--  1 dave  wheel  57344 …  typo.db          ← the act created it
```

**RUN B — the positive control, so the finding is not about a broken fixture.** Five rows seeded through the
product's own writer, `24REC-P11`'s third state manufactured with one `UPDATE`: the act works exactly as
advertised — `record repair DONE — … put back to the 5 row(s) … Nothing was re-signed`, exit 0, cell back to
`integer|5`, `mac` unchanged.

**RUN C — the one-character typo at a genuinely faulted box (the highest-reachability variant; nothing is
destroyed).** Box booted over a seeded 5-row mission with the anchor cell damaged; `/v1/transparency` = **503**
and both channels publish
`SC-REPAIR-ACT: '/tmp/p126/scd' -repair-record-anchor '/tmp/p126probe/s5/run/store.db'`.
The operator mistypes one character (`stroe.db`):

```
scd: record repair: nothing to do — this store's record attests as it stands. … RESTART it.
ACT_EXIT=0
… so they restart, as instructed:
HTTP 503 after the repair reported success
run dir now holds:  store.db  (5 rows, count cell still `text`)   AND   stroe.db  (0 rows)
```

The file the act left behind is **not a stub** — it carries the full schema including `record_no_delete` and
`record_no_update`, i.e. a second, perfectly-formed, attesting store sitting in the run directory beside the
real one, indistinguishable from a legitimately cold appliance store.

**RUN D — the availability failure, end to end, on the gate's own verdict material.** `RULING-H1-SCOPE-2026-08-10`
(b) puts this in scope by name: no adversary, no key, no live box needed — a store lost to an unmounted volume,
a partial write, or an operator who moved it aside.

| step | observation |
|---|---|
| seeded 5 rows, box up | `GET /v1/transparency` → **200**, canaries `s4-0 … s4-4` all on the wire |
| store file gone | `run/` holds `address`, `pids`, `token` — no `store.db` |
| **the act, at the box's own store path** | *"nothing to do — this store's record attests as it stands … RESTART it"*, **exit 0**, and a 57344-byte store created at that path (0 record rows, 0 anchor rows) |
| the restart the act told them to perform | `GET /v1/transparency` → **200**, body **`[]`**, canaries served: **none** |

**A five-row mission became an empty attesting record, and the last thing the appliance told the operator was
that their record attests.**

### THE SHARP EDGE — the guard is real, and the larger destruction walks through it

`record_repair.go:134-139` refuses to mint an **anchor** over surviving rows, citing `24REC-P2` by name. RUN D
minted **the entire store** — record table, anchor table, keyed marker, triggers — and exited 0 calling it
*"nothing to do"*. The act is armed against the partial case and blind to the total one, because the total case
is resolved by `Open` two lines above the ladder and answered by `VerifyRecord` one line below it, where an
empty unkeyed store is *honestly* cold and *therefore* attests. **`VerifyRecord`'s green is correct; the act's
sentence about it is not.** The act reports a verdict about a FILE and then, in the same breath, makes a claim
about THE BOX (*"if the appliance is still refusing … it has not looked at the record since it was put right"*)
— and it has established no link whatever between the two.

### WHY THE GATE AND ITS MUTANTS BOTH MISS IT — the structural reason (`docs/06` §0)

1. **The fixture holds the axis constant.** `harness_test.go:114 prfSeed` creates a real store at
   `b.storePath` and asserts it attests *before* anything is done to it; `prfCarryOutAct` (`:348`) then runs
   the line the box printed. Only `G-PRF-a` and `G-PRF-b` run the act at all, and **both present it with a path
   that exists and holds the seeded mission**. Whether the named file exists is an axis of the act's input
   space that no arm varies. `G-PRF-c` never runs the act; `G-PRF-d` is an AST arm over the harness. Nothing in
   `gates/` exercises the `nothing to do` branch — grepped tree-wide.
2. **This is r95's own law, arriving inside r95's own unit.** *"A breach of the fixture rule is a property of
   the FIXTURE, and no mutant can ever catch it."* Same shape, different clause: no mutant of product source
   can red an arm over an input the fixture never supplies. And here there is nothing to mutate — a mutant
   would have to **ADD** the existence check to change the verdict, which is pass 97's law (a mutant for a
   NEGATIVE property must add code) pointing at a property nobody has written yet.
3. **The unit's §3 rule does not forbid the arm that would have caught it.** *Not creating a file* is not a
   means; presenting the act with a path the fixture deliberately did not seed costs the exam no capability the
   product fails to provide. The arm was available and was not written.
4. **The seam is between two units that are each correct.** `Open`'s create-if-absent is right for a boot path
   provisioning a cold appliance. The refusal ladder is right for a store that exists. The join is owned by
   neither, and it is where an adjudicator inherited a constructor.

### REACHABILITY / BLAST RADIUS

- **No adversary, no key, no live box, no destruction required.** RUN A and RUN C are a typo.
- **The product's own text sanctions the hand-typed route.** `cmd/scd/record_repair.go:96-102`, when
  `os.Executable()`/`filepath.Abs` fails, tells the operator to *"run this binary with `-repair-record-anchor`
  pointed at this box's store file"* and gives them **no path at all**.
- **The audience is the worst possible one.** `docs/00` §5 gives this box no terminal; the operator is at a
  recovery surface, holding a 503, with exactly one act available to them.
- **Exit 0 is the frozen contract.** `CONTRACT.md` §5 requires exit 0 when the repair is done or there was
  nothing to do, so a Track-B **L5.6 Repair button** — which `cmd/scd/record_repair.go:17` names as the
  intended future caller — renders this as SUCCESS with no human reading the sentence.
- **Blast radius is the recovery surface's truthfulness**, `docs/00` §3 (*"the system reports its own truth"*)
  and `docs/04` #5 at the one place the operator cannot check the answer. It is **not** a new write path into
  `record`: append-only holds (T4 green, non-vacuous, below), and RUN D's loss is caused by the availability
  failure — but the act is the thing that told the operator it had not happened, and left behind a store that
  makes the loss look like a cold boot.
- **Secondary:** a decoy `.db` in the run directory, byte-plausible as the real store, created by the appliance
  itself.

### THE SHAPE OF THE FIX — properties for the reviewer to gate, never code

**(P1) The act must not be able to create what it adjudicates.** It must establish that the named file existed
*before this invocation opened it*, and refuse otherwise — non-zero, with `ErrRecordAnchorNotRepairable`'s own
discrimination — saying *"there is no store at that path"* and never *"nothing to do"*. Note this is a property
about the **act**, not about `Open`: `Open`'s create-if-absent is correct for the boot path and must not be
changed there. The reviewer will want to decide whether the guard belongs in the act or in a
non-creating opener the act uses.

**(P2) A verdict about a FILE must not be phrased as a verdict about THE BOX.** The `nothing to do` sentence
asserts a causal relationship (*"the appliance … has not looked at the record since it was put right"*) between
a file it read and an appliance it never asked about. Either the act establishes that the path it was given is
the store the refusing appliance serves, or the sentence must stop claiming it. The same probe reaches this
without any typo: point the act at **another mission's healthy store** and it will tell the operator their box
is fine.

**(P3) The refusal ladder's guards must be reachable from every state they name.** `:134-139` refuses to mint
an anchor over surviving rows because of `24REC-P2`; the strictly larger act — minting the whole store — must
land on that same refusal or a stronger one. A guard placed below the branch that performs the act it forbids
is not a guard.

**(P4) For the gate:** the arm that catches this presents the act with a path **the fixture did not create**,
and requires a NON-ZERO exit. Two cells are worth separating — the path that never existed, and the path whose
store was removed after the box had served it (RUN D's shape, where the verdict material is the canaries not
coming back). Per the unit's §3, neither arm supplies a means: declining to create a file is not a capability.

---

## CLEARED — measured, recorded so the next prover does not re-run them blind

- **C1 — the sibling repair flag is NOT in this family.** `-repair-mission-commitment` pointed at a nonexistent
  path REFUSES (*"the mission key could not be established …"*); it reads and never writes, and it creates
  nothing. The hole is specific to the act that inherited a create-if-absent constructor.
- **C2 — the safety property the arc was built for HOLDS.** Short record (`DROP TRIGGER` + `DELETE seq>3` +
  damaged cell): **DECLINED**, exit 1, *"rows are missing from it … THIS ACT WILL NOT DO THAT"*. The laundering
  repair is not in the tree.
- **C3 — absent anchor row, rows surviving: DECLINED**, citing `24REC-P2`. The guard works where it is
  reachable.
- **C4 — the act refuses a directory** (`unable to open database file (14)`) and **refuses a file of random
  bytes** (via the engine-words seam, with the `L5.6` sentence). Both are honest.
- **C5 — the positive control passes** (RUN B): the built capability does what `24REC-P15` (a) says it does.
- **C6 — the act line the box publishes is correct.** Absolute, shell-quoted, both channels, runs as printed
  from a neutral CWD. Pass 125's relative-path law does **not** reach it: `filepath.Abs` runs inside the daemon,
  against the daemon's own CWD, so a box started with a relative `-run-dir` composes a line consistent with the
  store it actually opened.
- **C7 — `--exam-residue` rc 0 at orientation and again after every run.** No gate was run concurrently with a
  daemon; no two exam-applying targets overlapped; nothing was committed while a gate ran.
- **NOT re-filed:** the unkeyed `struct:` anchor tag is forgeable to a DDL attacker (`24REC-P2`, known and
  documented at `record_chain.go:65-67`); and the scope question about whether `24REC-P15` (a) is a new
  capability *"recover"* covers is **Dave's**, already queued, and untouched here.

## TRIPWIRES — every one executed this pass

- **T1 — the seal fails closed: GREEN.** `go test -tags gate -p 1 -count=1 ./gates/seal-absence/...
  ./gates/artefact-attestation/...` → `ok … seal-absence 40.954s`, `ok … artefact-attestation 3.026s`, rc 0.
- **T2 — the sandbox denies network by enforcement: GREEN.** `go test -tags 'gate livegate' -p 1 -count=1
  ./gates/L1.2/...` → `ok … 7.687s`, rc 0.
- **T3 — provenance never launders: UNREACHABLE-BY-SURFACE, re-measured not assumed.** `POST /v1/ask` answers
  *"verb not yet built … blocked on H-verbs-a and the LIVE inference binding"*, so no tier-carrying response
  exists to promote. Last genuinely proven pass 121. ⚠️ Standing: T3 guards the wire; nothing guards the
  provenance's ORIGIN.
- **T4 — the record is append-only: GREEN and NON-VACUOUS.** Precondition asserted first — 3 real rows through
  the product's own writer, record attests — then four statements, each refused with
  `record is append-only (docs/02 L2.2) (19)`: `DELETE FROM record`, `DELETE … WHERE seq=1`, `UPDATE … data`,
  `UPDATE … row_hash`. Rows 3 → 3.
- **T5 — no unauthenticated read on the loopback API: GREEN.** All 14 routes swept with no credential:
  **13 × 401**, `/v1/status` the documented carve-out. Seven traversal shapes through `tag=` and `q=`
  (`../`, `%2f`, `sha256:../`, `....//`, absolute, deep-prefix, double-encoded) ⇒ **0** `root:` hits.

## PROBE CLASSES RUN THIS PASS — 5, and (1) is NEW

1. ⭐⭐ **THE ABSENT-SUBJECT PROBE: hand an adjudicating act a path to the artefact it adjudicates, where the
   artefact is not there.** The general form is *"what does this verdict mean when its subject does not
   exist?"*, and it is worth running against every reader, verifier and repair the appliance has — the
   constructor that creates-if-absent is a very common inheritance. **The whole finding is one `ls` away and
   125 passes did not run it**, because a prover, like a fixture, seeds what it is about to measure.
2. The refusal-ladder reachability probe: enumerate the states a guard names, and check the guard is *above*
   every branch that could perform the act it forbids (this is what turned RUN A into RUN D).
3. The typo/adjacent-input probe at an operator-facing surface: perturb the one input a human retypes, and read
   what the appliance says about it.
4. The seam probe across two correct units (`Open`'s create-if-absent × an adjudicator's early return).
5. Tripwire re-execution (T1, T2, T4, T5 by execution; T3 re-measured as unreachable).

⚠️ **ON MY OWN BLIND SPOT.** Class (1) is new and it should not have been. The prover's own habit is the
fixture's habit: every probe in this project's history has built the store it was about to break. The residual
this pass did not reach: the same absent-subject question is unasked of `-repair-mission-commitment`'s
*artefact* path (C1 clears the flag, not the class), of `ReopenCorpus`'s staging inputs, and of every other
place the product opens a path it believes it owns. Also unreached: the act's behaviour under a genuinely
concurrent live writer, and `Store.Close`'s discarded WAL fold-in inside the repair invocation.
