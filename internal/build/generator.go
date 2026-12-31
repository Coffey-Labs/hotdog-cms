package build

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

// generatorTag names HotDog in every page's head, as most site builders do,
// so anyone can tell what a site is made with. There's no version in it: a
// site's pages shouldn't all change with each release, nor say which release
// they came from. generator: false in site.yaml leaves it out.
const generatorTag = `<meta name="generator" content="HotDog CMS">` + "\n"

// addGenerator puts the tag at the end of a rendered page's head. It's done
// here rather than in the theme's head, so sites get it whatever their
// templates look like. A page that names a generator itself, or has no head,
// is returned as it is.
func addGenerator(page []byte) []byte {
	z := html.NewTokenizer(bytes.NewReader(page))
	at := 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return page // the end, with no </head>
		}
		start := at
		at += len(z.Raw())
		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data == "body" {
				return page
			}
			if t.Data != "meta" {
				continue
			}
			for _, a := range t.Attr {
				if a.Key == "name" && strings.EqualFold(strings.TrimSpace(a.Val), "generator") {
					return page
				}
			}
		case html.EndTagToken:
			if name, _ := z.TagName(); string(name) != "head" {
				continue
			}
			out := make([]byte, 0, len(page)+len(generatorTag))
			out = append(out, page[:start]...)
			out = append(out, generatorTag...)
			return append(out, page[start:]...)
		}
	}
}
