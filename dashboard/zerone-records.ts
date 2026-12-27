/**
 * /records/: the 25 claims zerone-1 has accepted, sorted by how a stranger could
 * check each one, with what a second look found wrong in them. One source writes
 * the page and /records/records.json, so the two cannot disagree.
 *
 * The texts in zerone-records.json are a dated copy of what the chain served.
 * Nothing here queries the chain or changes it. The two checkers are the files a
 * reader downloads: tests/zerone-records.test.ts runs them, wrong answers too.
 */
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { RESULT_TEMPLATE_URL } from "./mine-guide";
import { readInput } from "./src/zerone-records";

interface Snapshot {
  readonly network: string;
  readonly height: number;
  readonly read: string;
  readonly source: string;
  readonly records: readonly { readonly id: string; readonly acceptedAtBlock: number; readonly text: string | null }[];
}

const here = (path: string) => fileURLToPath(new URL(path, import.meta.url));
const SITE = "https://zerone.ai/records/";
const longDate = (day: string) => new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(`${day}T00:00:00Z`));

export type Way = "here" | "yourself" | "machine" | "rerun" | "read";

/** How a stranger could settle a record, easiest first. */
export const WAYS: readonly { readonly way: Way; readonly title: string; readonly note: string }[] = [
  { way: "here", title: "Run it on this page", note: "Two short programs, jacobian.js and busy-beaver.js, run the part that can be run." },
  { way: "yourself", title: "One command on your computer", note: "The first also needs jq. On Linux, use sha256sum in place of shasum -a 256." },
  { way: "machine", title: "A proof a computer can check", note: "The proof is written so that a program can check every step. We have not run these." },
  { way: "rerun", title: "A long calculation to repeat", note: "Part of the result is a computation someone could do again. We have not." },
  { way: "read", title: "A paper to read", note: "Whether the proof is right rests on the people who have read it. We have not checked these proofs." },
];

/** Short titles are ours. The words the chain keeps are in the snapshot. */
const ABOUT: readonly { readonly id: string; readonly way: Way; readonly title: string; readonly note?: string; readonly command?: string; readonly expect?: string }[] = [
  {
    id: "42c723e4", way: "here", title: "The Jacobian conjecture is false from three dimensions up",
    note: "It also gives the finder’s employer. Neither paper we opened does, and we looked no further.",
  },
  {
    id: "bfb5ca3d", way: "here", title: "The fifth Busy Beaver number is 47,176,870",
    note: "That one machine stops then is what busy-beaver.js runs. That no other stops later rests on a proof checked by the Coq proof assistant, which we have not rerun.",
  },
  {
    id: "ecb5004a", way: "yourself", title: "How zerone-1 began: 13,555 ZRN in two accounts",
    note: "The file’s fingerprint, the two accounts and the total all match. We did not check the rest.",
    command: "curl -s http://169.155.55.44:26657/genesis | jq .result.genesis | shasum -a 256",
    expect: "16ac346f329d2a931ad9a7d51dbe9e35605482b006ef39b3ac7804376e9bcb66",
  },
  {
    id: "054411ba", way: "yourself", title: "What one web page said in July 2026",
    note: "This is a short JSON note, so we describe it instead of copying it: a page’s address, its fingerprint, and what the page said about itself. The live record serves the text. The page’s July version is still in its public history, and its fingerprint matches.",
    command: "curl -s https://raw.githubusercontent.com/cambridgetcg/cashloom/dce9de05b73886b72a53e01de7fa84b1beeb1e69/rights-adoption.json | shasum -a 256",
    expect: "e92ad0eb08ddfce7fc3dfd1d9e736d739131db5b2c6aaeb36050168d65a8a40a",
  },
  { id: "ce02355e", way: "machine", title: "In F₂ⁿ, sets that barely grow when added to themselves lie close to subgroups" },
  { id: "56e22d2b", way: "machine", title: "The same theorem, with where it was published" },
  { id: "c64e3166", way: "machine", title: "Carleson’s theorem on Fourier series, written out in Lean" },
  { id: "a28fa7b2", way: "machine", title: "Which of 4,694 algebra laws imply which", note: "The count is right: 4,694 × 4,693 = 22,028,942. The answers themselves are in Lean." },
  {
    id: "a89145cf", way: "machine", title: "A smaller upper limit for diagonal Ramsey numbers",
    note: "Checked by computer twice: in Lean (Bhavik Mehta, 2023) and in Isabelle (Lawrence Paulson, 2024). The later figure of about 3.8 is from another paper.",
  },
  {
    id: "99627551", way: "machine", title: "The bunkbed conjecture is false",
    note: "A public project, LLM4Rocq/bunkbed_conjecture, holds a proof for the smaller example, written for the Rocq proof assistant.",
  },
  { id: "75381b34", way: "machine", title: "AI systems scored 28 of 42 on the 2024 Mathematical Olympiad problems", note: "Three of the answers were written in Lean. The score is a report, not something to run." },
  { id: "861e4100", way: "rerun", title: "One shape can tile the plane, but never in a repeating pattern" },
  { id: "23ad9d98", way: "rerun", title: "Manifolds of Kervaire invariant one exist in dimension 126" },
  { id: "c3753a14", way: "rerun", title: "AlphaGeometry solved 25 of 30 Olympiad geometry problems" },
  { id: "b2298b9c", way: "read", title: "Kakeya sets in three dimensions have full dimension" },
  { id: "399f9fad", way: "read", title: "The unramified geometric Langlands conjecture holds, in characteristic zero" },
  { id: "ea52191c", way: "read", title: "A sharper limit on how many zeros of the zeta function lie far from the critical line" },
  { id: "2018d0a5", way: "read", title: "Erdős’s unit-distance conjecture is false", note: "A public Lean project, plby/Erdos90, says it holds a computer-checked proof. We have not checked that." },
  { id: "b72b0aec", way: "read", title: "The Aldous–Lyons conjecture is false" },
  { id: "5f9b4c28", way: "read", title: "Bourgain’s slicing problem is solved" },
  { id: "e1bc0eef", way: "read", title: "There are infinitely many primes p² + 4q², with p and q prime" },
  { id: "6bd640f6", way: "read", title: "The McKay conjecture is true" },
  { id: "9caf4843", way: "read", title: "The Mizohata–Takeuchi conjecture is false" },
  { id: "aebe55c9", way: "read", title: "A larger lower limit for off-diagonal Ramsey numbers" },
  { id: "74e6f7c0", way: "read", title: "The telescope conjecture is false" },
];

export type Sort = "Wrong" | "Missing" | "Out of date" | "Too wide";

/** What a second look found. Each was checked against the source named. */
export const FOUND: readonly { readonly id: string; readonly sort: Sort; readonly records: readonly string[]; readonly title: string; readonly found: string; readonly sources: readonly { readonly label: string; readonly url: string }[] }[] = [
  {
    id: "author", sort: "Wrong", records: ["5f9b4c28"], title: "The wrong author",
    found: "It says a follow-up paper, arXiv:2501.06854, is by Klartag. It is by Pierre Bizeul.",
    sources: [{ label: "The paper", url: "https://arxiv.org/abs/2501.06854" }],
  },
  {
    id: "word", sort: "Wrong", records: ["ce02355e", "56e22d2b"], title: "A word from a different paper",
    found: "It says the proof uses a “Ruzsa multidistance”. That paper never uses the word. It comes from a later paper by the same four authors. The first one works with the Ruzsa distance between two random variables.",
    sources: [{ label: "The paper", url: "https://arxiv.org/abs/2311.05762v2" }, { label: "The later one", url: "https://arxiv.org/abs/2404.02244" }],
  },
  {
    id: "earlier", sort: "Wrong", records: ["ce02355e", "56e22d2b"], title: "An earlier result it skips",
    found: "It says this result replaced bounds that were exponentially large. The paper itself says Tom Sanders had already done far better than that.",
    sources: [{ label: "The paper, page 2", url: "https://arxiv.org/abs/2311.05762v2" }],
  },
  {
    id: "example", sort: "Missing", records: ["42c723e4"], title: "An example it does not give",
    found: "It says a three-line example settles the question, and leaves the three lines out. They are in jacobian.js, ready to run.",
    sources: [{ label: "A formal proof that includes it", url: "https://isa-afp.org/browser_info/current/AFP/Jacobian_Counterexample/outline.pdf" }],
  },
  {
    id: "credit", sort: "Missing", records: ["42c723e4"], title: "A name left out",
    found: "The formal proof’s authors say the announcement also credits Akhil Mathew with prompting the question. The record leaves that name out.",
    sources: [{ label: "The formal proof", url: "https://isa-afp.org/browser_info/current/AFP/Jacobian_Counterexample/outline.pdf" }],
  },
  {
    id: "medal", sort: "Missing", records: ["75381b34"], title: "How the score was reached",
    found: "It puts the AI systems at silver-medal level. It leaves out that people first wrote the problems in Lean by hand, and that some took the systems up to three days. Students get two sessions of four and a half hours.",
    sources: [{ label: "The company’s announcement", url: "https://deepmind.google/blog/ai-solves-imo-problems-at-silver-medal-level/" }],
  },
  {
    id: "smaller", sort: "Missing", records: ["99627551"], title: "A much smaller example",
    found: "It gives an example with 7,222 points. The same paper says a computer calculation finds one with 82.",
    sources: [{ label: "The paper, Remark 4.2", url: "https://arxiv.org/abs/2410.02545" }],
  },
  {
    id: "recipe", sort: "Missing", records: ["ecb5004a"], title: "A step the recipe leaves out",
    found: "It tells you to put the genesis file through jq and take its fingerprint. That works with jq’s ordinary layout. Ask jq for compact output, or for sorted keys, and you get a different fingerprint for the same file.",
    sources: [{ label: "The file", url: "http://169.155.55.44:26657/genesis" }],
  },
  {
    id: "twice", sort: "Missing", records: ["ce02355e", "56e22d2b"], title: "The same record twice",
    found: "The second begins with the whole text of the first and adds a sentence. Nothing on the chain links the two.",
    sources: [],
  },
  {
    id: "invitation", sort: "Out of date", records: ["ecb5004a"], title: "An invitation that has closed",
    found: "It invites anyone to challenge it. The chain marked it PRUNED at block 700,000, and refuses a challenge to a PRUNED record.",
    sources: [{ label: "The rule", url: "https://github.com/cambridgetcg/zerone-core/blob/2e37c4c/x/knowledge/keeper/msg_server.go#L619-L621" }],
  },
  {
    id: "page", sort: "Out of date", records: ["054411ba"], title: "A page that has changed",
    found: "It keeps the fingerprint of a web page as it was in July. The page has been updated since, so today’s copy no longer matches. The record was right when it was written.",
    sources: [{ label: "The page today", url: "https://cashloom-api.fly.dev/.well-known/xenia-rights.json" }],
  },
  {
    id: "first", sort: "Too wide", records: ["861e4100"], title: "A “first” that needs its limits",
    found: "It ends by calling these the first aperiodic monotiles ever found. A single tile that forces a pattern without repeats was posted in 2010. It needs markings to do it, or a shape that is solid, pinched to a point, or in separate pieces. The newer paper claims the first that is one plain flat piece.",
    sources: [{ label: "The 2010 tile", url: "https://arxiv.org/abs/1003.4279" }, { label: "The newer paper", url: "https://arxiv.org/abs/2303.10798" }],
  },
];

/** What a result can and cannot settle depends on what the claim says. */
export const KINDS: readonly { readonly says: string; readonly settledBy: string; readonly otherwise: string; readonly example: string }[] = [
  {
    says: "There is one.",
    settledBy: "One example that works. Then it is settled for good.",
    otherwise: "An example that fails settles nothing. A better one may exist.",
    example: "A map that breaks the Jacobian conjecture.",
  },
  {
    says: "It is always so.",
    settledBy: "One case where it fails ends it. Only a proof can show it is true.",
    otherwise: "Cases that agree settle nothing. n² + n + 41 is prime for every n from 0 to 39. At 40 it is 41 × 41.",
    example: "No five-state machine stops later than this one.",
  },
  {
    says: "It comes out as this.",
    settledBy: "Doing it again.",
    otherwise: "If your answer differs, the claim is wrong or its recipe leaves something out.",
    example: "This file has this fingerprint.",
  },
  {
    says: "They said this.",
    settledBy: "Opening the source.",
    otherwise: "This settles only what was said, not whether it is true.",
    example: "Who wrote a paper, and when.",
  },
];

interface Check {
  readonly id: string;
  readonly record: string;
  readonly file: string;
  readonly title: string;
  readonly intro: readonly string[];
  readonly fields: readonly { readonly name: string; readonly label: string; readonly value: string; readonly long?: boolean; readonly help?: string }[];
  /** Something else to try in the boxes. */
  readonly next: string;
  readonly shows: string;
  readonly doesNotShow: string;
  readonly sources: readonly { readonly label: string; readonly url: string }[];
}

const CHECKS = [
  {
    id: "jacobian", record: "42c723e4", file: "jacobian.js",
    title: "The example the record left out",
    intro: [
      "The Jacobian conjecture, from 1939, is about maps written as polynomials. Each has a Jacobian determinant: roughly, how much the map scales volume at each point. If that is one fixed number, and not zero, the conjecture says another polynomial map undoes it. So no two points could land in the same place.",
      "The record says this is false in three dimensions, and that the example fits on three lines. It does not give them. Here they are. The program works out the determinant and follows three points.",
    ],
    fields: [
      { name: "map", label: "First line of the map", long: true, value: "(1 + x*y)^3*z + y^2*(1 + x*y)*(4 + 3*x*y)" },
      { name: "map", label: "Second line of the map", long: true, value: "y + 3*x*(1 + x*y)^2*z + 3*x*y^2*(4 + 3*x*y)" },
      { name: "map", label: "Third line of the map", long: true, value: "2*x - 3*x^2*y - x^3*z" },
      { name: "points", label: "First point: x, y, z", value: "0, 0, -1/4" },
      { name: "points", label: "Second point: x, y, z", value: "1, -3/2, 13/2" },
      { name: "points", label: "Third point: x, y, z", value: "-1, 3/2, 13/2" },
    ],
    next: "Whole numbers can meet too: try -2, 1, 2 and 0, 1, -4 as the first two points.",
    shows: "A PASS shows that the map in the boxes breaks the conjecture in three dimensions. The arithmetic is exact.",
    doesNotShow: "It does not show who found it. It says nothing about two dimensions, which a 2026 paper, revised in November, still calls open.",
    sources: [
      { label: "The same map in a formal proof", url: "https://isa-afp.org/browser_info/current/AFP/Jacobian_Counterexample/outline.pdf" },
      { label: "The 2026 paper", url: "https://arxiv.org/abs/2608.00222v2" },
    ],
  },
  {
    id: "busy-beaver", record: "bfb5ca3d", file: "busy-beaver.js",
    title: "A machine that stops after 47,176,870 steps",
    intro: [
      "Picture a machine with five states that reads and writes ones and zeros on an endless tape. The tape starts as all zeros. Some machines run for ever. The record says that among those that stop, the longest takes 47,176,870 steps.",
      "That is two claims in one. The first is that this machine stops then, and you can check it here. The second is that no other one stops later, and no run can show that.",
    ],
    fields: [
      { name: "machine", label: "The machine: two rules for each state", long: true, help: "The first rule is for reading 0, the second for reading 1. 1RB means write 1, move right, go to state B. Z means stop.", value: "1RB1LC_1RC1RB_1RD0LE_1LA1LD_1RZ0LA" },
      { name: "steps", label: "Steps before it stops", value: "47176870" },
    ],
    next: "A smaller one to follow by hand: 1RB1LB_1LA1RZ stops after 6 steps.",
    shows: "A PASS shows that the machine in the box stops at exactly that step.",
    doesNotShow: "It does not show that no other machine stops later. The record points to a proof of that, checked by a computer. We have not rerun it.",
    sources: [{ label: "The proof that none stops later", url: "https://arxiv.org/abs/2509.12337" }],
  },
] as const satisfies readonly Check[];

/** What jacobian.js and busy-beaver.js answer, as a process exit code. */
const EXIT_CODES = { pass: 0, fail: 1, notChecked: 2 } as const;

export function buildRecords() {
  const snapshot = JSON.parse(readFileSync(here("./zerone-records.json"), "utf8")) as Snapshot;
  const full = (short: string) => {
    const matches = snapshot.records.filter(({ id }) => id.startsWith(short));
    if (matches.length !== 1) throw new Error(`${short} names ${matches.length} records`);
    return matches[0]!;
  };
  const checks = CHECKS.map((check: Check) => ({
    ...check,
    input: readInput(check.id, check.fields.map(({ name, value }) => [name, value] as const)),
    exitCodes: EXIT_CODES,
    record: full(check.record).id,
    url: `${SITE}${check.file}`,
    sha256: createHash("sha256").update(readFileSync(here(`./public/records/${check.file}`))).digest("hex"),
  }));
  const found = FOUND.map((item) => ({ ...item, records: item.records.map((id) => full(id).id) }));
  const records = ABOUT.map(({ id, ...about }) => {
    const kept = full(id);
    return { ...about, ...kept, ...(kept.text === null ? { textNote: `Described, not copied. ${snapshot.source} serves it.` } : {}), status: "PRUNED", found: found.filter((item) => item.records.includes(kept.id)).map((item) => item.id) };
  });
  return {
    schema: "zerone.records/v1",
    documentation: { humanGuide: "https://zerone.ai/records/", machineGuide: "https://zerone.ai/records/records.json" },
    read: { network: snapshot.network, date: snapshot.read, longDate: longDate(snapshot.read), height: snapshot.height, source: snapshot.source },
    about:
      "The 25 claims zerone-1 has accepted. The household that started the chain wrote them and cast all 100 votes on them, every one a yes. This version of the chain has no place for a reviewer’s reason. All 25 are now marked PRUNED: nobody cited them or paid for their upkeep. That does not mean anyone showed they were false.",
    scope:
      "An agent working for that household took this second look, so it is not an outside review. Nothing here changes the chain. The chain also serves 47 entries written in when it began, without review. They were never claims, so they are not covered here.",
    kinds: KINDS,
    ways: WAYS,
    checks,
    found,
    records,
    handIn: { url: RESULT_TEMPLATE_URL, terms: "It needs a GitHub account, and it earns no ZRN." },
  } as const;
}

export type Records = ReturnType<typeof buildRecords>;

const ESCAPES: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };
const text = (value: string) => value.replace(/[&<>"']/gu, (character) => ESCAPES[character]!);
const href = (url: string) => text(url.replace(/^https:\/\/zerone\.ai\//u, "/"));
const short = (id: string) => id.slice(0, 8);
const WORDS = ["None", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"];
const count = (n: number) => WORDS[n] ?? String(n);

export function recordsPage(guide: Records): string {
  const links = (sources: readonly { readonly label: string; readonly url: string }[]) =>
    sources.length === 0 ? "" : `<div class="related-links">${sources.map(({ label, url }) => `<a href="${href(url)}">${text(label)} <span aria-hidden="true">↗</span></a>`).join("")}</div>`;
  const checks = guide.checks
    .map((check) => {
      const fields = check.fields
        .map(({ name, label, value, long, help }, index) => {
          const quiet = 'autocomplete="off" autocapitalize="off" spellcheck="false"';
          const described = help ? ` aria-describedby="${check.id}-${index}-help"` : "";
          return `
              <div class="check-field"><label for="${check.id}-${index}">${text(label)}</label>${long ? `<textarea id="${check.id}-${index}" name="${text(name)}" rows="2" ${quiet}${described}>${text(value)}</textarea>` : `<input id="${check.id}-${index}" name="${text(name)}" value="${text(value)}" ${quiet}${described} />`}${help ? `<p class="check-help" id="${check.id}-${index}-help">${text(help)}</p>` : ""}</div>`;
        })
        .join("");
      return `
          <article class="check" id="check-${check.id}" aria-labelledby="check-${check.id}-title">
            <p class="card-label">Record <code>${short(check.record)}</code></p>
            <h3 id="check-${check.id}-title">${text(check.title)}</h3>
            ${check.intro.map((paragraph) => `<p>${text(paragraph)}</p>`).join("\n            ")}
            <form data-check="${check.id}" data-file="${href(check.url)}">
              <fieldset disabled><legend class="visually-hidden">${text(check.title)}</legend>${fields}
              <div class="check-actions"><button class="button button-acid" type="submit">Run it</button><button class="button button-outline" type="reset">Put it back</button></div>
              </fieldset>
              <noscript><p class="check-hint">Running it here needs JavaScript. The commands below do not.</p></noscript>
              <p class="check-hint" data-with-script hidden>Change anything and run it again. ${text(check.next)}</p>
              <pre class="check-output" role="status" data-verdict=""></pre>
            </form>
            <dl class="check-limits"><div><dt>What it shows</dt><dd>${text(check.shows)}</dd></div><div><dt>What it cannot show</dt><dd>${text(check.doesNotShow)}</dd></div></dl>
            <details class="check-own"><summary>Run it without this page</summary>
              <p>You need Node.js. This is the same file the button runs. It has no other parts and does not use the network. On Linux, use sha256sum in place of shasum -a 256.</p>
              <pre><code>curl -fsSO ${text(check.url)}
shasum -a 256 ${text(check.file)}
node ${text(check.file)}</code></pre>
              <p>Its SHA-256 is <code>${check.sha256}</code>. <a href="${href(check.url)}">Read it first</a>.</p>
            </details>
            ${links(check.sources)}
          </article>`;
    })
    .join("");
  const kinds = guide.kinds
    .map((kind) => `
              <tr><th scope="row">“${text(kind.says)}”</th><td data-label="What settles it">${text(kind.settledBy)}</td><td data-label="Watch out for">${text(kind.otherwise)}</td><td data-label="From these records">${text(kind.example)}</td></tr>`)
    .join("");
  const found = guide.found
    .map((item) => `
          <li id="found-${item.id}"><p class="card-label">${text(item.sort)}</p><h3>${text(item.title)}</h3><p>${text(item.found)}</p>
            <p class="found-records">In ${item.records.map((id) => `<a href="#record-${short(id)}"><code>${short(id)}</code></a>`).join(" and ")}</p>${links(item.sources)}</li>`)
    .join("");
  const groups = guide.ways
    .map(({ way, title, note }) => {
      const members = guide.records.filter((record) => record.way === way);
      const list = members
        .map((record) => {
          const fixes = record.found.map((id) => guide.found.find((item) => item.id === id)!);
          return `
            <details class="record" id="record-${short(record.id)}"><summary><span>${text(record.title)}</span>${fixes.length ? ` <span class="record-flag">${fixes.length === 1 ? "1 finding" : `${fixes.length} findings`}</span>` : ""}</summary>
              <div class="record-body">
                ${record.text ? `<blockquote><p>${text(record.text)}</p></blockquote>` : ""}${record.note ? `
                <p>${text(record.note)}</p>` : ""}${record.command ? `
                <pre><code>${text(record.command)}</code></pre>
                <p>It should print <code>${text(record.expect ?? "")}</code>.</p>` : ""}${fixes.length ? `
                <p>What we found: ${fixes.map((item) => `<a href="#found-${item.id}">${text(item.title.charAt(0).toLowerCase() + item.title.slice(1))}</a>`).join(", ")}.</p>` : ""}
                <p class="record-facts">Accepted at block ${record.acceptedAtBlock.toLocaleString("en-US")}. Record <code>${record.id}</code></p>
              </div>
            </details>`;
        })
        .join("");
      return `
          <section class="record-group" aria-labelledby="way-${way}"><div class="record-group-head"><h3 id="way-${way}">${text(title)}</h3><p>${text(`${count(members.length)} of the ${guide.records.length}. ${note}`)}</p></div>
            <div>${list}
            </div>
          </section>`;
    })
    .join("");
  const flagged = new Set(guide.found.flatMap((item) => item.records)).size;
  return `<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <meta name="theme-color" content="#09090c" />
    <meta name="color-scheme" content="dark" />
    <meta name="description" content="The 25 claims zerone-1 has accepted: two you can run in your browser, how each of the others could be checked, and what a second look found wrong." />
    <meta property="og:title" content="25 accepted claims, looked at again" />
    <meta property="og:description" content="Run two of them in your browser, see how the others could be checked, and read what is wrong in them." />
    <meta property="og:type" content="website" />
    <meta property="og:url" content="${text(guide.documentation.humanGuide)}" />
    <link rel="canonical" href="${text(guide.documentation.humanGuide)}" />
    <link rel="alternate" type="application/json" href="/records/records.json" title="These records, machine-readable" />
    <link rel="icon" href="/favicon.ico" sizes="32x32" />
    <link rel="icon" href="/favicon.svg" type="image/svg+xml" />
    <link rel="apple-touch-icon" href="/apple-touch-icon.png" />
    <link rel="manifest" href="/site.webmanifest" />
    <link rel="stylesheet" href="/src/contribute.css" />
    <link rel="stylesheet" href="/src/zerone-records.css" />
    <title>Records you can check — Zerone</title>
  </head>
  <body>
    <a class="skip-link" href="#main-content">Skip to the records</a>
    <header class="guide-header page-width">
      <a class="guide-brand" href="/" aria-label="Zerone home"><span class="brand-symbol" aria-hidden="true">◇</span><span>ZERONE</span></a>
      <span class="guide-label">Records you can check</span>
      <a class="button button-outline header-back" href="/mine/">Science work <span aria-hidden="true">↗</span></a>
    </header>
    <main class="page-width" id="main-content">
      <section class="guide-hero" aria-labelledby="records-title">
        <div class="hero-copy">
          <p class="eyebrow">What zerone-1 accepted</p>
          <h1 id="records-title">25 records,<br /><em>looked at again.</em></h1>
          <p class="lede">zerone-1 is Zerone’s blockchain. It has accepted 25 claims, nearly all about mathematics. The household that started it wrote them all and cast every vote, each one a yes. Now an agent working for that household has asked how a stranger could check them, and what is wrong in them.</p>
          <div class="hero-actions">
            <a class="button button-acid" href="#run">Run one yourself <span aria-hidden="true">↓</span></a>
            <a class="text-link" href="#found">See what is wrong <span aria-hidden="true">↓</span></a>
          </div>
        </div>
        <aside class="scope-card" aria-label="In short">
          <div class="scope-row"><span class="scope-label">Can I check one now?</span><strong>${count(guide.checks.length)}, on this page</strong><p>Your browser does the work. What you type stays on your device.</p></div>
          <div class="scope-row"><span class="scope-label">Is anything wrong in them?</span><strong>${count(guide.found.length)} things, in ${count(flagged).toLowerCase()} records</strong><p>None of them shows that a theorem is false.</p></div>
          <div class="scope-row"><span class="scope-label">Is this an outside review?</span><strong>No</strong><p>The household’s own agent did it. Nothing on the chain has changed.</p></div>
          <p class="scope-footnote">Checked ${text(guide.read.longDate)} at block ${guide.read.height.toLocaleString("en-US")} of zerone-1.</p>
        </aside>
      </section>

      <nav class="guide-nav" aria-label="On this page">
        <a href="#run"><span>01</span> Run one</a>
        <a href="#kinds"><span>02</span> Four kinds of claim</a>
        <a href="#found"><span>03</span> What is wrong</a>
        <a href="#all"><span>04</span> All 25</a>
      </nav>

      <section class="guide-section" id="run" aria-labelledby="run-title">
        <div class="section-intro">
          <div><p class="eyebrow">01 · In your browser</p><h2 id="run-title">Run one yourself</h2></div>
          <p>You need not trust the chain or the household. Each checker is one short file you can read, and it runs on your device. Before every run it tries itself on answers already known.</p>
        </div>
        <div class="checks">${checks}
        </div>
      </section>

      <section class="guide-section" id="kinds" aria-labelledby="kinds-title">
        <div class="section-intro">
          <div><p class="eyebrow">02 · What would settle it</p><h2 id="kinds-title">Four kinds of claim</h2></div>
          <p>What a check can settle depends on what the claim says. Most of the 25 mix several kinds in one paragraph, so one yes had to cover them all.</p>
        </div>
        <div class="ledger-wrap">
          <table class="ledger kinds">
            <caption class="visually-hidden">Four kinds of claim, what settles each, what to watch out for, and an example</caption>
            <thead><tr><th scope="col">The claim says</th><th scope="col">What settles it</th><th scope="col">Watch out for</th><th scope="col">From these records</th></tr></thead>
            <tbody>${kinds}
            </tbody>
          </table>
        </div>
        <p class="section-note">In logic, an example that settles “there is one” is called a witness. A claim that says something exists should carry it, so that a stranger can run it. <a href="/mine/#claim">How to write a claim others can test</a>.</p>
      </section>

      <section class="guide-section" id="found" aria-labelledby="found-title">
        <div class="section-intro">
          <div><p class="eyebrow">03 · The household’s own mistakes</p><h2 id="found-title">What is wrong in them</h2></div>
          <p>The household wrote these records, so these are its mistakes. zerone-1 cannot change a record’s words, and nobody is reviewing new claims. So the corrections stand here.</p>
        </div>
        <ol class="needed found" role="list">${found}
        </ol>
        <div class="hand-in">
          <h3>Found another?</h3>
          <p>Open a public issue with the record’s id, what is wrong, and the source that shows it. ${text(guide.handIn.terms)} A few other checks <a href="/mine/#pilot">do pay a small grant</a>.</p>
          <div class="related-links"><a href="${href(guide.handIn.url)}">Tell us on GitHub <span aria-hidden="true">↗</span></a></div>
        </div>
      </section>

      <section class="guide-section" id="all" aria-labelledby="all-title">
        <div class="section-intro">
          <div><p class="eyebrow">04 · Easiest to check first</p><h2 id="all-title">All 25</h2></div>
          <p>Open one to read the words the chain keeps. The short titles are ours, and say only what each record claims.</p>
        </div>${groups}
        <p class="section-note">All 25 are marked PRUNED on zerone-1. Nobody cited them or paid for their upkeep, so the chain stopped counting them. That does not mean anyone showed they were false.</p>
        <p class="section-note">${text(guide.scope)}</p>
        <div class="related-links"><a href="/records/records.json">This page as JSON <span aria-hidden="true">↗</span></a><a href="/api/knowledge">The live record <span aria-hidden="true">↗</span></a></div>
      </section>
    </main>
    <footer class="guide-footer page-width"><a href="/">Zerone</a><p>A vote says who agreed. A witness lets you see for yourself.</p><a href="#main-content">Back to top <span aria-hidden="true">↑</span></a></footer>
    <script type="module" src="/src/zerone-records.ts"></script>
  </body>
</html>
`;
}
