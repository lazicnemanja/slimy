# slimy

Minimal static site generator in Go. One dependency ([Goldmark](https://github.com/yuin/goldmark)), no build pipeline.

## Usage

```sh
go run ./cmd/slimy build   # build site into public/
go run ./cmd/slimy serve   # build and serve on http://localhost:8080
```

## Content

### Blog posts

Create a Markdown file at `data/blog/{lang}/{slug}.md`:

```
---
title: My Post
date: 2026-03-09
category: programming
translation: /en/blog/my-post/   # optional, link to translated version
---

Post content here.
```

The language is inferred from the directory name (`en`, `rs`, etc.). The slug becomes the URL: `/en/blog/my-post/`.

### Projects

Create a Markdown file at `data/projects/{slug}.md`:

```
---
title: My Project
description: Short description shown in the project list.
tags: go, css
github: https://github.com/you/project
link: https://example.com
---

Project content here.
```

### Static files

Everything in `static/` is copied as-is to `public/`. Put CSS, images, fonts, etc. here.

## Adding images

1. Place the image in `static/images/`:

```
static/
  images/
    my-photo.jpg
```

2. Reference it in any Markdown file using the root-relative path:

```markdown
![Alt text](/images/my-photo.jpg)
```

That's it — the image will be available at `/images/my-photo.jpg` after build.

## Structure

```
data/
  blog/{lang}/*.md     # blog posts
  projects/*.md        # project pages
static/                # copied verbatim to public/
templates/             # Go html/template files
public/                # generated output (do not edit)
```
