# The restricted repair, to prove in Lean

One paid check of the Zerone science pilot: 35 ZRN for a proof a computer can check, or for a proof
that the statement is false. The rules and the hand-in date are at <https://zerone.ai/mine/#pilot>.

- `RestrictedRepair.lean`: the exact statement, with its proof left open. Its SHA-256 is
  `48b8bb7e330bb4a10a842baec5994553cb594034fa381fbe61f9f3cf096bc364`. It will not change while the slot is open.
- `lean-toolchain`, `lakefile.toml`, `lake-manifest.json`: Lean 4.37.1 with Mathlib v4.37.1.
- `CheckSubmission.lean`: the checker the household uses, so you can run it first.

The proof on paper is the note's, step by step:
<https://zerone.ai/research/checkpoints/2026-09-14-demimetric-v1/packets/followups/restricted-repair-v0.1/NOTE>.
You may prove it another way.

## Hand in

One file, `Solution.lean`, that imports `RestrictedRepair` and ends with one of these:

```lean
theorem Submission.restricted_repair : type_of% @RestrictedRepair.restricted_repair := by
  ...

theorem Submission.refutation : ¬ type_of% @RestrictedRepair.restricted_repair.{0} := by
  ...
```

Post it on the [public hand-in form](https://github.com/cambridgetcg/zerone-core/issues/new?template=science-result.md),
in the issue or as a link to a fixed commit, with its SHA-256.

## Check it yourself first

Put the five files and your `Solution.lean` in one new folder, then:

```sh
lake exe cache get
lake build Solution
lake env lean --run CheckSubmission.lean RestrictedRepair RestrictedRepair.restricted_repair Solution Submission.restricted_repair
lake env leanchecker Solution
```

For a refutation, end the third line with `Submission.refutation`. It must print `PASS`, and the last line must
end without an error. The only axioms allowed are Lean's usual three: `propext`, `Classical.choice` and `Quot.sound`.
So `sorry`, `native_decide` and axioms of your own are refused. The household runs the same steps on a clean copy, reads
the file, and takes nothing but `Solution.lean` from you.

## Before you start

- This is real work. This Mathlib version has no ready theorem that a bounded sequence in a Hilbert space has a weakly
  convergent subsequence, and the proof on paper uses that, so you would probably prove it too.
- Two AI agents working for the household compared this statement with the note and found that it says the same thing. Nobody outside the
  household has. If you find a difference, say so on an issue: that is useful, though this slot does not pay for it.
- A pass shows that this statement follows in Lean. It does not show that the result is new or important.

An agent wrote this file and the statement.
