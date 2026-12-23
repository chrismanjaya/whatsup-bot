package web

import "whatsupbot/internal/domain"

// categorySettlement filters settlements next to the expense categories.
const categorySettlement = "settlement"

// look is how a category shows: its name, colour class and icon. Every category has a colour of its own.
type look struct {
	Label string
	Tone  string
	Icon  string // svg path
}

var (
	autoLook       = look{"Choose for me", "auto", "M11 4l2 5 5 2-5 2-2 5-2-5-5-2 5-2zM18 15v6M15 18h6"}
	settlementLook = look{"Settlements", "settlement", "M4 9h15l-4-4M20 15H5l4 4"}

	categoryLooks = map[domain.Category]look{
		domain.CategoryFood:          {"Food", "food", "M7 3v6a2 2 0 0 0 4 0V3M9 11v10M17 21V3c-2 2-3 5-3 9h3"},
		domain.CategoryGroceries:     {"Groceries", "groceries", "M3 4h2l2.5 11h10L20 8H6M9 19.5h.01M16 19.5h.01"},
		domain.CategoryHousehold:     {"Household", "household", "M9 9h6l1 3v9H8v-9zM10 9V4h5M8 15h8"},
		domain.CategoryMedicine:      {"Medicine", "medicine", "M10.5 20.5a4.95 4.95 0 0 1-7-7l10-10a4.95 4.95 0 0 1 7 7zM8.5 8.5l7 7"},
		domain.CategoryHealth:        {"Health", "health", "M12 20s-8-5-8-11a4.5 4.5 0 0 1 8-2.5A4.5 4.5 0 0 1 20 9c0 6-8 11-8 11z"},
		domain.CategoryElectronics:   {"Electronics", "electronics", "M7 3h10v18H7zM11 18h2"},
		domain.CategoryFashion:       {"Fashion", "fashion", "M8 4L3 7l2 4 2-1v10h10V10l2 1 2-4-5-3a4 4 0 0 1-8 0z"},
		domain.CategoryHobby:         {"Hobby", "hobby", "M12 4l2.5 5.2 5.5.8-4 4 1 5.6-5-2.7-5 2.7 1-5.6-4-4 5.5-.8z"},
		domain.CategoryEntertainment: {"Entertainment", "entertainment", "M4 5h16v14H4zM10 9l5 3-5 3z"},
		domain.CategoryTransport:     {"Transport", "transport", "M5 17v-5l2-5h10l2 5v5zM5 12h14M7.5 17v2M16.5 17v2"},
		domain.CategoryUtilities:     {"Utilities", "utilities", "M13 3L5 14h6l-1 7 8-11h-6z"},
		domain.CategoryEducation:     {"Education", "education", "M4 5h6a2 2 0 0 1 2 2v12a2 2 0 0 0-2-2H4zM20 5h-6a2 2 0 0 0-2 2v12a2 2 0 0 1 2-2h6z"},
		domain.CategoryHousing:       {"Housing", "housing", "M4 11l8-7 8 7v9H4zM10 20v-6h4v6"},
		domain.CategoryTax:           {"Tax", "tax", "M6 3h12v18l-3-2-3 2-3-2-3 2zM9 8h6M9 12h6"},
		domain.CategoryInsurance:     {"Insurance", "insurance", "M12 3l7 3v5c0 5-3 8-7 10-4-2-7-5-7-10V6z"},
		domain.CategoryDebt:          {"Debt", "debt", "M3 6h18v12H3zM3 10h18"},
		domain.CategorySalary:        {"Salary", "salary", "M3 7h18v10H3zM12 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4z"},
		domain.CategoryInvestment:    {"Investment", "investment", "M4 17l6-6 4 4 6-8M15 7h5v5"},
		domain.CategoryGift:          {"Gift", "gift", "M4 11h16v9H4zM3 7h18v4H3zM12 7v13M12 7C7 7 7 3 9.5 3S12 7 12 7zM12 7c5 0 5-4 2.5-4S12 7 12 7z"},
		domain.CategoryTransfer:      {"Transfer", "transfer", "M4 9h15l-4-4M20 15H5l4 4"},
		domain.CategoryOther:         {"Other", "other", "M6 12h.01M12 12h.01M18 12h.01"},
	}
)

// categoryOptions are the choices in the expense form, in the order of domain.AllCategories.
var categoryOptions = func() []categoryOption {
	options := make([]categoryOption, 0, len(domain.AllCategories))
	for _, category := range domain.AllCategories {
		options = append(options, categoryOption{Value: category.String(), Look: lookOf(category)})
	}
	return options
}()

// lookupCategory returns Other for a category this version doesn't know, so the form always has one selected.
func lookupCategory(category domain.Category) domain.Category {
	if category.Valid() {
		return category
	}
	return domain.CategoryOther
}

// lookOf falls back to Other for a category this version doesn't know.
func lookOf(category domain.Category) look {
	if result, ok := categoryLooks[category]; ok {
		return result
	}
	return categoryLooks[domain.CategoryOther]
}
