package transaction

import (
	"math/rand"
	"testing"

	"whatsupbot/internal/domain"
)

func TestDoSplitTransaction(t *testing.T) {
	members := []*domain.User{
		{ID: 1, Name: "chris"},
		{ID: 2, Name: "cookie"},
	}
	txs := []*domain.Transaction{
		{UserID: 2, Type: domain.Expense, Amount: 50000},
		{UserID: 2, Type: domain.Income, Amount: 999}, // income is ignored
	}

	got, err := doSplitTransaction(txs, members)
	if err != nil {
		t.Fatalf("doSplitTransaction: %v", err)
	}

	if got.Total != 50000 || got.Share != 25000 {
		t.Fatalf("total/share = %d/%d, want 50000/25000", got.Total, got.Share)
	}
	if got.MemberShares[0].Balance != -25000 || got.MemberShares[1].Balance != 25000 {
		t.Fatalf("balances = %+v, want chris -25000 and cookie +25000", got.MemberShares)
	}
	want := Settlement{From: "chris", To: "cookie", Amount: 25000}
	if len(got.Settlements) != 1 || got.Settlements[0] != want {
		t.Fatalf("settlements = %+v, want [%+v]", got.Settlements, want)
	}
}

func TestDoSplitTransactionUnevenTotal(t *testing.T) {
	members := []*domain.User{{ID: 1, Name: "a"}, {ID: 2, Name: "b"}, {ID: 3, Name: "c"}}
	txs := []*domain.Transaction{{UserID: 1, Type: domain.Expense, Amount: 100}}

	got, err := doSplitTransaction(txs, members)
	if err != nil {
		t.Fatalf("doSplitTransaction: %v", err)
	}

	// 100 / 3: one member pays 34, the others 33, and a receives everything back
	var paid int64
	for _, s := range got.Settlements {
		if s.To != "a" {
			t.Fatalf("unexpected settlement %+v", s)
		}
		paid += s.Amount
	}
	if paid != 100-34 {
		t.Fatalf("a gets back %d, want %d", paid, 100-34)
	}
}

func TestSettle(t *testing.T) {
	tests := []struct {
		name          string
		balances      []int64
		wantTransfers int
	}{
		{"everyone settled", []int64{0, 0, 0}, 0},
		{"one pays one", []int64{-10, 10}, 1},
		{"three people, one payer", []int64{-20, 10, 10}, 2},
		{"chain needs 2 not 3", []int64{-30, 10, 20}, 2},
		// a greedy pass would match -7 with 8 first and need 3 transfers;
		// splitting into {-5,5} and {-7,7} needs only 2
		{"independent pairs", []int64{-5, -7, 5, 7}, 2},
		{"pairs mixed with a settled member", []int64{-3, 0, 3, -4, 4}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := settle(tt.balances)
			assertSettles(t, tt.balances, got)
			if len(got) != tt.wantTransfers {
				t.Fatalf("got %d transfers %+v, want %d", len(got), got, tt.wantTransfers)
			}
		})
	}
}

// TestSettleIsMinimal compares settle against an independent brute force on
// random small groups.
func TestSettleIsMinimal(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for iter := 0; iter < 300; iter++ {
		n := 2 + rng.Intn(6)
		balances := make([]int64, n)
		var sum int64
		for i := 0; i < n-1; i++ {
			balances[i] = int64(rng.Intn(9) - 4)
			sum += balances[i]
		}
		balances[n-1] = -sum

		got := settle(balances)
		assertSettles(t, balances, got)
		if want := bruteForceMinTransfers(balances); len(got) != want {
			t.Fatalf("balances %v: got %d transfers %+v, want %d", balances, len(got), got, want)
		}
	}
}

func TestSettleLargeGroupFallsBackToGreedy(t *testing.T) {
	balances := make([]int64, maxExactSettleMembers+3)
	for i := range balances {
		balances[i] = int64(i + 1)
	}
	balances[0] = 0
	var sum int64
	for _, b := range balances {
		sum += b
	}
	balances[0] = -sum

	got := settle(balances)
	assertSettles(t, balances, got)
	if len(got) > len(balances)-1 {
		t.Fatalf("got %d transfers, want at most %d", len(got), len(balances)-1)
	}
}

func assertSettles(t *testing.T, balances []int64, transfers []transfer) {
	t.Helper()
	left := append([]int64(nil), balances...)
	for _, tr := range transfers {
		if tr.amount <= 0 || tr.from == tr.to {
			t.Fatalf("invalid transfer %+v", tr)
		}
		left[tr.from] += tr.amount
		left[tr.to] -= tr.amount
	}
	for i, b := range left {
		if b != 0 {
			t.Fatalf("member %d not settled (left %d) after %+v from %v", i, b, transfers, balances)
		}
	}
}

// bruteForceMinTransfers is the classic backtracking search for the fewest
// transfers that zero all balances.
func bruteForceMinTransfers(balances []int64) int {
	var b []int64
	for _, v := range balances {
		if v != 0 {
			b = append(b, v)
		}
	}

	var dfs func(start int) int
	dfs = func(start int) int {
		for start < len(b) && b[start] == 0 {
			start++
		}
		if start == len(b) {
			return 0
		}
		best := len(b)
		for i := start + 1; i < len(b); i++ {
			if b[i]*b[start] < 0 {
				b[i] += b[start]
				best = min(best, 1+dfs(start+1))
				b[i] -= b[start]
			}
		}
		return best
	}
	return dfs(0)
}
