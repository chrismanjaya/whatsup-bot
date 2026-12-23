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
		IsHidden bool
	}

	inputData struct {
		Name  string
		Value string
	}
)

// newFilterData offers the members, and the categories used in the period or hidden before.
func newFilterData(result *spaceuc.EntriesResult, reader *domain.User, s state) *filterData {
	data := &filterData{
		Count:    s.filterCount(),
		ClearURL: s.withoutFilter().url(),
		Action:   spacePath(s.GroupID, s.View),
		Search:   s.Search,
	}

	if s.GroupID != 0 {
		p := people{reader: reader, members: result.Members}
		for _, member := range result.Members {
			person := p.find(member.User.ID)
			label := member.User.Name
			if member.User.ID == reader.ID {
				label += " (You)"
			}
			data.Members = append(data.Members, filterItem{
				Label:    label,
				Person:   &person,
				URL:      s.withMemberToggled(member.User.ID).url(),
				IsHidden: slices.Contains(s.HiddenMembers, member.User.ID),
			})
		}
	}

	used := make(map[string]bool)
	for _, expense := range result.Expenses {
		used[expense.Category.String()] = true
	}
	used[categorySettlement] = len(result.Settlements) > 0
	add := func(key string, look look) {
		isHidden := slices.Contains(s.HiddenCategories, key)
		if !used[key] && !isHidden {
			return
		}
		data.Categories = append(data.Categories, filterItem{
			Label:    look.Label,
			Tone:     look.Tone,
			URL:      s.withCategoryToggled(key).url(),
			IsHidden: isHidden,
		})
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

func keptInputs(values url.Values) []inputData {
	var inputs []inputData
	for _, name := range []string{paramDate, paramHideMember, paramHideCategory} {
		for _, value := range values[name] {
			inputs = append(inputs, inputData{Name: name, Value: value})
		}
	}
	return inputs
}
