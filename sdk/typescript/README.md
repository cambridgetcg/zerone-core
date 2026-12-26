# @zerone-chain/sdk

TypeScript transaction codecs and interoperable identifiers for Zerone.

The source repository, `cambridgetcg/zerone-core`, is public on GitHub. The
first npm version, 0.1.1, was published on 2 November 2026 by the package
owner's own hand, with npm 2FA, from the annotated `sdk-v0.1.1` tag. It has no
npm provenance attestation. Its tarball has SHA-256
`3df235181617eb1544f7590abe6aee76c702dee48367d4fa5436e407ae7879a2`, npm shasum
`8484fd566c6d07a0a6614995417cccdbd7bdceab` and integrity
`sha512-K+tiN/efOIFfwlRoi/oREAq9/qEPBMyIidbNlPS2i7DcApnx7qnIKMYoued9EGbJi6HzMCI8hZgQTmnKo//HFw==`,
and packing the tag reproduces it byte for byte. Install an exact version, for
example:

```bash
npm install --ignore-scripts --save-exact @zerone-chain/sdk@0.1.1
```

`--ignore-scripts` stops npm from running the install scripts of the packages
it fetches; `protobufjs`, one of the SDK's dependencies, has one.

npm's staged publishing also made a placeholder version, `0.0.0-stage`, when
the package was created. It holds no code; never install it.

Later versions are staged by the repository's `publish-sdk.yml` workflow
through npm trusted publishing with `--provenance`, so a stage that cannot
attest its provenance from the public repository fails, and become public only
when a package owner approves each one with 2FA. Check a later version's
attestation on npm before relying on it. The release process, including when
the trusted publisher is configured, is in `docs/standards/OPEN_CRYPTO_SDK.md`
in the source repository. This README is packed into each release tarball, so
the copy inside 0.1.1 still describes that version's publication as a plan.

Version 0.1.0 was tagged but never published: the README packed from its tag
says the repository is private, which stopped being true on 28 October 2026,
and GitHub's ruleset for release tags refuses changing the tag.

The first release deliberately stays at the client boundary. It does not add a
consensus module, enable IBC, or expand the public gateway. It provides:

- generated codecs and message composers for every request message in
  Zerone's 20 `Msg` services;
- a registry that composes with CosmJS's standard Cosmos message types;
- a strict, bigint-safe liquidity REST and constant-product quote adapter;
- generic CAIP-2 and CAIP-10 syntax handling;
- the Cosmos namespace's direct/hashed chain-reference algorithm;
- checksum-aware `zrn` account IDs;
- canonical CIDv1 preflight for new agent-home memory references;
- bounded feegrant builders for sponsor-funded onboarding; and
- a separate validator for the `did:zrn` identifiers accepted by `x/auth`;
- registration proof-of-possession sign bytes; and
- dual-signature operational-key rotation sign bytes.

## Network support

The codecs follow the repository source this package was built from. A live
network can run older software, and a chain refuses a transaction that carries
a message field it does not know when it decodes the transaction. As checked on
2026-10-27:

| Network | Node software | Registration with identity proof | Dual-signature `MsgRotateKey` |
| --- | --- | --- | --- |
| `zerone-1` (mainnet) | Cosmos SDK v0.50.15 line | Not available | Not available; do not send |
| `zerone-dev-1` (valueless development funds) | current `x/auth` source | Available | Available |

`zerone-testnet-1`, which ran the same v0.50.15 line, was retired on
2026-12-09 (stopped at height 4959618). Archived evidence:
<https://github.com/cambridgetcg/zerone-core/releases/download/zerone-testnet-1-retired-2026-12-09/zerone-testnet-1-evidence-2026-12-09.tar.gz>
(sha256 `1a5dfbce1c7645973d6a82ba8a183cf1bc551768faab45850e480ba902732a7a`).

`zerone-1` is evolving through ordered software upgrades, each approved by
on-chain governance, and these flows reach it only with the upgrade whose
source carries them. On its upgrade ladder that is `accounting-authority-v1`,
which follows H1 `consolidation-safety-v1`, H2 `founder-renunciation-v1`
and H3 `sdk-0.53-ibc-10`. The H1, H2 and H3 sources keep the field sets and the
key-replacing rotation described below. The `zerone_auth` module reports
consensus version 1 on all of these lines, so module versions do not tell them
apart. Confirm from the network's upgrade record that `accounting-authority-v1`
has been applied, and simulate, before signing either flow.

On the v0.50.15 line that `zerone-1` runs today:

- `MsgRegisterAccount` has fields 1-6. A message carrying
  `identityProofSignature` (field 7) is expected to be refused at transaction
  decoding, including during simulation. Registration there does not prove
  possession of the identity key.
- `MsgRotateKey` has fields 1-3, and that line's source replaces the account's
  secp256k1 transaction public key with the new Ed25519 key, which its
  signature verification does not accept. The generated codec omits a zero
  expiry and an empty confirmation, as proto3 does, so a rotation built without
  them would decode, and could simulate successfully, on that line. Do not send
  `MsgRotateKey` to these networks until `accounting-authority-v1` has been
  applied there.

The registry and composers carry no network policy. Gate each message by the
network your application has confirmed.

## Use the transaction registry

```ts
import { defaultRegistryTypes, GasPrice, SigningStargateClient } from "@cosmjs/stargate";
import { createZeroneRegistry } from "@zerone-chain/sdk/registry";

const client = await SigningStargateClient.connectWithSigner(rpc, directSigner, {
  gasPrice: GasPrice.fromString("1uzrn"),
  registry: createZeroneRegistry(defaultRegistryTypes),
});
```

`defaultRegistryTypes` is important: omitting it would leave standard messages
such as `/cosmos.bank.v1beta1.MsgSend` and the Cosmos SDK feegrant messages out
of the registry. Zerone uses the standard
`/cosmos.feegrant.v1beta1.MsgGrantAllowance` and `MsgRevokeAllowance` types; no
chain-specific fee-sponsorship codec is needed. Applications should still
require an explicit spend cap, expiry, and allowed-message list before signing
a grant, and should re-query the exact grant before setting `StdFee.granter`.

Typed composers are isolated behind a second entry point:

```ts
import {
  liquidityPool,
  liquidityPoolMessages,
} from "@zerone-chain/sdk/messages";

const message = liquidityPoolMessages.fromPartial.swap({
  sender: "zrn1…",
  poolId: "pool-1",
  tokenInDenom: "uzrn",
  tokenInAmount: "1000000",
  minTokenOut: "1",
} satisfies liquidityPool.MsgSwap);
```

The generated custom messages support protobuf/direct signing. This package
does not claim legacy Amino converters for them.

Current source also records immutable `reviewPolicyVersion` on claims and
rounds: `0` preserves predecessor terms and `1` selects equal-account, valid-review
fee settlement after the named review-neutrality boundary. This field is separate
from `commitmentScheme`; do not infer economics from the hash version or height.
New contribution records use `attributionPolicyVersion=1` for owner declarations
without computed valuation. The generated codecs preserve these fields. These
source capabilities do not establish availability on the legacy live network.

## Reasoned review commitments

`knowledge-record-integrity-v1` gives newly created rounds `commitment_scheme=2`.
Query the target round first: existing scheme-0 rounds retain the legacy hash,
and unknown schemes must be refused. The helpers below are exclusively scheme 2.
They prepare bytes locally and do not query, sign or broadcast a transaction.

```ts
import { computeReviewCommitmentV2, makeReviewRevealV2 } from "@zerone-chain/sdk";

// round is the queried scheme-2 round; reviewer is the transaction signer.
const review = {
  chainId: round.commitmentChainId,
  roundId: round.id,
  verifier: reviewer,
  vote: "accept" as const,
  confidence: 800_000n,
  salt: crypto.getRandomValues(new Uint8Array(32)),
  attestation: {
    methodId: "M-COMPUTATIONAL", // optional, registered methodology
    reason: "I ran the cited date-parser fixture and checked its outputs.",
    evidenceIds: [publicEvidenceReference],
    scope: "Only the stated input cases and implementation version.",
  },
};
const commitHash = computeReviewCommitmentV2(review);
const reveal = makeReviewRevealV2(review);
```

Keep the exact salt and attestation privately until the reveal phase; publish only
material you may share. Commit/reveal transaction messages must name the same
reviewer and round. The hash binds the original round chain, round ID, canonical
reviewer address bytes, vote, confidence, salt and every attestation field in
submitted order. Reasons are required and bounded; they are assertions of what
was checked, not evidence of reviewer independence or proof that work occurred.
Registered methods and evidence references do not automatically establish truth.

An exported/imported in-flight round retains its original
`commitment_chain_id`; use that stored value for the hash. SDK transaction signing
still uses the current destination chain ID. Legacy review confidence and reasons
remain absent in historical records; this release does not fabricate them.

The CLI queries the round by default and requires `--review-reason` for scheme 2.
`--review-method`, `--review-scope` and repeated `--review-evidence` preserve exact
text/order. For offline generation explicitly provide `--commitment-scheme 2`
and `--commitment-chain-id` from the round, or `--commitment-scheme 0` for a known
legacy round. Query failure never silently selects the legacy format. Ordinary
claim `methodId`/`reasoningTrace`, relation methods and challenge evidence are
retained after activation; installing this SDK alone does not activate a network.

## Query and quote liquidity

The handwritten liquidity entry point complements the generated transaction
codecs without adding another runtime dependency:

```ts
import {
  ZeroneLiquidityRestClient,
} from "@zerone-chain/sdk/liquidity";

const liquidity = new ZeroneLiquidityRestClient({
  baseUrl: "https://rest.example",
  fetch, // injectable for browsers, servers, tests, or an authenticated gateway
});

const prepared = await liquidity.prepareExactInSwap({
  sender,
  poolId: "pool-7",
  tokenInDenom: "uzrn",
  tokenInAmount: "100000",
  expectedTokenOutDenom: "uatom",
  slippageMillionths: 5_000n, // 0.5%
  lifetimeBlocks: 20n,
});

await client.signAndBroadcast(
  sender,
  prepared.plan.messages,
  "auto",
  "",
  prepared.plan.timeoutHeight,
);
```

All token amounts are canonical positive decimal strings and are calculated
with `bigint`; values never pass through JavaScript `number`. The pool's legacy
`swap_fee_bps` field actually uses a 1,000,000 scale, so the public adapter
calls it `swapFeeMillionths`. The exact-in implementation matches the chain's
scaled-integer order:
`weightedIn = tokenIn * (1_000_000 - feeMillionths)`, then
`reserveOut * weightedIn / (reserveIn * 1_000_000 + weightedIn)`. This keeps
fractional curve fees effective even when the separately reported whole-unit
`feeAmount` rounds to zero. Price impact is measured against the post-fee
infinitesimal quote, so the configured fee is not mislabeled as market impact.
The slippage helper always produces a nonzero `min_token_out`.

Local `quoteExactIn` estimates are fail-closed: only a v4-or-later pool
explicitly reporting `ACTIVE` is quotable, its persistent lock must be clear,
and the calculated output must leave the governed minimum reserve. A pre-v4
response with no lifecycle field is labelled `PRE_V4`, not silently assumed
active. `SWAPS_PAUSED`, `EXIT_ONLY`, `CLOSED`, and `UNSPECIFIED` are also
rejected. Closed pool records remain readable tombstones with zero reserves and
supply. A local estimate is never the authority for a signed minimum output.

`prepareExactInSwap` calls the chain's checked `simulateSwap`, verifies the
selected output denom, derives slippage from that result, and makes the query's
observed block height the base of the transaction timeout. Simulation checks
the current pool state, reserve floor, and both input/output denoms' x/bank
send-enabled state, but reserves nothing. The REST server or authenticated
gateway must expose a canonical positive height in `X-Cosmos-Block-Height` or
`Grpc-Metadata-X-Cosmos-Block-Height`; preparation fails closed when it is
missing, malformed, or conflicting. Only delivery checks the sender's balance
and re-runs all controls against final state after intervening transactions.

The Params wire field `protocol_fee_bps` is also a 1,000,000-scale PPM value.
Consensus v5 fixes it to zero: `feeDisclosure.policy` is `NO_PROTOCOL_SKIM`,
`protocolFeeAmount` is zero, and the full floor-rounded reported fee remains in
pool reserves for LP holders. Older state may report a nonzero configured
value. That legacy policy skimmed
`floor(feeAmount * protocolFeeMillionths / 1_000_000)` only for `uzrn` input
and sent a positive result to `fee_collector`; counter-denom input transferred
no protocol fee. The disclosure models both cases from freshly queried Params
without guessing a consensus version. The executed swap event remains the
authority for the actual delivered `protocol_fee`.

The REST client also exposes bounded pool/pagination, params, simulation, and
TWAP queries. Treat `windowUsed` returned by a TWAP query as authoritative; the
configured parameter alone is not proof that a requested rolling window was
served. Billing price discovery is disabled and fail-closed when
`billingQuoteDenoms` is empty. A nonempty list only configures candidates:
live eligibility additionally requires an ACTIVE pool, both denoms
send-enabled, the reserve floor, and a complete configured TWAP. The returned
price is a raw base-unit ratio scaled by 1,000,000; consumers must apply the
governed quote-denom exponent/conversion policy. Pool creation is independently
disabled unless `allowedPoolDenoms` contains a pending one-shot grant for the
counter-denom and `poolCreators` contains the funding account. Successful
creation consumes the denom grant; the creator entry persists, so replacement
of a closed pair requires governance to re-admit that counter-denom.

External routing is injected through the narrow `ExactInLiquidityAdapter`
interface. An application can implement that interface with an Osmosis client
or another router; this package deliberately does not import one or imply that
an external quote shares Zerone's execution semantics.

## Admit, then create, a governed pool

Governance grants one pool creation per counter-denom and admits
creator/funder accounts by updating the full liquidity Params. It does not
impersonate a creator or debit the gov module account. Query Params immediately
before building because Cosmos `MsgUpdateParams` replaces every field:

```ts
import {
  createLiquidityAdmissionProposal,
  createPoolMessage,
} from "@zerone-chain/sdk/liquidity";

const currentParams = await liquidity.params();
const proposal = createLiquidityAdmissionProposal({
  authority: liquidityModuleAuthority,
  proposer: sender,
  currentParams,
  allowedPoolDenoms: ["uatom"],
  poolCreators: [sender],
  initialDeposit: [{ denom: "uzrn", amount: "5000000" }],
  title: "Admit the ZRN / ATOM pool",
  summary: "Admit one counter-denom and one creator without changing fees.",
});

// After the proposal passes, query Params again and verify the pending
// one-shot denom grant plus the persistent creator admission.
const admittedParams = await liquidity.params();
const createPool = createPoolMessage({
  creator: sender,
  denomA: "uzrn",
  denomB: "uatom",
  amountA: "10000000000",
  amountB: "20000000000",
  params: admittedParams,
});

await client.signAndBroadcast(sender, [createPool], "auto");
```

Use `defaultRegistryTypes` for the outer standard governance message and the
Zerone registry for custom messages. The helper validates encoding and
canonical values, not governance authority. Obtain the authority from trusted
chain configuration. The admission helper preserves fee, reserve, TWAP,
billing-oracle, and capacity fields from `currentParams` while replacing only
the one-shot denom-grant set and persistent creator allowlist.

The creator signs `MsgCreatePool` and supplies `amountA` and `amountB` from
that account. A proposal deposit never supplies pool liquidity. v4 rejects
custom per-pool fees, so `createPoolMessage` always encodes
`swapFeeBps: 0n`; the module resolves its governed default at execution. The
builder also refuses a stale Params object without both a pending denom grant
and an admitted creator, but the chain remains authoritative and rechecks them
at delivery.

## Use chain and account identifiers

```ts
import {
  asExistingZeroneDid,
  defineZeroneNetwork,
  zeroneAccountId,
} from "@zerone-chain/sdk/caip";

// Declare this from trusted node/network configuration.
const network = defineZeroneNetwork("zerone-1");
// network.chainId === "cosmos:zerone-1"

const accountId = zeroneAccountId(
  network,
  "zrn16sp9l62q9jmetsheus8zpjm77zulnlcr26hnkf",
);
// cosmos:zerone-1:zrn16sp9l62q9jmetsheus8zpjm77zulnlcr26hnkf

const identity = {
  accountId,
  did: asExistingZeroneDid(
    "did:zrn:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
  ),
};
```

CAIP-2 and CAIP-10 are final generic standards. Their Cosmos namespace profiles
remain drafts, and the current address draft names the `cosmos` HRP rather than
chain-specific SDK prefixes. The SDK therefore describes `zrn` validation as a
Zerone profile over valid generic CAIP-10 syntax. It also keeps `did:zrn`
separate from the CAIP account address: Zerone accepts that identifier on-chain,
but has not published a W3C DID method specification.

`cosmosChainId` remains available for generic Cosmos identifiers.
`zeroneAccountId` deliberately requires a `ZeroneNetwork` declared by the
application, so a valid `zrn` address cannot accidentally be labelled as
belonging to an unrelated Cosmos network. Use the chain ID reported by the
connected node. A network relaunched under a new chain ID is a different CAIP-2
chain, even if state and addresses carry over. Software upgrades that keep
the chain ID keep the CAIP-2 identifier.

## Validate memory CIDs before signing

```ts
import { asZeroneMemoryCid, parseCanonicalCidV1 } from "@zerone-chain/sdk/cid";

const memoryCid = asZeroneMemoryCid(
  "bafzbeigai3eoy2ccc7ybwjfz5r3rdxqrinwi4rwytly24tdbh6yk7zslrm",
);
const details = parseCanonicalCidV1(memoryCid);
// details.codec, details.multihashCode, details.digestBytes
```

The helper requires CIDv1 in Zerone's chosen lowercase-base32 representation
and applies `x/home`'s current 256-byte text limit. CID itself permits other
multibase strings for the same identifier. Parsing validates only the content
address structure; it does not hash the referenced bytes or establish their
availability, authenticity, or confidentiality.

This helper is opt-in. The generated `MsgUpdateMemoryCID` codec still accepts a
plain string, while the Go CLI invokes the preflight automatically. Current
validator consensus continues to accept historical opaque memory references
until a coordinated upgrade defines and audits a chain-wide policy.

## Sponsor bounded onboarding fees

```ts
import { defineZeroneNetwork } from "@zerone-chain/sdk/caip";
import {
  makeBoundedFeeGrant,
  makeRevokeFeeGrant,
  makeSponsoredFee,
} from "@zerone-chain/sdk/feegrant";

const network = defineZeroneNetwork("zerone-1");
const granter = "zrn16sp9l62q9jmetsheus8zpjm77zulnlcr26hnkf";
const grantee = "zrn1qypqxpq9qcrsszg2pvxq6rs0zqg3yyc5s75sh2";

const grant = makeBoundedFeeGrant({
  network,
  granter,
  grantee,
  spendLimit: [{ denom: "uzrn", amount: "100000" }],
  expiration: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000),
  allowedMessageTypeUrls: ["/zerone.claiming_pot.v1.MsgClaim"],
});

// Sign and broadcast `grant` as the granter. Standard feegrant codecs are in
// CosmJS's defaultRegistryTypes.

const fee = makeSponsoredFee({
  network,
  granter,
  amount: [{ denom: "uzrn", amount: "2500" }],
  gas: "200000",
});
// Sign and broadcast the allowed onboarding message as `grantee`, passing
// `fee` to SigningStargateClient.signAndBroadcast.

const revoke = makeRevokeFeeGrant({ network, granter, grantee });
```

The grant builder always nests a finite `BasicAllowance` inside an
`AllowedMsgAllowance`. It requires a positive spend limit, a future expiry,
and one or more exact protobuf message type URLs. Its policy currently
allowlists only `/zerone.claiming_pot.v1.MsgClaim`; every other type, including
nested authorization envelopes, is rejected until its signer and authority
behavior receives a separate review. It also rejects duplicate or noncanonical
coins, wildcard-like URLs, and self-grants. Applications that intentionally
need another allowance shape can use the standard Cosmos feegrant codecs
directly and own that broader policy.

Feegrant pays transaction fees only: it does not let the grantee sign messages
as the granter. The helper does not query, broadcast, or prove that the
allowance exists; applications should query the connected chain, show the
budget and expiry to both parties, and handle revocation. These guardrails are
client policy rather than new consensus validation, so lower-level Cosmos SDK
clients can still construct other allowance shapes. Sponsored gas is capped at
CosmJS's exact Int53 range so every accepted fee remains signable by the pinned
client. Expiry is checked against the application's wall clock while block time
is authoritative, so callers should leave a practical clock-skew and inclusion
margin. Use a direct protobuf signer; CosmJS 0.39 does not provide legacy Amino
feegrant converters. CosmJS applications can use `setupFeegrantExtension` from
`@cosmjs/stargate` for allowance queries.

## Prove identity-key possession during registration

```ts
import { toHex } from "@cosmjs/encoding";
import {
  accountRegistrationProofSignBytes,
  auth,
} from "@zerone-chain/sdk/messages";

const identityPublicKey = await identityKeyCustody.publicKey(); // 32 bytes.
const publicKey = toHex(identityPublicKey);
const did = `did:zrn:${publicKey}`;
const accountType = "agent" as const;
const metadata = "";
const proofBytes = accountRegistrationProofSignBytes({
  chainId, // From trusted configuration, matched to the node's reported chain ID.
  sender,
  did,
  identityPublicKey,
  accountType,
  metadata,
});
const identityProofSignature = await identityKeyCustody.sign(proofBytes);

const registration = auth.MsgRegisterAccount.fromPartial({
  sender,
  did,
  publicKey,
  accountType,
  operationalKeyHash: "", // The chain derives the canonical SHA-256 value.
  metadata,
  identityProofSignature,
});
```

The identity key signs the exact chain ID, sender, self-certifying DID, raw
identity public key, account type, and metadata. The normal Cosmos signature on
the containing `TxRaw` is also required. This proof prevents a funded account
from registering someone else's public identity key or occupying its DID
without possessing the corresponding private key. The chain stores this
identity key as operational-key version 1 and derives its lowercase SHA-256
commitment; `operationalKeyHash` may be empty, but a supplied value must match.

The helper requires a 32-byte key and exact `did:zrn:<64-lower-hex>` binding.
Obtain the key from a real Ed25519 implementation: validators additionally
reject noncanonical, off-curve, small-order, and mixed-order points. Preserve
the metadata bytes exactly between proof construction and the message, require
a 64-byte signature from custody, simulate, and set a transaction timeout
height before signing the final `TxRaw`.

Registration is permanent. The chain binds the address to this identity key and
DID once; no message replaces either later, and only the operational key can
rotate. Keep the identity key in long-lived custody. Account type `system`
freezes the account at registration. The chain then refuses every transaction
the account signs, and only the governance authority can unfreeze it.
Simulation skips that check, so a refused transaction can still simulate
successfully. Do not offer `system` to wallet users. The chain also limits
`metadata`, to 1,024 bytes under default parameters.

## Authorize an operational-key rotation

```ts
import {
  auth,
  keyRotationAcceptanceSignBytes,
  keyRotationAuthorizationSignBytes,
} from "@zerone-chain/sdk/messages";

const currentKeyVersion = 7; // Query the connected chain immediately before use.
const observedBlockTimeUnix = 1_788_448_000n; // Parse the latest block header.
const authorizationExpiresAtUnix = observedBlockTimeUnix + 300n;
const newOperationalKey = await newOperationalKeyCustody.publicKey(); // 32 bytes.

const rotationProof = {
  chainId, // From trusted configuration, matched to the node's reported chain ID.
  sender,
  currentKeyVersion,
  newOperationalKey,
  authorizationExpiresAtUnix,
};
const authorizationBytes = keyRotationAuthorizationSignBytes(rotationProof);
const authorizationSignature = await operationalKeyCustody.sign(
  authorizationBytes,
);
const acceptanceBytes = keyRotationAcceptanceSignBytes(rotationProof);
const newKeyConfirmationSignature = await newOperationalKeyCustody.sign(
  acceptanceBytes,
);

const message = auth.MsgRotateKey.fromPartial({
  sender,
  newOperationalKey,
  authorizationSignature,
  authorizationExpiresAtUnix,
  newKeyConfirmationSignature,
});
```

The current Ed25519 operational key signs a domain-separated authorization and
the proposed key signs a separately domain-separated acceptance of the same
fields. The account's normal Cosmos signer then signs the containing `TxRaw`.
All three signatures are required. Both Ed25519 proofs bind the chain ID,
sender, current key version, replacement key, and expiry. Validators compare
the expiry only with consensus block time and reject it when expired or more
than ten minutes ahead. The bounded future window is not evidence of when a
proof was physically signed. A successful rotation increments the key version,
making both proofs single-use. Operational keys are independent of the
account's secp256k1 transaction key, which rotation does not replace.

The helper builds sign bytes only. It does not query state, choose a safe
expiry, access an Ed25519 private key, sign `TxRaw`, or broadcast. Re-query the
current key version, use an expiry with an inclusion margin inside the
ten-minute limit, verify both 64-byte custody-provider signatures, ensure the
new key differs from the current key, and require custody to return a canonical
prime-subgroup Ed25519 public key. Validators recheck the key and both
signatures before rotating. Simulate the final message and set a transaction
timeout height.

After an account's first rotation, the chain requires a cooldown before the next
one (`key_rotation_cooldown`, 111 blocks under default parameters), and it
checks the cooldown only after verifying both signatures. Read the parameter
and the account's last rotation before asking custody to sign. The chain also
refuses rotation when the current key version is 0 or 4294967295, although the
helper accepts 4294967295 (it refuses 0).

## Parse an unsigned provenance projection

```ts
import {
  parseUnsignedZeroneInTotoStatement,
} from "@zerone-chain/sdk/provenance";

const parsed = parseUnsignedZeroneInTotoStatement(json, {
  manifestId: selectedManifestId,
  observedOnChainId: connectedChainId,
});
```

This parser accepts only Zerone's bounded in-toto Statement v1 profile and
requires caller-pinned manifest and observed-chain values. Its result is
explicitly unsigned: `authenticated` and `signatureVerified` remain `false`.
The parser does not fetch URLs, verify Sigstore material, or turn a current
state projection into historical proof.

For positive `cartelResolutionCount`, the parser accepts both the corrected
**domain-level warning** and the exact legacy v1 wording, with a matching count.
It preserves the received explanation verbatim; accepting older wording does
not establish that this manifest's specific adjudication panel was compromised.
Domain overlap alone cannot establish that link. Count, grade, bounds and
caller-pin checks remain strict; the predicate URI and unsigned assurance do
not change.

The shared `tests/fixtures/provenance-domain-warning.json` is synthetic output
from the application's real query method, checked by
`TestTrainingProvenanceDomainWarningComposition` and the SDK source/packed-export
tests. It is not a live response or independent review evidence.

### Predicate v2: warning grade and review coverage

In predicate v1, `trustGrade` `A` means none of three counted warning signals
is present. It is not evidence that the manifest's facts were reviewed: a
manifest of doctrine facts or other facts without a claim ID, which no
verification round reviewed, grades `A`. Predicate v2 reports two readings and no combined letter. Source
for v2 is in this repository; a released package version that contains it is
not asserted here.

```ts
import {
  parseUnsignedZeroneInTotoStatementV2,
} from "@zerone-chain/sdk/provenance";

// JSON from /zerone/training_provenance/v1/in-toto-v2/<manifest-id>
const parsed = parseUnsignedZeroneInTotoStatementV2(json, {
  manifestId: selectedManifestId,
  observedOnChainId: connectedChainId,
});
const { warningGrade, reviewState } = parsed.statement.predicate.certificate;
```

- `warningGrade` and `warningExplanation` are the v1 rubric and wording. They
  must not be read as review.
- `reviewedFactCount` counts included fact IDs whose fact has a claim and a
  retained verification round with at least one revealed vote.
  `unreviewedFactCount` counts every other included ID; `missingFactCount`
  (IDs with no fact in the store) and `doctrineFactCount` (doctrine without a
  claim) are subsets of it.
- `reviewState` is `reviewed`, `partly_reviewed`, `unreviewed` or `empty`.
- The review reading counts directly included fact IDs only. Included trace,
  pair, drift-augmentation and normative-commitment IDs, and a composed
  manifest's parent, are not counted, so `reviewed` or `empty` says nothing
  about them.

The v2 parser is as strict as v1: exact keys, caller pins, and the warning
grade, review state and both explanations recomputed from the counts. Each
parser refuses the other predicate type. A revealed vote records that review
took place; it does not show that the fact is true. The shared
`tests/fixtures/provenance-v2-review-coverage.json` is synthetic output from
the real query method, checked by
`TestTrainingProvenanceV2ReviewCoverageComposition`.

## Retained claim history

`queryClaimHistory` reads the bounded `zerone.knowledge.v1.Query/ClaimHistory`
response from a compatible node. Supply a protobuf transport; the helper does
not choose an endpoint, connect a wallet, sign, broadcast, or modify state.
For example, with your already-configured CosmJS `QueryClient`:

```ts
import { createProtobufRpcClient } from "@cosmjs/stargate";
import { queryClaimHistory } from "@zerone-chain/sdk";

const history = await queryClaimHistory(
  createProtobufRpcClient(queryClient),
  claimId,
  { expectedChainId: "zerone-local-1", maximumResponseBytes: 8 * 1024 * 1024 },
);
console.log(history.chainId, history.blockHeight, history.record);
```

The caller configures the transport's endpoint, timeouts and network response
limits. Its only required method is
`request(service, method, data: Uint8Array): Promise<Uint8Array>`. The SDK adds no
CosmJS runtime dependency. This query is not exposed through the existing
`zerone.ai` REST allowlist, and its presence in source does not activate it on
the legacy network.

Claim IDs are opaque, nonempty UTF-8 of at most 256 bytes; they are not trimmed.
An optional positive `expectedHeight` bigint sets `at_block_height` and requires
the same returned height. The transport must itself select an available SDK
context at that height: the option cannot load pruned history or turn a latest
query into a historical query. Chain and height labels are endpoint assertions,
not authenticated state or transaction inclusion proofs.

The reader returns the full decoded records, including reasons, evidence,
reviews, canonical edge metadata, retained transitions, missing-round IDs and
direct related-claim links. A missing historical claim remains absent; the
helper does not infer a reason, complete retention, scientific truth or payment.
It checks the response byte limit before decoding, enforces envelope and record
identity consistency, and requires byte-identical protobuf re-encoding. Unknown
fields and noncanonical encodings therefore refuse as a source-compatibility
mismatch rather than silently losing fields. Repeated reads need not observe
the same state unless the caller selects the same retained query context.

## Develop

```bash
npm ci
npm run check
npm run build
npm run check:publish
```

`check:publish` runs the package's normal `npm pack` lifecycle, installs that
exact tarball into a fresh temporary strict NodeNext project, and type-checks
and executes imports from the root, `caip`, `cid`, `feegrant`, `liquidity`,
`messages`, `provenance`, and `registry` public entry points. The temporary package and
consumer are removed after the gate.

Regeneration uses the package's pinned local Buf CLI:

```bash
npm run generate
npm run check
npm run build
```

The generator exports the repository's locked Buf module, runs
`@hyperweb/telescope`, and records a digest over the protobuf sources, Buf
locks, generator, and npm lock. CI rejects stale generated code and stale
distribution files.

`@hyperweb/telescope` is generation-only and is not shipped in the runtime
package. Its current CLI dependency tree contains audit findings in old glob
and interactive-console packages, so run generation only against trusted local
protobuf sources. `npm audit --omit=dev` verifies the shipped dependency graph.

## Security boundary

Codecs provide serialization, not authority or safety policy. Before exposing
custom transaction controls:

- require a direct signer and confirm the RPC-reported chain ID;
- simulate, set explicit fees and limits, and validate every chain response;
- expose `MsgRegisterAccount` only with the identity-key proof of possession
  above, on a network that verifies it (see Network support);
- expose `MsgRotateKey` only through the dual-signature, current-version,
  consensus-time-bounded flow above, and never on a network listed above as
  not supporting it; and
- do not expose substrate attestations until adapter identity equality and the
  versioned, exhaustive link commitment are enforced server-side.

The mainnet dashboard uses this SDK to validate CAIP account IDs, and
cross-checks the chain's read-only `AccountIdentifier` projection when that
query is available. It still exposes only standard bank sends, so it does not
load the custom transaction registry into that path.

## Standards

- [CAIP-2](https://standards.chainagnostic.org/CAIPs/caip-2)
- [CAIP-10](https://standards.chainagnostic.org/CAIPs/caip-10)
- [Cosmos CAIP-2 namespace draft](https://namespaces.chainagnostic.org/cosmos/caip2)
- [Cosmos CAIP-10 namespace draft](https://namespaces.chainagnostic.org/cosmos/caip10)
- [CosmJS](https://github.com/cosmos/cosmjs)
- [Telescope](https://github.com/hyperweb-io/telescope)
