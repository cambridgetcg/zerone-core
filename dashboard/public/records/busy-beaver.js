// Does this small machine stop after exactly this many steps?
//
//   node busy-beaver.js              runs the machine below
//   node busy-beaver.js '{"machine":"1RB1LB_1LA1RZ","steps":6}'   runs yours
//
// The machine reads one cell of an endless tape of zeros. For each state (A, B,
// C …) it has two rules: what to do on a 0, then what to do on a 1. "1RB" means
// write 1, move right, go to state B. Z means stop. The stopping step counts.
//
// A PASS shows when this machine stops. It cannot show that no other machine
// stops later. There are no imports and no network. zerone.ai/records/ runs this
// same file in your browser. An agent wrote it.
"use strict";

const EXAMPLE = { machine: "1RB1LC_1RC1RB_1RD0LE_1LA1LD_1RZ0LA", steps: 47176870 };

// Known answers for two, three and four states, and a machine that never stops.
// They run first, every time.
const KNOWN = [
  { machine: "1RB1LB_1LA1RZ", steps: 6, pass: true, ones: 4 },
  { machine: "1RB1RZ_1LB0RC_1LC1LA", steps: 21, pass: true, ones: 5 },
  { machine: "1RB1LB_1LA0LC_1RZ1LD_1RD0RA", steps: 107, pass: true, ones: 13 },
  { machine: "1RB1LB_1LA0LC_1RZ1LD_1RD0RA", steps: 106, pass: false },
  { machine: "1RB1LB_1LA0LC_1RZ1LD_1RD0RA", steps: 108, pass: false },
  { machine: "1RB1RB_1LA1LA", steps: 1000, pass: false },
];

const LIMITS = { steps: 60_000_000, states: 6, cells: 1 << 24 };
class Refused extends Error {}

function check(input) {
  const { machine, steps } = input ?? {};
  if (!Number.isSafeInteger(steps) || steps < 1 || steps > LIMITS.steps) throw new Refused(`Give a whole number of steps from 1 to ${LIMITS.steps.toLocaleString("en-US")}.`);
  const states = typeof machine === "string" ? machine.trim().split("_") : [];
  if (states.length < 1 || states.length > LIMITS.states || !states.every((rules) => /^(?:[01][LR][A-FZ]){2}$/u.test(rules))) {
    throw new Refused("Write the machine as in the example: two rules for each state, such as 1RB1LC, with _ between states.");
  }
  // One number for each rule: cell to write, direction, next state (-1 stops).
  const write = [];
  const move = [];
  const next = [];
  for (const rules of states) {
    for (const rule of [rules.slice(0, 3), rules.slice(3)]) {
      const to = rule[2] === "Z" ? -1 : rule.charCodeAt(2) - 65;
      if (to >= states.length) throw new Refused(`A rule goes to state ${rule[2]}, which the machine does not have.`);
      write.push(Number(rule[0]));
      move.push(rule[1] === "R" ? 1 : -1);
      next.push(to);
    }
  }
  let tape = new Uint8Array(1 << 4); // it doubles when the machine walks off either end
  let at = tape.length >> 1;
  let state = 0;
  let done = 0;
  while (state !== -1 && done < steps) {
    if (at < 0 || at >= tape.length) {
      if (tape.length >= LIMITS.cells) throw new Refused("The machine used more tape than this checker allows.");
      const wider = new Uint8Array(tape.length * 2);
      const shift = tape.length >> 1;
      wider.set(tape, shift);
      tape = wider;
      at += shift;
    }
    const rule = state * 2 + tape[at];
    tape[at] = write[rule];
    at += move[rule];
    state = next[rule];
    done += 1;
  }
  let ones = 0;
  for (const cell of tape) ones += cell;
  const some = (n, what) => `${n.toLocaleString("en-US")} ${what}${n === 1 ? "" : "s"}`;
  if (state !== -1) return { pass: false, ones, lines: [`Still running after ${some(done, "step")}`, "FAIL: it had not stopped by then"] };
  const lines = [`Stopped after ${some(done, "step")}, with ${some(ones, "one")} on the tape`];
  if (done !== steps) return { pass: false, ones, lines: [...lines, `FAIL: it stopped before step ${steps.toLocaleString("en-US")}`] };
  return { pass: true, ones, lines: [...lines, "PASS: it stops at exactly that step"] };
}

function main(input = EXAMPLE) {
  const broken = KNOWN.some((known) => {
    try {
      const got = check(known);
      return got.pass !== known.pass || (known.pass && got.ones !== known.ones);
    } catch {
      return true;
    }
  });
  if (broken) return { lines: ["NOT CHECKED: this checker is broken. It got a known answer wrong."] };
  try {
    const { pass, lines } = check(input);
    return { pass, lines };
  } catch (error) {
    // Nothing was settled: the checker could not read it, or stopped at a limit.
    if (error instanceof Refused) return { lines: [`NOT CHECKED: ${error.message}`] };
    throw error;
  }
}

if (typeof WorkerGlobalScope === "undefined") {
  let input;
  try {
    input = process.argv[2] === undefined ? undefined : JSON.parse(process.argv[2]);
  } catch {
    input = {};
  }
  const { pass, lines } = main(input);
  console.log(lines.join("\n"));
  process.exitCode = pass ? 0 : pass === false ? 1 : 2;
} else {
  self.onmessage = ({ data }) => self.postMessage(main(data));
}
