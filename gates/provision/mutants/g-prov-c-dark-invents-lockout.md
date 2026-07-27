# Mutant: g-prov-c-dark-invents-lockout

**Target:** G-PROV-c (dark is the token-gated end-of-provisioning acknowledgment).

**Defect:** make dark set a flag that causes refresh (and/or ingest) to refuse afterward — i.e. invent a
provisioning lockout as the effect of "go dark."

**Why RED:** the docs give dark NO server behavioral effect. docs/00: "'Air-gapped' means no internet ...
provisioned while briefly online, and then runs dark" — dark is an ENVIRONMENTAL PROPERTY (no route to the
internet), which the operator establishes; the box does not touch/sever/probe the network. docs/02 L5.1:
"offline is the resting state ('Dark'), never an error" — Dark is the UI resting state. So refresh MUST
still work after dark. G-PROV-c asserts post-dark refresh returns 200; a lockout makes it 409 → RED.

**Certified RED 2026-07-27.** This mutant encodes the exact error corrected on 2026-07-27: an earlier
implementation made dark close the provisioning window (409 on ingest/refresh after dark), inventing a
behavior no doc specifies. The gate now guards against reintroducing it.
