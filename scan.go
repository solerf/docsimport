package main

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// scanResult lists what a scan found, as slash-separated paths relative to the scan root.
type scanResult struct {
	Files   []string // markdown files to import
	HTML    []string // standalone HTML documents to import
	Ignored []string // ignored markdown and HTML files, and ignored directories (with a trailing "/")
}

// scan walks root and collects the markdown and HTML files that are not ignored. exclude is an
// absolute directory that is never descended into (the Hugo site, when it sits inside root).
// Symlinks are not followed.
func scan(root string, rules ignoreRules, exclude string) (scanResult, error) {
	var res scanResult
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if p == exclude {
				return filepath.SkipDir
			}
			if rules.match(rel, true) {
				res.Ignored = append(res.Ignored, rel+"/")
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		isHTML := ext == ".html" || ext == ".htm"
		if ext != ".md" && !isHTML {
			return nil
		}
		if rules.match(rel, false) {
			res.Ignored = append(res.Ignored, rel)
			return nil
		}
		if isHTML {
			res.HTML = append(res.HTML, rel)
		} else {
			res.Files = append(res.Files, rel)
		}
		return nil
	})
	sort.Strings(res.Files)
	sort.Strings(res.HTML)
	sort.Strings(res.Ignored)
	return res, err
}
