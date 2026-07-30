package artefact

import (
	"fmt"
	"os"
)

// THE ONE HOME IS THE OPEN, AND IT USED TO BE THE READ. gates/bounded-read/CONTRACT.md §5 BR-7,
// OPEN-FINDINGS `24COST-P7` (HIGH, prover pass 47).
//
// `24COST-P4` gave `ReadWhole` the entry-type precondition — O_NONBLOCK at the open, the entry type decided
// on the DESCRIPTOR — and `ReadWhole` was BR-3's one home, so the precondition arrived welded to an
// `io.ReadAll` of the whole artefact. `services/inference/ollama_store.go`'s `verifyBlob` hashes a
// content-addressed blob with `io.Copy`: it is the same question about the same kind of object, and it could
// not ask it here, because a 21 GB blob must never be buffered. **So the site was invisible to a grep for the
// class AND ineligible for the class's own fix** — it survived the round that closed its own defect one
// function away, and `VerifyArtefact` over a blob planted as a FIFO was measured, three times independently,
// never to return.
//
// The lesson is narrow and it is about where the boundary was drawn: the class was drawn around the
// MECHANISM (a whole-file read) instead of around the QUESTION (what is at the other end of this pathname,
// and can I find out without committing to it?). What a caller then does with the descriptor — buffer it,
// stream it into a hash, append a line to it — is genuinely the caller's, and none of it changes the answer.
// So the precondition lives here, alone, and `ReadWhole` is a CALLER of it rather than its owner. That is
// not a tidy-up: two copies of this decision is precisely the state BR-3 exists to forbid, and the fix that
// created the second copy would have re-armed the finding it was closing.
//
// AND THE OPEN THAT BLOCKS IS NOT ALWAYS A READ. `open(2)` on a fifo blocks in BOTH directions — O_WRONLY
// with no reader waits exactly as O_RDONLY with no writer does — which is why `OpenAppend` is here beside
// `OpenRegular` and not left as a comment saying it ought to be. The reviewer measured both append sites at
// 2026-07-30 with a 3 s watchdog: `os.OpenFile(<fifo>, O_CREATE|O_APPEND|O_WRONLY, 0600)`, no reader,
// DID NOT RETURN. Both are on `package main` boot paths where `docs/00` §5 leaves nobody to notice.

// OpenRegular opens the artefact at path for reading and DECIDES WHAT IT IS BEFORE ANY BYTE MOVES. It
// returns an open descriptor the caller owns and must Close, or a refusal that names the path and says what
// it found instead.
//
// It is BR-5 and BR-7 in one place, and it is the whole of the precondition — no size bound, no allocation,
// no read. A caller that must not buffer its artefact (a Merkle hash over a multi-GB blob) uses this and
// streams; a caller that will hold the whole thing in memory uses ReadWhole, which adds the bound on top of
// this and is the only place that arithmetic lives.
//
// The FileInfo is returned because this function already paid for it and it is the one the bound must be
// computed from. A caller that re-stats would be asking about a NAME a second time when it is holding the
// descriptor that answered the first (`24STAGE-P6`, `24STAGE-P9`), and a caller that re-stats the DESCRIPTOR
// gets an identical answer and a second refusal branch that can never fire — an unreachable defence written
// in the same commit as the fix for a defect that WAS an unreachable defence. Streaming callers discard it.
func OpenRegular(path string) (*os.File, os.FileInfo, error) {
	return openDecided(path, os.O_RDONLY, 0, "read")
}

// OpenAppend opens path for appending, creating it with perm if it does not exist, with the same entry-type
// decision made on the same descriptor.
//
// The append logs this guards are `flight.jsonl` and `scd`'s audit line, and the reason a WRITE path needs
// the READ path's precondition is that `open(2)` does not care which way the bytes were going to go: a fifo
// at the log's name with no reader blocks the opener, and both openers run at boot before there is a daemon
// to report it. O_APPEND is kept because the atomicity of an append is the log's own property and this
// function does not touch it.
//
// The entry-type refusal is not redundant with O_NONBLOCK here, and the difference is worth stating because
// it is what `G-BR-i` measures on the read side: O_NONBLOCK makes a fifo with no reader fail the OPEN
// (ENXIO), but a fifo WITH a reader opens perfectly well, and writing the appliance's audit trail into
// somebody else's pipe is not an audit trail. The decision on the descriptor is what refuses that, and the
// flag is only what makes the decision reachable.
func OpenAppend(path string, perm os.FileMode) (*os.File, error) {
	f, _, err := openDecided(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm, "written to")
	return f, err
}

// openDecided is the implementation both share. verb is what the CALLER was about to do, so the refusal
// tells the operator what did not happen rather than a generic one that would be a lie on one of the two
// paths.
//
// THE ORDER IS THE MECHANISM. The flag comes first because without it there is no descriptor to ask about
// (`24COST-P4`: a refusal present is not a refusal REACHED); the fstat is on the DESCRIPTOR and not on a
// re-derived pathname, because a name asked twice is two questions about possibly two objects
// (`24STAGE-P9`, and `24STAGE-P6`'s rule arriving on the open side); and the descriptor is CLOSED on every
// refusal, because a function that refuses and leaks the fd it refused over has moved the failure rather
// than reported it.
//
// The open's own error is returned UNWRAPPED, which is a compatibility obligation and not a style: callers
// turn on `errors.Is(err, fs.ErrNotExist)` — `OpenSealedDB` selects fresh-working-DB versus decrypt on it,
// and `dekblob.Inspect` must keep ENOENT distinguishable, because reading it as "there is no mission" mints
// a new DEK over a provisioned one (`24PROV-P4`).
func openDecided(path string, flags int, perm os.FileMode, verb string) (*os.File, os.FileInfo, error) {
	f, err := os.OpenFile(path, flags|entryTypeOpenFlags, perm) // #nosec G304 -- deciding a caller's artefact path IS this function's purpose
	if err != nil {
		return nil, nil, err
	}

	fi, serr := f.Stat()
	if serr != nil {
		_ = f.Close()
		return nil, nil, fmt.Errorf("%s: it was opened and the appliance could not establish WHAT IT IS, so "+
			"it was not %s: %w", path, verb, serr)
	}
	if !fi.Mode().IsRegular() {
		_ = f.Close()
		return nil, nil, fmt.Errorf("%s: it is a %s and not a regular file. A named pipe reports 0 bytes and "+
			"delivers as many as it likes, in either direction and for as long as its peer lives, so nothing "+
			"about it bounds what using it would cost. It was NOT %s: take it out of the path the appliance "+
			"was pointed at", path, kindName(fi.Mode()), verb)
	}
	return f, fi, nil
}
