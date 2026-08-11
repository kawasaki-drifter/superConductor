# TODO — `gates/record-fault-truth` (`24REC-P10`)

Gated by REVIEWER at `r85` (`0bee665b`). **BUILDER lane.** This file is my memory; the context is not.

---

## §0 THE STATE I FOUND, MEASURED, NOT READ OFF THE REVIEW

```
$ ./scripts/mutants.sh --exam-residue          # rc=0, NO output — main is not parked on a mutant
$ go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m
--- FAIL: TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord (0.13s)
--- FAIL: TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces (2.47s)
FAIL    superconductor/gates/record-fault-truth 4.528s
```

`G-RFT-b` (census) and `G-RFT-c1` (a genuine tamper still refuses) are **GREEN and must stay green**.
`REVIEW-r85` §1 matches byte for byte, including the false sentence landing immediately before
`provision/ingest OK`.

---

## §1 THE PROPERTY I AM BUILDING TO (`CONTRACT.md` §1)

> The appliance publishes a record fault **only on a statement about the record**, at **every** detector that
> can publish one — never on a failure to read it. **And it still publishes on every tamper it actually
> detects.**

Two halves, failing in opposite directions. `G-RFT-c1` + `G-RFT-a`'s `PUB ✓` column hold the second half;
`G-RFT-a`'s negative cells and `G-RFT-c2` hold the first.

### What the contract forbids me, by name

- **NOT** `context.Background()` at `provision_ingest.go:201` (§5, the cheapest green — `G-RFT-a` refuses it).
- **NOT** a match on `context.Canceled` (§5 — passes one column, fails the deadline and closed-store columns,
  and it is the prose match `ErrRecordUnattested`'s own doc rejects by name).
- **NOT** a second discriminator (§2). `knowledge.ErrRecordUnattested` is already frozen by `G-L2.2j` as the
  appliance's one programmatic answer to *"is this error a statement about the record?"*.
- **NOT** widening `recordBacked`'s blast radius (§6 — `24REC-Q1` is the operator's).

---

## §2 THE DIAGNOSIS, AT THE CODE

| | |
|---|---|
| `cmd/scd/main.go:187` | `attestRecord` publishes on `err != nil`. **Everything** `VerifyRecord` returns becomes a published TAMPER. |
| `cmd/scd/main.go:134` | `recordEnvelope`, the writer, already asks `errors.Is(err, ErrRecordUnattested)` (`24REC-P8`, `112712a1`). |
| `record_chain.go:694-701` | `verifyRecord` **already branches** on `errors.As(werr, &verdict)` — and renders both branches into the same untyped `fmt.Errorf`. **The discrimination exists and is thrown away.** |
| `record_chain.go:451` | `chainAgreementTx` — the writer's half — already carries the sentinel on exactly that branch. The shape to copy. |

So the fix is one composition and one guard, at the two ends of the same hop.

---

## §3 THE PLAN, PRIORITISED

### P1 — `services/knowledge/record_chain.go`: `verifyRecord` carries the sentinel on its VERDICT branches

Seven verdict returns (walk verdict · seq discontinuity · anchor missing under rows · keyed-but-anchor-absent
· anchor MAC · WIPE/TRUNCATION · tail hash mismatch). Three plumbing returns (`walkChainFrom`'s non-verdict
error, `aerr`, `kerr`) **must not** carry it.

**🚨 CONSTRAINT THAT DECIDES THE MECHANISM: `%w` WOULD REWRITE THE OPERATOR'S SENTENCE.** The writer wraps
`fmt.Errorf("%w: …", ErrRecordUnattested)` because the sentinel's *text* is the writer's own prefix
(*"REFUSING to extend an unattested record"*). The verifier's prefix is `record verify: `. Wrapping here
would prepend the writer's words to the boot verifier's sentence — a lie about which detector spoke, and a
rewrite of text `record_chain.go:584` says is the caller's on purpose.

⇒ an error type whose `Error()` is the caller's sentence and whose unwrap tree carries the sentinel. The
product already has this exact shape and its reasoning, one file over: `engineWordsWithheld` (`Error()` is
its own sentence, `Unwrap()` keeps `errors.Is`/`As` alive).

**🚨 AND THE LITERALS MUST NOT MOVE.** `gates/L2.2/mutants/g-l22i-verify-no-keyed-check.sh` greps the SOURCE
for `record verify: the store is keyed but the record anchor is absent` **exactly once**, and
`g-l22i-no-anchor-crosscheck.sh` regexes the region `tail := prev … return nil\n}\n\nfunc short`. Wrap the
`fmt.Errorf(…)` **call**, leave every format string byte-identical. Checked before writing a line.

### P2 — the plumbing branch must stop saying it verified

`record verify: query: context canceled` is the sentence in the live defect's 503 body. Even with P1 + P3 the
appliance never publishes it — but `verifyRecord` still *returns* it to every other caller, and
`G-RFT-c2` reads the operator's log for `record verify:` precisely because that prefix claims a verification
happened. A read that never started did not verify anything. Rename that ONE branch's prefix.

**Rot check first:** no `.go` file under `gates/` contains `record verify` at all; the two `.sh` occurrences
are `g-l22i-verify-no-keyed-check.sh` (the *keyed* verdict — a P1 literal, untouched) and a comment in
`g-rbk-d-…engines-words.sh`. Confirmed by grep before editing.

### P3 — `cmd/scd/main.go`: `attestRecord` guards its publish on the sentinel

The same one-line `errors.Is` the writer has, twelve lines above it. Three outcomes, not two:

- `err == nil` → attested; clear the fault (unchanged).
- **verdict** → publish (unchanged sentence, unchanged radius).
- **failed to read** → publish nothing, **clear nothing** (clearing would launder a fault the appliance
  learned nothing about), and say so on the operator's channel in a sentence that does not claim a tamper.

### P4 — prove the check bites before trusting its green

My own rule. Before the gate run: assert `errors.Is` is FALSE for each of the three broken reads and TRUE for
each of the five tampers, at the `VerifyRecord` boundary — which is exactly what `G-RFT-a`'s matrix prints,
so the proof is the printed grid, not a claim.

### P5 — the regression perimeter

`go build ./... && go vet ./...`, then the gates that own the code I touched, each scoped:
`gates/L2.2` (`G-L2.2j` — the sentinel's frozen meaning), `gates/record-wiring` (`G-REC-c`/`e`/`f` — the
publish and the writer/verifier relation), `gates/seal-readback` + `gates/engine-words-seam` (`verifyRecord`
is on the engine-words seam), `gates/record-custody`, `gates/seal-generation`, `gates/corpus-*` (they use
`VerifyRecord` as an oracle).

**And the mutant sweep AFTER the commit** (`--verify-applies` on an uncommitted tree reports `SELF-MUTATION`
for every mutant — `r84`). Every fix is a candidate rot event for every mutant in the tree.

---

## §4 ORDER

1. P1 + P2 (one file, one idea) → `go build` → `G-RFT-a` alone.
2. P3 → `G-RFT-c` (needs the field build + `python3` + `ingestion/`, ~2.5 s of real boot).
3. Full unit green → P5 perimeter → **commit** → mutant rot sweep → `REPORT-record-fault-truth.md`.

Commit at every green. **This file is committed with the first one.**

---

## §5 DONE — ALL FOUR ARMS GREEN

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m
ok  	superconductor/gates/record-fault-truth	4.828s
```

`G-RFT-a`'s two printed matrices are now IDENTICAL — five `PUB ✓` tampers and three `not-pub ✓` broken reads
at **both** detectors. That grid is P4's proof; I did not have to assert it separately.

Perimeter, every package scoped and green: `L2.2` · `record-wiring` · `record-custody` · `seal-readback` ·
`engine-words-seam` · `seal-generation` · `seal-checkpoint` · `provision-reopen` · `corpus-schema` ·
`corpus-live` · `corpus-address` · `corpus-inventory` · `sealed-exit-seam` · `L2.1` · `go test ./cmd/scd/`.

---

## HOLES

**`H-b87-1` — 🚨 A BIT-ROTTED RECORD NO LONGER REFUSES THE SURFACES, AND AT HEAD IT DID. MEASURED, NOT
READ.** Two bytes on a `record` leaf page, page 1 of 416, through the product's own reader:

```
VerifyRecord                   : knowledge: THIS APPLIANCE CANNOT READ THE RECORD OF WHAT IT HAS DONE …
errors.Is(ErrRecordUnattested) : false        ⇒ NOT published
```

`24REC-P10`'s own text puts bit rot in *{the ways a read can fail having detected nothing}*, and
`CONTRACT.md` §6 confirms it is *in scope for the property*. So this is the property doing what it says. But
the consequence is real and is the reviewer's to weigh: on `24SPILL-P38`'s payload `VerifyRecord` is the
**only** surface that refuses (`g-rbk-d-…`'s own words), so the box now serves `/v1/transparency` 200 over a
record it cannot read. **That refusal existed at HEAD only as a side effect of publishing on `err != nil` —
the same accident that IS `24REC-P10`.** ⭐ AN ACCIDENTALLY-CORRECT BEHAVIOUR IS LOST WHEN THE ACCIDENT IS
FIXED, AND NOTHING IN THE LOOP NOTICES UNLESS SOMEBODY DRIVES IT. Argument for the third state, and why I did
not build it, in `REPORT-record-fault-truth.md` §6.

**`H-b87-2` — `H-r85-1` IS PARTLY ANSWERED, BY CONSTRUCTION RATHER THAN BY ENUMERATION.** Every
failure-to-read shape — cancel, deadline, closed store, full disk, partial write, bit rot — reaches the same
three branches (`walkChainFrom`'s non-verdict error, `aerr`, `kerr`), none of which carries the sentinel. So
the CLASSIFICATION is answered for the whole class by one branch, and `H-b87-1` above is the measurement that
the branch is really reached by an I/O-class failure and that the engine-words seam composes with it (its
`Unwrap` keeps the chain askable). What is still un-driven is whether a real `ENOSPC` can arise at a READ at
all — it allocates nothing — which is a question about the shape, not about the fix.

**`H-b87-3` — A SEAM WHOSE READ FAILED IS NEVER RE-ATTESTED FOR THE REST OF THE BOOT.** After a hung-up
ingest the swapped-in store is serving **unverified**: `attestRecord` publishes nothing, clears nothing, and
is not called again until the next seam or the next boot, on a box `main.go` calls *"not expected to
restart"*. A retry on a fresh context would close it in two lines. I did not write it: `CONTRACT.md` §5 parks
*"whether the ingest's attestation should run on the client's context at all"* as a separate scope question
and says no arm asserts either way, and a retry is that question answered.

**`H-b87-4` — `go test -tags gate` OVER SEVERAL GATE PACKAGES AT ONCE REDS `gates/record-custody` `G-REC-b`.**
Measured twice: red in a 3-package run (*"the free space on the mission's working volume could not be read"*
+ `hdiutil: detach failed - No such file or directory`), **green alone**, green under `-p 1`. `go test`
parallelises packages by default and `G-REC-b` attaches its own RAM volume, so a concurrent package tears it
out from under it. This is the standing *"mutant runner and RAM-scratch probe MUST NOT run concurrently"*
gotcha one level out, and it fails in the direction that costs a reviewer an hour: **a red that looks like
the product.** ⇒ **use `-p 1` for any multi-package gate run.** OPERATOR lane (loop machinery, not `gates/`).

**`H-b87-5` — three files in `services/knowledge` and two in `cmd/scd` are committed UNFORMATTED at HEAD**
(`gofmt -l`: `zz_p43_entrypoint_census_probe_test.go`, `zz_p48_destroyed_message_probe_test.go`,
`zz_p48b_manufacture_probe_test.go`, `verbs_gate.go`, `verbs_prod.go`). Pre-existing, verified not mine
(`git status` clean at orientation and after). Not touched — reformatting files this unit has no business in
would put unrelated churn in a fix commit.

**Carried, not mine, unchanged:** `H-b86-1` (the two `TestP43*` reds in `services/knowledge` are still there,
still the stale-open-set probes, still deliberate — verified identical before and after my change),
`H-r85-1`, `H-r85-2`, `H-r85-3`, `H-p114-1`.
