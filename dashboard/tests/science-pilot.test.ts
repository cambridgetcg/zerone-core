import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { buildMineGuide, minePage } from "../mine-guide";
import { FINISHED, LIMITS, MATERIAL, NOTE_SHA256, PILOT, PROOF_STEPS, RULES, SLOTS, STATEMENT_SHA256 } from "../science-pilot";

const read = (path: string) => readFileSync(new URL(`../${path}`, import.meta.url), "utf8");
const page = minePage(buildMineGuide());
const visible = page.replace(/<[^>]+>/gu, " ").replace(/\s+/gu, " ");

describe("the science pilot", () => {
  it("cannot promise more than its budget", () => {
    const promised = SLOTS.reduce((sum, { zrn }) => sum + zrn, 0);
    assert.equal(promised + PILOT.keptBackZrn, PILOT.budgetZrn);
    assert.ok(visible.includes(`${promised} ZRN is set aside for them.`));
    // llms.txt advertises only what is open.
    const open = SLOTS.filter(({ status }) => status === "open");
    assert.equal(open.length, 7);
    assert.ok(read("public/llms.txt").includes(`pays ${Math.min(...open.map(({ zrn }) => zrn))} to ${Math.max(...open.map(({ zrn }) => zrn))} ZRN for each of seven finished checks`));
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
    const packet = "public/research/checkpoints/2026-09-14-demimetric-v1/packets/followups/restricted-repair-v0.1";
    assert.equal(createHash("sha256").update(readFileSync(new URL(`../${packet}/NOTE.md`, import.meta.url))).digest("hex"), NOTE_SHA256);
    assert.ok(read(`${packet}/MANIFEST.json`).includes(NOTE_SHA256));
    assert.ok(FINISHED.proof[0].includes("all 14 steps"));
  });

  it("publishes the exact Lean statement, how to hand in a proof, and the checker", () => {
    const folder = "public/mine/restricted-repair";
    const statement = read(`${folder}/RestrictedRepair.lean`);
    assert.equal(createHash("sha256").update(statement).digest("hex"), STATEMENT_SHA256);
    assert.ok(statement.includes(NOTE_SHA256));
    assert.match(statement, /theorem restricted_repair[\s\S]*:= by\n  sorry\n\nend RestrictedRepair\n$/u);
    assert.equal(MATERIAL.formal, "https://zerone.ai/mine/restricted-repair/README.md");
    const readme = read(`${folder}/README.md`);
    for (const line of [
      STATEMENT_SHA256,
      "theorem Submission.restricted_repair : type_of% @RestrictedRepair.restricted_repair := by",
      "theorem Submission.refutation : ¬ type_of% @RestrictedRepair.restricted_repair.{0} := by",
      "RestrictedRepair RestrictedRepair.restricted_repair Solution Submission.restricted_repair",
      "lake env leanchecker Solution",
    ]) assert.ok(readme.includes(line), line);
    assert.equal(read(`${folder}/lean-toolchain`).trim(), "leanprover/lean4:v4.37.1");
    assert.match(read(`${folder}/lakefile.toml`), /rev = "v4\.37\.1"[\s\S]*name = "RestrictedRepair"[\s\S]*name = "Solution"/u);
    assert.match(read(`${folder}/CheckSubmission.lean`), /\[``propext, ``Classical\.choice, ``Quot\.sound\]/u);
    assert.ok(FINISHED.formal[0].includes(STATEMENT_SHA256.slice(0, 12)));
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
    assert.match(rules, /Yes, no, “no change” and “cannot tell” all count, within what “finished” allows above\./u);
    assert.match(rules, /first result that was finished when posted\. An edit counts as posting again\./u);
    assert.match(rules, /A correction then waits its own seven days/u);
    assert.match(rules, /Two must agree it is finished\. The household’s owner, and an AI agent that did not do the work\./u);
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
