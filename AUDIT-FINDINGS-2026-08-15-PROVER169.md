# AUDIT FINDINGS — PROVER PASS 169 (out-of-loop falsifier) at `833b48dc2` (previous pass: 168 at `8b1ad83dc`)

**Units since pass 168:** `24LEDGER-P3` built and ACCEPTED (`G-CIT-j`, `REVIEW-r140`/`r141`) — `scripts/citations.sh`
now resolves against the closed two-file ledger set. `24GROUND-P23` built and ACCEPTED (`gates/grounding-segmentation`,
`G-SEG`, `REVIEW-r141`) — `api/grounding/support.go` now splits a chunk's facts on the LINE axis, one level finer
than `splitSentences`' full-stop axis, closing the bullet-list recombination pass 167 filed. `24INTENT-Q8` recorded
(operator ruling, drift acknowledged, redirect re-sequenced — not a unit). `c5f8b3829` (prompts/justfile: never
background the mutant sweep — process hygiene, not a unit).

Two rows filed this pass, both by execution: **`24LEDGER-P4`** (HIGH, REVIEWER lane — a live regression, found by
the ordinary per-pass tripwire re-run, not a targeted probe) and **`24GROUND-P25`** (MED, REVIEWER lane — a fresh
hole in `24GROUND-P23`'s own new surface, found by probing the axis its authoring rule has no substitution point
for, same law as passes 165/166/167).

---

## `24LEDGER-P4` — THE FIX FOR THE GHOST-ID CITATION TRAP REPRODUCED THE SAME TRAP, IN THE FILE THAT DESCRIBES THE FIX

**Where:** `REVIEW-r141-accept-24GROUND-P23-and-24LEDGER-P3.md:76`, `:88`, `:138` — three literal occurrences of the
token `` `24CIT-P60` `` in reviewer prose, id-shaped and with no ledger row, exactly the shape `gates/D0`'s
`TestG09_CitedFindingIdsHaveLedgerRows` (`G0.9`) exists to catch.

**Property claimed:** `24LEDGER-P1`/`G0.9` — every finding id cited anywhere in the tree either has a ledger row
or is declared `PROSPECTIVE:` at its citation site (`gates/citation-routing/CONTRACT.md` §2). `24LEDGER-P3`,
accepted THIS ROUND, extended the same guarantee to the two-file archive split.

**Effect measured, live tree, HEAD `833b48dc2`, no adversary, ordinary prose (a clean `git clone` copy, not the
live repo):**

```
$ sh scripts/citations.sh --check
UNROUTED 24CIT-P60 REVIEW-r141-accept-24GROUND-P23-and-24LEDGER-P3.md:76
UNROUTED 24CIT-P60 REVIEW-r141-accept-24GROUND-P23-and-24LEDGER-P3.md:88
UNROUTED 24CIT-P60 REVIEW-r141-accept-24GROUND-P23-and-24LEDGER-P3.md:138
...
CENSUS: cited=281 resolving=275 declared=0 violations=3

$ go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows -v ./gates/D0/...
--- FAIL: TestG09_CitedFindingIdsHaveLedgerRows

$ just tripwire
TRIPWIRE FAILED: the citation census (scripts/citations.sh) exited 1 ...  # aborts before the deterministic block prints
```

Bypassing the recipe's citation-gate abort (disposable `/tmp` copy only, never committed — the established method
from pass 168) to look past it: every one of the 5 product-safety tripwires is GREEN by direct run (below), and
the ONLY deterministic-block line that reds is `finding-routing-integrity (24LEDGER-P1 meta-gate) ->
TestG09_CitedFindingIdsHaveLedgerRows [g09-cite-a-finding-with-no-row] RED`. `just gates` is affected too
(`gates/D0/` is in `./gates/...`).

**Why this is not just a repeat of `24LEDGER-P3` — it is the SAME defect shape landing a second time, one commit
after the first instance was fixed, in the file written to fix it.** `REVIEW-r141`'s own §2 narrates, correctly,
that `REVIEW-r140:22`'s literal `24CIT-P60` citation tripped `G0.9` and was the reason `gcit-h`'s mutant
certification briefly rested on a coincidental red; it says the fix was *"rewording `REVIEW-r140`'s own line 22
… `` `UNROUTED 24CIT-P60` `` → `` `UNROUTED` at both sites of the fixture's own synthetic ghost id, `` `ghostID(60)`
`` "*. But describing that reword required re-quoting the token, and did so three times, unreworded, in the very
paragraph explaining the fix (§2, and again in "My own errors, named"). The commit that closed the finding
opened it again, in the same file, in the same round.

**Why no gate or mutant saw it coming:** `G0.9` is a real, executing gate and it DID catch this — the census is
working exactly as designed. What missed it is process, not mechanism: nothing re-ran `TestG09` against
`REVIEW-r141.md` after it was written and before `833b48dc2` was committed, the same gap `REVIEW-r141`'s own §2
names as the reason `r140`'s instance sat unfixed for a full round ("it sat unfixed because nobody had re-run
`TestG09` against my own file since I wrote it"). The lesson was written down and the same file-class (a
`REVIEW-*.md` narrating a citation-routing fix) tripped it again before the ink dried.

**Reachability / blast radius:** governance-integrity only — nothing here reaches a served answer or any of the
5 product tripwires (all confirmed green, below). But it means `just tripwire` and `just gates` are RED at HEAD
for the whole tree, right now, blocking certification of any further round until fixed — the identical cost
`24LEDGER-P3`'s own row named for the archive-split regression.

**Shape of the fix (a property, not code):** the three literal `24CIT-P60` occurrences in
`REVIEW-r141-accept-24GROUND-P23-and-24LEDGER-P3.md` need the same treatment the builder already gave its own
`REPORT`/`TODO` files (`56926cabe`) and `REVIEW-r141` gave `REVIEW-r140:22` — describe the fixture id without
typing the literal id-shaped token (e.g. `` `ghostID(60)` `` alone, or `` "UNROUTED" `` with the number elided).
Re-verify with `TestG09` and `scripts/citations.sh --check` before the file is committed, not after — a standing
habit, not a one-off patch, given this is the second round running this exact trap has fired in a reviewer's own
prose.

---

## `24GROUND-P25` — A BARE-NUMBER LIST STILL RECOMBINES ACROSS LINES; `G-SEG`'S OWN AUTHORING RULE NEVER VARIES THE AXIS THAT LETS IT

**Where:** `api/grounding/support.go:137-154` (`splitLines`), `:172-190` (`endsMidValue`) — both new surface from
`24GROUND-P23`, accepted this round.

**Property claimed:** `gates/grounding-segmentation/CONTRACT.md` §1 — *"A CLAIM THAT RECOMBINES ONE LINE'S
SUBJECT WITH ANOTHER LINE'S VALUE MUST BE REFUSED"*, for cross-line recombination in ANY unpunctuated
bulleted/plain rendering. `G-SEG-a` is accepted, mutant-certified 5/5, and its own §3 authoring rule states the
family generator varies ONLY the boundary mark — never the facts' words, order, or subject labels.

**Effect measured**, same clean-clone copy, same commit HEAD `833b48dc2`, `ChunkBacksClaim` called directly (the
established shape for every sibling in this arc — `CONTRACT` §2 itself says this unit "observes `ChunkBacksClaim`
directly"), reusing `G-SEG`'s own four domain nouns (pump, valve, sensor, controller) so the vocabulary is not
mine:

```
- Primary pump count: 4          - Redundant valve count: 2       - North sensor count: 1        - Alpha controller revision: 3
- Backup pump count: 12          - Standby valve count: 9         - South sensor count: 6         - Bravo controller revision: 8
```

Claim `"Primary pump count: 12"` (Primary's subject, Backup's number) → **`ChunkBacksClaim` = true, both bulleted
and plain renderings, all four families: REACH 8/8**, the identical shape and identical reach count `G-SEG-a`'s
own CONTRACT table reports for the defect it fixes. Controls, run in the same probe: the punctuated twin
(`"Primary pump count is 4. Backup pump count is 12."` ⊢ `"Primary pump count is 12."`) correctly REFUSES,
isolating the boundary mark as the axis exactly as `G-SEG-e` requires; each line's own flat claim (`"Primary pump
count: 4"`, `"Backup pump count: 12"`) is still correctly ADMITTED — the fix's admit floor (`G-SEG-b`/`-d`) is not
broken by this probe.

**Mechanism, traced not guessed:** `splitLines`' fact-boundary guard is `startsNewFact(line) && !endsMidValue(cur)`
(`support.go:145`). `endsMidValue` exists to stop a wrapped VALUE-then-UNIT pair (`"…rated for at least\n300
psi."`) from being cut before the unit arrives, by testing whether the accumulated fact so far ends in a bare
digit run. But a list item whose value genuinely has no unit — a count, a revision number, an index — ALSO ends
in a bare digit run, and is indistinguishable to this heuristic from a value awaiting its unit. `endsMidValue`
then suppresses the split at that junction unconditionally, and the next raw line is appended UNSTRIPPED (with
its own list marker still attached) onto `cur` — reverting exactly to `24GROUND-P9`'s pre-`P23` pooling for that
one pair of lines. The two merged lines then reach `sentenceBacksClaim` as one bag of tokens, and condition (3)'s
bigram-SET check (`support.go:314`, `adjacentPairs`) is satisfied by two EDGES drawn from two DIFFERENT
occurrences of the shared word (here, both lines' trailing `"count: N"`) rather than by one real path through the
sentence — the same "edges exist, no path threads them" gap the bigram check has everywhere a shared word
reoccurs, now reachable because the merge that was supposed to stop existing is the thing that puts both
occurrences back in one bag.

**Why `G-SEG`'s own gates and mutants cannot see it — structural, not incidental.** `CONTRACT.md` §3: *"What
varies across a family's six derived strings is never the facts' words, order or subject labels — only whether
the boundary between them is a raw `\n` … or a full stop … and whether line 1 carries the hedge."* Every one of
`G-SEG`'s four families (`valve`/`pump`/`bearing`/`sensor`, §1's own table) uses a fixed, unit-bearing value
phrase ("900 psi", "180 litres each minute", "60 Nm", "95 C") — `§7.1` even records the authors DELIBERATELY
choosing a value phrase with no lexicon collision, but never revisited whether it should carry a unit at all. The
`endsMidValue` axis this hole lives on — does the fact's terminal token carry a unit word or not — has no
substitution point anywhere in the family generator, the same structural class as case (pass 165), the line
break itself (pass 167) and the negation count (pass 166): an axis a mutant could vary in the product but no
authoring rule in this arc ever varies in a fixture. `apply_one` (`scripts/mutants.sh`) cannot invent this axis
either — a mutant tests a HYPOTHESIS the CONTRACT states, and `CONTRACT §5`'s six owed mutants (reproduced in
`REVIEW-r141`) do not include it. Confirmed empirically: no line in `gates/L1.3/fixtures/grounding-corpus/*.txt`
(the one real, shipped corpus this arc's gates read) ends a list item in a bare, unit-less number, and no
`.go` fixture anywhere under `gates/` feeds `ChunkBacksClaim` a chunk with that shape.

**Reachability / blast radius:** an ordinary bulleted or plain-wrapped list of counts, revisions, indices or
similar unit-less numeric fields — no plant, no injection, no unusual typography, the exact `.md`-corpus,
deterministic-path reachability `24GROUND-P23` itself established for this arc. Narrower than `P23`'s own reach
(2,304/2,304, ANY bullet list): this needs (a) at least two list items whose values are bare numbers, and
(b) the two items sharing a trailing descriptive word ("count", "revision" …) so the claim's two bigrams each
land on a real edge from a different occurrence. Graded MED rather than HIGH on that narrower reach, matching
`P21`/`P22`'s grading logic rather than `P23`'s "total, any list" reach — but it is the identical IMMUTABLE
violation (`docs/00-PRODUCT.md:47`), served `class="measured"` with its citation intact through the same door
`P23` traced (`services/agent/backing.go:146`), and it sits in code that did not exist before this round.

**Shape of the fix (a property, not code):** `endsMidValue`'s "ends in a bare digit, therefore mid-value" test
needs a way to tell "value awaiting its unit" apart from "value that IS the whole fact and simply has no unit" —
for instance, by NOT treating a bare number as mid-value when the line up to that point already matches a
complete `label: value` or `label is value` shape (i.e. the number is preceded by a copula or colon rather than
sitting bare at a phrase's end with no structural marker before it), or by scoping the guard to only the specific
wrap shape it was written for (a number with nothing else on its line, immediately followed by a lower-case
continuation) rather than any line whose LAST field happens to be numeric regardless of what precedes it. Whatever
shape is chosen, `G-SEG-d` (the genuine word-wrap floor) must stay green — the guard cannot simply be deleted, the
same "the floor forbids the split-on-every-newline degenerate" balance `CONTRACT §2` already states for the
sibling axis.

---

## §3 TRIPWIRES — ALL FIVE PROVEN BY RUN, seventh consecutive pass

#1 seal family: persistent custody/fails-closed/loader lines all GREEN by direct run (EPHEMERAL SE twins signed
and run too, per this host's identity — GREEN, 4/4). **#2 sandbox-denies-network, direct RUN,
`PASS 0.09s` (`TestG12a_NetworkDeniedByEnforcement`).** **#3 provenance-never-launders, LIVE tier half, direct
RUN, `PASS 1.61s` (`TestG13e_MlxLabelledSwapStillRefused`).** #4 append-only surface AND effect GREEN
(`TestG22a_RecordIsAppendOnly`, `TestG22g_RecordRefusesRawDML`). #5 no-unauthenticated-file-read GREEN
(`TestGStoreI_TraversalTagFailsClosed`). All five confirmed by direct execution in a clean clone at
`833b48dc2`, independent of `24LEDGER-P4`'s citation-gate abort (bypassed to reach the deterministic block, per
pass 168's method). **#2 and #3 are green by direct run for the seventh pass running despite the tripwire
target's own "unreachable-per-round" label on this host — a seventh data point for `24META-P2`; nothing
re-filed.**

The ONLY deterministic-block red is `finding-routing-integrity` (`G0.9`), which is `24LEDGER-P4` above, not a
product tripwire.

## §5 WHAT I GOT WRONG

My first attempt at a "reach" measurement for `24GROUND-P25` used a fixture I built to LOOK like a parallel-field
list (`"Primary pump count: 4"` / `"Primary pump count (secondary): 12"`) and it REFUSED, 0/8 — the qualifier
`"(secondary)"` I inserted broke the direct adjacency the bigram-set gap actually needs (`count` was no longer
immediately followed by the value on line 2). I nearly wrote this up as "narrower than expected, needs a
qualifier-free field name" before rereading my own trace: the working shape needs the shared word to sit
DIRECTLY before the number on both lines, nothing else. Rebuilt without the qualifier and got 8/8. *A reach
number from a hand-built fixture is a claim about that fixture, not about the mechanism, until it is re-derived
from the trace and re-run* — the same lesson pass 167 names for hand-traced witnesses in general, caught here
before it shipped rather than after.

## PROBE CLASSES

(1) ⭐ **the ordinary per-pass tripwire re-verification, not a targeted probe, is what surfaced `24LEDGER-P4`** —
same class pass 168 named, and it fired again one round later against a file that did not exist yet at pass 168.
(2) ⭐ **probe the axis an accepted unit's OWN authoring rule never varies** — `G-SEG`'s family generator fixes
every value phrase to carry a unit; the hole sits exactly on the sub-case that assumption forecloses, same law
as passes 165 (case), 166 (count), 167 (line break). (3) reuse the unit's OWN vocabulary and OWN family shape
when constructing the probe, so a reach number is directly comparable to the CONTRACT's own table (8/8, same
count, same domains). (4) drive `ChunkBacksClaim` directly, the established served-door proxy for this whole
arc, not a hand-argued trace. (5) run the punctuated control and the admit floor alongside every new-hole probe,
so a hole finding cannot be mistaken for a floor regression. (6) bypass `just tripwire`'s citation-gate abort in
a disposable, uncommitted copy to reach the deterministic block and re-confirm the 5 product tripwires
independent of `24LEDGER-P4`. (7) tripwire re-execution 7/7, both directly and via the deterministic block.

**NOT RUN (gap visible):** no live Docling extraction confirming any typographic-corpus premise (not needed by
either row this pass, but still open from prior passes); no injection probe against the grounding veto for a
SEVENTH consecutive pass — the longest-standing gap in this pass's own coverage; no live model draw / end-to-end
`/v1/ask` for either finding (both observe `ChunkBacksClaim` directly, matching the arc's established practice,
per `CONTRACT §2`); tree-wide `just mutants`/`--apply-all` not run this pass (carried, `24GATE-P1`/`P2`); mid-list
(3+ item) bare-number cases were probed by hand-trace and one measured control (a bare-number item flanked by
unit-bearing neighbours refuses, because the intervening merge breaks the specific bigram the claim needs) but not
swept broadly — recorded as CLEARED-for-that-shape, not exhaustively ruled out for every list length and
position; `24GROUND-P24` (the U+2019 gap) re-verified as still present and still unrouted per `24INTENT-Q8`, not
independently re-measured this pass.
