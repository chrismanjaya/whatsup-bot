package interpreter

import (
	"context"
	"regexp"
	"strconv"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	// quotedPeriodDateLayout is how the transaction list page message prints its period (report_detail_page.tmpl).
	quotedPeriodDateLayout = "02/01/06"
)

var (
	commandNextPage = []string{"next", "n", "lanjut", "lanjutkan", "selanjutnya", "berikutnya"}
	commandPrevPage = []string{"prev", "b", "previous", "back", "sebelumnya", "sebelum", "kembali"}

	quotedTextGetCurrentPageRegex   = regexp.MustCompile(`PAGE\s+(\d+)/(\d+)`)
	quotedTextGetCurrentPeriodRegex = regexp.MustCompile(`Period:\s*\*?(\d{2}/\d{2}/\d{2})\s*[-–—]\s*(\d{2}/\d{2}/\d{2})`)
	firstNumberRegex                = regexp.MustCompile(`\d+`)
)

type (
	// SummaryQuery is a summary request read from a message.
	SummaryQuery struct {
		Period domain.TransactionPeriod
		Type   domain.TransactionType // empty means all transaction types
	}

	// PageQuery is a transaction list request read from a message: the period, and which page of it (1-based).
	PageQuery struct {
		Period domain.TransactionPeriod
		Page   int
	}
)

// ParseSummary reads the period and transaction type of a summary request.
func (i *Interpreter) ParseSummary(ctx context.Context, text string) (*SummaryQuery, error) {
	message, err := i.parser.ParseReportSummaryMessage(ctx, text)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "parse message failed", err)
	}

	report, err := validReport(message)
	if err != nil {
		return nil, err
	}

	period := parsePeriod(report.StartDate, report.EndDate, report.DateLayout)
	if period == nil {
		return nil, util.Wrap(constant.ErrUnclearReportPeriod, "invalid transaction period")
	}

	return &SummaryQuery{Period: *period, Type: report.Type}, nil
}

// ParseDetail reads the period of a new transaction list request; it always starts at page 1.
func (i *Interpreter) ParseDetail(ctx context.Context, text string) (*PageQuery, error) {
	message, err := i.parser.ParseReportDetailMessage(ctx, text)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "parse message failed", err)
	}

	report, err := validReport(message)
	if err != nil {
		return nil, err
	}

	period := parsePeriod(report.StartDate, report.EndDate, report.DateLayout)
	if period == nil {
		return nil, util.Wrap(constant.ErrUnclearReportPeriod, "invalid transaction period")
	}

	return &PageQuery{Period: *period, Page: 1}, nil
}

// ParseDetailPage reads a reply to a transaction list page (quotedText): the period comes from the quoted page, the page from the reply ("next", "prev" or a page number). No AI call.
func (i *Interpreter) ParseDetailPage(text, quotedText string) (*PageQuery, error) {
	// sample: "... PAGE 1/3 ..." -> [PAGE 1/3][1][3]
	pageMatch := quotedTextGetCurrentPageRegex.FindStringSubmatch(quotedText)
	if len(pageMatch) != 3 {
		util.LogWarn("parsed pages failed", nil)
		return nil, util.Wrap(constant.ErrInvalidRequest, "quoted message has no page")
	}

	currentPage, err := strconv.Atoi(pageMatch[1])
	if err != nil {
		util.LogWarn("parsed current page failed", err)
		return nil, util.Wrap(constant.ErrInvalidRequest, "quoted message has no page")
	}

	// sample: "... Period: *01/09/26 – 30/09/26* ..." -> [...][01/09/26][30/09/26]
	periodMatch := quotedTextGetCurrentPeriodRegex.FindStringSubmatch(quotedText)
	if len(periodMatch) != 3 {
		util.LogWarn("parsed period failed", nil)
		return nil, util.Wrap(constant.ErrInvalidRequest, "quoted message has no period")
	}

	period := parsePeriod(periodMatch[1], periodMatch[2], quotedPeriodDateLayout)
	if period == nil {
		return nil, util.Wrap(constant.ErrUnclearReportPeriod, "invalid transaction period")
	}

	return &PageQuery{Period: *period, Page: requestedPage(text, currentPage)}, nil
}

func validReport(message *domain.ParsedMessage) (*domain.ParsedReportMessage, error) {
	if message == nil || !message.Valid || message.ReportMessage == nil {
		return nil, util.Wrap(constant.ErrInvalidRequest, "message is not a contain report information")
	}
	return message.ReportMessage, nil
}

// requestedPage is the page a paging reply asks for: an explicit number wins, then next/prev from currentPage; anything else stays on currentPage.
func requestedPage(text string, currentPage int) int {
	if number := firstNumberRegex.FindString(text); number != "" {
		if page, _ := strconv.Atoi(number); page > 0 {
			return page
		}
	}

	switch {
	case util.ContainsAnyWord(text, commandNextPage):
		return currentPage + 1
	case util.ContainsAnyWord(text, commandPrevPage):
		return currentPage - 1
	default:
		return currentPage
	}
}
