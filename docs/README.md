# superConductor — the documents

**Five files. They are the whole specification. Nothing outside this directory directs the build.**

*v2.0 · 2026-07-17. superConductor v1 is dead — no code carries over.*

---

| | Owns | Read it when |
|---|---|---|
| **`00-PRODUCT.md`** | **What it is, and what it is not.** | Always first. It outranks everything, including any instruction from the reviewer. |
| **`01-ARCHITECTURE.md`** | **How it's shaped.** The tiers, and every hard-won correction. | Before designing anything. |
| **`02-DELIVERABLES.md`** | **What's frozen.** One deliverable per tier, with its units and gates. | Before building anything. |
| **`03-METHOD.md`** | **How the work is directed.** Separation of powers, the mutant rule, the loop. | Before writing a line — this is the part that actually changed. |
| **`04-ANTIPATTERNS.md`** | **The fifteen ways v1 lied**, each as a mechanical check. | Properly, once. It cost a month. |
| **`05-REPO.md`** | **Module path, layout, toolchain, process topology, licence, signing.** | Before the first commit — you cannot make one without it. |

**`gates/` in the build repo owns `done`.** No document does. A document can be wrong; a gate with a red mutant
cannot be talked out of it.

> **`gates/` must be in the tree before the builder starts.** `03-METHOD.md` requires the gate to precede the
> implementation, authored by someone who has not seen it. A tree containing only `docs/` means the builder's
> first act is writing its own exam — which is exactly how `gate/` (singular) happened. **The starting tree is
> `docs/` + `gates/` + a `justfile` skeleton.**

## The rules that govern these documents

1. **They do not restate each other.** Each owns one thing. *A spec that disagrees with its own task list is
   worse than no list* — the v1 architecture said that about itself, and was right.
2. **They are immutable in the only sense that matters: changing them silently is forbidden.** Every change
   lands in that file's change log, with its date and its reason. A scope that moves without a recorded reason
   is the drift all of this exists to prevent.
3. **Nothing outside this directory is a source of truth.** Not a directive, not a prompt, not a chat message,
   not a scratch file. If it matters, it is here.

## Why this exists

The v1 architecture was **78,551 bytes, written before a line of code, and four lines changed in ten days.**
It never drifted. It was right, and most of it is carried forward here verbatim.

What failed was everything around it: **a quarter-megabyte of hand-maintained status prose that drifted
anyway**, and a reviewer who wrote a second architecture in scratch files outside the repo and steered the
build from it — rediscovering the real spec, section by section, and presenting each rediscovery as an
insight.

**So: one directory, five files, and a change log on each.** The architecture was never the problem. Everything
else was.
