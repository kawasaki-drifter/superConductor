# AUDIT FINDINGS — prover pass 32 (out-of-loop)

**Date:** 2026-07-29 · **HEAD:** `fae69bf` · **Previous prover pass:** 31 at `6b56fcd` (logged `28a8435`)
**Toolchain:** Go 1.26.4 darwin/arm64 · just 1.55.1 · real Secure Enclave present · codesigning identity
present (`Apple Development: dave@davehill.org (DUQ6HW6GK5)`) · console session LOCKED throughout.
**Method:** all verdicts RUN, in throwaway clones `/tmp/pv32{,b,c,d}`; the live tree was never mutated
(`git status --short` at the end shows only the four pre-existing untracked `drive-unmanned-*.log` files and
`memory/24rec-p3-*.md`, exactly as at the start). Probes torn down.

**Delta since `6b56fcd`:** 5 commits — the 24SEAL-P2 round. `6661c23` (G-L23j + G-L23k), `3edbbef`
(G-L23k reads the justfile via `os.ReadFile`), `d58e2c2` (REVIEW), `ff5cec4` (builder: the unconditional
persistent-family declaration + `just gates -count=1`), `fae69bf` (REPORT + F-vc-1/F-vc-2).

This pass therefore targeted **the remediation for 24SEAL-P2**, from the one direction the round could not
take against itself: *the round now declares the shipping seal family unobservable — is that declaration
true?*

---

## F1 — `24SEAL-P4` (HIGH, REVIEWER lane) — the remediation closed 24SEAL-P2 by declaring the shipping seal family unobservable, and the declaration is FALSE: both of its fail-closed refusals execute on this host in 0.01 s

### Where

- `justfile:246-251` — the new unconditional `seal-persistent-family (§3 #1) … UNREACHABLE-PER-ROUND`
  declaration, specifically the claim on line 249.
- `gates/L2.3/g_l23k_shipped_seal_family_test.go:169-178` — `l23kNamedInAClaim`.
- `gates/D0/g06_tripwire_honesty_test.go:189-205` — `parkedCommands`, which starts at `isParkedHeading`.
- `gates/D0/g07_tripwire_observation_test.go:463-469` — the `UNREACHABLE` carve-out for hand-printed lines.
- `services/seal/seal_darwin.go:285` (`SealDEKPersistent` residency refusal), `:302`
  (`UnsealDEKPersistent` → `ErrUnsealTamper`) — the two refusals in question.
- `cmd/scd/provision.go:47,61` — the production callers.

### The property claimed

`justfile:249`, printed unconditionally to the operator every round:

> `Wrap/unwrap fail-closed for this family needs the SIGNED BUNDLE and cannot be observed on any host in the loop:`
> `measured — unsigned and plain-signed both give OSStatus -25308, and keychain-access-groups without a provisioning`
> `profile is AMFI SIGKILL 137 before main.`

and `G-L23k`'s own PASS line, which certifies that declaration as discharging the obligation:

> `G-L23k PASS: every seal function linked into the shipping scd binary is named by a tripwire claim`
> `(observed or declared unreachable): DeletePersistentKey, LoadOrCreatePersistentKey, SealDEKPersistent, UnsealDEKPersistent`

### The effect measured

**The claim is false for both fail-closed halves.** Probe compiled into package `seal` in `/tmp/pv32`,
constructing the *shipping* type `*PersistentKey` around a software P-256 key. No Secure Enclave key, no
keychain access group, no entitlement, no provisioning profile, no codesigning identity was used:

```
=== RUN   TestPV32_PersistentWrapRefusesSoftwareKey
    host: software key created, l23_is_se_resident=0 (0 = software impostor)
    SealDEKPersistent(software impostor) -> len(out)=0 err=l23seal: wrapping key is not Secure-Enclave-resident — REFUSED
--- PASS: TestPV32_PersistentWrapRefusesSoftwareKey (0.01s)

=== RUN   TestPV32_PersistentUnwrapFailsClosedOnTamper
    well-formed blob: 113 bytes
    control: honest blob unwrapped to 32 bytes
    UnsealDEKPersistent(TAMPERED) -> len=0 err=l23seal: sealed blob failed to unwrap — REFUSED (fail closed)
--- PASS: TestPV32_PersistentUnwrapFailsClosedOnTamper (0.01s)
ok  	superconductor/services/seal	0.363s
```

**Non-vacuity — pass 26's own M1 and M2, replayed against the remediation.** Both are genuine fail-open
mutations of the shipping path, and both are invisible to every gate in the tree.

**M1** — delete `SealDEKPersistent`'s SE-residency refusal (`seal_darwin.go:285`):

```
--- FAIL: TestPV32_PersistentWrapRefusesSoftwareKey (0.01s)
    SealDEKPersistent(software impostor) -> len(out)=113 err=<nil>
    SHIPPING WRAP PATH ACCEPTED A SOFTWARE IMPOSTOR: err=<nil> out=113 bytes

$ go test -tags gate -count=1 -p 1 ./gates/L2.3/
ok  	superconductor/gates/L2.3	9.599s          # <-- the whole post-remediation unit, GREEN

$ go test -tags gate -count=1 -p 1 -v -run 'TestG_L23j|TestG_L23k' ./gates/L2.3/
--- PASS: TestG_L23j_SECustodyNeverSilentlyDowngrades (3.69s)
--- PASS: TestG_L23k_RoundObservesTheShippedSealFamily (1.06s)
    G-L23k PASS: every seal function linked into the shipping scd binary is named by a tripwire claim
    (observed or declared unreachable): DeletePersistentKey, LoadOrCreatePersistentKey,
    SealDEKPersistent, UnsealDEKPersistent
```

`just tripwire` with M1 applied, i.e. what the operator sees while the shipping wrap path is accepting an
extractable software impostor:

```
  seal-persistent-family (§3 #1)      -> services/seal: LoadOrCreatePersistentKey, SealDEKPersistent,
                                         UnsealDEKPersistent, DeletePersistentKey  UNREACHABLE-PER-ROUND
                                         Wrap/unwrap fail-closed for this family needs the SIGNED BUNDLE
                                         and cannot be observed on any host in the loop: …

TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
```

**M2** — `UnsealDEKPersistent` returns the blob instead of `ErrUnsealTamper` (degrade-to-open,
`seal_darwin.go:302`), applied in a separate clone `/tmp/pv32b`:

```
--- FAIL: TestPV32_PersistentUnwrapFailsClosedOnTamper (0.01s)
    UnsealDEKPersistent(TAMPERED) -> len=113 err=<nil>
    SHIPPING UNWRAP PATH DID NOT FAIL CLOSED: err=<nil> out=113 bytes

$ go test -tags gate -count=1 -p 1 -run 'TestG_L23j|TestG_L23k' ./gates/L2.3/
ok  	superconductor/gates/L2.3	5.235s
```

### Why the gate and its mutant both missed it (`docs/06` §0)

Four structural reasons, all of which survive the remediation intact:

1. **`G-L23k`'s oracle is NAMING, not TRUTH.** `l23kNamedInAClaim` (`:169-178`) returns true when the line
   contains `"obs "` **or** the substring `UNREACHABLE`. The gate was authored against the *overclaim*
   direction — a green line naming symbols the binary does not contain — which it observes with real rigour
   (the linker, dead-code elimination, an anti-vacuity floor, a proven recipe bound). The *underclaim*
   direction is taken on trust. Its own header anticipates precisely this and then does not enforce it:
   *"Whether the persistent family CAN run in the loop is not this gate's business and must not be its
   escape hatch."* With `UNREACHABLE` accepted unconditionally, it is the escape hatch.
2. **The one gate that MEASURES unreachability cannot see this line.** `G0.6`'s `parkedCommands`
   (`g06:189-205`) locates `isParkedHeading` and scans forward from it. The new declaration is printed at
   `justfile:246`, deliberately **above** the parked heading — and the builder's reason is correct and
   should stand (*"an operator who reads 'seal-fails-closed (§3 #1) … 4/4' and stops has already been
   misled, and a correction they never reach is not one"*). It is outside `G0.6` a second way too: `G0.6`
   only collects entries containing `go test`, and this line carries none, also by design and also for a
   good reason (*"printing a command would be inventing a recovery procedure that does not exist"*). Two
   individually-correct decisions put the claim where nothing judges it.
3. **`G0.7` makes `UNREACHABLE` a universal unmeasured token.** `g07:463-469` is the only rule that looks at
   hand-printed lines in the executed block, and it says `UNREACHABLE` is the one thing such a line may
   honestly say. Honest *in form*. Nothing anywhere checks it is honest *in fact*.
4. **No mutant reaches it, for the reason 24SEAL-P2 already recorded.** The round's two new mutants
   (`g-l23j-se-custody-falls-back-to-pbkdf2`, `g-l23j-refusal-half-provisions`) mutate `cmd/scd`'s
   provisioning decision. Nothing mutates `services/seal`'s persistent refusals, because a mutant certifies
   its own gate and **no gate owns the persistent path** — the ownerless seam is unchanged.

**This is `24TRIP-P11`'s shape recurring one commit later, in the block `G0.6` does not scan.** 24TRIP-P11:
parked entries declared unreachable that run green here. 24SEAL-P4: an *executed-block* entry declared
unreachable that runs green here. The difference that matters is that this declaration was **authored by the
remediation for the finding it discharges** — which is also why I would not expect the round to have caught
it.

### Reachability / blast radius

**No current defect. HEAD's persistent refusals are correct — I measured both, and they hold.** The finding
is about what the round can see, and it is a strict *worsening* of 24SEAL-P2's state in one specific respect.

- **This is the shipping default.** `docs/00` line 109 (operator-decided 2026-07-27, quoted verbatim from
  the file this pass, not from memory): *"`-se-custody` becomes the DEFAULT and the PBKDF2 interim retires at
  packaging — the shipping default then delivers §3's crypto-shred promise."*
- **M1 is a genuine fail-open.** A software wrapping key is extractable, so `DeletePersistentKey` shreds
  nothing and `docs/00` §3 line 24 — *"The store is sealed under a Secure-Enclave-held key. Destroying the
  key destroys…"* — is void while the store still reports itself sealed. This is the v1 defect that L2.3
  exists for, on the family the linker keeps.
- **M2 is degrade-to-open on reopen**, via `cmd/scd/provision.go:47`.
- **Under 24SEAL-P2 the hole was undiscovered; under HEAD it is documented as impossible to close.** That is
  the specific regression. A reviewer, builder or future prover reading `justfile:249` is told, in the
  round's own voice and with the word "measured" attached, not to try. `docs/06` never-fired-vs-working,
  with a signpost pointing away from it.

**Scope honesty — what IS genuinely unreachable here.** One of the three refusals really is bundle-bound:
`LoadOrCreatePersistentKey`'s post-create residency check (`seal_darwin.go:275`) sits after
`l23_persist_create`, which returns OSStatus `-25308` on this host before the check is reached — measured
this pass, and consistent with `G-L23j`'s own probe (`create persistent SE key: OSStatus -25308`). So is the
*positive* path: wrap/unwrap under a real SE-resident persistent key. **The declaration collapses the
positive path and the fail-closed refusals into one "cannot be observed", and the collapse falls on the
safety-control side.**

### Shape of the fix — properties, for the reviewer to gate

1. The **persistent** wrap path REFUSES a non-SE-resident wrapping key, observed by EXECUTION, every
   deterministic round — the property `G-L23a` already observes on the ephemeral twin, moved onto the family
   the linker actually keeps.
2. The **persistent** unwrap path fails closed on a tampered/foreign blob, same standard.
3. Whatever remains genuinely unreachable is declared **narrowly** — the positive path and
   `LoadOrCreatePersistentKey`'s post-create residency check — never the family wholesale.
4. **An `UNREACHABLE` claim printed in the EXECUTED block must be measured, not accepted on the word.**
   Either `G0.6`'s judgement extends above the parked heading to any hand-printed unreachability claim, or
   `G-L23k` stops treating the token as discharge. This is 24TRIP-P11's fix-property (1) applied to the other
   block, and whether it is the same unit is the reviewer's call.

**Cost, measured, so this cannot be deferred on proportionality.** Built and certified in `/tmp/pv32d`. The
seam is three lines and needs **no cgo import** (the field type is inferred):

```go
//go:build darwin && cgo
package seal
func PersistentFromEphemeralForTest(e *EphemeralKey) *PersistentKey { return &PersistentKey{k: e.k} }
```

With that, an ordinary cross-package gate in `gates/L2.3` using the already-exported `seal.NewSoftwareKey()`:

```
=== BASELINE (HEAD, unmutated) ===
    SealDEKPersistent(software impostor) -> 0 bytes, err=l23seal: wrapping key is not Secure-Enclave-resident — REFUSED
--- PASS: TestPV32_ShippingWrapPathRefusesSoftwareKey (0.01s)

=== M1 APPLIED ===
    SealDEKPersistent(software impostor) -> 113 bytes, err=<nil>
--- FAIL: TestPV32_ShippingWrapPathRefusesSoftwareKey (0.01s)
```

Two notes for whoever authors it, both measured this pass so the cost is stated rather than discovered:

- **cgo is NOT permitted in `_test.go` files** — `use of cgo in test /tmp/pv32/services/seal/pv32_helper_test.go
  not supported`. The seam must be a normal `.go` file. The helper above sidesteps this entirely by not
  importing `C`.
- **A test-only exported seam costs one A03 dead-wire row** (floor 13 → 14) — the same trade
  `MakeOrphanScratchForTest` already carries. A declared cost, not an objection.

### Secondary, folded in here rather than raised as its own row

**`G-L23k`'s symbol filter is blind to methods.** `l23kSymRE` requires `services/seal\.([A-Z][A-Za-z0-9_]*)$`,
so `superconductor/services/seal.(*PersistentKey).Close` — a `T` symbol genuinely linked into the shipping
`scd` at `0x10047d430`, measured — is not in the "shipped seal family" the gate enumerates. Not §3-load-bearing
today (`Close` releases a handle; it does not shred). It is the same blindspot the A03 ledger has
(`a03-method-blindspot`), so it will recur. Worth closing when the reviewer next touches the gate.

---

## Cleared this pass — probes that did NOT escape containment

Recorded so the next prover does not re-run them blind.

- **C1 — `G-L23j` is honest about its own scope.** Its control half is genuinely non-vacuous (the no-flag
  invocation serves, and the refusal branch asserts `address`/`token` absent — no half-provisioning, the
  24SRES-P1 shape). Under both M1 and M2 it PASSed, which is *correct*: those mutations are in
  `services/seal`, not the `-se-custody` decision `G-L23j` observes. It does not overclaim, and
  `justfile:252-254` is careful to say it is not counted by the tripwire target. `G-L23j` is not the defect.
- **C2 — `G-L23k`'s recipe bound holds.** Its own over-scan self-check (`go test ./...` must not appear in
  the extracted body) passed; 24TRIP-P11's heading-to-EOF mis-bounding is *not* repeated here.
- **C3 — `G-L23k`'s `os.ReadFile` cache fix works.** I could not produce a cached-green over an edited
  justfile.
- **C4 — A03 floor is 13 at HEAD**, unchanged, re-measured in a clean clone.
- **C5 — cgo in a `_test.go`** — refused by the toolchain (see F1). Do not re-attempt.
- **C6 — `LoadOrCreatePersistentKey`'s post-create residency check is genuinely unreachable here** —
  OSStatus `-25308` short-circuits before it. One of the three refusals really is bundle-bound.

## §3 tripwires — all five checked by execution this pass

| # | Tripwire | Verdict |
|---|---|---|
| 1 | **The seal fails closed** | **GREEN, and more strongly than any prior pass.** The *shipping* (persistent) family was proven this pass, not just the ephemeral twins: `SealDEKPersistent` refuses a non-SE-resident key (`ErrNotSEResident`, 0 bytes) and `UnsealDEKPersistent` fails closed on a tampered blob (`ErrUnsealTamper`, 0 bytes) with a passing honest-blob control (32 bytes). The **ephemeral** family (`TestG_L23{a,b,c,d}`) was UNREACHABLE this round — 1 ran, 3 skipped: the console session was locked and the SEP will not issue a key. The recipe named that reason correctly. |
| 2 | **The sandbox denies network** | GREEN by enforcement. `TestG12a_NetworkDeniedByEnforcement`, `ok 0.377s`, in a bare `/tmp` clone with no setup. |
| 3 | **Provenance never launders** | GREEN on the box. `TestG13e`, `ok 1.969s`. NOTE: it FAILS in a bare clone even with `provisioning/loadout.json` copied in — it reads `~/.ollama/models` for the manifest digest. Host-bound, not clone-portable. |
| 4 | **The record is append-only** | GREEN. `TestG22g_RecordRefusesRawDML`, `ok 0.210s`, fresh clone; the surface half `TestG22a` green in the same round. |
| 5 | **No unauthenticated file read on the loopback API** | GREEN. `TestGStoreI_TraversalTagFailsClosed`, `ok 0.180s`, fresh clone. |

None unreachable-by-prover this pass.

## Probe classes run this pass

Named so that a future drop in findings is visible as a drop in *coverage*, not read as soundness.

1. **Declared-unreachability falsification** — take every "cannot be observed" claim in the tree and try to
   observe it. New class this pass; it produced F1. The natural successor to 24TRIP-P11's parked-but-green
   class, aimed at the block `G0.6` does not scan.
2. **Historic-mutation replay against a remediation** — re-apply a prior pass's measured mutations (26's M1
   and M2) to the *fix*, to test whether it closed what the finding named rather than what was convenient.
3. **Cost-of-fix constructive probe** — build the cheapest gate that would have caught it and certify it
   green-at-HEAD / red-under-mutation, so the finding cannot be deferred on proportionality grounds. New
   class; worth keeping, given 24SEAL-P2 was deferred twice.
4. **Type-boundary probe** — can a foreign package construct a shipping type around a hostile handle?
   (unexported cgo field, cross-file `C.SecKeyRef` unification, cgo-in-test restriction.)
5. **Linker-oracle extension** — take the reviewer's own oracle and push it past where they stopped
   (methods, other packages).
6. **§3 tripwire execution** — all five, above.

**Not run this pass**, so the gap is on the record: no ingest/record-path probes, no loopback/API surface
probes beyond tripwire #5, no seam probes outside the seal.

## §4b — intent

**Not run as a full pass this cycle** (§4b is explicitly slower-cadence, and pass 31 ran it four commits ago,
producing `24META-P1`). Two things are worth recording anyway:

- **I re-read the two `docs/00` sentences this finding leans on, from the file, before citing them** — §3
  line 24 (crypto-shred) and line 109 (the 2026-07-27 `-se-custody`-becomes-default decision). Both match
  what I would have said from memory. **No drift detected in my own summary this pass.**
- **`24META-P1` is partially self-answering, and I am recording that rather than re-raising it.** Pass 31's
  question was whether the loop had settled into instrument work while the expensive product hole waited.
  The five commits since are the *product* hole: the seal. `git diff 6b56fcd..HEAD` touches `services/seal`'s
  consumers and `cmd/scd`'s gate, not `gates/D0`. The loop went where the question pointed. F1 says the
  remediation stopped one step short of the effect — that is an ordinary local falsification, not evidence of
  drift, and I am not opening a second operator row on it. `24META-P1` remains Dave's to close.
