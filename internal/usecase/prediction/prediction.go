package prediction

import (
	"context"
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
)

type Action int32

var (
	summaryKeywords      []string = []string{"summary", "summarize", "summarise", "report", "rangkum", "ringkas", "laporan", "rekap"}
	detalKeywords        []string = []string{"transaksi", "transaction", "riwayat", "history", "daftar", "list"}
	registrationKeywords []string = []string{"register"}
	splitKeywords        []string = []string{"split"}
	mcpKeywords          []string = []string{"mcp"}

	// help and persona are commands: the whole message must match, so "beli menu 20k" is still a record
	helpCommands   = []string{"help", "menu", "bantuan", "fitur", "?"}
	personaCommand = "persona"

	replyDetailKeyword []string = []string{"PAGE"}
	replyAmendKeyword  []string = []string{"EXPENSE", "INCOME"}
)

var (
	MappingAction = func(ctx context.Context, rawMessage string, isGroup bool) Action {
		switch {
		case isHelpCommand(rawMessage):
			return ACTION_HELP
		case isPersonaCommand(rawMessage):
			return ACTION_PERSONA
		case util.ContainsAnyWord(rawMessage, registrationKeywords):
			return ACTION_REGISTRATION
		case util.ContainsAnyWord(rawMessage, mcpKeywords):
			return ACTION_MCP
		case isGroup && util.ContainsAnyWord(rawMessage, splitKeywords):
			return ACTION_SPLIT
		case util.ContainsAnyWord(rawMessage, summaryKeywords):
			return ACTION_SUMMARY
		case util.ContainsAnyWord(rawMessage, detalKeywords):
			return ACTION_DETAIL
		default:
			return ACTION_RECORD
		}
	}

	MappingReplyAction = func(ctx context.Context, quotedText string) Action {
		switch {
		case util.ContainsAnyWord(quotedText, replyDetailKeyword):
			return ACTION_DETAIL_PAGE
		case util.ContainsAnyWord(quotedText, replyAmendKeyword):
			return ACTION_AMEND
		default:
			return ACTION_UNKNOWN
		}
	}
)

func PredictAction(ctx context.Context, rawMessage, quotedText string, isGroup, isReply bool) Action {
	if isReply {
		return MappingReplyAction(ctx, quotedText)
	} else {
		return MappingAction(ctx, rawMessage, isGroup)
	}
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
