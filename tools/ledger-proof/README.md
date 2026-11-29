# Offline ledger proof verifier

This Go command reads saved, read-only CometBFT RPC responses from `zerone-dev-1`,
`zerone-testnet-1`, `zerone-1`, or any chain described by an external reviewed trust-policy
file, and prints one JSON report on standard output. It has three commands:

- `transfer` checks that a `/cosmos.bank.v1beta1.MsgSend` of `uzrn` — single-signer
  secp256k1, K-of-N `LegacyAminoPubKey` multisig, or bilateral two-signer (payment plus
  counterparty 1 `uzrn` co-sign self-send), in `SIGN_MODE_DIRECT` or
  `SIGN_MODE_LEGACY_AMINO_JSON` — was included in a block, was signed by its sender(s),
  and, when asked, executed.
- `state` checks an account's balance or account record at a height against the
  application hash in the next signed header.
- `anchors` checks an ordered stream of `zr1:anc:<stream>:<counter>:<head>` anchor
  transactions (single-key or multisig), contiguous counters, monotonic heights and
  sequences, stream/header equivocation, and optional opening/closing account-state
  completeness.

It does not sign, broadcast, query a network, read a keyring or write a file. It uses this
repository's pinned Cosmos SDK and CometBFT dependencies. It generalises
`tools/research-checkpoint`, whose input rules it keeps.

## Trust

Every report has an `attested_by` object: the label, the words that go with it, the pinned
validators, the repository path or file source the pin was taken from, `policy_source`
(`compiled` or `policy_file`), and, when loaded from an external file, `policy_sha256`.
The compiled pins are in `policy.go`:

| Chain | Pinned validator address | Voting power | Pin taken from |
| --- | --- | --- | --- |
| `zerone-dev-1` | `E85D65FC900DEFEB9FF160F1E6EEA2CA00768420` | 1000000 | key: `tools/research-checkpoint/verify.go`; power: `dashboard/public/research/checkpoints/2026-09-14-demimetric-v1/chain/validators.json` (height 183706) |
| `zerone-testnet-1` | `15F0AF1ED9DD3CDCB2BC229DD4FF56FFDDCA80F8` | 100000 | key & genesis stake: `deploy/testnet/artifacts/genesis.json`; validator address: `deploy/topology/testnet/topology.json` (verified at height 4632063) |
| `zerone-1` | `93DBC1A1D9A07E67423B193395C9EB6F1E41B844` | 11111 | `deploy/legacy-observer/checkpoint/main.go`, lines 32-34 |

All three compiled entries carry the label `ONE_OPERATOR`. Its words are: one operator's
validator key signed these headers; this shows what that operator's chain recorded; it is
not independent confirmation and not a promise of finality. A valid signature from that key
is everything the proofs rest on.

A header at height H is trusted only when all of these hold:

- its chain ID is the policy's chain ID;
- the `/validators` response for H lists exactly the pinned validators, with the pinned
  keys and powers and nothing else;
- the pinned set hashes to the header's validators hash, and the header's proposer is in it;
- the header hashes to the commit's block ID, that block ID is well formed, and every
  commit signature's timestamp is one a protobuf timestamp can carry;
- every signature in the commit verifies, and the signatures for the block carry more than
  two thirds of the pinned power.

To verify a local rehearsal chain, a multi-validator set, or an updated validator set
without editing `policy.go`, pass `--policy <file>` with a strict JSON trust-policy file
holding exact keys `chain_id`, `label`, `words`, `source`, and `validators` (each an object
with `public_key_base64` and positive `voting_power`). A compiled chain ID cannot be
silently replaced: overriding a compiled pin also requires `--allow-policy-override`. The
report records `policy_source: "policy_file"`, `policy_sha256`, and `input_sha256.policy`.
A chain ID that is neither compiled nor backed by `--policy` is a usage error.

The policy pins validator keys and powers, not a genesis digest. Each check stands on one
header and its commit, and no header is linked back to genesis, so a genesis digest would
bind nothing here. `tools/research-checkpoint` reads the `zerone-dev-1` genesis to find the
key; this command reuses that key directly.

## `transfer`

Save the complete JSON-RPC envelopes from these **read-only** requests:

| Input flag | RPC request |
| --- | --- |
| `--tx` | `/tx?hash=0x<TXHASH>&prove=true` |
| `--commit` | `/commit?height=<H>` |
| `--validators` | `/validators?height=<H>&page=1&per_page=100` |
| `--block-results` | `/block_results?height=<H>` |
| `--next-commit` | `/commit?height=<H+1>` |
| `--next-validators` | `/validators?height=<H+1>&page=1&per_page=100` |

The last three go together. `--require-execution` makes them mandatory. Then state what
you expect:

```sh
go run ./tools/ledger-proof transfer --chain zerone-1 \
  --tx tx.json --commit commit.json --validators validators.json \
  --block-results block-results.json \
  --next-commit next-commit.json --next-validators next-validators.json \
  --require-execution \
  --txhash "$TXHASH" --height "$HEIGHT" \
  --sender "$SENDER" --recipient "$RECIPIENT" --amount 250 \
  --account-number "$ACCOUNT_NUMBER" --pay-digest "$REQUEST_SHA256"
```

`--amount` is a positive integer of `uzrn` without leading zeros. Give at most one of
`--memo` (the exact memo, which may be empty) and `--pay-digest` (64 lowercase hex; the
memo must then be exactly `zr1:pay:<digest>`). The account number is needed to rebuild the
signed document; use the `state` command to prove it.

For a bilateral two-signer payment (message 0: payment `MsgSend` from `--sender` to
`--recipient`; message 1: counterparty 1 `uzrn` co-sign self-send from `--counterparty` to
`--counterparty`), pass both `--counterparty` and `--counterparty-account-number`. Both
signers are verified independently (each may be a single secp256k1 key or a K-of-N
`LegacyAminoPubKey` multisig, in `SIGN_MODE_DIRECT` or `SIGN_MODE_LEGACY_AMINO_JSON`).

The report has these claims:

- **`inclusion`**: the transaction bytes hash to `--txhash`; the Merkle proof binds them to
  the header's data hash; the header at H is trusted. The proof does not bind the
  transaction's position: the same leaf and sibling hashes can also verify under another
  index and transaction count. So the index and count appear only under `execution`, once
  the committed results have fixed the count.
- **`authorisation`**: the `--tx` bytes hash to `--txhash`; they decode as a `TxRaw`
  whose canonical re-encoding is byte-identical; the body has one `MsgSend` from
  `--sender` to `--recipient` moving one coin of `uzrn` in the stated amount (plus, when
  `--counterparty` is set, a second 1 `uzrn` self-send `MsgSend` from `--counterparty`);
  each signer has either a secp256k1 key or a K-of-N `LegacyAminoPubKey` multisig of
  distinct secp256k1 keys whose derived address matches `--sender` / `--counterparty`, with
  all present signatures valid under `SIGN_MODE_DIRECT` or `SIGN_MODE_LEGACY_AMINO_JSON`
  (and, for multisig, a canonical `CompactBitArray` meeting threshold K and canonical
  `MultiSignature`). A given `--memo` or `--pay-digest` must match.
- **`execution`**: the block results at H rebuild to the last-results hash in the header at
  H+1, using only the fields CometBFT commits (code, data, gas wanted, gas used); their
  count equals the proof's transaction count; the header at H+1 is trusted, names the
  block at H as its last block, and carries the validators hash the header at H named as
  next; the result at the transaction's index is read, and the `/tx` response's result
  must agree with it. The `execution` facts give `tx_index`, `tx_count`, and `commit_time`
  (the header time of block H+1, which is the upper-bound commit timestamp of block H,
  whereas block H's own header time is block H-1's commit time).
- **`transfer_effect`**: proven only when the three claims above are proven and the
  committed result code is zero.
- **`events`** and **`logs`**: always `NOT_PROVEN`. CometBFT 0.38 commits neither.

Without the H+1 inputs, the report adds `endpoint_result`: the code the `/tx` response
states, marked `endpoint_observation_only` because no signed header binds it. A non-zero
code there makes the command exit 1, though inclusion and authorisation hold.

Authorisation is refused as unsupported, with the reason in the report, for: wrong message
count (anything other than 1, or 2 when `--counterparty` is set); any message type but
`MsgSend`; more coins, or another denom; extension options; unordered transactions and
timeout timestamps; tips; wrong signer/signature count; non-secp256k1 member or signer
keys; duplicate multisig member keys, non-canonical `CompactBitArray` or nested multisig
sign modes; any sign mode outside `SIGN_MODE_DIRECT` and `SIGN_MODE_LEGACY_AMINO_JSON`;
non-canonical protobuf, and unknown fields in message or public-key wrappers; a memo that
is not valid UTF-8.

These are reported, not judged: the fee coins, gas limit, fee payer, fee granter, timeout
height, memo, signing mode (`single_signer`, `multisig`, or `bilateral_two_signer`), and
signer sequence(s). A fee payer other than the signer(s) is reported as written.

The memo is also classified by a closed grammar:

| `memo_class` | Memo |
| --- | --- |
| `none` | empty |
| `pay` | `zr1:pay:<64 lowercase hex>` |
| `anc` | `zr1:anc:<32 lowercase hex stream>:<decimal counter from 1, no leading zeros, that fits an unsigned 64-bit integer>:<64 lowercase hex head>`, only on a transfer of exactly 1 `uzrn` from an account to itself |
| `other` | anything else, near misses included |

The class reads the signed memo. It says nothing about what a digest or head commits to.

## `state`

Save these **read-only** responses, where H is the height you want the value at:

| Input flag | RPC request |
| --- | --- |
| `--query` | `/abci_query?path="/store/<store>/key"&data=0x<KEY>&height=<H>&prove=true` |
| `--next-commit` | `/commit?height=<H+1>` |
| `--next-validators` | `/validators?height=<H+1>&page=1&per_page=100` |

The command derives the store and key from `--kind` and `--address` itself and refuses a
response for any other key or store. The layouts are the same in cosmos-sdk v0.50.15 (the
line `zerone-1` runs) and v0.53.8. Both were read from the SDK source, so the policy
entries do not name a line:

| `--kind` | Store | Key |
| --- | --- | --- |
| `balance` | `bank` | `02` ‖ one byte giving the address length ‖ address bytes ‖ denom bytes |
| `account` | `acc` | `01` ‖ address bytes |

`zeroned debug addr <address>` prints an address's bytes as hex. For a 20-byte address
and `uzrn`, the balance key is `0214` + the 40 hex characters of the address + `757a726e`.
The report repeats the derived key as `key_hex`.

```sh
go run ./tools/ledger-proof state --chain zerone-1 \
  --query query.json --next-commit next-commit.json --next-validators next-validators.json \
  --height "$HEIGHT" --kind balance --address "$ADDRESS"
```

`--denom` defaults to `uzrn` and applies only to `--kind balance`. `--address` is
lowercase bech32 with the prefix `zrn`, 20 or 32 bytes.

The query response must have code 0, the height H and the derived key. It must carry
exactly two proof operations: an `ics23:iavl` proof for that key, then an `ics23:simple`
proof for the store's root. Both run through the store's standard proof runtime
(`cosmossdk.io/store/rootmulti.DefaultProofRuntime`) against the app hash in the trusted
header at H+1. With a value, the operations prove that the key holds it. Without one, they
prove that the key is absent. The proof format is the same in `cosmossdk.io/store` v1.1.1
(the older line) and v1.1.2.

The claims are `app_hash` and `stored_value`, then:

- **balance**: `x/bank` stores a non-zero balance as decimal text and deletes a zero one.
  A proven absence is therefore reported as a proven balance of `0` with
  `"stored": false`. A stored value that is not canonical decimal text, such as an older
  coin encoding, is `NOT_PROVEN`.
- **account**, **account_number**, **sequence**: a plain
  `/cosmos.auth.v1beta1.BaseAccount` that names `--address` gives its address, account
  number and sequence. A proven absence gives `"exists": false`, and number and sequence
  are `NOT_APPLICABLE`. Any other account type is reported by its type URL, with account
  number and sequence `NOT_PROVEN`.

The SDK refuses proof queries at height 1 or below. A node can prune old heights, so save
the state proof and the header at H+1 promptly.

## `anchors`

`anchors` verifies an ordered manifest of `zr1:anc:<stream>:<counter>:<head>` 1 `uzrn`
self-sends published by `--publisher` (single secp256k1 or K-of-N multisig):

```sh
go run ./tools/ledger-proof anchors --chain zerone-1 \
  --manifest manifest.json --stream "$STREAM_HEX32" \
  --publisher "$PUBLISHER" --account-number "$ACCOUNT_NUMBER" \
  --require-execution --require-completeness
```

`manifest.json` uses relative paths resolved beneath the manifest's directory (absolute
paths and `..` traversals are refused) and accepts exact keys:

- `entries`: nonempty array (up to 1024) of objects with `counter`, `head` (64 lowercase
  hex), `txhash`, `height`, `tx`, `commit`, `validators`, and optionally the execution group
  `block_results`, `next_commit`, `next_validators`.
- `conflicting_commits` (optional, up to 256): additional `{height, commit, validators}`
  commits checked against the same trust policy to detect validator header equivocation at
  any verified height.
- `opening_state` and `closing_state` (optional pair): `{height, query, next_commit,
  next_validators}` `account` state proofs bounding the publisher's account sequence before
  the first anchor and at or after the last anchor.

Claims (`schema: zerone.ledger-proof/anchors/v1`):

- **`entries`**: every entry verifies as a 1 `uzrn` self-send by `--publisher` with exact
  memo `zr1:anc:<stream>:<counter>:<head>` (and execution when supplied or
  `--require-execution` is set).
- **`continuity`**: no duplicate or conflicting head for the same counter (stream
  equivocation), contiguous counters starting at `--start-counter` (default `1`),
  non-decreasing block heights, and strictly increasing publisher account sequences.
- **`header_equivocation`**: no two trusted signed headers across entries, state proofs, or
  `conflicting_commits` sign different block hashes at the same height. Any detected
  equivocation is reported in `equivocations` and exits 1.
- **`completeness`**: when `opening_state` and `closing_state` are supplied (required with
  `--require-completeness`), proves that the publisher's account sequence advanced by
  exactly `len(entries)` across the bounded heights, leaving zero hidden transactions by
  that publisher in the range.

## Report and exit status

The report's `schema` is `zerone.ledger-proof/transfer/v1`, `zerone.ledger-proof/state/v1`,
or `zerone.ledger-proof/anchors/v1`. Each claim is `PROVEN`, `NOT_PROVEN` or
`NOT_APPLICABLE`, with a short reason when it is not proven. A claim reads `PROVEN` only
when the code has checked it. The facts beside the claims (`transaction`, `block`,
`execution`, `header`, `balance`, `account`, `entries`, `completeness`) are what the
evidence says, and are worth only as much as the claims over them. `endpoint_result` is an
observation and proves nothing. When authorisation fails, `transaction` holds only the hash
and length. The report also echoes what you expected and records the SHA-256 of each input
file.

| Exit | Meaning |
| --- | --- |
| 0 | Every proof asked for holds: for `transfer`, inclusion and authorisation, plus execution and its effect when the H+1 inputs are given, or, without them, a `/tx` response that states code 0; for `state`, the app hash, the stored value and every claim for the kind; for `anchors`, entries, continuity, header equivocation check, and completeness when supplied or required. |
| 1 | A proof does not hold, equivocation is detected, or without the H+1 inputs the `/tx` response states a non-zero code (the report is still printed); or an evidence/policy/manifest file was refused (no report). |
| 2 | Usage error: a missing, repeated or malformed flag (boolean flags included), a chain without a compiled policy and no `--policy`, or `--policy` against a compiled chain without `--allow-policy-override`. |

## Evidence files

Each input must be a regular, nonempty UTF-8 JSON file of at most 8 MiB holding a JSON-RPC
2.0 success envelope. Final-component symlinks, FIFOs, devices, directories, duplicate
object keys, trailing JSON values and nesting deeper than 64 levels are refused, as in
`tools/research-checkpoint`. The envelope may hold only the members `jsonrpc`, `id`,
`result` and `error`, by those exact names, so a member such as `Result` cannot stand in
for `result`. SDK CLI output is not a substitute for these RPC envelopes.
Keep the inputs with the report so anyone can rerun it. A report on its own is not a new
trust anchor.

## Limits

- `MsgSend` of `uzrn` only (1 message for single/multisig transfers; 2 messages for
  bilateral co-signed transfers). Other message types and multi-coin sends are refused.
- Balance-statement reconciliation over an arbitrary range of heights is not built yet
  (anchor stream completeness via `anchors` checks account-sequence continuity).
- On `zerone-1` (the 2e37c4c lineage), a block that carries a transaction also credits its
  producer. This tool does not account for such credits.
  [`docs/tokenomics/GENESIS.md`](../../docs/tokenomics/GENESIS.md) describes that
  block-reward lane and the upgrade that retires it.
- Without the H+1 inputs, a transfer's index in its block, `commit_time`, and the block's
  transaction count are not proven, and the result code is only the endpoint's statement.
- If a block holds the same transaction bytes more than once, the index, the result code
  and `transfer_effect` describe the occurrence the `/tx` response names.
- `transfer` and `state` read one commit per height; `anchors` detects header equivocation
  across every commit supplied in the manifest (including `conflicting_commits`), but an
  offline tool cannot discover an uncollected conflicting commit on its own.
- The validator set must fit one `/validators` page of 100.
- A proof shows what the pinned key signed. It does not show that a chain is the only one,
  or that a recorded value will not be reversed.

## Focused checks

```sh
go test -race ./tools/ledger-proof -count=1
go vet ./tools/ledger-proof
```

The tests create disposable signing identities, blocks and an in-memory IAVL multistore.
Checks also read, offline, evidence this repository already publishes for
`tools/research-checkpoint` and `deploy/testnet/artifacts/genesis.json` +
`deploy/topology/testnet/topology.json`: compiled pins are checked against the repository
files they cite, and the published `zerone-dev-1` transfer is verified end to end under its
compiled pin. No test adds chain data of its own. The store is written with the SDK's own
key and value codecs and read with this tool's hand-derived keys, and `SIGN_MODE_LEGACY_AMINO_JSON`
is cross-checked byte-for-byte against `legacytx.StdSignBytes` for both single and bilateral
two-message `MsgSend` transactions. Tests cover single-key, K-of-N multisig (direct,
amino-json, mixed-mode, byte-boundary bitarray, and adversarial refusals), bilateral
two-signer payments (single+single and multisig+single, plus refusals), `commit_time`,
external `--policy` files and `--allow-policy-override` guards, `anchors` streams
(single-key, multisig, `--start-counter`, stream equivocation, header equivocation via
entries and `conflicting_commits`, and opening/closing sequence completeness), header and
state tampering, input-file refusals, usage errors, and exit codes.
