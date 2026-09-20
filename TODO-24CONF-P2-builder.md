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

---

## Round 2 (green `G-CIT-l`, `24CONF-P11`) — builder, delegated, 2026-09-20

**Starting state:** `REVIEW-r167`'s handoff: `G-CIT-l` authored gate-first at `aef8f2c1c`
(`gates/citation-routing/g_cit_citation_routing_test.go`, `TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk`,
already committed, RED). `G-CIT-k` (Round 1 above) made the census's LEDGER read git-aware; `24CONF-P11`
(prover pass 181) measured the CITING walk — the `find "${root}" ...` three lines later in
`scripts/citations.sh` that discovers which files to scan — is still plain disk with zero git-awareness.
Three fixtured subtests: committed+clean (control, must keep working), untracked-only (direction A, false
positive, MED, measured live), staged-then-disk-reverted (direction B, false negative, HIGH, the one this
census exists to prevent).

**Built:** same fallback shape as `G-CIT-k`'s own fix. When `${root}` is a git working tree, the candidate
file list is `git -C "${root}" ls-files` (tracked + staged paths only — direction A's fix for free, since
an untracked file never appears there) filtered through the same extension/exclusion predicates the old
`find` used (walked extensions, `AUDIT-*`/`OPEN-FINDINGS*` exclusion, `.git`/`node_modules`/`.build`
pruning), then each surviving candidate's CONTENT is read out of the INDEX (`git show :<path>`) into a
scratch snapshot tree (`citations_snapdir`, cleaned up by the existing `EXIT INT TERM` trap alongside
`citations_tmpdir`) that mirrors the same relative layout — so a working-tree edit never re-staged
(direction B) is invisible to the scan and the staged content is what actually gets read. The final
`find`/`awk` pipeline then walks the snapshot dir (`walk_root`) instead of `${root}` directly when git is
present; `-v root="${walk_root}"` (only used by `awk` for `rel = substr(path, rootcut)`) changes
accordingly, while `-v control=` stays pointed at the real `${root}/gates/D0/g09_finding_routing_test.go`
(unaffected — that file is read directly regardless, not part of the citing walk's property). Falls back
to the original plain `find "${root}" ...` unchanged when `${root}` is not a git work tree (every other
arm's fixture).

**Verified:**
```
go test -tags gate -run TestGCITl -v ./gates/citation-routing/...        → 3/3 subtests PASS
go test -tags gate -count=1 ./gates/citation-routing/... -v              → 12/12 top-level tests green (a-l), zero regressions
sh scripts/citations.sh --check                                          → violations=0 (real repo, cited=347 resolving=342 known-unrouted=5)
sh scripts/lineage.sh --check                                            → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/       → ok
CGO_ENABLED=1 go build ./...                                             → clean
go vet -tags gate ./gates/citation-routing/...                           → clean
just tripwire                                                            → deterministic subset GREEN
```

**Not built — reviewer/gates territory:** `G-CIT-l`'s own CONTRACT §5 mutant (S5 item 10, recorded
owed-once-the-fix-exists, same discipline as `G-CIT-k`'s item 9). Did not touch `gates/`.

**No HOLES filed this round** — the fixtures measure exactly what `24CONF-P11` named, and the fix covers
both directions the finding's own text distinguished (direction A via `git ls-files` naturally excluding
untracked paths, direction B via reading index content instead of disk). One thing worth a future
reviewer's eye, not a hole in this fix: the git-aware walk now does one `git show` subprocess per
candidate file (real-tree count: a few hundred), which is measurably slower than a single `find` — not
observed to matter at this repo's size (whole `--check` still sub-second) but would be the first thing to
revisit if the walked tree grows an order of magnitude.

**Files touched:** `scripts/citations.sh` only. `gates/` untouched.
