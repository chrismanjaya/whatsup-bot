package web

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	paramDate         = "date"
	paramHideMember   = "hide_member"
	paramHideCategory = "hide_category"
	paramOnlyCategory = "only_category"
	paramSearch       = "q"
	paramBefore       = "before"
	paramView         = "view" // the page an expense was opened from

	monthLayout    = "2006-01"
	maxSearchRunes = 100
	minYear        = 2000
	maxYear        = 2100
)

// state is what the address of a page says: the space, the view, the day and the filter. Every link on a page is a changed copy of it.
type state struct {
	GroupID          int64 // 0: the personal space
	View             string
	Date             time.Time // the selected day, or the first of the month when HasDay is false
	HasDay           bool
	HiddenMembers    []int64
	HiddenCategories []string
	OnlyCategories   []string // when set, every other category is hidden, also one that another month brings
	Search           string
}

// parseState reads the address. Values that make no sense are ignored, so an old or mistyped link still opens.
func parseState(groupID int64, view string, values url.Values, today time.Time) state {
	s := state{GroupID: groupID, View: view, Date: startOfDay(today), HasDay: true}

	value := values.Get(paramDate)
	if day, err := time.ParseInLocation(time.DateOnly, value, util.Jakarta); err == nil && isInRange(day) {
		s.Date = day
	} else if month, err := time.ParseInLocation(monthLayout, value, util.Jakarta); err == nil && isInRange(month) {
		s.Date, s.HasDay = month, false
	}

	for _, value := range values[paramHideMember] {
		if id := parseID(value); id > 0 && !slices.Contains(s.HiddenMembers, id) {
			s.HiddenMembers = append(s.HiddenMembers, id)
		}
	}
	s.OnlyCategories = knownCategories(values[paramOnlyCategory])
	if len(s.OnlyCategories) == 0 {
		s.HiddenCategories = knownCategories(values[paramHideCategory])
	}

	s.Search = strings.TrimSpace(values.Get(paramSearch))
	if utf8.RuneCountInString(s.Search) > maxSearchRunes {
		s.Search = string([]rune(s.Search)[:maxSearchRunes])
	}
	return s
}

// knownCategories drops what is no category, and repeats.
func knownCategories(values []string) []string {
	var known []string
	for _, value := range values {
		isKnown := value == categorySettlement || domain.Category(value).Valid()
		if isKnown && !slices.Contains(known, value) {
			known = append(known, value)
		}
	}
	return known
}

func isInRange(date time.Time) bool {
	return date.Year() >= minYear && date.Year() <= maxYear
}

func (s state) values() url.Values {
	values := url.Values{}
	if s.HasDay {
		values.Set(paramDate, s.Date.Format(time.DateOnly))
	} else {
		values.Set(paramDate, s.Date.Format(monthLayout))
	}
	for _, id := range s.HiddenMembers {
		values.Add(paramHideMember, strconv.FormatInt(id, 10))
	}
	for _, category := range s.HiddenCategories {
		values.Add(paramHideCategory, category)
	}
	for _, category := range s.OnlyCategories {
		values.Add(paramOnlyCategory, category)
	}
	if s.Search != "" {
		values.Set(paramSearch, s.Search)
	}
	return values
}

func (s state) url() string {
	return spacePath(s.GroupID, s.View) + "?" + s.values().Encode()
}

// expenseURL is an address under the expenses of the space. It carries the state, to return to the same page.
func (s state) expenseURL(path string) string {
	return s.entryURL(expensesPath, path)
}

// settlementURL is the same for the settlements of a group.
func (s state) settlementURL(path string) string {
	return s.entryURL(settlementsPath, path)
}

func (s state) entryURL(kind, path string) string {
	values := s.values()
	values.Set(paramView, s.View)
	return spacePath(s.GroupID, kind) + path + "?" + values.Encode()
}

func (s state) withView(view string) state {
	s.View = view
	return s
}

func (s state) withDay(day time.Time) state {
	s.Date, s.HasDay = day, true
	return s
}

// withMonth moves by a number of months and selects no day.
func (s state) withMonth(offset int) state {
	s.Date, s.HasDay = startOfMonth(s.Date).AddDate(0, offset, 0), false
	return s
}

func (s state) withMemberToggled(id int64) state {
	s.HiddenMembers = toggled(s.HiddenMembers, id)
	return s
}

func (s state) withCategoryToggled(category string) state {
	if len(s.OnlyCategories) > 0 {
		s.OnlyCategories = toggled(s.OnlyCategories, category) // without the last one, all of them show again
	} else {
		s.HiddenCategories = toggled(s.HiddenCategories, category)
	}
	return s
}

// withCategories shows only these; none given means all of them.
func (s state) withCategories(categories ...string) state {
	s.HiddenCategories, s.OnlyCategories = nil, categories
	return s
}

func (s state) withHiddenMembers(ids []int64) state {
	s.HiddenMembers = ids
	return s
}

func (s state) isCategoryHidden(category string) bool {
	if len(s.OnlyCategories) > 0 {
		return !slices.Contains(s.OnlyCategories, category)
	}
	return slices.Contains(s.HiddenCategories, category)
}

func (s state) withoutFilter() state {
	s.HiddenMembers, s.HiddenCategories, s.OnlyCategories, s.Search = nil, nil, nil, ""
	return s
}

func (s state) filterCount() int {
	count := len(s.HiddenMembers) + len(s.HiddenCategories)
	if len(s.OnlyCategories) > 0 {
		count++
	}
	if s.Search != "" {
		count++
	}
	return count
}

// noun names what the space holds: only the personal one has income.
func (s state) noun() string {
	if s.GroupID == 0 {
		return "transaction"
	}
	return "expense"
}

// toggled returns a copy of list with item added, or removed when it was there.
func toggled[T comparable](list []T, item T) []T {
	result := slices.Clone(list)
	if i := slices.Index(result, item); i >= 0 {
		return slices.Delete(result, i, i+1)
	}
	return append(result, item)
}

// spacePath is the address of a view; groupID 0 is the personal space, whose address holds no user.
func spacePath(groupID int64, view string) string {
	if groupID == 0 {
		return "/personal/" + view
	}
	return fmt.Sprintf("/groups/%d/%s", groupID, view)
}
