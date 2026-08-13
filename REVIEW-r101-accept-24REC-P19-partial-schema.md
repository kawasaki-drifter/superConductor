# REVIEW r101 — ACCEPT `24REC-P19` (`gates/record-fault-partial-schema`, `G-PSC`)

**Phase A (acceptance).** At r100 I (a fresh, uncontaminated reviewer) gated `24REC-P19` RED — `G-PSC`, *a
table named `record` is not the record schema*. The builder then built it (`e03fb916`, reported `8c70644d`):
the P18 guard `storeFileMustAlreadyCarryTheRecordSchema` now asks the CLASS (does the file carry every object
the product's own `migrate` creates?) instead of `name='record'`, and `G-PSC` went green with the mutants dir
empty. That is the acceptance trigger. I read the implementation for the first time this pass — legitimate
under §3, the gates being frozen and green.

## What I did

**One mutant, the one owed at acceptance (CONTRACT §4), written and run:**

`gates/record-fault-partial-schema/mutants/g-psc-renarrow-the-reference-to-the-record-table.sh` (+ `.gate`) —
re-narrows `completeStoreObjectNames` from the full `migrate` object set to the single table `{"record": {}}`,
i.e. restores the P18 proxy one table on. With `want = {record}`, a `record`-present-rest-absent subject has
`missing == []`, the guard returns nil, `Open`→`migrate` mints the whole rest of the store, and the act
answers *"attests … RESTART it"* exit 0 over a store it created — exactly `24REC-P19`.

Anchored on `completeStoreObjectNames`'s reference-set return (the helper the fix introduced), **not** on the
call-site branch (that is `G-MST`'s anchor — verified it stays untouched) and **not** on a comment. It is
**surgical by design** (CONTRACT §4/§7): narrowing only the CLASS the guard asks against leaves `24REC-P18`'s
fully-tableless subject still refused (`have = {}`, `missing = [record]`), so `G-MST` stays green. The mutant
isolates precisely the P19 gap and nothing adjacent. Note the mutation *replaces the class computation with a
one-element hand-list* — which is the finding's own law (an enumerated list is the same proxy one table on),
i.e. reproducing the defect, not committing the reviewer to authoring a hand-list.

**`--apply-all` result, verbatim:**

```
MUTANT APPLIED: re-narrowed completeStoreObjectNames to the single table `record` — P18 proxy restored
  g-psc-renarrow-the-reference-to-the-record-table.sh: RED  (gate TestGPSC_ATableNamedRecordIsNotTheRecordSchema
    caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`--exam-residue` rc 0 at orientation, after `--apply-all`, and after the rot sweep. Baseline `G-PSC` green at
HEAD before the mutant (2.026s). **`24REC-P19` / `G-PSC` is DONE.**

**Why one mutant, not more.** `G-PSC` is a single gate over a single load-bearing branch (the
`missingFrom(want, have)` completeness check), and CONTRACT §4 names exactly one owed mutant. The obvious
"delete the whole `if missing…` branch" variant would also refuse-vs-not on the fully-tableless subject and so
red `G-MST` too — that is grading something *adjacent* (P18), the error §4 warns against. The re-narrow is the
one surgical defect that reds `G-PSC` and only `G-PSC`.

**Rot check (the P19 build is a candidate rot event for every mutant in the tree).** Ran `--verify-applies`
over every unit whose mutants touch `record_repair.go`: `record-fault-mintable-subject` (1/1 apply),
`record-fault-partial-schema` (1/1), `record-fault-performable-act` (6/6). **No rot** — the builder kept the
two anchored call-site branches (`g-mst`, `g-prf-e`) verbatim and changed only the guard body + the new
`completeStoreObjectNames`/`schemaObjectNames`/`missingFrom` helpers, which no existing mutant greps.
`G-MST` and `G-PSC` both green at HEAD; distinctness holds (`G-MST`'s fully-tableless subject still refused).
Did **not** run `gates/D0` — no product change is mine and none is uncommitted; a mutant-only, gates-only
addition does not red D0 (r96's law).

## The builder's `## HOLES` — resolved

1. **STRICTNESS ACROSS SCHEMA EVOLUTION.** *Deferred, no defect, builder is right.* The guard refuses if the
   file is missing any object the CURRENT `migrate` creates; if `migrate` ever GAINS an object, a complete
   store written by an OLDER binary, met by a NEWER binary's recovery act, would be refused where the boot
   path (`Open`) would silently upgrade it. This is **fail-safe** (refuse rather than launder) and arguably
   correct by the stated predicate (`Open` WOULD create it). The builder explicitly declined to narrow to a
   "load-bearing subset" **because that is exactly the hand-list the finding forbids** — that reasoning is
   correct and load-bearing; narrowing would reintroduce the proxy the fix exists to kill. Not gateable today
   (it needs a two-`migrate`-version fixture that does not exist, and no store predates the current one at
   repair time). A property to hold in view, not a defect.

2. **FAIL-CLOSED on a reference-build failure.** *Deferred, no defect, direction correct.* If `migrate` on the
   in-memory reference fails (effectively never — the product's own DDL on a fresh db), the guard returns a
   non-sentinel error → non-zero exit, mints nothing. Refuse-over-proceed is the right direction (proceeding
   would let `Open` mint a schema whose completeness could not be checked) and is exactly the exit-nonzero /
   mint-nothing behaviour `G-PSC` grades. *Which* error to surface is a `docs/00` §5 prose question, outside
   this arm's remit (CONTRACT §6).

3. **REFERENCE MIGRATE PER INVOCATION** (the `:memory:` single-connection dependency). *Covered by the gate,
   no separate hole.* The dependency is verified, not assumed — and I confirm `G-PSC` observes its EFFECT: if
   `completeStoreObjectNames` ever returned an empty/partial set (e.g. `SetMaxOpenConns(1)` dropped, migrate
   and read-back landing on different `:memory:` connections), then `want ⊆ have` vacuously, the guard would
   wave the `record`-only subject through, `Open` would mint, and the **finding cell reds**. So a broken
   completeness helper does not slip past this gate. No extra mutant owed (a "drop `SetMaxOpenConns(1)`" mutant
   would be pool-non-deterministic and thus unreliable-red — the very trap §3 warns against for mutants).

4. **`sqlite_%` EXCLUSION.** *Deferred, no defect.* Internal objects are excluded symmetrically on both sides
   of the comparison, so the verdict on the finding's subject is unaffected (the `record`-only file is missing
   the real objects regardless of autoindex treatment). The stricter "also require internal autoindexes"
   variant is a choice, not a correctness gap.

## What the builder was right about

- **It asked the CLASS, not a table name** — `completeStoreObjectNames` runs the product's own `migrate` to
  get the exact complete object set, never a hand-list, so the check cannot drift from `migrate` and a "also
  check `record_anchor`" list (the same proxy one table on) was correctly avoided. This is precisely the
  finding's law and CONTRACT §4's required shape, implemented exactly.
- **Its rot discipline held** — it kept the `g-mst` and `g-prf-e` call-site branches verbatim, and the sweep
  confirms all 8 sibling mutants still apply. It also chose `ref := &Store{db: db}` (not `s := …`) to avoid
  colliding with `store.go`'s `g22f` anchor; verified sound.
- **Its triangulation is right** — full store repairs (no mint), `record`-only refuses, fully-tableless
  refuses — which correctly isolates the class check as the load-bearing change, and matches how the mutant
  reds only `G-PSC`.

## My own errors this pass

None to name — the mutant applied first try and red-after/green-before as claimed. (Recorded honestly: a
reviewer mutant that mutated nothing and reported success is exactly the historical failure §0 warns about; I
verified against CODE with two `grep` assertions, both directions, before trusting the runner.)

## Disqualification note (r99's law, now applied to me)

I have now **read** `storeFileMustAlreadyCarryTheRecordSchema` and its helpers at this acceptance. Per r97/r99,
that disqualifies me from **gating** any next-state hole *inside this same guard* (a hypothetical `24REC-P20`
one point further over). Such a finding must be gated gate-first by a reviewer who has not read this code.

## Queue / next (unchanged by this pass)

Top gate-first reviewer item remains **`24GROUND-P4`** (MEDIUM, REVIEWER lane) — the L3.3-7 precondition
chosen by the attacker (planted corpus id = `CiteLabel(victim)`), a wholly separate grounding area
(`attribute.go` / `citation.go` / `verbs.go`) I have **not** read, so I am eligible to gate it in a fresh
pass. Also owed gate-first and eligible-only-to-a-fresh-reader: the **zero-byte/truncated-store arm** (P17
builder HOLE 3). `OPEN-FINDINGS` `24REC-P19` row `Status` stays Dave's — I did not edit it.
