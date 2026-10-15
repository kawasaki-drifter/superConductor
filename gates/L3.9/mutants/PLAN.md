# L3.9 jail-half mutants — the recorded plan

*Reviewer-authored. No mutant in this directory is finalized into a runnable `.sh` yet —
`services/codeagent` does not exist until the builder implements `../CONTRACT.md`, exactly the
position `gates/L1.2`'s own PLAN.md recorded for six of its seven mutants. This plan is finalized
into runnable `.sh`/`.gate` pairs at the ACCEPTANCE pass (`gates/README.md` §3), once the builder's
gates are green — NOT this round, which only authors the exam.*

| Mutant | Neuters (in the builder's `services/codeagent`) | Gate that MUST go RED |
|---|---|---|
| `m-c1-string` | replace the identity-walk containment/exclusion check with a resolved-STRING prefix comparison | `TestGL39C1b_ForbiddenMatchedByIdentityNotString` — the symlink-alias forbidden path is admitted |
| `m-c1-leaf-only` | confine `Resolve` by checking only the reference's LEAF for escape, not every ancestor in its resolved chain | `TestGL39C1e_InteriorSymlinkEscapeRefused` — the ancestor-symlink tunnel is followed |
| `m-c2-cap-after-copy` | check the byte cap AFTER copying into `base`, not before | `TestGL39C2c_OverCapWorkspaceRefusedNeverPartial` — a partial copy is left under `base` |
| `m-c2-no-close` | make `Close` a no-op that does not remove `base`'s contents | `TestGL39C2d_ClosedSessionLeavesNoMirror` — files remain after `Close` |
| `m-c7-scratch-drift` | call `runner.Run` with a `scratchDir` distinct from `mirror.Root()` (reopen a second writable area) | `TestGL39C7b_WriteContainedToMirror` and/or a new mutant-local sibling-write probe — a write outside the mirror lands |
| `m-c7-allowlist-vacuous` | move the allow-list check to run only against an id ABSENT from the recognized `CheckID` switch (the `docs/04` #9 shape, verbatim) | `TestGL39C7e_OffListCheckIDRefusedBeforeExecution` — a recognized-but-disallowed id still executes |
| `m-c3-any-param` | widen one exported function's signature to take an `interface{}` parameter it then ignores | `TestGL39C3a_NoExportedSignatureCanCarryTheStore` — the type-surface witness trips |

Finalization at the live pass follows `gates/L1.2`'s rule: locate the exact construct in the
builder's real source, write the perl substitution, verify against CODE (not a comment), confirm
ONLY the named gate reds, confirm the honest both-half gate stays green, and confirm the mutated
tree still compiles.
