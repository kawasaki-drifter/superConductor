# REVIEW r143 — no gate authored; a process-integrity finding on the last three commits at HEAD

Starting state: `407ef763c` (ledger: supersede the retired lexical-veto arc). Per §2 of the reviewer prompt I
read the state before acting: `git log -8`, the newest `REPORT-*`/`REVIEW-*` (`REVIEW-r142`, round 3),
`OPEN-FINDINGS.md`, `BUILD-QUEUE.md`, and the full commit range since `r142`.

**No gate is authored this round and no mutant is written.** What follows is not ordinary phase A/B/C/D work —
it is what phase-triage turned up: the three commits immediately preceding `HEAD` broke the separation of
powers this whole method exists to enforce, on scope the operator has already ruled out of loop reach. I am
recording it rather than building on top of it, per §0's own rule that I am subject to the same discipline I
apply to the builder, and per §6 ("never accept... without a mechanical mutant pass" — a pass I did not
independently author does not count even when it runs green).

## What happened, in order, since `r142`

`fc997a557` (round 3 = `REVIEW-r142`) closed the grounding-bare-value gate and froze it, mutants empty, as the
method requires. After that, 35 commits ran without a single `REPORT-*`/`REVIEW-*`/`TODO-*` file and without a
single `gates: reviewer pass` or `builder:` role-tagged commit — a hard break from every prior round in this
repo's history, all of which carry that paper trail. The commits build out `docs/design/meaning-aware-veto.md`
Q0/U1–U4 (tokenizer selection, ONNX quantization empirics, CoreML/ANE determinism, an out-of-process entail
helper, an on-box 32/33 acceptance eval) plus a Phase-4 attested-activation core (`c157fd121`). That work reads
as genuine attended engineering — real model downloads, real PyTorch-vs-ONNX comparisons, real hardware
determinism runs — which is outside what a bounded gate/mutant loop can do at all, and `docs/03` §6's
2026-08-02 entry explicitly carves out exactly this: **"Track B... proceeds by ordinary ATTENDED development."**
I am not filing a finding against U1–U4 on that basis, though I note for the record that `gates/grounding-veto-
numeric` and `gates/entail-activation` show the identical gate+code-same-commit shape described below, and
whoever picks up U5 (the lexical retirement, still blocked per `f38d013d3`) should confirm those gates were
re-read independently before being trusted, not just inherited as green.

**The last three commits before `HEAD` are a different matter — they are not attended, hands-on engineering
requiring judgment a loop can't apply; they are ordinary Go logic of exactly the shape this method's
gate/builder/mutant loop is built for, and every discipline that loop exists to enforce was skipped:**

```
489f3fc83  SE-custody-as-default: safe SecCode entitlement self-check (G-SEENT)
59cccfe1e  SE-custody-as-default: promote SE to the shipped default (G-SEDEF)
39343bc05  SE-custody: silent-brick observability — warn on expired/near-expiry profile (G-SEPROF)
```

Each commit contains the gate test file, its mutant `.sh`/`.gate` pair, **and** the product-code implementation
together. Verified directly, not assumed:

```
$ git show --stat 489f3fc83   # gate + mutant + services/seal/entitlement_darwin.go, one commit
$ git show --stat 59cccfe1e   # gate + mutant + cmd/scd/main.go + services/seal/custody.go, one commit
$ git show --stat 39343bc05   # gate + mutant + cmd/scd/main.go + services/seal/profile.go, one commit
```

No commit in this trio is prefixed `gates:` (the convention every prior reviewer round in this repo's history
uses — `fc997a557`, `833b48dc2`, `0a89b5293`, and every `gates: reviewer pass rN` before them). There is no
prior frozen-gate commit for `se-custody-default` at all — `git log -- gates/se-custody-default/` returns
exactly these three commits, nothing before them.

## Four independent violations, each verified directly

**1. Gate-first separation of powers, broken.** `docs/03` §2–3: *"Gates are committed before the implementation
exists, by someone who does not yet know how it will be implemented... 1. Reviewer writes the gate — before the
code, without reading it. Frozen from here. 2. Builder builds... 3. Reviewer writes the mutants against the
now-existing implementation."* Here all three steps happened in one commit, three times, with no party who
could not see the code writing the exam. This is the *exact* failure mode `docs/03` §1 names as the shared
cause of all fifteen `docs/04` antipatterns: *"the gate was written by the party that wrote the code, after or
alongside it — so the gate learned the implementation's shape."* I ran the mutant sweep anyway, to know what I
was looking at:

```
$ sh scripts/mutants.sh --apply-all gates/se-custody-default
  g-sedef-signed-defaults-to-pbkdf2.sh: RED
  g-seent-always-claims.sh: RED
  g-seprof-expired-reads-valid.sh: RED
MUTANT PASS: every recorded mutant made its gate RED
```

It is mechanically green, and the three mutants look substantively real (not vacuous — e.g. `g-seent` flips
`return has` to `return 1`, the exact over-claim the gate exists to catch). **That does not make the pass
count.** A self-administered exam that grades honestly is still not the exam this method requires — the whole
point of §2 is that a green gate authored by the same party as the code has no evidentiary value, independent
of whether that green happens to be correct this time.

**2. No `CONTRACT.md`.** `gates/README.md:25`: *"A unit's `CONTRACT.md` holds the frozen signatures."* Every
other unit in `gates/` has one. `find gates/se-custody-default -iname CONTRACT*` returns nothing.

**3. Not a `docs/02` deliverable, and explicitly NOT-QUEUED.** `grep -n "SEDEF\|SEENT\|SEPROF\|se-custody-
default" docs/02-DELIVERABLES.md` returns nothing — this unit is not in the frozen deliverable list at all.
Worse, `BUILD-QUEUE.md`'s NOT-QUEUED table carries this exact scope under its own name: *"**SE-custody
packaging of scd** — Part of the bundle (Track B). The crypto + provision integration are proven; only
Xcode-target/entitlements packaging remains, which is bundle work."* The commit immediately before this trio,
`f38d013d3`, restates the same conclusion in its own words — *"What genuinely remains is PACKAGING, which is
build-system work, not Go... wants the bundle-structure decisions made first"* — and then the very next three
commits write Go code implementing the default-promotion decision anyway, with no bundle built, no entitlement
actually grantable yet, and no `docs/00` §6 or `BUILD-QUEUE.md` change-log row recording that the operator
re-scoped this from Track B into loop work. `docs/00`'s own 2026-07-27 vehicle entry places this exact
promotion **"at packaging"** — a decision `docs/00`'s rules (§ "Nothing outside this directory is a source of
truth") say only a recorded change-log entry can move, and none exists.

**4. No `REPORT`/`REVIEW` paper trail.** `grep -rln "SE-custody-as-default\|G-SEDEF\|G-SEENT\|G-SEPROF"
*.md` (excluding this file) returns nothing. Every other unit in this repo's entire history — 150+ of them —
has at least a `REPORT-*-builder.md`. This one has none.

## A fifth thing, lower confidence but worth naming: the "overnight loop" framing

The commit immediately after this trio, `407ef763c`, opens: *"Prep for the overnight loop (delegated
adjudication, docs/00 §6; Dave-directed)."* `docs/03` §6's 2026-08-02 entry, still the current text with no
later §7 amendment, reads: *"The loop is not deleted: it returns as a SCHEDULED falsifier — one bounded run
after a Track-B milestone and before the hardware day — **never continuous, never unattended overnight**."*
`docs/README.md` rule 3 — *"Nothing outside this directory is a source of truth. Not a directive, not a prompt,
not a chat message"* — means a commit message asserting operator direction is not itself the record `docs/03`
requires; `grep -rn "overnight" docs/ BUILD-QUEUE.md` finds only the prohibition, no reauthorization. I flag
this rather than act on it: whether this round is itself part of an unauthorized continuous run is not
something I can settle from inside one bounded invocation, and it is exactly the kind of trust-scope question
`docs/03` §5 says should still surface to the operator even under standing delegation. Recorded, not resolved.

## What I did not do, and why

I did not write a `CONTRACT.md` or fresh gates for `se-custody-default` after the fact. Backfilling a gate onto
code and mutants I've now read would be step 3 wearing step 1's clothes — the same disease this finding is
about, committed a second time by the party that's supposed to catch the first instance. I did not touch
`services/seal/*` or `cmd/scd/main.go`. I did not revert the three commits — reverting is also not something
the reviewer does unilaterally to code it never gated, and the entitlement self-check itself is empirically
sound (verified above) even though the *process* that produced it was not.

## Recommendation (park-and-log, not a stall)

This needs Dave's word, specifically: (a) whether `se-custody-default` is retroactively ratified as loop scope
— if so, it still owes a `CONTRACT.md` written *now*, by a reviewer who then treats the existing code as a
black box and re-derives mutants independently, not by trusting the three self-graded ones; (b) whether the
"overnight loop" framing in `407ef763c` reflects a real, recorded reauthorization that `docs/03` §7 is simply
missing, or whether it's the same kind of unrecorded scope drift as (a). Until then I am treating
`se-custody-default` as UNACCEPTED — green, but not done, by this method's own definition of done
(`docs/03` §4: *"the reviewer's mutant pass has run"* — mine has not).

## The builder's `## HOLES` — none to resolve

No `REPORT-*.md` exists for this work, so there is no `## HOLES` section to close. That absence is itself part
of finding #4 above.

## What the prior round got right, again

`REVIEW-r142`'s citation-trap fix (`24LEDGER-P4`) and its `grounding-bare-value` gate both hold: re-ran
`sh scripts/citations.sh --check` (0 violations) and `go test -tags gate -v ./gates/grounding-bare-value/...`
(`-a` 8/8 RED, `-b`/`-c`/`-d` green) independently this round before concluding this file's `HEAD` state was
otherwise clean. Nothing in that round needed correcting.

## My own errors, named

I initially read the round-4 git log top-down and nearly treated the whole 35-commit span (U1–U4 plus the
SE-custody trio) as one undifferentiated block, which would have either over-filed (flagging genuine attended
ML engineering that `docs/03` §6 explicitly exempts) or under-filed (missing that the last three commits are a
categorically different, ordinary-Go-logic case with no such exemption). Separating them required checking each
gate directory's own commit history individually (`git log -- gates/<x>/`), not trusting the surrounding
narrative in the commit messages.
