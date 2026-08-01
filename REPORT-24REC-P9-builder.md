# REPORT — `24REC-P9` (HIGH) built. `gates/record-wiring` `G-REC-f` GREEN, 3/3 arms, no reboot

*Builder pass. Parent `99fdbfa5` (r46). This round: `d61785a9` (plan), `2cf103d3` (the fix).*

---

## 1. What was wrong, in the shape the gate asked it

Two detectors, and one of them was strictly weaker:

| check | `anchorAgreementTx` (the writer) | `VerifyRecord` (the boot verifier) |
|---|---|---|
| anchor absent / not authentic / count / tail / seq continuity | ✅ | ✅ |
| **chain break (`prev_hash` link)** | ❌ | ✅ |
| **row hash mismatch (contents edited)** | ❌ | ✅ |

Exactly the two classes that require the rows' `data` to be **read**. Everything the writer had was an
aggregate over columns an attacker never has to touch — so an in-place edit of a non-tail row left count, the
tail `row_hash` and `MAX(seq)` all identical, and the write path could not see a tamper its own verifier names
in one precise sentence.

## 2. What I built — and what I deliberately did NOT build

`24REC-P9` and `CONTRACT.md` §3.1 both say it outright: **the fix must not narrow to "also check row hashes on
append"** — that closes today's gap and leaves the RELATION ungated. So the fix is not a check that was added.
It is that **there is now ONE chain walk and both detectors call it**:

- **`walkChainFrom`** (`record_chain.go`) is the only place in the tree a row's chain link is checked or a
  row's hash recomputed. `VerifyRecord` calls it; the writer calls it. A class added to the walk is added to
  both detectors, in the same commit, without anyone having to remember the other one exists.
- **`recordVerdict`** — a distinct error TYPE meaning *a statement about the record*, as against *a failure to
  read the record*. That is the `ErrRecordUnattested` discrimination `24REC-P8` built, pushed down to where
  the two are actually produced. It matters more after this change than before it: the walk gives a cancelled
  client context many more places to land, and a message match would have put the safety property at the
  mercy of a word.
- **`chainAgreementTx`** runs AFTER `anchorAgreementTx`, and that order is deliberate — an inserted or deleted
  row is still refused by the anchor first, in the sentence it has always been refused in, so `G-REC-d`,
  `G-REC-e` and the four mutants that rewrite those literals keep meaning what they meant.
- **`cmd/scd` IS UNCHANGED.** `recordEnvelope` already publishes on the sentinel, so the new verdict reaches
  `recordFault`, `recordBacked` and the operator's log through wiring that already existed. **That is what
  gating a relation rather than a mechanism bought:** the consequence was already wired, and the defect was
  that one of the two detectors never raised it.

## 3. The cost fork — MEASURED before the design was chosen, and again after

`24REC-P9` says the cost argument is **not** falsified here, and `b45` rejected a per-append chain walk on
cost. I did not re-argue that; I measured it. (Scratch tests, run and deleted; ~2 KB envelopes, this box.)

**Before — why an unconditional walk per append is a real regression:**

```
N=100     1 append=244µs    VerifyRecord walk=474µs
N=1000    1 append=191µs    VerifyRecord walk=2.898ms
N=10000   1 append=687µs    VerifyRecord walk=28.914ms
N=50000   1 append=2.776ms  VerifyRecord walk=143.72ms
```

Linear at ~2.9 µs/row, and the record has no retention policy: `O(n)` per served answer, growing without
bound, `O(n²)` over the appliance's life (≈1 CPU-hour of hashing by row 50 000). **b45 was right, and this is
the number that makes that a fact rather than a repeated opinion.**

**The bound: a VERIFIED PREFIX, invalidated by evidence and never by a timer.** The record is append-only
through the product, so if the writer walked rows 1..k and *nothing but this process has written the file
since*, rows 1..k cannot have changed. `PRAGMA data_version` is that signal — and because it is documented as
**a local property of each connection**, the write path is now serialised onto one pinned connection, which is
the only thing that makes two readings comparable at all.

**After — the amortisation is not a hope:**

```
N        seed (50k rows)    steady append    1st append after open    full walk
100      20ms (was 19ms)    274µs            725µs                    512µs
1000     123ms (was 114ms)  226µs            3.474ms                  3.248ms
10000    3.24s (was 3.16s)  1.01ms           29.915ms                 30.041ms
50000    60.37s (was 60.04s) 2.767ms         146.092ms                148.643ms
```

Seeding 50 000 rows: **60.04s → 60.37s, +0.5%.** Steady-state append unchanged. The full walk is paid **once
per boot**, and again whenever a foreign connection has written the file — which is the tamper case, and is
the only case where paying it is the point.

### 3.1 Every failure of the signal falls the safe way — and I proved the guard is load-bearing

Pragma unreadable → walk. Value moved → walk. Prefix absent (fresh store, reopen, or an append that failed for
any reason at all — the prefix is invalidated at the TOP of every append and re-established only by a commit
that succeeded) → walk. The one direction that would be unsafe is *"unchanged" while a foreign connection
committed*, and it was measured in all the directions the design rests on, on `modernc.org/sqlite`, including
the exact `DROP TRIGGER` + in-place `UPDATE` route and the exact read position the product uses (first
statement of a fresh transaction):

```
v0 (pinned conn, after two product appends on the POOL)   = 2
v1 (after a POOL append)                                  = 3  changed  <- why pinning is required
v2 (after a write ON the pinned conn)                     = 3  unchanged
v3 (after ANOTHER connection's DROP TRIGGER + UPDATE)     = 4  changed  <- the attack
v5 (after a SECOND foreign write)                         = 5  changed  <- not a one-shot
v6 (first statement of a fresh tx, after a foreign write) = 6  changed  <- the product's shape
```

**And then I deleted the guard and measured what happened**, because a check I have only reasoned about is a
check I have not tested:

```
$ perl -0777 -i -pe 's/if dataVersionRead && prefix.valid && prefix.dataVersion == dataVersion {/if prefix.valid {/' …
--- FAIL: TestP9_WriterRefusesAnInPlaceEditOfANonTailRow/…
    24REC-P9 IS BACK: an ordinary Append SUCCEEDED over a record the product's own VerifyRecord refuses …
--- FAIL: TestP9_TheTwoDetectorsAgree/a_non-tail_row's_contents_edited_in_place
    24REC-P9: the BOOT VERIFIER refuses this record and the WRITE PATH does not publish it …
    degenerate matrix: 4 refused / 1 accepted
```

The amortisation is not decorative: remove its guard and the finding returns, by name. Restored and re-green
before committing.

## 4. Gates — state and the exact commands

```
$ go test -tags gate ./gates/record-wiring/ -count=1 -p 1 -run TestGRECf -v
--- PASS: TestGRECf_TheWriterPublishesEveryTamperTheVerifierNames (3.03s)
    the intervening /v1/ask streamed an `error` naming the record — the write path met the edit and refused
      … REFUSING to extend an unattested record: row 1 hash mismatch — its contents were edited …
    /v1/transparency returned 503 — the surface refused over the edited record without waiting for a reboot
    /v1/worthalook   returned 503 — the surface refused over the edited record without waiting for a reboot
    ARM 3: both surfaces 503 after the restart — arm 2 is asking about a PROPER SUBSET

$ go test -tags gate ./gates/record-wiring/  -count=1 -p 1     ok   18.911s   (all six gates)
$ go test -tags gate ./gates/L2.2/           -count=1 -p 1     ok    0.475s
$ go test -tags gate ./gates/provision-reopen/ -count=1 -p 1   ok    7.375s
$ go test ./... -count=1 -p 1                                  ok   (whole product suite)

$ just gates      54 ok / 1 FAIL / 0 SKIPs      (was 53 ok / 2 FAIL at 99fdbfa5)
$ just tripwire   deterministic subset GREEN, exit 0
```

**The single FAIL is `gates/antipattern` — `A03`, still exactly 14, unmoved** (the committed-RED
governance-precedes-consumer ledger). `gates/record-wiring` crossed from FAIL to ok, which is this round's
deliberate act and the whole of the 53→54 move.

Both surfaces refuse **on the running box, with no reboot**, and the operator's log carries the verdict — the
same published state `G-REC-e` requires for the other class, which is what the row asked for: *if the product
can name a tamper at boot, meeting that same record on a production write must reach the same published state,
without a reboot.*

## 5. My own tests, which decide nothing

`services/knowledge/record_subset_test.go` (committed, and it is the inner loop, not the verdict). Every case
tampers the way the attacker tampers — second connection, `DROP TRIGGER`, in-place `UPDATE`, while the
product's own `*Store` is open and has already appended, so the writer meets it believing it has already
walked this record — and **every case asserts count, tail `row_hash` and `MAX(seq)` are unchanged**, because a
tamper that moved one of them would be the class that was already caught.

- both new classes refuse, carrying the sentinel, naming the tamper, writing nothing;
- the control still appends (a writer that refuses everything passes the tests above);
- **the safety half**: hang-up, expired deadline and closed-store all fail WITHOUT the sentinel;
- **the property itself**: across 8 tampers, `VerifyRecord` refuses exactly when `Append` carries the
  sentinel — 7 refused / 1 clean, non-degeneracy asserted. A ninth class added to one detector and not the
  other reds this without anyone having to think of the class again.

## 6. One regression I caused and found

`TestOnlyATamperVerdictCarriesTheSentinel` (b47's) went INCONCLUSIVE: a pinned connection is never handed out
again, so `database/sql` stops checking the caller's context, and a client that hung up before the transaction
opened got the driver's `interrupted (9)` instead of `context.Canceled` — `errors.Is(err, context.Canceled)`
stopped holding for the one failure the writer most needs to be honest about. Fixed by checking the context in
`pinWriteConn` even when the connection is already pinned. **It was caught by an existing test's INCONCLUSIVE
branch refusing to pass, which is the second round running that a refusal-to-pass has caught something a green
would have hidden.**

---

## HOLES

- **`H-b48-1` — the STRUCTURAL half of the two detectors is still two copies of one adjudication in two
  different sets of words, and only the CHAIN half is now shared code.** So the relation is closed for the two
  classes that were in the gap, but *maintained by construction* only for the chain. **A ninth check added to
  `VerifyRecord`'s structural half alone re-opens exactly this finding.** I did not unify it, and the reason
  is not aesthetic: `g-l22i-verify-no-keyed-check` counts one of those literals and `g-l22j-a-refusal-carries-
  only-its-sentence` rewrites another — both **re-authored by the reviewer last round** — and the INSERT
  class's operator sentence is named in `G-REC-d`, `G-REC-e` and two `CONTRACT.md` change-log rows. Unifying
  it is a text move through three mutants and a frozen contract. **Reviewer's call, not mine.**
- **`H-b48-2` — `CONTRACT.md` §3.1's *"G-REC-f cannot see `/v1/worthalook` at all for this class"* is now
  describing the pre-fix world, and `H-r46-2` with it.** It was measured true (worthalook answered 200 without
  the marker while `/v1/transparency` served it). **After the fix, worthalook answered 503 in the same run**,
  because `recordBacked` wraps both surfaces — so the arm now reads both. The narrowing is not wrong about the
  RED direction; it is stale about the green one. Flagging it because *a gate's non-assertion rests on a
  justification and nothing re-examines it after a fix changes its premise* is the r45 law, and this is one.
- **`H-b48-3` — I widened the set of events that reach the fault state, and did not widen the state.** The
  blast radius mechanism is untouched (`recordBacked`, `24REC-Q1`'s open operator question), but one more
  tamper class now reaches it, so on a real box more tampers now refuse both audit surfaces and all three
  verbs for the rest of the boot. That is the correct direction and it is still a thing an operator will feel.
  It also interacts with `H-b47-3` (nothing UN-publishes a fault) and `24REC-P7`: there are now four setters.
- **`H-b48-4` — `PRAGMA data_version` is a `modernc.org/sqlite` behaviour the fix now depends on, and nothing
  in `gates/` names it.** `G-REC-f` executes it end-to-end (its tamper comes from a second connection while
  the box serves), so the dependency is *observed* — but it is observed incidentally, and a reader of
  `gates/` cannot tell that this is what that arm is holding up.
- **`H-b48-5` — appends are now serialised by a mutex.** SQLite has a single writer, so nothing that was
  concurrent stopped being concurrent; but the prover's pass-78 measurement (*0 tagged verdicts at n=2/4/16
  concurrent appends*) now describes **queueing** rather than concurrency, and should be re-read that way.
- **`H-b48-6` — the detection latency for this class is still "the next append".** An idle appliance serves an
  edited answer until a verb runs or it reboots. That is `H-b47-2` / `24REC-Q1` (operator), unchanged by this
  fix: what changed is what happens when the write DOES come, which is what the row asked for.
- **`H-b48-7` — `carryRecord` writes rows into a NEW store with raw INSERTs, bypassing the watermark.** Safe
  today only because a fresh `*Store` starts with no prefix and full-walks its first append. Nothing states
  that invariant where `carryRecord` lives, and a future optimisation that primed a new store's prefix from
  its source would be a silent re-opening of this finding.

## For the mutant pass — what I think certifies `G-REC-f`, and the one that worries me

`G-REC-f` is now green, so r38's rule makes its mutant writable. The obvious one (delete the
`chainAgreementTx` call) will red it. **The one that matters is the other one:** a mutant that trusts the
verified prefix unconditionally — `if prefix.valid {` in place of the `data_version` comparison. It is a
one-line change, it looks like a harmless optimisation, it leaves every other gate in the tree green, and it
re-installs `24REC-P9` exactly. I measured it red against my own tests (§3.1); **whether it reds `G-REC-f` is
the question that decides whether the amortisation is gated or merely correct today.** If it does not, the
gate certifies the check and not the bound, and I would rather that were found by the reviewer's runner than
by an operator.

**Nothing in `GATES.md` / `CONTRACT.md` do I believe is wrong**, beyond `H-b48-2`'s stale non-assertion. The
instruction not to narrow the fix to a class was the single most useful sentence in the row: the first design
I would have written is *"also check row hashes on append"*, and it would have left the relation exactly as
ungated as it was.

## Next

`24OPLOG-P1` (MED) is the next builder row and **it has no gate** — its gate half is `H-b44-5`/`H-b46-2`,
reviewer-lane, overdue four rounds. I am not starting an ungated unit. Stopping here for the mutant pass.
