# TODO — the two builder-lane residuals r61 handed back

**Round:** builder pass after `REVIEW-r61-accept-hostile-job-repair-the-zeroize-staging-rot.md` (HEAD `5e0c027c`).
**Mode:** ATTENDED / Track B. This file is my memory, not a gate and not a decision.

---

## 0. WHY THERE IS NO UNIT TO BUILD THIS ROUND, STATED BEFORE THE WORK

`docs/02`'s next un-built gated unit is not what r61 handed over. r61 §8 names exactly two things still
owed, and both are **BUILDER lane** and both are **product-code prose asserting a property that has been
MEASURED FALSE** — `docs/04` #5, and this project's own law *comments are not evidence* (two reviewer
mutants have already been defeated by prose describing behaviour the code no longer had).

That makes them small in diff and not small in kind: each sentence is the thing the next builder greps
before deciding what is safe to change, and each one currently points the wrong way.

**What I checked before accepting that framing** (so this is not "the builder found nothing to build"):

- `gates/rest-plaintext` → `ok 4.780s` at HEAD; `G-REST-e` and the A03 ledger arm (`24SPILL-P21`'s two
  remedies) are on disk and GREEN. `gates/antipattern` A03 = 14, the committed deliberate RED.
- `24SPILL-P21`'s row lane is **`OPEN · REVIEWER`** — NOT `(gate first; then BUILDER)` like P18/P22/P23.
  Its two FIX SHAPES are both exam-side and both landed at `8980000d` by the reviewer.
  **So the P21 residual that is genuinely mine is the one piece of it that lives in `cmd/scd`: the false
  sentence the finding quotes.** (Item 1.)
- `24SPILL-P22`/`P23` are built (`91bf986e`) and mutant-certified (`gates/hostile-job` 8/8 RED, r61).
- The tree is clean; no stray `// MUTANT` block survives in `cmd/` or `services/`.

---

## 1. ITEM 1 — `cmd/scd/compute.go:339-340`, `24SPILL-P21`'s own quoted sentence

**The sentence, verbatim:**

> `TWO LINES IN TWO PACKAGES ARE WHAT MAKE THE SENTENCE ABOVE TRUE; removing either one restores the finding,`
> `and only the gate holding a descriptor across this call can tell.`

**Measured by prover pass 93 (`24SPILL-P21`):** first clause TRUE, second clause FALSE, *and the asymmetry
is total*.

| mutation | what the exam did |
|---|---|
| M1 — the jail's half reverted (`defer os.RemoveAll(work)` unconditional) | `TestGRestD` FAIL — the descriptor arm tells, exactly as written |
| M2 — the handler's half removed (`runner := e.runner`), **it compiles** | 65 pkgs, 64 `ok`. `rest-plaintext ok`. Only movement in the whole exam: the permanently-RED A03 ledger, 14→15 |

`G-REST-d` — the arm "holding a descriptor across this call" — calls `sandbox.NewRunner()` and
`sandbox.WithWorkBase(runner, runRoot)` **itself**. It COMPOSES the rebase, so it observes the jail's half
and is structurally incapable of observing the handler's. ⭐ *an arm that observes a composition must not
compose it.*

**What is owed:** the comment must say which arm actually tells for WHICH half — `G-REST-d` (effect, the
descriptor) for the jail's line, `G-REST-e` (`gates/rest-plaintext/g_rest_composition_test.go`, AST identity
over this file) for this handler's line — and must not go on claiming one arm covers both.

**Do NOT** silently soften it to "a gate can tell". The value of the sentence is that it names the detector;
a corrected sentence that names none is a smaller lie, not a truth.

**Verification before I write a word (my own rule — prove the check bites):**
apply the recorded mutant `gates/rest-plaintext/mutants/g-rest-e-the-handler-does-not-rebase-the-jail.sh`
(this is M2) and measure, in the SAME run: `G-REST-d` GREEN, `G-REST-e` RED. Then `git checkout -- cmd/`.
If that comes out any other way the correction I am about to write is itself an overclaim and I stop and
report instead.

## 2. ITEM 2 — the `24STAGE-P4 restored` overclaim, `services/knowledge/staging_shred.go`

`gates/hostile-job/CONTRACT.md` §5.6 (reviewer/prover hand, 2026-08-04) records that the first `G-HJ-f`
fixture was **VACUOUS** — the gate stayed GREEN under the very mutant it exists to catch — because
`containmentRefusal` + the no-follow rule protect an out-of-bound target in **both** threat models. Path A
and path B reach outside the root identically: not at all.

⭐ **'24STAGE-P4 RESTORED' WAS AN OVERCLAIM.** The bound is REAL but NARROWER: in an `operatorSupplied` tree
the destroyer must not silently RESTORE a mode the OPERATOR set and descend to destroy what is behind it.

**Two sites carry the overclaim** (`grep -n "24STAGE-P4" services/knowledge/staging_shred.go`):

- [ ] `:1037-1039` — `ShredStagingDir`'s doc: *"pointing this tree at ShredOwnedRoot restores 24STAGE-P4
      (the operator's file OUTSIDE the tree overwritten with random bytes, 200 {"zeroized":true} over it)"*
- [ ] `:1136-1139` — `StagingHalf`'s body comment: *"routing those two lines through ShredOwnedRoot is
      24STAGE-P4 restored"* — this is the one r61 §3.4 flagged by name and left for me.

**Two sites that say `24STAGE-P4` and are NOT the overclaim — do not touch them:**

- `:68-69` (`treeOwnership`) and `:1058-1059` (`ShredOwnedRoot`): *"a job that hard-links an OPERATOR file
  into its scratch and writes mission plaintext through that name is 24STAGE-P4 from the inside"* — a
  different claim, about `containmentRefusal` still refusing under path B, and it is TRUE. Also `:388`,
  `:435`, `:759`, `:842` — all about the original finding, all correct.

**Verification before I write a word:** re-measure §5.6's finding myself rather than inherit it — route an
operator-supplied tree through `ShredOwnedRoot` with (a) an out-of-root HARD LINK: the outside target must
be **byte-identical** (the old claim false), and (b) an operator-set **mode-0 directory** with a canary
behind it: restored and destroyed (the corrected claim true). Throwaway test, deleted after; it is evidence
for a comment, not a gate.

---

## 3. ORDER / BLOCKING

1. Baseline serial sweep `go test -tags gate -p 1 ./gates/...` (ONE invocation — `H-b60-12`: two concurrent
   `./gates/...` runs manufacture failures). **Nothing else may touch the tree while it runs.**
2. Item 1 measurement (mutant apply → both arms) → write → `go build ./...` → `gates/rest-plaintext` →
   commit.
3. Item 2 measurement (throwaway test) → write → `gates/hostile-job` + `gates/zeroize-staging` → commit.
4. `just tripwire` before the first and after the last commit.
5. `REPORT-r61-residuals-builder.md`.

**Neither item may touch anything under `gates/`.** Item 2's correction is derived FROM a contract §5.6 the
reviewer wrote; the contract stays exactly as it is.

---

## HOLES

- **H-b62-1 — r61 §8 says `24SPILL-P21` "awaits a BUILDER fix", but the row's lane is `OPEN · REVIEWER` and
  both of its stated FIX SHAPES are exam-side and already discharged (`G-REST-e` + the A03 ledger freeze,
  `8980000d`, both green at HEAD).** I am reading the residual as the one part of P21 that lives in product
  code — the false sentence at `compute.go:339-340`, which the row quotes as its subject. **If the reviewer
  meant a PRODUCT-BEHAVIOUR fix, it is not stated anywhere I can find and I have not invented one.** The
  candidate I considered and rejected: make M2 non-compiling (e.g. a runner that cannot be constructed
  without a base, so the handler's half cannot be deleted and still build). That is a real design and it
  would convert a prose bound into a compiler bound — but it changes `services/sandbox`'s exported shape,
  discharges no gate that exists, and would be a builder inventing scope. **Recorded, not built.**

- **H-b62-2 — `G-REST-e` is a SOURCE arm and `CONTRACT.md` §9 says so plainly: it observes that the
  composition is WRITTEN, never that it is REACHED.** *A refusal present is not a refusal reached* is being
  knowingly traded. The EFFECT observation is OWED and UNBUILT (it belongs to `G-REST-c` driving a real
  compute request end-to-end, hardware day). My corrected comment must say which of the two it is, or I have
  replaced one overclaim with another.

- **H-b62-3 — `G-REST-c` still has NO recorded mutant** (r61 §8: livegate arm, needs the box). Pre-existing,
  not mine, recorded so it is not read as covered.

- **H-b62-4 — `24REST-P1`'s residual, measured by r61 §4 and worth keeping visible:** `G-REST-d` observes
  the COMPUTE half only. The other four zeroize halves are still graded on EXISTENCE, so any of them could
  be reduced to an unlink with the whole suite green. Not this round's, and no gate asks for it yet.
