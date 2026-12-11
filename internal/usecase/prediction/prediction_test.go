package prediction

import (
	"context"
	"testing"
)

func TestPredictAction(t *testing.T) {
	tests := []struct {
		name       string
		rawMessage string
		quotedText string
		isGroup    bool
		isReply    bool
		want       Action
	}{
		{name: "records electricity bill (listrik is not list)", rawMessage: "bayar listrik 200rb", want: ACTION_RECORD},
		{name: "records report-like word inside another word", rawMessage: "beli reporter kit 50k", want: ACTION_RECORD},
		{name: "detail on list keyword", rawMessage: "list this week", want: ACTION_DETAIL},
		{name: "detail on transaksi", rawMessage: "transaksi kemarin", want: ACTION_DETAIL},
		{name: "detail on trx shorthand", rawMessage: "trx today", want: ACTION_DETAIL},
		{name: "detail on plural transactions", rawMessage: "transactions this week", want: ACTION_DETAIL},
		{name: "trx with an amount records", rawMessage: "trx admin bank 2.500", want: ACTION_RECORD},
		{name: "summary on laporan", rawMessage: "laporan bulan ini", want: ACTION_SUMMARY},
		{name: "registration", rawMessage: "register Budi budi@mail.com", want: ACTION_REGISTRATION},
		{name: "split only in groups", rawMessage: "split", isGroup: true, want: ACTION_SPLIT},
		{name: "mcp token request", rawMessage: "mcp", want: ACTION_MCP},
		{name: "mcp token request in group", rawMessage: "mcp", isGroup: true, want: ACTION_MCP},
		{name: "split outside group records", rawMessage: "split", want: ACTION_RECORD},
		{name: "help command", rawMessage: "help", want: ACTION_HELP},
		{name: "help command with slash and case", rawMessage: " /Bantuan ", want: ACTION_HELP},
		{name: "question mark asks for help", rawMessage: "?", want: ACTION_HELP},
		{name: "help word inside a transaction records", rawMessage: "beli menu makan 20k", want: ACTION_RECORD},
		{name: "persona off", rawMessage: "persona off", want: ACTION_PERSONA},
		{name: "persona by name", rawMessage: "Persona frankie", want: ACTION_PERSONA},
		{name: "persona by number", rawMessage: "persona 2", want: ACTION_PERSONA},
		{name: "bare persona shows the menu", rawMessage: "persona", want: ACTION_PERSONA},
		{name: "persona with other words records", rawMessage: "persona book 50k", want: ACTION_RECORD},
		{name: "reply to page message", quotedText: "*PAGE 1/3*\n- Period: ...", isReply: true, want: ACTION_DETAIL_PAGE},
		{name: "reply to transaction confirmation", quotedText: "*EXPENSE*\n- Desc: *kopi*", isReply: true, want: ACTION_AMEND},
		{name: "reply to unrelated message is read like a normal message", rawMessage: "patungan pizza 100k", quotedText: "see you tomorrow", isReply: true, want: ACTION_RECORD},
		{name: "reply to unrelated message can ask for a report", rawMessage: "rekap bulan ini", quotedText: "see you tomorrow", isReply: true, want: ACTION_SUMMARY},

		// strict commands: only the whole message, or the first word for commands with arguments
		{name: "register must be the first word", rawMessage: "bayar register motor 200k", want: ACTION_RECORD},
		{name: "mcp inside a sentence records", rawMessage: "langganan mcp server 50k", want: ACTION_RECORD},
		{name: "mcp with slash", rawMessage: "/mcp", want: ACTION_MCP},
		{name: "split with an amount in a group records", rawMessage: "split bill pizza 100k", isGroup: true, want: ACTION_RECORD},

		// report keywords give way to an amount
		{name: "report word with an amount records", rawMessage: "bayar laporan pajak 50k", want: ACTION_RECORD},
		{name: "list word with an amount records", rawMessage: "beli list buku 50k", want: ACTION_RECORD},
		{name: "transaction word with a plain amount records", rawMessage: "transaksi bank admin 2500", want: ACTION_RECORD},
		{name: "a year is not an amount", rawMessage: "rekap agustus 2026", want: ACTION_SUMMARY},
		{name: "a day number is not an amount", rawMessage: "transaksi 17 agustus", want: ACTION_DETAIL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PredictAction(context.Background(), tt.rawMessage, tt.quotedText, tt.isGroup, tt.isReply)
			if got != tt.want {
				t.Fatalf("PredictAction(%q, %q) = %v, want %v", tt.rawMessage, tt.quotedText, got, tt.want)
			}
		})
	}
}

func TestParsePersonaCommand(t *testing.T) {
	tests := []struct {
		text          string
		wantChoice    string
		wantHasChoice bool
	}{
		{text: "persona direct", wantChoice: "direct", wantHasChoice: true},
		{text: "/persona FRANKIE", wantChoice: "frankie", wantHasChoice: true},
		{text: "persona 1", wantChoice: "1", wantHasChoice: true},
		{text: "persona", wantHasChoice: false},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			choice, hasChoice := ParsePersonaCommand(tt.text)
			if choice != tt.wantChoice || hasChoice != tt.wantHasChoice {
				t.Fatalf("ParsePersonaCommand(%q) = (%q, %v), want (%q, %v)", tt.text, choice, hasChoice, tt.wantChoice, tt.wantHasChoice)
			}
		})
	}
}

func TestContainsAmount(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{text: "kopi 25k", want: true},
		{text: "makan 50rb", want: true},
		{text: "gaji 1.5jt", want: true},
		{text: "bonus 2 juta", want: true},
		{text: "parkir rp 5000", want: true},
		{text: "parkir Rp.2000", want: true},
		{text: "listrik 250.000", want: true},
		{text: "admin 2500", want: true},
		{text: "rekap agustus 2026", want: false},
		{text: "transaksi 17 agustus", want: false},
		{text: "laporan bulan ini", want: false},
		{text: "beli donut", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			if got := ContainsAmount(tt.text); got != tt.want {
				t.Fatalf("ContainsAmount(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
