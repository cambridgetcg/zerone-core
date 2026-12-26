#!/usr/bin/env bash
# Retired 2026-07-29. zerone-1 predates the consolidated source head, so a
# current-main binary must not be installed onto it without its release-bound
# upgrade packet. zerone-testnet-1 was retired on 2026-12-09.

set -euo pipefail

cat >&2 <<'EOF'
FAIL: automatic live-network bootstrap is paused.

zerone-testnet-1 was retired on 2026-12-09, and zerone-1 is an already-running
network. The consolidated main branch contains consensus-sensitive changes that require a scheduled
upgrade; building latest main and installing it directly is unsafe.

Read:
  deploy/testnet/JOIN.md
  networks/zerone-testnet-1/README.md
  docs/VALIDATOR-GUIDE.md

Use only a future join packet that pins the release commit, binary digest,
genesis representation, peer identities, and approved upgrade height.
EOF

exit 1
