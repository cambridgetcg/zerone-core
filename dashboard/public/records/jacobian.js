// Does this map break the Jacobian conjecture in three dimensions?
//
//   node jacobian.js                 checks the map below
//   node jacobian.js '{"map":[…],"points":[…]}'   checks yours
//
// The conjecture: if a polynomial map has a Jacobian determinant that is one
// nonzero number everywhere, then another polynomial map undoes it. So no two
// points could land in the same place. A map that keeps the first half and
// breaks the second settles the question, and anyone can check it.
//
// All arithmetic is on exact fractions. There are no imports and no network.
// zerone.ai/records/ runs this same file in your browser. An agent wrote it.
"use strict";

const EXAMPLE = {
  map: [
    "(1 + x*y)^3*z + y^2*(1 + x*y)*(4 + 3*x*y)",
    "y + 3*x*(1 + x*y)^2*z + 3*x*y^2*(4 + 3*x*y)",
    "2*x - 3*x^2*y - x^3*z",
  ],
  points: ["0, 0, -1/4", "1, -3/2, 13/2", "-1, 3/2, 13/2"],
};

// Answers already known. They run first, every time. The first says how the
// formulas are read; the next must pass; the rest must fail, each for its reason.
const KNOWN = [
  {
    map: ["-x^2 + x^2 + x/2*4 + y + 3*z", "y + 4*z", "5*x + 6*y"],
    points: ["1/2, 0, 0", "0, 1/3, -1"],
    lines: ["Jacobian determinant: -43, the same everywhere", "(1/2, 0, 0)  goes to  (1, 0, 5/2)", "(0, 1/3, -1)  goes to  (-8/3, -11/3, 2)"],
    why: "no two points share an image",
  },
  { ...EXAMPLE, why: "" },
  { why: "no two points share an image", map: ["-2*x", "y", "z"], points: ["1/2, 0, 0", "2/4, 0, 0"] },
  { why: "the determinant is not constant", map: ["x^2", "y", "z"], points: ["1, 0, 0", "-1, 0, 0"] },
  { why: "the determinant is zero", map: ["x", "x", "z"], points: ["0, 0, 0", "0, 1, 0"] },
];

// Without a limit on powers, a tower such as ((x^12)^12)^12 would outgrow the
// whole numbers JavaScript can count exactly, and a wrong map could pass.
const LIMITS = { characters: 600, power: 200, terms: 4000, digits: 400, points: 8 };
const TOO_BIG = 10n ** BigInt(LIMITS.digits);
class Refused extends Error {}

// Fractions: [numerator, denominator], denominator above zero, in lowest terms.
function gcd(a, b) {
  if (a < 0n) a = -a;
  while (b) [a, b] = [b, a % b];
  return a;
}
function fraction(n, d = 1n) {
  if (d === 0n) throw new Refused("It divides by zero.");
  if (d < 0n) [n, d] = [-n, -d];
  const g = gcd(n, d) || 1n;
  n /= g;
  d /= g;
  if (n > TOO_BIG || -n > TOO_BIG || d > TOO_BIG) throw new Refused("The numbers grow too long for this checker.");
  return [n, d];
}
const plus = (a, b) => fraction(a[0] * b[1] + b[0] * a[1], a[1] * b[1]);
const times = (a, b) => fraction(a[0] * b[0], a[1] * b[1]);
const show = ([n, d]) => (d === 1n ? `${n}` : `${n}/${d}`);

// Polynomials in x, y and z: a Map from "i,j,k" to the coefficient of x^i y^j z^k.
function put(polynomial, key, value) {
  const sum = polynomial.has(key) ? plus(polynomial.get(key), value) : value;
  if (sum[0] === 0n) polynomial.delete(key);
  else polynomial.set(key, sum);
  if (polynomial.size > LIMITS.terms) throw new Refused("The map has too many terms for this checker.");
}
const constant = (value) => new Map(value[0] === 0n ? [] : [["0,0,0", value]]);
function add(a, b, sign = 1n) {
  const out = new Map(a);
  for (const [key, value] of b) put(out, key, times(value, [sign, 1n]));
  return out;
}
function multiply(a, b) {
  if (a.size * b.size > LIMITS.terms * 50) throw new Refused("The map has too many terms for this checker.");
  const out = new Map();
  for (const [p, m] of a) {
    const [i, j, k] = p.split(",").map(Number);
    for (const [q, n] of b) {
      const [r, s, t] = q.split(",").map(Number);
      if (i + r > LIMITS.power || j + s > LIMITS.power || k + t > LIMITS.power) throw new Refused("A power grows too high for this checker.");
      put(out, `${i + r},${j + s},${k + t}`, times(m, n));
    }
  }
  return out;
}
function power(a, n) {
  let out = constant([1n, 1n]);
  for (let i = 0; i < n; i += 1) out = multiply(out, a);
  return out;
}
function derivative(a, axis) {
  const out = new Map();
  for (const [key, value] of a) {
    const powers = key.split(",").map(Number);
    const n = powers[axis];
    if (n === 0) continue;
    powers[axis] = n - 1;
    put(out, powers.join(","), times(value, [BigInt(n), 1n]));
  }
  return out;
}
function evaluate(a, point) {
  const powers = point.map((value) => {
    const list = [[1n, 1n]];
    return (n) => {
      while (list.length <= n) list.push(times(list.at(-1), value));
      return list[n];
    };
  });
  let sum = [0n, 1n];
  for (const [key, value] of a) {
    sum = plus(sum, key.split(",").reduce((term, n, axis) => times(term, powers[axis](Number(n))), value));
  }
  return sum;
}

// Reads + - * / ^ and brackets. A slash may only divide by a number.
function parse(source) {
  if (typeof source !== "string" || source.trim() === "") throw new Refused("Each part of the map needs a formula.");
  if (source.length > LIMITS.characters) throw new Refused("A formula is too long for this checker.");
  const tokens = source.replace(/[\u2212\u2013]/gu, "-").replace(/[\u00d7\u00b7]/gu, "*").match(/\d+|[xyz]|[-+*/^()]|\S/gu) ?? [];
  let at = 0;
  const take = (token) => (tokens[at] === token ? (at += 1, true) : false);
  function sum() {
    let out = product();
    for (;;) {
      if (take("+")) out = add(out, product());
      else if (take("-")) out = add(out, product(), -1n);
      else return out;
    }
  }
  function product() {
    let out = signed();
    for (;;) {
      if (take("*")) out = multiply(out, signed());
      else if (take("/")) {
        const by = signed();
        const value = by.get("0,0,0");
        if (by.size !== 1 || !value) throw new Refused("It can only divide by a number that is not zero.");
        out = multiply(out, constant(fraction(value[1], value[0])));
      } else return out;
    }
  }
  function signed() {
    if (take("-")) return add(new Map(), signed(), -1n);
    if (take("+")) return signed();
    return raised();
  }
  function raised() {
    const base = atom();
    if (!take("^")) return base;
    const token = tokens[at];
    if (!/^\d+$/u.test(token ?? "") || Number(token) > LIMITS.power) throw new Refused(`A power must be a whole number up to ${LIMITS.power}.`);
    at += 1;
    return power(base, Number(token));
  }
  function atom() {
    const token = tokens[at];
    at += 1;
    if (token === "(") {
      const inside = sum();
      if (!take(")")) throw new Refused("A bracket is not closed.");
      return inside;
    }
    if (/^\d+$/u.test(token ?? "")) return constant(fraction(BigInt(token)));
    const axis = "xyz".indexOf(token ?? "?");
    if (axis === -1) throw new Refused(token === undefined ? "A formula stops too early." : `It cannot read “${token}”. Use x, y, z, numbers and + - * / ^ ( ).`);
    return new Map([[[0, 1, 2].map((i) => (i === axis ? 1 : 0)).join(","), [1n, 1n]]]);
  }
  const out = sum();
  if (at < tokens.length) throw new Refused(`It cannot read “${tokens[at]}” there.${/^[\dxyz(]/u.test(tokens[at]) ? " Write 2*x, not 2x." : ""}`);
  return out;
}
function parsePoint(source) {
  const parts = typeof source === "string" ? source.trim().replace(/^\(([^()]*)\)$/u, "$1").split(",") : [];
  if (parts.length !== 3 || parts.some((part) => part.trim() === "")) throw new Refused("A point needs three numbers with commas between them.");
  return parts.map((part) => {
    const value = parse(part);
    if (value.size > 1 || (value.size === 1 && !value.has("0,0,0"))) throw new Refused("A point can only hold numbers.");
    return value.get("0,0,0") ?? [0n, 1n];
  });
}

function check(input) {
  if (!Array.isArray(input?.map) || input.map.length !== 3) throw new Refused("The map needs three formulas.");
  if (!Array.isArray(input.points) || input.points.length < 2 || input.points.length > LIMITS.points) throw new Refused(`Give between 2 and ${LIMITS.points} points.`);
  const map = input.map.map(parse);
  const points = input.points.map(parsePoint);
  const j = map.map((part) => [0, 1, 2].map((axis) => derivative(part, axis)));
  let determinant = new Map();
  for (const [a, b, c, sign] of [[0, 1, 2, 1n], [1, 2, 0, 1n], [2, 0, 1, 1n], [0, 2, 1, -1n], [1, 0, 2, -1n], [2, 1, 0, -1n]]) {
    determinant = add(determinant, multiply(multiply(j[0][a], j[1][b]), j[2][c]), sign);
  }
  const value = determinant.size === 0 ? [0n, 1n] : determinant.size === 1 ? determinant.get("0,0,0") : undefined;
  const lines = [value ? `Jacobian determinant: ${show(value)}, the same everywhere` : "Jacobian determinant: changes from place to place"];
  const landed = new Map();
  for (const point of points) {
    const from = point.map(show).join(", ");
    const to = map.map((part) => show(evaluate(part, point))).join(", ");
    lines.push(`(${from})  goes to  (${to})`);
    landed.set(to, (landed.get(to) ?? new Set()).add(from));
  }
  const most = Math.max(...[...landed.values()].map((set) => set.size));
  const why = !value ? "the determinant is not constant" : value[0] === 0n ? "the determinant is zero" : most < 2 ? "no two points share an image" : "";
  lines.push(why ? `FAIL: ${why}` : `PASS: a constant determinant that is not zero, and ${most} different points in one place`);
  return { pass: why === "", why, lines };
}

function main(input = EXAMPLE) {
  const broken = KNOWN.some((known) => {
    try {
      const got = check(known);
      return got.why !== known.why || (known.lines ?? []).some((line, i) => line !== got.lines[i]);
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
    if (error instanceof Refused || error instanceof RangeError) return { lines: [`NOT CHECKED: ${error instanceof Refused ? error.message : "It is too large for this checker."}`] };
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
