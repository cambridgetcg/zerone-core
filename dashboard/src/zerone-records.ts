/** /records/: runs a checker file in a worker, with what the reader typed. Nothing leaves the page. */

const TIMEOUT_MS = 20_000;

export interface Outcome {
  readonly pass?: boolean;
  readonly lines: readonly string[];
}

/** The input each checker file takes, from the form's fields in order. */
export function readInput(check: string, fields: readonly (readonly [name: string, value: string])[]): unknown {
  const all = (name: string) => fields.filter(([key]) => key === name).map(([, value]) => value);
  if (check === "jacobian") return { map: all("map"), points: all("points").filter((point) => point.trim() !== "") };
  return { machine: (all("machine")[0] ?? "").replace(/\s/gu, ""), steps: Number((all("steps")[0] ?? "").replace(/[\s,]/gu, "")) };
}

export const verdictOf = ({ pass }: Outcome) => (pass === true ? "pass" : pass === false ? "fail" : "none");

function run(file: string, input: unknown): { result: Promise<Outcome>; stop: () => void } {
  const worker = new Worker(file);
  let timer = 0;
  const stop = () => { window.clearTimeout(timer); worker.terminate(); };
  const result = new Promise<Outcome>((resolve) => {
    timer = window.setTimeout(() => resolve({ lines: ["NOT CHECKED: stopped after 20 seconds."] }), TIMEOUT_MS);
    worker.onmessage = ({ data }: MessageEvent<Outcome>) => resolve(data);
    worker.onerror = () => resolve({ lines: ["NOT CHECKED: the checker did not run in this browser. The commands below do the same."] });
    worker.postMessage(input);
  }).finally(stop);
  return { result, stop };
}

function connect(form: HTMLFormElement): void {
  const { check, file } = form.dataset;
  const fields = form.querySelector("fieldset");
  const output = form.querySelector<HTMLElement>(".check-output");
  if (!check || !file || !fields || !output) return;
  let stop = () => {};
  let turn = 0;
  const say = (verdict: string, lines: readonly string[]) => {
    output.dataset.verdict = verdict;
    output.textContent = lines.join("\n");
  };
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    stop();
    turn += 1;
    const mine = turn;
    const values = [...new FormData(form)].map(([name, value]) => [name, String(value)] as const);
    say("running", ["Running…"]);
    const job = run(file, readInput(check, values));
    stop = job.stop;
    void job.result.then((outcome) => { if (mine === turn) say(verdictOf(outcome), outcome.lines); });
  });
  // Changed boxes no longer match the answer below them.
  const clear = () => { stop(); turn += 1; say("", []); };
  form.addEventListener("input", clear);
  form.addEventListener("reset", clear);
  fields.disabled = false;
  for (const hint of form.querySelectorAll<HTMLElement>("[data-with-script]")) hint.hidden = false;
}

/** A link to a record opens it, also the second time. */
function open(hash: string): void {
  const target = document.getElementById(hash.slice(1));
  if (target instanceof HTMLDetailsElement) target.open = true;
}

/** Paper cannot be opened, so everything is while it prints. */
function openToPrint(): void {
  const closed = [...document.querySelectorAll<HTMLDetailsElement>("details:not([open])")];
  for (const item of closed) item.open = true;
  window.addEventListener("afterprint", () => { for (const item of closed) item.open = false; }, { once: true });
}

if (typeof document !== "undefined") {
  for (const form of document.querySelectorAll<HTMLFormElement>("form[data-check]")) connect(form);
  document.addEventListener("click", ({ target }) => {
    const link = target instanceof Element ? target.closest<HTMLAnchorElement>('a[href^="#"]') : null;
    if (link) open(link.hash);
  });
  window.addEventListener("hashchange", () => open(window.location.hash));
  window.addEventListener("beforeprint", openToPrint);
  open(window.location.hash);
}
