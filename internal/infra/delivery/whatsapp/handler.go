package whatsapp

import (
	"context"
	"log/slog"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	whatsapp_client "whatsupbot/internal/infra/external/whatsapp"
	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/usecase/render"
	"whatsupbot/internal/util"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

const (
	// The pause between consecutive data messages of one response (a Reply with Typing set gets a typing pause instead).
	sendInterval = 250 * time.Millisecond

	// How long a chat's worker waits for another message before it exits (see chatQueue).
	chatIdle = 5 * time.Minute

	typingBase    = 700 * time.Millisecond
	typingPerRune = 20 * time.Millisecond
	typingMax     = 2 * time.Second
)

type Handler struct {
	whatsapp       *whatsapp_client.Client
	queue          *chatQueue
	groupNames     *groupNames
	chatbotService *service.Chatbot
	loginAnnouncer *service.LoginAnnouncer

	// record batcher and login announcer goroutines, started by Connect and drained by Disconnect
	workerWG sync.WaitGroup
}

// replyTarget is the incoming message a reaction or quoted reply points at.
type replyTarget struct {
	chat      types.JID
	sender    types.JID
	messageID string
	text      string

	replied *replyTarget // the message the incoming one replied to, if any
}

func NewHandler(
	whatsapp *whatsapp_client.Client,
	chatbotService *service.Chatbot,
	loginAnnouncer *service.LoginAnnouncer,
) *Handler {
	return &Handler{
		whatsapp:       whatsapp,
		queue:          newChatQueue(chatIdle),
		groupNames:     newGroupNames(whatsapp),
		chatbotService: chatbotService,
		loginAnnouncer: loginAnnouncer,
	}
}

func (h *Handler) Client() *whatsapp_client.Client {
	return h.whatsapp
}

func (h *Handler) Register() {
	h.whatsapp.Client().AddEventHandler(h.handleEvent)
}

// Connect connects to WhatsApp and starts the record batcher and the login announcer, which run until ctx is cancelled.
func (h *Handler) Connect(ctx context.Context) error {
	if err := h.whatsapp.Connect(ctx); err != nil {
		return err
	}

	h.workerWG.Go(func() { h.loginAnnouncer.Run(ctx, h.sendPrivate) })

	h.workerWG.Add(1)
	go func() {
		defer h.workerWG.Done()
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic", "where", "record batcher", "panic", r, "stack", string(debug.Stack()))
			}
		}()
		h.chatbotService.RunRecordBatcher(ctx, h.deliverRecord)
	}()

	return nil
}

// Disconnect waits for the goroutines of Connect to stop (cancel Connect's ctx first), then disconnects.
func (h *Handler) Disconnect() {
	h.workerWG.Wait()
	h.whatsapp.Disconnect()
}

func (h *Handler) handleEvent(event interface{}) {
	if groupInfo, ok := event.(*events.GroupInfo); ok {
		if groupInfo.Name != nil {
			h.groupNames.set(groupInfo.JID, groupInfo.Name.Name)
		}
		return
	}

	eventMessage, ok := event.(*events.Message)
	if !ok {
		return
	}

	if eventMessage.Info.IsFromMe {
		// ignore self chat
		return
	}

	// parse to incoming message; ignore non-text events (stickers, media, reactions)
	message := parseIncomingMessage(eventMessage)
	if message == nil {
		return
	}

	// add to queue
	chatJID := eventMessage.Info.Chat
	target := replyTarget{
		chat:      chatJID,
		sender:    eventMessage.Info.Sender.ToNonAD(),
		messageID: eventMessage.Info.ID,
		text:      message.Text,
		replied:   h.repliedTarget(eventMessage, message),
	}
	h.queue.enqueue(chatJID.String(), func() {
		h.process(context.Background(), chatJID, target, message)
	})
}

// repliedTarget points at the message the incoming one replied to, e.g. the bot's transaction confirmation. A reply with no participant comes from a direct chat, where the quoted message is the bot's own.
func (h *Handler) repliedTarget(eventMessage *events.Message, message *service.IncomingMessage) *replyTarget {
	if !message.IsReply {
		return nil
	}

	sender := types.EmptyJID
	if participant := eventMessage.Message.GetExtendedTextMessage().GetContextInfo().GetParticipant(); participant != "" {
		parsed, err := types.ParseJID(participant)
		if err != nil {
			util.LogError("parse replied participant failed", err, "chat_jid", eventMessage.Info.Chat.String())
			return nil
		}
		sender = parsed
	} else if ownID := h.whatsapp.Client().Store.ID; ownID != nil {
		sender = ownID.ToNonAD()
	}

	return &replyTarget{
		chat:      eventMessage.Info.Chat,
		sender:    sender,
		messageID: message.StanzaID,
		text:      message.QuotedText,
	}
}

func (h *Handler) process(ctx context.Context, chatJID types.JID, target replyTarget, message *service.IncomingMessage) {
	h.composing(ctx, chatJID, true)

	if message.SenderAltJID == "" {
		message.SenderAltJID = h.alternateJID(ctx, target.sender)
	}
	if message.IsGroup {
		message.GroupName = h.groupNames.get(ctx, chatJID)
		message.MentionedJIDs = h.withAlternateJIDs(ctx, message.MentionedJIDs)
	}

	// chatbot service
	replies := h.chatbotService.ProcessIncomingMessage(ctx, message)

	h.sendReplies(ctx, target, replies, true)
}

// withAlternateJIDs adds the other ID of each mentioned member. WhatsApp knows a person by phone number and by a hidden ID, and a mention may use the one they did not register with.
func (h *Handler) withAlternateJIDs(ctx context.Context, jids []string) []string {
	result := jids
	for _, value := range jids {
		jid, err := types.ParseJID(value)
		if err != nil {
			continue
		}

		if alternate := h.alternateJID(ctx, jid); alternate != "" {
			result = append(result, alternate)
		}
	}
	return result
}

// alternateJID returns the other ID WhatsApp knows a person by, or empty when unknown.
func (h *Handler) alternateJID(ctx context.Context, jid types.JID) string {
	alternate, err := h.whatsapp.Client().Store.GetAltJID(ctx, jid)
	if err != nil {
		util.LogWarn("lookup alternate jid failed", err)
		return ""
	}
	if alternate.IsEmpty() {
		return ""
	}
	return alternate.ToNonAD().String()
}

// deliverRecord answers a record message once its batch is parsed, through the chat's queue so it stays in order with that chat's other replies. It skips the typing pause: the answer is already late, and pausing per line would hold up instant replies (amend, reports) queued behind it in the same chat.
func (h *Handler) deliverRecord(ctx context.Context, delivery service.RecordDelivery) {
	chatJID, err := types.ParseJID(delivery.Message.ChatJID)
	if err != nil {
		util.LogError("parse chat jid failed", err, "chat_jid", delivery.Message.ChatJID)
		return
	}

	senderJID, err := types.ParseJID(delivery.Message.SenderJID)
	if err != nil {
		util.LogError("parse sender jid failed", err, "chat_jid", delivery.Message.ChatJID)
		return
	}

	target := replyTarget{
		chat:      chatJID,
		sender:    senderJID,
		messageID: delivery.Message.MessageID,
		text:      delivery.Message.Text,
	}

	h.queue.enqueue(chatJID.String(), func() {
		replies := delivery.Replies
		if delivery.Redirect != "" {
			// answered now, in the chat's order, rather than inside the batcher's flush
			replies = h.chatbotService.ProcessRedirect(ctx, delivery)
		}
		h.sendReplies(ctx, target, replies, false)
	})
}

// sendReplies sends replies in order; withTyping shows a typing pause before each text reply.
func (h *Handler) sendReplies(ctx context.Context, target replyTarget, replies []render.Reply, withTyping bool) {
	var (
		startTyping = time.Now()
		hasText     bool
		keepTyping  bool
	)

	for _, reply := range replies {
		if reply.KeepTyping {
			keepTyping = true
			h.composing(ctx, target.chat, true)
			continue
		}

		if reply.Reaction != "" || reply.RemoveReaction {
			h.react(ctx, target, reply.Reaction) // an empty reaction removes the previous one
			continue
		}

		hasText = true
		if withTyping {
			h.typing(ctx, target.chat, reply.Text, startTyping)
			startTyping = time.Now()
		}
		h.send(ctx, target, reply)

		time.Sleep(sendInterval)
	}

	if withTyping && !hasText && !keepTyping {
		h.composing(ctx, target.chat, false)
	}
}

func (h *Handler) composing(ctx context.Context, chatJID types.JID, isProcessing bool) {
	var state types.ChatPresence
	if isProcessing {
		state = types.ChatPresenceComposing
	} else {
		state = types.ChatPresencePaused
	}

	if err := h.whatsapp.Client().SendChatPresence(ctx, chatJID, state, types.ChatPresenceMediaText); err != nil {
		util.LogError("send typing presence failed", err, "chat_jid", chatJID.String())
	}
}

func (h *Handler) typing(ctx context.Context, chatJID types.JID, text string, typingSince time.Time) {
	h.composing(ctx, chatJID, true)
	time.Sleep(typingDuration(text, typingSince))
}

func (h *Handler) send(ctx context.Context, target replyTarget, reply render.Reply) {
	if reply.Private != "" {
		if _, err := h.whatsapp.Client().SendMessage(ctx, target.sender, &waE2E.Message{Conversation: proto.String(reply.Private)}); err != nil {
			util.LogError("send private reply failed", err, "chat_jid", target.chat.String())
			reply.Text = reply.PrivateFailed
		}
	}

	msg := &waE2E.Message{Conversation: proto.String(reply.Text)}
	switch {
	case reply.IsQuotedReplied && target.replied != nil:
		msg = quotedMessage(reply.Text, *target.replied)
	case reply.IsQuoted || reply.IsQuotedReplied:
		msg = quotedMessage(reply.Text, target)
	}

	resp, err := h.whatsapp.Client().SendMessage(ctx, target.chat, msg)
	if err != nil {
		util.LogError("send reply failed", err, "chat_jid", target.chat.String())
		return
	}

	// update transaction message ID
	if reply.Metadata.Transaction != nil {
		if err := h.chatbotService.UpdateMessageID(ctx, reply.Metadata.Transaction.ID, resp.ID); err != nil {
			util.LogError("update transaction message id failed", err, "chat_jid", target.chat.String())
		}
	}

	// update settlement message ID
	if reply.Metadata.Settlement != nil {
		if err := h.chatbotService.UpdateSettlementMessageID(ctx, reply.Metadata.Settlement.ID, resp.ID); err != nil {
			util.LogError("update settlement message id failed", err, "chat_jid", target.chat.String())
		}
	}
}

// sendPrivate sends a user a message that answers nothing they sent.
func (h *Handler) sendPrivate(ctx context.Context, jid, text string) error {
	target, err := types.ParseJID(jid)
	if err != nil {
		return util.Wrap(err, "parse user jid failed")
	}

	if _, err := h.whatsapp.Client().SendMessage(ctx, target, &waE2E.Message{Conversation: proto.String(text)}); err != nil {
		return util.Wrap(err, "send private message failed")
	}
	return nil
}

func quotedMessage(text string, quoted replyTarget) *waE2E.Message {
	return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: proto.String(text),
		ContextInfo: &waE2E.ContextInfo{
			StanzaID:      proto.String(quoted.messageID),
			Participant:   proto.String(quoted.sender.String()),
			QuotedMessage: &waE2E.Message{Conversation: proto.String(quoted.text)},
		},
	}}
}

// react sets the bot's reaction on the target message; a new reaction replaces the previous one.
func (h *Handler) react(ctx context.Context, target replyTarget, reaction string) {
	msg := h.whatsapp.Client().BuildReaction(target.chat, target.sender, target.messageID, reaction)
	if _, err := h.whatsapp.Client().SendMessage(ctx, target.chat, msg); err != nil {
		util.LogError("send reaction failed", err, "chat_jid", target.chat.String())
	}
}

func parseIncomingMessage(eventMessage *events.Message) *service.IncomingMessage {
	var (
		chatJID   = eventMessage.Info.Chat
		senderJID = eventMessage.Info.Sender.ToNonAD().String()

		text = eventMessage.Message.GetConversation()

		extended   = eventMessage.Message.GetExtendedTextMessage()
		stanzaID   = ""
		quotedText = ""

		mentioned []string

		isGroup bool
		isReply bool
	)

	// reply message
	if extended != nil {
		if text == "" {
			text = extended.GetText()
		}
		if ctxInfo := extended.GetContextInfo(); ctxInfo != nil {
			stanzaID = ctxInfo.GetStanzaID()
			mentioned = ctxInfo.GetMentionedJID()
			if quotedMessage := ctxInfo.GetQuotedMessage(); quotedMessage != nil {
				quotedText = quotedMessage.GetConversation()
				if quotedText == "" {
					quotedText = quotedMessage.GetExtendedTextMessage().GetText()
				}
			}
		}
	}

	senderAltJID := ""
	if alternate := eventMessage.Info.SenderAlt; !alternate.IsEmpty() {
		senderAltJID = alternate.ToNonAD().String()
	}

	text = strings.TrimSpace(text)
	if text == "" {
		// invalid message
		return nil
	}

	isGroup = strings.HasSuffix(chatJID.String(), "@g.us")

	if stanzaID != "" {
		isReply = true
	}

	return &service.IncomingMessage{
		MessageID:  eventMessage.Info.ID,
		ChatJID:    chatJID.String(),
		SenderJID:  senderJID,
		ReceivedAt: eventMessage.Info.Timestamp.In(util.Jakarta),
		Text:       text,
		StanzaID:   stanzaID,
		QuotedText: quotedText,
		IsReply:    isReply,
		IsGroup:    isGroup,

		SenderAltJID:  senderAltJID,
		MentionedJIDs: mentioned,
	}
}
