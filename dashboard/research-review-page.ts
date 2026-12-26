import type { DevelopmentProfile } from "./development-profile";

const escape = (value: string): string => value.replace(/[&<>"']/gu, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!);

/** Reuse the build's verified publication; imports cannot choose a read endpoint. */
export function researchReviewPage(html: string, profile: DevelopmentProfile, predecessorDescriptor?: string): string {
  if (predecessorDescriptor !== undefined && (!profile.upgradeApplied || !/^[a-f0-9]{64}$/u.test(predecessorDescriptor))) throw new Error("Invalid predecessor descriptor publication");
  const p = profile.publication;
  // A paused network's gateway does not answer: offer no history read, and say why beside the read control.
  const pause = profile.paused;
  const paused = pause ? `<p id="research-development-paused" class="notice">Native history reads are paused. The development network, ${escape(profile.chainId)}, made its last block, ${escape(pause.last_block)}, at ${escape(pause.last_block_at)}. Since ${escape(pause.stopped_on)} it is started only when it is needed, so this page offers no read for now. <a href="/development/">The development page</a> says when reads return.</p>` : "";
  const pins = p && !profile.paused ? `<div id="research-development-reader" hidden data-descriptor-sha256="${p.descriptor_sha256}" data-genesis-sha256="${p.genesis_sha256}" data-rpc-genesis-sha256="${p.rpc_genesis_sha256}" data-runtime-source="${p.runtime_source_commit}" data-binary-sha256="${p.binary_sha256}"${predecessorDescriptor ? ` data-predecessor-descriptor-sha256="${predecessorDescriptor}"` : ""}></div>` : "";
  return html.replace("<!-- RESEARCH_DEVELOPMENT_PINS -->", pins).replace("<!-- RESEARCH_DEVELOPMENT_PAUSE -->", paused)
    .replaceAll("https://github.com/cambridgetcg/zerone-core/tree/main/tools/research-review", `https://github.com/cambridgetcg/zerone-core/tree/${profile.source.commit}/tools/research-review`);
}
