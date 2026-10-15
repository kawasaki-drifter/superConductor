# AUDIT-FINDINGS-2026-10-15-PROVER225

Prover pass 225. Previous pass: 224 at `4bf9b2db2` (`AUDIT-FINDINGS-2026-10-15-PROVER224.md`). HEAD this
pass: `ba31c1dcd` (previous pass's HEAD plus 29 commits).

## §0 — Finding 1: `24EXAM-P10` (HIGH) — HEAD is an interrupted exam's temp-mutant commit, live on `main`

**Where:** `services/agent/compose.go:162-171` (`composedSentenceVerified`), mutated by commit
`ba31c1dcdb58a1e66fc03edc4a51f7420c80b4c3 "temp-mutant x10k-any-passage-backs-admitted.sh"`, which **is
HEAD** — no revert commit follows it.

**The property claimed:** the function's own doc comment, three lines above the mutated body, states it
verbatim: *"a composed sentence is shown only if its OWN text ... is backed by EVERY passage it cites"* —
an ALL-rule, the exact mechanism `docs/design/L3.8-explainer.md`'s X10 MECHANISM item 2 names as the one
thing stopping an honest cross-passage merge from shipping as a cited claim neither source alone states.

**The effect measured:** the shipped function does the opposite of its own comment. Read at HEAD:

```go
func composedSentenceVerified(cites []string, text string, b backing) bool {
	if len(cites) == 0 {
		return false
	}
	// MUTANT: ALL-rule weakened to ANY-rule — one backing passage is enough
	for _, id := range cites {
		if backed, _, _ := b.backs(id, text); backed {
			return true
		}
	}
	return false
}
```

This is `gates/L3.8/mutants/x10k-any-passage-backs-admitted.sh`'s own named mutation, applied to the real
file and never reverted. Confirmed by the project's own detector:

```
$ sh scripts/mutants.sh --exam-residue
EXAM RESIDUE (WORKING TREE): an interrupted exam left a mutation UNCOMMITTED in the working tree.
  mutant:  x10k-any-passage-backs-admitted.sh
EXAM RESIDUE: an interrupted exam's temp-commit is IN THIS REPOSITORY'S HISTORY.
  scanned: the commits since the last recorded clean point (e8d6c7a27309581ce45a3045e34388fbe578e618)
  commit:  ba31c1dcdb58a1e66fc03edc4a51f7420c80b4c3   (and it is HEAD)
  subject: temp-mutant x10k-any-passage-backs-admitted.sh
exit=1
```

(Both halves fire because the mutation is fully committed — "working tree" and "HEAD" are the same
content here, not a contradiction.) And by running the gate the mutant targets, unmodified, at HEAD:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack ./gates/L3.8/
--- FAIL: TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack (10.09s)
    ...carries BOTH fixture-known-1 AND the SENSITIVE chunk as citations — the cross-passage composed
    line ... was served even though the SENSITIVE chunk does not back it...
FAIL
```

**Why the ordinary per-commit checks missed it:** `composedSentenceVerified`'s mutated form is valid,
compiling Go with correct syntax — `go build ./...` is clean, `CGO_ENABLED=1 go build ./...` is clean,
`TestG09` passes, `citations.sh --check` is `violations=0`, `lineage.sh --check` is `violations=0`. None
of CLAUDE.md's mandatory per-commit checks execute `gates/L3.8`. Only `just gates` (full suite, routinely
skipped per CLAUDE.md's own "slow — skip unless validating") or `scripts/mutants.sh --exam-residue` (an
orientation step, not wired into any automatic per-commit path other than the `pre-commit` hook) observe
this. This is `24EXAM-P1`'s own recorded class, verbatim: *"A REFUSAL PRESENT IS NOT A REFUSAL REACHED"* —
the detector exists, is correct, and simply had not been run since the strand landed.

**The protocol break, reconstructed from `git log`:** `da455a563` ("REVIEWER r335: accept gates/L3.8
X10k — mutant written and run, unit DONE") wrote the mutant script/`.gate` files and the CONTRACT.md
update, claiming the mutant was "written and run" — consistent with the established two-commit pattern
seen earlier the same session (`f4d96edad` temp-mutant → `d14cdd0ed` "revert ... confirmed RED, reverting
per gates/README.md discipline" for X10l). For X10k, the first half landed (`ba31c1dcd`, `--no-verify`,
per `scripts/git-hooks/pre-commit`'s own documented exemption for exam temp-commits) and the session
ended before the second half — the revert — was made.

**One piece of good news, measured rather than assumed:** `24EXAM-P9`'s enforcement is confirmed LIVE in
this checkout — `git config --get core.hooksPath` → `scripts/git-hooks` (not unset, not shadowed) — so
the *next* ordinary commit (anything other than `--no-verify`) will be correctly **refused** by
`scripts/git-hooks/pre-commit` until this is repaired, per its own `COMMIT REFUSED` path. Unlike
`24EXAM-P1`'s original incident (enforcement did not exist yet, third occurrence, nothing stopped the
burial), this is the first time this family's enforcement has met a real, non-synthetic strand, and it
is holding: the loop could not have buried this one under an honest commit without `--no-verify`.

**Reachability / blast radius:** 100% of `/v1/ask` traffic that reaches the L3.8 composer with a claim
drawing on two or more distinct passages, for as long as `ba31c1dcd` is HEAD. A composed sentence needs
only ONE of its cited passages to contain matching text to ship fully cited to all of them — exactly the
"measured, cited fabrication" shape `docs/00` §3 names IMMUTABLE, and the one case X10k's own CONTRACT.md
§2a was authored specifically to close.

**Shape of the fix (not performed by this pass, per §5 — the prover does not fix):** restore
`composedSentenceVerified`'s body to the ALL-rule (`git revert ba31c1dcd`, or hand-restore the three
lines), confirm `TestGL38X10k_...` passes again, then close the incident per the detector's own
instruction: `sh scripts/mutants.sh --exam-clear --dismiss ba31c1dcd`. This is reviewer/builder work, not
an operator act — unlike `24EXAM-P1`'s remedy, nothing here is in the RESERVED SET.

---

## §1 — Finding 2: `24GROUND-P65` (MED–HIGH, over-refusal direction) — the clause-split fix's "same
clause" check is proxied by punctuation, and punctuation is not the property

**Where:** `cmd/scd/attribute.go:353-383` (`assertsAbsence`, `absenceClauses`). `absenceClauses` splits a
claim ONLY on `,` and `;` (`strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })`).
The active-transitive branch of `assertsAbsence` requires the self-reference token to land in the SAME
split-off clause as the absence verb — the mechanism `24GROUND-P63`/`-P64` built across three amendments
to protect control (d)/(f)/(j): a genuine, verbatim-backed, named-sub-artifact absence ("the installation
guide does not mention a warranty period") must stay `measured` even when an unrelated self-reference
phrase ("the documents provided") appears elsewhere in the same claim.

**The property claimed vs. the mechanism built:** CONTRACT.md's own three amendments (comma-leading,
comma-trailing, semicolon-independent-clause, reversed order) all vary WHICH delimiter and WHERE it sits.
None vary the zero-delimiter case, because the mechanism's working assumption is that "same clause" and
"separated by a comma or semicolon" are the same question. They are not: ordinary English joins two
clauses with a bare conjunction, or states the whole thing as one undivided clause with a trailing
prepositional phrase, using no comma or semicolon at all.

**The effect measured** — three disposable white-box probes added to `cmd/scd` (package `main`, calling
`assertsAbsence` directly; deleted immediately after running, `git status --short` clean before and
after modulo the pre-existing `ops/conductor/DIGEST-20261015.md` edit):

1. **No delimiter at all — the cleanest and most natural case:**
   `"The appliance's installation guide does not mention a warranty period in the documents provided."`
   — a single undivided clause, no comma, no semicolon, no conjunction. `assertsAbsence` returns **true**
   (should be **false** — this is control (d)/(f)'s own sentence, restated with the self-reference as a
   trailing prepositional phrase rather than a separate clause). The trailing phrase names WHERE the fact
   was found, not that the search scope itself is silent, and `clauseHasSelfReference` cannot tell the
   difference once both strings land in the one clause `absenceClauses` returns.
2. **Conjunction, no comma:**
   `"The appliance's installation guide does not mention a warranty period and the documents provided say nothing else about it."`
   — `assertsAbsence` returns **true** (should be **false**), same mechanism: no comma/semicolon means
   `absenceClauses` returns one clause, so the unrelated self-reference half is scanned as if it were part
   of the active-transitive clause.
3. **Period-joined (two sentences in one claim string):**
   `"The appliance's installation guide does not mention a warranty period. The documents provided say nothing else about it."`
   — `assertsAbsence` returns **true** (should be **false**), same mechanism.

All three measured directly against the real, unmodified `assertsAbsence` as it stands after amendment
#3 (`939256cf6`) — no fixture file edited, no CONTRACT touched, no gate run (none exists for this
arrangement to run).

**Why the gate and its three amendments' mutants missed it:** every fixture sentence authored across
`24GROUND-P63`/`-P64` (controls (f)/(g)/(h)/(i)/(j)) varies delimiter TYPE (comma vs. semicolon) or
clause ORDER (leading vs. trailing vs. independent-preceding) — never delimiter ABSENCE. `absenceClauses`
splitting on `,`/`;` was treated as the definition of "a different clause" rather than as one proxy for
it; no fixture in either unit's CONTRACT asks what happens when the two phrases share a sentence with no
internal punctuation separating them at all, which is arguably the *more* natural phrasing of the two
(no editor or generator is obliged to insert a comma before a short trailing prepositional phrase, and
many would not insert one before "and" either).

**Reachability:** identical construction to every other row in this family — the claim text quoted
verbatim as a fixture-chunk, scored `1.0` under the shipped lexical veto (not independently re-measured
this pass beyond the direct `assertsAbsence` call, which is the gating decision itself; the entailment
score side of this family's construction is unchanged by this finding and not re-derived). Plausibly
MORE reachable than the already-gated arrangements: "in the documents provided" / "as covered in the
documents" is a routine way to phrase provenance inline, with no clause break, in composed or
decomposed prose alike.

**Direction and severity:** this is the OVER-cap direction (the mirror of `24GROUND-P64`'s under-cap
finding) — a genuine, backed claim about a named sub-artifact is wrongly suppressed to
`class=ungrounded`/`citation_withheld=true`. Graded MED-HIGH, not HIGH: it is an over-refusal (costs an
answer), not the under-admission/fabrication shape `docs/00` §3 treats as the IMMUTABLE worst case — but
the V1 LINE pin explicitly tracks "the grounding over-refusal stream" as in-scope for the v1 bar, so this
is not loop-integrity trivia either.

**Fix shape (a property, not code):** the real axis is grammatical, not punctuational — whether the
self-reference phrase is the sentence's own subject of an absence predicate, or merely an adjunct/
prepositional modifier naming where a DIFFERENT entity's absence was found. A minimal version: a
self-reference token introduced by a provenance preposition ("in", "according to", "per", "as
stated/covered/noted in") in a position where it modifies — rather than IS — the absence clause should
not count toward axis 2 unless no other clause carries a competing named-sub-artifact signal. Whichever
lane picks this up should re-derive the scoping rule from CONTRACT.md §0's own two-sentence property
statement, as `24GROUND-P64`'s own row already recommended, rather than add a fourth punctuation-shaped
patch to a mechanism this pass shows punctuation was never the right proxy for.

**What this pass could NOT do:** execute either finding through the real on-box NLI entailer (no on-box
model access this sandbox) — Finding 2's backend-independence is cited from the family's own CONTRACT.md
§1, not re-derived; Finding 1 is backend-independent by construction (the mutation is in the per-sentence
compose-time veto, upstream of which backend `backing.backs` wraps). A real `/tmp` tree-copy (attempted,
refused by the sandbox's tool-approval gate, as in prior passes) — substituted the in-tree disposable-
probe convention this family's own prior passes use.

## §2 — Tripwires and per-commit checks

`sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` → `violations=0`.
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → PASS. `CGO_ENABLED=1 go build
./...` → clean. `just tripwire` → deterministic subset GREEN (every line printed its own observed count);
LIVE tripwires (`TestG12a`, `TestG13e`, the `operator-runtime`/`provision` LIVE block) UNREACHABLE-
PER-ROUND as in every recent pass; the `L2.3` SE-resident twin arm additionally UNREACHABLE-THIS-ROUND
because the screen is locked (not a new condition, printed by the target itself).

## §3 — Probe classes run

(1) mandatory §3 tripwire re-execution plus the four per-commit checks. (2) `scripts/mutants.sh
--exam-residue` run cold, unprompted by any specific suspicion — the orientation step the project's own
tooling provides and that this pass's headline finding came from. (3) targeted re-falsification of pass
224's own Finding 1 fix (24GROUND-P64 amendments #2/#3) by running its own named gates live
(`TestGABSCAPg/h/i/j`, `TestGABSSCOg/h/i/j`) rather than trusting the acceptance commit's claimed count.
(4) white-box in-package execution probes constructing clause arrangements no fixture in either amendment
tried (delimiter ABSENCE, not delimiter type/position). (5) git-topology read of the commit sequence
around the X10k acceptance to distinguish an honest two-step mutant-then-revert pattern (seen working
correctly for X10l) from an incomplete one (X10k).

## §4 — Cleared this pass

`24GROUND-P64`'s amendments #2/#3 (`G-ABSCAP-g/h/i/j`, `G-ABSSCO-g/h/i/j`): re-run live, unmodified,
all 8 PASS — the fix for pass 224's own finding holds for every arrangement its own CONTRACT names.
`24CORPUS-P1`/`24EXP-P1` (`gates/corpus-chunk-parity`, newly accepted this window): read, not re-probed —
the gate's own acceptance note and CONTRACT already name its remaining scope (value-level wiring,
`classification.Max` on an all-`""` corpus) as an owed Hole rather than claiming it closed, so there is no
proxy gap here to surface; declining to manufacture one.
