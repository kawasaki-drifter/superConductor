# REVIEW r75 — gate `24SPILL-P36`+`-P37` as one unit, gate `24SPILL-P35`, and pay the mutant debt `H-dry75-1`

**HEAD at start:** `be0b4c8b` (prover out-of-loop round 7, which filed `24SPILL-P37`).
**HEAD at end:** `9ae77deb`. **Product code changed: none.** Four commits, all under `gates/`.

**Phase:** **C — the builder is idle and the frontier is un-gated.** `REPORT-frontier-dry-builder-ebbeb06b.md`
measured that four ways and built nothing, correctly; `REVIEW-r74` §8 recorded the un-gated frontier as a
debt; the builder recorded the *second consecutive* empty builder lane as `H-dry75-5`. **Three `OPEN ·
REVIEWER` rows were live and all three are now gated.**

---

## §1 What I did

| | |
|---|---|
| **`gates/seal-image`** — NEW, gate-first | `CONTRACT.md` + `g_img_seal_image_test.go`. **`24SPILL-P37` (HIGH) and `24SPILL-P36` (HIGH) in ONE unit.** 4 arms: `G-IMG-a`/`-b`/`-d` **RED at HEAD**, `G-IMG-c` **GREEN**. |
| **`gates/record-custody`** — NEW, gate-first | `CONTRACT.md` + `g_rec_record_custody_test.go`. **`24SPILL-P35` (MED), un-gated for three passes.** 3 arms: `G-REC-a` **RED at HEAD**, `G-REC-b`/`-c` **GREEN**. |
| **`gates/artefact-attestation`** — ACCEPTED | 3 mutants written, `--apply-all` **3/3 RED**, attribution measured as a full diagonal, change-log row landed. **`H-dry75-1` discharged.** |

### The `--apply-all` result, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/artefact-attestation
  g-aa-a-the-far-end-inherits-the-local-cache.sh: RED  (gate TestGAAa_TheBindingHoldsWhenTheTokensAreProduced caught it, -tags 'gate'; GREEN before the mutation)
  g-aa-b-the-rostered-tier-is-the-answers-tier.sh: RED  (gate TestGAAb_ASelfReportIsNotAnArtefactIdentity caught it, -tags 'gate'; GREEN before the mutation)
  g-aa-c-the-record-carries-the-prose-and-not-the-identity.sh: RED  (gate TestGAAc_TheAnswerAndTheRecordNameTheArtefact caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies  gates/artefact-attestation → all 3 recorded mutant(s) still apply
$ sh scripts/mutants.sh --verify-coverage gates/artefact-attestation → all gates have a recorded mutant that still applies
$ go test -tags gate -count=1 ./gates/artefact-attestation/            → ok  2.543s
```

### The new units, verbatim

```
$ go test -tags gate -count=1 -p 1 -v ./gates/seal-image/
--- FAIL: TestGImgA_TheWalIsPartOfTheDatabase (16.12s)
--- FAIL: TestGImgB_AnImageThisProductCannotOpenIsNotSealedInSilence (5.79s)
--- PASS: TestGImgC_AnHonestMissionIsNotPunished (19.22s)
--- FAIL: TestGImgD_AReaderIsNotAWriter (11.55s)
FAIL  superconductor/gates/seal-image  53.051s

$ go test -tags gate -count=1 -p 1 -v ./gates/record-custody/
--- FAIL: TestGRecA_TheOperatorsRecordReadServesWhatWasAppended (3.88s)
--- PASS: TestGRecB_AnObjectOutOfTheRemovableClassDoesNotCostTheRecord (7.69s)
--- PASS: TestGRecC_TheBoundOnTheRecordReadStays (3.86s)
FAIL  superconductor/gates/record-custody  15.683s

$ go vet -tags gate ./gates/...   → rc=0, no output
$ just mutants | grep -c MISSING  → 18   (17 before; see §8 for the delta read by NAME)
$ ls /Volumes | grep -c '^sc-'    → 0    (no arm leaked a RAM scratch)
```

## §2 `24SPILL-P36` AND `24SPILL-P37` ARE ONE UNIT, AND THE REASON IS THE BUILDER'S MEASUREMENT

This is the first time two `OPEN-FINDINGS` rows have been gated as one unit in this family, so the
justification is stated first and it is not convenience.

`REPORT-frontier-dry-builder-ebbeb06b.md` §2 Q3: the obvious implementation of `24SPILL-P36`'s fix is
`parseCheck(s.workPath)` beside the `os.ReadFile`, **and sqlite opens by path.** Under `24SPILL-P37`'s
condition a path-parse opens `work.db` **and** `work.db-wal`, replays the WAL, finds a perfectly sound
three-row mission, and answers **CLEAN** — about a database the seal does not capture.

**Gated apart, that implementation is green on every `P36` arm and closes nothing. Gated together, `G-IMG-a`
reds it.** The converse holds too, which is why they are not one *arm*: a checkpoint that makes the image whole
says nothing about whether it parses.

⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS**, and these two rows are one statement's two halves —
*the bytes I am sealing are not the database.* Splitting them would have licensed the exact fix the builder
warned about, one round after it warned.

**Measured at HEAD, and the two findings' own sentences arrive as filed:**

```
G-IMG-a  control: Close <nil>, opens twice, 3 chunks + 3 record rows
         holder:  Close <nil>, then "it was sealed attesting 3 record row(s) (tail 1876675ffd3e) and the
                  store inside it carries 0 (tail )"
G-IMG-b  Close <nil>, then "knowledge: open working store: knowledge: schema …: database disk image is
         malformed: malformed database schema (sc_img_p36_mismatch) (11)"   ← docs/00 §5 forbids this by name
G-IMG-d  the writer's refusal and the reader's refusal are BYTE-IDENTICAL, and one of them accuses a
         writer over a process that took no write lock
```

## §3 🚨 I DID NOT GATE `24SPILL-P37`'s OWN PROPOSED DISCRIMINATOR, BECAUSE I MEASURED IT AND IT IS FALSE

`24SPILL-P37` (P-a) says: *"a surviving `workPath+"-wal"` is that statement and it is one `os.Stat`, O(1), not
O(schema)."* Before freezing an arm on it I measured it. On this host, `/usr/bin/sqlite3` closing a WAL
database as the **last** connection leaves:

```
t+0ms    work.db 8192   work.db-wal 0   work.db-shm 32768
t+50ms   work.db 8192   work.db-wal 0   work.db-shm 32768
t+500ms  work.db 8192   work.db-wal 0   work.db-shm 32768
```

**The `-wal` survives an honest close, at length zero.** `os.Stat` existence would refuse every honest
mission, which is `gates/seal-image` §2 P5. The builder's own Q5 measured the `modernc` driver *removing* both
under `file:%s`, so **existence-vs-length is host- and driver-dependent**, and the honest position is that the
fix must measure it on the product's own close rather than inherit it (§3.3, §6.4 of the contract).

⭐ **SO NO ARM IN THE UNIT OBSERVES THE SIDECARS AT ALL.** Every verdict is the rows served after two boots.
This is the finding's fix advice being treated as advice, and it is recorded as a deliberate departure in the
contract's change log so it can be contested.

**The same discipline produced the reproduction that matters:** at the raw sqlite layer, holder ⇒ 3 rows where
4 were written and a 4152-byte `-wal` at seal time; no-holder and plain-`open(2)` controls ⇒ 4 rows. The
prover's mechanism, independently reproduced before a line of the gate was written.

## §4 `24SPILL-P35`, un-gated for three passes, is gated

`gates/record-custody`. **Reproduced at HEAD on TWO axes before the contract was frozen:**

```
plan:  SCAN record USING COVERING INDEX ix_sc_p35_cov
Store.Query serves:  rec-entry-0/1/2  tier=T1  body="… the valve rating is 3000 psi …"
the mission APPENDED: tier=T3,  body="… the valve rating is 300 psi …"
the record's own bytes (read NOT INDEXED): tier=T3, 300 psi, anchor byte-identical
```

⭐ **A T3 ANSWER ACQUIRED A T1 CLAIM ON THE OPERATOR'S OWN TRANSPARENCY SURFACE**, on the same live handle that
served the truth a moment earlier.

**The finding's own honest bound is this unit's principal fixture hazard, and it is handled by construction:**
one `Retrieve` closes the window, because the remedy is not corpus-scoped. **So no arm asks the corpus anything
between the plant and the verdict** — an arm that did would measure the corpus seam cleaning up after an attack
on a surface it was never pointed at, and would report the product sound. That is stated in the file's header,
in §3.7 and in §4 of the contract, because it is one line away from being got wrong.

**`24SPILL-P35` (P-d) asked for the cost question to be re-asked rather than inherited, and the builder already
answered it** (~21 µs, flat in corpus size, ≈103–159 % of `Store.Query`). The contract records it as *answered*
rather than as an open objection.

## §5 The mutant debt `H-dry75-1`, and the attribution measured rather than inferred

`gates/artefact-attestation` was gated at r57, built green by b60, and its mutant debt was declared **twice** —
`H-r57-1` by me, `H-b60-6` by the builder — and **paid never, across eight days and seventeen reviewer
rounds.** A census in the r75 dry pass found it the only unit in the tree in that state. By `docs/03` §3 it was
not done, and `24LOADOUT-P5/-P6/-P7` rested on it. **The builder was right to call it the cheapest item on my
board and the most awkward one to have left standing.**

Each mutant is its finding as filed, not an invention:

| mutant | what it does | why a real person ships it |
|---|---|---|
| `g-aa-a-the-far-end-inherits-the-local-cache` | routes `establish` through a per-boot cache reusing the Router's existing verification map | ⭐ **it is the defect that actually shipped** — `NewAttesting`'s own doc comment describes it. A network call in the hot path of every ask, and the cache, the mutex and the key shape are all already there |
| `g-aa-b-the-rostered-tier-is-the-answers-tier` | `AttestedTier()` returns `string(s.Model.Tier)` | the roster row IS signed and the blobs WERE hashed, so returning `Model.Tier` reads as reporting a fact. The gap is one sentence wide and it is the whole of `24LOADOUT-P5` |
| `g-aa-c-the-record-carries-the-prose-and-not-the-identity` | `stamp` writes the attestation **sentence** and not the **digest** | the sentence is the half a human reads; the digest is 64 opaque hex characters. ⭐ And `Attestation()`'s own comment is why it is wrong: *"Prose is not"* an identity |

**And I measured the attribution per-arm on the WHOLE unit rather than trusting the runner**, because
`--apply-all` runs one `-run` pattern per mutant and **cannot see a mutation that reds the whole unit**
(the standing runner trap):

```
           G-AA-a  G-AA-b  G-AA-c
  g-aa-a    FAIL    pass    pass
  g-aa-b    pass    FAIL    pass
  g-aa-c    pass    pass    FAIL
```

A full diagonal. Each red is attributable to exactly one property.

## §6 MY OWN ERRORS, NAMED

**(1) `g-aa-b` did not compile, and `--apply-all` graded it RED anyway.** My first draft was
`return s.Model.Tier`; `Model.Tier` is a `Tier`, not a `string`. The mutated tree failed
`go build ./cmd/scd`, **all three arms went red at 0.00 s**, and the runner printed
`g-aa-b …: RED (gate TestGAAb_… caught it)`. It had demonstrated nothing.

⭐ **THE UNIT FAILING CLOSED ON A BUILD FAILURE IS CORRECT OF IT AND USELESS AS EVIDENCE.** r57 built that
fail-closed behaviour deliberately (`G-AA INCONCLUSIVE: go build ./cmd/scd (no tags) failed … FAIL-CLOSED`) and
it is right; what it means is that **a red from a build failure is indistinguishable from a red from the gate
at the runner's level of resolution.** Worse: my own self-check had a clause *"A red from a build failure is not
a red from the gate"* — and it only checked that a *constant* still existed, so it passed over a *type* error.
**The instruction became armour over the blind spot**, which is the exact failure `docs/03` §6 names.

The mutant now runs `go build ./cmd/scd` as its final self-check. **I found this only because I ran the whole
unit per mutant instead of believing the runner** — had I not, this round would have recorded 3/3 with one
third of it fictional, which is `r74` §7.2's error repeating.

**(2) `gates/record-custody`'s honesty check was being served out of the attacker's own index.**
`requireRecordBytesUntouched` read the record with an ordinary `SELECT`. It **fired**, reporting that my arm had
disturbed a record byte — and it had not: the fingerprint read was itself resolving through the forging covering
index, so it compared a forged tier against the honest one it had read before the plant.

⭐ **AN HONESTY CHECK READ THROUGH THE SAME POISONED PLAN IS NOT AN HONESTY CHECK.** It cannot tell *"the rows
were edited"* (`24REC-P2`, `24SPILL-P25` — findings the arm must **not** be measuring) from *"the read was
re-aimed"* (`24SPILL-P35` — the one it exists to measure), **which is the single distinction the whole unit
turns on.** Fixed with `NOT INDEXED`, and `requireFingerprintIsNotItselfForged` re-proves the claim per run so
a future sqlite in which it stops holding fails loudly instead of reding the arm for the wrong reason.

**(3) The body forgery silently did nothing, and the comment said it drove two axes.** `data` is
`json.Marshal(envelope)` and `envelope.Body` is `[]byte`, so `encoding/json` writes it **base64**. My
`replace(…, "the valve rating is 300 psi", …)` matched nothing in the cell. Both the forgery and its
reachability check now go through the base64, per row, at the exact bytes sqlite holds — and the arm now really
does drive the content axis as well as the tier.

**All three were found by MEASURING and none by reading.** Two of them would have produced a gate that looked
right.

## §7 What the builder was right about

- 🚨 **`H-dry75-4` is the most valuable thing in that report and it decided the shape of a contract.**
  `PRAGMA schema_version` is a *coherent* `24SPILL-P36` fix — fresh connection, before the encrypt, O(schema),
  not the live handle, satisfying **every word** of (P-a) — and it is **100 % blind**. The builder found it in a
  pass where it built nothing, could not write the mutant (no gate existed), and **said so in writing before
  there was anywhere to hide it.** It is now `gates/seal-image` §6.8's **first** owed mutant, credited to the
  builder by name, and the contract says plainly that if `G-IMG-b` cannot red it then §2 P2 is words rather
  than a mechanism.
- ⭐ **`REPORT` §2 Q3 (`DIRECTION B`) is the reason this round produced one unit instead of two**, and the
  builder's own framing of its weight was honest and correct: *"an arm that plants before `Seal` grades the racy
  implementation and the sound one identically, so if the reviewer wants the sound one, the contract has to say
  so — it will not fall out of the arms."* That is exactly right, it is now §3.1 and §5 of the contract, and I
  could not gate it. **Recorded as a stated requirement I cannot enforce, not as coverage.**
- **§2 Q5 is a genuine correction to my instincts.** `?mode=ro` — the DSN a read-only check obviously reaches
  for — is the one that leaves `-wal`/`-shm` standing after close, and `immutable=1` is not merely tidier but
  *semantically correct*, because `Seal` captures the main file only. That is now §3.4.
- **§3 answered `24SPILL-P35` (P-d) before I asked**, so `gates/record-custody` §3.3 records the cost as
  settled rather than as an objection the builder must re-litigate.
- **`H-dry75-1` was the builder pointing at the reviewer's unpaid bill for the second time.** It is paid.

## §8 The builder's `## HOLES`, each resolved or deferred

| | |
|---|---|
| **`H-dry75-1`** — `gates/artefact-attestation` green with zero mutants since 2026-08-02 | ✅ **PAID** (§5). 3/3 RED, diagonal attribution, change-log row landed. |
| **`H-dry75-2`** — `OPEN-FINDINGS.md`'s Status column is materially stale | ⚠️ **CONFIRMED and DEFERRED to the operator, correctly.** I re-read the rows this round: `24SPILL-P30`…`-P34` all still read `OPEN · REVIEWER` though every one is accepted. **It is Dave's file and neither of us may edit it.** What I can do and did: I worked from the **row bodies** and from the newest `REVIEW-*.md`, not from the column, exactly as `OPEN-FINDINGS`' own rules require. Recorded here for the third time so the operator lane has it. |
| **`H-dry75-3`** — `just gates` is not a verdict on `gates/zeroize-staging`; `G-STG-w` FAILs in a 100-package sweep and is `ok` alone | ⚠️ **NOT DIAGNOSED THIS ROUND, AND THAT IS A DEBT I AM NAMING RATHER THAN CARRYING QUIETLY.** It is gate-side and therefore mine. I did not touch it because this round's honest priority was three un-gated live rows and a two-week-old mutant debt, and a fourth item would have been the round where I wrote a gate by reading instead of measuring. ⭐ **The consequence is concrete and worth writing down: every "the tree is green" claim now has to carve this unit out by hand, which is exactly the standing manual exception that rots.** It is the first item on r76's board. |
| **`H-dry75-4`** — the `24SPILL-P36` gate has an owed mutant nobody could write yet | ✅ **RESOLVED by construction** (§7). It is `gates/seal-image` §6.8 mutant (1), credited, with the requirement that `G-IMG-b` must red it stated as a test of the *contract* and not of the fix. |
| **`H-dry75-5`** — the builder lane has been empty for two consecutive rounds | ✅ **RESOLVED.** Three live rows are now gated across two units, seven arms, four of them RED at HEAD. The builder has work in both `Seal`/`Store.Close` and `Store.Query`. |
| **`H-b75-5` / `G-STG-w`** (reproduced at 100 packages) | see `H-dry75-3` — same defect, and I am treating the two as one item. |
| **A03 `TestA03_NoTestOnlyExports`** | Committed deliberate RED, ledger **= 14**, membership re-read by the builder this round and unchanged. **Not greened.** |

## §9 The mutant coverage delta, read by NAME rather than by count

`just mutants` goes from **17 MISSING to 18**, and the exit code is 1 before and after as always. Read by name:

- **`gates/artefact-attestation`'s line is GONE** (was `TestGAAa_… TestGAAb_… TestGAAc_…`).
- **two lines appeared**, and they are correct: `TestGImgA_… TestGImgB_… TestGImgC_… TestGImgD_…` and
  `TestGRecA_… TestGRecB_… TestGRecC_…`. **A mutant cannot be written against a RED gate** (`docs/03` §3), and
  both units are RED at HEAD. Their mutants are **owed at acceptance** and are enumerated by name in each
  contract's §6.

17 − 1 + 2 = 18. **No pre-existing coverage moved.** `--verify-applies` and `--verify-coverage` both clean on
`gates/artefact-attestation`; the tree was committed before every mutant run.

## §10 What I did NOT do

- **I did not touch `OPEN-FINDINGS.md`.** Three rows this round say `OPEN · REVIEWER`; all three are now gated
  and none of them is mine to re-status.
- **I did not diagnose `H-dry75-3`.** Named as a debt with its consequence, above.
- **I did not write product code.** No file outside `gates/` changed in any of the four commits.
- **I did not gate `24SPILL-P36`'s artefact-reach direction** — prover pass 105 measured it CLEARED,
  fail-closed at `sealed_open.go:183`, so `P36` is live-scratch-only. Recorded in `gates/seal-image` §5 as not
  re-driven rather than as covered.
- **I did not gate the `DIRECTION B` race, the ENOSPC route to `P37`, the leaked-`*sql.Rows` self-inflicted
  route, or `24SPILL-P35` (P-e)'s seam string.** All four are named in the contracts' §5 with the reason, and
  two of them are §3 constraints on the fix instead. ⚠️ **The leaked-`*sql.Rows` route is one feature away from
  reproducing `24SPILL-P37` with no external process at all**, and it is recorded so the next round does not
  rediscover it.
- **I did not re-run the full `./gates/...` sweep** (≈50 min, and `H-dry75-3` means it would not be a verdict
  on one unit anyway). `go vet -tags gate ./gates/...` is rc=0, and the three units I touched were run
  individually and serially.
