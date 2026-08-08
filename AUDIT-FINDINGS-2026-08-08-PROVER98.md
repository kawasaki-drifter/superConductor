# PROVER PASS 98 — out-of-loop falsifier

**HEAD audited:** `ba64f0de` · **delta since pass 97 (`da27f8f5`):** 10 commits = `r64` (`gates/seal-generation`
authored gate-first, `gates/seal-checkpoint` mutants, `G-ABS-e`) + `b65` (`24SPILL-P27` — the mission
generation) + the exam-residue commit `7d25fd39` and its revert `dc60fd57`.

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware. Throwaway clone `/tmp/p98`, pre-fix
differential clone `/tmp/p98pre` at `dc60fd57`, both torn down. **ALL VERDICTS RUN, NOT READ.**

**1 FINDING: `24SPILL-P29` (HIGH, REVIEWER).** The round's own fix is confirmed to deliver first (§0), and
the finding is against the surface that fix created.

---

## §0 FIRST: the round's fix DELIVERS, falsified before anything else was probed

Pass 97's `24SPILL-P27` attack, re-run byte-for-byte against the shipped `cmd/scd` built at `ba64f0de` —
PBKDF2 custody, one run directory, three boots, no mission key, no DEK, no decryption, no SQL:

```
boot 1                       SERVED http://127.0.0.1:49576      (virgin provision; clean SIGTERM seals gen1)
  cp store.db aside          gen1 kept: 57417 B
boot 2                       SERVED http://127.0.0.1:49579      (legitimate reopen; SIGTERM seals gen2)
  anti-vacuity               gen1 != gen2  (the mission really advanced)
ATTACK  cp gen1 back over store.db, commitment LEFT as gen2 published it
boot 3                       DID NOT SERVE (exit=1)             <- pass 97 measured SERVED here
```

**`24SPILL-P27` is closed on the route it was filed for**, at the delivery surface, not merely at the
library. `gates/seal-generation` runs **5/5 arms genuinely** (not a SKIP, not `no tests to run`):
`G-GEN-a` 6.08s, `-b` 6.44s, `-c` 5.85s, `-d` 6.08s, `-e` 7.87s, all PASS.

The state matrix in `checkSealGeneration` is total and I could not find a row that is wrong. The upgrade
path, the torn seal (`S > C`), row 8 and the coherent rollback are each disclosed in the REPORT as
`H-b65-6`/`-3`/`-2` and each behaves as documented. **Cleared: C1–C6, §4.**

---

## §1 `24SPILL-P29` — ONE `rm` OF A 106-BYTE COMPANION PERMANENTLY DENIES AN INTACT MISSION, AND THE ONLY ACT THE BOX NAMES THAT RESTORES SERVICE DESTROYS IT

**Where.**
- `services/knowledge/seal_db.go:793-799` — the new call site. `readSealCommitment` + `checkSealGeneration`
  now run on the **PRESENT-store** path. Before this round the commitment was consulted **only** on the
  `fs.ErrNotExist` arm.
- `services/knowledge/seal_generation.go:101-108` — `checkSealGeneration` row 1: `!c.present` with
  `storeGen >= 1` ⇒ REFUSE.
- `services/knowledge/seal_generation.go:164-178` — `generationRecoveryRoute`, the three acts.
- `services/knowledge/seal_generation_test.go:159-210` — the builder's own measurement of this surface.
- `REPORT-24SPILL-P27-builder.md:289` (`H-b65-10`) — the disclosure, whose consequence is inverted.
- `gates/seal-generation/CONTRACT.md` §4 — no arm removes the companion beside a present store; §2 P2 names
  the brick as *"the failure this unit is most likely to buy"*.

**The property claimed.** `H-b65-10` discloses the new denial surface and then bounds it:

> *"the act is a removal of the companion only, and it is safe **because the next seal reconstructs it** —
> the box comes up and republishes at the store's generation, which is row 5 doing work it was not designed
> for."*

and offers as evidence `TestAnUnreadableCompanionBesideAPresentStoreRefusesAndNamesAnAct` — *"each refuses,
each names an act, the act is carried out, and the box opens after it."*

**The effect measured.** Library level, real `OpenSealedDB`, a keyed mission of 3 authenticated rows sealed
at gen1 (57 481 B):

```
AFTER removing the COMPANION ONLY: store.db=57481 B (intact) store.db.mission=ABSENT
H-b65-10 IS FALSE — the box REFUSES after the act it names:
  knowledge: sealed store "…/store.db" REFUSES to open: the mission commitment beside it is GONE.
```

`H-b65-10` is false as written. Row 1 of the matrix — `gen >= 1` + `absent` ⇒ REFUSE — is what actually
fires, and the round's *other* test (`TestDeletingTheCompanionDoesNotBypassTheGeneration:122`) asserts
exactly that refusal. **The two artefacts of this round contradict each other, and the code agrees with the
test, not with the REPORT.**

**The acts the refusal actually names, extracted with the round's own extractor `actsNamedIn`:**

```
act[0] = …/store.db.mission   (companion)
act[1] = …/store.db           (*** THE SEALED STORE — THE MISSION ITSELF ***)
AFTER CARRYING OUT EVERY NAMED ACT: store.db=ABSENT  store.db.mission=ABSENT
REOPEN: openErr=<nil>   <- the builder's test asserts exactly this and stops
```

**So the evidence offered for "what `24SPILL-P26` bought holds on the new surface" is vacuous.** The grader
does `os.RemoveAll` over **every** path named, which deletes the sealed store, and then asserts only
`openErr == nil` — which is satisfied by a **cold provision over a destroyed mission**, the precise state
`24SPILL-P24` exists to refuse. Identical for all three planted objects (a directory, 96 random bytes, a
dangling symlink).

This is the builder's own law, fired on the builder's own test: `H-b65-7` — ⭐ **A GRADER THAT EXECUTES EVERY
ACT A REFUSAL NAMES CANNOT READ A REFUSAL THAT OFFERS A CHOICE.** It was written this round about `G-ABS-e`,
and the report says *"My own tests grade the first act and the destructive act separately for this reason"*
— true of `TestARolledBackStoreRefuses…:65`, **not** true of the test that measures the new surface.

**Route census — is there any act that keeps the mission?**

```
route A (rm companion, keep mission):         opens=false  mission present=57481 B
route B (rm BOTH — the named destructive act): opens=true   mission present=ABSENT
```

**The differential, at the boot surface, `24SPILL-P26`'s own methodology** — identical planted state, two
binaries, mission INTACT and PRESENT throughout:

```
PRE-FIX  dc60fd57  (rm)      boot1=SERVED store=57409B companion=96B  | boot2=SERVED
POST-FIX ba64f0de  (rm)      boot1=SERVED store=57417B companion=106B | boot2=DID NOT SERVE (exit=1)
PRE-FIX  dc60fd57  (create)  boot1=SERVED store=57409B companion=96B  | boot2=SERVED
POST-FIX ba64f0de  (create)  boot1=SERVED store=57417B companion=106B | boot2=DID NOT SERVE (exit=1)
```

**Permanent, and the only non-backup act measured to its end:**

```
boot 2 (after the rm):        DID NOT SERVE (exit=1)
boot 3 (nothing changed):     DID NOT SERVE (exit=1)
boot 4 (nothing changed):     DID NOT SERVE (exit=1)
mission still at rest:        57417 B  (valid, decryptable, this box holds the key)
--- the ONLY act that does not need a backup: remove BOTH ---
boot 5:                       SERVED
mission at rest now:          57417 B  <- a NEW, EMPTY mission; the old one is gone
```

**The defect is NOT the refusal.** Serving an absent or unreadable companion beside a present store would be
the one-`rm` bypass and would make the whole of `24SPILL-P27`'s fix a comment; the contract is right to
fail closed. **The defect is that a state reachable by ONE unprivileged write has no recovery that preserves
the mission, on a box that is holding everything needed to produce one** — the mission key, the sealed store,
and the store's own generation, which `decodeSealEnvelope` has already read at the moment of the refusal.
`cmd/scd` has no repair or reprovision flag (measured: seven flags, none), and `superd`'s repair broker has
only `Restart`/`ThermalGovern`/`slot-swap`, so a restart re-enters the same refusal.

**Why the gate and its mutant both missed it (`docs/06` §0).** `gates/seal-generation` §4's five arms vary
**which generation of the ciphertext is at the path**. Not one of them varies the **companion's presence
while the store is present** — the builder's own §5 table says so in terms: *"the one-`rm` bypass | no arm
removes the commitment while the store is PRESENT"*. The axis was therefore delegated to the builder's own
tests, which *"do not count"*, and the one that grades it is satisfied by destroying the mission. **A mutant
cannot express it either**: nothing here is a deletable statement — the missing thing is a recovery route
that does not exist, and `checkSealGeneration`'s row 1 is individually correct. This is `24SPILL-P25`'s
structural shape (an ABSENT check) relocated to an ABSENT remedy.

⭐ **A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER THE
MISSION SURVIVED.**

**Reachability / blast radius.** Write access to the run directory at one moment: one `unlink` or one
`create`. No mission key, no DEK, no decryption, no SQL — strictly less than every previous arm in this
family assumes. Confidentiality is **not** breached. What is lost is the mission's corpus and its whole
authenticated record, on an appliance `docs/00` §5 gives no terminal. Two routine non-adversarial routes
reach the same state and neither is adversarial: **a partial backup or restore that takes `store.db` and not
its 106-byte companion** — note `store.db` matches a `*.db` include filter and `store.db.mission` does not,
which is reasoning about operational reach and is labelled as such, not a measurement — and an operator
tidying an unrecognised small file beside the database.

**Shape of the fix (a property for the reviewer to gate, never code).** *For every single-act corruption or
removal of the companion beside a store that is present, valid and decryptable under this mission's key,
there must exist an operator act the box names that returns the mission **with its rows**.* Automatic
republication is exactly the bypass and must not be built; the shape that is not the bypass is an
**operator-confirmed** republication at the store's own generation, behind the confirm boundary `docs/00` §5
and `docs/02` L5.6 already require — which is what the refusal's own text points at and calls Track B. Whether
that is L5.6 arriving early, a flag, or a signed operator grant of the kind `/v1/operator/zeroize` already
takes, is the builder's.

**And a second property, which generalises past this unit:** *no arm may grade a recovery act by open-success
alone.* `G-ABS-e`'s extractor is safe only because the store is already absent there; reused unchanged on any
surface where the mission is present, it certifies its own destruction. `gates/seal-generation`'s missing arm
should assert the **row count** after the act, as `TestARolledBackStoreRefuses…` already does for the restore
branch.

---

## §2 Tripwires (`PROMPT-PROVE.md` §3) — all executed this pass

| tripwire | verdict | how |
|---|---|---|
| **Seal fails closed** | ✅ **CONFIRMED, and STRENGTHENED this round** | `gates/L2.3` ok (25.1s), `seal-absence` ok (39.1s), `seal-checkpoint` ok (19.0s), `seal-generation` **5/5** ok (33.6s); plus §0's three-boot rollback measured refusing |
| **Sandbox denies network** | ✅ **CONFIRMED by enforcement, live** | `-tags 'gate livegate'` → `TestG12a_NetworkDeniedByEnforcement` PASS; all 10 `L1.2` arms PASS |
| **Provenance never launders** | ✅ CONFIRMED | `verb-cite`, `artefact-attestation`, `guard-output` ok; `G12g_SandboxProvenanceIsComputedOnly` PASS |
| **Record is append-only** | ⚠️ **the P27 mechanism is CLOSED; the residual is disclosed** | `record-wiring` ok. Pass 97's rollback now refuses (§0). Remaining: the **coherent whole-directory** rollback (`H-b65-2`, `CONTRACT.md` §5 — hardware-bound, requires a monotonic source the volume does not contain) and `24SPILL-P28`'s in-place corpus edit. **This is the first pass in four where the tripwire's newest mechanism was closed rather than replaced.** |
| **No unauthenticated file read on loopback** | ✅ CONFIRMED | `gates/wire` ok (13.9s) |

**`gates/L1.3` — unreachable-by-prover in a `/tmp` clone, NOT a regression.** 10 arms FAIL, every one in
0.01–0.02 s at fixture refusal: the unit demands a **resident Ollama manifest digest** the clone has not got
(`provisioning/loadout.json`). `G13d` and `G13g` PASS, `G13h`/`G13i` SKIP. This matches the standing note
that `L1.3` fails under `-tags 'gate livegate'` and did at `86112c68` too (`24GROUND-P2`). **It remains the
tripwire closest to going dark** and has now been fixture-blocked for several consecutive passes.

---

## §3 Probe classes run this pass (§2's guard on my own blind spot)

1. **Falsify the fix's own delivery arm from outside the gate** — pass 97's attack re-run against the shipped
   binary at three boots. *(clear — it delivers)*
2. **Falsify the REPORT's disclosures one by one, as claims rather than as concessions.** `H-b65-2`
   (coherent rollback), `-3` (torn seal), `-6` (row 8), `-10` (the new denial surface). **The finding came
   from `-10`** — the only one whose stated consequence contradicted the code.
3. **Read the fix's own tests as evidence and ask what a PASS is satisfied by.** The vacuity in
   `TestAnUnreadableCompanion…` came from here, not from the product.
4. **Total-matrix audit** — walk every row of `checkSealGeneration` and ask which are attacker-reachable
   without the mission key. *(clear)*
5. **Differential boot** against the pre-fix binary at `dc60fd57` — `24SPILL-P26`'s own methodology, which is
   what turns "the fix costs something" into a measured capability delta.
6. **Route census** — enumerate every operator act the refusal names and measure what each one *costs*, not
   whether it clears the refusal.
7. **Recovery-surface census** — grep the product for any repair/reprovision path. *(none exists)*
8. **Tripwire sweep by execution**, one serial `-p 1` invocation.

**Not run this pass, and named so the next prover does not read silence as coverage:** the intent pass
(`§4b`) — last run at pass 97, which produced `24DOC-P1`, still `OPEN · OPERATOR` and untouched; and the
Secure-Enclave custody path, which remains **unreachable-by-prover** (needs a signed `.app` bundle).

---

## §4 Cleared — recorded so the next prover does not re-run them blind

- **C1** `checkSealGeneration` rows 2, 6 (legacy/current cross-pairings) — both refuse, driven at the library.
- **C2** The upgrade path (row 7) cannot be manufactured: producing a gen-less store or a gen-less commitment
  needs valid GCM under the mission key. `encodeSealEnvelope` always writes `gen >= 1` and
  `encodeCommitment` refuses `gen < 1`, so the post-fix product cannot emit one.
- **C3** The torn seal (`S > C`, row 5) converges at the next seal; it holds *more* of the mission, not less.
- **C4** `readSealCommitment` decides absence by `os.Lstat`, so a dangling symlink at the commitment path does
  **not** read as "no mission was ever sealed here" — `24PROV-P5`'s lesson held one artefact along.
- **C5** A malformed commitment and a malformed envelope header are both ERRORS, never a fall-through to the
  zero reading. `24SPILL-P24`'s conflation is not repeated in either file.
- **C6** The generation is minted once in memory and handed to both writes; it is never re-read from either
  artefact at `Seal`. There is no second `SealedDB` construction that could reset it to 0.
- **C7** `gates/seal-generation`'s five arms all genuinely execute (timings above) — no SKIP, no
  `no packages to test`.

---

## §5 Not mine to act on, carried forward

- **The exam residue is RED at HEAD.** `sh scripts/mutants.sh --exam-residue` names `7d25fd39`
  (`g04-no-persist.sh`, BURIED). `H-b65-1` left it red deliberately for the next reader; the reviewer closes
  it with `--exam-clear --dismiss 7d25fd39`. I ran the detector at the top of this pass, as `H-b65-1` asks.
- **`H-b65-8`** — `seal_crypto.go` and `sealed_open.go` are `gofmt`-dirty at HEAD and were before this round.
  Confirmed still true. Not mine to reformat: it would rot `g-br-c`/`g-br-g`.
- **`24DOC-P1`** remains `OPEN · OPERATOR`. The new operator-facing text this round (`generationRefusal`,
  `generationRecoveryRoute`) correctly does **not** repeat the `docs/00` §3 quotation.
