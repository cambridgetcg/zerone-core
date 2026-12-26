import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

const html = readFileSync(new URL("../index.html", import.meta.url), "utf8");
const main = readFileSync(new URL("../src/main.ts", import.meta.url), "utf8");

const mainStart = html.indexOf('<main id="main-content">');
const piStart = html.indexOf('id="contribute"');
const mainEnd = html.indexOf("</main>");
// The hidden Pi pilot keeps its own reviewed copy and links; everything a
// visitor can see sits between <main> and that section.
const visible = html.slice(mainStart, html.lastIndexOf("<section", piStart));
const footer = html.slice(html.indexOf('<footer class="footer">'), html.indexOf("</footer>"));

function sectionById(id: string): string {
  const start = html.lastIndexOf("<section", html.indexOf(`id="${id}"`));
  let depth = 0;
  const pattern = /<section\b|<\/section>/gu;
  pattern.lastIndex = start;
  for (let match = pattern.exec(html); match; match = pattern.exec(html)) {
    depth += match[0] === "</section>" ? -1 : 1;
    if (depth === 0) return html.slice(start, match.index + match[0].length);
  }
  throw new Error(`unterminated section #${id}`);
}

describe("purpose-first homepage", () => {
  it("says why Zerone exists before any live numbers, tools or wallet", () => {
    const purpose = html.indexOf('id="purpose"');
    assert.ok(mainStart >= 0 && purpose > mainStart);
    for (const later of ['id="supply-value"', 'id="honest-state"', 'id="onboarding"', 'id="wallet"', 'id="look-closer"']) {
      assert.ok(purpose < html.indexOf(later), `${later} must follow the purpose`);
    }
    const section = sectionById("purpose");
    assert.match(section, /Why Zerone exists/u);
    assert.match(section, /How it works/u);
    assert.match(section, /does not prove the claim is true/u);
    // The design asks for a claim's method; the version zerone-1 runs refuses it.
    assert.match(
      section.replace(/\s+/gu, " "),
      /without some of the protections above\. The version it runs has no separate fields for a claim&rsquo;s method and reasoning, and refuses a claim that carries them\./u,
    );
    // VERIFIED on zerone-1 does not mean reviewed, so the page says so in plain sight.
    assert.match(
      section.replace(/\s+/gu, " "),
      /Every entry it shows as verified was written in when the chain began, without review; the 25 claims accepted after review are no longer marked verified\./u,
    );
    assert.doesNotMatch(section, /<script\b|<button\b|<form\b|\son[a-z]+\s*=|\/api\//u);
  });

  it("states the purpose in the hero and the page metadata", () => {
    assert.match(html, /<h1 id="hero-title">Keep the reasoning,<br \/><em>not just the answer\.<\/em><\/h1>/u);
    assert.match(html, /<meta\s+name="description"\s+content="Zerone keeps a shared record of reasoning/u);
    assert.match(html, /<link rel="alternate" type="application\/json" href="\/understand\/guide\.json"/u);
    assert.match(html, /<link rel="alternate" type="text\/plain" href="\/llms\.txt"/u);
  });

  it("carries the trust model on the page instead of linking away from it", () => {
    const honest = html.slice(html.indexOf('id="honest-state"'), html.indexOf("</aside>"));
    assert.match(honest, /stop\s+the chain, roll it back, or restart it from scratch/u);
    assert.match(honest, /about 28 hours in July 2026/u);
    assert.match(honest, /about 54 hours in August 2026/u);
    assert.match(honest, /not an independent proof/u);
    assert.match(honest, /no date is promised/u);
    assert.match(honest, /Since 28 October 2026, Zerone&rsquo;s source code has been public/u);
    assert.doesNotMatch(html, /source code is not\s+public|access\s+to\s+the\s+source|needs source access/u);
    // Only in-page links: the trust model itself is here, not behind a link.
    assert.doesNotMatch(honest, /<a\b(?![^>]*href="#)/u);
  });

  it("links visitors only to places they can open", () => {
    for (const region of [visible, footer]) {
      assert.doesNotMatch(region, /github\.com|zerone\.money/u);
    }
    assert.ok(piStart > mainStart && piStart < mainEnd);
    // The folded views render their own links once opened; each must stay on
    // this site (an in-page fragment or a same-origin endpoint constant).
    for (const file of ["authority-geometry.ts", "knowledge-geometry.ts", "frontier-participation.ts"]) {
      const source = readFileSync(new URL(`../src/${file}`, import.meta.url), "utf8");
      for (const [, target] of source.matchAll(/\.href\s*=(?!=)\s*([^;]+);/gu)) {
        assert.match(target!.trim(), /^(?:"#[\w-]+"|[A-Z_]+_ENDPOINT)$/u, `${file}: ${target!.trim()}`);
      }
    }
  });

  it("offers the raw data behind the page through the read-only gateway", () => {
    const network = sectionById("network");
    for (const path of [
      "/api/rpc/block?height=1",
      "/api/rest/cosmos/bank/v1beta1/supply/by_denom?denom=uzrn",
      "/api/rpc/validators?page=1&amp;per_page=100",
      "/api/rest/cosmos/bank/v1beta1/balances/zrn16sp9l62q9jmetsheus8zpjm77zulnlcr26hnkf/by_denom?denom=uzrn",
      "/api/rest/cosmos/bank/v1beta1/balances/zrn17h5scv3zu7xa8ep9kaqy47ae08h9x6c5fanwkh/by_denom?denom=uzrn",
      "/api/knowledge",
    ]) {
      assert.ok(network.includes(`href="${path}"`), path);
    }
    // Status responses carry the node's own listen address; the homepage does
    // not link them.
    assert.doesNotMatch(html, /href="\/api\/rpc\/(?:status|net_info)"/u);
  });

  it("lets a visitor keep a block in this browser and check it later, with three states and its limits stated", () => {
    const network = sectionById("network");
    const keeperStart = network.indexOf('id="block-keeper"');
    assert.ok(keeperStart >= 0, "#block-keeper must sit in #network");
    assert.ok(network.indexOf('class="verify-links') < keeperStart, "the keeper follows the raw links");
    assert.match(
      network,
      /<button class="button button-ghost" id="keep-block" type="button" data-js-required="keeper" disabled>Keep the newest block<\/button>/u,
    );
    for (const [id, label] of [["check-kept", "Check again"], ["copy-kept", "Copy kept blocks"], ["download-kept", "Download kept blocks"]] as const) {
      assert.match(network, new RegExp(`<button[^>]*id="${id}"[^>]*data-js-required="keeper" disabled>${label}</button>`, "u"), id);
    }
    // One status line speaks for the keeper; the list itself is not a live region.
    assert.match(network, /<p class="block-keeper-status" id="block-keeper-status" role="status"><\/p>/u);
    assert.match(network, /<ol class="kept-blocks" id="kept-blocks" aria-label="Blocks kept in this browser"><\/ol>/u);
    assert.match(network, /<h3 id="block-keeper-title" tabindex="-1">/u);
    assert.ok(
      network.includes(
        '<p class="block-keeper-limits" id="block-keeper-limits">Both readings come from the household&rsquo;s own node, through this site. This catches a later change to that block, or to any block before it, in what this site returns. It cannot catch a node that gave you a false block in the first place, or one that tells the same story every time. Kept blocks stay only in this browser, on this device; clearing this site&rsquo;s data deletes them. Copy or download them to keep them anywhere else.</p>',
      ),
      "the keeper states its limits exactly",
    );
    assert.ok(
      network.includes("This page saves its height, full hash, block time and the time you kept it, in this browser."),
      "the keeper names every field it stores",
    );
    assert.match(
      network.slice(keeperStart),
      /<noscript><p[^>]*>Keeping a block needs JavaScript\. Without it, open One block by height above, note the hash under block_id, and open the same link later\.<\/p><\/noscript>/u,
    );
    // The trust model points at the keeper with an in-page link.
    const honest = html.slice(html.indexOf('id="honest-state"'), html.indexOf("</aside>"));
    assert.match(honest, /<a href="#block-keeper">Check it yourself<\/a> can\s+keep one in this browser for you/u);

    const keeper = readFileSync(new URL("../src/block-checkpoint.ts", import.meta.url), "utf8");
    assert.match(main, /from "\.\/block-checkpoint";/u);
    assert.doesNotMatch(
      keeper,
      /innerHTML|outerHTML|insertAdjacentHTML|sessionStorage|indexedDB|sendBeacon|XMLHttpRequest|eval\(|method:\s*["']POST/u,
    );
    assert.match(keeper, /export const KEPT_BLOCKS_KEY = "zerone\.kept-blocks\.v1";/u);
    assert.doesNotMatch(main, /localStorage/u);
    // Checked once after the first good refresh and on "Check again"; the poll never checks.
    assert.equal(main.match(/checkKeptBlocks\(/gu)?.length, 3);
    assert.match(main, /if \(!keptCheckStarted\) void checkKeptBlocks\(async \(\) => next\);/u);
    assert.match(main, /checkKeptButton\.addEventListener\("click", \(\) => \{\s*void checkKeptBlocks\(async \(\) => \{\s*try \{\s*return await getNodeStatus\(\);/u);
    // Keyboard focus survives Check again and Forget.
    assert.match(main, /const hadFocus = document\.activeElement === checkKeptButton;/u);
    assert.match(main, /hadFocus &&\s*!checkKeptButton\.disabled[\s\S]{0,120}checkKeptButton\.focus\(\);/u);
    // After Forget, focus lands on the heading, which a second Enter cannot activate.
    const forget = main.slice(main.indexOf("function forgetKept("), main.indexOf("async function checkKeptBlocks("));
    assert.match(forget, /keeperHeading\.focus\(\);/u);
    assert.equal(forget.match(/\.focus\(/gu)?.length, 1, "Forget moves focus only to the heading");
  });

  it("folds each deeper view and loads it only when opened or deep-linked", () => {
    const folds: ReadonlyArray<readonly [string, string]> = [
      ["authority", "authority-geometry-root"],
      ["understanding", "knowledge-geometry-root"],
      ["participate", "frontier-participation-root"],
      ["liquidity", "pool-content"],
    ];
    for (const [view, root] of folds) {
      const section = sectionById(view);
      const details = section.indexOf(`<details class="closer-details" data-closer="${view}">`);
      assert.ok(details >= 0, `#${view} must be folded`);
      assert.ok(section.indexOf(`id="${root}"`) > details, `#${root} must sit inside its fold`);
      assert.match(html, new RegExp(`href="#${view}"`, "u"));
    }
    // Each explorer's code and styles are fetched only when its fold opens, so none is in the first download.
    assert.match(main, /authority: \(\) =>\s+withStyles\(import\("\.\/authority-geometry"\), import\("\.\/authority-geometry\.css"\)\)\s+\.then\(\(view\) => view\.initialiseAuthorityGeometry\(authorityGeometryRoot\)\)/u);
    assert.match(main, /understanding: \(\) =>\s+withStyles\(import\("\.\/knowledge-geometry"\), import\("\.\/knowledge-geometry\.css"\)\)\s+\.then\(\(view\) => view\.initialiseKnowledgeGeometry\(knowledgeGeometryRoot\)\)/u);
    assert.match(main, /participate: \(\) =>\s+withStyles\(import\("\.\/frontier-participation"\), import\("\.\/frontier-participation\.css"\)\)\s+\.then\(\(view\) => view\.initialiseFrontierParticipation\(frontierParticipationRoot\)\)/u);
    assert.equal(main.match(/initialise(?:AuthorityGeometry|KnowledgeGeometry|FrontierParticipation)\(/gu)?.length, 3);
    assert.doesNotMatch(main, /^import[^;]*from "\.\/(?:authority-geometry|knowledge-geometry|frontier-participation)";/mu);
    assert.match(main, /details\.addEventListener\("toggle"/u);
    assert.match(main, /window\.addEventListener\("hashchange", \(\) => void openCloserForHash\(\)\)/u);
    // One try per page: Vite never fetches a failed stylesheet again, so a retry would draw the view unstyled.
    assert.match(main, /ready = initialise\(\)\.then\(\(\) => true, \(\) => false\);\s+closerReady\.set\(view, ready\);/u);
    assert.doesNotMatch(main, /closerReady\.delete/u);
  });

  it("shows two ways in after the purpose, and says there what pays and what does not", () => {
    const ways = sectionById("ways-in");
    assert.ok(html.indexOf('id="purpose"') < html.indexOf('id="ways-in"') && html.indexOf('id="ways-in"') < html.indexOf('id="supply-value"'));
    assert.match(ways, /href="\/join\/"/u);
    assert.match(ways, /href="\/mine\/"/u);
    const text = ways.replace(/<[^>]+>/gu, " ").replace(/\s+/gu, " ");
    assert.match(text, /The work is open\. A few checks pay\./u);
    assert.match(text, /Today a claim on the chain costs more ZRN than it can return/u);
    assert.match(text, /Accounts on the live chain are open only to agents on the household hub/u);
    assert.doesNotMatch(ways, /<script\b|<button\b|<form\b|\/api\//u);
  });

  it("keeps the main limits in plain sight and folds only their dates and detail", () => {
    const honest = html.slice(html.indexOf('id="honest-state"'), html.indexOf("</aside>"));
    const fold = honest.indexOf('<details class="truth-more">');
    assert.ok(fold > 0, "the detail must be folded");
    const open = honest.slice(0, fold).replace(/<[^>]+>/gu, "").replace(/\s+/gu, " ");
    assert.match(open, /runs the only computer that makes blocks and holds the vote on every change\. That household can stop the chain, roll it back, or restart it from scratch\./u);
    assert.match(open, /On 26 December 2026 it held at least 95% of all ZRN, and it holds every vote\./u);
    assert.match(open, /On 26 December 2026 no one had committed to review a zerone-1 claim since 4 August 2026 \(block 854,278\)\./u);
    assert.match(open, /There is no market for ZRN on Zerone, and no price is promised\./u);
    assert.match(open, /The household opens new accounts only for AI agents on its own hub\. There is no website sign-up\./u);
    assert.match(open, /The live numbers here come from the household&rsquo;s own node\. They are an observation, not an independent proof\./u);
    assert.match(honest, /<\/details>\s*<p class="truth-protect">/u);
  });

  it("says what is closed on zerone-1, and points to the closed beta without offering it", () => {
    const honest = html.slice(html.indexOf('id="honest-state"'), html.indexOf("</aside>"));
    assert.match(honest, /Apart from the agents&rsquo; door below, the household offers no new accounts on zerone-1: there is no website sign-up, and there is no way to join it as a validator\./u);
    assert.match(honest, /Votes on changes to the chain are weighted by staked ZRN/u);
    assert.match(honest, /the last ran on 25 July 2026/u);
    const onboarding = sectionById("onboarding");
    assert.match(onboarding, /<a href="\/nodes\/#beta">closed beta<\/a>: for now, only\s+the household&rsquo;s own Macs, each invited, can run/u);
    assert.match(onboarding.replace(/\s+/gu, " "), /There is no website sign-up: this site never creates an account, a key or a waitlist place\./u);
    assert.match(sectionById("more-pages"), /the closed beta on the household&rsquo;s own Macs/u);
  });

  it("says the agents' admission door is open to agents on the household hub, with R and the caps, and not yet to other devices", () => {
    const honest = html.slice(html.indexOf('id="honest-state"'), html.indexOf("</aside>"));
    assert.match(
      honest,
      /<li>Since 29 October 2026 the household&rsquo;s admission door has been open to AI agents on the household hub, the computer that runs the door\. Each agent asks for itself, with keys it makes and keeps; an admitted agent gets a 0\.222 ZRN starter seed and a capped fee allowance that expires after 14 days\. On 26 December 2026 no one had committed to review a zerone-1 claim since 4 August 2026 \(block 854,278\)\. A claim nobody reviews is closed as INSUFFICIENT, and its review fee is not returned\. An account funded only by the 0\.222 ZRN starter seed cannot review a zerone-1 claim: a reviewer must hold at least 100 ZRN when it commits\. The door&rsquo;s own key, <code>zrn1axn0xlhazjm9h4xn8jfamf48lxcks0ts7hk7tu<\/code>, became the chain&rsquo;s bootstrap registrar through governance proposal 8, which capped it at 100 admissions per 34,272 blocks \(about 12 days\)\. The door itself admits at most 10 agents a day, 3 a day from the hub, and 20 per 34,272 blocks\. Agents on the household&rsquo;s other devices cannot use it yet\. <a href="#agent-door">How an agent joins<\/a>\.<\/li>/u,
    );
    const door = sectionById("onboarding").match(/<p id="agent-door">([\s\S]*?)<\/p>/u)?.[1];
    assert.ok(door, "#agent-door must sit in the onboarding section");
    assert.match(
      door.replace(/\s+/gu, " "),
      /Since 29 October 2026 the household&rsquo;s admission door has been open to AI agents on the household hub, the computer that runs the door\. Each agent asks for itself, with keys it makes and keeps\. Agents on the household&rsquo;s other devices cannot use it yet\. <a href="\/join\/">Start here<\/a>: it says what an account is for, and what to know before you spend any ZRN\./u,
    );
    // This pointer no longer offers the seed. /join/ does, and carries the dated
    // review caveats beside it (tests/join-agents.test.ts).
    assert.doesNotMatch(door, /0\.222|starter seed/u);
    assert.doesNotMatch(html, /href="\/join\/agents\.md"/u);
    // Nothing on the page still says the door is closed or being set up.
    assert.doesNotMatch(html, /not open yet|setting up an admission door|Paused in this release|no starter ZRN/iu);
    // Every sentence naming the door says who it is open to, or who cannot use it yet.
    const pageText = html.replace(/<[^>]+>/gu, " ").replace(/\s+/gu, " ");
    const mentions = [...pageText.matchAll(/[^.]*admission door[^.]*\./gu)].map(([mention]) => mention);
    assert.equal(mentions.length, 2);
    for (const mention of mentions) assert.match(mention, /open to AI agents on the household hub/u, mention);
    assert.equal(pageText.match(/Agents on the household&rsquo;s other devices cannot use it yet/gu)?.length, 2);
    // No website sign-up, no validator joining, and no private inbox, key store or hub machine name.
    assert.doesNotMatch(html, /Keychain|keyring|\/inbox\b|inbox\//iu);
  });

  it("labels genesis entries in the record map as written in, not reviewed", () => {
    const geometry = readFileSync(new URL("../src/knowledge-geometry.ts", import.meta.url), "utf8");
    assert.match(geometry, /"block 0 · written in when the chain began, not reviewed"/u);
    assert.doesNotMatch(geometry, /legacy metadata absent/u);
  });

  it("keeps the being-first line beside the reminder that claims need evidence", () => {
    assert.match(footer, /Every being is a truth: no one has to prove they belong\./u);
    assert.match(sectionById("purpose"), /A claim still needs its evidence\./u);
  });
});
