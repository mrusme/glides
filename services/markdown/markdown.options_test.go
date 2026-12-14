package markdown

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

const testRel = "nofollow ugc noopener"

func filesOnly(href []byte) bool {
	return bytes.HasPrefix(href, []byte("/files/")) && !bytes.Contains(href, []byte(".."))
}

func convertWith(t *testing.T, src string, opts ...Option) string {
	t.Helper()
	md, err := New(opts...)
	if err != nil {
		t.Fatal(err)
	}
	html, err := md.Convert(src)
	if err != nil {
		t.Fatal(err)
	}
	return html
}

func TestLinksLeavingTheSiteGetRel(t *testing.T) {
	for _, src := range []string{
		"[a](https://elsewhere.example/)",
		"[a](http:elsewhere.example)",
		"[a](&#104;ttps://elsewhere.example/)",
		"[a](https&colon;//elsewhere.example/)",
		"[a](https\\://elsewhere.example/)",
		"[a](https://elsewhere.example/%zz)",
		"[a](<https://elsewhere.example/a\tb>)",
		"[a](//elsewhere.example/)",
		"<https://elsewhere.example/>",
		"[a][r]\n\n[r]: https://elsewhere.example/",
		"| x |\n|---|\n| [a](https://elsewhere.example/) |",
		"[a](elsewhere.example)",
	} {
		if html := convertWith(t, src, WithExternalLinkRel(testRel)); !strings.Contains(html, `rel="`+testRel+`"`) {
			t.Errorf("%q renders without rel: %s", src, html)
		}
	}
	for _, src := range []string{"[a](/forum)", "[a](#post-1)", "[a](?page=2)", "[a](/)", "[a](/\\elsewhere.example/)"} {
		if html := convertWith(t, src, WithExternalLinkRel(testRel)); strings.Contains(html, "rel=") {
			t.Errorf("%q, a link on the site, got rel: %s", src, html)
		}
	}
}

func TestImagesOutsideTheFilterBecomeLinksOrText(t *testing.T) {
	opts := []Option{WithExternalLinkRel(testRel), WithImageFilter(filesOnly)}
	for src, want := range map[string]string{
		"![cat](/files/cat.png)":                                  `<img src="/files/cat.png" alt="cat">`,
		"![cat](https://tracker.example/c.png)":                   `<a href="https://tracker.example/c.png" rel="` + testRel + `">cat</a>`,
		"![](https://tracker.example/c.png)":                      `<a href="https://tracker.example/c.png" rel="` + testRel + `">https://tracker.example/c.png</a>`,
		"![out](/session/signout)":                                `<a href="/session/signout">out</a>`,
		"![x](/files/../secret)":                                  `<a href="/files/../secret">x</a>`,
		"![x](data:image/png;base64,AAAA)":                        `<p>x</p>`,
		"![](data:image/png;base64,AAAA)":                         `<p></p>`,
		"[![cat](/files/cat.png)](https://example.org)":           `<a href="https://example.org" rel="` + testRel + `"><img src="/files/cat.png" alt="cat"></a>`,
		"[![a](https://x.example/i.png)](https://y.example/)":     `<a href="https://y.example/" rel="` + testRel + `">a</a>`,
		"[![](https://x.example/i.png)](https://y.example/)":      `<a href="https://y.example/" rel="` + testRel + `">https://x.example/i.png</a>`,
		"![o ![i](https://x.example/i.png)](https://y.example/o)": `<a href="https://y.example/o" rel="` + testRel + `">o i</a>`,
	} {
		html := convertWith(t, src, opts...)
		if !strings.Contains(html, want) {
			t.Errorf("%q = %s, want %s", src, html, want)
		}
		if strings.Contains(html, "<img") && !strings.Contains(want, "<img") {
			t.Errorf("%q still renders an image: %s", src, html)
		}
		if strings.Count(html, "<a ") > 1 {
			t.Errorf("%q renders a link inside a link: %s", src, html)
		}
	}
}

func TestNoOptionsRenderAsBefore(t *testing.T) {
	src := "![cat](https://tracker.example/c.png) [a](https://elsewhere.example/) <https://x.example/>\n\n| a |\n|---|\n| b |\n\n```go\nfunc f() {}\n```\n"
	var want bytes.Buffer
	if err := goldmark.New(extensions()).Convert([]byte(src), &want); err != nil {
		t.Fatal(err)
	}
	if got := convertWith(t, src); got != want.String() {
		t.Errorf("without options:\n%s\nwant:\n%s", got, want.String())
	}
}
