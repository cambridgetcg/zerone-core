import Lean
/-!
The checker the household uses, so you can run it first. After `lake build Solution`, run
  lake env lean --run CheckSubmission.lean RestrictedRepair RestrictedRepair.restricted_repair Solution Submission.restricted_repair
(for a refutation, end with Submission.refutation instead).
It loads both compiled modules as data. A submission runs its own code while it compiles, so check
one you did not write in a separate, untouched copy, as the household does. It checks that the
solution is a theorem whose type is the statement's type, or its negation at universe level 0, and
walks the solution's proof term itself to list every axiom it reaches (it does not use the axiom
lists stored in the .olean). Kernel re-checking is a separate step (`leanchecker`).
-/
open Lean

partial def walk (env : Environment) (c : Name) : StateT (NameSet × NameSet) IO Unit := do
  let (seen, _) ← get
  if seen.contains c then return
  modify fun (s, a) => (s.insert c, a)
  let some ci := env.find? c | throw <| IO.userError s!"unknown constant {c}"
  if ci matches .axiomInfo _ then modify fun (s, a) => (s, a.insert c)
  let mut cs := ci.type.getUsedConstants
  if let some v := ci.value? (allowOpaque := true) then cs := cs ++ v.getUsedConstants
  if let .inductInfo v := ci then cs := cs ++ v.ctors.toArray
  for d in cs do walk env d

def allowed : List Name := [``propext, ``Classical.choice, ``Quot.sound]

def main (args : List String) : IO UInt32 := do
  let [stmtMod, stmtName, solMod, solName] := args
    | IO.eprintln "usage: <StatementModule> <statementName> <SolutionModule> <solutionName>"; return 2
  initSearchPath (← findSysroot)
  let env ← importModules #[{ module := stmtMod.toName }, { module := solMod.toName }] {}
  let some orig := env.find? stmtName.toName | IO.eprintln s!"FAIL: no {stmtName}"; return 1
  let some sol := env.find? solName.toName | IO.eprintln s!"FAIL: no {solName}"; return 1
  let mut ok := true
  unless sol.isTheorem do
    IO.eprintln s!"FAIL: {solName} is not a theorem"; ok := false
  if let .app (.const ``Not _) claim := sol.type then
    -- A refutation: the statement is false for spaces in `Type`.
    unless sol.levelParams.isEmpty &&
        claim == orig.type.instantiateLevelParams orig.levelParams (orig.levelParams.map fun _ => .zero) do
      IO.eprintln s!"FAIL: {solName} does not refute the statement"; ok := false
  else if sol.levelParams.length != orig.levelParams.length then
    IO.eprintln "FAIL: universe parameters differ"; ok := false
  else
    let solTy := sol.type.instantiateLevelParams sol.levelParams (orig.levelParams.map .param)
    unless solTy == orig.type do
      IO.eprintln s!"FAIL: the type of {solName} is not the statement's type"; ok := false
  let ((), (_, axs)) ← (walk env solName.toName).run ({}, {})
  let axs := axs.toList
  IO.println s!"axioms reached: {axs}"
  for a in axs do
    unless allowed.contains a do
      IO.eprintln s!"FAIL: uses axiom {a}"; ok := false
  if ok then IO.println "PASS: statement matches, standard axioms only"; return 0
  else return 1
