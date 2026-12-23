package service

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	groupuc "whatsupbot/internal/usecase/group"
	integrationuc "whatsupbot/internal/usecase/integration"
	interpreteruc "whatsupbot/internal/usecase/interpreter"
	personauc "whatsupbot/internal/usecase/persona"
	predictionuc "whatsupbot/internal/usecase/prediction"
	"whatsupbot/internal/usecase/render"
	reportuc "whatsupbot/internal/usecase/report"
	settlementuc "whatsupbot/internal/usecase/settlement"
	transactionuc "whatsupbot/internal/usecase/transaction"
	useruc "whatsupbot/internal/usecase/user"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

type Chatbot struct {
	// interpreter: message text -> typed usecase requests
	interpreter *interpreteruc.Interpreter

	// group usecase
	validateGroup *groupuc.Validate

	// transaction usecase
	recordTransaction *transactionuc.Record
	amendTransaction  *transactionuc.Amend

	// settlement usecase
	splitTransaction *settlementuc.Split
	getBalance       *settlementuc.GetBalance
	recordSettlement *settlementuc.Record
	amendSettlement  *settlementuc.Amend

	// record batcher
	recordBatcher *RecordBatcher

	// user usecase
	registerUser *useruc.Register
	validateUser *useruc.Validate
	setPersona   *useruc.SetPersona

	// report usecase
	getDetailReport  *reportuc.GetDetail
	getSummaryReport *reportuc.GetSummary

	// integration usecase
	generateMCPToken *integrationuc.GenerateMCPToken

	// web session usecase
	issueWebLogin *websessionuc.IssueLogin
	logoutAllWeb  *websessionuc.LogoutAll

	// persona usecase
	picker *personauc.Picker
}

func NewChatbot(
	interpreter *interpreteruc.Interpreter,
	validateGroup *groupuc.Validate,
	recordTransaction *transactionuc.Record,
	amendTransaction *transactionuc.Amend,
	splitTransaction *settlementuc.Split,
	getBalance *settlementuc.GetBalance,
	recordSettlement *settlementuc.Record,
	amendSettlement *settlementuc.Amend,
	recordBatcher *RecordBatcher,
	registerUser *useruc.Register,
	validateUser *useruc.Validate,
	setPersona *useruc.SetPersona,
	getDetailReport *reportuc.GetDetail,
	getSummaryReport *reportuc.GetSummary,
	generateMCPToken *integrationuc.GenerateMCPToken,
	issueWebLogin *websessionuc.IssueLogin,
	logoutAllWeb *websessionuc.LogoutAll,
	picker *personauc.Picker,
) *Chatbot {
	return &Chatbot{
		interpreter:       interpreter,
		validateGroup:     validateGroup,
		recordTransaction: recordTransaction,
		amendTransaction:  amendTransaction,
		splitTransaction:  splitTransaction,
		getBalance:        getBalance,
		recordSettlement:  recordSettlement,
		amendSettlement:   amendSettlement,
		recordBatcher:     recordBatcher,
		registerUser:      registerUser,
		validateUser:      validateUser,
		setPersona:        setPersona,
		getDetailReport:   getDetailReport,
		getSummaryReport:  getSummaryReport,
		generateMCPToken:  generateMCPToken,
		issueWebLogin:     issueWebLogin,
		logoutAllWeb:      logoutAllWeb,
		picker:            picker,
	}
}

type IncomingMessage struct {
	MessageID  string
	ChatJID    string
	SenderJID  string
	ReceivedAt time.Time
	Text       string
	StanzaID   string
	QuotedText string
	IsReply    bool
	IsGroup    bool
	GroupName  string // empty when unknown

	// SenderAltJID is the sender's other WhatsApp ID, empty when unknown. It can be a phone number, so it is never logged.
	SenderAltJID string `json:"-"`

	// MentionedJIDs are the mentioned members, by every ID WhatsApp knows them by.
	MentionedJIDs []string
}

var (
	successCode        *constant.ErrCode
	undefinedErrorCode *constant.ErrCode
)

func (s *Chatbot) ProcessIncomingMessage(ctx context.Context, message *IncomingMessage) []render.Reply {
	util.LogInfo("message received", message)

	var (
		err    error
		action predictionuc.Action
		group  *domain.Group
		user   *domain.User
	)

	// get action
	action = s.predictAction(ctx, message)

	// help works for everyone, registered or not, in any chat; the user is only read for the persona setting
	if action == predictionuc.ACTION_HELP {
		user, _ = s.validateUser.Execute(ctx, message.SenderJID, message.SenderAltJID)
		p := personauc.Of(user)
		return render.RenderHelp(p.HelpIntro, p.Name, message.IsGroup)
	}

	// validate user
	if action != predictionuc.ACTION_REGISTRATION {
		if user, err = s.validateUser.Execute(ctx, message.SenderJID, message.SenderAltJID); err != nil {
			util.LogError("validate user failed", err, "chat_jid", message.SenderJID)

			return s.handleErrorEvent(ctx, message.SenderJID, nil, constant.ErrUserNotRegister)
		}
	}

	// validate group
	if message.IsGroup {
		// join as the ID they registered with, which may not be the one this chat uses
		memberJID := message.SenderJID
		if user != nil {
			memberJID = user.JID
		}
		if group, err = s.validateGroup.Execute(ctx, message.ChatJID, memberJID, message.GroupName); err != nil {
			util.LogError("validate group failed", err, "chat_jid", message.ChatJID, "sender_jid", message.SenderJID)

			return s.handleErrorEvent(ctx, message.SenderJID, user, constant.ErrInvalidGroup)
		}
	}

	if message.IsGroup && action == predictionuc.ACTION_SPLIT {
		return s.SplitTransaction(ctx, message.SenderJID, user, group)
	}

	// process action
	switch action {
	case predictionuc.ACTION_REGISTRATION:
		return s.RegisterUser(ctx, message)

	case predictionuc.ACTION_SUMMARY:
		return s.GetSummaryReport(ctx, message.SenderJID, message.Text, user, group)

	case predictionuc.ACTION_DETAIL:
		return s.GetDetailReport(ctx, message.SenderJID, message.Text, message.QuotedText, user, group, true)

	case predictionuc.ACTION_DETAIL_PAGE:
		return s.GetDetailReport(ctx, message.SenderJID, message.Text, message.QuotedText, user, group, false)

	case predictionuc.ACTION_AMEND:
		return s.AmendTransaction(ctx, message.SenderJID, message.Text, user, message.StanzaID)

	case predictionuc.ACTION_RECORD:
		return s.EnqueueRecordTransaction(ctx, message, user, group)

	case predictionuc.ACTION_SETTLE:
		return s.Settle(ctx, message, user, group)

	case predictionuc.ACTION_AMEND_SETTLE:
		return s.AmendSettlement(ctx, message, user, group)

	case predictionuc.ACTION_MCP:
		return s.GenerateMCPToken(ctx, message.SenderJID, user, message.IsGroup)

	case predictionuc.ACTION_WEB:
		return s.IssueWebLogin(ctx, message.SenderJID, user, group)

	case predictionuc.ACTION_WEB_LOGOUT:
		return s.LogoutWeb(ctx, message.SenderJID, user)

	case predictionuc.ACTION_PERSONA:
		return s.SetPersona(ctx, message.SenderJID, message.Text, user)

	default:
		return s.handleErrorEvent(ctx, message.SenderJID, user, constant.ErrInvalidRequest)

	}
}

// RegisterUser registers the sender. In a group they also join it at once: the group check before this ran while they were still unknown.
func (s *Chatbot) RegisterUser(ctx context.Context, message *IncomingMessage) []render.Reply {
	jid := message.SenderJID

	// already registered from a chat that uses their other ID
	if known, err := s.validateUser.Execute(ctx, message.SenderJID, message.SenderAltJID); err == nil {
		jid = known.JID
	}

	registeredUser, err := s.registerUser.Execute(ctx, jid, message.Text)
	if err == nil && registeredUser != nil {
		if message.IsGroup {
			// not fatal: their next message in the group adds them too
			if _, err := s.validateGroup.Execute(ctx, message.ChatJID, jid, message.GroupName); err != nil {
				util.LogError("join group after register failed", err, "user_id", registeredUser.ID)
			}
		}

		registerResponse := render.NewRegisterResponseSuccess(
			ctx,
			registeredUser,
		)
		return registerResponse.RenderSuccess()
	}

	return s.handleErrorEvent(ctx, jid, registeredUser, err)
}

func (s *Chatbot) SplitTransaction(ctx context.Context, jid string, user *domain.User, group *domain.Group) []render.Reply {
	result, err := s.splitTransaction.Execute(ctx, group)
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}
	return render.RenderSplit(result)
}

// Settle shows the group's balance, or records a payment between the sender and another member.
func (s *Chatbot) Settle(ctx context.Context, message *IncomingMessage, user *domain.User, group *domain.Group) []render.Reply {
	jid := message.SenderJID

	command, _ := predictionuc.ParseSettleCommand(message.Text)
	if command.IsShow {
		balance, err := s.getBalance.Execute(ctx, group)
		if err != nil {
			return s.handleErrorEvent(ctx, jid, user, err)
		}
		return render.RenderBalance(balance)
	}

	member := settlementuc.MemberRef{Name: command.Member}
	if command.Member != "" {
		member.JIDs = message.MentionedJIDs
	}

	result, err := s.recordSettlement.Execute(ctx, settlementuc.RecordRequest{
		User:       user,
		Group:      group,
		Amount:     command.Amount,
		IsAll:      command.IsAll,
		IsReceived: command.IsReceived,
		Member:     member,
		ReceivedAt: message.ReceivedAt,
	})
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}
	return render.RenderSettlements(result.Settlements, result.Balance)
}

// AmendSettlement applies a reply to a settlement confirmation: a new amount, or delete.
func (s *Chatbot) AmendSettlement(ctx context.Context, message *IncomingMessage, user *domain.User, group *domain.Group) []render.Reply {
	jid := message.SenderJID

	change, ok := predictionuc.ParseSettlementChange(message.Text)
	if !ok {
		return s.handleErrorEvent(ctx, jid, user, constant.ErrUnclearSettlementChange)
	}

	result, err := s.amendSettlement.Execute(ctx, settlementuc.AmendRequest{
		User:      user,
		Group:     group,
		MessageID: message.StanzaID,
		Amount:    change.Amount,
		IsDelete:  change.IsDelete,
	})
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}

	if change.IsDelete {
		return render.RenderSettlementDeleted(result.Balance)
	}
	return render.RenderSettlements(result.Settlements, result.Balance)
}

func (s *Chatbot) GetSummaryReport(ctx context.Context, jid string, rawText string, user *domain.User, group *domain.Group) []render.Reply {
	query, err := s.interpreter.ParseSummary(ctx, rawText)
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}

	result, err := s.getSummaryReport.Execute(ctx, reportuc.SummaryRequest{
		User:   user,
		Group:  group,
		Period: query.Period,
		Type:   query.Type,
	})
	if err == nil && result != nil {
		topExpenseCategory, _ := result.ExpenseInfo.GetTopTransaction()
		topIncomeCategory, _ := result.IncomeInfo.GetTopTransaction()

		topExpenseTransaction := result.ExpenseInfo.GetHighestTransaction()
		topIncomeTransaction := result.IncomeInfo.GetHighestTransaction()

		summaryExpense := render.NewSummaryInfo(
			result.ExpenseInfo.Total,
			result.ExpenseInfo.Count,
			topExpenseCategory,
			topExpenseTransaction,
		)

		summaryIncome := render.NewSummaryInfo(
			result.IncomeInfo.Total,
			result.IncomeInfo.Count,
			topIncomeCategory,
			topIncomeTransaction,
		)

		reportSummaryResponse := render.NewReportSummaryResponseSuccess(
			ctx,
			result.Transactions,
			result.TransactionPeriod,
			summaryExpense,
			summaryIncome,
		)
		return reportSummaryResponse.RenderSuccess()
	}
	return s.handleErrorEvent(ctx, jid, user, err)
}

// GetDetailReport lists transactions: a new request (isFirstPage) is read by the AI parser, a reply to a page by rules on the quoted page.
func (s *Chatbot) GetDetailReport(ctx context.Context, jid string, rawText, quotedText string, user *domain.User, group *domain.Group, isFirstPage bool) []render.Reply {
	var (
		query *interpreteruc.PageQuery
		err   error
	)
	if isFirstPage {
		query, err = s.interpreter.ParseDetail(ctx, rawText)
	} else {
		query, err = s.interpreter.ParseDetailPage(rawText, quotedText)
	}
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}

	result, err := s.getDetailReport.Execute(ctx, reportuc.DetailRequest{
		User:   user,
		Group:  group,
		Period: query.Period,
		Page:   query.Page,
	})
	if err == nil && result != nil {
		reportDetailResponse := render.NewReportDetailResponseSuccess(
			ctx,
			result.Transactions,
			result.Page.TotalPage,
			result.Page.CurrentPage,
			result.Page.Period,
			result.Page.Start,
			result.Page.End,
			result.Page.TotalCount,
		)
		return reportDetailResponse.RenderSuccess()
	}
	return s.handleErrorEvent(ctx, jid, user, err)
}

// AmendTransaction applies a reply to a transaction confirmation: find the replied transaction, read what the reply asks, then apply it.
func (s *Chatbot) AmendTransaction(ctx context.Context, jid string, rawText string, user *domain.User, messageID string) []render.Reply {
	target, err := s.amendTransaction.Target(ctx, user, messageID)
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}

	action, change, err := s.interpreter.ParseAmend(ctx, rawText, target)
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}

	result, err := s.amendTransaction.Execute(ctx, transactionuc.AmendRequest{
		User:   user,
		Target: target,
		Action: action,
		Change: change,
	})
	if err == nil && result != nil {
		isDeleted := result.Outcome == transactionuc.AmendOutcomeDeleted

		deletedMessage := ""
		if isDeleted {
			deletedMessage = s.picker.PickDeleted(jid, personaIDOf(user))
		}

		amendResponse := render.NewAmendResponseSuccess(
			ctx,
			result.Transaction,
			result.Outcome == transactionuc.AmendOutcomeUpdated,
			isDeleted,
			deletedMessage,
		)
		return amendResponse.RenderSuccess()
	}
	return s.handleErrorEvent(ctx, jid, user, err)
}

// EnqueueRecordTransaction queues the message for the next batch parse; the confirmation arrives later through RunRecordBatcher.
func (s *Chatbot) EnqueueRecordTransaction(ctx context.Context, message *IncomingMessage, user *domain.User, group *domain.Group) []render.Reply {
	// validate user
	isValidUser, userID := transactionuc.ValidateUser(user)
	if !isValidUser {
		return s.handleErrorEvent(ctx, message.SenderJID, user, constant.ErrInvalidUser)
	}

	// validate group
	var groupID *int64
	if isGroup, id := transactionuc.ValidateGroup(group); isGroup {
		groupID = &id
	}

	// a message without an amount is likely a request the AI will redirect, not a record: it waits with a typing indicator instead of the record ack
	isSilent := !predictionuc.ContainsAmount(message.Text)

	// enqueue message
	isQueued, needAck := s.recordBatcher.Enqueue(RecordMessage{
		UserID:     userID,
		GroupID:    groupID,
		MessageID:  message.MessageID,
		ChatJID:    message.ChatJID,
		SenderJID:  message.SenderJID,
		Text:       message.Text,
		ReceivedAt: message.ReceivedAt,

		User:  user,
		Group: group,

		PersonaID: personaIDOf(user),
		QuipVoice: personauc.Of(user).Voice(),

		IsSilent: isSilent,
	})
	if !isQueued {
		return s.handleErrorEvent(ctx, message.SenderJID, user, constant.ErrInvalidRequest)
	}

	ack := ""
	if needAck {
		ack = s.picker.PickAck(message.SenderJID, personaIDOf(user))
	}

	return render.RenderRecordAccepted(ack, isSilent)
}

// predictAction routes a message. A reply to a transaction or settlement confirmation is recognised by the replied message's ID, whatever the quoted text says; everything else goes through the prediction rules.
func (s *Chatbot) predictAction(ctx context.Context, message *IncomingMessage) predictionuc.Action {
	if message.IsReply {
		isConfirmation, err := s.amendTransaction.IsConfirmation(ctx, message.StanzaID)
		if err != nil {
			util.LogError("lookup replied message failed", err, "chat_jid", message.ChatJID)
		}
		if isConfirmation {
			return predictionuc.ACTION_AMEND
		}

		if isConfirmation, err = s.amendSettlement.IsConfirmation(ctx, message.StanzaID); err != nil {
			util.LogError("lookup replied settlement failed", err, "chat_jid", message.ChatJID)
		}
		if isConfirmation {
			return predictionuc.ACTION_AMEND_SETTLE
		}
	}

	return predictionuc.PredictAction(
		ctx,
		message.Text,
		message.QuotedText,
		message.IsGroup,
		message.IsReply,
	)
}

// ProcessRedirect answers a message the record parser found was not a record but a summary, list or help request. It first removes the pending reaction, if the message got one when it was queued.
func (s *Chatbot) ProcessRedirect(ctx context.Context, delivery RecordDelivery) []render.Reply {
	message := delivery.Message
	util.LogInfo("record message redirected", "intent", delivery.Redirect, "message_id", message.MessageID)

	var replies []render.Reply
	switch delivery.Redirect {
	case domain.IntentSummary:
		replies = s.GetSummaryReport(ctx, message.SenderJID, message.Text, message.User, message.Group)
	case domain.IntentList:
		replies = s.GetDetailReport(ctx, message.SenderJID, message.Text, "", message.User, message.Group, true)
	case domain.IntentHelp:
		p := personauc.Of(message.User)
		replies = render.RenderHelp(p.HelpIntro, p.Name, message.Group != nil)
	default:
		replies = s.handleErrorEvent(ctx, message.SenderJID, message.User, constant.ErrInvalidRequest)
	}

	return append([]render.Reply{{RemoveReaction: true}}, replies...)
}

// RunRecordBatcher flushes queued record messages until ctx is done, handing each finished message to deliver.
func (s *Chatbot) RunRecordBatcher(ctx context.Context, deliver func(context.Context, RecordDelivery)) {
	s.recordBatcher.Run(ctx, deliver)
}

// IssueWebLogin sends the user a one-time link to the website.
func (s *Chatbot) IssueWebLogin(ctx context.Context, jid string, user *domain.User, group *domain.Group) []render.Reply {
	result, err := s.issueWebLogin.Execute(ctx, user, group)
	if err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}
	return render.RenderWebLogin(result, user)
}

// LogoutWeb signs the user out of the website on every device.
func (s *Chatbot) LogoutWeb(ctx context.Context, jid string, user *domain.User) []render.Reply {
	if err := s.logoutAllWeb.Execute(ctx, user); err != nil {
		return s.handleErrorEvent(ctx, jid, user, err)
	}
	return render.RenderWebLogout()
}

func (s *Chatbot) GenerateMCPToken(ctx context.Context, jid string, user *domain.User, isGroup bool) []render.Reply {
	result, err := s.generateMCPToken.Execute(ctx, user, isGroup)
	if err == nil && result != nil {
		mcpTokenResponse := render.NewMCPTokenResponseSuccess(
			ctx,
			result.MCPURL,
			result.Token,
		)
		return mcpTokenResponse.RenderSuccess()
	}

	return s.handleErrorEvent(ctx, jid, user, err)
}

// SetPersona switches the sender to the persona named by "persona <name|number>". A bare "persona", or a choice that matches no persona, shows the menu.
func (s *Chatbot) SetPersona(ctx context.Context, jid, rawText string, user *domain.User) []render.Reply {
	choice, hasChoice := predictionuc.ParsePersonaCommand(rawText)
	if !hasChoice {
		return renderPersonaMenu(user, "")
	}

	selected, found := personauc.Find(choice)
	if !found {
		return renderPersonaMenu(user, choice)
	}

	updated, err := s.setPersona.Execute(ctx, user, string(selected.ID))
	if err == nil && updated != nil {
		return render.RenderPersonaSelected(selected.Selected)
	}

	return s.handleErrorEvent(ctx, jid, user, err)
}

func renderPersonaMenu(user *domain.User, unknownChoice string) []render.Reply {
	current := personauc.Of(user)

	options := make([]render.PersonaOption, 0, len(personauc.All()))
	for i, p := range personauc.All() {
		options = append(options, render.PersonaOption{
			Number:      i + 1,
			ID:          string(p.ID),
			Name:        p.Name,
			Description: p.Description,
			IsCurrent:   p.ID == current.ID,
		})
	}

	return render.RenderPersonaMenu(options, unknownChoice)
}

func (s *Chatbot) UpdateMessageID(ctx context.Context, transactionID int64, messageID string) error {
	return s.recordTransaction.UpdateMessageID(ctx, transactionID, messageID)
}

func (s *Chatbot) UpdateSettlementMessageID(ctx context.Context, settlementID int64, messageID string) error {
	return s.recordSettlement.UpdateMessageID(ctx, settlementID, messageID)
}

func mappingResponseCode(err error) *constant.ErrCode {
	if err == nil {
		return successCode
	}

	code, isDefined := util.CodeOf(err)
	if !isDefined {
		return undefinedErrorCode
	}

	return code
}

// personaIDOf is the ID of user's persona; a nil user (not registered yet) or an unknown stored ID gets the default.
func personaIDOf(user *domain.User) string {
	return string(personauc.Of(user).ID)
}

// handleErrorEvent renders err for the sender in their persona's voice (nil user: the default persona).
func (s *Chatbot) handleErrorEvent(ctx context.Context, jid string, user *domain.User, err error) []render.Reply {
	errorCode := mappingResponseCode(err)
	errorMessage := s.picker.Pick(jid, errorCode, personaIDOf(user))
	errorResponse := render.NewResponseError(ctx, errorCode, errorMessage)
	return errorResponse.RenderError()
}
