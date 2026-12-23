package prediction

import (
	"context"
	"testing"
)

func TestParseSettleCommand(t *testing.T) {
	tests := []struct {
		text string
		want SettleCommand
		ok   bool
	}{
		{text: "settle", want: SettleCommand{IsShow: true}, ok: true},
		{text: "/Settle", want: SettleCommand{IsShow: true}, ok: true},
		{text: "settle all", want: SettleCommand{IsAll: true}, ok: true},
		{text: "Lunas", want: SettleCommand{IsAll: true}, ok: true},
		{text: "settle semua ke @budi", want: SettleCommand{IsAll: true, Member: "budi"}, ok: true},
		{text: "settle 150rb", want: SettleCommand{Amount: 150_000}, ok: true},
		{text: "settle 150 rb", want: SettleCommand{Amount: 150_000}, ok: true},
		{text: "settle Rp 150.000", want: SettleCommand{Amount: 150_000}, ok: true},
		{text: "settle 1,5jt @628111", want: SettleCommand{Amount: 1_500_000, Member: "628111"}, ok: true},
		{text: "settle @628111 150rb", want: SettleCommand{Amount: 150_000, Member: "628111"}, ok: true},
		{text: "settle 150rb from @628111", want: SettleCommand{Amount: 150_000, IsReceived: true, Member: "628111"}, ok: true},
		{text: "settle from @628111 150rb", want: SettleCommand{Amount: 150_000, IsReceived: true, Member: "628111"}, ok: true},
		{text: "settle 150rb dari budi santoso", want: SettleCommand{Amount: 150_000, IsReceived: true, Member: "budi santoso"}, ok: true},
		{text: "settle 150rb to budi", want: SettleCommand{Amount: 150_000, Member: "budi"}, ok: true},

		// meant as a settlement, but the amount cannot be read: 0 is rejected later
		{text: "settle 150", want: SettleCommand{}, ok: true},
		{text: "settle 1.5", want: SettleCommand{}, ok: true},
		{text: "settle 0rb", want: SettleCommand{}, ok: true},
		{text: "settle 99999999999999999999jt", want: SettleCommand{}, ok: true},

		// expenses that look similar
		{text: "settle hotel bill 500rb"},
		{text: "settle tagihan listrik 200rb"},
		{text: "kopi 25rb"},
		{text: "lunas cicilan motor 500rb"},
		{text: "bayar settle 50rb"},
		{text: ""},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got, ok := ParseSettleCommand(tt.text)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestParseSettlementChange(t *testing.T) {
	tests := []struct {
		text string
		want SettlementChange
		ok   bool
	}{
		{text: "delete", want: SettlementChange{IsDelete: true}, ok: true},
		{text: "Hapus ini", want: SettlementChange{IsDelete: true}, ok: true},
		{text: "120rb", want: SettlementChange{Amount: 120_000}, ok: true},
		{text: "change to 120rb", want: SettlementChange{Amount: 120_000}, ok: true},
		{text: "ubah jadi Rp120.000", want: SettlementChange{Amount: 120_000}, ok: true},
		{text: "ok makasih"},
		{text: "delete the 50rb one"},
		{text: "120rb or 130rb"},
		{text: "change to"},
		{text: ""},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got, ok := ParseSettlementChange(tt.text)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestParseMoney(t *testing.T) {
	for text, want := range map[string]int64{
		"25k": 25_000, "2 juta": 2_000_000, "1.500.000": 1_500_000, "1.500rb": 1_500_000, "2.75jt": 2_750_000,
		"idr 5000": 5_000, "150000": 150_000, "150,000": 150_000, "0,5rb": 500,
		"1.50.000": 0, "12.5": 0, "1,2345k": 0, "rb": 0, "-5rb": 0, "1m": 0,
	} {
		if got, ok := parseMoney(text); got != want || ok != (want != 0) {
			t.Errorf("parseMoney(%q) = %d, %v; want %d", text, got, ok, want)
		}
	}
}

func TestPredictSettleActions(t *testing.T) {
	ctx := context.Background()
	for text, want := range map[string]Action{
		"settle":                  ACTION_SETTLE,
		"lunas":                   ACTION_SETTLE,
		"settle 2500000":          ACTION_SETTLE,
		"settle hotel bill 500rb": ACTION_RECORD,
	} {
		if got := PredictAction(ctx, text, "", true, false); got != want {
			t.Errorf("PredictAction(%q) = %v, want %v", text, got, want)
		}
	}

	if got := PredictAction(ctx, "delete", "*SETTLEMENT*\n- From: *a*", true, true); got != ACTION_AMEND_SETTLE {
		t.Errorf("reply to a settlement = %v, want %v", got, ACTION_AMEND_SETTLE)
	}
	if got := PredictAction(ctx, "kopi 20rb", "our settlement plan", true, true); got != ACTION_RECORD {
		t.Errorf("reply to a friend = %v, want %v", got, ACTION_RECORD)
	}
}

func TestPredictWebActions(t *testing.T) {
	ctx := context.Background()
	for text, want := range map[string]Action{
		"web":              ACTION_WEB,
		"/Web":             ACTION_WEB,
		"web  logout":      ACTION_WEB_LOGOUT,
		"web hosting 50rb": ACTION_RECORD,
	} {
		for _, isGroup := range []bool{true, false} {
			if got := PredictAction(ctx, text, "", isGroup, false); got != want {
				t.Errorf("PredictAction(%q, group %v) = %v, want %v", text, isGroup, got, want)
			}
		}
	}
}
