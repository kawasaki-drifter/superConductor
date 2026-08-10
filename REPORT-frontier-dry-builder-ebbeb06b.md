# REPORT — builder DRY pass at `ebbeb06b`: no unit is gated, and the two rows that will be gated are priced

**HEAD at start and at end of the build phase:** `ebbeb06b` (REVIEW r74). **Product code changed: none.**
**Gate files changed: none.** Two builder probe tests added under `services/knowledge/`, which
`PROMPT-BUILD.md` §3 permits explicitly and which do not count as gates.

**The one-line version:** ⭐ **THE MOST PLAUSIBLE IMPLEMENTATION OF `24SPILL-P36`'s FIX IS A CHECK THAT NEVER
RUNS.** `PRAGMA schema_version` — the statement a reasonable person reaches for when asked *"is this image's
schema parseable"* — returns **clean over the forged image that permanently bricks the mission**. Measured.

---

## §1 There is nothing to build, and that is the measurement, not the assumption

`REVIEW-r74` §8 says it in its own words: ⚠️ *"NO NEXT UNIT WAS GATED, AND THAT IS A DEBT."* I did not stop
there, because `PROMPT-BUILD.md` §2 has a fallback and the Status column of `OPEN-FINDINGS.md` is stale
enough to mislead it (see `H-dry75-2`). Four checks, all of which had to agree:

| check | command | result |
|---|---|---|
| no unit's product package is missing | `go vet -tags gate ./gates/...` | **rc=0, zero output.** §4's "a newly-gated unit's gates do not compile" state exists nowhere in the tree. |
| no unit is RED and awaiting a builder | `go test -tags gate -count=1 -p 1 ./gates/...` | **74 ok / 2 FAIL**, both pre-existing and both re-identified below. |
| no unit is gate-first-with-no-mutants | census of all 66 `gates/*` dirs | exactly one — `gates/artefact-attestation` — and it is **GREEN** (`ok 3.375s`), i.e. built. `H-dry75-1`. |
| nothing QUEUED is unstarted | `BUILD-QUEUE.md` | Q1–Q4 recorded LANDED; Q5–Q8 are reviewer-first properties with no gate directory; the NOT-QUEUED list is unchanged. |

Both live rows are **`OPEN · REVIEWER` (gate first; then BUILDER)**, read from the rows themselves rather
than from the review's summary of them.

### The sweep, verbatim

```
go test -tags gate -count=1 -p 1 ./gates/...        →  74 ok · 2 FAIL · 100 result lines
  FAIL superconductor/gates/antipattern       0.391s   --- FAIL: TestA03_NoTestOnlyExports
  FAIL superconductor/gates/zeroize-staging  40.927s   --- FAIL: TestG_STG_w_TheDestructionResolves…
git status → clean · git log -1 → ebbeb06b (no exam-residue temp-commit survived)
```

**Both FAILs identified rather than waved past:**

1. **`gates/antipattern` `TestA03_NoTestOnlyExports` — the committed deliberate red, and it has not moved.**
   `A03 LEDGER SIZE: 14`, and I read the fourteen names rather than the count: `grounding.Validate`,
   `provenance.CanCiteAs`, `prompts.Names`, `agent.NewTool`, `guard.Unspotlight`,
   `MakeOrphanScratchForTest`, `plugin.Load`, `plugin.NewManifest`, `seal.NewSEKey`, `NewSoftwareKey`,
   `SealDEK`, `UnsealDEK`, `NewSealedStore`, `PersistentKeyFromEphemeralForTest`. That is the
   governance-precedes-consumer set exactly. **It discharges on a production caller and must not be
   greened.**
2. **`gates/zeroize-staging` `G-STG-w` — `H-b75-5` REPRODUCED, AND AT A LARGER SCALE THAN IT WAS FILED AT.**
   ```
   in the 100-package sweep                       → FAIL (1.25s)
   go test -run 'TestG_STG_w_…' ./gates/zeroize-staging/  → ok 1.941s
   ```
   `H-b75-5` was measured in a **13-package** run; it survives a **100-package** one, so it is not a
   threshold effect of that particular batch. ⚠️ **The practical consequence is the one worth writing
   down: `just gates` cannot be read as a verdict on `gates/zeroize-staging` at all** — the unit's only
   honest verdict today comes from running it alone, and nothing in the loop says so.

**So: I built nothing, and building nothing was correct.** What follows is the other half of a dry pass, on
the precedent this repo already set (`974ca2da` — *"nothing gated, so both 24SEC-5 fix shapes priced by
measurement"*): **price what the next gate will rest on, without writing it.**

## §2 `24SPILL-P36` (HIGH — the row r74 says it would gate next), priced

Prover pass 104 §1 gives five properties and one mechanic. (P-a) says the cheapest honest shape is *"a schema
parse of the image inside `Seal`, before it is encrypted … a **fresh connection** over the bytes being
sealed"*, O(schema), and warns that a check asked of the **live handle** greens the arm and closes nothing.

That leaves three questions unanswered, and each of them decides an arm. All three are measurable **without
writing a fix**. `services/knowledge/p36_seal_parse_probe_test.go`, disposable clone at `ebbeb06b`.

### 🚨 Q1 — WHICH STATEMENT FORCES THE PARSE. Two plausible checks are 100% blind.

The forgery is the prover's own single statement (one `sqlite_schema` row whose `type` disagrees with its
`sql`), against the product's own schema via `knowledge.Open`:

```
candidate                                            | healthy image | forged image
-----------------------------------------------------+---------------+------------------------------------
sql.Open ONLY (no statement)                         | clean         | clean                    ← BLIND
PRAGMA schema_version                                | clean         | clean                    ← BLIND 🚨
db.Ping()                                            | clean         | malformed database schema
SELECT count(*) FROM sqlite_schema                   | clean         | malformed database schema
SELECT count(*) FROM corpus_chunk                    | clean         | malformed database schema
PRAGMA quick_check                                   | clean         | malformed database schema
PRAGMA integrity_check                               | clean         | malformed database schema
knowledge.Open (the reference — what the next boot does) | clean     | knowledge: schema …: malformed
```

⭐ **`PRAGMA schema_version` IS THE MOST PLAUSIBLE WRONG ANSWER IN THE WHOLE FIX, AND IT IS GREEN.** It is
the *schema* cookie; it reads like the exact question being asked; it is what a careful person writes when
told *"ask sqlite whether the schema parses"*; and it does not touch the schema at all — the cookie is a
header field, and reading it never builds the schema. A fix that ships it satisfies every word of (P-a) —
fresh connection, before the encrypt, O(schema), not the live handle — and closes **nothing**.

**⚠️ THIS IS AN OWED MUTANT AND I CANNOT WRITE IT** (mutants are the reviewer's, at acceptance, and no gate
exists yet to write it against). Recorded here so it is not derived a second time:
`the-parse-is-asked-as-PRAGMA-schema_version` — a **coherent** fix, not a broken one, in the `g-adr-a`
tradition of *the fix the builder actually shipped one function away*.

### Q2 — WHAT IT COSTS. (P-a)'s O(schema) claim holds, and the O(db) alternatives do not.

Median of five, after a warm run, at three image sizes:

| candidate | 90 KB | 963 KB | 7.5 MB | curve |
|---|---|---|---|---|
| `SELECT count(*) FROM sqlite_schema` | 377 µs | 243 µs | **261 µs** | **flat — O(schema)** ✅ |
| `db.Ping()` | 411 µs | 268 µs | 271 µs | flat |
| `knowledge.Open` (the reference) | 581 µs | 433 µs | 492 µs | flat |
| `PRAGMA quick_check` | 487 µs | 1.43 ms | **8.50 ms** | **O(db)** — 33× over this range |
| `PRAGMA integrity_check` | 590 µs | 2.86 ms | **20.6 ms** | **O(db)** — 35× |

**(P-a) is confirmed by measurement and it is confirmed against its own alternatives**, which matters because
`integrity_check`/`quick_check` are what a reviewer reaches for when the property is *"is this image sound"*,
and `gates/corpus-inventory` already has a RED mutant for answering an inventory question with `quick_check`.
Here the O(db) options are both **more expensive and no more correct**: they detect the same single forged
row, at 25–80× the cost, on a corpus that is 7.5 MB in this probe and larger in the field.

### 🚨 Q3 — THE ONE (P-a) DOES NOT NAME: THE PARSE CERTIFIES A DIFFERENT READ FROM THE SEAL

`seal_db.go:886` is `pt, err := os.ReadFile(s.workPath)`, and everything sealed is derived from `pt`. sqlite
opens **by path**. So the obvious implementation of (P-a) — `parseCheck(s.workPath)` beside that `ReadFile` —
is **a second read of a path a concurrent writer owns**, and this family's entire premise is a writer on the
live mission's RAM scratch. Both directions measured:

```
DIRECTION A  forged AFTER the read      bytes SEALED openable: TRUE   check on the PATH: malformed
             ⇒ a perfectly good mission is refused. docs/00 §3 — destroying data on a misread signal.

DIRECTION B  forged BEFORE the read,    bytes SEALED openable: FALSE  check on the PATH: CLEAN 🚨
             restored AFTER             ⇒ the permanent brick is sealed with the check GREEN.

CONTROL      the check over the BYTES   bytes SEALED openable: FALSE  (correct, and cannot be raced)
```

⭐ **DIRECTION B IS THE CHECK BEING DEFEATED BY THE SAME WRITER IT WAS WRITTEN AGAINST**, and it is invisible
to any arm that plants its forgery *before* `Seal` — which is what every arm in five units does. I want to be
honest about the weight: direction B needs the attacker to win a timing race, where the base finding needs no
race at all, so this is a **weakening** of the fix and not a defect of equal size. The reason it still
matters is gate-shaped rather than severity-shaped: **an arm that plants before `Seal` grades the racy
implementation and the sound one identically**, so if the reviewer wants the sound one, the contract has to
say so — it will not fall out of the arms.

### Q4 — WHAT THE SOUND SHAPE COSTS. Less than the unsound one.

The race-free shape is *materialise `pt`, parse **that**, shred it* — the checked bytes are then the sealed
bytes by construction:

| image | materialise + parse |
|---|---|
| 90 KB | 532 µs |
| 963 KB | 788 µs |
| 7.5 MB | **833 µs** |

**At 7.5 MB the sound shape is 25× cheaper than `PRAGMA integrity_check` on the path** (833 µs vs 20.6 ms)
and roughly 3× the cost of the racy `sqlite_schema` count. Once per seal. ⚠️ **Its own caveat, stated rather
than buried:** materialising writes the mission's plaintext image a second time on the scratch, which is the
spill class this family exists for. It is RAM-backed, and it must be shredded explicitly — `shredDBFiles`
walks `dbWorkingSet(workPath)`, i.e. the working path and its sidecars, and **would not reach a temp name of
its own**.

### Q5 — DOES THE CHECK ITSELF SPILL. The safest-looking DSN is the one that leaves plaintext behind.

The check runs on the RAM scratch microseconds before `shredDBFiles`. What each DSN leaves:

```
file:%s                                       during=[-wal -shm]   after close=(none)
file:%s?mode=ro                               during=[-wal -shm]   after close=[-wal -shm]   🚨
file:%s?mode=ro&immutable=1                   during=(none)        after close=(none)        ✅
file:%s?_pragma=journal_mode(WAL)&…           during=[-wal -shm]   after close=(none)
```

⭐ **`?mode=ro` — the DSN a read-only check obviously reaches for — is the ONE that leaves the sidecars
standing after close**, because a read-only connection cannot delete files it opened. They are inside
`dbWorkingSet`, so the seal's existing shred does reach them *provided the check precedes it*; the exposure
is an **ordering** dependency a fix could silently get wrong, not an open spill today.

**And `immutable=1` is not merely the tidy option — it is the semantically correct one, for a reason that is
not about tidiness.** `Seal` captures `os.ReadFile(s.workPath)`: **the main file only, never the `-wal`.** A
parse under a normal DSN may recover a hot journal or replay a WAL and answer *"openable"* about a database
the seal does not capture. `immutable=1` asks exactly the question the seal is asking. The cheap option, the
non-spilling option and the correct option are the same option — worth the reviewer knowing before §6.6 is
frozen.

## §3 `24SPILL-P35` (MED, RED for three passes with no gate) — its (P-d) answered

Its row asks one thing of whoever gates it: ⚠️ *"the cost question should be asked afresh rather than
inherited — b75 measured the comparison at ~22.6 µs and paid it per answer, and the record read is a
different frequency."* The candidate fix is the SAME already-shipped, table-agnostic
`takeCorpusInventoryCustodyAtRead` called from `Store.Query`. Median of 21, record seeded through the
product's own `Append` (200 rows — an empty record table makes `Query` a floor and the ratio a fiction):

| corpus rows | seam | `Store.Query(Limit:10)` | seam as % of the read |
|---|---|---|---|
| 200 | 39.3 µs | 24.7 µs | 159 % |
| 5 000 | 23.7 µs | 20.1 µs | 118 % |
| 40 000 | **21.0 µs** | 20.5 µs | **103 %** |

**The answer to (P-d): it roughly doubles `Store.Query`, and it costs ~21 µs.** Both halves are true and
they point opposite ways, so both are stated. The seam is **flat in corpus size** (O(schema), as designed),
so it does not degrade as the mission grows, and 21 µs on `/v1/transparency` and `/v1/worthalook` — two
operator-facing HTTP handlers — is not a cost this product can notice. b75's ~22.6 µs is confirmed
independently.

## §4 The commands I ran

```
git symbolic-ref --short HEAD                                  → main
go vet -tags gate ./gates/...                                  → rc=0, no output
go test -tags gate -count=1 -p 1 ./gates/...                   → 74 ok / 2 FAIL  (see §1)
go test -tags gate -count=1 -run TestA03_NoTestOnlyExports -v ./gates/antipattern/   → 14, names read
go test -tags gate -count=1 -run 'TestG_STG_w_…' ./gates/zeroize-staging/            → ok 1.941s
just mutants                                                   → rc=1, 17 MISSING lines, read by name
sh scripts/mutants.sh --verify-coverage gates/artefact-attestation → MISSING ×3
# in /tmp/b77, a disposable clone at ebbeb06b:
go test -count=1 -run TestProbeP36Q1… / Q2 / Q3 / Q4 / Q5 -v ./services/knowledge/
go test -count=1 -run TestProbeP35WhatTheExistingSeamCosts -v ./services/knowledge/
# back in the real tree, after adding the two probe files:
gofmt -e -l …                                                  → clean
go test -count=1 ./services/knowledge/                         → ok 21.337s
go test -tags gate -count=1 -p 1 ./gates/antipattern/ ./gates/scan-destination/
                                                               → A03 still 14, same members; scan-destination ok
```

## §5 `## HOLES`

- **`H-dry75-1` — `gates/artefact-attestation` has been GREEN with ZERO recorded mutants since 2026-08-02,
  and a census says it is the only unit in the tree in that state.** `--verify-coverage` names all three
  arms (`TestGAAa_…`, `TestGAAb_…`, `TestGAAc_…`). Gated at r57, built green by b60, and **b60 filed it
  itself as `H-b60-6` citing `H-r57-1`** — declared twice, paid never, across eight days and seventeen
  reviewer rounds. By `docs/03` §3 the unit **is not done**, and `24LOADOUT-P5/-P6/-P7` rest on it. Not
  mine to pay. It is *not* hidden — `just mutants` prints it every time — which is what makes it the
  cheapest item on the reviewer's board and the most awkward one to have left standing.
- **`H-dry75-2` — `OPEN-FINDINGS.md`'s Status column is materially stale, and it is what `PROMPT-BUILD.md`
  §2's fallback would consult.** `24SPILL-P30`…`-P34` all still read `OPEN · REVIEWER` though every one is
  fixed, gated, mutant-certified and accepted; `24SPILL-P6/-P7/-P9/-P10/-P11` still read
  `OPEN · BUILDER (gate first: REVIEWER)` though r51/r52 accepted them. A builder that trusted the column
  over the newest `REVIEW-*.md` would start five closed rows. **It is Dave's file** (r74 §5 records the same
  constraint for `H-b76-3`), so this is flagged and untouched.
- **`H-dry75-3` — `just gates` is not a verdict on `gates/zeroize-staging`, and nothing says so.** `G-STG-w`
  FAILs in the 100-package sweep and is `ok` alone. `H-b75-5` filed this at 13 packages; it is not a
  property of that batch. Until it is diagnosed, **every future "the tree is green" claim has to carve this
  unit out by hand**, which is exactly the kind of standing manual exception that rots. I did not diagnose
  it: it is a gate-side defect and `PROMPT-BUILD.md` §3 says I hand those back rather than fix them.
- **`H-dry75-4` — the `24SPILL-P36` gate has an owed mutant that nobody can write yet, and it is the one
  that matters.** §2 Q1: `PRAGMA schema_version` is a coherent, reasoned, contract-satisfying fix that is
  blind. If §6.6 is frozen without it, the unit's headline arm is certified against three variants of
  *"the parse was removed"* and none of *"the parse was asked wrong"* — which is r74's own §7.2 error
  (*"§6.6 owed no mutant for `G-ADR-a`"*) arriving one round early and in writing.
- **`H-dry75-5` — the builder lane has now been empty for two consecutive rounds, and not for want of
  findings.** Nine open rows in the `24SPILL` corpus family alone; both live ones are gate-first. This is a
  property of the loop's shape rather than of this pass, and r74 §8 already names it as a debt. Recorded so
  the second occurrence is on the record as a second occurrence.

## §6 Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing new.** I read no gate this round with an argument against it, because no gate was authored for me.
The one contract-level observation is `H-dry75-1`: `gates/artefact-attestation` claims three properties that
`docs/03` §3 says are not yet claims at all, and its `CONTRACT.md` has no §6.6-equivalent recording that the
mutants are owed. I am not touching it — **`gates/` in its entirety is the reviewer's**, including its
change-log rows.

## §7 What this pass did NOT do

- **It did not fix `24SPILL-P36` or `24SPILL-P35`.** Both are gate-first and neither is gated. Building
  either now is the failure `PROMPT-BUILD.md` §2 names — *a unit built before its gate exists is a unit
  whose gate learns its shape*. §2's measurements were taken in a disposable clone and **no fix shape was
  left in the tree**; the two probe files assert nothing and green nothing.
- **It did not refresh `REPORT-COMPLETION.md`.** `docs/03` §4 is explicit that convergence requires the
  prover idle, and prover pass 104 filed a HIGH (`24SPILL-P36`) plus an operator question one commit before
  this HEAD. "The builders stopped" is not "GREEN is true", and this pass is precisely the builders
  stopping.
