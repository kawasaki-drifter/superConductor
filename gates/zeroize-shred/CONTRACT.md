# CONTRACT — `core/cryptoshred`: the ONE irreversible act reports what it OBSERVED

**Authored by the reviewer, 2026-07-29, BEFORE any implementation exists.** OPEN-FINDINGS `24ZERO-P2`
(HIGH, prover pass 34). Nothing in this document restates `docs/`; it references it.

---

## 1. The defect this unit exists for

`cmd/scd/provision.go:149-153`:

```go
keyShred = func() error {
    shred()                     // the SE-key delete. Its error was ALREADY discarded at provision.go:58
    _ = os.Remove(wrappedPath)  // the wrapped-DEK blob. Discarded here.
    return nil                  // unconditional
}
```

`/v1/operator/zeroize` answers `200 {"zeroized":true}` on the strength of that `return nil`. **The one
irreversible act on the box reports success without ever checking that it happened.**

Both halves fail independently, and both were **MEASURED on this box** (prover pass 34):

| half | how it fails | what the operator is told |
|---|---|---|
| SE key | `LoadOrCreatePersistentKey` → OSStatus **`-25308`** (`errSecInteractionNotAllowed`) — the status a **locked data-protection keychain** returns, i.e. exactly the state a captured box is in when the operator fires zeroize. `DeletePersistentKey` returns a real error for anything but `0`/`-25300`; `com.apple.token` → `-34018`. | `{"zeroized":true}` |
| wrapped blob | `os.Remove` on a non-unlinkable directory → `EACCES`, `blob still present: True 7`. | `{"zeroized":true}` |

`sealed.Zeroize()` still scrubs the plaintext, so the box *looks* shredded while the SE key survives and
the mission stays fully recoverable. `docs/00` §3 — *"destroying the key destroys the data — mathematically,
not physically"* — and the code's own words (`main.go:207`, *"the COMPLETE crypto-shred"*; `provision.go:145`,
*"a GENUINE crypto-shred"*) are the claim this makes false.

**Why nothing sees it, all three measured by the prover:**

1. A planted `panic()` as the first statement of `keyShred` left the full suite's verdict set
   **byte-identical** to baseline across 38 gate dirs. **No gate executes this closure.**
2. The one gate that claims to — `gates/operator-runtime`, *"the runtime zeroize trigger fires the
   crypto-shred"* — boots `scd` **without `-se-custody`**, i.e. PBKDF2 mode where `keyShred` is nil. It
   passed green with the panic still planted, and it has no runnable mutant (`24MUT-P4`).
3. A04, the project's own fake-control detector — whose docstring cites *a thermal actuator that swallowed
   every error* — scans only `justfile`, `.pre-commit-config.yaml` and `scripts/` for `|| true`. **The
   identical antipattern written in Go is outside its scan domain entirely.**

Reachable on the **shipping default**: `docs/00` §6 makes `-se-custody` the default, and `G-L23j` exists
because of it.

---

## 2. Why this is a package, and why the observer must be on the composition

**A reviewer design decision, recorded so it can be contested** — the same call as
`gates/provision-dek/CONTRACT.md` §2, made for the same reason and now with a measurement behind it.

The obvious fix is to give `keyShred` an error variable and return it. That is correct and **unobservable**:
it lives in an unexported closure in `package main`, which no gate can import, on a path that needs a signed
bundle to reach. It would join the set of findings whose remediation is believed rather than measured — and
this exact composition has already demonstrated that a believed remediation here survives a `panic()`.

`24ZERO-P2` fix property (4) says it in terms: *the observer must be on the composition, not the leaf.*
`seal.DeletePersistentKey` is gated in isolation on hardware; what is gated by nothing is
`keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handler`. So the composition moves into a package the gates can
import, and the failing sub-operation becomes an argument rather than a hardware state.

The decision this package makes is **pure "did the thing I was told to destroy stop being there"** — no
crypto, no keychain, no privilege. It is deterministically observable with two closures.

---

## 3. FROZEN — `core/cryptoshred`

```go
// Package cryptoshred composes the ONE irreversible act out of its halves and reports what it OBSERVED,
// never what it attempted. An operator standing at the confirm boundary is entitled to an observed
// absence, not an issued command.
package cryptoshred

// Half is one destructible thing on the irreversible path: the operation that destroys it, and an
// INDEPENDENT observation of whether it is still there afterwards. The two must not be the same call —
// "Destroy returned nil" is precisely the evidence this package exists to stop accepting.
type Half struct {
    // Name is operator-facing and appears verbatim in the failure: "Secure-Enclave wrapping key",
    // "wrapped-DEK blob". A partial shred that does not say WHICH half survived is not legible.
    Name string

    // Destroy performs the destruction. Its error is never discarded.
    Destroy func() error

    // Gone observes, AFTER Destroy has run, whether the thing is no longer there. It reports (false, nil)
    // for something still present, and a non-nil error when it cannot tell — which is never "it is gone".
    Gone func() (bool, error)
}

// Shred runs EVERY half — including the ones after a failure — and returns nil IF AND ONLY IF every half
// was destroyed without error AND then observed gone. Any other outcome returns a non-nil error naming
// every half that survived or could not be observed, together with the cause for each.
//
// Zero halves is an error: a composition that destroys nothing may never report success.
func Shred(halves ...Half) error

// Survived returns the names of the halves that were still there, or could not be observed, after a
// failed Shred — in the order they were given. It returns nil for a nil error and for any error that did
// not come from Shred.
func Survived(err error) []string
```

### What `Shred` is gated against

| the halves | result | gate |
|---|---|---|
| every half `Destroy`s cleanly and is observed `Gone` | `nil` | `G-SHRED-c` |
| a half whose `Destroy` returns nil and which is **still there** | error naming it | `G-SHRED-a` |
| a half whose `Destroy` returns an error | error naming it, and the cause | `G-SHRED-b` |
| a half whose `Gone` returns an error | error naming it | `G-SHRED-e` |
| one of two halves survives | error naming **that one only** | `G-SHRED-d` |
| the first half fails | the second half's `Destroy` still runs | `G-SHRED-f` |
| no halves at all, or a half with a nil `Destroy`/`Gone` | error | `G-SHRED-g` |

Row 2 is the finding. Rows 3 and 4 are the two ways the box actually failed when the prover measured it
(`-25308` from the key half, `EACCES` from the blob half). Row 6 is why a failure may not short-circuit: two
independent destructions, and doing fewer of them leaves more of the mission recoverable — plus the report
cannot name every survivor unless every half was attempted.

### Forbidden

1. Any path on which `Shred` returns nil without having called `Gone` for every half and received
   `(true, nil)` from each.
2. Treating `Destroy`'s nil return as evidence of destruction. Attempted is not shredded.
3. Deleting, repairing or retrying anything not named as a `Half`. This runs behind the confirm boundary;
   it destroys exactly what the operator authorised and nothing else (`docs/00` §3).
4. A failure message that does not name the surviving halves.

### The caller obligations this contract also freezes

**`cmd/scd/provision.go`.** `provisionDEKWithSE`'s SE-shred closure becomes `func() error` — the
`_ = seal.DeletePersistentKey(...)` at `:58` does not survive — and `keyShred` becomes
`cryptoshred.Shred(keyHalf, blobHalf)` with:

- `keyHalf.Gone` = a find for the same `(tag, accessGroup)` returning nothing. This needs a query
  `services/seal` does not export today; **`seal.PersistentKeyPresent(tag, accessGroup) (bool, error)` is
  frozen here as part of this contract**, because `Gone` must be the product's own query and not a second
  implementation of it. The `-25300` tolerance inside `DeletePersistentKey` is right for idempotency and is
  **not** a substitute for the observation.
- `blobHalf.Gone` = `os.Lstat(wrappedPath)` reporting no entry — `Lstat`, for the reason
  `gates/provision-dek/CONTRACT.md` row 6 gives.

**`cmd/scd/main.go`.** `shredEffect` returns the composition's error unchanged; `sealed.Zeroize()` runs
first (it is the plaintext scrub and it cannot fail), and its success is not evidence about either half.

**`cmd/scd/operator_zeroize.go`.** A shred that did not happen is **not** an unauthorised grant. The handler
currently maps every error from `Shell.Zeroize` to `401 operator grant refused`, which at the confirm
boundary tells an operator their signature was rejected when the truth is that their mission is still
recoverable. It must distinguish:

- the grant was refused (wrong gate, bad signature) → `401`, nothing was destroyed, as today;
- the grant was **authorised** and the shred did not complete → **`500`**, a body that names the surviving
  halves, and **never** `{"zeroized":true}`.

`operator.ErrNothingToShred` keeps its own `501` meaning (a cold box with nothing wired) and is not a
partial shred.

---

## 4. What these gates do NOT observe

- **The real `DeletePersistentKey`, and the `-25308`/`-34018` states themselves.** Bundle- and
  hardware-bound (`24SIGN-P1`, `24BUNDLE-P1`). What is gated here is that the box's answer is a function of
  the OBSERVATION rather than of the attempt; whether the Enclave refuses on a given day is the hardware
  day's business.
- **The HTTP handler's status mapping.** `handleOperatorZeroize` is in `package main` and cannot be
  imported. `G-SHRED-s` observes the layer directly beneath it — `operator.Shell.Zeroize` must surface a
  failed shred as a failure rather than as success — and the handler obligation above is frozen text that
  no deterministic gate on this host executes. **Said out loud rather than implied**: this is the same
  residual `gates/provision-dek` §2 carries, and the answer is the same one — the DECISION is in a package,
  so what remains unobserved is a two-line mapping rather than the reasoning.
- **`gates/operator-runtime`.** It boots without `-se-custody` and therefore cannot see this composition at
  all. Correcting that gate is `24MUT-P4`/`24ZERO-P2` work on the hardware day, not a deterministic gate.

---

## 5. AMENDMENT — the report survives a half that DIES (`24STAGE-P5`, HIGH, prover pass 40)

**The defect is in another unit. The sub-property with the longest reach is this one's, and it currently holds
for ZERO of the four halves.**

`shredFile` allocates the artefact's APPARENT size, so past the allocator the fourth half **panics**
(`makeslice: len out of range`) and there is **no `recover()` anywhere in `cmd/scd`, `services/knowledge` or
`core/cryptoshred`**. The staging half is **LAST** (`cmd/scd/main.go:293-306`), so the key halves have already
run. MEASURED with this package's own `Shred` behind an `http.HandlerFunc`:

| | |
|---|---|
| the key canary | `exists=false` — destroyed, irreversibly, moments earlier |
| the staging corpus | `exists=true` — mission plaintext, readable |
| the operator's response | **`EOF`**. No status, no body, no survivor list |
| `ShredError` / `survivors` / `Unwrap` | **never assembled at all** |

**A third outcome this composition has no vocabulary for: not destroyed, not survived-and-named, but *the
destroyer died holding the pen*.** At the boot call site there is no recover at all and `scd` dies before it
binds — a permanent `KeepAlive` crash loop.

### What §1–§4 got wrong, and it is the reviewer's

**The whole frozen surface is about ERROR VALUES, and it presumes a RETURN.** `Half.Destroy` is *"its error is
never discarded"*; `Half.Gone` *"reports (false, nil) … and a non-nil error when it cannot tell"*; §3's rule
that THE ORACLE IS THE OBSERVATION assumes there is a moment at which an observation is made. **A half that
does not return has no error to discard and no observation to disagree with** — which is the same shape as
`24ZERO-P3` one layer down (a function returning `void` cannot be caught by a rule about discarded errors),
and this contract's own §1 says that sentence about somebody else.

Nothing in `G-SHRED-a … G-SHRED-h` can see it, and the reason is in the fixture: `half()` builds `Destroy` and
`Gone` out of *values*, so **every half in this package's gated space returns**. Nine certified mutants, all
perturbing which error came back.

### FROZEN — the additional obligation

5. **`Shred` completes over a half that does not.** A half whose `Destroy` or `Gone` **panics** is a
   **SURVIVOR** whose cause carries the panic value; the halves AFTER it are still attempted; the return is a
   `*ShredError` naming it; and the panic **does not escape `Shred`**. No exported signature changes.

**Forbidden #5.** Any path on which one half's failure to complete prevents the report from being assembled.
The halves are independent destructions and the operator's remedy differs per half; a composition that loses
the report loses the only thing that distinguishes *"your mission is destroyed"* from *"your key is gone and
your plaintext is not"*.

**THE ALTERNATIVE THIS FORECLOSES, and it is a decision rather than a deduction.** Make every half
individually panic-proof. It is correct, and it is refused for the reason §2 already gives about the error
variable in `provision.go`'s closure: it is **per-half, unobservable, and spread across three packages**, so it
is one new half away from being false again — and this project has now added a fourth half once. The
composition is the one place the property can be stated once and DRIVEN by a gate. What §5 does **not** decide
is the mechanism (a deferred recover per half, a wrapper around the two calls, something else).

**And it is not a licence to swallow.** `Unwrap` and the `errors.Is` chain `gates/operator`'s `G-OP-e` depends
on must survive whatever wraps a half, and a clean composition must still return `nil`. Both are asserted in
the same run as the finding.

### What §5's gate observes

| the halves | result | gate |
|---|---|---|
| a destroyed half, then a half whose `Destroy` PANICS, then a surviving half | no panic escapes; non-nil; `Survived` names the dying half **and** the one after it and **not** the destroyed one; the half after the dying one RAN; the panic's text is in the message | `G-SHRED-i` |
| a half whose `Gone` PANICS | non-nil naming it — *"I cannot tell"* is never *"it is gone"*, for the case where the observation did not fail but stopped | `G-SHRED-i` |
| three clean halves; and an ordinarily-failing half | `nil`; and `errors.Is(err, cause)` still true | `G-SHRED-i` control |

**The recover in the FIXTURE is not the property**: an escaping panic kills the test binary and prints a stack
trace instead of a finding, so the gate catches it in order to REPORT it, and `escaped` is the first thing
every subtest asserts on.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-07-29 | Contract authored; `core/cryptoshred` and `seal.PersistentKeyPresent` frozen before implementation. | OPEN-FINDINGS `24ZERO-P2` (HIGH, prover pass 34). The reviewer's design call is §2 — a package rather than an error variable in a `main` closure — recorded so it can be contested. The measurement that settles it: a planted `panic()` in that closure left every gate's verdict byte-identical, so a fix left there would be gated by nothing at all. |
| 3 | 2026-07-30 | **§5 added: the report survives a half that DIES.** Obligation 5 frozen (a half whose `Destroy` or `Gone` panics is a SURVIVOR; the halves after it still run; the panic does not escape `Shred`) plus Forbidden #5, and `G-SHRED-i` authored **RED** with its controls GREEN in the same run. No exported signature changes. The alternative — per-half panic-proofing — is named in §5 with the argument against it rather than left implicit. | OPEN-FINDINGS **`24STAGE-P5`** (HIGH), prover pass 40, whose defect is in another unit and whose **longest-reach sub-property is this one's**: *no reachable half may prevent `Shred` assembling a `ShredError` naming survivors* — true for **zero of the four halves**. **A reviewer defect: the whole frozen surface is about ERROR VALUES and presumes a RETURN**, and `half()` builds every fixture half out of values, so the gated space was only ever *which error came back*. MEASURED with this package's own `Shred` behind an `http.HandlerFunc`: the key destroyed, the staging corpus readable, and the operator receives a bare **`EOF`** — `ShredError`, `survivors` and `Unwrap` never assembled. *The destroyer died holding the pen*, which is the same shape as `24ZERO-P3` one layer down and this contract's §1 says that sentence about somebody else. |
| 2 | 2026-07-29 | **AT ACCEPTANCE, both the reviewer's errors: `G-SHRED-e` AMENDED and `G-SHRED-h` ADDED** (frozen gates, changed with reason — `docs/06` §3). `G-SHRED-e` now also drives a half whose `Gone` returns `(gone=TRUE, goneErr != nil)`; `G-SHRED-h` is a NEW gate with a STATEFUL fixture asserting `Gone` is asked after `Destroy` ran. Nine mutants recorded, **9/9 RED, each GREEN before its mutation**. §4's `G-SHRED-s` is confirmed a naming slip for `G-OP-e` (`H-shred-1`, and the builder was right to flag rather than assume). | **The builder found both, by hand-certifying `core/cryptoshred` against ten defect classes before trusting its green — 8 RED, 2 GREEN — and neither had been handed to it** (`REPORT-24ZERO-P2` §4.2, §4.3). `G-SHRED-e`'s fixture was `(gone=false, goneErr=EACCES)`: the error sat beside a bool that already refused, so the survivor was recorded by the `!gone` arm and the `gerr` arm was never needed. **MEASURED: `gerr = nil` immediately after `h.Gone()` left all seven gates `ok`, 7/7** — the gate named for the unobservable half could not observe it. The shape it missed is the one this round's own wiring produces written the obvious way: `present, err := seal.PersistentKeyPresent(...); return !present, err` turns `(false, err)` — I COULD NOT LOOK — into `(true, err)` — IT IS GONE, on every zeroize against a locked keychain. Re-certified both ways: `g-shred-e-observation-error-discarded` is **GREEN against the pre-amendment gate file and RED against the amended one**. `G-SHRED-h`: the contract's word is AFTER, it is load-bearing, and nothing held it — the builder measured the swap leaving all seven `ok`, because `half()` deliberately shares no state between `Destroy` and `Gone`. That independence is the right choice for the other gates and is exactly why they cannot see order, so the property got its own fixture rather than a change to theirs. |
