package render

import (
	"context"
	"testing"
)

func TestSplitResponseSuccess(t *testing.T) {
	got := NewSplitResponseSuccess(
		context.Background(),
		[]MemberShare{
			NewMemberShare("chris", 0, -25000),
			NewMemberShare("cookie", 50000, 25000),
			NewMemberShare("dan", 25000, 0),
		},
		[]Settlement{NewSettlement("chris", "cookie", 25000)},
		75000,
		25000,
	).RenderSuccess()

	want := "*This month's expenses*\n" +
		"* chris: IDR0\n" +
		"* cookie: IDR50,000\n" +
		"* dan: IDR25,000\n" +
		"\n" +
		"Total: *IDR75,000*\n" +
		"_(IDR25,000 each for equal split)_\n" +
		"\n" +
		"*Balance*\n" +
		"* chris has to pay *IDR25,000*\n" +
		"* cookie gets back *IDR25,000*\n" +
		"* dan is settled up\n" +
		"\n" +
		"*Who pays whom*\n" +
		"* chris → cookie: *IDR25,000*"

	if len(got) != 1 || got[0].Text != want {
		t.Fatalf("got:\n%s\n\nwant:\n%s", got[0].Text, want)
	}
}

func TestSplitResponseSuccessAllSettled(t *testing.T) {
	got := NewSplitResponseSuccess(
		context.Background(),
		[]MemberShare{NewMemberShare("a", 10, 0), NewMemberShare("b", 10, 0)},
		nil,
		20,
		10,
	).RenderSuccess()

	const tail = "*Who pays whom*\n_Everyone is settled up_ ✅"
	if len(got) != 1 || len(got[0].Text) < len(tail) || got[0].Text[len(got[0].Text)-len(tail):] != tail {
		t.Fatalf("got:\n%s\n\nwant it to end with:\n%s", got[0].Text, tail)
	}
}
