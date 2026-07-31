#!/usr/bin/env sh
# MUTANT (G0.2d) — the rule goes back to comparing a RENDERING of the path set.
#
# This is 24EXAM-P1 itself, restored: every implementation in the tree piped `git status --porcelain`
# or `git diff --name-only` into `grep '^gates/'`, and GIT ESCAPES THAT RENDERING. A non-ASCII, tab,
# backslash or double-quote character in the filename — or a rename — moves `gates/` off column zero,
# and the rule reads a builder authoring its own exam as ordinary work.
#
# A REAL BUG SOMEONE COULD SHIP: this is not a hypothetical regression, it is the state of the tree at
# 3ace4455, in five separate places, for the whole life of the project. The -z form is the unobvious
# one; a later hand simplifying "why all this xargs machinery?" back to a readable pipeline writes
# exactly this, and every reject probe made of ASCII still passes.
#
# It must NOT red the accept arms: `notgates/`, `docs/gates/` and ordinary code are still accepted by
# an ANCHORED grep. That is what separates this mutant from g02d-drop-the-anchor, and it is why the
# replacement below keeps the `^` — a mutant that reddens every arm proves nothing about which half
# of the property broke.
#
# Verified against CODE: the NUL record loop is spliced out wholesale, and its absence is checked
# afterwards along with the shell validity of the result.
set -eu

f=scripts/check-gates-protected.sh
before="$(grep -cF 'gates_hit="$(emit_paths | xargs -0 sh -c ' "${f}")"
if [ "${before}" -ne 1 ]; then
    echo "g02d-compare-the-rendering: expected exactly 1 NUL record loop in ${f}, found ${before}." >&2
    echo "                            The rule has been reshaped — re-author this mutant." >&2
    exit 1
fi

repl="$(mktemp)"
cat > "${repl}" <<'REPL'
# MUTANT g02d-compare-the-rendering — the pre-24EXAM-P1 comparison, over git's rendering
case "${mode}" in
  --staged) changed="$(git diff --cached --name-only)" ;;
  --range)  changed="$(git diff --name-only "${range_a}" "${range_b}")" ;;
  *)        changed="$(git status --porcelain | sed 's/^...//')" ;;
esac
gates_hit="$(printf '%s\n' "${changed}" | grep '^gates/' || true)"
REPL

awk -v repl="${repl}" '
  index($0, "gates_hit=\"$(emit_paths | xargs -0 sh -c ") == 1 { skip = 1 }
  skip == 1 {
    if (index($0, "_ \"${strip}\")\"") > 0) {
      while ((getline line < repl) > 0) print line
      skip = 0
    }
    next
  }
  { print }
' "${f}" > "${f}.mut"
mv "${f}.mut" "${f}"
chmod +x "${f}"
rm -f "${repl}"

if grep -qF 'gates_hit="$(emit_paths | xargs -0 sh -c ' "${f}"; then
    echo "g02d-compare-the-rendering: the NUL record loop survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g02d-compare-the-rendering' "${f}"; then
    echo "g02d-compare-the-rendering: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
if ! sh -n "${f}" 2>/dev/null; then
    echo "g02d-compare-the-rendering: the mutated rule is not valid shell. A rule that cannot RUN reds" >&2
    echo "                            every arm including the accept half, which certifies nothing." >&2
    exit 1
fi
exit 0
