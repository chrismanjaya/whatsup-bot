package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"whatsupbot/internal/domain"
)

const (
	macChrome     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"
	iPhoneSafari  = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Mobile/15E148 Safari/604.1"
	windowsEdge   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0"
	androidChrome = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Mobile Safari/537.36"
)

func TestDeviceName(t *testing.T) {
	for userAgent, want := range map[string]string{
		macChrome:     "Chrome on Mac",
		iPhoneSafari:  "Safari on iPhone",
		windowsEdge:   "Edge on Windows",
		androidChrome: "Chrome on Android",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/143.0 Mobile/15E148 Safari/604.1": "Chrome on iPhone",
		"Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/28.0 Chrome/130.0.0.0 Mobile Safari/537.36":    "Samsung Internet on Android",
		"Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0":                                                                 "Firefox on Linux",
		"*click* https://evil.example": "Unknown device",
		"":                             "Unknown device",
	} {
		if got := deviceName(userAgent); got != want {
			t.Errorf("%q = %q, want %q", userAgent, got, want)
		}
	}
}

func (s *site) signInWith(b *browser, userID int64, userAgent string) *browser {
	s.t.Helper()
	status, _, _ := b.post(s.url+"/login", formOf(s.link(userID, 0)), "User-Agent", userAgent)
	expect(s.t, "sign in", status, http.StatusOK, "")
	return b
}

func (s *site) announce() []domain.LoginNotice {
	s.t.Helper()
	var sent []domain.LoginNotice
	if err := s.sessions.AnnounceLoginsUsecase().Execute(context.Background(), func(_ context.Context, user *domain.User, notice *domain.LoginNotice) error {
		if user.ID != notice.UserID {
			s.t.Fatalf("notice of user %d went to %d", notice.UserID, user.ID)
		}
		sent = append(sent, *notice)
		return nil
	}); err != nil {
		s.t.Fatal(err)
	}
	return sent
}

func TestFourthDeviceSignsOutTheOldest(t *testing.T) {
	s := newSite(t)
	bob := s.signIn(2, 0)
	s.announce()

	first := s.signInWith(newBrowser(t), 1, iPhoneSafari)
	second := s.signInWith(newBrowser(t), 1, macChrome)
	third := s.signInWith(newBrowser(t), 1, windowsEdge)
	for _, b := range []*browser{first, second, third} {
		status, _, body := b.get(s.url)
		expect(t, "three devices", status, http.StatusOK, body, "3 of 3")
	}

	fourth := s.signInWith(newBrowser(t), 1, androidChrome)
	status, _, _ := first.get(s.url)
	expect(t, "oldest device", status, http.StatusUnauthorized, "")
	for _, b := range []*browser{second, third, fourth, bob} {
		status, _, _ := b.get(s.url)
		expect(t, "other devices", status, http.StatusOK, "")
	}

	// signing in again on the same browser takes no second place
	s.signInWith(third, 1, windowsEdge)
	status, _, body := second.get(s.url)
	expect(t, "after signing in again", status, http.StatusOK, body, "3 of 3")

	sent := s.announce()
	if len(sent) != 5 {
		t.Fatalf("sent %d notices, want one per sign-in", len(sent))
	}
	for i, want := range []struct{ device, ended string }{
		{"Safari on iPhone", ""}, {"Chrome on Mac", ""}, {"Edge on Windows", ""},
		{"Chrome on Android", "Safari on iPhone"}, {"Edge on Windows", ""},
	} {
		if sent[i].Device != want.device || sent[i].EndedDevices != want.ended {
			t.Fatalf("notice %d = %+v, want %+v", i, sent[i], want)
		}
		if since := time.Since(sent[i].SignedInAt); since < 0 || since > time.Minute {
			t.Fatalf("notice %d says %s", i, sent[i].SignedInAt)
		}
	}
	if again := s.announce(); len(again) != 0 {
		t.Fatalf("sent %d notices twice", len(again))
	}
}

// Before the limit existed, a user could have any number of sessions.
func TestFirstSignInAfterTheUpgrade(t *testing.T) {
	s := newSite(t)
	if _, err := s.db.Exec(`
		INSERT INTO web_sessions (user_id, token_hash, expires_at)
		VALUES (1, 'a', '2099-01-01 00:00:00+00:00'), (1, 'b', '2099-01-01 00:00:00+00:00'), (1, 'c', '2099-01-01 00:00:00+00:00'), (1, 'd', '2099-01-01 00:00:00+00:00')
	`); err != nil {
		t.Fatal(err)
	}

	_, _, body := s.signIn(1, 0).get(s.url)
	expect(t, "device list", http.StatusOK, http.StatusOK, body, "3 of 3", "Unknown device")
	if sent := s.announce(); len(sent) != 1 || sent[0].EndedDevices != "Unknown device ×2" {
		t.Fatalf("sent %+v", sent)
	}
}

// Expired sessions don't count, so they never push out a device in use.
func TestExpiredSessionsTakeNoPlace(t *testing.T) {
	s := newSite(t)
	inUse := s.signIn(1, 0)
	s.signIn(1, 0)
	s.signIn(1, 0)
	if _, err := s.db.Exec(`UPDATE web_sessions SET expires_at = ? WHERE id > 1`, time.Now().Add(-time.Second).UTC()); err != nil {
		t.Fatal(err)
	}

	s.signIn(1, 0)
	status, _, body := inUse.get(s.url)
	expect(t, "device in use", status, http.StatusOK, body, "2 of 3")
}

func TestFailedNoticeIsTriedAgain(t *testing.T) {
	s := newSite(t)
	s.signIn(1, 0)
	s.signIn(2, 0)

	// alice can't be reached: bob still hears about his
	send := func(_ context.Context, user *domain.User, _ *domain.LoginNotice) error {
		if user.ID == 1 {
			return errors.New("offline")
		}
		return nil
	}
	if err := s.sessions.AnnounceLoginsUsecase().Execute(context.Background(), send); err == nil {
		t.Fatal("the failure was hidden")
	}
	if sent := s.announce(); len(sent) != 1 || sent[0].UserID != 1 {
		t.Fatalf("tried again: %+v, want only alice's", sent)
	}

	// too old to be useful
	s.signIn(1, 0)
	if _, err := s.db.Exec(`UPDATE login_notices SET signed_in_at = ?`, time.Now().Add(-25*time.Hour).UTC()); err != nil {
		t.Fatal(err)
	}
	if sent := s.announce(); len(sent) != 0 {
		t.Fatalf("sent an old notice: %+v", sent)
	}
	var left int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM login_notices`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d notices left, %v", left, err)
	}
}

func TestSignOutAnotherDevice(t *testing.T) {
	s := newSite(t)
	phone := s.signInWith(newBrowser(t), 1, iPhoneSafari) // session 1
	laptop := s.signInWith(newBrowser(t), 1, macChrome)   // session 2
	bob := s.signIn(2, 0)                                 // session 3

	page := s.url + "/groups/1/transactions?month=2026-12&done=saved&id=7"
	_, _, body := laptop.get(page)
	expect(t, "device list", http.StatusOK, http.StatusOK, body,
		"2 of 3", "Chrome on Mac", "This device", "Safari on iPhone", "Last used", `action="/devices/1/logout"`)
	if strings.Contains(body, `action="/devices/2/logout"`) || strings.Contains(body, `action="/devices/3/logout"`) {
		t.Fatal("offers to sign out this device or someone else's")
	}

	// someone else's device stays signed in
	laptop.post(s.url+"/devices/3/logout", nil)
	status, _, _ := bob.get(s.url)
	expect(t, "someone else", status, http.StatusOK, "")

	status, path, body := laptop.post(s.url+"/devices/1/logout", nil, "Referer", page)
	expect(t, "sign out phone", status, http.StatusOK, body, "Device signed out", "1 of 3")
	if path != "/groups/1/transactions" {
		t.Fatalf("landed on %s", path)
	}
	status, _, _ = phone.get(s.url)
	expect(t, "phone", status, http.StatusUnauthorized, "")

	status, _, _ = newBrowser(t).post(s.url+"/devices/2/logout", nil)
	expect(t, "visitor", status, http.StatusUnauthorized, "")
}

func TestBackToStaysOnThisSite(t *testing.T) {
	for referer, want := range map[string]string{
		"":                                 "/",
		"https://evil.example//other.site": "/",
		"https://evil.example/personal":    "/personal?done=device-out",
		"http://localhost/groups/1/calendar?done=saved&id=7&month=2026-12": "/groups/1/calendar?done=device-out&month=2026-12",
	} {
		r := &http.Request{Header: http.Header{"Referer": {referer}}}
		if got := backTo(r, noticeDeviceOut); got != want {
			t.Errorf("%q leads to %q, want %q", referer, got, want)
		}
	}
}

func TestLastUsedIsSavedNowAndThen(t *testing.T) {
	s := newSite(t)
	b := s.signIn(1, 0)
	lastUsed := func() (at time.Time) {
		if err := s.db.QueryRow(`SELECT last_used_at FROM web_sessions`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}

	signedIn := lastUsed()
	b.get(s.url)
	if got := lastUsed(); !got.Equal(signedIn) {
		t.Fatal("wrote to the database right after the last time")
	}

	// a session from before this column existed
	if _, err := s.db.Exec(`UPDATE web_sessions SET last_used_at = NULL, created_at = '2026-01-01 00:00:00'`); err != nil {
		t.Fatal(err)
	}
	b.get(s.url)
	if got := lastUsed(); time.Since(got) > time.Minute {
		t.Fatalf("last used %s after a visit", got)
	}
}
