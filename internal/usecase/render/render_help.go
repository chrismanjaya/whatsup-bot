package render

import (
	"whatsupbot/internal/util"
)

// RenderHelp lists every feature with an example, opening with the persona's intro. Split and settle only show in groups, where they work.
func RenderHelp(intro, personaName string, isGroup bool) []Reply {
	message, err := util.Render(templateNameHelp, TemplateDataHelp{
		Intro:       intro,
		PersonaName: personaName,
		IsGroup:     isGroup,
	})
	if err != nil {
		util.LogError("Render help template failed", err)
		return []Reply{}
	}

	return []Reply{{Text: message}}
}
