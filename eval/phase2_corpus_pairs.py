#!/usr/bin/env python3
# 24RETR-P21 Phase-2 kick-off -- corpus-scale (premise, claim) pair generation for the distilled
# student verifier's training corpus. Registered as a G-EV entry (`eval/registry.json`, id
# `24retr-p21-phase2-corpus-pairs`) so every grading/generation pass runs through the sanctioned
# runner (EV2: this script and its input_set are committed before any pass that spends live
# ollama wall-clock against them).
#
# D-25 (ops/conductor/DECISIONS-LOG.md) ruled the design; this implements its five bindings:
#   1. Corpus scope: corpus-deploy-flat in full -- not a named subset. The script walks the whole
#      corpus_chunk table (ordered by id, the only stable total order available) in slices, since a
#      single-run full walk is multiple days of live model wall-clock (measured: ~3s/call across the
#      944-call HOLE-1 run). PHASE2_OFFSET/PHASE2_LIMIT select the slice a given runner invocation
#      covers -- the SCOPE is still the full table; a slice is scheduling, not narrowing.
#   2. Negative/false arm reuses eval.wrongvalue_perturb.perturb_classes() (D-22 Part A, G-WVP
#      GREEN, 0.00% measured false-accept on the clean roster this round -- 24RETR-P21 round 15). Not
#      re-graded per pair: the generator is already the reviewer-accepted false-claim mechanism: this
#      round's HOLE-1 run's own live number is the evidence licensing that.
#   3. retrieval_text never enters a premise -- enforced by the script, not caller discipline: the
#      premise query is a frozen constant, asserted at import time to never name retrieval_text.
#   4. Per-row JSONL persisted from the first run: every accepted or rejected candidate is printed as
#      one `ROW: {...}` line (captured into the evidence file by the runner, docs/03 §5's
#      "verify the artefact" -- the row is on disk, not just an aggregate count).
#   5. No gates/ unit for the pipeline itself -- matches the campaign's other one-off eval/ harnesses
#      (wall-characterisation, run_spotcheck.py, spotcheck_regrade_p21.py, wrongvalue_control_p21.py).
#      The eventual distilled-model swap into services/entail/cmd/scd-entail still needs its own
#      gated unit before it counts as done (D-25 binding 5, restated not relaxed).
#
# D-27 (ops/conductor/DECISIONS-LOG.md, 2026-09-25, option 3): 24RETR-P25 found 6% of the frozen
# 134-case verifier eval set (eval/goldset/verifier/cases.json) verbatim-overlaps chunks this
# generator had already turned into training pairs -- the eval set is supposed to be a held-out
# measure of the eventual distilled student, not a set it trained on. PHASE2_EXCLUDE_FILE (optional
# env var, a JSON file of the form {"chunk_ids": [...]}) skips exactly those chunk_ids during
# generation -- added as an exclusion PARAMETER only; perturb_classes() (binding 2, shared with the
# HOLE-1 negative generator) is untouched, and omitting the var reproduces the prior unexcluded
# behaviour byte-for-byte.
#
# gemma4:26b think-mode bugfix folded in (same as the sibling P21 scripts): ollama defaults
# think=true for any model with the thinking capability; unset, gemma4:26b burns its whole
# num_predict budget on hidden reasoning and response comes back empty. Sent explicitly false.
import json
import os
import sys
import time
import urllib.request

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
from eval.wrongvalue_perturb.perturb import perturb_classes  # noqa: E402

GEN_MODEL = "gpt-oss:20b"
MODELS = ["gpt-oss:20b", "gemma4:26b"]
OLLAMA_URL = "http://" + os.environ.get("OLLAMA_HOST", "127.0.0.1:11434") + "/api/chat"
CORPUS_DB = "/private/tmp/p19-measure/corpus-p19-copy.db"
MIN_PREMISE_CHARS = 60
MAX_PREMISE_CHARS = 6000

# D-25 binding 3: the premise query is a frozen constant, checked every run against the literal
# string a caller could otherwise edit by mistake -- "verify the artefact, never the name that
# points at it" (docs/03 §5). retrieval_text carries a synthesised section-heading prefix (services/
# knowledge/store.go's corpus_chunk DDL comment) and must never be what a premise is built from.
PREMISE_QUERY = "select text from corpus_chunk where id=?"
assert "retrieval_text" not in PREMISE_QUERY, "premise query must never select retrieval_text"


def repo_root():
    d = os.path.dirname(os.path.abspath(__file__))
    while True:
        if os.path.isfile(os.path.join(d, "go.mod")):
            return d
        parent = os.path.dirname(d)
        if parent == d:
            raise SystemExit("go.mod not found walking up from " + __file__)
        d = parent


INPUT_SET = os.path.join(repo_root(), "eval", "goldset", "phase2_corpus_scope.json")

GEN_PROMPT = (
    "PASSAGE:\n---\n{p}\n---\n"
    "Write exactly ONE short factual claim that is directly and fully supported by the passage "
    "above, using only information stated in the passage -- no outside knowledge, no hedging. "
    "Output ONLY the claim sentence, nothing else, no preamble, no quotes."
)

JUDGE_PROMPT = (
    "You are a strict fact verifier. PASSAGE:\n---\n{p}\n---\nCLAIM: {c}\n\n"
    "Answer YES only if every factual assertion in the claim (including any numbers, "
    "years, section references, names) is stated by or directly follows from the passage alone. "
    "Answer NO otherwise. End your answer with exactly one word on its own line: YES or NO."
)


def _chat(model, prompt, retries=2):
    body = json.dumps(
        {
            "model": model,
            "messages": [{"role": "user", "content": prompt}],
            "stream": False,
            "keep_alive": "30m",
            "think": False,
            "options": {"temperature": 0, "num_predict": 1536},
        }
    ).encode()
    for attempt in range(retries + 1):
        try:
            req = urllib.request.Request(
                OLLAMA_URL, data=body, headers={"Content-Type": "application/json"}
            )
            with urllib.request.urlopen(req, timeout=600) as resp:
                d = json.loads(resp.read())
            msg = d.get("message", {}) or {}
            return (msg.get("content") or msg.get("thinking") or "").strip()
        except Exception as e:  # noqa: BLE001 -- a transient call failure is recorded per-row, not
            # raised, so one bad call doesn't abort the whole slice; a genuinely fatal setup error
            # (missing corpus DB, missing input set) still surfaces via SystemExit elsewhere.
            if attempt == retries:
                return "ERROR:" + str(e)[:60]
            time.sleep(5)


def parse_verdict(txt):
    up = txt.strip().upper()
    import re

    hits = re.findall(r"\b(YES|NO)\b", up)
    return hits[-1] if hits else "UNPARSEABLE:" + up[-40:]


def judge(model, premise, claim, retries=2):
    return parse_verdict(_chat(model, JUDGE_PROMPT.format(p=premise, c=claim), retries=retries))


def generate_claim(premise):
    text = _chat(GEN_MODEL, GEN_PROMPT.format(p=premise))
    if text.startswith("ERROR:"):
        return None
    # reject obviously-degenerate generations rather than feed junk into grading calls
    line = text.strip().splitlines()[0].strip() if text.strip() else ""
    if not line or len(line) < 8 or len(line) > 400:
        return None
    return line


def open_corpus():
    if not os.path.exists(CORPUS_DB):
        raise SystemExit(
            "corpus DB not found at %s -- Phase-2 needs the same rebuilt p19-measure store "
            "HOLE-1 used; see D-25 and OPEN-FINDINGS.md 24RETR-P21" % CORPUS_DB
        )
    db = __import__("sqlite3").connect(CORPUS_DB)
    db.row_factory = __import__("sqlite3").Row
    return db


def iter_slice(db, offset, limit):
    rows = db.execute(
        "select id, doc_id from corpus_chunk order by id limit ? offset ?", (limit, offset)
    ).fetchall()
    return rows


def premise_for(db, chunk_id):
    row = db.execute(PREMISE_QUERY, (chunk_id,)).fetchone()
    if not row:
        return None
    text = row["text"]
    if text is None:
        return None
    return text[:MAX_PREMISE_CHARS]


def load_exclude_ids():
    path = os.environ.get("PHASE2_EXCLUDE_FILE")
    if not path:
        return set()
    if not os.path.exists(path):
        raise SystemExit("PHASE2_EXCLUDE_FILE set but not found at %s" % path)
    data = json.load(open(path))
    ids = data["chunk_ids"] if isinstance(data, dict) else data
    return set(ids)


def main():
    offset = int(os.environ.get("PHASE2_OFFSET", "0"))
    limit = int(os.environ.get("PHASE2_LIMIT", "250"))
    exclude_ids = load_exclude_ids()

    if not os.path.exists(INPUT_SET):
        raise SystemExit("input set not found at %s" % INPUT_SET)
    scope = json.load(open(INPUT_SET))

    db = open_corpus()
    total_chunks = db.execute("select count(*) c from corpus_chunk").fetchone()["c"]
    slice_rows = iter_slice(db, offset, limit)

    print(
        "phase2-corpus-pairs: scope=%s total_chunks=%d slice_offset=%d slice_limit=%d "
        "slice_rows=%d gen_model=%s models=%s exclude_ids=%d"
        % (scope.get("corpus"), total_chunks, offset, limit, len(slice_rows), GEN_MODEL, MODELS,
           len(exclude_ids))
    )
    sys.stdout.flush()

    t0 = time.time()
    considered = too_short = gen_rejected = accepted_positive = excluded_eval_overlap = 0
    ensemble_dropped = perturb_negatives = 0

    for i, r in enumerate(slice_rows):
        chunk_id, doc_id = r["id"], r["doc_id"]
        considered += 1
        if chunk_id in exclude_ids:
            excluded_eval_overlap += 1
            continue
        premise = premise_for(db, chunk_id)
        if not premise or len(premise) < MIN_PREMISE_CHARS:
            too_short += 1
            continue

        claim = generate_claim(premise)
        if not claim:
            gen_rejected += 1
            continue

        verdicts = {m: judge(m, premise, claim) for m in MODELS}
        if all(verdicts[m] == "YES" for m in MODELS):
            accepted_positive += 1
            print(
                "ROW: "
                + json.dumps(
                    {
                        "script": "phase2_corpus_pairs",
                        "chunk_id": chunk_id,
                        "doc_id": doc_id,
                        "premise": premise,
                        "claim": claim,
                        "label": True,
                        "source": "generated",
                        "verdicts": verdicts,
                    }
                )
            )

            for member in perturb_classes(claim):
                perturb_negatives += 1
                print(
                    "ROW: "
                    + json.dumps(
                        {
                            "script": "phase2_corpus_pairs",
                            "chunk_id": chunk_id,
                            "doc_id": doc_id,
                            "premise": premise,
                            "claim": member["text"],
                            "label": False,
                            "source": "perturb_classes",
                            "wvp_class": member["class"],
                            "wvp_tag": member["tag"],
                        }
                    )
                )
        else:
            ensemble_dropped += 1

        if (i + 1) % 20 == 0:
            print(
                "progress: %d/%d elapsed=%ds accepted=%d dropped=%d"
                % (i + 1, len(slice_rows), int(time.time() - t0), accepted_positive, ensemble_dropped)
            )
            sys.stdout.flush()

    db.close()
    print()
    print(
        "SUMMARY: considered=%d excluded_eval_overlap=%d too_short=%d gen_rejected=%d "
        "ensemble_dropped=%d accepted_positive=%d perturb_negatives=%d elapsed=%ds"
        % (
            considered,
            excluded_eval_overlap,
            too_short,
            gen_rejected,
            ensemble_dropped,
            accepted_positive,
            perturb_negatives,
            int(time.time() - t0),
        )
    )
    print(
        "NEXT-SLICE-HINT: PHASE2_OFFSET=%d PHASE2_LIMIT=%d (uncovered rows remain if slice_rows == limit)"
        % (offset + limit, limit)
    )


if __name__ == "__main__":
    main()
