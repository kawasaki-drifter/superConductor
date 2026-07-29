# REPORT — the builder's half of 24SEAL-P4 (and 24SEAL-P3), plus two reviewer mutants this round rotted

HEAD at start `bbf7e69`; landed `37f4261` (TODO), `fc79443` (seam + product fix), `a22808c` (recipe).
Lane: `REVIEW-24SEAL-P4.md` §3 — three items, all three built and measured.

**Headline for the reviewer, because it is the one thing that cannot wait for §5:** two mutants in
`gates/` are now rotted, and **both were rotted by instructions in `REVIEW-24SEAL-P4.md` itself** — one by
the mandated relabel, one by the mandated product fix. Neither gate lost its teeth: I hand-certified both
mutations in a throwaway clone and both still red their gate. It is the over-application **guards** that
are stale. They are reviewer files and I have not touched them. Details in §5.

---

## 1. What I built

### B-1 — the frozen seam (`services/seal/testseam_darwin.go`)

`PersistentKeyFromEphemeralForTest`, implemented to `gates/L2.3/CONTRACT.md` § "Persistent fail-closed —
FROZEN test seam": borrow semantics, `nil` in → `nil` out, `//go:build darwin && cgo`, its own file.

**No `import "C"`.** A composite literal never names the field's type, so the seam needs the build
constraint (which is what makes `PersistentKey` exist at all) and nothing else. This is the shape the
prover measured in `/tmp/pv32d` before the seam was asked for; I confirmed it compiles and links here.

**Baseline it was written against, run before anything was touched:**

```
$ go test -tags gate -count=1 ./gates/L2.3/
gates/L2.3/g_l23m_persistent_failclosed_test.go:90:12: undefined: seal.PersistentKeyFromEphemeralForTest
FAIL	superconductor/gates/L2.3 [build failed]
```

### B-2 — 24SEAL-P3: the shipping unseal path refuses a zero-length blob

`UnsealDEKPersistent` and its ephemeral twin `UnsealDEK` both indexed `wrapped[0]` with no length guard.
Both now return `ErrUnsealTamper` before the C call. The sentinel is not a free choice: `provision.go:50`
frames this failure as the catchable *"unwrap stored DEK (tampered/foreign?)"* refusal, and callers
discriminate on it.

**Both twins, both directions, measured — not one and inferred for the other:**

| function | guard removed | guard present |
|---|---|---|
| `UnsealDEKPersistent` | `runtime error: index out of range [0] with length 0` (the reviewer's §2 transcript, reproduced) | `ErrUnsealTamper`, 0 bytes |
| `UnsealDEK` (ephemeral) | `panic: runtime error: index out of range [0] with length 0` at `seal_darwin.go:234` | `ErrUnsealTamper`, 0 bytes |

The ephemeral half has no gate, so I proved it with a scratch `_test.go` in `services/seal/`, run and
deleted. It is recorded here as a measurement, not as coverage: **nothing observes the ephemeral empty-blob
refusal, and if it regresses no round will say so.** That is the correct state — the linker prunes that
function from the product — but it should be said rather than left implied by the tick on the persistent one.

### B-3 — the recipe

Three edits, per `declaredIndex` as re-declared at `gates/D0/g10_tripwire_membership_test.go:154-164`:

1. **Tripwire #1 relabelled** `seal-fails-closed EPHEMERAL twins (NOT the shipped family)`, and its two
   hand-printed no-identity fallbacks relabelled to match. It **loses `(§3 #1)`** in all three places.
2. **Two new unconditional observations**, carrying §3 #1 over the family the linker keeps:
   `TestG_L23j_` (`--want 1`) and `TestG_L23m_` (`--want 3`). Neither carries `--skip`: needing no
   identity, no Enclave and no keychain is precisely the fact the old declaration denied, and a
   `--skip unreachable` here would let it back in through the flag.
3. **The sweeping declaration NARROWED, not supplemented.** What is printed now is the SUCCESS direction
   only — the round-trip under a real SE-resident key, and the loader's post-create residency check. No
   line in the recipe now carries the `UNREACHABLE` token *and* a shipped symbol name.

I also deleted the stale comment block above it (it explained the removed declaration) and corrected the
comment above tripwire #1, which still described that line as carrying `docs/00` §3. A comment that
describes a claim the code no longer makes is the thing two reviewer mutants were once defeated by.

**Output, verbatim, the three lines that matter:**

```
  seal-fails-closed EPHEMERAL twins (NOT the shipped family) -> l23seal.test  TestG_L23[abcd]_  [g-l23a-software-key-accepted]  UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared — a SKIP is NOT a pass) · signed as 'Apple Development: …'
                                        the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass.
  seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey -> ./gates/L2.3/ TestG_L23j_  [g-l23j-se-custody-falls-back-to-pbkdf2]  green (1/1 EXECUTED this round)
  seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent -> ./gates/L2.3/ TestG_L23m_  [g-l23m-persistent-wrap-accepts-software-key]  green (3/3 EXECUTED this round)
  seal-persistent POSITIVE round-trip -> services/seal, the SUCCESS direction only  UNREACHABLE-PER-ROUND
```

**Worth reading twice:** on this round tripwire #1 was UNREACHABLE (locked screen), and the two lines
below it were green with real counts. That is the finding's whole point arriving on the first run — the
round now observes `docs/00` §3's seal property on a host where the old mechanism observed nothing at all.

---

## 2. Bite-tested before I trusted the green

The green has to come from the right thing, so I broke it in both directions in a `git clone` at
`/tmp/rcp`, then discarded the clone:

| perturbation | result |
|---|---|
| restore the sweeping `UNREACHABLE-PER-ROUND` line naming all four symbols, **leaving the two new `obs` lines in place** | `G-L23k` **RED**, naming all four — so the narrowing is load-bearing, exactly as the gate's own message promised |
| delete the `TestG_L23m_` observation | `G0.10` **RED** (*"NO observation for declared tripwire … carries PROMPT-PROVE §3 #1"*) and `G-L23k` **RED** (*"NO tripwire line names them"*) |

---

## 3. The measurements

**`go tool nm` on a freshly built `cmd/scd`, re-measured this round rather than inherited** — the four
symbols matching `l23kSymRE`, and the seam is NOT among them (no production caller, which is what puts it
on the A03 ledger and keeps it off the must-be-named set):

```
T superconductor/services/seal.LoadOrCreatePersistentKey
T superconductor/services/seal.SealDEKPersistent
T superconductor/services/seal.UnsealDEKPersistent
T superconductor/services/seal.DeletePersistentKey
T superconductor/services/seal.(*PersistentKey).Close      <- linked, and l23kSymRE cannot see it (the SECONDARY the review deferred)
```

**`G-L23m`, before and after B-2** (`go test -tags gate -count=1 -run 'TestG_L23m_' -v ./gates/L2.3/`):

```
before: PASS (0.01s) · PASS (0.00s) · FAIL — "PANICKED on a zero-length blob instead of failing closed"
after : PASS (0.01s) · PASS (0.00s) · PASS (0.00s)      ok  superconductor/gates/L2.3  0.321s
```

**`G-L23k`** — PASS, logging each of the four and the gate file that observes it.

**`gates/D0`** — every gate green except `TestG03c_RunnerAppliesMutantsAndAssertsRed`, which is the rot in
§5.1. On the committed, clean tree: **34 mutants RED, 1 FAILED TO APPLY, 0 vacuous, 0 inconclusive.**
`G0.10`'s three `g10-*` mutants are back to RED — the INCONCLUSIVE cascade the review recorded cleared
when the recipe landed, as it predicted.

**`just tripwire`** — exit **0**, every line printing its own observed count.

**`just gates`** (`go test -tags gate -count=1 ./gates/...`) — two FAILs, both accounted for:
`gates/antipattern` (A03, below) and `gates/D0` (§5.1). One run also failed `gates/wire`
(`TestGWireD_ReadShapesDecode`, `.run/address` missing after `just run`); it passed on a scoped `-p 1`
re-run and again in the following full run. That is the known parallel-`just run` flake, not this round.

**A03, measured not assumed: 13 → 14**, the new row being
`services/seal/testseam_darwin.go:33:1 PersistentKeyFromEphemeralForTest`. Nothing else moved — the other
thirteen are the standing ledger, unchanged. This is the trade `gates/L2.3/CONTRACT.md` declares.

**`sh scripts/mutants.sh --apply-all gates/L2.3`** — `g-l23a-software-key-accepted` RED,
`g-l23j-refusal-half-provisions` RED, `g-l23j-se-custody-falls-back-to-pbkdf2` RED,
`g-l23m-persistent-wrap-accepts-software-key` **RED against my implementation** (not against the review's
scratch one), `g-l23m-persistent-unseal-degrades-to-open` FAILED TO APPLY — §5.2.

**`just mutants`** — green, and I am recording it as **worth nothing this round**: it is `F-vc-1`'s
instrument, which the review confirmed over-reports by roughly three dozen gates. It did not notice that
one of the two mutants it just certified coverage for cannot run.

---

## 4. Commands, in order

```sh
go test -tags gate -count=1 ./gates/L2.3/                                  # baseline: build failure = the signature check
go build ./... && go test -tags gate -count=1 -run 'TestG_L23m_' -v ./gates/L2.3/
go test -count=1 -run TestScratchEphemeralEmptyBlob ./services/seal/       # scratch, deleted after
go build -o /tmp/scd.check ./cmd/scd && go tool nm /tmp/scd.check | grep ' T superconductor/services/seal\.'
go test -tags gate -count=1 -run 'TestG_L23k' -v ./gates/L2.3/
go test -tags gate -count=1 ./gates/D0/
just tripwire
just gates
go test -tags gate -count=1 -p 1 ./gates/wire/ ./gates/L2.3/
just mutants
sh scripts/mutants.sh --apply-all gates/L2.3
go vet ./services/seal/ && go test ./...
```

---

## 5. The two rotted mutants — diagnosis, hand-certification, and why I did not fix them

Both are reviewer files. `gates/` decides done and I do not write it, so what follows is the diagnosis and
the evidence, not a patch.

### 5.1 `gates/D0/mutants/g11-compile-the-seal-binary-elsewhere.sh` — rotted by the mandated RELABEL

Its mutation applies cleanly. Its **over-application guard** does not:

```sh
if ! grep -qF -- 'obs --label "seal-fails-closed (§3 #1)" --want 4 --skip unreachable \' "${f}"; then
  echo "mutant g11-seal-compile: the seal observation changed too — that is a different mutant" >&2
  exit 1
fi
```

That label is exactly the string `declaredIndex` re-declared this round to
`seal-fails-closed EPHEMERAL twins (NOT the shipped family)`. The relabel is not optional — `G0.10`
compares labels, so the recipe cannot satisfy the frozen declaration and this guard at the same time.

**`REVIEW-24SEAL-P4.md` §2 says: *"I checked the three `g10-*` mutants for rot against my rename: none
anchors on the seal line."* The check was right and its SCOPE was one prefix too narrow** — the `g11-*`
family was authored a round earlier, against the old label, and nothing re-read it.

**Hand-certified: the gate still has teeth.** In a `git clone` at `/tmp/l23m-bite` I applied the mutant's
own mutation (repoint the `go test -c` at `./gates/L2.2/`) and ran `G0.11`:

```
G0.11 FAILED: a tripwire observes something other than what the reviewer declared:
  "seal-fails-closed EPHEMERAL twins (NOT the shipped family)" observes a binary compiled from
  `./gates/L2.2/` and is declared to be about `./gates/L2.3/` — the whole selection moved unit while
  the line read the same
```

So the fix is one string in the guard. The mutation, the gate and the finding are all intact.

### 5.2 `gates/L2.3/mutants/g-l23m-persistent-unseal-degrades-to-open.sh` — rotted by the mandated PRODUCT FIX

Same shape, one round tighter. Its guard is **arithmetic over the file**:

```sh
# After the mutation exactly one `return nil, ErrUnsealTamper` remains, and it is the ephemeral one.
if [ "$(grep -cF 'return nil, ErrUnsealTamper' services/seal/seal_darwin.go)" != "1" ]; then
```

`REVIEW-24SEAL-P4.md` §3 item 2 instructs: *"`UnsealDEKPersistent` … must refuse a zero-length blob …
the ephemeral one is the same three lines and should go with it."* Doing that adds one
`return nil, ErrUnsealTamper` to **each** function, so the file holds four and the post-mutation count is
three. **The mutant and the instruction were written in the same document, and the mutant counts a thing
the instruction changes.**

**Hand-certified: the gate still has teeth,** and it reproduces the prover's pass-32 numbers exactly. Same
clone, the mutant's own `perl` applied by hand:

```
--- FAIL: TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob (0.00s)
    G-L23m FAILED (24SEAL-P4 fix-property 2): UnsealDEKPersistent did not fail closed on a blob it
    cannot unwrap.
      err  = <nil> (want l23seal: sealed blob failed to unwrap — REFUSED (fail closed))
      out  = 113 bytes
```

**The general point, offered as evidence rather than as commentary.** A guard that counts occurrences of a
string across a whole file is coupled to every future edit anywhere in that file, not to the mutation it
is guarding. The `g-l23m-persistent-wrap-accepts-software-key` mutant in the same directory guards
positionally instead (it asserts the ephemeral `SealDEK` refusal is still present, by content) and
survived the identical change untouched, RED on the first run. The two mutants were written together,
against the same file, in the same hour.

**A third thing this round did NOT hit, but will.** `l23kDeterministicSealCallers` scans `gates/**` for
`seal.<Symbol>` in code. The two `obs` lines I added are discharged today because `G-L23j` and `G-L23m`
name those symbols in Go source. **If a future gate observes a seal function only through the product
binary** — which is precisely what `G-L23j` does for the ones it does not also name — the scan will not
see it, and the honest `obs` line will look like a false claim in the other direction. The review names
this residual (§1, "the scan UNDER-counts"). Recording that it now has two live lines depending on it.

---

## 6. `## HOLES`

**`H-p3-atomic-write-unassigned` — the other half of 24SEAL-P3 has no owner.** The row's fix property is
two-part: refuse every malformed blob (mine, done, gated) **and** *"the wrapped-DEK blob is written
atomically (temp + `rename`) so a partial write cannot be mistaken for a real blob"*. The row says whose
unit that is *"is the reviewer's call"*; `REVIEW-24SEAL-P4.md` §3 does not mention it.
`cmd/scd/provision.go:67` is still `os.WriteFile` — truncate-then-write.

I parked it rather than doing it, and the reason is not timidity: **it is not mechanical.** On a FIRST
provision there is no prior blob, so temp+rename converts *"zero-byte `.dek` → refuse to reopen"* into
*"no `.dek` at all → this looks like a first provision → mint a NEW random DEK"* — against a store already
sealed under the old one. Which of those two failures is intended is a design decision with a gate
attached, and there is no gate. Doing an ungated product change on my own initiative, in the round whose
finding is *a safety property that nothing observes*, is the wrong direction on principle and I would
rather hand you the analysis. **My recommendation:** temp+`rename` **plus** a refusal when the sealed store
exists and its `.dek` does not — so a vanished blob is as loud as a truncated one — and one gate that
distinguishes the two. That is a unit, not a line.

**`H-l23k-mutant-owed` — now DUE, and this is the round it comes due.** `G-L23k` is green as of `a22808c`.
The review accepted (§4) that both its mutants — the sweeping declaration restored, and the reference scan
stubbed to find nothing — are owed *"the moment the recipe lands"*. It has landed. My §2 bite-test is the
first of those two by hand (`G-L23k` RED with the sweeping line restored); it is not a recorded mutant and
does not count.

**`H-l23e-untagged-breaks-just-test` — a NEW finding, small, and it makes one target permanently red.**
`gates/L2.3/g_l23e_canary_scan_test.go` carries **no build tag**, while the helper it calls
(`gates/L2.3/canary_needles.go`) is `//go:build gate`. So the untagged build cannot compile the package:

```
$ go test ./...            # this is `just test`
gates/L2.3/g_l23e_canary_scan_test.go:30:13: undefined: scanVolumeForCanary
FAIL	superconductor/gates/L2.3 [build failed]
```

**It predates this round** — I verified it at `bbf7e69` in a clone before reporting it. It is in `gates/`,
so it is yours. It does not affect `just gates` (which passes `-tags gate`), and `just test` "does not
decide done" — but a target that is red for a reason unrelated to anything it is meant to watch is a
control that can no longer signal, which is `docs/04`'s own shape. One build-tag line.

**`H-fd-7-is-unrowed` / `F-vc-1` / `F-vc-2` — carried, unchanged, still unrowed.** The review acknowledged
(§4) that neither role writes `OPEN-FINDINGS` rows and that three of my measured findings have none. This
report adds a fourth (`H-l23e-untagged-breaks-just-test`) and two rot diagnoses. I have no channel for
them beyond this file, and `G0.9`'s `maxKnown` covers cited-but-unrouted ids, not measured-but-uncited ones.

**`H-count1-cost`** — closed by the review, no action.

---

## 7. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing.** `G-L23m` is well-formed: three assertions, a differential anti-vacuity half that a
flatten-to-one-constant-refusal mutation would red, zero-bytes-on-refusal on every path, and a header that
names what it does *not* observe (degrade-to-CLOSED) instead of leaving the reader to assume it is covered.
It costs 0.01 s. `G-L23k`'s re-opened half measures the token against the one fact that falsifies it and
reports VACUOUS rather than silently reverting when the scan finds nothing.

One observation offered as agreement, not objection: the contract's frozen seam is written so that the
seam can **only** be used to observe refusals — it hands back a key and nothing else, so no exported path
can produce a sealed blob under a software key. I read that constraint carefully before implementing,
because the obvious "helpful" version of this seam (return a wrapped blob for the test to tamper with) is
the v1 fail-open with a `ForTest` suffix, and A03 would have stopped protecting it the moment anything
called it. It is right, and it is the reason B-1 is three lines.

---

## 8. State

| | |
|---|---|
| `gates/L2.3` | **green** (`ok 9.677s`), `G-L23m` 3/3, `G-L23k` PASS |
| `gates/D0` | 25 of 26 gates green; `G0.3c` RED on the §5.1 rot |
| `gates/antipattern` | RED at the declared A03 floor, now **14** |
| `just tripwire` | exit **0**, §3 #1 observed by execution for the first time |
| mutants | `gates/L2.3` 4 RED + 1 rotted; `gates/D0` 34 RED + 1 rotted |
| still owed | both `G-L23k` mutants; the two rotted guards; `H-p3-atomic-write-unassigned` |

I cannot declare anything done. The reviewer's mutant pass is what makes this green sufficient, and two of
the mutants it will run cannot currently apply.
