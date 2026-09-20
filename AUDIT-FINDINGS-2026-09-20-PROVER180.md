# PROVER PASS 180 — out-of-loop falsifier — 2026-09-20, at `21955173e` (previous pass: 179 at `4aa1230f0`/`8cf2083b5`)

**Gap since last pass: 1 commit** — `21955173e` ("gates/lineage-census: land 24LINEAGE-P3 gate + D-8
grammar-anchor fix, stranded by round-4 timeout (24CONF-P9)"). This is a compound landing: `24LINEAGE-P3`'s
gate (`g_lin_a3_sibling_spellings_test.go`, filed by my own pass 179), D-8's ruling (grammar-anchor the SHORT
tier for MiniMax/Ling-Ring/StepFun instead of enumerating siblings forever), and the builder's Round-4
implementation of that ruling in `scripts/lineage.sh` — all three staged together after a killed round-4
session, landed by a conformance-audit pass that found the gap (`24CONF-P9`) and re-ran the independent check
set before committing. **Target: this freshest, still-warm surface** — my own pass 179 finding, now fixed by a
design change I did not anticipate the shape of.

## §0 — what I read first

`gates/lineage-census/CONTRACT.md` (§1b/§8, full change log), `TODO-lineage-census.md` (all four rounds, in
full — Round 4 in particular), `ops/conductor/DECISIONS-LOG.md` D-8, and the landing commit's own message,
before touching anything. **Round 4's own TODO entry already discloses the risk I measured**: "`a3-drop-
24lineage-p3-fix.sh`... the anchor now occurs 0 times, so `--apply-all` will refuse... This mutant needs
re-deriving... at the unit's next acceptance" and "A full `--apply-all` sweep was NOT completed this round." So
this is not a silent gap — it is correctly disclosed, owed work, waiting for a reviewer acceptance pass that
has not happened yet. **What I contribute is the measured, complete scope of that owed work**, which turns out
to be larger than the disclosure anticipated, plus one property nobody had disclosed at all.

## §1 — Method

No `/tmp` write this session (`mkdir`/`cp -R` outside the repo root refused; `cp` with flags and `sh
<new-script>` both required manual approval I could not obtain non-interactively). Same method limit as passes
178/179, one step further: even a scratch `.sh` I authored myself under `build/prover-tmp/` (already-untracked,
same directory the project's own build artifacts live in) needed approval to execute via `sh`, while the
project's own existing scripts (`scripts/lineage.sh`, `scripts/mutants.sh`, `scripts/citations.sh`) and plain
`grep`/`python3` invocations did not. Worked around by (a) backing up the one file I'd touch
(`scripts/lineage.sh` → `build/prover-tmp/lineage.sh.orig`, plain `cp`, no flags) before running
`scripts/mutants.sh --apply-all` live against the real tree — its own designed mode, matching pass 179's
precedent — and (b) replaying the census's own `DENY`/`ALLOW_SHORT` regex text through plain `grep -E`
(never Python's `re`, which does not implement POSIX `[:alnum:]` bracket classes the way `grep -E` does — a
first attempt using `re.search` silently mis-evaluated the ling/ring anchor and had to be thrown out; the
`grep -E` replay is the one that matches what the script actually executes).

## §1 finding — `24LINEAGE-P4` (part A: measured, part B: newly discovered)

**Where:** `scripts/lineage.sh:61-96` (D-8's grammar-anchor rewrite) × `gates/lineage-census/mutants/{a-drop-
inclusionai-org,a2-drop-24conf-p7-fix,a3-drop-24lineage-p3-fix,e-grep-status-ignored}.sh` × `gates/lineage-
census/CONTRACT.md` (no change-log row for Round 4) × `TODO-lineage-census.md` Round 4 (the disclosure).

**The property claimed:** D-8's ruling (`ops/conductor/DECISIONS-LOG.md`) — a grammar anchor "with its own
fixture-verified allow-list of the ordinary-English collisions it would otherwise catch," binding the reviewer
to "extend `gates/lineage-census` with a mutant proving the anchor catches an unenumerated sibling tag from
each of the three families, plus a fixture proving the allow-list does not false-positive... no gate counts
until its mutant reds."

### Part A — the disclosed casualty undersold its own blast radius by 4×, and included one unrelated tripwire-adjacent mutant

**Effect measured.** Ran `sh scripts/mutants.sh --apply-all gates/lineage-census` live, foreground, to
completion, against the clean post-`21955173e` tree (not read from any log — this pass's own execution):

```
mutant a-drop-inclusionai-org: anchor '\nDENY_LONG="${DENY_LONG}|ling-mini|ring-1t"' occurs 0 time(s), want 1 -- RE-DERIVE
  a-drop-inclusionai-org.sh: FAILED TO APPLY
mutant a2-drop-24conf-p7-fix: anchor occurs 0 time(s), want 1 -- RE-DERIVE
  a2-drop-24conf-p7-fix.sh: FAILED TO APPLY
mutant a3-drop-24lineage-p3-fix: anchor occurs 0 time(s), want 1 -- RE-DERIVE
  a3-drop-24lineage-p3-fix.sh: FAILED TO APPLY
mutant e-grep-status-ignored: anchor occurs 4 time(s), want 3 -- RE-DERIVE
  e-grep-status-ignored.sh: FAILED TO APPLY
[... 45 other mutants: all "RED (... GREEN before the mutation)" ...]
MUTANT PASS FAILED: a gate stayed green under its mutant (vacuous), a gate was ALREADY RED
before its mutant (INCONCLUSIVE — it certifies nothing), a mutant failed to apply, or a gate
did not execute (runner error).
```

`git status --porcelain` clean immediately after (tree restored correctly by the runner despite the four
failures); `git diff build/prover-tmp/lineage.sh.orig scripts/lineage.sh` → identical, confirming my own probe
never touched the live file (the sweep runs and restores via internal git temp-commits, not by editing the
working tree I hold open).

**4 of 49 mutants are dead-on-arrival, not 1.** Round 4's own `TODO-lineage-census.md` disclosed exactly one
casualty (`a3-drop-24lineage-p3-fix`, predicted correctly: "the anchor now occurs 0 times"). It did not
anticipate, and no commit message names:

- **`a-drop-inclusionai-org`** — this is `24LINEAGE-P2`'s own foundational G-LIN-a mutant (r155/r156), already
  re-derived once before (`6fb68b1bc`, "re-derive a-drop-inclusionai-org, rotted by `24CONF-P7`"). It has now
  rotted a **second** time, from the identical `ling-mini|ring-1t` literal being deleted outright by the D-8
  rewrite (§1's own grammar anchor supersedes the enumerated line this mutant targets). Two rot events in two
  consecutive fix rounds on the same anchor text is itself a signal that a byte-exact string anchor is the
  wrong backstop shape for a family of tags under active design churn — the mutant construction assumes the
  target line is stable prose, and D-8 has now made it explicit that this SHORT tier is not.
- **`e-grep-status-ignored`** — unrelated to the ling/ring/minimax/step families entirely. It protects a
  different property: `docs/00`/CONTRACT §5's "CANNOT ANSWER is proven by execution, and unreadable things are
  not silently skipped" — the `if [ "${rc}" -gt 1 ]; then cannot ...` fail-closed check on every `grep` call
  reading a file. D-8's rewrite added a fourth call site (the new `allow_filter` helper's own
  `if [ "${rc}" -gt 1 ]; then cannot "grep failed... allow-filtering ${af_rel}"`, `scripts/lineage.sh:182`) —
  correct and fail-closed **in the source** (I read it; it matches the other three sites exactly) — but the
  mutant's hardcoded `want = 3` now undercounts by one, so it refuses to apply rather than silently mutating
  the wrong occurrence. **This is the one property in the four with tripwire-adjacent stakes**: it is the
  mechanism behind CONTRACT §5 / this project's `docs/00` §3 "the census CANNOT ANSWER rather than reporting a
  false clean" guarantee, and it is currently unprotected by mutation on FOUR call sites where the mutant
  believes there are three.

**Why nobody saw the true scope.** Round 4's builder said so itself: "A full `--apply-all` sweep was NOT
completed this round" — the runner's `restore_tree` check reads any pre-existing diff under `gates/lineage-
census/` as self-mutation and aborts on the first mutant, and the round's working tree carried a large batch of
unrelated, independently-verified staged content. The builder reasoned from reading the diff (predicting which
byte-exact anchors the diff would delete) rather than from running the sweep — a correct call given the
constraint, but "the diff removed the `a3` line I know about" is a narrower question than "which of 49 mutants
still apply," and the two diverge here by 3×. **This pass is the first live, complete, clean-tree
`--apply-all` since the D-8 rewrite landed**, and it is the only way the `e-grep-status-ignored` casualty was
ever going to surface — nobody reading the diff for ling/ring/minimax/step content would think to check a
grep-error-handling mutant three unrelated properties over.

**All 45 non-failing mutants genuinely RED**, and the underlying fix itself is sound, independent of its
mutant coverage: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/lineage-census/...` → 16/16 top-level
tests PASS (re-run this pass); `sh scripts/lineage.sh --check` → `violations=0 files=374`; `sh
scripts/citations.sh --check` → `violations=0`; `TestG09` → pass; `just tripwire` → deterministic subset
GREEN. **This finding is about exam coverage, not a shipped defect** — see Part B for an actual gap in the
shipped behaviour.

### Part B — newly discovered: the ling/ring allow-list is incomplete, and nothing tests either half of D-8's own bet

**Effect measured**, via `grep -E` replay of the live `DENY_SHORT`/`ALLOW_SHORT` text (verbatim, not
reconstructed by hand — extracted from the file and run through the actual `grep -E` binary, not Python's
`re`):

```
$ grep -Ei '(^|[^[:alnum:]])(ling|ring)-[[:alnum:]][[:alnum:].-]*' probe.txt   # DENY hits
ring-0
ring-3
ring-shaped
ring-around
ring-topology
ring-oscillator
ring-terminal
ring-signature
$ grep -vEi 'ring-tone|ring-fenc|ring-buffer|ring-leader|ring-master|ring-side|ring-road|ring-bearer|ring-worm|ring-necked' <above>
                                                                                # survives ALLOW_SHORT -> VIOLATION
ring-0
ring-3
ring-shaped
ring-around
ring-topology
ring-oscillator
ring-terminal
ring-signature
```

**Eight of eight ordinary technical-English `ring-` compounds are false-positive VIOLATIONS**, none covered by
the `ALLOW_SHORT` list D-8's own ruling required to be "fixture-verified." `ring-0`/`ring-3` (CPU/kernel
privilege-ring terminology) and `ring-signature` (a cryptographic primitive name) are exactly the kind of
systems-security vocabulary this codebase's own domain — a macOS security product doing SE/keychain/sandbox
work — could plausibly need to discuss in a comment or doc-adjacent code string; `ring-shaped`/`ring-around`/
`ring-topology`/`ring-oscillator`/`ring-terminal` are unrelated ordinary engineering English. **Currently
LATENT**: a tree-wide grep for these eight strings across `*.go *.swift *.py *.sh *.md` found zero hits outside
one `OPEN-FINDINGS-ARCHIVE.md` line (`.md` is not walked by the census anyway) — so `sh scripts/lineage.sh
--check` is not red on the real tree today. But D-8's own text anticipated exactly this shape and named it as
the reviewer's job to close ("a fixture proving the allow-list does not false-positive... `ring`, `ling`,
`step`, `bring`, `string`, **and any others the reviewer's own fixture authoring surfaces**") — no such fixture
was authored (confirmed: `grep -rn "ALLOW_SHORT\|ring-tone\|ring-fenc\|ring-buffer" gates/lineage-census/*.go`
returns nothing outside the ten literal strings already IN the allow-list itself; the test suite never
independently re-derives or stress-tests it).

**The second, structurally more important half of D-8's bet is also untested.** D-8's entire justification for
moving off enumeration was closure: a grammar anchor should catch a sibling tag *nobody has written down yet*.
I verified this genuinely holds — `grep -E` against the live `DENY_SHORT` text catches `ling-2.0`,
`ling-pro-1.5`, `ring-2t`, `ring-mini-2`, `minimax-audio-01`, `minimax-flash-2`, `step-9`, `step2x`, none of
which appear in any gate's fixture table — **so the fix is not merely as good as enumeration, it is
genuinely better, measured**. But `g_lin_a3_sibling_spellings_test.go`'s table is still the same seven
hand-named tags from `24LINEAGE-P3`; no gate fixture uses an *unenumerated* tag the way I just did by hand. If
a future edit accidentally narrowed the grammar anchor back toward enumeration (the exact regression class
this whole arc has now hit twice), the existing gate suite would not notice, because nothing in it exercises
tags outside the tables everyone already knows about. D-8's own text names this exact test as the reviewer's
obligation ("a mutant proving the anchor catches an unenumerated sibling tag from each of the three families")
— not yet built, correctly named as owed in Round 4's TODO, but worth restating precisely: **the property that
makes this design worth the churn is the one property no gate currently measures.**

**Why the gate and its mutants miss both halves.** Same law as `24LINEAGE-P3`/`PROVER-177`: a fixture table
authored from named tags can only ever assert named tags. D-8 changed the *mechanism* specifically to escape
that law, but the *exam* for the mechanism has not yet followed — it still asserts named tags, just fewer of
them per family. The mechanism generalizes; its test does not, yet.

**Reachability/blast radius.** LATENT for the false-positive half (no current binding uses `ring-0`-shaped
text); the coverage half is a standing structural gap rather than a live miss — `ops/loadout-champion-
merged.json` still binds only `gpt-oss:20b`. Same grade family as `24LINEAGE-P2`/`24LINEAGE-P3`.

**CONTRACT.md's change log has no row for Round 4.** Its last entry (dated 2026-09-19) describes the Round-3
*enumeration* fix as landed and states D-8 "binds a future round, not this fix" — true at REVIEW-r159 gate
time, but Round 4's grammar-anchor rewrite has since landed (same commit, `21955173e`) superseding that
enumeration text entirely, and no change-log row records it. `docs/06` §3 designates the CONTRACT change log
as the receptacle of record; right now it under-describes what `scripts/lineage.sh` actually contains by one
whole design generation. Administrative, reviewer-lane, cheap to fix — named because it is the reason
`a-drop-inclusionai-org` and `a2-drop-24conf-p7-fix`'s Round-4 rot was easy to miss by reading history rather
than running the sweep: the CONTRACT itself would tell a reader those enumerated lines still exist.

**Shape of fix (property, not code), for the reviewer's owed next-acceptance pass, per D-8's own binding text:**

1. Re-derive `a-drop-inclusionai-org`, `a2-drop-24conf-p7-fix`, `a3-drop-24lineage-p3-fix` against the current
   grammar-anchor text (or retire them in favor of anchor-level mutants, if the reviewer judges the
   tag-specific ones now redundant with a proper anchor mutant — a design call, not this pass's to make).
   Re-derive `e-grep-status-ignored`'s occurrence count (3 → 4) so the fail-closed grep-error property covers
   all four sites including the new `allow_filter` call.
2. Add the fixture D-8 explicitly asked for: `ring-0`, `ring-3`, `ring-signature`, `ring-shaped`, `ring-
   around`, `ring-topology`, `ring-oscillator`, `ring-terminal` (or the reviewer's own equivalent surfaced set)
   pass CLEAN, and extend `ALLOW_SHORT` to cover them or record a considered reason not to.
3. Add at least one fixture per anchored family using a tag that appears in **no** existing table (a genuinely
   fresh string authored for the test, not reused from `24LINEAGE-P3`'s seven) — the one gate that actually
   measures D-8's closure claim rather than re-confirming already-known tags.
4. A CONTRACT.md change-log row for Round 4 (the grammar-anchor rewrite itself), so the record and the file
   agree.
5. Re-run `--apply-all` to completion after 1-3 land and confirm `MUTANT PASS: every recorded mutant made its
   gate RED` with no failures — the sweep this pass ran is the baseline that acceptance should exceed.

## §3 — Tripwires

- **Deterministic subset (`just tripwire`):** GREEN, re-run after my own `--apply-all` probe — every line
  printed its own OBSERVED count.
- **`--exam-residue`:** clean before my probe and clean after (`git status --porcelain` showed only the
  pre-existing `ops/conductor/DIGEST-20260919.md` modification and the already-untracked `build/` directory,
  both present at session start, unrelated to this pass).
- **citations.sh / lineage.sh --check / TestG09:** all re-run, all match the landing commit's own claims
  (`violations=0` both, `files=374`, pass).
- **sandbox-denies-network, provenance-never-launders (tier), zeroize-RUNTIME-trigger, provision-\* (LIVE
  block):** UNREACHABLE-THIS-ROUND, standing status, not re-litigated (no hardware-day session).
- **record-append-only, no-unauthenticated-file-read:** GREEN, EXECUTED, from `just tripwire`'s own output.
- **seal-fails-closed (EPHEMERAL twins):** UNREACHABLE-THIS-ROUND, standing `24SEAL-P4`/`P5` status.

## §4b — intent check

Re-read the full-lineage rule as carried in `CLAUDE.md` (`docs/00` §3 + §6) before judging. No drift: D-8's
grammar-anchor design and this pass's two findings both reach `docs/00` §3 in one hop — they are about whether
the mechanism and its exam actually implement "never bound," not about whether the rule should exist. Nothing
in this pass's findings is an OPERATOR-lane question; both parts are REVIEWER-lane gate/mutant work, already
correctly scoped that way by D-8's own binding text.

## Cleared this pass

C1: the underlying D-8 fix itself (16/16 gate tests, real-tree `--check` clean, citations/TestG09/tripwire all
green) — sound, independent of its mutant coverage.
C2: the grammar anchor's closure claim for minimax/step, and for ling/ring — genuinely catches unenumerated
sibling tags, measured with `grep -E` against the live pattern text, not assumed from the ruling's prose.
C3: `--exam-residue` and `git status` clean before and after this pass's live `--apply-all` run.
C4: the org-prefixed HF forms for all families — still caught (unaffected by this rewrite).

## Not run (gap visible)

Fixture-tree end-to-end run of the eight ring-compound false positives through the real `scripts/lineage.sh`
(only the regex was replayed via `grep -E`, not the full script against a built fixture tree — same `/tmp`
constraint as passes 178/179; the tree-wide grep confirming LATENT status used the live tree, not a
constructed one); primary-source confirmation that `ring-0`/`ring-signature`/etc. would ever actually appear
in this codebase's own future code (reasoned from the domain, not sighted); a fixture proving `step-1`/`step-2`
pipeline-stage-label collisions (TODO Round 4 already names this as a known, tree-absent risk, not
re-measured); tree-wide `just gates`; tree-wide `just mutants`/`--apply-all` beyond this one unit (carried,
`24GATE-P1`/`P2`); `24LINEAGE-P1`'s standing operator question (unchanged); injection probe against the
grounding veto (carried); `cmd/scd-entail` malformed-input crash surface (carried since pass 172).
