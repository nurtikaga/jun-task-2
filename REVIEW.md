# Bug Review: `errors.Is` Always Returns False

## Why `errors.Is` Returns False

The root cause is a **value identity mismatch**.

`errors.Is(err, target)` checks whether `err` (or any error in its chain) is equal to `target`. For a custom struct error type, equality is determined by Go's default `==` operator — which for structs means **all fields must be identical**.

In the buggy code:

```go
// Sentinel declared once, globally
var ErrInsufficientBalance = WalletError{Code: "E001", Message: "insufficient balance"}

// Withdraw returns a brand-new WalletError with a *different* Message field
return WalletError{
    Code:    "E001",
    Message: fmt.Sprintf("need %d, have %d", amount, w.balance), // different!
}
```

The returned error has `Message: "need 500, have 100"`, while `ErrInsufficientBalance` has `Message: "insufficient balance"`. Since their `Message` fields differ, `==` returns `false`, and `errors.Is` therefore returns `false`.

`errors.Is` would only return `true` if:
1. The two values are `==` (all fields identical), OR
2. The error type implements an `Is(target error) bool` method that explicitly returns `true`, OR
3. The error implements `Unwrap()` and the unwrapped error matches.

None of those conditions are met in the buggy version.

---

## The Exact Fix

There are two clean approaches. **Option B** (sentinel + structured error) is recommended because it satisfies both `errors.Is` and `errors.As`.

### Option A — Add an `Is` method to `WalletError`

Add a method that compares only the `Code` field:

```go
func (e WalletError) Is(target error) bool {
    var t WalletError
    if errors.As(target, &t) {
        return e.Code == t.Code
    }
    return false
}
```

This makes `errors.Is` use code-based equality instead of full struct equality. Simple, but callers cannot retrieve `Required`/`Available` context via `errors.As`.

---

### Option B — Sentinel + structured error with `Unwrap()` ✅ Recommended

Keep the sentinel as a plain `errors.New` value, and introduce a separate structured error that wraps it:

```go
// errors.go
var ErrInsufficientBalance = errors.New("insufficient balance")

type InsufficientBalanceError struct {
    Required  int64
    Available int64
}

func (e *InsufficientBalanceError) Error() string {
    return fmt.Sprintf("insufficient balance: need %d cents, have %d cents", e.Required, e.Available)
}

// Unwrap lets errors.Is walk the chain and find ErrInsufficientBalance.
func (e *InsufficientBalanceError) Unwrap() error {
    return ErrInsufficientBalance
}

// wallet.go
func (w *Wallet) Withdraw(amount int64) error {
    if w.balance < amount {
        return &InsufficientBalanceError{
            Required:  amount,
            Available: w.balance,
        }
    }
    w.balance -= amount
    return nil
}
```

Now both checks work:

```go
errors.Is(err, ErrInsufficientBalance) // true — via Unwrap chain
errors.As(err, &insuf)                 // true — retrieves Required/Available context
```
