package main

import (
	"bytes"
	"html/template"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
)

type BlogPost struct {
	Title       string
	Date        time.Time
	DateStr     string
	Category    string
	Cover       string
	Slug        string
	Lang        string
	Translation string
	Content     template.HTML
}

type Project struct {
	Title       string
	Description string
	Tags        []string
	GitHub      string
	Link        string
	Slug        string
	Content     template.HTML
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
)

func parseFrontmatter(src string) (map[string]string, string) {
	meta := make(map[string]string)
	src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	if !strings.HasPrefix(src, "---") {
		return meta, src
	}
	src = src[3:]
	end := strings.Index(src, "\n---")
	if end == -1 {
		return meta, src
	}
	header, body := src[:end], strings.TrimPrefix(src[end+4:], "\n")
	for _, line := range strings.Split(header, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), ":"); ok {
			meta[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return meta, body
}

func toHTML(src string) (template.HTML, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

func parseBlogPost(slug, lang, content string) (*BlogPost, error) {
	meta, body := parseFrontmatter(content)
	html, err := toHTML(body)
	if err != nil {
		return nil, err
	}
	post := &BlogPost{
		Title:       meta["title"],
		Category:    meta["category"],
		Cover:       meta["cover"],
		Slug:        slug,
		Lang:        lang,
		Translation: meta["translation"],
		Content:     html,
	}
	if ds := meta["date"]; ds != "" {
		if t, err := time.Parse("2006-01-02", ds); err == nil {
			post.Date = t
			post.DateStr = t.Format("January 2, 2006")
		}
	}
	return post, nil
}

func parseProject(slug, content string) (*Project, error) {
	meta, body := parseFrontmatter(content)
	html, err := toHTML(body)
	if err != nil {
		return nil, err
	}
	proj := &Project{
		Title:       meta["title"],
		Description: meta["description"],
		GitHub:      meta["github"],
		Link:        meta["link"],
		Slug:        slug,
		Content:     html,
	}
	for _, t := range strings.Split(meta["tags"], ",") {
		if t = strings.TrimSpace(t); t != "" {
			proj.Tags = append(proj.Tags, t)
		}
	}
	return proj, nil
}
