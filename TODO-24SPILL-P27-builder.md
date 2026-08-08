# TODO — 24SPILL-P27 (`gates/seal-generation`) · builder

Unit: `gates/seal-generation`, authored r64 (commit `86112c68`), gate-first, `G-GEN-a` and `G-GEN-e` RED.
Finding: `OPEN-FINDINGS` `24SPILL-P27` (HIGH, tripwire-class). Prover pass 97 §1.

---

## 0. THE TREE AT HEAD WAS A MUTANT — done first, before anything else

`7d25fd39 "temp-mutant g04-no-persist.sh"` committed the **applied mutation** of
`gates/D0/mutants/g04-no-persist.sh` into `core/capability/capability.go` (`markExercised` no longer calls
`r.persist()`) and nothing reverted it. The diff at HEAD was byte-for-byte the mutant script's `perl`
substitution. Reverted in `dc60fd57`; `gates/D0 -run TestG04d_ExercisedSurvivesRestart` green after.

Handed back as `H-b65-1`. **Nothing in the loop notices a temp-mutant that was never reverted**, and the
whole of this round would otherwise have been built, gated and accepted on a mutated tree.

## 1. Baseline, measured before a line was written

```
go test -tags gate ./gates/seal-generation/ -count=1
FAIL: TestGGenE_...  boot 3 SERVED at http://127.0.0.1:63492   (companions [address pids store.db.mission token])
FAIL: TestGGenA_...  openErr=<nil> rows=2 verifyErr=<nil>, 5 written
G-GEN-b / G-GEN-c / G-GEN-d GREEN
```

`G-GEN-a`'s own anti-vacuity reports `1 of 1 companion artefacts rewritten between the two seals
([store.db.mission])` — so the only at-rest artefact that changes from seal to seal in the library fixture
is the mission commitment, and it is the artefact `24SPILL-P27`'s own FIX paragraph names.

## 2. The shape, and the three axes it has to satisfy at once

The property is CONTRACT.md §2's three halves. The fix is ONE value — a **generation** — written in TWO
places at every seal and COMPARED at every reopen:

| where | written by | read by |
|---|---|---|
| the seal envelope header, beside the record checkpoint, INSIDE the ciphertext | `SealedDB.Seal` | `OpenSealedDB` at the decrypt |
| the mission commitment plaintext at `store.db.mission`, OUTSIDE the ciphertext | `publishSealCommitment` | `OpenSealedDB` before the working DB lands |

- **P1** — the store's generation BEHIND the commitment's is the rollback. Refuse.
- **P2** — a coherent restore moves BOTH back together, so they agree, so it serves (`G-GEN-d`).
- **P3** — the evidence is a value the mission WRITES, encrypted under the mission key. No mtime, no inode,
  no ctime, no size (`G-GEN-c`).

**§3.2's constraint is satisfied by the SECOND row and only by it.** The header inside the ciphertext is
not the evidence; it is the LABEL ON the artefact being certified. The evidence is the commitment beside it.

### The state matrix (this is the whole of the new decision, and it is total)

| store carries | commitment | verdict |
|---|---|---|
| gen `S ≥ 1` | absent | **REFUSE** — the store itself testifies a commitment at gen ≥ S was published |
| gen `S ≥ 1` | present, no gen (pre-P27) | **REFUSE** — the commitment was rolled back past the fix |
| gen `S` | present, gen `C`, `S < C` | **REFUSE** — THE ROLLBACK (`G-GEN-a`, `G-GEN-e`) |
| gen `S` | present, gen `C`, `S == C` | serve (`G-GEN-b`, `G-GEN-c`, `G-GEN-d`) |
| gen `S` | present, gen `C`, `S > C` | serve — see §3 |
| no gen (legacy store) | present, gen `C ≥ 1` | **REFUSE** — a pre-fix ciphertext under a post-fix commitment |
| no gen (legacy store) | present, no gen | serve — THE UPGRADE PATH, adopt 0, next seal writes 1 |
| no gen (legacy store) | absent | serve — pre-`24SPILL-P24` box, behaviour unchanged (hole, §5) |
| — (no store at all) | either | unchanged: `missionWasSealedHere` / `absentStoreRefusal` |

## 3. Why `S > C` SERVES rather than refuses, decided before it was written

`S > C` is the **torn-seal signature**: `Seal` writes the ciphertext and *then* publishes the commitment
(`24SPILL-P24`'s ordering, argued so a failed first seal does not leave a commitment with no store). If the
publish fails, the store is one generation ahead of its commitment. Refusing there converts a REPORTED soft
failure into a next-boot brick, which is §2 P2's own failure.

It is also not a loss direction: this finding's attacker replays ciphertexts the mission's own key produced,
and a ciphertext NEWER than the current commitment can only exist if the box sealed it. `S > C` therefore
costs no record row, and the box re-publishes the commitment at `S` on its next seal.

Stated, not hidden: CONTRACT.md §5 calls forward replacement "stated, not gated" and says a fix that ORDERS
the two closes both. **This one deliberately does not close the forward direction**, for the reason above.
Goes in the REPORT under §6 obligation 2.

## 4. Work items

1. ✅ revert the temp-mutant (`dc60fd57`)
2. ✅ baseline the gate
3. **`seal_checkpoint.go`** — the envelope header grows `gen`; `recordCheckpoint` is NOT widened
   (`checkSealedRecord` compares it with `!=`, so a generation inside it would break the record comparison)
4. **`seal_commitment.go`** — the commitment plaintext grows a generation; the legacy bare sentinel still
   opens; a commitment that opens under the key and is neither shape still refuses (unchanged)
5. **`seal_db.go`** — `SealedDB.generation`, set at `OpenSealedDB` from the CHECKED value, advanced by
   `Seal`, written to both artefacts in the same seal
6. **the comparison in `OpenSealedDB`**, not in `OpenSealed` — deliberately, see §5 below
7. the refusal names the act (`24SPILL-P26`'s correction), and it is NOT
   `commitmentRecoveryRoute`'s sentence: that one opens "the sealed store is ABSENT" and here it is present
8. builder tests that carry the act out and drive the upgrade path
9. run: `gates/seal-generation`, then `gates/seal-checkpoint`, `gates/seal-absence`, `gates/L2.3`,
   `gates/rest-plaintext`, `gates/bounded-read`, `gates/provision-dek`, `gates/D0`
10. `REPORT-24SPILL-P27-builder.md` with §6's four obligations answered

## 5. Why the comparison goes in `OpenSealedDB` and not beside `checkSealedRecord`

Two reasons, and the second one is a hazard this file records so it is not re-derived:

- The generation question is about ARTEFACTS and needs no record, so it can be answered before the working
  plaintext is written to the scratch at all. `checkSealedRecord` cannot: it needs `Open` to have run.
- **A NEW `return` IN `OpenSealed` ROTS TWO FROZEN MUTANTS.** `gates/bounded-read`'s `g-br-c` and `g-br-g`
  self-check an EXACT LINE COUNT of the `derr := detachOnFailure()` spelling, and `24SPILL-P25`'s fifth exit
  already had to be spelled around them (`sealed_open.go:359-368`). Answering this inside `OpenSealedDB`
  routes the refusal through the EXISTING exit at `sealed_open.go:326-331` and adds no exit at all.

## HOLES

- `H-b65-1` — **a temp-mutant was committed onto product code and left there** (§0). No gate, mutant,
  tripwire or recipe in this loop observes "the tree is mid-mutation". `just gates` was red before and after
  by design; `--verify-applies` checks that a mutant APPLIES, never that it was UNAPPLIED.
- `H-b65-2` — **a coherent rollback of `store.db` + `store.db.mission` TOGETHER remains undetectable**, and
  `G-GEN-d` requires it to be served. CONTRACT.md §5 states this and draws the line there deliberately; it
  is the hardware-bound residual (a Secure-Enclave/TPM monotonic counter) and it belongs beside `H-r63-1`
  and `H-b64-1` at the hardware session. The fix narrows the attack from ONE file copy to TWO, and closes
  every PARTIAL route — which is both non-adversarial routes the finding names.
- `H-b65-3` — a torn seal (ciphertext written, commitment publish failed) leaves `S = C+1`, which §3 serves.
  A torn seal in the OTHER order cannot happen because the commitment is published second.
- `H-b65-4` — `24SPILL-P28` (the corpus has no at-rest attestation) is NOT closed by this. A generation
  closes the ROLLBACK route to `corpus_chunk`; the IN-PLACE EDIT route on the live scratch is untouched.
  Reviewer lane, not gated here.
- `H-b65-5` — `24DOC-P1`: `recordLossRefusal` and `absentStoreRefusal` both quote `docs/00` §3 for a sentence
  the prover measured `docs/00` does not contain. **I have not touched them** — they are OPERATOR-lane and
  four of the eleven sites are frozen under `gates/`. New text I write in this round does NOT repeat the
  quotation.
