#!/usr/bin/env bash
# provision-entail.sh — the operator step that pins the meaning-aware veto's four artifacts BY CONTENT into
# the signed loadout, alongside the weights. docs/design/meaning-aware-veto.md; the schema is
# services/inference.EntailArtifacts.
#
#   provision-entail.sh <entail_dir> <ollama_tag> <name> <tier> <engine> [capability] [origin] [license]
#
#   entail_dir  the directory holding scd-entail, libonnxruntime*.dylib, nli.onnx and tokenizer.json
#   the remaining arguments are provision-loadout.sh's, unchanged, and are passed straight through —
#   including [origin] and [license], which default to the literal "unknown" there rather than to a guess
#
# It emits the WHOLE document — the model entries from provision-loadout.sh plus an `entail` block — because
# a loadout assembled by pasting two half-documents together is a document nobody verified as a whole.
#
# WHY THE DIGESTS ARE COMPUTED HERE AND NOT AT BOOT. scd can hash these four paths itself at startup, and
# does when SC_ENTAIL_* is set, but a digest computed at boot only attests that the bytes have not changed
# SINCE boot — it cannot say they were ever the right bytes. Computed here, they are the operator's
# attestation, and they reach the appliance by the same signed document the weights already travel in. That
# is also what makes the specialist reachable in the FIELD: the shipped LaunchAgent injects only the
# supervisor's own two variables, so an appliance started by launchd has no SC_ENTAIL_* to read.
#
# EVERY PATH MUST BE A REGULAR FILE, and the check is here rather than left to boot: scd opens these with
# O_NOFOLLOW (core/artefact.OpenRegularNoFollow), so a symlink fails at activation with ELOOP and the box
# silently falls back to the lexical veto. A package manager's versioned dylib is usually such a link — copy
# the real file into <entail_dir> rather than linking it.
set -euo pipefail

if [ "$#" -lt 5 ]; then
  echo "usage: provision-entail.sh <entail_dir> <ollama_tag> <name> <tier> <engine> [capability]" >&2
  exit 2
fi

dir="$1"; shift
self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

if [ ! -d "${dir}" ]; then
  echo "provision-entail.sh: ${dir} is not a directory" >&2
  exit 2
fi

# The dylib carries its version in its name, so it is globbed rather than named — but exactly one must
# match. Two would make the choice silent, and this document may not be ambiguous about which bytes run.
ort=""
for c in "${dir}"/libonnxruntime*.dylib; do
  if [ -e "${c}" ]; then
    if [ -n "${ort}" ]; then
      echo "provision-entail.sh: more than one libonnxruntime*.dylib in ${dir} — remove the spare" >&2
      exit 2
    fi
    ort="${c}"
  fi
done
if [ -z "${ort}" ]; then
  echo "provision-entail.sh: no libonnxruntime*.dylib in ${dir}" >&2
  exit 2
fi

bin="${dir}/scd-entail"
model="${dir}/nli.onnx"
tokenizer="${dir}/tokenizer.json"

digest_of() {
  p="$1"
  if [ -L "${p}" ]; then
    echo "provision-entail.sh: ${p} is a SYMLINK — scd opens these O_NOFOLLOW and would refuse it at boot; copy the real file" >&2
    exit 2
  fi
  if [ ! -f "${p}" ]; then
    echo "provision-entail.sh: ${p} is missing or not a regular file" >&2
    exit 2
  fi
  shasum -a 256 "${p}" | awk '{print $1}'
}

bin_d=$(digest_of "${bin}")
ort_d=$(digest_of "${ort}")
model_d=$(digest_of "${model}")
tok_d=$(digest_of "${tokenizer}")

# The models half, produced by the ONE place that reads a real weights digest. A failure there aborts here
# (set -e over the assignment), so a loadout is never emitted without the weights half.
entries=$(sh "${self_dir}/provision-loadout.sh" "$@")

# THE TWO HALVES ARE JOINED BY A JSON PARSER, NOT BY TEXT SURGERY. What stood here dropped the sibling's
# last line with `sed '$ d'` and opened the object back up with a bare comma — correct only for as long as
# that script's formatter keeps emitting `}` alone on its final line. This document is the one an operator
# SIGNS and the appliance verifies its veto against; assembling it out of a line count is the wrong kind of
# fragile for that, and the failure it invites is a malformed signed document rather than a loud refusal.
# Parsing also means the entail block cannot silently overwrite a key the sibling already wrote.
python3 - "${entries}" "${bin}" "${bin_d}" "${ort}" "${ort_d}" "${model}" "${model_d}" "${tokenizer}" "${tok_d}" <<'PY'
import json, sys
entries, b, bd, o, od, m, md, t, td = sys.argv[1:10]
doc = json.loads(entries)
if "entail" in doc:
    sys.exit("provision-entail.sh: the loadout already carries an `entail` block — refusing to overwrite it")
doc["entail"] = {
    "bin":       {"path": b, "sha256": bd},
    "ort_lib":   {"path": o, "sha256": od},
    "model":     {"path": m, "sha256": md},
    "tokenizer": {"path": t, "sha256": td},
}
print(json.dumps(doc, indent=2))
PY
