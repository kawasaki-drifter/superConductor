# TODO — 24SPILL-P22 (HIGH) + 24SPILL-P23 (MED): the census precondition and the refusal sink

**Mode: ATTENDED (TRACKB-SEAL, docs/03 §7 — the loop is retired).** Reviewer authors the gates FIRST and RED;
builder builds to green; the scheduled falsifier (`./drive.sh`) attacks after. This file is the operator's
plan, not a gate and not code — it decides nothing (docs/03 §2).

**Authority:** `docs/00` §1/§3 (capture-response; "one zeroize renders the whole workspace unrecoverable";
"no terminal, ever" §5) > `docs/02` > this file. Both rows PROMOTED to Track B under **TRACKB-SEAL** — ONE
defect at the promotion boundary, N observation points (operator ruling, 2026-08-03, prover pass 94).

---

## 0. THE TWO FINDINGS, IN ONE SENTENCE EACH

- **24SPILL-P22 (HIGH):** the `24SPILL-P19` fix replaced an unconditional refusal with a **census proof**,
  and the proof's precondition `censusComplete` is one tree-global boolean that model-generated code arms
  with a single `chmod(d,0)` — any undescendable directory anywhere under the root routes **every**
  multi-named object back to refused-and-undestroyed, restoring both P19 harms (plaintext survives, and every
  future `/v1/operator/zeroize` a standing 500).
- **24SPILL-P23 (MED):** `mkfifo`, `symlink-out`, `chmod000-dir` are each ALLOWED by the profile and each
  ALONE makes `stagingPlaintextGone` return `(false, err)` forever — a permanent zeroize denial. No plaintext
  survives the fifo/symlink-out arms, so the harm is denial only (hence MED); they share the P22 sink and
  gate together.

**The law the prover filed, and the tell:** *a proof's precondition is as attacker-controlled as the
proposition it discharges.* The tell is **a fail-safe whose trigger is an ABSENCE (could-not-look) rather
than a PRESENCE (I-saw-a-bad-thing).** Both rows are that tell.

---

## 1. WHY THIS IS ONE FIX, NOT TWO

Both rows converge on the same architectural mistake in `services/knowledge/staging_shred.go`: **the
destroyer treats "the job made part of the tree unexaminable" as the operator's problem to fix by hand (a
500 the operator cannot action, docs/00 §5), instead of as an adversary action the destroyer must DEFEAT.**

The compute root's ONLY writer is model-generated code running under the Seatbelt profile. That code can:
- `chmod(subdir, 0)` inside its writable scratch → `filepath.Walk` gets EACCES descending it → `sc.unknown`
  → `censusComplete=false` (P22) AND a standing refusal (P23).
- `mkfifo`, create a `symlink` pointing out of the root, create a `unix-socket` (denied), leave a `chmod000`
  file → each a refusal that jams `Gone` (P23).

The operator has NO terminal. A destroyer that answers "make the tree readable and try again" to bytes an
adversary wrote is not fail-safe — it has handed the adversary a permanent-denial switch AND, in the P22
case, a plaintext-survival switch. **The compute root is not a directory the product must respect the
contents of; it is a directory the product OWNS and must be able to render clean unconditionally.**

This is the pivot the prover's ⭐ law names one level up: *when a destroyer is reused in a new tree, re-ask
who is allowed to write there.* `24SPILL-P19` already re-asked once (staging-dir → compute-root) and correctly
tightened the hard-link arm. It did NOT re-ask about the WALK'S OWN failure modes, because for
`--provision-staging-dir` (an operator-supplied path) "I could not look" genuinely IS the operator's problem.
For the compute root it is the adversary's move. **Same code, two trees, two threat models — and the census's
precondition was written for the wrong one.**

---

## 2. THE FIX PROPERTY (reviewer freezes the gate to THIS, not to the mechanism)

The destroyer must distinguish the two trees it serves, because their threat models differ:

**(A) An OPERATOR-SUPPLIED root (`--provision-staging-dir`):** unchanged. "I could not look" stays a refusal;
the operator may legitimately point it at a directory with contents the product must not blindly overwrite.
Every current gate here stays green. Do NOT weaken this path.

**(B) An APPLIANCE-OWNED root (the compute root, `ComputeHalf`):** the destroyer must be able to render it
clean with NO precondition an adversary can deny. Concretely, the property to gate:

1. **The walk cannot be blinded.** A directory the walk cannot descend because its mode was changed by the
   job is RESTORED to a descendable mode (`chmod` back) and re-descended — the destroyer owns this tree, so
   it may fix permissions the job set. Only a descend failure that SURVIVES a `chmod` attempt (a real I/O
   error, a device fault) is `sc.unknown`. An adversary's `chmod(d,0)` must not reach `censusComplete=false`.
2. **A non-plaintext blocker is REMOVED, not refused.** In an appliance-owned root, `mkfifo`/socket/an
   entry the job left unreadable is the JOB'S litter, not mission plaintext to preserve — it is `os.Remove`d
   (it holds no bytes to overwrite), and its removal is what lets the census complete. A `symlink` pointing
   OUT of the root is still never followed (the filesystem-bound rule stands), but the LINK itself is removed
   from inside the root; its target outside is never touched. P23's three arms all clear.
3. **`Gone` still tells the truth and can still DISAGREE.** After (1) and (2), a genuine survivor (a real
   regular file the destroyer could not overwrite — disk full, real EIO) still yields `(false, err)`. The
   independence contract (CONTRACT §3) is intact: `Gone` re-walks, and it reports `(false, err)` for anything
   actually still there. What changes is that "the job chmod'd a dir" is no longer "anything actually still
   there" — it is litter the destroyer cleared.
4. **The seam is NAMED, so (A) and (B) cannot drift.** `ShredStagingDir` gains an explicit mode
   parameter (or two exported entry points sharing one core) — `ShredOperatorStaging(dir)` (path A, refuse on
   could-not-look) and `ShredOwnedRoot(dir)` (path B, restore-and-remove). `ComputeHalf` calls B; the boot
   sweep of the compute root calls B; `StagingHalf` and `--provision-staging-dir` call A. NO tree-global
   boolean decides behaviour — the CALLER'S identity does, fixed at the call site, not inferable by an
   adversary. (This is the 24TRIP-P6 "two policy lists that drift" defect avoided: there is ONE destroyer
   core, parameterised at its two named entry points.)

**The anti-cheapest-green bound (reviewer must hold this):** the naive fix is to make path B swallow ALL
refusals — that restores 24STAGE-P4 (an operator file OUTSIDE the root overwritten) if path B is ever pointed
at a tree it does not own. Path B is legal ONLY because the compute root's sole writer is sandboxed
model-generated code and the root is appliance-created; the gate must assert path B is UNREACHABLE for the
operator-supplied staging dir (a mutant that routes `--provision-staging-dir` through `ShredOwnedRoot` must
go RED), and must assert the filesystem-bound rule still holds under path B (a symlink out is removed, its
target byte-identical).

---

## 3.0 GATE RECONCILIATION — THE UNIT DECISION IS MADE, GATES ARE ON DISK (2026-08-03)

**The reviewer lane is DONE and committed (`2fbe1d4d`).** The §3 below was written before the unit
decision; the gates were authored by EXTENDING `gates/hostile-job` (operator decision, not a new
`gates/owned-root-shred` unit). Read the on-disk CONTRACT (`gates/hostile-job/CONTRACT.md` §3.5/§3.6/§5.5)
and the arms as authoritative; the §3 names below map to them:

| §3 plan name | committed arm | property | state at HEAD |
|---|---|---|---|
| G-OWN-a | **G-HJ-d** (`g_hj_census_test.go`) | P22 census-blind: a job's `chmod(d,0)` must not blind the census; linked plaintext must not survive, box not bricked | RED (builder greens) |
| G-OWN-b | **G-HJ-e** + controls (`g_hj_denial_test.go`) | P23 denial: fifo/symlink-out/chmod000-dir/chmod000-file each must clear to `Destroy=nil,Gone=true`; controls prove non-vacuous | RED / controls GREEN |
| G-OWN-c | **G-HJ-f** (`g_hj_bound_test.go`) | the bound: the owned-root power must NOT reach the OPERATOR staging half (`24STAGE-P4` must not return) | GREEN (mutant owed) |
| G-OWN-d | **G-HJ-g** (`g_hj_bound_test.go`) | filesystem bound: a symlink OUT of the owned root is removed from inside (tree clears) but NEVER followed (canary byte-identical) | RED (builder greens the denial half; the not-followed half already holds) |

**Builder done-signal:** `go test -tags gate ./gates/hostile-job/` all GREEN (incl. controls), `go build ./...`
clean, `just tripwire` green. Builder writes ONLY `services/knowledge/staging_shred.go` (and callers if the
split needs it) — it touches NO file under `gates/`. The four owed mutants (CONTRACT §6) are NOT the
builder's — they return to the reviewer/prover hand for acceptance.

## 3. THE GATES (reviewer-first, RED before any fix)

New unit **`gates/owned-root-shred`** (or extend `gates/hostile-job` — reviewer decides; the CONTRACT must
say why a new unit joins or an old one grows, docs/06 §3). Author against the finding's own measurements,
naming NOTHING in the implementation the way `gates/knowledge-spill` did — enumerate by EFFECT.

- **G-OWN-a (P22, the census-blind harm):** a job payload does `os.link(out, dup)` + `os.mkdir(d)` +
  `os.chmod(d,0)` inside its run root, then `Run` returns ok. Assert: after `ComputeHalf.Destroy` +
  `Gone()`, the linked plaintext is UNREADABLE (both names gone) and `Gone()==true`. RED at HEAD — the prover
  measured `Gone()=false`, three files readable. This is the harm gate.
- **G-OWN-b (P23, the denial arms):** for each of `mkfifo`, `symlink-out`, `chmod000-dir`, `chmod000-file`:
  a job leaves that entry in its run root; assert `ComputeHalf.Destroy` returns nil AND `Gone()==true` (the
  litter cleared, no standing 500). Controls: `clean`, `symlink-dangling`, `hardlink-inside` → also clean.
  RED at HEAD.
- **G-OWN-c (the bound — path B must not reach the operator staging dir):** `--provision-staging-dir` with a
  hard-link OUT of it (24STAGE-P4's exact fixture) still REFUSES, byte-identical target outside. This asserts
  path A is unchanged. Mutant: route the operator staging dir through `ShredOwnedRoot` → the outside file is
  overwritten → RED. This is the anti-cheapest-green half; it must exist or the fix is a regression waiting.
- **G-OWN-d (filesystem bound under path B):** a `symlink` inside the compute root pointing to a canary
  OUTSIDE it — after path-B destruction the canary is BYTE-IDENTICAL and the link is gone from inside.
  The bound survives the new remove-don't-refuse behaviour.

**Mutants (the prover's own words: "no mutant can express P22" today because each component is individually
correct — the fix must make the property MUTABLE):** the fix introduces the restore-and-remove step, so a
mutant `own-root-honours-a-chmod-0` (skip the chmod-back, treat EACCES as unknown) must make G-OWN-a RED;
`own-root-refuses-a-fifo` (route B's fifo to refusals not removal) must make G-OWN-b RED;
`own-root-swallows-an-outside-hardlink` (route A through B) must make G-OWN-c RED. That is the P22 row's
deepest point discharged: the property becomes expressible because the fix gives it a line to mutate.

---

## 4. THE STANDING DETECTOR CONNECTION (why P22 sharpens S1, not just closes a row)

The TRACKB-SEAL S1 standing detector (SESSION-TRACKB-SEAL.md Step 3) is STILL UNBUILT and P22 is its
specification test. That detector "sweeps the durable volume for mission markers AFTER zeroize reports
success." **If it sweeps by the same census the destroyer uses, an adversary blinds BOTH with one chmod** —
the detector would report clean over readable plaintext, exactly P22 one level up. So the detector's
requirement, made concrete by P22:

> The post-zeroize sweep must read bytes-on-disk by a path the job cannot make unexaminable — it restores
> descendability the way path B does, or it runs as a privilege the sandboxed job cannot chmod against, and
> it treats "I could not look here" as FOUND-A-SURVIVOR, never as clean. A detector whose trigger is an
> ABSENCE is the very defect it exists to catch.

Build G-OWN-a/b first (they close the rows); then the S1 detector is authored to the same immunity and
verified RED-provable by a planted marker behind a `chmod-0` dir. That is the half that "ends the saga"
(session brief) actually earning its name.

---

## 5. EXIT CRITERIA (observable, in order)

- [ ] Reviewer authors G-OWN-a..d, all RED at HEAD, CONTRACT.md written (why the unit exists / joins).
- [ ] `ShredStagingDir` split into named A (operator, refuse-on-blind) and B (owned, restore-and-remove)
      entry points; `ComputeHalf` + compute boot sweep call B; `StagingHalf` + `--provision-staging-dir`
      call A. No tree-global boolean gates behaviour.
- [ ] G-OWN-a green: the P22 chmod+link payload leaves NO readable plaintext and `Gone()==true`.
- [ ] G-OWN-b green: all three P23 arms clear to `Destroy=nil, Gone=true`; controls still clean.
- [ ] G-OWN-c green AND its mutant RED: path B cannot be pointed at the operator staging dir without RED.
- [ ] G-OWN-d green: filesystem bound holds under path B (outside canary byte-identical).
- [ ] Three mutants certified RED (own-root-honours-a-chmod-0, own-root-refuses-a-fifo,
      own-root-swallows-an-outside-hardlink).
- [ ] `gates/hostile-job` re-run: its P19 job (the os.link trigger) still green — this fix does not regress it.
- [ ] `just tripwire` green before first and after last commit.
- [ ] **Independent measurement of ALL FIVE §3 tripwires** (operator precondition from the pass-94
      adjudication — seal-fails-closed especially, ~0.05s on this box, no budget excuse). Not gate-confirmed:
      measured cold.
- [ ] `./drive.sh <N>` as scheduled falsifier AFTER the fix — it must not reopen a census-blind or a
      denial-arm SPILL.
- [ ] OPEN-FINDINGS 24SPILL-P22/P23 Status set to CLOSED by operator, struck with what resolved them; the
      TRACKB-SEAL headline row notes the two new observation points folded in.

## 6. NOT IN THIS UNIT
No L5, no bundle, no TRACKB-GROUND. If the fix reveals a NEW distinct defect (not a family member), STOP and
ledger it — do not absorb it silently; this family's whole history is silent absorption biting later. Do not
touch the frozen docs' body or any deferred item.
