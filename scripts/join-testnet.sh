#!/usr/bin/env bash
# Retired 2026-07-29. Keep this path as a fail-closed stub so cached commands
# cannot silently configure current main against the retired testnet.

set -euo pipefail

cat >&2 <<'EOF'
FAIL: zerone-testnet-1 was retired on 2026-12-09. There is no network to join.

This script will not initialize, reset, download, configure, or start a node.

Read:
  networks/zerone-testnet-1/README.md
  deploy/testnet/JOIN.md
  docs/VALIDATOR-GUIDE.md
EOF

exit 1
