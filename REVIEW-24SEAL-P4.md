# REVIEW — 24SEAL-P4 (and 24SEAL-P3): the fix I accepted last round declared a live safety control unobservable

HEAD at start `16d40f0`. Lane: `OPEN-FINDINGS` **24SEAL-P4** (HIGH, `OPEN · REVIEWER`, prover pass 32) with
**24SEAL-P3** (MED, `OPEN · REVIEWER`, pass 26) folded in — it lives in the same function and costs one
extra assertion.

**This is a correction to my own last round.** `REVIEW-24SEAL-P2.md` accepted a remediation whose entire
content was a sentence saying the shipping seal family cannot be observed. The sentence is false. Both of
its fail-closed refusals execute on this unbundled host in **0.01 s**, and I have now run them.

---

## 1. What I did

| | |
|---|---|
| **`G-L23m` ADDED** | `gates/L2.3/g_l23m_persistent_failclosed_test.go` — three assertions on the family `go tool nm` shows `cmd/scd` actually links. RED at HEAD (gate-first). |
| **`G-L23k` REOPENED** | its `UNREACHABLE-PER-ROUND` half is no longer an unmeasured token. RED at HEAD. |
| **`G0.10` `declaredIndex` RE-DECLARED** | §3 #1 re-pointed off the ephemeral twins onto the shipping family; two lines added. RED at HEAD. |
| **Two mutants written and bite-tested** | `g-l23m-persistent-wrap-accepts-software-key`, `g-l23m-persistent-unseal-degrades-to-open` — 2/2 RED. |
| **Contracts** | `gates/L2.3/CONTRACT.md` freezes the test seam the builder owes; both contracts get change-log rows (`docs/06` §3). |

### G-L23m — the shipping seal family's refusals, by EXECUTION

Three tests, `//go:build gate && darwin && cgo`, no signing identity, no Secure Enclave, no keychain, no
network:

1. `SealDEKPersistent(non-SE-resident key, dek)` → `ErrNotSEResident`, **zero bytes**.
2. `UnsealDEKPersistent(key, foreign 113-byte blob)` → `ErrUnsealTamper`, **zero bytes**, caller's buffer
   unmutated, and **not** `ErrNotSEResident`.
3. `UnsealDEKPersistent(key, zero-length blob)` → `ErrUnsealTamper`, no panic. **This is 24SEAL-P3.**

Assertion 3 is RED against HEAD's product for the reason the row states — `wrapped[0]` on an empty slice:

```
=== RUN   TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob
    G-L23m FAILED (24SEAL-P3): UnsealDEKPersistent PANICKED on a zero-length blob instead of
    failing closed: runtime error: index out of range [0] with length 0
--- FAIL: TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob (0.00s)
```

Assertions 1 and 2 **PASS at HEAD, in 0.01 s and 0.00 s** — which is the finding: they are the two things
the round declared it could not see.

### G-L23k — `UNREACHABLE` was an escape token, and I wrote it

The gate's own header said the token *"must not be its escape hatch"*. Its code said
`strings.Contains(line, "obs ") || strings.Contains(upper, "UNREACHABLE")`. The header was not the defect;
the `||` was. This is `docs/06`'s instruction-as-armour-over-the-blind-spot shape, and it took exactly one
round to be used.

The token is now measured against the one fact that falsifies it: **a symbol declared UNREACHABLE-PER-ROUND
while a deterministic gate calls it is a false declaration.** The measurement is a scan of `gates/` for real
code references, with comments, interpreted strings, raw strings, non-importing files and `livegate`-
constrained files all excluded — each with its own negative control, run on synthesized input **before** the
repo is trusted to the scanner (`l23kCheckRefScanner`). Anti-vacuity: if the scan finds no caller at all,
the gate reports VACUOUS rather than reverting to the old behaviour in silence.

**Named limit, not hidden:** the scan UNDER-counts. A gate can observe a seal function without naming it —
`G-L23j` boots the real `scd`, which calls the family in-process — so a symbol observed only through the
binary still looks uncalled and may keep an UNREACHABLE label. For the same reason I deliberately did **not**
impose the reverse rule ("an `obs` line may not name a symbol no gate calls"): it would red on a legitimate
through-the-binary observation.

### G0.10 — the §3 ledger said the wrong line carries §3 #1

`seal-fails-closed (§3 #1)` declared `sec3: 1` over `TestG_L23{a,b,c,d}`, which exercise symbols the linker
prunes from the product. Re-declared: that line becomes `seal-fails-closed EPHEMERAL twins (NOT the shipped
family)` and **loses `sec3: 1`** — it keeps its place in the index, because "not §3" is not "deletable in
silence" — and §3 #1 moves onto two new entries, `TestG_L23j_` (`want: 1`) and `TestG_L23m_` (`want: 3`).

---

## 2. The measurements, verbatim

**Baseline at HEAD before my changes** — `go test -tags gate -count=1 ./gates/...`: every package `ok`, one
FAIL, `TestA03_NoTestOnlyExports` at its declared floor of **13**. So each red below is attributable.

**Pre-flight in a throwaway `git clone`** (`/tmp/l23m`), with a *scratch* implementation of the frozen seam
and a *scratch* bounds check — proving the gate can go green before handing it over, not only that it can go
red:

```
--- PASS: TestG_L23m_PersistentWrapRefusesNonSEKey (0.01s)
--- PASS: TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob (0.00s)
--- PASS: TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob (0.00s)
ok  superconductor/gates/L2.3  0.412s
```

**Mutants, bite-tested in the same clone, 2/2 RED** — and both reproduce the prover's pass-32 numbers exactly:

| mutant | `.gate` | result |
|---|---|---|
| `g-l23m-persistent-wrap-accepts-software-key` (delete `SealDEKPersistent`'s residency refusal) | `TestG_L23m_PersistentWrapRefusesNonSEKey` | **RED** — `out = 113 bytes` |
| `g-l23m-persistent-unseal-degrades-to-open` (`return wrapped, nil` instead of `ErrUnsealTamper`) | `TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob` | **RED** — `out = 113 bytes` |

Both carry over-application guards asserting the EPHEMERAL twins' refusals survive intact, and both verify
against **code** — the doc comments above those functions still describe refusals and are left in place on
purpose (`docs/04` #5).

**`G-L23k`, RED at HEAD, naming all four:**

```
FAIL (24SEAL-P4): the tripwire recipe declares these seal functions UNREACHABLE-PER-ROUND, and a
DETERMINISTIC gate calls each of them in every round:

  DeletePersistentKey          called by: gates/L2.3/g_l23j_se_custody_test.go
  LoadOrCreatePersistentKey    called by: gates/L2.3/g_l23j_se_custody_test.go
  SealDEKPersistent            called by: gates/L2.3/g_l23m_persistent_failclosed_test.go
  UnsealDEKPersistent          called by: gates/L2.3/g_l23m_persistent_failclosed_test.go
```

**`G0.10`, RED at HEAD**, naming the three declarations the recipe must satisfy.

**And the whole round converges.** With a draft recipe in the clone — two `obs` lines plus a narrowed
unreachable declaration — `G0.6`, `G0.7`, `G0.8`, `G0.10`, `G0.11` are **all green** (`ok gates/D0 3.982s`),
`G-L23k` passes, `gates/L2.3` is `ok 9.523s`, and `just tripwire` exits 0 printing:

```
seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent
    -> ./gates/L2.3/ TestG_L23m_  [g-l23m-persistent-wrap-accepts-software-key]  green (3/3 EXECUTED this round)
seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey
    -> ./gates/L2.3/ TestG_L23j_  [g-l23j-se-custody-falls-back-to-pbkdf2]  green (1/1 EXECUTED this round)
seal-persistent POSITIVE round-trip  -> the wrap/unwrap ROUND-TRIP under a real SE-resident persistent key, and the  UNREACHABLE-PER-ROUND
                                        post-create residency check inside the key loader. NARROW BY CONSTRUCTION (24SEAL-P4) ...
```

**A03, measured not assumed:** with only the seam added, the ledger goes **13 → 14**, the new row being
`services/seal/...:6:1 PersistentKeyFromEphemeralForTest`. Nothing else moves.

**`gates/D0` now carries TWO reds, and the second is a consequence, not breakage.** With `G0.10` RED by
design, `--apply-all gates/D0` reports its three `g10-*` mutants **INCONCLUSIVE** — *"the gate was already
failing on the UNMUTATED tree; this mutant certifies nothing"* — so `G0.3c` fails too. That is `24RUN-P1`'s
own mechanism working: a red gate certifies 100% of its mutants, and the runner now refuses to pretend
otherwise. It is unavoidable for any gate-first red inside `D0`, and it clears when the recipe lands. I
checked the three `g10-*` mutants for rot against my rename: none anchors on the seal line — they anchor on
`record-tamper-EVIDENT (DDL)`, `TestGStoreI_TraversalTagFailsClosed` and `sandbox-denies-network`. All 24
other `D0` gates are green.

**One draft error worth recording, because it is evidence about `G0.7`:** my first narrow declaration put
`UNREACHABLE-PER-ROUND` on the *second* printed line, and `G0.7` correctly flagged the first as a
hand-printed index line claiming an observation. Fixed in the draft. It also demonstrates reason (3) of the
finding directly — `G0.7` accepts the `UNREACHABLE` token on any hand-printed line without ever measuring
it. See §5.

---

## 3. What the builder must do

1. **The frozen seam.** `services/seal`, an ordinary (non-`_test.go`) file, `//go:build darwin && cgo`:
   `func PersistentKeyFromEphemeralForTest(e *EphemeralKey) *PersistentKey`. Signature, borrow semantics
   and the `nil` case are frozen in `gates/L2.3/CONTRACT.md`. **cgo is not permitted in `_test.go` files** —
   that is why this cannot live in the gate. It costs the A03 row above; that is the accepted trade.
2. **24SEAL-P3:** `UnsealDEKPersistent` (and its ephemeral twin `UnsealDEK`, same defect at
   `seal_darwin.go:230`) must refuse a zero-length blob rather than index `wrapped[0]`. My gate covers the
   persistent one; the ephemeral one is the same three lines and should go with it.
3. **The recipe.** Two `obs` lines and a narrowed unreachable declaration, per the labels/counts now in
   `declaredIndex`. The sweeping declaration must be narrowed, not merely supplemented — `G-L23k` reds on
   an UNREACHABLE claim about an observed symbol even if an `obs` line also exists, because the operator
   still reads the false sentence.

---

## 4. The builder's `## HOLES`, each resolved or deferred

**`H-seal-label-overclaims` — RESOLVED, and the builder was right.** It said `seal-fails-closed (§3 #1)`
asserts §3 #1 over four symbols the binary does not contain, that only the reviewer may re-declare, and that
it would not relabel a frozen declaration to make its own fix look complete. All three correct. Its proposed
end-state — move §3 #1 into `parkedSection3` beside `sandbox-denies-network`, since it has no deterministic
carrier — was the right call **on the information it had**, and is now wrong: `G-L23m` is that carrier, in
0.01 s. Re-pointed rather than parked, recorded in `gates/D0/CONTRACT.md`.

**`H-l23k-mutant-owed` — ACCEPTED, still owed, and now due at acceptance.** `G-L23k` has no mutant. It
cannot have one yet: it is RED at HEAD again, and `24RUN-P1`'s baseline-green rule means a mutant certifies
nothing against an already-red gate. Both `G-L23k` mutants (the sweeping declaration restored; the
reference scan stubbed to find nothing) are due the moment the recipe lands. The builder is also right that
nothing mechanical will remind anyone — see below.

**`H-vc-scale` / `F-vc-1` / `F-vc-2` — CONFIRMED LIVE, and DEFERRED to the next reviewer round with the
reason stated.** `scripts/mutants.sh` is my instrument and the builder correctly refused to touch it. I
reproduced the lie on my own work in this round: after adding `G-L23m` and its two mutants,

```
$ just mutants
all gates in gates/L2.3 have a recorded mutant
```

— while `G-L23k`, `TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob` and eight other `gates/L2.3` gates
have no runnable mutant that selects them. The mechanism is exactly as reported: `sed 's/_.*//'` collapses
`g_l23k_…` to the bare id `g`, `ls mutants/g*` then matches everything, and the per-GATE rule that would
catch it is fenced behind `gate_count -eq 1`.

**Why I am not fixing it in this commit.** I ran the builder's proposed predicate across the tree myself and
got **38** uncovered gate functions, over a partly different set of directories than the builder's 35 —
`gates/D0`, `L1.2`, `L1.3`, `L2.4`, `SPINE/s1` appear in mine and not theirs; `operator-runtime`,
`provision`, `guard-output` in theirs and not mine. The divergence is real and it is about the predicate,
not the tree: `-run` patterns are unanchored regexes, so one broad `.gate` legitimately covers a family and
illegitimately covers a neighbour. Landing a half-considered predicate into the project's own
*definition of done* — on top of a round that already hands back three reds and a product fix — is the
cheapest-green failure this loop exists to prevent. **It is the first item of the next reviewer round**, and
the honest statement in the meantime is that `just mutants` currently over-reports coverage by roughly three
dozen gates and the honesty lives in hand-written markings.

**`H-fd-7-is-unrowed` — acknowledged, still unrowed, and I cannot fix it.** Neither role writes
`OPEN-FINDINGS` rows. `F-fd-7`, `F-vc-1` and `F-vc-2` are now three builder findings with real measurements
and no row; `G0.9`'s `maxKnown` declaration exists for cited-but-unrouted ids and not for
measured-but-uncited ones. Recording the count here is all the channel I have.

**`H-count1-cost` — accepted, no action.** `-count=1` on `just gates` is correct and the ~2 min cost is the
price of an uncacheable exam. `gates/D0` at ~112 s dominates it.

---

## 5. What this round does NOT close

The finding names four reasons the defect survived. I closed two.

| reason | status |
|---|---|
| (1) `G-L23k`'s oracle is naming, not truth | **CLOSED** — measured against deterministic callers. |
| (2) `G0.6` cannot see a declaration printed above the parked heading | **OPEN** — it is `24TRIP-P11`'s fix-property (2), not addressed here. |
| (3) `G0.7` permits `UNREACHABLE` on any hand-printed line, unmeasured | **OPEN** — the narrow declaration this round produces still rides on that carve-out. I closed the token for the *seal family specifically*, at the symbol level, not universally. |
| (4) no mutant reaches the persistent path | **CLOSED** — two, both RED. |

**`24TRIP-P11` is deferred a THIRD time and I am naming it as a cost, not a decision I am comfortable with.**
It is HIGH, it is the same defect class as this row (the prover calls this the third occurrence), and its
remedy — deleting `G0.6`'s `declaresLive()` exemption, bounding `parkedCommands`, moving the anti-vacuity
floor onto entries *judged* — is small in `gates/D0` and large in the justfile: all eight parked entries run
green here and would have to move into the executed block, each needing a declared line, a count and teeth.
Landing that in the same commit as three seal reds and a product fix would produce a round nobody can
discharge. It and `F-vc-1` are the next round's two items, in that order.

**Also deferred, with reason:** the finding's SECONDARY — `l23kSymRE` is blind to METHODS, so
`services/seal.(*PersistentKey).Close` is linked and unnamed. The prover marks it not §3-load-bearing today,
and widening the symbol filter would pull `(*SealedStore).Put`, `Zeroize` and every other linked method into
the must-be-named set, burying the seal declaration in noise for no §3 gain. It is the same blindspot as
`a03-method-blindspot` and it will recur; recorded so it is not lost.

---

## 6. My own errors, named

- **The escape hatch is mine.** I wrote `G-L23k` last round with a header forbidding the `UNREACHABLE`
  escape and a body granting it, and I wrote the sentence *"Both discharge this gate; silence does not"*
  that made it explicit policy. The builder then used it — correctly, within the rule I gave it — and I
  accepted the result. Four consecutive green reports were once wrong because the reviewer "verified" them
  by reading; this one was wrong because the reviewer verified the direction it expected to be attacked and
  took the other direction on trust.
- **I accepted a `[MEASURED]`-flavoured claim I did not measure.** The declaration carried the word
  *measured* and three OSStatus numbers, all of which are true — of `LoadOrCreatePersistentKey` and the
  positive path. It then generalised to *"wrap/unwrap fail-closed for this family"*, which is neither, and I
  did not separate them. The two refusals cost 0.01 s to check and I had a `/tmp` clone open at the time.
- **I nearly shipped an unsatisfiable gate.** `G-L23k`'s new rule requires `obs` lines the builder is
  *forbidden* to add — `G0.10` reports an undeclared observation as `smuggled-in`, exactly as the builder
  recorded in its §2. I caught it only when writing §3 of this document, and the fix (re-declaring
  `declaredIndex`) is reviewer work I would otherwise have left out of a round that demanded it. A gate the
  other role cannot discharge is a wall, not an exam.
- **My draft recipe failed `G0.7`** on the first attempt, as recorded in §2. The gate caught me; I did not
  catch myself.
