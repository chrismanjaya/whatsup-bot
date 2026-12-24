package web

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/infra/storage/sqlite"
	eventrepo "whatsupbot/internal/infra/storage/sqlite/event"
	grouprepo "whatsupbot/internal/infra/storage/sqlite/group"
	loginnoticerepo "whatsupbot/internal/infra/storage/sqlite/loginnotice"
	logintokenrepo "whatsupbot/internal/infra/storage/sqlite/logintoken"
	settlementrepo "whatsupbot/internal/infra/storage/sqlite/settlement"
	transactionrepo "whatsupbot/internal/infra/storage/sqlite/transaction"
	userrepo "whatsupbot/internal/infra/storage/sqlite/user"
	websessionrepo "whatsupbot/internal/infra/storage/sqlite/websession"
	categoryuc "whatsupbot/internal/usecase/category"
	groupuc "whatsupbot/internal/usecase/group"
	settlementuc "whatsupbot/internal/usecase/settlement"
	spaceuc "whatsupbot/internal/usecase/space"
	transactionuc "whatsupbot/internal/usecase/transaction"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

// today is the site's clock: a Tuesday, just after midnight in Jakarta and still Monday in UTC.
var today = time.Date(2026, 12, 22, 0, 30, 0, 0, util.Jakarta)

// site is the website on a real database: alice (1) is in Home (1) and Trip (2), bob (2) only in Trip, carol (3) in no group. Office (3) is empty.
type site struct {
	t        *testing.T
	db       *sql.DB
	url      string
	sessions *websessionuc.Module

	settlements  *settlementrepo.Repository
	transactions *transactionrepo.Repository
	balance      *settlementuc.GetBalance
}

func newSite(t *testing.T) *site {
	t.Helper()
	client, err := sqlite.NewClient(context.Background(), sqlite.Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("init sqlite: %v", err)
	}
	db := client.Client()
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		INSERT INTO users (jid, name, email) VALUES ('a', 'Alice', ''), ('b', '<b>Bob</b>', ''), ('c', 'Carol', '');
		INSERT INTO groups (jid, name) VALUES ('g1@g.us', 'Home'), ('g2@g.us', 'g2@g.us'), ('g3@g.us', 'Office');
		INSERT INTO group_members (group_id, user_id) VALUES (1, 1), (2, 1), (2, 2);
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	server := httptest.NewUnstartedServer(nil)
	siteURL := "http://" + server.Listener.Addr().String()

	users, groups := userrepo.NewRepo(db), grouprepo.NewRepo(db)
	sessions := websessionuc.NewModule(logintokenrepo.NewRepo(db), websessionrepo.NewRepo(db), loginnoticerepo.NewRepo(db), users, siteURL)
	settlements := settlementrepo.NewRepo(db, domain.EventSourceWhatsApp)
	transactions := transactionrepo.NewRepo(db, domain.EventSourceWhatsApp)
	settling := settlementuc.NewModule(groups, settlements, transactions)
	balance := settling.GetBalanceUsecase()
	recording := transactionuc.NewModule(transactions)
	spaces := spaceuc.NewModule(
		eventrepo.NewRepo(db), groups, settlements, transactions, balance,
		categoryuc.NewModule(transactions, nil).SuggestUsecase(), recording.RecordUsecase(), recording.AmendUsecase(),
		settling.RecordUsecase(), settling.AmendUsecase(),
	)
	handler := NewHandler(Config{}, service.NewWeb(
		sessions.FindLoginUsecase(),
		sessions.LoginUsecase(),
		sessions.AuthenticateUsecase(),
		sessions.LogoutUsecase(),
		sessions.ListDevicesUsecase(),
		sessions.LogoutDeviceUsecase(),
		groupuc.NewModule(groups, users).OpenUsecase(),
		spaces.GetEntriesUsecase(),
		spaces.GetBalanceUsecase(),
		spaces.GetHistoryUsecase(),
		spaces.FindExpenseUsecase(),
		spaces.AddExpenseUsecase(),
		spaces.UpdateExpenseUsecase(),
		spaces.DeleteExpenseUsecase(),
		spaces.FindSettlementUsecase(),
		spaces.AddSettlementUsecase(),
		spaces.UpdateSettlementUsecase(),
		spaces.DeleteSettlementUsecase(),
	))
	handler.now = func() time.Time { return today }
	server.Config = handler.server
	server.Start()
	t.Cleanup(server.Close)

	return &site{
		t: t, db: db, url: siteURL, sessions: sessions,
		settlements: settlements, transactions: transactions, balance: balance,
	}
}

func (s *site) link(userID, groupID int64) string {
	s.t.Helper()
	var group *domain.Group
	if groupID > 0 {
		group = &domain.Group{ID: groupID}
	}
	result, err := s.sessions.IssueLoginUsecase().Execute(context.Background(), &domain.User{ID: userID}, group)
	if err != nil {
		s.t.Fatalf("issue login: %v", err)
	}
	return result.LoginURL
}

// browser keeps cookies and follows redirects.
type browser struct {
	t      *testing.T
	client *http.Client
}

func newBrowser(t *testing.T) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t: t, client: &http.Client{Jar: jar}}
}

func (b *browser) do(req *http.Request) (int, string, string) {
	b.t.Helper()
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Request.URL.Path, string(body)
}

func (b *browser) get(target string) (int, string, string) {
	b.t.Helper()
	req, _ := http.NewRequest(http.MethodGet, target, nil)
	return b.do(req)
}

func (b *browser) post(target string, form url.Values, headers ...string) (int, string, string) {
	b.t.Helper()
	req, _ := http.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	return b.do(req)
}

func formOf(link string) url.Values {
	parsed, _ := url.Parse(link)
	return url.Values{"token": {strings.TrimPrefix(parsed.Path, "/login/")}, "group": {parsed.Query().Get("group")}}
}

func (s *site) signIn(userID, groupID int64) *browser {
	s.t.Helper()
	b := newBrowser(s.t)
	if status, path, _ := b.post(s.url+"/login", formOf(s.link(userID, groupID))); status != http.StatusOK {
		s.t.Fatalf("sign in = %d at %s", status, path)
	}
	return b
}

func expect(t *testing.T, what string, status, want int, body string, contains ...string) {
	t.Helper()
	if status != want {
		t.Fatalf("%s: status %d, want %d", what, status, want)
	}
	for _, text := range contains {
		if !strings.Contains(body, text) {
			t.Fatalf("%s: missing %q in:\n%s", what, text, body)
		}
	}
}

func TestSignIn(t *testing.T) {
	s := newSite(t)
	link := s.link(1, 2)
	b := newBrowser(t)

	// opening the link, even twice, does not spend it
	for range 2 {
		status, _, body := b.get(link)
		expect(t, "open link", status, http.StatusOK, body, "Hi, Alice", `method="post"`)
	}
	status, _, body := b.get(s.url + "/groups/2")
	expect(t, "before signing in", status, http.StatusUnauthorized, body, "Sign in from WhatsApp")

	status, path, body := b.post(s.url+"/login", formOf(link))
	expect(t, "sign in", status, http.StatusOK, body, "Alice", "WhatsApp group", "Home")
	if path != "/groups/2/calendar" {
		t.Fatalf("landed on %s, want the group the link was asked for in", path)
	}

	// a used link is refused, both ways
	other := newBrowser(t)
	status, _, body = other.get(link)
	expect(t, "open used link", status, http.StatusGone, body, "work any more")
	status, _, body = other.post(s.url+"/login", formOf(link))
	expect(t, "spend used link", status, http.StatusGone, body, "work any more")

	// sign out ends the session on the server, not only in the browser
	site, _ := url.Parse(s.url)
	cookies := b.client.Jar.Cookies(site)
	status, _, body = b.post(s.url+"/logout", nil)
	expect(t, "sign out", status, http.StatusUnauthorized, body, "Sign in from WhatsApp")
	b.client.Jar.SetCookies(site, cookies)
	status, _, _ = b.get(s.url + "/groups/2")
	expect(t, "old cookie", status, http.StatusUnauthorized, "")
}

func TestExpiry(t *testing.T) {
	s := newSite(t)
	link := s.link(1, 0)
	past := time.Now().Add(-time.Second).UTC()

	if _, err := s.db.Exec(`UPDATE login_tokens SET expires_at = ?`, past); err != nil {
		t.Fatal(err)
	}
	status, _, _ := newBrowser(t).post(s.url+"/login", formOf(link))
	expect(t, "expired link", status, http.StatusGone, "")

	b := s.signIn(1, 0)
	if _, err := s.db.Exec(`UPDATE web_sessions SET expires_at = ?`, past); err != nil {
		t.Fatal(err)
	}
	status, _, _ = b.get(s.url)
	expect(t, "expired session", status, http.StatusUnauthorized, "")
}

func TestLinkWorksOnceWhenPressedTwiceAtOnce(t *testing.T) {
	s := newSite(t)
	form := formOf(s.link(1, 0))

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { newBrowser(t).post(s.url+"/login", form) })
	}
	wg.Wait()

	var sessions int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM web_sessions`).Scan(&sessions); err != nil || sessions != 1 {
		t.Fatalf("got %d sessions, %v; want 1", sessions, err)
	}
}

func TestLogoutAll(t *testing.T) {
	s := newSite(t)
	phone, laptop, bob := s.signIn(1, 0), s.signIn(1, 0), s.signIn(2, 0)
	unused := s.link(1, 0)

	if err := s.sessions.LogoutAllUsecase().Execute(context.Background(), &domain.User{ID: 1}); err != nil {
		t.Fatal(err)
	}

	for _, b := range []*browser{phone, laptop} {
		status, _, _ := b.get(s.url)
		expect(t, "signed-out device", status, http.StatusUnauthorized, "")
	}
	status, _, _ := newBrowser(t).get(unused)
	expect(t, "unused link", status, http.StatusGone, "")
	status, _, _ = bob.get(s.url)
	expect(t, "someone else", status, http.StatusOK, "")
}

func TestGroupAccess(t *testing.T) {
	s := newSite(t)
	bob := s.signIn(2, 0)

	for _, view := range views {
		status, _, body := bob.get(s.url + spacePath(2, view.Key))
		expect(t, view.Key, status, http.StatusOK, body, view.Label, `aria-current="page"`, "&lt;b&gt;Bob&lt;/b&gt;")
	}

	// someone else's group looks the same as one that does not exist
	_, _, missing := bob.get(s.url + "/groups/99/calendar")
	for _, path := range []string{"/groups/1/calendar", "/groups/99/calendar", "/groups/2/nope", "/groups/x", "/groups/-2", "/nope"} {
		status, _, body := bob.get(s.url + path)
		expect(t, path, status, http.StatusNotFound, body, "Page not found")
		if body != missing {
			t.Fatalf("%s differs from a missing group", path)
		}
	}

	status, path, body := s.signIn(3, 0).get(s.url)
	expect(t, "no group", status, http.StatusOK, body, "not in a group yet")
	if path != "/personal/calendar" {
		t.Fatalf("without a group, landed on %s", path)
	}
}

func TestRejectsFormsFromOtherSites(t *testing.T) {
	s := newSite(t)
	form := formOf(s.link(1, 0))
	b := newBrowser(t)

	status, _, _ := b.post(s.url+"/login", form, "Sec-Fetch-Site", "cross-site")
	expect(t, "cross-site", status, http.StatusForbidden, "")
	status, _, _ = b.post(s.url+"/login", form, "Origin", "https://evil.example")
	expect(t, "other origin", status, http.StatusForbidden, "")
	status, _, _ = b.post(s.url+"/login", form, "Sec-Fetch-Site", "same-origin")
	expect(t, "same origin", status, http.StatusOK, "")
}

func TestLoginRateLimit(t *testing.T) {
	s := newSite(t)
	b := newBrowser(t)
	try := func(forwarded string) int {
		status, _, _ := b.post(s.url+"/login", url.Values{"token": {"wrong"}}, "X-Forwarded-For", forwarded)
		return status
	}

	for i := range loginLimit {
		if status := try("9.9.9.9, 1.1.1.1"); status != http.StatusGone {
			t.Fatalf("try %d = %d", i, status)
		}
	}
	if status := try("8.8.8.8, 1.1.1.1"); status != http.StatusTooManyRequests {
		t.Fatalf("a faked first entry got %d", status)
	}
	if status := try("2.2.2.2"); status != http.StatusGone {
		t.Fatalf("another visitor got %d", status)
	}
}

func TestSecureSite(t *testing.T) {
	h := NewHandler(Config{IsSecure: true}, nil)
	recorder := httptest.NewRecorder()
	h.setSessionCookie(recorder, "secret", time.Now().Add(time.Hour))
	cookie := recorder.Header().Get("Set-Cookie")
	for _, want := range []string{"__Host-session=", "Path=/", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(cookie, want) {
			t.Fatalf("missing %q in %q", want, cookie)
		}
	}

	recorder = httptest.NewRecorder()
	h.server.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/nope", nil))
	for _, name := range []string{"Content-Security-Policy", "Strict-Transport-Security", "X-Content-Type-Options"} {
		if recorder.Header().Get(name) == "" {
			t.Fatalf("missing header %s", name)
		}
	}
}

func TestStaticFiles(t *testing.T) {
	h := NewHandler(Config{}, nil)
	for target, want := range map[string]int{
		"/static/app.css?v=" + staticVersion: http.StatusOK,
		"/static/app.js?v=" + staticVersion:  http.StatusOK,
		"/static/app.css":                    http.StatusNotFound,
		"/static/":                           http.StatusNotFound,
	} {
		recorder := httptest.NewRecorder()
		h.server.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		if recorder.Code != want {
			t.Fatalf("%s = %d, want %d", target, recorder.Code, want)
		}
		if isKept := strings.Contains(recorder.Header().Get("Cache-Control"), "immutable"); isKept != (want == http.StatusOK) {
			t.Fatalf("%s cache = %q", target, recorder.Header().Get("Cache-Control"))
		}
	}
}
