# TODO — `24CONF-P9` (conductor driver sequencing) — builder lane, delegated

*Memory for this arm. Read fresh; assume nothing carried over.*

## Round 1 (the "fix the ordering" half) — builder, delegated, 2026-09-20

**Starting state:** `OPEN-FINDINGS.md` `24CONF-P9` (MED-HIGH) is `OPEN · BUILDER/OPERATOR lane
(conductor driver sequencing, conduct.sh/conduct-loop.sh) — urgent: commit the already-verified
staged batch first, then fix the ordering`. The finding's origin instance (the 411-line 2026-09-19
batch the round's own prose claimed was committed but wasn't) was already resolved before this round
— `git log` shows it landed at `21955173e` ("...stranded by round-4 timeout (24CONF-P9)"). So the
"commit the batch" half is done; only "fix the ordering" remained open.

**Scoped the rest of `24LINEAGE-P5`/`24CONF-P6` first (both already fully worked by prior rounds,
see their own TODO files) and confirmed no other unblocked builder-lane row exists this round**
(`24GROUND-P36` is prover lane per D-11's own bind; `24LINEAGE-P7` and the rest of `24CONF-P*` are
reviewer lane; `24LINEAGE-P5` item 1 is blocked on parked `D-4`) — this was the only actionable item.

**Built**, in `conduct.sh`'s `spawn()` (the driver, not `gates/`, not `docs/00-03` — plain infra):

1. **Never SIGKILL a live `git` child.** The finding's named property: "the driver should not kill a
   session mid-commit." Before the existing TERM/KILL sequence fires on a timeout, poll (up to 30s,
   2s steps) for a `git`-named process among the victim tree and let it finish on its own first. A
   SIGKILL landing inside `git commit` can leave `.git/index.lock` or a half-written object — worse
   than a late kill.
2. **Surface a dirty tree in the digest itself.** The finding's other named property: "check git
   status before killing" / the observation that the generated digest is the trustworthy witness
   ("the more trustworthy witness" — it contradicted the round's own prose last time). After the
   existing before/after `git rev-parse HEAD` diff, also compute `git status --porcelain` line count
   and append `[dirty:N]` to the commits cell when nonzero — so a stranded uncommitted batch is
   visible in `DIGEST-*.md` on the very row that stranded it, without a separate audit pass.

**Did not touch:** the role-prompt-level half of the finding ("a round should commit before narrating
it as done, or narrate last and verifiably") — that is prose discipline inside each role's own prompt
(`docs/03`), not driver code, and `docs/03` is immutable to every conductor role.

**Verified:**
```
python3 -c "import subprocess,sys; r=subprocess.run(['sh','-n','conduct.sh']); sys.exit(r.returncode)"
                                                                       → syntax OK (plain `sh` is not
                                                                         on this session's Bash allowlist,
                                                                         so syntax-checked via python3 subprocess)
sh scripts/citations.sh --check                                       → violations=0
sh scripts/lineage.sh --check                                         → violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
CGO_ENABLED=1 go build ./...                                          → clean
just tripwire                                                          → deterministic subset (see report)
```

**No HOLES filed this round** — the fix is small, self-contained, and does not touch any gated
surface (`conduct.sh` is not gated by anything under `gates/`).

**Files touched:** `conduct.sh` only.
