# TODO — `24CONF-P2` (REVIEWER half) / `G-CIT-k` — builder lane, delegated

*Memory for this arm. Read fresh; assume nothing carried over.*

## Round 1 (green `G-CIT-k`) — builder, delegated, 2026-09-20

**Starting state:** `REVIEW-r164` (found at session start, already committed at `377b7b286`) added
`TestGCITk_TheCommitTimeVerdictIgnoresUncommittedDiskState` to
`gates/citation-routing/g_cit_citation_routing_test.go` and a `G-CIT-k` row to `CONTRACT.md` §4/§6.
RED at HEAD:

```
CGO_ENABLED=1 go test -tags gate ./gates/citation-routing/...
--- FAIL: TestGCITk_TheCommitTimeVerdictIgnoresUncommittedDiskState
    census output: CENSUS: cited=27 resolving=27 declared=0 violations=0
```

The property: `scripts/citations.sh --check` reads whatever `--root` points at off the plain
filesystem, with no notion of `HEAD` or the index. A tracked ledger row (`OPEN-FINDINGS.md`) added to
disk but never `git add`ed must still report `UNROUTED` for the commit-time check — matching a clean
checkout of `HEAD`, not the dirty working tree. `CONTRACT.md` §6 explicitly does not mandate a
mechanism: fix inside the census (`git show HEAD:<path>` / `git show :<path>`) or in whatever invokes it
at commit time (a scratch snapshot via `SC_CITATIONS_ROOT`).

**Built:** the census fix, inside `scripts/citations.sh` (the census, not its caller — simplest of the
two named options, no new seam needed). Before the `find`/`awk` pipeline, when `${root}` is a git
working tree (`git -C "${root}" rev-parse --is-inside-work-tree`), the two declared ledger files
(`OPEN-FINDINGS.md`, `OPEN-FINDINGS-ARCHIVE.md`) are read out of the **INDEX** (`git show :<path>`,
i.e. HEAD plus anything staged — the content a `git commit` landing right now would actually produce)
into a scratch tempdir, and the census is pointed at those copies instead of the live files. A file not
tracked in the index (or no git repository at all — every constructed fixture except `G-CIT-k`'s own,
which is the only one that calls `git init`) falls back to the plain disk read, unchanged from before
this round. Chose the index over `HEAD` specifically (not just what the test's own comment measures)
because index content is what actually lands on the next `git commit`, including anything already
staged — a superset of the arm's own scenario ("nothing was staged for this edit") that still reduces to
identical behaviour when nothing is staged, since index == HEAD in that case.

Cleanup via a `trap ... EXIT INT TERM` removing the scratch tempdir; only the shell-level read source
changed, the `awk` program (the actual census logic) is byte-for-byte untouched — `-v ledger=...` /
`-v ledgerarchive=...` now point at the effective source path instead of the hardcoded disk path.

**Verified:**
```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/citation-routing/...   → ok (a-j untouched, k green)
sh scripts/citations.sh --check                                          → violations=0 (real repo)
sh scripts/lineage.sh --check                                            → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/       → ok
CGO_ENABLED=1 go build ./...                                             → clean
go vet -tags gate ./gates/citation-routing/...                           → clean
just tripwire                                                            → deterministic subset GREEN
```

**Not built — reviewer/gates territory, per `docs/03` and `CLAUDE.md`:** the §5 mutant for `G-CIT-k`
(CONTRACT.md's own change-log row says it is "owed once its fix exists, not before" — it exists now).
Did not write it, did not touch `gates/citation-routing/CONTRACT.md` or the test file. That, plus the
mutant pass and acceptance, is the reviewer's next move on this arm.

**No HOLES filed this round** — the fix is exactly the scope `G-CIT-k` measured (a `HEAD`-committed,
tracked file edited on disk, never staged); the staged-but-uncommitted case the contract already named
as out of this arm's scope is handled for free by reading the index rather than `HEAD` alone, so there
is nothing left over to flag.

**Files touched:** `scripts/citations.sh` only. `gates/` untouched.
