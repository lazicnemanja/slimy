package main

import (
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type LangLink struct {
	Code string
	URL  string
}

type pageData struct {
	Title     string
	Posts     []*BlogPost
	Projects  []*Project
	Post      *BlogPost
	Project   *Project
	Category  string
	Lang      string
	LangLinks []LangLink
}

func build() error {
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return fmt.Errorf("parsing templates: %w", err)
	}

	os.RemoveAll("public")

	if err := copyDir("static", "public"); err != nil {
		return fmt.Errorf("copying static files: %w", err)
	}

	posts, err := loadPosts()
	if err != nil {
		return fmt.Errorf("loading blog posts: %w", err)
	}
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Date.After(posts[j].Date)
	})

	langs := collectLangs(posts)
	postsByLang := map[string][]*BlogPost{}
	for _, p := range posts {
		postsByLang[p.Lang] = append(postsByLang[p.Lang], p)
	}

	projects, err := loadProjects()
	if err != nil {
		return fmt.Errorf("loading projects: %w", err)
	}

	render := func(path, name string, data pageData) error {
		return renderToFile(tmpl, path, name, data)
	}

	if err := render("public/index.html", "home.html", pageData{
		Title: "Nemanja Lazić",
	}); err != nil {
		return err
	}

	for _, lang := range langs {
		langPosts := postsByLang[lang]

		// Blog index
		if err := render(
			fmt.Sprintf("public/%s/blog/index.html", lang),
			"blog-index.html",
			pageData{
				Title:     "Blog — Nemanja Lazić",
				Posts:     langPosts,
				Lang:      lang,
				LangLinks: makeLangLinks(langs, lang, ""),
			},
		); err != nil {
			return err
		}

		// Individual posts
		for _, post := range langPosts {
			if err := render(
				fmt.Sprintf("public/%s/blog/%s/index.html", lang, post.Slug),
				"blog-post.html",
				pageData{
					Title:     post.Title + " — Nemanja Lazić",
					Post:      post,
					Lang:      lang,
					LangLinks: makeLangLinks(langs, lang, post.Translation),
				},
			); err != nil {
				return err
			}
		}

		// Category pages
		cats := map[string][]*BlogPost{}
		for _, p := range langPosts {
			if p.Category != "" {
				cats[p.Category] = append(cats[p.Category], p)
			}
		}
		for cat, catPosts := range cats {
			if err := render(
				fmt.Sprintf("public/%s/blog/category/%s/index.html", lang, cat),
				"blog-index.html",
				pageData{
					Title:     cat + " — Blog — Nemanja Lazić",
					Posts:     catPosts,
					Category:  cat,
					Lang:      lang,
					LangLinks: makeLangLinks(langs, lang, ""),
				},
			); err != nil {
				return err
			}
		}
	}

	if err := render("public/projects/index.html", "projects-index.html", pageData{
		Title:    "Projects — Nemanja Lazić",
		Projects: projects,
	}); err != nil {
		return err
	}

	for _, proj := range projects {
		if err := render(
			filepath.Join("public/projects", proj.Slug, "index.html"),
			"project.html",
			pageData{Title: proj.Title + " — Nemanja Lazić", Project: proj},
		); err != nil {
			return err
		}
	}

	return nil
}

func collectLangs(posts []*BlogPost) []string {
	seen := map[string]bool{}
	var langs []string
	for _, p := range posts {
		if !seen[p.Lang] {
			seen[p.Lang] = true
			langs = append(langs, p.Lang)
		}
	}
	sort.Strings(langs)
	return langs
}

func makeLangLinks(langs []string, currentLang, translationURL string) []LangLink {
	links := make([]LangLink, len(langs))
	for i, lang := range langs {
		if lang == currentLang {
			links[i] = LangLink{Code: lang}
		} else {
			url := "/" + lang + "/blog/"
			if translationURL != "" {
				url = translationURL
			}
			links[i] = LangLink{Code: lang, URL: url}
		}
	}
	return links
}

func loadPosts() ([]*BlogPost, error) {
	entries, err := os.ReadDir("data/blog")
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var posts []*BlogPost
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		lang := entry.Name()
		dirPath := filepath.Join("data/blog", lang)
		err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			slug := strings.TrimSuffix(filepath.Base(path), ".md")
			post, err := parseBlogPost(slug, lang, string(b))
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			posts = append(posts, post)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return posts, nil
}

func loadProjects() ([]*Project, error) {
	var projects []*Project
	err := filepath.Walk("data/projects", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		slug := strings.TrimSuffix(filepath.Base(path), ".md")
		proj, err := parseProject(slug, string(b))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		projects = append(projects, proj)
		return nil
	})
	if os.IsNotExist(err) {
		return nil, nil
	}
	return projects, err
}

func renderToFile(tmpl *template.Template, path, name string, data pageData) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return tmpl.ExecuteTemplate(f, name, data)
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		dstPath := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}
		return copyFile(path, dstPath)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
