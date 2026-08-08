# REPORT — `24SPILL-P24` (`gates/seal-absence` + `G-DEK-i`)

> **⚠️ THIS REPORT IS ONE ROUND LATE, AND THAT IS THE FIRST THING IN IT.**
>
> It was owed at the end of the `24SPILL-P24` build (`gates/seal-absence/CONTRACT.md` §6, `docs/03` §the
> builder's rules) and **it was never written**. `core/dekblob/dekblob.go:204` has cited it by name since
> `fc3b4842`, so the product has carried a reference to a file that did not exist. Prover pass 96 read the
> absence charitably — *"with the mutant commit this reads as a builder round still in flight"* — and
> `REVIEW-r63` §3 then ruled the debt **OUTSTANDING**, accepted the unit on the arms and the mutants, and
> recorded that it had to read the round's holes out of `TODO-24SPILL-P24-builder.md` §5 instead, which is
> a worse channel.
>
> It is written now, by the builder of the following round, to discharge that debt and to make the citation
> in `dekblob.go` true. **Everything below §3 is the round's own record; §3 marks where the reviewer has
> already ruled, so that this file cannot be read as re-opening anything.** The mechanism question — that
> nothing in the loop notices a missing `REPORT-*.md` — is `H-r63-2` and is OPERATOR-lane, not mine.

---

## 1. What was built

`OPEN-FINDINGS 24SPILL-P24`: an absent sealed store opened as a first provision. One unlink over a keyed
mission with three authenticated record rows returned `openErr=<nil> rows=0 verifyErr=<nil>` — no mission
key, no DEK, no SQL, no decryption, only write access to a directory — and `store.go`'s schema comment had
discharged `24REC-P3`'s whole DROP-recursion onto that branch.

| # | change | why |
|---|---|---|
| 1 | `services/knowledge/seal_commitment.go` (new) — `<store>.mission`, a fixed sentinel **sealed under the mission key** | `G-ABS-a` and `G-ABS-c` call the IDENTICAL four-argument `OpenSealed` and demand opposite answers, so the discriminator cannot come from the caller. It has to be on the disk. |
| 2 | published in `Seal`, **after** the ciphertext lands, **never at open** | the wrapped-DEK blob is published a whole session before the first `Seal`; a commitment written at open refuses the next boot of every box interrupted during its first mission. `docs/00` §5 is *"no terminal, ever"*. |
| 3 | `OpenSealedDB`'s `fs.ErrNotExist` arm consults it; `(false, nil)` — positive evidence — is the ONLY answer that permits a cold open | *"I could not tell"* is not evidence of newness. Absence decided by `os.Lstat`, never by reading through (a dangling symlink is not an absence — `24PROV-P5`). |
| 4 | `core/dekblob.Inspect` consults the store axis on the blob-PRESENT diagonal, returning a third `State` | `G-DEK-i`. **A State and not a refusal** — see §3, `H-b63-3`. |
| 5 | `cmd/scd/provision.go` handles the third state and says so at boot | `G-ABS-d`, the delivery half. |
| 6 | `services/knowledge/store.go`'s schema comment: the residue NAMED instead of discharged | the sentence the finding was filed against. |

**Gates at handback:** `gates/seal-absence` 4/4 green, `gates/provision-dek` 9/9 green, tree-wide serial
`-p 1` sweep clean apart from the standing `antipattern` A03 red. Accepted by `REVIEW-r63` §1 with six
mutants run mechanically (5 + `G-DEK-i`), all RED.

## 2. The commands

```sh
go test -tags gate -count=1 ./gates/seal-absence/
go test -tags gate -count=1 ./gates/provision-dek/
go test -tags gate -p 1 -count=1 -timeout 90m ./gates/...
```

## 3. HOLES — and what the reviewer has since ruled

These are `TODO-24SPILL-P24-builder.md` §5 verbatim in substance, with `REVIEW-r63` §3's ruling attached to
each. **The rulings are the reviewer's and are recorded here, not re-argued.**

- **`H-b63-1` — `G-ABS-d`'s mechanism forecloses the option `CONTRACT.md` §4 says it leaves open.** §4 states
  that a fail-closed exit and *"a quarantined boot that still answers `/v1/status` and
  `/v1/operator/zeroize`"* both satisfy P1. The arm decides "served" by whether `.run/address` appears — and
  **any** quarantined boot that answers HTTP must publish an address, because that file is how anything
  reaches the box. So the arm is greenable only by the fail-closed shape. I built the fail-closed shape (it
  is in-contract and it is what `provisionSealedStore` already does for every other seal failure), and said
  so rather than building to the narrower reading quietly.
  **RULED (r63 §3): ACCEPTED, "and the builder is right" — a reviewer error, named.** `G-ABS-d` was NOT
  amended (it is frozen and its mutant is red); instead `gates/seal-checkpoint/CONTRACT.md` §6.1 stops
  repeating the claim and puts the refuse-vs-quarantine choice on the builder's REPORT.
- **`H-b63-2` — the recursion's next level, `H-r62-2` measured rather than predicted.** The commitment is one
  filename over from the store, and a writer who can delete one can generally delete both. The AEAD buys
  something real — it cannot be **forged** — and nothing at all against **deletion**. What is closed is the
  SILENT case: the box either reopens the mission or refuses and says why; it can no longer come up clean.
  **RULED: ACCEPTED, unchanged.** `CONTRACT.md` §5 holds that level open deliberately.
- **`H-b63-3` — `dekblob.Inspect`, blob PRESENT + store UNEXAMINABLE, has no row in the truth table.** I chose
  `Reopen` (row 1's answer) rather than a refusal, because the consequence on this diagonal is *unwrap the
  blob that already exists* — which destroys nothing — and not *mint a DEK over a mission*, which is
  irreversible. The asymmetry that justifies `inspectStore`'s refusing default does not hold here.
  **RULED: RESOLVED IN THE BUILDER'S FAVOUR; "the asymmetry is right".** The missing row is the reviewer's to
  add and is queued behind the live rows — and it is itself an instance of *an axis a frozen contract does
  not write down*, which is what produced `24SPILL-P24`.
- **`H-b63-4` — a legitimate operator re-provision at the same path now refuses.** `rm store.db` to start a
  fresh mission in a live run dir leaves the commitment, and the next boot refuses. `scripts/run-stop.sh` is
  unaffected (it `rm -rf`s the whole `.run/`). I routed the recovery route to this REPORT under §6.
  **RULED: ACCEPTED — "the builder saw `24SPILL-P26` before the prover did", and the hole was LOST IN
  TRANSIT because this file did not exist.** The prover then measured it independently, plus the create-only
  brick I had not seen, and it came back as an `OPEN` row.
  **DISCHARGED IN THE FOLLOWING ROUND:** `commitmentRecoveryRoute` (`3ad5b1a7`) makes every one of
  `missionWasSealedHere`'s non-absence refusals name the operator act, `G-ABS-e` is green, and the act is
  measured to bring the box back. See `REPORT-24SPILL-P25-P26-builder.md`.
- **`H-b63-5` — durability (`H-r62-1`) is real and I did not widen scope to it.** A box power-cycled
  mid-mission has no store AND no commitment, so it reads cold by the same mechanism with no attacker at all.
  Publishing at `Seal` is precisely what stops the interrupted-first-session box being bricked, and it is the
  same choice that leaves this open. **RULED: ACCEPTED, DEFERRED, unchanged** — write-through sealing is a
  product change nobody has asked for.

## 4. What I think is wrong in `GATES.md`/`CONTRACT.md`

Only `H-b63-1` above: `gates/seal-absence/CONTRACT.md` §4's claim that the two boot shapes are equivalent is
not true of `G-ABS-d` as written. The reviewer has accepted this and has chosen not to amend the frozen arm;
this file records the disagreement as resolved rather than open.
