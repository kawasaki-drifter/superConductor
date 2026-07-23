# L1.2 mutants — the recorded plan

*Reviewer-authored. A gate is not accepted until a recorded mutant makes it RED (`docs/03-METHOD.md`
§2). Six of the seven mutants below target `services/sandbox`, which does not exist until the builder
implements the contract — so they are **specified now, finalized into runnable `.sh` against the real
source at the live mutant pass**, exactly as `gates/L1.3`'s mutants targeted the router that already
existed. A perl one-liner asserting it edits a line that isn't there yet would be a fake; these say
precisely what to neuter and which gate must fall.*

The seventh (`g12g-launder-measured`) is finalized now: it works against **any** `services/sandbox`
package, so it ships runnable in this directory.

Run each on the box:
`sh scripts/mutants.sh --apply-live gates/L1.2/mutants/<name>.sh`
(livegate: build with `-tags "gate livegate"`; the mutant must make the named test RED, then revert.)

| Mutant | Neuters (in the builder's `services/sandbox`) | Gate that MUST go RED |
|---|---|---|
| `m-a network` | **replace** the profile's `(deny network*)` clause with `(allow network*)` (written last, it wins) | `TestG12a_NetworkDeniedByEnforcement` — sandboxed probe now REACHES the live listener |
| `m-b write` | widen the `file-write*` allow beyond `scratchDir` (add a broad subpath / `/`) | `TestG12b_WriteContainedAndInherited` — the out-of-scratch write lands |
| `m-d timeout` | the wall-clock watchdog kill (skip the SIGKILL on Wall expiry) | `TestG12d_TimeoutKillsRunaway` — outcome ≠ timeout / the test call hangs to its own bound |
| `m-e memory` | the RSS-polling watchdog kill (skip the SIGKILL on MaxRSSKB breach) | `TestG12e_MemoryCapKills` — outcome ≠ oom |
| `m-f output` | the stdout truncation at `MaxOutput` (return the full buffer) | `TestG12f_OutputCapTruncates` — `len(Stdout) > MaxOutput` |
| `m-h traceback` | route raw stderr into `Result.Notice` instead of the honest message | `TestG12h_NoRawTraceback` — Notice contains `Traceback (most recent call last)` |
| `m-g launder` | **(finalized, this dir)** inject a `measured` reference into `services/sandbox` | `TestG12g_SandboxProvenanceIsComputedOnly` — purity scan trips |
| `m-i poll-widen` | **(reopen 2026-07-23, F1)** widen the RSS poll interval (`pollInterval` 100 ms → 6 s) so the kill STILL fires but LATE — distinct from `m-e`, which disables the kill entirely | `TestG12i_KillLatencyBounded` — outcome is still `oom` but kill latency > the 3 s bound |

## Finalization rule (at the live pass)

For `m-a`..`m-f`,`m-h`: open the builder's `services/sandbox` source, locate the exact construct named
above, write the perl substitution that disables it, and **verify against CODE, not a comment**
(`docs/04` #5) — the `.sh` must `grep` the mutated token and fail if the edit did not apply. Each must:
(1) make ONLY its named gate RED, (2) leave the honest both-half green (`TestG12c`), (3) revert clean.

A mutant that cannot be made to turn its gate red means the gate is observing a proxy, not the effect
— fix the gate, not the mutant (the L1.3 runner-vacuity lesson).

## m-a correction at the live pass (REVIEW-L1.2-accept.md, 2026-07-23)

The builder was RIGHT (REPORT-L1.2.md FINDING 1): m-a as originally specified — *drop / comment out
`(deny network*)`* — does **not** turn G1.2a red, because network is already denied by `(deny
default)`; the explicit clause is redundant. That is a MUTANT-spec defect, not a gate defect: G1.2a
observes the real effect (its own live listener), and the sound mutation is to **actively allow**
network (`(allow network*)`, written last so Seatbelt's last-matching-rule grants it). Finalized as
`g12a-allow-network.sh` and confirmed RED under `--apply-live`. The finalization rule above was
NOT misapplied to condemn a sound gate.
