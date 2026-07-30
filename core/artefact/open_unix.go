//go:build unix

package artefact

import "syscall"

// entryTypeOpenFlags are the flags EVERY open in the class carries, over and above the direction of travel,
// and the one that is here is an obligation rather than a preference: gates/bounded-read/CONTRACT.md §4 BR-5
// and §5 BR-7, OPEN-FINDINGS 24COST-P4 (HIGH, prover pass 45) and 24COST-P7 (HIGH, prover pass 47).
//
// IT WAS CALLED `readOpenFlags` UNTIL 24COST-P7, AND THE NAME WAS THE DEFECT IN MINIATURE. The class was
// drawn around whole-file READS, so the constant was named for reads, so a streaming hash and an append log
// were outside a rule that applies to them for exactly the same reason. `open(2)` on a fifo blocks in BOTH
// directions — MEASURED by the reviewer, 3 s watchdog, O_CREATE|O_APPEND|O_WRONLY with no reader: DID NOT
// RETURN — and it blocks whatever the opener intended to do next. The flag is a fact about the OPEN.
//
// O_NONBLOCK IS THE PRECONDITION OF EVERY DECISION ReadWhole MAKES ABOUT THE OBJECT. open(2) O_RDONLY on a
// named pipe with NO WRITER blocks until a peer appears, so `f.Stat()` never runs and the entry-type refusal
// under it — the defence that read's own longest paragraph is about — is never reached. A refusal present is
// not a refusal REACHED (docs/04 #5).
//
// MEASURED by the prover with a 10 s watchdog: regular file `READ 51 bytes` · directory `REFUSED` · fifo WITH
// a writer `REFUSED` · **fifo with no writer `>10s DID NOT RETURN`** — the refusal fired for every entry type
// except the one it was written for. And on the BOOT path, `OpenSealed HAS NOT RETURNED after 20s`, leaving
// `/Volumes/sc-p45boot-a6d574f1` mounted with nobody holding a handle. Under launchd `KeepAlive` that is no
// crash, no restart, no exit code and no log line: the appliance is simply never up, and `/v1/status` is
// never reachable to say so.
//
// THE PRODUCT ALREADY OWNED THIS PRECONDITION ON THE DESTRUCTION SIDE OF THE SAME ARTEFACT CLASS.
// `services/knowledge/staging_links_unix.go`'s `destructionOpenFlags` carries `O_NONBLOCK` under the comment
// that it *"is the difference between a refusal and a HANG… an fstat that decides the bound is never
// reached"*, and `read.go`'s own comment cites THAT function's fifo behaviour as the reason its entry-type
// refusal exists. It imported the CONCLUSION (refuse a fifo) and left the PRECONDITION behind. **BR-3's one
// home is a claim about the class, and a precondition is part of the answer the class inherits** — which is
// why the flag is a named constant in a platform seam here rather than a bare argument at the open.
//
// It has no effect on regular-file reads, which is the only reason it is safe to ask for on the read that
// boots the appliance: measured, the whole of gates/bounded-read, gates/L2.3 and gates/zeroize-staging green
// under it, including the 512 MiB reopen G-STG-t sizes.
//
// WHY NOT O_NOFOLLOW TOO, since the destruction asks for it one file over: the two functions are answering
// different questions. The destruction's obligation is that a NAME is not the plaintext it names, on the one
// irreversible path in the product. A read has nothing to destroy, and three of these nine sites are on the
// boot path where an operator's symlinked loadout or pubkey is their own configuration — refusing it would
// stop the appliance booting for no confidentiality gain. Recorded so the asymmetry is a decision.
const entryTypeOpenFlags = syscall.O_NONBLOCK
