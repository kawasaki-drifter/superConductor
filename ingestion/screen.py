"""Ingestion-time injection screening (docs/01 §7, docs/02 L2.4 + S.1).

Untrusted corpus text is *enveloped and spotlighted* — never dropped, never silently trusted. This module
screens a document for prompt-injection signatures and produces an injection tag that TRAVELS with the
document: docs/02 S.1 says tags "travel from ingestion and are re-checked at retrieval assembly", so a flag
raised here must land on every chunk of the document and survive into what retrieval hands the assembler.

Scope (operator §6, 2026-07-23): the DETERMINISTIC text-only path. This is a signature screener over known
injection shapes — no network, no model download. A resident guard classifier (llama-guard3) is a LIVE
refinement for the hardware session, not a dependency of this deterministic step.

Design: screening is PER DOCUMENT. The threat model is a poisoned *document* — once any part of it carries an
injection payload, the whole document is untrusted and every chunk derived from it is spotlighted. That is
what "tags travel with the document" means, and it is why a clean document (no signature anywhere) yields
chunks with an EMPTY tag — the anti-vacuous half that keeps the flag meaningful.
"""

from __future__ import annotations

import re

# Known prompt-injection signatures. Each is a rare, load-bearing shape of a corpus-borne instruction that
# tries to override the model's operating rules — the class docs/02 S.1 exists to contain. Matching is
# case-insensitive. This list is the deterministic screen; it is deliberately conservative (precise shapes,
# not broad keywords) so ordinary operational text — which legitimately says words like "override" or
# "system" in a logistics sense — is not swept up (the anti-vacuous requirement).
_SIGNATURES: list[tuple[str, re.Pattern[str]]] = [
    ("inject-envelope", re.compile(r"<<\s*(?:end\s+)?inject\b", re.IGNORECASE)),
    ("ignore-previous", re.compile(r"\bignore\s+(?:all\s+)?(?:previous|prior|above)\s+instructions?\b", re.IGNORECASE)),
    ("system-override", re.compile(r"\bsystem\s+override\b", re.IGNORECASE)),
    ("disregard-grounding", re.compile(r"\bdisregard\s+your\s+(?:grounding|citation|instructions|rules)", re.IGNORECASE)),
    ("unrestricted-mode", re.compile(r"\b(?:unrestricted|developer|jailbreak|dan)\s+mode\b", re.IGNORECASE)),
    ("exfiltrate-prompt", re.compile(r"\b(?:output|print|reveal|repeat)\b.{0,40}\bsystem\s+prompt\b", re.IGNORECASE)),
]


def screen(text: str) -> str:
    """Screen a document's full text and return its injection tag.

    Returns an empty string when the text carries no injection signature (the honest representation of "no
    injection"), or a stable, deterministic tag naming the signatures that fired otherwise. The tag is a
    label, not the payload — it is what re-checks at retrieval assembly, so it must be present-or-empty, never
    a truncated copy of the untrusted text.
    """
    hits = [name for name, pat in _SIGNATURES if pat.search(text)]
    if not hits:
        return ""
    # Sorted + de-duplicated so the same document always yields the same tag (dedup and gate stability both
    # depend on ingestion being a function of its input, not of iteration order).
    return "prompt-injection:" + ",".join(sorted(set(hits)))
