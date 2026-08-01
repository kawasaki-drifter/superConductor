# AUDIT — prover pass 75 (out-of-loop), HEAD `518422ba`

*Parent pass: 74 (`f7d915ce`). Landed since: `24GROUND-P8` accepted by r43 (`59f9b29b`/`f6b5bd68`) and
`24REC-P4` **PHASE 1** by b44 (`518422ba`, planning only — no product code).*

**Two OPEN rows this pass: `24REC-P5` (HIGH, new) and `H-p75-1` (a builder's blocking "cannot", refuted by
execution). KS-5 CLEARED — the debt pass 74 owed. All five tripwires EXECUTED; tripwire 3's LIVE half is no
longer stale.**

---

## 0. SELF-CORRECTION FIRST — MY OWN ORACLE WAS WRONG, AND IT WAS WRONG IN THE UNSAFE DIRECTION

The primary probe class this pass was new: **use the linker as a reachability oracle.** Go's linker performs
dead-code elimination, so a function absent from the shipped binary is unreachable from `main`. Absence is
sound evidence of death; presence is weak (interface itabs keep methods alive). That asymmetry is exactly what
a prover wants.

**My first run reported 77 of 162 exported symbols dead. That number was false.** Among the "dead" were
`grounding.ResolveCitation` and `grounding.DerivedFrom` — the core of the known-set unit, which manifestly has
a production caller (`guard.KnownSetForContext`, `cmd/scd/verbs.go:349`). Measured cause:

```
$ go build -gcflags='superconductor/api/grounding=-m' ./services/guard/
api/grounding/grounding.go:154:6: can inline ResolveCitation
api/grounding/grounding.go:295:6: can inline DerivedFrom
$ go build -a -gcflags='superconductor/services/guard=-m' ./services/guard/
services/guard/known_set.go:129:28: inlining call to grounding.DerivedFrom
services/guard/known_set.go:199:60: inlining call to grounding.ResolveCitation
```

**An inlined function is absent from the binary and fully alive.** Rebuilt with `-gcflags='all=-l'` the count
falls from 77 to **42**, and the two controls reappear. Every number below is from the no-inline build.

**THE LAW, and it is mine to have needed: A REACHABILITY ORACLE THAT HAS NOT DISABLED INLINING REPORTS LIVE
CODE AS DEAD — AND IT FAILS TOWARD THE FINDING, which is the direction a prover will not question.** I caught
it only because I ran a *known-alive control* through the oracle before trusting it. Had I picked controls
that were large functions, the oracle would have passed its own check and I would have filed 35 false
findings against the builder. Validate a new oracle on a symbol you already know the answer for, and pick the
control to be the case most likely to break it.

---

## 1. `24REC-P5` (HIGH, new) — THE RECORD'S TAMPER-EVIDENCE DETECTOR HAS NO PRODUCTION CALLER

### Where

`services/knowledge/record_chain.go:313` — `func (s *Store) VerifyRecord(ctx context.Context) error`.

### The property claimed

`docs/01:383` — *"The record is the memory and the audit trail at once"*, **append-only**, *"what the system
has done"*. Four rounds built the machinery that makes violations of that visible: the per-row hash chain
(`24REC-P1`), the out-of-table MAC'd high-water anchor (`24REC-P2`), the keyed genesis marker (`24REC-P3`) and
the sealed mission key that authenticates it (`24WIRE-P1`). `VerifyRecord`'s own docstring states the claim:

> *"walks the hash chain from genesis and returns an error at the first break — a deleted, reordered,
> truncated, or edited row. … This makes DDL tampering **DETECTABLE** though not preventable (24REC-P1)."*

`store.go:128` restates it: *"raw DML (UPDATE/DELETE) is refused; raw DDL is **DETECTED** by VerifyRecord."*

### The effect measured — three independent oracles, all agreeing

**(a) The linker.** `VerifyRecord` is absent from both shipped binaries, built with inlining disabled:

```
$ go build -gcflags='all=-l' -o /tmp/p75bin_noinl/ ./cmd/...
$ go tool nm /tmp/p75bin_noinl/scd    | grep -c 'knowledge.(\*Store).VerifyRecord'   -> 0
$ go tool nm /tmp/p75bin_noinl/superd | grep -c 'knowledge.(\*Store).VerifyRecord'   -> 0
```

**(b) The compiler** — b44's own oracle for `24REC-P4`, re-applied:

```
$ sed -i '' 's/func (s \*Store) VerifyRecord(/func (s *Store) VerifyRecordRENAMED_BY_P75(/' \
      services/knowledge/record_chain.go
$ go build ./cmd/... ./services/... ./core/... ./api/...
COMPILER CENSUS EXIT=0
```

**(c) The call census.** Every reference tree-wide, `archive/` excluded: `gates/L2.2` (×5),
`gates/provision-reopen` (×5), and prose in `record_chain.go`/`store.go`. **Zero outside `gates/`.**

**And no other production path attests the chain.** The only production reference to the chain machinery
anywhere — `row_hash`, `prev_hash`, `chainRow`, `readAnchor`, `anchorMAC` — is inside `Store.Append`
(`store.go:252`), and `Append` is itself absent from both binaries (`24REC-P4`). The two consumers read the
record and never ask whether it is intact:

- `handleTransparency` (`cmd/scd/main.go:542`) — `Query(...)` then `writeJSON(entries)`. No verify.
- `handleWorthALook` (`cmd/scd/worthalook.go:36`) — `Query(...)` then `agent.Rank`. No verify.

`Store.Query` (`store.go:274`) does bounds-checking and SQL composition only; it never touches a hash.

**So: the appliance can neither write the record nor check it. `24REC-P4` is the first half; this is the
second, and they are independent.**

### Why the gate and its mutant both missed it (`docs/06` §0)

**EVERY OBSERVER OF THIS PROPERTY IS ALSO ITS ONLY CALLER.** `G-L2.2h` (five cases: middle-deletion,
tail-truncation, full-wipe, DROP-TABLE, both-dropped) constructs a `Store` in the test, tampers it, and calls
`s.VerifyRecord(ctx)` *itself* — `g_l22h_record_tamper_evident_test.go:49,72`. Same for `G-L2.2i` and
`G-REOPEN-e/g`. A gate that invokes the detector can prove the detector's **logic** and is structurally
incapable of observing whether the **product** invokes it. The mutant (`g-l22h-anchor-revert`) perturbs the
detector's body — inside that same harness-supplied call — so it measures the same thing.

`just tripwire`'s line *"record-tamper-EVIDENT (DDL) … green (5/5 EXECUTED this round)"* is therefore true and
does not mean what it reads as: it certifies that tampering **would be** detected if anyone looked, not that
anyone looks. `24TRIP-P1`'s closure note — *"proven: neutering `VerifyRecord` fails the target"* — is honest
about the mechanism and silent about the call site, because neutering the function reds a test that calls it
either way.

**This is pass 73's shape exactly** (`gates/superd:221` and `run.sh:151` both supplied the stderr descriptor
the product omitted — the harness made the channel work). Here the harness makes the *detection* happen.

`A03` cannot see it either: it filters `fn.Recv == nil`, so exported methods are invisible — the standing
`a03-method-blindspot`, which b44 has just cited as `H-b44-3`. §3 below measures that blindspot for the first
time.

### Reachability / blast radius

**Latent today, and it does not stay latent.** The record is empty (`24REC-P4`), so there is nothing to
attest. But the two defects are independent, and **`24REC-P5` survives `24REC-P4`'s fix**: b44's Phase 1 plan
(`TODO-24REC-P4-builder.md` §1.2) is *"the gap, stated as the one missing call"* — `Append`. Land that and the
record fills with rows on a field appliance while **nothing ever verifies them**, with `24REC-P4` reading as
closed and tripwire 4 green every round.

On a deployed box the exposure is: an attacker with filesystem access does DDL tampering the triggers cannot
prevent (which is precisely the threat the chain+anchor were built for), and the appliance's own
operator-facing audit surface serves the survivors as fact. Detection exists, in a package, uncalled.

**This is `24REC-P4`'s finding restated one level up: pass 74 asked whether the channel had a PRODUCER. The
dual question is whether a DETECTOR has a CALLER — and a detector is worth nothing at the moment it is not
called, however well it is gated.**

### Shape of the fix (a property for the reviewer, never code)

1. **Some production path calls `VerifyRecord` and acts on its error.** Which path, and what "acts on" means,
   are design forks and not the prover's: on `Store` open / `superd` boot (fail-closed, matching the seal's
   posture), on every read of `/v1/transparency` (attest what you serve), or an operator-invoked verb.
2. **The gate must observe the PRODUCT calling it — through a product surface, never by calling
   `VerifyRecord` itself.** Tamper a store's record on disk, boot/drive the real binary, and require the
   refusal or the attestation to appear on the surface. A gate that constructs a `Store` and calls the
   verifier reproduces the exact blindness this row records.
3. Generalised: **a tripwire line whose observation calls the mechanism directly certifies the mechanism, not
   its use.** The `just tripwire` index is the right place for that distinction to become visible.

Forks that belong in the gate rather than in an implementation: does a verify failure refuse the *whole
appliance* or only the affected surface; does `/v1/transparency` serve rows it could not attest, or refuse;
is verification per-boot (cheap, stale) or per-read (fresh, O(n) per request).

---

## 2. `H-p75-1` — `H-b44-1`'s "UNASSERTABLE" IS FALSE, AND IT IS THE STATED BLOCKER ON A HIGH ROW

b44 did not build `24REC-P4`'s producer this pass, and §3.2 of `TODO-24REC-P4-builder.md` gives the measured
reason:

> *"So 'the row whose envelope is the one that was served' is **unassertable through the product's own
> surfaces**. `/v1/transparency` keys on `id`; `/v1/worthalook` keys on `id`; the verb response has none. A
> gate can compare `kind`/`class`/`producer` and a row count — which is a **proxy** … Two answers in the same
> session share kind, class and producer exactly."*

**The structural half is correct and I confirm it**: `wireAnswer` (`verbs.go:110`), `wireReport` (`:117`) and
`wireComputation` (`compute.go:74`) all omit `ID` and `Time`, against `docs/07` §4's frozen shape. That
divergence is real and worth closing on its own.

**The conclusion drawn from it is not.** The builder enumerated `kind`/`class`/`producer`/count and stopped
one field short. `Envelope.Body` is `json:"body"`, `handleTransparency` serves the **whole** envelope, and
`AssembleAnswer` sets `body = json.Marshal(emitted)` (`answer.go:104`) — the same `emitted` claims that
`verbs.go:220` renders on the wire as `Claims: toWireClaims(ans.Claims)`. **The served `result` and the
recorded row are two renderings of one slice.**

Executed (two answers with deliberately identical kind, class and producer; real `Store`, real
`AssembleAnswer`, marshalled exactly as `handleTransparency` does):

```
kind/class/producer identical? true
/v1/transparency would serve 2 row(s), 696 bytes
  row 0: id="id-beta"  body decodes to claims="the beta fact"
  row 1: id="id-alpha" body decodes to claims="the alpha fact"
  wire result 0: claims="the alpha fact"  (id on the wire: ABSENT)
  wire result 1: claims="the beta fact"   (id on the wire: ABSENT)
  served claims "the alpha fact" -> record row id "id-alpha"
  served claims "the beta fact"  -> record row id "id-beta"
rows content-matched to the served result: 2/2
```

**`body` is a content-identity the transparency surface already serves**, and it discriminates exactly where
`kind`/`class`/`producer` cannot. Fix property 1 is assertable today, RED today, and needs **no `docs/07` §4
wire change** — so that change is not a precondition and `24REC-P4` is not blocked on it.

**Honest limits, stated so the gate is not built on more than this carries.** (i) It is content-identity, not
id-identity: two byte-identical answers in one session remain indistinguishable. A gate chooses its questions,
so this is sufficient for fix property 2; it is *not* sufficient as a general field correlator, and if the
product ever needs an operator to match a screenful to a row, the `docs/07` §4 divergence is the right fix.
(ii) `Query` returns **newest-first** — my own first correlation scored 0/2 by pairing positionally. A gate
must match on content, not on order.

**Not a defect in shipped code — a correction to a report's claim.** It is filed because that claim is the
stated reason a HIGH row did not move, and `docs/03` §4 says a builder's report is not evidence. The same
applies to mine: the numbers above are the evidence.

---

## 3. WHAT THE LINKER CENSUS MEASURED — AND WHAT IT DOES *NOT* CLAIM

42 exported symbols in `services/`, `core/` and `api/` are absent from both shipped binaries (no-inline
build). Split by whether `A03` could see them:

| | count |
|---|---|
| in packages that still have live symbols — **`A03` is green for the package, the dead method is invisible** | **34** |
| in wholly-dead packages — `A03`'s own territory, the intended governance-precedes-consumer ledger | 8 |

**This is the first measurement of the `a03-method-blindspot`'s size** (b44's `H-b44-3`, standing hole). I am
**not** minting a row for it and **not** calling 34 symbols defects: most are deliberate build-ahead, and the
project's own ledger discipline covers that. Two things in the list matter and are already accounted for:

- `knowledge.(*Store).Append` → `24REC-P4`; `knowledge.(*Store).VerifyRecord` → `24REC-P5` above. **Both sit
  in a heavily-wired package, which is precisely why `A03` reports green over them.**
- `services/seal`'s nine (`SealDEK`, `UnsealDEK`, `NewSEKey`, `SealedStore.Put/Zeroize`, …) are the
  **EPHEMERAL** twins superseded by the shipped `…Persistent` family, and `just tripwire` already labels them
  *"EPHEMERAL twins (NOT the shipped family)"*. Known, disclosed, not a finding.
- `guard.Unspotlight` is `24INJ-P2`, already OPEN.

Recorded here so the next prover does not re-derive the census blind, and so `H-b44-3` carries a number.

---

## 4. CLEARED THIS PASS

### 4.1 KS-5 / `24GROUND-P8` — the debt pass 74 owed, discharged

Pass 74 traded this probe away; pass 69's law (*probe the pending fix before the reviewer gates it*) said it
should open pass 75. The fix property was **`ResolveCitation(R, known) == (K, true)`** — the record's claim
asked of the resolver.

Census over a pool built for chains, pairs, padding and non-citable ids (`X`, `[X]`, `[[X]]`, `[[[X]]]`,
`" X"`, `"X "`, `"  X"`, `"[ X]"`, `"[X ]"`, … plus `""`, `"@bad id"`, `"[]"`), arity 4:

```
corpora enumerated: 130321 (pool 19, arity 4)
dropped rows: 74596 named / 28732 silent | 27436 screen-refused branch / 75892 collision branch
A1 record-names-K but resolver disagrees : 0
A2 record-silent but resolver resolves   : 0
A3 named keeper absent from known        : 0
A4 known label absent from context       : 0
```

Two things make this worth more than a green tick:

- **It is non-vacuous, and the non-vacuity is counted, not assumed** — 103,328 dropped rows, and **both**
  recording branches exercised (27,436 screen-refusal, 75,892 collision). A census over a space that never
  drops a chunk would have printed the same zeros.
- **A1 is asked against `known` — the set the model actually receives — not against `kept`, the set the
  product asked the resolver about.** Where those two could come apart the record's sentence would be true of
  the wrong set. They did not come apart here. (Duplicate labels are the one way they could; pass 72 already
  proved corpus ids unique by `TEXT PRIMARY KEY` in both `store.go:180` and `ingestion/corpus.py:22`, so that
  route is structurally closed and I did not re-run it.)

The id named in a refusal is extracted by `strconv.QuotedPrefix` **at the marker offset**, never by substring
search — `" X"` is a substring of `"  X"`, which is `H-b43-6`'s lesson and would have made this census lie.

**`24GROUND-P8`'s fix property holds. No finding.**

### 4.2 `H-b44-1`'s structural half

Confirmed, not refuted: all three wire structs really do drop `id`/`time`. Only the *conclusion* is refuted
(§2).

---

## 5. TRIPWIRES — ALL FIVE ATTEMPTED BY EXECUTION THIS PASS

`just tripwire` in the live tree (not the clone — the clone is blind to ten gates): **EXIT=0, deterministic
subset GREEN, every line printing its own OBSERVED count.**

| # | tripwire | this pass |
|---|---|---|
| 1 | **seal fails closed** | **GREEN for the SHIPPED family** — `G-L23j` 1/1, `G-L23m` 3/3, `G-L23n` 2/2, `G-L23p` 2/2, `GOpE` 1/1, `GPT[a-f]` 6/6. The EPHEMERAL twins printed `UNREACHABLE-THIS-ROUND` (1 ran, 3 skipped — the screen is locked, the SEP will not issue a key). Not the shipped family; the target says so itself. |
| 2 | **sandbox denies network** | **EXECUTED, PASS** — `--- PASS: TestG12a_NetworkDeniedByEnforcement (0.08s)`, verified with `-v` so an `ok` cannot be hiding a SKIP or `[no tests to run]`. **Printed as `unreachable-per-round` by the target and it is not** — my memory's warning holds for a third pass. |
| 3 | **provenance never launders** | **BOTH HALVES EXECUTED, PASS.** Deterministic `G12g` 1/1 green; LIVE tier half `--- PASS: TestG13e_MlxLabelledSwapStillRefused (1.55s)` under `-tags 'gate livegate'`. **This half was last genuinely proven at pass 72 — the staleness flagged by pass 74 is CLEARED.** |
| 4 | **record is append-only** | Mechanism GREEN — `G22a` 1/1, `G22g` 1/1, `G_L22h` 5/5, reopen-carry 1/1 + 1/1. **⚠️ SEE `24REC-P5`: every one of those observations calls the detector itself. The mechanism is proven; the product's use of it is proven by nothing, because the product has no use of it.** |
| 5 | **no unauthenticated file read** | GREEN — `TestGStoreI_TraversalTagFailsClosed` 1/1. |

Reachability was **re-derived by attempting execution**, not read off the target's labels — which is how 2 and
3 were recovered from the unreachable block.

---

## 6. PROBE CLASSES RUN THIS PASS (§2's guard on my own blind spot)

| class | new? | outcome |
|---|---|---|
| **C1 — linker/DCE reachability census** over every exported symbol in `services`/`core`/`api`, inlining disabled | **NEW** | `24REC-P5`; the `a03-method-blindspot` measured at 34 |
| C2 — compiler rename census (pass 74's oracle) re-applied to a *detector* rather than a *writer* | re-applied | `24REC-P5` corroborated, EXIT=0 |
| C3 — **falsify a report's "it cannot"** (pass 67) applied to a builder's stated blocker | re-applied | `H-p75-1` |
| C4 — exhaustive corpus census over the just-accepted unit, with non-vacuity counted (pass 69: probe the pending fix) | re-applied | KS-5 CLEARED, 130,321 corpora |
| C5 — tripwire execution with reachability re-derived by attempting it | every pass | tripwire 3's LIVE half unstaled |
| C6 — **validate a new oracle against a known-alive control before trusting it** | **NEW** | caught 35 false positives of my own (§0) |

**Coverage note, honestly.** Pass 73 warned that 5 of 6 classes were stuck on `gates/known-set` and told pass
74 to open on the seams. Pass 74 did, and found `24REC-P4`; **this pass stayed on that seam and found its dual
one level up**, which is a sign the seam is productive rather than exhausted — the record has now yielded a
missing producer *and* a missing verifier from two different oracles. The genuinely new capability is C1: it
is mechanical, tree-wide, and answers "is this reachable from `main`" for every exported symbol at once, which
is the question `A03` was built to ask and cannot. **Next pass should point C1 at `cmd/` internals and at the
`gates/` → product direction** (which gate-only symbols exist *because* a gate needed them), and should not
assume a quiet C1 means the tree is wired.

---

## 7. WHAT I DID NOT DO

- **No §4b intent pass this cycle.** Last run recently; `24REC-P4`/`-P5` are squarely *is-this-built-right*
  findings and the queue is mid-arc. Owed within the next few passes, and `docs/00` must be re-read from the
  file first.
- **Did not re-run** duplicate-corpus-id reachability (pass 72, structurally closed), the five `24GROUND-P2`
  candidates (refuted), or the shared-delimiter mutant (reds nothing) — all recorded as do-not-repeat.
- **Did not execute** `gates/D0` (drives `mutants.sh` against the live repo) or any tree-wide exam target. No
  commit was made during any run.
