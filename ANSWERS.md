# Answers

## Q1 — Validation Order: Frozen Wallet, `Withdraw(-50)`

**Version A returns:** `ErrWalletFrozen`
**Version B returns:** `ErrInvalidAmount`

**Which is correct: Version B.**

**Reasoning:**

Input validation should always run before state checks. The reason is conceptual and practical:

- `amount <= 0` is a **caller error** — the caller passed a nonsensical value. This is independent of any wallet state. A frozen wallet, an active wallet, even a hypothetical wallet that does not exist yet — none of them should accept a negative withdrawal. Catching this first gives the caller accurate, actionable feedback.

- `StatusFrozen` is a **state constraint** that only applies once the input is known to be valid. Returning `ErrWalletFrozen` for `-50` is misleading: it implies the operation *would have succeeded* on an active wallet, which is false.

- From a testing and reasoning perspective, validating inputs first makes each check independent. Version A conflates two unrelated concerns and makes the frozen-state check silently skip input validation.

**Rule of thumb:** validate what the caller controls (inputs) before checking what the system controls (state).

---

## Q2 — `InsufficientBalanceError`: `Required` Field Semantics

**`Required` should be `150` — the requested amount.**

| Choice | Error message example |
|---|---|
| `Required = 150` (requested) | "insufficient balance: need 150 cents, have 100 cents" |
| `Required = 50` (deficit) | "insufficient balance: short by 50 cents, have 100 cents" |

**Why `150` is better UX:**

The user asked to withdraw 150. They need to know whether their request is achievable at all — and if so, how much they can actually withdraw. Showing the requested amount alongside the available balance gives them everything they need in one glance:

> "You asked for 150, you have 100."

The deficit (`50`) is a derived value the caller can compute trivially (`Required - Available`). It answers a less useful question ("how far off am I?") rather than the primary question ("what did I ask for, and what do I have?").

Showing the full requested amount also makes logs and error traces easier to correlate with the original operation.

---

## Q3 — Why Domain Errors Should Not Be Wrapped in the Usecase Layer

Wrapping a domain error with `fmt.Errorf("failed to withdraw: %w", err)` in the usecase layer breaks the contract the domain established.

**1. It obscures error identity for callers above the usecase.**

Any HTTP handler, gRPC adapter, or CLI that calls the usecase and wants to distinguish `ErrInsufficientBalance` from `ErrWalletFrozen` must now call `errors.Is` or `errors.As` through the wrapper. While `%w` does preserve the chain, every extra wrapping layer is an implicit contract that callers must know about and depend on. More importantly, wrapping often happens inconsistently — sometimes with `%w`, sometimes with `%v` — which silently breaks `errors.Is` checks at the delivery layer with no compile-time warning.

**2. Domain errors are already self-describing.**

`InsufficientBalanceError{Required: 150, Available: 100}` already carries context. Prepending "failed to withdraw:" adds noise without adding information that the error does not already contain.

**3. It couples the usecase to the delivery layer's error-handling strategy.**

Adding wrapper messages like "failed to process payment" is a presentation concern. The usecase layer's job is to orchestrate domain logic and return domain errors faithfully. Deciding how to phrase errors for a user is the delivery layer's responsibility.

**The correct approach:**

Return domain errors as-is from the usecase. Let the delivery layer (HTTP handler, gRPC interceptor) map them to the appropriate response code and user-facing message:

```go
// usecase — return the domain error directly
func (uc *WalletUsecase) Withdraw(walletID string, amount int64) error {
    w, err := uc.repo.FindByID(walletID)
    if err != nil {
        return err // infrastructure error — also returned as-is or wrapped with context
    }
    return w.Withdraw(amount) // domain error returned unchanged
}

// HTTP handler — maps domain errors to HTTP responses
switch {
case errors.Is(err, wallet.ErrInsufficientBalance):
    http.Error(w, "insufficient funds", http.StatusUnprocessableEntity)
case errors.Is(err, wallet.ErrWalletFrozen):
    http.Error(w, "account is frozen", http.StatusForbidden)
}
```
