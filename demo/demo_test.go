package main

import "testing"

func TestAccountGen(t *testing.T) {
	amount := 5
	got := accountGen(amount)

	if len(got) != amount {
		t.Fatalf("len(accountGen(%d)) = %d, want %d", amount, len(got), amount)
	}

	for i, acc := range got {
		if acc.Account_Id != i {
			t.Errorf("got[%d].ID = %d, want %d", i, acc.Account_Id, i)
		}
		if acc.Balance < 500 || acc.Balance >= 1000 {
			t.Errorf("got[%d].Balance = %d, want value in [500, 999]", i, acc.Balance)
		}
	}
}
