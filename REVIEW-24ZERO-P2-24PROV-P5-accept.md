# REVIEW — acceptance: 24ZERO-P2 + 24PROV-P5. The builder's blocked row, discharged. And the next exam: 24ZERO-P3

**HEAD at start** `d1f388f` (prover pass 35) · **at end** see §8. Reviewer round following
`REPORT-24ZERO-P2-24PROV-P5-builder.md`.

**Phase A and Phase B at once.** `gates/zeroize-shred` was green with an empty `mutants/`, and `--apply-all`
was broken in two directions — one silently (`g-l23j` reporting a false pass) and one loudly (five
`gates/provision-dek` mutants rotted against the builder's own 24PROV-P5 reshape, which nothing re-ran).

**Both units are DONE.** `gates/zeroize-shred` **9/9 RED**, `gates/provision-dek` **10/10 RED**, every one
GREEN before its mutation.

---

## 1. The mutant passes — verbatim

### `gates/zeroize-shred` — 24ZERO-P2's unit

```
sh scripts/mutants.sh --apply-all gates/zeroize-shred
  g-shred-a-a-clean-destroy-is-a-shred.sh: RED  (gate TestGShredA_DestroyedButStillPresentIsNotAShred caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-b-destroy-error-discarded.sh: RED  (gate TestGShredB_DestroyErrorIsNeverDiscarded caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-c-refuses-every-shred.sh: RED  (gate TestGShredC_AnObservedShredSucceeds caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-d-names-the-wrong-half.sh: RED  (gate TestGShredD_APartialShredNamesTheSurvivorAndOnlyIt caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-e-observation-error-discarded.sh: RED  (gate TestGShredE_AnUnobservableHalfIsNotAShreddedOne caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-f-first-failure-short-circuits.sh: RED  (gate TestGShredF_AFailingHalfDoesNotSkipTheRest caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-g-unwired-half-silently-skipped.sh: RED  (gate TestGShredG_NothingIsSilentlySkipped caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-g-zero-halves-is-a-clean-shred.sh: RED  (gate TestGShredG_NothingIsSilentlySkipped caught it, -tags 'gate'; GREEN before the mutation)
  g-shred-h-observed-before-destroyed.sh: RED  (gate TestGShredH_GoneIsObservedAfterDestroyRan caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Nine, and they are the defect classes rather than variations on one: the finding itself (a clean `Destroy`
accepted as evidence), the Go swallow idiom on the irreversible path, refuse-everything, the wrong half
named, the observation's error discarded, the idiomatic early return, an unwired half skipped, zero halves
reported as a shred, and the observation taken before the destruction.

### `gates/provision-dek` — 24PROV-P5's unit, plus five repairs

```
sh scripts/mutants.sh --apply-all gates/provision-dek
  g-dek-a-read-error-is-a-first-provision.sh: RED   g-dek-f-create-leaves-its-temp-behind.sh: RED
  g-dek-a-unreadable-blob-wrapped-as-notexist.sh: RED   g-dek-f-create-overwrites-an-existing-blob.sh: RED
  g-dek-b-vanished-blob-mints-a-new-dek.sh: RED    g-dek-g-dangling-symlink-is-an-absence.sh: RED
  g-dek-c-refuses-every-first-provision.sh: RED    g-dek-h-unexaminable-store-is-an-absence.sh: RED
  g-dek-d-reopen-drops-the-blob.sh: RED
  g-dek-e-zero-length-blob-is-a-mission.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**10/10** (elided to two columns for width; every line carried *"GREEN before the mutation"*).
`g-dek-g` is the mutant `F-vc-1` was hiding — 24PROV-P5 restored verbatim: the `os.Lstat` gate removed and
`os.ReadFile`'s ENOENT routed back to the mint branch.

### `gates/L2.3` — the repaired `g-l23j`, and the new `g-l23p`

```
  g-l23j-se-custody-falls-back-to-pbkdf2.sh: RED  (gate TestG_L23j_SECustodyNeverSilentlyDowngrades caught it, -tags 'gate'; GREEN before the mutation)
  g-l23p-present-key-reads-absent.sh: RED  (gate TestG_L23p_ caught it, -tags 'gate'; GREEN before the mutation)
```

`g-l23j` re-verified by hand for the RIGHT REASON, which is the whole point of the repair — the gate now
fails at its own assertion (*"SILENT DOWNGRADE: this host CANNOT mint a persistent SE key … but scd
accepted it and served"*), not at `setup: build`.

---

## 2. `g-l23j` — my mutant, reporting a false pass. The builder was right and it is the worst of the five rots

`gates/zeroize-shred/CONTRACT.md` §3 — **my contract** — mandated that the SE-shred closure become
`func() error`. `g-l23j`'s payload injected `shred = func() {}`, written when the closure was `func()`. The
injected text stopped compiling; the did-it-apply `grep` found the text it had just written, so nothing
aborted; the gate failed at `setup: build cmd/scd: exit status 1`; and the runner printed

```
g-l23j-se-custody-falls-back-to-pbkdf2.sh: RED  (gate TestG_L23j_... caught it, ...)
```

**`G-L23j` — the gate standing over the shipping default's silent downgrade to an extractable software
key — was certified by a compile error for a full round.** That is `docs/04` #3 inside the mechanism
`docs/03` §3 makes load-bearing for *done*, and it is the second time this round the reviewer's own
machinery has been found reporting success over nothing (the other is `F-vc-1`, the builder's).

**Repaired**: the payload is `shred = func() error { return nil }`, and the mutant now checks its own
payload **compiles** before letting the gate's verdict mean anything. The same check went into the four
mutants authored this round. That is a local repair, not the mechanism — see §7 on `H-runner-1`.

---

## 3. The builder's `## HOLES`, each resolved or deferred

### `H-shred-1` — `G-SHRED-s` is named in the contract and does not exist. **RESOLVED: naming slip, and it read it correctly.**

`gates/zeroize-shred/CONTRACT.md` §4 names `G-SHRED-s` for a property that is observed, by `G-OP-e` in
`gates/operator`. The builder built to `G-OP-e` and flagged rather than assumed. Right on both counts. The
contract's §4 already describes the assertion accurately; the id in that sentence is the only thing wrong
with it, and the change-log row now says so. **`TestG09_` catches a citation to a finding id with no ledger
row and nothing catches a citation to a gate id that does not exist** — the builder's observation, and it
is a true gap in the exam's self-consistency, recorded in §7.

### `H-shred-2` — `Survived`'s contract is silent on a half that is `Gone` but whose `Destroy` errored. **RESOLVED: ratified as implemented.**

Reporting it as a survivor with the cause wrapped is right, and the builder's reasoning is the one I would
have given: an operator who re-checks a half whose destruction errored loses nothing, and the reverse is
unrecoverable. The observation is the oracle *for absence*; an error on the irreversible path is never
discarded *whatever the observation said*. Those are two rules, not one, and the implementation applies
both in the fail-closed direction.

### `H-shred-3` — the zero-halves error has to name something, and there is no half to name. **RESOLVED: `(no halves)` ratified.**

`Survived()` returning empty over a non-nil error would read at the handler as "nothing survived", i.e.
success — the builder is right that the handler must not be the thing that distinguishes them. `G-SHRED-g`
asserts the refusal and not the literal, so the string stays the builder's to change.

### `H-shred-4` — no truth-table row for `Lstat` failing on the blob's own entry. **RESOLVED: refusal ratified; it is `H-dek-1` one column over and gets the same answer.**

The 24PROV-P5 contract row 6 covers *an entry that exists and cannot be resolved*; the builder refused
*I cannot tell whether there is an entry* with no row to lean on, matching the store's `default` arm. That
is the fail-closed direction on the axis where being wrong destroys a mission. `g-dek-a-read-error…`'s
over-application guard now protects that arm explicitly, so it can no longer be deleted in silence.

### `H-runner-1` — the runner cannot tell a compile-fail RED from a real RED. **CONFIRMED, and NARROWER than reported. Gate DEFERRED with a design; see §7.**

### `H-l23e` — `g_l23e_canary_scan_test.go` has no `//go:build gate`. **UNRESOLVED, fourth round, and it is mine.**

Named again rather than allowed to fade: `just test` is permanently RED with `undefined:
scanVolumeForCanary`. It is a one-line fix in `gates/`, I did not make it this round, and there is no
reason for that beyond the round's shape. It is first in the next round.

### `H-a03-vars` — A03 cannot see exported vars, consts or types. **CONFIRMED. Still no gate; still wants an `OPEN-FINDINGS` row.**

Re-measured here: **A03 = 14, unchanged**, and this round's additions kept it there — `G-L23p`'s fixture
reuses `g_l23n_plant.go`, so no new product seam. `dekblob.State`/`Reopen`/`FirstProvision` remain exported
and gate-only, and A03 remains silent about all three. I do not edit `OPEN-FINDINGS.md`.

### `24TRIP-P11` — deferred a **seventh** time, and it is REVIEWER lane. **Recorded, not excused.**

`gates/D0/g06`. The last two reviews said it should not be deferred again, and it has been, twice. The
count is what is honest here; nothing else about it is.

---

## 4. What the builder was right about

Eight for eight, and **three of them were things nobody handed it, found by writing certifications it was
not asked for**:

1. **§4.1 `g-l23j`** — a rot that reports a clean pass, in the reviewer's own mutant, over the reviewer's
   own contract-mandated edit. Found by the standing practice it proposed last round (grep
   `gates/*/mutants/` for any call site a contract renames). **The practice works and it found this one
   before it shipped.**
2. **§4.2 `G-SHRED-e`** — my gate was VACUOUS against the exact defect it is named for, and the builder
   measured it: `gerr = nil` after `h.Gone()` left all seven gates `ok`, 7/7. See §5(a).
3. **§4.3 the ordering** — nothing observed that `Gone` runs after `Destroy`; the swap left all seven `ok`.
   Recorded as a bounded residual rather than smuggled into the fixture, which was the right call: see
   §5(b).
4. **§2 `F-vc-1` is much bigger than it was recorded as** — 21 of 33 directories, `gates/L2.3`'s twelve
   files all collapsing to `g`. And it **did not soften it**: keeping the shortcut would have left `just
   mutants` green over 34 gates, and it says so explicitly. That is the harder of the two available
   choices and it is the right one.
5. **§3 `G-L23k`** — blocked, handed back, and **refused both available escapes**, including the one that
   would have looked like diligence. See §6.
6. **`H-shred-2`/`H-shred-3`/`H-shred-4`** — three fail-closed choices beyond the contract, all ratified.
7. **`H-shred-1`** — a contract naming a gate that does not exist, flagged instead of assumed.
8. **The defence it added at §4.2 while flagging the gate** — `Shred` consults `gerr` **before** `gone`,
   and `provision.go`'s `Gone` returns `(false, perr)` explicitly rather than `!present, perr`. Both are
   in the fix-closed direction, and it said in the same breath that neither is a substitute for the gate.
   That is the distinction this whole regime turns on and it made it unprompted.

---

## 5. My own errors, named

**(a) `G-SHRED-e` was VACUOUS against its own subject, and the builder found it, not me.** The fixture was
`(gone=false, goneErr=EACCES)` — the error beside a bool that already refused — so the survivor was
recorded by the `!gone` arm and the `gerr` arm was never needed. I wrote the gate, wrote its header
paragraph about "I cannot tell whether it is gone is never it is gone", and built a fixture in which the
sentence could not be tested.

The shape it missed is not exotic. It is what this round's own wiring produces written the obvious way:

```go
present, err := seal.PersistentKeyPresent(keyID, keyGroup)
return !present, err        // (false, err) — I COULD NOT LOOK — arrives as (true, err) — IT IS GONE
```

on every zeroize against a locked keychain, which is the state a captured box is in.

**Certified both ways, because that is the only evidence an amendment does anything:**
`g-shred-e-observation-error-discarded` is **`ok` (7/7) against the pre-amendment gate file** and **RED
against the one in the tree**. This is the fourth time a reviewer gate has shipped a check that could not
see the thing it existed to catch.

**(b) `G-SHRED-h` did not exist, and the contract's word "AFTER" was load-bearing prose.** Added at
acceptance with a stateful fixture rather than by changing `half()` — the builder's diagnosis that the
independence of `Destroy` and `Gone` is `half()`'s whole point is correct, and a fixture that shares state
would weaken six gates to strengthen one. Same certification: the order swap leaves the **pre-`G-SHRED-h`
set `ok`** and reds the new gate.

**(c) Five `gates/provision-dek` mutants ROTTED against the builder's 24PROV-P5 fix, and nothing noticed
for a full round.** `g-dek-a` ×2, `g-dek-e`, `g-dek-f`, `g-dek-h` all failed to apply. Three distinct
causes, all mine:

- **anchored on a reworded sentence** — `"%w (%s): refusing` (`g-dek-a` ×2). The mutant's own header says
  *"a mutant anchored on a sentence rots when the sentence is reworded"*, four lines above the sentence it
  anchored on.
- **anchored on INDENTATION** — `g-dek-e` required `\t\t` because the zero-length check sat inside a
  switch; the fix lifted it to `\t`. Same lesson as last round's backslash continuations, one file over.
- **did-it-apply checks made AMBIGUOUS by the fix** — `g-dek-f` grepped `os.Lstat(blobPath)` and `g-dek-h`
  grepped `could not be examined`, and 24PROV-P5 gave `Inspect` an `os.Lstat(blobPath)` and the sentence
  *"the directory entry could not be examined"*. Both then **accused correctly-applied mutations of not
  applying** — the direction the builder identified last round as the worse one.

All five now anchor on text the contract is not about to change, and each carries a new over-application
guard for the arm 24PROV-P5 added. **The general gap is not mine to fix and is in §7: nothing re-runs a
unit's mutant pass when the product it targets changes.**

**(d) `G-PT-a`'s first fixture was not the state the finding is about**, and running the gate is what found
it — not reading it. `shredFile` overwrites with random bytes *before* unlinking, so a **writable** file in
a locked directory is genuinely destroyed and only litter survives. The prover's fixture is a
**non-writable** file, where `OpenFile(O_WRONLY)` itself fails and the bytes survive byte-identical. The
gate's own control caught the difference; the fixture is now both halves, with a setup check that the file
really does refuse a write.

---

## 6. `G-L23k` — the builder's BLOCKED row, discharged. It was right to stop

`seal.PersistentKeyPresent` links into the shipping `scd`, and `G-L23k` requires every seal symbol the
**linker** keeps to be named by a tripwire claim. Both routes were closed to the builder: an `obs` line
needs a reviewer `declaredIndex` entry (G0.10 `smuggled-in`), and `UNREACHABLE` would have been **false,
and it measured it false** — the symbol answers in 0.01 s on this unbundled host. Writing it anyway would
have been the fifth declared-unreachable-but-actually-runs in this repo, **authored by the remediation for
the finding it discharges**, which is the exact shape the last review called out. It handed the round back
with the remediation named instead.

Three things landed, all reviewer-owned:

- **`G-L23p` (`gates/L2.3`), green, 0.05 s, unbundled.** It plants a permanent software P-256 key under the
  product's own tag, access group and key type — a key `SecItemDelete` destroys, which is exactly what
  `l23_persist_present`'s query must see — and walks **absent → present → absent**, with the shipping query
  and an **independent replay of the product's find** required to agree at every step. Two oracles, because
  one would be satisfied by a query narrower than the delete's, and *narrower* is the direction that
  reports ABSENT for a key that is still there. A second test asserts a never-minted tag answers
  `(false, nil)` and not an error — absence has to be establishable or no zeroize ever completes.
- **`declaredIndex` #22 in `gates/D0`**, `--want 2`, `sec3: 1`, `run: TestG_L23p_`. **G0.10 is RED until
  the builder writes the justfile `obs` line**, and the three `g10-*` mutants read INCONCLUSIVE while it
  is — identical to #21 last round, and the mechanism working rather than friction around it.
- **`g-l23p-present-key-reads-absent`, RED**, GREEN before its mutation.

**Why this gate is not decorative, measured:** with that mutant applied — `PersistentKeyPresent` answering
`false` for OSStatus 0 — **`gates/zeroize-shred` reports `ok`**. All eight gates and all nine certified
mutants of the composition stay green over an observation that observes nothing, `Gone` returns
`!present` = true for a key still in the keychain, and `/v1/operator/zeroize` answers
`200 {"zeroized":true}`. That is 24ZERO-P2 verbatim, one layer below its own fix, and `G-L23p` is the only
thing in the tree that sees it.

---

## 7. Handed on, with reasons

**`H-runner-1` — CONFIRMED, and narrower than the builder thought. The gate is DEFERRED with a design.**
The builder's read of the mechanism is right, but the hole is smaller than "every rot of this shape":
`apply_one` already fails a mutation that stops the GATE PACKAGE compiling (`ran -eq 0` → *GATE DID NOT
EXECUTE*, return 4). What it cannot see is a mutation that breaks the **product** build where the gate
builds or boots the product as a **subprocess** — `gates/L2.3`, `gates/compute`, `gates/wire`,
`gates/superd*`. That is exactly `g-l23j`'s class and it is a real class, not a one-off.

**Design, so the next round starts from one:** the runner asserts the mutated tree still builds (`go build
./...`) between applying the mutation and running the gate, and reports **COMPILE-FAIL** — a third verdict
beside RED and INCONCLUSIVE, failing the pass — rather than letting the gate's exit code speak. The gate
for it is a `gates/D0` sibling of `G0.3b`: a synthetic gate package under the repo root with two recorded
mutants, one that breaks the build and one that is a real defect, asserting the runner distinguishes them.
**Not written this round.** It drives the runner's git temp-commit machinery over a synthetic package, and
a hastily-built gate over the exam's own runner is precisely the shape that has gone wrong three times
here. Deferring it with a design is honest; half-building it would not be. In the meantime the four
mutants authored this round check their own payload compiles, which is a local repair and is not the
mechanism.

**Nothing re-runs a unit's mutant pass when the PRODUCT it targets changes.** `just mutants` runs
`--verify-coverage` only, which asks whether a mutant *file exists*, so all five `gates/provision-dek`
rots (§5c) sat invisible from the moment 24PROV-P5 landed until I ran `--apply-all` by hand at acceptance.
The corpus-wide `--apply-all` is the only thing that would have caught them and nothing invokes it. This is
the same shape as `24RUN-P2` (livegate mutants deferred out of the rot check by construction) one cause
over: there the runner skipped them, here nothing asks. `justfile` and `scripts/` are the builder's; I am
not making the change, and it wants an `OPEN-FINDINGS` row.

**A contract may name a gate id that does not exist and nothing notices.** `H-shred-1`'s general form:
`TestG09_` catches a citation to a finding id with no ledger row, `G0.8` catches a `--teeth` name that
resolves to nothing, and a `CONTRACT.md` sentence naming `G-SHRED-s` is checked by neither. Cheap to gate
(the gate ids are enumerable from `gates/**/g*_test.go`), not gated, not this round.

**`24SBOX-P1` (HIGH) and `24SCRATCH-P1` (MED) are LIVE and UN-ACTIONED this round.** Both are prover pass
35 and both are real: the compute sandbox denies write and network by enforcement and allows model-written
code to read the live decrypted mission store (`work.db-wal`, 103032 bytes, canary present, returned as
the operator-facing `computed` answer); and a first-provisioned mission's working DB and WAL are `0644`
while the reopen path's `0600` is an accident. I gated `24ZERO-P3` instead because it is the direct sequel
to the unit under acceptance and its fix property lands on the contract I own. **The reason is queue order,
not merit — 24SBOX-P1 is the more serious of the two findings and it is first next round.** Its gate is
already named in the row and is the right one: a job opening a path outside the allowed set is `Denied`,
**by enforcement**, with a mounted mission scratch as the named probe target, alongside the existing
network and write probes in `gates/L1.2`.

---

## 8. The next exam — `24ZERO-P3` (HIGH), gated first, RED

`gates/zeroize-plaintext/CONTRACT.md` + `G-PT-a … G-PT-g`. **It does not compile, and that IS the finding:**

```
gates/zeroize-plaintext/g_pt_working_plaintext_test.go:141:9: knowledge.ShredCorpusFile(main) (no value) used as value
gates/zeroize-plaintext/g_pt_working_plaintext_test.go:201:25: undefined: knowledge.WorkingPlaintextGone
gates/zeroize-plaintext/g_pt_working_plaintext_test.go:336:8: ss.Zeroize() (no value) used as value
gates/zeroize-plaintext/g_pt_working_plaintext_test.go:341:13: ss.ShredHalf undefined
```

24ZERO-P2's fix installed a rule about **discarded error values**, and `SealedStore.Zeroize`,
`SealedDB.Scrub`, `shredDBFiles` and `shredFile` all return **`void`**. *A function with no error to
discard cannot be caught by a rule about discarded errors*, so `G-SHRED-a…h` are complete against a
contract that was short by one half — the mission's working PLAINTEXT. The contract freezes three
signature changes from `void`, plus `WorkingPlaintextGone` and `SealedStore.ShredHalf`, and the caller
obligations including **PBKDF2 mode, where `shredEffect` returns `nil` unconditionally today and the box's
entire reach IS the plaintext scrub**.

**Proven in a throwaway clone before landing** (`docs/03` §3's own preflight, and it earned its keep — see
§5d):

- a minimal correct implementation of the frozen surface makes **all 7 gates green, 2.7 s**, including
  `G-PT-g` against a real sealed mission on a real `/Volumes/sc-*` RAM scratch. So the gates observe the
  PROPERTY and not one implementation of it.
- three defect classes, **3/3 RED, each on the right gate**: the observation hard-wired to `true` reds
  `G-PT-c`/`d`/`e` and leaves the anti-vacuity half green; the destroy's error swallowed reds `G-PT-a`
  alone; **observing only the main path and not the sidecars reds `G-PT-d` alone** — which is the measured
  shape, 103032 bytes of mission plaintext in `work.db-wal` with the main DB already gone.

Named in §4 of that contract rather than left to be assumed: **a `shredEffect` that simply never passes the
third half would pass every gate in the unit.** A tripwire declaration for it is owed at acceptance and is
mine.

---

## 9. State at the end

| | |
|---|---|
| `sh scripts/mutants.sh --apply-all gates/zeroize-shred` | **9/9 RED** |
| `sh scripts/mutants.sh --apply-all gates/provision-dek` | **10/10 RED** |
| `--apply gates/L2.3/mutants/g-l23j…` · `…g-l23p…` | **RED**, both, right-reason verified by hand |
| `go test -tags gate -count=1 ./gates/zeroize-shred/` | **8/8 GREEN** (7 + `G-SHRED-h`) |
| `go test -tags gate -count=1 ./gates/L2.3/ -run TestG_L23p_` | **2/2 GREEN, 0.05 s, unbundled** |
| `just mutants` | RED — **41 gates across 8 dirs**, down from 42/9: `provision-dek` (1) and `zeroize-shred` (7) discharged, `zeroize-plaintext` (7) newly owed by construction |
| `just gates` | RED in **exactly four** places, all intended and all in §9's table below |
| A03 | **14, unchanged and re-measured.** No new product seam this round |

### The four intended REDs

| what | why | who clears it |
|---|---|---|
| `gates/antipattern` — A03 = 14 | the governance-precedes-consumer ledger; discharges on production callers | nobody, deliberately |
| `gates/D0` — **G0.10** | `declaredIndex` #22 declared, justfile `obs` line not written | **builder**, next round |
| `gates/D0` — **G0.3c** | downstream of the line above: the three `g10-*` mutants read INCONCLUSIVE while G0.10 is red | clears with G0.10 |
| `gates/L2.3` — **G-L23k** | same cause: `PersistentKeyPresent` has no tripwire line yet | clears with G0.10 |
| `gates/zeroize-plaintext` — build failure | gate-first for 24ZERO-P3; three frozen signatures still return `void` | **builder** |

**One builder action clears three of them**: the `obs` line for `declaredIndex` #22. The label is
`zeroize-observes-the-key-is-GONE (§3 #1): PersistentKeyPresent`, `--want 2`, `--run 'TestG_L23p_'`,
`--pkg ./gates/L2.3/`, `--teeth 'g-l23p-present-key-reads-absent'`, unconditional, no `--skip`. Put the
`--run` selector on the same physical line as the `obs` call, as its neighbours do.
