export const DEVELOPMENT_GATEWAY = "https://zerone-dev-1.fly.dev";
export const DEVELOPMENT_CHAIN = "zerone-dev-1";
const REPOSITORY = "https://github.com/cambridgetcg/zerone-core";

export interface DevelopmentPublication {
  schema: "zerone.development-publication/v1";
  chain_id: "zerone-dev-1";
  gateway: "https://zerone-dev-1.fly.dev";
  descriptor_sha256: string;
  genesis_sha256: string;
  rpc_genesis_sha256: string;
  runtime_source_commit: string;
  binary_sha256: string;
  verified_at: string;
  /** Present only while the validator runs an explicitly pinned binary patch of the applied runtime. */
  runtime_patch?: DevelopmentRuntimePatch;
}

/**
 * The publication's own pins name what the endpoint serves: the patch source, binary and
 * descriptor. The participant packages and the applied-upgrade evidence keep the base they
 * were built and observed with, recorded here.
 */
export interface DevelopmentRuntimePatch {
  base_source_commit: string;
  base_binary_sha256: string;
  base_descriptor_sha256: string;
  base_verified_at: string;
  patch_packet_sha256: string;
  record: string;
  record_sha256: string;
}

/** A dated proposed upgrade notice, separate from the live participant publication. */
export interface DevelopmentUpgradeProposal {
  status: "proposed";
  target_source_commit: string;
  height: string;
  proposal_id: string;
  recorded_at: string;
  observed_height: string;
  packet_url: string;
  packet_sha256: string;
  release_record_url: string;
  release_record_sha256: string;
}
/** A dated endpoint observation of an applied upgrade, tied to the participant publication. */
export interface DevelopmentUpgradeApplied extends Omit<DevelopmentUpgradeProposal, "status"> {
  status: "applied";
  knowledge_version: 11;
  descriptor_sha256: string;
  binary_sha256: string;
  predecessor_source_commit: string;
  participant_release_tag: string;
}
export type DevelopmentUpgradeNotice = DevelopmentUpgradeProposal | DevelopmentUpgradeApplied;

// Filled only after observing the applied upgrade, module version and exact runtime pins.
export const DEVELOPMENT_UPGRADE_APPLIED: DevelopmentUpgradeApplied | null = {
  status: "applied",
  target_source_commit: "5542b221864ca0080e143fa82abbef4cd2064f71",
  height: "300000",
  proposal_id: "1",
  recorded_at: "2026-09-23T10:01:17Z",
  observed_height: "925042",
  packet_url: "https://github.com/cambridgetcg/zerone-core/releases/download/zerone-dev-1-5542b221864c/UPGRADE.json",
  packet_sha256: "04f0415a361396e28397155ecb3c0b13d578475ebf1b86c3e2e2b5d533006f75",
  release_record_url: "https://github.com/cambridgetcg/zerone-core/releases/download/zerone-dev-1-5542b221864c/UPGRADE-RELEASE.json",
  release_record_sha256: "be85503652e9c467e074970c7169c80d5864a2a34fc620db7ca83d0b435d1d2b",
  knowledge_version: 11,
  descriptor_sha256: "768d7dd7b389d844670fa7f4ac7b34b41c7b9ac4994f88526369f7726dd993e1",
  binary_sha256: "6cbafddf0d1c8dda3e6ab9f8a5d87d49992f7b699f746ee2d7632e494115a2c6",
  predecessor_source_commit: "ac5684e33b6946a31f6ea260ebf280eace55b033",
  participant_release_tag: "zerone-dev-1-5542b221864c-participants-v1",
};
// Filled only from the operator's verified release and actual proposal receipt.
// Null publishes no upgrade notice or placeholder pins.
export const DEVELOPMENT_UPGRADE_PROPOSAL: DevelopmentUpgradeProposal | null = {
  "status": "proposed",
  "target_source_commit": "5542b221864ca0080e143fa82abbef4cd2064f71",
  "height": "300000",
  "proposal_id": "1",
  "recorded_at": "2026-09-13T01:12:41Z",
  "observed_height": "44135",
  "packet_url": "https://github.com/cambridgetcg/zerone-core/releases/download/zerone-dev-1-5542b221864c/UPGRADE.json",
  "packet_sha256": "04f0415a361396e28397155ecb3c0b13d578475ebf1b86c3e2e2b5d533006f75",
  "release_record_url": "https://github.com/cambridgetcg/zerone-core/releases/download/zerone-dev-1-5542b221864c/UPGRADE-RELEASE.json",
  "release_record_sha256": "be85503652e9c467e074970c7169c80d5864a2a34fc620db7ca83d0b435d1d2b"
};

export function validateDevelopmentUpgradeProposal(value: DevelopmentUpgradeProposal): void {
  const fields = ["status", "target_source_commit", "height", "proposal_id", "recorded_at", "observed_height", "packet_url", "packet_sha256", "release_record_url", "release_record_sha256"];
  if (!value || typeof value !== "object" || Array.isArray(value) || Object.keys(value).length !== fields.length || fields.some((key) => !Object.hasOwn(value, key))) throw new Error("Invalid development upgrade notice fields");
  if (value.status !== "proposed") throw new Error("An upgrade proposal cannot announce activation");
  pin(value.target_source_commit, 40, "proposed source");
  pin(value.packet_sha256, 64, "upgrade packet"); pin(value.release_record_sha256, 64, "upgrade release record");
  for (const key of ["height", "proposal_id", "observed_height"] as const) if (typeof value[key] !== "string" || !/^[1-9][0-9]*$/u.test(value[key]) || value[key].length > 19 || BigInt(value[key]) > 9223372036854775807n) throw new Error("Invalid proposal ID or observed/proposed height");
  if (typeof value.recorded_at !== "string" || !/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/u.test(value.recorded_at) || new Date(value.recorded_at).toISOString() !== value.recorded_at.replace("Z", ".000Z")) throw new Error("Invalid proposal observation date");
  let tag: string | undefined;
  for (const [key, name] of [["packet_url", "UPGRADE.json"], ["release_record_url", "UPGRADE-RELEASE.json"]] as const) {
    const url = new URL(value[key]);
    const match = /^\/cambridgetcg\/zerone-core\/releases\/download\/([A-Za-z0-9._-]+)\/([^/]+)$/u.exec(url.pathname);
    if (url.origin !== "https://github.com" || url.username || url.password || url.search || url.hash || !match || match[1] !== `zerone-dev-1-${value.target_source_commit.slice(0, 12)}` || match[2] !== name || (tag && tag !== match[1])) throw new Error("Upgrade links require one exact Zerone release");
    tag = match[1];
  }
}

function pin(value: unknown, length: number, label: string): asserts value is string {
  if (typeof value !== "string" || !new RegExp(`^[a-f0-9]{${length}}$`, "u").test(value) || /^0+$/u.test(value)) throw new Error(`Invalid ${label} pin`);
}

export function validateDevelopmentUpgradeApplied(value: DevelopmentUpgradeApplied, served: DevelopmentPublication): void {
  validateDevelopmentPublication(served);
  const publication = participantBasis(served);
  const fields = ["status", "target_source_commit", "height", "proposal_id", "recorded_at", "observed_height", "packet_url", "packet_sha256", "release_record_url", "release_record_sha256", "knowledge_version", "descriptor_sha256", "binary_sha256", "predecessor_source_commit", "participant_release_tag"];
  if (!value || typeof value !== "object" || Array.isArray(value) || Object.keys(value).length !== fields.length || fields.some((key) => !Object.hasOwn(value, key))) throw new Error("Invalid applied development upgrade fields");
  const { knowledge_version, descriptor_sha256, binary_sha256, predecessor_source_commit, participant_release_tag, ...notice } = value;
  validateDevelopmentUpgradeProposal({ ...notice, status: "proposed" });
  pin(predecessor_source_commit, 40, "predecessor source");
  if (value.status !== "applied" || knowledge_version !== 11 || BigInt(value.observed_height) < BigInt(value.height)) throw new Error("Applied upgrade requires the observed successor module and height");
  if (value.target_source_commit !== publication.runtime_source_commit || descriptor_sha256 !== publication.descriptor_sha256 || binary_sha256 !== publication.binary_sha256 || value.recorded_at !== publication.verified_at) throw new Error("Applied upgrade does not match the verified publication");
  if (predecessor_source_commit === value.target_source_commit || participant_release_tag !== `zerone-dev-1-${value.target_source_commit.slice(0, 12)}-participants-v1`) throw new Error("Applied upgrade requires distinct predecessor and participant packages");
}

/** The base the participant packages and applied-upgrade evidence bind to; the publication itself when unpatched. */
export function participantBasis(publication: DevelopmentPublication): DevelopmentPublication {
  const patch = publication.runtime_patch;
  if (!patch) return publication;
  const { runtime_patch: _served, ...base } = publication;
  return { ...base, runtime_source_commit: patch.base_source_commit, binary_sha256: patch.base_binary_sha256, descriptor_sha256: patch.base_descriptor_sha256, verified_at: patch.base_verified_at };
}

/** The repository path of a runtime patch's packet, named by the patch source. */
export function runtimePatchPacketPath(publication: DevelopmentPublication): string {
  return `deploy/networks/zerone-dev-1/binary-patch-${publication.runtime_source_commit.slice(0, 12)}.json`;
}

function defaultUpgradeNotice(publication?: DevelopmentPublication): DevelopmentUpgradeNotice | null {
  if (!publication) return null;
  if (DEVELOPMENT_UPGRADE_APPLIED?.target_source_commit === participantBasis(publication).runtime_source_commit) return DEVELOPMENT_UPGRADE_APPLIED;
  return DEVELOPMENT_UPGRADE_PROPOSAL;
}

function packageLinks(sourceCommit: string, runtimeCommit: string, role: "original" | "participant" | "predecessor" = "original", patched = false) {
  const tag = `zerone-dev-1-${runtimeCommit.slice(0, 12)}${role === "participant" ? "-participants-v1" : ""}`;
  const recordPath = `deploy/networks/zerone-dev-1/${role === "predecessor" ? "release-knowledge-10.json" : "release.json"}`;
  // Under a runtime patch, network.json is the served patch descriptor; the packages bind to the retained base.
  const descriptorFile = role === "predecessor" ? "network-knowledge-10.json" : patched ? "network-knowledge-11.json" : "network.json";
  return {
    tag,
    releaseUrl: `${REPOSITORY}/releases/tag/${tag}`,
    recordUrl: `${REPOSITORY}/blob/${sourceCommit}/${recordPath}`,
    recordRawUrl: `https://raw.githubusercontent.com/cambridgetcg/zerone-core/${sourceCommit}/${recordPath}`,
    descriptorUrl: `${REPOSITORY}/blob/${sourceCommit}/deploy/networks/zerone-dev-1/${descriptorFile}`,
    sourceScope: role === "participant" ? "The Linux package identifies the observed version-11 runtime binary. The macOS package contains a separate platform build from the same source. Both include the version-11 descriptor; the checksum record and instructions are pinned to this website's source commit." : "Package source is the runtime commit; the release record and instructions are pinned to this website's source commit.",
    verification: "Verify the archive SHA-256 against the source-pinned release record before extracting or running it. That record also identifies each platform's binary hash. A checksum identifies bytes; it is not a security audit or independent operator trust.",
    artifacts: [
      { platform: "linux-amd64", label: "Linux · x86-64" },
      { platform: "darwin-arm64", label: "macOS · Apple Silicon" },
    ].map(({ platform, label }) => {
      const name = `${tag}-${platform}.tar.gz`;
      return { platform, label, name, url: `${REPOSITORY}/releases/download/${tag}/${name}` };
    }),
  };
}

/** The website links to a committed external checksum record, not a hash supplied by its archive. */
export function validateDevelopmentRelease(value: unknown, served: DevelopmentPublication, notice: DevelopmentUpgradeNotice | null = defaultUpgradeNotice(served)): void {
  validateDevelopmentPublication(served);
  // A runtime patch leaves the packages on their base: every pin below binds to it.
  const publication = participantBasis(served);
  if (served.runtime_patch && notice?.status !== "applied") throw new Error("A runtime patch requires the applied upgrade observation");
  if (publication.runtime_source_commit === DEVELOPMENT_UPGRADE_PROPOSAL?.target_source_commit && notice?.status !== "applied") throw new Error("Successor participant packages require an applied upgrade observation");
  const applied = notice?.status === "applied" ? notice : null;
  if (applied) validateDevelopmentUpgradeApplied(applied, served);
  const object = (item: unknown, fields: string[]): Record<string, unknown> => {
    if (!item || typeof item !== "object" || Array.isArray(item) || Object.keys(item).length !== fields.length || fields.some((key) => !Object.hasOwn(item, key))) throw new Error("Invalid development release fields");
    return item as Record<string, unknown>;
  };
  const release = object(value, ["schema", "chain_id", "source_commit", "source_tree", "release_tag", "release_url", "runtime_image", "descriptor_sha256", "genesis_sha256", "rpc_genesis_sha256", "runtime_binary_sha256", "artifacts", "bootstrap_consensus", "funds", "private_keys_in_packages", ...(applied ? ["knowledge_version", "packaging_recipe_sha256", "upstream_release_sha256", "upgrade_packet_sha256", "runtime_image_basis", "publication_status"] : [])]);
  const expected = packageLinks(publication.runtime_source_commit, publication.runtime_source_commit, applied ? "participant" : "original");
  if (release.schema !== (applied ? "zerone-development-participant-release/v1" : "zerone-development-release/v1") || release.chain_id !== DEVELOPMENT_CHAIN || release.source_commit !== publication.runtime_source_commit || release.release_tag !== expected.tag || release.release_url !== expected.releaseUrl || release.bootstrap_consensus !== "single-operator" || release.funds !== "valueless-development-only" || release.private_keys_in_packages !== false) throw new Error("Development release identity or scope mismatch");
  if (applied) {
    pin(release.packaging_recipe_sha256, 64, "participant packaging recipe");
    if (release.knowledge_version !== applied.knowledge_version || release.upstream_release_sha256 !== applied.release_record_sha256 || release.upgrade_packet_sha256 !== applied.packet_sha256 || release.runtime_image_basis !== "Upstream build-image provenance; no new hosted-machine observation." || release.publication_status !== "applied-runtime-verified") throw new Error("Participant release provenance or observation scope mismatch");
  }
  pin(release.source_tree, 40, "runtime source tree");
  if (typeof release.runtime_image !== "string" || !/^registry\.fly\.io\/zerone-dev-1@sha256:[a-f0-9]{64}$/u.test(release.runtime_image)) throw new Error("Development release requires an immutable runtime image");
  for (const field of ["descriptor_sha256", "genesis_sha256", "rpc_genesis_sha256"] as const) if (release[field] !== publication[field]) throw new Error(`Development release ${field} mismatch`);
  if (release.runtime_binary_sha256 !== publication.binary_sha256) throw new Error("Development runtime binary mismatch");
  if (!Array.isArray(release.artifacts) || release.artifacts.length !== 2) throw new Error("Both compatible development packages are required");
  const seen = new Set<string>();
  for (const item of release.artifacts) {
    const artifact = object(item, ["name", "platform", "url", "sha256", "bytes", "binary_sha256"]);
    const link = expected.artifacts.find((candidate) => candidate.platform === artifact.platform);
    if (!link || seen.has(link.platform) || artifact.name !== link.name || artifact.url !== link.url) throw new Error("Unexpected or duplicate development package");
    seen.add(link.platform);
    pin(artifact.sha256, 64, "archive"); pin(artifact.binary_sha256, 64, "package binary");
    if (typeof artifact.bytes !== "number" || !Number.isSafeInteger(artifact.bytes) || artifact.bytes <= 0 || artifact.bytes > 256 * 1024 * 1024) throw new Error("Development archive exceeds the supported download bound");
    if (link.platform === "linux-amd64" && artifact.binary_sha256 !== publication.binary_sha256) throw new Error("Linux package differs from the deployed runtime binary");
  }
}

function verificationDate(value: unknown): asserts value is string {
  if (typeof value !== "string" || !/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/u.test(value) || new Date(value).toISOString() !== value.replace("Z", ".000Z")) throw new Error("Invalid verification date");
}

export function validateDevelopmentPublication(value: DevelopmentPublication): void {
  const fields = ["schema", "chain_id", "gateway", "descriptor_sha256", "genesis_sha256", "rpc_genesis_sha256", "runtime_source_commit", "binary_sha256", "verified_at", ...(value && typeof value === "object" && Object.hasOwn(value, "runtime_patch") ? ["runtime_patch"] : [])];
  if (!value || typeof value !== "object" || Array.isArray(value) || Object.keys(value).length !== fields.length || fields.some((key) => !Object.hasOwn(value, key))) throw new Error("Invalid development publication fields");
  if (value.schema !== "zerone.development-publication/v1" || value.chain_id !== DEVELOPMENT_CHAIN || value.gateway !== DEVELOPMENT_GATEWAY) throw new Error("Wrong development publication network");
  for (const key of ["descriptor_sha256", "genesis_sha256", "rpc_genesis_sha256", "binary_sha256"] as const) pin(value[key], 64, key);
  pin(value.runtime_source_commit, 40, "runtime source");
  verificationDate(value.verified_at);
  if (value.runtime_patch === undefined) return;
  const patch = value.runtime_patch;
  const patchFields = ["base_source_commit", "base_binary_sha256", "base_descriptor_sha256", "base_verified_at", "patch_packet_sha256", "record", "record_sha256"];
  if (!patch || typeof patch !== "object" || Array.isArray(patch) || Object.keys(patch).length !== patchFields.length || patchFields.some((key) => !Object.hasOwn(patch, key))) throw new Error("Invalid runtime patch fields");
  pin(patch.base_source_commit, 40, "patch base source");
  for (const key of ["base_binary_sha256", "base_descriptor_sha256", "patch_packet_sha256", "record_sha256"] as const) pin(patch[key], 64, key);
  verificationDate(patch.base_verified_at);
  if (typeof patch.record !== "string" || !/^docs\/reports\/development-binary-patch-\d{4}-\d\d-\d\d\.json$/u.test(patch.record)) throw new Error("A runtime patch requires its dated record");
  if (patch.base_source_commit === value.runtime_source_commit || patch.base_binary_sha256 === value.binary_sha256 || patch.base_descriptor_sha256 === value.descriptor_sha256 || patch.base_verified_at >= value.verified_at) throw new Error("A runtime patch requires a distinct, later served runtime");
}

/** A dated record that the operator has stopped the hosted network. */
export interface DevelopmentPause { last_block: string; last_block_at: string; stopped_on: string }

// zerone-dev-1 is started when it is needed, not kept running. Set this to null, in the
// same change that records a new verification, when it is started for public use again.
export const DEVELOPMENT_PAUSE: DevelopmentPause | null = {
  last_block: "7966019",
  last_block_at: "2026-12-18T17:53:15Z",
  stopped_on: "2026-12-23",
};

function pauseText(pause: DevelopmentPause): string {
  return `Paused. The hosted network made its last block, ${pause.last_block}, at ${pause.last_block_at}, with its disk full. Since ${pause.stopped_on} it is started only when it is needed. Its history is kept. Until a new verification date appears here, the faucet, registration, claims, reviews and history reads do not answer.`;
}

/** Build-time publication evidence, never a current network-health assertion. */
export function buildDevelopmentProfile(sourceCommit: string, publication?: DevelopmentPublication, notice: DevelopmentUpgradeNotice | null = defaultUpgradeNotice(publication), pause: DevelopmentPause | null = null) {
  pin(sourceCommit, 40, "website source");
  if (publication !== undefined) validateDevelopmentPublication(publication);
  const basis = publication ? participantBasis(publication) : undefined;
  const proposal = notice?.status === "proposed" ? notice : null;
  const applied = notice?.status === "applied" ? notice : null;
  if (notice !== null && !proposal && !applied) throw new Error("Invalid development upgrade status");
  if (publication?.runtime_patch && !applied) throw new Error("A runtime patch requires the applied upgrade observation");
  if (basis?.runtime_source_commit === DEVELOPMENT_UPGRADE_PROPOSAL?.target_source_commit && !applied) throw new Error("Successor participant packages require an applied upgrade observation");
  if (proposal !== null) { validateDevelopmentUpgradeProposal(proposal); if (!basis || proposal.target_source_commit === basis.runtime_source_commit) throw new Error("Proposed target requires a distinct live predecessor publication"); }
  if (applied !== null) { if (!publication) throw new Error("Applied upgrade requires a verified publication"); validateDevelopmentUpgradeApplied(applied, publication); }
  if (pause !== null) {
    if (!publication) throw new Error("A pause describes a published network");
    if (!/^[1-9]\d*$/u.test(pause.last_block) || !/^\d{4}-\d\d-\d\d$/u.test(pause.stopped_on)) throw new Error("Invalid pause record");
    verificationDate(pause.last_block_at);
    if (pause.last_block_at <= publication.verified_at) throw new Error("A pause must follow the last verification");
  }
  const source = (path: string) => `${REPOSITORY}/blob/${sourceCommit}/${path}`;
  const patch = publication?.runtime_patch;
  return {
    schema: "zerone.development-guide/v1",
    chainId: DEVELOPMENT_CHAIN,
    title: "Work on a claim together",
    repositoryAccess: "public",
    accessNote: "Since 28 October 2026 the source repository and its GitHub-hosted client packages have been public and download without a GitHub account. The public history reader remains separate. Retrieve the exact release and its pinned checksum record; a generic source build is not a replacement for the compatible package. This notice does not change network admission.",
    availability: pause ? "paused-started-when-needed" : publication ? "operator-verified-publication" : "verification-pending",
    paused: pause,
    status: pause ? pauseText(pause) : publication ? `Deployment checked ${publication.verified_at}. Availability can change; reads below make a new endpoint observation.` : "Deployment verification pending. This page does not yet offer network reads or announce open participation.",
    source: { commit: sourceCommit, guide: source("docs/SHARED-DEVELOPMENT.md"), client: source("scripts/shared-claims.py"), scope: "Website documentation and participant client source; deployed binary source is identified separately." },
    endpoints: { descriptor: `${DEVELOPMENT_GATEWAY}/network.json`, genesis: `${DEVELOPMENT_GATEWAY}/genesis.json`, gateway: DEVELOPMENT_GATEWAY },
    publication: publication ?? null,
    packages: basis ? packageLinks(sourceCommit, basis.runtime_source_commit, applied ? "participant" : "original", Boolean(patch)) : null,
    runtimePatch: patch ? {
      ...patch,
      packetUrl: source(runtimePatchPacketPath(publication!)),
      recordUrl: source(patch.record),
      scope: `The hosted validator runs an explicitly pinned binary patch of the applied runtime: the deployed runtime source, binary and descriptor pins name the patch. Consensus, genesis, identities and the faucet journal are unchanged. The patch is validator-only: the participant and full-node packages keep their base runtime ${patch.base_source_commit.slice(0, 12)}, and their Linux binary is that base binary. The dated record has the hashes, checks and rollback.`,
    } : null,
    predecessorPackages: applied ? packageLinks(sourceCommit, applied.predecessor_source_commit, "predecessor") : null,
    upgradeApplied: applied ? {
      ...applied,
      name: "knowledge-fund-settlement-v1",
      label: "Applied · dated endpoint observation",
      releaseUrl: applied.packet_url.replace(/\/download\/([^/]+)\/UPGRADE\.json$/u, "/tag/$1"),
      evidenceUrl: source("docs/reports/development-publication-2026-09-23.json"),
      specUrl: source("docs/specs/knowledge-fund-settlement-v1.md"),
      runtimeGuideUrl: source("deploy/networks/zerone-dev-1/README.md") + "#stage-a-knowledge-10-to-11-upgrade",
      effect: `The endpoint reported this upgrade applied at block ${applied.height} and knowledge version 11. The participant publication below identifies the observed successor descriptor and binary. This dated endpoint observation is not an independent application-state proof or a guarantee of current availability.`,
      participantContinuity: "New participants use the separate version-11 client packages below. Existing participant homes and original commitments remain usable with their verified original client; deadlines and historical claim rules are preserved. Older binaries omit the new funding fields, which the current history reader can display.",
      followerContinuity: `Fresh full nodes replay from the original genesis with the predecessor package, then use the immutable upgrade bundle to stage version 10 before block ${applied.height} and version 11 from that boundary onward. The new participant descriptor does not replace the original replay input. No genesis reset or identity replacement is part of this path.`,
      funding: "New admissions retain explicit funding terms. Ordinary claims and conjectures allocate 55% to review and retain the remainder; challenges allocate 55% to review and make the remainder refundable for every terminal verdict. With no eligible reveals the review budget is refundable too. A refundable amount is not evidence of payment. Network fees are separate, and old claims keep their original rules.",
    } : null,
    upgradeProposal: proposal ? {
      ...proposal,
      name: "knowledge-fund-settlement-v1",
      label: "Proposed · activation not verified here",
      releaseUrl: proposal.packet_url.replace(/\/download\/([^/]+)\/UPGRADE\.json$/u, "/tag/$1"),
      specUrl: source("docs/specs/knowledge-fund-settlement-v1.md"),
      runtimeGuideUrl: source("deploy/networks/zerone-dev-1/README.md") + "#stage-a-knowledge-10-to-11-upgrade",
      effect: "This dated proposal notice does not verify activation. The original compatible participant packages remain available below. An applied upgrade and successor descriptor require separate observation and publication.",
      participantContinuity: "Existing participant homes remain usable with their original verified package, binary, descriptor and client files. Existing commitments keep their original deadlines and can be revealed with that client. Older binaries omit the new funding fields; the current history reader can display them when the chain returns them.",
      followerContinuity: "Fresh full nodes need both verified packages: use the predecessor helper to join the original genesis, then stage both binaries with the successor helper. Replay uses version 10 until the exact upgrade boundary and version 11 afterward. No genesis reset or identity replacement is part of this path.",
      funding: "After actual activation, new admissions retain explicit funding terms. Ordinary claims and conjectures allocate 55% to review and retain the remainder; challenges allocate 55% to review and make the remainder refundable for every terminal verdict. With no eligible reveals the review budget is refundable too. A refundable amount is not evidence of payment. Network fees are separate, and old claims keep their original rules.",
    } : null,
    exampleClaim: publication ? {
      claimId: "8db0bccfb17b9a5ad1cf2389b79abd38",
      url: "/development/?claim=8db0bccfb17b9a5ad1cf2389b79abd38",
      includedAtHeight: "432",
      observedOn: "2026-09-12",
      label: "Read the operator-owned example",
      scope: "An operator-owned prime-polynomial exercise was included at height 432 on 12 September 2026. At that check it had no reviews or challenges. This is a setup exercise, with no claim of acceptance or independent endorsement; open it for a new endpoint observation.",
    } : null,
    // A fixed link to one handoff and a public offer template; never a list of claims awaiting review.
    reviewHandoff: publication ? {
      prepared: "2026-09-23",
      guide: source("docs/DEVELOPMENT-REVIEW-HANDOFF.md"),
      offer: `${REPOSITORY}/issues/new?template=review-offer.md`,
      text: "The review handoff, prepared on 23 September 2026, sets out one bounded review on zerone-dev-1 and records no completed participant review. You keep your own keys and choose your own vote, reasons and scope. Nobody is asked to agree in advance, and stopping or silence carries no score. An offer opens no review round and does not show that you are independent of the operator; that is recorded separately. No response time is promised.",
      privacy: "Opening the link sends nothing. Posting the issue needs a GitHub account and makes it public. Never include keys, salts or unrevealed reviews.",
    } : null,
    consensus: "The initial consensus has one operator-controlled validator seat. Development funds and full nodes do not confer block-signing membership. Separately controlled contributors and reviewers are welcome; several addresses do not prove independent people or agents.",
    funds: "Valueless development funds: 1,000 ZRN per address, once, within a 100,000 ZRN lifetime faucet budget. At most 5 new grants per IP per hour and 10 globally per hour. No cash value, promised future allocation, implied scientific credibility or proof of personhood. Existing development fee and review-settlement rules still apply.",
    reviews: "Commit and reveal each allow 3,600 blocks by default. Follow the round's actual height deadlines; block counts are not a wall-clock guarantee. Keep your committed review and salt locally until reveal.",
    resets: "A reset requires a new chain ID and a public notice preserving the old public history. This network does not replace zerone-1 or activate zerone-2.",
    privacy: "Claims, reasons, references and revealed reviews become public records. Publish only material you may share; corrections do not make prior public material private.",
    effects: { browserReads: publication && !pause ? "fixed-development-gateway-GET-only" : "none", browserFaucet: false, wallet: false, signing: false, transactions: false, browserStorage: false, agentProtocolEndpoint: false },
  } as const;
}
export type DevelopmentProfile = ReturnType<typeof buildDevelopmentProfile>;
