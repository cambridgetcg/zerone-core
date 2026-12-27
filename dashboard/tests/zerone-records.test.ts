import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, it } from "node:test";
import { runInNewContext } from "node:vm";

import { buildRecords, recordsPage } from "../zerone-records";
import { readInput, verdictOf, type Outcome } from "../src/zerone-records";

const path = (file: string) => fileURLToPath(new URL(`../${file}`, import.meta.url));
const read = (file: string) => readFileSync(path(file), "utf8");
const guide = buildRecords();
const page = recordsPage(guide);
const record = (short: string) => {
  const found = guide.records.filter(({ id }) => id.startsWith(short));
  assert.equal(found.length, 1, short);
  return found[0]!;
};

/** A checker file as a reader runs it: in Node. */
function inNode(file: string, input?: unknown) {
  const run = spawnSync(process.execPath, [path(`public/records/${file}`), ...(input === undefined ? [] : [JSON.stringify(input)])], { encoding: "utf8", timeout: 30_000 });
  assert.equal(run.stderr, "");
  return { code: run.status, lines: run.stdout.trimEnd().split("\n") };
}
/** The same file as the page runs it: in a worker, which has no process. */
function inWorker(source: string, input: unknown): Outcome {
  let outcome: Outcome | undefined;
  const self = { onmessage: (_: { data: unknown }) => {}, postMessage: (data: Outcome) => { outcome = data; } };
  runInNewContext(source, { self, WorkerGlobalScope: class {} }, { timeout: 30_000 });
  self.onmessage({ data: input });
  assert.ok(outcome);
  return { ...outcome, lines: [...outcome.lines] };
}
const formInput = (id: string) => {
  const check = guide.checks.find((candidate) => candidate.id === id)!;
  return readInput(id, check.fields.map(({ name, value }) => [name, value] as const)) as Record<string, unknown>;
};

describe("the checkers at /records/", () => {
  for (const check of guide.checks) {
    const source = read(`public/records/${check.file}`);
    it(`${check.file} says the same in Node and in a worker, and starts from what the page shows`, () => {
      const node = inNode(check.file);
      assert.equal(node.code, 0);
      assert.match(node.lines.at(-1)!, /^PASS: /u);
      assert.deepEqual(inNode(check.file, formInput(check.id)), node);
      const worker = inWorker(source, formInput(check.id));
      assert.equal(verdictOf(worker), "pass");
      assert.deepEqual(worker.lines, node.lines);
    });

    it(`${check.file} is one file that asks for nothing else, and the page gives its hash`, () => {
      assert.doesNotMatch(source, /\bimport\b(?!s)|\brequire\b|\bfetch\b|XMLHttpRequest|\beval\b|new Function|https?:\/\//u);
      const hash = createHash("sha256").update(source).digest("hex");
      assert.equal(check.sha256, hash);
      assert.ok(page.includes(`Its SHA-256 is <code>${hash}</code>`));
    });

    it(`${check.file} calls unreadable input unchecked, never failed`, () => {
      for (const input of [null, {}, [], "text", { map: ["x"], points: [] }, { machine: "1RB", steps: 6 }, { machine: "1RB1LB_1LA1RZ", steps: 1e12 }]) {
        const { code, lines } = inNode(check.file, input);
        assert.equal(code, 2, JSON.stringify(input));
        assert.match(lines[0]!, /^NOT CHECKED: /u);
        assert.equal(verdictOf(inWorker(source, input)), "none");
      }
    });
  }

  it("jacobian.js refuses maps that miss, each for its own reason", () => {
    const example = formInput("jacobian") as { map: string[]; points: string[] };
    const reasons: [unknown, RegExp][] = [
      [{ ...example, points: ["0, 0, -1/4", "0, 0, -2/8"] }, /no two points share an image/u],
      [{ ...example, points: ["0, 0, 0", "1, 0, 0"] }, /no two points share an image/u],
      [{ ...example, map: [example.map[0], example.map[1], "2*x - 3*x^2*y + x^3*z"] }, /the determinant is not constant/u],
      [{ map: ["x", "x", "z"], points: ["0,0,0", "0,1,0"] }, /the determinant is zero/u],
    ];
    for (const [input, why] of reasons) {
      const { code, lines } = inNode("jacobian.js", input);
      assert.equal(code, 1);
      assert.match(lines.at(-1)!, why);
    }
    // Two of the three points are enough, spacing does not matter, and nor does a typographic minus.
    assert.equal(inNode("jacobian.js", { map: example.map.map((part) => part.replaceAll(" ", "")), points: example.points.slice(0, 2).map((point) => point.replace("-", "−")) }).code, 0);
    // A point may keep the brackets the answer prints it with, or have its own.
    assert.equal(inNode("jacobian.js", { ...example, points: ["(0, 0, -1/4)", "(1), -(3/2), (13/2)"] }).code, 0);
    // Written another way, the same map gives the same answer.
    assert.equal(inNode("jacobian.js", { ...example, map: ["(4 + 3*x*y)*(1 + x*y)*y*y + z*(1 + 3*x*y + 3*x^2*y^2 + x^3*y^3)", example.map[1], "-(x^3*z) - 3*y*x^2 + 6*x/3"] }).code, 0);
  });

  it("the other thing each card suggests does what it says", () => {
    const { map } = formInput("jacobian") as { map: string[] };
    assert.match(guide.checks[0]!.next, /try -2, 1, 2 and 0, 1, -4/u);
    assert.deepEqual(inNode("jacobian.js", { map, points: ["-2, 1, 2", "0, 1, -4", "-1, 3/2, 13/2"] }).lines.slice(1, 3), ["(-2, 1, 2)  goes to  (0, 1, 0)", "(0, 1, -4)  goes to  (0, 1, 0)"]);
    assert.equal(inNode("jacobian.js", { map, points: ["-2, 1, 2", "0, 1, -4", "-1, 3/2, 13/2"] }).code, 0);
    assert.match(guide.checks[1]!.next, /1RB1LB_1LA1RZ stops after 6 steps/u);
    assert.equal(inNode("busy-beaver.js", { machine: "1RB1LB_1LA1RZ", steps: 6 }).code, 0);
  });

  it("jacobian.js stops at its limits instead of hanging", () => {
    // Towers of powers: past 2^53 a power and the next one look the same, and a wrong map once passed here.
    const tower = (letter: string, high: number) => `${"(".repeat(high - 1)}${letter}${"^12)".repeat(high - 1)}^12`;
    const [first, second, third] = (formInput("jacobian") as { map: string[] }).map;
    const [big, tall] = [tower("x", 15), tower("y", 15)];
    const fooled = inNode("jacobian.js", { map: [`${first}+${big}*x-${big}+${tall}*y-${tall}`, second, third], points: ["0, 0, -1/4", "1, -3/2, 13/2", "-1, 3/2, 13/2"] });
    assert.deepEqual(fooled, { code: 2, lines: ["NOT CHECKED: A power grows too high for this checker."] });
    for (const map of [[tower("x", 7), "y", "z"], ["x^201", "y", "z"], ["x^200*x", "y", "z"], ["((x+y+z+1)^12)^12", "y", "z"], ["(((9^12)^12)^12)^12", "y", "z"], ["x/0", "y", "z"], ["2x", "y", "z"], [`${"(".repeat(500)}x`, "y", "z"], ["x".repeat(601), "y", "z"], ["x/y", "y", "z"], ["w", "y", "z"], ["", "y", "z"]]) {
      const started = performance.now();
      assert.equal(inNode("jacobian.js", { map, points: ["0,0,0", "1,0,0"] }).code, 2, map[0]!.slice(0, 30));
      assert.ok(performance.now() - started < 10_000);
    }
  });

  it("busy-beaver.js is exact to the step", () => {
    const { machine } = formInput("busy-beaver") as { machine: string };
    assert.match(inNode("busy-beaver.js", { machine, steps: 47_176_869 }).lines.at(-1)!, /^FAIL: it had not stopped/u);
    assert.match(inNode("busy-beaver.js", { machine, steps: 47_176_871 }).lines.at(-1)!, /^FAIL: it stopped before/u);
    assert.equal(inNode("busy-beaver.js", { machine: "1RB1RB_1RA1RA", steps: 60_000_000 }).code, 2, "a machine that only walks runs out of tape");
  });

  it("each file notices when its own rules have been broken", () => {
    const sabotage: [string, string, string][] = [
      ["jacobian.js", 'value[0] === 0n ? "the determinant is zero" : ', ""],
      ["jacobian.js", '!value ? "the determinant is not constant" : ', 'false ? "" : !value ? "" : '],
      ["jacobian.js", "[2, 1, 0, -1n]", "[2, 1, 0, 1n]"],
      ["jacobian.js", "times(value, [BigInt(n), 1n])", "value"],
      ["jacobian.js", "constant(fraction(value[1], value[0]))", "constant(value)"],
      ["jacobian.js", 'if (take("-")) return add(new Map(), signed(), -1n);', 'if (take("-")) { const minus = add(new Map(), atom(), -1n); return take("^") ? power(minus, Number(tokens[at++])) : minus; }'],
      ["jacobian.js", "const g = gcd(n, d) || 1n;", "const g = 1n;"],
      ["jacobian.js", "i < n; i += 1) out = multiply(out, a)", "i <= n; i += 1) out = multiply(out, a)"],
      ["jacobian.js", 'most < 2 ? "no two points share an image" : ""', '""'],
      ["busy-beaver.js", "if (done !== steps)", "if (false)"],
      ["busy-beaver.js", "done += 1;", "done += 2;"],
      ["busy-beaver.js", "wider.set(tape, shift);", ""],
      ["busy-beaver.js", "at += shift;", ""],
    ];
    for (const [file, from, to] of sabotage) {
      const source = read(`public/records/${file}`);
      assert.equal(source.split(from).length, 2, from);
      assert.match(inWorker(source.replace(from, to), undefined).lines[0]!, /^NOT CHECKED: this checker is broken/u, from);
    }
  });
});

describe("the records at /records/", () => {
  it("lists every accepted claim once, in the words the chain keeps", () => {
    const snapshot = JSON.parse(read("zerone-records.json")) as { records: { id: string; text: string | null }[] };
    assert.equal(snapshot.records.length, 25);
    assert.deepEqual(guide.records.map(({ id }) => id).sort(), snapshot.records.map(({ id }) => id).sort());
    assert.equal(new Set(guide.records.map(({ title }) => title)).size, 25);
    // The one that is a JSON note is described instead of quoted.
    assert.deepEqual(guide.records.filter(({ text }) => text === null).map(({ id }) => id.slice(0, 8)), ["054411ba"]);
    for (const { way } of guide.records) assert.ok(guide.ways.some((candidate) => candidate.way === way));
    for (const { command, expect, way } of guide.records) assert.deepEqual([command !== undefined, expect !== undefined], [way === "yourself", way === "yourself"]);
    assert.ok(record("ecb5004a").text!.includes(record("ecb5004a").expect!));
    assert.deepEqual(guide.records.filter(({ way }) => way === "here").map(({ id }) => id), guide.checks.map(({ record: id }) => id));
  });

  it("finds each mistake in the text it names", () => {
    const said: Record<string, [string, RegExp][]> = {
      author: [["5f9b4c28", /Klartag's follow-up \(arXiv:2501\.06854\)/u]],
      word: [["ce02355e", /'Ruzsa multidistance'/u], ["56e22d2b", /'Ruzsa multidistance'/u]],
      example: [["42c723e4", /The counterexample is three lines long/u]],
      earlier: [["ce02355e", /replacing the previously known exponential-in-K losses/u], ["56e22d2b", /replacing the previously known exponential-in-K losses/u]],
      credit: [["42c723e4", /found 2026-07-20 by Levent Alpöge \(\w+\)/u]],
      medal: [["75381b34", /the first AI performance at any IMO medal level, within the silver band/u]],
      recipe: [["ecb5004a", /jq \.result\.genesis \| sha256/u]],
      invitation: [["ecb5004a", /Standing invitation: challenge this fact/u]],
      first: [["861e4100", /First aperiodic monotiles ever found/u]],
    };
    for (const [id, places] of Object.entries(said)) {
      const item = guide.found.find((candidate) => candidate.id === id)!;
      assert.deepEqual([...item.records].sort(), places.map(([short]) => record(short).id).sort(), id);
      for (const [short, words] of places) assert.match(record(short).text!, words);
    }
    assert.doesNotMatch(record("42c723e4").text!, /Mathew|x\^|xy|\*/u);
    const [first, second] = [record("ce02355e").text!, record("56e22d2b").text!];
    assert.ok(second.startsWith(first) && second.length > first.length);
    assert.doesNotMatch(record("75381b34").text!, /days|by hand|manual/u);
    assert.match(record("99627551").text!, /a planar graph on 7,222 vertices/u);
    assert.equal(guide.found.length, 12);
    for (const item of guide.found) assert.ok(item.sources.length > 0 || item.id === "twice", item.id);
  });

  it("says whose records and whose second look these are, and promises no pay", () => {
    const visible = page.slice(page.indexOf("<main"), page.indexOf("</main>")).replace(/<[^>]+>/gu, " ").replace(/\s+/gu, " ");
    // Who looked comes first, before anything they say.
    const top = visible.slice(0, visible.indexOf("In your browser"));
    assert.match(top, /The household that started it wrote them all and cast every vote, each one a yes\. Now an agent working for that household has asked/u);
    assert.match(top, /Is this an outside review\? No The household’s own agent did it\. Nothing on the chain has changed\./u);
    assert.match(visible, /took this second look, so it is not an outside review\./u);
    assert.match(visible, /None of them shows that a theorem is false\./u);
    assert.match(visible, /That does not mean anyone showed they were false\./u);
    assert.match(visible, /It needs a GitHub account, and it earns no ZRN\./u);
    assert.match(visible, /Twelve things, in nine records/u);
    assert.equal(new Set(guide.found.flatMap(({ records }) => records)).size, 9);
    assert.match(visible, /Checked 27 December 2026 at block/u);
    assert.match(visible, new RegExp(`at block ${guide.read.height.toLocaleString("en-US")} of zerone-1`, "u"));
  });

  it("gives an agent the exact input and answers, without the page", () => {
    for (const check of guide.checks) {
      assert.deepEqual(inNode(check.file, check.input).code, check.exitCodes.pass);
      assert.deepEqual(check.exitCodes, { pass: 0, fail: 1, notChecked: 2 });
    }
    assert.ok(guide.records.every(({ status }) => status === "PRUNED"));
    assert.match((record("054411ba") as { textNote?: string }).textNote!, /^Described, not copied\./u);
    // Our own words do not point at places on the page; the records' words are theirs.
    const ours = JSON.stringify({ ...guide, records: guide.records.map((kept) => ({ ...kept, text: "" })) });
    assert.doesNotMatch(ours, /\b(?:above|below)\b/u);
  });

  it("keeps the site's content policy: no inline script, style or handler, and links that land", () => {
    assert.doesNotMatch(page, /<script(?![^>]*\bsrc=)[^>]*>|<style\b|\sstyle=|\son[a-z]+\s*=/u);
    const ids = [...page.matchAll(/\sid="([^"]+)"/gu)].map(([, id]) => id!);
    assert.equal(new Set(ids).size, ids.length, "ids are unique");
    for (const [, help] of page.matchAll(/aria-describedby="([^"]+)"/gu)) assert.ok(ids.includes(help!), `${help}`);
    const labels = [...page.matchAll(/<label for="[^"]+">([^<]+)</gu)].map(([, label]) => label);
    assert.equal(new Set(labels).size, labels.length, "no two boxes share a name");
    for (const [, target] of page.matchAll(/href="#([^"]+)"/gu)) assert.ok(ids.includes(target!), `#${target}`);
    for (const [, field] of page.matchAll(/<label for="([^"]+)"/gu)) assert.ok(ids.includes(field!), `${field}`);
    assert.match(read("mine-guide.ts"), /\/records\/#kinds/u);
    assert.match(read("public/llms.txt"), /\]\(https:\/\/zerone\.ai\/records\/\)/u);
    assert.match(read("index.html"), /<a href="\/records\/">Records you can check<\/a>/u);
  });
});
