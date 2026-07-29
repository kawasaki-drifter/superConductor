# REPORT — builder: 24ZERO-P2, 24PROV-P5, and the three carried items

**HEAD at start** `124b12c` · **at end** `ad4bd4e`. Round following `REVIEW-24SEAL-P5-24PROV-P4-accept.md`.

Six items landed. **One item is BLOCKED and handed back rather than routed around** (§3). **Three defects
found in the reviewer's own gates and mutants**, two of them by writing certifications nobody asked for
(§4) — including a mutant that now **reports a false pass**.

---

## 1. What was built

### 24ZERO-P2 (HIGH) — `core/cryptoshred`, and the composition wired end to end

`core/cryptoshred/cryptoshred.go`, implemented to the frozen `gates/zeroize-shred/CONTRACT.md` §3.
`Shred` runs **every** half, asks `Gone` **after** `Destroy` for each, and returns nil **iff** every half
was destroyed without error and then observed gone. Survivors are carried as a **typed value** on the
error, so `Survived` never re-parses the sentence it just formatted — a report that can drift from the
error it describes is this same defect one layer up.

`services/seal.PersistentKeyPresent(tag, accessGroup) (bool, error)`, over a **new** C helper.
`l23_persist_find` could not serve: it returns `NULL` for *absent* **and** for *the query failed*, so "the
key is gone" and "I could not look" are one answer — the finding's own conflation, in the function that
would have to observe it. `l23_persist_present` runs the same class/tag/keytype/group query
`SecItemDelete` runs and returns the `OSStatus`: `0` present, `-25300` absent, anything else unknowable.
It answers `(false, err)` and **never** `(true, err)`.

Caller obligations, all three:

- `provision.go` — the SE-shred closure is `func() error`; the discarded `_ = seal.DeletePersistentKey(...)`
  is gone; `keyShred` is `cryptoshred.Shred(keyHalf, blobHalf)`. The blob half's `Destroy` tolerates
  `ENOENT` for the same reason `DeletePersistentKey` tolerates `-25300` — idempotency, which the contract
  blesses — and **the tolerance is on the destroy, never on the observation**. Its `Gone` uses `os.Lstat`,
  per `gates/provision-dek` row 6.
- `main.go` — `shredEffect` already returned the composition's error unchanged; the ordering and the
  return are now stated as load-bearing rather than left to be inferred.
- `operator_zeroize.go` — an authorised zeroize whose shred failed is a **500 naming the surviving
  halves**, never a `401` and never `{"zeroized":true}`. The discrimination is exact and not a guess:
  `auth.Verify` and `Shell.authorize` refuse with `auth.ErrBadSignature` **and nothing else**, so
  `errors.Is` on that sentinel is the whole of the 401 set; `ErrNothingToShred` keeps its `501`.

### 24PROV-P5 (LOW) — `dekblob.Inspect` decides absence on the directory entry

`os.Lstat` before reading through the entry. `os.ReadFile` follows a symlink and reports the *target's*
`ENOENT`, which is byte-identical to the answer an empty directory gives. The refusal carries its cause
with `%v`, never `%w`: `fs.ErrNotExist` is the one sentinel a caller may read as "no mission yet".

The `Lstat` arm that is neither nil nor `ENOENT` refuses too. No gate observes it and the truth table has
no row for it; it is the same rule as the store's `default` arm, in the direction where being wrong
destroys a mission. Flagged rather than assumed — see `H-shred-4`.

### The three carried items

- **`declaredIndex` #21's `obs` line** — written, green, **1/1 EXECUTED this round**, teeth
  `gop-e-shred-error-swallowed`. G0.10 was RED until it existed.
- **`-p 1` on `gates:`** — taken. The reasoning is in the recipe: `G0.3c` invokes the mutant runner, which
  temp-commits, while other gate packages `git clone` HEAD. A target whose verdict depends on scheduling
  cannot be the thing a round is judged by.
- **`F-vc-1`** — fixed, and it is **much bigger than it was recorded as**. See §2.

---

## 2. `F-vc-1`: the coverage invariant certified 42 gates off nothing

`sed 's/_.*//'` does not extract an id from a filename that carries none: `g_dek_blob_custody_test.go` →
**`g`**, and `ls mutants/g*` then matches **every** mutant in the directory, because every mutant in this
project is named `g...`. The primary match therefore succeeded off any mutant at all and short-circuited
before the per-gate check.

**Measured across the tree**: the bare `g` occurs in **21 of 33** gate directories, **seven of them
multi-file**. `gates/L2.3` has twelve gate files and **every one collapses to `g`** — one recorded mutant
certified all twelve. That is `docs/04` #3 living inside the mechanism `docs/03` §3 makes load-bearing for
*done*.

Three changes, each measured before landing:

1. The id-prefix shortcut requires an id that **identifies a gate**. `g05`, `g12g`, `gstorei`, `g24b` do;
   `g` is the project's naming convention.
2. The per-**GATE** check is no longer restricted to single-gate-file directories. It was the only rule
   here specific enough to notice a missing mutant, and it could not run where the collapse was worst.
3. The scan is `g*_test.go`, not `g*_*.go`. `gates/L2.3/g_l23n_plant.go` is the cgo plant seam 24SEAL-P5
   needed (cgo is not permitted in a `_test.go` file, so it has nowhere else to be) and it is a fixture,
   not a gate. A coverage check that accuses a fixture gets skimmed, which is how the real `MISSING` line
   stops being read. `g_l23i_helper_test.go` — zero `Test` functions, one of twelve — is handled by the
   same principle; `gate_count` survives to separate a **helper** from G0.3b's synthetic **only** file.

`G0.3a/b/c/d` all PASS against the change.

**The true state it now reports — 42 gates across 9 directories, and every one is a true flag:**

| dir | gates | already recorded as owed? |
|---|---|---|
| `gates/L2.2` | 5 (`TestG_L22h_*`) | yes — `24MUT-P3`, the tripwire line says `PROSE ONLY, NO RUNNABLE MUTANT` |
| `gates/L2.3` | 9 | partly — `G-L23e`/`G-L23g` marked `NO RUNNABLE MUTANT — 24MUT-P3`; `b/c/d` hand-certified only |
| `gates/guard-output` | 9 | no |
| `gates/operator-runtime` | 5 | yes — `24MUT-P4`, `.md` notes with no runnable `.sh` |
| `gates/provision` | 3 | yes — `24MUT-P4` |
| `gates/SPINE` (S1, S6) | 3 | no |
| `gates/provision-dek` | 1 (`TestGDekG`) | yes — the reviewer's own §6 |
| `gates/zeroize-shred` | 7 | yes — owed at this acceptance |

`just mutants` is RED, and it is now red for the real reason. **I did not soften this**, and I want to be
explicit that the choice was available: keeping the id-prefix shortcut for multi-file directories would
have left `just mutants` green over 34 of these. The whole finding is that green was false.

---

## 3. BLOCKED, and I could not discharge it honestly: `G-L23k` is RED

**`PersistentKeyPresent` now links into the shipping `scd` binary, and no tripwire line names it.**
`G-L23k` requires every linked seal symbol to be on a line that either observes it (`obs `) or declares it
`UNREACHABLE-PER-ROUND`. Both routes are closed to me:

- **An `obs` line is forbidden.** G0.10 rejects a line the reviewer has not declared (`smuggled-in`), and
  `declaredIndex` has no entry for it. That rule is correct and I am not going around it.
- **`UNREACHABLE` would be FALSE, and I measured it.** Probe against the product's own tag and access
  group, unbundled, no Enclave, no entitlement, no identity:

  ```
  tag="com.superconductor.mission-dek:probe-nonexistent" group="com.superconductor.app" -> present=false err=<nil>   (0.01s)
  tag="com.superconductor.mission-dek:probe-nonexistent" group="com.apple.token"         -> present=false err=<nil>
  ```

  The **absence** direction — the one a shred turns on — executes here in hundredths of a second. Writing
  `UNREACHABLE` next to it would be the **fifth** occurrence of declared-unreachable-but-actually-runs
  (24TRIP-P11 → 24SEAL-P4 → 24SEAL-P5 → and this would be mine), authored by the remediation for the
  finding it discharges, which is the exact shape §3(b) of the last review called out.

**Named remediation (reviewer):** a `declaredIndex` entry plus a gate in `gates/L2.3` that calls
`seal.PersistentKeyPresent` and asserts the absence answer — deterministic, unbundled, ~0.01s, needs
nothing this host lacks. The genuinely unobservable part is narrow and should be declared as such: the
**present → absent transition**, which needs a real persistent SE key and therefore the signed bundle.

**Note this is the mechanism working**, not friction: a new symbol on the shipping seal path is supposed
to force a claim, and it did. It is only unfinishable *by me*.

---

## 4. Three defects in the reviewer's gates and mutants

### 4.1 `g-l23j` is ROTTED and **reports a false pass** — this is the dangerous shape

`gates/zeroize-shred/CONTRACT.md` §3 mandates that the SE-shred closure become `func() error`. The mutant
`g-l23j-se-custody-falls-back-to-pbkdf2.sh` injects `shred = func() {}`, which no longer compiles.

Measured, applying it by hand:

```
--- did it apply? ---     1
--- does it COMPILE? ---  cmd/scd/provision.go:167:12: cannot use func() {} (value of type func())
                          as func() error value in assignment
--- what the gate says --- g_l23j_se_custody_test.go:67: setup: build cmd/scd: exit status 1
```

and the runner's verdict:

```
g-l23j-se-custody-falls-back-to-pbkdf2.sh: RED  (gate TestG_L23j_SECustodyNeverSilentlyDowngrades caught it, ...)
```

**The mutant's own did-it-apply check passes** — `grep -qF 'shred = func() {}'` finds the text it just
wrote — so nothing aborts. The runner reports a clean RED. `G-L23j` is certified by **nothing**: the gate
failed at `setup: build`, not at the downgrade it exists to catch.

This is a **fifth rot shape and the worst of the five**: the previous four aborted loudly with *FAILED TO
APPLY* or *over-applied*. This one is silent and reports success. **A compile-fail RED is
indistinguishable from a real RED in the runner's output** — the runner cannot tell them apart, and that
is a runner property worth its own row, separate from this one mutant.

**Remediation:** the payload becomes `shred = func() error { return nil }`. Nothing else about the mutant
changes. *(I found this by the standing practice §7.3 adopted last round — grep `gates/*/mutants/` for any
call site a contract renames. It works; it found this one before it shipped.)*

### 4.2 `G-SHRED-e` does not observe the property it is named for — **`Gone`'s error can be discarded entirely and all seven gates pass**

Hand-certifying `core/cryptoshred` against ten defect classes before trusting its green: **8 RED, 2
GREEN.** The first GREEN is a real hole.

The fixture is `half(name, destroyErr, gone, goneErr)` and `G-SHRED-e` builds it as
`("wrapped-DEK blob", nil, false, errors.New("EACCES: ..."))` — **`gone=false` alongside the error**. So
the survivor is recorded by the `!gone` arm and the `gerr` arm is never needed. Mutation: `gerr = nil`
immediately after `h.Gone()`. Result: **`ok`, 7/7**.

That matters because the reachable shape is `(true, err)`, and it is exactly what this round's own wiring
would produce if written the obvious way:

```go
present, err := seal.PersistentKeyPresent(keyID, keyGroup)
return !present, err     // PersistentKeyPresent answers (false, err) when it cannot tell
                         //   => (true, err): "I could not look" becomes "it is gone"
```

That is 24ZERO-P2 verbatim, one level in, and the gate written to catch it would pass.

**What I did about it:** defended twice rather than once. `Shred` consults `gerr` **before** `gone` (so the
`(true, err)` shape is a survivor), **and** the `Gone` closure in `provision.go` returns `(false, perr)`
explicitly instead of `!present, perr`. Both are in the fix-closed direction and neither is a substitute
for the gate.

**Remediation:** `G-SHRED-e` needs a second half with `gone=true, goneErr != nil`.

### 4.3 Nothing observes that `Gone` runs **after** `Destroy`

The second GREEN. Swapping the order so the *used* observation predates the destruction leaves all seven
gates `ok`. This one is **inherent to the fixture and deliberate** — `half()`'s own comment says "Nothing
here shares state between Destroy and Gone" — so I record it as a bounded residual rather than a defect:
the contract's word is "AFTER", and no mechanism holds it. A fixture whose `Gone` closed over a variable
`Destroy` sets would hold it, at the cost of the independence the fixture is making a point of.

---

## 5. State at the end

| | |
|---|---|
| `go test -tags gate -count=1 ./gates/zeroize-shred/` | **7/7 GREEN** (RED before: the package did not exist) |
| `go test -tags gate -count=1 ./gates/provision-dek/` | **GREEN**, incl. `TestGDekG` (RED at `124b12c`, verified by `git stash`) |
| `go test -tags gate -count=1 ./gates/operator/` | **5/5 GREEN** |
| `go test -tags gate -count=1 -p 1 ./gates/D0/` | **ok** — G0.10 green, G0.3a/b/c/d green |
| `just tripwire` | **exit 0**; the new line prints `green (1/1 EXECUTED this round)` |
| `just gates` | RED in **exactly two** places: **`G-L23k`** (§3, handed back) and **A03 at 14, unchanged and re-measured** |
| `just mutants` | RED — 42 gates across 9 dirs, §2. Honest for the first time |
| `go build ./...` · `go vet ./...` | clean (except the pre-existing `H-l23e`, below) |

The reviewer's §9 table had four intended REDs. Three are cleared (`gates/zeroize-shred` compile,
`TestGDekG`, `G0.10`); A03 stays at 14 as the intended ledger; `G-L23k` is new and is §3.

---

## HOLES

**H-shred-1 — `G-SHRED-s` is named in the contract and does not exist.** `gates/zeroize-shred/CONTRACT.md`
§4 says *"`G-SHRED-s` observes the layer directly beneath it — `operator.Shell.Zeroize` must surface a
failed shred as a failure"*. There is no `G-SHRED-s` in `g_shred_observed_absence_test.go`. The property is
real and **is** observed — by `G-OP-e` in `gates/operator`, which is exactly that assertion. I read it as a
naming slip for `G-OP-e` and built to `G-OP-e`; flagging rather than assuming, because a contract naming a
gate that does not exist is a citation `TestG09_` would catch on a finding id and nothing catches on a gate
id.

**H-shred-2 — `Survived`'s contract is silent on a half that is `Gone` but whose `Destroy` errored.** The
table's row 1 requires `Destroy` cleanly **and** observed gone for `nil`; row 3 says a `Destroy` error is
an error naming it. So a half that errors on destroy and is *then observed gone* must be an error — but it
is odd to call it a "survivor" when it demonstrably did not survive. I implemented it as a survivor with
the cause wrapped, because `Survived` is what the 500 body prints and an operator re-checking a half whose
destruction errored loses nothing, whereas the reverse is unrecoverable. Fail-closed, beyond the contract,
so: recorded, not assumed.

**H-shred-3 — `Shred`'s zero-halves error has to name something, and there is no half to name.** I used
the literal `(no halves)` so `Survived` is non-empty (a refusal whose `Survived()` is empty reads at the
handler as "nothing survived", i.e. success). It is not a half's name and it will appear in an operator's
500 body. If the reviewer wants that case to return `Survived() == nil` with a non-nil error, the handler
must be the thing that distinguishes them, and I would rather it did not have to.

**H-shred-4 — no truth-table row for `Lstat` failing on the blob's own entry.** `gates/provision-dek`
row 6 covers *an entry that exists and cannot be resolved*; nothing covers *I cannot tell whether there is
an entry* (a `0000` parent directory — the exact fixture `G-DEK-h` uses for the store). I refused, matching
the store's `default` arm. This is `H-dek-1` one column over, and the same answer.

**H-runner-1 — the mutant runner cannot distinguish a compile-fail RED from a real RED.** §4.1 is the live
instance, but the mechanism is general and outlives that one mutant: `apply_one` requires the gate to be
GREEN before and RED after, and a mutation that breaks the build satisfies both while certifying nothing.
Every rot of the §4.1 shape will report a clean pass. The cheap discriminator is that a compile failure
usually surfaces as `setup: build ...: exit status 1` or `[build failed]` rather than as a gate's own
`FAILED` message — but that is a heuristic on output text and I am not confident enough in it to have
built it. `scripts/` is mine; **I have not made this change**, because a rule about what a RED must *look
like* is the kind of thing that should be gated before it is trusted, and the gate for the runner is
`gates/D0`.

**H-l23e — unchanged, and it is still gates/.** `gates/L2.3/g_l23e_canary_scan_test.go` has no
`//go:build gate` line, so `go test ./...` (`just test`) is permanently RED with `undefined:
scanVolumeForCanary`. Third round this has been carried. I cannot touch it.

**H-a03-vars — still open, and now with a live example in this round's own code.** A03 walks only
`*ast.FuncDecl`, so an exported `var`/`const`/`type` with no production caller is invisible.
`cryptoshred.Half` and `cryptoshred.ShredError` are exported types; both have production callers today, so
nothing is being hidden — but the blind spot is unchanged and `dekblob.State`/`Reopen`/`FirstProvision`
remain exported and gate-only.

**24TRIP-P11 — deferred a sixth time, and not by me.** It is REVIEWER lane (`gates/D0/g06`). The last
review said it should not be deferred a sixth time; recording that it has been, so the count stays honest.
