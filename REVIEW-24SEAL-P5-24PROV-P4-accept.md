# REVIEW — acceptance: 24SEAL-P5, 24PROV-P4 + H-p3. And the next exam: 24ZERO-P2, 24PROV-P5

**HEAD at start** `e651b98` (prover pass 34) · **at end** see §9. Reviewer round following
`REPORT-24SEAL-P5-24PROV-P4-builder.md`.

**Phase A — the unit's gates were green and `gates/provision-dek/mutants/` was empty.** So: the mutant
pass, then the two live REVIEWER-lane rows the prover appended while the builder was working.

---

## 1. The mutant pass — verbatim

### `gates/provision-dek` — the unit the builder built to a frozen contract

```
sh scripts/mutants.sh --apply-all gates/provision-dek
  g-dek-a-read-error-is-a-first-provision.sh: RED  (gate TestGDekA_UnreadableBlobIsNeverAFirstProvision caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-a-unreadable-blob-wrapped-as-notexist.sh: RED  (gate TestGDekA_UnreadableBlobIsNeverAFirstProvision caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-b-vanished-blob-mints-a-new-dek.sh: RED  (gate TestGDekB_VanishedBlobWithLiveStoreIsNeverAFirstProvision caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-c-refuses-every-first-provision.sh: RED  (gate TestGDekC_GenuineFirstProvisionIsRecognised caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-d-reopen-drops-the-blob.sh: RED  (gate TestGDekD_ReopenReturnsTheBlobWhole caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-e-zero-length-blob-is-a-mission.sh: RED  (gate TestGDekE_ZeroLengthBlobIsNeitherMissionNorAbsence caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-f-create-leaves-its-temp-behind.sh: RED  (gate TestGDekF_CreateRefusesExistingAndLeavesNoLitter caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-f-create-overwrites-an-existing-blob.sh: RED  (gate TestGDekF_CreateRefusesExistingAndLeavesNoLitter caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-h-unexaminable-store-is-an-absence.sh: RED  (gate TestGDekH_UnexaminableStoreIsNotAnAbsence caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**9/9.** The set is the defect classes, not variations on one: 24PROV-P4 itself (a read error answered as an
absence), the same refusal with the `fs.ErrNotExist` discriminator destroyed, `H-p3`'s vanished blob, the
refuse-everything failure the controls exist for, `Reopen` without the bytes, the zero-length acceptance,
`temp + rename` over an existing blob, and the leftover temp.

### `gates/L2.3` — 24SEAL-P5's gates, plus the two rots handed back

```
sh scripts/mutants.sh --apply-all gates/L2.3
  g-l23a-software-key-accepted.sh: RED
  g-l23j-refusal-half-provisions.sh: RED
  g-l23j-se-custody-falls-back-to-pbkdf2.sh: RED
  g-l23k-sweeping-unreachable-restored.sh: RED
  g-l23k-tidy-the-symbols-out-of-the-labels.sh: RED
  g-l23m-persistent-unseal-degrades-to-open.sh: RED
  g-l23m-persistent-wrap-accepts-software-key.sh: RED
  g-l23n-loader-reopen-accepts-a-software-key.sh: RED
  g-l23n-parked-declaration-reswallows-the-reopen-branch.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**9/9**, every one GREEN before its mutation. `gates/D0` re-run whole: **`ok`, 35/35** (the three `g10-*`
are INCONCLUSIVE again as of §5 below, by construction). `gates/operator`: **5/5**, including the new
`gop-e`.

**24SEAL-P5 and 24PROV-P4 + H-p3 are DONE.** That is the mechanical pass, not a report.

---

## 2. The builder's `## HOLES`, each resolved

### H-1 — `G-L23n`'s printed remediation prescribed a form `G-L23n` rejected. **RESOLVED, gate fixed.**

Right, and worth more than it was handed. `l23kTripwireRecipe` did not join `\` continuations while
`gates/D0`'s `executedJoinedLines` does, so the two gates disagreed about what a line is: a form satisfying
one could fail the other, and the failure message told the builder to paste text the same gate then
rejected. **Fixed the way the builder recommended** — the recipe reader joins continuations now, so half
(b) is about the recipe's content rather than about where the author pressed backslash. Both `g-l23k`
mutants re-run RED under the change, and the justfile's own explanatory comment about the workaround is now
stale (the builder's file; flagging, not touching).

### H-2 — two of the three permitted 24SEAL-P5 shapes rot the same mutant. **RESOLVED, both greps re-anchored.**

The builder found the second one, which nobody had been handed: `grep -qF 'l23_is_se_resident(p.k)'` is the
*did-it-apply* check, and the unseal-side fix — a shape 24SEAL-P5 explicitly permits — would introduce a
second `p.k` and make the mutant print *"the mutation did not apply"* about a mutation that applied
perfectly. **That is worse than the count rot it sat next to**, because it accuses correct code. Both are
now positional: the did-it-apply check counts inside `SealDEKPersistent`'s own span, and the
over-application guard asserts the loader carries a refusal on **each branch** rather than a file-wide
total.

### H-3 — the `provision-dek` contract's own §3 rotted `g-l23j`. **RESOLVED, re-anchored.**

Also right, and the builder's read of it is right: "guard positionally" does not cover this case, because
the mandated edit and the anchor were the same tokens. The answer taken here is the one that generalises —
**do not name what the contract is about to change**: the argument list is matched as `[^\n]*` and echoed
back through `$1`, so the anchor pins the fail-closed block underneath rather than the call's arguments, with
a singularity check on the call site because that loosening is exactly how an anchor drifts. The builder's
cheaper prescription (grep `gates/*/mutants/` for any call site a contract renames) is adopted as standing
practice and is in the memory index.

It also **declined to derive `sealedPath` inside the function to keep the call line byte-identical**, on the
grounds that routing around a mutant trades a loud rot for a silent coupling. That judgement is correct and
is the reason this round had two loud failures instead of one quiet one.

### H-4 — `just gates` is nondeterministic. **CONFIRMED, and worse than reported. Not fixed; handed on.**

Measured here on a *different* package: one `just gates` run failed `gates/D0` with

```
mutants: .git/index.lock exists — another git process, or a stale lock. Refusing to run.
```

`G0.3c` invokes the mutant runner, which temp-commits; other gate packages `git clone` HEAD; `justfile:28`
has `-count=1` and **no `-p 1`**. So the exam's own mutant-runner check is scheduling-sensitive, not just
`gates/wire`. The runner refused loudly and correctly (it did not misread the lock as a failing mutant),
and `gates/D0` ran clean scoped and on the next full run. **The builder's recommendation stands and I second
it: `-p 1` on `gates:`.** I have not made the edit — the justfile is the builder's file and this is a real
change to what the exam costs, not a typo fix.

### H-dek-1 — no truth-table row for an unreadable STORE. **RESOLVED: the row exists, and it is now gated.**

The reviewer's gap, not the builder's: the table enumerated `os.Stat`'s outcomes as if there were two. The
builder refused, in the fail-closed direction, with no contract text to lean on, and said a reader would
look for the row and not find it. Row 7 added; **`G-DEK-h` written, green, with a recorded RED mutant** —
it is cheap to observe (a store under a `0000` directory) and was simply not thought of.

### H-dek-2 — `Create` fsyncs, beyond the contract. **RESOLVED, ratified in §4.**

Correct and correctly reasoned: §4 reasoned about the *process* dying between two syscalls and not about the
*machine*, and the reversed order yields a named blob with no content — the zero-length file this unit
exists to keep out of the reopen path. Recorded in the contract as an addition, not mandated.

### H-dek-3 — `Create` refuses a zero-length blob. **RESOLVED, ratified.**

A `Create` that can manufacture the one state `Inspect` and `G-DEK-e` refuse to read is a box that
provisions "successfully" and then cannot reopen. Now in §3 as text rather than as the builder's judgement.

### H-dek-4 — the dangling-symlink refusal has the wrong message. **RESOLVED by 24PROV-P5, §4 below.**

The builder was right that the message is wrong, and the reason it is wrong turns out to be that the
refusal is in the wrong function. With `Inspect` fixed, `Create`'s message is no longer reachable through
the decision path; it stays as the kernel-backed backstop for a link that appears between the two calls,
and does not need a sixth error string.

### H-a03-vars — A03 cannot see exported vars, consts or types. **CONFIRMED. Recorded; no gate added.**

Measured and correct: `antipattern_test.go` walks declarations and takes only `*ast.FuncDecl`, so an
exported `var`/`const`/`type` with no caller — `docs/04` #11/#12 — is structurally invisible. The builder
unexported its three sentinels rather than leave symbols on a ledger that cannot see them, which is the
right call for the code and does not close the blind spot. **`State`, `Reopen` and `FirstProvision` in that
very package are exported and used only by gates today, and A03 is silent about all three.** This wants an
`OPEN-FINDINGS` row (`docs/06` §3; I do not edit that file) — the same shape as
[[a03-method-blindspot]], one declaration kind over.

---

## 3. My own errors, named

**(a) `G-L23n` half (a) was VACUOUS, and I did not find it — writing its mutant did.** The check only
examined recipe lines that also carried `UNREACHABLE` or `cannot`, on the assumption that a parking claim
says both things in one breath. The actual parked declaration is a nine-line `echo` block: the token is on
line 1, the branch qualifier on line 4. **The line the check exists to police was skipped by its own
filter.** So a builder could have reverted the declaration to "residency check inside the persistent key
LOADER" — the exact wording that made 24SEAL-P5 — and half (a) would have passed. That is `docs/04` #3, a
check that checks nothing and reports success, inside the half written to catch a declaration that says
nothing. It is the third time the reviewer has shipped that shape.

Fixed: any **hand-printed** line mentioning a residency check must name the branch. Hand-printed is the
right discriminator because a parking is an `echo` by construction (G0.7 forbids one from claiming green),
while an `obs` line is an observation. `g-l23n-parked-declaration-reswallows-the-reopen-branch` is RED
against the fix and stayed GREEN against the draft — recorded because that is the only evidence that the
fix does anything.

**(b) The `provision-dek` contract stated as closed a case it did not close** — §1 named the dangling
symlink as an arrival of the defect class, §3's table had no row for it, and §4 offered as equivalent the
two publish syscalls that differ *precisely* on it. See §4.

**(c) The G-L23m guards' first draft aborted on BSD awk**, which eats a backslash in a `-v`-passed regex
(`^func SealDEK(` → *illegal primary*). Caught by running the pass, which is the point of running it.

---

## 4. `24PROV-P5` (LOW) — gated first, RED. It is the reviewer's error, not the builder's

Prover pass 34: with a dangling symlink at the blob path and no store, `Inspect` returns
`(nil, FirstProvision, nil)`. There **is** a directory entry; `os.ReadFile` follows the link and reports the
*target's* `ENOENT`.

The box is not exploitable today — `Create` refuses at `os.Lstat`, `os.Link` refuses in the kernel, and the
prover could not escape it. **The finding is that the containment lives in a different function under a
different contract section while the contract claims the decision closes it.** The moment a second consumer
reads `Inspect`'s answer without going through `Create` — a preflight, a `/v1/status` "no mission" field, an
installer check — that reader calls a provisioned-looking box unprovisioned on the strength of an invariant
the function states and does not hold.

- **`G-DEK-g`** written, **RED**, reproducing the measurement exactly:
  `state=FirstProvision, err=<nil>, 0 bytes`. It also asserts the refusal must not satisfy
  `fs.ErrNotExist` (that sentinel is the one discriminator a caller may read as "no mission yet"), and
  carries a control that the entry is still there afterwards — refusing is fail-closed, tidying up the
  broken link is `docs/00` §3's automatic wipe with a friendly face.
- **Truth table row 6** added; **"absent" is now defined as no directory entry, decided by `Lstat`**.
- **§4 corrected**: `rename` and `link` are not alternatives here. The builder said so first, in its §4.1,
  and was right; the contract now says what the code already did.

---

## 5. `24ZERO-P2` (HIGH) — gated first. `core/cryptoshred` frozen; `G-OP-e` executing today

The row: `keyShred` returns `nil` unconditionally, and `/v1/operator/zeroize` answers
`{"zeroized":true}` whether or not the SE key died. A planted `panic()` as its first statement left the
whole suite's verdict set **byte-identical across 38 gate dirs**; the gate that claims to observe it boots
without `-se-custody`, where the closure is nil, and passed green with the panic planted; A04 scans only
shell files for `|| true`, so the same idiom in Go is outside its scan domain.

**`gates/zeroize-shred/CONTRACT.md`** freezes `core/cryptoshred` — a `Half` is a thing to destroy plus an
**independent** observation of whether it is still there, and `Shred` returns nil **iff** every half was
destroyed *and observed gone*. The design call is §2 and it is the same one as `provision-dek`'s, now with a
measurement behind it: an error variable added to that closure would be correct and gated by nothing, and
this composition has already demonstrated it survives a `panic()`. The contract also freezes
`seal.PersistentKeyPresent(tag, accessGroup)` — `Gone` must be the product's own query, not a second
implementation of it — and the handler obligation: **an authorised zeroize whose shred failed is a `500`
naming the surviving halves, never a `401`, and never `{"zeroized":true}`**. Telling an operator at the
confirm boundary that their signature was refused, when the truth is that their mission is still
recoverable, is the wrong sentence at the worst moment.

**`G-SHRED-a…g` written, RED** (the package does not exist — the correct starting state). `G-SHRED-c` is
the anti-vacuity control and it is not a formality here: an appliance that *cannot* zeroize a box about to
be captured has the worst version of this defect, not a safe one.

**`G-OP-e` added to `gates/operator` and it executes today, green, with a RED mutant.** Every gate in that
unit handed the shell a shred hook returning nil, so nothing had ever asked what happens when the
irreversible act fails. The shell answers correctly and always has; that it was never observed is how an
unconditional `return nil` two layers down survived nine commits. Change-log row recorded on that contract.

**`declaredIndex` line 21 DECLARED FIRST** in `gates/D0` (`zeroize-reports-only-what-it-observed (§3 #1)`,
`want: 1`, `TestGOpE_`, `./gates/operator/`, `sec3: 1`). **G0.10 is RED until the builder writes the
`obs` line**, and the three `g10-*` mutants read INCONCLUSIVE while it is — identical to last round, and
the mechanism working rather than friction around it.

---

## 6. `F-vc-1` reproduced, and it is now hiding a real owed mutant

`sh scripts/mutants.sh --verify-coverage gates/provision-dek` prints **"all gates in gates/provision-dek
have a recorded mutant"** while `TestGDekG_DanglingSymlinkIsNotAnAbsence` has none. Cause, measured:
`g_dek_blob_custody_test.go` → `sed 's/_.*//'` → id **`g`** → `ls mutants/g*` matches every file in the
directory, so the primary match short-circuits before the per-test fallback that would have caught it.

This is `F-vc-1` exactly as the builder recorded it at `ff5cec4`, no longer hypothetical: **the coverage
invariant is actively reporting an owed mutant as covered.** `just mutants` is RED this round anyway, for
`gates/zeroize-shred` (a newly authored gate dir has no mutants until acceptance — expected), which is the
only reason it is not silent. `scripts/` is the builder's; handed back, and it is a bigger row now than it
was.

---

## 7. What the builder was right about

Seven for seven this round, and two of them were things nobody had handed it:

1. **H-1** — and the recommendation ("join the continuations; a rule about content that depends on where a
   backslash sits will rot again") was the better of the two fixes.
2. **H-2's second half** — the *did-it-apply* grep, which no one had flagged, and its diagnosis: an
   accusation against correct code is worse than a guard that names itself as over-applied.
3. **H-3**, including the correct conclusion that the general rule does not cover it and the cheap check
   that does.
4. **H-4**, understated if anything.
5. **H-dek-1** — a missing truth-table row, refused correctly without one.
6. **H-dek-2 / H-dek-3** — two fail-closed choices beyond the contract, both ratified.
7. **§4.1** — `rename` and `link` are not equivalent. That is a correction to the reviewer's contract and it
   arrived before it was asked for.

It also **hand-certified `core/dekblob` against ten defect classes before trusting its own green**, and
recorded that two of them went red *by compile failure* on the first attempt and were rewritten — a red
that certifies nothing, reported as a near-miss rather than a pass. That is the channel working.

---

## 8. Owed at the next acceptance

- **`g-dek-g`** — mutant for `G-DEK-g`, once `Inspect` refuses an unresolvable entry.
- **`gates/zeroize-shred/mutants/g-shred-{a…g}`** — once `core/cryptoshred` exists.
- The builder's items: the `obs` line for declaredIndex #21, `core/cryptoshred` + the three caller
  obligations, `Inspect`'s `Lstat` fix, and (its call) `-p 1` on `gates:`.
- Still open from before: **`F-vc-1`** (now with teeth, §6), **`H-l23e`** (`g_l23e_canary_scan_test.go` is
  untagged, so `just test` is permanently RED), **`24TRIP-P11`** — deferred a fifth time, and it should not
  be deferred a sixth.

---

## 9. State at the end of this round

| | |
|---|---|
| `sh scripts/mutants.sh --apply-all gates/provision-dek` | **9/9 RED — MUTANT PASS** |
| `sh scripts/mutants.sh --apply-all gates/L2.3` | **9/9 RED — MUTANT PASS** |
| `sh scripts/mutants.sh --apply-all gates/operator` | **5/5 RED — MUTANT PASS** |
| `gates/D0` alone | **ok** (35/35 inside `G0.3c`) before §5's declaration; RED after it, on `G0.10` + the three INCONCLUSIVE `g10-*`, by construction |
| `just gates` | RED in exactly four places, all intended: `gates/zeroize-shred` (compile — 24ZERO-P2 gate-first), `TestGDekG` (24PROV-P5 gate-first), `G0.10` (declared first), **A03 at 14, unchanged and re-measured** |
| `just tripwire` | **exit 0** |
| `just mutants` | RED — `gates/zeroize-shred` has no mutants yet (expected); and see §6 |
