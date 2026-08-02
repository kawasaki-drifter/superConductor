"""Withholding, for the half of the appliance that is written in Python (core/opaque's job, one language over).

OPEN-FINDINGS `24SPILL-P13` (MED, prover pass 86), `gates/remote-host/CONTRACT.md` §4c.

WHY THIS IS ITS OWN MODULE AND NOT A HELPER IN THE FILE THAT NEEDED IT FIRST. `24SPILL-P11` was one row and
not two because the SAME property was broken at BOTH Go clients at once, and the reason
`services/guard/content_ollama.go` says its `transportFailure` is spelt identically to
`services/inference`'s is that `grep -rn 'func transportFailure' services/` then returns THE MEMBERSHIP OF
THE CLASS. That visibility is exactly what was missing when `24SPILL-P6` swept one file and not its sibling
— and `24SPILL-P13`/`P14` are the same lesson a third time, in a third language. So the withholding lives
somewhere a grep finds it, and every producer on this side of the language boundary calls the same function.

WHAT THIS IS NOT. It is not `core/opaque`. That package's whole point is that the discrimination is carried
by a TYPE — the value lives in a closure, `reflect` sees a code pointer, and every renderer that has never
heard of the package gets the same nothing — precisely because a rule in a comment does not stop the defect
(`24SPILL-P1` was written by a builder who had just read the contract). Here the discrimination is carried
by the CALL SITE, which is the weaker thing that package exists to replace. It is written down as a hole
rather than papered over.
"""

from __future__ import annotations

import hashlib
import hmac
import os

# _HANDLE_KEY keys the handle, and it is CSPRNG material minted once per process — core/opaque's handleKey
# with that package's argument intact.
#
# WHY NOT A BARE DIGEST. A handle exists so that two mentions of the same withheld thing can be recognised
# as the same thing. A bare sha256 would do that AND would be CONFIRMABLE BY GUESSING: a chunk of a
# document is low-entropy, so anyone holding the operator's reply could test a candidate against the digest
# and get a yes — which reinstates the disclosure through the fix. Under a secret key it cannot, and the
# correlation the handle exists for is unaffected because both channels are the same run.
#
# PER-PROCESS, NOT PER-VALUE. A fresh random per call would also be unguessable and would break the one
# thing handles are for. Across runs they must differ, and a per-process key gives that for free.
_HANDLE_KEY = os.urandom(32)


def withheld(detail: object) -> str:
    """A count and a keyed handle for bytes this appliance will not repeat.

    IT IS NOT SILENCE. The count says something arrived and how much; the handle correlates this mention
    with any other mention of the same bytes in the same run. `24SPILL-P1`'s second resolution is "the
    operator gets a count and an opaque handle", and this is that, in Python.

    IT IS NOT A LENGTH CAP EITHER. b52 measured an 89-byte mission string arriving intact INSIDE a 120-byte
    cap — ⭐ A LENGTH CAP IS NOT A PERIMETER — which is why nothing here truncates the value and passes the
    remainder on.
    """
    raw = str(detail).encode("utf-8", "replace")
    handle = hmac.new(_HANDLE_KEY, raw, hashlib.sha256).hexdigest()[:16]
    return f"[withheld: {len(raw)} bytes, {handle}]"
