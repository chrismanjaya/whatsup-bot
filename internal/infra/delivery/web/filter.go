package web

import (
	"net/url"
	"slices"

	"whatsupbot/internal/domain"
	spaceuc "whatsupbot/internal/usecase/space"
)

type (
	filterData struct {
		Members    []filterItem // empty in the personal space
		Categories []filterItem
		Count      int // how many filters are on
		ClearURL   string

		// search form
		Action string
		Kept   []inputData
		Search string
	}

	filterItem struct {
		Label    string
		Person   *personData // for a member
		Tone     string      // for a category
		URL      string      // shows or hides it
		OnlyURL  string      // hides all others, or shows them again; empty when there are no others
		IsHidden bool
		IsOnly   bool // all others are hidden
	}

	inputData struct {
		Name  string
		Value string
	}
)

// newFilterData offers the members, and the categories used in the period or chosen before.
func newFilterData(result *spaceuc.EntriesResult, reader *domain.User, s state) *filterData {
	data := &filterData{
		Count:    s.filterCount(),
		ClearURL: s.withoutFilter().url(),
		Action:   spacePath(s.GroupID, s.View),
		Search:   s.Search,
	}

	if s.GroupID != 0 {
		p := people{reader: reader, members: result.Members}
		ids := make([]int64, 0, len(result.Members))
		for _, member := range result.Members {
			ids = append(ids, member.User.ID)
		}
		for _, member := range result.Members {
			person := p.find(member.User.ID)
			label := member.User.Name
			if member.User.ID == reader.ID {
				label += " (You)"
			}
			item := filterItem{
				Label:    label,
				Person:   &person,
				URL:      s.withMemberToggled(member.User.ID).url(),
				IsHidden: slices.Contains(s.HiddenMembers, member.User.ID),
			}
			if others := without(ids, member.User.ID); len(others) > 0 {
				item.IsOnly = !item.IsHidden && len(without(others, s.HiddenMembers...)) == 0
				if item.IsOnly {
					others = nil
				}
				item.OnlyURL = s.withHiddenMembers(others).url()
			}
			data.Members = append(data.Members, item)
		}
	}

	used := make(map[string]bool)
	for _, expense := range result.Expenses {
		used[expense.Category.String()] = true
	}
	used[categorySettlement] = len(result.Settlements) > 0
	add := func(key string, look look) {
		if !used[key] && !slices.Contains(s.HiddenCategories, key) && !slices.Contains(s.OnlyCategories, key) {
			return
		}
		item := filterItem{
			Label:    look.Label,
			Tone:     look.Tone,
			URL:      s.withCategoryToggled(key).url(),
			OnlyURL:  s.withCategories(key).url(),
			IsHidden: s.isCategoryHidden(key),
			IsOnly:   slices.Equal(s.OnlyCategories, []string{key}),
		}
		if item.IsOnly {
			item.OnlyURL = s.withCategories().url()
		}
		data.Categories = append(data.Categories, item)
	}
	for _, category := range domain.AllCategories {
		add(category.String(), lookOf(category))
	}
	add(categorySettlement, settlementLook)

	// the search form sends the rest of the address along
	s.Search = ""
	data.Kept = keptInputs(s.values())
	return data
}

// without returns a copy of list without the items.
func without(list []int64, items ...int64) []int64 {
	return slices.DeleteFunc(slices.Clone(list), func(item int64) bool { return slices.Contains(items, item) })
}

func keptInputs(values url.Values) []inputData {
	var inputs []inputData
	for _, name := range []string{paramDate, paramHideMember, paramHideCategory, paramOnlyCategory} {
		for _, value := range values[name] {
			inputs = append(inputs, inputData{Name: name, Value: value})
		}
	}
	return inputs
}
