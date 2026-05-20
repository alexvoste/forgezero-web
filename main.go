package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

type pageData struct {
	Title   string
	Content template.HTML
	TOC     []Heading
}

//go:embed templates/index.html
var tmplFS embed.FS

//go:embed forgezero-complete.md
var docContent []byte
var tmpl = template.Must(template.New("tmpl").ParseFS(tmplFS, "templates/*.html"))

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.Table,
		extension.Strikethrough,
		extension.TaskList,
		extension.Linkify,
		extension.NewTypographer(),
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
	),
	goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
)

type Heading struct {
	ID    string
	Level int
	Text  string
}

func slugify(s string) string {
	s = strings.ToLower(s)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

func buildTOC(markdown []byte) []Heading {
	mdParser := goldmark.New(goldmark.WithExtensions(extension.GFM))
	reader := text.NewReader(markdown)
	doc := mdParser.Parser().Parse(reader)
	var toc []Heading
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if n.Kind() == ast.KindHeading {
			h := n.(*ast.Heading)
			var txt []byte
			for c := h.FirstChild(); c != nil; c = c.NextSibling() {
				seg := c.Text(markdown)
				txt = append(txt, seg...)
			}
			textStr := string(txt)
			id := slugify(textStr)
			toc = append(toc, Heading{ID: id, Level: h.Level, Text: textStr})
		}
		return ast.WalkContinue, nil
	})
	return toc
}

func addHeadingIDs(html string) string {
	re := regexp.MustCompile(`(?s)<h([1-6])>(.*?)</h[1-6]>`)
	return re.ReplaceAllStringFunc(html, func(m string) string {
		sub := re.FindStringSubmatch(m)
		if len(sub) < 3 {
			return m
		}
		level := sub[1]
		inner := sub[2]
		strip := regexp.MustCompile(`<.*?>`)
		text := strip.ReplaceAllString(inner, "")
		id := slugify(text)
		return "<h" + level + " id=\"" + id + "\">" + inner + "</h" + level + ">"
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", index)
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	toc := buildTOC(docContent)
	var out bytes.Buffer
	if err := md.Convert(docContent, &out); err != nil {
		http.Error(w, "unable to render documentation", http.StatusInternalServerError)
		return
	}

	html := addHeadingIDs(out.String())
	tplData := pageData{
		Title:   "ForgeZero NEXUS Documentation",
		Content: template.HTML(html),
		TOC:     toc,
	}

	if err := tmpl.ExecuteTemplate(w, "index", tplData); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
