package main

import (
	"fmt"
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// ignoreRule is one parsed ignore pattern. The syntax follows .gitignore:
//
//   - a pattern without "/" matches the name of a file or directory at any depth
//     ("node_modules", "*.html", "CHANGELOG.md");
//   - a pattern with "/" matches the path relative to the scan root, where "*" stays
//     within one path segment and "**" crosses segments ("docs/drafts", "**/templates/*.md");
//   - a trailing "/" restricts the pattern to directories.
//
// An ignored directory is not descended into.
type ignoreRule struct {
	pattern  string
	anchored bool // match against the relative path instead of the base name
	dirOnly  bool
}

type ignoreRules []ignoreRule

func parseIgnores(patterns []string) (ignoreRules, error) {
	rules := make(ignoreRules, 0, len(patterns))
	for _, raw := range patterns {
		p := strings.TrimSpace(raw)
		r := ignoreRule{dirOnly: strings.HasSuffix(p, "/")}
		p = strings.TrimSuffix(p, "/")
		r.anchored = strings.Contains(p, "/")
		p = strings.TrimPrefix(p, "/")
		if p == "" {
			return nil, fmt.Errorf("empty ignore pattern %q", raw)
		}
		if !doublestar.ValidatePattern(p) {
			return nil, fmt.Errorf("invalid ignore pattern %q", raw)
		}
		r.pattern = p
		rules = append(rules, r)
	}
	return rules, nil
}

// match reports whether rel (slash-separated, relative to the scan root) is ignored.
func (rules ignoreRules) match(rel string, isDir bool) bool {
	for _, r := range rules {
		if r.dirOnly && !isDir {
			continue
		}
		target := path.Base(rel)
		if r.anchored {
			target = rel
		}
		if ok, _ := doublestar.Match(r.pattern, target); ok {
			return true
		}
	}
	return false
}
