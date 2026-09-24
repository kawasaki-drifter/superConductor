#!/usr/bin/env python3
# 24RETR-P21 Phase-1 leg (a) -- the HOLE-1 120-control wrong-value / wall-recovery instrument,
# rebuilt against the clean gpt-oss:20b + gemma4:26b roster, registered as a G-EV entry
# (`eval/registry.json`, id `24retr-p21-wrongvalue-control-clean-pair`).
#
# Precedent: ops/24RETR-P20-evidence/judge-probe/judge_probe2_chat.py (frozen evidence, six
# byte-identical perturb() copies, not touched or imported -- gates/wrongvalue-perturb/CONTRACT.md's
# own "why a new unit" section). This script keeps that instrument's task shape (wall-recovery tasks
# from wall-characterisation-raw.json's 352 rows, plus a capped batch of wrong-value controls) but
# swaps the frozen single-pick perturb() for the widened, reviewer-accepted eval.wrongvalue_perturb.
# perturb_classes() (24RETR-P22/P23/P24, G-WVP-a..f all GREEN) -- D-22's own instruction was to widen
# coverage before spending the live-pipeline cost on the narrow version.
#
# gemma4:26b think-mode bugfix folded in (same as eval/spotcheck_regrade_p21.py): ollama defaults
# think=true for any model with the thinking capability; unset, gemma4:26b burns its whole
# num_predict budget on hidden reasoning and returns empty content. Sent explicitly false for both
# models -- harmless for gpt-oss:20b.
import json
import os
import re
import sqlite3
import sys
import time
import urllib.request

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
from eval.wrongvalue_perturb.perturb import perturb_classes  # noqa: E402

MODELS = ["gpt-oss:20b", "gemma4:26b"]
OLLAMA_URL = "http://" + os.environ.get("OLLAMA_HOST", "127.0.0.1:11434") + "/api/chat"
CORPUS_DB = "/private/tmp/p19-measure/corpus-p19-copy.db"
CONTROL_CAP = 120


def repo_root():
    d = os.path.dirname(os.path.abspath(__file__))
    while True:
        if os.path.isfile(os.path.join(d, "go.mod")):
            return d
        parent = os.path.dirname(d)
        if parent == d:
            raise SystemExit("go.mod not found walking up from " + __file__)
        d = parent


INPUT_SET = os.path.join(
    repo_root(), "ops", "24RETR-P20-evidence", "wall-characterisation-raw.json"
)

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
            "messages": [{"role": "user", "content": PROMPT.format(p=premise, c=claim)}],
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
            return parse_verdict(msg.get("content") or msg.get("thinking") or "")
        except Exception as e:  # noqa: BLE001 -- recorded as a verdict, not raised, so one call's
            # transient failure doesn't abort the rest of the batch; a genuinely fatal error (the
            # input set failing to load, the corpus DB missing) still surfaces via SystemExit below.
            if attempt == retries:
                return "ERROR:" + str(e)[:60]
            time.sleep(5)


def build_tasks():
    rows = json.load(open(INPUT_SET))
    if not os.path.exists(CORPUS_DB):
        raise SystemExit(
            "corpus DB not found at %s -- this instrument needs the rebuilt "
            "p19-measure store (HOLE-1); see OPEN-FINDINGS.md 24RETR-P21 and D-22 Part B" % CORPUS_DB
        )
    db = sqlite3.connect(CORPUS_DB)
    db.row_factory = sqlite3.Row

    def premise(chunk_id):
        row = db.execute("select text from corpus_chunk where id=?", (chunk_id,)).fetchone()
        return row["text"][:6000] if row else None

    wall_tasks = []
    for r in rows:
        p = premise(r["chunk_id"])
        if not p:
            continue
        kind = "wall-" + (r["prod_zero_reason"] or "none") if r["prod_score"] == 0 else "sanity-positive"
        wall_tasks.append(
            dict(chunk_id=r["chunk_id"], kind=kind, claim=r["claim"], premise=p)
        )

    control_tasks = []
    class_counts = {}
    for r in rows:
        if len(control_tasks) >= CONTROL_CAP:
            break
        p = premise(r["chunk_id"])
        if not p:
            continue
        for member in perturb_classes(r["claim"]):
            if len(control_tasks) >= CONTROL_CAP:
                break
            control_tasks.append(
                dict(
                    chunk_id=r["chunk_id"],
                    kind="control-wrong-value",
                    wvp_class=member["class"],
                    claim=member["text"],
                    premise=p,
                    tag=member["tag"],
                )
            )
            class_counts[member["class"]] = class_counts.get(member["class"], 0) + 1

    db.close()
    return wall_tasks, control_tasks, class_counts


def main():
    wall_tasks, control_tasks, class_counts = build_tasks()
    tasks = wall_tasks + control_tasks

    print(
        "input_set=%s wall_tasks=%d control_tasks=%d (by class: %s) models=%s"
        % (INPUT_SET, len(wall_tasks), len(control_tasks), class_counts, MODELS)
    )
    sys.stdout.flush()

    verdicts = {m: {} for m in MODELS}
    t0 = time.time()
    for m in MODELS:
        for i, t in enumerate(tasks):
            key = (t["chunk_id"], t["kind"], t["claim"])
            verdicts[m][key] = judge(m, t["premise"], t["claim"])
            if (i + 1) % 20 == 0:
                print("%s: %d/%d elapsed=%ds" % (m, i + 1, len(tasks), int(time.time() - t0)))
                sys.stdout.flush()
        print("%s: DONE" % m)
        sys.stdout.flush()

    wall_keys = [(t["chunk_id"], t["kind"], t["claim"]) for t in wall_tasks if t["kind"] != "sanity-positive"]
    sanity_keys = [(t["chunk_id"], t["kind"], t["claim"]) for t in wall_tasks if t["kind"] == "sanity-positive"]
    control_keys = [(t["chunk_id"], t["kind"], t["claim"]) for t in control_tasks]
    control_class = {(t["chunk_id"], t["kind"], t["claim"]): t["wvp_class"] for t in control_tasks}

    print()
    print("--- per-model ---")
    for m in MODELS:
        wall_yes = sum(1 for k in wall_keys if verdicts[m][k] == "YES")
        sanity_yes = sum(1 for k in sanity_keys if verdicts[m][k] == "YES")
        control_yes = sum(1 for k in control_keys if verdicts[m][k] == "YES")
        print(
            "  %s: wall-recovery %d/%d (%.1f%%)  sanity-positive %d/%d (%.1f%%)  "
            "control false-accept %d/%d (%.1f%%)"
            % (
                m,
                wall_yes, len(wall_keys), 100 * wall_yes / len(wall_keys) if wall_keys else 0,
                sanity_yes, len(sanity_keys), 100 * sanity_yes / len(sanity_keys) if sanity_keys else 0,
                control_yes, len(control_keys), 100 * control_yes / len(control_keys) if control_keys else 0,
            )
        )
        unparse = [k for k in wall_keys + sanity_keys + control_keys if verdicts[m][k] not in ("YES", "NO")]
        if unparse:
            print("    unparseable/error verdicts: %d" % len(unparse))

    def and_class(key):
        vs = [verdicts[m][key] for m in MODELS]
        if all(v == "YES" for v in vs):
            return "YES"
        if all(v == "NO" for v in vs):
            return "NO"
        return "DROP"

    true_keys = wall_keys + sanity_keys
    true_and = [and_class(k) for k in true_keys]
    true_correct = sum(1 for v in true_and if v == "YES")
    true_dropped = sum(1 for v in true_and if v == "DROP")

    control_and = [and_class(k) for k in control_keys]
    control_false_accept = sum(1 for v in control_and if v == "YES")
    control_dropped = sum(1 for v in control_and if v == "DROP")

    print()
    print("--- AND-ensemble (accept only if ALL models say YES; reject only if ALL say NO; else dropped) ---")
    print(
        "  true-claim recall (wall-recovery + sanity-positive): %d/%d (%.1f%%)  dropped %d/%d"
        % (true_correct, len(true_keys),
           100 * true_correct / len(true_keys) if true_keys else 0,
           true_dropped, len(true_keys))
    )
    print(
        "  control false-accept: %d/%d (%.2f%%)  dropped %d/%d"
        % (control_false_accept, len(control_keys),
           100 * control_false_accept / len(control_keys) if control_keys else 0,
           control_dropped, len(control_keys))
    )
    print("  control false-accept by class (D-22/G-WVP CONTRACT §6 -- report coverage, not just the total):")
    for cls in sorted(set(class_counts)):
        cls_keys = [k for k in control_keys if control_class[k] == cls]
        cls_fa = sum(1 for k in cls_keys if and_class(k) == "YES")
        print(
            "    %s: %d/%d (%.2f%%)"
            % (cls, cls_fa, len(cls_keys), 100 * cls_fa / len(cls_keys) if cls_keys else 0)
        )


if __name__ == "__main__":
    main()
