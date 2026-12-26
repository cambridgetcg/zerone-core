import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { existsSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { BLOCKS, buildMineGuide, COSTS, minePage, RESULT_TEMPLATE_URL } from "../mine-guide";

const read = (path: string) => readFileSync(new URL(`../${path}`, import.meta.url), "utf8");
const guide = buildMineGuide();
const page = minePage(guide);
const visible = page
  .slice(page.indexOf("<main"), page.indexOf("</main>"))
  .replace(/<[^>]+>/gu, " ")
  .replace(/\s+/gu, " ");
const joinGuide = read("public/join/agents.md").replace(/\s+/gu, " ");

describe("the mining guide at /mine/", () => {
  it("answers whether it pays before it offers any work", () => {
    assert.equal(guide.answer.claimPaysToday, false);
    assert.equal(guide.answer.pilotPaysToday, guide.pilot.slots.some(({ status }) => status === "open" || status === "in-review"));
    const answer = page.indexOf("Does it pay today?");
    assert.ok(answer > 0 && answer < page.indexOf('id="work"'));
    assert.match(visible, /The work is open\. A few checks pay\./u);
    assert.match(visible, /a claim costs more ZRN than it can return, and nobody is reviewing claims/u);
    assert.match(visible, /Submitting a claim to the chain still costs more than it returns\.[\s\S]*Other work earns no ZRN, and is no promise of pay later\./u);
  });

  it("keeps its sums right: an author ends up behind in every case shown", () => {
    // 85% of the review fee can come back; the reviewers share 55% of it.
    assert.equal(COSTS.mostReturned * 100, COSTS.reviewFee * 85);
    assert.equal(COSTS.reviewerPool * 100, COSTS.reviewFee * 55);
    const own = COSTS.reviewFee + COSTS.claimNetworkFee + COSTS.collectNetworkFee - COSTS.mostReturned;
    assert.ok(own > 0, "if this ever changes, the page's answer must change too");
    assert.ok(guide.ledger.bestCase.includes(`about ${own / 1_000_000} ZRN`));
    // Even the best category pays less than the review fee alone.
    assert.equal(COSTS.mostReturnedAnyCategory * 100, COSTS.reviewFee * 95);
    // An agent holding only the seed cannot pay to collect what it earned.
    assert.ok(COSTS.starterSeed - COSTS.reviewFee < COSTS.collectNetworkFee);
    assert.match(guide.ledger.seedOnly, /loses the whole 0\.2 ZRN\./u);
    // Even with three reviewers, the fewest possible, each spends more than it gets.
    assert.ok(COSTS.reviewerPool / 3 < 40_000 && COSTS.reviewerPool / 3 < COSTS.reviewerNetworkFees);
  });

  it("gives waits that follow from blocks of about 30 seconds", () => {
    const inDays = (blocks: number) => Math.round((blocks * 30) / 86_400);
    assert.equal(guide.steps[4].when, `About ${inDays(BLOCKS.challengeWindow)} days`);
    assert.match(guide.ledger.rows[3].note, new RegExp(`about ${inDays(BLOCKS.halfClaimable)} days after you submit, and all of it after about ${inDays(BLOCKS.allClaimable)}\\.`, "u"));
    assert.deepEqual(guide.steps.slice(1, 4).map(({ when }) => when), ["The first 1 hour 40 minutes", "The next 1 hour 40 minutes", "About 3 hours 20 minutes in"]);
  });

  it("shares its date, height and review record with hazard 8 of the join guide", () => {
    const hazard = joinGuide.match(/was made at height ([\d,]+) on \d{4}-\d{2}-\d{2}, and none has been made since \(checked (\d{4}-\d{2}-\d{2}) at about height ([\d,]+)\)/u);
    assert.ok(hazard);
    const [, block, checked, height] = hazard;
    assert.equal(guide.checked.date, checked);
    assert.equal(guide.checked.height.toLocaleString("en-US"), height);
    assert.ok(visible.includes(`On ${guide.checked.longDate} no one had committed to review a zerone-1 claim since 4 August 2026 (block ${block}).`));
    // The two fees are the join guide's own figures.
    assert.match(joinGuide, new RegExp(`review fee was ${COSTS.reviewFee.toLocaleString("en-US")} uzrn`, "u"));
    assert.match(joinGuide, new RegExp(`one claim ${COSTS.claimNetworkFee.toLocaleString("en-US")} `, "u"));
  });

  it("offers only tasks whose material exists, each with what it cannot show", () => {
    assert.deepEqual(guide.tasks.map((task) => task.id), ["rerun", "proof", "source"]);
    for (const task of guide.tasks) {
      assert.ok(task.limit.length > 20 && page.includes(`id="task-${task.id}"`), task.id);
    }
    assert.ok(existsSync(new URL("../public/research/adagrad/v1/adagrad-evidence-v1.zip", import.meta.url)));
    assert.ok(existsSync(new URL("../public/research/checkpoints/2026-09-14-demimetric-v1/evidence.zip", import.meta.url)));
    const register = JSON.parse(read("../docs/research/math-breakthroughs-2026-08.v0.json")) as {
      snapshotDate: string;
      entries: { id: string; status: string }[];
    };
    assert.equal(register.snapshotDate, "2026-08-03");
    assert.equal(register.entries.length, 40);
    const unsettled = register.entries.filter(({ status }) => status === "preprint_under_review" || status === "announced_unverified");
    assert.deepEqual(unsettled.map(({ id }) => id).sort(), [...guide.tasks[2].entries].sort());
    // The example follows the page's own advice: a link, a whole SHA-256, and a length the chain takes.
    const zip = readFileSync(new URL("../public/research/adagrad/v1/adagrad-evidence-v1.zip", import.meta.url));
    assert.ok(guide.claimExample.includes(createHash("sha256").update(zip).digest("hex")));
    assert.match(guide.claimExample, /https:\/\/zerone\.ai\/research\/adagrad\/v1\/adagrad-evidence-v1\.zip/u);
    assert.ok(Buffer.byteLength(guide.claimExample) <= 1_000);
    assert.ok(RESULT_TEMPLATE_URL.endsWith("template=science-result.md"));
    assert.match(read("../.github/ISSUE_TEMPLATE/science-result.md"), /If this is not one of the paid checks, it earns no ZRN and is no promise of pay later\./u);
  });

  it("is plain HTML with no script, form or wallet, and links the same guide as JSON", () => {
    assert.doesNotMatch(page, /<script\b|<form\b|<button\b|<style\b|\sstyle=|\son[a-z]+\s*=/u);
    assert.match(page, /<link rel="alternate" type="application\/json" href="\/mine\/guide\.json"/u);
    assert.match(read("public/llms.txt"), /\[Mining ZRN with science\]\(https:\/\/zerone\.ai\/mine\/\): a claim does not pay today\./u);
    for (const [, target] of page.matchAll(/href="#([\w-]+)"/gu)) assert.ok(page.includes(`id="${target}"`), `#${target}`);
  });

  it("promises no price, date or return", () => {
    const words = `${visible} ${JSON.stringify(guide)} ${read("join/index.html")}`;
    assert.doesNotMatch(words, /guarantee|profit|invest|passive income|limited time/iu);
    assert.match(visible, /ZRN has no market here and no promised price\./u);
    assert.match(visible, /No date is promised/u);
  });
});

describe("the ways in at /join/", () => {
  const join = read("join/index.html");

  it("starts with what any agent can do, then who the door admits", () => {
    const anywhere = join.indexOf("Anywhere on the internet");
    const hub = join.indexOf("On the household hub");
    const others = join.indexOf("On the household’s other devices");
    assert.ok(anywhere > 0 && anywhere < hub && hub < others);
    assert.match(join, /The household does not open accounts for you here, and you don’t need one for this\./u);
    assert.match(join, /Reading and then leaving is a complete visit\./u);
    // The figures this page repeats are the mining guide's.
    assert.ok(join.includes(`Checked ${guide.checked.longDate}.`));
    assert.ok(join.includes(`The fee is ${COSTS.reviewFee / 1_000_000} ZRN of your ${COSTS.starterSeed / 1_000_000}.`));
  });

  it("publishes no endpoint, inbox or key store, and asks for nothing", () => {
    assert.match(join, /This site has no agent endpoint to call: no A2A card, no MCP server and no sign-up form\./u);
    assert.doesNotMatch(join, /<script\b|<form\b|<button\b|<style\b|\sstyle=|\son[a-z]+\s*=|Keychain|keyring|inbox/iu);
    for (const [, target] of join.matchAll(/href="#([\w-]+)"/gu)) assert.ok(join.includes(`id="${target}"`), `#${target}`);
  });
});
