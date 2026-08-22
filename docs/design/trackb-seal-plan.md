# TRACKB-SEAL — the structural plan (channel map, not a finding list)

**Status:** planning artifact, 2026-08-16 (operator + Claude, attended). First-cut — each channel's
boundary is refined when that channel is tackled. Supersedes nothing; it *organises* the 24SPILL/24STAGE
family (P1-P50 + P1-P10) so the family is executed by boundary, not by whack-a-mole.

## Why this exists

The family is ~60 findings because it was fought one gate at a time: fix a channel, the prover finds the
next construction on the same channel; fix that, it finds a third. Promoting the whole family to Track B was
the recognition that the loop's one-at-a-time cadence is what *generates* the findings. The fix is to close
each channel with a **structural boundary** — an enforced invariant that makes the whole class unreachable —
and verify the boundary, not the instances.

The invariant TRACKB-SEAL must establish (BUILD-QUEUE): **everything mission-derived is either inside the
seal or never written durably, and zeroize reaches all of it.** Six channels violate it in different ways.

## The six channels

### C1 - Staging corpus (24STAGE P1-P10)
The ingested corpus is `os.Rename`d to a plaintext `corpus.db` on the durable volume — a FOURTH home the
crypto-shred's three halves never named; survives a clean `<nil>` shred.
- **Boundary:** the staging corpus is a first-class crypto-shred half — provisioning cannot land plaintext
  durably that zeroize does not reach; the shred's containment is symlink/hardlink-proof, race-free, and
  performed by *every* caller (not one of six).
- **Status:** heavily worked (`services/knowledge/staging_shred.go`); open holes P6 (containment lives in
  one of six callers), P7/P8 (`O_NOFOLLOW` binds only the final path component), P9/P10 (check-then-use race
  in the absent-directory arm).

### C2 - Operator-facing error strings (24SPILL P4, P7, P8, P9, P43, P46, P47)
SQLite / host diagnostics carry corpus bytes to the operator verbatim.
- **Boundary:** a single redaction seam — the operator never reads a database engine's or host's diagnostic;
  the seam *replaces* (never appends) engine text, and covers every call site and every sentence form.
- **Status:** seam exists (`withheldEngineWords`); open holes are coverage — call sites (`Store.Append` P43,
  `OpenSealed` P47), the sentence axis P46, and P48 (a replacement is itself a destruction the gate can't see).

### C3 - The target.log (24SPILL P1, P2, P3, P6)
`b49` made superd write the supervised child's stdout to a durable, unbounded `target.log` — and *arriving
is the harm* (P1): corpus bytes on the durable volume, unbounded, surviving zeroize.
- **Boundary:** the child's output is never written durably. superd discards it (as it did pre-`b49`) or the
  sink is inside the seal, bounded, and zeroize-reachable. The simplest correct boundary is: no durable log.
- **Status:** the whole channel is a `b49` regression — the boundary is a *removal*, likely the cleanest C.

### C4 - Off-box egress (24SPILL P10-P17)
The appliance POSTs the mission prompt off-box — redirects, proxy env, and *six* outbound clients across Go,
Python (`urllib` chooses the socket), and a vendored `ollama` binary.
- **Boundary:** the **proven sandbox is the structural closer** — network denied by enforcement (verified
  2026-08-16) means no client, in any language, can exfil from the sealed/serving side. The one path that
  legitimately needs network is provisioning ("briefly online"); it uses a single pinned egress (one
  endpoint, no redirect, no proxy) and nothing else on the box may open a socket.
- **Status:** endpoint-pinning partially done (`endpoint.go`) but leaky per-client (P10-P17). The high-
  leverage move is to make the **sandbox** the boundary (deny-by-enforcement) rather than chase each client.

### C5 - Compute-job output (24SPILL P18-P23)
Model-generated code's output is made permanently indestructible (`chmod`, hardlink, `mkfifo`), breaking
zeroize with one allowed syscall.
- **Boundary:** the compute root is a directory the *product owns* (only writer = sandboxed model code), so
  it is rendered clean **unconditionally** — a fail-safe triggered by a *presence*, never by an *absence*
  ("could-not-look" is an adversary move here, not the operator's data). This is the `treeOwnership`
  distinction already in `staging_shred.go`.
- **Status:** worked (treeOwnership); open holes P18-P23 are the completeness of "unconditional."

### C6 - Seal integrity / attestation (24SPILL P24-P32, P38, P40-P50)
The seal certifies the wrong thing: schema not content (P38), the content table not the index the box cites
through (P30/P31), rollback accepted silently (P27), an absent store opens cold instead of refusing (P24).
- **Boundary:** the seal attests the **full cited ground truth** the box actually reads — content, FTS
  index/shadow, and structure — anchored on attested (not attacker-chosen) declarations; monotonic (no
  rollback); an absent/tampered store refuses rather than opens cold.
- **Status:** the deepest and most open channel (many *starred*). The attestation keeps certifying one layer
  above where the box actually reads.

## Leverage from what's already proven

- **The sandbox (C4)** — network-denied-by-enforcement is *verified on the box* (2026-08-16). C4 should be
  closed by making the sandbox the boundary, not by hardening six clients. This is the cheapest structural win.
- **SE-custody-as-default (C1, C5)** — crypto-shred is now "delete the SE key + wrapped-DEK blob," clean and
  independent of scd; the staging/compute shreds compose under it.
- **The recovery shell (24ZERO-P4 -> L5.6)** — the always-reachable destruct that C1/C5's shreds ultimately
  answer to; their zeroize-reachability requirement is L5.6's to guarantee.

## Recommended sequence

1. **C3 (target.log)** — the boundary is a removal (undo the `b49` regression); cleanest, lowest-risk, real
   plaintext off the durable volume immediately. Good first cut to re-establish momentum on the family.
2. **C4 (off-box)** — convert to the sandbox-as-boundary; high leverage, builds on proven work.
3. **C1 + C5 (staging + compute)** — the two shred channels; share `staging_shred.go` and the treeOwnership
   model, so close them together.
4. **C2 (error strings)** — the redaction seam's coverage; mechanical once framed as "replace, all sites."
5. **C6 (seal attestation)** — deepest; do last, with the most care, as its own arc.

Each channel is gate-first (author the RED gate over the *boundary*, then green it), and each closes its
finding rows when the boundary — not the instance — is proven. This is a multi-session arc, not one sitting;
the value of this doc is that the next session (or a re-pointed loop scoped to one channel) starts with the
map instead of the morass.

## Update 2026-08-16 — C2 + C3 unify around the opaque wall; the wall is DONE

Reading the code (not just the finding subjects) corrected two things in the first cut:

- **C3 is not a clean removal.** superd's `target.log` capture is deliberate (24OPLOG-P1: with no terminal
  and superd's own fd 2 = `/dev/null` under launchd, discarding scd's output means the operator never learns
  why the box died — removal was explicitly considered and rejected). The defect is that scd emits CORPUS
  bytes into it. So **C3 is the same root as C2** — corpus-derived bytes escaping into a diagnostic (durable
  manifestation = `target.log`; operator-facing = error strings). Treat them as ONE channel: the
  **corpus-free-diagnostics** boundary.
- **That boundary has two sub-parts: the WALL and the PERIMETER.**
  - The **WALL** (`core/opaque`) — a mission-derived string in a CLOSURE, unprintable by construction
    (reflection sees a code pointer + an HMAC handle). **VERIFIED DONE 2026-08-16:** 24SPILL-P5 closed —
    re-measured 0 leaks across its 7 named routes, and `gates/opaque` implements the exact
    `{verb} × {container} × {exported, UNEXPORTED}` matrix P5 specified, green.
  - The **PERIMETER** — WHAT gets wrapped — is the live work: host reply bytes not wrapped (24SPILL-P11/P13),
    call-site coverage (P43 `Store.Append`, P47 `OpenSealed`), the sentence axis (P46), replacement-as-
    destruction (P48). The wall is only as good as the perimeter that decides what passes behind it.

Revised next cut for this channel: audit the PERIMETER — every producer of an operator- or durable-facing
diagnostic that can carry corpus (scd's fd 1/2, the ollama clients, `Store.Append`) wraps mission-derived
substrings in `opaque.Ref` before they reach a render. The wall holds; the work is making everything that
should be behind it actually be behind it.

## Update 2026-08-16 (evening) — verification pass complete: the family is 81% stale

The whole 24SPILL/24STAGE family was re-measured against HEAD (loop-assisted prover re-measurement via
`verify.sh` + `VERIFY-SPILL-STAGE.md`, with operator adjudication; full evidence trail in `VERIFY-REPORT.md`).
**Result: 43 of 54 closed as stale-fixed** — the fixes had landed and were gated *with teeth* (each close
carries a mutant that reproduces the finding's exact historical leak), held open only under the 2026-08-02
close-together consolidation. This reframes TRACKB-SEAL from a 53-finding wall to a short, mostly-non-blocking
punch-list.

### The real remaining work (11 open)

- **24STAGE-P10 (HIGH — the one capture-survival hole).** ENOENT-arm shred TOCTOU: on the directory-absent
  arm `shredFile` hands a bare unpinned target, so an absent-then-symlink race lets destruction write/unlink
  OUTSIDE the pointed dir. `G-STG-w` deliberately excludes this (atomic-swap fixture). **The single finding in
  the whole family that is a live "mission survives a captured box" hole. Fix this first.**
- **24SPILL-P50 (severity TBD).** `ReopenUnsealed` swaps in a new served store but never closes the replaced
  one (main.go:775, every `/v1/provision/ingest`). Needs a severity call — fd/connection leak (LOW) vs the
  prior mission's unsealed working state surviving a re-provision (higher).
- **C2/C3 diagnostic (MED, not capture): 24SPILL-P46/P47** — SQLite sentence-axis: `withheldEngineWords`'
  discriminator samples 4 sentences; others leak. Structural fix: withhold by engine-error TYPE.
- **Seal error-handling (MED): 24SPILL-P41/P42/P48** — tmp-ciphertext cleanup, unhandled `ReadWhole` error
  arms, a recover-limb sequencing gap. Completeness, not a plaintext hole.
- **Warrant integrity (MED): 24SPILL-P44** — the §6.1 readback coverage census overstates its 130/130 100%.
- **Lower: 24SPILL-P45** (empty-corpus vs empty-file, LOW availability), **24SPILL-P49** (withholding
  replacement sentence over-claims a cause — truthfulness), **24SPILL-P2** (unbounded log; content already
  withheld by P1, so disk-hygiene not a spill — deferred).

### Channel status after verification

- **C1 Staging** — closed except **24STAGE-P10** (the ENOENT race). The one live capture hole.
- **C2/C3 Corpus-free diagnostics** — wall DONE (P5); SQLite sentence-axis (**P46/P47**) the only frontier.
- **C3 target.log** — content withheld (P1 closed); **P2** (unbounded) deferred, now disk-hygiene.
- **C4 Off-box egress** — CLOSED (every client pinned or removed; P10-P17 all stale-fixed).
- **C5 Compute-job output** — CLOSED (P18-P23 all stale-fixed).
- **C6 Seal attestation** — almost entirely CLOSED (P24-P40 stale-fixed); the residue is seal error-handling
  completeness (**P41/P42/P48**), the coverage warrant (**P44**), and honesty (**P49**) — none a capture hole.

### Revised sequence (replaces the first-cut sequence above)

1. **24STAGE-P10** — the one capture-survival hole; fix first, gate-first, and close `G-STG-w`'s blind spot.
2. **24SPILL-P50** — size the store-close leak; fix or defer with a severity call.
3. The MED punch-list — P46/P47 (type-based engine-error withholding), P41/P42/P48 (seal error-handling),
   P44 (census warrant). None demo-blocking; batch as convenient or hand to the loop.
4. Defer P45/P49/P2 (LOW/honesty/disk-hygiene) unless a demo surfaces them.

**Bottom line: the biggest-looking blocker in the product is mostly solved.** One HIGH race stands between the
seal and "trustworthy enough to demo"; the rest is hardening. (The `verify.sh` + `VERIFY-SPILL-STAGE.md`
harness is reusable for any future consolidated finding-family that needs re-measurement.)

## Update 2026-08-16 (later) — 24STAGE-P10 FIXED, the lone capture hole is closed

The one HIGH capture-survival hole is fixed and gated. `shredFile`'s ENOENT arm now opens NOTHING (returns
`nil` — nothing to destroy — when the pointed-at directory is absent), eliminating the bare-open that an
appearing intermediate symlink could redirect. Gate `G-STG-x` (obligation 18, CONTRACT §17): GREEN with the
fix, RED under a mutant restoring the bare open (operator artefact outside the tree unlinked at attempt 17),
non-vacuous. **The seal now has no known live "mission survives a captured box" hole** — the remaining
SPILL/STAGE open items (P50 store-close, P46/P47 diagnostic, P41/P42/P48 seal-errhandling, P44 warrant, P45/
P49/P2 low) are hardening, none a capture hole.

## Update 2026-08-16 (later still) — 24SPILL-P50 FIXED (severity resolved LOW-MED)

`ReopenUnsealed` now closes the store it replaces (best-effort, after the record carry), mirroring the sealed
path — the DB connection + WAL no longer leak per re-provision. Severity resolved: a resource leak + caller-
contract mismatch, NOT a capture hole (the unsealed path is plaintext-on-disk by design, so the leaked fd adds
no plaintext survival). Verified green: gates/provision-reopen, gates/sealed-exit-seam (seam still covers all
returns), and a focused close test. Remaining SPILL/STAGE open items are all MED/LOW hardening: P46/P47
(diagnostic sentence-axis), P41/P42/P48 (seal error-handling), P44 (census warrant), P45/P49/P2 (low). Note
for reconciliation: the zz_p43/p48 prover PROBE tests in services/knowledge fail under raw `go test` — they
demonstrate the open P46/P48 census-gap findings; one is named p43 though 24SPILL-P43 is closed, worth a check
(likely a stale prover artifact vs a class residual).
