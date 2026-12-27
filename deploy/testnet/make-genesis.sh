#!/usr/bin/env bash
# Retired 2026-07-29. Historical genesis material remains in git history.

set -euo pipefail
umask 077

if [[ "${ZERONE_OPERATION_CONTEXT:-genesis}" == "recovery" ]]; then
  echo "make-genesis.sh is genesis-only and must not be used for validator recovery" >&2
  exit 1
fi

cat >&2 <<'EOF'
FAIL: zerone-testnet-1 was retired on 2026-12-09.

Its chain ID belongs to that chain, whose signed history is archived. Do not
reuse it with a new genesis; a new test network needs a new chain ID.
EOF

exit 1
