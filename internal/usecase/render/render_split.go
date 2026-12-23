package render

import (
	"strings"
	settlementuc "whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"

	"golang.org/x/text/language"
)

const (
	splitStatusPay     = "pay"
	splitStatusReceive = "receive"
	splitStatusSettled = "settled"
)

// RenderSplit shows this month's expenses per member, then the running balance.
func RenderSplit(result *settlementuc.SplitResult) []Reply {
	// render month expenses
	lines := make([]string, 0, len(result.MonthExpenses))
	for _, expense := range result.MonthExpenses {
		line, err := util.Render(templateNameSplitMemberShares, TemplateDataSplitMemberShares{
			MemberName:      expense.User.Name,
			AmountFormatted: formatIDR(expense.Amount),
		})
		if err != nil {
			util.LogError("Render member share template failed", err)
			return []Reply{}
		}
		lines = append(lines, strings.TrimSpace(line))
	}

	// render balance
	balance, err := balanceText(result.Balance)
	if err != nil {
		util.LogError("Render balance template failed", err)
		return []Reply{}
	}

	message, err := util.Render(templateNameSplitTransaction, TemplateDataSplitTransaction{
		MemberShares:         strings.Join(lines, "\n"),
		TotalAmountFormatted: formatIDR(result.MonthTotal),
		Balance:              balance,
	})
	if err != nil {
		util.LogError("Render split template failed", err)
		return []Reply{}
	}

	return []Reply{{Text: strings.TrimSpace(message)}}
}

// balanceText lists what every member owes or is owed, and who pays whom.
func balanceText(balance *settlementuc.Balance) (string, error) {
	members := make([]string, 0, len(balance.Members))
	for _, member := range balance.Members {
		status, amount := splitStatusSettled, member.Amount
		switch {
		case amount < 0:
			status, amount = splitStatusPay, -amount
		case amount > 0:
			status = splitStatusReceive
		}

		line, err := util.Render(templateNameSplitMemberBalance, TemplateDataSplitMemberBalance{
			MemberName:      member.User.Name,
			Status:          status,
			AmountFormatted: formatIDR(amount),
		})
		if err != nil {
			return "", err
		}
		members = append(members, strings.TrimSpace(line))
	}

	transfers := make([]string, 0, len(balance.Transfers))
	for _, transfer := range balance.Transfers {
		line, err := util.Render(templateNameSplitSettlement, TemplateDataSplitSettlement{
			From:            transfer.From.Name,
			To:              transfer.To.Name,
			AmountFormatted: formatIDR(transfer.Amount),
		})
		if err != nil {
			return "", err
		}
		transfers = append(transfers, strings.TrimSpace(line))
	}

	since := ""
	if balance.Since != nil {
		since = TransactionDateFormatted(*balance.Since)
	}

	text, err := util.Render(templateNameBalance, TemplateDataBalance{
		Since:          since,
		MemberBalances: strings.Join(members, "\n"),
		Transfers:      strings.Join(transfers, "\n"),
	})
	return strings.TrimSpace(text), err
}

func formatIDR(amount int64) string {
	return util.FormatCurrency(amount, "IDR", language.English)
}
