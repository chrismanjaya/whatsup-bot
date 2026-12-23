package web

import (
	"regexp"
	"testing"

	"whatsupbot/internal/domain"
)

func TestEveryCategoryHasItsOwnColour(t *testing.T) {
	css, err := staticFS.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	colours := make(map[string]string)
	for _, match := range regexp.MustCompile(`\.tone-(\w+) \{ --tone: (#\w{6}); \}`).FindAllSubmatch(css, -1) {
		colours[string(match[1])] = string(match[2])
	}

	users := make(map[string]string)
	check := func(name string, l look) {
		colour := colours[l.Tone]
		if colour == "" {
			t.Errorf("%s: no colour for tone %q", name, l.Tone)
		} else if other := users[colour]; other != "" {
			t.Errorf("%s has the colour of %s", name, other)
		}
		users[colour] = name
	}
	check("settlements", settlementLook)
	for _, category := range domain.AllCategories {
		if _, ok := categoryLooks[category]; !ok {
			t.Errorf("%s has no look", category)
			continue
		}
		check(category.String(), categoryLooks[category])
	}
}
