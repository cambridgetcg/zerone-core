import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";
import { researchDestination } from "../src/research-links";

const read = (path: string) => readFileSync(new URL(`../${path}`, import.meta.url), "utf8");
const home = read("index.html");
const library = read("research/index.html");
const main = read("src/main.ts");
const runtime = read("src/research.ts");
const oldLinks = [...home.matchAll(/<a\b[^>]*\bid="([^"]+)" data-research-destination href="([^"]+)"/gu)];

describe("optional research library", () => {
  it("keeps the library links that forward the old section fragments", () => {
    const ids = oldLinks.map((match) => match[1]!);
    // The named sections the homepage had before the library moved (2026-09-10): seven visible
    // library links, then four hidden ones for the sections that sat inside #skills. The other
    // hidden sub-section anchors were removed on 2026-12-26; those fragments now land on the homepage.
    assert.deepEqual(ids, ["reading-path", "relations", "correspondence", "explicit-invariants", "skills", "life", "frontier-commons",
      "branch-flow", "research-commons", "math-frontier", "fold-to-fire"]);
    const hidden = [...home.matchAll(/<a class="research-legacy-target" id="([^"]+)"/gu)].map((match) => match[1]!);
    assert.deepEqual(hidden, ids.slice(7));
    assert.doesNotMatch(home, /legacy-addresses/u);
    // Hidden until targeted, so without JavaScript the link shows itself.
    const styles = read("src/styles.css");
    assert.match(styles, /\.research-index \.research-legacy-target \{ display: none; \}/u);
    assert.match(styles, /\.research-index \.research-legacy-target:target \{[^}]*display: inline-flex/u);
    // A real id attribute, not data-mode-id and the like, and not one that only exists without JavaScript.
    const realIds = (html: string) => [...html.replace(/<noscript\b[\s\S]*?<\/noscript>/gu, "")
      .matchAll(/(?:^|\s)id="([^"]+)"/gu)].map((match) => match[1]!);
    const homeIds = realIds(home);
    const libraryIds = realIds(library);
    for (const [, id = "", href = ""] of oldLinks) {
      assert.equal(homeIds.filter((candidate) => candidate === id).length, 1);
      const fragment = href.match(/^\/research\/#([A-Za-z][A-Za-z0-9-]*)$/u)?.[1];
      assert.ok(fragment, href);
      assert.equal(libraryIds.filter((candidate) => candidate === fragment).length, 1, `${id} → ${href}`);
      // A link leaves its own fragment only when the library no longer holds that id.
      if (fragment !== id) assert.ok(!libraryIds.includes(id), id);
    }
  });

  it("routes only explicitly retained same-fragment research links", () => {
    const root = (id: string, href: string, retained = true) => ({
      getElementById: (query: string) => query !== id ? null : {
        hasAttribute: (name: string) => retained && name === "data-research-destination",
        getAttribute: (name: string) => name === "href" ? href : null,
      } as unknown as HTMLElement,
    });
    for (const [, id, href] of oldLinks) assert.equal(researchDestination(`#${id}`, root(id!, href!)), href);
    for (const destination of ["https://attacker.example/", "//attacker.example/#skills", "/research/?account=secret#skills", "/research/#skills?x", "/research/#", "/elsewhere/#skills", "javascript:alert(1)"]) {
      assert.equal(researchDestination("#skills", root("skills", destination)), null);
    }
    assert.equal(researchDestination("#skills", root("skills", "/research/#skills", false)), null);
    for (const hash of ["", "skills", "#unknown", "#wallet", "#understanding", "#" + "a".repeat(201)]) {
      assert.equal(researchDestination(hash, root("skills", "/research/#skills")), null);
    }
  });

  it("keeps specialist startup outside the core entrypoint and keeps core controls at home", () => {
    const specialists = ["branch-flow", "constructive-tree", "research-commons", "life-sciences-tree", "quantum-season", "math-frontier", "fold-to-fire", "life-garden", "relational-topology", "correspondence-geometry", "explicit-invariant-discipline"];
    for (const module of specialists) {
      assert.ok(runtime.includes(`from "./${module}"`), module);
      assert.ok(!main.includes(`from "./${module}"`), module);
    }
    for (const id of ["onboarding", "wallet", "activity", "network", "authority-geometry-root", "knowledge-geometry-root", "frontier-participation-root"]) {
      assert.ok(home.includes(`id="${id}"`), id);
      assert.ok(!library.includes(`id="${id}"`), id);
    }
    assert.doesNotMatch(runtime, /from "\.\/(?:api|wallet|pi-ui|onboarding|config)"|fetch\(|setInterval\(/u);
    assert.doesNotMatch(library, /wallet-connect|id="(?:send-form|feegrant-form|contribute|pi-constructive-compass)"|\/src\/main\.ts/u);
    assert.match(library, /href="https:\/\/zerone\.ai\/#understanding"/u);
  });

  it("loads the optional Pi tree only behind both existing flags and keeps selection in the page", () => {
    const initializer = main.slice(main.indexOf("async function initialisePiPilotIfEnabled"), main.indexOf('\ndocument.querySelectorAll<HTMLButtonElement>(".wallet-connect")'));
    assert.ok(initializer.indexOf("if (!PI_PILOT_ENABLED) return;") < initializer.indexOf('import("./constructive-tree")'));
    assert.match(initializer, /const constructiveTreeReady = PI_CONSTRUCTIVE_COMPASS_ENABLED\s*\? import\("\.\/constructive-tree"\)/u);
    assert.match(initializer, /constructiveTree\.resolveCapability\(id\)/u);
    assert.match(initializer, /constructiveTree\.openCapability\(id\)/u);
    assert.doesNotMatch(initializer, /location\.|history\.|Storage|\/research\//u);
    assert.doesNotMatch(home, /<div[^>]*id="(?:constructive-tree-root|pi-constructive-tree-root)"/u);
  });
});
