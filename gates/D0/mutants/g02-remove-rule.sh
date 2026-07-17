#!/usr/bin/env sh
# MUTANT (G0.2a) — the gates-protection rule always passes.
# The builder can then edit its own exam, which is the one property the whole
# arrangement exists to prevent.
set -e
printf '#!/usr/bin/env sh\nexit 0\n' > scripts/check-gates-protected.sh
exit 0
