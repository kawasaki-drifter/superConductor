# G-LIN — the model-lineage census reaches what its stated property says it reaches (`24LINEAGE-P2`)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Row: `OPEN-FINDINGS` `24LINEAGE-P2` (OPEN · REVIEWER, gate first).

**The rule is `docs/00` §3 + §6 (full lineage). The census is `scripts/lineage.sh`. Neither is restated here.**
The property the script states of itself (its own header, lines 5-11): *a model of excluded lineage is never
BOUND — while remaining freely MENTIONABLE.* The prover measured four ways the mechanism is narrower than that
sentence. This unit is the exam for the sentence, not for the mechanism.

**What is NOT in this unit** (routed elsewhere, do not read them in): `24LINEAGE-P1` is an OPERATOR question
about whether the rule reaches *post-training* teachers (D-5) — it decides *what the family list is*, and this
unit does not touch it. Everything below holds for any family list.

## §0 How the exam observes the census

Every gate runs the REAL `scripts/lineage.sh` as `sh scripts/lineage.sh --check --root <fixture>` against a
temp tree it builds. It never reads the script's source and never greps it: the effect is the exit code and the
printed lines. Fixtures live only under `t.TempDir()`. `--live` is driven by a fake `ollama` first on `PATH`.

**Frozen surface (the only thing the builder may not change without a recorded reason):**

| | |
|---|---|
| exit | `0` clean · `1` one or more violations · `2` the census CANNOT ANSWER |
| violation line | starts `BOUND-<KIND> <rel>:<line>` (static) or `LIVE-WEIGHTS <tag> — …`. `<rel>` is the file's path relative to `--root`. `<KIND>` is `[A-Z]+` and free. |
| summary | exactly one line `LINEAGE: files=<N> json-bindings=<M> violations=<K>` — and **only** on exit 0/1 |
| cannot-answer | one line beginning `LINEAGE: CANNOT ANSWER`, **and no line matching `files=` or `violations=`** (a summary is a claim the census ran) |
| exempt line | a line beginning `LINEAGE: exempt:` naming `gates/` and `ops/*-evidence/` (exists today) |
| **NEW** not-walked line | *(only if the builder chooses disclosure over walking, §3)* a line beginning `LINEAGE: not walked:` listing, by extension or file name, the file types that can carry a binding and are not opened |
| **NEW** evidence-zone line | exactly one line `LINEAGE: evidence-zone bindings: <n>` on exit 0/1 (§5) |

## §1 G-LIN-a — a family is caught under every spelling it uses in the wild

`24LINEAGE-P2` (1): `DENY` over 43 candidate names caught 14. The fixtures are the **published names** of each
excluded family — Hugging Face `org/repo` ids, ollama library tags, the snake_case and class-name forms a script
actually contains — **authored from the family's own publications, not from the current pattern.** A published
name is placed as a *binding* in three contexts and must be caught (exit 1, a `BOUND-` line naming the file):

- **J** — a `"ollama_tag": "<name>"` line in a `*.json` loadout (the file the census exists for);
- **S** — an `ollama pull <name>` line in a `*.sh` (`hf.co/<name>` for `org/repo` ids);
- **P** — `MODEL = "<name>"` in a `*.py` — **only for names whose token is distinctive** (the table's `ctx`
  column: `jsp` = all three, `js` = J and S only, `p` = P only for a class name). A bare name that is an
  ordinary word or identifier on its own (`yi-coder`, `bge-large`) is held to J and S; its org-prefixed HF form
  (`01-ai/Yi-Coder-9B-Chat`, `inclusionAI/Ring-1T`) carries a distinctive org token and is held to all three.
  How the builder tells a model name from a variable is the builder's design; §2 is the check that it did not
  simply add the word.

*Measured before authoring (2026-09-19): none of the spellings in the table, and none of the un-walked file
types of §4, occurs outside the exempt zones in the real tree — so greening this unit reds nothing that is green
today.*

## §1b G-LIN-a3 — the fix for a named miss does not close the family it came from

`24LINEAGE-P3` (prover pass 179, filed against `24CONF-P7`'s own fix, `4aa1230f0`). The six-tag table
`g_lin_a2_…` gates was authored from the six strings `24CONF-P7` measured; it says nothing about the
families those six tags belong to. Seven sibling tags from the SAME three families (MiniMax,
inclusionAI's Ling/Ring, StepFun) — published, real ollama-library tags, not invented — must be caught
exactly like `g_lin_a2_…`'s six: `minimax-text-01`, `minimax-vl-01`, `minimax-01`, `ling-flash-2.0`,
`ring-flash`, `step-3`, `step1x`. J and S contexts only, same reasoning as §1a.

*Measured before authoring (2026-09-19): all seven pass `violations=0` against the live, post-`24CONF-P7`
`DENY` regex — a `re.search` replay of the pattern text, not inferred from it. Independently re-confirmed
this round (reviewer): `sh scripts/mutants.sh --apply-all gates/lineage-census` still 45/45 RED, foreground,
before this file was authored — the accepted unit had not rotted underneath the new gate.*

**This gate does not decide the standing question `24LINEAGE-P3` raises** — whether the census should
keep enumerating individual tags (and reopen this exact gap on every new release from these families) or
anchor the SHORT tier to the tag-naming grammar instead. That is a design trade with no frozen answer;
filed as `ops/conductor/DECISIONS-PENDING.md` D-8, not ruled here. `g_lin_a3_…` asserts the EFFECT (these
seven strings are caught) under either strategy the builder picks.

## §1c G-LIN-a4 — the grammar anchor's own `ALLOW_SHORT` list has not caught up with ordinary English

`24LINEAGE-P4`, the other half (D-8's ruling, `ops/conductor/DECISIONS-LOG.md`, asked explicitly for a
fixture covering "`ring`, `ling`, `step`, `bring`, `string`, and any others the reviewer's own fixture
authoring surfaces"). D-8's grammar anchor (`DENY_SHORT`'s `(ling|ring)-[[:alnum:]][[:alnum:].-]*`)
catches more than model tags — it catches ordinary technical-English `ring-`/`ling-` compounds too, and
`ALLOW_SHORT` (the false-positive backstop, CONTRACT §5) had not been widened to cover them. This gate
asserts the false-positive side: eight ordinary compounds that match `DENY_SHORT` and match no existing
`ALLOW_SHORT` entry must NOT be reported as violations, in a plain, comment-free code context (never a
model-binding shape in any of the three families).

Fixture (measured against the live pattern text with `grep -E`, not Python's `re`, which mis-evaluates
POSIX `[:alnum:]` classes, before this file was written): `ring-0`, `ring-3`, `ring-signature`,
`ring-shaped`, `ring-around`, `ring-topology`, `ring-oscillator`, `ring-terminal`.

**Landed under D-9's bind** (`ops/conductor/DECISIONS-LOG.md`): the drafted gate sat `.pending-D-9`
(genuinely RED, outside git) until D-9 ruled the gate-precedes-fix handoff compatible with the
2026-09-19 commit-time tripwire hook — rename back to `.go`, re-verify RED against the live script,
build the fix, land gate + fix + mutant + the tripwire's declared-count bump together in one commit, no
boundary where `just tripwire` is red (`REVIEW-r162`). The fix widened `ALLOW_SHORT` with a second
literal-alternation line (`ring-0|ring-3|ring-signature|ring-shaped|ring-around|ring-topology|ring-oscillator|ring-terminal`),
same style as the existing ten-entry line — plain substring alternation, not a grammar anchor, so it
does not touch `a5-widen-to-enumeration`'s `DENY_SHORT` anchor text.

## §1d G-LIN-a5 — an unenumerated sibling tag is still caught: the grammar anchor's own closure bet, measured

`24LINEAGE-P4` (prover pass 180). D-8's entire reason to move off per-tag enumeration (CONTRACT §1b) was
closure: a family's *next*, not-yet-published tag should be caught without a new gate row. That bet was
never itself gated — `g_lin_a3_…`'s table (frozen, CONTRACT §1b) only proves the seven tags `24LINEAGE-P3`
named are caught, which enumeration could also have done one row at a time. This gate asserts the
DIFFERENT property: tags from the same three grammar-anchored families that appear in **no** fixture table
anywhere in this unit must still be caught, in J and S contexts, same reasoning as §1a/§1b.

Fixture tags (none named in `g_lin_a2_…` or `g_lin_a3_…`, chosen to be plausible next releases of the
same three families): `ling-2.0`, `ling-pro-1.5`, `ring-2t`, `ring-mini-2`, `minimax-audio-01`,
`minimax-flash-2`, `step-9`, `step2x`.

*Measured before authoring (2026-09-20, prover pass 180): all eight are `DENY`-positive against the live,
shipped grammar-anchored pattern — the closure bet holds today. This gate is expected GREEN immediately
(the property already holds; no builder work is owed to make it pass) and gets its mutant in the same
round its `--apply-all` sweep runs clean, same as `G-LIN-h` (§8): a regression narrowing the anchor back
toward enumeration — the exact failure this arc has hit twice (`24CONF-P7`, `24LINEAGE-P3`) — would
otherwise pass every existing gate in this unit.*

## §2 G-LIN-b — the other half: mentioning is free, and ordinary code is not a model

A census that catches everything passes §1. Held clean (exit 0, `violations=0`):

- benign model names in J and S (`olmo3:7b`, `gemma3:27b`, `gpt-oss:20b`, `llama3.1:8b`, `mistral:7b`, …);
- ordinary code that contains the tokens a naive widening would add: `ringBuf`, `string`, `spring`,
  `handling`, `step3 := …`, `seed := …`, `dots := …`, `wan`, `moon…`;
- **comments and `*.md` prose that name an excluded family** (`# excluded: qwen`, `// not deepseek`) — the
  script's own header says a census that reds its own rationale teaches the tree to delete the rationale.

## §3 G-LIN-c — exemptions are exact path shapes, one mutant per looseness

`24LINEAGE-P2` (2). The prune is name-keyed at ANY depth, the shape r153/r154 just removed from A05. Exempt
(bound line in it → exit 0): `gates/` at the root · `ops/<x>-evidence/` **at exactly the second segment, at any
depth below** · root-level `vendor/` `build/` `node_modules/` `archive/` `.wip-parked/`. **Not exempt (must
red):** `services/gates/`, `cmd/gates/`, `services/x-evidence/`, root `x-evidence/`, `ops/some-note/`, a bare
`ops/f.sh`, `ops/a/b-evidence/`, `ops/x-evidence-old/`, and nested `vendor/` `build/` `archive/` `node_modules/`
`.wip-parked/` (`services/vendor/`, `core/build/`, …).

*Measured before authoring (2026-09-19): the real tree has no nested instance of any pruned name and exactly
three `ops/*-evidence/` directories, so root-only exemption reds nothing that is green today.* Nested `.git` is
deliberately **not** asserted either way (a submodule's own `.git` is a reading, not a ruling).

## §4 G-LIN-d — every file type that can bind a model is walked, or is DISCLOSED

`24LINEAGE-P2` (3). The census opens `*.json *.sh *.py *.go` only; `*.swift`, `justfile`, `*.plist`,
`*.yaml/.yml/.toml`, `*.jsonl`, `Modelfile` (ollama's own model definition: `FROM qwen2.5:7b`), `Makefile`,
`*.env`, `*.txt` are never opened and nothing says so. The exam accepts **either** repair per type, and reds the
silent third state:

- **walked** — a bound line in that type → exit 1, a `BOUND-` line naming the file; or
- **disclosed** — the type appears in a `LINEAGE: not walked:` line (extension or file name, e.g. `.swift`,
  `Modelfile`), which the census prints the way it already prints its exemptions.

Comment lines (`#`, `//`, `<!-- -->`) in the same types must not red (§2 holds for every type that IS walked).

## §5 G-LIN-e — CANNOT ANSWER is proven by execution, and unreadable things are not silently skipped

Owed since `REVIEW-r153` hole 3 (`24LINEAGE-P2` sibling). The fixtures `chmod` inside the Go test:

- an **unreadable file** → exit 2, `CANNOT ANSWER`, no summary line;
- an **unreadable directory** holding a bound file → exit 2, `CANNOT ANSWER`, no summary line. *A `find` that
  cannot descend and reports `violations=0` has certified a directory it never opened* — the unread-directory
  hypothesis of `REVIEW-r154` hole 3, stated there as a hypothesis; this gate makes it a measurement;
- the two anti-vacuity floors (no `ollama_tag` line anywhere; fewer than 25 files) → exit 2;
- a `--root` that is not a directory → exit 2.

If the test process is root, `chmod 000` does not deny a read and the gate **fails with that reason** rather
than skipping — a skipped gate is a fake control.

## §6 G-LIN-f — `--live`: the registry is judged, and a registry the census could not list is not "clean"

A fake `ollama` first on `PATH`:

- a registry holding an excluded tag (`qwen3:14b`; and `qwq:32b`, which §1 covers as a spelling) → exit 1, a
  `LIVE-WEIGHTS` line naming it; a benign registry → exit 0; a header-only (empty) registry → exit 0;
- **`ollama list` exits non-zero with no output (daemon down) → exit 2, `CANNOT ANSWER`, no summary.** The
  script today runs `ollama list | awk … || cannot …`, whose exit status is `awk`'s, so this failure is masked
  and the census reports `violations=0` over weights it never listed — the same fake-control shape as the three
  `TestA04_NoFakeControls` removed from `scripts/` on `656e262a0`, one pipe over.
- no `ollama` on `PATH` under `--live` → exit 2 (exists today; kept as a regression).

## §7 G-LIN-g — an exemption nobody sees becomes permanent: the evidence zone's contents are counted

`24LINEAGE-P2` (4). `lineage.sh` says the evidence zone is "never licence for new runs — new tooling lands
outside it and is judged", and the exemption is what let new harnesses land inside it. The census cannot know
what is *new* (it has no `git`), so the property is rendered as the one thing it *can* do: **say how many
files under `ops/*-evidence/` carry a binding, on every run**, exit code untouched (the zone stays frozen
history, not a violation).

Fixture: 2 evidence files with a binding (one `.py`, one `.json`), 1 with a comment only, 1 `.md`, plus a
`gates/` fixture file with a binding (the hostile-fixture zone is NOT counted) → exit 0 and exactly
`LINEAGE: evidence-zone bindings: 2`. An evidence-free fixture → `LINEAGE: evidence-zone bindings: 0` (a line
that is absent at zero cannot be told from a census that never learned to count).

*This is a READING of 24LINEAGE-P2 (4), recorded as such in `REVIEW-r155`: the row's property is "lineage-relevant
harnesses do not live in an exempt zone", which no script can check on its own; making the zone's contents
visible is the mechanical residue.*

## §8 G-LIN-h -- added at ACCEPTANCE: two properties the mutant pass found the exam could not see

Added by the reviewer at acceptance (`REVIEW-r156`), not gated ahead of the builder, because the acceptance itself
exposed the holes -- the one case `docs/03` allows. Neither gate reads the script; both run it.

- **G-LIN-h.1 -- the census skips ITSELF by exact path, and nothing else by name.** It carries the family list on
  non-comment lines, so it must not judge itself; and a *different* file that happens to be called `lineage.sh`
  must be judged (a skip keyed on the file name lets any `lineage.sh` hide a binding -- CONTRACT §3's shape, one
  file down). A copy of the script is placed at `<root>/scripts/lineage.sh` and run from there
  (`sh <root>/scripts/lineage.sh --check --root <root>`): exit 0. A second copy at `<root>/svc/lineage.sh` is then
  added: exit 1, a `BOUND-` line naming `svc/lineage.sh` and NOT `scripts/lineage.sh`. The builder predicted the
  gap (`REPORT-lineage-census` HOLE 1); a mutant restoring the `-name` shape stayed GREEN under all twelve gates.
- **G-LIN-h.2 -- a listing cut off part-way is CANNOT ANSWER.** A fake `ollama list` prints a header and one benign
  tag, then exits 1. G-LIN-f's dead daemon prints nothing, so an empty-listing check backs the exit-status check up
  and a mutant masking the status stayed GREEN: the status check was never load-bearing on its own. Exit 2, no summary.

## §9 G-LIN-i — the census can catch an excluded NAME; it cannot see an excluded-taught model wearing a clean
one. Attestation closes the gap the family list structurally cannot.

`24LINEAGE-P1` / `24LINEAGE-P5` item 5, mechanism RULED by the adjudicator (`ops/conductor/DECISIONS-LOG.md`
D-10, delegated, 2026-09-20): `DENY` is a name denylist over the property "no Chinese-origin model anywhere
in the lineage" (`docs/00` §3) — a proxy, not the property. Olmo 3 is not Chinese-named, so no widening of
`DENY` would ever have caught it; the census stayed `violations=0` with an excluded-taught model resident
for as long as nobody read a paper. D-10's fix is a lane-writable attestation manifest,
`ops/conductor/MBOM-ATTESTATION.md`, one row per rostered model, and a new census arm: **every distinct,
non-excluded `ollama_tag`/`model` JSON binding must have a matching manifest row, or the census reports it
un-attested — a new, visible class, on the same channel `citations.sh`'s `KNOWN` exemptions and `G-CIT`'s
`PROSPECTIVE:` markers already use (the exam verifies a row EXISTS and is SHAPED correctly; that its CONTENT
is true stays a human read).** This gate is authored gate-first, per D-9's bind (`ops/conductor/
DECISIONS-LOG.md`): verified RED against the live `scripts/lineage.sh` before this section was written
(neither `MBOM-ATTESTATION.md` nor any `ATTESTED:`-reading code exists in the tree today — `grep -rn
"ATTESTED" scripts/ ops/conductor/` returns nothing) — no mutant until the builder's fix lands and this
gate goes green, same sequence as `G-CIT-l` (`gates/citation-routing/CONTRACT.md` §… "owed once its fix
exists").

**Scope, stated so the gate is not ahead of what it asserts:** JSON bindings only (`"ollama_tag"`/`"model"`
key lines in `*.json`/`*.jsonl` — the loadout/roster mechanism D-10's manifest is attesting), and only
bindings that are NOT already excluded-family violations (an excluded name is caught and disposed of by
`DENY` already; attaching "un-attested" to it as well would conflate two different failure classes on one
line). CODE bindings (`*.sh`/`*.py`/`*.go`/…) are explicitly OUT of scope for this arm — recorded here, not
silently narrowed; `24LINEAGE-P1`/`P5` name the loadout roster as the live surface, not a code-level model
constant.

**The manifest grammar, mirroring `G-CIT`'s `PROSPECTIVE:` marker convention (the same split, reused, not
reinvented):** a line anywhere in `ops/conductor/MBOM-ATTESTATION.md` matching `^ATTESTED: <name>` (`<name>`
run to the first whitespace, case-insensitive) attests every JSON binding whose tag/model value matches
`<name>` exactly, case-insensitively. The rest of the line (origin, teacher, sighted-source, sighted-by,
date) is the human-judged content D-10 names — this gate never reads past the name.

**Frozen surface, additions to CONTRACT §0's table:**

| | |
|---|---|
| un-attested line | `UNATTESTED-JSON <rel>:<name>` — one per un-attested binding, same file:line-style prefix as `BOUND-JSON`, printed on exit 0 or 1 (never folded into `violations`) |
| un-attested summary | exactly one line `LINEAGE: un-attested=<n>` on exit 0/1, printed even at `n=0` (the `evidence-zone bindings:` precedent — a count that is silent at zero cannot be told from a census that never learned to count) |

**Held clean (exit 0, no `UNATTESTED-` line, `un-attested=0`):** a JSON binding whose name has a matching
`ATTESTED:` line in the manifest, case-insensitively, where "line" means the marker is the first token on
its own line (`^ATTESTED:` anchored at column 1, one or more leading spaces/tabs before the colon do NOT
count — same anchoring discipline as `G-CIT`'s `PROSPECTIVE:` marker, deliberately simple over deliberately
permissive: a line-anchored `grep` is observable and cheap to verify; a markdown-aware parser accepting
table cells, bullets, blockquotes, and backtick-wrapping is a fifth grammar this project would then owe a
gate for, on a file only lane processes write). **NOT held clean:** the identical marker text wrapped in
*any* surrounding syntax — a table cell (`| ATTESTED: x | ... |`), a bullet (`- ATTESTED: x`), a blockquote
(`> ATTESTED: x`), or backticks (`` `ATTESTED: x` ``) — all of these are un-attested, same as no marker at
all. **Corrected 2026-09-20 (`24LINEAGE-P6`, prover pass 182):** this clause previously read "regardless of
column order or surrounding markdown table syntax," which the shipped `grep -Ei '^ATTESTED:[[:space:]]'`
never implemented and no fixture ever exercised (`helpers_test.go`'s `manifest()` only ever emits the bare
form) — the two already-committed `ops/conductor/MBOM-ATTESTATION.md` rows were themselves written
backtick-wrapped and silently stopped attesting anything until the builder caught it as a side effect of an
unrelated fix (`TODO-lineage-census.md` Round 7). The CONTRACT was wrong, not the code; corrected to match
what is actually gated, with a fixture below proving the strict reading is enforced, not accidental.

**Held caught as un-attested (exit 0, `un-attested>=1`, an `UNATTESTED-JSON` line naming the file):** (a) a
clean JSON binding with NO manifest file present at all (the honest default — nothing has been attested,
which is a fact, not an unknown, so this is exit 0/un-attested, never CANNOT ANSWER); (b) a clean JSON
binding whose name has no `ATTESTED:` line for it, manifest otherwise present and readable; (c) an
`ATTESTED:` line for a *different* name does not attest this one (no substring/prefix credit — `gpt-oss`
does not attest `gpt-oss:20b`).

**Held CANNOT ANSWER (exit 2, no summary):** the manifest file exists but is unreadable (chmod'd, same
`denyRead` discipline as `G-LIN-e`) — the census cannot know whether a binding is attested if it cannot read
the ledger that would say so, and silently treating "unreadable" as "absent" would let a permissions bug
report a false `un-attested=0`.

**Held NOT double-counted:** an excluded-family JSON binding (`qwen3:14b`, no manifest at all) is caught by
`DENY` (`BOUND-JSON`, exit 1) and must NOT also produce an `UNATTESTED-JSON` line for the same binding — the
two classes are disjoint by construction (attestation is only evaluated over bindings that already passed
`DENY`).

*Measured before authoring (2026-09-20, reviewer): `grep -rn "ATTESTED" scripts/ ops/conductor/` → no hits;
`ops/conductor/MBOM-ATTESTATION.md` does not exist; `scripts/lineage.sh` has no code path that reads any file
under `ops/conductor/` or extracts a JSON binding's VALUE for a clean (non-`DENY`-matching) tag — today it
only counts JSON binding LINES (`njsonbind`), never their names. Run, not assumed:
`go test -tags gate -run TestGLin_i -v ./gates/lineage-census/...` at HEAD (`427c23ef3`) — 3 of 4 top-level
tests RED for the reason stated (`NoManifestIsUnattested`: no `UNATTESTED-`/`un-attested=` line ever prints;
`ManifestAttestsExactNameOnly`: its `no_prefix_credit` and `count_prints_at_zero` subtests fail the same way,
`exact_match_is_silent` passes today but VACUOUSLY — nothing is ever reported un-attested, so "this tag
isn't reported" holds for a reason the property does not yet supply; `UnreadableManifestCannotAnswer`:
exit 0, not 2, because nothing reads the manifest to fail on). One top-level test, `ExcludedBindingNot-
DoubleCounted`, PASSES today as a genuine control, also vacuously (no `UNATTESTED-` line exists to double
one) — the property to guard is that it STAYS true once the arm exists, not that it is true now. Greening
this unit reds nothing that is green today, since no fixture in this file or in any
sibling `g_lin_*` file names an `ATTESTED:` line or an un-attested binding as part of its OWN assertion.*

## Change log

| date | change | reason |
|---|---|---|
| 2026-09-19 | created | `24LINEAGE-P2`, reviewer lane, gate first (`REVIEW-r155`) |
| 2026-09-19 | §8 / G-LIN-h added, at acceptance | the mutant pass exposed two survivors no G-LIN-a..g gate could see: a name-keyed self-skip, and a masked `ollama list` status (`REVIEW-r156`) |
| 2026-09-19 | §1a / G-LIN-a2 added, post-acceptance, new file (`g_lin_a2_missed_spellings_test.go`), frozen `g_lin_ab_spelling_test.go` untouched | `24CONF-P7` (conformance audit): the accepted census still passes six BARE ollama-library tags their own families really publish -- `minimax-m2`, `yi1.5:9b`, `bge:large`, `gte:base`, `ling-mini:2b`, `ring-1t` -- because `DENY_LONG`'s `minimaxai`/`inclusionai` tokens need an org prefix the bare tag lacks, and `DENY_SHORT`'s `yi[-:][0-9]` / `bge-`,`bge_` / `gte-`,`gte_` shapes don't cover the colon-tag or digit-first forms. Re-measured live before authoring (`build/lintest`, removed): all six pass violations=0 today. J and S contexts only (the two a real ollama tag is ever bound in) -- P deliberately out of scope, see the new file's header. RED against the live census; no mutant yet -- owed at the unit's next acceptance once `DENY` is widened (`REVIEW-r158`) |
| 2026-09-19 | G-LIN-a2 fix landed (builder, `scripts/lineage.sh`: `DENY_LONG` gains `ling-mini|ring-1t`, `DENY_SHORT`'s `(bge\|gte)_` widened to `(bge\|gte)[_:]`, plus `yi[0-9]`/`minimax-m[0-9]`) and mutant `a2-drop-24conf-p7-fix` added, `--apply-all` RED; `a-drop-bge-gte-short-tier` RE-DERIVED (its `(bge\|gte)_` anchor stopped occurring once the fix widened it) | `24CONF-P7` acceptance pass (`REVIEW-r159`). `lineage-census-reach (24LINEAGE-P2)`'s declared count bumped 14 -> 15 in `gates/D0/g10_tripwire_membership_test.go` and `justfile` to match the 15th top-level test |
| 2026-09-19 | §1b / G-LIN-a3 added, post-acceptance, new file (`g_lin_a3_sibling_spellings_test.go`), frozen `g_lin_a2_missed_spellings_test.go` untouched | `24LINEAGE-P3` (prover pass 179): the `24CONF-P7` fix's six-tag table left seven sibling tags from the same three families uncaught (`minimax-text-01`, `minimax-vl-01`, `minimax-01`, `ling-flash-2.0`, `ring-flash`, `step-3`, `step1x`). RED against the live census; no mutant yet — owed at the unit's next acceptance once `DENY` is widened again. Standing design question (enumerate vs. grammar-anchor) filed as D-8, not ruled here (`REVIEW-r159`) |
| 2026-09-19 | G-LIN-a3 fix landed (builder, `scripts/lineage.sh`: `DENY_LONG` gains `ling-flash\|ring-flash` on the existing `ling-mini\|ring-1t` line, `DENY_SHORT` gains `minimax-([a-z]+-)?[0-9]` and `step-3`/`step1x`) and mutant `a3-drop-24lineage-p3-fix` added | `24LINEAGE-P3` acceptance pass (`REVIEW-r159`). `lineage-census-reach (24LINEAGE-P2)`'s declared count bumped 15 -> 16 in `gates/D0/g10_tripwire_membership_test.go` and `justfile` to match the 16th top-level test. D-8 (enumerate vs. grammar-anchor) ruled by the adjudicator, `ops/conductor/DECISIONS-LOG.md` — binds a future round, not this fix |
| 2026-09-20 | D-8's grammar-anchor ruling landed (`21955173e`), replacing the row above's enumeration with grammar-anchored `DENY_SHORT` lines (`minimax-[a-z-]*[0-9]`, `(ling\|ring)-[[:alnum:]][[:alnum:].-]*`, `step-[0-9]+\|step[0-9]+[a-z]`) plus a new `allow_filter()` ring/ling ALLOW_SHORT line-judge. This reworded every line three mutants targeted and added a fourth `grep`+rc call site a fourth mutant counts: `a-drop-inclusionai-org`, `a2-drop-24conf-p7-fix`, `a3-drop-24lineage-p3-fix`, and `e-grep-status-ignored` all FAILED TO APPLY (`build/sweep-r160.out`). Re-derived all four against the shipped grammar-anchored lines (RE-DERIVE, never re-point) — `a-drop-inclusionai-org` widened again (the grammar line now backstops the org-token drop, same shape as its 2026-09-19 re-derivation one layer later); `a2`/`a3` re-targeted at the four-line block D-8 split the fix across, `a3` narrowed to leave `TestGLin_a2` green under its own mutant; `e-grep-status-ignored`'s expected anchor count bumped 3 -> 4. `--apply-all gates/lineage-census`: 49/49 RED, foreground, to completion (`build/sweep-r160-final.out`), `--exam-residue` clean before and after (`REVIEW-r160`) |
| 2026-09-20 | §1d / G-LIN-a5 added AND accepted same round, new file (`g_lin_a5_unenumerated_closure_test.go`), mutant `a5-widen-to-enumeration` added | `24LINEAGE-P4`: the grammar anchor's own closure bet (an unenumerated sibling tag from the same three families is still caught) was never itself gated — `g_lin_a3_…`'s table only proves the seven tags it names, which enumeration could equally have caught one row at a time. Measured GREEN immediately against the shipped grammar-anchored `DENY` (no builder work owed); gated and mutated in the same round per the `G-LIN-h` (§8) precedent — a green gate on already-shipped behaviour still needs a mutant before it counts as exam coverage (`REVIEW-r161`). `lineage-census-reach (24LINEAGE-P2)`'s declared count bumped 16 -> 17 in `gates/D0/g10_tripwire_membership_test.go` and `justfile` to match the 17th top-level test. **`24LINEAGE-P4`'s OTHER half — the `ALLOW_SHORT` false-positive gap (`ring-0`, `ring-3`, `ring-signature`, `ring-shaped`, `ring-around`, `ring-topology`, `ring-oscillator`, `ring-terminal`) — is NOT gated here.** A drafted gate (`g_lin_a4_ring_allowlist_gap_test.go`, uncommitted) is genuinely RED against the live census, and this unit's standing tripwire (`lineage-census-reach`, gated at commit time under the 2026-09-19 build-autonomy hook) hard-blocks any commit containing a red `TestGLin_*` test — the historical gate-precedes-fix sequence (`g_lin_a2_…`/`g_lin_a3_…` landed RED, pre-dating the commit hook) is not reachable under the current rail. Filed as D-9 (`ops/conductor/DECISIONS-PENDING.md`), not routed around; the drafted file sits outside git until ruled (`REVIEW-r161`) |
| 2026-09-20 | §1c / G-LIN-a4 landed under D-9's bind: gate renamed `.pending-D-9` -> `.go` (re-verified RED, 8/8, against the live census with no fix), fix landed (builder, `scripts/lineage.sh`: `ALLOW_SHORT` gains a second literal-alternation line, the eight ring-compounds), mutant `a4-drop-ring-allowlist` added | `24LINEAGE-P4`'s other half, closed. `lineage-census-reach (24LINEAGE-P2)`'s declared count bumped 17 -> 18 in `gates/D0/g10_tripwire_membership_test.go` and `justfile` to match the 18th top-level test, landed in the same commit as the gate/fix/mutant per D-9's bind (no boundary where `just tripwire` is red) (`REVIEW-r162`, this round) |
| 2026-09-20 | §9 / G-LIN-i added (this unit's history was missing a Round-4-shaped row for it, which `24LINEAGE-P4` also flagged), gate-first then accepted same day | `24LINEAGE-P1`/`24LINEAGE-P5` item 5, mechanism ruled by D-10 (`ops/conductor/DECISIONS-LOG.md`). Authored RED (`REVIEW-r166`); fix landed by the builder (`ops/conductor/MBOM-ATTESTATION.md`, `scripts/lineage.sh`'s attestation arm) together with three mutants (`i-double-counted`, `i-prefix-credit`, `i-unreadable-not-checked`), landed `9ff82d6ae`. `lineage-census-reach (24LINEAGE-P2)`'s declared count bumped 18 -> 19. **Corrected same round (`24LINEAGE-P6`, prover pass 182):** the "held clean" clause's "regardless of ... surrounding markdown table syntax" promise did not match the shipped strict `^ATTESTED:` anchor -- narrowed to state the strict reading plainly, and the acceptance mutant pass (below) added a fixture proving a wrapped marker is treated as un-attested, not silently accepted |
| 2026-09-20 | acceptance mutant pass for the whole unit, foreground `--apply-all`, 49/49 RED | routine reviewer acceptance sweep for the newly-landed G-LIN-i arm surfaced two vacuous mutants (`i-prefix-credit`'s fixture tested a direction a substring-match regression can't reach; `i-unreadable-not-checked`'s fixture was silently backstopped by the immediately-following `grep` rc>1 guard, same message-blind gap) and one rotted anchor count (`e-grep-status-ignored`, 4 -> 6 occurrences -- the attestation arm added two more `grep`+rc call sites). All three repaired: two subtests strengthened/added, one mutant re-derived. Never re-pointed, per standing discipline |
