import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";

import {
  LifeGardenDataError,
  parseKarmaFoundation,
  parseKarmaFoundationJson,
} from "../src/life-garden";
import {
  RelationalTopologyDataError,
  parseRelationalTopologyJson,
} from "../src/relational-topology";

const KARMA_JSON_RAW = readFileSync(
  join(import.meta.dirname, "../public/standards/karma-foundation.v1.json"),
  "utf8",
);

test("parseKarmaFoundation rejects sparse arrays in states and futureGovernanceGates", () => {
  const doc = JSON.parse(KARMA_JSON_RAW) as Record<string, unknown>;
  doc.states = new Array(2);
  doc.futureGovernanceGates = new Array(8);
  assert.throws(() => parseKarmaFoundation(doc), LifeGardenDataError);
});

test("parseKarmaFoundationJson rejects duplicate JSON keys and excessive nesting before JSON.parse", () => {
  const dupRaw = KARMA_JSON_RAW.replace(
    '"authoritative": false,',
    '"authoritative": true,\n  "authoritative": false,',
  );
  assert.throws(
    () => parseKarmaFoundationJson(dupRaw),
    (err: unknown) =>
      err instanceof LifeGardenDataError && err.message.includes("duplicate JSON object key"),
  );

  const deepRaw = "[".repeat(65_000) + "]".repeat(65_000);
  assert.throws(
    () => parseKarmaFoundationJson(deepRaw),
    (err: unknown) =>
      err instanceof LifeGardenDataError && err.message.includes("nesting exceeds"),
  );
});

test("parseKarmaFoundation rejects whitespace-only and BiDi override strings", () => {
  const doc = JSON.parse(KARMA_JSON_RAW) as Record<string, unknown>;
  doc.purpose = "   \u202e   ";
  assert.throws(() => parseKarmaFoundation(doc), LifeGardenDataError);
});

test("parseRelationalTopologyJson rejects excessive nesting before JSON.parse and wraps malformed escapes", () => {
  const deepRaw = "[".repeat(65_000) + "]".repeat(65_000);
  assert.throws(
    () => parseRelationalTopologyJson(deepRaw),
    (err: unknown) =>
      err instanceof RelationalTopologyDataError && err.message.includes("nesting exceeds"),
  );

  assert.throws(
    () => parseRelationalTopologyJson('{"a":"\\x"}'),
    (err: unknown) =>
      err instanceof RelationalTopologyDataError && err.message.includes("is invalid JSON"),
  );
});
