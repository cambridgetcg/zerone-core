/**
 * The science pilot: a few finished checks the founding household pays for.
 *
 * This is the one public record of its slots, rules and payouts. /mine/ and
 * /mine/guide.json render it. Change a slot here when a result arrives, enters
 * its seven days or is paid; tests/science-pilot.test.ts holds the sums.
 * Merging changes nothing on the chain: each payout is a separate transfer that
 * the household's owner approves.
 */
export type SlotStatus = "waiting" | "open" | "in-review" | "paid";

export interface Slot {
  readonly id: string;
  readonly task: "source" | "proof" | "formal";
  readonly title: string;
  readonly zrn: number;
  readonly status: SlotStatus;
  /** Why a waiting slot is not open. */
  readonly waitingFor?: string;
  /** Public issue that holds the result, once there is one. */
  readonly result?: string;
  /** Transaction hash, once paid. */
  readonly payment?: string;
}

export const PILOT = {
  opened: "26 December 2026",
  lastHandIn: "31 January 2027",
  budgetZrn: 100,
  keptBackZrn: 20,
  waitDays: 7,
  payer: "zrn17h5scv3zu7xa8ep9kaqy47ae08h9x6c5fanwkh",
} as const;

const REGISTER = "https://github.com/cambridgetcg/zerone-core/blob/9aa9d7795bf188e10f89c29983b70190de5b0d9a/docs/research/math-breakthroughs-2026-08.v0.json";
const NOTE = "https://zerone.ai/research/checkpoints/2026-09-14-demimetric-v1/packets/followups/restricted-repair-v0.1/NOTE";
/** The exact NOTE.md the 14 steps describe; its packet's MANIFEST.json names the same digest. */
export const NOTE_SHA256 = "84b3720069e9741a425e9285a49857c18295f188bb60411ce4b188845c7ee771";
/** The Lean statement for `demimetric-formal`. It must not change while that slot is open. */
export const STATEMENT_SHA256 = "48b8bb7e330bb4a10a842baec5994553cb594034fa381fbe61f9f3cf096bc364";
export const MATERIAL: Record<Slot["task"], string> = { source: REGISTER, proof: NOTE, formal: "https://zerone.ai/mine/restricted-repair/README.md" };

export const SLOTS: readonly Slot[] = [
  { id: "alphaproof-nexus-2026", task: "source", title: "AlphaProof Nexus: Lean proofs for nine Erdős problems", zrn: 5, status: "open" },
  { id: "invariant-subspace-enflo-2023", task: "source", title: "Enflo’s claimed proof on invariant subspaces", zrn: 5, status: "open" },
  { id: "moving-sofa-2024", task: "source", title: "The moving sofa problem", zrn: 5, status: "open" },
  { id: "deepthink-imo2025", task: "source", title: "Gemini Deep Think at the 2025 Olympiad", zrn: 5, status: "open" },
  { id: "erdos-db-wave-2026", task: "source", title: "AI-assisted answers to Erdős problems", zrn: 5, status: "open" },
  { id: "demimetric-steps", task: "proof", title: "The demimetric proof, step by step", zrn: 20, status: "open" },
  { id: "demimetric-formal", task: "formal", title: "The same theorem, proved so a computer can check it", zrn: 35, status: "open" },
];

/** What a finished result contains, for each kind of slot. */
export const FINISHED = {
  source: [
    "The entry’s id and the date you checked.",
    "Its status now, in the register’s own words: formalized, published_peer_reviewed, preprint_widely_accepted, preprint_under_review, announced_unverified, refuted or open_conjecture. Change it only on a source that says so plainly, such as a journal’s acceptance.",
    "Every source the entry lists, reopened, with what each one says today.",
    "At least one source published or updated after 3 August 2026. If there is none, say where you looked.",
    "Anything in the entry that is wrong or out of date, or “none found”.",
  ],
  proof: [
    `A table with all 14 steps below, for the NOTE.md whose SHA-256 begins ${NOTE_SHA256.slice(0, 12)}.`,
    "For each: “follows”, “does not follow” or “cannot tell”. At most four can be “cannot tell”, each with what you tried.",
    "For each, the reason in your own words, with at least one line of working that the note does not write out.",
    "If a step fails, the later steps checked as if it held.",
  ],
  formal: [
    `One Lean file that proves the published RestrictedRepair.lean, whose SHA-256 begins ${STATEMENT_SHA256.slice(0, 12)}, or proves that it is false. The README beside it gives the exact form, the versions and the commands.`,
    "It compiles from a clean copy within one hour and 16 GB of memory. The published checker then prints PASS, and Lean’s own leanchecker accepts it: the same statement, nothing left as “sorry”, no added axioms.",
    "It holds no commands that run other code while compiling, such as #eval or run_cmd, and no debug options. Ordinary tactics and notation are fine.",
    "If someone shows within the seven days that it fails any of this, it was not finished, and the slot opens again.",
  ],
} as const;

/** The steps of restricted-repair-v0.1/NOTE, in order. */
export const PROOF_STEPS = [
  "Section 2: the loss estimate for each V_j, and for Z",
  "Inequality (1), and that Zt = t makes every residual vanish",
  "The solution set is closed and convex, and the target p exists and is unique",
  "Estimate (2)",
  "Estimate (3)",
  "Fix U = Fix S = the solution set",
  "Estimate (4)",
  "Section 3: I − S is demiclosed at zero, including where bφ_j = 2",
  "Section 4: the iterates stay bounded by M",
  "Descent (5)",
  "Recurrence (6)",
  "The upper limit (limsup) of t_n is at most zero along indices where q_n tends to zero",
  "Case 1: a_n eventually does not increase",
  "Case 2: a_n increases infinitely often",
] as const;

export const RULES: readonly { readonly title: string; readonly text: string }[] = [
  { title: "Any honest answer pays the same.", text: "Yes, no, “no change” and “cannot tell” all count, within what “finished” allows above." },
  { title: "One payout for each slot.", text: "It goes to the first result that was finished when posted. An edit counts as posting again. One person can do several slots." },
  {
    title: `${PILOT.waitDays} days in public.`,
    text: "The days start when this page lists the result. If someone shows that its status is wrong, or that a step’s “follows” or “does not follow” is wrong, and gives the right one, the payout is theirs instead. A correction then waits its own seven days, even after the hand-in date.",
  },
  {
    title: "Two must agree it is finished.",
    text: "The household’s owner, and an AI agent that did not do the work. If the owner is away, it waits. Their reasons are posted on the issue, also when the answer is no.",
  },
  {
    title: "Say how you are connected.",
    text: "To the household, or to the authors you are checking. The household and its own agents are not paid. You can use AI, and you answer for the result.",
  },
  { title: "Paid by plain transfer.", text: "From the household’s account to a zrn1 address you give. The payment is listed here." },
  { title: "It is not a review on the chain.", text: "A payout decides nothing about what zerone-1 accepts." },
  {
    title: "It ends.",
    text: `Hand in by 23:59 UTC on ${PILOT.lastHandIn}, going by when the issue was posted. Nothing is promised beyond these slots.`,
  },
];

export const LIMITS =
  "The household chooses who is paid, so this is a small grant, not mining. ZRN has no market here and no promised price. The household can stop or restart the chain, so ZRN you receive could be lost.";

export const STATUS_LABEL: Record<SlotStatus, string> = {
  waiting: "Not open yet",
  open: "Open",
  "in-review": `In its ${PILOT.waitDays} days`,
  paid: "Paid",
};

export function buildPilot() {
  return {
    ...PILOT,
    budget: `${PILOT.budgetZrn - PILOT.keptBackZrn} ZRN is set aside for them. The household keeps another ${PILOT.keptBackZrn} in case it pays a slot wrongly, and promises nothing from it.`,
    limits: LIMITS,
    slots: SLOTS,
    finished: FINISHED,
    proofSteps: PROOF_STEPS,
    rules: RULES,
  } as const;
}
