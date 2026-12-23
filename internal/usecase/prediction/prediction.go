package prediction

import (
	"context"
	"regexp"
	"strings"

	"whatsupbot/internal/util"
)

const (
	ACTION_UNKNOWN      = 0
	ACTION_RECORD       = 1
	ACTION_AMEND        = 2
	ACTION_SUMMARY      = 3
	ACTION_DETAIL       = 4
	ACTION_DETAIL_PAGE  = 5
	ACTION_REGISTRATION = 6
	ACTION_SPLIT        = 7
	ACTION_MCP          = 8
	ACTION_HELP         = 9
	ACTION_PERSONA      = 10
	ACTION_SETTLE       = 11
	ACTION_AMEND_SETTLE = 12
	ACTION_WEB          = 13
	ACTION_WEB_LOGOUT   = 14
)

type Action int32

var (
	// report keywords only count in a message without an amount: "bayar laporan pajak 50k" is a record
	summaryKeywords []string = []string{"summary", "summarize", "summarise", "report", "rangkum", "ringkas", "laporan", "rekap"}
	detalKeywords   []string = []string{"transaksi", "transaction", "transactions", "trx", "txn", "riwayat", "history", "daftar", "list"}

	// commands match the whole message (or its first word, for commands that take arguments), so "beli menu 20k" or "split bill 50k" stay records
	helpCommands        = []string{"help", "menu", "bantuan", "fitur", "?"}
	personaCommand      = "persona"
	registrationCommand = "register" // register <name> [email]
	mcpCommand          = "mcp"
	splitCommand        = "split"
	webCommand          = "web"        // sign in to the website
	webLogoutCommand    = "web logout" // sign out everywhere

	// amountPatterns recognise an amount: a number with a unit (25k, 50rb, 1.5jt, 2 juta), a currency prefix (rp 500, IDR 25000) or thousand separators (25.000)
	amountPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b\d+([.,]\d+)?\s*(k|rb|ribu|jt|juta|m)\b`),
		regexp.MustCompile(`(?i)\b(rp|idr)\.?\s*\d`),
		regexp.MustCompile(`\b\d{1,3}([.,]\d{3})+\b`),
	}
	// a bare number of 4+ digits is an amount too, unless it looks like a year ("rekap agustus 2026")
	longNumberPattern = regexp.MustCompile(`\b\d{4,}\b`)
	yearPattern       = regexp.MustCompile(`^(19|20)\d{2}$`)

	replyDetailKeyword []string = []string{"PAGE"}
	replyAmendKeyword  []string = []string{"EXPENSE", "INCOME"}
)

var (
	// MappingAction routes a message that is not a reply to a known bot message. Rules only claim a message when they are sure; everything else goes to the record parser, whose AI rejects what is not a transaction.
	MappingAction = func(ctx context.Context, rawMessage string, isGroup bool) Action {
		hasAmount := ContainsAmount(rawMessage)

		switch {
		case isHelpCommand(rawMessage):
			return ACTION_HELP
		case isPersonaCommand(rawMessage):
			return ACTION_PERSONA
		case firstWordIs(rawMessage, registrationCommand):
			return ACTION_REGISTRATION
		case isExactCommand(rawMessage, mcpCommand):
			return ACTION_MCP
		case isExactCommand(rawMessage, webCommand):
			return ACTION_WEB
		case isExactCommand(rawMessage, webLogoutCommand):
			return ACTION_WEB_LOGOUT
		case isGroup && isExactCommand(rawMessage, splitCommand):
			return ACTION_SPLIT
		case isSettleCommand(rawMessage):
			return ACTION_SETTLE
		case !hasAmount && util.ContainsAnyWord(rawMessage, summaryKeywords):
			return ACTION_SUMMARY
		case !hasAmount && util.ContainsAnyWord(rawMessage, detalKeywords):
			return ACTION_DETAIL
		default:
			return ACTION_RECORD
		}
	}

	// MappingReplyAction routes a reply by the bot message it quotes; ACTION_UNKNOWN means the quote is not a page or a transaction confirmation.
	MappingReplyAction = func(ctx context.Context, quotedText string) Action {
		switch {
		case util.ContainsAnyWord(quotedText, replyDetailKeyword):
			return ACTION_DETAIL_PAGE
		case strings.HasPrefix(quotedText, settlementHeading):
			return ACTION_AMEND_SETTLE
		case util.ContainsAnyWord(quotedText, replyAmendKeyword):
			return ACTION_AMEND
		default:
			return ACTION_UNKNOWN
		}
	}
)

// PredictAction routes a message. A reply to a page or a transaction confirmation acts on it; any other reply (e.g. to a friend's message in a group) is read like a normal message.
func PredictAction(ctx context.Context, rawMessage, quotedText string, isGroup, isReply bool) Action {
	if isReply {
		if action := MappingReplyAction(ctx, quotedText); action != ACTION_UNKNOWN {
			return action
		}
	}

	return MappingAction(ctx, rawMessage, isGroup)
}

func isSettleCommand(text string) bool {
	_, ok := ParseSettleCommand(text)
	return ok
}

// commandWords lowercases text and splits it on whitespace, dropping one leading "/" (e.g. "/help").
func commandWords(text string) []string {
	return strings.Fields(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(text)), "/"))
}

func isHelpCommand(text string) bool {
	words := commandWords(text)
	return len(words) == 1 && containsString(helpCommands, words[0])
}

// isPersonaCommand matches "persona" alone (show the menu) or followed by exactly one word (the choice). Which choices exist is up to the persona registry.
func isPersonaCommand(text string) bool {
	words := commandWords(text)
	return (len(words) == 1 || len(words) == 2) && words[0] == personaCommand
}

// ParsePersonaCommand reads a message PredictAction classified as ACTION_PERSONA. hasChoice is false for a bare "persona", which asks for the menu.
func ParsePersonaCommand(text string) (choice string, hasChoice bool) {
	words := commandWords(text)
	if len(words) != 2 {
		return "", false
	}
	return words[1], true
}

func containsString(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

// ContainsAmount reports whether text states a money amount. Only a rule hint: the record parser makes the real decision.
func ContainsAmount(text string) bool {
	for _, pattern := range amountPatterns {
		if pattern.MatchString(text) {
			return true
		}
	}

	for _, number := range longNumberPattern.FindAllString(text, -1) {
		if !yearPattern.MatchString(number) {
			return true
		}
	}

	return false
}

// isExactCommand matches a command that takes no arguments: the whole message is the command, optionally with a leading "/".
func isExactCommand(text, command string) bool {
	return strings.Join(commandWords(text), " ") == command
}

// firstWordIs matches a command that takes arguments, e.g. "register <name> [email]".
func firstWordIs(text, command string) bool {
	words := commandWords(text)
	return len(words) > 0 && words[0] == command
}
