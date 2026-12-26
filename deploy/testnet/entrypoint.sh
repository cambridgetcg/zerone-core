#!/usr/bin/env bash
# Fail-closed tombstone for the legacy Fly deployment path.

set -euo pipefail

cat >&2 <<'EOF'
FAIL: the zerone-testnet-1 deployment image is retired.

The network was retired on 2026-12-09. Do not seed, reset, resume, or replace
its validator.
EOF

exit 1
