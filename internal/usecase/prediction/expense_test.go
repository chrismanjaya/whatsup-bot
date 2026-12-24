package prediction

import (
	"testing"
	"time"
)

func TestParseExpenseLine(t *testing.T) {
	today := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	day, yesterday := today.AddDate(0, 0, -7), today.AddDate(0, 0, -1)

	tests := []struct {
		text   string
		want   string
		amount int64
		date   time.Time
	}{
		{"kopi 25rb", "kopi", 25000, day},
		{"25rb Kopi Tuku", "Kopi Tuku", 25000, day},
		{"makan siang Rp 45.000 kemarin", "makan siang", 45000, yesterday},
		{"Yesterday taxi 1,5 jt", "taxi", 1500000, yesterday},
		{"2 kopi rp 50 rb", "2 kopi", 50000, day},
		{"iphone 12000 2jt", "iphone 12000", 2000000, day},
		{"galon 12000", "galon", 12000, day},
		{"kopi 25", "kopi 25", 0, day}, // 25 what?
		{"kopi", "kopi", 0, day},
		{"50rb", "", 50000, day},
		{"  ", "", 0, day},
	}
	for _, tt := range tests {
		got := ParseExpenseLine(tt.text, day, today)
		if got.Description != tt.want || got.Amount != tt.amount || !got.Date.Equal(tt.date) {
			t.Errorf("%q = %+v, want %q %d %v", tt.text, got, tt.want, tt.amount, tt.date)
		}
	}
}

func TestParseExpenseLineGuessesIncome(t *testing.T) {
	for text, want := range map[string]bool{
		"gaji 10jt": true, "10jt Gaji Desember": true, "kemarin bonus 500rb": true, "refund tokopedia 50rb": true,
		"bayar gaji 2jt": false, "kopi 25rb": false, "50rb": false, "": false,
	} {
		if got := ParseExpenseLine(text, time.Now(), time.Now()).IsIncome; got != want {
			t.Errorf("%q income = %v, want %v", text, got, want)
		}
	}
}

func TestParseAmount(t *testing.T) {
	for text, want := range map[string]int64{
		"45000": 45000, " 45.000 ": 45000, "45RB": 45000, "Rp 1,5jt": 1500000, "500": 500,
		"": 0, "0": 0, "-5": 0, "45 ribu lima": 0, "1.5": 0, "99999999999999999999": 0,
	} {
		if got, ok := ParseAmount(text); got != want || ok != (want > 0) {
			t.Errorf("ParseAmount(%q) = %d, %v; want %d", text, got, ok, want)
		}
	}
}
