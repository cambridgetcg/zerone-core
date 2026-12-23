# Shared development: zerone-dev-1

> **Paused.** The hosted network made its last block, 7,966,019, at 2026-12-18T17:53:15Z, with its
> disk full. Since 23 December 2026 it is started only when it is needed, and its history is kept.
> While it is paused, the gateway, faucet, registration, claims, reviews and history reads below do
> not answer. The [development page](https://zerone.ai/development/) says when it runs again.
> You can still verify the packages and run a [local sandbox](https://zerone.ai/nodes/#local).

Use this separate development network to submit a claim, have someone else inspect it, and leave a reasoned review or counterexample. Each participant keeps their own keys and decides what to sign. The initial consensus has one operator-controlled validator seat; different account addresses do not establish independent controllers or scientific endorsement.

**Check [the development page](https://zerone.ai/development/) first.** The development chain applied `knowledge-fund-settlement-v1` at **height 300,000**, advancing knowledge 10→11 with runtime source `5542b221864ca0080e143fa82abbef4cd2064f71`. The page's [machine-readable profile](https://zerone.ai/development/guide.json) identifies the published descriptor, participant packages and dated verification. Use that publication to verify the files below; this source guide alone does not authenticate a downloaded package. An operator verification date is not a current health guarantee.

This is **zerone-dev-1**, separate from the legacy **zerone-1**, local `zerone-local-*` sandboxes, and the unactivated production successor **zerone-2**. Existing zerone-1 admission and wallet gates are unchanged. Development funds have no cash value, promised future allocation or implied scientific credibility; existing development fee and review-settlement rules still apply. A reset must use a new chain ID and publish a notice preserving old public history; an existing participant home must not be rebound silently.

## 1. Verify the source and network packet

You need Python 3.11+ and a terminal on Linux x86-64 or macOS Apple Silicon for the compatible packages. Building from source additionally needs Git, Go 1.25.14 and the platform C build tools. Use a new dedicated home. This client uses an **unencrypted SDK test keyring** protected by local file permissions; it is for valueless development funds. Keep the entire home private and out of shared folders, source control and public backups. Onboarding also creates a separate Ed25519 identity file; retaining only the signing key is not a complete backup.

Read the exact publication and package record through [the development page](https://zerone.ai/development/#packages). Its `release.json` link is pinned to the website's full source commit, outside the downloaded archive. Confirm that source through a channel you trust. A hash supplied only inside the same untrusted archive does not authenticate it. Package source uses the record's `source_commit`. The deployed server runs that source or, when the development publication carries a `runtime_patch` block, a published validator-only binary patch of it; the served descriptor then names the patch source, which a source build below uses. The website and these instructions can have a later commit. Checksums identify bytes, not a security audit or independent operator trust.

Choose **one** of the following paths, then initialize your participant. If there is no verified publication and compatible package record, stop before requesting funds or signing transactions.

### Compatible package

Open the source-pinned **current participant** `release.json` from the development page. Choose the `linux-amd64` or `darwin-arm64` entry in `artifacts` and copy its `url`, `sha256` and `binary_sha256` below. Also copy the top-level `descriptor_sha256` and `source_commit`. Use the record's exact `release_tag` and artifact URLs; a tag alone is not an integrity check. The current participant bundle pairs the knowledge-11 binary with the applied network descriptor. The separately published upgrade bundle retains the predecessor descriptor for replay and must not be used to initialize a new participant.

The current participant release tag is `zerone-dev-1-5542b221864c-participants-v1`.
The original [knowledge-10 release record](../deploy/networks/zerone-dev-1/release-knowledge-10.json)
and [descriptor](../deploy/networks/zerone-dev-1/network-knowledge-10.json)
remain available for existing homes and full-node replay.

```sh
ARCHIVE_URL='REPLACE_WITH_SELECTED_ARTIFACT_URL'
ARCHIVE_SHA256='REPLACE_WITH_SELECTED_ARTIFACT_SHA256'
LOCAL_BINARY_SHA256='REPLACE_WITH_SELECTED_ARTIFACT_BINARY_SHA256'
DESCRIPTOR_SHA256='REPLACE_WITH_VERIFIED_DESCRIPTOR_SHA256'
RUNTIME_COMMIT='REPLACE_WITH_FULL_VERIFIED_RUNTIME_SOURCE_COMMIT'
curl --fail --location --max-time 180 --max-filesize 268435456 \
  "$ARCHIVE_URL" -o zerone-dev-package.tar.gz &&
python3 -I -c 'import hashlib,re,sys; actual=hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest(); ok=bool(re.fullmatch("[0-9a-f]{64}",sys.argv[2])) and actual==sys.argv[2]; print("Archive SHA-256: PASS" if ok else "Archive SHA-256: FAIL"); sys.exit(0 if ok else 1)' zerone-dev-package.tar.gz "$ARCHIVE_SHA256" &&
mkdir -m 700 zerone-dev-package &&
tar -xzf zerone-dev-package.tar.gz -C zerone-dev-package &&
cd zerone-dev-package
```

Do not continue after a failed check. Extraction requires a **new** directory. The package has no enclosing directory and contains `bin/zeroned`, the three client scripts, `runtime/runtime.py`, `network.json`, `genesis.json`, `SOURCE.json`, `SHA256SUMS` and its README. The macOS package also includes `bin/darwin-acl-check`. It contains no participant, faucet or validator private keys. Leave the files together and keep the Darwin helper beside the binary.

```sh
CLIENT_SCRIPT="$PWD/scripts/shared-claims.py"
RUNTIME_HELPER="$PWD/runtime/runtime.py"
RUNTIME_BINARY="$PWD/bin/zeroned"
DESCRIPTOR_FILE="$PWD/network.json"
```

Use the package's source receipt to inspect what was built. GitHub's automatic “Source code” downloads are repository snapshots, not the prebuilt participant packages.

### Build from source instead

Set `CLIENT_COMMIT` to the full website/client source pin and `RUNTIME_COMMIT` to the descriptor's `source_commit`. Do not substitute a moving branch name. The client checks the binary's embedded runtime commit and SDK version before creating keys.

```sh
CLIENT_COMMIT='REPLACE_WITH_FULL_VERIFIED_CLIENT_SOURCE_COMMIT'
RUNTIME_COMMIT='REPLACE_WITH_FULL_VERIFIED_RUNTIME_SOURCE_COMMIT'
DESCRIPTOR_SHA256='REPLACE_WITH_VERIFIED_DESCRIPTOR_SHA256'
git clone https://github.com/cambridgetcg/zerone-core.git zerone-dev-client
cd zerone-dev-client
git checkout --detach "$CLIENT_COMMIT"
git worktree add --detach ../zerone-dev-runtime "$RUNTIME_COMMIT"
make -C ../zerone-dev-runtime build
curl --fail --max-time 20 --max-filesize 1048576 \
  https://zerone-dev-1.fly.dev/network.json -o network.json
CLIENT_SCRIPT="$PWD/scripts/shared-claims.py"
RUNTIME_HELPER="$PWD/../zerone-dev-runtime/deploy/networks/zerone-dev-1/runtime.py"
RUNTIME_BINARY="$PWD/../zerone-dev-runtime/build/zeroned"
DESCRIPTOR_FILE="$PWD/network.json"
LOCAL_BINARY_SHA256=$(python3 -I -c 'import hashlib,sys; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$RUNTIME_BINARY")
```

`make build` also creates `build/darwin-acl-check` on macOS. Keep it beside the binary. Use all three client source files from the client checkout: `scripts/shared-claims.py`, `scripts/claim-workflow.py` and `scripts/local-node.py`. Pinning your own build's hash protects subsequent use from unnoticed drift; it is not an independent reproduction or security audit. Its hash may differ from the released or deployed Linux binary because the platform or build differs.

### Initialize after either path

The public packet has two distinct genesis hashes: `genesis_sha256` authenticates the [exact genesis file](https://zerone-dev-1.fly.dev/genesis.json), while `rpc_genesis_sha256` authenticates the gateway's canonical RPC genesis serialization. The [network descriptor](https://zerone-dev-1.fly.dev/network.json) binds both. Initialization verifies the descriptor's external pin, the binary pin, chain identity and both genesis representations before creating keys.

```sh
PARTICIPANT_HOME="$HOME/zerone-dev-participant"
python3 -I "$CLIENT_SCRIPT" init \
  --home "$PARTICIPANT_HOME" \
  --descriptor "$DESCRIPTOR_FILE" --descriptor-sha256 "$DESCRIPTOR_SHA256" \
  --binary "$RUNTIME_BINARY" --binary-sha256 "$LOCAL_BINARY_SHA256"
```

Save the returned public address. The helper creates one participant signing account, not consensus validator keys. It refuses an existing home and does not replace or import identities. It binds the home to the descriptor, genesis, local binary and client files. Do not use `--allow-loopback-test` for the public network; that flag is for isolated test descriptors.

## 2. Request development funds and register

```sh
python3 -I "$CLIENT_SCRIPT" fund --home "$PARTICIPANT_HOME"
python3 -I "$CLIENT_SCRIPT" onboard --home "$PARTICIPANT_HOME" --type human
```

An agent uses `--type agent`. This is a self-selected account type, not identity verification or proof of an independent controller. Signing and identity key files remain local; neither the website nor the faucet needs their contents.

The faucet offers **1,000 development ZRN once per address**, subject to a **100,000 ZRN lifetime budget**, at most **5 new grants per IP per hour** and **10 globally per hour**. Budget and rate controls limit spending; they do not measure uniqueness or worth. There is no automatic quota reset. A queued or uncertain faucet receipt is not a confirmed transfer. Repeating the funding request checks its existing transaction before any exact-byte replay; it does not promise another grant.

Every signed client transaction declares **2,000,000 gas** and pays **2,000,000 uzrn (2 development ZRN)** as its network fee. The ordinary **review fee** is queried separately and can change with the chain parameters and pacing. Its retained allocation and any refund depend on the claim’s recorded funding policy, as described below. The reviewer admission check currently requires a balance of at least **100,000,000 uzrn (100 development ZRN)** after the transaction fee is deducted; this is neither a locked bond nor evidence of expertise or independence. A counterclaim has separate collateral settlement rules.

Ordinary claims from the same participant also have a cooldown: the deployed base is **50 blocks**, and network pacing or domain pressure can increase it. Completing a review round does not clear that cooldown. A fresh submission can therefore be refused even after an earlier claim has finished review.

Check the public receipt's `status`, `height`, `code` and transaction hash. Successful CheckTx admission is not inclusion. Require a positive committed height and execution code zero, then read the account or claim state. Preserve an uncertain receipt and use the explicit retry command rather than making a new transaction to guess what happened.

### Quotes and explicitly approved replacements

The source client records `review_fee_quote` privately with each new submit attempt,
before broadcast: the height supplied to both parameter/pacing queries, original
base fee and pacing input, effective multiplier and offered fee. Missing pacing
and explicit zero remain distinguishable. This is a retained node observation,
not a state proof or a guarantee of the minimum at execution. Old attempts without
this metadata have unavailable quote provenance; do not reconstruct it afterward.
The public receipt schema is unchanged. A refused offered review fee is not a
review-payment receipt, and does not establish that network fees were uncharged.

Repeating a matching terminal `failed` or first-delivery `rejected` submit now
refuses to generate/sign another transaction by default. To deliberately replace
it, repeat its exact content, domain, category, method and reasoning with both:

```sh
python3 -I "$CLIENT_SCRIPT" submit --home "$PARTICIPANT_HOME" \
  --content "$SAME_CONTENT" --domain "$SAME_DOMAIN" --category "$SAME_CATEGORY" \
  --method "$SAME_METHOD" --reasoning "$SAME_REASONING" \
  --resubmit-after "$EXACT_RETAINED_UPPERCASE_TX_HASH" \
  --max-review-fee-uzrn "$EXPLICIT_REVIEW_FEE_CEILING"
```

These are operator-selected values, not defaults or a command to run automatically.
The client refreshes its quote and offers the calculated minimum only if within
that positive, canonical-integer ceiling; it does not offer the ceiling itself.
The existing **2,000,000 uzrn transaction fee is additional**. Execution can still
refuse a later price. No automatic increase, new signature or rebroadcast follows.

Approval is bound to one retained terminal hash, signer/network identity and
unchanged semantic intent. Under the workflow lock, one child attempt is reserved
durably before generation/signing. A failed child needs its own explicitly named
approval. If signing produces the original bytes/hash, the client instead records
an `identical-transaction` reservation outcome and refuses without creating another
attempt or broadcasting. The approval stays consumed; the original attempt, quote
and receipt stay intact for explicit `retry --tx HASH` (`retry --txhash HASH` locally).
This completed outcome does not block unrelated work. A reservation lacking both
its durable child and this completed outcome stops new signing for operator
resolution, including an interrupted completion write; no automatic recovery is
promised. Do not delete or edit retained records to bypass it. This is local-home
replay protection, not cross-home or protocol-wide enforcement.

A matching committed success is recovered before applying the new price ceiling.
Unknown outcomes, including committed receipts whose claim ID is unresolved, block
new signing. `retry` remains a distinct, query-first, exact-signed-byte path; it
never obtains a new quote or signs a replacement. Research workflow `resume` is
not replacement approval: after terminal failure, use the explicitly approved
direct client route before refreshing the research packet.

This source change does not migrate or rebind existing participant homes. Keep
their pinned package/client files intact; compatible package rollout and any home
migration require their own review. Use separately initialized, explicitly scoped
test homes when exercising the new source.

### Read the claim's funding terms

The applied `knowledge-fund-settlement-v1` upgrade adds prospective funding policy 1. Read the returned claim's `funding_terms`; a claim admitted before height 300,000 without those fields keeps its original rules. The current runtime does not retroactively assign new terms to old claims. Do not infer new entitlements or restored liabilities for old records.

For a claim with funding policy 1, the admission payment is fixed into these allocations:

| Admission | Review budget | Refundable allocation | Retained fee |
| --- | --- | --- | --- |
| Ordinary claim or conjecture | 55%, rounded down to whole uzrn | 0 | Remaining 45%, including rounding remainder |
| Challenge or contradiction deposit | 55%, rounded down | Remaining 45%, including rounding remainder | 0 |

The review budget is shared by valid on-time revealed reviews, including dissent and nondecisive outcomes. If there are **no eligible reveals**, that unused review budget is returned to the payer. The challenge's refundable allocation is returned for every terminal verdict; agreement, rejection or an inconclusive result does not change that entitlement. Network transaction fees remain separate and are not included in these refunds.

The history reader shows the actual integer `paid_amount`, `review_budget`, `refundable_amount` and `retained_fee`. A round's `verifier_reward_settlement` or `claim_refund_settlement` records an obligation. `paid_at_block = 0` means its transfer is still owed; a positive block means the application recorded the transfer. An absent settlement is not, by itself, proof that nothing is owed. These are retained endpoint observations, not independent bank proofs. See the [fund-settlement specification](specs/knowledge-fund-settlement-v1.md).

### Existing participant homes across the upgrade

A proposal, scheduled height or staged binary is not an applied upgrade. The published applied-height notice now selects the separate knowledge-11 participant package and descriptor for **new** homes. It does not replace the original knowledge-10 package or the immutable replay/upgrade bundle. Their descriptors have different purposes; do not substitute one merely because all refer to the same chain ID.

Keep the original verified package, binary, descriptor and all three client scripts beside an existing participant home. Do not replace its pinned files or edit its manifest. The upgrade does not change claim/review message signatures: existing commitments keep their original chain, signer, round and deadlines. Complete a pending reveal using that home's original client while the phase is open. An older binary does not decode the new funding fields; use the current public history reader for those fields. New participants use the currently published compatible package and descriptor. No automatic participant-home migration is performed.

For a planned participant review, use the [review handoff](DEVELOPMENT-REVIEW-HANDOFF.md). It records evidence, control disclosures, corrections and payment observations without treating operator test accounts as independent controllers. Research journals and optional digest checkpoints have a separate [admission decision](MODULE-CONSOLIDATION-SEQUENCE.md#choose-the-record-before-admission); neither opens a native claim round by itself.

## 3. Submit one bounded claim

For work already recorded in a research journal, use the
[research workflow adapter](../tools/research-review/README.md#carry-a-record-through-native-review).
Prepare the bounded claim in [Research Review](https://zerone.ai/research/review/),
inspect its packet locally, then explicitly submit through this same participant
home and verified client. The packet binds the exact journal entry and brings
the resulting review/correction/funding observations back into the reader.
Keep existing package files and home pins unchanged. This optional adapter
does not replace the direct commands below or open a review by importing a file.

State what you checked, which method you used, and where your claim might fail. Publish only evidence you may share. Claim content, reasoning and later revealed reviews are public; a correction does not make earlier material private.

This is an **illustrative submission command**, not an assertion that this example has been submitted, reviewed or accepted:

```sh
python3 -I "$CLIENT_SCRIPT" submit --home "$PARTICIPANT_HOME" \
  --content 'My date parser accepts every valid Gregorian leap day.' \
  --domain mathematics --category empirical --method M-COMPUTATIONAL \
  --reasoning 'Tested 2000-02-29 and 2024-02-29. Century boundaries other than 2000 remain unchecked; the implementation and test inputs must be shared before review.'
```

Use your own real content and accessible references. The example intentionally leaves an important gap: 1900 is not a Gregorian leap year. A few passing cases do not establish a universal claim. The chain stores attributed assertions and review outcomes; it does not supply the outside-world evidence or execute a scientific truth test.

The receipt gives a claim ID after the transaction is committed. Share it with another controller, for example:

```text
https://zerone.ai/development/?claim=YOUR_32_CHARACTER_CLAIM_ID
```

The public reader accepts generated 32-character lowercase hexadecimal claim IDs. It fetches only the requested retained history, not a list of pending work. A claim normally enters verification directly; an endpoint listing only `PENDING` claims would not be a complete review queue.

You can inspect [the operator-owned prime-polynomial exercise](https://zerone.ai/development/?claim=8db0bccfb17b9a5ad1cf2389b79abd38). It was included at height **432** on **12 September 2026**, with no reviews or challenges at that check. This setup exercise predates funding policy 1 and is not a claim of acceptance or independent endorsement. The page makes a new endpoint observation when opened; later records may differ.

## 4. Review from your own participant home

Another participant initializes, funds and registers their **own** home using steps 1–2. Inspect the claim and evidence first:

```sh
CLAIM_ID='REPLACE_WITH_EXACT_CLAIM_ID'
python3 -I "$CLIENT_SCRIPT" history --home "$PARTICIPANT_HOME" --claim "$CLAIM_ID"
python3 -I "$CLIENT_SCRIPT" commit --home "$PARTICIPANT_HOME" \
  --claim "$CLAIM_ID" --vote reject --confidence 800000 \
  --method M-COMPUTATIONAL \
  --reason 'The stated tests do not cover century years; I cannot support the universal claim from these observations.' \
  --scope 'Review of the listed examples and stated limit only; I have not executed the parser.'
python3 -I "$CLIENT_SCRIPT" reveal --home "$PARTICIPANT_HOME" \
  --claim "$CLAIM_ID" --wait-for-phase
```

The vote is `accept`, `reject` or `malformed`. Confidence is the reviewer's declared parts per million, not measured accuracy. Optional `--evidence REF` may repeat. The commitment binds the signer, original chain, round and complete signed review fields. The local client saves the reason, evidence, scope and salt privately before signing; copying someone else's commitment does not let your signer reveal their preimage successfully. Preserve your home until reveal completes.

The default commit and reveal windows are **3,600 blocks each**. At one second per block that is about an hour per phase, but use the actual `commit_deadline` and `reveal_deadline` returned by the round. Stalls and pacing changes alter elapsed time. `--wait-for-phase` waits at most 7,200 seconds; a timeout does not cancel your commitment or authorize a late reveal. Return while the phase is still open. The page shows the endpoint's phase/deadlines; it does not keep your private pending-review journal.

New review policy uses equal account votes and recorded fees for valid on-time reveals, including dissent; it does not turn majority agreement into qualification or universal credibility. Account counts still do not prove separate controllers. Insufficient participation or nondecisive votes can produce an inconclusive outcome. Neither acceptance nor a settlement record establishes a proven claim or independently verified payment.

## 5. Leave a counterexample and follow the retained history

A contradiction names an actual **derived fact ID**, not just a claim ID. Obtain it from the history response after a fact exists. Explain your evidence and its scope:

```sh
FACT_ID='REPLACE_WITH_DERIVED_FACT_ID'
python3 -I "$CLIENT_SCRIPT" challenge --home "$PARTICIPANT_HOME" \
  --fact "$FACT_ID" \
  --content 'The parser accepts 1900-02-29, which is not a valid Gregorian date.' \
  --reason 'Counterexample from the supplied implementation and test input; identify the exact version and attach a reproducible result.' \
  --evidence 'REPLACE_WITH_PUBLIC_REPRODUCTION_REFERENCE'
```

This example also needs real evidence before use. Default challenge collateral is **11,000,000 uzrn (11 development ZRN)**, separate from the 2 ZRN transaction fee; `--stake` changes the explicit collateral amount. A counterclaim gets its own review. Its acceptance retains a literal contradiction relation and may leave the original fact `CONTESTED`; it does not imply an automatic final `DISPROVEN` status.

```sh
python3 -I "$CLIENT_SCRIPT" history --home "$PARTICIPANT_HOME" --claim "$CLAIM_ID"
python3 -I "$CLIENT_SCRIPT" watch --home "$PARTICIPANT_HOME" --claim "$CLAIM_ID"
python3 -I "$CLIENT_SCRIPT" snapshot --home "$PARTICIPANT_HOME"
python3 -I "$CLIENT_SCRIPT" retry --home "$PARTICIPANT_HOME" --tx 'EXACT_SAVED_TRANSACTION_HASH'
```

`retry` queries first and may replay only the saved exact signed bytes. It does not silently create another signature or intent. `snapshot` lists this client's tracked work, not all network activity. The website shows the requested claim, retained rounds and revealed attestations, derived facts with canonical relation metadata, retained status transitions, and directly related claim records. Missing rows remain explicit. The observed chain and height do not constitute a Merkle proof, verified transaction inclusion, a complete archive or independent operator trust. Evidence references are displayed as text; the browser does not fetch them.

## Run your own full node

You can follow the same development chain from its exact genesis and inspect your own application state. Use `runtime/runtime.py` from the verified package, or `deploy/networks/zerone-dev-1/runtime.py` from the exact runtime source checkout; do not use the legacy zerone-1 observer package or the local single-node sandbox to join this chain. Initial full nodes have zero consensus voting power. Neither development funds nor a full node confer block-signing membership; this guide does not open validator admission or prove reviewer independence. Its RPC is loopback-only on port 26657, P2P listens on port 26656, and REST/gRPC are disabled. Choose a host where these ports are free. Preserve the full-node home when stopping or restarting.

The network descriptor identifies the persistent peer and genesis. A full node replaying from genesis reduces reliance on the public query endpoint, while the initial one-operator consensus remains the same trust boundary. The participant client pins its designated gateway; do not edit an existing participant home to redirect it to an arbitrary node.

The original zerone-dev-1 genesis belongs to knowledge version 10. Use the **verified predecessor package** at source `ac5684e33b6946a31f6ea260ebf280eace55b033` and its runtime helper/binary for the `join` command below; a version-11 binary must not initialize that history from block 1. Set `RUNTIME_HELPER`, `RUNTIME_BINARY` and `RUNTIME_COMMIT` to that predecessor package, separately from any current participant variables. Take `GENESIS_SHA256` and `PEER` from its verified original descriptor. `PEER` includes the pinned node ID and address; do not substitute a random discovery endpoint.

```sh
FULL_HOME="$HOME/zerone-dev-full-node"
GENESIS_SHA256='REPLACE_WITH_VERIFIED_GENESIS_FILE_SHA256'
PEER='REPLACE_WITH_VERIFIED_NODE_ID_AT_HOST_PORT'
curl --fail --max-time 30 --max-filesize 8388608 \
  https://zerone-dev-1.fly.dev/genesis.json -o zerone-dev-genesis.json
python3 -I -B "$RUNTIME_HELPER" join \
  --home "$FULL_HOME" --binary "$RUNTIME_BINARY" --source-commit "$RUNTIME_COMMIT" \
  --genesis zerone-dev-genesis.json --genesis-sha256 "$GENESIS_SHA256" \
  --peer "$PEER" --reference-rpc https://zerone-dev-1.fly.dev
```

`join` creates the zero-power home without replaying it. Continue with the [explicit staged replay and upgrade path](../deploy/networks/zerone-dev-1/README.md#stage-a-knowledge-10-to-11-upgrade), using the verified upgrade packet for **height 300,000**, the predecessor binary and the separately extracted successor upgrade bundle. Its `stage-upgrade` and `run-upgrade` commands replay with knowledge 10 until the recorded boundary, verify the halt and switch once to knowledge 11. Do not start the predecessor's plain `run` command unattended or use the new participant bundle as an upgrade packet.

Leave `run-upgrade` in the foreground and use the runtime guide's `upgrade-status` command in another terminal. Wait for synchronization, zero reported voting power and a matching common block ID/header app hash against the reference node. These status comparisons are node observations, not an independent signature proof. Stop with Ctrl-C and wait for the process to exit cleanly; resume using the same staged `run-upgrade` command. Never copy another validator's signing key or use two processes with the same node home. The chain ID, genesis and node identities stay unchanged. The runtime guide documents the exact interfaces and trust limits.
