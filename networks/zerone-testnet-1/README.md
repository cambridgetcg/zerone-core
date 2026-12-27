# `zerone-testnet-1`

`zerone-testnet-1` was retired on 2026-12-09 (stopped at height 4959618).
Archived evidence:
<https://github.com/cambridgetcg/zerone-core/releases/download/zerone-testnet-1-retired-2026-12-09/zerone-testnet-1-evidence-2026-12-09.tar.gz>
(sha256 `1a5dfbce1c7645973d6a82ba8a183cf1bc551768faab45850e480ba902732a7a`).

The bundle holds the 260 transactions the chain had listed when it was captured
(about 02:20 UTC that day, height 4944102), each with its inclusion proof and the
single validator's signed commit. The chain ran on to height 4959618, a figure
taken from the node's own log when it was stopped; a transaction made in between
would not be in the bundle. The former public RPC
(`http://37.16.28.121:26657`) and LCD (`:1317`) no longer answer. Testnet
state had play value only.

## Consolidation safety status

| Field | Value |
|---|---|
| Chain ID | `zerone-testnet-1` |
| Current posture | retired 2026-12-09 (stopped at height 4959618) |
| Base denomination | `uzrn` |
| Public RPC | none; `http://37.16.28.121:26657` no longer answers |
| Consolidated source | never activated on the network |
| Validator/full-node joining | closed; the network is retired |

The network predated this consolidated source release and never completed
the ordered H1 `consolidation-safety-v1`, H2 `founder-renunciation-v1`, and H3
`sdk-0.53-ibc-10` boundaries. H1 preserves vesting_rewards V1 and H2 alone
advances it to V2. Replaying the chain from genesis with the current `main`
branch is not an authorised or compatibility-tested path.

## Archived evidence

Check the bundle's digest before reading it:

```bash
curl -fsSLO \
  'https://github.com/cambridgetcg/zerone-core/releases/download/zerone-testnet-1-retired-2026-12-09/zerone-testnet-1-evidence-2026-12-09.tar.gz'
shasum -a 256 zerone-testnet-1-evidence-2026-12-09.tar.gz
# expect 1a5dfbce1c7645973d6a82ba8a183cf1bc551768faab45850e480ba902732a7a
```

Each commit in the bundle carries the signature of the network's single
validator. It shows what that validator signed, not agreement among
independent validators.

## What is closed

The network is retired, and this repository publishes no join, node, or
validator path for it:

- do not run `deploy/testnet/node-bootstrap.sh`;
- do not use current source to start a full node or validator for this chain;
- do not submit validator-admission transactions based on an old guide; and
- do not infer current parameters or economics from historical reports.

The retired join guides now point here.

The separate `zerone-2` relaunch remains **NO-GO** until its signed ceremony and
authority gates are complete; see
[`deploy/networks/zerone-2/README.md`](../../deploy/networks/zerone-2/README.md).
