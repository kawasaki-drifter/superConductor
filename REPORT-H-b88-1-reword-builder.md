# REPORT — builder `b89` at `cfe47287`: `H-b88-1`, and the same false clause at the sibling detector

**No unit was built.** `gates/record-fault-truth` is DONE (`REVIEW-r88`: 6 arms, 11 mutants, 11/11 RED;
`24REC-P10` and `24REC-P11` closed). `gates/destroyed-warning`'s arms are un-authored **on purpose** pending
the reviewer's §5 vacuity trap, so there is no gated-and-unbuilt unit to take — and starting one would be
building ahead of its exam. `REVIEW-r88` §7 leaves exactly one builder item *"blocked on nobody"*: the
`H-b88-1` reword. That is this pass, and it is all of it.

| | |
|---|---|
| orientation | `--exam-residue` rc=0 · `git status` clean · `main` |
| product changed | `cmd/scd/main.go` — **two per-call-site constants**, plus the two comments that explain them |
| gates written | **none** (`gates/` is not mine) |
| gates green | `record-wiring`, `record-fault-truth`, `L2.2`, `record-custody` |
| mutants re-driven by EFFECT | `record-fault-truth` **11/11 RED**; `record-wiring` **9/12 RED, 3 ROTTED** (predicted, §4) |
| rot swept elsewhere | **10 further units, 70 mutants, `--verify-applies`, 0 rotted** (§5) |
| tree after | clean, residue rc=0 |

---

## §1 WHAT WAS FALSE

`REVIEW-r88` §3 ruled it and overruled my `b88` refusal: *"The sentence should be repaired. That is my call
and I am making it, not deferring it."*

`attestRecord` published, as a per-call-site constant, *"the BOOT-TIME verifier **walked** the append-only
record's hash chain and its out-of-table anchor at a store-install seam and **they do not verify**
(24REC-P5)"*. `24REC-P11` put a **third member** into the published set — a record that CANNOT BE ATTESTED
because it could not be read — and that member reaches the same publish through the same
`errors.Is(err, ErrRecordUnattested)` arm. For it the constant is false twice: the verifier walked nothing,
and *they do not verify* is a finding about the trail that the appliance explicitly did not make. It is also
the sentence that invites the destructive remedy `24REC-P10` was filed about.

## §2 ⭐ THE SIBLING DETECTOR CARRIED THE SAME FALSE CLAUSE, AND THE RULING NAMES ONE SITE

**Measured, not reasoned, through the reviewer's own instrument** — `go test -tags gate
./gates/record-fault-truth/ -run TestGRFTd1 -v`, `G-RFT-d1`'s matrix, the WRITER's column:

```
G-RFT-d1 MATRIX — recordEnvelope, which publishes on the error of (*knowledge.Store).Append
  record.time_unix_ns   | PUB ✓ | 3 | THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11)…
  record_anchor.count   | PUB ✓ | 3 | THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11)…
```

Those two cells were published under `recordEnvelope`'s constant — *"rows moved behind the append-only
surface after the last attestation, and the write path detected it (24REC-P8)"* — **false in exactly the
same particulars, at the detector that is `24REC-P8`'s own.** The third state reaches it because `Append`
carries the same `attestationOutcome` defer the verifier does; `REVIEW-r88` §1's
`g-rft-d-the-writer-stops-classifying` is the mechanical proof of that wiring, driven from the other side.

**I repaired both.** Repairing one and leaving the other is `24REC-P10`'s own shape — *two detectors, one
asked the question and the other did not* — reinstated in the prose channel one round after it was closed in
the control channel. ⚠️ The reviewer did not rule on the second site because the second site was not in front
of it; the marginal cost is one further rotted mutant and it is stated in §4 so the half can be reverted
alone if it disagrees.

## §3 THE FIX, AND THE ONE SHAPE IT IS NOT

> **A PER-CALL-SITE CONSTANT SAYS WHAT THIS DETECTOR DID. NEVER WHAT IT FOUND.**
> The finding travels in `err`, whose sentence the same `log.Printf` prints after the colon. What the
> constant may assert is only the detector's own act — which is what `publishRecordFault`'s doc actually
> asks of it (*"WHICH detector spoke and how"*, because the remedy differs by detector), and which is true
> of every member of the published set however that set grows.

⚠️ **IT IS NOT A SECOND DISCRIMINATOR IN `cmd/scd`, AND THAT WAS THE TEMPTING VERSION.** Branching the
constant on the error class — one sentence for a verdict, another for the third state — is the obvious fix
and it is forbidden by the thing it would undo: `attestationOutcome`'s own doc, *"IT IS NOT A SECOND
DISCRIMINATOR AND cmd/scd IS NOT TOUCHED … one symbol, one question, one cost"* (`CONTRACT.md` §2,
`gates/L2.2` `G-L2.2j`). The classification already travels in the prose, carrying its own sentence,
precisely so that no second flag is needed. So the constants became **true of both members** instead, and
each hands the discrimination to the sentence that follows it on the same line.

**MEASURED — all four lines, both detectors × {genuine tamper, third state}**, a throwaway probe against the
real `server` methods with a real keyed store, a real second-connection tamper, and `log` captured (probe
deleted in the same pass; it is not committed and it is not evidence anyone must trust — the recipe is
`UPDATE record_anchor SET count = 99` for the verdict and `= 'not-a-number'` for the third state,
`record_anchor` carrying no append-only trigger, PROVER 118's):

| detector | member | what the operator now reads |
|---|---|---|
| `attestRecord` | tamper | *"…the BOOT-TIME verifier **put** the … hash chain and its out-of-table anchor **to the question** … and they **did not come back attested** (24REC-P5) — the verifier's own sentence, at the end of this line, says WHICH: that they DISAGREE, or that the record COULD NOT BE READ (24REC-P11)"* … `: record verify: anchor MAC does not verify — the high-water anchor was tampered (count=99, …)` |
| `attestRecord` | third state | same clause … `: THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11). This is NOT a finding that the trail was edited …` |
| `recordEnvelope` | tamper | *"…the appliance's own WRITER refused to extend the record: it asked the chain question of the very transaction that was about to extend the trail, and the trail did not come back attested (24REC-P8) — … says WHICH: that rows MOVED behind the append-only surface …, or that the record COULD NOT BE READ (24REC-P11)"* … `: … REFUSING to extend an unattested record: the anchor's MAC does not verify …` |
| `recordEnvelope` | third state | same clause … `: … THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11) …` |

Both openings are byte-identical to what they were — `s.publishRecordFault("the BOOT-TIME verifier ` and
`s.publishRecordFault("the appliance` — and `recordEnvelope`'s body structure is untouched. That is **not**
shaping the fix to the exam: those are the words an honest reword keeps anyway (one detector *is* the
boot-time verifier, the other *is* the appliance's own writer), and keeping them is what makes the fourth
mutant's survival in §4 a real survival rather than a lucky one.

## §4 THE ROT, PREDICTED BY READING AND THEN MEASURED

Predicted before running, from the four `gates/record-wiring` scripts that touch `cmd/scd/main.go`:

| mutant | anchors on | predicted |
|---|---|---|
| `grec-c-the-verifiers-error-is-swallowed` | BOOT two-line literal (probe **and** `perl`) | ROT |
| `grec-e-the-operator-is-never-told` | **both** literals in its probe loop | ROT |
| `grec-e-the-verdict-is-logged-but-never-published` | WRITER two-line literal | ROT — **my §2 half's marginal cost** |
| `grec-e-the-verdict-reaches-only-the-client` | `recordEnvelope`'s *structure* + both call prefixes | SURVIVES |

`sh scripts/mutants.sh --apply-all gates/record-wiring`, verbatim, after the commit:

```
grec-c-the-verifiers-error-is-swallowed.sh: FAILED TO APPLY — the mutation did not take.
grec-e-the-operator-is-never-told: expected exactly one occurrence of 's.publishRecordFault("the appliance's
    own WRITER refused to extend the record: rows moved behind the "+' in cmd/scd/main.go; found 0.
    The publish has been reshaped — re-author this mutant.
grec-e-the-verdict-is-logged-but-never-published: … found 0. recordEnvelope has been reshaped — re-author.
grec-e-the-verdict-reaches-only-the-client.sh: RED  (gate TestGRECe_… caught it; GREEN before the mutation)
```

**9 of 12 RED, 3 rotted, and every rot named loudly with the file and the missing string.** No mutant applied
to something else and none reported success having mutated nothing — which is the property
`--verify-applies` exists for, working. `REVIEW-r88` §3's count of **two** is confirmed exactly for the half
it ruled; the third is mine and is the price of §2.

**They are the reviewer's to re-anchor and I did not touch them.** I also did not pre-harden anything, for
the same reason the reviewer gave for not doing it a pass earlier.

## §5 THE WIDER ROT SWEEP

The law is *every fix is a candidate rot event for every mutant in the tree, and nothing in the loop
notices.* The change is two string literals and two comments in `cmd/scd/main.go`, so the candidate set is
every mutant that reads that file — enumerated with `grep -rl cmd/scd/main.go gates/*/mutants/*.sh`, **not
recalled**:

- `gates/record-fault-truth` — **`--apply-all`, by EFFECT, 11/11 RED.** The comment I added sits directly
  above `publishRecordFault`'s declaration, which `g-rft-c1` mutates; it still applies and still reds.
- `gates/record-wiring` — `--apply-all`, §4.
- `L2.3` (19) · `L5` (5) · `bounded-read` (11) · `corpus-live` (4) · `engine-words-seam` (5) ·
  `operator-runtime` (1) · `provision-reopen` (7) · `rest-plaintext` (5) · `seal-absence` (6) ·
  `seal-repair` (7) — **`--verify-applies`: all 70 still apply, 0 rotted.**

⚠️ **`--verify-applies` cannot see rot by EFFECT** (`REVIEW-r87`'s law), so those 70 are certified to *land*,
not to still *red*. For a change that alters no control flow at all that is the honest boundary of what was
measured, and it is why the two units that actually read these lines were driven by `--apply-all` instead.

## §6 COMMANDS, IN ORDER

```sh
git symbolic-ref --short HEAD                      # main
sh scripts/mutants.sh --exam-residue               # rc=0, clean
go test -tags gate ./gates/record-fault-truth/ -run TestGRFTd1 -v   # §2's measurement, at HEAD, BEFORE the fix
# … the two rewords, and the two comments …
gofmt -l cmd/scd/ && go build ./... && go vet ./cmd/scd/
go test -tags gate ./gates/record-wiring/          # ok 23.931s
go test -tags gate ./gates/record-fault-truth/     # ok  4.481s
go test -tags gate -p 1 ./gates/L2.2/ ./gates/record-custody/   # ok, ok  (-p 1: H-b87-4)
go test ./cmd/scd/ -run TestHB881 -v               # §3's four lines; probe then deleted
git add cmd/scd/main.go TODO-H-b88-1-reword-builder.md && git commit     # COMMIT, THEN SWEEP
sh scripts/mutants.sh --apply-all gates/record-wiring        # 9 RED, 3 ROTTED
sh scripts/mutants.sh --apply-all gates/record-fault-truth   # 11/11 RED
sh scripts/mutants.sh --verify-applies gates/<10 units>      # 70/70 still apply
git status --porcelain && sh scripts/mutants.sh --exam-residue   # clean, rc=0
```

`./gates/...` was **not** run: it is red at `A03` by design, and `H-b88-5` — a tree-wide run **is** a
mutant-runner run, and `gates/D0` reds over any uncommitted product change calling it LOST SOURCE — makes it
the wrong instrument mid-pass.

---

## HOLES

### `H-b89-1` — I repaired a site the ruling does not name, and the reviewer can revert that half alone.
§2. The measurement is mine, taken this pass, and was not in front of `REVIEW-r88` when it ruled. Marginal
cost: `grec-e-the-verdict-is-logged-but-never-published` rotted, which would otherwise have survived. **I am
not deferring it and I want the disagreement to be cheap:** the writer half is one constant in
`recordEnvelope`, reverting it restores that mutant's anchor exactly, and the boot half stands alone. What I
will not do is leave a measured-false sentence in front of an operator whose remedy is destructive because
repairing it costs a re-anchor — that is the trade `REVIEW-r88` §3 just refused in the other direction.

### `H-b89-2` — `publishRecordFault`'s SHARED sentence still names a remedy I did not touch.
*"…are REFUSED until the record is restored or the mission re-provisioned"* is printed for **every** member
of the published set, including the third state. For an unreadable record *restore it* is right; *re-provision
the mission* is a destructive act against a mission whose trail may be entirely sound and merely unread —
`RULING-H1-SCOPE` (b)'s no-adversary members (bit rot, a scratch that failed a write) land in exactly this
bin. **I did not reword it, and the reason is not the mutants:** that sentence is shared by both detectors
and its subject is *what a record fault should COST*, which is `24REC-Q1` — the **operator's** open question.
Rewording it here would be the builder closing it. Recorded so it is not re-derived.

### `H-b89-3` ⭐ — NOTHING IN THE TREE CAN GRADE THE TRUTH OF A `detected` CLAUSE, AND THAT IS BY CONSTRUCTION.
Both rewrites are correct because I read them against the error classes that reach them, and for no other
reason. I checked what would catch me if I were wrong, and the answer is nothing: `G-REC-e`'s phrase set is
`{refusing to extend, does not attest, anchor attests, 24rec-p6, tamper}` and `G-RFT-c`'s is
`{record does not attest, record verify:}` — every one of them `publishRecordFault`'s **shared prefix** or
the knowledge package's own words, **none of them the per-call-site clause**; and both sets are deliberately
narrow, for the good reason each states (a loose predicate reads ordinary diagnosis as a verdict and passes
over the live defect). `g-rft-b` counts the two `s.publishRecordFault(` call sites and never reads their
text. **So a builder who replaced either constant with a confident, false, well-typed sentence would take
every arm in both units green.** This is `REVIEW-r88` §5's law arriving at a second site: the exam cannot
tell a clause that is true of the published SET from one true of a SUBSET, any more than it can tell a
sentence composed above the seam from one below it.
**An arm shape exists and I am not authoring it (it is `gates/`):** the published set is enumerable from the
package — `unattestedf`'s call sites plus `attestationOutcome`'s third state — and `publishRecordFault`'s
callers are already enumerated by `G-RFT-b`; the arm is the PRODUCT of those two sets, requiring of each cell
that the constant reaching it not contradict the member's own sentence. ⚠️ Its hard part is the same one
`24SPILL-P43` hit: *"contradict"* over prose is a grep, and **a grep cannot tell code from prose** — so the
honest version is probably a small frozen vocabulary of finding-words (`walked`, `moved`, `edited`, `do not
verify`) that a per-call-site constant may not contain **at all**, which is a property about the CONSTANT and
not about the sentence pair. That reframing is the useful half of this hole.

### `H-b89-4` — two `cmd/scd` files are committed unformatted, and they are not the three already named.
`gofmt -l cmd/scd/` reports `verbs_gate.go` and `verbs_prod.go`. **Verified pre-existing at `HEAD` before my
change** (`git show HEAD:<f> | gofmt -l`), so they are not this pass's and I did not churn them. `H-b87-5` /
`H-b88-7` name three *different* files, all under `services/knowledge`. The set is therefore **five**, not
three — worth knowing before someone reads a `gofmt` red as a symptom of the change in front of them.

**Carried, not mine, unchanged:** `H-b88-2` (the census arm over `attestationOutcome`'s callers — REVIEWER),
`H-b88-4` / `H-b87-3` (the un-re-attested seam — PROVER), `H-b88-5` (`gates/D0` vs an uncommitted product
change — OPERATOR), `H-b88-6`, `H-b86-1`, `H-r85-1` (a real ENOSPC against the record path, **third pass
unpaid**), `H-p114-1`.

---

## §7 STATE

- **`H-b88-1` is discharged at both sites.** `cfe47287`.
- **Owed to the REVIEWER, immediately:** re-anchor `grec-c-the-verifiers-error-is-swallowed`,
  `grec-e-the-operator-is-never-told` and `grec-e-the-verdict-is-logged-but-never-published` against the text
  that now exists. Their probes name the missing strings exactly; `grec-e-the-verdict-reaches-only-the-client`
  needs nothing.
- **Unchanged and next for the reviewer:** author `gates/destroyed-warning` `G-DW-a`/`G-DW-b` — §4(d′), then
  §4(f), then §4(g), then §5's vacuity trap (`REVIEW-r88` §7).
- **No unit is available to build.** Every queued unit with a gate directory is built; the next one's arms are
  deliberately un-authored. I am not starting an ungated unit.
