import "./styles.css";
import { routeLegacyResearchAnchor } from "./research-links";
import {
  getBlockAt,
  getNetworkSnapshot,
  getNodeStatus,
  getRecentBlocks,
  microToDisplay,
  type LiquidityParams,
  type LiquidityPool,
  type LiquidityPoolRegistry,
  type NetworkSnapshot,
  type NodeStatus,
  type RecentBlock,
} from "./api";
import {
  assessKeptBlock,
  checkSummary,
  forgetFromPage,
  keepIntoPage,
  keepResultMessage,
  keeperNotice,
  keptBlocksDownload,
  readKeptBlocks,
  readKeptHeight,
  renderKeptBlocks,
  saveKeptBlocksFile,
  type KeptBlockAssessment,
  type KeptBlocksRead,
  type KeptBlockView,
} from "./block-checkpoint";
import {
  CHAIN_ID,
  NETWORK_PROFILE,
  FEEGRANT_SPONSORSHIP_ENABLED,
  HARD_CAP_ZRN,
} from "./config";
import type { FeeGrantAllowance } from "./feegrant";
import {
  assessNetworkReadiness,
  initialiseOnboarding,
} from "./onboarding";
import type { WalletState } from "./wallet";

// Beta builds select observer.ts before bundling; a stale legacy entry must
// never attach wallet or transaction handlers to a non-legacy profile.
if (NETWORK_PROFILE.mode !== "legacy") throw new Error("Legacy controls disabled for this profile");

routeLegacyResearchAnchor();
window.addEventListener("hashchange", routeLegacyResearchAnchor);

const byId = <T extends HTMLElement>(id: string): T => {
  const element = document.getElementById(id);
  if (!element) throw new Error(`Missing #${id}`);
  return element as T;
};

const networkPill = byId<HTMLDivElement>("network-pill");
const networkPillLabel = byId<HTMLSpanElement>("network-pill-label");
const heroHeight = byId<HTMLElement>("hero-height");
const heroBlockAge = byId<HTMLSpanElement>("hero-block-age");
const heroState = byId<HTMLElement>("hero-state");
const supplyValue = byId<HTMLElement>("supply-value");
const supplyProgress = byId<HTMLProgressElement>("supply-progress");
const validatorValue = byId<HTMLElement>("validator-value");
const validatorNote = byId<HTMLParagraphElement>("validator-note");
const peerValue = byId<HTMLElement>("peer-value");
const peerNote = byId<HTMLParagraphElement>("peer-note");
const poolValue = byId<HTMLElement>("pool-value");
const poolNote = byId<HTMLParagraphElement>("pool-note");
const custodyCopy = byId<HTMLParagraphElement>("custody-copy");
const custodyStaticCopy = custodyCopy.textContent ?? "";
const poolHeading = byId<HTMLElement>("pool-heading");
const poolContent = byId<HTMLDivElement>("pool-content");
const blockRows = byId<HTMLTableSectionElement>("block-rows");
const walletDisconnected = byId<HTMLDivElement>("wallet-disconnected");
const walletConnected = byId<HTMLDivElement>("wallet-connected");
const walletBalance = byId<HTMLSpanElement>("wallet-balance");
const walletAddress = byId<HTMLElement>("wallet-address");
const walletFootnote = byId<HTMLParagraphElement>("wallet-footnote");
const feeGrantSummary = byId<HTMLElement>("feegrant-summary");
const feeGrantOpenButton = byId<HTMLButtonElement>("feegrant-open");
const copyAddressButton = byId<HTMLButtonElement>("copy-address");
const sendOpenButton = byId<HTMLButtonElement>("send-open");
const sendDialog = byId<HTMLDialogElement>("send-dialog");
const sendForm = byId<HTMLFormElement>("send-form");
const sendError = byId<HTMLParagraphElement>("send-error");
const sendSubmit = byId<HTMLButtonElement>("send-submit");
const sendFeePayer = byId<HTMLSelectElement>("send-fee-payer");
const sendNoticeCopy = byId<HTMLParagraphElement>("send-notice-copy");
const feeGrantDialog = byId<HTMLDialogElement>("feegrant-dialog");
const feeGrantForm = byId<HTMLFormElement>("feegrant-form");
const feeGrantError = byId<HTMLParagraphElement>("feegrant-error");
const feeGrantSubmit = byId<HTMLButtonElement>("feegrant-submit");
const feeGrantIncoming = byId<HTMLDivElement>("feegrant-incoming");
const feeGrantRevokeForm = byId<HTMLFormElement>("feegrant-revoke-form");
const feeGrantRevokeSubmit = byId<HTMLButtonElement>(
  "feegrant-revoke-submit",
);
const feeGrantActivation = byId<HTMLParagraphElement>("feegrant-activation");
const authorityGeometryRoot = byId<HTMLElement>("authority-geometry-root");
const knowledgeGeometryRoot = byId<HTMLElement>("knowledge-geometry-root");
const frontierParticipationRoot = byId<HTMLElement>(
  "frontier-participation-root",
);
const piPilotSection = byId<HTMLElement>("contribute");
const keeperHeading = byId<HTMLHeadingElement>("block-keeper-title");
const keepBlockButton = byId<HTMLButtonElement>("keep-block");
const checkKeptButton = byId<HTMLButtonElement>("check-kept");
const copyKeptButton = byId<HTMLButtonElement>("copy-kept");
const downloadKeptButton = byId<HTMLButtonElement>("download-kept");
const keptBlocksList = byId<HTMLOListElement>("kept-blocks");
const blockKeeperStatus = byId<HTMLParagraphElement>("block-keeper-status");
const toast = byId<HTMLDivElement>("toast");
const onboarding = initialiseOnboarding(byId<HTMLElement>("onboarding"));

let snapshot: NetworkSnapshot | null = null;
let connectedWallet: WalletState | null = null;
let networkRefreshRunning = false;
let walletConnectRunning = false;
let toastTimer: number | undefined;
let poolsSignature = "";
let paramsSignature = "";
let sendPending = false;
let feeGrantPending = false;
let walletEpoch = 0;

// The block keeper. Only a visitor's "Keep" stores anything, through
// block-checkpoint.ts; when storage is blocked, kept blocks live in this page.
let kept: KeptBlocksRead = readKeptBlocks();
let keeperMessage = "";
let shownBlocks: RecentBlock[] = [];
const keptViews = new Map<number, KeptBlockView>();
let keptCheckStarted = false;
let keptCheckRunning = false;

const loadWallet = () => import("./wallet");
const BANK_SEND_FEE_UZRN = 200_000n;
const PI_PILOT_ENABLED =
  import.meta.env.VITE_PI_PILOT_ENABLED === "true";
const PI_WALLET_PROOF_ENABLED =
  import.meta.env.VITE_PI_WALLET_PROOF_ENABLED === "true";
const PI_CONSTRUCTIVE_COMPASS_ENABLED =
  import.meta.env.VITE_PI_CONSTRUCTIVE_COMPASS_ENABLED === "true";

function formatHeight(height: number): string {
  return new Intl.NumberFormat("en-GB").format(height);
}

function formatCount(value: string): string {
  return BigInt(value).toLocaleString("en-GB");
}

function timeAgo(value: string): string {
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp)) return "unknown";
  const seconds = Math.max(0, Math.floor((Date.now() - timestamp) / 1_000));
  if (seconds < 5) return "just now";
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  return `${hours}h ago`;
}

function shortValue(value: string, start = 9, end = 7): string {
  if (value.length <= start + end + 1) return value;
  return `${value.slice(0, start)}…${value.slice(-end)}`;
}

function percentFromMillionScale(value: number): string {
  const percent = value / 10_000;
  return `${new Intl.NumberFormat("en-GB", { maximumFractionDigits: 4 }).format(percent)}%`;
}

function readableError(error: unknown): string {
  if (!(error instanceof Error)) return "Something went wrong. Please try again.";
  if ("transactionHash" in error || "txId" in error) return error.message;
  if (/rejected|denied/i.test(error.message)) return "The request was declined in Keplr.";
  if (/failed to fetch|networkerror|load failed/i.test(error.message)) {
    return "The mainnet connection is unavailable right now.";
  }
  return error.message.replace(/^Error:\s*/i, "");
}

function showToast(message: string, tone: "success" | "error" = "success"): void {
  window.clearTimeout(toastTimer);
  toast.textContent = message;
  toast.dataset.tone = tone;
  toast.hidden = false;
  requestAnimationFrame(() => toast.classList.add("is-visible"));
  toastTimer = window.setTimeout(() => {
    toast.classList.remove("is-visible");
    window.setTimeout(() => {
      toast.hidden = true;
    }, 220);
  }, 4_500);
}

function setNetworkState(state: "online" | "offline" | "loading", label: string): void {
  if (networkPill.dataset.state !== state) networkPill.dataset.state = state;
  if (networkPillLabel.textContent !== label) networkPillLabel.textContent = label;
}

function updateMetric(element: HTMLElement, value: string | null): void {
  element.textContent = value ?? "—";
  element.classList.toggle("is-unavailable", value === null);
}

function renderLiquidityParams(params: LiquidityParams | null): void {
  byId("swap-fee").textContent = params
    ? percentFromMillionScale(params.defaultSwapFeeBps)
    : "Unavailable";
  byId("protocol-fee").textContent = params
    ? params.protocolFeePolicy === "LP_ONLY_NO_PROTOCOL_SKIM"
      ? "0% · LPs keep all swap fees"
      : `${percentFromMillionScale(params.protocolFeeBps)} · legacy pre-H1 ZRN-fee skim`
    : "Unavailable";
  byId("minimum-liquidity").textContent = params
    ? `${microToDisplay(params.minInitialLiquidity, 0)} ZRN`
    : "Unavailable";
  byId("max-pools").textContent = params
    ? params.maxPools === 0
      ? "0 · switched off"
      : `${formatHeight(params.maxPools)} open`
    : "Unavailable";
  byId("minimum-reserve").textContent = params
    ? `${BigInt(params.minReserve).toLocaleString("en-GB")} base ${params.minReserve === "1" ? "unit" : "units"}`
    : "Unavailable";
  byId("billing-oracle").textContent = params
    ? params.billingOracleEnabled
      ? "Candidates configured · live gates apply"
      : "Disabled · fail-closed"
    : "Unavailable";
  byId("billing-quotes").textContent = params
    ? params.billingQuoteDenoms.length > 0
      ? `Allowlist: ${params.billingQuoteDenoms.join(", ")}`
      : "Quote allowlist is empty"
    : "Parameter query unavailable";
  const poolDenoms = byId("pool-denoms");
  poolDenoms.textContent = params
    ? params.allowedPoolDenoms.length > 0
      ? params.allowedPoolDenoms.join(", ")
      : "None pending · fail-closed"
    : "Unavailable";
  poolDenoms.title = params?.allowedPoolDenoms.join(", ") ?? "";
  const poolCreators = byId("pool-creators");
  poolCreators.textContent = params
    ? params.poolCreators.length > 0
      ? `${params.poolCreators.length} approved`
      : "None · fail-closed"
    : "Unavailable";
  const creatorAllowlist = byId("pool-creators-list");
  creatorAllowlist.textContent = params
    ? params.poolCreators.length > 0
      ? params.poolCreators.join(", ")
      : "Creator allowlist is empty"
    : "Parameter query unavailable";
  creatorAllowlist.title = params?.poolCreators.join(", ") ?? "";
  byId("oracle-truth").textContent = params
    ? `The ${formatHeight(params.twapWindowBlocks)}-block TWAP setting is the retention and default-query window; each response's window_used proves the actual served span. Billing price discovery ${params.billingOracleEnabled ? "has allowlisted quote-denom candidates, but serves one only from an ACTIVE pool when both denoms are send-enabled, reserves meet the floor, and a complete configured TWAP exists." : "selects no pool while the quote allowlist is empty."} Pool creation ${params.poolCreationEnabled ? "requires a pending one-shot counter-denom grant and an allowlisted creator; successful creation consumes that denom grant." : "is fail-closed while either no one-shot denom grant is pending or the creator allowlist is empty."}`
    : "TWAP and billing-oracle state cannot be inferred while the parameter query is unavailable.";
}

function element<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className?: string,
  text?: string,
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function poolReserve(amount: string, denom: string): string {
  return denom === "uzrn" ? `${microToDisplay(amount)} ZRN` : `${amount} ${denom}`;
}

function poolStatusPresentation(pool: LiquidityPool): {
  label: string;
  className: string;
} {
  if (pool.locked) {
    return { label: `${pool.status.replaceAll("_", " ")} · busy`, className: "locked" };
  }
  switch (pool.status) {
    case "ACTIVE":
      return { label: "Active", className: "active" };
    case "SWAPS_PAUSED":
      return { label: "Swaps paused", className: "paused" };
    case "EXIT_ONLY":
      return { label: "Exit only", className: "exit-only" };
    case "CLOSED":
      return { label: "Closed tombstone", className: "closed" };
    case "PRE_V4":
      return { label: "Pre-v4 · status absent", className: "unknown" };
  }
}

function renderPoolRegistry(registry: LiquidityPoolRegistry | null): void {
  poolContent.replaceChildren();

  if (registry === null) {
    poolHeading.textContent = "Pool list unavailable";
    const state = element("div", "pool-empty error-state");
    state.append(
      element("div", "empty-symbol", "↯"),
      element("h3", "", "The pool list could not be read."),
      element("p", "", "No value has been assumed. Refresh when the mainnet endpoint returns."),
    );
    poolContent.append(state);
    return;
  }

  const { pools } = registry;
  if (pools.length === 0) {
    poolHeading.textContent = "No pools on zerone-1";
    const state = element("div", "pool-empty");
    state.append(
      element("div", "empty-symbol", "0"),
      element("h3", "", "No pools exist."),
      element(
        "p",
        "",
        "So there is no on-chain price for ZRN and no swap route. A pool can only be opened by a creator that governance has approved, for a token governance has admitted.",
      ),
    );
    poolContent.append(state);
    return;
  }

  const activePools = pools.filter((pool) => pool.status === "ACTIVE").length;
  const preV4Pools = pools.filter((pool) => pool.status === "PRE_V4").length;
  if (!registry.complete) {
    poolHeading.textContent = `${pools.length} of ${formatCount(registry.total)} shown · ${activePools} active among shown`;
  } else {
    poolHeading.textContent =
      preV4Pools > 0
        ? `${formatCount(registry.total)} registered · ${preV4Pools} without lifecycle metadata`
        : `${formatCount(registry.total)} registered · ${activePools} active`;
  }
  const list = element("div", "pool-list");
  pools.forEach((pool) => {
    const row = element("article", "pool-row");
    const pair = element("div", "pool-pair");
    pair.append(
      element("span", "pair-mark", "01"),
      element("strong", "", `${pool.denomA} / ${pool.denomB}`),
      element("small", "", shortValue(pool.id, 10, 6)),
    );
    const reserves = element("div", "pool-reserves");
    reserves.append(
      element("span", "", poolReserve(pool.reserveA, pool.denomA)),
      element("span", "", poolReserve(pool.reserveB, pool.denomB)),
    );
    const fee = element("div", "pool-fee");
    fee.append(
      element("span", "", "Swap fee"),
      element("strong", "", percentFromMillionScale(pool.swapFeeBps)),
    );
    const presentation = poolStatusPresentation(pool);
    const status = element(
      "span",
      `pool-status ${presentation.className}`,
      presentation.label,
    );
    if (pool.closedAtBlock !== null) {
      status.title = `Closed at block ${formatHeight(pool.closedAtBlock)}`;
    }
    row.append(pair, reserves, fee, status);
    list.append(row);
  });
  poolContent.append(list);
}

function renderBlocks(blocks: RecentBlock[]): void {
  shownBlocks = blocks;
  keepBlockButton.disabled = blocks.length === 0;
  blockRows.replaceChildren();
  if (blocks.length === 0) {
    const row = element("tr");
    const cell = element("td", "table-empty", "Recent blocks are unavailable.");
    cell.colSpan = 4;
    row.append(cell);
    blockRows.append(row);
    return;
  }

  blocks.forEach((block) => {
    const row = element("tr");
    const height = element("td");
    const heightCode = element("code", "height-code", `#${formatHeight(block.height)}`);
    height.append(heightCode);
    const age = element("td", "", timeAgo(block.time));
    age.dataset.timestamp = block.time;
    const transactions = element("td", "", String(block.transactionCount));
    const hash = element("td");
    hash.title = block.hash;
    hash.append(element("code", "hash-code", shortValue(block.hash, 12, 8)));
    row.append(height, age, transactions, hash);
    blockRows.append(row);
  });
}

function renderBlockKeeper(): void {
  renderKeptBlocks(keptBlocksList, kept.blocks, keptViews, kept.storage, forgetKept);
  // The status line is the keeper's one announcement, so it changes only
  // when its words do.
  const notice = keeperNotice({
    message: keeperMessage,
    storage: kept.storage,
    unreadable: kept.unreadable,
  });
  if (blockKeeperStatus.textContent !== notice) {
    blockKeeperStatus.textContent = notice;
  }
  keepBlockButton.disabled = shownBlocks.length === 0;
  checkKeptButton.disabled = kept.blocks.length === 0 || keptCheckRunning;
  copyKeptButton.disabled = kept.blocks.length === 0;
  downloadKeptButton.disabled = kept.blocks.length === 0;
}

function keepNewestBlock(): void {
  const newest = shownBlocks.reduce<RecentBlock | null>(
    (highest, block) =>
      highest === null || block.height > highest.height ? block : highest,
    null,
  );
  if (newest === null) return;
  const next = keepIntoPage(kept, newest, new Date());
  kept = next.page;
  keeperMessage = keepResultMessage(next.result);
  if (next.result.kind === "kept") {
    keptViews.set(next.result.block.height, { kind: "kept" });
  }
  renderBlockKeeper();
}

function forgetKept(height: number): void {
  kept = forgetFromPage(kept, height);
  keptViews.delete(height);
  keeperMessage = "";
  renderBlockKeeper();
  // The pressed Forget button left with its block, so focus goes to the
  // keeper's heading, which activates nothing. On a button, a second Enter
  // would keep a block nobody asked for or forget another, and a kept block
  // is the visitor's only copy.
  keeperHeading.focus();
}

// Each kept block is read once, in sequence, and judged against the status
// read in the same refresh. The 20-second poll never calls this.
async function checkKeptBlocks(
  readStatus: () => Promise<NodeStatus | null>,
): Promise<void> {
  if (keptCheckRunning) return;
  keptCheckStarted = true;
  keptCheckRunning = true;
  // Check again is disabled while it runs, which drops its focus to the page;
  // focus goes back to it afterwards unless the visitor has moved on.
  const hadFocus = document.activeElement === checkKeptButton;
  const blocks = [...kept.blocks];
  blocks.forEach((block) => keptViews.set(block.height, { kind: "checking" }));
  renderBlockKeeper();
  let foundDifferent = false;
  const assessments: KeptBlockAssessment[] = [];
  try {
    const status = await readStatus();
    for (const block of blocks) {
      const reading =
        status === null
          ? { block: null, readFailed: true }
          : await readKeptHeight(block.height, getBlockAt);
      const checkedAt = new Date().toISOString();
      const assessment = assessKeptBlock(block, {
        ...reading,
        latestHeight: status?.height ?? null,
        catchingUp: status?.catchingUp ?? null,
        earliestHeight: status?.earliestHeight ?? null,
        checkedAt,
      });
      const stillKept = kept.blocks.some(
        (current) =>
          current.height === block.height && current.keptAt === block.keptAt,
      );
      if (!stillKept) continue;
      keptViews.set(block.height, { kind: "checked", assessment, checkedAt });
      assessments.push(assessment);
      if (assessment.state === "different") foundDifferent = true;
      renderBlockKeeper();
    }
  } finally {
    keptCheckRunning = false;
    keeperMessage = checkSummary(assessments);
    renderBlockKeeper();
    const active = document.activeElement;
    if (
      hadFocus &&
      !checkKeptButton.disabled &&
      (active === null || active === document.body)
    ) {
      checkKeptButton.focus();
    }
  }
  if (foundDifferent) {
    showToast(
      "A block you kept is DIFFERENT. See Keep a block, check it later, under Check it yourself.",
      "error",
    );
  }
}

function updateSnapshot(next: NetworkSnapshot): void {
  const previous = snapshot;
  snapshot = next;
  const blockAgeMs = Date.now() - Date.parse(next.blockTime);
  const regressed = previous !== null && next.height < previous.height;
  const chainMatches = next.chainId === CHAIN_ID;
  const readiness = assessNetworkReadiness({
    blockAgeMs,
    catchingUp: next.catchingUp,
    chainMatches,
    regressed,
  });
  const fresh = readiness === "ready" || readiness === "syncing";
  const healthy = readiness === "ready";
  const stateLabel = !chainMatches
    ? "Wrong network"
    : regressed
      ? "Height regression"
      : !fresh
        ? "Mainnet stale"
        : next.catchingUp
          ? "Node syncing"
          : `${CHAIN_ID} live`;
  setNetworkState(
    healthy ? "online" : readiness === "syncing" ? "loading" : "offline",
    stateLabel,
  );
  onboarding.setNetwork(readiness);
  heroHeight.textContent = formatHeight(next.height);
  heroBlockAge.textContent = `dated ${timeAgo(next.blockTime)}`;
  heroState.textContent = healthy
    ? "Running"
    : regressed
      ? "Verify chain"
      : fresh
        ? "Syncing"
        : "Stalled";
  if (regressed) {
    showToast(
      "Chain height moved backwards. Verify the mainnet trust state before acting.",
      "error",
    );
  }

  if (next.supplyUzrn === null) {
    updateMetric(supplyValue, null);
    supplyProgress.value = 0;
  } else {
    const issued = Number(next.supplyUzrn) / 1_000_000;
    updateMetric(
      supplyValue,
      new Intl.NumberFormat("en-GB", { maximumFractionDigits: 6 }).format(issued),
    );
    supplyValue.title = `${microToDisplay(next.supplyUzrn)} ZRN issued`;
    const percentage = Math.min(100, (issued / HARD_CAP_ZRN) * 100);
    supplyProgress.value = percentage;
    supplyProgress.title = `${percentage.toFixed(6)}% issued`;
  }

  updateMetric(validatorValue, next.validators === null ? null : String(next.validators));
  validatorNote.textContent =
    next.validators === null
      ? "Could not read the validator set"
      : next.validators === 1
        ? "One computer makes every block"
        : `${next.validators} computers make blocks`;

  updateMetric(peerValue, next.peers === null ? null : String(next.peers));
  peerNote.textContent =
    next.peers === null
      ? "Could not read the public node"
      : next.peers === 0
        ? "The public node sees no other nodes"
        : `${next.peers} other ${next.peers === 1 ? "node" : "nodes"} connected to the public node`;

  const poolRegistry = next.poolRegistry;
  const pools = poolRegistry?.pools ?? null;
  updateMetric(
    poolValue,
    poolRegistry === null ? null : formatCount(poolRegistry.total),
  );
  const activePoolCount =
    pools?.filter((pool) => pool.status === "ACTIVE").length ?? 0;
  const restrictedPoolCount =
    pools?.filter(
      (pool) =>
        pool.status === "SWAPS_PAUSED" ||
        pool.status === "EXIT_ONLY",
    ).length ?? 0;
  const closedPoolCount =
    pools?.filter((pool) => pool.status === "CLOSED").length ?? 0;
  const preV4PoolCount =
    pools?.filter((pool) => pool.status === "PRE_V4").length ?? 0;
  poolNote.textContent =
    poolRegistry === null
      ? "Could not read the pool list"
      : poolRegistry.pools.length === 0
        ? "None exist, so ZRN has no market here"
        : !poolRegistry.complete
          ? `${poolRegistry.pools.length} records shown of ${formatCount(poolRegistry.total)} · display cap ${poolRegistry.recordCap}`
        : preV4PoolCount > 0
          ? `${preV4PoolCount} ${preV4PoolCount === 1 ? "record has" : "records have"} no lifecycle metadata`
          : `${activePoolCount} active · ${restrictedPoolCount} restricted · ${closedPoolCount} closed`;

  // The static copy names one validator. If the chain ever reports more,
  // say only what this page can see rather than who runs them.
  if (next.validators !== null && next.validators !== 1) {
    custodyCopy.textContent = `${CHAIN_ID} now reports ${next.validators} validators. This page cannot show who runs them, so treat the founding household as still able to stop the chain, roll it back, or restart it from scratch until that is shown otherwise.`;
  } else if (next.validators === 1) {
    custodyCopy.textContent = custodyStaticCopy;
  }

  const nextParamsSignature = JSON.stringify(next.liquidityParams);
  if (nextParamsSignature !== paramsSignature) {
    paramsSignature = nextParamsSignature;
    renderLiquidityParams(next.liquidityParams);
  }
  const nextPoolsSignature = JSON.stringify(next.poolRegistry);
  if (nextPoolsSignature !== poolsSignature) {
    poolsSignature = nextPoolsSignature;
    renderPoolRegistry(next.poolRegistry);
  }
}

async function refreshNetwork(showFailure = true): Promise<void> {
  if (networkRefreshRunning) return;
  networkRefreshRunning = true;
  try {
    const next = await getNetworkSnapshot();
    updateSnapshot(next);
    try {
      renderBlocks(await getRecentBlocks(next.height, 6));
    } catch {
      renderBlocks([]);
    }
    // Kept blocks are checked once per visit, against this refresh's status.
    if (!keptCheckStarted) void checkKeptBlocks(async () => next);
  } catch (error) {
    setNetworkState("offline", "Mainnet unavailable");
    onboarding.setNetwork("unavailable");
    heroState.textContent = snapshot ? "Stale snapshot" : "Unavailable";
    heroBlockAge.textContent = snapshot
      ? `last dated ${timeAgo(snapshot.blockTime)}`
      : "No fresh block received";
    if (!snapshot) {
      updateMetric(supplyValue, null);
      updateMetric(validatorValue, null);
      updateMetric(peerValue, null);
      updateMetric(poolValue, null);
      validatorNote.textContent = "Could not read the validator set";
      peerNote.textContent = "Could not read the public node";
      poolNote.textContent = "Could not read the pool list";
      paramsSignature = "null";
      poolsSignature = "null";
      renderLiquidityParams(null);
      renderPoolRegistry(null);
      renderBlocks([]);
    }
    if (showFailure) showToast(readableError(error), "error");
  } finally {
    networkRefreshRunning = false;
  }
}

function nativeGrantAmount(
  coins: FeeGrantAllowance["spendLimit"],
): string | null {
  if (coins === null) return null;
  return coins.find((entry) => entry.denom === "uzrn")?.amount ?? "0";
}

function feeGrantDetail(grant: FeeGrantAllowance): string {
  if (!grant.supported) {
    return `Unsupported allowance type ${grant.typeUrl}. It can be inspected and revoked, but this interface will not spend it.`;
  }
  const spendLimit = nativeGrantAmount(grant.spendLimit);
  const periodLimit = nativeGrantAmount(
    grant.periodReset !== null &&
      Date.parse(grant.periodReset) <= Date.now()
      ? grant.periodSpendLimit
      : grant.periodCanSpend,
  );
  const messages =
    grant.allowedMessages === null
      ? "all message types"
      : grant.allowedMessages
          .map((message) =>
            message === "/cosmos.bank.v1beta1.MsgSend"
              ? "bank sends"
              : message === "/zerone.claiming_pot.v1.MsgClaim"
                ? "claiming-pot claims"
                : message,
          )
          .join(", ");
  const expiration =
    grant.expiration === null
      ? "no expiry"
      : `expires ${new Intl.DateTimeFormat("en-GB", {
          dateStyle: "medium",
          timeStyle: "short",
        }).format(new Date(grant.expiration))}`;
  const limit =
    spendLimit === null
      ? "no overall fee cap"
      : `${microToDisplay(spendLimit)} ZRN overall fee cap`;
  const period =
    periodLimit === null
      ? ""
      : ` · ${microToDisplay(periodLimit)} ZRN left this period`;
  return `${limit}${period} · ${expiration} · ${messages}`;
}

function renderFeeGrantList(
  container: HTMLElement,
  grants: FeeGrantAllowance[] | null,
): void {
  container.replaceChildren();
  if (grants === null) {
    container.append(
      element(
        "p",
        "feegrant-empty",
        "This feegrant query is temporarily unavailable. No grants are assumed.",
      ),
    );
    return;
  }
  if (grants.length === 0) {
    container.append(
      element(
        "p",
        "feegrant-empty",
        "No accounts currently sponsor this wallet.",
      ),
    );
    return;
  }
  grants.forEach((grant) => {
    const row = element("article", "feegrant-row");
    const addressCode = element(
      "code",
      "",
      shortValue(grant.granter, 13, 9),
    );
    addressCode.title = grant.granter;
    row.append(addressCode);
    row.append(element("p", "", feeGrantDetail(grant)));
    container.append(row);
  });
}

function renderFeeGrantManager(wallet: WalletState): void {
  renderFeeGrantList(
    feeGrantIncoming,
    wallet.incomingFeeGrants,
  );
  feeGrantRevokeSubmit.disabled =
    feeGrantPending || wallet.frozen === true;
  feeGrantRevokeSubmit.textContent =
    wallet.frozen === true
      ? "Account frozen"
      : feeGrantPending
        ? "Waiting for Keplr…"
        : "Review revoke in Keplr";
  feeGrantActivation.hidden = FEEGRANT_SPONSORSHIP_ENABLED;
  feeGrantSubmit.disabled =
    feeGrantPending ||
    wallet.frozen === true ||
    !FEEGRANT_SPONSORSHIP_ENABLED;
  feeGrantSubmit.textContent =
    wallet.frozen === true
      ? "Account frozen"
      : !FEEGRANT_SPONSORSHIP_ENABLED
        ? "Awaiting validator guard"
      : feeGrantPending
        ? "Waiting for Keplr…"
        : "Review grant in Keplr";
}

function renderWallet(wallet: WalletState): void {
  walletDisconnected.hidden = true;
  walletConnected.hidden = false;
  walletBalance.textContent = microToDisplay(wallet.balanceUzrn);
  walletBalance.title = `${microToDisplay(wallet.balanceUzrn)} ZRN`;
  walletAddress.textContent = shortValue(wallet.address, 13, 9);
  walletAddress.title = wallet.accountId;
  copyAddressButton.dataset.address = wallet.address;
  const incoming =
    wallet.incomingFeeGrants === null
      ? "received unavailable"
      : `${wallet.incomingFeeGrants.length} received`;
  feeGrantSummary.textContent = `${incoming} · exact revoke only`;
  const identity = [wallet.name, wallet.accountId];
  if (wallet.did) identity.push(wallet.did);
  if (wallet.accountType) identity.push(`${wallet.accountType} account`);
  if (wallet.frozen !== undefined) {
    identity.push(wallet.frozen ? "Frozen on-chain" : "Active on-chain");
  }
  walletFootnote.textContent = `${identity.join(" · ")} · Balance read directly from ${CHAIN_ID}. Accounts from the earlier Passport sign-up began as shared custody: the people who ran that sign-up kept a copy of their keys.`;
  sendOpenButton.disabled = wallet.frozen === true;
  sendOpenButton.textContent = wallet.frozen === true ? "Account frozen" : "Send ZRN";
  sendOpenButton.title =
    wallet.frozen === true
      ? "This account is frozen on-chain and cannot send ZRN."
      : "";
  feeGrantOpenButton.disabled = false;

  document.querySelectorAll<HTMLButtonElement>(".wallet-connect").forEach((button) => {
    button.textContent = shortValue(wallet.address, 8, 5);
    button.title = wallet.address;
    button.disabled = false;
  });
  onboarding.setWallet({
    state: "connected",
    address: wallet.address,
    balanceZrn: microToDisplay(wallet.balanceUzrn),
  });
}

function renderWalletDisconnected(): void {
  walletDisconnected.hidden = false;
  walletConnected.hidden = true;
  walletAddress.removeAttribute("title");
  delete copyAddressButton.dataset.address;
  sendOpenButton.disabled = false;
  sendOpenButton.textContent = "Send ZRN";
  sendOpenButton.removeAttribute("title");
  feeGrantSummary.textContent = "Not loaded";
  feeGrantOpenButton.disabled = true;
  document.querySelectorAll<HTMLButtonElement>(".wallet-connect").forEach((button) => {
    button.disabled = false;
    button.removeAttribute("title");
    button.textContent =
      button.dataset.disconnectedLabel ??
      (button.classList.contains("compact") ? "Connect wallet" : "Connect Keplr");
  });
  onboarding.setWallet({ state: "disconnected" });
}

async function handleWalletConnect(): Promise<void> {
  if (connectedWallet) {
    byId("wallet").scrollIntoView({ behavior: "smooth", block: "start" });
    return;
  }
  if (walletConnectRunning) return;
  const requestedEpoch = walletEpoch;
  walletConnectRunning = true;
  onboarding.setWallet({ state: "connecting" });
  const buttons = document.querySelectorAll<HTMLButtonElement>(".wallet-connect");
  buttons.forEach((button) => {
    button.disabled = true;
    button.textContent = "Connecting…";
  });
  try {
    const wallet = await (await loadWallet()).connectWallet();
    if (requestedEpoch !== walletEpoch) return;
    connectedWallet = wallet;
    renderWallet(wallet);
    showToast("Wallet connected to zerone-1.");
  } catch (error) {
    if (requestedEpoch !== walletEpoch) return;
    renderWalletDisconnected();
    const message = readableError(error);
    onboarding.setWallet({ state: "error", message });
    showToast(message, "error");
  } finally {
    walletConnectRunning = false;
    if (requestedEpoch !== walletEpoch && connectedWallet === null) {
      void handleWalletConnect();
    }
  }
}

async function handleWalletRefresh(): Promise<void> {
  if (!connectedWallet) return;
  const requestedWallet = connectedWallet;
  const requestedEpoch = walletEpoch;
  const button = byId<HTMLButtonElement>("wallet-refresh");
  button.disabled = true;
  button.textContent = "Refreshing…";
  try {
    const refreshed = await (await loadWallet()).refreshWallet(requestedWallet);
    if (
      requestedEpoch !== walletEpoch ||
      connectedWallet?.address !== requestedWallet.address
    ) {
      return;
    }
    connectedWallet = refreshed;
    renderWallet(refreshed);
    if (feeGrantDialog.open) renderFeeGrantManager(refreshed);
    showToast("Balance refreshed.");
  } catch (error) {
    if (
      requestedEpoch !== walletEpoch ||
      connectedWallet?.address !== requestedWallet.address
    ) {
      return;
    }
    showToast(readableError(error), "error");
  } finally {
    button.disabled = false;
    button.textContent = "Refresh";
  }
}

function updateSendFeeCopy(): void {
  const sponsor = sendFeePayer.value;
  sendNoticeCopy.textContent = sponsor
    ? `Fee sponsor: ${shortValue(sponsor, 13, 9)}. The exact on-chain grant will be checked again before Keplr opens; your wallet still signs and sends its own ZRN.`
    : "Network fee: 0.20 ZRN (200,000 gas × 1 uzrn). Keplr will show the exact recipient, amount, and fee before anything is signed.";
}

async function populateSendFeePayers(wallet: WalletState): Promise<void> {
  const ownBalance = element(
    "option",
    "",
    "Pay 0.20 ZRN from this wallet",
  );
  ownBalance.value = "";
  sendFeePayer.replaceChildren(ownBalance);
  if (!FEEGRANT_SPONSORSHIP_ENABLED) {
    sendFeePayer.disabled = true;
    sendNoticeCopy.textContent =
      "Sponsored spending is off for now. This send will use 0.20 ZRN from your wallet.";
    return;
  }
  const grants = wallet.incomingFeeGrants;
  if (grants !== null) {
    const { BANK_SEND_TYPE_URL, feeGrantAllowsMessage } =
      await import("./feegrant");
    grants
      .filter(
        (grant) =>
          grant.grantee === wallet.address &&
          feeGrantAllowsMessage(
            grant,
            BANK_SEND_TYPE_URL,
            BANK_SEND_FEE_UZRN,
          ),
      )
      .forEach((grant) => {
        const option = element(
          "option",
          "",
          `Use sponsor ${shortValue(grant.granter, 13, 9)}`,
        );
        option.value = grant.granter;
        option.title = grant.granter;
        sendFeePayer.append(option);
      });
  }
  sendFeePayer.disabled = sendFeePayer.options.length === 1;
  updateSendFeeCopy();
}

async function openSendDialog(): Promise<void> {
  if (connectedWallet?.frozen === true) {
    showToast("This account is frozen on-chain and cannot send ZRN.", "error");
    return;
  }
  if (!connectedWallet) return;
  sendError.hidden = true;
  sendError.textContent = "";
  sendDialog.showModal();
  try {
    await populateSendFeePayers(connectedWallet);
  } catch {
    sendFeePayer.disabled = true;
    sendNoticeCopy.textContent =
      "Fee sponsorship could not be verified. This send will use 0.20 ZRN from your wallet.";
  }
  window.setTimeout(() => byId<HTMLInputElement>("send-recipient").focus(), 0);
}

async function handleSend(event: SubmitEvent): Promise<void> {
  event.preventDefault();
  if (!connectedWallet) return;
  sendError.hidden = true;
  sendSubmit.disabled = true;
  sendSubmit.textContent = "Waiting for Keplr…";
  sendPending = true;
  byId<HTMLButtonElement>("send-close").disabled = true;

  const recipient = byId<HTMLInputElement>("send-recipient").value.trim();
  const amount = byId<HTMLInputElement>("send-amount").value.trim();
  const memo = byId<HTMLInputElement>("send-memo").value;

  try {
    const result = await (await loadWallet()).sendZrn(
      connectedWallet,
      recipient,
      amount,
      memo,
      FEEGRANT_SPONSORSHIP_ENABLED
        ? sendFeePayer.value || undefined
        : undefined,
    );
    sendDialog.close();
    sendForm.reset();
    showToast(`Sent. Tx ${shortValue(result.transactionHash, 10, 8)}`);
    window.setTimeout(() => void handleWalletRefresh(), 2_500);
    window.setTimeout(() => void refreshNetwork(false), 2_500);
  } catch (error) {
    const txHash =
      typeof error === "object" && error !== null && "transactionHash" in error
        ? String(error.transactionHash)
        : typeof error === "object" && error !== null && "txId" in error
          ? String(error.txId)
          : "";
    if (txHash) {
      sendDialog.close();
      sendForm.reset();
      showToast(
        `${readableError(error)} Tx ${shortValue(txHash, 10, 8)}. Verify its final result before retrying.`,
        "error",
      );
      window.setTimeout(() => void handleWalletRefresh(), 2_500);
    } else if (sendDialog.open) {
      sendError.textContent = readableError(error);
      sendError.hidden = false;
    } else {
      showToast(readableError(error), "error");
    }
  } finally {
    sendPending = false;
    byId<HTMLButtonElement>("send-close").disabled = false;
    sendSubmit.disabled = false;
    sendSubmit.textContent = "Review in Keplr";
  }
}

function transactionHashFromError(error: unknown): string {
  return typeof error === "object" && error !== null && "transactionHash" in error
    ? String(error.transactionHash)
    : typeof error === "object" && error !== null && "txId" in error
      ? String(error.txId)
      : "";
}

function openFeeGrantDialog(): void {
  if (!connectedWallet) return;
  feeGrantError.hidden = true;
  feeGrantError.textContent = "";
  renderFeeGrantManager(connectedWallet);
  feeGrantDialog.showModal();
  window.setTimeout(
    () => byId<HTMLInputElement>("feegrant-grantee").focus(),
    0,
  );
}

function setFeeGrantPending(pending: boolean): void {
  feeGrantPending = pending;
  byId<HTMLButtonElement>("feegrant-close").disabled = pending;
  if (connectedWallet) renderFeeGrantManager(connectedWallet);
}

async function refreshFeeGrantState(): Promise<void> {
  if (!connectedWallet) return;
  const requestedWallet = connectedWallet;
  const requestedEpoch = walletEpoch;
  const refreshed = await (await loadWallet()).refreshWallet(requestedWallet);
  if (
    requestedEpoch !== walletEpoch ||
    connectedWallet?.address !== requestedWallet.address
  ) {
    return;
  }
  connectedWallet = refreshed;
  renderWallet(refreshed);
  if (feeGrantDialog.open) renderFeeGrantManager(refreshed);
}

async function handleFeeGrant(event: SubmitEvent): Promise<void> {
  event.preventDefault();
  if (!connectedWallet || feeGrantPending) return;
  feeGrantError.hidden = true;
  setFeeGrantPending(true);

  const daysValue = byId<HTMLInputElement>("feegrant-days").value.trim();
  const days = /^\d+$/.test(daysValue) ? Number(daysValue) : 0;
  const allowedMessages: string[] = [];
  if (byId<HTMLInputElement>("feegrant-bank-send").checked) {
    allowedMessages.push("/cosmos.bank.v1beta1.MsgSend");
  }
  if (byId<HTMLInputElement>("feegrant-claim").checked) {
    allowedMessages.push("/zerone.claiming_pot.v1.MsgClaim");
  }

  try {
    if (!FEEGRANT_SPONSORSHIP_ENABLED) {
      throw new Error(
        "Fee grant creation is waiting for the live validator freeze guard.",
      );
    }
    if (!Number.isSafeInteger(days) || days < 1 || days > 30) {
      throw new Error("Expiration must be a whole number from 1 to 30 days.");
    }
    const result = await (await loadWallet()).grantFeeAllowance(
      connectedWallet,
      {
        grantee: byId<HTMLInputElement>("feegrant-grantee").value.trim(),
        spendLimitZrn: byId<HTMLInputElement>("feegrant-limit").value.trim(),
        expiration: new Date(Date.now() + days * 24 * 60 * 60 * 1_000),
        allowedMessages,
      },
    );
    feeGrantForm.reset();
    try {
      await refreshFeeGrantState();
      showToast(
        `Fee grant recorded. Tx ${shortValue(result.transactionHash, 10, 8)}`,
      );
    } catch {
      showToast(
        `Fee grant recorded. Tx ${shortValue(result.transactionHash, 10, 8)}. Refresh to update the list.`,
      );
    }
  } catch (error) {
    const txHash = transactionHashFromError(error);
    if (txHash) {
      feeGrantDialog.close();
      showToast(
        `${readableError(error)} Tx ${shortValue(txHash, 10, 8)}. Verify its final result before retrying.`,
        "error",
      );
    } else {
      feeGrantError.textContent = readableError(error);
      feeGrantError.hidden = false;
    }
  } finally {
    setFeeGrantPending(false);
  }
}

async function handleFeeGrantRevoke(event: SubmitEvent): Promise<void> {
  event.preventDefault();
  if (!connectedWallet || feeGrantPending) return;
  const grantee = byId<HTMLInputElement>(
    "feegrant-revoke-grantee",
  ).value.trim();
  if (
    !window.confirm(
      `Revoke fee sponsorship for ${grantee}? Keplr will show the on-chain transaction before signing.`,
    )
  ) {
    return;
  }

  feeGrantError.hidden = true;
  setFeeGrantPending(true);
  try {
    const result = await (await loadWallet()).revokeFeeAllowance(
      connectedWallet,
      grantee,
    );
    feeGrantRevokeForm.reset();
    try {
      await refreshFeeGrantState();
      showToast(
        `Fee grant revoked. Tx ${shortValue(result.transactionHash, 10, 8)}`,
      );
    } catch {
      showToast(
        `Fee grant revoked. Tx ${shortValue(result.transactionHash, 10, 8)}. Refresh to update the list.`,
      );
    }
  } catch (error) {
    const txHash = transactionHashFromError(error);
    if (txHash) {
      feeGrantDialog.close();
      showToast(
        `${readableError(error)} Tx ${shortValue(txHash, 10, 8)}. Verify its final result before retrying.`,
        "error",
      );
    } else {
      feeGrantError.textContent = readableError(error);
      feeGrantError.hidden = false;
    }
  } finally {
    setFeeGrantPending(false);
  }
}

function initialiseReveal(): void {
  const items = document.querySelectorAll<HTMLElement>(".reveal");
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    items.forEach((item) => item.classList.add("is-visible"));
    return;
  }
  const observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          entry.target.classList.add("is-visible");
          observer.unobserve(entry.target);
        }
      });
    },
    { threshold: 0.08 },
  );
  items.forEach((item) => observer.observe(item));
}

async function initialisePiPilotIfEnabled(): Promise<void> {
  if (!PI_PILOT_ENABLED) return;
  try {
    // Public exploration stays optional and its selection stays in this page.
    // Neither the tree code nor its data loads on the default homepage.
    const constructiveTreeReady = PI_CONSTRUCTIVE_COMPASS_ENABLED
      ? import("./constructive-tree").then(({ initialiseConstructiveTree }) => {
          const constructiveTreeRoot = document.createElement("div");
          constructiveTreeRoot.id = "pi-constructive-tree-root";
          constructiveTreeRoot.className = "ci-tree-root";
          constructiveTreeRoot.setAttribute("aria-label", "Optional public skill explorer");
          piPilotSection.append(constructiveTreeRoot);
          return initialiseConstructiveTree(constructiveTreeRoot);
        })
      : Promise.resolve(null);
    const { initialisePiPilot } = await import("./pi-ui");
    await initialisePiPilot({
      walletProofEnabled: PI_WALLET_PROOF_ENABLED,
      constructiveCompass: PI_CONSTRUCTIVE_COMPASS_ENABLED
        ? constructiveTreeReady.then((constructiveTree) =>
            constructiveTree
              ? {
                  resolveCapability: (id: string) =>
                    constructiveTree.resolveCapability(id),
                  openCapability: (id: string) =>
                    constructiveTree.openCapability(id),
                }
              : null,
          )
        : null,
      getWallet: () => connectedWallet,
      connectWallet: async () => {
        await handleWalletConnect();
        return connectedWallet;
      },
      signWalletProof: async (wallet, message) =>
        (await loadWallet()).signWalletControlProof(wallet, message),
      notify: showToast,
    });
  } catch {
    showToast(
      "The optional Pi pilot is unavailable. The dashboard and Keplr remain available.",
      "error",
    );
  }
}

document.querySelectorAll<HTMLButtonElement>(".wallet-connect").forEach((button) => {
  button.addEventListener("click", () => void handleWalletConnect());
  button.disabled = false;
});
byId("wallet-refresh").addEventListener("click", () => void handleWalletRefresh());
byId("pools-refresh").addEventListener("click", () => void refreshNetwork());
copyAddressButton.addEventListener("click", async () => {
  const address = copyAddressButton.dataset.address;
  if (!address) return;
  try {
    await navigator.clipboard.writeText(address);
    showToast("Address copied.");
  } catch {
    showToast("Copy is unavailable. Select the address in Keplr instead.", "error");
  }
});
sendOpenButton.addEventListener("click", () => void openSendDialog());
sendFeePayer.addEventListener("change", updateSendFeeCopy);
byId("send-close").addEventListener("click", () => {
  if (!sendPending) sendDialog.close();
});
sendDialog.addEventListener("click", (event) => {
  if (event.target === sendDialog && !sendPending) sendDialog.close();
});
sendDialog.addEventListener("cancel", (event) => {
  if (sendPending) event.preventDefault();
});
sendForm.addEventListener("submit", (event) => void handleSend(event));
feeGrantOpenButton.addEventListener("click", openFeeGrantDialog);
byId("feegrant-close").addEventListener("click", () => {
  if (!feeGrantPending) feeGrantDialog.close();
});
feeGrantDialog.addEventListener("click", (event) => {
  if (event.target === feeGrantDialog && !feeGrantPending) {
    feeGrantDialog.close();
  }
});
feeGrantDialog.addEventListener("cancel", (event) => {
  if (feeGrantPending) event.preventDefault();
});
keepBlockButton.addEventListener("click", keepNewestBlock);
checkKeptButton.addEventListener("click", () => {
  void checkKeptBlocks(async () => {
    try {
      return await getNodeStatus();
    } catch {
      return null;
    }
  });
});
copyKeptButton.addEventListener("click", async () => {
  if (kept.blocks.length === 0) return;
  try {
    await navigator.clipboard.writeText(
      keptBlocksDownload(kept.blocks, window.location.origin),
    );
    showToast("Kept blocks copied.");
  } catch {
    showToast("Copy is unavailable. Download the kept blocks instead.", "error");
  }
});
downloadKeptButton.addEventListener("click", () => {
  if (kept.blocks.length === 0) return;
  saveKeptBlocksFile(keptBlocksDownload(kept.blocks, window.location.origin));
});
renderBlockKeeper();
feeGrantForm.addEventListener("submit", (event) => void handleFeeGrant(event));
feeGrantRevokeForm.addEventListener(
  "submit",
  (event) => void handleFeeGrantRevoke(event),
);
window.addEventListener("keplr_keystorechange", () => {
  if (!connectedWallet && !walletConnectRunning) return;
  walletEpoch += 1;
  if (sendDialog.open && !sendPending) sendDialog.close();
  if (feeGrantDialog.open && !feeGrantPending) feeGrantDialog.close();
  connectedWallet = null;
  renderWalletDisconnected();
  void handleWalletConnect();
});

// The deeper views stay folded, and fetch nothing, not even their own code and
// styles, until a visitor opens one or arrives with its fragment. Each
// initialises once, after it is visible, so its layout reads real sizes.
const withStyles = <T>(view: Promise<T>, styles: Promise<unknown>): Promise<T> =>
  Promise.all([view, styles]).then(([loaded]) => loaded);
const closerViews: Record<string, () => Promise<void>> = {
  authority: () =>
    withStyles(import("./authority-geometry"), import("./authority-geometry.css"))
      .then((view) => view.initialiseAuthorityGeometry(authorityGeometryRoot)),
  understanding: () =>
    withStyles(import("./knowledge-geometry"), import("./knowledge-geometry.css"))
      .then((view) => view.initialiseKnowledgeGeometry(knowledgeGeometryRoot)),
  participate: () =>
    withStyles(import("./frontier-participation"), import("./frontier-participation.css"))
      .then((view) => view.initialiseFrontierParticipation(frontierParticipationRoot)),
};
const closerReady = new Map<string, Promise<boolean>>();
const loadCloserView = (view: string): Promise<void> => {
  const initialise = closerViews[view];
  if (!initialise) return Promise.resolve();
  let ready = closerReady.get(view);
  if (!ready) {
    // One try per page. Vite's preload helper marks a stylesheet as loaded before
    // its download ends and never fetches it again, so a second try after a failed
    // download would draw the view without its styles. If its code or styles could
    // not be downloaded, the fold keeps its placeholder and each opening says so.
    ready = initialise().then(() => true, () => false);
    closerReady.set(view, ready);
  }
  return ready.then((loaded) => {
    if (!loaded) showToast("This view could not load. Reload the page to try again.", "error");
  });
};
const openCloserForHash = (): Promise<void> => {
  const view = window.location.hash.slice(1);
  if (!view) return Promise.resolve();
  const details = document.querySelector<HTMLDetailsElement>(
    `details[data-closer="${CSS.escape(view)}"]`,
  );
  if (!details) return Promise.resolve();
  details.open = true;
  return loadCloserView(view);
};
document.querySelectorAll<HTMLDetailsElement>("details[data-closer]").forEach((details) => {
  details.addEventListener("toggle", () => {
    if (details.open) void loadCloserView(details.dataset.closer ?? "");
  });
});
window.addEventListener("hashchange", () => void openCloserForHash());
// Following a link to the fragment already in the URL fires no hashchange, so a
// fold closed after arriving would stay shut; reopen it on the click instead.
document.addEventListener("click", (event) => {
  const link = (event.target as Element | null)?.closest<HTMLAnchorElement>('a[href^="#"]');
  if (link && link.hash === window.location.hash) void openCloserForHash();
});

initialiseReveal();
const initialCloserReady = openCloserForHash();
const piPilotReady = initialisePiPilotIfEnabled();
const initialNetworkReady = refreshNetwork(false);
let initialHashInputsSettled = false;
let initialHashAligned = false;
const alignInitialHash = (): void => {
  if (!initialHashInputsSettled || initialHashAligned) return;
  if (!["#network", "#block-keeper", "#look-closer", "#authority", "#understanding", "#liquidity", "#research", "#participate", "#more-pages"].includes(window.location.hash)) return;
  initialHashAligned = true;
  window.requestAnimationFrame(() => {
    document.getElementById(window.location.hash.slice(1))?.scrollIntoView({ block: "start", behavior: "instant" });
  });
};
const alignPiHash = (): void => {
  if (window.location.hash !== "#contribute" || piPilotSection.hidden) return;
  window.requestAnimationFrame(() => {
    piPilotSection.scrollIntoView({ block: "start", behavior: "instant" });
  });
};
void Promise.allSettled([
  initialCloserReady,
  initialNetworkReady,
]).then(() => {
  initialHashInputsSettled = true;
  alignInitialHash();
});
void piPilotReady.then(alignPiHash);
window.setInterval(() => {
  if (!document.hidden) void refreshNetwork(false);
}, 20_000);
window.setInterval(() => {
  document.querySelectorAll<HTMLElement>("[data-timestamp]").forEach((node) => {
    node.textContent = timeAgo(node.dataset.timestamp ?? "");
  });
  if (snapshot) {
    const prefix = networkPill.dataset.state === "online" ? "dated" : "last dated";
    heroBlockAge.textContent = `${prefix} ${timeAgo(snapshot.blockTime)}`;
  }
}, 1_000);
