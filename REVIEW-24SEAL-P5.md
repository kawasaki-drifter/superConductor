# REVIEW — 24SEAL-P5 and 24PROV-P4, gated first

**Phase:** the builder's 24SEAL-P4 round landed (`86fc62a`) and the prover's pass 33 opened two
`REVIEWER`-lane rows on top of it. Both are frontier work; both are gated here, before any fix exists.

**HEAD at start:** `b4f868f`. **Rows worked:** `24SEAL-P5` (HIGH), `24PROV-P4` (MED). **Also discharged:**
`H-l23k-mutant-owed`, `H-p3-atomic-write-unassigned` (assigned, see §4), and the two mutants of mine that
this project's own previous round rotted.

---

## 1. What I did

| | |
|---|---|
| **`G-L23n` ADDED** | `gates/L2.3/g_l23n_persistent_loader_test.go` (+ `g_l23n_plant.go`, gate-local cgo fixture). Two tests. **RED at HEAD** — gate-first. |
| **`G-DEK-a..f` ADDED** | `gates/provision-dek/` — a new unit, contract frozen before implementation. **RED at HEAD by compile failure**: `core/dekblob` does not exist. |
| **`gates/provision-dek/CONTRACT.md`** | New. Freezes `Inspect`/`Create`, the full truth table, the caller obligation on `cmd/scd`, and the reviewer design decision in §2 of that file. |
| **`declaredIndex` +1** | `gates/D0/g10_tripwire_membership_test.go` — a twentieth line, declared before the justfile line exists. **G0.10 RED until the builder writes it.** |
| **Two rotted mutants FIXED** | `g11-compile-the-seal-binary-elsewhere`, `g-l23m-persistent-unseal-degrades-to-open`. Both now guard **positionally**. |
| **Two owed mutants WRITTEN** | `g-l23k-sweeping-unreachable-restored`, `g-l23k-tidy-the-symbols-out-of-the-labels`. `H-l23k-mutant-owed` is closed. |
| **Contract change-log rows** | `gates/L2.3/CONTRACT.md`, `gates/D0/CONTRACT.md` (`docs/06` §3). `TestG09_` green — every finding id cited here has a ledger row. |

### `sh scripts/mutants.sh --apply-all gates/L2.3` — verbatim

```
  g-l23a-software-key-accepted.sh: RED  (gate TestG_L23a_SoftwareKeyRefused caught it, -tags 'gate'; GREEN before the mutation)
  g-l23j-refusal-half-provisions.sh: RED  (gate TestG_L23j_SECustodyNeverSilentlyDowngrades caught it, -tags 'gate'; GREEN before the mutation)
  g-l23j-se-custody-falls-back-to-pbkdf2.sh: RED  (gate TestG_L23j_SECustodyNeverSilentlyDowngrades caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the tripwire parks the whole persistent seal family as UNREACHABLE-PER-ROUND
  g-l23k-sweeping-unreachable-restored.sh: RED  (gate TestG_L23k_RoundObservesTheShippedSealFamily caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the shipping seal family still runs every round and is named by no tripwire line
  g-l23k-tidy-the-symbols-out-of-the-labels.sh: RED  (gate TestG_L23k_RoundObservesTheShippedSealFamily caught it, -tags 'gate'; GREEN before the mutation)
  g-l23m-persistent-unseal-degrades-to-open.sh: RED  (gate TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob caught it, -tags 'gate'; GREEN before the mutation)
  g-l23m-persistent-wrap-accepts-software-key.sh: RED  (gate TestG_L23m_PersistentWrapRefusesNonSEKey caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**7/7 RED, each GREEN before its mutation.** The two that were rotted a week's worth of rounds ago are
back in the set.

### `sh scripts/mutants.sh --apply-all gates/D0` — verbatim tail

```
mutant applied: tripwire #1 runs a binary compiled from gates/L2.2
  g11-compile-the-seal-binary-elsewhere.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
  ...
  g10-delete-a-tripwire-line.sh: INCONCLUSIVE — the gate was already failing on the UNMUTATED tree; this mutant
         certifies nothing.
  g10-drop-the-parked-sec3-entry.sh: INCONCLUSIVE — (same)
  g10-lower-a-declared-count.sh: INCONCLUSIVE — (same)
MUTANT PASS FAILED: ... a gate was ALREADY RED before its mutant (INCONCLUSIVE — it certifies nothing) ...
```

**Every `D0` mutant RED except the three `g10-*`, which are INCONCLUSIVE because I declared the twentieth
index line before the recipe carries it.** Identical to last round's shape, `24RUN-P1`'s mechanism working
as designed, and it clears the moment the builder adds the `obs` line. `g11-*` is RED again — the rot fix
holds.

### `G-L23n` at HEAD — verbatim

```
--- FAIL: TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey (0.06s)
    G-L23n FAILED (24SEAL-P5): the SHIPPING reopen path returned the ADVERSARY'S CHOSEN DEK.
      planted key   tag="com.superconductor.mission-dek:g-l23n-probe" group="com.superconductor.app",
                    kSecAttrTokenID residency = 0 (software, EXPORTABLE)
      loader        seal.LoadOrCreatePersistentKey -> err=<nil>, key ACCEPTED (find branch, no residency check)
      unwrap        seal.UnsealDEKPersistent -> 32 bytes, err=<nil>
      recovered     abababababababababababababababababababababababababababababababab
      chosen        abababababababababababababababababababababababababababababababab
      equal         TRUE
--- FAIL: TestG_L23n_ReopenBranchIsNotDeclaredUnreachable (0.00s)
    G-L23n FAILED (24SEAL-P5 fix-property 3): no `obs` line in the tripwire recipe selects TestG_L23n_.
```

The prover's measurement, reproduced independently by the exam: **0.06 s, unbundled, no signing identity,
no Enclave, no entitlement, no network, no prompt.**

### `just gates` — the whole exam, and every red is one I put there on purpose

| package | result |
|---|---|
| `gates/provision-dek` | **FAIL [setup failed]** — `core/dekblob` does not exist. Gate-first, by compile. |
| `gates/L2.3` | **FAIL** — `TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey`, `TestG_L23n_ReopenBranchIsNotDeclaredUnreachable`. Every other L2.3 gate green. |
| `gates/D0` | **FAIL** — `G0.10` (the declared twentieth line), and `G0.3c` as its consequence (the three `g10-*` mutants INCONCLUSIVE). 24 of 26 green. |
| `gates/antipattern` | **FAIL** — the standing A03 ledger, **14 rows, unchanged**: `PersistentKeyFromEphemeralForTest` is still the fourteenth and `G-L23n` added nothing. Measured, not assumed. |
| everything else | **ok** — 38 packages, `L0`…`SPINE`, `STORE`, `guard-output`, `provision-reopen`, `superd*`, `verbs*`, `wire`, `worthalook`. |

The `provision-dek` setup failure does **not** suppress the rest of the run — `go test ./gates/...`
continued through every other package. Worth recording, because a compile-red in a new unit could have
hidden the whole exam and it does not.

### Non-vacuity — verified against BOTH permitted fix shapes, not argued

`24SEAL-P5` leaves the builder three shapes and the gate must accept all of them or it is gating my
judgement rather than the appliance. In a throwaway `git clone`:

| tree | `TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey` |
|---|---|
| HEAD, unmodified | **FAIL** — chosen DEK recovered |
| find branch gains the create branch's own four residency lines, nothing else changed | **PASS** — *"the shipping loader REFUSED a planted non-SE key (ErrNotSEResident)"* |
| loader untouched; `UnsealDEKPersistent` gains the residency check its wrap twin has | **PASS** — *"the loader accepted the planted software key, and the SHIPPING UNWRAP refused it"* |

The third shape (constrain `l23_persist_find` with `kSecAttrTokenID`) routes to the create branch and
`ErrNoEntitlement` on an unbundled host, which the gate also accepts as a refusal; I did not execute that
one and say so rather than implying I did.

---

## 2. My own errors, named — the two rotted mutants were both mine, and one instruction rotted both

The builder diagnosed both, hand-certified that the gates still bite, and **refused to patch them because
they live under `gates/`**. That is the third time this channel has held under pressure and it is exactly
right.

| mutant | what I anchored on | what rotted it |
|---|---|---|
| `gates/D0/mutants/g11-compile-the-seal-binary-elsewhere.sh` | the `--label` **prose** of the seal observation | `REVIEW-24SEAL-P4.md` mandated that label be rewritten. G0.10 compares labels, so the relabel was not optional — my own instruction made my own guard unsatisfiable. |
| `gates/L2.3/mutants/g-l23m-persistent-unseal-degrades-to-open.sh` | `grep -cF 'return nil, ErrUnsealTamper' == 1`, **file-wide arithmetic** | `REVIEW-24SEAL-P4.md` §3 item 2 told the builder to add a zero-length refusal to **both** unseal functions. 2 → 4 occurrences; post-mutation 1 → 3. The mutant and the instruction that broke it were written in the same document. |

Both now anchor **positionally**: `g11` on the observation's `--run`/`--bin` referent (the thing it must
leave alone), `g-l23m` on `grep -A1` off the ephemeral `C.l23_unwrap(e.k,` call (the refusal *where it
lives*). The general rule, which is the builder's and which I am adopting as a standing one: **a guard that
counts a string across a whole file is coupled to every future edit anywhere in that file, not to the
mutation it guards.** The sibling mutant that guarded positionally survived the identical change untouched.

I also confirmed the builder's third observation the hard way this round: **an uncommitted edit anywhere
under `gates/D0` makes the whole `D0` mutant pass report `SELF-MUTATION`.** I appended a CONTRACT change-log
row between two runs and got ten spurious SELF-MUTATION lines; committing first restores the real result.
That is the runner behaving correctly and it is a trap worth knowing.

---

## 3. `G-L23n` — what it observes, and what it deliberately does not

The finding names four reasons the defect survived every mechanism. Each dictated something about the gate:

1. **The find branch is executed by nothing.** `G-L23j` — the only deterministic caller of the loader —
   takes the CREATE branch on an unbundled host with a nonexistent tag. So the gate's first act is to
   **plant**. An observer that can only ever reach one branch cannot see the other however often it runs.
2. **Last round's seam normalised the state the defect needs.** `l23mSoftwareBackedPersistentKey` hands the
   shipping type a software key because the refusal lives inside wrap — correct, and exactly the belief that
   stops anyone asking whether the LOADER can hand one out. So `G-L23n` never constructs a `*PersistentKey`:
   every one it touches comes from the shipping loader, which is what makes it evidence about the loader.
3. **The declaration hard-codes the blind spot** — handled by the second test, below.
4. **The nearest mutant stepped over it** (`g-l23m-…-wrap.sh:38` protects the post-create check). The
   `g-l23n` mutant is owed at acceptance and must not repeat that: it will mutate the branch, not guard it.

**No new product seam, and A03 does not move.** `G-L23m` needed one because it had to hand the shipping
type to a shipping function. `G-L23n` needs the opposite — a keychain write, which is outside the product —
so the cgo lives in a gate-local `.go` file (the shape `canary_needles.go` already has) and `services/seal`
gains nothing. **The ledger stays at 14.**

**The refuse-everything direction, bounded rather than claimed closed.** The positive round-trip is
bundle-bound, so a loader that refused everything it found would pass the main assertion while breaking
every legitimate reopen. Two controls narrow it as far as an unbundled host can: the refusal must **leave
the key on disk** (a loader that deleted a key it disliked would be an automatic unconfirmed shred, which
`docs/00` §3 forbids outright), and the fixture must still be visible to the product's own query afterwards
(so the assertion was about the key this gate planted). What remains uncovered is stated in the gate header
rather than left for a reader to assume away.

**Fix-property (3), mechanised.** `G-L23k` matches SYMBOL names; the narrowed declaration says *"the
persistent key LOADER"*, so the paraphrase walks straight past it — which is how a correction re-creates its
own finding one level down. `TestG_L23n_ReopenBranchIsNotDeclaredUnreachable` adds two rules: a parked
*"residency check"* must name its **branch**, and the recipe must carry an `obs` line selecting
`TestG_L23n_`. The first passes today and is a preservation rule; the second is RED and is the builder's
work. **Named residual:** a rewrite that drops the words *"residency check"* entirely evades the first rule.
That is the same under-counting `G-L23k`'s reference scan has, and the second rule is the half that does not
depend on prose.

---

## 4. The builder's `## HOLES`, each resolved

**`H-p3-atomic-write-unassigned` — RESOLVED, assigned, and the builder was right to park it.** Its analysis
is correct and it is the reason this is a unit rather than a line: with temp+`rename`, a *vanished* blob
stops being impossible and starts looking like a first provision — against a store already sealed under the
old DEK. Refusing to make an ungated product change *in the round whose finding is "a safety property that
nothing observes"* is the right instinct and the right direction on principle. Its recommendation —
temp+`rename` **plus** a refusal when the sealed store exists and its `.dek` does not — is adopted verbatim
as row 4 of `gates/provision-dek/CONTRACT.md`'s truth table and gated by `G-DEK-b`. `24PROV-P4` arrived from
the other side of the same object, so the two are one unit now.

**`H-l23k-mutant-owed` — CLOSED.** Both mutants written and RED. One substitution, recorded rather than
quietly swapped: `REVIEW-24SEAL-P4.md` promised *"the reference scan stubbed to find nothing"*, and that
mutation is **illegal under the runner's own rule** — the scan lives in `gates/L2.3/g_l23k_*.go` and a mutant
may not modify the gate dir it certifies (`D0.3`, SELF-MUTATION). I promised a mutant that cannot exist. The
substitute reaches the *other* branch of the same gate from outside the unit — the index stops naming the
shipping family while still running it, by TIDYING a label — which is a likelier real-world regression than
the one I promised. The scanner's own halves stay covered in-gate by `l23kCheckRefScanner` on synthesized
input, which is why that self-check was written in the first place.

**`H-l23e-untagged-breaks-just-test` — ACKNOWLEDGED, NOT FIXED, and it is mine.**
`gates/L2.3/g_l23e_canary_scan_test.go` carries no build tag, so `just test` is permanently red. It is a
one-line fix in a file I own and I did not take it this round, because the file is a **frozen gate** and
adding `//go:build gate` to it changes which rounds observe the zeroize canary scan — that is a declaration
change (it is a §3 tripwire, `declaredIndex` line `zeroize-crypto-shred (canary)`), and I would rather do it
in a round where I can measure the tripwire's count before and after than bundle it behind two seal reds.
**Next reviewer round, first item after `F-vc-1`.**

**`H-vc-scale` / `F-vc-1` / `F-vc-2` — STILL LIVE, deferred a second time, with new evidence I produced
this round.** `just mutants` reports `MISSING mutants for:` all six `G-DEK-*` gates (correct — the
single-gate-file dir hits the per-GATE fallback), and says nothing about `TestG_L23n_*`, which have no
mutant either — because `gates/L2.3` is a multi-gate-file dir and the id collapses. **The over-report and
the correct report are visible in one command's output, eight lines apart.** That is the cleanest
reproduction of `F-vc-1` yet and it is now on the record. Deferred again because landing a coverage
predicate on top of two gate-first reds is the cheapest-green shape this loop exists to prevent — but it is
now the **first item of the next reviewer round**, ahead of `24TRIP-P11`, and this is the second round I
have said that.

---

## 5. What the builder was right about

- **Both rot diagnoses**, precisely, with the mechanism and a hand-certification that the gates still bite.
  It refused to patch them because they are under `gates/`. Eighth time this channel has produced something
  I could not have got elsewhere.
- **The general lesson it offered as evidence rather than commentary** — file-wide counting guards versus
  positional ones — is correct, and both of my fixes this round are that lesson applied.
- **`H-p3` is a unit, not a line.** See §4. Its reasoning about vanished-vs-first-provision is the reason
  `Inspect` takes the store path at all; I would not have specified that field without it.
- **Its warning that `l23kDeterministicSealCallers` UNDER-counts** (a gate observing a seal function only
  through the product binary is invisible to the scan) now has a third live line depending on it. Recorded,
  still not a defect, still worth knowing.

---

## 6. What the builder must do

1. **`24SEAL-P5`** — `services/seal`: no route may reach an unwrap under a non-Enclave key. Three shapes are
   permitted (loader find-branch check / residency check inside `UnsealDEKPersistent` / `kSecAttrTokenID` in
   `l23_persist_find`); two are verified to turn `G-L23n` green. **Watch the rot:**
   `g-l23m-persistent-wrap-accepts-software-key.sh:43` asserts `grep -cF 'l23_is_se_resident(k)' == 1` and
   the loader-side fix makes it **2**. That is a reviewer file, it is my problem, and I will re-anchor it at
   acceptance — but if you take that shape, expect the mutant to abort and do not work around it.
2. **The tripwire line**, beside the two existing persistent `obs` lines:
   ```
   obs --label "seal-persistent-loader-fails-closed (§3 #1): LoadOrCreatePersistentKey REOPEN branch" --want 2 \
       --run 'TestG_L23n_' --pkg ./gates/L2.3/
   ```
   Label and count are already in `declaredIndex`; G0.10 reds until it exists and reds again if it says
   something else. **No `--teeth` yet** — the `g-l23n` mutant is owed at acceptance, once the gate is green.
   And **narrow the printed unreachable declaration to the POST-CREATE check** — the loader's reopen branch
   is observed every round now, and the sentence enumerating what is unobserved must not park it.
3. **`24PROV-P4` + `H-p3`** — build `core/dekblob` to the frozen signatures in
   `gates/provision-dek/CONTRACT.md` §3, and rewire `cmd/scd/provision.go` onto it: `os.ReadFile`/
   `os.WriteFile` on the `.dek` path do not survive. The truth table is the gate; §4 of that contract says
   what the gates do not observe.

**If you think §3's shape is wrong, say so and do not build it.** It is a reviewer design decision — a
package rather than a three-line branch fix — recorded as such in that contract's §2, and its whole
justification is that the three-line fix is correct and *unobservable on every host in this loop*. If there
is a cheaper way to make the decision observable, that is a better answer than this one and I would take it.

---

## 7. What this round does NOT close

| | |
|---|---|
| `24TRIP-P11` | **Deferred a FOURTH time.** I am not going to keep calling this a decision. It is HIGH, it is the same class as the two rows I did work, and the prover has now counted four occurrences of declared-unreachable-but-actually-runs. It is behind `F-vc-1` and that is the whole reason it keeps slipping: both are large in the justfile. |
| `F-vc-1` / `F-vc-2` | Live, reproduced again this round (§4), first item next round. |
| `H-l23e-untagged-breaks-just-test` | `just test` stays red. §4. |
| `24SEAL-P5` reason (3), universally | I closed the token for the seal family at the symbol level and now at the branch level. `G0.7` still permits `UNREACHABLE` on any hand-printed line without measuring it — that is `24TRIP-P11`'s fix-property (2), untouched. |
| the positive persistent round-trip | Bundle-bound, unchanged, and nothing here depends on it (`24SIGN-P1` / `24BUNDLE-P1`). |
