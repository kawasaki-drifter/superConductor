# AUDIT FINDINGS — out-of-loop prover pass 33

**HEAD:** `86fc62a` · **Date:** 2026-07-29 · **Delta since pass 32 (`fae69bf`):** 5 commits — the whole
24SEAL-P4 round (reviewer `bbf7e69`, builder `37f4261`/`fc79443`/`a22808c`/`86fc62a`).
**Toolchain:** Go 1.26.4 darwin/arm64, macOS 26.5.1, Apple Silicon. **Verdicts RUN, not READ** — every
number below was produced by executing code on this box.

---

## F1 — `LoadOrCreatePersistentKey` checks SE-residency on the branch that MINTS a key and not on the branch that REOPENS one. The shipping reopen path accepts an extractable software key and hands back an attacker-chosen DEK. (HIGH)

### Where

- `services/seal/seal_darwin.go:270-272` — the **find** branch: `if k := C.l23_persist_find(ctag, cgrp); C.l23_isnull(k) == 0 { return &PersistentKey{k}, nil }`. **No residency check.**
- `services/seal/seal_darwin.go:281-285` — the **create** branch, twelve lines below, which *does* check: `if C.l23_is_se_resident(k) != 1 { C.l23_release(k); return nil, ErrNotSEResident }`.
- `services/seal/seal_darwin.go:121-132` — `l23_persist_find`'s query constrains `kSecClass`, `kSecAttrApplicationTag`, `kSecAttrKeyType`, `kSecAttrAccessGroup`. It does **not** constrain `kSecAttrTokenID`, so an Enclave key and a software key with the same tag are indistinguishable to it.
- `services/seal/seal_darwin.go:306-328` — `UnsealDEKPersistent` carries `ErrUnsealTamper` and the new 24SEAL-P3 zero-length guard, but **no residency check** (unlike its wrap twin at `:291-294`).
- `cmd/scd/provision.go:36` then `:47` — the shipping consumer: load the key, then unwrap the `.dek` blob.

### The property claimed

`docs/00` §3, verbatim from the file this pass: *"**Crypto-shred zeroize.** The store is sealed under a
Secure-Enclave-held key. Destroying the key destroys the data — mathematically, not physically."*

And in the code's own words, `seal_darwin.go:186-188`: *"a wrapping key that is not Secure-Enclave-resident
(e.g. the v1 software P-256 impostor) must be REFUSED, never accepted and logged as SE."*

### The effect measured

Probe in a `/tmp` clone at `86fc62a`, **calling the shipping functions unmodified**, in one process, using
the product's own identifiers — tag `com.superconductor.mission-dek:pv33mission` (`provision.go:19`
`seCustodyTag` + `":"` + missionID) and access group `com.superconductor.app` (`provision.go:26`
`seCustodyGroup()`'s default). No Secure Enclave, no entitlement, no provisioning profile, no signing
identity, no network.

```
[adversary] planted a PERMANENT SOFTWARE P-256 key (no kSecAttrTokenID)
[adversary] wrapped a CHOSEN DEK abababababab… to it -> 113-byte .dek blob

── the SHIPPING path, unmodified ──
provision.go:36 LoadOrCreatePersistentKey -> err=<nil>, ACCEPTED
provision.go:47 UnsealDEKPersistent(.dek)  -> 32 bytes, err=<nil>
                 recovered DEK = abababababababababababababababababababababababababababababababab
                 == the adversary's chosen DEK? true

contrast: SealDEKPersistent          -> 0 bytes, err=l23seal: wrapping key is not Secure-Enclave-resident — REFUSED
```

The asymmetry is exact and it is the wrong way round: **the WRITE direction carries the refusal; the READ
direction, which is the one every restart of a provisioned mission takes, does not.**

Isolating the mechanism, with the product's own `l23_persist_find` query replayed verbatim:

```
PLANT: a PERMANENT SOFTWARE P-256 key now sits under the product's tag
FIND : RETURNED a key.  l23_is_se_resident = 0  (1=Enclave, 0=SOFTWARE)
EXTRACT: rc=1  private-key bytes exportable = 96
```

`EXTRACT` is the line that voids §3: the found key's **private part comes back as 96 bytes of raw
material**. A key you can copy is a key `DeletePersistentKey` cannot destroy. "Destroying the key destroys
the data" is false for any mission reopened under one, while the box reports itself sealed under Secure
Enclave custody throughout.

**Non-vacuity — the counterfactual.** Adding the create branch's own four lines to the find branch, and
changing nothing else, converts the fail-open into the refusal:

```
=== COUNTERFACTUAL: residency check added to the FIND branch ===
provision.go:36 LoadOrCreatePersistentKey -> err=l23seal: wrapping key is not Secure-Enclave-resident — REFUSED
```

So the probe measures the absence of that check and nothing else.

**Cleared in the same probe** (recorded so the next prover does not re-run them blind): the find query *does*
discriminate on access group — planting under the reserved `com.apple.token` returns **OSStatus -34018** and
the probe cannot proceed; `SealDEKPersistent`'s residency refusal **holds** (0 bytes, `ErrNotSEResident`);
`DeletePersistentKey`'s query removes the planted software key cleanly (`SecItemDelete -> 0`), so the *shred*
query is not the gap — the *load* is.

### Why the gate and its mutant both missed it (`docs/06` §0)

1. **The find branch is executed by nothing.** `grep` over `gates/` for `LoadOrCreatePersistentKey` returns
   four kinds of hit and not one of them reaches it: `g10_tripwire_membership_test.go:161` has the symbol in a
   *label string*; `g_l23k_shipped_seal_family_test.go` has it in a *failure message*; `g_l23m` names it only
   in a header comment; and `g_l23j_se_custody_test.go:158` genuinely calls it — but on an unbundled host with
   a probe tag that exists nowhere, so it takes the **create** branch and gets `ErrNoEntitlement`. `G-L23j`'s
   whole subject is that fall-back. **No gate has ever put a key under the tag first**, which is the only way
   to reach line 270.

2. **This round's new seam makes a software-backed `*PersistentKey` the normal fixture, which is exactly the
   shape under which the missing check is invisible.** `g_l23m_persistent_failclosed_test.go`'s
   `l23mSoftwareBackedPersistentKey` builds the shipping type around `seal.NewSoftwareKey()` and the gate is
   written around the premise that this is fine — the refusal is expected to live *inside* wrap. That premise
   is correct for `SealDEKPersistent` and it is precisely the belief that stops anyone asking *"can a real
   `*PersistentKey` ever come back software-backed from the loader?"* The seam is not wrong; it normalises the
   state the defect needs.

3. **The gate that polices the unreachability declaration hard-codes the blind spot.**
   `g_l23k_shipped_seal_family_test.go:129` — the text `G-L23k` prints when it reds — instructs the author to
   narrow the declaration to *"the POSITIVE wrap/unwrap round-trip and **LoadOrCreatePersistentKey's
   post-create residency check**"*. The justfile now prints exactly that, and `just tripwire` exits 0. But the
   loader has **two** branches. Naming the post-create check as the unreachable one silently asserts it is the
   only one, and the reachable branch — which has no check at all — is not merely unobserved, it has been
   written out of the sentence that enumerates what is unobserved. **This is the fourth occurrence of the
   declared-unreachable-but-actually-runs family** (24TRIP-P11 parked entries, 24SEAL-P4 executed block, and
   now the *narrowing* that discharged 24SEAL-P4), and the mechanism is the same each time: a capability
   statement accepted on its wording rather than measured.

4. **The nearest mutant deliberately steps over it.**
   `gates/L2.3/mutants/g-l23m-persistent-wrap-accepts-software-key.sh:38` states in its header that
   *"LoadOrCreatePersistentKey's post-create check must survive intact"* and asserts it at `:43`. Same shape
   as 24SEAL-P2's root cause: the author touched the line, protected it, and never asked who reds if the
   *other* branch never had one. A mutant certifies its own gate, and no gate owns the loader.

### Reachability and blast radius

**This is a live defect at HEAD, not a mutation.** Graded honestly, three tiers:

- **Certain, no adversary required — the create-time check protects only the first boot.** The residency
  refusal exists so a software impostor can never become the mission's wrapping key. It is enforced once, at
  mint. If a key of the wrong kind ever lands under that tag — a future change to `l23_persist_create`, a
  rollback to an older build, a host where SE creation degrades, a restore of a keychain from another
  machine — **every subsequent reopen accepts it silently, forever**, and the box goes on reporting SE
  custody. A transient defect becomes permanent state, and the one place that could detect it is the place
  that does not look.
- **Adversarial, requiring keychain-write in the access group plus `.dek` write.** On the packaged signed
  bundle the access group is entitlement-gated, so this is an attacker with code-signing parity or root
  keychain access — i.e. **exactly `docs/00` §1's stated design input, *"It can be captured; that is a design
  input, not an edge case."*** The measured result for that attacker is a mission opened under a DEK they
  chose.
- **Shipping-default weight.** `docs/00` §6 (operator-decided 2026-07-27): *"`-se-custody` becomes the DEFAULT
  and the PBKDF2 interim retires at packaging."* The un-checked branch is on the path that is becoming the
  default, and it carries §3.

**Not claimed:** I did not reach the positive round-trip under a real SE-resident persistent key (needs the
signed bundle — `-25308` measured previously and unchanged). Nothing here depends on it.

### The shape of the fix (a property for the reviewer, not code)

1. **A `*PersistentKey` handed to a caller is SE-resident on every path that produces one, not only on the
   path that creates one.** The loader's find branch is a path that produces one. Whether the check lands in
   the loader, or as a defence-in-depth residency assertion inside `UnsealDEKPersistent` to match the one its
   wrap twin already has, or by constraining `l23_persist_find`'s query with `kSecAttrTokenID`, is the
   builder's call — the property is that no route reaches an unwrap under a non-Enclave key.
2. **The gate must plant first.** The reason this survived is that no gate ever put a key under the tag before
   calling the loader. An observer that only ever hits the create branch cannot see the find branch, however
   many times it runs. **This is executable on an unbundled host in well under a second — I did it** — because
   planting a *software* key needs no entitlement, and the product's real access group
   `com.superconductor.app` accepts a plant on this host (only reserved groups like `com.apple.token` return
   `-34018`).
3. **The narrow unreachability declaration must name the branch, not the function.**
   `g_l23k_shipped_seal_family_test.go:129` and the justfile line it dictates should say *post-create* check
   **and** state that the find branch is reachable and observed — otherwise the correction for 24SEAL-P4
   re-creates 24SEAL-P4 one level down.

### GOTCHAS for whoever takes this, both measured

- **The fix ROTS an existing mutant, and it is the same file-wide-count rot the builder diagnosed twice this
  round.** `g-l23m-persistent-wrap-accepts-software-key.sh:43` asserts
  `[ "$(grep -cF 'l23_is_se_resident(k)' services/seal/seal_darwin.go)" = "1" ]`. Adding the check to the find
  branch makes that count **2**, and the mutant then aborts with
  `over-applied — LoadOrCreatePersistentKey's residency check was disturbed` — measured, mutant did not apply.
  **Guard POSITIONALLY, not by file-wide occurrence count.** That would be the *fourth* mutant rotted by this
  round's own work.
- **Two binaries touching one planted key trips a keychain ACL prompt and hangs headless.** Plant and probe in
  the **same process** or the gate blocks forever on a GUI dialog with no one to answer it.

---

## F2 — the reopen branch is selected by "`os.ReadFile` succeeded", so any non-`ENOENT` read error re-provisions and OVERWRITES the wrapped DEK. (MED)

### Where

`cmd/scd/provision.go:46` — `if blob, rerr := os.ReadFile(wrappedPath); rerr == nil {` … falling through at
`:55` to first-provision, which ends at `:67` with `os.WriteFile(wrappedPath, wrapped, 0o600)` **on the same
path**.

### The property claimed

`docs/00` §3: *"Capture-response is passive … the only wipe is operator-initiated zeroize behind the confirm
boundary. **No automatic trigger** — no duress, dead-man, or failed-auth auto-shred — because an unattended
appliance that can destroy its own data on a misread signal is a worse failure than…"*

### The effect measured

```
-rw-------  d.dek  (mode 0200)
os.ReadFile   -> 0 bytes, err=open d.dek: permission denied
=> falls through to FIRST-PROVISION branch, which ends in os.WriteFile on the same path
os.WriteFile  -> err=<nil>
```

`ReadFile` fails and `WriteFile` on the same path **succeeds**. The existing wrapped-DEK blob is replaced by
one wrapping a freshly generated random DEK. The SE key is unchanged, so nothing refuses; the *old* DEK is
simply gone, and the sealed store it protects is unreadable forever. `OpenSealed` at `:152` then fails and
the operator sees an error — **after** the destruction has already happened at `:67`.

That is an automatic, irreversible destruction of mission data triggered by a **read error**: precisely the
"misread signal" §3 rules out, arriving through a path nobody classified as a wipe.

### Why the gate and its mutant missed it

The distinction is between two `error` values that the code never distinguishes — `rerr == nil` conflates
*"no mission yet"* with *"there is a mission and I could not read it."* No gate constructs an unreadable-but-
writable `.dek`; `G-L23j`'s SE-custody gate exercises the **absence** of the key, not a failure to read the
blob. 24SEAL-P3, landed this round, hardened what happens *after* a successful read of a bad blob (zero
length) and left the branch **selection** untouched — a correct fix one step downstream of the conflation.

### Reachability and blast radius

Honestly narrow on the trigger, severe on the consequence. Mode `0200` is contrived; the *class* is not —
any `ReadFile` error that is not `ENOENT` reaches it (EIO on failing flash, an ACL, a dangling symlink at
`sealedPath + ".dek"`, fd exhaustion that clears between the two calls). The consequence in every case is
unrecoverable loss of a provisioned mission with no operator confirmation. Combined with the non-atomic write
at `:67` already tracked as `H-p3-atomic-write-unassigned`, the `.dek` blob is the least-defended object on
the SE-custody path.

### The shape of the fix (a property for the reviewer)

**Only "the file does not exist" means "first provision"; every other read outcome refuses.**
`errors.Is(rerr, fs.ErrNotExist)` is the discriminator, and the first-provision branch must additionally
refuse to write over a `wrappedPath` that already exists (`O_EXCL`) so that no read-side reasoning error can
reach a destructive write. Worth gating as: *given an existing but unreadable `.dek`, provision REFUSES and
the blob on disk is byte-identical afterwards.* The byte-identity half is the anti-vacuity — a gate that only
asserts the error would pass over a version that errors *after* overwriting.

---

## §3 TRIPWIRES — re-proven this pass

`just tripwire` → **exit 0**, deterministic subset GREEN, every line printing its own observed count.

| # | Tripwire | This pass |
|---|---|---|
| 1 | **The seal fails closed** | **SPLIT, and now genuinely better than last pass.** The shipping family's two refusals EXECUTED: `seal-persistent-custody-decision (§3 #1)` 1/1, `seal-persistent-fails-closed (§3 #1)` 3/3 — the 24SEAL-P4 remediation is real and I confirm it. The EPHEMERAL twins line printed `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared)` — **the screen was locked, the SEP would not issue a key**, and the recipe said so and refused to call it a pass, which is the correct behaviour. **But see F1: the family's LOADER is not covered by either line, and the round's narrow declaration names only its post-create half.** |
| 2 | **The sandbox denies network** | **unreachable-by-prover** (LIVE, `TestG12a`). Correctly parked. |
| 3 | **Provenance never launders** | Deterministic half GREEN (`TestG12g_SandboxProvenanceIsComputedOnly` 1/1, teeth `g12g-launder-measured`). Tier-swap half (`TestG13e`, LIVE) **unreachable-by-prover**, correctly parked. |
| 4 | **The record is append-only** | GREEN both halves — surface (`TestG22a`, teeth `g22a-add-delete-method`) and EFFECT (`TestG22g_RecordRefusesRawDML`, teeth `g22g-drop-triggers`), plus tamper-EVIDENT 5/5 and both reopen-carries lines 1/1. |
| 5 | **No unauthenticated file read on the loopback API** | GREEN (`TestGStoreI_TraversalTagFailsClosed` 1/1, teeth `gstorei-revert-traversal-guard`). |

**Staleness note:** tripwire #2 and the tier half of #3 remain unreachable-by-prover for many consecutive
passes. Per §3 that is itself standing information for Dave — the box has load-bearing properties no
automated pass can see. Unchanged this pass, not worsened.

### Suite state observed (context for F1, not findings)

- `go test -tags gate -count=1 -p 1 ./gates/...` — `TestG03c_RunnerAppliesMutantsAndAssertsRed` **RED**, on
  `g11-compile-the-seal-binary-elsewhere.sh: FAILED TO APPLY`. **This is the builder's own §5.1 rot, declared
  in `REPORT-24SEAL-P4-builder.md` at `86fc62a`** — I reproduce it, I do not report it as new. A03 red is the
  standing expected ledger.
- **F1 adds no redness to any of it.** HEAD carries the defect and the suite is green over it, which is the
  whole point.

---

## §4b — the intent pass

**Self-check first, per §4b.** I re-read `docs/00` §1–§3 **from the file** before judging anything. My working
summary and the file agreed; no prover self-drift to report this pass.

**F1 traces DIRECTLY to a `docs/00` product invariant** — §3's *"The store is sealed under a Secure-Enclave-held
key. Destroying the key destroys the data."* No chain, no scaffolding: the finding is that the box cannot
verify, at reopen, that the key is Secure-Enclave-held. **F2 traces DIRECTLY to §3's no-automatic-trigger
sentence.** Neither is a drift candidate; both are the design's own words not being true of the code.

**One observation, not a finding.** The 24SEAL saga (P2 → P4 → this) is on its fourth iteration of the same
structure: a claim about *what cannot be observed* is accepted on its wording, and the remediation for each
iteration authors the wording for the next. That is a healthy change log by §4b's test — every step is a
correction *toward* intent — and the gates are getting genuinely sharper each round (`G-L23m` is real
execution of a real safety control). I raise it only because the recurrence rate suggests the general
property worth gating is *"an unreachability claim is measured, not worded"*, of which 24SEAL-P4
fix-property (4) is one instance. **No OPERATOR-lane question this pass.**

---

## Probe classes run this pass

Logged per §2 so a future drop in coverage is visible rather than silent.

| Class | Ran | Result |
|---|---|---|
| C1 — **branch-asymmetry within one function** (does every path that produces a value enforce the same invariant?) | yes | **F1** |
| C2 — **product-API × OS-substrate seam** (Go wrapper × keychain query semantics) | yes | **F1** — the query does not constrain `kSecAttrTokenID` |
| C3 — **adversary-plants-state** (attacker supplies the state the product looks up, rather than the input it parses) | yes | **F1** — chosen DEK recovered |
| C4 — **counterfactual / non-vacuity** (add the missing control; does the probe flip?) | yes | flipped to `ErrNotSEResident` |
| C5 — **error-value conflation** (does the code distinguish "absent" from "unreadable"?) | yes | **F2** |
| C6 — **gate-coverage sweep** (does any gate *execute* the line, vs name it in a string?) | yes | 4 kinds of hit, 0 executions |
| C7 — **mutant-rot forecast for the fix I am proposing** | yes | 1 mutant will rot; measured; guard positionally |
| C8 — **tripwire execution** (§3, all five) | yes | 3 green, 2 unreachable-by-prover |
| C9 — **§4b intent trace from the frozen file** | yes | no drift, no operator question |
| C10 — **extractability of a found key** (is the crypto-shred premise true of what the loader returns?) | yes | 96 bytes exportable |

**Not run this pass, named so the gap is visible:** the positive SE round-trip (needs the signed bundle,
unchanged); anything on the LIVE sandbox/tier tripwires; the `24TRIP-P11` parked-entry family (last measured
pass 31); `F-vc-1`'s `just mutants` coverage lie (still OPEN, unchanged at HEAD, not re-measured).

**Probes torn down.** `/tmp/pv33` clone and all planted keychain items deleted (`SecItemDelete -> 0` in every
run); the live tree carries only this file and the two `OPEN-FINDINGS.md` rows.
