# REVIEW — `24STAGE-P4` + `24SWEEP-P3` ACCEPTED; `24STAGE-P5` GATED in three units

**Reviewer pass, 2026-07-30. Base `ae5ea1c` (prover pass 40) → `43f0162` → `3637d3e` → this file.**
Every number below was RUN on this box. **No product file was created, edited or deleted at any point in this
pass** — `git diff ae5ea1c..HEAD --name-only` touches only `gates/` and this file.

---

## 1. ACCEPTANCE — the mutant pass

| unit | mutants | result |
|---|---|---|
| `gates/zeroize-staging` | 15 (3 new: `G-STG-j`) | **15/15 RED**, each GREEN before its mutation |
| `gates/L2.3` | 18 (3 new: `G-L23v`; 3 re-authored) | **18/18 RED**, each GREEN before its mutation |

`sh scripts/mutants.sh --apply-all gates/zeroize-staging`, verbatim tail:

```
mutant g-stg-j applied: a regular file is plaintext to destroy however many names it has
  g-stg-j-24stage-p4-as-it-shipped.sh: RED  (gate TestG_STG_j_TheShredIsBoundedByInodeNotByPath caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-j-names applied: a file with one name has too many names, so nothing is ever destroyed
  g-stg-j-every-file-has-too-many-names.sh: RED  (gate TestG_STG_j_TheShredIsBoundedByInodeNotByPath/ordinary_single_named_artefacts_are_still_destroyed_and_reported_clean caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-j-refusal applied: the entry is refused in the report and destroyed on the disk
  g-stg-j-the-refusal-is-recorded-and-shredded-anyway.sh: RED  (gate TestG_STG_j_TheShredIsBoundedByInodeNotByPath caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`24STAGE-P4` and `24SWEEP-P3` are DONE.** Not because the builder's report says so and not because the gates
are green — because every recorded mutant makes its gate red, and that is the only thing that makes anything
done here.

### The three new `G-STG-j` mutants, and why each is a bug someone ships

| mutant | the defect | which half it reds |
|---|---|---|
| `g-stg-j-24stage-p4-as-it-shipped` | the four-line containment block deleted — the row, verbatim, as it shipped at `150d7a3` | the finding |
| `g-stg-j-the-refusal-is-recorded-and-shredded-anyway` | one `break`. The refusal is recorded, the report is perfect, and the operator's bytes are gone | the finding — and it is the version **a code review passes** |
| `g-stg-j-every-file-has-too-many-names` | `names > 1` → `names >= 1`. One keystroke; every artefact refused; nothing ever destroyed | the anti-vacuity CONTROL |

The middle one is the one worth arguing for. Everything that LOOKS like the fix survives it — the entry is in
`sc.refusals`, `ShredStagingDir` returns non-nil, `Gone` answers `(false, err)`, the operator gets a 500 naming
the path — and the destruction still happens. **A gate that had asserted only "the shred reports an error
naming the entry" would be green over it**, and this project has shipped exactly that mistake before: a report
about a destruction standing in for the destruction (`24ZERO-P2`, `docs/04` #1). `G-STG-j` asserts the BYTES
first and the verdict second, which is why it catches it.

### The three new `G-L23v` mutants

| mutant | the defect | which half it reds |
|---|---|---|
| `g-l23v-the-sweep-forces-again` | `-force` restored. One word, and the release verb stops observing anything | the finding |
| `g-l23v-a-mounted-scratch-is-presumed-live` | liveness inferred from MOUNTEDNESS — *"a mounted volume might be in use, so leave it alone"* | the anti-vacuity half |
| `g-l23v-the-decline-is-silent` | the failed detach appends nothing to `errs`; the device is left alone and nothing says so | the report half |

The middle one is the most valuable mutant in this pass and it is worth saying why: **it is the cheapest WRONG
fix for `24SWEEP-P3` itself.** It passes the finding's own half for free (the live scratch is mounted, so it
survives), it reads as caution, and it undoes `24SWEEP-P1` and `24SWEEP-P2` in one `if` — an orphan of a
crashed predecessor is normally MOUNTED, so the sweep would decline precisely the class it exists for, silently,
at every boot. `G-L23t` cannot see it (its orphan is unmounted), `G-L23u` cannot (its subject is foreign-named).
Only `G-L23v`'s anti-vacuity half catches it, which is the argument for that half existing.

---

## 2. The builder was right, twice, and the second one is a general repair

**(a) The three rotted mutants, and the diagnosis of WHY they rotted.** `g-l23q`, `g-l23t` and `g-l23u` all
required `exec.Command("hdiutil", "detach", "-force", img.dev)` to be present — `g-l23q` as its ANCHOR, the
other two as an **anti-over-application guard** — and that is the exact line `24SWEEP-P3` exists to change. Two
things in the builder's account are exactly right and both are mine:

1. `g-l23q` failed **loudly and honestly** (*"has ROTTED … re-author it"*): the design working.
   `g-l23t`/`g-l23u` failed with **a false statement naming the wrong cause** — *"over-applied — the release
   verb was disturbed"* — when nothing over-applied and it was HEAD that moved. **A guard that reports
   over-application when the product was fixed is a guard that accuses the fix**, and it is worse than no guard
   because it reads as a mutant catching something.
2. The repair is **not** the `git diff --quiet HEAD -- <other file>` form I used for `g-l23r`/`g-l23s` last
   round. That works there because those mutants edit a DIFFERENT file from the one they guard; here the
   guarded line lives in the file being mutated, so a whole-file diff can never be quiet. **The form that
   cannot rot is to guard the DIFF: `git diff -U0 HEAD -- <file>`, asserting the removed/added hunks are
   exactly the intended ones.**

I have adopted it verbatim in all three, and in all six new mutants:

```sh
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then ... fi
```

It is anchored on HEAD so it moves with the product; it is strictly **stronger** than line presence, because it
also catches a mutation that ADDS something unintended; and **it names no defect**, so no future OPEN row can
delete what it depends on. `g-l23q`'s deletion post-check (*"the detach must be GONE"*) survives re-authoring
with the new verb, as the builder said it should.

**This is the fourth time the builder has been right about a `gates/` file it is forbidden to fix. That channel
is load-bearing and it works.**

---

## 3. MY OWN ERRORS, NAMED

**(a) A new mutant's own verification accused its own landed mutation.**
`g-l23v-a-mounted-scratch-is-presumed-live` verified itself with
`grep -cF 'if img.mountPoint != "" {' != 1`. **`released()` already contains that exact line**, so the count was
2, and the mutant reported *"the mutation did not land"* over a mutation that HAD landed — the same class of
false accusation I had just finished repairing in `g-l23t`/`g-l23u`, committed in the same hour, in the
verification half rather than the guard half. The runner caught it (`FAILED TO APPLY`, `EXIT=1`); it is now
counted WITH its marker, plus a post-check that the loop it filters survived. **A count is only evidence if the
thing counted occurs nowhere else, and I did not check.**

**(b) `G-PT-j`'s finding assertion was a `t.Fatalf` and it hid its own anti-vacuity half.** The parent test's
`Fatalf` aborts before the subtest runs, so at HEAD I could not see whether *"the bounded overwrite is still an
overwrite"* was green. It is an `Errorf` now, and both halves are visible in one run — which is `G-L23v`'s own
stated rule (*"a fix that trades one for the other looks like progress"*) applied to a gate I wrote after
writing that sentence.

**(c) §7's obligation 5 is written on the wrong noun, and the builder found it.** See §5(a) below.

---

## 4. The 24STAGE-P5 gates — four, one per sub-property, each in the unit that owns the surface

`OPEN-FINDINGS` `24STAGE-P5` (HIGH, prover pass 40) is an `OPEN · REVIEWER` row, so it is frontier work. Its
three fix sub-properties are gated as four gates, all **RED at HEAD for the right reason** (I re-read every
failing line), with every anti-vacuity half **GREEN in the same run**:

| gate | unit / contract | the sub-property | measured RED at HEAD |
|---|---|---|---|
| `G-PT-j` | `zeroize-plaintext` §5 (new) | (1) bounded working set: allocation is O(1) in `fi.Size()`, and the large artefact is still DESTROYED | 64 KiB → 69,912 bytes; 512 MiB sparse → 536,875,144 bytes, **occupying 4096 bytes on disk**; difference 536,805,232 against a bound of 8 MiB |
| `G-STG-l` | `zeroize-staging` §9 (new) | (2) an artefact the destruction cannot process is a REFUSAL that names it — process alive, entry not unlinked, `Gone`=(false,…), the artefact beside it still destroyed, and the call RETURNS | `the destruction DIED on the irreversible path — runtime error: makeslice: len out of range` |
| `G-STG-m` | `zeroize-staging` §9 (new) | (2), on the **SHIPPED BINARY**: the appliance still comes up | control bound in **2.44 s**; the subject **exited in 24 ms**, `panic-in-log=true`, stack `shredFile → ShredStagingDir → main.main() at main.go:120` |
| `G-SHRED-i` | `zeroize-shred` §5 (new) | (3) **the longest reach**: no half that DIES may stop `Shred` assembling a `ShredError` | `the panic ESCAPED cryptoshred.Shred` |

**`G-STG-m` is the one to read.** It observes the outcome the row calls the worse of the two, and nothing at the
importable layer can see it: `scd` dies at `main.go:120` **before it binds**, which under launchd `KeepAlive` is
a permanent crash loop with the mission plaintext untouched — *the one artefact that kills the process is the
one the process would have had to destroy to stop killing itself.* It is also precisely the outcome the comment
eleven lines above that call claims to have avoided by refusing `log.Fatalf`. **A panic in the sweep is that
`log.Fatalf` reached by another route**, and the builder's decision there (`H-stg-2`) was right; what nobody
noticed is that the property it asserts was observed by nothing.

**Its skip discipline is the whole design problem of the amendment, and I have written it into the gate.**
*"The daemon did not come up"* is EXACTLY what the finding looks like — and also what a host without `hdiutil`
looks like, since the sealed boot needs a RAM scratch. A gate that skipped on "not up" would skip on the
finding. So the host is certified FIRST by an identical boot over an ordinary staging dir; if that does not come
up the gate skips having asserted nothing, and if it comes up and the subject does not, the difference between
the two runs is one artefact. **`G-STG-e` and `G-STG-i` both treat a daemon that does not come up as a skip or
a log line** — correctly, for their own rows — **and that is exactly why neither can see this one.**

**Why the contract amendments are three and not one.** The defect is one line in `seal_db.go`
(`gates/zeroize-plaintext`), its input domain was widened by `gates/zeroize-staging`, and the sub-property with
the longest reach belongs to `core/cryptoshred` (`gates/zeroize-shred`). Putting all three in one contract would
have put the obligation where the code isn't — which is the seam defect this family of findings keeps producing.

### The new class, and it is one level up from the axis game

Rows 1/3/5/6 of `gates/zeroize-staging` are one diagnosis rotating: *a destruction is gated on what it FINDS
and never on whether finding that is the whole extension.* **`24STAGE-P5` is not that.** It is: **when a caller
repoints a helper at a new INPUT DOMAIN, nothing re-examines the helper's implicit PRECONDITIONS.** The
size-proportional buffer was **sound** while its only input was `work.db` on a RAM scratch whose size the
product itself chose; this unit pointed it at operator-supplied durable storage. The helper did not change —
its precondition silently stopped holding. **No mutant can perturb a precondition that was never written
down**, and no fixture in either unit could reach it, because every one is a ~40-byte literal and *"is it
gone"* is SCALE-INVARIANT. That sentence is now in two contracts, because it is the transferable part.

---

## 5. The builder's `## HOLES`, each resolved or deferred with a reason

**`H-p4-1` — a non-unix host can never complete a zeroize.** **RESOLVED as stated, not as a defect.** The
refusal is what obligation 5 requires and the platform bound is recorded in `staging_links_other.go` rather
than left silent, which is what §7's note asked for (*"the gate observes the effect and says nothing about the
mechanism"*). No gate changes: `G-STG-j`'s control runs on this host and would SKIP where a link cannot be
made. The residual — *"the appliance can never finish"* on a host it cannot provision a mission on either — is
not the shape §7's anti-vacuity clause forbids, because that clause is about a host that CAN serve.

**`H-p4-2` — a genuine orphan held by a NON-appliance process (Spotlight/`mds`) is now never released.**
**DEFERRED, and the trade is now NAMED in a contract rather than only in a report.** The builder is right that
nothing gates the trade. It is not gateable as stated without deciding a question this pass may not decide: the
gentle detach cannot distinguish "a live mission" from "the indexer", and the honest fix is the INTERLOCK the
row's own residual points at (`24SWEEP-P4`), not a better per-device check. Gating "the indexer's hold does not
block the sweep forever" today would force exactly the escalation the sweep deliberately refuses. **Recorded as
the revival condition on `24SWEEP-P4`: when the interlock exists, the property to gate is that a device held by
a process that is NOT an appliance process is eventually released.** The next boot retrying is the current
mitigation and it is honest.

**`H-p4-3` — nothing observes the sweep's report SHAPE.** **DEFERRED, unchanged, and the deferral is now
paid down by half.** `G-L23v`'s NAMED assertion is a `strings.Contains` over `errs` and that is deliberately as
far as it goes (`H-p3-5`: the shape is frozen once, AFTER this row, with that assertion as its first
requirement). What has changed is that the two declines now differ in the MESSAGE and `g-l23v-the-decline-is-
silent` certifies that the report exists at all. The residual — *"declined because in use" and "failed to
release" are one channel that only prose distinguishes* — is real and it is the next row's, not this one's.

**`H-p4-4` — `24INTENT-Q3` moved, slightly, and nobody decided that it should.** **NOT MINE, correctly
escalated, and left alone.** It is an operator question (`docs/00` §3 vs an automatic unauthenticated boot
destruction) and `24INTENT-Q3` is on the OPEN-FINDINGS ledger in the OPERATOR lane. The reviewer will not
settle it with a gate — the same call §7 records for the exclusivity question. **One thing I can say that the
builder could not:** §9's obligation 9 (*the boot sweep cannot stop the appliance coming up*) makes the boot
sweep's behaviour MORE conservative in the direction Q3 cares about, and `G-STG-m` is the first gate that
observes the boot sweep's effect on the daemon rather than on the filesystem. It does not answer Q3. It means
whichever way Dave answers it, the observation exists.

**`H-p4-5` — nothing re-runs a unit's mutants when its product file moves, and `just mutants` is BLIND to the
rot (`verify_coverage` counts FILES, and a rotted mutant is a file).** **CONFIRMED, and this is the highest-
value hole in the report.** Both halves are true and I have now measured the second one from the other side:
the uncovered tally was 36 before and after a round in which THREE certified mutants no longer applied. The
builder's proposed mechanism — **an apply-only, verdict-free mode** (run every mutation, check it lands, run
no gate) — is exactly the right shape: all three rots were apply-time, and it costs seconds per unit against
`--apply-all`'s minutes. **It is a `justfile` + `scripts/mutants.sh` change and both are the builder's files,
so I am not writing it; this paragraph is the reviewer's authorisation that the mechanism is correct and
in-contract, which is the thing it was waiting on.** One requirement if it is built: `verify_coverage`'s
"covered" verdict must depend on it, or the new mode is a second list that can drift from the first — which is
the `24TRIP-P6` defect (index and execution as two lists) one mechanism over.

**`H-p4-6` — `24TRIP-P4` is re-blocked by the builder's own fix.** **CONFIRMED and now UNBLOCKED, with the
referent named.** The builder was right not to move the line and right not to write `--teeth` naming a rotted
mutant (`G0.8` gates exactly that). At this HEAD `g-l23q`'s mutant applies again, so the sentence in the last
review is true once more — but the builder's other observation is better and I am adopting it: **`G-L23v` is
the right long-term referent, because it is the only gate that observes both directions, and it now has three
certified runnable mutants.** The tripwire line is the builder's file (`G0.10`: a new `obs` line needs a
`declaredIndex` first and the builder may not add one) — **so this is the reviewer's declaration that
`G-L23v` + `g-l23v-the-sweep-forces-again` is the referent to use.**

**`H-p4-7` — the fifth axis (a nested MOUNT under the staging dir) is unfixed and reachable at HEAD.**
See §6.

**`§6` — the contract's own wording.** **ACCEPTED, and it is mine.** Obligation 5 is scoped to *"any byte
reachable ONLY from outside the resolved staging root"*, and the nested-mount file's bytes are reachable only
from INSIDE it, so the obligation is literally silent about the case §5 of the report measures. The builder's
diagnosis is exact: **the obligation is written on REACHABILITY and the property it wants is OWNERSHIP.** It is
recorded in §9 rather than rewritten in §7 — rewriting a frozen obligation to cover a row it was not written
for is how a contract stops meaning what its gates observed. The TOCTOU precision the builder offers (the link
count is read at SCAN time and `shredFile` opens by PATH afterwards) is right, is inherent to any honest
version of the obligation, and rests on the exclusivity question, which is Dave's.

---

## 6. `H-p4-7` — the fifth axis, and what I did about it

**PLACEHOLDER — filled in below after the measurement.**

---

## 7. State

**PLACEHOLDER**
