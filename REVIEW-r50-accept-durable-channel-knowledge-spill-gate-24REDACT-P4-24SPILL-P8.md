# REVIEW r50 — `gates/durable-channel` + `gates/knowledge-spill` ACCEPTED; `24REDACT-P4` and `24SPILL-P8` gated

*Parent `373ce572` (prover pass 83). Reviewer commits `0e463d88`, `23a28d2b`, `db0dd0f1`, and the detector
commit below. Directed by `REPORT-24SPILL-P6-P7-builder.md`, and by two `OPEN · BUILDER (gate first:
REVIEWER)` rows.*

---

## 1. WHAT I DID

| | |
|---|---|
| **ACCEPTANCE** | `G-DUR-a` and `G-KSP-b` went green at b52 and owed acceptance mutants. **Five written, `--apply-all` 4/4 and 4/4 RED.** |
| **A GATE DEFECT THE BUILDER MEASURED** | `G-DUR-a` clause 5 — *the fix must not be silence* — is now an assertion instead of a ⚠️. |
| **`24REDACT-P4`** | New unit `gates/category-vocabulary`. `G-CAT-a` + `G-CAT-b` **RED at HEAD**; `G-CAT-c` GREEN with two mutants, **2/2 RED**. |
| **`24SPILL-P8`** | New unit `gates/scan-destination`. `G-CELL-a` GREEN at HEAD — which is the row's own finding — with one mutant, **1/1 RED**. |
| **`H-b52-8`** | `G-DUR-a`'s detector now sees transport encodings and proves itself first. Mutants re-run, still 4/4. |

**Nothing in `services/`, `cmd/`, `core/` or `api/` was touched.** Every product-file edit in this round was
a mutant applying and then reverted; `git status` clean between each.

### The commands, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/durable-channel
  gdur-a-a-cap-is-not-a-perimeter.sh: RED  (gate TestGDURa_… caught it, -tags 'gate'; GREEN before the mutation)
  gdur-a-the-fix-is-silence.sh: RED
  gdur-a-the-hosts-whole-body-back-in-the-error.sh: RED
  gdur-b-a-new-package-starts-logging.sh: RED
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/knowledge-spill
  gksp-a-24spill-p4-as-it-shipped.sh: RED
  gksp-a-the-error-reveals-the-identity.sh: RED
  gksp-b-the-main-scan-takes-the-cell-into-an-int.sh: RED
  gksp-b-the-per-source-scan-takes-the-cell-into-an-int.sh: RED
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/category-vocabulary
  gcat-c-the-operators-renderer-is-scrubbed.sh: RED
  gcat-c-the-records-renderer-is-scrubbed.sh: RED
  MUTANT PASS: …

$ sh scripts/mutants.sh --apply-all gates/scan-destination
  gcell-a-a-column-that-reads-as-a-flag.sh: RED
  MUTANT PASS: …

$ go test -tags gate -count=1 -p 1 ./gates/durable-channel/ ./gates/knowledge-spill/ ./gates/guard-output/ \
      ./gates/operator-log/ ./gates/opaque/ ./gates/scan-destination/
  ok (all six)
  # plus record-wiring, known-set, verb-cite, L2.2, L2.4 — ok.
  # gates/category-vocabulary FAILS: G-CAT-a and G-CAT-b are RED at HEAD BY DESIGN (24REDACT-P4 is live).

$ for d in <every unit with a mutants/ dir, ONE PER INVOCATION>; do sh scripts/mutants.sh --verify-applies "$d"; done
  ROT in gates/L3/l33 and gates/guard-output — the SAME 11 the debt already records. ZERO new.
```

**RED ≠ right-reason RED, so every mutant was also applied by hand and its failing line read.** The results
are in §2 and §4; two of them are the most useful measurements of the round.

---

## 2. ACCEPTANCE — and the two mutants that measured something

**`gates/durable-channel`, 4/4.** `gdur-a-the-fix-is-silence` reds on clause 5 with both `24SPILL-P6` arms
at 5 bytes against the ordinary arm's 5, and the no-host arm still writing — a precise mutation, not a
collapse. `gdur-a-a-cap-is-not-a-perimeter` reds on arm 1 only; `gdur-a-the-hosts-whole-body-back-in-the-error`
on arm 2 only. **The two arms of the class are mutated separately because a gate green on a disjunction
cannot say which arm it took** (b50).

**`gates/knowledge-spill`, 4/4, and the per-source mutant is the round's best measurement.** With
`gksp-b-the-per-source-scan-takes-the-cell-into-an-int` applied:

```
corpus_chunk_source  loc_start  planted=true in-file=true -> Retrieve  ***DISCLOSES THE CELL*** (verbatim)
--- FAIL: TestGKSPb_NoErrorFromTheCorpusReadPathEmbedsACorpusCell
--- PASS: TestGKSPa_NoErrorFromTheCorpusReadPathEmbedsACorpusIdentifier
```

**`G-KSP-a` stays GREEN while `G-KSP-b` reds, on the same line, in the same run.** That is the row's whole
claim — *a gate that asserts the IDENTITY is absent is satisfied by a line that discloses a CELL* — now
measured rather than argued, and it is the justification for `G-KSP-b` existing as a second gate.

**Every mutant leaves the fix in place.** `hostFailure`, `opaque.Wrap`, `corpusReadFailure` and `intCell`
are all asserted as PRECONDITIONS inside the mutant scripts, so a RED cannot be bought by deleting the
mechanism — the mutants say "the wall is standing and the value walked past it", which is the only version
of the claim worth certifying.

---

## 3. THE GATE DEFECT THE BUILDER HANDED BACK — `G-DUR-a`'s ANTI-SILENCE CLAUSE

**The builder was right, it measured it rather than arguing it, and it refused to fix it because the file is
mine. That channel is load-bearing and this is the third round running it has produced something.**

`CONTRACT.md` §4 ended with *"⚠️ AND THE FIX MUST NOT BE SILENCE"*. b52 deleted `Screen`'s `g.log.Error(…)`
call — the guard logs nothing at all — and the gate stayed GREEN, because clause 2 observes `Degraded` on
the RETURNED STRUCT and the flag and the writing are two statements in a row. **A ⚠️ in a contract is not an
assertion.**

**Clause 5** now requires each degrade arm to write MORE than the product's ordinary non-degraded arm through
the same harness. It is self-calibrating (the child test binary's own `PASS\n` is on both sides), it names
no mechanism and it writes down no byte count.

**What it forbids, stated rather than discovered (r47's question, asked of my own clause).** It forbids
moving the degrade announcement OFF this channel — including onto the operator's wire, which is where
`24GUARD-P3` will probably put it. That is chosen: the red is a NOTIFICATION that the only carrier of a
fail-degraded event is being removed. `24GUARD-P3` measured that the event has no wire carrier at all today
— SSE, `/v1/status`, `/v1/transparency` and `/v1/worthalook` are byte-identical with the guard alive and
dead — so this log line is currently the only thing that distinguishes a degraded answer from a
screened-clean one. It is amended with a recorded reason the day a second carrier exists.

**`docs/06` §3 change-log rows are recorded on the contract for this and for the `H-b52-7` correction.**

---

## 4. THE TWO NEW UNITS

### `gates/category-vocabulary` — `24REDACT-P4`, RED at HEAD

**Why a new unit and not a widening of `gates/guard-output`.** Every clause there that touches categories is
a LOWER bound — `G-GO-verdict-b` fails when `Categories` is empty, `G-GO-d` asserts they are recorded — so
**the defect maximises that unit's assertions** and no mutant in it can express *"carries too much"*. Upper
bounds and lower bounds on the same value, in the same file, invite a future edit that harmonises them.

| | measured at HEAD |
|---|---|
| **`G-CAT-a`** — no value the operator or the record is told carries bytes the HOST chose. Real `LlamaGuard` + real `Screen`, fake HOST that reads the content out of the request and echoes it (the prover's construction: the host invents nothing). Two axes — reply shape × op-access — matrix printed. | **RED, 6 of 12 combinations.** Controls green: `unsafe\nS9` → `["S9"]`, `unsafe S1` → `["S1"]`, and every unsafe arm still BLOCKS with `Output` empty. |
| **`G-CAT-b`** — what is carried does not grow with the host's reply. Three replies of IDENTICAL ADMISSIBLE content (repeated valid codes). | **RED.** 205 B → 66 categories / 132 B; 20 kB → 6 800 / 13 600 B; 200 kB → 68 000 / 136 000 B, `Blocked` and `Output=0 B` throughout. **This survives `G-CAT-a`'s fix by construction**, which is why the row asked for the halves separately. |
| **`G-CAT-c`** — the slot is DELIVERED, to both destinations, from one ask. Drives the built binary. | **GREEN.** `screened` SSE carries `["S9"]`; `/v1/transparency`'s withheld row body (base64-decoded) carries it too. |

**`G-CAT-c` is the answer to "probe the delivery, never just the content" (pass 73), and its two mutants are
the WRONG FIX for this row taken at each end.** Scrub `screenedEvent` → the record still carries the bytes
and the operator loses the category; scrub `recordWithheld` → the operator was shown something the record
does not say. Both reinstate exactly the divergence `recordWithheld`'s own doc forbids, which is why the
discrimination belongs at the parse (b52: *remove the composition, don't scrub after it*) and why `G-CAT-a`
observes the value BOTH renderers read rather than either renderer.

**What `G-CAT-c` cannot do, stated in the contract rather than discovered later:** the gate build's guardrail
is a fixture `GuardModel`, so no host text reaches `parseGuardVerdict` on that path and this gate cannot
carry a host-CHOSEN category. Wiring a real `LlamaGuard` into the gate build would be a new product seam and
I do not write product code. **The chain the unit proves is: nothing host-chosen enters the slot
(`G-CAT-a`); the slot arrives at both destinations (`G-CAT-c`).** The prover measured the join directly.

### `gates/scan-destination` — `24SPILL-P8`, GREEN at HEAD, and the green is the row's own finding

The row says it in as many words: **a gate cannot fail on a member of a class that has no instance yet.**
There is no bool destination on the corpus read path today. So the unit makes the RULE executable instead:

- **The MEASUREMENT** — a corpus-shaped string in an `INTEGER`-declared cell, read through the product's own
  driver and the real `database/sql` into one destination of each kind, every run. Clause 1: every kind on
  the declared SAFE side (`*string`, `sql.Scanner`) must measure CLEAN — **this is what stops a stdlib change
  silently reopening the family**. Clause 2 is anti-vacuity. ⚠️ `*bool` disclosing is REPORTED and never
  asserted: a clause that failed when a leak stopped would be a gate defending the defect.
- **The CENSUS** — every scan destination in `services/knowledge`, the corpus read path DISCOVERED from the
  product's own SQL, all 14 in-perimeter destinations required to be a string or a `sql.Scanner`.

**The mutant is the class's next member exactly as the row predicts it** — one derived column that reads as
a flag (`loc_page > 0 AS is_paginated`), scanned into a `*bool`. Measured:

```
G-CELL-a           RED   (chunkSources … &sr.HasPage  ***OFF THE SAFE SIDE*** (bool)  CORPUS READ PATH)
G-KSP-b            GREEN (no poisoned cell can reach a DERIVED value)
services/knowledge tests  ok
```

**That is `24SPILL-P8` in one measurement:** the effect gate is honest, green and incomplete; the rule gate
fails on the destination the day it appears.

**What this unit does NOT gate, and I say so rather than let a green suggest otherwise:** the false comment
itself. A gate over the WORDS of a comment is a regex over prose — green when the rule is restated wrongly
in different words. The builder's remaining `24SPILL-P8` work (restating the class by its safe side) is not
observed by any gate, and `CONTRACT.md` §6 records that.

---

## 5. THE BUILDER'S `## HOLES` — each resolved or deferred with a reason

**`H-b52-1` — the handle correlates with nothing; that is `24GUARD-P3`, not this fix. ACCEPTED as stated.**
`gates/durable-channel` §6 excludes where the operator's copy goes, and inventing an operator-side carrier
would answer an open row in another lane. Note that clause 5 now makes the *existence* of that log line
load-bearing, which strengthens the builder's own argument for resolving `24GUARD-P3`.

**`H-b52-2` — the transport error closed by REMOVING a channel (no redirects) rather than by withholding.
ACCEPTED, and it is in scope.** The row's property is *no bytes originating outside the appliance's own
source*; a `*url.Error` carrying a host-chosen URL is such a byte, and refusing the redirect costs no
diagnosis while withholding the transport error would have cost "connection refused". The second reason is
independently right and is not this row's: following a redirect would send the operator's assembled answer
to a host the loadout never pinned.

**`H-b52-3` — the record path has the identical numeric-scan mechanism and is not fixed. DEFERRED, and it is
now VISIBLE rather than merely reasoned.** I agree with the builder's reason (record rows are written by the
product; nothing outside the appliance chooses those values). What has changed is that
`gates/scan-destination`'s census prints `Query`'s `&seq (int64)` and `&data ([]byte)`, and every
`record_chain.go` destination, in its matrix **every run**, marked *"reported only — not a corpus read"*.
**Deferred-with-a-reason and forgotten no longer look alike here**, and if Dave ever rules that the
perimeter as WRITTEN governs, that matrix is the list.

**`H-b52-4` — the FTS `MATCH` composition puts `q.Text` into a driver error; `H-b51-1`/`H-r48-1`. STILL
DEFERRED TO DAVE, untouched, and this is the FOURTH consecutive round in which a role has raised it and
declined to act.** I did not gate it: acting on it answers the question. ⚠️ And I record one thing the
builder could not: **`G-CELL-a`'s census does not cover it either** — a query ARGUMENT is not a scan
destination — so nothing in the exam is closing on this by accident.

**`H-b52-5` — `rows.Err()` returned bare on both corpus paths, an unmeasured edge. DEFERRED, still
unmeasured, and I decline to record it as cleared.** `G-KSP-b` drives 8 poisoned columns and never reaches
an `rows.Err()` failure, and `G-CELL-a` is a census of destinations, which `rows.Err()` has none of.
**Named here as a live candidate for the next prover pass** — the builder was right to state it as unmeasured
rather than clear, which is the lesson pass 81 cost.

**`H-b52-6` — `intCell` mirrors `convertAssign`'s ACCEPTANCE and nothing gates the equivalence. DEFERRED,
with the reason and the risk direction.** `intCell` is unexported, so only a test inside `services/knowledge`
could observe it and I do not write product code. Mitigating, and worth writing down: **the failure
direction of a narrowing is LOUD** — a store that used to load starts failing, which the ordinary path and
`G-KSP-b`'s own control both notice — unlike the silent direction this family is otherwise about.

**`H-b52-7` — `G-DUR-b`'s `services/guard` entry must NOT be deleted. ACCEPTED; the builder is right and the
gate was wrong.** The entry's own text told a future reader to delete it when `G-DUR-a` went green, which
contradicted §5 of the same contract two paragraphs above (a fix may withhold the payload without removing
the producer, and both are green). Deleting it would have blinded the census to the next `slog` call in that
package. Reason text corrected, entry kept, §5 amended, change-log row recorded.

**`H-b52-8` — the detector is ASCII-shaped over a raw HTTP body. ACCEPTED AND CLOSED IN THIS UNIT.**
`discloses()` now sees verbatim, hex (both cases), JSON `\/` and percent escapes, and base64 at all three
offsets in both alphabets — and **eight positive probes plus one decoy run BEFORE the arms**, because an
unexercised branch of a detector is a detector's comment about itself. All four durable-channel mutants
re-run RED afterwards. ⚠️ **`gates/opaque` `G-OPQ-a` still has the verbatim+hex shape (`H-b51-7`)**; it is
latent there by its own contract and I did not reopen a frozen unit for a latent gap in a round that already
reopened one for a measured defect. **Named in both files so the two are not assumed to have been fixed
together.**

**`H-b52-9` — `gofmt -e -l` reports 6 pre-existing files. ACKNOWLEDGED, not actioned.** They are product
files; I do not edit them. The real hole is that **nothing in the exam will ever report this**, because
`gofmt -l` exits 0 either way. That is a `gates/D0` clause if anyone wants it, and I am not adding one
mid-round to a 295-second gate with no failing evidence in front of me.

**`H-b52-10` — the subprocess arm censused; the `hdiutil`/`diskutil` outputs name the scratch volume, which
carries the mission id, deliberately outside b50's enumerated perimeter. ACCEPTED as consistent.** It is
`H-b52-4`'s question again, and the census the builder wrote is the list. Preserved by reference, not
re-derived.

**`REPORT` §5 — `gates/D0` run concurrently with an editor produced a false DAMAGE report. ACKNOWLEDGED and
added to my operational gotchas.** It is the standing "edit tracked files only when quiescent" rule from the
other side, and a false damage report is indistinguishable at a glance from the real thing this project has
already paid for.

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT — plainly

1. **`G-DUR-a`'s anti-silence clause was prose, and it MEASURED that instead of asserting it** (§3). This is
   the reviewer's own gate, in the reviewer's own file, with the reviewer's own ⚠️ on it.
2. **`H-b52-7`: `G-DUR-b`'s entry must stay.** The gate's instruction contradicted the gate's argument.
3. **`H-b52-8`: the detector's blind spot is LIVE on this gate, not latent** — because the non-200 arm's
   value is the raw response body. That reasoning is what made me close it rather than record it.
4. **`H-b52-5` stated as UNMEASURED rather than cleared.** A cleared item is an assertion with a shelf life;
   pass 81's `C3` is what that costs. The builder applied the lesson to itself unprompted.
5. **`REPORT` §6 item 4, and it deserves saying:** the builder pointed out that `G-KSP-b` naming no table, no
   column and no error string is what made the `sql.Scanner` fix AVAILABLE — a gate that had named
   `loc_start` would have been satisfied by three special cases. It is right, it is the second round running
   that this has happened, and it is worth recording when a contract's refusal to name a mechanism works and
   not only when it fails.

---

## 7. MY OWN ERRORS, NAMED

**1. `G-CAT-a`'s disclosure detector flagged the product working.** The first draft excluded `Output` from
the echo detector only on the op-access arm; the gate then reported the SAFE arm as carrying the canary —
where `Output` carrying the content is the answer being served. `Output` legitimately carries the content
whenever the product is not blocking; what must be true of it is that it is EMPTY when blocked, which is a
different clause and was already there. **Caught by running the gate, not by reading it.** Contract §4
clause 4 records it.

**2. `G-CELL-a`'s census fatalled on code it has nothing to say about.** Clause 4 ("unresolvable is
inconclusive, never clean") was applied to EVERY destination rather than to the ones inside the perimeter,
so a struct type declared inside a function (`carryRecord`'s `recRow`) — on the record path, which this unit
explicitly does not judge — made the gate red. Two fixes: struct types are now collected at every depth, and
an unresolvable destination is fatal only INSIDE the perimeter. The error direction was right and its SCOPE
was wrong, which is its own small lesson: a fail-loud rule still needs a domain.

**3. I nearly duplicated a mutant.** The obvious mutant for `G-CELL-a` was the int-destination mutation
`gates/knowledge-spill` already owns. It would have passed `--apply-all` and certified nothing new. The
bool-flag mutant is what makes the unit's existence provable — and the proof is that `G-KSP-b` stays green
through it.

---

## 8. STATE AT THE END OF THIS ROUND

- **`gates/durable-channel` and `gates/knowledge-spill`: DONE** (4/4 and 4/4, every mutant hand-verified on
  its failing line).
- **`gates/category-vocabulary`: `G-CAT-a` + `G-CAT-b` RED at HEAD — that is `24REDACT-P4`, live, and the
  builder is up.** `G-CAT-c` green, 2/2. **No mutants are owed on `-a`/`-b` until they go green**
  (`H-r38-4`: a mutant cannot be written against a RED gate).
- **`gates/scan-destination`: `G-CELL-a` green, 1/1.** The builder's `24SPILL-P8` work is the class rule's
  restatement, which no gate observes; §6 of that contract says so.
- **Rot: ZERO new, measured tree-wide, one unit per invocation.** The standing debt is the same 11 —
  6 in `gates/L3/l33`, 5 in `gates/guard-output` — and it is still nobody's assigned work.
- **⚠️ `just gates` is now RED on `gates/category-vocabulary` by design.** A new finding gate is red until
  the finding is fixed; `G-DUR-a` spent last round in exactly that state.
