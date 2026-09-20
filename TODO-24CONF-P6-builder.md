# TODO — `24CONF-P6` (zero-caller export cleanup) — builder lane, delegated

*Memory for this arm. Read fresh; assume nothing carried over.*

## Round 1 (scoped, NOT built — unsafe to complete solo this round) — builder, delegated, 2026-09-20

**Starting state:** `OPEN-FINDINGS.md` `24CONF-P6` (LOW) names seven zero-production-caller exports in
`api/grounding/` (six `...WithFallback` wrappers superseded by their `...DocScoped`/`...DocScopedReason`
twins, plus `PremisesCertified`) admitted to the frozen `gates/antipattern/g_a03_ledger_test.go` ledger on
a citation the finding argues is inaccurate. Row text: "**OPEN · BUILDER lane (delete) or D-item (keep)**."
The ledger file's own comment (read, not edited) at lines 151-153 says the same: "DELETION IS THE OTHER
HONEST DISPOSITION and stays open to the builder lane."

**Confirmed real, by grep, before touching anything:** `ChunkBacksClaimWithFallback`,
`WholeChunkBacksClaimWithFallback`, `ChunkEntailmentScoreWithFallback`,
`ChunkEntailmentScoreWithFallbackDocScoped`, `WholeChunkEntailmentScoreWithFallback`,
`WholeChunkEntailmentScoreWithFallbackDocScoped` have zero non-test, non-comment callers anywhere in the
product tree (`cmd/`, `services/`, `api/`, `core/`, `app/`) — only same-package `_test.go` files and prose
call/name them. `PremisesCertified` likewise has no production caller, but its own doc comment says so
**by design** ("NOT WIRED INTO ANY SERVING PATH... D1 itself... is unbuilt; this is the mechanical half of
its acceptance boundary, built first") — a deliberate ahead-of-consumer landing, not drift. **Did not touch
`PremisesCertified`** — the finding's dispute is about which `docs/04` rule the ledger cites to justify
keeping it, not about whether it should exist; that citation correction is prose in a file (`OPEN-FINDINGS.md`
row / the ledger's own comment) I don't own either way, not a code change.

**Also checked the ledger's own claim that `cmd/scd/attribute.go:326` "still names" the stale bare
`ChunkEntailmentScoreWithFallback` as the scorer, flagged there as "the builder's to correct":** read the
line — it already says `ChunkEntailmentScoreWithFallbackDocScopedReason`, the correct current name.
**Already fixed by a prior round; the ledger's comment describing it as outstanding is itself stale** — the
same ledger-drift shape the conformance auditor just named at `24CONF-P12` for a different row, one more
data point that this project's prose (comments and `OPEN-FINDINGS.md` rows both) lags shipped fixes by more
than one round on multiple independent threads right now. Not mine to edit (the ledger is `gates/`, the
finding row is Dave's).

**Why I did NOT delete the six functions this round, despite the green light in both the finding and the
ledger's own comment:** traced the consequence mechanically before acting. `gates/antipattern/
g_a03_ledger_test.go`'s `TestA03Ledger_TheStandingSetIsFrozen` is wired into `just tripwire` as its own
dedicated `obs` line (`justfile:332-334`, `--want 1`, `--teeth 'a03ledger-a-new-zero-caller-export'`),
**not** part of the permanently-FAIL A03 package baseline that the tripwire recipe otherwise skips — it is
scoped specifically so its own pass/fail tracks the ledger's accuracy every round. Deleting the six exports
removes them from the LIVE zero-caller set `TestA03_NoTestOnlyExports` computes, while the frozen
`a03Ledger` list (a `gates/` file, forbidden to this lane in its entirety) would still name them — a
mismatch this test is built to catch, and by its own doc comment (lines 24-27) **both directions are
deliberately RED**, "a REMOVED entry... STILL reds... a governance ledger that shrinks silently is the same
defect facing the other way." That is: my deletion would flip a currently-green tripwire line to red.

`scripts/hooks/guard-commit.sh` runs `just tripwire` as a hard `PreToolUse` gate on every `git commit` and
exits 2 (blocking) on any red — mechanically, not by discipline. A solo builder commit of the six deletions
would be blocked by my own session's hook. Worse: leaving the deletions **uncommitted** in the working tree
would not avoid this — `just tripwire` runs `go test` against whatever is on disk, so an uncommitted red
here would block the **next** commit attempt too, by any lane, including an unrelated one (the exact
"stranding" shape `CLAUDE.md`/this project's own history repeatedly flags, e.g. temp-mutant residue). This
is a two-hand fix, same shape as `D-9`'s gate-precedes-fix protocol but with the roles reversed (ledger
update follows the fix here, rather than preceding it) — I cannot write the `gates/antipattern` ledger
update myself, and committing the code half alone strands the tree. **Did not make the code change.**

**Recommended sequencing for whoever picks this up next** (reviewer lane, since it needs the `gates/` edit):
land the six-row removal from `a03Ledger` (with a discharge reason, same shape as the existing "DISCHARGED
2026-08-22: services/entail/Activate" entry already in that file) **in the same commit** as the six function
deletions from `api/grounding/support.go` plus their same-package test updates
(`api/grounding/entity_test.go` calls `ChunkEntailmentScoreWithFallbackDocScoped` at lines 273/277 and would
need that assertion removed or repointed at the `...Reason` variant) — no commit boundary where tripwire
sits red, exactly `D-9`'s bind. I did not stage the code half uncommitted for the same reason: an
uncommitted red here poisons every subsequent commit tree-wide until resolved, which is worse than leaving
the row open one more round.

**Verified the tree is unchanged and clean this round** (no edits made):
```
git status --porcelain              → only pre-existing OPEN-FINDINGS.md/DIGEST modifications, unrelated
sh scripts/citations.sh --check     → violations=0
sh scripts/lineage.sh --check       → violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
```

**No HOLES filed this round beyond what's recorded above** — the finding is real, correctly scoped by the
auditor, and the fix is known; it just isn't a one-lane commit. Also observed, not filed as a new finding
(not my pen): `24LINEAGE-P5` items (3)/(4)/(5), `24LINEAGE-P3`'s `DENY_SHORT` widening for MiniMax/Ling-
Ring/StepFun, and `24LINEAGE-P4`'s `G-LIN-a4` ring-allowlist fix are **already shipped and accepted**
(`0be4c8f99`/r163 for `G-LIN-a4`; the widened `DENY_SHORT` regex is live at `scripts/lineage.sh:89-91` today)
but their `OPEN-FINDINGS.md` rows still read as open/pre-fix — the same ledger-drift class `24CONF-P12`
names for `24LINEAGE-P6`, on at least three more rows. This is why this round found no fresh builder-lane
work: most of what looked open on first read had already landed.

**Files touched:** none. `gates/` untouched. No product code changed this round.
