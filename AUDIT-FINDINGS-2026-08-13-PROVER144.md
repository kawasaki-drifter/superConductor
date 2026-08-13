# PROVER PASS 144 — out-of-loop falsifier

**HEAD:** `b35f70d4` (reviewer round 5, `REVIEW-r113`).
**Delta since my last row (pass 143, `7854915d`):** exactly ONE commit — `b35f70d4` "gates: reviewer pass
(round 5)". **GATES-ONLY.** `git diff adc6dd98..HEAD --name-only | grep '\.go$' | grep -v '^gates/'` = EMPTY.
The commit accepts `24SBOX-P4` / `G-SWT` by writing the two owed mutants + the acceptance doc. The product
code it certifies (the `ps` pin in `services/sandbox/sandbox.go`, built at `35e33c86`) I already audited
SOUND in pass 143 — this pass audits the reviewer's MUTANTS, not the pin.

**Toolchain:** go1.26.4 darwin/arm64; genuine `/usr/bin/sandbox-exec` (SIP), `/opt/homebrew/bin/python3`,
`/bin/ps` present; `just` present; livegate ran. Throwaway clone `/tmp/pv-r5` at HEAD, torn down (`git status
--porcelain` empty at teardown). Live tree carries only this file and the `AUDIT-LOG.md` row. **ALL VERDICTS
RUN.**

## §1 — falsify the accepted delta by execution

The delta adds two mutants to `gates/sandbox-owns-its-watchdog-tool/mutants/`. My job: are they SOUND BY RUN
(teeth, green-before), and is the gate's RED **right-reason**, not a proxy?

**Baseline (green-before), measured on the box:**
```
go test -tags 'gate livegate' -run 'TestGSWT' ./gates/sandbox-owns-its-watchdog-tool/  →  ok 0.633s
```

**Mutant pass, measured on the box (`--apply-live`, because G-SWT is `//go:build gate && livegate`):**
```
g-swt-a-revert-to-bare-ps.sh:     RED  (TestGSWTa_SubstitutedPsDoesNotDefeatTheRSSWatchdog; GREEN before)
g-swt-b-disable-rss-watchdog.sh:  RED  (TestGSWTb_GenuinePsOOMKills_control;               GREEN before)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   EXIT 0

--verify-coverage:  all 2 mutant(s) still apply; all gates have a recorded mutant that still applies.  EXIT 0
tree clean after every pass.
```

Both mutants reproduce the review's verbatim result — confirmed by RUN, not by trusting `REVIEW-r113`.

**RIGHT-REASON check (the prover move the reviewer's re-run does not supply).** Read the gate test
(`g_swt_owns_its_watchdog_tool_test.go`). It is a genuine **configuration differential**, not an asserted
proxy: the finding arm prepends a dir holding a decoy `ps` (an executable emitting one bogus row `99999 4` —
a pgid that can never match the run's real process group) to the real PATH, constructs `NewRunner` AFTER, and
runs a sustained ~400 MB hold against a 100 MB cap. It PASSES iff `Outcome==OOM` **or** `NewRunner` refuses.
- Under the pinned code, `rssKB` reads `/bin/ps` absolute — the decoy is never seen — so the OOM watchdog
  fires → PASS.
- Under mutant-a (revert ONLY `rssKB` to bare-name `exec.Command("ps",…)`, guard left intact), the watchdog
  forks the decoy, the per-pgid RSS sum is 0, the OOM kill never fires, the hold completes `ok` → RED. The
  RED is caused by the decoy poisoning the process table — the exact effect the finding names — verified live.
- Mutant-b (raise the OOM threshold by `1<<40` KB so the comparison at `sandbox.go:371` never fires) reds the
  CONTROL arm — proving its `oom` assertion is a live enforcement check, not a rubber stamp (the r107
  `--verify-coverage` lesson, executed).

The load-bearing site is `rssKB`, not the `NewRunner` `os.Stat(psBinary)` guard (the guard passes because the
real `/bin/ps` still exists and never sees the decoy earlier on PATH) — the builder's bite-check, re-confirmed
here by mutant-a touching ONLY the `rssKB` call and going RED.

**Verdict: the two mutants are SOUND BY RUN; the gate observes the EFFECT (a poisoned process table defeats
the cap), not a proxy. No product code changed. NO NEW FINDING from §1.**

## §3 — tripwires, re-executed this pass (regress silently, not tied to acceptance)

This box has the full toolchain, so several LIVE tripwires that pass 143 could only run partially were RUN:

- **#2 sandbox-denies-network (LIVE, by enforcement):** `TestG12a_NetworkDeniedByEnforcement` **ok 0.293s** —
  GREEN. (This is the very property `G-SWT`'s watchdog half backstops.)
- **#3 provenance-never-launders / tier (LIVE):** `TestG13e` **ok 2.194s** — GREEN.
- **#4 record append-only & #5 no-unauth-read:** deterministic subset via `just tripwire` **exit 0**, every
  index line printed its own OBSERVED count (teeth named, not vacuous).
- **#1 seal-fails-closed — PARTIALLY REACHED THIS PASS, a genuine improvement over 7+ stale rounds.** A valid
  codesigning identity is present (`Apple Development: dave@davehill.org`); despite the console screen being
  LOCKED (`CGSSessionScreenIsLocked=true`), `codesign --force --sign <identity> /tmp/l23.test` SUCCEEDED
  (rc 0 — the key was reachable). Running `TestG_L23[abcd]_`:
  - `TestG_L23a_SoftwareKeyRefused` — **PASS** (software P-256 wrapping key REFUSED, not SE-resident). The
    fail-closed-on-a-software-key half of the seal tripwire is PROVEN BY RUN this pass.
  - `TestG_L23b_SESealRoundTrip`, `TestG_L23c_TamperFailsClosed`, `TestG_L23d_CryptoShred` — **SKIP**: "SE
    unavailable (unsigned/unentitled/non-Apple-Silicon)". Signing alone is insufficient; the SE round-trip
    needs the Secure-Enclave / keychain-access-group ENTITLEMENT, which ad-hoc test-binary signing does not
    confer.
  - **So the CORE tripwire property — `TestG_L23c` tamper-fails-closed — remains UNREACHABLE-BY-PROVER.** Last
    genuinely proven 4/4 (SE-resident) on 2026-07-28 (`a508f00`); last live seal per the arc's notes = pass
    138. **This is itself the §3-named staleness finding, re-surfaced for Dave: a load-bearing at-rest
    property no automated pass can fully see needs a periodic human-present, screen-UNLOCKED, PROPERLY
    ENTITLED codesigned run.** New signal this pass: codesign works even when locked, so the blocker is the
    ENTITLEMENT, not (only) the screen lock — a `TestG_L23b/c/d` run needs the binary signed with the SE
    entitlement, not merely an identity.

## §4b — intent self-check (re-read `docs/00` from the FILE)

Re-read `docs/00-PRODUCT.md` §3 from the file first. My working summary matches it (fail-closed compute,
tier-bound-to-weights, structural grounding, injection-always-on, provenance-never-launders, crypto-shred
under one SE-wrapped DEK, bounded self-healing, no hand-maintained status ledger). **No prover self-drift.**

`24SBOX-P4` (own the watchdog's `ps` tool absolute so a decoy cannot silently unenforce `MaxRSSKB`) reaches
the `docs/00` §3 "fail-closed compute; the RSS/OOM cap is a containment mechanism" invariant DIRECTLY —
intent-CONVERGENT, the design's own rule applied one seam further, NOT loop-introduced. **No OPERATOR-lane
drift question.**

Recorded, examined, dismissed as drift: the launchd-domain-PATH-pin (the environmental root cause) is now
deferred across THREE findings (`24SBOX-P3` sandbox-exec, `24PROV-P7` interpreter, `24SBOX-P4` ps) as a
packaging/`Anchors.swift` property. This is convergent defence-in-depth — each Go pin makes the box
fail-closed regardless of the daemon's ambient PATH — and each finding's fix-shape section records the
deferral explicitly. It is not a drift candidate and not a §1 defect. (Minor ledger observation, not raised as
a finding: the launchd-PATH-pin has no single consolidating OPEN row; it lives only in the fix-shape prose of
P3/P7/P4. Left to Dave's judgement — surfacing it here rather than manufacturing a row.)

## Probe classes run this pass

- mutant-teeth verification BY RUN (both mutants RED, green-before, `--verify-coverage`)
- gate right-reason / effect-vs-proxy (read the gate test; confirmed the decoy-PATH differential is a genuine
  measured effect, not an asserted proxy)
- ledger-completeness (checked `24SWEEP-P4` and the launchd-PATH-pin deferral are tracked)
- tripwire re-execution (2 LIVE green by run; deterministic subset green; seal software-key-refusal PROVEN,
  SE halves SKIP)
- §4b intent self-check (re-read `docs/00` from file)

**NOT run, named so the gap is visible:** no product probe (no product delta — gates-only); no fresh
sandbox-escape probe beyond the accepted gate's differential; no ingestion/corpus probe; no loopback-API
surface sweep; SE-entitled seal round-trip (`L23b/c/d`) not reachable without the SE entitlement.

## Cleared (recorded so the next pass does not re-run blind)

- C1: mutant-a's RED is caused by the DECOY, not an incidental path — confirmed by the control arm (mutant-b)
  and by reading the gate's differential.
- C2: the mutants leave a COMPILING program (the reviewer's own first-attempt trap; mutant-b neuters the
  decision, not a live variable) — `--apply-live` exit 0, no runner error.
- C3: tree clean after every mutant pass (no live mutation left behind).

## Bottom line

Gates-only delta. Both owed `G-SWT` mutants SOUND BY RUN, gate observes the effect not a proxy, zero product
change. **NO NEW FINDING.** Tripwires: #2/#3 LIVE GREEN by run, #4/#5 deterministic GREEN, #1 seal
software-key-refusal PROVEN by run this pass (better than 7+ stale rounds) but SE tamper-fails-closed remains
UNREACHABLE-BY-PROVER pending an SE-ENTITLED signed run (the blocker is the entitlement, newly established this
pass — codesign itself works while locked). No prover self-drift; `24SBOX-P4` is intent-convergent.
`24SBOX-P4`/`G-SWT` stands DONE; `24SWEEP-P4` and the P3/P7 arc stand OPEN, awaiting Dave.
