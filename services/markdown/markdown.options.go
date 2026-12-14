package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Option func(*options)

type options struct {
	externalRel string
	allowImage  func(href []byte) bool
}

func (o options) empty() bool {
	return o.externalRel == "" && o.allowImage == nil
}

func WithExternalLinkRel(rel string) Option {
	return func(o *options) {
		o.externalRel = rel
	}
}

func WithImageFilter(allow func(href []byte) bool) Option {
	return func(o *options) {
		o.allowImage = allow
	}
}

type linkTransformer struct {
	o options
}

func (lt linkTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	if lt.o.allowImage != nil {
		replaceImages(doc, lt.o.allowImage)
	}
	if lt.o.externalRel != "" {
		setExternalRel(doc, reader.Source(), []byte(lt.o.externalRel))
	}
}

func replaceImages(doc *ast.Document, allow func(href []byte) bool) {
	var images []*ast.Image
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if img, ok := n.(*ast.Image); ok && entering && !allow(util.URLEscape(img.Destination, true)) {
			images = append(images, img)
		}
		return ast.WalkContinue, nil
	})

	for _, img := range images {
		parent := img.Parent()
		dataURL := bytes.HasPrefix(bytes.ToLower(bytes.TrimSpace(img.Destination)), []byte("data:"))
		if dataURL || insideLink(img) {
			if !img.HasChildren() && !dataURL {
				parent.InsertBefore(parent, img, ast.NewString(img.Destination))
			}
			for child := img.FirstChild(); child != nil; {
				next := child.NextSibling()
				parent.InsertBefore(parent, img, child)
				child = next
			}
			parent.RemoveChild(parent, img)
			continue
		}

		link := ast.NewLink()
		link.Destination = img.Destination
		link.Title = img.Title
		if !img.HasChildren() {
			link.AppendChild(link, ast.NewString(img.Destination))
		}
		for child := img.FirstChild(); child != nil; {
			next := child.NextSibling()
			link.AppendChild(link, child)
			child = next
		}
		parent.ReplaceChild(parent, img, link)
	}
}

func setExternalRel(doc *ast.Document, source []byte, rel []byte) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch link := n.(type) {
		case *ast.Link:
			if !local(link.Destination) {
				link.SetAttributeString("rel", rel)
			}
		case *ast.AutoLink:
			if !local(link.URL(source)) {
				link.SetAttributeString("rel", rel)
			}
		}
		return ast.WalkContinue, nil
	})
}

func insideLink(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.Link, *ast.AutoLink:
			return true
		}
	}
	return false
}

func local(destination []byte) bool {
	href := string(util.URLEscape(destination, true))
	switch {
	case strings.HasPrefix(href, "#"), strings.HasPrefix(href, "?"):
		return true
	case strings.HasPrefix(href, "/"):
		return len(href) == 1 || (href[1] != '/' && href[1] != '\\')
	}
	return false
}
