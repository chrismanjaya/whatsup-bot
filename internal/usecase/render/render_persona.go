package render

import "whatsupbot/internal/util"

// PersonaOption is one line of the persona menu.
type PersonaOption struct {
	Number      int // what "persona <number>" picks
	ID          string
	Name        string
	Description string
	IsCurrent   bool
}

// RenderPersonaMenu lists every persona, marking the current one. unknownChoice, when set, is what the user typed that matched no persona.
func RenderPersonaMenu(options []PersonaOption, unknownChoice string) []Reply {
	// the example points at a persona the user isn't using yet
	example := ""
	for _, option := range options {
		if !option.IsCurrent {
			example = option.ID
			break
		}
	}
	if example == "" && len(options) > 0 {
		example = options[0].ID
	}

	message, err := util.Render(templateNamePersonaMenu, TemplateDataPersonaMenu{
		Options:       options,
		UnknownChoice: unknownChoice,
		Example:       example,
	})
	if err != nil {
		util.LogError("Render persona menu template failed", err)
		return []Reply{}
	}

	return []Reply{{Text: message}}
}

// RenderPersonaSelected confirms a switch with the new persona's own greeting.
func RenderPersonaSelected(greeting string) []Reply {
	return []Reply{{Text: greeting + "\n\nSend _persona_ anytime to switch again."}}
}
