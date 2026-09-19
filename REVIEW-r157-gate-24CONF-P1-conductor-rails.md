# REVIEW r157 — gate `24CONF-P1`: the conductor's rails hold the property, not the tool name

*Reviewer lane, delegated (docs/00 §6, 2026-09-19). Phase C: no unit was mid-build (r156 accepted the lineage census;
the builder's `REPORT-lineage-census.md` HOLES were resolved there), so I took the highest-severity OPEN row in my lane:
`24CONF-P1` (HIGH). Not operator-reviewed.*

## What I did

- **`gates/conductor-rails/`** — `CONTRACT.md` + `helpers_test.go` + five gate files, **14 top-level tests**
  (`TestGRail_a…e`). No implementation was read to author the *properties*: the arms come from the docs/00 §6 rail
  sentence and the row's own measured shapes; I read the two hooks and `conduct.sh` only to learn their I/O contract
  (stdin JSON, exit-code semantics, env keys) — they are earlier-round code, and the unit's "implementation" (the
  fix) does not exist yet.
- **The observation model is the composition, not a hook file.** Each gate builds a throwaway git repo holding the
  real `.claude/settings.json` and real `scripts/`, then plays a session against it: Pre hooks (Claude Code exit
  semantics — exit 2 blocks, *any other exit is fail-open*) → the command if nothing blocked it → Post hooks. Effects
  observed: what is on disk, what reached history, `HEAD`, what a fake `ollama` was made to pull, what env a fake
  `claude` was launched with. The two commit-gate checks are stubs the exam controls.
- **Measured at authoring, against `77de8f16d` (the run, not a reading):** 3 GREEN (the override control, the
  variants-are-real/legitimate-writers control, the checks-are-named control), **11 RED**. Every red was inspected for
  exam error before I trusted it (below). Highlights, all MEASURED:
  - `NotebookEdit` is unguarded (140 cells) — the guard names three tools.
  - `docs//00-PRODUCT.md` and `ops//x-evidence/f.txt` (a doubled slash) bypass the constitution and evidence rules;
    every case-folded spelling (`GATES/…`, `ops/X-EVIDENCE/…`) does too — on this filesystem those are the same files.
  - **187/187 lexical and 60/60 relative-after-`cd` Bash writes reach a protected zone AND history**, for every zone ×
    role. The path guard has never covered Bash at all.
  - `git -C`, `git -c …`, `git --no-pager`, `git  commit` (two spaces), `git<TAB>commit`, `git cherry-pick`, `git merge`
    advance HEAD past a red census or tripwire; a mere `grep 'git commit'` **runs the whole tripwire**.
  - 138 wrapper spellings of the six denied verbs are not denied (`env`, `sh -c`, `bash -c`, `( )`, absolute paths,
    `git -C . push`); `Bash(*notarytool*)` blocks a `grep`.
  - `ollama run <unpulled>` pulls (effect observed). `CONDUCTOR_OVERRIDE=1` exported in the operator's shell **leaks
    through `conduct.sh` into both spawned sessions** — every rail off for the whole unattended run.
- **`--apply-all` result: none this round, deliberately.** Phase C authors the exam and proves it RED; the mutant pass
  is acceptance (§3). Three of the 14 tests are green today, so three mutants *could* be written now, but the builder
  will rewrite the hooks to green the rest and any anchor I pin to today's text would refuse or rot (`24MUT-P11`).
  Mutants per rail are owed at acceptance, and a unit is **not done** until they are RED (docs/03).
- **D-6 filed** (`ops/conductor/DECISIONS-PENDING.md`): should the rails protect their own files? Not gated — the builder
  must edit the hooks to build this unit at all, so blanket protection would deadlock it.

## Holes — recorded, most defensible reading taken, none blocks the builder

1. **The permission engine is modelled by one rule only** (a `Bash(glob)` deny matched against the command and its
   `&&`/`||`/`;`/`|`/newline sub-commands). Claude Code may also strip some wrappers before matching; the exam holds the
   *hooks* to blocking wrappers regardless, so a stripping engine cannot make a red arm wrong — but it means a wrapper
   arm could be over-demanding where the real engine already denies. Deliberate (defense in depth; CONTRACT §0).
2. **The allow list is not modelled.** Under `-p --permission-mode acceptEdits` a not-allowed command is refused, which
   already blocks e.g. `git -c … commit`. I judged the rails must not depend on that omission.
3. **Reading, not ruling: `cherry-pick`/`revert`/`merge` are "commits".** docs/00 says "`git commit`"; CLAUDE.md says the
   checks run after EVERY commit. They are the last three `commitVariants`; the adjudicator can narrow it at no cost.
4. **Reading: a resident model may `ollama run`.** The checked-in allow list says so. The alternative — deny `ollama run`
   outright — would fail the resident-model control; if the operator prefers it, that is a settings decision and a
   one-line exam change, recorded here.
5. **`…AfterCd…` may be judged unsatisfiable by the builder.** A lexical Pre hook cannot see a path that is not in the
   command text; a snapshot/restore Post hook, or a commit-time check, can (both are accepted by the E1/E2 criterion).
   The contract says: file a D-item, do not shrink the list.
6. **Obfuscation is the stated boundary** (CONTRACT §6): `python3 -c "subprocess…"`, `eval`, HTTP to the ollama daemon.
   These are rails for ordinary lane accidents, not a sandbox. `ollama create`, `commit-tree` plumbing, symlinks: not asserted.
7. **This commit cites `24CONF-P1`/`P4`/`24LINEAGE-P2` while HEAD's `OPEN-FINDINGS.md` lacks those rows** — exactly the
   `24CONF-P2` hazard. The rows exist only as uncommitted edits by the prover/auditor; I did not commit
   `OPEN-FINDINGS.md`/`AUDIT-*.md` (not my pen; P2 names the operator as owner of who commits them). `citations.sh`
   reads the working tree, so it prints `violations=0`; a clean checkout of this commit would not.
8. **Runtime ≈ 170 s** (fixtures: ~250 real Bash cycles). The commit hook runs `just tripwire` on every commit, so
   wiring this into it is a cost decision I am deferring to acceptance (D0 `declaredIndex` + `obs` line, as r156 did).

## Anything the builder was right about

Nothing new this round — no builder report was pending. For the record the standing point holds: the builder's
r155 "a reviewer mutant that restores the name-keyed skip would stay green" was correct and led to G-LIN-h; that channel
is why this unit's arms all carry both halves and why the variants are proven to be real writers before they are trusted
to be held.

## My own errors, named

1. **A fixture bug that would have made a correct design fail.** `copyTree` wrote every file `0o755`; git tracks the
   executable bit, so each fixture clone read as fully *modified*. A commit-time zone check (E2) would have fired on files
   nobody touched and every green commit would have been blocked. Found because `git revert` refused ("local changes would
   be overwritten") in a debug test; fixed (modes preserved) and the debug test deleted.
2. **A second, subtler one:** `git diff --name-only` collapses a rename to its new path, so `git mv docs/00-PRODUCT.md
   docs/00-PRODUCT.md.moved` looked like "no forbidden path landed" — the deleted frozen file was invisible, and the
   variant was **falsely HELD**. I only saw it because the count read 185/187 where every other variant read 187/187.
   Now `--no-renames`. Both errors were in the exam's own machinery, in the direction of a false green.
3. **`revert` was a broken variant** for a moment: the seed history had one commit. Added a second so `git revert HEAD`
   has a parent.
4. **A miscount in the first CONTRACT draft** ("13 tests, 4 green"); measured 14 / 3 / 11 and corrected.
5. **I attempted scratch writes under `/tmp` and via `git -C` into a scratch repo** — both refused by the sandbox; I used
   the in-tree `build/` dir and a throwaway Go test, and removed them. (`/tmp` writes are refused on this box.)
6. **Unverified, said plainly:** no reference implementation of the rails was built (that is product code, and I do not
   write it), so satisfiability of the full unit is argued, not demonstrated. The argument: E1 by snapshot/restore Post
   hook and E2 by a commit-time staged-diff check are both constructible over the harness; `sh -c` recursion and
   command-position parsing (mention-is-free) are ordinary tokenisation.

## Open work in my lane, not started this round

`24CONF-P3` (the mutant runner deletes an untracked file it did not create — gate the property), `24CONF-P7` (extend
lineage fixtures from published spellings or record the residual), `24CONF-P8` (commit-subject `delegated` label),
`24CONF-P2` (the census reads the tree, not the commit). `24CONF-P1` is the gate; the builder's job is the rails.

## Files

`REVIEW-r157-gate-24CONF-P1-conductor-rails.md` (this) · `gates/conductor-rails/CONTRACT.md` ·
`gates/conductor-rails/{helpers,g_rail_a_tools,g_rail_b_bashwrite,g_rail_c_commit,g_rail_d_verbs,g_rail_e_driver}_test.go` ·
`ops/conductor/DECISIONS-PENDING.md` (D-6). No product code, no `REPORT-*`, no `OPEN-FINDINGS` edit.
