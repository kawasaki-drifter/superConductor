#!/usr/bin/env python3
"""24RETR-P4 Phase 1 Step 3a: AlignScore-large served as a grounding.Entailer over stdin/stdout
newline-JSON, mirroring cmd/scd-entail's own protocol exactly so the Go side needs no new wire format.

OFFLINE ENFORCEMENT LIVES HERE, IN LOADER CODE — not an ops instruction, not a launch-script env var
someone can forget to set. Amendment B of the 2026-09-03 DIRECTIVE: "if it wins, offline is enforced
in the loader in code with a socket-interception test — never an ops instruction. Invariant:
correctness that depends on operator discipline is a finding, not a fix." Set before any HF-touching
import happens, unconditionally, every process start.
"""
import os
os.environ["HF_HUB_OFFLINE"] = "1"
os.environ["TRANSFORMERS_OFFLINE"] = "1"
os.environ["TOKENIZERS_PARALLELISM"] = "false"

import sys
import json
import warnings
warnings.filterwarnings("ignore")

CKPT_PATH = os.path.expanduser("~/sc-verifier-bakeoff/models/alignscore-large/AlignScore-large.ckpt")
# Frozen threshold from Step 2a's bake-off (eval/verifier-bakeoff/BAKEOFF-RESULTS.md): 0.4902,
# chosen by sweeping every real cutpoint on the 101-case verifier set to maximize balanced accuracy,
# then frozen. This script owns the threshold decision internally (see main() below) so the Go side's
# existing CalibratedThreshold(0.5) constant needs no change — this adapter always reports either
# prob=1.0 (label=entailment, when the raw AlignScore score clears 0.4902) or prob=0.0 (label=neutral)
# so the downstream >=0.5 check is a pass-through, never a second, disagreeing threshold.
FROZEN_THRESHOLD = 0.4902


def main():
    from alignscore import AlignScore

    scorer = AlignScore(
        model="roberta-large",
        batch_size=1,
        device="cpu",
        ckpt_path=CKPT_PATH,
        evaluation_mode="nli_sp",
        verbose=False,
    )

    sys.stderr.write("alignscore-entail: ready, threshold=%.4f, offline enforced\n" % FROZEN_THRESHOLD)
    sys.stderr.flush()

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
            premise = req["premise"]
            hypothesis = req["hypothesis"]
            scores = scorer.score(contexts=[premise], claims=[hypothesis])
            raw = float(scores[0])
            if raw >= FROZEN_THRESHOLD:
                reply = {"label": "entailment", "prob": 1.0}
            else:
                reply = {"label": "neutral", "prob": 0.0}
        except Exception as e:  # fail closed: any error refuses, never guesses
            reply = {"label": "", "prob": 0.0, "err": str(e)}
        sys.stdout.write(json.dumps(reply) + "\n")
        sys.stdout.flush()


if __name__ == "__main__":
    main()
