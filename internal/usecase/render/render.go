package render

import (
	"time"
	"whatsupbot/internal/domain"
)

type (
	Reply struct {
		Text           string
		Reaction       string // when set, react to the incoming message with this emoji instead of sending Text
		RemoveReaction bool   // remove the bot's reaction from the incoming message instead of sending Text
		KeepTyping     bool   // leave the typing indicator on instead of sending Text: the answer comes later
		IsQuoted       bool   // send Text as a quoted reply to the incoming message

		IsQuotedReplied bool // send Text as a quoted reply to the message the incoming message replied to
		Metadata        Metadata

		// Private is sent to the sender alone before Text, for what a group must not see. When it cannot be delivered, PrivateFailed replaces Text.
		Private       string
		PrivateFailed string
	}

	Metadata struct {
		Transaction     *domain.Transaction   // for record or amend
		Settlement      *domain.Settlement    // for settle up
		User            *domain.User          // for registration
		ListTransaction []*domain.Transaction // for report
	}
)

var transactionTypeMapping = map[domain.TransactionType]string{
	domain.Income:  "Income",
	domain.Expense: "Expense",
}

const (
	templateNameRegistration = "registration.tmpl"

	templateNameSplitTransaction   = "split_transaction.tmpl"
	templateNameSplitMemberShares  = "split_member_shares.tmpl"
	templateNameSplitMemberBalance = "split_member_balance.tmpl"
	templateNameSplitSettlement    = "split_settlement.tmpl"

	templateNameBalance    = "balance.tmpl"
	templateNameSettlement = "settlement.tmpl"

	templateNameTransaction = "transaction.tmpl"

	templateNameReportDetailPage = "report_detail_page.tmpl"

	templateNameReportSummary            = "report_summary.tmpl"
	templateNameReportSummaryList        = "report_summary_list.tmpl"
	templateNameReportSummaryExpenseOnly = "report_summary_expense_only.tmpl"
	templateNameReportSummaryIncomeOnly  = "report_summary_income_only.tmpl"

	templateNameGimmick = "gimmick.tmpl"

	templateNameMCPToken    = "mcp_token.tmpl"
	templateNameWebLogin    = "web_login.tmpl"
	templateNameWebGroup    = "web_group.tmpl"
	templateNameWebNewLogin = "web_new_login.tmpl"

	templateNameHelp        = "help.tmpl"
	templateNamePersonaMenu = "persona_menu.tmpl"
)

type (
	// Registration template data
	TemplateDataRegistration struct {
		Name string
	}

	// Split transaction template data
	TemplateDataSplitTransaction struct {
		MemberShares         string
		TotalAmountFormatted string
		Balance              string
	}

	// Balance template data
	TemplateDataBalance struct {
		Since          string // empty when the balance counts everything
		MemberBalances string
		Transfers      string // empty when everyone is settled up
	}

	// Settlement template data
	TemplateDataSettlement struct {
		From            string
		To              string
		AmountFormatted string
		DateFormatted   string
		Balance         string // empty when another message shows it
	}

	TemplateDataSplitMemberShares struct {
		MemberName      string
		AmountFormatted string
	}

	TemplateDataSplitMemberBalance struct {
		MemberName      string
		Status          string // "pay", "receive" or "settled"
		AmountFormatted string
	}

	TemplateDataSplitSettlement struct {
		From            string
		To              string
		AmountFormatted string
	}

	// Transaction template data
	TemplateDataTransaction struct {
		Type            string
		Description     string
		Category        string
		AmountFormatted string
		DateFormatted   string
	}

	// Report detail template data
	TemplateDataReportDetailPage struct {
		CurrentPage string
		TotalPage   string
		StartDate   string
		EndDate     string
		Start       string
		End         string
		Total       string
	}

	// Report summary template data
	TemplateDataReportSummary struct {
		StartDate            string
		EndDate              string
		TotalExpense         string
		ExpenseCount         string
		TotalIncome          string
		IncomeCount          string
		TopExpenseCategory   string
		TopIncomeCategory    string
		BiggestExpense       string
		BiggestExpenseAmount string
		BiggestIncome        string
		BiggestIncomeAmount  string
		TransactionCount     string
		TransactionList      string
	}

	TemplateDataReportSummaryList struct {
		Date            string
		AmountFormatted string
		Description     string
	}

	// Gimmick template data
	TemplateDataGimmick struct {
		Quip string
	}

	// MCP token template data
	TemplateDataMCPToken struct {
		MCPURL string
	}

	// Web sign-in link template data
	TemplateDataWebLogin struct {
		LoginURL string
	}

	// New website sign-in template data
	TemplateDataWebNewLogin struct {
		Device       string
		Time         string
		EndedDevices string
		Limit        int
	}

	// Web group address template data
	TemplateDataWebGroup struct {
		GroupURL   string
		UserName   string
		IsLinkSent bool
	}

	// Help template data
	TemplateDataHelp struct {
		Intro       string
		PersonaName string
		IsGroup     bool
	}

	// Persona menu template data
	TemplateDataPersonaMenu struct {
		Options       []PersonaOption
		UnknownChoice string
		Example       string // an ID to show in "e.g. persona <id>"
	}
)

func TransactionDateFormatted(date time.Time) string {
	return date.Format("2 Jan 2006")
}

func ReportDateFormatted(date time.Time) string {
	return date.Format("02/01/06")
}

func convertTransactionType(transactionType domain.TransactionType) string {
	if typeStr, ok := transactionTypeMapping[transactionType]; !ok {
		return "Expense"
	} else {
		return typeStr
	}
}
