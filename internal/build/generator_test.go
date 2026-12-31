package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddGenerator(t *testing.T) {
	const tag = `<meta name="generator" content="HotDog CMS">`
	for name, c := range map[string]struct{ in, want string }{
		"added":            {`<html><head><title>A</title></head><body></body></html>`, `<html><head><title>A</title>` + tag + "\n" + `</head><body></body></html>`},
		"any case":         {`<HTML><HEAD></HEAD></HTML>`, `<HTML><HEAD>` + tag + "\n" + `</HEAD></HTML>`},
		"named already":    {`<head><meta name="Generator" content="Other"></head>`, ``},
		"no head":          {`<p>Hello</p>`, ``},
		"empty":            {``, ``},
		"head in the body": {`<body><p></head></p></body>`, ``},
		"in a script":      {`<head><script>var a = "</head>";</script></head>`, `<head><script>var a = "</head>";</script>` + tag + "\n" + `</head>`},
		"in a comment":     {`<head><!-- </head> --></head>`, `<head><!-- </head> -->` + tag + "\n" + `</head>`},
	} {
		want := c.want
		if want == "" {
			want = c.in
		}
		if got := string(addGenerator([]byte(c.in))); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

// Every page names HotDog once, in the build and in the editor's preview,
// and generator: false leaves it out of both.
func TestGeneratorSetting(t *testing.T) {
	const tag = `<meta name="generator" content="HotDog CMS">`
	dir := writeStarter(t)
	count := func(want int) string {
		t.Helper()
		res, err := Run(Options{SiteDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"index.html", "about/index.html", "tags/hotdog-cms/index.html", "404.html"} {
			page, err := os.ReadFile(filepath.Join(res.Out, f))
			if err != nil {
				t.Fatal(err)
			}
			if n := strings.Count(string(page), tag); n != want {
				t.Errorf("%s has the tag %d times, want %d", f, n, want)
			}
		}
		src, err := os.ReadFile(filepath.Join(dir, "content", "about.md"))
		if err != nil {
			t.Fatal(err)
		}
		page, _, err := RenderPage(dir, "content/about.md", src, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(page), tag); n != want {
			t.Errorf("the preview has the tag %d times, want %d", n, want)
		}
		manifest, err := os.ReadFile(filepath.Join(res.Out, PagesManifest))
		if err != nil {
			t.Fatal(err)
		}
		return string(manifest)
	}
	with := count(1)

	f := filepath.Join(dir, "site.yaml")
	cfg, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, append(cfg, "\ngenerator: false\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	// Search engines aren't told every page changed because of the tag.
	if without := count(0); without != with {
		t.Error("the tag changes the pages manifest")
	}
}
