package render

import (
	"strings"
	"whatsupbot/internal/domain"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

const webLoggedOut = "👋 You're signed out of the website on every device. Send *web* to sign in again."

// RenderWebLogin sends the sign-in link. In a group the link goes to the user in private, and the group only gets its own address: whoever opens the link is signed in as the user.
func RenderWebLogin(result *websessionuc.IssueLoginResult, user *domain.User) []Reply {
	link, err := util.Render(templateNameWebLogin, TemplateDataWebLogin{LoginURL: result.LoginURL})
	if err != nil {
		util.LogError("Render web login template failed", err)
		return []Reply{}
	}

	if result.GroupURL == "" {
		return []Reply{{Text: link}}
	}

	sent, err := webGroupText(result.GroupURL, user.Name, true)
	if err != nil {
		util.LogError("Render web group template failed", err)
		return []Reply{}
	}
	failed, err := webGroupText(result.GroupURL, user.Name, false)
	if err != nil {
		util.LogError("Render web group template failed", err)
		return []Reply{}
	}

	return []Reply{{Text: sent, Private: link, PrivateFailed: failed}}
}

// RenderWebNewLogin tells the user about a sign-in to the website.
func RenderWebNewLogin(notice *domain.LoginNotice) (string, error) {
	text, err := util.Render(templateNameWebNewLogin, TemplateDataWebNewLogin{
		Device:       notice.Device,
		Time:         notice.SignedInAt.In(util.Jakarta).Format("Mon, 2 Jan 2006, 15:04") + " WIB",
		EndedDevices: notice.EndedDevices,
		Limit:        websessionuc.SessionLimit,
	})
	return strings.TrimSpace(text), err
}

func RenderWebLogout() []Reply {
	return []Reply{{Text: webLoggedOut}}
}

func webGroupText(groupURL, userName string, isLinkSent bool) (string, error) {
	text, err := util.Render(templateNameWebGroup, TemplateDataWebGroup{
		GroupURL:   groupURL,
		UserName:   userName,
		IsLinkSent: isLinkSent,
	})
	return strings.TrimSpace(text), err
}
