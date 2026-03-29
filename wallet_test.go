package wallet

import (
	"errors"
	"testing"
)

func TestDeposit_Success(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	if err := w.Deposit(50); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w.Balance() != 150 {
		t.Fatalf("expected balance 150, got %d", w.Balance())
	}
}

func TestDeposit_InvalidAmount_Zero(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	err := w.Deposit(0)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestDeposit_InvalidAmount_Negative(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	err := w.Deposit(-10)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestDeposit_FrozenWallet(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	_ = w.Freeze()
	err := w.Deposit(50)
	if !errors.Is(err, ErrWalletFrozen) {
		t.Fatalf("expected ErrWalletFrozen, got %v", err)
	}
}

func TestDeposit_FrozenWallet_InvalidAmount_InputValidationFirst(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	_ = w.Freeze()
	err := w.Deposit(-1)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount (input check before state check), got %v", err)
	}
}

func TestWithdraw_Success(t *testing.T) {
	w := NewWallet("w1", "owner1", 200)
	if err := w.Withdraw(100); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w.Balance() != 100 {
		t.Fatalf("expected balance 100, got %d", w.Balance())
	}
}

func TestWithdraw_InsufficientBalance_ErrorsIs(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	err := w.Withdraw(500)
	if !errors.Is(err, ErrInsufficientBalance) {
		t.Fatalf("expected ErrInsufficientBalance via errors.Is, got %v", err)
	}
}

func TestWithdraw_InsufficientBalance_ErrorsAs(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	err := w.Withdraw(500)

	var insuf *InsufficientBalanceError
	if !errors.As(err, &insuf) {
		t.Fatalf("expected *InsufficientBalanceError via errors.As, got %v", err)
	}
	if insuf.Required != 500 {
		t.Errorf("expected Required=500, got %d", insuf.Required)
	}
	if insuf.Available != 100 {
		t.Errorf("expected Available=100, got %d", insuf.Available)
	}
}

func TestWithdraw_InvalidAmount_Zero(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	err := w.Withdraw(0)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestWithdraw_InvalidAmount_Negative(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	err := w.Withdraw(-50)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestWithdraw_FrozenWallet(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	_ = w.Freeze()
	err := w.Withdraw(50)
	if !errors.Is(err, ErrWalletFrozen) {
		t.Fatalf("expected ErrWalletFrozen, got %v", err)
	}
}

func TestWithdraw_FrozenWallet_InvalidAmount_InputValidationFirst(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	_ = w.Freeze()
	err := w.Withdraw(-50)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount (input check before state check), got %v", err)
	}
}

func TestWithdraw_ExactBalance(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	if err := w.Withdraw(100); err != nil {
		t.Fatalf("unexpected error withdrawing exact balance: %v", err)
	}
	if w.Balance() != 0 {
		t.Fatalf("expected balance 0, got %d", w.Balance())
	}
}

func TestFreeze_Success(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	if err := w.Freeze(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w.Status() != StatusFrozen {
		t.Fatalf("expected StatusFrozen, got %s", w.Status())
	}
}

func TestFreeze_AlreadyFrozen(t *testing.T) {
	w := NewWallet("w1", "owner1", 100)
	_ = w.Freeze()
	err := w.Freeze()
	if !errors.Is(err, ErrWalletFrozen) {
		t.Fatalf("expected ErrWalletFrozen when freezing an already-frozen wallet, got %v", err)
	}
}
