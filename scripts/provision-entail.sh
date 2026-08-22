#!/usr/bin/env bash
# provision-entail.sh — the operator step that pins the meaning-aware veto's four artifacts BY CONTENT into
# the signed loadout, alongside the weights. docs/design/meaning-aware-veto.md; the schema is
# services/inference.EntailArtifacts.
#
#   provision-entail.sh <entail_dir> <ollama_tag> <name> <tier> <engine> [capability] > loadout.json
#
#   entail_dir  the directory holding scd-entail, libonnxruntime*.dylib, nli.onnx and tokenizer.json
#   the remaining arguments are provision-loadout.sh's, unchanged, and are passed straight through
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

# The models half, produced by the ONE place that reads a real weights digest. Its closing brace is dropped
# so the entail block joins the SAME object rather than being appended as a second document.
entries=$(sh "${self_dir}/provision-loadout.sh" "$@")
printf '%s' "${entries%$'\n'}" | sed '$ d'

cat <<EOF
  ,
  "entail": {
    "bin":       { "path": "${bin}", "sha256": "${bin_d}" },
    "ort_lib":   { "path": "${ort}", "sha256": "${ort_d}" },
    "model":     { "path": "${model}", "sha256": "${model_d}" },
    "tokenizer": { "path": "${tokenizer}", "sha256": "${tok_d}" }
  }
}
EOF
