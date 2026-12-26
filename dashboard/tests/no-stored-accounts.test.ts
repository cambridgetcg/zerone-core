import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, it } from "node:test";

// The site keeps no accounts: no database, session, cookie or secret. Adding
// one is a decision to make on purpose, with a privacy review, so this fails
// first. See "What this site stores" in README.md.
const ROOT = join(import.meta.dirname, "..");

function sources(directory: string): string[] {
  return readdirSync(join(ROOT, directory), { recursive: true, encoding: "utf8" })
    .filter((name) => /\.(?:ts|mjs|js)$/u.test(name))
    .map((name) => join(directory, name));
}

describe("what the site stores", () => {
  it("keeps nothing at the edge", () => {
    const files = sources("functions");
    assert.ok(files.length > 0);
    for (const file of files) {
      const source = readFileSync(join(ROOT, file), "utf8");
      assert.doesNotMatch(source, /\benv\b|D1Database|KVNamespace|R2Bucket|DurableObject|set-cookie/iu, file);
    }
    assert.equal(existsSync(join(ROOT, "migrations")), false);
  });

  it("writes only the visitor's own block checkpoint in the browser", () => {
    const writers = sources("src").filter((file) =>
      /localStorage|sessionStorage|indexedDB|document\.cookie/u.test(readFileSync(join(ROOT, file), "utf8")));
    assert.deepEqual(writers, [join("src", "block-checkpoint.ts")]);
  });
});
