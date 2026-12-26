import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, it } from "node:test";

// The site keeps nothing about visitors: no database, session, cookie or
// secret. Adding one is a decision to make on purpose, with a privacy review,
// so this fails first. See "What this site stores" in README.md.
const ROOT = join(import.meta.dirname, "..");
const read = (file: string): string => readFileSync(join(ROOT, file), "utf8");

function sources(directory: string): string[] {
  return readdirSync(join(ROOT, directory), { recursive: true, encoding: "utf8" })
    .filter((name) => /\.[cm]?[jt]sx?$/u.test(name))
    .map((name) => join(directory, name));
}

describe("what the site stores", () => {
  it("gives the edge no database, secret or cookie", () => {
    const files = [...sources("functions"), "network-profile.ts"];
    assert.ok(files.length > 1);
    for (const file of files) {
      const source = read(file);
      assert.doesNotMatch(source, /\benv\b|D1Database|KVNamespace|R2Bucket|DurableObject|set-cookie/iu, file);
      // Edge code may reach outside functions/ only for the profile checked above.
      for (const [, target = ""] of source.matchAll(/(?:from|import)\s*\(?\s*["']((?:\.\.\/)+[^"']+)["']/gu)) {
        const resolved = join(file, "..", target);
        assert.ok(resolved.startsWith("functions/") || resolved === "network-profile", `${file} imports ${target}`);
      }
    }
    assert.doesNotMatch(read("public/_headers"), /set-cookie/iu);
    for (const file of ["migrations", "public/_worker.js", "wrangler.toml", "wrangler.json", "wrangler.jsonc"]) {
      assert.equal(existsSync(join(ROOT, file)), false, file);
    }
  });

  it("writes only the visitor's own block checkpoint in the browser", () => {
    const storage = /localStorage|sessionStorage|indexedDB|document\.cookie|cookieStore|\bcaches\b|serviceWorker/u;
    assert.deepEqual(sources("src").filter((file) => storage.test(read(file))), [join("src", "block-checkpoint.ts")]);
  });
});
