package endpoint

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func formStatus(s *Server, name string) int {
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "http://example.org/_hotdog/forms/"+name+"/token", nil))
	return rec.Code
}

func TestReloadPicksUpNewForm(t *testing.T) {
	s, _, dir := setup(t, "")
	if changed, err := s.reloadIfChanged(); changed || err != nil {
		t.Fatalf("nothing changed, yet reload said %v, %v", changed, err)
	}
	if formStatus(s, "newsletter") != 404 {
		t.Fatal("newsletter form exists before it was written")
	}
	os.WriteFile(filepath.Join(dir, "site", "forms", "newsletter.yaml"), []byte("to: hello@example.org\nfields:\n  - { name: email, type: email, required: true }\n"), 0o644)
	if changed, err := s.reloadIfChanged(); !changed || err != nil {
		t.Fatalf("a new form wasn't picked up: %v, %v", changed, err)
	}
	if formStatus(s, "newsletter") != 200 {
		t.Fatal("newsletter form not served after reload")
	}
	if formStatus(s, "contact") != 200 {
		t.Fatal("contact form lost in reload")
	}
}

func TestReloadKeepsOldFormsOnError(t *testing.T) {
	s, _, dir := setup(t, "")
	// A form that emails an address outside the site's recipients would be
	// refused at start; on reload it must not take the working forms down.
	os.WriteFile(filepath.Join(dir, "endpoint.yaml"), []byte(strings.Replace(mustRead(t, filepath.Join(dir, "endpoint.yaml")),
		"{ dir: site, public: public, store: store }", "{ dir: site, public: public, store: store, recipients: [other@example.net] }", 1)), 0o644)
	if _, err := s.reloadIfChanged(); err == nil || !strings.Contains(err.Error(), "recipients") {
		t.Fatalf("bad config reloaded: %v", err)
	}
	if formStatus(s, "contact") != 200 {
		t.Fatal("a failed reload took the form down")
	}
	// The failure is reported once, not on every round.
	if changed, err := s.reloadIfChanged(); changed || err != nil {
		t.Fatalf("an unchanged failure was retried: %v, %v", changed, err)
	}
}

func TestReloadSeesSwappedFolder(t *testing.T) {
	s, _, dir := setup(t, "")
	site := filepath.Join(dir, "site")
	// What pull -source does: a new folder renamed into place, here with
	// the contact form gone and the same file times.
	fresh := site + ".new"
	os.MkdirAll(filepath.Join(fresh, "forms"), 0o755)
	os.WriteFile(filepath.Join(fresh, "site.yaml"), []byte(mustRead(t, filepath.Join(site, "site.yaml"))), 0o644)
	os.WriteFile(filepath.Join(fresh, sourceStamp), []byte("abc123\n"), 0o644)
	then := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(fresh, "site.yaml"), then, then)
	os.RemoveAll(site)
	if err := os.Rename(fresh, site); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.reloadIfChanged(); !changed || err != nil {
		t.Fatalf("swapped folder not reloaded: %v, %v", changed, err)
	}
	if formStatus(s, "contact") != 404 {
		t.Fatal("a removed form is still served")
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
