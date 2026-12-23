package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"io/fs"
	"net/http"

	"whatsupbot/internal/util"
)

const (
	pageWelcome = "welcome.html"
	pageLogin   = "login.html"
	pageMessage = "message.html"
	pageNoGroup = "no_group.html"
	pageGroup   = "group.html"

	layoutFile = "layout.html"

	staticCacheControl = "public, max-age=31536000, immutable"
)

type (
	userData struct {
		Name    string
		Initial string
	}

	loginData struct {
		UserName string
		Token    string
		GroupID  int64 // 0 when the link was asked for in a private chat
	}

	messageData struct {
		Title   string
		Text    string
		Command string // a WhatsApp message to send; may be empty
	}

	noGroupData struct {
		User userData
	}

	groupData struct {
		User      userData
		GroupName string
		Groups    []linkData
		Tabs      []linkData
		View      viewInfo
	}

	linkData struct {
		Label     string
		Icon      string
		URL       string
		IsCurrent bool
	}
)

var (
	//go:embed templates/*.html
	templateFS embed.FS

	//go:embed static
	staticFS embed.FS

	// staticVersion changes with the files, so browsers can keep them for good
	staticVersion = hashStatic()

	pages = parsePages(pageWelcome, pageLogin, pageMessage, pageNoGroup, pageGroup)
)

func parsePages(names ...string) map[string]*template.Template {
	funcs := template.FuncMap{
		"static": func(name string) string { return "/static/" + name + "?v=" + staticVersion },
	}

	result := make(map[string]*template.Template, len(names))
	for _, name := range names {
		result[name] = template.Must(template.New(layoutFile).Funcs(funcs).ParseFS(templateFS, "templates/"+layoutFile, "templates/"+name))
	}
	return result
}

func hashStatic() string {
	hash := sha256.New()
	err := fs.WalkDir(staticFS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := staticFS.ReadFile(path)
		hash.Write(content)
		return err
	})
	if err != nil {
		panic(err) // the files are embedded: only a broken build fails here
	}
	return hex.EncodeToString(hash.Sum(nil))[:12]
}

func staticHandler() http.Handler {
	files := http.FileServerFS(staticFS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// only the current version may be kept; this also hides directory listings
		if r.URL.Query().Get("v") != staticVersion {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", staticCacheControl)
		files.ServeHTTP(w, r)
	})
}

// render writes a page. It renders to memory first, so a failure cannot send half a page.
func render(w http.ResponseWriter, status int, page string, data any) {
	var buf bytes.Buffer
	if err := pages[page].Execute(&buf, data); err != nil {
		util.LogError("render web page failed", err, "page", page)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		util.LogWarn("write web page failed", err, "page", page)
	}
}

func renderNotFound(w http.ResponseWriter) {
	render(w, http.StatusNotFound, pageMessage, messageData{
		Title: "Page not found",
		Text:  "It may not exist, or you may not be in that group.",
	})
}

func renderInternalError(w http.ResponseWriter) {
	render(w, http.StatusInternalServerError, pageMessage, messageData{
		Title: "Something went wrong",
		Text:  "Nothing was changed. Try again in a moment.",
	})
}
