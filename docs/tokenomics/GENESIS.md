# Genesis and Native Issuance

## Live `zerone-1` genesis

The live custodial mainnet began with **13,555 ZRN**, or **0.0061%** of the
222,222,222 ZRN hard cap:

| Holder | Genesis amount | Control and purpose |
|---|---:|---|
| Launch validator | 11,333 ZRN | 11,111 bonded self-stake plus 222 spendable gas, controlled by the launch operator |
| `zerone-ops` | 2,222 ZRN | Transferable operator float for governance deposits and onboarding operations |

These are real operator-controlled balances. The bonded stake affects
consensus, and the float can be transferred. Zerone therefore does not claim
that genesis contained “no insider position” or no privileged operational
power.

The narrower, factual claim is: **no team, foundation, investor-sale, research,
or faucet allocation was created.** Every genesis address and amount is
published in the hash-bound
[genesis manifest](../../deploy/mainnet/artifacts/GENESIS-MANIFEST.md). The
manifest currently carries no detached signature, so its hash is an audit
anchor rather than a signature claim. The custodial authority around these
balances is documented in [TRUST.md](../../deploy/mainnet/TRUST.md).

## Issuance after genesis

All wired post-genesis native minting passes through
`x/vesting_rewards.MintWithCap`, and `InitChain` rejects a bank supply above
the hard cap:

| Pathway | Module | Trigger |
|---|---|---|
| Claiming-pot claims | `x/claiming_pot` | an eligible participant claims a bootstrap or legacy authority-created general pot |
| External-work attestations | `x/substrate_bridge` | a witness reward survives its challenge window; an attestation that cites an existing knowledge fact is paid when the next block settles it, with no window (checked against source by an agent on 2026-11-10) |
| Probe-bounty pool (default/published rate 0) | `x/knowledge` | governance sets a positive rate |
| Emission periods (default/published latch 0) | `x/tokens` | governance enables and schedules a period |

The launch configuration also contained a transaction-bearing block-reward
lane in `x/vesting_rewards`. H1 `consolidation-safety-v1` preserves
vesting_rewards V1. H2 `founder-renunciation-v1` retires the lane by advancing
vesting_rewards to v2, which fixes the block, floor, and empty-block reward
fields at zero so raw transaction presence causes no mint. This retirement is
prospective; it does not erase historical supply or events.

The distinction matters:

- genesis scaffolding is disclosed operator power;
- a bootstrap pot is configuration, not a pre-funded module balance; and
- later issuance has a recorded trigger and remains under the shared cap, but
  authority-configured pots and emission periods mean the trigger is not
  universally proof of earned participation.

The protocol-default **bank** genesis built by application code may be empty.
The knowledge keeper separately materializes 47 code- and pin-bound doctrine
facts during `InitGenesis`; those facts do not carry ZRN balances. Neither
statement makes the live ceremony bank genesis empty: deployment-specific
ceremony inputs created the two balances above.

## Other roles at genesis

| Role | Genesis ZRN |
|---|---:|
| Founder protocol share | 0 at genesis because `FounderAddress` was unset; permanently retired at H2 |
| AI vault | 0 |
| Research treasury | 0 |
| Foundation | 0 |
| Faucet | 0 on `zerone-1` |
| Whitelisted agents | 0 until an authorised claim mints their seed |

Future grants to any participant, research spending, or new bootstrap
admissions require the applicable governance/authority path. H2 removes the
special founder percentage; it does not prevent an ordinary, publicly voted
grant. Source prose is not authority.

## Knowledge inception

The former external “777 axioms” catalog was deliberately removed. Application
`InitGenesis` still materializes 47 explicit doctrine facts — commitments,
mechanisms, and recursive axes from `TRUTH_SEEKING`, `TOK_SUBSTRATE`,
`USEFUL_WORK`, and `STRANGE_LOOP` — as VERIFIED, confidence-1,000,000,
axiom-distance-0 nodes. They are code- and hash-pin-bound protocol doctrine,
not a hidden general-knowledge catalog. Any additional bootstrap facts must be
explicit in the reviewed genesis and covered by the genesis audit.

## Network and ceremony boundary

`zerone-1` is an already-running network, and `zerone-testnet-1` was one until it
was retired on 2026-12-09. The
2026-07-29 source consolidation does not regenerate either genesis, deploy a
validator, or authorize a reset. Current `main` contains consensus-sensitive
changes and must enter a legacy network only through three separately
release-bound, governance-scheduled boundaries. H1 `consolidation-safety-v1`
at accepted source `65c19cd8b00bdfff9b80705b776fd0d49719398a` reaches
liquiditypool 5 while preserving vesting_rewards 1. H2
`founder-renunciation-v1` at accepted source
`36728afbf71905a077a0863b41536fa9279109dd` alone reaches vesting_rewards 2.
H3 `sdk-0.53-ibc-10` at accepted source
`335bb94f0fd54d3752dcb397263b7e84fb1116b4` follows both. The historical
genesis artifact and hash remain unchanged; see [UPGRADES.md](../UPGRADES.md).

The separate `zerone-2` process remains **NO-GO** until its signed release,
authority, halt, and ceremony gates pass. See
[`deploy/networks/zerone-2`](../../deploy/networks/zerone-2/README.md).

## Denomination metadata

Wallet and client metadata use:

```json
{
  "base": "uzrn",
  "display": "zrn",
  "name": "Zerone",
  "symbol": "ZRN",
  "denom_units": [
    {"denom": "uzrn", "exponent": 0, "aliases": ["microzerone"]},
    {"denom": "mzrn", "exponent": 3, "aliases": ["millizerone"]},
    {"denom": "zrn", "exponent": 6, "aliases": ["zerone"]}
  ]
}
```
