# REVIEW r264 — gate `24GROUND-P48` mechanisms (b) and the frame-guard-clause-boundary half of (c); `D-33` bind-1 (entail-pin)

**Lane:** reviewer, under the standing build-autonomy delegation (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM).
**Orientation:** `git log -8` (HEAD `32f859cd5`, builder's last round found no unblocked work — `G-CWP`/
`P48(b,c)`/`L3.7` all reviewer-gated, `D-30` operator-blocked); `REPORT-20261012-builder-no-unblocked-
work.md`; `ops/conductor/DECISIONS-LOG.md` `D-31`/`D-33` (both ruled 2026-10-12, same day, before this
round). Per the ADDENDUM's severity-first rule and its own pin ("the grounding over-refusal work already
in flight … keeps its place" ahead of `L3.7`), and the builder's own named next step ("either (a) place
the `G-CWP` pin path … (b) gate `24GROUND-P48` mechanism (b) or (c), or (c) author `gates/L3.7`
CONTRACT-first"), this round did (a) and (b).

## What I did

### 1. `D-33` bind-1 — named the new install path, authored the new reviewer-owned pin file

`D-31`/`D-33` direct the reviewer lane to author a new, non-frozen artifact pin for the rebuilt
`cmd/scd-entail` (the `24GROUND-P44` fix, already landed in source), since the three real-backend gates
(`G-CWP`, `G-BKP`, `G-FPR`) hardcode frozen evidence as their pin and `D-33` additionally found the
literal path `D-31` named is now guarded read-only by the operator's own word (`24LIVE-P1-GUARD`).

Created `gates/entail-pin/loadout-entail.json` (reviewer-owned, not a gate unit — no `CONTRACT.md`, no
`g*_*.go`, invisible to `scripts/mutants.sh`'s own `find gates -name 'g*_*.go'` discovery) naming the new
install path `bin/sc-entail/scd-entail` (the repo's own pre-existing `.gitignore`d `/bin/` build-artifact
directory — outside `gates/**`, since `scripts/hooks/guard-paths.sh` denies the builder role any write
there, and bind-2 (the actual install) is builder-lane work). `ort_lib`/`model`/`tokenizer` copied
unchanged from `ops/24RETR-P19-evidence/loadout-entail.json`; `bin.sha256` left deliberately empty — not a
placeholder, a true "not yet measured" per `D-31` bind 1's own instruction that the reviewer fills this
only after independently verifying the digest of the installed binary, never trusting a builder-reported
hash. `gates/entail-pin/README.md` records the full provenance and the four remaining steps (builder
installs → reviewer hashes → reviewer repoints four files, not three — see below → `G-BKP`/`G-FPR` re-run
green → `G-CWP`'s own mutants). This unblocks the builder's own named blocker from last round ("no such
file exists yet … nothing to attach to until that path is named").

**I did not execute binds 2-5** (install, hash, repoint, re-run, mutant) — those are sequenced after the
builder's install, and bind 3's repoint of `G-CWP`/`G-BKP`/`G-FPR` themselves is explicitly NOT this
round's act (doing so before anything is installed at the new path would regress two currently-ACCEPTED
green gates to a false red — file-not-found — which is not the regression check `D-31` bind 4 asks for).

### 2. Measured mechanisms (b) and (c) directly, before authoring anything

`24GROUND-P48`'s own row names three defect shapes; `G-FRA` (accepted, `65d26d433`) gates mechanism (a)
only, by its own scope note. Mechanisms (b) (the `SpecterOS` coordinated-list disjunct) and (c)
(typographic folding; the `Project Grayburn` frame-guard clause-boundary issue) were still ungated.

Using a disposable scratch package (deleted after every probe, `git status --short` clean before and
after each), I measured — under the REAL on-box entailer (same pin activation pattern `G-BKP`/`G-FPR`/
`G-CWP` already use) and, separately, at the function level inside `api/grounding` (temporary
`_test.go`, deleted) — exactly which function discriminates each case, reading the code rather than
guessing from the symptom (the same discipline `D-32`'s own correction of `G-PCX`'s theory demands):

- **Mechanism (b):** `adjunctGuard` → `dropsFrontedAdjunct` is the sole discriminator between `"SUSAT is
  used with SA80."` (admitted) and `"SpecterOS Lightweight Day Sights are used with SA80."` (refused),
  confirmed by isolating every other condition (`frameGuard`, `negationCount`, `admitsBlockRelocation`,
  `dropsScopeAdjunct` all agree on both claims). The mechanism, read from `leadNamesOwnAcronym`'s own doc
  comment: it is scoped, BY DESIGN, to only the FIRST parenthesised acronym after a comma — exactly the
  `SpecterOS`/`(LDS)` case it explicitly says it does not reach. `dropsFrontedAdjunct`'s own fallback then
  mis-reads `"Sight Unit Small Arms"` (the FIRST coordinated item's own lead words, not a fronted adjunct
  at all) as material the claim must repeat, refusing any claim about the list's OTHER member.
- **Mechanism (c), frame-guard half:** `frameGuard`/`frameOperatorsIn` is the discriminator for `"Project
  Grayburn is the replacement project for SA80."` (refused) vs. `"…is expected to be delivered in 2026."`
  (admitted). `splitClauseUnits` does not split the sentence further (no newline, no "and"), so
  `frameOperatorsIn` collects `"expected"` over the WHOLE clause-unit, including the comma-bounded
  sub-clause the claim never states, and `frameGuard` wrongly requires the claim to carry an operator that
  belongs to a different sub-fact than the one it states.

This matches the live replay's own measurement (`ops/24GROUND-P41-LIVE-evidence/P45-after-GPCX-fix.md`)
exactly, under the real backend, before a line of either CONTRACT was written.

### 3. Gated both as new sibling units, CONTRACT-first

- **`gates/grounding-coordinated-disjunct` (`G-CLD`)** — mechanism (b). One admit arm (`G-CLD-second`,
  the finding) and five control arms: two regression controls (the first disjunct by acronym, and the
  coordination stated as written, both already correctly admitted), two wrong-pairing controls (a list
  member paired with a DIFFERENT member's actual target — rules out "admit any claim mentioning a list
  member" as the fix), and one sanity floor (a different list item's own correct pairing, elsewhere in the
  same premise). Needs the real backend (unlike `G-FRA`) — measured, not assumed: the lexical stub's own
  paraphrase recognition ("for use with" / "is used with") does not reliably reproduce the split. Reads
  the OLD pin file for now (§3/§5 item 6 of its own CONTRACT names this explicitly as a residual: it owes
  the SAME future repoint `D-31`/`D-33` already schedule for `G-CWP`/`G-BKP`/`G-FPR` — four files, not
  three, once the new binary lands).
- **`gates/grounding-frame-clause-boundary` (`G-FCB`)** — the frame-guard-clause-boundary half of
  mechanism (c) only. Typographic folding is explicitly NOT covered (it is a cross-cutting input-
  normalization property, not a guard-logic defect, and stays OPEN under `24GROUND-P48` for a future
  unit). One admit arm (`G-FCB-first-fact`) and three controls: a regression control (the sibling fact
  that DOES carry the hedge), an overclaim control (drops the SAME operator from the sub-fact it actually
  scopes — rules out "disable `frameGuard`'s operator check for this sentence" as the fix), and a sanity
  floor (the chunk's other, unrelated sentence). Needs no real-backend arm — `frameGuard`/`adjunctGuard`
  are backend-independent preconditions, confirmed by direct re-measurement under both backends, not
  assumed from the hoist structure alone (stronger than `G-FRA`'s own residual on this point).

**Measured at authoring, both units, this session:**

```
G-CLD: FAILED on 1/6 row(s): second: got REFUSED, want ADMITTED      (all 5 controls PASS)
G-FCB: FAILED on 1/4 row(s): first_fact: got REFUSED, want ADMITTED  (all 3 controls PASS)
```

Confirmed no regression in any sibling unit this round touches (`G-FRA`, `G-PCX`, `G-BKP`, `G-FPR` all
still green, re-run in full after authoring). `gofmt`/`go vet` clean on both new packages.

### 4. Annotated `OPEN-FINDINGS.md`'s `24GROUND-P48` row

Appended a reviewer note naming both new units and their measured RED state, and restating that
typographic folding remains ungated. Backed up first (`cp` to a repo-local scratch file, deleted after —
`/tmp` is outside this session's write sandbox), line count confirmed unchanged (429 before and after —
the row is one long paragraph, not new lines), `scripts/citations.sh --check` re-run: `violations=0`.

## Integrity checks

```
sh scripts/citations.sh --check       # cited=421 resolving=416 declared=0 violations=0
sh scripts/lineage.sh --check         # files=416 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                         # DETERMINISTIC SUBSET GREEN (see note below)
```

**Note on `just tripwire`:** the first full run this round, taken while at least one OTHER conductor
session on this box was independently running `just tripwire`/build activity at the same time (confirmed
via `pgrep`: multiple concurrent `just tripwire` processes), came back `TRIPWIRE FAILED`. Re-run alone,
with no concurrent process on the box (`pgrep` confirmed clean), it is fully GREEN — every deterministic
line EXECUTED and observed, the two expected `UNREACHABLE-THIS-ROUND`/`UNREACHABLE-PER-ROUND` lines
(sealed reopen arm needing `hdiutil`; the SE-resident persistent-key positive round-trip needing the
signed bundle) unchanged from their known, named state. Recorded here rather than silently re-run and
not mentioned, per `docs/03-METHOD.md`'s "say so when wrong" and because a flake this shaped (contention
between concurrent sessions sharing one working tree) is itself worth a future session knowing about,
not just a thing I happened to notice.

## The builder's own HOLES, resolved or deferred

The builder's last report (`REPORT-20261012-builder-no-unblocked-work.md`) named three leads, none of
which were builder work: (1) `G-CWP`'s pin-path block — resolved this round, bind-1 done, builder can now
attach bind-2 (install) to `gates/entail-pin/loadout-entail.json`'s named path. (2) `24GROUND-P48`
mechanisms (b)/(c) ungated — resolved this round for (b) and the frame-guard half of (c); the typographic-
folding half of (c) is still ungated and is NOT builder work until it is (no CONTRACT exists for it). (3)
`L3.7` CONTRACT not yet authored — NOT done this round; per the ADDENDUM's own ordering ("the grounding
over-refusal work … keeps its place" ahead of `L3.7`), this round spent its budget on the in-flight
grounding stream instead. Next reviewer round's most direct options: author `gates/L3.7` CONTRACT-first,
or (once the builder installs the rebuilt binary) execute `D-31`/`D-33`'s remaining binds.

## What I got wrong, or almost did

Drafted `G-CLD`'s real-backend activation pointed at the not-yet-existing new pin file first, before
realising that would make the CONTRACT's own "measured at authoring" claim unmeasurable (nothing is
installed at the new path yet) — corrected to read the OLD file, same as `G-BKP`/`G-FPR` today, with the
future repoint named explicitly as a residual rather than silently deferred. Also drafted a synthetic,
hand-assembled two-line premise chunk for an early mechanism-(b) control probe before remembering this
arc's own "never a hand-built row" discipline (`24COND-GATELIVE-1`) applies to intermediate measurement,
not only to what ships in a CONTRACT — discarded that probe and re-measured against the verbatim premise
chunk only.
