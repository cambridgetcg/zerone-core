import Mathlib

/-!
# The restricted repair: statement only

This file states the result of section 1 ("Result") of the restricted-repair v0.1 NOTE.md
(SHA-256 84b3720069e9741a425e9285a49857c18295f188bb60411ce4b188845c7ee771).
The proof is left open.

Encoding choices, each explained again at its definition:
* weak convergence `z_i ⇀ z` is convergence in Mathlib's weak topology `WeakSpace ℝ H`;
* an operator `B : H ⇉ H` is a relation, written as a map `H → Set H`, and "maximal monotone"
  uses Mathlib's `Maximal` for inclusion of graphs;
* each resolvent `R_k` is a given map `H → H` with the defining property of `(I + h_k B_k)⁻¹`;
* `p = P_Θ y` is written as "p is a point of Θ nearest to y".
-/

open Filter Topology
open scoped InnerProductSpace NNReal

noncomputable section

namespace RestrictedRepair

variable {H : Type*} [NormedAddCommGroup H] [InnerProductSpace ℝ H]

/-- Weak convergence `z_i ⇀ x`: convergence in Mathlib's weak topology on `H`, the coarsest
topology making every continuous linear functional continuous. In a Hilbert space this means
`⟪z_i, y⟫ → ⟪x, y⟫` for every `y`. -/
def WeakTendsto (z : ℕ → H) (x : H) : Prop :=
  Tendsto (fun i => toWeakSpace ℝ H (z i)) atTop (𝓝 (toWeakSpace ℝ H x))

/-- `I - T` is demiclosed at zero: `z_i ⇀ x` and `z_i - T z_i → 0` imply `T x = x`. -/
def DemiclosedAtZero (T : H → H) : Prop :=
  ∀ (z : ℕ → H) (x : H), WeakTendsto z x →
    Tendsto (fun i => z i - T (z i)) atTop (𝓝 0) → T x = x

/-- The demimetric inequality of the NOTE for `Q_j` with constant `φ_j`:
`φ ⟪x - p, x - Q x⟫ ≥ ‖x - Q x‖²` for every `x` and every fixed point `p` of `Q`. -/
def IsDemimetric (φ : ℝ) (Q : H → H) : Prop :=
  ∀ x p, p ∈ Function.fixedPoints Q → φ * ⟪x - p, x - Q x⟫_ℝ ≥ ‖x - Q x‖ ^ 2

/-- A set-valued operator `B : H ⇉ H`, written as a map `H → Set H`, is monotone:
`⟪x - y, u - v⟫ ≥ 0` whenever `u ∈ B x` and `v ∈ B y`. -/
def IsMonotoneOperator (B : H → Set H) : Prop :=
  ∀ x y u v, u ∈ B x → v ∈ B y → 0 ≤ ⟪x - y, u - v⟫_ℝ

/-- `B` is maximal monotone: it is monotone, and no monotone operator has a strictly larger
graph. `Maximal` is Mathlib's definition; the order on `H → Set H` is pointwise inclusion,
`B ≤ B'` exactly when `B x ⊆ B' x` for every `x`. -/
def IsMaximalMonotone (B : H → Set H) : Prop :=
  Maximal IsMonotoneOperator B

/-- `J` is the resolvent `(I + h B)⁻¹`, defined at every point: for every `x` there is
`u ∈ B (J x)` with `J x + h u = x`, that is, `x ∈ (I + h B) (J x)`.

For monotone `B` and `h > 0` at most one map has this property, and if one exists, `B` is
maximal monotone. Conversely, for maximal monotone `B` on a real Hilbert space one exists by
Minty's theorem, which this Mathlib version does not have. So the statement takes each `R_k` as
a given map with this property; by Minty's theorem this excludes no case of the NOTE, whose
`R_k` is "the everywhere-defined firm resolvent". -/
def IsResolvent (h : ℝ) (B : H → Set H) (J : H → H) : Prop :=
  ∀ x, ∃ u ∈ B (J x), J x + h • u = x

/-- `p` is the metric projection of `y` onto `C`: a point of `C` nearest to `y`. For a nonempty
closed convex `C` in a Hilbert space this point exists and is unique, so it is `P_C y`. -/
def IsMetricProjection (C : Set H) (y p : H) : Prop :=
  p ∈ C ∧ ∀ c ∈ C, ‖y - p‖ ≤ ‖y - c‖

/-- The common solution set `Θ = ⋂_j Fix Q_j ∩ ⋂_k B_k⁻¹(0)`. -/
def Θ {m s : ℕ} (Q : Fin m → H → H) (B : Fin s → H → Set H) : Set H :=
  (⋂ j, Function.fixedPoints (Q j)) ∩ ⋂ k, {x | (0 : H) ∈ B k x}

/-- `V_j = (1 - b) I + b Q_j`. -/
def V (b : ℝ) (Qj : H → H) (x : H) : H :=
  (1 - b) • x + b • Qj x

/-- `Z = ∑_j w_j V_j`. -/
def Z {m : ℕ} (w : Fin m → ℝ) (b : ℝ) (Q : Fin m → H → H) (x : H) : H :=
  ∑ j, w j • V b (Q j) x

/-- `R = R_s ⋯ R_1`, so `R_1` is applied first. The Lean index `k : Fin s` stands for the
NOTE's `k + 1`. In the NOTE's prefixes, `y_0 = x`, `y_k = R_k y_{k-1}` and `R x = y_s`.
When `s = 0` this is the identity. -/
def R {s : ℕ} (Rk : Fin s → H → H) (x : H) : H :=
  Fin.foldl s (fun y k => Rk k y) x

/-- `U x = Z γ`, where `β = R x` and `γ = (1 - λ) β + λ Z β`. The NOTE's `λ` is `lam` here,
because `λ` is a keyword in Lean. -/
def U {m s : ℕ} (w : Fin m → ℝ) (b : ℝ) (Q : Fin m → H → H) (Rk : Fin s → H → H) (lam : ℝ)
    (x : H) : H :=
  let β := R Rk x
  let γ := (1 - lam) • β + lam • Z w b Q β
  Z w b Q γ

/-- `S x = (1 - ρ) x + ρ U x`. -/
def S {m s : ℕ} (w : Fin m → ℝ) (b : ℝ) (Q : Fin m → H → H) (Rk : Fin s → H → H) (lam ρ : ℝ)
    (x : H) : H :=
  (1 - ρ) • x + ρ • U w b Q Rk lam x

/-- The step `δ_n = 1/(n+1)`. -/
def δ (n : ℕ) : ℝ :=
  1 / ((n : ℝ) + 1)

/-- Section 1 of the NOTE, "Result". The hypotheses follow the NOTE's section 1 in order.
The NOTE's indices `1 ≤ j ≤ m` and `1 ≤ k ≤ s` are `j : Fin m` and `k : Fin s`.
The family of `B_k` may be empty (`s = 0`, then `R = I`); the family of `Q_j` cannot be empty,
because the weights sum to one. -/
theorem restricted_repair
    -- `H` is a real Hilbert space.
    [CompleteSpace H]
    -- The fixed finite families `Q_j : H → H` and `B_k : H ⇉ H`, each `B_k` maximal monotone.
    {m s : ℕ} (Q : Fin m → H → H) (B : Fin s → H → Set H)
    (hB : ∀ k, IsMaximalMonotone (B k))
    -- The demimetric inequality for `Q_j`, with `φ_j > 0`.
    (φ : Fin m → ℝ) (hφ : ∀ j, 0 < φ j) (hQ : ∀ j, IsDemimetric (φ j) (Q j))
    -- Each `I - Q_j` is demiclosed at zero.
    (hQdc : ∀ j, DemiclosedAtZero (Q j))
    -- `Θ` is nonempty.
    (hΘ : (Θ Q B).Nonempty)
    -- Positive weights `w_j` with `∑_j w_j = 1`.
    (w : Fin m → ℝ) (hw : ∀ j, 0 < w j) (hw1 : ∑ j, w j = 1)
    -- `b > 0` and `b φ_j ≤ 2` for every `j`.
    (b : ℝ) (hb : 0 < b) (hbφ : ∀ j, b * φ j ≤ 2)
    -- `0 < λ < 1` and `0 < ρ < 1`.
    (lam : ℝ) (hlam : 0 < lam ∧ lam < 1)
    (ρ : ℝ) (hρ : 0 < ρ ∧ ρ < 1)
    -- `h_k > 0`, and `R_k = (I + h_k B_k)⁻¹`.
    (h : Fin s → ℝ) (hh : ∀ k, 0 < h k)
    (Rk : Fin s → H → H) (hR : ∀ k, IsResolvent (h k) (B k) (Rk k))
    -- `g` is a contraction with Lipschitz bound `0 ≤ κ < 1` (Mathlib's `ContractingWith`).
    (g : H → H) (κ : ℝ≥0) (hg : ContractingWith κ g)
    -- For `n ≥ 1`: `α_n = x_n + e_n` with `‖e_n‖ ≤ δ_n²`, and
    -- `x_{n+1} = δ_n g(x_n) + (1 - δ_n) S α_n`. The points `x_0` and `x_1` are arbitrary.
    (x e : ℕ → H) (he : ∀ n ≥ 1, ‖e n‖ ≤ δ n ^ 2)
    (hx : ∀ n ≥ 1, x (n + 1) = δ n • g (x n) + (1 - δ n) • S w b Q Rk lam ρ (x n + e n)) :
    -- `Θ` is closed and convex.
    (IsClosed (Θ Q B) ∧ Convex ℝ (Θ Q B)) ∧
    -- `Fix U = Θ` and `Fix S = Θ`.
    (Function.fixedPoints (U w b Q Rk lam) = Θ Q B ∧
      Function.fixedPoints (S w b Q Rk lam ρ) = Θ Q B) ∧
    -- `I - S` is demiclosed at zero.
    DemiclosedAtZero (S w b Q Rk lam ρ) ∧
    -- The iterates converge in norm to the unique point `p` with `p = P_Θ g(p)`.
    (∃ p, IsMetricProjection (Θ Q B) (g p) p ∧
      (∀ q, IsMetricProjection (Θ Q B) (g q) q → q = p) ∧
      Tendsto x atTop (𝓝 p)) := by
  sorry

end RestrictedRepair
