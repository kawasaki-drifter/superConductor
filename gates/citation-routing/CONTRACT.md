# gates/citation-routing — G-CIT

**Finding:** `OPEN-FINDINGS.md` → `24TRIP-P20` (MED, REVIEWER lane, gate first). Detail in
`AUDIT-FINDINGS-2026-08-14-PROVER156.md` §2.

**Authority:** `docs/03-METHOD.md` §2 (the lane rule — the reviewer owns `gates/`, the builder owns
everything else) and §4 (the reviewer's mutant pass is what makes green sufficient); `docs/04-ANTIPATTERNS.md`
#3 (a name that points at nothing). Do not restate these; they govern.

**Authored r133, gate-first.** `scripts/citations.sh` does not exist at authoring, so every arm below is RED
at HEAD for the stated reason — the census the exam needs has never been written. Nothing in this unit was
shaped by reading an implementation, because there is none.

---

## 1. The property this unit freezes

> **A citation of a finding id that has no ledger row is legitimate exactly when it is DECLARED PROSPECTIVE
> at the site that makes it — and a row filed later at that number does not silently satisfy it.**

`G0.9` today asks one question of every id cited anywhere in the tree: *does a row exist?* It has two outcomes
and no notion of time, and both of its offered remedies (*"file the row"*, *"fix the typo"*) are unavailable to
the party that trips it. **The measured cost is in the ledger row:** the builder wrote *"I am saying so in the
commit that lands it rather than leaving it for `24GROUND-P17`"* — naming a successor finding, which is good
practice — `G0.9` went red, `just tripwire` failed with *"unrecoverable-in-field. STOP"*, and **three commits
landed on it, including the round's own REPORT.** Then a prover filed an unrelated `24GROUND-P17`, the number
collided, the tripwire went **green by coincidence**, and the two citations now resolve to the wrong subject —
which is recorded, on the record, in `24GROUND-P17`'s own row.

**Both halves, and neither alone is the property:**

- **(i) POSITIVE.** A prospective citation is a thing the citer WRITES, not the absence of a row. The exam may
  not infer it, and may not go looking for a deferral verb.
- **(ii) NOT BY NUMBER ALONE.** A declared id and a ledger row of that number **MAY NOT COEXIST.** When the row
  arrives, a person must look and either re-point the citation or drop the number. The tree refuses to let a
  number do it silently.

### What is deliberately NOT the mechanism, and why — both were tried on paper first

- **Keying on the deferral verb** (*"leaving it for X"*, *"recorded as X"*, *"the next round"*). This is
  `G0.15`'s epithet trigger one file over, and `24GATE-P5` has since MEASURED that failure on `G0.15` itself:
  *a census that resolves by one-directional adjacency reads one grammar, not one property.* **The act needs
  no trigger word.** A census built this way ships blind in exactly the same way and its mutants all speak the
  grammar it matches, because they are written by someone reading the extractor.
- **A registry file** (`PROSPECTIVE-CITATIONS.md` listing declarations and their sites). A second index that
  can drift from the thing it indexes is `24TRIP-P6` — the defect, not the cure. `REVIEW-r132` §2 took the
  same reasoning the other way for `GATES.md` and it must not be reversed here.

**The form below survives both: the declaration lives ONLY at the citation site, and it is read as a form the
citer chose to write rather than as a sentence the census had to interpret.**

---

## 2. FROZEN — the declaration form

A **declaration** is text matching all of the following **on one line**:

1. the literal token `PROSPECTIVE:` — uppercase, with the colon, no other spelling;
2. whitespace, then the finding id, optionally wrapped in backticks;
3. whitespace, then a separator — an em dash, an en dash, or an ASCII hyphen — then whitespace;
4. then the **subject**: the rest of the line, which must be **at least 24 bytes** and contain **at least 4
   whitespace-separated words**.

**Scope: PER SITE.** A declaration covers citations of that id on the **same line** as the declaration, or on
the **line immediately following** it. Every other citation of that id — earlier in the file, later in the
file, in another file — is undeclared and is a violation. *A declaration is one person having looked at one
sentence; it is not a licence attached to a file.*

**The declaration may sit inside any comment syntax or none** — `//`, `#`, `<!-- -->`, or bare prose. The
census reads the token, not the comment.

> **This file contains no declaration, and cannot.** Every placeholder below is deliberately **not id-shaped**
> (`24EXAMPLE-PN` does not match the id pattern) because `gates/*/CONTRACT.md` is inside the census's own scan
> window: a well-formed declaration written here would be a REAL declaration in the standing corpus, and one
> naming an id that has a row would red the census by existing. That is `docs/04` #3 — a mutant that mutates
> nothing and reports success — and it is the reviewer's own recorded failure inside this very mechanism
> (`REVIEW-r132` §1). The same rule binds every arm and every mutant of this unit: **assemble id-shaped tokens
> at run time; never write one as a literal.**

```
PROSPECTIVE: 24EXAMPLE-PN — the head-set enumeration ceiling, not yet filed as a row
I am saying so in the commit that lands it rather than leaving it for 24EXAMPLE-PN.
```

---

## 3. FROZEN — the census the builder owns

**`scripts/citations.sh`.** It is not under `gates/`, and that is the whole point: **the party that writes the
citations must be able to reach the mechanism that judges them.** `G0.9`'s escape hatch is a Go map in the
exam, capped at 5, that may only shrink — correct for the backlog it was scoped to, and structurally
unreachable by the builder. This census is the reachable one.

### Invocation

```sh
sh scripts/citations.sh --check [--root <dir>]
```

`--root` defaults to the repository root. It exists so the exam can drive the census over constructed trees
whose answer is known, rather than over the live tree, whose answer is whatever the tree happens to say.

### The ledger file set — CLOSED, and not one name (added `G-CIT-j`, `24LEDGER-P3`)

The ledger is not always `OPEN-FINDINGS.md` alone. **The set of files that carry ledger rows must be a
DECLARED, closed set, consulted identically wherever this census (or `gates/D0`'s `G0.9`) asks "does finding
id X have a row"** — at HEAD that set is `{OPEN-FINDINGS.md, OPEN-FINDINGS-ARCHIVE.md}`, and a third file
may be added to it later the same way. This contract does not mandate a mechanism (two hard-coded names, or
a shared manifest both readers derive from) — `G-CIT-j` gates the outcome, not the source.

### Scan window — identical to `G0.9`'s, and that is deliberate

Every file whose extension is one of `.md .go .sh .json .txt .yaml .yml .swift .gate .plist`, plus `justfile`,
anywhere under the root, **excluding**: `.git/`, `node_modules/`, `.build/`, any file whose name begins with
`AUDIT-` (an out-of-loop pass FILES ids there before the operator routes them), and **every file in the
ledger file set** (their row bodies cross-reference other rows, so scanning any of them makes every citation
self-satisfying — true of `OPEN-FINDINGS.md` since `24LEDGER-P1` and, identically, of every other file the
ledger file set names).

A **ledger row** is the first `|`-delimited cell of a line beginning with `|` in a file in the **ledger file
set**, stripped of backticks and asterisks — a row is a row regardless of which file in that set currently
holds it. **Presence anywhere in the file is not a row** — at the commit that filed `24LEDGER-P1`, `grep -c`
answered 2 for an id that had no row, because the new rows MENTION the unrouted ids in their bodies.

### Verdict

Each cited id, at each site, is exactly one of:

| class | meaning |
|---|---|
| *(resolving)* | a ledger row of that id exists — no output, not a violation |
| `DECLARED` | no row, and a well-formed declaration covers this site — no violation |
| `UNROUTED` | no row, and no declaration covers this site |
| `COLLIDES` | a well-formed declaration covers this site **and** a ledger row of that id exists |
| `MALFORMED` | a `PROSPECTIVE:` marker **naming an id-shaped token** that is not a well-formed declaration (missing separator, subject under 24 bytes, subject under 4 words) |

> **`missing id` was in that list at r133 and is struck at r134** — the builder implemented the rest literally,
> measured the consequence, and declared it (`REPORT-24TRIP-P20` Deviation 2). A marker with no id-shaped token
> after it reads as *nothing this census can judge*, not as `MALFORMED`. **The frozen text contradicted itself:**
> §2's worked example is deliberately **not** id-shaped, for the reason §2 states, and under the literal reading
> that example and `G0.9`'s own remedy string — **the two artefacts in the tree that TEACH the form** — are
> violations. Measured at HEAD: 30 `PROSPECTIVE:` occurrences tree-wide, **not one carrying an id-shaped token**;
> every one is an assembled Go string, a placeholder, or prose about the mechanism. **What it costs is a
> diagnosis, not a detection:** a citer who writes the marker and forgets the id still gets a red, because the
> citation it was meant to cover is `UNROUTED` at its own line — the census just does not name the marker as the
> reason. **What it buys is that this mechanism can be written about in the tree it governs**, which is
> load-bearing for every `REVIEW-*`, `REPORT-*` and mutant that will ever discuss it.

**Output.** Zero or more violation lines on stdout, then exactly one summary line:

```
<CLASS> <ID> <path-relative-to-root>:<line>
CENSUS: cited=<n> resolving=<r> declared=<d> violations=<v>
```

**The four counts, defined at r134 because r133 left them undefined and two of them are PINNED BY ARMS** —
`G-CIT-d` requires `declared == 1` where one declaration covers two citation sites, and `G-CIT-g` requires
`declared == 9` over nine one-declaration files, so `declared` **cannot** be a count of covered sites. The gate
decided this by accident; it is written down now so a later reader does not read a green as evidence of
something else (builder HOLE 3, and the reading is the builder's):

| count | is |
|---|---|
| `cited` | **distinct ids** cited anywhere under the root — the same unit as the `20` floor below (*"fewer than 20 **distinct** ids"*) |
| `resolving` | **distinct ids** of those that have a ledger row |
| `declared` | **well-formed declarations**, not sites they cover and not ids |
| `violations` | **violation LINES** — one per `(site, id)` reported above |

**Exit.** `0` iff `v == 0`. `1` iff `v > 0`. **`2` if the census cannot answer** — and on `2` it must print
`CENSUS: CANNOT ANSWER — <reason>` and **must not** print a summary line.

It cannot answer when the ledger is unreadable or absent, when fewer than **50** ledger rows parse, or when
fewer than **20** distinct ids are cited in the scanned files. *A census that scans nothing reports success
forever* — `G0.9`'s own recorded law, and the reason both of its floors exist.

### Seam — the census must be READ

`docs/03` §3's seam mandate: a unit's gates must include the seam to whatever consumes its output. **The
consumer is the exam's verdict.** A census nobody delivers is `prover-pass73` and `24TRIP-P6` at once.

- the `justfile` gains a **`citations`** recipe running the census;
- the **`tripwire`** recipe runs the census **first**, and **aborts** on a non-zero census — before any other
  tripwire section prints. A verdict that reports the census failure at the bottom of a 200-line transcript is
  a disposition at the bottom of the file, which `REVIEW-r132` measured nobody reads;
- both honour **`SC_CITATIONS_ROOT`** as the census root when set. This exists so the seam is observable by
  execution instead of by grepping the justfile — *a regex over source text that checked constructors existed,
  and not that they were registered, is a recorded reviewer failure in this project.*

### Out of scope, recorded rather than buried

- **The pre-commit path does not run the tripwire.** Named in `24TRIP-P20` as *"smaller and separate"*. It is
  NOT gated here because deciding **which** path is the pre-commit path is `24EXAM-P9`'s subject
  (`core.hooksPath` is set to `scripts/git-hooks` by `drive.sh`, so `.pre-commit-config.yaml` declares a hook
  on a shadowed path), whose `Status` is empty. Gating it would decide a live measured finding the loop may
  not touch. **Revival: when `24EXAM-P9` is adjudicated.**
- **Whether hypothetical ids should be coinable in gate-parseable shape at all** (`24GROUND-P11`,
  `24REC-P20`). That is the OPERATOR fork in `24TRIP-P17`, and the declaration form here does not decide it:
  a hypothetical is not a prospective citation — it is never owed a row — and the two must not be merged by a
  gate. **Revival: when `24TRIP-P17`'s fork is decided.**
- **`G0.9`'s `knownUnrouted` map is not retired by this unit.** It is the exam's own independent control and
  it stays. Two implementations of a census is not `24TRIP-P6` here: an exam that reuses the implementation it
  grades certifies nothing. Where they may legitimately differ is recorded in `gates/D0/CONTRACT.md`'s change
  log for this round — `G0.9` reads declarations at FILE granularity, the census at SITE granularity, and the
  census is the stricter one.

---

## 4. Gates (executable, `//go:build gate`)

`gates/citation-routing/g_cit_citation_routing_test.go`. Every arm drives the **real census** over a
**constructed** fixture tree. **No arm reads the live tree's answer**, because the live tree's answer is not a
fact about the census — pass 154's law: *a fixture that manufactures the state under test can only certify the
half of the mechanism that reads it*, and its converse, *a census graded on a tree that happens to be clean is
graded on nothing.*

| arm | what it observes | direction |
|---|---|---|
| **`G-CIT-a`** | a declared prospective citation is **ADMITTED**: exit 0, `declared >= 1`, `violations = 0` | the property `G0.9` cannot express — **(i)** |
| **`G-CIT-b`** | the same citation **without** the declaration is **REFUSED**: exit 1, `UNROUTED`, naming the id, the path **and the line** | the counterweight — a census that admits everything fails here |
| **`G-CIT-c`** | declaration **+ a ledger row of that number** ⇒ exit 1, `COLLIDES` | **(ii)**, the whole of it |
| **`G-CIT-d`** | a **bare marker** is not a declaration; nor is a subject under 24 bytes, nor one under 4 words. Each ⇒ `MALFORMED`, `declared = 0`. **And the boundary the other way**: a subject at exactly 24 bytes / 4 words is ADMITTED | without this the escape hatch is one word |
| **`G-CIT-e`** | the declaration is **PER SITE**: a second, bare citation of the same id later in the same file is `UNROUTED` at **its own line**, while the covered site is not reported | silent inheritance — the shape of every scope defect this project has paid for |
| **`G-CIT-f`** | the census **CANNOT ANSWER** rather than passing: a 3-row ledger, an absent ledger, and a tree with no citing files each ⇒ exit **2**, `CANNOT ANSWER`, and **no** summary line | an empty input set reports success forever |
| **`G-CIT-g`** | **THE GRAMMAR AXIS, BOTH DIRECTIONS.** Nine ADMIT forms (`//`, `#`, `<!-- -->`, bare prose, backticked id, em/en/ASCII separators, loose indentation and spacing, declaration and citation on one line) and five REFUSE near-misses (lowercase marker, no colon, declaration one line **after** the citation, declaration **two** lines before, declaration naming a **different** id) | `24GATE-P5`: *no mutant varies the grammar the census matches, because every mutant is written by someone reading the extractor.* So the **gate** varies it, before any extractor exists to read |
| **`G-CIT-h`** | **THE SEAM**: `just tripwire` with `SC_CITATIONS_ROOT` pointed at a violating tree exits non-zero, names the census, and **does not reach its own verdict line** | a census nobody delivers |
| **`G-CIT-i`** | **THE EXEMPTION PATH** (added at acceptance, r134 — see §6). Three halves: an id the exam's control declares is exempt **and the census NAMES it**; an id the control merely **mentions** is not exempt; past the control's **own ceiling** the census exits 2 rather than guessing leniently | an exemption nobody sees, over a set every other arm leaves EMPTY |

| **`G-CIT-j`** | **THE LEDGER FILE SET IS CLOSED — added at acceptance, `24LEDGER-P3`.** An id whose row lives only in `OPEN-FINDINGS-ARCHIVE.md` (not `OPEN-FINDINGS.md`) still **resolves** — exit 0, no violation naming it; a `\|`-prefixed row-shaped line in a file OUTSIDE the declared ledger set does **not** resolve anything — the explicit citation elsewhere is still `UNROUTED`; the archived ledger's own row **bodies** are excluded from the citation scan, the same as the live ledger's — a mention inside one is not itself a violation | the census resolves against one hard-coded filename — every archived id's every historical citation site is unrouted forever, `4b2308487`'s regression reproduced |
| **`G-CIT-k`** | **THE COMMIT-TIME VERDICT TRACKS WHAT WILL BE COMMITTED, NOT WHATEVER SITS ON DISK — added post-acceptance, `24CONF-P2`.** A tracked file (`OPEN-FINDINGS.md`) edited on disk to add a row, never `git add`ed and never committed, must not make a citation of that row's id RESOLVE for the commit-time check — the census must still report `UNROUTED`, matching a clean checkout of HEAD, not the dirty working tree | the census reads whatever `--root` points at with `find`, with no notion of HEAD or the index — `violations=0` was true of the tree at the instant it ran and false of the commit it had just certified, measured on the real repo (`24CONF-P2`) |
| **`G-CIT-l`** | **`G-CIT-k`'S OWN PROPERTY, APPLIED TO THE CITING SIDE — added post-acceptance, `24CONF-P11`.** Three subtests: a committed+clean citation keeps failing exactly as before (control — a git-aware walk must not stop seeing what git calls committed); a citation in a file that is written to disk but never `git add`ed does **not** violate (direction A, false positive — that file is not part of any commit about to land); a citation `git add`ed and then removed from the WORKING-TREE copy only (no re-add) still violates, because the INDEX still carries it (direction B, false negative — the one this census exists to prevent) | the citing-file walk (`find "${root}" ...`) is disk-only with zero git-awareness, three lines after `G-CIT-k`'s own index-aware ledger read — `24CONF-P2`'s property was stated for the whole census, not just the ledger half |

**`G-CIT-g` is the arm this unit exists for as much as `G-CIT-a` is.** `24GATE-P5` measured a census whose
control table varied distance and polarity and never direction or connective — pass 156's empty-cell law
landing on the apparatus that recorded it. The 2×2 here is {form variant} × {admit, refuse}, and all four
cells are populated at authoring, by a party who has not seen and cannot see the matcher.

---

## 5. Owed at acceptance — the certifying mutants

Written against the census once it exists, not before. Each must be a defect someone could ship:

1. **the declaration is read at FILE granularity** (drop the same-line/next-line window) ⇒ `G-CIT-e` RED.
2. **the coexistence check is dropped** — a declared id with a row is simply treated as resolving ⇒ `G-CIT-c`
   RED. *This is the accidental remedy the finding names, reproduced.*
3. **the subject floor is dropped** — a bare marker declares ⇒ `G-CIT-d` RED.
4. **the marker match is loosened or tightened by one grammar axis** (case-insensitive; or the separator set
   narrowed to the em dash alone) ⇒ `G-CIT-g` RED in one direction or the other. **Both directions are owed**,
   because a matcher wrong in only one of them passes a corpus that only ever exercises the other.
5. **an anti-vacuity floor is removed** ⇒ `G-CIT-f` RED.
6. **the tripwire's census step is moved after the other sections, or its exit code is swallowed** ⇒ `G-CIT-h`
   RED.

7. **the exemption path** (added with `G-CIT-i` at r134): *any id-shaped token in the control file is
   exempt* ⇒ `G-CIT-i` RED; *the exemption is applied and never named* ⇒ `G-CIT-i` RED; *the control's own
   ceiling is not enforced* ⇒ `G-CIT-i` RED. **Three, because the arm has three halves and a mutant that
   reds two of them certifies neither.**

8. **the ledger file set** (added with `G-CIT-j` at acceptance, `24LEDGER-P3` — owed once the builder's fix
   for this finding exists, not before): *the set collapses back to one hard-coded name* (`OPEN-FINDINGS.md`
   alone) ⇒ `G-CIT-j`'s first subtest RED — the shipped defect this arm was filed over, reproduced; *row
   resolution widens to "any `\|`-prefixed line found anywhere in the tree"* (the cheap degenerate fix) ⇒
   `G-CIT-j`'s second subtest RED; *the citation scanner's exclusion window is not extended to the archived
   ledger file*, so its own row bodies self-cite ⇒ `G-CIT-j`'s third subtest RED. **Three, one per subtest,
   for the same reason mutant 7 is three.**

9. **`G-CIT-k`'s mutant is owed once its fix exists, not before** (`24CONF-P2`): whatever restores the
   commit-time verdict to HEAD/index content, a mutant reverting it to plain disk reads must red `G-CIT-k`
   alone (the arm's own control, `resolved`, must not flip — a mutant that breaks both is not proof this
   arm's own coverage is real, same reasoning as mutants 5 and 8's paired floors).

10. **`G-CIT-l`'s mutant is owed once its fix exists, not before** (`24CONF-P11`): whatever routes the
    citing-file walk through `git ls-files`/the index, a mutant reverting it to the plain disk `find` must
    red **both** the `direction_a` and `direction_b` subtests of `G-CIT-l` — a mutant that reds only one
    direction certifies half the property, the exact shape mutants 5, 8 and 9 already guard against — and
    must leave `G-CIT-l`'s own `control_committed_clean_keeps_working` subtest unaffected (a walk that is
    ALWAYS disk-only already passes the control, so the control cannot be this mutant's tell; only the
    other unit's ordinary arms distinguish "no git-awareness at all" from "git-awareness with the bug
    reintroduced").

**Not owed, and the reason recorded now so the next round does not spend a pass discovering it:** no mutant of
this unit can certify an arm by editing `gates/citation-routing/`. `scripts/mutants.sh:apply_one` refuses a
mutation of the unit under certification (rc 3, measured at `REVIEW-r132` §2). Every mutant above patches
`scripts/citations.sh` or the `justfile`.

**WHAT WAS RECORDED, r134** (**12** mutants — the r134 gates commit message says eleven and miscounts the third
`gcit-i-*`; `--apply-all` transcript verbatim in `REVIEW-r134` §2):
mutant 1 → `gcit-e-the-declaration-licenses-the-whole-file`; 2 → `gcit-c-a-declared-id-with-a-row-simply-resolves`;
3 → `gcit-d-any-marker-with-an-id-declares`; 4 → `gcit-g-the-marker-is-matched-case-insensitively` (loosen)
**and** `gcit-g-only-the-em-dash-separates` (tighten); 5 → `gcit-f-the-cited-id-floor-is-dropped` **and**
`gcit-f-the-ledger-row-floor-is-dropped` (two floors, two guards, neither visible in the other's fixture);
6 → `gcit-h-the-tripwire-swallows-the-census-exit` **and** `gcit-h-the-census-runs-after-the-verdict` — the
contract offers these as alternatives (*"moved after the other sections, **or** its exit code is swallowed"*)
and they are not: the first reds `G-CIT-h`'s exit clause, the second its *printed GREEN and then failed*
clause, and neither reaches the other's; 7 → the three `gcit-i-*` above.

---

## 6. Change log — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-09-20 (reviewer, delegated) | **`G-CIT-l` ACCEPTED — §5 mutant 10 (`gcit-l-citing-walk-reverts-to-disk`) written and RED.** The fix (`91af1fa79`, builder) landed the `git ls-files`/index-snapshot walk. The mutant deletes the single line that hands the walk its snapshot root (`walk_root="${citations_snapdir}"`), leaving the snapshot-building loop itself fully intact and unconsumed — same "nothing looks deleted" shape as `G-CIT-k`'s own mutant, and the same reason it is not vacuous: the loop that reads every candidate's content out of the git index keeps running and is simply never read. `sh scripts/mutants.sh --apply-all gates/citation-routing` run foreground to completion: `MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)`, 15/15 — `gcit-l`'s mutant reds both `direction_a` and `direction_b` subtests and leaves `control_committed_clean_keeps_working` unaffected, exactly as CONTRACT §5 item 10 requires; the ten other arms in the unit (`a` through `k`) are unaffected, since none of their fixtures construct a git worktree. Re-verified after: `citations.sh --check` violations=0, `lineage.sh --check` violations=0, `TestG09` ok, `go build ./...` clean. |
| 2026-09-20 (reviewer, delegated) | **`G-CIT-l` ADDED, gate-first — `24CONF-P11` (MED direction A / HIGH direction B, prover pass 181).** `G-CIT-k` made the ledger read of the citation census git-aware; this arm extends the same property to the CITING side, which prover pass 181 measured is still a plain `find` over disk with zero git-awareness, three lines later in the same script. **Weaker evidence than the eight arms authored against no implementation, same disclosure `G-CIT-i`/`G-CIT-j`/`G-CIT-k` carry** — `scripts/citations.sh` exists and was read (to confirm the citing walk at `scripts/citations.sh:118` has no git call anywhere in it, `grep -n "git " scripts/citations.sh` returning exactly three hits, all inside the ledger block `G-CIT-k` already fixed) — no fix was read because none exists for this side. Three subtests, `TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk`, fixtured exactly as `24CONF-P11`'s own row names them: `control_committed_clean_keeps_working` (PASSES at HEAD — a git-aware fix must not regress the ordinary path), `direction_a_untracked_scratch_file_is_not_a_violation` (RED at HEAD — reproduces the live measurement: a never-`git add`ed scratch file under `build/prover-tmp/` flips `violations=0` to `violations=1` for an id no commit-in-progress would ever carry), `direction_b_staged_citation_survives_a_disk_revert` (RED at HEAD — a file `git add`ed with an undeclared citation, then reverted on disk only with no re-add, is invisible to the disk walk even though the INDEX — what `git commit` would actually produce — still carries it; the HIGH-severity false negative the census exists to prevent). Each subtest independently verifies its own fixture's ground truth from `git show`/`git status` before asserting on the census, not assumed. Run: `go test -tags gate -count=1 ./gates/citation-routing/...` → a through k PASS unchanged, `G-CIT-l`'s three subtests: control PASS, direction A and direction B FAIL for exactly the stated reason. Re-verified after: `citations.sh --check` violations=0, `lineage.sh --check` violations=0, `TestG09` ok, `go build ./...` clean. Does not mandate a mechanism: the fix could drive the walk from `git ls-files` (tracked + staged paths) with staged content read via `git show :<path>` into scratch copies, falling back to the current disk walk when `${root}` is not a git work tree — the same fallback shape `G-CIT-k`'s own fix already uses. `AUDIT-FINDINGS-2026-09-20-PROVER181.md`, `OPEN-FINDINGS` `24CONF-P11`. |
| 2026-09-20 (reviewer, delegated) | **`G-CIT-k` ACCEPTED — §5 mutant 9 (`gcit-k-commit-time-reverts-to-disk`) written and RED.** The fix (`08c166eb2`, builder) landed the git-index read; the mutant reverts the census's `-v ledger=`/`-v ledgerarchive=` arguments from the index-backed scratch copies back to plain `${root}/...` disk paths, leaving the index-read block itself in place but unconsumed — the arm's own control (`resolved`, the id with a committed row) does not flip, verified in the mutant's own header note. `sh scripts/mutants.sh --apply-all gates/citation-routing` run foreground to completion, twice (see next row) — final run: `MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)`, 14/14. Re-verified after: `citations.sh --check` violations=0, `lineage.sh --check` violations=0, `TestG09` ok. |
| 2026-09-20 (reviewer, delegated) | **`gcit-j-1-hardcoded-single-ledger-file` REPAIRED — rot, not a new finding.** First `--apply-all` this round reported it `FAILED TO APPLY`: its `-v` argument anchor was authored against `${root}/OPEN-FINDINGS-ARCHIVE.md` verbatim, and `08c166eb2` (same commit that fixed `G-CIT-k`) renamed that shell-side path to `${ledgerarchive_src}`, incidentally moving an anchor a sibling mutant depended on in the same file. Re-derived (not re-pointed): anchor updated to match `-v ledgerarchive="${ledgerarchive_src}"`, and its post-conditions tightened to check the specific `-v` argument line and BEGIN-block call rather than a blanket substring match on `ledgerarchive` — that substring also matches the legitimately-surviving `ledgerarchive_src` local, which stays dead-but-present after this mutation, same as `gcit-k`'s own mutant leaves `ledger_src` dead-but-present. Same class as `REVIEW-r138`'s six rotted `G-FPP` mutants: an accepted unit's own later fix moved a sibling's anchor. Re-run after repair: `gcit-j-1` RED again, for the stated reason. |
| 2026-09-20 | **`G-CIT-k` ADDED POST-ACCEPTANCE**, with §5 mutant 9. **Weaker evidence than the eight arms authored against no implementation, same disclosure `G-CIT-i`/`G-CIT-j` carry** — `scripts/citations.sh` exists today and this arm was written after reading it (to find that `--check` with no `--root` override defaults to the live repo root and walks it with `find`), though no fix was read because none exists. `24CONF-P2` (conformance audit 2026-09-19) measured, on the real repo: `git show HEAD:OPEN-FINDINGS.md` held zero rows for two ids that committed files already cited, because the rows existed only as uncommitted disk edits — `violations=0` was true of the tree at that instant and false of the commit the census had just certified. This arm reproduces the exact scenario in a constructed git fixture: a row added to a tracked, HEAD-committed ledger file, on disk only, never staged, never committed. RED at HEAD (`sh scripts/citations.sh --check` reports `resolving=27 violations=0`, wrongly resolving the not-yet-committed id) — the plainest possible reason, since the script has no git-awareness of any kind yet, not a chosen mechanism's bug. Does not mandate a mechanism (fixed inside the census, reading `git show HEAD:<path>`/`git show :<path>` for tracked files; or in whatever invokes it at commit time, snapshotting the about-to-land tree into a scratch root via `SC_CITATIONS_ROOT`, the seam `G-CIT-h` already gates) — drives the real census the same way the commit-time path invokes it today and checks the outcome. Scope stated so a later round does not over-read it: only the simplest, measured form (a HEAD-committed file edited on disk, never staged) is fixtured; a row staged but not yet committed is a related, distinct state this arm does not exercise. `AUDIT-CONFORM-2026-09-19.md` §3, `OPEN-FINDINGS` `24CONF-P2` (REVIEWER half; the OPERATOR half — who commits prover/auditor output — is untouched by this arm). |
| 2026-08-15 | **`G-CIT-j` ADDED AT ACCEPTANCE**, with §5 mutant 8. **This is a frozen-gate edit and, like `G-CIT-i` before it, weaker evidence than the eight arms authored against no implementation** — `scripts/citations.sh` exists today and this arm was written after reading it (to locate the hard-coded `ledger="${root}/OPEN-FINDINGS.md"` at line 92), though the FIX itself was not read because it does not exist yet. `4b2308487` split 155 settled rows out of `OPEN-FINDINGS.md` into `OPEN-FINDINGS-ARCHIVE.md`, and **both** independent readers of "does this id have a row" — this census and `gates/D0`'s `G0.9` — hard-coded one filename. **`G0.9`'s half is fixed directly** (it is exam-internal, `gates/D0/CONTRACT.md`'s own change log this date), because there is no separate builder-owned product for it to gate. **This census's half is builder-owned** (§3: "the party that writes the citations must be able to reach the mechanism that judges them"), so it is gated, not fixed. Three subtests, not one arm: the positive case (an archived-only row resolves — RED at HEAD, the shipped defect), the counterweight (a row-shaped line outside the declared set does not resolve — already GREEN, and left in so a degenerate fix cannot buy the positive case by breaking this one), and the archived ledger's own row-body exclusion (also RED at HEAD — unmeasured until this arm, and load-bearing: `24LEDGER-P3`'s own filed row cites five other ids in its body). Does not mandate a mechanism: both candidates `24LEDGER-P3` names (two hard-coded names, or a shared manifest) satisfy the arm as written, because it drives the real census over a constructed tree and checks the outcome. `AUDIT-FINDINGS-2026-08-15-PROVER168.md` §1, `OPEN-FINDINGS` `24LEDGER-P3`. |
| 2026-08-15 (r134) | **§3 CORRECTED IN TWO PLACES, NEITHER OF WHICH CHANGES A SINGLE ARM.** (a) `missing id` struck from the `MALFORMED` cases, with the argument in the block quote there — the frozen text contradicted §2's own worked example, and the builder measured it rather than taking it silently. (b) The four summary counts DEFINED — r133 shipped them undefined while freezing two of them in arms, so the gate decided a definition by accident and a later reader could reasonably have picked site counts for all four. Both are the reviewer's errors, recorded in `REVIEW-r134` §6. |
| 2026-08-15 (r134) | **`G-CIT-i` ADDED AT ACCEPTANCE**, with §5 mutant 7. **This is a frozen-gate edit and it is weaker evidence than the eight arms above it**, which were authored against no implementation; this one was written after reading `scripts/citations.sh`, and `docs/03` §4 permits that only where the acceptance itself exposed a hole. It did. The census ships a **sixth verdict path the contract has no slot for**: an exemption read out of `gates/D0/g09_finding_routing_test.go`. The builder declared it (`REPORT-24TRIP-P20` Deviation 1 / HOLE 1) rather than leaving it to be found, and its shape is right — *defer to the exam's list, keep none of your own*, so growing the exemption stays a `gates/` edit. **The hole is that nothing observed it: all eight frozen arms drive a tree with no `gates/D0/` in it, so the exemption set is EMPTY in every one of them and a parse of arbitrary width would leave them all green.** Measured: the widened-parse mutant reds `G-CIT-i` alone. The arm freezes the property, NOT the implementation's shape — read-and-announce, mention-is-not-declaration, refuse-past-the-ceiling. |
| 2026-08-15 (r133) | unit authored, gate-first, RED at HEAD | `24TRIP-P20`, five rounds `OPEN`. `REVIEW-r132` §5 designed the form and stopped at a stated blocker — *"the gate is not RED at authoring"* — having framed the property as an extension to `G0.9`, which lives under `gates/` and therefore has no builder lane. Re-framed here: **the census is a builder-owned artefact and the gate is red because it does not exist**, which is the ordinary gate-first shape and needs no method exception. `REVIEW-r132` §5's two resolutions (a: accept a green-at-authoring gate; b: re-scope to the pre-commit sibling) are both declined — (a) is unnecessary under this framing and (b) collides with `24EXAM-P9`. |

## 7. Findings receptacle

**r134 — `gates/D0` `G0.7` IS RED AT HEAD, AND `G0.3c` IS RED CARRYING IT. Builder lane, one word.**
Bisected: `d70e73d3` (r133) 0 → `19bf8fa3` (the landing) 1. The tripwire's census abort prints
`echo "  CANNOT ANSWER (exit 2) — the census could not observe; a summary it cannot make is not green."`
inside the recipe's **executed block**, and `G0.7` forbids a hand-printed line there that claims `green` —
*a green claim not made by the observer is a forged observation, glyph or no glyph.* The line is a help
text and its sentence is a NEGATION, so this is a false positive of `G0.7`; it is red all the same, and
`G0.7` is frozen. **The second effect is the one that matters:** all **eight** `g07-*` mutants now report
`INCONCLUSIVE` (their gate was already failing, so they certify nothing), which makes `G0.7` an
**uncertified gate** and reds `G0.3c`, the meta-gate whose job is *every recorded mutant makes its gate
RED*. **That is `24TRIP-P20`'s own shape — one line, three effects, including the disarming of the
machinery that would certify it — reproduced by `24TRIP-P20`'s own fix.** `just tripwire` is GREEN over
it (`G0.7` is not in the tripwire's own observed subset), which is why nothing stopped the landing.
**Remedy is the builder's and is a rewording, not a design change** (the justfile is the builder's file and
the reviewer may not edit it): drop the token `green` from that line — e.g. *"a summary it cannot make is
not a pass"*. Then re-run `--apply-all gates/D0` so the eight `g07` mutants certify again.
