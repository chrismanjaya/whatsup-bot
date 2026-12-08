package render

import (
	"context"
	"strings"
	"whatsupbot/internal/util"

	"golang.org/x/text/language"
)

type (
	SplitResponseSuccess struct {
		ctx          context.Context
		memberShares []MemberShare
		settlements  []Settlement
		total        int64
		share        int64
	}

	MemberShare struct {
		name    string
		spent   int64
		balance int64 // negative: has to pay, positive: gets money back
	}

	Settlement struct {
		from   string
		to     string
		amount int64
	}
)

const (
	splitStatusPay     = "pay"
	splitStatusReceive = "receive"
	splitStatusSettled = "settled"
)

func NewSplitResponseSuccess(
	ctx context.Context,
	memberShares []MemberShare,
	settlements []Settlement,
	total int64,
	share int64,
) *SplitResponseSuccess {
	return &SplitResponseSuccess{
		ctx:          ctx,
		memberShares: memberShares,
		settlements:  settlements,
		total:        total,
		share:        share,
	}
}

func NewMemberShare(
	name string,
	spent int64,
	balance int64,
) MemberShare {
	return MemberShare{
		name:    name,
		spent:   spent,
		balance: balance,
	}
}

func NewSettlement(
	from string,
	to string,
	amount int64,
) Settlement {
	return Settlement{
		from:   from,
		to:     to,
		amount: amount,
	}
}

func (r *SplitResponseSuccess) RenderSuccess() []Reply {
	// render member shares
	var memberSharesMessage []string
	for _, memberShare := range r.memberShares {
		message, err := util.Render(templateNameSplitMemberShares, TemplateDataSplitMemberShares{
			MemberName:      memberShare.name,
			AmountFormatted: formatIDR(memberShare.spent),
		})
		if err != nil {
			util.LogError("Render member share template failed", err)
			return []Reply{}
		}
		memberSharesMessage = append(memberSharesMessage, strings.TrimSpace(message))
	}

	// render member balances
	var memberBalancesMessage []string
	for _, memberShare := range r.memberShares {
		status, amount := splitStatusSettled, memberShare.balance
		switch {
		case memberShare.balance < 0:
			status, amount = splitStatusPay, -memberShare.balance
		case memberShare.balance > 0:
			status = splitStatusReceive
		}

		message, err := util.Render(templateNameSplitMemberBalance, TemplateDataSplitMemberBalance{
			MemberName:      memberShare.name,
			Status:          status,
			AmountFormatted: formatIDR(amount),
		})
		if err != nil {
			util.LogError("Render member balance template failed", err)
			return []Reply{}
		}
		memberBalancesMessage = append(memberBalancesMessage, strings.TrimSpace(message))
	}

	// render who pays whom
	var settlementsMessage []string
	for _, settlement := range r.settlements {
		message, err := util.Render(templateNameSplitSettlement, TemplateDataSplitSettlement{
			From:            settlement.from,
			To:              settlement.to,
			AmountFormatted: formatIDR(settlement.amount),
		})
		if err != nil {
			util.LogError("Render settlement template failed", err)
			return []Reply{}
		}
		settlementsMessage = append(settlementsMessage, strings.TrimSpace(message))
	}

	// render split transaction template
	message, err := util.Render(templateNameSplitTransaction, TemplateDataSplitTransaction{
		MemberShares:         strings.Join(memberSharesMessage, "\n"),
		MemberBalances:       strings.Join(memberBalancesMessage, "\n"),
		Settlements:          strings.Join(settlementsMessage, "\n"),
		TotalAmountFormatted: formatIDR(r.total),
		ShareAmountFormatted: formatIDR(r.share),
	})
	if err != nil {
		util.LogError("Render split template failed", err)
		return []Reply{}
	}
	return []Reply{
		{
			Text: strings.TrimSpace(message),
		},
	}
}

func formatIDR(amount int64) string {
	return util.FormatCurrency(amount, "IDR", language.English)
}
