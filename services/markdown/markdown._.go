package markdown

import (
	"bytes"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/util"
)

type Markdown struct {
	md   goldmark.Markdown
	docs goldmark.Markdown
}

func extensions() goldmark.Option {
	return goldmark.WithExtensions(
		extension.Strikethrough,
		extension.TaskList,
		extension.NewTable(),
		highlighting.NewHighlighting(

			highlighting.WithStyle("xcode"),
			highlighting.WithFormatOptions(
				chromahtml.WithLineNumbers(true),
			),
		),
	)
}

func New(opts ...Option) (*Markdown, error) {
	md := new(Markdown)

	var o options
	for _, opt := range opts {
		opt(&o)
	}

	if o.empty() {
		md.md = goldmark.New(
			extensions(),
		)
	} else {
		md.md = goldmark.New(
			extensions(),
			goldmark.WithParserOptions(
				parser.WithASTTransformers(util.Prioritized(linkTransformer{o}, 100)),
			),
		)
	}

	md.docs = goldmark.New(
		extensions(),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
	)

	return md, nil
}

func (md *Markdown) Startup() (err error) {
	return nil
}

func (md *Markdown) Shutdown() (err error) {
	return nil
}

func convert(md goldmark.Markdown, src string) (dst string, err error) {
	var buf bytes.Buffer
	if err = md.Convert([]byte(src), &buf); err != nil {
		return dst, err
	}

	dst = buf.String()
	return dst, nil
}

func (md *Markdown) Convert(src string) (dst string, err error) {
	return convert(md.md, src)
}

func (md *Markdown) ConvertDocs(src string) (dst string, err error) {
	return convert(md.docs, src)
}
