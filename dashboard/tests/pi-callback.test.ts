import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { describe, it } from "node:test";
import { fileURLToPath } from "node:url";

import {
  PiFragmentError,
  parsePiCallbackFragment,
} from "../src/pi-fragment";

const TEST_DIRECTORY = dirname(fileURLToPath(import.meta.url));
const DASHBOARD_ROOT = resolve(TEST_DIRECTORY, "..");
const CALLBACK_HTML_PATH = resolve(
  DASHBOARD_ROOT,
  "pi/callback/index.html",
);
const CALLBACK_SOURCE_PATH = resolve(
  DASHBOARD_ROOT,
  "src/pi-callback.ts",
);
const CALLBACK_STYLES_PATH = resolve(
  DASHBOARD_ROOT,
  "pi/callback/callback.css",
);
const PI_TRANSPORT_PATH = resolve(DASHBOARD_ROOT, "src/pi.ts");
const MAIN_SOURCE_PATH = resolve(DASHBOARD_ROOT, "src/main.ts");
const MAIN_HTML_PATH = resolve(DASHBOARD_ROOT, "index.html");
const HEADERS_PATH = resolve(DASHBOARD_ROOT, "public/_headers");
const STATE = "s".repeat(43);
const ACCESS_TOKEN = "pi-token.with_safe-characters_1234567890";
describe("Pi callback fragment parsing", () => {
  it("accepts one bounded bearer response and returns only the required fields", () => {
    assert.deepEqual(
      parsePiCallbackFragment(
        `#access_token=${ACCESS_TOKEN}&token_type=Bearer&expires_in=3600&state=${STATE}`,
      ),
      {
        kind: "success",
        accessToken: ACCESS_TOKEN,
        state: STATE,
      },
    );
  });

  it("reduces an OAuth denial to a non-sensitive error code", () => {
    assert.deepEqual(
      parsePiCallbackFragment(
        `#error=access_denied&error_description=User%20declined&state=${STATE}`,
      ),
      { kind: "error", errorCode: "access_denied" },
    );
  });

  it("rejects duplicate, mixed, unknown, malformed, and incomplete fields", () => {
    const invalid = [
      `#access_token=${ACCESS_TOKEN}&access_token=second&state=${STATE}`,
      `#access_token=${ACCESS_TOKEN}&state=${STATE}&state=second`,
      `#access_token=${ACCESS_TOKEN}&state=${STATE}&scope=username`,
      `#access_token=${ACCESS_TOKEN}&error=denied&state=${STATE}`,
      `#access_token=${ACCESS_TOKEN}&token_type=bearer&state=${STATE}`,
      `#access_token=bad%ZZtoken&state=${STATE}`,
      `#access_token=${ACCESS_TOKEN}`,
      `#state=${STATE}`,
      "",
    ];
    invalid.forEach((fragment) => {
      assert.throws(
        () => parsePiCallbackFragment(fragment),
        PiFragmentError,
      );
    });
  });

  it("never includes a rejected bearer value in parser errors", () => {
    const bearer = "private-token-that-must-not-appear";
    try {
      parsePiCallbackFragment(
        `#access_token=${bearer}&access_token=duplicate&state=${STATE}`,
      );
      assert.fail("expected duplicate bearer rejection");
    } catch (error) {
      assert.ok(error instanceof PiFragmentError);
      assert.doesNotMatch(error.message, new RegExp(bearer));
    }
  });
});

describe("Pi callback page hardening", () => {
  it("erases the fragment in the first executable head action", () => {
    const html = readFileSync(CALLBACK_HTML_PATH, "utf8");
    const scriptMatch = html.match(/<script>([^<]+)<\/script>/);
    assert.ok(scriptMatch);
    const bootstrap = scriptMatch[1];
    assert.ok(bootstrap);

    const bootstrapIndex = html.indexOf(`<script>${bootstrap}</script>`);
    assert.equal(bootstrapIndex, html.indexOf("<script>"));
    assert.ok(bootstrapIndex < html.indexOf("<link rel=\"stylesheet\""));
    assert.ok(bootstrapIndex < html.indexOf("<body>"));
    assert.ok(
      bootstrap.indexOf("location.hash") <
        bootstrap.indexOf("history.replaceState"),
    );
    assert.ok(
      bootstrap.indexOf("history.replaceState") <
        bootstrap.indexOf("Object.defineProperty"),
    );
    assert.match(bootstrap, /__takeZeronePiCallbackFragment/);
    assert.doesNotMatch(
      bootstrap,
      /console|localStorage|sessionStorage|document\.|innerHTML/,
    );
  });

  it("pins the exact bootstrap hash in both enforced CSP policies", () => {
    const html = readFileSync(CALLBACK_HTML_PATH, "utf8");
    const headers = readFileSync(HEADERS_PATH, "utf8");
    const scriptMatch = html.match(/<script>([^<]+)<\/script>/);
    assert.ok(scriptMatch?.[1]);
    const hash = createHash("sha256")
      .update(scriptMatch[1])
      .digest("base64");
    const directive = `'sha256-${hash}'`;

    assert.equal(headers.split(directive).length - 1, 2);
    const callbackStart = headers.indexOf("/pi/callback/*");
    const callbackEnd = headers.indexOf("\n/assets/*", callbackStart);
    const callbackHeaders = headers.slice(callbackStart, callbackEnd);
    assert.match(callbackHeaders, /Cache-Control: no-store, max-age=0, no-transform/);
    assert.match(callbackHeaders, /Referrer-Policy: no-referrer/);
    assert.match(
      callbackHeaders,
      /default-src 'none'; script-src 'self' 'sha256-/,
    );
    assert.match(callbackHeaders, /connect-src 'self'/);
    assert.doesNotMatch(callbackHeaders, /cloudflare|unsafe-inline/);
  });

  it("refuses automatic HTML transformations without weakening cache policy", () => {
    const headers = readFileSync(HEADERS_PATH, "utf8");
    const rootStart = headers.indexOf("\n/\n");
    const rootEnd = headers.indexOf("\n/index.html", rootStart);
    const rootHeaders = headers.slice(rootStart, rootEnd);
    const indexStart = rootEnd;
    const indexEnd = headers.indexOf("\n/pi/callback/*", indexStart);
    const indexHeaders = headers.slice(indexStart, indexEnd);
    const assetsStart = headers.indexOf("/assets/*");
    const assetHeaders = headers.slice(assetsStart);

    assert.match(
      rootHeaders,
      /Cache-Control: public, max-age=0, must-revalidate, no-transform/,
    );
    assert.match(
      indexHeaders,
      /Cache-Control: public, max-age=0, must-revalidate, no-transform/,
    );
    assert.match(
      assetHeaders,
      /Cache-Control: public, max-age=31536000, immutable/,
    );
    assert.doesNotMatch(assetHeaders, /no-transform/);
  });

  it("keeps bearer material out of storage, logging, and rendered copy", () => {
    const html = readFileSync(CALLBACK_HTML_PATH, "utf8");
    const source = readFileSync(CALLBACK_SOURCE_PATH, "utf8");
    const transport = readFileSync(PI_TRANSPORT_PATH, "utf8");
    assert.doesNotMatch(html, /https?:\/\//);
    assert.doesNotMatch(
      `${source}\n${transport}`,
      /console\.|localStorage|sessionStorage|innerHTML/,
    );
    assert.match(source, /delete window\.__takeZeronePiCallbackFragment/);
    assert.doesNotMatch(source, /:\s*window\.location\.hash/);
    assert.doesNotMatch(source, /^\s*import\s/m);
    assert.match(transport, /url\.origin !== window\.location\.origin/);
    assert.match(transport, /credentials: "same-origin"/);
    assert.match(transport, /redirect: "error"/);
    assert.match(transport, /piRequest\("\/api\/pi\/session"/);
    assert.doesNotMatch(transport, /accessToken.*(?:searchParams|localStorage)/);
  });

  it("keeps a visible safe return when callback JavaScript is absent", () => {
    const html = readFileSync(CALLBACK_HTML_PATH, "utf8");
    const source = readFileSync(CALLBACK_SOURCE_PATH, "utf8");
    const styles = readFileSync(CALLBACK_STYLES_PATH, "utf8");
    const returnTag = html.match(/<a\s+id="callback-return"[^>]*>/u)?.[0];

    assert.ok(returnTag);
    assert.doesNotMatch(returnTag, /\bhidden\b/u);
    assert.match(returnTag, /href="\/#contribute"/u);
    assert.match(
      html,
      /<h1 id="callback-title">Sign-in could not be completed\.<\/h1>/u,
    );
    assert.match(
      html,
      /<noscript>[\s\S]*JavaScript is disabled[\s\S]*private URL[\s\S]*fragment[\s\S]*<\/noscript>/u,
    );
    assert.match(styles, /\.callback-fallback\s*\{[^}]*color:\s*#ffc56f/su);
    assert.match(
      source,
      /setCallbackCopy\(\s*"Finishing sign-in…",[\s\S]*?true,\s*\);/u,
    );
  });

  it("keeps the homepage free of the pilot's front end", () => {
    const source = readFileSync(MAIN_SOURCE_PATH, "utf8");
    const html = readFileSync(MAIN_HTML_PATH, "utf8");
    assert.doesNotMatch(source, /VITE_PI_|pi-ui|initialisePiPilot|#contribute/u);
    assert.doesNotMatch(html, /id="(?:contribute|pi-nav|pi-consent-dialog|pi-proof-dialog|pi-data-dialog)"/u);
    assert.doesNotMatch(html, /Pi Sign-in|Pi account/u);
    for (const removed of ["src/pi-ui.ts", "src/pi-constructive-compass.ts"]) {
      assert.throws(() => readFileSync(resolve(DASHBOARD_ROOT, removed)), /ENOENT/u);
    }
    assert.match(source, /initialNetworkReady = refreshNetwork\(false\)/);
    const research = readFileSync(resolve(DASHBOARD_ROOT, "src/research.ts"), "utf8");
    assert.match(research, /initialiseQuantumSeason\(quantumSeasonRoot\)/);
    assert.match(research, /initialiseMathFrontier\(mathFrontierRoot\)/);
    assert.match(research, /initialiseLifeGarden\(lifeGardenRoot\)/);
    assert.ok(html.indexOf('id="skills"') < html.indexOf('id="life"'));
    assert.ok(html.indexOf('id="life"') < html.indexOf('id="frontier-commons"'));
    assert.ok(html.indexOf('id="frontier-commons"') < html.indexOf('id="participate"'));
  });

  it("sends subject-linked pilot deletion only with its explicit confirmation", () => {
    const source = readFileSync(PI_TRANSPORT_PATH, "utf8");
    assert.match(source, /piRequest\("\/api\/pi\/data"/u);
    assert.match(source, /confirmation: "delete-pi-pilot-data-v1"/u);
  });
});
