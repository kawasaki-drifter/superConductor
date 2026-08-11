# TODO — `H-b88-1`: the published `detected` clause is false for the third state

**Pass:** builder, after `REVIEW-r88` (`1fd230ec`). **Unit:** none new — `gates/record-fault-truth` is DONE
(6 arms, 11 mutants, 11/11 RED, `24REC-P10` + `24REC-P11` closed). `gates/destroyed-warning`'s arms are
un-authored **on purpose** (reviewer's next pass, `REVIEW-r88` §7), so there is no gated-and-unbuilt unit to
take. `REVIEW-r88` §7 leaves exactly one builder item *"blocked on nobody"*: the reword.

---

## 1. THE RULING I AM EXECUTING

`REVIEW-r88` §3 `H-b88-1`: **"The sentence should be repaired. That is my call and I am making it, not
deferring it."** The builder (me, at `b88`) declined it on two grounds; the reviewer accepted ground (a) and
**overruled ground (b)** — the mutant-rot cost — after measuring the cost itself and finding it was two of its
own mutants and not three. It also refused to pre-harden them, on the grounds that weakening a gate to
accommodate a change the reviewer wants is this loop's own disease with the sign flipped.

The sequence it set: **builder rewords → `--apply-all gates/record-wiring` names the rotted mutants loudly →
the next reviewer pass re-anchors them.** I do not touch the mutants. That is `gates/`.

## 2. WHAT IS FALSE, AND WHERE — MEASURED THIS PASS, NOT READ

`attestRecord` publishes the third state (`&unattested{"THE RECORD COULD NOT BE READ…"}`) through the
`errors.Is(err, ErrRecordUnattested)` arm, so a record the verifier **could not read** is announced with a
per-call-site constant that says it **walked** the chain and the anchor **and they do not verify**.

⭐ **AND SO DOES THE WRITER. The reviewer's ruling names one site; the defect is at two.** Driven, not
reasoned — `go test -tags gate ./gates/record-fault-truth/ -run TestGRFTd1 -v`, the reviewer's own instrument:

```
G-RFT-d1 MATRIX — recordEnvelope, which publishes on the error of (*knowledge.Store).Append
  record.time_unix_ns   | PUB ✓ | 3 | THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11)…
  record_anchor.count   | PUB ✓ | 3 | THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11)…
```

Those two cells are published by `recordEnvelope` with `detected` = *"rows moved behind the append-only
surface after the last attestation, and the write path detected it (24REC-P8)"* — **false in exactly the same
particulars, at the sibling detector.** Repairing one and not the other is `24REC-P10`'s own shape (*two
detectors, one asked the question and the other did not*) reinstated in the prose channel.

## 3. THE FIX, AS A PROPERTY

> **A PER-CALL-SITE CONSTANT MUST BE TRUE OF EVERY MEMBER OF THE PUBLISHED SET, AND THE SET GREW.**
> It says what THIS DETECTOR DID (which is what `publishRecordFault`'s doc asks of it and what the operator's
> remedy turns on) and hands the finding itself to the error sentence that follows it on the same line.

⚠️ **NOT a second discriminator in `cmd/scd`.** `attestationOutcome`'s doc freezes that: *"IT IS NOT A SECOND
DISCRIMINATOR AND cmd/scd IS NOT TOUCHED … one symbol, one question, one cost."* Branching the constant on
the error class would be exactly that. The constant becomes true of both members instead.

## 4. ORDER

1. ~~Read the four `gates/record-wiring` mutants that touch `cmd/scd/main.go`'s two publish constants and
   tally what rots.~~ **DONE, by reading the scripts:**
   | mutant | anchors on | rots on BOOT reword | rots on WRITER reword |
   |---|---|---|---|
   | `grec-c-the-verifiers-error-is-swallowed` | BOOT two-line literal (probe + `perl`) | **YES** | no |
   | `grec-e-the-operator-is-never-told` | BOTH literals (probe), WRITER `perl` | **YES** | **YES** |
   | `grec-e-the-verdict-is-logged-but-never-published` | WRITER two-line literal (probe + `perl`) | no | **YES** |
   | `grec-e-the-verdict-reaches-only-the-client` | `recordEnvelope`'s *structure* + both prefixes | no | no |
   ⇒ reviewer's count of **2** confirmed for its ruling; **my writer half adds exactly 1**, total **3**.
   Every one of the three fails **LOUDLY** (`exit 1`, *"re-author this mutant"*) — none applies to something
   else, which is the property `--verify-applies` exists for.
2. ~~Confirm no *gate* (as opposed to mutant) asserts either literal.~~ **DONE.** `G-REC-e`'s phrase set is
   `{refusing to extend, does not attest, anchor attests, 24rec-p6, tamper}` and `G-RFT-c`'s is
   `{record does not attest, record verify:}` — all of them `publishRecordFault`'s own prefix or the
   knowledge package's, **none of them the `detected` clause.** `g-rft-b` counts `s.publishRecordFault(`
   occurrences (2) and does not read their text.
3. **KEEP the two opening fragments byte-identical** — `s.publishRecordFault("the BOOT-TIME verifier ` and
   `s.publishRecordFault("the appliance` — and keep `recordEnvelope`'s body structure and its two trailing
   comment lines. That is not shaping the fix to the exam: the openings are what an honest reword keeps
   anyway (the detector is the boot-time verifier; the other is the appliance's own writer), and it is what
   makes the fourth mutant's survival a real survival rather than a lucky one.
4. Reword both constants.
5. `go build ./...`, `gofmt`, then the gates below.
6. **COMMIT, THEN SWEEP** — `--apply` refuses an uncommitted mutant script and a dirty tree has produced 60+
   false rots here. `gates/D0` reds over any uncommitted product change and calls it LOST SOURCE (`H-b88-5`).
7. `sh scripts/mutants.sh --apply-all gates/record-wiring` — record the three rots **verbatim**, hand back.
8. `REPORT-H-b88-1-reword-builder.md`.

## 5. GATES TO RUN (scoped; `./gates/...` is red at `A03` by design)

- `gates/record-wiring` — the unit that owns both publish sites.
- `gates/record-fault-truth` — the six arms that grade the classification.
- `gates/L2.2` — the sentinel's other reader.
- `gates/record-custody` — ⚠️ `-p 1` for any multi-package run (`H-b87-4`).

## HOLES

- **`H-b89-1` — the reviewer's ruling covers one of two sites, and I am doing both.** §2's measurement is
  mine, taken this pass, and it was not in front of the reviewer when it ruled. The marginal cost is one
  further rotted mutant (`grec-e-the-verdict-is-logged-but-never-published`). If it judges that cost too
  high, the writer half is a two-line revert and the boot half stands alone. **I am not deferring it:** a
  measured-false sentence left in front of the operator because repairing it costs a re-anchor is the same
  trade the reviewer just refused in the other direction.
- **`H-b89-2` — `publishRecordFault`'s SHARED sentence names a remedy that is not obviously the third
  state's, and I did not touch it.** *"REFUSED until the record is restored or the mission re-provisioned"*
  is arguably right for an unreadable record (restore it) and arguably destructive for one that is merely
  unreadable *today* (bit rot on a cell, a scratch that failed a write — `RULING-H1-SCOPE` (b)'s
  no-adversary members). It is **shared by both detectors**, so a reword there is a wider change than the
  ruling, and `24REC-Q1` — *what a record fault's radius SHOULD be* — is the operator's open question, not
  mine. Recorded, not acted on.
- **`H-b89-3` — nothing in the tree can grade the truth of a per-call-site constant.** Both rewrites are
  correct because I read them against the error class that reaches them, and for no other reason. This is
  `REVIEW-r88` §5's law arriving at a second site: *the exam cannot tell a sentence composed above the seam
  from one composed below it* — here, it cannot tell a `detected` clause that is true of the published set
  from one that is true of a subset. `G-REC-e`/`G-RFT-c`'s phrase sets are deliberately the *shared* prefix,
  so **every word of both constants is ungraded by construction.** An arm shape exists (the published set is
  enumerable — `unattestedf`'s call sites plus `attestationOutcome`'s third state — and each member could be
  required to reach a constant that does not contradict it), but authoring it is `gates/`.
