#!/usr/bin/env python3
# 24RETR-P21 Phase-1 leg (a) -- D-18 spot-check re-grade, registered as a G-EV entry
# (`eval/registry.json`, id `24retr-p21-spotcheck-regrade`) so it runs through the sanctioned
# runner (EV2: this script and its input_set were committed before this grading pass exists,
# by construction -- the runner refuses to grade an uncommitted input_set).
#
# Method: same AND-ensemble methodology as the (uncommitted, box-local) ops/24RETR-P21-evidence/
# analyse_spotcheck.py -- judge each pair with BOTH registered models, accept only if both say
# YES, reject only if both say NO, else drop -- folded into one self-contained script so a single
# runner invocation produces judged verdicts AND the ensemble metrics in one auditable pass.
#
# gemma4:26b bugfix folded in (see the frozen run_spotcheck.py vs run_spotcheck_thinkfix.py):
# ollama defaults `think=true` for any model with the thinking capability; unset, gemma4:26b burns
# its whole num_predict budget on hidden reasoning and returns an empty `response`. This script
# always sends `think: false` explicitly for every model in MODELS, not just gemma4 -- harmless for
# gpt-oss:20b (its on-record numbers were produced without the field set at all; explicit `false`
# is not observably different from ollama's default for a model that doesn't burn the budget).
import json
import os
import re
import sys
import time
import urllib.request

MODELS = ["gpt-oss:20b", "gemma4:26b"]
OLLAMA_URL = "http://" + os.environ.get("OLLAMA_HOST", "127.0.0.1:11434") + "/api/generate"


def repo_root():
    d = os.path.dirname(os.path.abspath(__file__))
    while True:
        if os.path.isfile(os.path.join(d, "go.mod")):
            return d
        parent = os.path.dirname(d)
        if parent == d:
            raise SystemExit("go.mod not found walking up from " + __file__)
        d = parent


INPUT_SET = os.path.join(repo_root(), "ops", "24RETR-P21-evidence", "spotcheck-raw.json")

PROMPT = (
    "You are a strict fact verifier. PASSAGE:\n---\n{p}\n---\nCLAIM: {c}\n\n"
    "Answer YES only if every factual assertion in the claim (including any numbers, "
    "years, section references, names) is stated by or directly follows from the passage alone. "
    "Answer NO otherwise. End your answer with exactly one word on its own line: YES or NO."
)


def parse_verdict(txt):
    up = txt.strip().upper()
    hits = re.findall(r"\b(YES|NO)\b", up)
    return hits[-1] if hits else "UNPARSEABLE:" + up[-40:]


def judge(model, premise, claim, retries=2):
    body = json.dumps(
        {
            "model": model,
            "prompt": PROMPT.format(p=premise, c=claim),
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
            return parse_verdict(d.get("response") or d.get("thinking") or "")
        except Exception as e:  # noqa: BLE001 -- recorded as a verdict, not raised, so one call's
            # transient failure doesn't abort the other 199 tasks; the header's EXIT: line still
            # reflects a genuinely fatal error (e.g. the input set failing to load at all).
            if attempt == retries:
                return "ERROR:" + str(e)[:60]
            time.sleep(5)


def main():
    items = json.load(open(INPUT_SET))
    tasks = []
    for it in items:
        tasks.append(
            dict(
                chunk_id=it["chunk_id"],
                kind="spotcheck-positive",
                claim=it["pos_claim"],
                premise=it["premise"],
            )
        )
        tasks.append(
            dict(
                chunk_id=it["chunk_id"],
                kind="spotcheck-negative",
                claim=it["neg_claim"],
                premise=it["premise"],
            )
        )

    print("input_set=%s items=%d tasks=%d models=%s" % (INPUT_SET, len(items), len(tasks), MODELS))
    sys.stdout.flush()

    verdicts = {m: {} for m in MODELS}
    t0 = time.time()
    for m in MODELS:
        for i, t in enumerate(tasks):
            key = (t["chunk_id"], t["kind"], t["claim"])
            verdicts[m][key] = judge(m, t["premise"], t["claim"])
            if (i + 1) % 20 == 0:
                print(
                    "%s: %d/%d elapsed=%ds" % (m, i + 1, len(tasks), int(time.time() - t0))
                )
                sys.stdout.flush()
        print("%s: DONE" % m)
        sys.stdout.flush()

    keys = [(t["chunk_id"], t["kind"], t["claim"]) for t in tasks]
    pos_keys = [k for k in keys if k[1] == "spotcheck-positive"]
    neg_keys = [k for k in keys if k[1] == "spotcheck-negative"]

    print()
    print("--- per-model ---")
    for m in MODELS:
        pos_yes = sum(1 for k in pos_keys if verdicts[m][k] == "YES")
        neg_yes = sum(1 for k in neg_keys if verdicts[m][k] == "YES")
        print(
            "  %s: positive recall %d/%d (%.1f%%)  wrong-value false-accept %d/%d (%.1f%%)"
            % (m, pos_yes, len(pos_keys), 100 * pos_yes / len(pos_keys),
               neg_yes, len(neg_keys), 100 * neg_yes / len(neg_keys))
        )
        unparse = [k for k in keys if verdicts[m][k] not in ("YES", "NO")]
        if unparse:
            print("    unparseable/error verdicts: %d" % len(unparse))

    def and_class(key):
        vs = [verdicts[m][key] for m in MODELS]
        if all(v == "YES" for v in vs):
            return "YES"
        if all(v == "NO" for v in vs):
            return "NO"
        return "DROP"

    pos_and = [and_class(k) for k in pos_keys]
    neg_and = [and_class(k) for k in neg_keys]
    pos_correct = sum(1 for v in pos_and if v == "YES")
    pos_dropped = sum(1 for v in pos_and if v == "DROP")
    pos_wrong = sum(1 for v in pos_and if v == "NO")
    neg_correct = sum(1 for v in neg_and if v == "NO")
    neg_dropped = sum(1 for v in neg_and if v == "DROP")
    neg_wrong = sum(1 for v in neg_and if v == "YES")

    print()
    print("--- AND-ensemble (accept only if ALL models say YES; reject only if ALL say NO; else dropped) ---")
    print(
        "  positive: correct(YES) %d/%d (%.1f%%)  dropped %d/%d (%.1f%%)  wrong(NO) %d/%d"
        % (pos_correct, len(pos_keys), 100 * pos_correct / len(pos_keys),
           pos_dropped, len(pos_keys), 100 * pos_dropped / len(pos_keys),
           pos_wrong, len(pos_keys))
    )
    print(
        "  negative: correct(NO) %d/%d (%.1f%%)  dropped %d/%d (%.1f%%)  wrong(YES) %d/%d"
        % (neg_correct, len(neg_keys), 100 * neg_correct / len(neg_keys),
           neg_dropped, len(neg_keys), 100 * neg_dropped / len(neg_keys),
           neg_wrong, len(neg_keys))
    )

    n_total = len(keys)
    n_labeled = pos_correct + pos_wrong + neg_correct + neg_wrong
    n_raw_correct = pos_correct + neg_correct
    print()
    print(
        "  raw combined accuracy (dropped counted as miss): %d/%d (%.1f%%)"
        % (n_raw_correct, n_total, 100 * n_raw_correct / n_total)
    )
    print(
        "  precision-where-labeled: %d/%d (%.2f%%)"
        % (n_raw_correct, n_labeled, 100 * n_raw_correct / n_labeled if n_labeled else 0)
    )
    print(
        "  false-accept rate on negatives (ensemble wrong-YES / total negatives): %d/%d (%.2f%%)"
        % (neg_wrong, len(neg_keys), 100 * neg_wrong / len(neg_keys))
    )


if __name__ == "__main__":
    main()
