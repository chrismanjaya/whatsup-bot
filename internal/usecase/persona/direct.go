package persona

import "whatsupbot/internal/constant"

// Direct has no personality: short, factual replies, no acks and no AI quips.
var Direct = &Persona{
	ID:          DirectID,
	Name:        "Direct",
	Description: "Short, factual replies. No chit-chat.",
	Aliases:     []string{"none", "off", "plain", "mati", "nonaktif", "matikan"},

	Errors:  directErrors(),
	Deleted: []string{"🗑️ Transaction deleted."},

	HelpIntro: "*Features*",
	Selected:  "Persona set to Direct. Replies will be short and to the point.",
}

// directErrorMessages are one fixed line per error code, shown after the same emoji as the default persona.
var directErrorMessages = map[int]string{
	// common errors
	constant.ErrInvalidRequest.Code:     "Message not recognized. Example: coffee 5k today. Send *help* to see all features.",
	constant.ErrInvalidGroup.Code:       "That transaction was recorded in another chat. Change it from that chat.",
	constant.ErrInvalidUser.Code:        "That transaction isn't yours. Only the person who recorded it can change it.",
	constant.ErrUserNotRegister.Code:    "You're not registered yet. Send: *register <name> <email>*",
	constant.ErrAlreadyRegister.Code:    "You're already registered.",
	constant.ErrTooManyRequests.Code:    "Too many requests right now. Please send that again in a minute.",
	constant.ErrServiceUnavailable.Code: "Service temporarily unavailable. Please send that again in a moment.",
	constant.ErrInternal.Code:           "Something went wrong. Please try again.",

	// report errors
	constant.ErrReportNotFound.Code:           "No transactions found for that period.",
	constant.ErrUnclearReportPeriod.Code:      "Period not recognized. Try: this month, last week, or 1-5 August.",
	constant.ErrInvalidReportPeriodRange.Code: "The period is too long. Use one month or less.",

	// transaction errors
	constant.ErrTransactionNotFound.Code:      "Transaction not found. It may have been deleted.",
	constant.ErrNotTransactionOwner.Code:      "That transaction belongs to someone else. Only its owner can change or delete it.",
	constant.ErrUnclearTransactionDate.Code:   "Date not recognized. Try: today, yesterday, or 5 Aug.",
	constant.ErrInvalidTransactionType.Code:   "Couldn't tell if this is income or expense. Please say which.",
	constant.ErrInvalidTransactionAmount.Code: "That amount doesn't look right. Example: coffee 25k",
	constant.ErrFutureTransactionDate.Code:    "Future dates can't be recorded. Use today or an earlier date.",
	constant.ErrTransactionUnparsed.Code:      "Couldn't process this one. Please send it again.",

	// integration errors
	constant.ErrPrivateChatOnly.Code: "Send *mcp* in a private chat, not in a group.",
}

// directErrors pairs each direct line with the error's emoji from Frankie's pools.
func directErrors() map[int]MessagePool {
	pools := make(map[int]MessagePool, len(directErrorMessages))
	for code, message := range directErrorMessages {
		pools[code] = MessagePool{
			Emoji:    frankieErrors[code].Emoji,
			Messages: []string{message},
		}
	}
	return pools
}
