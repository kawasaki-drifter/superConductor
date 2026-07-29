# TODO — 24SEAL-P4 (+ 24SEAL-P3), builder lane

Lane set by `REVIEW-24SEAL-P4.md` §3. HEAD at start: `bbf7e69`.

Three things are owed, and they are ordered by dependency, not by size: nothing else compiles until (1) lands.

## PHASE 1 — gap analysis

**Baseline, measured before touching anything:**

```
$ go test -tags gate -count=1 ./gates/L2.3/
gates/L2.3/g_l23m_persistent_failclosed_test.go:90:12: undefined: seal.PersistentKeyFromEphemeralForTest
FAIL	superconductor/gates/L2.3 [build failed]
```

That is the correct starting state (`§4` of the builder prompt): the compile IS the signature check, and the
whole `gates/L2.3` package — including `G-L23k`, which is also RED by design this round — cannot be judged
until the seam exists. So item 1 gates items 2 and 3 for *measurement* even though it does not gate them for
*editing*.

| # | item | blocks | state |
|---|---|---|---|
| 1 | the frozen seam `PersistentKeyFromEphemeralForTest` | 2, 3 (measurement only) | **DONE** `fc79443` |
| 2 | 24SEAL-P3: `UnsealDEKPersistent` + `UnsealDEK` refuse a zero-length blob | — | **DONE** `fc79443` |
| 3 | the tripwire recipe: two `obs` lines + a NARROWED unreachable declaration | — | **DONE** `a22808c` |

**Outcome:** `gates/L2.3` green (`G-L23m` 3/3, `G-L23k` PASS), `just tripwire` exit 0 with §3 #1 observed
by EXECUTION, A03 13 → 14 as declared. Two reviewer mutants ROTTED — one by the mandated relabel
(`g11-compile-the-seal-binary-elsewhere`), one by the mandated product fix
(`g-l23m-persistent-unseal-degrades-to-open`). Both hand-certified as still having teeth; both handed back
untouched. Full account in `REPORT-24SEAL-P4-builder.md` §5.

### 1. The seam — `services/seal`, ordinary `.go`, `//go:build darwin && cgo`

Frozen in `gates/L2.3/CONTRACT.md` § "Persistent fail-closed — FROZEN test seam":

```go
func PersistentKeyFromEphemeralForTest(e *EphemeralKey) *PersistentKey
```

- BORROWS `e`'s `SecKeyRef`. Caller releases via `e.Release()`; `Close()` must NOT be called on the result.
- `e == nil` → return `nil` (so a hollow seam is visible to G-L23m rather than a panic).
- Costs one A03 row: floor **13 → 14**. Declared in the contract, so it is a measurement to confirm, not a
  regression to explain.
- **No `import "C"`.** A composite literal `&PersistentKey{k: e.k}` never names the C type, and the prover
  measured this exact shape in `/tmp/pv32d`. A separate file keeps the seam visible next to nothing else.

### 2. 24SEAL-P3 — the zero-length blob

`seal_darwin.go:230` (`UnsealDEK`) and `:302` (`UnsealDEKPersistent`) both do `&wrapped[0]` with no length
guard → `index out of range [0] with length 0`. Reachable in the product: `provision.go:46` reads the `.dek`
with `os.ReadFile`, which returns `err == nil` for a **zero-byte** file, so the reopen branch is taken with an
empty blob.

Fix: refuse with `ErrUnsealTamper` before the C call, in BOTH functions (the reviewer's §3 item 2 names both).
The sentinel is not a free choice — `provision.go:50` frames this failure as the catchable "tampered/foreign?"
refusal, and `G-L23m`'s third assertion requires `errors.Is(err, seal.ErrUnsealTamper)` specifically.

### 3. The recipe

Per `declaredIndex` as re-declared in `gates/D0/g10_tripwire_membership_test.go:154-164`:

| declared | want | run | pkg | notes |
|---|---|---|---|---|
| `seal-fails-closed EPHEMERAL twins (NOT the shipped family)` | 4 | `TestG_L23[abcd]_` | `./gates/L2.3/` | RELABEL of tripwire #1; `--bin ${seal_bin}`, `--skip unreachable`, conditional; **loses `sec3`** |
| `seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey` | 1 | `TestG_L23j_` | `./gates/L2.3/` | NEW, unconditional, no `--skip` |
| `seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent` | 3 | `TestG_L23m_` | `./gates/L2.3/` | NEW, unconditional, no `--skip` |

And the sweeping declaration at `justfile:246-251` must be **narrowed, not supplemented**: `G-L23k`
(`l23kDeclaredUnreachable`) reds if any line containing `UNREACHABLE` also contains one of the four shipped
symbol names while a deterministic gate calls it. Constraints I have to satisfy simultaneously:

- **G-L23k**: no line may carry `UNREACHABLE` *and* name `SealDEKPersistent` / `UnsealDEKPersistent` /
  `LoadOrCreatePersistentKey` / `DeletePersistentKey` — those four now have deterministic callers. Every
  shipped symbol must still be NAMED on some claim line (`obs ` or `UNREACHABLE`); the two new `obs` labels
  carry all four names, which is why the labels are that long.
- **G0.7**: the surviving hand-printed block sits in the executed block, so every line of it that carries a
  green-word must also carry `UNREACHABLE` — and the reviewer measured (§2, "one draft error") that putting
  the token on the *second* printed line flags the first. Token on the FIRST line.
- **G0.11**: `--run`/`--pkg`/`--skip`/`--tags`/`cond` must match `declaredIndex` VERBATIM, `--teeth` must
  resolve to a runnable mutant **in the unit `--pkg` names**, and no two lines may share a selection.
- **G0.8**: a named mutant must resolve to a runnable `.sh` + `.gate` pair. Available in `gates/L2.3/mutants/`:
  `g-l23j-se-custody-falls-back-to-pbkdf2`, `g-l23m-persistent-wrap-accepts-software-key`,
  `g-l23m-persistent-unseal-degrades-to-open`.
- **G0.10** `section3Problems`: §3 #1 must be carried by an observation or parked. After the relabel it is
  carried by the two new lines; `parkedSection3` still holds only #2.

## Order of work

1. seam → `go test -tags gate -count=1 -run 'TestG_L23m_' ./gates/L2.3/` — expect **2 PASS, 1 FAIL**
   (the FAIL being 24SEAL-P3's panic, which is the reviewer's reproduction and my proof the gate bites).
2. 24SEAL-P3 → same command, **3/3**.
3. recipe → `go test -tags gate -count=1 -run 'TestG_L23k' ./gates/L2.3/`, then `./gates/D0/`, then
   `just tripwire`.
4. full `just gates` + A03 count + `just mutants`.

## HOLES

*(filled as they are found; the report carries the argued versions)*

- **`H-p3-atomic-write-unassigned`.** `OPEN-FINDINGS` 24SEAL-P3's fix property has TWO halves: refuse every
  malformed blob (assigned to me), **and** write the wrapped-DEK blob atomically so a partial write cannot be
  mistaken for a real one (`cmd/scd/provision.go:67`, `os.WriteFile` = truncate-then-write). The row says
  whose unit that is "is the reviewer's call"; `REVIEW-24SEAL-P4.md` §3 does not mention it. So it is
  UNASSIGNED and UNGATED, and I am parking rather than doing it: it is not mechanical — on FIRST provision
  temp+rename converts "zero-byte blob → refuse" into "no blob → looks like a first provision → mint a NEW
  DEK against a store already sealed under the old one", which is a different failure and wants a gate that
  says which one is intended. Doing an ungated product change on my own initiative, in the round whose
  finding is *a safety property nothing observes*, is the wrong direction.
- **`H-l23k-mutant-owed` (carried from last round, reviewer ACCEPTED it as still owed).** `G-L23k` has no
  mutant and cannot have one while it is red at HEAD. Both are due the moment this recipe lands. Nothing
  mechanical reminds anyone; recording it here again is the whole channel.
- **`F-vc-1` / `F-vc-2` (mine, from `REPORT-24SEAL-P2-builder.md`, reviewer CONFIRMED LIVE and deferred to the
  next reviewer round).** `just mutants` over-reports coverage. It is the reviewer's instrument; I do not
  touch it. Relevant to THIS round only as a warning: a green `just mutants` here proves nothing about the
  new gates. CONFIRMED AGAIN, sharply: it printed *"all gates in gates/L2.3 have a recorded mutant"* while
  one of the two mutants it was certifying coverage for **cannot apply**.
- **`H-l23e-untagged-breaks-just-test` (NEW).** `gates/L2.3/g_l23e_canary_scan_test.go` has no build tag and
  calls a `//go:build gate` helper, so `go test ./...` — i.e. `just test` — cannot compile the package and is
  permanently RED for a reason unrelated to anything it watches. Verified present at `bbf7e69` before this
  round's first edit. It is a `gates/` file; one build-tag line; the reviewer's.
- **Two ROTTED reviewer mutants (NEW, diagnosed not fixed).** See `REPORT-24SEAL-P4-builder.md` §5. Both were
  rotted by instructions in `REVIEW-24SEAL-P4.md` itself; both mutations still red their gate when applied by
  hand, so it is only the over-application guards that are stale.
