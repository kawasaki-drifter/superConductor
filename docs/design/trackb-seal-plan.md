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
