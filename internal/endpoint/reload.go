package endpoint

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

// sourceStamp is the file the pull agent's -source writes into its copy,
// naming the commit (publish.SourceStamp).
const sourceStamp = ".hotdog-source"

// site is the site answering for host, or nil.
func (s *Server) site(host string) *siteRuntime {
	return (*s.sites.Load())[host]
}

// Reload reads endpoint.yaml and every site's site.yaml and forms again. The
// new sites take over only if all of it loads; otherwise the old ones carry
// on and the error says why. listen, smtp, rate_limit, trusted_proxies,
// viewer and source are read at start only.
func (s *Server) Reload() error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	return s.reloadLocked()
}

func (s *Server) reloadLocked() error {
	cfg, sites, err := LoadConfig(s.configFile)
	if err != nil {
		// Remember what failed, so it's reported once, not every round.
		s.seen = fingerprint(s.configFile, *s.sites.Load())
		return err
	}
	s.seen = fingerprint(s.configFile, sites)
	s.sites.Store(&sites)
	a, b := *cfg, *s.cfg
	a.Sites, b.Sites = nil, nil
	if !reflect.DeepEqual(a, b) {
		s.log.Printf("reload: settings outside sites: in %s take effect on restart", s.configFile)
	}
	return nil
}

// Watch reloads whenever endpoint.yaml, a site's site.yaml or one of its
// forms changes, or a site's folder is swapped for a new one, as the pull
// agent's -source does. It checks every interval and never returns.
func (s *Server) Watch(every time.Duration) {
	for range time.Tick(every) {
		changed, err := s.reloadIfChanged()
		switch {
		case err != nil:
			s.log.Printf("reload: %v; still serving the forms loaded before", err)
		case changed:
			s.log.Printf("reload: sites and forms reloaded")
		}
	}
}

// reloadIfChanged reloads when the files behind the sites have changed
// since the last load, and says whether it did.
func (s *Server) reloadIfChanged() (bool, error) {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if fingerprint(s.configFile, *s.sites.Load()) == s.seen {
		return false, nil
	}
	if err := s.reloadLocked(); err != nil {
		return false, err
	}
	return true, nil
}

// fingerprint sums up the files a load reads. A folder swapped in whole
// (rename) is caught by its stamp or by its files' times, even when the
// sizes match.
func fingerprint(configFile string, sites map[string]*siteRuntime) string {
	var b strings.Builder
	stat := func(p string) {
		fi, err := os.Stat(p)
		if err != nil {
			fmt.Fprintf(&b, "%s -\n", p)
			return
		}
		fmt.Fprintf(&b, "%s %d %d\n", p, fi.Size(), fi.ModTime().UnixNano())
	}
	stat(configFile)
	var dirs []string
	done := map[string]bool{}
	for _, rt := range sites {
		if !done[rt.cfg.Dir] {
			done[rt.cfg.Dir] = true
			dirs = append(dirs, rt.cfg.Dir)
		}
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		if stamp, err := os.ReadFile(filepath.Join(d, sourceStamp)); err == nil {
			fmt.Fprintf(&b, "%s stamp %s\n", d, strings.TrimSpace(string(stamp)))
		}
		stat(filepath.Join(d, "site.yaml"))
		stat(filepath.Join(d, "forms"))
		forms, _ := filepath.Glob(filepath.Join(d, "forms", "*.yaml"))
		sort.Strings(forms)
		for _, f := range forms {
			stat(f)
		}
	}
	return b.String()
}
