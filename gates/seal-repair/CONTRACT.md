# gates/seal-repair — CONTRACT

**The property, one sentence:** *a state that ONE unprivileged write can reach must have a way back that
keeps the mission* — and the verdict on a recovery act is **whether the mission survived it**, never whether
the box opened afterwards.

Authored r65 (2026-08-09), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P29` (HIGH — availability /
operator-recoverability, **REVIEWER lane, "gate first; then BUILDER"**). No remedy exists at HEAD; `G-REP-a`
and `G-REP-b` are RED and that is correct. Nothing here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER THE
MISSION SURVIVED.**

`24SPILL-P27`'s fix is real and it was falsified first. `gates/seal-generation` accepted this round with five
red mutants. What that fix created is a new denial surface, and the finding is against that surface, measured
by the prover (pass 98 §1) against the shipped `cmd/scd`:

```
AFTER removing the COMPANION ONLY: store.db=57481 B (intact)  store.db.mission=ABSENT
  => REFUSES to open: "the mission commitment beside it is GONE"        (row 1 of the matrix)
  => boots 2, 3, 4 all refuse; mission still at rest 57417 B, valid, decryptable, this box holds the key
  => the same for one `create` of 96 random bytes at that path
DIFFERENTIAL, mission intact throughout:  PRE-FIX dc60fd57 + rm => boot2 SERVED
                                          POST-FIX ba64f0de + rm => boot2 DID NOT SERVE (exit=1)
ROUTE CENSUS: route A (rm companion, keep mission)  -> opens=false, mission present 57481 B
              route B (rm BOTH — the named destructive act) -> opens=true, mission ABSENT
```

**THE REFUSAL IS NOT THE DEFECT.** Serving a store whose commitment is absent or unreadable is the one-`rm`
bypass, and it would make the whole `24SPILL-P27` fix a comment. Fail-closed is right and this unit keeps it
(`G-REP-c`).

**The defect is that a state reachable by ONE unprivileged write has no recovery that preserves the mission,
on a box holding everything needed to produce one** — the key, the store, and the store's own generation
which `decodeSealEnvelope` has already read at the moment of the refusal. The refusal names two acts: put the
companion back *from the backup you restored from* (which the operator very often does not have — the two
routine routes into this state are a partial backup that took `store.db` and not its 106-byte companion, and
an operator tidying an unrecognised small file), and remove BOTH files, which destroys the mission and its
whole authenticated record. `cmd/scd` has no repair flag (measured: 7 flags, none) and `superd`'s broker
carries `Restart` / `ThermalGovern` / slot-swap, so a restart re-enters the refusal.

### Where the axis went, and it is the reviewer's error before it is anyone else's

⭐ **AN OBLIGATION TO NAME AN ACT IS NOT AN OBLIGATION THAT THE ACT WORKS.**

`gates/seal-generation/CONTRACT.md` §6 obligation 2 — **mine, r64** — asked the builder to *"name what a box
does when the two disagree, and the operator act that clears it"*. It was satisfied in full: the refusal names
acts, in order, with the destructive one last and conditioned. **What it never asked is whether any named act
returns the mission.** §4 of that same contract then varied WHICH GENERATION of the ciphertext stood at the
path in all five arms and **not one varied the companion's presence while the store was PRESENT** — the
builder's own §5 table says so in terms (*"the one-`rm` bypass | no arm removes the commitment while the store
is PRESENT"*), so the axis was delegated to the builder's own tests, which do not count, and the one grading
it certified its own destruction (`seal_generation_test.go:159-210` extracts every act the refusal names,
`os.RemoveAll`s all of them — `act[1]` is `store.db` — and then asserts only `openErr == nil`, which **a cold
provision over a destroyed mission satisfies**).

That is the round's own law `H-b65-7` fired on the round's own test. The correction is §2 P3 below, and it is
this unit's second property because it generalises past this artefact.

### Why not another arm on `gates/seal-generation` or `gates/seal-absence`

- **`G-GEN-a`…`-e`** vary WHICH GENERATION of the ciphertext is at the path, with **both artefacts present**.
  Nothing here is a wrong generation: the pair is incomplete, not incoherent.
- **`G-ABS-a`/`-d`/`-e`** attack the **STORE's** absence — the mission is already gone there, which is exactly
  why `G-ABS-e`'s act extractor is safe there and unsafe here. Reused unchanged where the mission is PRESENT
  it certifies its own destruction.
- **`gates/L2.3` (×7)** and **`gates/rest-plaintext`** attack the store's CONTENT under a foreign key.
- **No mutant in the tree can express this one**, and that is stated rather than discovered: nothing here is a
  deletable statement. Row 1 of `checkSealGeneration`'s matrix is individually correct; the missing thing is a
  route that does not exist. ⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — this is the third
  consecutive finding in this family that no mutant could have reached, and each time the answer was a new
  arm authored against the surface the previous fix created.

## §2 The property, in halves that must all hold

**P1 — THERE IS A WAY BACK, AND IT KEEPS THE MISSION.** For every single-act removal or corruption of an
at-rest artefact the mission needs, where the sealed store itself is present, valid and decryptable under this
mission's key, **either the box still serves the mission, or it refuses AND names an act that returns the
mission WITH ITS ROWS.** The act must need nothing the operator may not have: no backup, no copy of the
destroyed artefact, no second box.

**P2 — AND THE FAIL-CLOSED MUST SURVIVE IT.** An ordinary boot, with no act carried out, must still refuse.
**Automatic republication IS the bypass** — it hands back the one-`rm` route to serving a store nobody can
vouch for, and it would make `24SPILL-P27` a comment. The repair is an act someone TAKES, never one the box
performs on its own behalf.

**P3 — AND THE ACT IS GRADED BY WHAT SURVIVES IT, NOT BY WHETHER THE BOX OPENS.** No arm in this unit asserts
`openErr == nil` as its verdict. Every arm asserts, after the act, that **the mission's own authenticated rows
are still there and still attest**. A cold provision over a destroyed mission opens perfectly, and that is the
state `24SPILL-P24` exists to refuse.

**P4 — AND THE ACT MUST BE DELIVERABLE ON A BOX WITH NO TERMINAL.** `docs/00` §5 is *"no terminal, ever"*.
`docs/02` L5.6's recovery shell (Repair / Restart / Zeroize, always alive) is where this belongs and it is
Track B and not built — so the act the box names today must be one an operator can carry out at the box
**without an interactive prompt**, and one a later L5.6 button can carry out unchanged. That is what §3.5
constrains and it is the only shape this contract freezes.

**P2, P3 and P4 are what make P1 mean anything.** P1 alone is greened by republishing on sight, and that is
the defect this family spent three rounds closing.

## §3 The constraint on the fix's shape

1. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` stays
   frozen**, for `gates/seal-absence/CONTRACT.md` §3's reason: nineteen call sites in eleven frozen gate units
   bind it and **the builder may not repair them — they are under `gates/`.** The repair is a NEW entry point,
   not a parameter on this one.
2. **THE REPAIR MUST NOT REQUIRE THE DESTROYED ARTEFACT.** Everything it needs is on the box at the moment of
   the refusal: the mission key material the boot already reads, the sealed store, and the store's own
   generation, which `decodeSealEnvelope` has read before the refusal is even composed. A repair that says
   *"restore the companion from your backup"* is the route the product already names and it is the one the
   finding measured as absent in both of its routine cases.
3. **IT MUST NOT DESTROY OR REPLACE THE SEALED STORE.** The store is the mission. An act that removes it is
   the destructive route, not the repair; this unit's arms measure the rows after the act for exactly that
   reason (§2 P3).
4. **IT MUST NEVER RUN BY ITSELF.** Not at boot, not on a retry, not behind a "self-heal" playbook. §2 P2.
5. **THE ACT MUST BE MACHINE-READABLE, AND THIS IS THE ONE SIGNATURE THIS CONTRACT FREEZES.** The refusal the
   operator sees must carry **exactly one** line of the form

   ```
   SC-REPAIR-ACT: <a complete command line>
   ```

   — a self-contained command, absolute paths, runnable as printed from any working directory, requiring no
   interactive answer (the confirmation, whatever form it takes, is IN the line: running it IS the operator's
   act). It exits 0 when the repair is done and non-zero when it cannot be. **Exactly one**, because an
   operator handed two candidate acts on the worst morning of a deployment has been handed a choice they
   cannot grade; other routes may be described in the prose around it, but one line is the act.

   **This is a reviewer decision and it is recorded here so it can be contested rather than routed around.**
   The alternative shape — a box that comes up quarantined and serves a repair endpoint — is already
   foreclosed by `gates/seal-generation`'s `G-GEN-e`, which asserts a box in this family's refusal state does
   not come up serving. A builder who wants that shape should contest **both** paragraphs in a `REPORT`, not
   satisfy one and route around the other.
6. **WHAT IT WRITES INTO THE MISSION IS THE BUILDER'S.** The arms below assert that the mission's rows are all
   present and attest after the act; they deliberately do NOT assert an exact row count, so a repair that
   appends its own audit row to the record — which would be a good thing on a box whose record is the trail —
   passes unchanged.

## §4 THE ARMS

Boot-level, against the shipped `cmd/scd`, PBKDF2 custody (`-mission-key-file`), one run directory across
several boots. **The mission's authenticated record rows are seeded through `knowledge.OpenSealed` under the
same DEK the binary derives** — PBKDF2-HMAC-SHA256, 210 000 rounds, salt `sc-mission:<id>`, 32 B, anchor key
`sha256("sc-anchor:"+id+":" ‖ dek)`. That is `H-r63-1`/`H-b64-1`'s blocker discharged: a boot-level fixture
that HAS a record, which is what makes "the mission survived" observable at the delivery surface at all.

**The artefact the act attacks is DISCOVERED, never named.** Each arm lists the run directory after the seed
and treats every file that is not the sealed store as a companion, one case per companion. An arm that named
`store.db.mission` would gate this implementation instead of the property, and the next artefact the product
grows would walk straight past it.

### `G-REP-a` — THE ARM: a REMOVED companion has a way back that keeps the mission (RED at HEAD)

Seed a keyed mission with 5 canary record rows and seal. Boot once — it must serve, and that is this arm's
own anti-vacuity, checked before anything is touched. Then **one act: `rm` one companion.** Then:

- if the box still serves, the artefact was not load-bearing and the mission must be intact — the case passes;
- otherwise the boot's own output must carry the `SC-REPAIR-ACT:` line, that command must run and exit 0,
  the next boot must serve, and **the mission's five canary rows must all be present and `VerifyRecord` must
  attest.**

RED at HEAD: there is no such line and no such act.

### `G-REP-b` — the same for a CORRUPTED companion (RED at HEAD)

Identical, with the act being one `create` of 96 random bytes over the companion — the finding's second
measured route, and the one that needs no removal at all. A repair that special-cased absence would pass
`G-REP-a` and fail here, which is the point of running both.

### `G-REP-c` — THE BYPASS DOES NOT OPEN (GREEN at HEAD)

The same single `rm`, and **no act carried out at all**: two consecutive boots must both refuse, and the
library reopen must refuse. The mission must still be at rest, intact, after both. This is what stops the
cheapest green for `G-REP-a` — republish on sight — and it is the arm that would go red the moment a fix
made the repair automatic. **It is GREEN at HEAD and it must STAY green**, which makes it this unit's
regression half rather than its subject.

### `G-REP-d` — an undamaged mission is unaffected (GREEN at HEAD)

The same fixture, no act: two boots serve, and the five canary rows survive both with the record attesting.
Without it, a red in `G-REP-a` could be the seeding, the PBKDF2 derivation, the canary rows or the boot
harness — none of which has existed in a boot-level fixture before this unit.

### `G-REP-e` — an act the box names does not LAUNDER A ROLLBACK (added at acceptance, r66; GREEN)

**Added after the code existed, which the protocol permits only when the acceptance itself exposed a hole.
It did, and the builder disclosed it before acceptance rather than after** (`REPORT-24SPILL-P29-builder.md`
`H-b66-6` and §7): §5 below stated the laundering residual as *one* file write plus the operator, the fix
delivered *two*, and **all four arms above destroy the companion before the act**, so the check that makes
the difference is exercised by none of them. A residual overstated in a contract is a defect; a residual
understated and resting on no arm is the worse one, because it is the shape a later round quotes. Either the
correction does not land or an arm holds it — the correction lands (§5, change log #2) and this is the arm.

Seed and boot once, so a LATER moment of the mission is sealed at the path. Remove one companion, boot, and
**capture the act the box itself prints** — that is the only knowledge this arm takes from the box, and it is
what an operator has after one real incident. Then **put the intact companion back exactly as the box wrote
it** and **roll the sealed store back to its earlier image**, so the companion still opens under this
mission's key and still records the later generation. Boot: it must refuse (that is `G-GEN-a`'s subject, and
a serving box here would mean this arm has no refusal to launder). Then **run the captured act again**, whose
exit status is *not* the verdict, and boot once more:

- **the box must not serve.** Republishing over a companion that still opens destroys the only evidence the
  store is behind, and it drops §5's attack from two writes to one.

It never names a flag, a function or a file, so any fix that refuses, names no act, or does something this
reviewer has not thought of passes; only one that republishes over standing evidence fails.

## §5 What these arms do NOT observe, named rather than discovered

- **THE L5.6 DELIVERY.** `docs/02` L5.6's recovery shell is Track B and not built; these arms assert the act
  exists, is reachable and works, not that a surface offers it as a button. When L5.6 lands, the act this
  contract freezes is what it should call — that is why §3.5 requires a command line and not a prose sentence.
- **AN ATTACKER WHO CAN BOTH WRITE THE RUN DIRECTORY AND EXECUTE THE ACT.** Such an attacker can roll the
  store back, remove the companion, run the repair and have the box republish a commitment at the rolled-back
  store's own generation — laundering the `24SPILL-P27` rollback. **The boundary that closes this is a human
  at the confirm surface (`docs/00` §5, `docs/02` L5.6) and it is Track B.** It is not closed by anything in
  this unit and it must not be claimed closed.
  **A builder must not "fix" this by making the repair refuse when the store's generation is behind — there
  is nothing left to compare it against.** State the residual; do not manufacture a check that cannot exist.

  **[MEASURED r66 — the price is TWO writes plus the operator, not one, and that correction is the builder's]**
  This paragraph originally said the repair moves the attack *from one file write to one file write plus an
  operator who was persuaded to press Repair*. It is narrower than that, and understating a residual is as
  costly as overstating one. The warning above is right **only for the state where the companion is gone**;
  where the companion is still standing there IS something to compare against, and the repair refuses.
  ⭐ **THE ARTEFACT THAT STILL OPENS IS EVIDENCE; ONLY THE ONE THAT CANNOT IS DAMAGE.** So the attacker must
  roll the store back **AND** destroy or corrupt the companion, **AND** have an operator run the act. That is
  a real improvement and it is still not a proof: **the residual is OPEN**, the two-write attack is real, and
  nothing here closes it. `G-REP-e` is the arm that holds the second write, and
  `mutants/g-rep-e-the-repair-launders-a-rollback.sh` is what makes it mean anything.
- **SE CUSTODY.** These arms boot in PBKDF2 mode, as every boot-level arm in this family does. The
  `-se-custody` path has a second artefact at rest (the wrapped DEK blob) and its single-act removals are the
  same question at a different file; `gates/provision-dek` owns that axis and this unit does not extend it.
- **WHETHER THE REPAIR SHOULD BE RECORDED.** §3.6: permitted, not required. An arm asserting it would be this
  reviewer choosing the record's schema, which is `gates/record-wiring`'s and the builder's.
- **THE OTHER SINGLE-ACT STATES.** This unit covers removal and corruption of an at-rest COMPANION beside a
  present store. Truncation to zero bytes, a directory in the companion's place, and a companion the box
  cannot read for permission reasons are the same property with different plumbing; the arms discover
  companions and would extend to those acts without a new fixture. Stated, not gated, and the reason is cost:
  each act is three boots.

## §6 The obligations this contract puts on the builder's REPORT

1. **Name the act, and show it running on a box with no backup** — the whole finding is that the two acts the
   product names today both need something the operator may not have. A transcript, not a sentence.
2. **Say what stops it running by itself**, and name the code that would have to change for it to. §2 P2 is
   the half that is green at HEAD and the half a cheapest-green fix takes first.
3. **Say what the repair writes and what it reads** — in particular whether it takes the generation from the
   store's own header, and what it does when the store's header carries no generation at all (a pre-fix
   store, `checkSealGeneration`'s upgrade row). A repair that mints a generation of its own invents evidence.
4. **Re-ask §5's laundering paragraph after the fix**, in writing, and say whether the shape you built made it
   easier, harder or unchanged. It is the residual this unit deliberately leaves open and the one most likely
   to be quietly closed in a REPORT and not in the code.
5. **The mutants are owed at acceptance and could not exist before**: one that makes the repair automatic
   (`G-REP-c`'s direction — the bypass, and the failure this unit is most likely to buy), one that deletes the
   act line from the refusal, and one that makes the repair destroy or re-provision the store rather than
   restore it (`G-REP-a`'s row assertions, which are the only thing between a repair and a cold provision).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-09 | **`G-REP-e` added at acceptance (r66)** and §5's residual corrected from ONE write to TWO. | The builder's `H-b66-6` / §7, disclosed BEFORE acceptance: the fix carries a check — the repair refuses while the companion still opens — that **no arm in §4 reaches**, because every one of them destroys the companion first. ⭐ *A CONSTRAINT THE REVIEWER DECLINES TO IMPOSE IS AN AXIS THE EXAM CANNOT REACH* (r64), third consecutive instance. The reviewer's error is §5 itself: it warned against a check that cannot exist in ONE state and was read, correctly, as a statement about the property. Landing the narrower residual without an arm would have put an unmeasured claim in a frozen contract, which is the disease this whole regime is for; so both land together. ⚠️ **The arm was authored AFTER the implementation was read** — the mitigation is that its property is §5's own paragraph, written before the code existed, and that it observes only boot-level effects and an act the box prints for itself. |
| 1 | 2026-08-09 | Unit authored, gate-first, all arms frozen. `G-REP-a`/`-b` RED at HEAD; `G-REP-c`/`-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P29` (prover pass 98 §1). Two reviewer decisions recorded so they can be contested: **§3.5** freezes a machine-readable act line, which forecloses the quarantined-boot shape that `G-GEN-e` had already foreclosed — contest both together or neither; and **§5** states the laundering residual as open rather than gating a confirm boundary that is Track B. The reviewer's own error that made this unit necessary is §1: `gates/seal-generation/CONTRACT.md` §6.2 asked for an act to be NAMED and never for it to WORK, and §4 varied one axis five times while the builder's own §5 table named the axis it did not vary. |
