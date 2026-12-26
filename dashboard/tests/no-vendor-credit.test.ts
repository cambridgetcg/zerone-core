import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, it } from "node:test";

// Zerone speaks for itself: its pages say that an agent wrote something, never which company's
// product did. A dated fact about the world (what model a paper used) is not a credit and may stay.
const root = fileURLToPath(new URL("..", import.meta.url));
const vendor = "(?:claude|anthropic|openai|chatgpt|codex|gemini|copilot)";
const credit = new RegExp(
  `\\bagents? \\(${vendor}\\b|\\b(?:written|drafted|updated|tested|reviewed|built|generated) (?:by|with) ${vendor}\\b|co-authored-by|noreply@anthropic\\.com`,
  "iu",
);
// Everything a visitor can be served, plus the modules that build pages. The checkpoint packets
// are pinned byte for byte and keep what they said.
const files = execFileSync(
  "git",
  ["ls-files", "-z", "--", "*.html", "*.ts", "*.txt", "*.md", "*.json", "*.css", "*.svg", "*.webmanifest",
    ":!tests", ":!public/research/checkpoints", ":!package-lock.json"],
  { cwd: root, encoding: "utf8" },
).split("\0").filter(Boolean);

describe("no company's credit line", () => {
  it("is in any page, page builder or served text file", () => {
    assert.ok(files.includes("index.html") && files.includes("public/join/agents.md") && files.includes("mine-guide.ts"));
    const found = files.flatMap((file) => {
      const hit = credit.exec(readFileSync(`${root}/${file}`, "utf8"));
      return hit ? [`${file}: ${hit[0]}`] : [];
    });
    assert.deepEqual(found, []);
  });

  it("would catch the lines that were there before", () => {
    for (const line of [
      "First drafted by an agent (Claude Code) on 2026-10-28.",
      "Co-Authored-By: Someone <someone@example.com>",
      "Written with ChatGPT",
    ]) assert.match(line, credit);
    assert.doesNotMatch("An agent wrote this. The paper used Gemini Deep Think.", credit);
  });
});
