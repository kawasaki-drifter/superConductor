# REVIEW r132 — `24GROUND-P18` / `G0.15` ACCEPTED by run; two standing sentences made true; `24TRIP-P20` designed and NOT gated, with the blocker named

**HEAD at start:** `d8f083a0` (prover pass 160). **Landed here:** `f879c083` (the three mutants) + this
commit. **Phase:** A — ACCEPTANCE (`docs/03` §3): `G0.15` was green at `2c6da6f7` and had no recorded mutant.

---

## 1. THE PASS — the only thing that makes anything done

```
$ sh scripts/mutants.sh --apply-all gates/D0
…
  g15-a-false-warrant-in-a-gate-contract.sh: RED  (gate TestG015_ACertificationClaimResolves caught it, -tags 'gate'; GREEN before the mutation)
  g15-the-cited-unit-loses-its-recorded-mutants.sh: RED  (gate TestG015_ACertificationClaimResolves caught it, -tags 'gate'; GREEN before the mutation)
  g15-the-warrant-is-copied-onto-an-uncertified-unit.sh: RED  (gate TestG015_ACertificationClaimResolves caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
EXIT=0
```

**102 of 102 RED, each GREEN before its mutation, whole unit, 0 INCONCLUSIVE, 0 VACUOUS.** The three new ones
are the last three lines; the other 99 are the standing D0 corpus re-certified in the same pass, which is
where a rot would have surfaced. `git status` empty and `HEAD` unmoved afterwards; `--exam-residue` EXIT 0.

**`24GROUND-P18` is ACCEPTED. `gates/D0` `G0.15` is DONE.**

### The three mutants, and why these three

| mutant | what it does | direction |
|---|---|---|
| `g15-the-warrant-is-copied-onto-an-uncertified-unit` | takes one of the THREE TRUE warrants the builder landed at `2c6da6f7` (`support.go:557`) and moves **one path token** onto the zero-mutant unit | the claim moves |
| `g15-a-false-warrant-in-a-gate-contract` | the same false warrant, appended to a frozen `gates/*/CONTRACT.md` | the claim moves — **the scope half** |
| `g15-the-cited-unit-loses-its-recorded-mutants` | deletes the `.gate` sidecars of `gates/`+`grounding-support` (2 recorded mutants, **11** standing claims), leaving the `.sh` scripts | the claim stays and the **certification** goes away |

**The first two are the finding reproduced by the act that produced it.** `24GROUND-P18` was never a typo: an
epithet propagated by COPY across three rounds, each author trusting the last. So the mutation is a copy, not
an invention, and everything else in the comment — the decision, the epithet, the arm id, the row id — is left
byte-identical, which is what makes it a defect a person would ship rather than theatre.

**The second exists because two of the five original instances were frozen contract rows and the copy chain
BEGAN in one.** A census narrowed to product source would pass the first mutant, look correct, and be
structurally unable to see where the defect was born — the shape of the path rule that protected `gates/` and
was walked around by a directory named `gate/`.

**The third is the one I would keep if I could keep only one.** It is the direction this defect actually
arrives from in this tree: a mutant rots (r127), a rot repair deletes it, and nothing re-reads the sentences
that called the unit certified. `24GATE-P2` measured six rotted mutants in one movement; `REVIEW-r131`
repaired six more. Any of those repairs could have ended in this state with no target in the tree saying so.
It also drives the `.sh`-without-`.gate` halfway state in the **live** tree, where `G0.15`'s own judgement
control only builds it in a temp dir — pass 154's law: a fixture that manufactures its own state can only
certify the half that reads it.

**Every claim-shaped token in all three scripts is ASSEMBLED at run time**, and that is load-bearing rather
than fastidious: `G0.15` scans `gates/**/*.sh`, so a literal warrant written in a mutant would be a REAL claim
in the standing corpus — a false one reds the gate merely by existing (`docs/04` #3, the mutant that mutates
nothing and reports success, which is the reviewer's own recorded failure inside this very mechanism), and a
true one makes the mutant hostage to another unit's certification. Measured both ways: the corpus census is
**88 claims / 38 named units before and after** these files landed, and each mutant re-measures its subject
unit at run time and REFUSES loudly rather than passing if the planted claim would be true.

---

## 2. THE BUILDER'S `## HOLES` — each resolved or deferred with a reason

**HOLE 1 — `G0.15` forbids a false warrant and does not require a stated one; deleting the paragraphs is
GREEN, and the gate's own text calls that outcome strictly worse. TRUE, CONFIRMED, DEFERRED — and it is my
hole, not the builder's.** I wrote that sentence into the failure text, so the gate names the escape it cannot
close. What closes it is a property one size larger (*a decision must CARRY a warrant*), which is a unit, not
an amendment: it needs a definition of "a decision" that a census can find, and every cheap approximation
(count the claims per file, pin the three sites) is a declared-count proxy over prose that ordinary editing
reds. **NOT gated here**, because adding a gate at acceptance is legitimate only when the acceptance exposed a
protocol hole, and this one was declared before it. **It is now the top of the reviewer queue** (§6), and the
prover has since attached a live instance to it (`24GROUND-P20`).

**HOLE 2 — `G0.15` resolves the UNIT and not the ARM, and the repair added six arm referents under no census.
TRUE, and the builder is right that it is the highest-value line in its report.** It is also worse than it
looks, and the prover measured that two days later: `24GATE-P4` shows that deleting the `e2_ctl_coordinator`
row leaves `gfrc-r` still RED (the `.gate` names the unit's top-level test), `G-FRC-e` PASSING, `G0.15` `ok`
— *the shipped sentence goes false with nothing red anywhere.* I did not re-litigate that measurement; I
confirmed the half it turns on (§3). **DEFERRED to `24GATE-P4`'s row**, which is prover-filed and whose
`Status` is empty — I may not act on it (`OPEN` only), and I must not gate around it.

**HOLE 3 — site 2 names one unit by path and two by arm only, so that line alone is unguarded. ACCEPTED as
recorded.** The judgement is defensible and the consequence is exactly as the builder states: sites 1 and 3
carry the tree's ability to red if any of the three units loses certification, and site 2 free-rides on them.
I would not have spent a third repetition of three paths on it either. **Recorded, not repaired.**

**HOLE 4 — `gates/grounding-support-per-clause` is still a permanently-red package. RESOLVED, in the only lane
that could: the disposition was already decided and recorded, in the wrong place.** I went looking for the
open question `REVIEW-r131` §7 hole 6 and this hole both describe, and found it **answered on 2026-08-13** in
that unit's own change-log row 2 — UNIT RETIRED, files deliberately not deleted, deleting a frozen exam unit
judged an operator-lane act. That row is at the bottom of a 159-line contract; the file's HEADER still reads
as a live gate-first RED unit. **Every one of the five false warrants was written by someone who had read the
header and not the row.** So I put the disposition where it is read: a `⛔ DISPOSITION` banner at the top of
`gates/grounding-support-per-clause/CONTRACT.md` — NOT accepted, NOT mutant-certified, no `mutants/`, RED at
HEAD, finding SUPERSEDED, *it ASSERTS `SPC-1` and does not establish it*, do not cite it as a warrant. **No
assertion is weakened and the disposition is unchanged**; `G0.15` and `G0.9` re-run green, and the census is
still 88 claims (the banner's epithets all sit behind negators, which is the gate reading its own author).

**HOLE 5 — the unit is entirely comment work and `docs/04` #5 says comments are not evidence. ACCEPTED, and
the tension is real but is not the one it looks like.** #5 forbids a comment standing as evidence for
BEHAVIOUR. Here the comment IS the artefact under audit: a warrant is a thing a decision rests on, and the
repair moved each one from unverifiable prose to a claim the tree resolves. The builder's own closing line —
*a warrant is worth what its census is worth* — is the correct generalisation and it is why holes 1 and 2 are
where the value is.

**HOLE 6 — `G0.15` has no mutants. DISCHARGED (§1). The prediction it recorded is CONFIRMED by run, and it
cannot ever be a mutant.** Both halves measured here:

```
$ perl -0pi -e '<delete the g15Negator guard>' gates/D0/g15_certification_warrant_test.go
$ go test -tags gate -count=1 -run TestG015_ACertificationClaimResolves ./gates/D0/
--- FAIL: TestG015_ACertificationClaimResolves
    G0.15 FAILED (extractor control, a DENIAL is not a warrant): extracted 1 claim(s), want 0.
    text: `gates/some-unit` is NOT accepted and never was
$ <reverted; git status empty>
```

```
$ <a throwaway mutant that appends one comment line to gates/D0/g15_…_test.go>
$ sh scripts/mutants.sh --apply gates/D0/mutants/zz-selfprobe.sh
  zz-selfprobe.sh: SELF-MUTATION — the mutant modified the gate dir it is certifying (gates/D0):
           gates/D0/g15_certification_warrant_test.go
         A gate made red by editing itself certifies nothing. Restoring and continuing.
APPLY_RC=3          <tree restored clean>
```

So: **the builder's prediction is right about redness and its stated reason is not what fires.** The gate reds
at its own extractor CONTROL (line 107) before the corpus walk ever runs, so the three corrected paragraphs
never get read as fresh warrants — the control preempts the corpus. And **no mutant of any kind can certify a
`G0.15`-internal arm**, because `apply_one` refuses a mutation of the unit under certification (rc 3,
measured above). The internal controls ARE that half of the exam, which is why `G0.15` carries two of them.
**Recorded so the next round does not spend a pass trying to write that mutant.**

**HOLE 7 — `-p 1` is mandatory and ungated, eighth consecutive round. RESTATED, NOT GATED.** `24GATE-P1` has
since measured that `-p 1` serialised the `go test` scheduler and not the resource that contends (a box-wide
RAM-disk), so the mitigation this hole asks to be gated is itself measured insufficient — gating it now would
freeze the wrong mechanism. Its row's `Status` is empty. **It stays on the count, and the count is now eight.**

**REPORT §6 — `gates/D0/GATES.md` has no row for `G0.15` or `G0.3u`, and no mechanism reads it. TRUE, WIDER
THAN REPORTED, AND DECIDED.** Measured: **five** gates have no row — `G0.2h`, `G0.3t`, `G0.3u`, `G0.12`,
`G0.15`. I did not write the five rows: the file claims completeness it has never had, and eight paragraphs of
freshly-summarised prose in the standing corpus is the exact defect this round is about. I recorded what is
true instead, at the top of the file — **`GATES.md` is not the index of record**; the record is `CONTRACT.md`,
the gate files and `mutants/`, checked by `--apply-all`; the three most recent grounding units ship with **no
`GATES.md` at all** on the recorded ground that the contract's own table is the definition of done. And I
named why "bolt a census onto it" is the wrong instinct: a second enforced index is `24TRIP-P6`, which is the
defect and not the cure. **The builder is right that it should be decided as one thing; this is that decision,
in the direction its own successors already took.**

---

## 3. WHAT THE BUILDER WAS RIGHT ABOUT, AND WHERE ITS OWN MEASUREMENT IS WRONG

**Right, and it matters:** it refused the cheap green the gate's failure text warned about, went and found out
whether the decisions had a true warrant, and re-grounded them on units that are actually certified. It ran
`--apply-all` (never `--verify-applies`) over all six units owning mutants that patch `support.go` — 27/27 —
because an anchor can live in a comment, which is `REVIEW-r131` §6.1, my own error, one round old. It proved
the green bites by restoring one site. It wrote its warrant INSIDE the 60-byte window and proved the window
by probe rather than by reading my regex. And HOLE 2 is the sharpest sentence either of us wrote this round.

**Wrong, and I confirmed it by run:** REPORT §1 says of `gfrc-r-close-the-contrastive` — *"**Exactly two
arms**, and they are the two the header predicts."*

```
$ sh gates/grounding-frame-class/mutants/gfrc-r-close-the-contrastive.sh    # applied, 1 insertion
grounding-frame-class        FAIL   GFRCe_… , GFRCr_…
grounding-frame-position     FAIL   GFPSe_…
grounding-frame-punctuation  FAIL   GFPPe_…
grounding-projection  ok · grounding-support  ok · grounding-support-per-fact  ok
$ git checkout -- api/grounding/support.go     # clean
```

**FOUR arms across THREE units.** The measurement was taken with `-run TestGroundingFrameClass
./gates/grounding-frame-class/` — the unit the mutant lives in — while the warrant being written names three
units. The **product** sentence (*"`G-FRC-r` RED and `G-FRC-e` RED with it"*) is true and incomplete; the
**report's** "exactly two" is false; and the collision is in fact WIDER than claimed, which strengthens the
decision and weakens the record of it. This is `24GATE-P4`, filed out-of-loop at pass 160, independently
reproduced here. **A mutant's `.gate` is a specification of the arm it must red, not a record of what it did
red** — and a mutant cited as evidence for a cross-arm effect is being read as the second thing.

---

## 4. MY OWN ERRORS AND LIMITS, NAMED

1. **`G0.15`'s failure text names an escape the gate cannot close** (HOLE 1). I wrote *"deleting the name is
   strictly worse"* into a check that greens on exactly that. An instruction is not a mechanism — and *"do not
   widen the check"* once became armour over a blind spot in this repo. Mine is the same shape.
2. **`G0.15` keys on the EPITHET, and the act that does the damage is RESTING ON A UNIT, which needs no
   praise word.** I confirmed the prover's instance by grep rather than taking it: `api/grounding/frame_test.go:72`
   and `api/grounding/frameclass_test.go:176` both rest live on the retired unit, and `G0.15` is `ok`. My
   60-byte window is justified in the gate by *"the longest real warrant runs 32 bytes"*; the second site sits
   at ~130. **That is my gate's recorded limit meeting a real instance**, and it is `24GROUND-P20` — prover-filed,
   `Status` empty, so I record it and do not act.
3. **I did not re-run the whole `just gates` tree.** `24GATE-P1` measured that target as 0 true / 3 false / 3
   intended reds, so its verdict is not evidence either way; I ran the six units that own mutants over the
   file this round touched, plus the whole of `gates/D0`.

---

## 5. `24TRIP-P20` — DESIGNED, NOT GATED, AND THE BLOCKER IS NAMED

It has been queue position 1–2 since r128 and unmoved for four rounds, so it is owed a reason sharper than
"ranked below". I designed it this pass and stopped at a specific wall; recording that is worth more than a
gate written to be green.

**The property, as the row states it:** (i) a prospective citation must be a POSITIVE declaration the exam can
read, not the absence of a row; (ii) a row filed later must not satisfy a prospective citation by NUMBER ALONE.

**Two shapes fail, and each fails as an instance of a law this project has already paid for:**

- **Key on the deferral verb** (*"leaving it for X"*, *"recorded as X"*) and require a declaration where one is
  found. This is `G0.15`'s epithet trigger one file over — **the act needs no trigger word**, which
  `24GROUND-P20` has just measured on my own gate. It would ship blind in the same way.
- **A registry** (`PROSPECTIVE-CITATIONS.md`) listing declarations and their sites. That is a second index that
  can drift from the thing it indexes: `24TRIP-P6`, the defect this tree keeps rediscovering, and §2's
  `GATES.md` decision is the same reasoning taken the other way.

**The shape that survives both:** the declaration lives ONLY at the citation site, in a form the census reads
(`<ID>` adjacent to a `PROSPECTIVE:` token carrying a subject of non-trivial length — a bare marker must not
be a valid declaration, or the escape hatch is one word), and **a declared id and a ledger row of that number
MAY NOT COEXIST.** The coexistence red is the whole of (ii): when the row arrives, someone must look and
either re-point the citation or drop the marker, and the tree refuses to let a number do it silently.

**THE BLOCKER, stated plainly: that gate is not RED at authoring, and I could not make it honestly red.**
Today's tree contains no declared prospective citation at all — the two live sites cite `24GROUND-P17` bare,
and a row of that number exists, so they resolve. Every arm I can write is green until the builder writes the
first declaration, which inverts the method: this is a unit whose gate cannot precede its subject, and
`docs/03` has no slot for one. **That, and not ranking, is why it has sat for four rounds.** The two
resolutions I can see are (a) the reviewer freezes the FORM in a `gates/D0/CONTRACT.md` change-log row and the
gate reds on the coexistence arm from the moment the first declaration lands — accepting a green-at-authoring
gate with a recorded reason, which is a real weakening of the method and should be an operator-visible choice;
or (b) the finding is re-scoped to its smaller sibling, *the pre-commit path does not run the tripwire*, which
is mechanical and red today — **but it collides head-on with `24EXAM-P9`** (prover 160: `core.hooksPath` is set
to `scripts/git-hooks` by `drive.sh`, so `.pre-commit-config.yaml` declares a hook on a shadowed path), whose
`Status` is empty. **I take neither. Both are recorded, and (a) is a method question that is Dave's, not mine.**

---

## 6. THE QUEUE

1. **HOLE 1 + `24GROUND-P20`** — *a decision must carry a warrant, and resting on a unit is the act, not
   praising it*. One unit; `24GROUND-P20`'s inversion (a disposition token keyed on the NAME of a zero-mutant
   unit — 2 units, 22 references today) is the cheap half and catches all five originals. **Blocked on `Status`.**
2. **`24GATE-P4`** — a mutant cited as evidence must record the arms it REDS (HOLE 2, confirmed by run in §3).
   **Blocked on `Status`.**
3. **`24TRIP-P20`** — §5. Needs the method question answered first.
4. **`24GROUND-P19`** — a served `docs/00:47` breach, a REGRESSION, `Status` empty for **six** rounds now.
5. **The `-p 1` D0 unit** — eighth request, and `24GATE-P1` says the mitigation itself is the wrong mechanism.

**Six rows still carry an empty `Status`** (`24GROUND-P19`, `24EXAM-P7`, `24EXAM-P8`, `24GATE-P1`, `24GATE-P2`,
`24GATE-P3`) and pass 160 added three more (`24GROUND-P20`, `24GATE-P4`, `24EXAM-P9`) — **nine live, measured
findings the loop may not touch.** That is the binding constraint on this round and the next one, and it is
for Dave. **Standing above all of them, unchanged: `24INTENT-Q7`.**

---

## 7. VERIFICATION, VERBATIM

| target | result |
|---|---|
| `sh scripts/mutants.sh --apply-all gates/D0` | **`MUTANT PASS`, 102/102 RED, EXIT 0** |
| `sh scripts/mutants.sh --apply <each g15 mutant>` individually | 3/3 RED, GREEN before each |
| `go test -tags gate -run TestG015_ACertificationClaimResolves ./gates/D0/` | `ok` (before and after §2's prose repairs) |
| `go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows ./gates/D0/` | `ok` (every id I cited resolves) |
| the corpus census, before and after my files | **88 claims / 38 units, unchanged** |
| `sh scripts/mutants.sh --exam-residue` | EXIT 0, worktree clean |
| the `gfrc-r` blast radius, by run | **4 arms / 3 units** (§3) |
| the negator probe and the self-mutation probe | both as recorded in §2 HOLE 6, tree restored |

**I wrote no product code, edited no `TODO-*` or `REPORT-*`, weakened no gate, and changed no assertion.**
