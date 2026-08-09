# REPORT — `24SPILL-P33` / `gates/corpus-live`: the custody the two boots take, taken where the answer is served

**Round:** builder b75, 2026-08-09/10. **Gate HEAD at start:** `77157295` (REVIEWER r72). **Fix:** `537d54ef`.
**Unit:** `gates/corpus-live`, gated first by r72, `G-LIV-a`/`-b`/`-c` RED at HEAD and `G-LIV-d` GREEN.

**Result: 4/4 arms GREEN.** The change is **219 insertions and 0 deletions**, in three files, one of which is
this round's `TODO`.

---

## §1 What was built

⭐ **ONE QUESTION, THREE SEAMS.** `24SPILL-P32`'s `takeCorpusInventoryCustody` is correct at every line and
was called from exactly two places, both boots. `Store.Retrieve` is now the third caller, and it asks the
**same** question through the **same** function — same authority (`migrate()` executed on a private in-memory
database and read back), same removable class, same operator sentence, same fail-closed verifier.

- **`services/knowledge/corpus_live.go`** (new, 106 lines) — the finding's own file: what the defect is, why
  the previous unit could not reach it, the two cheap gates that were measured and **rejected with the
  number**, the seam constant `corpusIndexSeamRead`, and `takeCorpusInventoryCustodyAtRead`, which delegates
  and wraps the failure so the operator's line says *the object arrived while the box was serving* rather
  than *the artefact was bad*. Those are different remedies for the operator and the same detector.
- **`services/knowledge/store.go`** — **17 inserted lines in `Retrieve`, between the `TopK` bound and the
  query. No existing line, SQL string, scan destination or error path moved.**
- **`services/knowledge/corpus_inventory.go` is not edited. Not one byte.** That is deliberate twice over:
  §6.5's *"a fix that makes them redundant must say so rather than delete them"*, and `H-r46-1` — that file
  carries four accepted mutants whose `perl index()` anchors are verbatim blocks of its body.

## §2 The gates, and the exact commands

```
go test -tags gate -count=1 -v ./gates/corpus-live/
    --- PASS: TestGLivA_AForeignIndexAddedMidMissionDoesNotPutWordsIntoAnAttestedDocumentsMouth (5.92s)
    --- PASS: TestGLivB_AForeignIndexAddedMidMissionDoesNotFabricateTheCITATION (3.88s)
    --- PASS: TestGLivC_TheLibraryArmIsForgedMidMissionByTheINDEXALONE (3.88s)
    --- PASS: TestGLivD_AnHonestMissionServesForAsLongAsItIsUp (5.78s)
    ok  	superconductor/gates/corpus-live	19.690s
```

The verdict each attacking arm **prints and does not assert** (CONTRACT §5), verbatim:

```
G-LIV-a: seam="a corpus read on the LIVE mission" foreign=[an index over corpus_chunk
         optimiser statistics (sqlite_stat1)] removed=[an index over corpus_chunk
         optimiser statistics (sqlite_stat1)] redeclared=[] diverged=[]
G-LIV-c: seam="a corpus read on the LIVE mission" foreign=[an index over corpus_chunk]
         removed=[an index over corpus_chunk]
```

`G-LIV-d` publishes nothing, which is what `requireNoForeignVerdict` asserts.

**Every other gate that compiles against `services/knowledge`, run serially (`-p 1`) in the real repo:**

```
go test -tags gate -count=1 -p 1 ./gates/L2.2/... ./gates/L2.4/... ./gates/L2.5/... ./gates/bounded-read/ \
  ./gates/corpus-index/ ./gates/corpus-inventory/ ./gates/corpus-schema/ ./gates/knowledge-spill/ \
  ./gates/provision-reopen/ ./gates/record-wiring/ ./gates/scan-destination/ ./gates/seal-absence/ \
  ./gates/seal-checkpoint/ ./gates/seal-corpus/ ./gates/seal-generation/ ./gates/seal-repair/
      → all ok
go test -tags gate -count=1 -p 1 ./gates/SPINE/... ./gates/L1.2/... ./gates/L2.3/... ./gates/hostile-job/... \
  ./gates/remote-host/... ./gates/rest-plaintext/... ./gates/zeroize-plaintext/... ./gates/zeroize-staging/...
      → all ok (see H-b75-5 for one load-sensitive fixture)
go test -tags 'gate livegate' -count=1 ./gates/L1.3/...
      → FAIL TestG13m_GroundingIsNotASingleDraw — the committed red, H-r38-4, unchanged, not re-filed
go vet ./...        → clean
go test -count=1 ./...  → all ok
gofmt -l services/knowledge/corpus_live.go services/knowledge/store.go → clean
```

**The rot measurement (`H-r46-1`: every fix is a candidate rot event for every mutant in the tree).**
`--verify-applies` was run **one unit per invocation** over **every** directory in the tree that has a
`mutants/`, on a committed clean tree:

```
for d in gates/*/ gates/SPINE/*/ gates/L1.3/*/ gates/L4/*/; do sh scripts/mutants.sh --verify-applies "$d"; done
      → NOT ONE ROTTED ANCHOR, anywhere. The pure-insertion discipline held.
```

`--apply-all` on every unit whose gates read through `Store.Retrieve`:

```
gates/corpus-schema     4/4 RED     gates/corpus-index      4/4 RED
gates/knowledge-spill   4/4 RED     gates/L2.2             17/17 RED
gates/L2.5              5/5 RED     gates/seal-corpus       5/5 RED
gates/scan-destination  4/4 RED     gates/bounded-read     11/11 RED
gates/L2.4              5 RED + 12 livegate DEFERRED
gates/provision-reopen  5 RED +  2 livegate DEFERRED
gates/corpus-inventory  3/4 RED — g-inv-d-the-custody-runs-at-the-boot-seam-only.sh is now GREEN
```

**That one rot is real, it is this fix's, it was predicted before the code was written, and it is `H-b75-1`
below.**

## §3 CONTRACT §6.1 — WHEN the appliance re-examines the set, and why that moment

**On every `Retrieve`, before either arm's query, unconditionally, in full.** There is no cheap trigger and
no cache, and both candidates were measured rather than argued.

| | per op, this host | verdict |
|---|---|---|
| the full comparison (one `sqlite_schema` scan against the authority) | **22.6 µs** | **SHIPPED** |
| `PRAGMA schema_version` — the schema cookie, §3.7's named hint | 1.6 µs | rejected |
| `PRAGMA data_version` | 1.7 µs | rejected |
| `db.Conn` + `Close` | 0.087 µs | — |

⭐ **THE CHEAP GATE THE FINDING NAMES IS A VALUE IN THE FILE THE ATTACKER IS WRITING.** `PRAGMA
schema_version` is settable under `PRAGMA writable_schema=ON` — **the same statement this attacker already
runs**, in the same script, one line further down. §6.1 asks *who can write it*: **whoever can perform the
act can write it, at no extra cost and with no extra reach.** §6.6 owes that shape **as a mutant**, and a fix
that IS the mutant makes the mutant vacuous — the one thing a builder can do to this exam from here. §4 below
measures both halves of that hazard rather than asserting either.

`PRAGMA data_version` is **not** attacker-writable (a per-connection counter held in the connection's memory,
bumped when another connection commits) and it is what `record_chain.go` already uses one file over. It was
rejected for a different, measured reason: sqlite documents it as **unpredictable across connections**, and
`Retrieve` reads through a `database/sql` pool whose connection count this code does not control. A skip
keyed on it is a skip whose soundness rests on two connections happening to agree — the failure direction is
*not checking*, which is the whole finding.

**So the answer is the loud one §6.2 asks for: a full comparison per query.**

## §4 CONTRACT §6.2 — the measured cost, said out loud

**Macro — the arm's own number, five interleaved pairs of runs on the same box in one session** (the gate
prints it on every run; the divisor is 20 citing-path answers, but the elapsed block also contains 5 library
answers and 5 record appends, so this number is an upper bound on the per-answer delta):

```
base(HEAD~1)  182.9  169.0  204.4  196.1  186.0   median 186.0 µs
fix           256.0  258.9  236.0  255.4  241.5   median 255.4 µs
                                                  Δ +69.4 µs / +37 %
```

⚠️ **AND THE SINGLE NUMBER IN `REVIEW-r72` (207.556 µs) SHOULD NOT BE USED AS THE BASELINE.** The same arm at
the same commit measured 169–204 µs across five runs here — **±20 % run-to-run on this host** — so a future
reader diffing one number against 207.556 would read a delta that is mostly noise. The five-pair median above
is what this round stands behind.

**Micro — steady state, an honest sealed mission, 300 answers after 20 warm-up answers, same probe on both
commits:**

| | before | after | Δ |
|---|---|---|---|
| citing path (`Retrieve` with query text) | 51.1 µs | 73.4 µs | **+22.3 µs** |
| library arm (`Retrieve` with none) | 38.4 µs | 62.2 µs | **+23.8 µs** |

**Against the family's other numbers:** `b71` bought its property for 4–9 µs **per seam**; `b73` bought its
for ~300–450 µs once per process to build the authority plus one `sqlite_schema` scan **per seam**. This one
is that same scan **per answer**. ⭐ **THE SHAPE OF THE COST CHANGED, NOT ONLY ITS SIZE, AND THAT IS THE
HONEST HEADLINE OF THIS FIX.** It remains `O(schema)` and not `O(corpus)` — sixteen rows against a map,
independent of how many chunks the mission holds — which is what keeps it a constant rather than a scaling
term. `PRAGMA integrity_check` would have been the `O(corpus)` answer and would have undone `24SPILL-P31`'s
achievement; `PRAGMA quick_check` is the cheap sibling that `gates/corpus-inventory` already has a red mutant
for.

**One asymmetry nobody asked about, measured because the real ingestion program causes it (`H-b75-4`).**
`ingestion/corpus.py` really ships `corpus_embedding`, which is foreign, **not removable**, and therefore
found on *every* read — so the remedy verifier runs on every read too, and the cost roughly doubles:

| an honest mission that carries `corpus_embedding` | before | after |
|---|---|---|
| citing path | ~45 µs | **104.3 µs** |
| library arm | ~36 µs | **92.9 µs** |

That is a **real production mission's** steady state, not a corner case, and it is the one number in this
report a reader is most likely to be surprised by. It is not fixed here: the cheap repair is to skip
`verifyInventoryRemedy` when nothing was removed, and that is one line **inside the block four accepted
mutants use as their `perl index()` anchor** (`g-inv-a-the-foreign-object-is-reported-and-left-standing`
deletes exactly that verify block). **Editing it is a reviewer decision about rot, not a builder's tidy-up.**

## §5 CONTRACT §6.3 — REFUSE or NEUTRALISE, what the operator is told, and who reads it

**NEUTRALISE, and REFUSE when the neutralisation will not take.** Identical to the two seams, because it is
the same function:

- a foreign object that can re-aim the citing path (an index or trigger over a table this appliance defines,
  or `sqlite_stat1…stat4`) is **REMOVED**, the removal is **re-read and verified**, and the appliance's own
  object is **put back** if the foreign one was standing under a name this appliance declares;
- one that cannot (a foreign table — `corpus_embedding`) is **reported and left standing**, because `docs/00`
  §3's *"an unattended appliance that can destroy its own data on a misread signal is a worse failure than
  capture"* and dropping it would delete a mission's embeddings;
- a removal that does not verify is a **REFUSAL** — the read fails, naming the object's **kind** and the
  **table it stands over**, which is §2 P1's first outcome. Measured live, §6 below.

**⚠️ WHO ACTUALLY READS IT, WHICH IS THE HALF `H-r72-1` IS ABOUT, AND THE ANSWER IS BETTER THAN THE VERDICT
CHANNEL:**

| consumer | what a mid-mission refusal does |
|---|---|
| `cmd/scd/verbs_prod.go:159` `queryAwareRetrieve` (`/v1/ask`, the citing path) | `log.Printf("scd: queryAwareRetrieve: %v", err)` → **the operator's only channel, `.run/scd.log`, on the mission it happened on** — and the kept-set is empty, so the answer comes back **ungrounded, never a fabricated citation** |
| `cmd/scd/main.go:772` `handleLibrary` (`/v1/library`) | HTTP 500 carrying the error text on the authenticated loopback surface |
| `cmd/scd/verbs_prod.go:168` `provisionedCorpus` | `log.Fatalf` — **but its only caller is `wireVerbs()` at `main.go:573`, which runs once at boot.** So this is a boot refusal, fail-closed and in contract. **A mid-mission plant cannot reach it, so this fix adds no route by which an attacker kills the daemon.** I checked this specifically because `log.Fatalf` on a serving path would have been a denial-of-service manufactured by the fix. |

⭐ **SO THE REFUSAL IS DELIVERED WHERE THE PUBLISHED VERDICT IS NOT.** `H-r72-1` is exactly right that
`cmd/scd` reads `CorpusIndexCustody()` only at the seams, so a *verdict* established mid-mission has no reader
today — but a *refusal* propagates through the return value into a log line and an HTTP status on the mission
it happened on. That asymmetry is an argument for the refusal branch existing, and it is why the fix does not
lean on publication.

**Nothing the attacker wrote is in any of those three strings.** The wrapped error names a kind from sqlite's
closed vocabulary and a table name **this appliance itself declares**; the object's own name and DDL are
strings whoever did this chose, and `.run/scd.log` is durable storage outside the seal (`H-b71-4`,
`24SPILL-P1`). The `/v1/library` 500 body is the same text, so the same rule was the binding one there.

## §6 CONTRACT §6.4 — the read IN FLIGHT, and concurrent readers. **MEASURED, AND IT IS NOT ZERO.**

The check and the query are two statements. A read that has **already passed** its custody check when the
object lands still resolves through the plan it was going to use. That window is not closed and it is not
claimed closed. Driven rather than reasoned — 8 goroutines on one live handle, both arms, while a separate
process planted ten foreign covering indexes at 40 ms intervals:

| | reads | **served a forged chunk** | refused | foreign objects standing at the end | `record_time` | record attests |
|---|---|---|---|---|---|---|
| **HEAD~1 (no fix)** | 27 998 | **12 014 (42.9 %)** | 0 | **all 10** | present | yes |
| **with the fix** | 16 984 | **8 (0.047 %)** | 0 | **none** | present | yes |

⭐ **THE BOUND IS STRUCTURAL, NOT STATISTICAL: A PLANT CAN ONLY BE SERVED BY READS THAT WERE ALREADY PAST
THEIR CUSTODY CHECK AT THE INSTANT IT LANDED.** Ten plants, eight forged answers — about one in-flight read
each. What HEAD had was not a race: it was a standing invitation for the rest of the mission's uptime.

**Concurrent readers are otherwise unharmed**: no refusals in 16 984 concurrent reads, no lost `record_time`,
the record still attests, and every planted object was gone by the end. The remedy is a `DROP` on a WAL
database whose readers do not block; a reader on another connection re-plans on the next statement because the
`DROP` moves the schema cookie.

**Closing the window entirely is possible and is NOT done here, and the reason is a rot decision that is not
mine.** The route is a single WAL read snapshot spanning the check and the query — pin one connection, `BEGIN
DEFERRED`, compare, then query inside the same snapshot, so an object committed after the snapshot is
invisible to both. That requires the comparison to run **on a connection** rather than on `s.db`, and
`takeCorpusInventoryCustody`'s signature and body are the `perl index()` anchor of four accepted mutants. The
alternatives are a **second implementation of the comparison** — the exact thing `corpus_inventory.go` argues
against for its own authority, and a second thing free to drift — or **reshaping the seam custody and rotting
four red mutants**. I did neither. `H-b75-6`.

## §7 CONTRACT §6.5 — what this does to `gates/corpus-inventory`'s two seam checks

**Nothing. Neither is moved, weakened or removed; `corpus_inventory.go`, `seal_corpus.go` and `sealed_open.go`
are byte-identical to `77157295`.** §3.8 is satisfied by construction rather than by argument, and `G-INV-d`'s
reach — objects arriving **inside the provisioning artefact**, no scratch access, no live box, no mission key
— is still answered at the promotion seam, which is still the only place it is answered before the corpus is
attested.

**But it does make the PROMOTION seam redundant for one arm's particular assertion, and §6.5 asks me to say
so rather than let it be discovered.** `G-INV-d` promotes a hostile artefact and then reads the citing path.
With a read seam, that read now takes custody itself. So
`g-inv-d-the-custody-runs-at-the-boot-seam-only.sh` — which deletes the promotion call site — **no longer
reds**. Measured, not predicted-and-assumed:

```
sh scripts/mutants.sh --apply-all gates/corpus-inventory
  g-inv-a-the-foreign-object-is-reported-and-left-standing.sh:            RED
  g-inv-a-the-inventory-question-is-answered-with-quick-check.sh:         RED
  g-inv-d-the-custody-runs-at-the-boot-seam-only.sh:                      GREEN (VACUOUS)
  g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam.sh:      RED
```

**This is not an argument that the promotion check should go.** It is load-bearing for everything that runs
*between* the promotion and the first read — `corpusExtent` attests the promoted corpus, and
`takeCorpusIndexCustody` rebuilds the citing path's index **from `corpus_chunk`** — and both of those read
through the objects the store declares, before any `Retrieve` exists to notice. The mutant's *arm* is what
stopped discriminating, not the *code*. **Re-authoring it is the reviewer's; a builder writes no gate and no
mutant.** `H-b75-1`.

## §8 CONTRACT §6.6 — the three owed mutants, and **the second one is not reddable by these arms**

§6.6 says plainly that if a mutant cannot be red by these arms, saying so is the deliverable. One cannot, and
here is the measurement rather than the worry.

**(i) The cache warmed at the first `Retrieve` and never re-examined — REDDABLE, and the reason is
structural.** There is no cache to warm: the comparison is unconditional, so a mutant that adds one has
something to delete. `G-LIV-a`/`-b`/`-c` each serve the truth once **before** the act, on the same handle, so
a cache warmed at the first read is warmed on a clean store and never looks again — the arms drive exactly
that sequence.

**(ii) 🚨 THE COOKIE-TRUSTING FIX IS 4/4 GREEN UNDER THESE ARMS. THE MUTANT §6.6 OWES IS VACUOUS AS THE ARMS
ARE FROZEN.** I built the cookie-gated variant in a throwaway worktree — read `PRAGMA schema_version`, skip
the comparison when it has not moved — and ran the unit:

```
--- PASS: TestGLivA_…  --- PASS: TestGLivB_…  --- PASS: TestGLivC_…  --- PASS: TestGLivD_…
ok  superconductor/gates/corpus-live  18.600s
```

The reason is one line of the fixture: **`addForeignCoveringIndex` lets the cookie move.** A cookie-gated
check therefore fires, remedies, and the arms cannot tell it from the shipped fix.

**And the hazard §3.7 named IS real — both halves measured.** With the cookie put back
(`PRAGMA writable_schema=ON; PRAGMA schema_version=<old>;`), on a live mission, 16 goroutines, 640 reads:

| | reads | **served a forged chunk** | refused | the object afterwards |
|---|---|---|---|---|
| **shipped fix** | 640 | **0** | 5 | **gone** |
| **cookie-trusting variant** | 640 | **306 (47.8 %)** | 0 | **still standing** |

⭐ **SO THE ARM THAT WOULD SETTLE IT NEEDS TWO THINGS, AND THE FROZEN ARMS HAVE NEITHER.** (1) the attacker
must **put the cookie back**, and (2) the read must reach a connection that **parsed the schema after the
act** — a *fresh pool connection*, which needs concurrent reads to force. On a connection that had already
loaded the schema, a restored cookie means sqlite never reloads, so the planner cannot use the foreign index
and the forgery does not land at all: a single-threaded arm that restores the cookie would measure "no
forgery" and pass over a broken fix. **Both conditions, or the arm proves the wrong thing.**

The shipped fix's 5 refusals in that table are that same mechanism seen from the other side and they are
in-contract (§2 P1's first outcome): on a connection with a stale cached schema, `DROP INDEX IF EXISTS` is a
no-op, `verifyInventoryRemedy` re-reads `sqlite_schema`, finds the object still declared, and **fails
closed**, naming it:

```
knowledge: this mission cannot answer out of the structure it is standing on (24SPILL-P33): knowledge: a
index over "corpus_chunk" that this appliance never defined is STILL declared by this store after it was
removed (24SPILL-P32), so the citing path still resolves through it. The boot-time custody of this store
PASSED — the object arrived afterwards, while the box was serving, which is a writer on the mission's
scratch and not a bad artefact
```

**(iii) Refuse every read once anything foreign has ever been seen, without removing it — REDDABLE, and NOT
by `G-LIV-d`.** `G-LIV-d` never has anything foreign, so it never trips such a fix and stays green, which is
§6.6's own condition. What catches it is `G-LIV-a`/`-b`/`-c`: each *would* pass on the refusal branch, so the
mutant has to be the sticky kind — and the arms' assertion that the victim chunk is still returned
(`containsID`) is what closes the "suppress everything forever" cheapest green. ⚠️ **I could not construct an
arm inside this unit that distinguishes "refuses forever" from "refuses correctly", and the honest statement
is that these three arms grade a refusal as a PASS by design (§2 P1), so a permanently-refusing appliance is
in contract at this surface and only `G-LIV-d` says otherwise.**

---

## HOLES

**`H-b75-1` — THE FIX ROTS `g-inv-d-the-custody-runs-at-the-boot-seam-only`, BY EFFECT, AND IT COULD NOT
NOT.** Measured (§7). The mutation still *applies* — `--verify-applies` is clean across the whole tree — so
this is the dangerous kind of rot, the kind only `--apply-all` sees. **The promotion seam is not redundant;
that arm's assertion is.** Re-authoring is the reviewer's. The shape that would settle it is an arm asserting
something the promotion establishes that no later `Retrieve` re-establishes — the **corpus attestation**
(`corpusExtent`, taken at the promotion, before any read exists) is the obvious candidate.

**`H-b75-2` — `gates/corpus-live` cannot presently red §6.6's cookie mutant, and the two things an arm would
need are named and measured (§8).** This is a hole in the CONTRACT, which §6.6 predicted in writing, and not
in the fix — the fix is immune to the act in both directions (0 forged reads, object removed, or a
fail-closed refusal). ⚠️ **A one-condition arm would be worse than none:** restore the cookie without forcing
a fresh connection and the forgery does not land, so the arm passes over a fix that has no check at all.

**`H-b75-3` — the in-flight window is real and measured at 8 forged answers across ten plants under 8-way
concurrency (§6).** Structurally bounded to reads already past their check. Not closed.

**`H-b75-4` — a mission carrying `corpus_embedding` — i.e. every mission `ingestion/corpus.py` really
provisions — pays the comparison TWICE per read** (compare, then verify), because a non-removable foreign
object is found every time: 104 µs vs 73 µs on the citing path. The one-line repair sits inside the block
four accepted mutants anchor on. **Reviewer's call, not mine.**

**`H-b75-5` — `gates/zeroize-staging`'s `G-STG-w` is load-sensitive and failed twice while this round's serial
sweep had the box busy; it then passed 6/6 on a quiet box at this commit and 3/3 at `HEAD~1`.** Not
attributable to this fix, and its own failure message anticipates the condition (*"the slow cadence… exists
precisely so that an admission is reachable on a loaded box"*). Recorded so the next reader who trips it does
not spend a pass on it. ⚠️ **It means a gate sweep run under load can manufacture a red here** — the same
shape as `H-b60-12`, one unit over.

**`H-b75-6` — the snapshot route that would close `H-b75-3` is blocked on a rot decision, not on difficulty
(§6).** `BEGIN DEFERRED` spanning the check and the query needs the comparison on a `*sql.Conn`;
`takeCorpusInventoryCustody`'s body is four mutants' anchor. **The choice is: a second implementation of the
comparison (drift), or reshaping the seam custody (rot four red mutants). Both are the reviewer's to
authorise.**

**`H-b75-7` — the custody runs on the POOL, not on the connection the query lands on.** `s.db.QueryContext`
may hand the check and the query different connections, and sqlite's *cached schema* is per connection even
though `sqlite_schema` itself is read from the file. I could not construct a case where this changes the
outcome — the comparison reads the file, so any connection sees a foreign object, and the remedy's `DROP`
moves the cookie so every connection re-plans — **and the one case that would settle it is a connection whose
cached schema and whose `sqlite_schema` read disagree, which is the cookie-put-back state, where the outcome
measured is a fail-closed refusal (§8). So the check-then-use-the-same-object law is satisfied in effect and
not in mechanism, and that distinction is worth a reviewer's eye.**

**`H-b75-8` — nothing re-examines the set between a mission's LAST read and its seal.** The three seams are
now open, promotion and read. An object planted after the final `Retrieve` of a mission is sealed in and
caught at the next boot — which is `24SPILL-P32`'s window, unchanged, and correct — but it means the sealed
artefact can carry an object the mission never noticed. Not a new exposure; named because the "three seams"
sentence in `corpus_live.go` reads like a claim of completeness and is not one.

## §9 What I think is wrong in the frozen files

**Nothing in `gates/corpus-live/CONTRACT.md` is wrong, and two of its decisions are better than they look
from the outside.** §3.7's refusal to freeze the cookie route into an arm — *"an arm written against an
implementation that does not exist yet is an arm written against a guess"* — is vindicated by §8: had that
arm been written, it would have been written one-condition and would have passed over a fix with no check at
all. And §2 P1's dropped publication clause is what let the read seam stay quiet on an honest mission, which
is the only reason `H-b75-4`'s cost is 104 µs and not a log line per answer.

**One correction to a sentence in `gates/corpus-inventory/CONTRACT.md`, offered and not acted on.** Its §3.8
row and `corpus_inventory.go`'s own comment both say the appliance *"NEVER RUNS `ANALYZE`"*, measured by the
string's absence from the tree. That is still true of this product, but it is now load-bearing for a check
that runs **per answer** rather than per boot: the day any dependency runs `ANALYZE` on a mission store — a
future sqlite driver, an operator tool, a maintenance verb — every `Retrieve` on that mission will drop the
statistics tables it finds, silently and forever, because they are unconditionally removable. That is correct
behaviour under the current premise and a self-inflicted performance cliff under a different one. **It wants
a sentence recording that the premise is now checked at answer frequency, not a code change today.**

**And `REVIEW-r72` §2's open question is ANSWERED, by running both binaries: it was the Go driver, and both
rounds were right about the binary each measured.** One `ANALYZE`, one table of 5 000 rows, one index over
`(TEXT, INT)`, on this host:

```
/usr/bin/sqlite3 3.51.0   →  sqlite_stat1                 (no ENABLE_STAT4 in compile_options)
modernc.org/sqlite        →  sqlite_stat1  sqlite_stat4   (ENABLE_STAT4 = true)
```

So `b73`'s *"one ANALYZE on this build writes two of them"* was correct — **the build it measured was the
appliance's own driver**, which is arguably the more relevant one. r72's residual also stands, and is now
sharper than "the exam cannot produce them": **the exam's ATTACKER (`/usr/bin/sqlite3`) cannot, so no arm in
this family will ever write `sqlite_stat4` — but the APPLIANCE'S OWN driver can, and does.** That is a
second, independent reason for the `H-b75-4` sentence above: the *"this appliance never runs `ANALYZE`"*
premise is now enforced at answer frequency, and the process that would falsify it is this one.
