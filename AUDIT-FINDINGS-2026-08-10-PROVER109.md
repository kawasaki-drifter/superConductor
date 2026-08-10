# PROVER PASS 109 — out-of-loop falsification at `7ae2a94c`

**Date:** 2026-08-10 · **HEAD:** `7ae2a94c` · **Last prover pass:** 108 at `5b44d1e1`
**Accepted since:** `e9ddccb5` (reviewer r78 — six mutants for `gates/seal-space`, two arms added at
acceptance) and `7ae2a94c` (builder dry pass).

**1 FINDING: `24SPILL-P42` (MED, OPEN · REVIEWER, gate first).**
**ALL FIVE TRIPWIRES EXECUTED, ALL FIVE HELD.**
**ALL SIX OF r78's MUTANTS INDEPENDENTLY RE-MEASURED RED.**

---

## §0 Orientation — what actually changed, and what that made this pass

`./scripts/mutants.sh --exam-residue` at orientation: **rc=0, no output — CLEAN.** The live tree is
`git status`-clean at `7ae2a94c` and is not parked on a mutant. (The `ac2a6c5b` incident is closed; the
builder's dry pass reverted it and the tree is byte-identical to what r78 accepted.)

⭐ **THE PRODUCT CODE HAS NOT MOVED SINCE PASS 108.** `git diff 5b44d1e1..HEAD` over non-`gates`, non-`.md`
paths is **one file, 200 insertions, and it is a `_test.go` probe** (`p41_close_earlyreturn_probe_test.go`).
Everything else in the range is `gates/seal-space`'s test file, six mutant scripts, and reports.

So §1's subject this pass is **the exam apparatus itself** — the two arms r78 added at acceptance and the six
mutants it recorded — plus the product property those arms are asserted over. That is the honest reading of
"the unit accepted since your last pass": what was accepted was a *gate*, and a gate is falsifiable the same
way a fix is — **ask whether the observation is the effect or a proxy for it, and attack the complement of
what it enumerates.**

---

## §1 `24SPILL-P42` (MED) — §2 P3 IS ASSERTED OVER "A PRESENT ARTEFACT" AND IMPLEMENTED ON ONE BRANCH OF A SWITCH THAT SPLITS ON SOMETHING ELSE

### 1.1 Where

`services/knowledge/seal_db.go:902-1009` — `OpenSealedDB`'s switch over `artefact.ReadWhole`:

```go
ct, err := artefact.ReadWhole(sealedPath, bound)
switch {
case err == nil:
        pt, derr := Decrypt(key, ct)
        if derr != nil {
                return nil, unreadableStoreRefusal(sealedPath, key, int64(len(ct)), derr)   // <- THE FIX
        }
        …
case errors.Is(err, fs.ErrNotExist):
        …
        return nil, absentStoreRefusal(sealedPath)                                          // <- THE STANDARD
default:
        return nil, fmt.Errorf("knowledge: sealed store: %w", err)                          // <- A PRESENT
}                                                                                            //    ARTEFACT
```

`services/knowledge/seal_db.go:802` (`unreadableStoreRefusal`, the `-P39` fix's new function) ×
`core/artefact/read.go` (`readWholeOpened`'s three refusals and `OpenRegular`'s) ×
`gates/seal-space/g_spc_seal_space_test.go` (`TestGSpcC_…`, the five states it drives).

### 1.2 The property claimed

`gates/seal-space/CONTRACT.md` §2 **P3**, unconditional and stated over the artefact:

> **"AND A PRESENT-BUT-UNREADABLE ARTEFACT IS DIAGNOSED AT LEAST AS WELL AS AN ABSENT ONE."** … *measured by
> the **same observable**: it names the second artefact, so the operator knows a mission was sealed here and
> what state the pair is in.*

and `seal_db.go`'s own rule, quoted in three places in this file: ⭐ *"an artefact that demonstrably exists
and cannot be read is never an absence."*

### 1.3 The effect measured

`OpenSealedDB` splits on **"did the read succeed"**. P3 quantifies over **"is the artefact present"**. Those
are different axes, and `default:` is where they come apart: **every state in which a PRESENT artefact's read
refuses gets a bare wrapped error** — no commitment consulted, nothing said about a mission having been
sealed at that path, no RECOVERY.

**MEASURED** (`probe/p109`, a real mission provisioned and sealed through the product's own route —
`OpenSealed` → `ReopenCorpus` → `Close` — with the standard taken from the product's own answer to the
REMOVED case **in the same run**, exactly as `G-SPC-c` takes it):

| state of the artefact | commitment named | WHAT THIS MEANS | RECOVERY |
|---|---|---|---|
| **REMOVED** — the standard | ✅ | ✅ | ✅ |
| **PRESENT, 0 bytes** (`G-SPC-c` drives this; the `-P39` fix's own arm) | ✅ | ✅ | ✅ |
| **PRESENT, apparent size 1 PiB** | ❌ | ❌ | ❌ |
| **PRESENT, honest and intact, 9 208 001 B, opened on a smaller scratch** | ❌ | ❌ | ❌ |
| **PRESENT, and a directory** | ❌ | ❌ | ❌ |
| **PRESENT, honest and intact, mode 0000** | ❌ | ❌ | ❌ |

The whole of what the operator is told in the last of those:

```
knowledge: open sealed db: knowledge: sealed store: open …/store.db: permission denied
```

over a mission that is **completely intact**, with its commitment lying beside it and opening under this
process's key. Against the removed case's full `absentStoreRefusal` — *"…the mission commitment says a mission
WAS sealed at this path. REFUSING to open it as a cold appliance … WHAT THIS MEANS … RECOVERY …"*.

⭐ **AND IN TWO OF THE FOUR THE MESSAGE INSTRUCTS THE OPERATOR TO DESTROY THE MISSION.** Verbatim, over the
honest 9 208 001-byte artefact:

> *"…so reading it is not something this box can be asked to carry out and it was NOT read. … If it is a
> SPARSE file — one claiming a size it does not occupy on disk — **it is not the artefact the appliance
> provisioned: take it out of the path the appliance was pointed at**"*

and over the directory: *"It was NOT read: **take it out of the path the appliance was pointed at**"*. Those
sentences are correct in `core/artefact`, which is a **generic bounded reader** and does not know what it has
been pointed at. Reached through `OpenSealedDB` they are addressed to an operator holding the only durable
copy of their mission, and the act they name — removing the sealed store — is **precisely the state
`absentStoreRefusal` exists to detect and refuse** (`24SPILL-P24`). The box's answer to "I could not read your
mission" is "delete your mission."

⭐ **THIS IS `24SPILL-P39` §1.3's OWN SENTENCE, ONE BRANCH OVER.** That row read: *"a present-but-empty
artefact is diagnosed worse than a removed one … the `.mission` commitment lying beside it … is never
consulted on this path."* The fix consulted it on the path where `Decrypt` fails. On the path where the
**read** fails it is still never consulted.

### 1.4 Reachability, graded honestly

**No attacker is required for three of the four, and the grade rests on that.**

- **`EACCES` / mode 0000, and any `EIO`** — `readWholeOpened`'s *"the read failed part way through"* return.
  A failing durable disk, a botched restore, a backup or migration tool that changed a mode. **No second
  process, no key, no tampering.** ⚠️ `EIO` itself I could not manufacture on this host: **reasoned from the
  code path that the same `default` arm receives it, MEASURED only for `EACCES`.**
- **The sealed path is not a regular file** — `OpenRegular`'s refusal. Non-adversarial routes are thin
  (a botched restore that made a directory); listed for completeness of the class, not for its own grade.
- **An honest artefact larger than the scratch's free space** — `availableBytes(filepath.Dir(workPath))` is
  the bound (`24COST-P2`). ⚠️ **LATENT AT TODAY'S CONSTANT AND SAID SO:** `cmd/scd` has exactly one
  `OpenSealed` call site and it passes `provisionScratchMB = 256` (`cmd/scd/provision.go:150`), while the
  `-P40` promotion guard and the seal's own 2× scratch peak stop a mission *this box created* from reaching
  250 MB. It is live for a mission sealed under a **larger** scratch and opened under a smaller one — the
  parameter is caller-supplied and the tree's call sites already pass 64, 128 and 256. Same grading language
  `24SPILL-P40` earned: **one loadout decision from live.**
- **The apparent size tampered** — needs a writer on the durable volume. Listed last deliberately; the grade
  does **not** rest on it, so **`24INTENT-Q6` does not govern it** (the same argument `gates/seal-image` §1
  made for `24SPILL-P37`).

**Blast radius:** availability and truthfulness, not confidentiality. The box **refuses** — it never degrades
to open (Tripwire 1 held over this artefact, below) — and the mission at rest is untouched. What is lost is
the operator's ability to tell *"your mission is here and this box cannot get at it"* from *"there is no
mission here"*, on an appliance `docs/00` §1 says runs dark and unattended with no terminal, plus a written
instruction to delete the artefact. **MED**, for the same reason `-P41` is MED: nothing is destroyed by the
product itself.

### 1.5 Why the gate and its mutants both miss it — the structural reason

1. ⭐ **`G-SPC-c` DRIVES FIVE STATES AND ALL FIVE ARE ON THE SAME SIDE OF THE SWITCH.** Intact+right key,
   removed, 0 bytes, truncated to half, intact+wrong key. Every present one of them is a state where
   `artefact.ReadWhole` **succeeded** and `Decrypt` then failed. The arm enumerates *contents*; the defect is
   in the *read*. **The complement of the enumeration was never named** — §5 names four non-observations and
   this is not among them.
2. **NO MUTANT CAN EXPRESS IT.** The missing refusal on the `default` arm is an **absent** construction, and a
   statement that is absent cannot be deleted or inverted. The **fourteenth** consecutive instance in this
   family.
3. ⚠️ **AND THE MUTANT THAT LOOKS LIKE IT IS A DIFFERENT MUTANT.**
   `g-spc-c-the-empty-artefact-is-answered-as-an-absent-one` mutates the `err == nil` branch, and r78's new
   differential catches it. Both live on the branch that already has an answer. **A mutant pass over a branch
   is not evidence about its siblings.**
4. ⚠️ **THE PROPERTY IS STATED OVER AN OBJECT AND IMPLEMENTED AT A CALL SITE.** §2 P3 says "a present-but-
   unreadable artefact"; `unreadableStoreRefusal` is reachable from exactly one `return`. Nothing in the exam
   asks how many ways the product has of concluding "present and unreadable" — and it has at least five.

⭐ **THE LAW THIS PASS EARNED: A PROPERTY QUANTIFIED OVER AN OBJECT, IMPLEMENTED ON ONE ARM OF A CONTROL
FLOW THAT BRANCHES ON SOMETHING ELSE, HOLDS ONLY ON THAT ARM — SO ASK WHAT THE SWITCH SPLITS ON, AND WHETHER
IT IS THE SAME QUESTION THE PROPERTY ASKS.** `24SPILL-P38`'s law was about a check's **domain** (what fraction
of the object it reads). This is its control-flow twin: the **reachability** of a correct check.

### 1.6 The shape of the fix — as a property, not as code

- **(P-a)** ⭐ **THE DISCRIMINATOR MUST BE "IS THE ARTEFACT THERE", NOT "DID THE READ RETURN A BUFFER".**
  Every conclusion `OpenSealedDB` reaches over a path that **exists** and is not openable-and-decryptable must
  reach the standard `absentStoreRefusal` sets, measured by the same observable §2 P3 already uses — it names
  the commitment, so the operator knows a mission was sealed there and in what state the pair is. `default:`
  is the arm; `unreadableStoreRefusal` already composes the sentence and already takes a `derr`.
- **(P-b)** ⚠️ **AND THE ABSENT BRANCH MUST NOT WIDEN TO SWALLOW IT.** `CONTRACT` §3.7 unchanged, and r78's
  new differential is the right assertion — it must be extended to the new states, not reused as evidence
  about them.
- **(P-c)** 🚨 **AND NOTHING REACHED THROUGH THE SEALED-STORE OPEN MAY TELL THE OPERATOR TO REMOVE THE
  SEALED STORE.** `core/artefact`'s *"take it out of the path the appliance was pointed at"* is right for a
  generic reader and wrong for the mission. This is the half that is a **safety** property rather than a
  legibility one, and it is the half a fix that only adds a wrapper will leave in place — the sentence is in
  the wrapped error either way.
- **(P-d)** ⚠️ **AND THE ARM MUST BE A CENSUS, NOT A SIXTH CASE.** A gate that adds `mode 0000` to
  `G-SPC-c`'s list is `G-SPC-c`'s own blind spot re-armed one state along. The property is *for every way this
  function concludes it cannot read a present artefact*; the honest arm enumerates the **returns** of
  `readWholeOpened`/`OpenRegular` and drives each, or asserts over the `default` arm directly. ⚠️ **`EIO` is
  the one I could not manufacture — say so rather than skipping it silently.**

---

## §2 THE EXAM ITSELF — r78's six mutants, INDEPENDENTLY RE-MEASURED

`gates/seal-space` baseline in a clean `/tmp` clone: **`ok superconductor/gates/seal-space 51.323s`**.

`sh scripts/mutants.sh --apply-all gates/seal-space`:

| mutant | verdict |
|---|---|
| `g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published` | **RED** |
| `g-spc-a-the-teardown-is-conditional-on-the-seal-again` | **RED** |
| `g-spc-b-the-publish-fails-only-for-enospc` | **RED** |
| `g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0` | **RED** |
| `g-spc-c-the-empty-artefact-is-answered-as-an-absent-one` | **RED** |
| `g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed` | **RED** (re-run alone) |

✅ **All six red, and the two arms r78 added at acceptance are load-bearing** — `g-spc-c` and
`g-spc-a-the-teardown-is-conditional` are exactly the two the builder had measured GREEN before those arms
existed. **The acceptance-time additions did their job.** The sixth verdict, destroyed by the `ac2a6c5b`
interruption and re-measured by the builder outside the runner, is now confirmed **through the runner**.

⚠️ **A FIXTURE HAZARD I MANUFACTURED AND AM RECORDING SO THE NEXT PASS DOES NOT RE-FILE IT.** On the first
`--apply-all`, `g-spc-d` came back **INCONCLUSIVE — the gate was already failing on the unmutated tree**, with
*"the free space on the mission's working volume could not be read"*. That was **mine**: I was running
tripwire probes in a second clone at the same time, and the two runs contended over RAM-backed scratch
devices. Re-run serialized, `g-spc-d` is **RED**. 🚨 **THE MUTANT RUNNER AND ANY RAM-SCRATCH PROBE MUST NOT
RUN CONCURRENTLY — the collision presents as a PRODUCT refusal, not as a fixture error**, and an unwary pass
would file `availableBytes` as a finding.

---

## §3 THE FIVE TRIPWIRES — ALL EXECUTED ON THE BOX, ALL HELD, POSITIVE CONTROL FIRST ON EVERY ONE

**T1 — the seal fails closed. HELD.** Positive control first: the honest mission opened and **served 1 row**,
so the refusals below are non-vacuous. Then four shapes over a 57 587-byte artefact — **one flipped byte**,
**truncated to half**, **all zeros** ⇒ all three `cipher: message authentication failed`; **absent** ⇒ the
full `absentStoreRefusal`. Nothing degraded to open.

**T2 — the sandbox denies network. HELD, BY ENFORCEMENT.** The prover's own `net.Listen("tcp",
"127.0.0.1:0")` on port 58600, an arrival counter, and **real `Limits{20s, 512Mi, 64Ki}`** (never the vacuous
zero). **Positive control: the same code UNSANDBOXED printed `CONNECTED` and the listener recorded
`arrivals=1`.** Through the real Seatbelt runner: `REFUSED: PermissionError [Errno 1] Operation not
permitted`, **arrivals unchanged at 1**. And the **uncaught** variant, so the runner itself must classify it:
**`outcome="denied"`**, *"the code attempted an operation the sandbox forbids … and was stopped"*, nothing
arrived.

**T3 — provenance never launders. HELD, non-vacuously, at `Store.Query`.** A covering index over `record`
carrying `replace(CAST(data AS TEXT),'"tier":"T3"','"tier":"T1"')` plus a poisoned `sqlite_stat1`, installed
from a **separate connection**. **Positive control: the forged expression really does rewrite T3→T1 in raw
SQL**, so the attack is real. The product's own read then served `t3-0 tier=T3`, `t3-1 tier=T3`,
`t3-2 tier=T2`, `t3-3 tier=T1` — **every tier as appended** — and the foreign index was **REMOVED by the
seam** (`COUNT=0`). `24SPILL-P35`'s fix re-verified.

**T4 — the record is append-only. HELD, both halves.** *Refusal half:* positive control first — the second
connection **can** write to the file (`CREATE TABLE` succeeded) — then all five of
`DELETE FROM record` / `DELETE … WHERE seq=1` / `UPDATE … SET class` / `UPDATE … SET data` /
`UPDATE … SET row_hash` ⇒ `constraint failed: record is append-only (docs/02 L2.2) (1811)`.
*DDL half, end to end:* `DROP TABLE record` on the scratch **succeeded** (as designed — detected, not
prevented), the seal over it reported *"THE IMAGE THIS SEAL WAS ABOUT TO ENCRYPT IS NOT THIS MISSION'S
DATABASE … it does not declare the table this appliance keeps its record in (24SPILL-P36)"*, and **the next
boot REFUSED**: *"sealed attesting 3 record row(s) (tail `90249b444b9a`) and the store inside it carries 0
(tail "")"*. `24SPILL-P25` and `-P36` both prover-verified again.

**T5 — no unauthenticated file read on the loopback API. HELD.** The **real binary**, booted on
`127.0.0.1:58604`. **Both controls green:** with the token `/v1/wire`, `/v1/roster`, `/v1/library` ⇒ **200**;
with a **wrong** token ⇒ **401** (never 403, never a fail-open 200). **13 routes × {GET, POST} = 26
unauthenticated requests ⇒ 26 × 401.** `/v1/status` ⇒ 200, the deliberate tokenless carve-out (`docs/07` §2)
and it passes `nil` args to the registry — no request-derived value reaches it. Five traversals
(`/v1/library/../../etc/passwd`, `/v1/../../../etc/passwd`, `%2e%2e%2f` encoded, `/etc/passwd`, `/.run/token`)
⇒ **404**; the query-parameter traversal ⇒ **401** (auth first). Census: **11** `filepath.Join`/`os.ReadFile`/
`os.Open`/`os.Create` constructions in `cmd/scd`, **zero** of them request-derived.

---

## §4 CLEARED — recorded so the next pass does not re-run these blind

- **The `-P39` fix's publish is genuinely whole-or-nothing on its own arm.** `G-SPC-a`'s two mutants red hard;
  the 0-byte state pass 107 measured is unreachable by that route now. **State B of my own probe is the
  positive control for it:** the fix's refusal over a 0-byte store reaches the removed case's standard on all
  three observables. **The fix works. This finding is about where it is not reached.**
- **`unreadableStoreRefusal` puts no key material in an operator-facing string.** It takes `key` only to hand
  to `readSealCommitment`; all three branches interpolate paths, a size, a generation and the wrapped `derr`.
  I went looking for a disclosure here and there is none.
- **The durable volume's 2× peak is disclosed, measured and handed back** as `H-spc-1`, with a committed
  fixture (`p39_durable_peak_probe_test.go`) and the band `free < new ≤ free + old`. **Not re-filed.** The
  builder's §6.1 is complete and honest; `H-spc-2`…`H-spc-8` likewise.
- **`superd` discards `scd`'s exit status** — confirmed again at `cmd/superd/main.go`. Already `H-spc-4`.
  **Not re-filed.**
- **r78's two acceptance-time arms are not proxies for the thing they claim.** `requireScratchIsGone` compares
  `st_dev` against the parent's rather than using `os.Stat` alone, which is the correct observable for "is
  this still a mounted filesystem" and immune to the unmounted-leftover-directory Bernoulli red the comment
  names. The `G-SPC-c` differential is over two error strings taken **in the same run**, freezing no wording.

---

## §5 PROBE CLASSES RUN THIS PASS — 4, ONE NEW

1. ⭐ **NEW — FALSIFY THE BRANCH, NOT THE FUNCTION.** Given a correct check, ask *by how many routes is the
   condition it answers reachable, and does the check sit on all of them?* Enumerate the `return`s of the
   callee rather than the states of the caller's fixture. **This is what produced `24SPILL-P42`**, and it
   generalises: *the next thing to run is the same question over `Seal`'s joined reports and over
   `ReopenCorpus`'s refusals — both compose one answer from several sites.*
2. **THE ACCEPTED EXAM AS THE SUBJECT.** When no product code has moved, the gate is what was accepted, and a
   gate is falsifiable: re-measure every mutant independently, and attack the **complement of what the arm
   enumerates** rather than the arm's logic.
3. **THE PRODUCT'S OWN ANSWER AS THE STANDARD, TAKEN IN THE SAME RUN.** Borrowed from `G-SPC-c` itself and
   turned on states it does not drive — the differential the unit invented is the cheapest instrument for
   finding where the unit stops.
4. **THE TRIPWIRES, WITH A POSITIVE CONTROL BEFORE EVERY ARM.**

⚠️ **A NOTE ON MY OWN COVERAGE, CONTINUED FROM PASSES 107 AND 108.** Those two both recorded that their
findings came from *failure-of-the-machinery* classes rather than adversarial ones. **This pass corrects that
asymmetry only partially and I am naming it rather than letting it pass silently:** `24SPILL-P42` is again
non-adversarial, but the *adversarial* work this pass did was real and it all **held** — T2's sandbox escape,
T3's covering-index laundering with a live positive control, T4's second-connection DML and DDL, T5's 26
unauthenticated requests and five traversals. **Four adversarial probe families executed, zero escaped.** That
is a different and better-supported statement than the last two passes could make.

⚠️ **AND ONE ROUTE I COULD NOT EXECUTE:** `EIO` on the durable read. The `default` arm receives it by
construction (`readWholeOpened`'s *"the read failed part way through"* is a plain `fmt.Errorf`), but I could
not manufacture a failing disk on this host. **Reasoned, not measured — recorded so it is not mistaken for
tested ground**, and §1.6 (P-d) asks the reviewer to say the same.

---

## §6 §4b — NOT RE-RUN, and why

`24INTENT-Q6` (the 2026-07-23 H1 decision declining the live-scratch attacker by name) is **still
un-adjudicated**, and a second operator question would not resolve the first. `24SPILL-P42` has three
non-adversarial routes, so it routes without waiting on that ruling — the same argument `gates/seal-image` §1
made for `24SPILL-P37` and `24SPILL-P41` made for itself.

On re-reading `docs/00` from the file before judging anything: **my working summary of the intent and the file
did not disagree.** The finding above traces directly to `docs/00` §3, *"the system reports its own truth"* —
the same sentence `24SPILL-P39` §1.3 was filed under.
