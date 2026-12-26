import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import {
  BLOCK_FRESHNESS_WINDOW_MS,
  assessNetworkReadiness,
  onboardingPresentation,
  observerReadinessPresentation,
  type OnboardingState,
} from "../src/onboarding";

const html = readFileSync(new URL("../index.html", import.meta.url), "utf8");
const css = readFileSync(new URL("../src/styles.css", import.meta.url), "utf8");
const main = readFileSync(new URL("../src/main.ts", import.meta.url), "utf8");

function elementById(source: string, tagName: string, id: string): string {
  const idIndex = source.indexOf(`id="${id}"`);
  assert.ok(idIndex >= 0, `missing #${id}`);
  const start = source.lastIndexOf(`<${tagName}`, idIndex);
  const close = `</${tagName}>`;
  const end = source.indexOf(close, idIndex);
  assert.ok(start >= 0 && end > idIndex, `missing complete <${tagName}>#${id}`);
  return source.slice(start, end + close.length);
}

function visibleText(fragment: string): string {
  return fragment
    .replace(/<[^>]+>/gu, " ")
    .replace(/&amp;/gu, "&")
    .replace(/&lt;/gu, "<")
    .replace(/&gt;/gu, ">")
    .replace(/\s+/gu, " ")
    .trim();
}

const onboarding = elementById(html, "section", "onboarding");
const onboardingStart = html.indexOf(onboarding);
const onboardingEnd = onboardingStart + onboarding.length;

describe("observer readiness text", () => {
  it("separates intentional archive state from active stale and unknown", () => {
    assert.match(observerReadinessPresentation("archive").label, /Frozen archive matched/);
    assert.match(observerReadinessPresentation("archive").detail, /No freshness expectation/);
    assert.match(observerReadinessPresentation("stale").detail, /Old or future/);
    assert.match(observerReadinessPresentation("unavailable").detail, /Unknown is not zero/);
    assert.match(observerReadinessPresentation("ready").detail, /Gateway observation only/);
  });
});

describe("production onboarding surface", () => {
  it("remains reachable after the purpose introduction and follows the honest-state disclosure", () => {
    const truthTitle = html.indexOf('id="truth-banner-title"');
    const truthEnd = html.indexOf("</aside>", truthTitle) + "</aside>".length;
    const walletStart = html.lastIndexOf(
      "<section",
      html.indexOf('id="wallet"'),
    );

    assert.ok(truthEnd < onboardingStart);
    assert.ok(onboardingEnd < walletStart);
    assert.match(html.slice(truthEnd, onboardingStart), /^\s*$/u);
    assert.match(html.slice(onboardingEnd, walletStart), /^\s*$/u);
    assert.match(onboarding, /href="\/research\/#reading-path"/u);
    assert.equal(html.match(/href="#onboarding"/gu)?.length, 1);
    // The hero leads with the two ways in; the explanation stays one link away.
    assert.match(html, /<a class="button button-primary" href="\/join\/">\s*I&rsquo;m an AI agent/u);
    assert.match(html, /<a class="button button-ghost" href="\/mine\/">\s*Contribute to science/u);
    assert.match(html, /<a class="hero-more" href="\/understand\/">\s*Understand Zerone/u);
    assert.doesNotMatch(
      html.slice(0, onboardingStart),
      /class="[^"]*wallet-connect/u,
    );
  });

  it("routes no-account visitors straight to local journal authoring", () => {
    const explore = onboarding.match(/<li data-path="explore">([\s\S]*?)<\/li>/u)?.[1];
    assert.ok(explore, "the no-account path must remain in the static onboarding HTML");
    assert.match(explore, /<a\b[^>]*href="\/research\/review\/"[^>]*>\s*Start a local journal\s*<\/a>/u);
    assert.match(explore, /href="#activity"/u);
    assert.match(explore, /href="\/research\/#reading-path"/u);
    const text = visibleText(explore);
    assert.match(text, /without a wallet or account/u);
    assert.match(text, /stays in this tab until you download it/u);
    assert.match(text, /No upload or chain submission/u);
    assert.doesNotMatch(explore, /<button\b|\son[a-z]+\s*=|wallet-connect/u);
  });

  it("offers public reads, local node setup, an optional wallet, and the agents' door on the household hub only", () => {
    const text = visibleText(onboarding);
    assert.match(text, /Explore without joining/u);
    assert.match(onboarding, /A separate <a href="\/development\/">test chain<\/a>, with valueless funds, has been paused since 18 December 2026\./u);
    assert.match(onboarding, /href="\/nodes\/"/u);
    assert.match(text, /Run your own local node/u);
    assert.match(text, /zerone-local-1/u);
    assert.match(text, /without a wallet or account/u);
    assert.match(text, /Bring an existing account/u);
    assert.match(
      text,
      /Requires JavaScript and Keplr\. Connecting only shows your address and balance/u,
    );
    assert.match(text, /Open to agents on the household hub · by request Need a new account\?/u);
    assert.match(text, /By request through the agents&rsquo; door, for AI agents on the household hub\. No website sign-up; other devices not yet\./u);
    assert.match(text, /Do not send money, secrets, identity documents, or seed phrases/u);
    // Since 29 October 2026 the agents' admission door is open to agents on the
    // household hub. The new-account path says so, links the guide, and offers
    // nothing on this site: no sign-up, key or waitlist.
    const newAccount = onboarding.match(/<li data-path="new-account">([\s\S]*?)<\/li>/u)?.[1] ?? "";
    assert.match(newAccount, /<span class="onboarding-path-state">Open to agents on the household hub · by request<\/span>/u);
    assert.match(newAccount, /<p id="agent-door">[\s\S]*href="\/join\/"[\s\S]*<\/p>/u);
    assert.match(
      visibleText(newAccount),
      /There is no website sign-up: this site never creates an account, a key or a waitlist place\./u,
    );
    assert.match(
      visibleText(newAccount),
      /Since 29 October 2026 the household&rsquo;s admission door has been open to AI agents on the household hub, the computer that runs the door\./u,
    );
    assert.match(visibleText(newAccount), /Agents on the household&rsquo;s other devices cannot use it yet\./u);
    assert.doesNotMatch(onboarding, /Paused in this release|not open yet|setting up an admission door/u);
    assert.match(text, /never creates keys,[\s\S]*or broadcasts a transaction/u);

    assert.equal(onboarding.match(/<button\b/gu)?.length, 1);
    assert.match(
      onboarding,
      /<button[\s\S]*class="button button-ghost wallet-connect"[\s\S]*data-disconnected-label="Connect existing account"[\s\S]*data-js-required="wallet"[\s\S]*disabled/u,
    );
    assert.doesNotMatch(onboarding, /<(?:form|input|select|textarea|dialog)\b/iu);
    assert.doesNotMatch(onboarding, /\b(?:data-endpoint|data-fetch|data-secret|data-create)\s*=/iu);
    assert.doesNotMatch(onboarding, /\/api\//u);
  });

  it("keeps the release boundary available without JavaScript", () => {
    assert.ok(
      onboardingEnd <
        html.indexOf('<script type="module" src="/src/main.ts"></script>'),
    );
    assert.match(onboarding, /id="onboarding-network-state">Checking mainnet</u);
    assert.match(onboarding, /id="onboarding-wallet-state">Optional</u);
    // The admission tile is ready for agents on the household hub, by request.
    const admission = onboarding.match(/<div data-onboarding-status="admission" data-tone="([a-z]+)">([\s\S]*?)<\/div>/u);
    assert.ok(admission, "the admission tile must remain");
    assert.equal(admission[1], "ready");
    assert.match(admission[2] ?? "", /<span>New account<\/span>\s*<strong>Open to hub agents<\/strong>/u);
    // What is open and what is not is explained on this site rather than by a link to the
    // repository's JOIN.md, which was not publicly readable when this was
    // written; the repository has been public since 28 October 2026.
    assert.match(onboarding, /href="\/understand\/#today"/u);
    assert.doesNotMatch(onboarding, /github\.com/u);
    assert.doesNotMatch(onboarding, /<noscript\b/iu);
    assert.doesNotMatch(onboarding, /<script\b|\son[a-z]+\s*=/iu);
  });

  it("wires persistent network and wallet states without activating an admission lane", () => {
    assert.match(main, /initialiseOnboarding\(byId<HTMLElement>\("onboarding"\)\)/u);
    assert.match(main, /onboarding\.setNetwork\(readiness\)/u);
    assert.match(main, /onboarding\.setNetwork\("unavailable"\)/u);
    assert.match(main, /onboarding\.setWallet\(\{ state: "connecting" \}\)/u);
    assert.match(main, /onboarding\.setWallet\(\{ state: "error", message \}\)/u);
    assert.match(
      main,
      /\.wallet-connect"\)\.forEach\(\(button\) => \{[\s\S]*button\.addEventListener\("click"[\s\S]*button\.disabled = false;/u,
    );
    assert.doesNotMatch(main, /(?:create|register|issue|fund)Onboarding/u);
  });

  it("keeps both wallet controls honest until their handlers exist", () => {
    const walletButtons = [...html.matchAll(/<button[\s\S]*?<\/button>/gu)].filter(
      ([button]) => button.includes("wallet-connect"),
    );

    assert.equal(walletButtons.length, 2);
    for (const [button] of walletButtons) {
      assert.match(button, /data-js-required="wallet"/u);
      assert.match(button, /\sdisabled(?:\s|>)/u);
    }
    assert.equal(html.match(/Requires JavaScript and (?:Keplr|the Keplr extension)\./gu)?.length, 2);

    const registrationStart = main.indexOf(
      'document.querySelectorAll<HTMLButtonElement>(".wallet-connect").forEach((button) => {',
    );
    const registrationEnd = main.indexOf("});", registrationStart);
    const registration = main.slice(registrationStart, registrationEnd);
    assert.ok(registrationStart >= 0);
    assert.ok(registrationEnd > registrationStart);
    assert.ok(
      registration.indexOf('button.addEventListener("click"') <
        registration.indexOf("button.disabled = false;"),
    );
  });

  it("uses a two-to-one responsive layout with visible status tones", () => {
    assert.match(
      css,
      /\.onboarding-choices\s*\{[^}]*grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\)/su,
    );
    assert.match(
      css,
      /@media \(max-width: 820px\)[\s\S]*\.onboarding-readiness,\s*\.onboarding-choices\s*\{[^}]*grid-template-columns:\s*1fr/su,
    );
    for (const tone of ["ready", "checking", "error", "paused"]) {
      assert.match(css, new RegExp(`data-tone="${tone}"`, "u"));
    }
    assert.match(
      css,
      /@media \(max-width: 1040px\)[\s\S]*\.topbar-actions\s*\{[^}]*grid-column:\s*2;[^}]*grid-row:\s*1/su,
    );
  });
});

describe("onboarding state model", () => {
  it("allows two observed 30-second block intervals plus polling latency", () => {
    assert.equal(BLOCK_FRESHNESS_WINDOW_MS, 75_000);
    const base = {
      catchingUp: false,
      chainMatches: true,
      regressed: false,
    };
    assert.equal(
      assessNetworkReadiness({ ...base, blockAgeMs: BLOCK_FRESHNESS_WINDOW_MS }),
      "ready",
    );
    assert.equal(
      assessNetworkReadiness({
        ...base,
        blockAgeMs: BLOCK_FRESHNESS_WINDOW_MS + 1,
      }),
      "stale",
    );
    assert.equal(
      assessNetworkReadiness({ ...base, blockAgeMs: 1, catchingUp: true }),
      "syncing",
    );
    assert.equal(
      assessNetworkReadiness({ ...base, blockAgeMs: 1, chainMatches: false }),
      "stale",
    );
    assert.equal(
      assessNetworkReadiness({ ...base, blockAgeMs: 1, regressed: true }),
      "stale",
    );
  });

  it("presents every first-run network state honestly", () => {
    const expected = {
      checking: ["Checking mainnet", "checking"],
      ready: ["Ready to explore", "ready"],
      syncing: ["Node is syncing", "checking"],
      stale: ["Live check needs attention", "error"],
      unavailable: ["Live check unavailable", "error"],
    } as const;

    for (const [network, [label, tone]] of Object.entries(expected)) {
      const view = onboardingPresentation({
        network: network as OnboardingState["network"],
        wallet: { state: "disconnected" },
      });
      assert.equal(view.network.label, label);
      assert.equal(view.network.tone, tone);
    }
  });

  it("keeps wallet decline/failure recoverable and connection explicit", () => {
    assert.deepEqual(
      onboardingPresentation({
        network: "ready",
        wallet: { state: "disconnected" },
      }).wallet,
      {
        label: "Optional",
        detail: "Explore first, or connect an existing account.",
        tone: "neutral",
      },
    );
    assert.equal(
      onboardingPresentation({
        network: "ready",
        wallet: { state: "connecting" },
      }).wallet.label,
      "Waiting for Keplr",
    );
    assert.deepEqual(
      onboardingPresentation({
        network: "ready",
        wallet: { state: "error", message: "The request was declined in Keplr." },
      }).wallet,
      {
        label: "Connection not completed",
        detail: "The request was declined in Keplr.",
        tone: "error",
      },
    );
    assert.deepEqual(
      onboardingPresentation({
        network: "ready",
        wallet: {
          state: "connected",
          address: "zrn1abcdefghijklmnopqrstuv",
          balanceZrn: "12.5",
        },
      }).wallet,
      {
        label: "Wallet connected",
        detail: "zrn1abcdef…qrstuv · balance: 12.5 ZRN.",
        tone: "ready",
      },
    );
  });
});
