package bank

import (
	"math"
	"testing"
)

func TestHistory(t *testing.T) {
	a := BankAccount{}
	for _, amount := range []float64{0, -5, math.NaN(), math.Inf(1)} {
		if a.Deposit(amount) == nil || a.Withdraw(amount) == nil {
			t.Fatalf("accepted %v", amount)
		}
	}
	if err := a.Deposit(100); err != nil {
		t.Fatal(err)
	}
	if a.GetBalance() != 100 {
		t.Fatalf("after deposit: got %.2f, want 100.00", a.GetBalance())
	}
	if a.Withdraw(101) == nil {
		t.Fatal("overdraft accepted")
	}
	if err := a.Withdraw(40); err != nil {
		t.Fatal(err)
	}
	if a.GetBalance() != 60 || len(a.Transactions) != 2 || a.Transactions[0] != (Transaction{"Deposit", 100, 100}) || a.Transactions[1] != (Transaction{"Withdrawal", 40, 60}) {
		t.Fatalf("wrong account state: %+v", a)
	}
	if a.Withdraw(60) != nil || a.GetBalance() != 0 {
		t.Fatal("full withdrawal failed")
	}
}
