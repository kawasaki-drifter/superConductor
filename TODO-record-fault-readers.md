# TODO — `gates/record-fault-readers` (`24REC-P12`, gated at `r89`)

State lives here, not in a context window. Read this before touching anything.

## THE UNIT

Gated by the reviewer at `f3fff0b0`. Two arms, no `GATES.md` (this unit's definition of done is
`CONTRACT.md` §1 + the two arms):

| arm | what it is | at authoring | now |
|---|---|---|---|
| `G-RFR-a` | `go/ast` census over `cmd/scd`: every function that READS `recordFault` must be in `rfrReaders` | GREEN by design | GREEN |
| `G-RFR-b` | end to end through the SHIPPED binary: the reader's CONSTANTS must be true of every member of the published set | **RED on `24REC-P12`** | **GREEN** |

## GAP ANALYSIS (phase 1, done)

The property (`CONTRACT.md` §1): *every constant composed around a published record fault must be true of
every member of the published set — at every function that COMPOSES one, not only at the ones that PUBLISH
one.*

One reader, `recordBacked` (`cmd/scd/main.go`). Its opening constant was
*"the appliance's append-only record does not verify, so this surface is refused: "* — a claim that a
verification RAN and its answer was BAD. Printed verbatim for `24REC-P11`'s third state, a record the
appliance never managed to read. `H-b88-1` fixed exactly this claim at BOTH publishers at `cfe47287`; every
census that enforced it is keyed on the string `publishRecordFault`, and `recordBacked` does not call it.

**Blocked-by: nothing.** One edit, no new code, no new package.

## WHAT WAS DONE

1. `recordBacked`'s prefix constant now asserts only the appliance's own ACT — that the record *has not come
   back attested* and that the surface is therefore refused — and hands the discrimination to `*fault`, the
   detector's own sentence, which is the part that varies with the member. Same formulation the two
   publishers already use since `b89` (*"did not come back attested … says WHICH"*), so producer and reader
   finally say the same thing.
2. The REMEDY clause (*"Restore the record or re-provision the mission."*) is **UNTOUCHED ON PURPOSE** —
   `CONTRACT.md` §2, `H-b89-2`, `24REC-Q1` is the OPERATOR's. §4's vocabulary has no remedy word, so the
   finding-clause fix takes both arms green with the remedy where it was. See `## HOLES` 1: it is still
   false about the MECHANISM and that is a truth claim, not a cost claim.
3. The rule is stated at the STATE'S OWN DECLARATION (`recordFault`'s field doc) and at `recordBacked`, so
   the next reader-composer meets it where it reads the state rather than where this round happened to be.

**NOT done, and refused deliberately (`CONTRACT.md` §5):** no helper, no package-level `const`, no lifting
the composition out of `recordBacked` (§5.6 — and `G-RFR-a`'s one-hop closure would red it anyway: a getter
returning `string` is itself a direct reader and is not in `rfrReaders`, which is `gates/` and not mine).

## COMMANDS

```
go test -tags gate -timeout 20m -v -run 'TestGRFRa|TestGRFRb' ./gates/record-fault-readers/   # both PASS
go test -tags gate -p 1 ./gates/record-wiring/ ./gates/record-fault-truth/                    # ok, ok
go test -tags gate -p 1 ./gates/worthalook/ ./gates/verbs/ ./gates/L2.2/ ./gates/wire/        # ok x4
```

## HOLES

1. **The remedy clause is still false about the MECHANISM, and that is not `24REC-Q1`.** *"Restore the
   record or re-provision the mission"* names two acts; the act that actually clears `recordFault` is
   neither — `attestRecord` stores nil the next time `VerifyRecord` returns nil at a store-install seam
   (`main.go`), so a reboot on a re-readable store clears it with nothing restored and nothing
   re-provisioned. `24REC-Q1` asks what a fault should COST (the radius); *which act clears the state* is a
   fact about this binary. I did not touch it: `CONTRACT.md` §2 forbids the arms from grading it and a
   builder rewording an ungraded clause is a builder writing the exam's answer. **It wants its own row.**
2. **The census is a class in the reader axis and a SAMPLE in the surface axis** — `CONTRACT.md` §8.1 says
   so itself. `rfrReaders`' `surfaces` are hand-written and `recordBacked` wraps FIVE routes
   (`/v1/transparency`, `/v1/worthalook`, `/v1/ask`, `/v1/report`, `/v1/compute`); two are driven. Not mine
   to widen — `gates/` — and the three verbs go through the same closure, so the gap is small and named.
3. **`G-RFR-b` cannot see a fix that is a DELETION.** Emptying the prefix to `""` takes it green: the
   vocabulary is silent over the empty string and the bite-control is satisfied by the VARYING part. The
   arm grades what a constant may not SAY, never that it says anything. A reviewer mutant that deletes the
   prefix and expects RED will find GREEN. (`114`'s law — *"does not contain X" is satisfied by DELETING
   text* — on this axis.)
4. **The third state's own published paragraph is the only place the wire says *"could not be read"*.** My
   constant now names the disjunction, but if `attestationOutcome`'s paragraph is ever shortened, the
   operator's page loses the discrimination and no arm here notices: `G-RFR-b` grades only the part that
   does NOT vary.
5. `publishRecordFault`'s LOG headline (*"RECORD DOES NOT ATTEST"*) still carries the same false claim on
   the other channel. `REVIEW-r89` §5 / `CONTRACT.md` §8.4 — **the REVIEWER's**, four mutants freeze it.
   Not touched.
