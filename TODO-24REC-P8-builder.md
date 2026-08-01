# TODO — `24REC-P8` (HIGH): the writer's own tamper verdict goes nowhere

*Builder pass. Parent `dcd491df`. Gated by `gates/record-wiring` `G-REC-e` (RED at `7d5b4737`, arm 1 green).
Queue source: `REVIEW-24REC-P4-24REC-P5-accept.md` §7 — "Builder's next is `24REC-P8`".*

---

## 1. THE ROW, AND WHAT IS ACTUALLY MISSING

`anchorAgreementTx` (`services/knowledge/record_chain.go:302`) already **computes the verdict**: six refusal
branches, each naming a distinct structural tamper, each returning operator-legible prose. `Store.Append`
wraps it with `%w`. `server.recordEnvelope` (`cmd/scd/main.go:108`) returns that error to whichever verb
called it, and each of the four consuming sites (`verbs.go:249`, `:260`, `:336`, `compute.go:180`) turns it
into one SSE `error` event to one client.

**And that is the whole of it.** `s.recordFault` is written by `attestRecord` alone — boot and the
provision/ingest swap. So a tamper detected by the WRITER, mid-boot, on the running box:

- does not reach `recordFault`, so `recordBacked` keeps admitting `/v1/transparency` and `/v1/worthalook`,
  which keep serving the forged row **200, as fact**, until the next reboot;
- does not reach `.run/scd.log`, which on a box with **no terminal, ever** is the operator's only channel.

The verdict is already in a variable. It is thrown away. Nothing is missing from the DETECTOR — what is
missing is the PUBLISH.

## 2. THE ONE THING THAT MAKES THIS HARD, AND IT IS ARM 1

`G-REC-e` arm 1 is green at HEAD **and must stay green**: on an untampered box, a client that hangs up
mid-stream must fault nothing. The cheap fix — *publish `recordFault` whenever `recordEnvelope` errors* —
turns arms 2 and 3 green and installs `24REC-P7`'s defect at a second site: `record(r.Context(), …)` carries
the CLIENT's context, so a closed browser tab produces `context.Canceled` out of `BeginTx`/`QueryRowContext`,
and the box bricks itself on every surface and every verb for the rest of the boot.

So the publish must be conditioned on **the class of error, not the fact of an error** — and it must be
conditioned on something the compiler can carry, not on `strings.Contains` of a message. That is `H-b46-1`'s
sentinel, which `CONTRACT.md` §3.1 records as the stronger form of arm 1.

**MEASURE THIS BOTH WAYS.** A sentinel that is never produced leaves arm 1 green for the wrong reason. I must
observe a real cancelled-context error NOT carrying it *and* a real disagreement error carrying it.

## 3. THE PLAN

| # | item | blocks | state |
|---|---|---|---|
| **T1** | `services/knowledge`: `ErrRecordUnattested` sentinel; all six `anchorAgreementTx` refusals wrap it with `%w`. Messages stay **byte-identical** — every one already begins `REFUSING to extend an unattested record: `, so the sentinel's own text IS that prefix and `%w: ` reproduces it exactly. | T2 | **DONE** `112712a1` |
| **T2** | `cmd/scd`: one `publishRecordFault` — the single place a tamper verdict becomes published state (store + log). `attestRecord` routed through it, so the boot verdict and the write verdict cannot drift. | T3 | **DONE** `112712a1` |
| **T3** | `recordEnvelope`: on `errors.Is(err, knowledge.ErrRecordUnattested)`, publish, THEN return the error unchanged. The four consuming sites keep their per-verb prose — the client still gets its precise sentence; it is no longer the only one who does. | T4 | **DONE** `112712a1` |
| **T4** | Prove the discrimination BOTH ways by hand (§4). Not the gate — the gate cannot see which branch produced the publish. | T5 | **DONE — 4/4 tagged, 4/4 not tagged**, plus the live drive: the line is in `.run/scd.log` and the 503 body carries the WRITER's sentence, not the verifier's. |
| **T5** | `go test -tags gate ./gates/record-wiring/` — all five arms. Then the units that touch the record: `gates/L2.2`, `gates/provision-reopen`, `gates/verbs`, `gates/wire`. Then tree-wide. | | **DONE — `G-REC-e` GREEN all three arms, 5/5 in `ok 20.247s`.** `just gates` 54 ok / 1 FAIL / 0 SKIPs (`A03` = 14, unmoved; `D0 ok 298.124s`). `just tripwire` GREEN. |

**Blast radius is NOT a new decision.** The row's property is *"that verdict must reach the same places the
boot-time verdict reaches"*, so the fix reuses `recordFault`/`recordBacked` exactly as they stand — two
surfaces plus three verbs, `/v1/status` untouched. `24REC-Q1` asks the operator what the radius SHOULD be;
this pass does not answer it, it makes the two detectors agree on the radius already shipped.

## 4. THE MEASUREMENT T4 OWES (both directions, or the sentinel is decoration)

1. **Positive** — forge a competently-chained row into a live store, drive one `/v1/ask`: `recordFault`
   becomes non-nil, the next `/v1/transparency` is 503, `.run/scd.log` gains the line.
2. **Negative** — abort a request mid-stream on an UNTAMPERED box: `recordFault` stays nil, surfaces and
   verbs stay 200, the log gains nothing. (Arm 1 asserts the effect; it does not assert that a cancelled
   context ever reached the writer — `CONTRACT.md` §3.1 says so out loud. So I must ALSO check the negative
   at unit level, where I can force the cancellation into `Append` directly.)

---

## HOLES

**Full text in `REPORT-24REC-P8-builder.md` `## HOLES`.** Index:

- **`H-b47-1`** — the safety half of this fix (the sentinel's NEGATIVE direction) is observed by nothing in
  `gates/`. `G-REC-e` arm 1 is a green-direction control and `CONTRACT.md` §3.1 says so. The arm belongs in
  `gates/L2.2`, which owns the mechanism and may construct a `Store`; `record-wiring` §0 rightly may not.
- **`H-b47-2`** — the residual: the window closes at the first WRITE, not at the tamper. An idle box still
  serves a forgery until a verb runs or it reboots. `G-REC-e` cannot see it (it drives a verb by construction).
- **`H-b47-3`** — nothing UN-publishes a writer-raised fault; the writer is a third, set-only setter of
  `recordFault`. Read `24REC-P7` (still ungated) knowing stickiness now has a second source.
- **`H-b47-4`** — **measured, and I think it is a new finding.** ONE raw INSERT of a row whose `data` does not
  decode makes `Query` fail whole-surface: `/v1/transparency` 500 (carrying a JSON parser's internal message),
  `recordFault` nil, `/v1/worthalook` 200, verbs alive, log silent. `VerifyRecord` catches it — the same shape
  as `24REC-P8` one step over. Not built, not gated: a distinct property, and it wants a prover pass for reach.
- **`H-b47-5`** — `record_chain.go` is not `gofmt`-clean at HEAD (pre-existing, `:55-56`, already recorded by
  the reviewer). Left alone deliberately: guarding a HIGH row's diff beats one blank line.
