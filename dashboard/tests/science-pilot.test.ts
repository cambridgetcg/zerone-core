import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { buildMineGuide, minePage } from "../mine-guide";
import { FINISHED, LIMITS, PILOT, PROOF_STEPS, RULES, SLOTS } from "../science-pilot";

const read = (path: string) => readFileSync(new URL(`../${path}`, import.meta.url), "utf8");
const page = minePage(buildMineGuide());
const visible = page.replace(/<[^>]+>/gu, " ").replace(/\s+/gu, " ");

describe("the science pilot", () => {
  it("cannot promise more than its budget", () => {
    const promised = SLOTS.reduce((sum, { zrn }) => sum + zrn, 0);
    assert.equal(promised + PILOT.keptBackZrn, PILOT.budgetZrn);
    assert.ok(visible.includes(`At most ${promised} ZRN in payouts.`));
    assert.ok(SLOTS.every(({ zrn }) => Number.isInteger(zrn) && zrn > 0));
  });

  it("offers the register's five unsettled entries and one proof", () => {
    const register = JSON.parse(read("../docs/research/math-breakthroughs-2026-08.v0.json")) as { entries: { id: string }[]; statusLadder: string[] };
    const sources = SLOTS.filter(({ task }) => task === "source").map(({ id }) => id);
    assert.deepEqual([...sources].sort(), [...buildMineGuide().tasks[2].entries].sort());
    for (const id of sources) assert.ok(register.entries.some((entry) => entry.id === id), id);
    // "Finished" asks for a status in the register's own words, so it lists them all.
    for (const status of register.statusLadder) assert.ok(FINISHED.source[1].includes(status), status);
    assert.equal(PROOF_STEPS.length, 14);
    assert.ok(FINISHED.proof[0].includes("all 14 steps"));
  });

  it("shows every slot's state, and says why a waiting one is not open", () => {
    assert.equal(new Set(SLOTS.map(({ id }) => id)).size, SLOTS.length);
    for (const slot of SLOTS) {
      assert.ok(page.includes(`<code class="slot-id">${slot.id}</code>`), slot.id);
      assert.equal(slot.status === "waiting", Boolean(slot.waitingFor), slot.id);
      // A result in its seven days names its public issue; a paid one names the transaction too.
      if (slot.status === "in-review" || slot.status === "paid") assert.match(slot.result ?? "", /^https:\/\/github\.com\/cambridgetcg\/zerone-core\/issues\/\d+$/u, slot.id);
      assert.equal(slot.status === "paid", /^[A-F0-9]{64}$/u.test(slot.payment ?? ""), slot.id);
    }
  });

  it("pays any honest answer alike, in public, and promises nothing past its slots", () => {
    const rules = RULES.map(({ title, text }) => `${title} ${text}`).join(" ");
    assert.match(rules, /Yes, no, “no change” and “cannot tell” all count, if the work is finished\./u);
    assert.match(rules, /The household and its own agents are not paid\./u);
    assert.match(rules, /A payout decides nothing about what zerone-1 accepts\./u);
    assert.match(rules, /Nothing is promised beyond these slots\./u);
    assert.match(LIMITS, /this is a small grant, not mining\. ZRN has no market here and no promised price\./u);
    for (const { title, text } of RULES) assert.ok(visible.includes(title) && visible.includes(text), title);
    assert.ok(visible.includes(LIMITS));
    assert.ok(read("public/llms.txt").includes(`until ${PILOT.lastHandIn}`));
  });

  it("is paid from an account the homepage already names, and never asks for a key", () => {
    assert.ok(read("index.html").includes(PILOT.payer));
    assert.match(read("../.github/ISSUE_TEMPLATE/science-result.md"), /Never post the key or recovery phrase behind it\./u);
  });
});
