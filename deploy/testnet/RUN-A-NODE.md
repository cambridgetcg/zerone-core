# Run a `zerone-testnet-1` Node — Paused

> **Retired.** `zerone-testnet-1` was retired on 2026-12-09 (stopped at
> height 4959618). Archived evidence:
> <https://github.com/cambridgetcg/zerone-core/releases/download/zerone-testnet-1-retired-2026-12-09/zerone-testnet-1-evidence-2026-12-09.tar.gz>
> (sha256 `1a5dfbce1c7645973d6a82ba8a183cf1bc551768faab45850e480ba902732a7a`).
> There is no network left to run a node for; the rest of this page is kept
> as history. Current status:
> [`networks/zerone-testnet-1`](../../networks/zerone-testnet-1/README.md).

The former bootstrap and validator instructions are retired.

`zerone-testnet-1` remains live as a legacy, play-value network, but its running
binary predates the consolidated source on `main`. The current branch includes
consensus-sensitive changes that require ordered, separately release-bound H1
`consolidation-safety-v1`, H2 `founder-renunciation-v1`, and H3
`sdk-0.53-ibc-10` upgrades. H1 preserves vesting_rewards V1; H2 alone advances
it to V2. Starting a node from current source against the legacy genesis has
not been compatibility-tested and is not authorised.

For read-only endpoint checks, use [JOIN.md](JOIN.md). Do not run
`node-bootstrap.sh`, create a validator, or replace a running network binary
from this source head.

A safe operator guide requires:

1. an exact release commit and reproducible binary digest;
2. the canonical live genesis representation and peer identities;
3. a governance-approved upgrade height;
4. pre-upgrade state and migration-marker audits; and
5. post-upgrade consensus and query verification.

General validator preparation that does not connect or mutate a network is
documented in [the validator guide](../../docs/VALIDATOR-GUIDE.md).
