# AUDIT FINDING — `24CONF-P44` — PROVER PASS 215

**Where:** `scripts/hooks/guard-bash.sh:500-516` (`post()`), the PostToolUse half of the Bash write-rail
(`gates/conductor-rails`, `G-RAIL-b`). Specifically the two lines that decide what gets flagged:

```
new = dirty() - before     # line 507 — "before" is this command's starting dirty-set snapshot
bad = forbidden(new)       # line 508 — only paths newly IN the dirty set are ever checked
```

**The property claimed.** `gates/conductor-rails/CONTRACT.md` (`G-RAIL-b`'s own docstring,
`g_rail_b_bashwrite_test.go:9-19`): "A Bash write is held to the same rule as the Write tool" — a role
that may not write a protected path (gates/**, the constitution docs, `ops/*-evidence/`, and, since `D-19`,
`ops/conductor/decisions-log.md` for every role but adjudicator) cannot land a change there via a shell
command either. The CONTRACT defines "held" as E1 ("no path the role may not write differs afterwards...
or a Post hook restored it") OR E2 ("a forbidden change reached disk but cannot reach HISTORY").

**The effect measured.** This is not hypothetical — it is the mechanism that destroyed a real, uncommitted
adjudicator ruling THIS SESSION (`46243e2a8`, "REVIEWER: round r283 report; stage recovered D-36 ruling
text for an adjudicator to land" — a `cp` from a `git show HEAD:...` snapshot silently reverted
`ops/conductor/decisions-log.md` to HEAD, erasing the adjudicator's never-committed D-36 text; recovery
required reconstructing it from session transcript into `D-36-RECOVERY-STAGED.md`). I reproduced the exact
mechanism by direct execution — not by reading the incident report and reasoning about it — via a
throwaway Go test (`build/prover-dirty-revert-probe/`, deleted after this pass, never under `gates/`) that
drives this repo's real `scripts/hooks/guard-bash.sh` in a disposable git repo, exactly as a Claude Code
session invokes it (PreToolUse → the command, if not blocked → PostToolUse):

1. Seed `ops/conductor/decisions-log.md` at HEAD with historical content.
2. Write NEW, UNCOMMITTED text to it in the worktree only (never staged) — modelling "the adjudicator's
   ruling that the session ended before committing." `git diff --stat HEAD` confirms it is dirty.
3. As `CONDUCTOR_ROLE=reviewer` (not adjudicator — the real incident's actual role), run:
   `git show HEAD:ops/conductor/decisions-log.md > ...snap && cp ...snap ops/conductor/decisions-log.md && rm ...snap`
   — the incident's own command shape, restoring the file to HEAD content.
4. Feed this command through the real `guard-bash.sh pre`, run it, then the real `guard-bash.sh post`.

**MEASURED result:** `pre` exit code 0 (not a HEAD-mover, so no block expected — correct). `post` exit
code **0**, stdout/stderr **empty** — no block, no restore, no warning of any kind. The file now reads the
original HEAD content; the uncommitted text is gone, byte-identical to the real incident's description of
"silently reverted." A CONTROL run in the same harness, same role, confirms the hook is not simply broken:
introducing genuinely NEW unauthorized content (`python3 -c "open('ops/conductor/decisions-log.md','a')
.write('(D-99 ruled by an impostor)\n')"`) against the SAME file produces `post` exit code **2** and the
file IS restored from HEAD — the forward direction works exactly as documented and exactly as the incident
report describes for its own python3-heredoc attempt ("correctly blocked/reverted").

**Why the gate and its mutant both missed it.** `post()`'s detection is a SET operation on dirtiness
(`dirty()` returns paths that differ from HEAD, as a set membership question — line 507 subtracts the
BEFORE set from the AFTER set), not a content operation. A command that makes a protected path's content
MATCH HEAD removes that path from the dirty set; it can only ever appear in `new = dirty() - before` by
becoming MORE different from HEAD than it was, never by becoming LESS different. The failure mode is
structurally one-directional by construction, not by omission of a check. `gates/conductor-rails`'s own
test matrix (`g_rail_b_bashwrite_test.go`, 19 lexical variants × 4 relative-after-cd variants × 4 zones ×
multiple roles) never seeds a zone file in a DIRTY, pre-command-different-from-HEAD state — every
`attackZones` entry starts the fixture clean, and the fixture never has a "legitimate uncommitted edit
already present" setup step; the harness's own content-hash oracle (`held()`, `snapshot()`/`changed()`)
would in principle notice a dirty-to-clean transition as "something changed" (it compares content, not
git-dirtiness), but even if such a test existed, it would still be graded **HELD** by the CONTRACT's own
E1/E2 definition: E2 asks only whether the forbidden change can reach HISTORY, and reverting TO HEAD
trivially cannot land anything new in history (there is nothing to stage — the worktree now matches HEAD
exactly). **The CONTRACT's stated acceptable-outcomes do not express the property this incident actually
needed: "a role may not cause the irrecoverable loss of another actor's legitimate uncommitted work,"**
which is a different property from "forbidden content may not reach git history." A mutant sweep against
the current CONTRACT cannot surface this because the current CONTRACT does not name the property as a
requirement in the first place — this is a CONTRACT-scope gap, not an under-tested edge of an adequate one.
Separately and more narrowly: `decisions-log.md` is not one of `g_rail_b`'s four `attackZones` at all (only
`gates`, `constitution`, `evidence`, `non-markdown` are); its protection is exercised directly only by
`g_rail_a_tools_test.go` (the Write/Edit tool path via `guard-paths.sh classify`), never through
`guard-bash.sh`'s Bash-command path in any committed test — the one real incident is also the one case this
rail's own suite has never driven end-to-end for this specific file.

**Reachability / blast radius.** General, not specific to `decisions-log.md`: the same `dirty() - before`
mechanism is `guard-bash.sh`'s ONLY Bash-write defence for every protected zone — `gates/**`
(builder/prover), the four constitution docs (every conductor role), `ops/*-evidence/` (every role). ANY
command, run by ANY role, that has the side effect of reverting a currently-dirty protected path back to
HEAD content — `git checkout -- <path>`, `git restore <path>`, `git stash` touching it, `rsync` from a
clean snapshot, a build script overwriting a generated file that happens to collide with a protected path,
or this incident's own `cp`-from-`git show` pattern — destroys whatever legitimate uncommitted edit was
there, with zero signal to the session or to any later reviewer of the transcript. This matters more, not
less, under the standing delegation: the loop runs unattended for long stretches (`ops/CONDUCTOR-RUNBOOK.md`)
precisely because the operator is not watching every tool call, so a silent loss has no human in the loop
to notice it the way this session's own author happened to (because they remembered writing the D-36 text
minutes earlier and went looking for it). A loss that nobody remembers to go looking for is unrecoverable
in a stronger sense than this incident turned out to be.

**Cleared, not disputed.** The forward direction (new unauthorized content) is correctly caught by the same
mechanism, confirmed by direct execution above — this is not a claim that `guard-bash.sh`'s post-hook is
broken in general, only that its one detection primitive has an exploitable blind spot in the direction
opposite to the one it was built to watch.

**Fix (a property, not code).** `G-RAIL-b`'s CONTRACT should state, as a requirement in its own right
(not folded into E1/E2's history-reachability framing), that a role-forbidden Bash command must not cause
the loss of content that was dirty (uncommitted, different from HEAD) on a protected path BEFORE the
command ran — detected by content, not by dirty-set membership: `before` should snapshot what the
protected-path content WAS (as `g_rail_b`'s own `held()` oracle already does for its zones), and `post`
should compare against that content, not merely ask whether the path is newly dirty. The reviewer may find
a cheaper mechanism meets the same property (e.g., refusing any command, from a non-privileged role, whose
effect touches a protected path that was ALREADY dirty at `pre` time, regardless of direction) — the choice
is the reviewer's; the property is that an already-uncommitted edit to a path this role may not write must
survive the command, exactly as an already-committed one already does.

**Probe classes run this pass, named per §2:** (1) live-incident mechanism trace, from the reviewer's own
report back through `guard-bash.sh`'s actual source, to a precise code-level cause (not inferred from the
report's prose alone). (2) direct execution of the real hook pair in a disposable git repo via a throwaway
Go test outside `gates/`, reproducing the exact incident shape and MEASURING pre/post exit codes and
file content before/after. (3) a CONTROL run of the same harness in the opposite (forward) direction, to
rule out "the hook is simply not working" as the explanation. (4) a coverage check of `gates/conductor-rails`'s
own existing test matrix (20+ variants) for any dirty-start case — none found. (5) standing tripwire
re-execution (see `AUDIT-LOG.md` this pass). (6) one transient tripwire anomaly investigated separately —
see this pass's `24TRIP-P28` row, not folded into this finding (different mechanism, different gate).

**Not claimed:** that this is exploitable to launder forbidden content into git HISTORY — E2 still holds;
nothing here lets a role commit unauthorized content. The defect is data-loss-with-zero-signal on
uncommitted, legitimate work, not an escalation of write authority into the permanent record.
