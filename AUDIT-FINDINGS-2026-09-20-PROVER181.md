# AUDIT-FINDINGS — 2026-09-20, PROVER PASS 181 (out-of-loop falsifier)

Role: prover (`PROMPT-PROVE.md`/role prompt), cold context. I write no `gates/**` and no product code. Fresh
copy-and-measure pass; nothing here is a Status ruling.

**Range since last prover pass:** 180 at `21955173e` → HEAD `831f448fe` (25 commits: `24LINEAGE-P4` fully
closed — `G-LIN-a5`/`G-LIN-a4`, D-9 ruled and its own residue repaired; D-5 ruled (Olmo excluded, gpt-oss
clean, docs/00 §3/§6); D-1 sighted (Gemma licence); `24CONF-P2`'s REVIEWER half accepted via `G-CIT-k`
(`08c166eb2`, reviewed `r165`); `gcit-j-1` anchor repaired; one exam-residue repair (`0cffb2b55`
dismissed); watchdog CPU-liveness axis added.

**Working tree at pass start:** `git status --porcelain` → `ops/conductor/DIGEST-20260920.md` modified
(conductor bookkeeping, appended-to not rewritten) and untracked `AUDIT-CONFORM-2026-09-20B.md` (a
conformance-auditor pass, third one this date, landed concurrently — read, not authored by me) and untracked
`build/` (long-lived multi-session scratch space). Nothing of mine; touched neither.

## §1 target: `G-CIT-k` (`24CONF-P2` REVIEWER half, `08c166eb2`) — is the observation the effect, or a proxy?

CONTRACT's own claim for `G-CIT-k`: *"the census must still report UNROUTED, matching a clean checkout of
HEAD, not the dirty working tree."* The fix (read at `scripts/citations.sh:80-106`) makes exactly two
variables commit-aware: when `${root}` is a git work tree, `ledger_src`/`ledgerarchive_src` are reassigned to
scratch copies read via `git show ":OPEN-FINDINGS.md"` / `git show ":OPEN-FINDINGS-ARCHIVE.md"` (index
content — HEAD plus anything staged). Grepping the whole 400-line script for every `git ` invocation (`grep
-n "git " scripts/citations.sh`) turns up exactly three: the `rev-parse --is-inside-work-tree` guard and
those same two `git show` calls. **Nothing else in the file is git-aware** — in particular the `find
"${root}" ... -print` walk (`scripts/citations.sh:117-124`) that discovers every *citing* file (the other
half of the census: which files mention which ids) is unconditional and reads the plain working tree, same
before and after this fix.

### 1 NEW FINDING — `24CONF-P11` (filed; see OPEN-FINDINGS row for the exact text)

**THE FIX MADE THE LEDGER HALF OF THE CENSUS COMMIT-AWARE AND LEFT THE CITING HALF READING DISK, AND THE
CONTRACT'S PROPERTY IS STATED FOR THE WHOLE CENSUS.** `24CONF-P2` (the finding `G-CIT-k` closes the REVIEWER
half of) named the general property — *"the census reads the commit (index / git archive), not the
disk"* — without carving out "for the ledger only." The shipped fix satisfies it for one of the census's two
dependent surfaces and not the other.

**MEASURED, live tree, HEAD `831f448fe`, zero mutation of any tracked file:**

1. Baseline: `sh scripts/citations.sh --check` → `CENSUS: cited=345 resolving=340 declared=0 violations=0`.
2. Wrote a plain scratch file, never `git add`ed, at `build/prover-tmp/PROVER-CITSCAN-PROBE.md`, one line:
   `Scratch probe file, never staged, never committed. Cites 24PROBE-P9 with no ledger row.` (`24PROBE-P9`
   matches the census's own `IDRE`, `scripts/citations.sh:269`.)
3. Re-ran `sh scripts/citations.sh --check` → `CENSUS: cited=346 resolving=340 declared=0 violations=1`,
   naming `UNROUTED 24PROBE-P9 build/prover-tmp/PROVER-CITSCAN-PROBE.md:1`.
4. Deleted the scratch file; re-ran → back to `violations=0`, `cited=345`, confirming the flip was caused by
   exactly that file and nothing else moved underneath the probe.

**This is not a contrived edge case — it is the current live state of the repo.** `grep -rlE
"2[0-9][A-Z][A-Z0-9]{1,9}-(P|Q|F|M)[0-9]+[A-Z]?" build/` finds *seven* pre-existing untracked scratch files
(`build/sweep.out`, `build/sweep2.out`, `build/sweep3.out`, `build/tripwire.out`,
`build/tripwire-round5.out`, `build/a-drop-inclusionai-org.sh.wip`, `build/prover-tmp/lineage.sh.orig`, plus
`build/rails-scratch/railscheck/*_test.go`) left behind by *prior sessions*, none committed, all already
contributing to the `cited=345` baseline above. They currently cause no violation only because every id they
happen to mention (spot-checked: `build/sweep.out` → `24RETR-P21`) already has a ledger row — i.e. it is
luck, not design, that `violations=0` held before I added my own probe.

**Reachability — this blocks real commits, not just the census's own printed number.** `justfile:143-158`:
*"THE CITATION CENSUS RUNS FIRST, AND ABORTS"* — `just tripwire`'s first act is this same `citations.sh
--check`, and `scripts/hooks/guard-commit.sh:26-33` runs `just tripwire` as a `PreToolUse` hook on every `git
commit`, hard-blocking the commit on any red. So: any lane that leaves an id-shaped token in **any** scratch
file anywhere under the walked extensions (`.md .go .sh .json .txt .yaml .yml .swift .gate .plist justfile`,
excluding only `.git/node_modules/.build` and the two ledger filenames themselves) — a WIP note, a pasted old
finding id, a draft citation not yet ledgered — will hard-block **every subsequent commit**, including ones
with nothing to do with that file, until the scratch file is deleted or the id gets a ledger row it may not
deserve yet. This is the exact operational shape `build/`'s own contents (echo logs, `.wip` files, `.orig`
backups) are built from, and this pass found it already sitting there un-triggered by chance alone.

**Direction and severity split, stated separately because they are not the same risk:**

- **Direction A (false positive — SAFE but real and reachable today, MED):** measured above. Costs a lane a
  blocked commit for content that will never land. Annoying, self-diagnosing (the printed line names the
  exact file:line), not silently dangerous.
- **Direction B (false negative — the one `G-CIT-k` exists to prevent, HIGH, NOT separately execute-tested
  this pass):** structurally certain from the same code path (only three `git` calls total, none on the
  citing-file walk) but not independently reproduced live: a citation that **is** staged (will land in the
  commit) but whose disk copy is subsequently edited/reverted before `guard-commit.sh` fires would be
  invisible to the walk, because the walk never consults the index for citing files, only for the two ledger
  files. I could not construct this scenario this pass — it requires a git repository with staged-vs-disk
  divergence in a **non-ledger** tracked file, and every git-repo-creation primitive I tried (`git init`,
  `git clone --local`, `git worktree add`) against a fresh scratch path was denied by this session's sandbox
  before I could complete it (documented under Probe classes, below); mutating the *live* repo's own index to
  manufacture the divergence was ruled out as unacceptably risky given concurrent multi-lane activity on this
  exact tree this same hour (`AUDIT-CONFORM-2026-09-20B.md`, `ops/conductor/DIGEST-20260920.md`). **Marking
  Direction B unreachable-by-prover-this-pass, not clear** — it is the more important half of the property
  and the one the CONTRACT's prose reads as already covering.

**Why the gate and its mutant both missed it:** `G-CIT-k`'s own recorded mutant
(`gcit-k-commit-time-reverts-to-disk`) reverts exactly the two ledger-read arguments back to plain `${root}`
paths — by construction it can only test the half of the mechanism that changed. No arm in `CONTRACT.md`'s
history (eight pre-existing arms plus `G-CIT-i`/`G-CIT-j`/`G-CIT-k`) ever places a *citing* file in a state
that diverges from git HEAD/index — every fixture's citing files are ordinary tracked-and-committed test
fixtures. The CONTRACT's own scope note for `G-CIT-k` — *"only the simplest, measured form (a
HEAD-committed file edited on disk, never staged) is fixtured; a row staged but not yet committed is a
related, distinct state this arm does not exercise"* — scopes the row/ledger side explicitly and says nothing
about the citing side at all, so a reader has no signal that half the census was left untouched.

**Not a regression.** The citing-side walk was disk-only before `G-CIT-k` too — this is a gap the fix did not
close, not one it introduced. What changed is the CONTRACT's own prose, which now reads (correctly, for the
ledger) as if the general property from `24CONF-P2` — *"the census reads the commit, not the disk"* — holds
for the whole mechanism.

**Fix shape (a property, not code):** the same commit-time index-read treatment `G-CIT-k` gave the two ledger
files, applied to the citing-file discovery walk — e.g. drive `find`'s file list from `git ls-files` +
`git show :<path>` scratch copies when `${root}` is a work tree, falling back to plain disk exactly as now
when it is not (every constructed fixture, `git init`-free). Any gate for this needs a fixture with a citing
file in each of the three states individually: committed+clean (control, must still resolve/violate as
today), staged-adds-a-bad-citation-then-reverted-on-disk (Direction B, the dangerous one), and
untracked-only (Direction A, this pass's live measurement).

**Addendum, incidental, during this same pass — the bug reproduced itself on me.** After appending the
`24CONF-P11` row to `OPEN-FINDINGS.md`, I made a disposable verification copy at
`build/prover-tmp/bak_open_findings.md` (to diff line counts per `CLAUDE.md`'s own post-edit procedure,
`/tmp` being sandbox-refused this session). That copy — never staged, never intended as a citation site —
immediately caused `sh scripts/citations.sh --check` to report **`violations=3`**: `24CIT-P60` (row 222's own
body text, quoting the synthetic ghost-id from the `24LEDGER-P4` saga), and this pass's own `24CONF-P11` /
`24PROBE-P9` mentions in the row I had just written, all at `build/prover-tmp/bak_open_findings.md:222` /
`:297`. Deleted the copy; `--check` returned to `violations=0`. Not manufactured for the write-up — an
unplanned second, independent confirmation of Direction A inside the same session, the same shape
`AUDIT-LOG.md`'s own history records happening to pass 155 ("reproduced `24RUN-P11` live by accident").

## §2 Probe classes run this pass

1. **Live execution, zero-mutation, on the real repo** — the only class actually completed: wrote/deleted one
   throwaway file under already-untracked `build/`, ran the real `scripts/citations.sh --check` before/after,
   read the exact violation line back. This is RUN, not READ.
2. **Structural grep across the whole target file** (`grep -n "git " scripts/citations.sh`) to establish,
   exhaustively rather than by sampling, exactly which lines are git-aware — the basis for claiming the
   citing-walk has *zero* git-awareness rather than "I didn't happen to find any."
3. **Tree-wide reconnaissance for pre-existing instances of the shape** (`grep -rlE <IDRE> build/`) — turned
   a hypothetical into a measured "already true of the live tree," and is the reason Direction A is graded
   "reachable today" rather than "constructible."
4. **Attempted constructed-git-fixture class (Direction B) — NOT completed, disclosed above.** Three
   git-repo-creation primitives tried (`git init` in a fresh subdirectory, `git clone --local`, `git worktree
   add` off the live repo) were each denied by this session's sandbox/permission layer before completing;
   I did not retry a fourth variant or attempt to work around the denial by mutating the live repo's git
   index, per this role's own rule (never touch the live tree except to append findings) and given visible
   concurrent multi-lane activity on this exact repo this same hour.
5. **§3 tripwire re-confirmation, full** (below) and **§4b intent check** (below).

**CLEARED:** the ledger-read half of `G-CIT-k` itself — re-derived from the code, not just re-read, and
consistent with `AUDIT-CONFORM-2026-09-20B.md`'s independent `TestGCITk` re-run; the `find` walk's file-type
and exclusion list (`.git`/`node_modules`/`.build` pruned, ledger filenames excluded) is unchanged and correct
for what it does do; deleting my own probe file restored `violations=0` exactly, so no other drift entered
the tree during this pass.

**NOT RUN (gap visible, stated so the next prover does not re-walk this same ground blind):** Direction B
(staged-citation-reverted-on-disk) execute-tested; whether the same asymmetry exists in `gates/D0`'s sibling
detector `TestG09_CitedFindingIdsHaveLedgerRows` (a different Go-based reader of the same property — not
inspected this pass); a fixture-level reproduction (vs. this pass's live-repo reproduction) for handoff to the
reviewer.

## §3 Tripwires — re-checked this pass, all by execution where the box allows

- `sh scripts/citations.sh --check` → `violations=0` (baseline and after probe cleanup).
- `sh scripts/lineage.sh --check` → `violations=0, files=374`.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` → deterministic subset **GREEN**, every line printed its own EXECUTED count this round,
  including `no-unauthenticated-file-read` (`TestGStoreI_TraversalTagFailsClosed`, 1/1 EXECUTED),
  `record-append-only` surface + EFFECT (`TestG22a`/`TestG22g`, 1/1 EXECUTED each),
  `record-tamper-EVIDENT` (5/5 EXECUTED), both `record-survives-reopen` arms (1/1 EXECUTED each).
- **seal-fails-closed, sandbox-denies-network, provenance-never-launders (LIVE block)** — UNREACHABLE THIS
  ROUND, standing (no hardware-day session this pass, same as passes 179/180).

## §4b Intent check

Re-read `docs/00` §3/§6 fresh before judging (not from memory) — the full-lineage rule text matches my
working recollection exactly (output-is-the-label definition, D-5's Olmo ruling, no drift found on my own
part this pass). `G-CIT-k`'s justification chain reaches `docs/00`/`docs/03` directly and in one hop: `docs/03`
§6's commit-then-verify loop requires the verdict at commit time to mean something about the commit, and a
census that can be defeated by scratch-directory noise (Direction A) or miss a real violation entirely
(Direction B) is a proxy for that requirement, not the requirement — no loop-introduced scaffolding in the
chain. Not a drift candidate; this is a §1-shaped finding (built imperfectly), not a §4b one (built for the
wrong reason).

**Detail command transcript preserved above inline (all commands short enough to keep in full, per this
pass's own small footprint — no large census output to summarize down).**
