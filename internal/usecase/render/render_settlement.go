package render

import (
	"strings"
	settlementuc "whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"
)

const (
	settleHint        = "Paid someone? Send *settle all*, or *settle 150rb* for a part.\nGot paid? Send *settle 150rb from @name*."
	settlementDeleted = "🗑️ Payment deleted."
)

// RenderBalance shows the running balance, and how to record a payment while someone owes.
func RenderBalance(balance *settlementuc.Balance) []Reply {
	text, err := balanceText(balance)
	if err != nil {
		util.LogError("Render balance template failed", err)
		return []Reply{}
	}

	if len(balance.Transfers) > 0 {
		text += "\n\n" + settleHint
	}
	return []Reply{{Text: text}}
}

// RenderSettlements confirms each payment in its own message, so each can be changed by replying to it. The last one shows the balance left.
func RenderSettlements(settlements []settlementuc.SettlementDetail, balance *settlementuc.Balance) []Reply {
	left, err := balanceText(balance)
	if err != nil {
		util.LogError("Render balance template failed", err)
		return []Reply{}
	}

	replies := make([]Reply, 0, len(settlements))
	for i, detail := range settlements {
		data := TemplateDataSettlement{
			From:            detail.From.Name,
			To:              detail.To.Name,
			AmountFormatted: formatIDR(detail.Settlement.Amount),
			DateFormatted:   TransactionDateFormatted(detail.Settlement.SettlementDate),
		}
		if i == len(settlements)-1 {
			data.Balance = left
		}

		message, err := util.Render(templateNameSettlement, data)
		if err != nil {
			util.LogError("Render settlement template failed", err)
			return []Reply{}
		}
		replies = append(replies, Reply{
			Text:     strings.TrimSpace(message),
			Metadata: Metadata{Settlement: detail.Settlement},
		})
	}
	return replies
}

// RenderSettlementDeleted quotes the deleted payment's confirmation and shows the balance left.
func RenderSettlementDeleted(balance *settlementuc.Balance) []Reply {
	left, err := balanceText(balance)
	if err != nil {
		util.LogError("Render balance template failed", err)
		return []Reply{}
	}

	return []Reply{{Text: settlementDeleted + "\n\n" + left, IsQuotedReplied: true}}
}
