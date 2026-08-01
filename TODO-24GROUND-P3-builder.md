# TODO — `24GROUND-P3` (builder round b39)

*Gated by `REVIEW-24GROUND-P2-24GROUND-P3.md` §8. HEAD at start `c222ab1e`.*

---

## 0. THE ROW, in one line

`grounding.ResolveCitation` is **not injective**: `CiteLabel`'s domain and codomain overlap (the product
polices no id FORM — deliberately, amendment 1), so one citation string can designate two different known
chunks and the code silently picks one. Obligation **L3.3-6**: *ambiguous ⇒ resolve to nothing*.

**The difficulty, stated by the reviewer and it is the whole job:** green `G-L3.3f` **without** redding
`G-L3.3g`. `G-L3.3g` is the anti-vacuity direction — `24GROUND-P2`'s landed half must survive. A fix that
just deletes the unwrap greens F and reds G.

## 1. BASELINE, measured at `c222ab1e` before any edit

```
go test -tags gate -count=1 -p 1 -run 'TestGL33f|TestGL33g' ./gates/L3/l33/ -v
  --- FAIL: TestGL33f_ResolutionIsInjectiveOrItRefuses   (arms 1,2,3 FAIL; arm 4 PASS)
  --- PASS: TestGL33g_TheProductAcceptsTheFormItRenders
```

Matches the contract's table exactly. Nothing inherited.

## 2. THE PLAN

**One site: `api/grounding.ResolveCitation`.** The obligation is frozen on the RESOLUTION (contract
amendment 2, "WHERE THE OBLIGATION IS PUT"), and both assembly sites already *share* the predicate rather
than re-deciding it — so the class is fixed by one function. No frozen signature changes.

The current function is a PREFERENCE ORDER (exact beats unwrap, first match wins). That is exactly what
makes it non-injective: when two forms both hit, it silently prefers one. Replace the order with a
**candidate SET**:

| # | candidate | why it is a form the product may accept |
|---|---|---|
| 0 | `cite` verbatim | the id the model wrote, unmodified — **this one is new, and it is what fixes arm 2** |
| 1 | `TrimSpace(cite)` | the model emits the label inside prose; a trailing newline is not a different citation |
| 2 | the unwrap of (1) | the product's own `CiteLabel` rendering, handed back (`24GROUND-P2`) |
| 3 | `TrimSpace` of (2) | `[ x ]` — the same tolerance inside the label |

Keep only candidates that are `Citable(_, known)`, dedupe by value. **Exactly one ⇒ resolve. Zero or more
than one ⇒ refuse** (`"", false`) — dangling, dropped, which is a sanctioned outcome.

### Why candidate 0 is load-bearing and not decoration

Arm 2 is `known{" 4f1a ", "4f1a"}`, model cites `" 4f1a "`. Today `TrimSpace` runs FIRST and unconditionally,
so the raw string the model actually wrote is never even asked about — it resolves to `"4f1a"`, somebody
else's chunk. That is the regression new at `beae5378`. With candidate 0 present the raw id is a candidate
too, both hit, and the set has two members ⇒ refuse. **Refusing is not the only pass** here (the gate also
permits emitting `" 4f1a "` exactly), but "exact wins" is NOT available as a general rule — see below.

### Why "prefer the exact match" is the WRONG fix, and I checked before writing it

It is the obvious one-liner and it greens arm 2. It **fails arm 1**: there the raw cite is `[<victim>]`,
which IS the plant's bare id and IS in `known`, so "exact wins" emits the plant — the 47.3-bar claim
footnoted to the 3.0-bar chunk. The ambiguity is real in both arms; only one of them has a "right" answer
that a preference rule can name, so the rule cannot be a preference. **Injective-or-refuse, per L3.3-6.**

## 3. ORDERED

1. **[done — §1]** Baseline `G-L3.3f` / `G-L3.3g` in the LIVE tree.
2. **[done]** Re-derive the candidate enumeration by hand against all 8 arms of both gates before editing.
3. **[done]** `ResolveCitation` → candidate set + injectivity. `unwrapCiteLabel` split out so the unwrap
   still knows the delimiters only through the single declaration.
4. **[done]** Own tests (they do not count) for the ambiguity classes, incl. the ones no gate covers.
5. **[done]** `G-L3.3f` green AND `G-L3.3g` still green, same command as §1.
6. **[done]** Whole `gates/L3/...` + `gates/SPINE` + `gates/verbs-substance` + every unit that touches
   grounding — *a fix at one site is a hypothesis about a CLASS*, and r36's law: **a pending fix can make an
   older gate's FIXTURE illegal, and `--verify-applies` cannot see that.** Tree-wide run.
7. **[done — 9 units swept, 2 rots mine, 1 pre-existing]** `--verify-applies` per-unit on every unit whose mutants
   anchor on a line I moved. This is
   `H-r38-3` — the reviewer's own new hole says nothing in a round forces this sweep after a product change,
   and the last two product fixes rotted mutants silently. **I am doing it as a builder even though the
   instrument is the reviewer's, and I only REPORT — I do not re-author.**
8. **[done]** The comment correction the contract records as owed (amendment 2, "A CORRECTION THE PRODUCT
   OWES") — product code, my lane, and it is `docs/04` #14: test the property a comment asserts.
9. **[done]** `REPORT-24GROUND-P3-builder.md`.

## HOLES

- **`H-b39-1` — the fix makes a REAL citation refusable, and no doc says which way that should fall.**
  After this change, an operator whose corpus happens to contain both `x` and `[x]` loses the citation to
  `x` entirely: the claim downgrades to `ungrounded` (ANSWER) or the line becomes `UNKNOWN` (REPORT). That
  is the outcome L3.3-6 mandates and I think it is right — a dangling citation is VISIBLE and a wrong one is
  not — but it is a **denial-of-grounding** reachable by one planted row: plant `CiteLabel(v)` for every
  chunk `v` you want silenced and the appliance goes quiet about them while reporting nothing wrong.
  `24GROUND-P3` is stated as an integrity row and this is its availability shadow. Not gated, not mine to
  freeze; recorded because the ONLY cure is route (2) (constrain the id space where `known` is built) and
  the reviewer has explicitly sited that elsewhere (`H-r38-2`).
- **`H-b39-2` — `Validate` is a third site and it is now provably behind the other two.** It asks `Citable`,
  i.e. membership + identifier, and it is the check the record is judged by. It cannot see ambiguity because
  by the time it runs the citation is already resolved. Prover pass 69 cleared this as "NOT a drift" and I
  agree at HEAD — but the reason it is not a drift is that nothing else calls `Validate` on UNRESOLVED
  citations, and nothing enforces that. A future caller that validates model output directly gets the old,
  non-injective semantics with no warning. **A guardrail whose safety depends on its callers' order of
  operations is one refactor from being wrong.**
- **`H-b39-3` — I did not take route (2), deliberately, and the reviewer should confirm that was right.**
  `guard.CorpusChunkForContext` admits the plant (`G-L3.3f` arm 4, re-measured green this round). Refusing
  it there is "welcome and not sufficient" per the contract, and `H-r38-2` records that no gate observes it —
  but the reviewer also wrote that siting it is a `verb-cite`/`L2.2` question and **not this row's**. So
  taking it here would be me choosing the site the reviewer declined to choose. **Absence is the only honest
  representation of absence** — I built the frozen obligation and nothing else.
- **`H-b39-4` — the whitespace half of the finding has no gate for its *non*-collision case.** `G-L3.3g`'s
  arms all use `known{victim}` and cite the bare or labelled form; nothing asserts that `" <victim> "` (the
  ordinary trailing-newline case, no collision) STILL resolves. That tolerance is the stated reason
  `TrimSpace` is in the function at all, my candidate 1 preserves it, and I wrote my own test for it — but a
  future fix could delete `TrimSpace` entirely, green every gate in the tree, and silently re-break the
  prose-quoting case that motivated it. Owed as a `G-L3.3g` arm, not writable by me.
- **`H-b39-5` — the tree-wide gate run is an exam-applying target that commits to `main`.** MEASURED this
  round the hard way: `go test -tags gate ./gates/...` drove `scripts/mutants.sh` into six
  commit-and-reset cycles, held `.git/index.lock`, and swept my entire uncommitted fix into a
  `temp-mutant` commit that `main` was then parked on **with `git status` reading CLEAN**. Recovered via
  `git reset --mixed` + `git checkout -- scripts/mutants.sh`. Full account in
  `REPORT-24GROUND-P3-builder.md` §6. Nothing about `go test ./gates/...` looks like an exam-applying
  target and `docs/03`'s "never run two at once" does not name it.
- **`H-b39-6` — `--verify-applies` is per-unit and nothing knows the unit list.** I picked nine units by
  grepping the mutant corpus for `grounding.go` symbols. It found my two rots and, by luck, a third
  (`gates/verb-cite`) that is **pre-existing at `c222ab1e`** — measured differentially, not claimed.
  There is no target that sweeps every unit holding a `mutants/` dir, so completeness is a function of how
  well a builder guesses. Extends `H-r38-3` from "nothing requires the sweep" to "nothing scopes it either".
- **`H-b39-7` — five untracked `drive-unmanned-*.log` at the repo root, still.** Unchanged from `H-b38-8` /
  `H-r37-7` (Q7 datum). Not mine to sweep; re-measured, still five.
