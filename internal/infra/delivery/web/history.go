package web

import (
	"fmt"
	"time"

	"whatsupbot/internal/domain"
	spaceuc "whatsupbot/internal/usecase/space"
	"whatsupbot/internal/util"
)

type (
	historyData struct {
		Days     []historyDay
		OlderURL string
	}

	historyDay struct {
		Title   string
		Changes []changeData
	}

	changeData struct {
		Action string // css class
		Icon   string
		Who    string
		Verb   string
		Text   string
		Lines  []string
		Time   string
	}

	actionLook struct {
		Verb string
		Icon string
	}
)

var actionLooks = map[domain.EventAction]actionLook{
	domain.EventActionAdd:     {"added", "M12 5v14M5 12h14"},
	domain.EventActionUpdate:  {"updated", "M5 19l1-4L16 5l3 3L9 18z"},
	domain.EventActionDelete:  {"deleted", "M5 7h14M10 7V4h4v3M7 7l1 13h8l1-13"},
	domain.EventActionRestore: {"restored", "M4 9h10a5 5 0 0 1 0 10h-3M4 9l4-4M4 9l4 4"},
}

// A settle-up is worded apart from an expense, and a new one has its own icon and colour.
const actionSettle = "settle"

func newHistoryData(result *spaceuc.HistoryResult, reader *domain.User, s state, today time.Time) historyData {
	p := people{reader: reader, members: result.Members}

	var data historyData
	for _, change := range result.Changes {
		title := dayLabel(change.CreatedAt, today)
		if len(data.Days) == 0 || data.Days[len(data.Days)-1].Title != title {
			data.Days = append(data.Days, historyDay{Title: title})
		}
		day := &data.Days[len(data.Days)-1]
		day.Changes = append(day.Changes, newChangeData(change, p, today))
	}

	if result.NextID > 0 {
		data.OlderURL = fmt.Sprintf("%s&%s=%d", s.url(), paramBefore, result.NextID)
	}
	return data
}

func newChangeData(change spaceuc.Change, p people, today time.Time) changeData {
	current := change.Current()
	look := actionLooks[change.Action]
	data := changeData{
		Action: string(change.Action),
		Icon:   look.Icon,
		Who:    p.find(change.ActorID).Name,
		Verb:   look.Verb,
		Text:   current.Description,
		Time:   change.CreatedAt.In(util.Jakarta).Format("15:04"),
	}
	isSettlement := change.EntityType == domain.EventEntitySettlement
	if isSettlement {
		if change.Action == domain.EventActionAdd {
			data.Action, data.Icon, data.Verb = actionSettle, settlementLook.Icon, "recorded"
		}
		data.Verb += " a settle-up:"
		data.Text = p.paid(current.FromUserID, current.ToUserID)
	}

	if change.Before != nil && change.After != nil {
		data.Lines = compareSnapshots(*change.Before, *change.After, today)
		return data
	}
	facts := rupiah(current.Amount)
	if current.Type == domain.Income {
		facts = "Income " + facts
	}
	if !isSettlement {
		facts += ", " + lookOf(current.Category).Label
	}
	data.Lines = []string{facts + ", " + dateLabel(current.Date(), today)}
	return data
}

func typeLabel(kind domain.TransactionType) string {
	if kind == domain.Income {
		return "Income"
	}
	return "Expense"
}

// compareSnapshots says what an update changed.
func compareSnapshots(before, after spaceuc.Snapshot, today time.Time) []string {
	var lines []string
	add := func(name, from, to string) {
		if from != to {
			lines = append(lines, name+" changed from "+from+" to "+to)
		}
	}
	add("Type", typeLabel(before.Type), typeLabel(after.Type))
	add("Amount", rupiah(before.Amount), rupiah(after.Amount))
	add("Description", before.Description, after.Description)
	add("Category", lookOf(before.Category).Label, lookOf(after.Category).Label)
	add("Date", dateLabel(before.Date(), today), dateLabel(after.Date(), today))
	return lines
}
