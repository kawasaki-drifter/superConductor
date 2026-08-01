# REPORT — `24REC-P8` (HIGH): the writer's own tamper verdict is published

*Builder pass. Parent `dcd491df`. Head after this pass: `112712a1` (+ this report).
Gated by `gates/record-wiring` `G-REC-e`, authored RED at `7d5b4737` with arm 1 green.*

---

## 0. HEADLINE

| | |
|---|---|
| `G-REC-e` | **GREEN, all three arms** (`ok 20.247s`), in the same run as `G-REC-a`/`b`/`c`/`d`. |
| `just gates` | **54 ok / 1 FAIL / 0 SKIPs.** The one FAIL is `gates/antipattern` — `A03`, the intended committed ledger, **exactly 14, unmoved**. `gates/D0 ok 298.124s`. |
| what moved | `gates/record-wiring` alone: it was the second FAIL at the parent and is now `ok 16.003s`. |
| `just tripwire` | GREEN, deterministic subset, every line printing its own observed count. |

---

## 1. WHAT I BUILT

Two files, and the second one is four lines of behaviour.

### `services/knowledge/record_chain.go` — `ErrRecordUnattested`

All six refusals in `anchorAgreementTx` now wrap one exported sentinel. **The sentinel's text IS the prefix
every one of those messages already carried**, so `fmt.Errorf("%w: …", ErrRecordUnattested, …)` reproduces
each message byte for byte — the operator's sentence did not change, and neither did anything the gates read
off the wire. (Measured: the `error` event `G-REC-d` and `G-REC-e` print is character-identical to the one in
`REVIEW-24REC-P4-24REC-P5-accept.md` §3 apart from the run's envelope id.)

The plumbing errors in the same function — extent read, tail read, anchor read — deliberately do **not**
carry it. That is not tidiness, it is the whole safety property; see §2.

### `cmd/scd/main.go` — `publishRecordFault`, and `recordEnvelope` calling it

`publishRecordFault` is now **the one place a tamper verdict becomes the appliance's published state**. Both
detectors route through it: `attestRecord` (the boot/store-install verifier, which walks the whole chain) and
`recordEnvelope` (the writer, which meets the tamper structurally on the next append). They can no longer
drift on what a tamper costs, and neither can quietly become a verdict that reaches nobody — which is the
defect, exactly.

`recordEnvelope` publishes **only** when `errors.Is(err, knowledge.ErrRecordUnattested)`, then returns the
error unchanged. The client that asked still gets its precise sentence; it is simply no longer the only party
that does.

**The blast radius is NOT widened, and that was a deliberate refusal.** `24REC-Q1` asks the operator what a
record fault's radius should be. Answering it here would be the builder closing an operator question, so the
fix reuses `recordFault`/`recordBacked` exactly as shipped: the two record-serving surfaces and the three
verbs refuse, `/v1/status` stays alive (measured 200 with the fault published — diagnosis needs a box that
still answers). What is fixed is that one of the two detectors was not reaching the radius already shipped.

---

## 2. THE ONLY HARD PART, AND WHY IT IS A SENTINEL

`recordEnvelope` runs on **the client's own context** (`record(r.Context(), …)`). So the cheapest thing that
turns `G-REC-e` arms 2 and 3 green — *publish whenever the write path errors* — also publishes on
`context.Canceled`, and a closed browser tab then refuses both audit surfaces and all three verbs for the
rest of the boot. That is `24REC-P7`'s live defect installed at a second site, on a box with no terminal.
`G-REC-e` arm 1 exists to red exactly that, and the reviewer said so in advance.

Discriminating on the prose would put that safety property at the mercy of a word `record_chain.go` is free
to reword. The sentinel makes it something the compiler carries. This is `H-b46-1`'s form, which
`CONTRACT.md` §3.1 records as the stronger one.

### Measured both ways, because arm 1 can only ever RED

`CONTRACT.md` §3.1 says it plainly: arm 1 *"does NOT establish that a hang-up reaches the writer at all"* —
a fix that never sees a cancelled context on that path leaves it green without having been tested. So the
positive proof that a cancellation **does** reach `Append` and is **not** tagged had to be made by hand.
`services/knowledge/record_unattested_sentinel_test.go` (mine; it decides nothing):

| direction | case | result |
|---|---|---|
| tagged | competently-chained forged row (anchor count disagrees) | ✅ |
| tagged | anchor removed from under rows that exist | ✅ |
| tagged | keyed store whose record + anchor were wiped (the wipe that reads cold) | ✅ |
| tagged | tail row replaced (count restored — only the tail comparison catches it) | ✅ |
| **not** tagged | client hangs up **before** the transaction opens (`append tx: context canceled`) | ✅ |
| **not** tagged | client hangs up **inside** `anchorAgreementTx` (`record extent: context canceled`) | ✅ |
| **not** tagged | an envelope the store refuses (`refusing invalid envelope: empty ID`) | ✅ |
| control | the untampered append still succeeds and the record still attests | ✅ |

The second negative case is the one that matters: the cancellation lands on the reads that sit *beside* the
refusals, which is the closest a plumbing error ever gets to being mistaken for a verdict.

Two of the four tamper branches are reachable only through `DROP TRIGGER` + `DELETE` — the store's own schema
comment discloses that DDL is detected and not prevented — so the test takes that route. A test that declined
to would simply not have exercised those branches.

---

## 3. THE LIVE MEASUREMENT — arm 3's line, read out of `.run/scd.log`

Arm 3 passing tells me the delta matched a phrase; it does not tell me *my* line produced it. So I drove it
by hand in a throwaway clone (`SCD_BUILD_TAGS=gate just run`, forgery by a raw INSERT on a second connection,
no key, no DDL, no product call):

```
log BEFORE the forgery, verdict phrases present: 0   (4 lines total)

ONE ordinary /v1/ask meets the tamper:
  data: {"error":"ask: the answer could not be recorded … REFUSING to extend an unattested record:
         the anchor attests 1 row(s) but 2 are present … (24REC-P6)"}

.run/scd.log, new since the baseline:
  scd: RECORD DOES NOT ATTEST — the appliance's own WRITER refused to extend the record: rows moved
  behind the append-only surface after the last attestation, and the write path detected it
  (24REC-P8). What the appliance has done can no longer be read as fact; /v1/transparency,
  /v1/worthalook and the three verbs are REFUSED until the record is restored or the mission
  re-provisioned: knowledge: refusing to append "…" to the record: REFUSING to extend an unattested
  record: the anchor attests 1 row(s) but 2 are present …

then, WITHOUT REBOOTING:
  /v1/transparency -> 503     /v1/worthalook -> 503     /v1/ask -> 503     /v1/status -> 200
```

**And the gate carries its own proof of provenance, which is better than mine.** `G-REC-e` arm 2's 503 body
reads `knowledge: refusing to append … REFUSING to extend an unattested record: …` — the **writer's**
sentence. `G-REC-c` and `G-REC-d`'s 503 bodies in the same run read `record verify: WIPE/TRUNCATION …` — the
**boot verifier's**. The two detectors are distinguishable in the served body, so the fault `G-REC-e` observes
is demonstrably the one the write path published and not one `attestRecord` happened to publish first.

**One honest correction to my own probe**, recorded because someone re-running these commands would misread
it: at step 4, *before* any verb met the tamper, `/v1/transparency` answered **500** and `/v1/worthalook`
answered **200** — my hand-rolled forged envelope did not decode. That is a defect of my forgery, not the fix
working one step early. The gate's `forgedEnvelope()` is the competent one and its arm 2 is the authority.
It did, however, turn up something (`H-b47-4`).

---

## 4. COMMANDS RUN

```sh
go build ./... && go vet ./cmd/... ./services/knowledge/
gofmt -e -l cmd/scd/main.go services/knowledge/record_chain.go
go test -count=1 -run 'TestATamperVerdictCarriesTheSentinel|TestOnlyATamperVerdictCarriesTheSentinel' -v ./services/knowledge/
go test -count=1 ./services/... ./cmd/... ./api/... ./core/...
go test -tags gate -count=1 -p 1 -v ./gates/record-wiring/            # 5/5 PASS, ok 20.247s
go test -tags gate -count=1 -p 1 ./gates/L2.2/ ./gates/provision-reopen/ ./gates/verbs/ ./gates/wire/ ./gates/verb-cite/
just gates                                                            # 54 ok / 1 FAIL / 0 SKIPs
just tripwire                                                         # GREEN
```

Plus the live drive of §3 in a throwaway clone, torn down afterwards.

---

## HOLES

### `H-b47-1` — the safety half of this fix is observed by **nothing in `gates/`**

The publish is correct only because `errors.Is(err, ErrRecordUnattested)` is **false** for a cancelled
context. That negative is what stands between an operator and an appliance bricked by a closed browser tab,
and it is measured only by a test of mine, which decides nothing.

`G-REC-e` arm 1 cannot cover it and `CONTRACT.md` §3.1 already says why: arm 1 asserts an **effect** on an
untampered box, so it reds a fix that over-publishes but stays green for a fix that simply never sees a
cancellation on that path. It is a control in the green direction. The fix has now turned that abstract note
into a concrete named symbol whose wrongness would be catastrophic and invisible.

**Where I think the arm belongs, and it is not `record-wiring`.** The property is about
`knowledge.Store.Append`'s error, not about the wire — and `record-wiring`'s §0 forbids that package from
constructing a `Store` at all, for reasons that are right and that I am not asking to be relaxed.
`gates/L2.2` owns the record's mechanism and may construct one. The arm: *an `Append` that fails because its
context was cancelled must not return an error satisfying `errors.Is(…, ErrRecordUnattested)`, and one that
fails because the record disagrees with its anchor must*. Both directions, in the package that owns the
mechanism. Reviewer's call; I am not writing it.

### `H-b47-2` — the residual of `24REC-P8`: the window closes at the first WRITE, not at the tamper

The publish is on the write path, so an **idle** appliance still serves a forgery as fact until either a verb
runs or it reboots. The row's property is precisely *"a production write path that refuses … has DETECTED a
tamper"*, so this is outside what was gated, and closing it needs per-read verification or a background
attestation — the fork b45 rejected on a measured cost argument and the one `G-REC-d`'s (now narrowed) limit
named. `G-REC-e` cannot see it either: it drives a verb between the forgery and the read, by construction.

I am recording it rather than building it, because *"a fix at one site is a hypothesis about a CLASS"* cuts
both ways — the honest statement of this fix's reach is **"detected on the next write"**, not **"detected"**,
and the difference matters on a box that may sit idle for a long time. If the operator's answer to
`24REC-Q1` is that a record fault should bite immediately, this is the half still owed.

### `H-b47-3` — nothing UN-publishes a writer-raised fault

`recordFault` is cleared only by `attestRecord`, i.e. at boot or a provision/ingest swap. The writer is now a
**third** setter (`24REC-P7` already noted there were two) and it is a set-only one, so a wrong verdict from
the write path would stick for the boot exactly as `24REC-P7` describes. This is consistent with the shipped
design and with `G-REC-e` arm 2's acceptance of 503, and I did not change it — but the stickiness now has a
second source and the row that owns stickiness (`24REC-P7`, MED, builder-lane, still ungated) should be read
knowing that.

### `H-b47-4` — MEASURED, and I think it is a new finding: ONE undecodable row denies `/v1/transparency` with a 500, silently

Found while explaining my own probe's 500. Measured at unit level, no DDL, no key, one raw INSERT:

```
Query -> rows=0  err=knowledge: unmarshalling record seq 2: invalid character 'o' in literal null (expecting 'u')
VerifyRecord -> record verify: chain break at seq 2 — prev_hash mismatch …
```

So an attacker who inserts a row whose `data` blob is not a decodable envelope gets:

1. **the whole surface, not the row** — `Query` returns 0 rows and an error, so `/v1/transparency` answers
   **500** and the operator loses the entire audit trail, not one entry;
2. **no verdict published** — `recordFault` stays nil, `/v1/worthalook` keeps answering **200**, the verbs
   keep working, and `.run/scd.log` carries nothing. The fix in this pass does not reach it: this attack
   needs no write, so the writer never meets it;
3. **a JSON parser's internal message on the operator's audit surface** — `invalid character 'o' in literal
   null (expecting 'u')` is what `handleTransparency` puts in the 500 body. `docs/00` §5 is *no terminal,
   ever*, and `attestRecord`'s own comment is careful to say `recordFault` holds *"operator-legible prose …
   never a stack trace"*. This path had no such care applied to it.

`VerifyRecord` **does** catch it, so the next boot refuses correctly — which makes this the same shape as
`24REC-P8` one step over: a detector exists, and the in-window surface neither consults it nor says anything.
Not built and not gated: it is a distinct property from the row I was given, it wants a prover pass to
establish reach (does the same INSERT deny `/v1/worthalook`? I measured 200 but did not establish why), and
inventing its fix inside a HIGH row's build round is how one number's movement stops being attributable.

### `H-b47-5` — `services/knowledge/record_chain.go` is not `gofmt`-clean at HEAD, and I left it that way

A double blank line at `:55-56`, pre-existing (confirmed by `gofmt -l` against a stashed tree), my file,
already recorded by the reviewer at acceptance. Nothing in the tree gates formatting. I did **not** fix it in
this commit: guarding the diff of a HIGH row against unrelated churn is worth more than one blank line, and a
formatting sweep is not something to start inside this round. It is one `gofmt -w` whenever someone wants it.

---

## 5. NOTHING IN `GATES.md` / `CONTRACT.md` I BELIEVE IS WRONG

`G-REC-e` is the gate I would have asked for, including the part I would not have thought to ask for: arm 1
named the failure mode of the cheap fix *before* I built anything, which is why the sentinel exists rather
than an `err != nil`. `CONTRACT.md` §3.1's own statement of arm 1's limit is accurate and is what sent me to
measure the negative direction by hand — `H-b47-1` is that limit still standing after the fix, not a
disagreement with it.

**This unit is not done and I cannot declare it done.** `G-REC-e` is green and has no mutant; a mutant could
not be written against it while it was red (r38), and it is writable now.
