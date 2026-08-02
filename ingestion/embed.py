"""Embedding via the already-provisioned resident model (docs/01 §7, docs/02 L2.4 (d)).

Every chunk is embedded — "embed, index" (docs/02 L2.4), and a chunk without an embedding is not silently
indexed (invariant (d), fail-closed). The embedder is the always-resident Nomic model (docs/01 §7,
docs/02 L2.5), reached over the LOCAL Ollama host. This is why gates/L2.4 is LIVE (CONTRACT.md §4): observing
ingestion's effect requires running ingestion, and ingestion mandatorily embeds — so a real run needs the
resident embedder, exactly as gates/compute needs the real sandbox.

Deliberately pure stdlib (urllib): the deterministic text-only path pulls in NO third-party package, so it
runs with no pip, no wheelhouse, no network download — only the LOCAL, already-resident model. Docling/OCR/
Whisper (the LIVE lanes) are where the uv wheelhouse earns its keep; they are not in this path.

THIS FILE IS THE APPLIANCE'S THIRD OUTBOUND HTTP CLIENT (OPEN-FINDINGS 24SPILL-P13/P14, prover pass 86,
gates/remote-host/CONTRACT.md §4c). The other two are Go — services/inference/ollama.go and
services/guard/content_ollama.go — and every rule they carry applies here, in this language:

  - THE WITHHOLDING STARTS AT THE CALL. No error this client composes about a remote host carries bytes
    that came off that host's socket (b55's rule, at the third member of the class).
  - THE DESTINATION IS THE APPLIANCE'S TO PIN. Not the environment's second, unlinked knob, and not a
    peer's redirect.
  - THE DESTINATION IS THE SOCKET, NOT THE STRING (24SPILL-P15). Obeying the appliance's pin as a URL is
    not obeying it as a host: this client inherits no ambient network configuration that could re-target
    the connection below the URL it composed.
  - THE EXCEPT CLAUSE IS THE SAFE SIDE. An enumerated list of exception types is someone else's grammar.
"""

from __future__ import annotations

import json
import os
import struct
import urllib.request

from .withhold import withheld

# The provisioned embed model. Overridable for a differently-provisioned box.
_EMBED_MODEL = os.environ.get("SCD_EMBED_MODEL", "nomic-embed-text")

# THE APPLIANCE'S ENGINE ENDPOINT, SPELT THE SAME WAY ON BOTH SIDES OF THE LANGUAGE BOUNDARY.
#
# OPEN-FINDINGS 24SPILL-P14 (2), and it is the half of that row with NO ADVERSARY IN IT. What stood here was
#
#     _OLLAMA_HOST = os.environ.get("OLLAMA_HOST", "http://localhost:11434").rstrip("/")
#
# and OLLAMA_HOST is Ollama's OWN standard client variable — not an exotic name to find already exported on
# a box — which nothing in this tree set, pinned, detected or recorded. The Go half of the same appliance
# resolved the same engine through SC_OLLAMA_ENDPOINT (cmd/scd/endpoint.go, pinned and exported by
# scripts/run.sh:149), and cmd/scd/provision_ingest.go spawned this pipeline with no cmd.Env at all, so the
# ambient value came straight through. TWO HALVES OF ONE APPLIANCE, TWO UNLINKED KNOBS: the prover booted
# scd with OLLAMA_HOST naming a port of its choosing and the mission corpus went there, exit 0, "wrote 2
# chunk(s)", while the operator's own pin was obeyed by the other half.
#
# So this client reads the appliance's variable and no other. There is ONE endpoint; it is resolved once, in
# cmd/scd/endpoint.go, and handed to this seam by the spawn site. The default here is the same literal the
# Go side's default is, deliberately duplicated rather than derived: a seam run by hand (`sh
# scripts/ingest.sh …`, gates/L2.2's path) has no Go process to ask, and a seam that guessed a DIFFERENT
# default would reinstate the divergence this row is about.
#
# WHY THE /v1 STRIP. SC_OLLAMA_ENDPOINT names Ollama's OpenAI-compatible base; the native /api/embeddings
# route this client speaks lives at the ROOT. scripts/run.sh:36 does exactly this (`${ollama_base%/v1}`) and
# for exactly this reason. Spelling the derivation the same way is the point of the row.
_DEFAULT_ENDPOINT = "http://127.0.0.1:11434/v1"


def _api_root(endpoint: str) -> str:
    """The native /api root of an OpenAI-compatible base. `run.sh:36`'s `${ollama_base%/v1}`, in Python."""
    base = endpoint.strip().rstrip("/")
    if base.endswith("/v1"):
        base = base[: -len("/v1")]
    return base


_OLLAMA_ROOT = _api_root(os.environ.get("SC_OLLAMA_ENDPOINT") or _DEFAULT_ENDPOINT)


class EmbedError(RuntimeError):
    """A chunk could not be embedded. Ingestion FAILS CLOSED on this — no half-embedded corpus is written."""


class _PeerRedirect(Exception):
    """The endpoint answered with a redirect. Carries NOTHING — not the status, not the Location, not a
    byte of the reply — because everything a redirect carries is chosen by the host."""


class _RefuseRedirect(urllib.request.HTTPRedirectHandler):
    """The appliance's destination is not the peer's to choose (OPEN-FINDINGS 24SPILL-P14 (1)).

    urllib follows a 302 BY DEFAULT, from a process that is not sandboxed — services/sandbox builds the
    Seatbelt `(deny network*)` profile for the COMPUTE verb's generated code, not for this seam — and the
    prover measured the follow-up landing OFF LOOPBACK at this machine's LAN address while the run reported
    SUCCESS and the peer's planted 3-vector became the corpus's retrieval index.

    THE REFUSAL IS AT redirect_request, NOT AT THE ANSWER, so the away host is never OPENED — not merely
    never believed. That is gates/remote-host/CONTRACT.md §5's own detector: a client that follows the
    redirect and then discards the reply has still sent a request to a host the configuration never named,
    and Python's HTTPRedirectHandler converts the POST to a GET and drops the body, so a byte count alone
    would report clean over exactly that.
    """

    def redirect_request(self, req, fp, code, msg, headers, newurl):  # noqa: D102 - stdlib signature
        raise _PeerRedirect()


# THE APPLIANCE'S DESTINATION IS THE SOCKET IT OPENS, NOT THE URL IT COMPOSED.
#
# OPEN-FINDINGS 24SPILL-P15 (HIGH), prover pass 87, gates/remote-host/CONTRACT.md §4e. What stood here was
# this same assignment with `_RefuseRedirect()` as its ONLY argument — quoted in prose rather than
# reproduced verbatim, and that is not fussiness: `gates/remote-host/mutants/grh-f-opener` anchors with a
# SUBSTRING match on exactly that line, so a comment containing it is a line a mutant can bind to and
# mutate INSTEAD of the code. Measured at b57 (H-b57-2). ⭐ COMMENTS ARE NOT EVIDENCE — and a comment that
# quotes a mutant's anchor is worse than not evidence, it is BAIT. Nothing below spells this module's
# opener-constructing call with its opening parenthesis for the same reason.
#
# Its comment said the opener was "covered by construction". It was — for REDIRECTS. `build_opener`
# replaces a default handler CLASS only when it is handed an instance of it, and keeps every other default;
# the default set contains **ProxyHandler**. `ProxyHandler()` with no argument calls `getproxies()`, so an
# ambient `http_proxy` re-targeted the connection BELOW the URL this module composed and BELOW the redirect
# refusal, which sits under the proxy decision and never sees it.
#
# THE STRING WAS OBEYED AND THE SOCKET WENT SOMEWHERE ELSE. b56's fix — one endpoint, resolved once in
# cmd/scd/endpoint.go, handed to this seam under the appliance's own name — is intact and correct, and what
# it bought was agreement about the URL. The prover held every appliance-named value constant, added only an
# ambient `http_proxy`, and drove the shipped POST /v1/provision/ingest: the PINNED host received NOTHING,
# a listener on this machine's LAN address received the mission corpus IN THE POST BODY, and the route
# answered 200 {"ingested":true} with the peer's vector staged as the corpus's retrieval index. Worse than
# the redirect arm on every axis — HTTPRedirectHandler converts the POST to a GET and DROPS the body; a
# proxy forwards it verbatim — and it is a MOVE, not a tee, so no observer on this side sees a missing
# request. **THERE IS NO ADVERSARY**: `http_proxy` is set by VPN clients, MDM profiles and corporate egress,
# and docs/00 §1 puts this box on a customer's own network.
#
# GO EXEMPTS LOOPBACK FROM PROXYING AND PYTHON DOES NOT, which is why prover pass 85's C7 cleared this
# channel CORRECTLY for the two Go clients and why that clearance said nothing about the third one this
# file is. ⭐ A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES.
#
# WHY AN EMPTY ProxyHandler AND NOT A STRIPPED ENVIRONMENT. Removing the names at the spawn site is the
# cheapest green and it is refused by the row's own fix shape: it is a curated list of the values the client
# might read (24SPILL-P12's law, pointed at an environment), it is fail-OPEN on every name its author did
# not think of, it does not run at all at scripts/run.sh:139 — which composes no environment — and it cannot
# reach the SECOND channel at all. On darwin `getproxies()` is `getproxies_environment() or
# getproxies_macosx_sysconf()`, and the prover measured `proxy_bypass_macosx_sysconf('127.0.0.1') -> False`
# against this box's real exceptions list: **loopback is not in macOS's default bypass list**, so a
# system-configured proxy diverts with nothing in the launch environment to strip. `ProxyHandler({})` closes
# BOTH, because `ProxyHandler.__init__` consults `getproxies()` ONLY when its argument is None — an empty
# mapping is not None, so no proxy configuration of any kind is ever read, from anywhere. That is what
# "removed at the client BY CONSTRUCTION" means: not a list of names refused, but no lookup performed.
#
# MEASURED, NOT REASONED (the skip is `isinstance(check, klass)` in build_opener), with an ambient
# http_proxy exported and the resulting opener's handler list read back:
#     built with the refusing handler alone          -> ProxyHandler(proxies={'http': 'http://…'})
#     built with an empty ProxyHandler ahead of it   -> no ProxyHandler in the opener at all
# The empty handler installs no `<scheme>_open` method, so `add_handler` does not even retain it — the
# opener that results is built from the handlers this client actually needs. THIS LINE IS LOAD-BEARING AND
# IT LOOKS LIKE A NO-OP: deleting the `ProxyHandler({})` argument reinstates the default one silently.
_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}), _RefuseRedirect())


def _failure(op: str, detail: object) -> str:
    """Compose this client's account of a failed exchange out of THIS APPLIANCE'S OWN state.

    OPEN-FINDINGS 24SPILL-P13. What stood here rendered `{e}` — whatever the exchange raised — into the
    message the operator reads, and cmd/scd/provision_ingest.go:134 puts the last line of this pipeline's
    output into the operator's HTTP response. So a host answering

        HTTP/1.1 500 <the appliance's own request body as the REASON PHRASE>

    — which is PROTOCOL-PERFECT; a reason phrase is host-chosen text of arbitrary length — came back
    through the product's own DESIGNED, CAUGHT, fail-closed refusal string with the classified chunk
    verbatim inside it. Pass 85's law about malformed replies does not even apply: this fake speaks the
    protocol perfectly.

    `op` is product-fixed prose and is chosen by branching on what THIS SIDE did, never on the exception's
    text. The endpoint and the model stay: they are configuration — identical on a blank box,
    mission-derived in no sense — and core/opaque's perimeter puts them outside by that package's own
    definition, which is the same call services/inference and services/guard make about theirs.
    """
    return (
        f"embed via {_EMBED_MODEL} at {_OLLAMA_ROOT} failed: {op} {withheld(detail)}. The resident embed "
        f"model must be present and serving (docs/02 L2.5 — always-resident); this is the LIVE dependency "
        f"CONTRACT §4 names."
    )


def embed(text: str) -> list[float]:
    """Return the embedding vector for one chunk. Raises EmbedError on any failure — the caller must not
    swallow it: a chunk that cannot be embedded is not silently indexed (docs/02 L2.4 (d))."""
    payload = json.dumps({"model": _EMBED_MODEL, "prompt": text}).encode("utf-8")
    req = urllib.request.Request(
        _OLLAMA_ROOT + "/api/embeddings",
        data=payload,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with _OPENER.open(req, timeout=120) as resp:
            body = json.loads(resp.read().decode("utf-8"))
    except _PeerRedirect as e:
        raise EmbedError(
            _failure(
                "the endpoint answered with a redirect instead of an embedding, and where this appliance "
                "sends the mission corpus is not a peer's to choose — the redirect was refused and no "
                "request was made to the host it named",
                e,
            )
        ) from None
    except Exception as e:
        # THE EXCEPT CLAUSE IS THE SAFE SIDE, AND THAT IS THE SECOND HALF OF 24SPILL-P13.
        #
        # What stood here was `except (urllib.error.URLError, OSError, ValueError)`. http.client.BadStatusLine
        # derives from HTTPException -> Exception and from NONE of those, so a host whose status line is not
        # a status line was never caught, EmbedError was never raised, ingest.py's fail-closed refusal never
        # fired, and the pipeline died unhandled — putting a 38-line traceback carrying absolute interpreter
        # paths on the channel, of which the LAST LINE (`http.client.BadStatusLine: <the mission chunk>`)
        # became the operator's 422 body. docs/00 §5 is a hard rule with no channel exemption. THE EXAM'S OWN
        # LAW: A REFUSAL PRESENT IS NOT A REFUSAL REACHED.
        #
        # So the clause is the failure of the EXCHANGE, not a list of the exception types this author had
        # heard of — that list is someone else's grammar (24SPILL-P12's law, in Python), and it is fail-OPEN
        # on every member the author did not think of. KeyboardInterrupt and SystemExit derive from
        # BaseException, not Exception, so an operator's ^C still terminates the run rather than being
        # reported as an embed failure.
        #
        # `from None` and not `from e`: a chained cause is printed by the interpreter's traceback renderer,
        # which is precisely the channel this fix is closing. The bytes are not destroyed silently — they are
        # counted and handled by withhold.withheld.
        raise EmbedError(_failure("the HTTP exchange did not complete with a usable reply", e)) from None

    vec = body.get("embedding")
    if not isinstance(vec, list) or not vec:
        raise EmbedError(f"embed via {_EMBED_MODEL} returned no vector for a chunk — refusing to index it unembedded")
    try:
        return [float(x) for x in vec]
    except Exception as e:
        # The vector is the host's, so its CONTENTS are host bytes and a coercion failure renders them.
        raise EmbedError(_failure("the endpoint returned a vector this appliance could not read", e)) from None


def pack(vec: list[float]) -> bytes:
    """Pack an embedding as little-endian float32 bytes for BLOB storage. Dimension travels alongside (the
    store column), so this is a raw contiguous vector — not a self-describing format that a reader must trust."""
    return struct.pack("<%df" % len(vec), *vec)
