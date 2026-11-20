package main

import (
	"fmt"
	"html"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// htmlShortcode is the Hugo shortcode the wrapper pages call. The site must provide it; it
// receives "src", the document's path relative to the site root, and embeds it.
const htmlShortcode = "htmldoc"

var titleRE = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// wrapperPath is the page that embeds the HTML document rel: the same path with a .md
// extension, or with a "-html" suffix when a markdown file already has that name
// (guide.md next to guide.html).
func wrapperPath(rel string, taken map[string]bool) string {
	stem := strings.TrimSuffix(rel, path.Ext(rel))
	for name := range taken {
		if strings.EqualFold(name, stem+".md") {
			return stem + "-html.md"
		}
	}
	return stem + ".md"
}

// wrapperPage builds the markdown page that embeds the HTML document at src, which is
// published at html/<sourceName>/<rel>. Its title is the document's <title>, or the file
// name when there is none.
func wrapperPage(src, sourceName, rel string) ([]byte, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return nil, err
	}
	title := ""
	if m := titleRE.FindSubmatch(data); m != nil {
		title = strings.Join(strings.Fields(html.UnescapeString(string(m[1]))), " ")
	}
	if title == "" {
		title = strings.TrimSuffix(path.Base(rel), path.Ext(rel))
	}
	url := path.Join("html", sourceName, rel)
	return fmt.Appendf(nil, "---\ntitle: %s\n---\n\n{{< %s src=%s >}}\n",
		strconv.Quote(title), htmlShortcode, strconv.Quote(url)), nil
}
