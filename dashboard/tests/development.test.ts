import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";
import { buildDevelopmentProfile, DEVELOPMENT_UPGRADE_PROPOSAL, DEVELOPMENT_UPGRADE_APPLIED, validateDevelopmentRelease, type DevelopmentPublication, type DevelopmentUpgradeProposal, type DevelopmentUpgradeApplied } from "../development-profile";
import { developmentPage } from "../development-page";
import { buildNodeGuideProfile } from "../node-guide-profile";
import { nodeGuidePage } from "../node-guide-page";
import { enumLabel, fundingSummary, settlementSummary, money, getBytes, height, queryClaimId, validateHistory, verifyDescriptor } from "../src/development-reader";

const commit = "ab".repeat(20);
const publication: DevelopmentPublication = { schema: "zerone.development-publication/v1", chain_id: "zerone-dev-1", gateway: "https://zerone-dev-1.fly.dev", descriptor_sha256: "12".repeat(32), genesis_sha256: "23".repeat(32), rpc_genesis_sha256: "34".repeat(32), runtime_source_commit: "bc".repeat(20), binary_sha256: "45".repeat(32), verified_at: "2026-09-11T21:00:00Z" };
const id = "ab".repeat(16);
function historyFixture() { return { chain_id: "zerone-dev-1", block_height: "123", record: { claim_id: id, claim: { id, submitter: "zrn1author", fact_content: "<img src=x onerror=alert(1)>", reasoning_trace: "A bounded reason", status: 5 }, rounds: [{ id: "round-1", claim_id: id, phase: 2, reveals: [{ verifier: "zrn1reviewer", vote: "reject", attestation: { reason: "A counterexample", scope: "One input", evidence_ids: ["https://evidence.invalid/"] } }] }], facts: [{ fact: { id: "fact-1", claim_id: id, status: 5 }, outgoing_relations: [{ source_fact_id: "fact-1", target_fact_id: "fact-2", relation: 2 }] }], missing_round_ids: ["old-round"] }, related_claims: [] }; }

describe("separate development publication and read-only surface", () => {
  it("says the network is paused, offers no reads and keeps the packages and record", () => {
    const pause = { last_block: "123", last_block_at: "2026-10-01T00:00:00Z", stopped_on: "2026-10-02" };
    const paused = buildDevelopmentProfile(commit, publication, undefined, pause);
    const running = buildDevelopmentProfile(commit, publication);
    assert.equal(paused.availability, "paused-started-when-needed");
    assert.equal(paused.effects.browserReads, "none");
    assert.match(paused.status, /^Paused\. The hosted network made its last block, 123, at 2026-10-01T00:00:00Z/u);
    assert.deepEqual(paused.packages, running.packages);
    assert.deepEqual(paused.publication, running.publication);
    const html = developmentPage(paused);
    assert.match(html, /<span class="scope-label">Paused<\/span>/u);
    assert.doesNotMatch(html, /id="development-reader"|Enter an ID to read/u);
    assert.match(html, /<input id="claim-id"[^>]*disabled/u);
    assert.match(developmentPage(running), /id="development-reader"/u);
    assert.throws(() => buildDevelopmentProfile(commit, undefined, undefined, pause));
    assert.throws(() => buildDevelopmentProfile(commit, publication, undefined, { ...pause, last_block_at: publication.verified_at }));
    assert.throws(() => buildDevelopmentProfile(commit, publication, undefined, { ...pause, last_block: "0" }));
  });

  it("defaults to pending with no reader configuration and preserves legacy gates", () => {
    const guide = buildNodeGuideProfile({ sourceCommit: commit, helperSha256: "56".repeat(32) });
    assert.equal(guide.development.publication, null);
    assert.equal(guide.development.packages, null);
    assert.equal(guide.development.exampleClaim, null);
    assert.equal(guide.development.reviewHandoff, null);
    assert.equal(guide.development.effects.browserReads, "none");
    assert.equal(guide.live.chainId, "zerone-1");
    assert.equal(guide.live.newAccountAdmission.availability, "household-hub-agents-by-request");
    assert.equal(guide.live.validatorJoining.availability, "not-open");
    assert.equal(guide.boundaries.activatesSuccessorNetwork, false);
    const html = developmentPage(guide.development);
    assert.match(html, /Deployment verification pending/u);
    assert.doesNotMatch(html, /id="development-reader"|data-descriptor-sha256/u);
    assert.doesNotMatch(html, /id="example-claim"/u);
    assert.doesNotMatch(html, /id="review-handoff"/u);
    assert.match(html, /id="claim-read"[^>]*disabled/u);
    assert.match(html, /<noscript>/u);
    assert.match(nodeGuidePage(guide), /id="development"/u);
    assert.match(nodeGuidePage(guide), /On zerone-1, validator joining/u);
  });
  it("derives compatible package URLs from the runtime pin and hashes from an external source record", () => {
    const profile = buildDevelopmentProfile(commit, publication);
    const packages = profile.packages!;
    const tag = `zerone-dev-1-${publication.runtime_source_commit.slice(0, 12)}`;
    assert.equal(packages.tag, tag);
    assert.equal(packages.recordRawUrl, `https://raw.githubusercontent.com/cambridgetcg/zerone-core/${commit}/deploy/networks/zerone-dev-1/release.json`);
    for (const artifact of packages.artifacts) assert.equal(artifact.url, `https://github.com/cambridgetcg/zerone-core/releases/download/${tag}/${tag}-${artifact.platform}.tar.gz`);
    const release = { schema: "zerone-development-release/v1", chain_id: "zerone-dev-1", source_commit: publication.runtime_source_commit, source_tree: "cd".repeat(20), release_tag: packages.tag, release_url: packages.releaseUrl, runtime_image: `registry.fly.io/zerone-dev-1@sha256:${"ef".repeat(32)}`, descriptor_sha256: publication.descriptor_sha256, genesis_sha256: publication.genesis_sha256, rpc_genesis_sha256: publication.rpc_genesis_sha256, runtime_binary_sha256: publication.binary_sha256, artifacts: packages.artifacts.map(({name,platform,url}) => ({name,platform,url,sha256:"67".repeat(32),bytes:1000,binary_sha256:platform === "linux-amd64" ? publication.binary_sha256 : "78".repeat(32)})), bootstrap_consensus: "single-operator", funds: "valueless-development-only", private_keys_in_packages: false };
    validateDevelopmentRelease(release, publication);
    for (const edit of [
      (value: typeof release) => { value.artifacts[0]!.url = "https://unrelated.invalid/package.tar.gz"; },
      (value: typeof release) => { value.artifacts[0]!.binary_sha256 = "89".repeat(32); },
      (value: typeof release) => { value.artifacts[0]!.bytes = 268435457; },
      (value: typeof release) => { value.artifacts[1] = value.artifacts[0]!; },
      (value: typeof release) => { value.descriptor_sha256 = "9a".repeat(32); },
      (value: typeof release) => { value.source_commit = commit; },
      (value: typeof release) => { value.private_keys_in_packages = true; },
    ]) { const value = structuredClone(release); edit(value); assert.throws(() => validateDevelopmentRelease(value, publication)); }
    const html = developmentPage(profile);
    assert.match(html, /id="packages"/u);
    assert.ok(html.includes(packages.recordUrl));
    assert.ok(packages.artifacts.every(({url}) => html.includes(url)));
    assert.doesNotMatch(developmentPage(buildDevelopmentProfile(commit)), /id="packages"/u);
  });
  it("binds dated publication and source roles without fresh-read or authority claims", () => {
    const profile = buildDevelopmentProfile(commit, publication);
    assert.equal(profile.publication?.runtime_source_commit, publication.runtime_source_commit);
    assert.match(profile.source.client, new RegExp(`/${commit}/scripts/shared-claims.py$`, "u"));
    assert.match(profile.source.guide, new RegExp(`/${commit}/docs/SHARED-DEVELOPMENT.md$`, "u"));
    assert.equal(profile.effects.transactions, false);
    assert.equal(profile.effects.browserFaucet, false);
    assert.equal(profile.effects.browserStorage, false);
    assert.match(profile.status, /Availability can change/u);
    assert.match(profile.consensus, /addresses do not prove independent/u);
    const html = developmentPage(profile);
    assert.match(html, new RegExp(`data-descriptor-sha256="${publication.descriptor_sha256}"`, "u"));
    assert.match(html, /not a pending-work feed/u);
    assert.match(html, /runtime source/u);
    assert.equal(profile.exampleClaim?.includedAtHeight, "432");
    assert.match(profile.exampleClaim!.scope, /no reviews or challenges/u);
    assert.match(profile.exampleClaim!.scope, /no claim of acceptance or independent endorsement/u);
    assert.ok(html.includes(profile.exampleClaim!.url));
    const review = profile.reviewHandoff!;
    assert.ok(review.guide.endsWith(`/${commit}/docs/DEVELOPMENT-REVIEW-HANDOFF.md`));
    assert.equal(review.offer, "https://github.com/cambridgetcg/zerone-core/issues/new?template=review-offer.md");
    assert.ok(html.includes(`href="${review.guide}"`));
    assert.ok(html.includes(`href="${review.offer}"`));
    assert.match(html, /id="review-handoff"/u);
    assert.match(html, /opens no review round/u);
    assert.match(html, /Never include keys, salts or unrevealed reviews/u);
    // An offer route, not a review queue: still one claim-ID form and the pending-work boundary.
    assert.equal(html.split("<form").length - 1, 1);
    assert.match(html, /not a pending-work feed/u);
  });
  it("keeps the review offer tied to its public template and the handoff's recorded status", () => {
    const template = readFileSync(new URL("../../.github/ISSUE_TEMPLATE/review-offer.md", import.meta.url), "utf8");
    assert.ok(template.startsWith("---\nname: "));
    const frontMatter = template.split("\n---\n", 1)[0]!;
    assert.match(frontMatter, /^about: \S/mu);
    assert.match(frontMatter, /^title: \S/mu);
    assert.ok(template.includes("Never paste a private key"));
    assert.match(template, /salt/u);
    assert.match(template, /unrevealed review/u);
    // The page states the handoff's preparation date and that it records no completed participant review;
    // this fails once the handoff's status line changes either.
    const review = buildDevelopmentProfile(commit, publication).reviewHandoff!;
    const prepared = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(`${review.prepared}T00:00:00Z`));
    const handoff = readFileSync(new URL("../../docs/DEVELOPMENT-REVIEW-HANDOFF.md", import.meta.url), "utf8");
    assert.ok(handoff.includes(`Status: **prepared ${prepared}; participant review not yet completed.**`));
    assert.ok(review.text.includes(`prepared on ${prepared},`));
    assert.match(review.text, /records no completed participant review/u);
  });
  it("refuses arbitrary endpoints, incomplete pins, extra fields and invalid dates", () => {
    for (const change of [{ gateway: "https://evil.invalid" }, { chain_id: "zerone-1" }, { binary_sha256: "0".repeat(64) }, { runtime_source_commit: "main" }, { descriptor_sha256: publication.descriptor_sha256.toUpperCase().replace("12", "AB") }, { verified_at: "2026-02-31T00:00:00Z" }, { extra: true }]) assert.throws(() => buildDevelopmentProfile(commit, { ...publication, ...change } as DevelopmentPublication));
    assert.throws(() => buildDevelopmentProfile("main", publication));
  });
  it("contains only fixed explicit GET reads and safe text rendering", () => {
    const source = readFileSync(new URL("../src/development-reader.ts", import.meta.url), "utf8") + readFileSync(new URL("../src/development.ts", import.meta.url), "utf8");
    assert.doesNotMatch(source, /innerHTML|insertAdjacentHTML|localStorage|sessionStorage|indexedDB|eval\(|method:\s*["']POST/u);
    assert.match(source, /textContent/u); assert.match(source, /credentials: "omit"/u); assert.match(source, /redirect: "error"/u);
    assert.match(source, /params.has\("claim"\)/u);
  });
});

describe("bounded endpoint observations", () => {
  it("accepts exact IDs and large lossless heights while refusing URL intent and lossy numbers", () => {
    assert.equal(queryClaimId(id), id); assert.equal(height("18446744073709551615"), "18446744073709551615");
    for (const value of ["", `${id} `, id.toUpperCase(), "../status", "é".repeat(32), null]) assert.throws(() => queryClaimId(value));
    for (const value of [-1, 1.5, Number.MAX_SAFE_INTEGER + 1, "01", "18446744073709551616"]) assert.throws(() => height(value));
  });
  it("keeps missing historical rows explicit and refuses cross-chain or mismatched joins", () => {
    assert.equal(validateHistory(historyFixture(), id).chain_id, "zerone-dev-1");
    const absent = historyFixture(); delete (absent.record as { claim?: unknown }).claim;
    assert.ok(validateHistory(absent, id));
    const mutations = [
      (v: ReturnType<typeof historyFixture>) => { v.chain_id = "zerone-1"; },
      (v: ReturnType<typeof historyFixture>) => { v.block_height = "0"; },
      (v: ReturnType<typeof historyFixture>) => { v.record.claim.id = "other"; },
      (v: ReturnType<typeof historyFixture>) => { v.record.rounds[0]!.claim_id = "other"; },
      (v: ReturnType<typeof historyFixture>) => { v.record.facts[0]!.fact.claim_id = "other"; },
      (v: ReturnType<typeof historyFixture>) => { v.record.facts[0]!.outgoing_relations[0]!.source_fact_id = "other"; },
      (v: ReturnType<typeof historyFixture>) => { v.record.rounds = Array(2001).fill(v.record.rounds[0]); },
    ];
    for (const change of mutations) { const value = historyFixture(); change(value); assert.throws(() => validateHistory(value, id)); }
  });
  it("accepts knowledge v12 discovery links to the root claim and keeps the link set closed", () => {
    // Resubmission, canonical twin and attribution ("who said P"): target_id is the root claim ID.
    const related = (claim_id: string, fields: string[], claim: Record<string, unknown> | null = null) => ({ record: { claim_id, claim: claim && { ...claim, id: claim_id } }, links: fields.map((field) => ({ field, target_id: id })) });
    const v12 = () => { const value: Omit<ReturnType<typeof historyFixture>, "related_claims"> & { related_claims: unknown[] } = historyFixture(); value.related_claims = [related("cd".repeat(16), ["content_hash"]), related("ef".repeat(16), ["canonical_hash", "content_hash"]), related("ab".repeat(15) + "cd", ["structure.object"], { structure: { subject: "zrn1speaker", predicate: "asserted", object: `zrn-content:${"c".repeat(64)}` } })]; return value; };
    const value = v12();
    assert.deepEqual(validateHistory(value, id), v12());
    for (const field of ["structure.subject", "Content_Hash", "content_hash ", ""]) {
      const changed = v12(); (changed.related_claims[0] as { links: { field: string }[] }).links[0]!.field = field;
      assert.throws(() => validateHistory(changed, id), /Unknown relationship field/u);
    }
  });
  it("renders numeric and symbolic enums with their own domain and explicit unknowns", () => {
    assert.equal(enumLabel("CLAIM_STATUS", 5), "IN VERIFICATION");
    assert.equal(enumLabel("FACT_STATUS", 5), "CONTESTED");
    assert.equal(enumLabel("VERIFICATION_PHASE", 2), "REVEAL");
    assert.equal(enumLabel("RELATION_TYPE", "RELATION_TYPE_CONTRADICTS"), "CONTRADICTS");
    assert.equal(enumLabel("INFERENCE_TYPE", "INFERENCE_TYPE_EMPIRICAL"), "EMPIRICAL");
    assert.match(enumLabel("VERDICT", 99), /Unknown VERDICT: 99/u);
  });
  it("joins descriptor bytes and runtime policy to the publication pins", async () => {
    const descriptor = { schema: "zerone-shared-development/v1", chain_id: "zerone-dev-1", rpc_url: publication.gateway, genesis_url: `${publication.gateway}/genesis.json`, faucet_url: `${publication.gateway}/faucet`, genesis_sha256: publication.genesis_sha256, rpc_genesis_sha256: publication.rpc_genesis_sha256, source_commit: publication.runtime_source_commit, runtime_binary_sha256: publication.binary_sha256, bootstrap_consensus: "single-operator", reset_policy: "new-chain-id", knowledge_version: 10, commitment_scheme: 2, review_policy_version: 1, local_test: false, denom: "uzrn", gas_limit: 2000000, tx_fee_uzrn: "2000000" };
    const bytes = new TextEncoder().encode(JSON.stringify(descriptor));
    const pins = { descriptor: createHash("sha256").update(bytes).digest("hex"), genesis: publication.genesis_sha256, rpcGenesis: publication.rpc_genesis_sha256, source: publication.runtime_source_commit, binary: publication.binary_sha256 };
    await verifyDescriptor(bytes, pins);
    await assert.rejects(verifyDescriptor(bytes, { ...pins, binary: "ff".repeat(32) }));
    await assert.rejects(verifyDescriptor(new Uint8Array([...bytes, 10]), pins));
    const successorBytes = new TextEncoder().encode(JSON.stringify({ ...descriptor, knowledge_version: 11 }));
    const successorPins = { ...pins, descriptor: createHash("sha256").update(successorBytes).digest("hex") };
    await verifyDescriptor(successorBytes, successorPins);
    await assert.rejects(verifyDescriptor(successorBytes, pins));
    await assert.rejects(verifyDescriptor(bytes, successorPins));
  });
  it("bounds chunked reads before decode, refuses foreign routes, and omits credentials", async () => {
    const requests: RequestInit[] = [];
    const fetcher: typeof fetch = async (_url, init) => { requests.push(init!); return new Response(new Uint8Array([1, 2, 3, 4]), { headers: { "Content-Type": "application/json" } }); };
    const signal = new AbortController().signal;
    assert.deepEqual(await getBytes(`${publication.gateway}/network.json`, 4, signal, fetcher), new Uint8Array([1, 2, 3, 4]));
    assert.equal(requests[0]?.method, "GET"); assert.equal(requests[0]?.credentials, "omit");
    await assert.rejects(getBytes(`${publication.gateway}/claims/${id}`, 3, signal, fetcher));
    for (const url of ["https://evil.invalid/network.json", `${publication.gateway}/faucet`, `${publication.gateway}/network.json?proxy=foo`, `${publication.gateway}/claims/../status`]) await assert.rejects(getBytes(url, 10, signal, fetcher));
    await assert.rejects(getBytes(`${publication.gateway}/network.json`, 10, signal, async () => new Response("oops", { headers: { "Content-Type": "text/html" } })));
  });
});

describe("applied upgrade publication and preserved replay packages", () => {
  // Synthetic observation for boundary tests; actual publication is independently recorded.
  const applied: DevelopmentUpgradeApplied = {
    ...DEVELOPMENT_UPGRADE_PROPOSAL!,
    status: "applied", knowledge_version: 11,
    recorded_at: "2026-09-23T12:00:00Z", observed_height: "530000",
    descriptor_sha256: "9a".repeat(32), binary_sha256: "ab".repeat(32),
    predecessor_source_commit: publication.runtime_source_commit,
    participant_release_tag: "zerone-dev-1-5542b221864c-participants-v1",
  };
  const successor: DevelopmentPublication = {
    ...publication,
    runtime_source_commit: applied.target_source_commit,
    descriptor_sha256: applied.descriptor_sha256, binary_sha256: applied.binary_sha256,
    verified_at: applied.recorded_at,
  };
  it("renders applied evidence with distinct successor, replay and immutable upgrade links", () => {
    const profile = buildDevelopmentProfile(commit, successor, applied);
    assert.equal(profile.upgradeProposal, null);
    assert.equal(profile.upgradeApplied?.height, "300000");
    assert.equal(profile.packages?.tag, applied.participant_release_tag);
    assert.equal(profile.predecessorPackages?.tag, `zerone-dev-1-${publication.runtime_source_commit.slice(0, 12)}`);
    assert.match(profile.predecessorPackages!.recordUrl, /\/release-knowledge-10\.json$/u);
    assert.match(profile.upgradeApplied!.evidenceUrl, new RegExp(`/${commit}/docs/reports/development-publication-2026-09-23\\.json$`, "u"));
    const html = developmentPage(profile);
    assert.match(html, /Funding upgrade applied/u);
    assert.match(html, /applied at block 300000/u);
    assert.match(html, /Status observed 2026-09-23T12:00:00Z at block 530000/u);
    assert.match(html, /not an independent application-state proof/u);
    assert.match(html, /id="predecessor-packages"/u);
    assert.doesNotMatch(html, /A proposed funding upgrade|activation not verified here/u);
    assert.ok(profile.packages!.artifacts.every(({url}) => html.includes(url)));
    assert.ok(profile.predecessorPackages!.artifacts.every(({url}) => html.includes(url)));
    assert.ok(html.includes(applied.packet_url) && html.includes(applied.release_record_url));
    assert.match(html, new RegExp(`data-descriptor-sha256="${successor.descriptor_sha256}"`, "u"));
    assert.equal(profile.effects.transactions, false);
    assert.equal(profile.effects.browserFaucet, false);
  });
  it("selects the recorded applied observation for matching published runtime pins", () => {
    const recorded = DEVELOPMENT_UPGRADE_APPLIED!;
    const observedPublication: DevelopmentPublication = { ...successor, descriptor_sha256: recorded.descriptor_sha256, binary_sha256: recorded.binary_sha256, verified_at: recorded.recorded_at };
    const profile = buildDevelopmentProfile(commit, observedPublication);
    assert.equal(profile.upgradeApplied?.observed_height, "925042");
    assert.equal(profile.upgradeApplied?.recorded_at, "2026-09-23T10:01:17Z");
    assert.equal(profile.packages?.tag, "zerone-dev-1-5542b221864c-participants-v1");
    assert.equal(profile.upgradeProposal, null);
  });
  it("refuses incomplete observations, mismatched publication pins and unsafe release substitutions", () => {
    for (const change of [
      { status: "proposed" }, { knowledge_version: 10 }, { observed_height: "299999" },
      { observed_height: "0530000" }, { recorded_at: "2026-09-22T12:00:00Z" },
      { descriptor_sha256: publication.descriptor_sha256 }, { binary_sha256: publication.binary_sha256 },
      { target_source_commit: commit }, { predecessor_source_commit: applied.target_source_commit },
      { predecessor_source_commit: "main" },
      { participant_release_tag: "zerone-dev-1-5542b221864c" },
      { participant_release_tag: "unrelated-participants-v1" },
      { packet_url: applied.packet_url.replace("5542b221864c", "5542b221864c-participants-v1") },
      { extra: true },
    ]) assert.throws(() => buildDevelopmentProfile(commit, successor, { ...applied, ...change } as DevelopmentUpgradeApplied));
    const { knowledge_version: _missing, ...incomplete } = applied;
    assert.throws(() => buildDevelopmentProfile(commit, successor, incomplete as DevelopmentUpgradeApplied));
    assert.throws(() => buildDevelopmentProfile(commit, undefined, applied));
    assert.throws(() => buildDevelopmentProfile(commit, publication, applied));
    assert.throws(() => buildDevelopmentProfile(commit, successor, null));
  });
  it("accepts only separate participant archives matching the observed binary and descriptor", () => {
    const packages = buildDevelopmentProfile(commit, successor, applied).packages!;
    const release = { schema: "zerone-development-participant-release/v1", chain_id: "zerone-dev-1", source_commit: successor.runtime_source_commit, source_tree: "cd".repeat(20), release_tag: packages.tag, release_url: packages.releaseUrl, runtime_image: `registry.fly.io/zerone-dev-1@sha256:${"ef".repeat(32)}`, descriptor_sha256: successor.descriptor_sha256, genesis_sha256: successor.genesis_sha256, rpc_genesis_sha256: successor.rpc_genesis_sha256, runtime_binary_sha256: successor.binary_sha256, artifacts: packages.artifacts.map(({name,platform,url}) => ({name,platform,url,sha256:"67".repeat(32),bytes:1000,binary_sha256:platform === "linux-amd64" ? successor.binary_sha256 : "78".repeat(32)})), bootstrap_consensus: "single-operator", funds: "valueless-development-only", private_keys_in_packages: false, knowledge_version:11, packaging_recipe_sha256:"89".repeat(32), upstream_release_sha256:applied.release_record_sha256, upgrade_packet_sha256:applied.packet_sha256, runtime_image_basis:"Upstream build-image provenance; no new hosted-machine observation.", publication_status:"applied-runtime-verified" };
    validateDevelopmentRelease(release, successor, applied);
    assert.throws(() => validateDevelopmentRelease(release, successor, null));
    for (const change of [
      { release_tag: "zerone-dev-1-5542b221864c" },
      { descriptor_sha256: publication.descriptor_sha256 },
      { runtime_binary_sha256: publication.binary_sha256 },
      { schema: "zerone-development-release/v1" },
      { knowledge_version: 10 },
      { packaging_recipe_sha256: "" },
      { upstream_release_sha256: "ab".repeat(32) },
      { upgrade_packet_sha256: "ab".repeat(32) },
      { runtime_image_basis: "Host image verified by this packager" },
      { publication_status: "candidate; separate dated applied-upgrade and publication verification required" },
      { artifacts: release.artifacts.map((artifact) => ({ ...artifact, url: artifact.url.replaceAll("-participants-v1", "") })) },
    ]) assert.throws(() => validateDevelopmentRelease({ ...release, ...change }, successor, applied));
  });

  // A validator-only binary patch: the served pins name the patch, packages and evidence keep the base.
  const patched: DevelopmentPublication = {
    ...successor,
    runtime_source_commit: "cd".repeat(20), binary_sha256: "de".repeat(32), descriptor_sha256: "ef".repeat(32),
    verified_at: "2026-11-02T12:00:00Z",
    runtime_patch: {
      base_source_commit: successor.runtime_source_commit, base_binary_sha256: successor.binary_sha256,
      base_descriptor_sha256: successor.descriptor_sha256, base_verified_at: successor.verified_at,
      patch_packet_sha256: "f1".repeat(32), record: "docs/reports/development-binary-patch-2026-11-02.json", record_sha256: "a2".repeat(32),
    },
  };
  const participantRelease = (packages: NonNullable<ReturnType<typeof buildDevelopmentProfile>["packages"]>) => ({ schema: "zerone-development-participant-release/v1", chain_id: "zerone-dev-1", source_commit: successor.runtime_source_commit, source_tree: "cd".repeat(20), release_tag: packages.tag, release_url: packages.releaseUrl, runtime_image: `registry.fly.io/zerone-dev-1@sha256:${"ef".repeat(32)}`, descriptor_sha256: successor.descriptor_sha256, genesis_sha256: successor.genesis_sha256, rpc_genesis_sha256: successor.rpc_genesis_sha256, runtime_binary_sha256: successor.binary_sha256, artifacts: packages.artifacts.map(({name,platform,url}) => ({name,platform,url,sha256:"67".repeat(32),bytes:1000,binary_sha256:platform === "linux-amd64" ? successor.binary_sha256 : "78".repeat(32)})), bootstrap_consensus: "single-operator", funds: "valueless-development-only", private_keys_in_packages: false, knowledge_version:11, packaging_recipe_sha256:"89".repeat(32), upstream_release_sha256:applied.release_record_sha256, upgrade_packet_sha256:applied.packet_sha256, runtime_image_basis:"Upstream build-image provenance; no new hosted-machine observation.", publication_status:"applied-runtime-verified" });
  it("binds a runtime patch's served pins to the patch and its packages and evidence to the base", () => {
    const profile = buildDevelopmentProfile(commit, patched, applied);
    assert.equal(profile.packages?.tag, applied.participant_release_tag);
    // The packages' descriptor is the retained base, not the served patch descriptor.
    assert.match(profile.packages!.descriptorUrl, new RegExp(`/${commit}/deploy/networks/zerone-dev-1/network-knowledge-11\\.json$`, "u"));
    assert.match(buildDevelopmentProfile(commit, successor, applied).packages!.descriptorUrl, /\/deploy\/networks\/zerone-dev-1\/network\.json$/u);
    assert.equal(profile.upgradeApplied?.binary_sha256, successor.binary_sha256);
    assert.equal(profile.publication?.runtime_source_commit, patched.runtime_source_commit);
    assert.match(profile.runtimePatch!.recordUrl, new RegExp(`/${commit}/docs/reports/development-binary-patch-2026-11-02\\.json$`, "u"));
    assert.match(profile.runtimePatch!.packetUrl, new RegExp(`/${commit}/deploy/networks/zerone-dev-1/binary-patch-${"cd".repeat(6)}\\.json$`, "u"));
    assert.match(profile.runtimePatch!.scope, /validator-only: the participant and full-node packages keep their base runtime/u);
    const html = developmentPage(profile);
    assert.match(html, new RegExp(`data-descriptor-sha256="${patched.descriptor_sha256}"`, "u"));
    assert.match(html, new RegExp(`data-binary-sha256="${patched.binary_sha256}"`, "u"));
    assert.match(html, /id="runtime-patch"/u);
    assert.ok(html.includes(successor.runtime_source_commit) && html.includes(profile.runtimePatch!.recordUrl));
    assert.doesNotMatch(developmentPage(buildDevelopmentProfile(commit, successor, applied)), /id="runtime-patch"|Patch base source/u);
    // All three release assertions bind to the base: the release passes unchanged ...
    const release = participantRelease(profile.packages!);
    validateDevelopmentRelease(release, patched, applied);
    assert.deepEqual(release, participantRelease(buildDevelopmentProfile(commit, successor, applied).packages!));
    // ... and fails each named assertion if it is rebound to the served patch.
    assert.throws(() => validateDevelopmentRelease({ ...release, descriptor_sha256: patched.descriptor_sha256 }, patched, applied), /Development release descriptor_sha256 mismatch/u);
    assert.throws(() => validateDevelopmentRelease({ ...release, runtime_binary_sha256: patched.binary_sha256 }, patched, applied), /Development runtime binary mismatch/u);
    assert.throws(() => validateDevelopmentRelease({ ...release, artifacts: release.artifacts.map((artifact) => ({ ...artifact, binary_sha256: artifact.platform === "linux-amd64" ? patched.binary_sha256 : artifact.binary_sha256 })) }, patched, applied), /Linux package differs from the deployed runtime binary/u);
    assert.throws(() => validateDevelopmentRelease({ ...release, source_commit: patched.runtime_source_commit }, patched, applied), /identity or scope mismatch/u);
  });
  it("selects the recorded applied observation through a runtime patch's base", () => {
    const recorded = DEVELOPMENT_UPGRADE_APPLIED!;
    const base: DevelopmentPublication = { ...successor, descriptor_sha256: recorded.descriptor_sha256, binary_sha256: recorded.binary_sha256, verified_at: recorded.recorded_at };
    const served: DevelopmentPublication = { ...patched, runtime_patch: { ...patched.runtime_patch!, base_source_commit: base.runtime_source_commit, base_binary_sha256: base.binary_sha256, base_descriptor_sha256: base.descriptor_sha256, base_verified_at: base.verified_at } };
    const profile = buildDevelopmentProfile(commit, served);
    assert.equal(profile.upgradeApplied?.observed_height, "925042");
    assert.equal(profile.packages?.tag, "zerone-dev-1-5542b221864c-participants-v1");
    assert.equal(profile.upgradeProposal, null);
  });
  it("refuses incomplete, ambiguous or unapplied runtime patches", () => {
    const patch = patched.runtime_patch!;
    for (const change of [
      { extra: true }, { record: "docs/reports/other.json" }, { record: "../development-binary-patch-2026-11-02.json" },
      { base_source_commit: patched.runtime_source_commit }, { base_binary_sha256: patched.binary_sha256 },
      { base_descriptor_sha256: patched.descriptor_sha256 }, { base_verified_at: patched.verified_at },
      { base_verified_at: "2026-11-03T00:00:00Z" }, { patch_packet_sha256: "0".repeat(64) }, { base_source_commit: "main" },
      { record_sha256: "0".repeat(64) }, { record_sha256: "A2".repeat(32) }, { record_sha256: "a2".repeat(31) },
      { base_binary_sha256: "bc".repeat(32) }, { base_descriptor_sha256: "bc".repeat(32) }, { base_verified_at: "2026-09-23T12:00:01Z" },
    ]) assert.throws(() => buildDevelopmentProfile(commit, { ...patched, runtime_patch: { ...patch, ...change } } as DevelopmentPublication, applied), Error, JSON.stringify(change));
    const { record: _record, ...incomplete } = patch;
    assert.throws(() => buildDevelopmentProfile(commit, { ...patched, runtime_patch: incomplete } as DevelopmentPublication, applied));
    const { record_sha256: _recordPin, ...unpinned } = patch;
    assert.throws(() => buildDevelopmentProfile(commit, { ...patched, runtime_patch: unpinned } as DevelopmentPublication, applied), /Invalid runtime patch fields/u);
    assert.throws(() => buildDevelopmentProfile(commit, { ...patched, runtime_patch: null } as unknown as DevelopmentPublication, applied));
    assert.throws(() => buildDevelopmentProfile(commit, patched, null), /requires the applied upgrade observation/u);
    assert.throws(() => validateDevelopmentRelease(participantRelease(buildDevelopmentProfile(commit, successor, applied).packages!), patched, null), /requires the applied upgrade observation/u);
  });
});

describe("recorded funding and transfers", () => {
  const terms = { policy_version: 1, kind: 1, paid_amount: "200001", review_budget: "110000", refundable_amount: "0", retained_fee: "90001" };
  it("preserves integer amounts and historical absence", () => {
    assert.equal(money("18446744073709551615"), "18446744073709.551615 development ZRN (18446744073709551615 uzrn)");
    assert.match(fundingSummary({})[0]![1], /Historical message-specific rules/u);
    assert.ok(fundingSummary({ funding_terms: terms }).some(([, text]) => text.includes("200001 uzrn")));
    for (const value of ["01", "-1", "1.0", 2, "18446744073709551616"]) assert.throws(() => money(value));
    assert.throws(() => fundingSummary({ funding_terms: { ...terms, paid_amount: "200000" } }));
    assert.throws(() => fundingSummary({ funding_terms: { ...terms, policy_version: 2 } }));
  });
  it("separates pending reviewer and refund obligations from transferred records", () => {
    const refund = { recipient: "zrn1author", amount: "90001", created_at_block: "42" };
    assert.match(settlementSummary(refund, true)[0]![1], /awaiting transfer/u);
    assert.match(settlementSummary({ ...refund, paid_at_block: "44" }, true)[0]![1], /transferred at block 44/u);
    const review = { created_at_block: "42", paid_at_block: "43", payments: [{ verifier: "zrn1reviewer", amount: "110000", withheld: "0" }], withheld_total: "0" };
    assert.ok(settlementSummary(review, false).some(([label,text]) => label.includes("zrn1reviewer") && text.includes("110000 uzrn")));
    assert.match(settlementSummary(null, true)[0]![1], /does not establish/u);
    assert.throws(() => settlementSummary({ ...refund, paid_at_block: "41" }, true));
  });
});

describe("proposed upgrade notice remains separate from live participation", () => {
  // Final release bytes, with a synthetic proposal ID/time/observation height for rendering only.
  // This fixture is separate from the actual dated governance observation below.
  const proposal: DevelopmentUpgradeProposal = { status: "proposed", target_source_commit: "5542b221864ca0080e143fa82abbef4cd2064f71", height: "300000", proposal_id: "7", recorded_at: "2026-09-13T12:00:00Z", observed_height: "15000", packet_url: "https://github.com/cambridgetcg/zerone-core/releases/download/zerone-dev-1-5542b221864c/UPGRADE.json", packet_sha256: "04f0415a361396e28397155ecb3c0b13d578475ebf1b86c3e2e2b5d533006f75", release_record_url: "https://github.com/cambridgetcg/zerone-core/releases/download/zerone-dev-1-5542b221864c/UPGRADE-RELEASE.json", release_record_sha256: "be85503652e9c467e074970c7169c80d5864a2a34fc620db7ca83d0b435d1d2b" };
  it("publishes the actual dated proposal without replacing the original participant release", () => {
    assert.equal(DEVELOPMENT_UPGRADE_PROPOSAL?.proposal_id, "1");
    assert.equal(DEVELOPMENT_UPGRADE_PROPOSAL?.recorded_at, "2026-09-13T01:12:41Z");
    assert.equal(DEVELOPMENT_UPGRADE_PROPOSAL?.observed_height, "44135");
    const live = buildDevelopmentProfile(commit, publication);
    assert.equal(live.upgradeProposal?.height, "300000");
    assert.equal(live.upgradeProposal?.target_source_commit, proposal.target_source_commit);
    assert.equal(live.upgradeProposal?.packet_sha256, proposal.packet_sha256);
    assert.equal(live.upgradeProposal?.release_record_sha256, proposal.release_record_sha256);
    assert.deepEqual(live.packages, buildDevelopmentProfile(commit, publication, null).packages);
    assert.equal(buildDevelopmentProfile(commit).upgradeProposal, null);
    assert.match(developmentPage(live), /Status observed 2026-09-13T01:12:41Z at block 44135/u);
  });
  it("renders exact proposal metadata with no replacement of live pins or packages", () => {
    const original = buildDevelopmentProfile(commit, publication, null);
    const proposed = buildDevelopmentProfile(commit, publication, proposal);
    assert.deepEqual(proposed.publication, original.publication);
    assert.deepEqual(proposed.packages, original.packages);
    assert.deepEqual(proposed.effects, original.effects);
    assert.equal(proposed.upgradeProposal?.height, "300000");
    const html = developmentPage(proposed);
    assert.match(html, /Proposed · activation not verified here/u);
    assert.match(html, /Proposal 7 · proposed activation block 300000/u);
    assert.match(html, /Status observed 2026-09-13T12:00:00Z at block 15000/u);
    assert.doesNotMatch(html, /not activated|until then/iu);
    assert.ok(html.includes(proposal.packet_url) && html.includes(proposal.packet_sha256));
    assert.ok(html.includes(proposal.release_record_url) && html.includes(proposal.release_record_sha256));
    assert.match(html, /Fresh full nodes need both verified packages/u);
    assert.match(html, /Ordinary claims and conjectures allocate 55%/u);
    assert.match(html, /A refundable amount is not evidence of payment/u);
    assert.match(html, /original compatible participant packages are retained below/u);
    assert.match(html, /<details><summary>Keep participating/u);
    assert.doesNotMatch(developmentPage(original), /id="fund-upgrade"/u);
  });
  it("keeps an unknown proposal ID unpublished", () => {
    assert.equal(buildDevelopmentProfile(commit, publication, null).upgradeProposal, null);
    assert.doesNotMatch(developmentPage(buildDevelopmentProfile(commit, publication, null)), /id="fund-upgrade"/u);
    for (const pending of [undefined, null, "", "pending"]) {
      assert.throws(() => buildDevelopmentProfile(commit, publication, { ...proposal, proposal_id: pending } as unknown as DevelopmentUpgradeProposal));
    }
  });
  it("refuses activation claims, unpinned inputs, cross-release links and ambiguous numbers", () => {
    for (const change of [
      (value: DevelopmentUpgradeProposal) => { (value as { status: string }).status = "activated"; },
      (value: DevelopmentUpgradeProposal) => { value.target_source_commit = publication.runtime_source_commit; },
      (value: DevelopmentUpgradeProposal) => { value.packet_sha256 = ""; },
      (value: DevelopmentUpgradeProposal) => { value.height = "0200000"; },
      (value: DevelopmentUpgradeProposal) => { value.proposal_id = "0"; },
      (value: DevelopmentUpgradeProposal) => { value.observed_height = ""; },
      (value: DevelopmentUpgradeProposal) => { value.observed_height = "015000"; },
      (value: DevelopmentUpgradeProposal) => { value.recorded_at = "2026-99-99T00:00:00Z"; },
      (value: DevelopmentUpgradeProposal) => { value.packet_url = value.packet_url.replace("github.com", "untrusted.invalid"); },
      (value: DevelopmentUpgradeProposal) => { value.release_record_url = value.release_record_url.replace("zerone-dev-1-5542b221864c", "different-release"); },
    ]) { const value = structuredClone(proposal); change(value); assert.throws(() => buildDevelopmentProfile(commit, publication, value)); }
    const { observed_height: _missing, ...missingObservation } = proposal;
    assert.throws(() => buildDevelopmentProfile(commit, publication, missingObservation as DevelopmentUpgradeProposal));
    assert.throws(() => buildDevelopmentProfile(commit, undefined, proposal));
  });
});
