---
name: reviewer-r26-accept-n-clauses-need-n-mutants
description: 24SEC-3 accepted 16/16 — a gate with N separately-perturbable clauses needs N mutants, and the restraint in one mutant is what exposes the gap the next one fills
metadata:
  type: project
---

Reviewer round 26 (`a299c5f1`, 2026-07-31). `24SEC-3` ACCEPTED: `gates/STORE` **16/16 RED**,
`gates/bounded-read` **10/10 RED**, `just gates` 52 ok / 1 FAIL / A03 = 14 / 0 skips, measured **three
times** on a clean tree, identical each time.

**THE LAW THIS ROUND EARNED: A GATE WITH N SEPARATELY-PERTURBABLE CLAUSES NEEDS N MUTANTS.** One mutant on a
multi-armed gate reds through whichever arm it happens to reach and certifies the others not at all — it
licenses "this gate has teeth" over untested halves. `G-STOREn` got **three**, and they partition its
assertions exactly (measured in a clone with `-v`, failing lines read):

| mutant | one-token change | fires |
|---|---|---|
| presence-stat-follows-the-link | `os.Lstat` → `os.Stat` | `:147`, `:171` (both `Available==true`) |
| streaming-open-follows-the-link | `OpenRegularNoFollow` → `OpenRegular` | `:156` (discloses the canary's sha256), `:174` (`Verify`==nil) |
| entry-kind-question-is-narrowed | `!IsRegular()` → `&os.ModeSymlink != 0` | `:244` (a DIRECTORY reads Available) |

Each reds `G-STOREn` **alone**; thirteen siblings green under all three.

**THE MECHANISM THAT PRODUCED THE THIRD: RESTRAINT IN MUTANT 1 EXPOSED THE GAP.** Leaving the entry-kind
refusal standing under the `Lstat`→`Stat` mutation (so the mutant tests the ACT, not the QUESTION) is what
revealed that `statBlob`'s two clauses are BOTH load-bearing and only one had a mutant. **Deleting two things
at once reds the same gate and tells you nothing about which one it observes.**

**ADD AN ARM WHEN A MUTATION EXISTS THAT SPARES THE EXISTING ARMS.** `G-STOREn` gained arm 3 (a DIRECTORY and
a FIFO at a well-formed blob path) on builder hole `H-24SEC-3-4`, adopting the builder's own proposed remedy
verbatim. The justification is not "the behaviour is good" — it is that *narrow the check to the case the row
names* is a shippable diff under which both symlink arms stay green and `docs/04` #6 walks back in. Same
handling as the `G-STOREl` empty-layer arm one round earlier. **A frozen gate may gain an arm at acceptance
when the acceptance exposes an un-observed clause; record the reason in the CONTRACT.**

**A CLAIM ABOUT A SITE MUST BE MEASURED OVER THAT SITE.** `g-br-i`'s "this site has no entry-type decision"
check grepped the whole FILE for `IsRegular`; `24SEC-3` added a legitimate sibling (`statBlob`) and turned a
live mutant into a false "re-author it". Now `sed` the enclosing function, then `grep` — `H-r21-2`'s rule.

**`perl -0pi -e 's{…}{…}'` COUNTS BRACES.** A pattern or replacement that is the head of an `if`-block has an
unbalanced `{` and perl dies *"Substitution pattern not terminated"*. Use `#` as the delimiter. Loud this
time; a delimiter the text contains silently is `docs/04` #3.

**MY ERRORS, BOTH THE SAME REFLEX:** (1) I wrote into `gstored`'s header that it reds "G-STOREd and nothing
else" before running it — it also reds `G-STOREm`, on `G-STOREm`'s own FIXTURE-BROKEN self-check. **The cause
is a coupling in `G-STOREm`: it uses `Available` as its oracle for "is the mirrored derivation real", so any
mutation of what `Available` MEANS breaks its instrument, not its property — it is not an independent witness
under mutations of `Available`.** (2) I drafted a flag about the builder's report claiming `gates/loadverify`
is perturbed by `g-br-h`/`g-br-i`; measured before shipping — it is `ok` under both. **Second round running
that *measure the mutation, never reason it* has caught me in a document quoting it.**

**MEASURED, offered as a row candidate, NOT actioned (it is `scripts/`, not `gates/`):** `mutants.sh`'s
`restore_tree` runs `git checkout -q "${base}" -- "${path}" 2>/dev/null` — **git's own error is discarded**.
A one-off non-reproducing restore failure on `g-br-c` fired the `24RUN-P4` tree-damage STOP correctly (it
refused a verdict, refused to mutate further, printed `git status`, named the remediation — the stop working
as designed), but nothing can say WHY, which for a non-reproducing failure is the whole investigation.

See [[builder-r25-containment-must-survive-resolution]] · [[prover-pass59-the-criterion-that-selects-an-unfixed-site]] ·
[[reviewer-r24-accept-the-guard-that-cannot-be-observed]] · [[gate-mutant-exam-laws]]
