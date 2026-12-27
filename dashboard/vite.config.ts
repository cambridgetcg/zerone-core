import { defineConfig, type Plugin } from "vite";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { readFileSync } from "node:fs";
import { createHash } from "node:crypto";
import type { IncomingMessage, ServerResponse } from "node:http";
import { NETWORK_PROFILE } from "./network-profile";
import { observerPage } from "./observer-page";
import { loadNodeGuideProfile } from "./node-guide-build";
import { nodeGuidePage } from "./node-guide-page";
import { buildUnderstandGuide, understandPage } from "./understand-guide";
import { buildMineGuide, minePage } from "./mine-guide";
import { buildRecords, recordsPage } from "./zerone-records";
import { developmentPage } from "./development-page";
import { researchReviewPage } from "./research-review-page";
import { buildCompositions, compositionsPage } from "./compositions";
import { proxyRequest } from "./functions/api/_proxy";

const MAINNET_RPC = "http://169.155.55.44:26657";
const MAINNET_REST = "http://169.155.55.44:1317";
const DASHBOARD_ROOT = fileURLToPath(new URL(".", import.meta.url));
const legacy = NETWORK_PROFILE.mode === "legacy";

// Static documentation names its local and public networks explicitly. It
// neither selects a dashboard profile nor adds a gateway or wallet control.
function nodeGuidePlugin(): Plugin {
  let profile: ReturnType<typeof loadNodeGuideProfile> | undefined;
  const guide = () => profile ??= loadNodeGuideProfile(resolve(DASHBOARD_ROOT, ".."));
  const json = () => `${JSON.stringify(guide(), null, 2)}\n`;
  const understanding = () => buildUnderstandGuide(guide());
  const understandJson = () => `${JSON.stringify(understanding(), null, 2)}\n`;
  const mining = buildMineGuide();
  const miningJson = () => `${JSON.stringify(mining, null, 2)}\n`;
  const records = buildRecords();
  const recordsJson = () => `${JSON.stringify(records, null, 2)}\n`;
  const compositions = buildCompositions();
  const compositionsJson = () => `${JSON.stringify(compositions, null, 2)}\n`;
  return {
    name: "source-pinned-node-guide",
    transformIndexHtml: {
      order: "pre",
      handler: (html, context) => {
        if (context.filename === resolve(DASHBOARD_ROOT, "nodes/index.html")) return nodeGuidePage(guide());
        if (context.filename === resolve(DASHBOARD_ROOT, "understand/index.html")) return understandPage(understanding());
        if (context.filename === resolve(DASHBOARD_ROOT, "mine/index.html")) return minePage(mining);
        if (context.filename === resolve(DASHBOARD_ROOT, "records/index.html")) return recordsPage(records);
        if (context.filename === resolve(DASHBOARD_ROOT, "compositions/index.html")) return compositionsPage(compositions);
        if (context.filename === resolve(DASHBOARD_ROOT, "development/index.html")) return developmentPage(guide().development);
        if (context.filename === resolve(DASHBOARD_ROOT, "research/review/index.html")) {
          const development = guide().development;
          // guide() has checked this retained descriptor against HEAD, its
          // predecessor release and the applied upgrade's unchanged genesis.
          const predecessor = development.upgradeApplied ? createHash("sha256").update(readFileSync(resolve(DASHBOARD_ROOT, "../deploy/networks/zerone-dev-1/network-knowledge-10.json"))).digest("hex") : undefined;
          return researchReviewPage(html, development, predecessor);
        }
        return html;
      },
    },
    generateBundle() {
      this.emitFile({ type: "asset", fileName: "nodes/guide.json", source: json() });
      this.emitFile({ type: "asset", fileName: "understand/guide.json", source: understandJson() });
      this.emitFile({ type: "asset", fileName: "mine/guide.json", source: miningJson() });
      this.emitFile({ type: "asset", fileName: "records/records.json", source: recordsJson() });
      this.emitFile({ type: "asset", fileName: "compositions/works.json", source: compositionsJson() });
      this.emitFile({ type: "asset", fileName: "development/guide.json", source: `${JSON.stringify(guide().development, null, 2)}\n` });
    },
    configureServer(server) {
      server.middlewares.use((request, response, next) => {
        const path = request.url?.split("?")[0];
        if (path !== "/nodes/guide.json" && path !== "/understand/guide.json" && path !== "/mine/guide.json" && path !== "/records/records.json" && path !== "/development/guide.json" && path !== "/compositions/works.json") { next(); return; }
        if (request.method !== "GET" && request.method !== "HEAD") {
          response.writeHead(405, { Allow: "GET, HEAD" }); response.end(); return;
        }
        try {
          const body = path === "/compositions/works.json" ? compositionsJson() : path === "/mine/guide.json" ? miningJson() : path === "/records/records.json" ? recordsJson() : path === "/nodes/guide.json" ? json() : path === "/development/guide.json" ? `${JSON.stringify(guide().development, null, 2)}\n` : understandJson();
          response.writeHead(200, { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-cache" });
          response.end(request.method === "HEAD" ? undefined : body);
        } catch (error) {
          response.writeHead(503, { "Content-Type": "text/plain; charset=utf-8" });
          response.end(error instanceof Error ? error.message : "Node guide unavailable");
        }
      });
    },
  };
}

// Beta development and local build previews use the same read-only edge, not
// Vite's unrestricted legacy relay. No production server is started here.
function observerPlugin(): Plugin {
  const cache = new Map<string, { expires: number; response: Response }>();
  const middleware = async (request: IncomingMessage, response: ServerResponse, next: () => void): Promise<void> => {
    if (legacy || !request.url?.startsWith("/api/")) { next(); return; }
    try {
      const url = new URL(request.url, "http://localhost");
      const match = /^\/api\/(rpc|rest)(?:\/(.*))?$/.exec(url.pathname);
      const result = match ? await proxyRequest({
        request: new Request(url, { method: request.method }), params: { path: match[2] }, waitUntil: (promise) => { void promise; },
      }, match[1] as "rpc" | "rest", {
        fetch: globalThis.fetch.bind(globalThis), upstreams: { rpc: "", rest: "" }, profile: NETWORK_PROFILE,
        cache: {
          async match(key) { const hit = cache.get(key.url); return hit && hit.expires > Date.now() ? hit.response.clone() : undefined; },
          async put(key, value) {
            if (cache.size >= 32) cache.delete(cache.keys().next().value!);
            cache.set(key.url, { expires: Date.now() + 3000, response: value.clone() });
          },
        },
      }) : Response.json({ error: "Only observer query routes are enabled" }, { status: 403 });
      response.writeHead(result.status, Object.fromEntries(result.headers));
      response.end(Buffer.from(await result.arrayBuffer()));
    } catch { response.writeHead(502); response.end("Observer unavailable"); }
  };
  return {
    name: "release-bound-observer",
    transformIndexHtml: { order: "pre", handler: (html, context) => !legacy && (context.path === "/" || context.path === "/index.html" || context.filename === resolve(DASHBOARD_ROOT, "index.html")) ? observerPage(NETWORK_PROFILE) : html },
    configureServer(server) { server.middlewares.use((...args) => { void middleware(...args); }); },
    configurePreviewServer(server) { server.middlewares.use((...args) => { void middleware(...args); }); },
  };
}

// A stylesheet that several pages import becomes a CSS-only chunk, and Vite links it
// after the page's own CSS. On /research/ that would load research.css before
// styles.css and hand ties between their rules to the wrong one. Link the stylesheets
// shared by several pages first, the way each page imports them.
function sharedStylesFirstPlugin(): Plugin {
  const stylesheet = /<link rel="stylesheet"[^>]*?href="\/([^"]+\.css)"[^>]*>/gu;
  return {
    name: "shared-styles-first",
    transformIndexHtml: {
      order: "post",
      handler: (html, context) => {
        if (!context.bundle) return html;
        const pages = new Map<string, number>();
        for (const output of Object.values(context.bundle)) {
          if (output.type !== "chunk" || !output.isEntry) continue;
          for (const file of output.viteMetadata?.importedCss ?? []) pages.set(file, (pages.get(file) ?? 0) + 1);
        }
        const links = [...html.matchAll(stylesheet)];
        const shared = (link: RegExpExecArray) => (pages.get(link[1] ?? "") ?? 0) > 1;
        const ordered = [...links.filter(shared), ...links.filter((link) => !shared(link))];
        let index = 0;
        return html.replace(stylesheet, () => ordered[index++]?.[0] ?? "");
      },
    },
  };
}

export default defineConfig({
  appType: "mpa",
  plugins: [observerPlugin(), nodeGuidePlugin(), sharedStylesFirstPlugin()],
  resolve: { preserveSymlinks: true },
  server: {
    host: "127.0.0.1", port: 4173,
    proxy: legacy ? {
      "/api/rpc": { target: MAINNET_RPC, changeOrigin: true, rewrite: (path) => path.replace(/^\/api\/rpc/, "") || "/" },
      "/api/rest": { target: MAINNET_REST, changeOrigin: true, rewrite: (path) => path.replace(/^\/api\/rest/, "") || "/" },
    } : {},
  },
  build: {
    target: "es2022", sourcemap: false,
    rollupOptions: { input: legacy ? {
      dashboard: resolve(DASHBOARD_ROOT, "index.html"),
      nodes: resolve(DASHBOARD_ROOT, "nodes/index.html"),
      understand: resolve(DASHBOARD_ROOT, "understand/index.html"),
      join: resolve(DASHBOARD_ROOT, "join/index.html"), mine: resolve(DASHBOARD_ROOT, "mine/index.html"),
      records: resolve(DASHBOARD_ROOT, "records/index.html"),
      compositions: resolve(DASHBOARD_ROOT, "compositions/index.html"),
      research: resolve(DASHBOARD_ROOT, "research/index.html"),
      literature: resolve(DASHBOARD_ROOT, "research/adagrad/index.html"),
      review: resolve(DASHBOARD_ROOT, "research/review/index.html"),
      development: resolve(DASHBOARD_ROOT, "development/index.html"),
    } : { dashboard: resolve(DASHBOARD_ROOT, "index.html"), nodes: resolve(DASHBOARD_ROOT, "nodes/index.html"),
      understand: resolve(DASHBOARD_ROOT, "understand/index.html"),
      join: resolve(DASHBOARD_ROOT, "join/index.html"), mine: resolve(DASHBOARD_ROOT, "mine/index.html"),
      records: resolve(DASHBOARD_ROOT, "records/index.html"),
      compositions: resolve(DASHBOARD_ROOT, "compositions/index.html"),
      research: resolve(DASHBOARD_ROOT, "research/index.html"), literature: resolve(DASHBOARD_ROOT, "research/adagrad/index.html"), review: resolve(DASHBOARD_ROOT, "research/review/index.html"), development: resolve(DASHBOARD_ROOT, "development/index.html") } },
  },
});
