package settlement

import (
	"math/rand"
	"testing"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

func day(d int) *time.Time {
	date := time.Date(2026, 12, d, 0, 0, 0, 0, util.Jakarta)
	return &date
}

func member(id int64, splitFrom *time.Time) *domain.GroupMember {
	return &domain.GroupMember{User: &domain.User{ID: id}, SplitFrom: splitFrom}
}

func expense(userID, amount int64, d int) *domain.Transaction {
	return &domain.Transaction{UserID: userID, Type: domain.Expense, Amount: amount, TransactionDate: *day(d)}
}

func paid(from, to, amount int64) *domain.Settlement {
	return &domain.Settlement{FromUserID: from, ToUserID: to, Amount: amount}
}

func TestCalculate(t *testing.T) {
	two := []*domain.GroupMember{member(1, nil), member(2, nil)}
	three := []*domain.GroupMember{member(1, nil), member(2, nil), member(3, nil)}

	// late on the 9th in UTC is already the 10th in Jakarta
	lateNight := expense(1, 30, 10)
	lateNight.TransactionDate = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		members       []*domain.GroupMember
		expenses      []*domain.Transaction
		settlements   []*domain.Settlement
		want          []int64
		wantTransfers int
	}{
		{name: "nothing yet", members: two, want: []int64{0, 0}},
		{name: "two members", members: two, expenses: []*domain.Transaction{expense(2, 50000, 1)}, want: []int64{-25000, 25000}, wantTransfers: 1},
		{name: "the payer absorbs the remainder", members: three, expenses: []*domain.Transaction{expense(1, 100, 1)}, want: []int64{66, -33, -33}, wantTransfers: 2},
		{name: "part paid", members: two, expenses: []*domain.Transaction{expense(2, 50000, 1)}, settlements: []*domain.Settlement{paid(1, 2, 10000)}, want: []int64{-15000, 15000}, wantTransfers: 1},
		{name: "fully paid", members: two, expenses: []*domain.Transaction{expense(2, 50000, 1)}, settlements: []*domain.Settlement{paid(1, 2, 25000)}, want: []int64{0, 0}},
		{name: "paid too much", members: two, expenses: []*domain.Transaction{expense(2, 50000, 1)}, settlements: []*domain.Settlement{paid(1, 2, 30000)}, want: []int64{5000, -5000}, wantTransfers: 1},
		{
			name:          "a late joiner shares from the day they joined",
			members:       []*domain.GroupMember{member(1, nil), member(2, nil), member(3, day(10))},
			expenses:      []*domain.Transaction{expense(1, 100, 9), lateNight},
			want:          []int64{50 + 20, -50 - 10, -10},
			wantTransfers: 2,
		},
		{name: "a payer who joined later still shares", members: []*domain.GroupMember{member(1, nil), member(2, day(10))}, expenses: []*domain.Transaction{expense(2, 100, 5)}, want: []int64{-50, 50}, wantTransfers: 1},
		{name: "alone", members: two[:1], expenses: []*domain.Transaction{expense(1, 100, 1)}, want: []int64{0}},
		{name: "an outsider's expense is ignored", members: two, expenses: []*domain.Transaction{expense(9, 100, 1)}, want: []int64{0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculate(tt.members, tt.expenses, tt.settlements)
			for i, want := range tt.want {
				if got.Members[i].Amount != want {
					t.Fatalf("member %d = %d, want %d", i+1, got.Members[i].Amount, want)
				}
			}
			if len(got.Transfers) != tt.wantTransfers {
				t.Fatalf("got %d transfers, want %d", len(got.Transfers), tt.wantTransfers)
			}
		})
	}
}

// Whatever happened, amounts sum to zero and paying the suggested transfers settles everyone.
func TestCalculateAlwaysSettles(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for range 300 {
		var members []*domain.GroupMember
		for id := range int64(2 + rng.Intn(4)) {
			var from *time.Time
			if rng.Intn(2) == 0 {
				from = day(1 + rng.Intn(28))
			}
			members = append(members, member(id+1, from))
		}
		someone := func() int64 { return 1 + rng.Int63n(int64(len(members))) }

		var expenses []*domain.Transaction
		var settlements []*domain.Settlement
		for range 20 {
			expenses = append(expenses, expense(someone(), rng.Int63n(1_000_000), 1+rng.Intn(28)))
		}
		for range 5 {
			if from, to := someone(), someone(); from != to {
				settlements = append(settlements, paid(from, to, 1+rng.Int63n(100_000)))
			}
		}

		balance := calculate(members, expenses, settlements)
		var sum int64
		for _, m := range balance.Members {
			sum += m.Amount
		}
		if sum != 0 {
			t.Fatalf("amounts sum to %d", sum)
		}
		for _, transfer := range balance.Transfers {
			settlements = append(settlements, paid(transfer.From.ID, transfer.To.ID, transfer.Amount))
		}
		if left := calculate(members, expenses, settlements); len(left.Transfers) != 0 {
			t.Fatalf("still owed after paying: %+v", left.Transfers)
		}
	}
}
