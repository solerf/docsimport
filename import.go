package main

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// write is one file this run puts into the Hugo site.
type write struct {
	dst  string // absolute target path
	src  string // absolute source path to copy, when data is nil
	data []byte // generated content
}

// entry is one source file and the files it becomes in the site: one for a markdown file,
// two for an HTML document (the document itself and its wrapper page). A generated section
// page (_index.md) is an entry too, with no source file.
type entry struct {
	rel    string // source path relative to the scan root, slash-separated; for a section page, its path relative to the destination
	action string // "copy", "html" or "index", for the report
	writes []write
}

// Import scans the source and copies its markdown files, keeping their relative paths,
// into the destination directory. A page without front matter gets a title from its first
// H1, and every directory without an _index.md gets a generated one. HTML documents go to
// the static directory, each with a generated wrapper page next to the markdown. The
// source is only read. Progress is written to w.
func Import(o Options, w io.Writer) error {
	if err := o.Normalize(); err != nil {
		return err
	}
	rules, err := parseIgnores(o.Ignores)
	if err != nil {
		return err
	}
	res, err := scan(o.SourceScan, rules, o.HugoDir)
	if err != nil {
		return fmt.Errorf("scanning %s: %w", o.SourceScan, err)
	}
	dest, htmlDest := o.DestDir(), o.HTMLDir()
	entries, err := plan(o, res)
	if err != nil {
		return err
	}

	nSource := len(res.Files) + len(res.HTML)

	// Source files with a target that already exists. After --clean there are none.
	existing := map[string]bool{}
	first := ""
	if !o.Clean {
		for _, e := range entries {
			for _, wr := range e.writes {
				if _, err := os.Lstat(wr.dst); err == nil {
					existing[e.rel] = true
					if first == "" {
						first = wr.dst
					}
				}
			}
		}
	}
	var conflict error
	if o.NoOverwrite && len(existing) > 0 {
		conflict = fmt.Errorf("%d file(s) already exist in the target and overwriting is off (first: %s); nothing was written",
			len(existing), first)
	}

	// The same listing for a dry run and a real one: what is ignored, then one line per file.
	if o.DryRun {
		fmt.Fprintln(w, "dry run: nothing is written")
	}
	fmt.Fprintf(w, "source: %s\ndest:   %s\n", o.SourceScan, dest)
	if len(res.HTML) > 0 {
		fmt.Fprintf(w, "html:   %s\n", htmlDest)
	}
	if o.Clean {
		verb := "removing"
		if o.DryRun {
			verb = "would remove"
		}
		fmt.Fprintf(w, "%s %s first\n%s %s first\n", verb, dest, verb, htmlDest)
	}
	for _, f := range res.Ignored {
		fmt.Fprintf(w, "ignore  %s\n", f)
	}
	for _, e := range entries {
		action := e.action
		if existing[e.rel] {
			action = "exists"
			if !o.NoOverwrite {
				action = "update"
			}
		}
		fmt.Fprintf(w, "%-6s  %s\n", action, e.rel)
	}
	if o.DryRun {
		fmt.Fprintf(w, "%d file(s) would be copied (%d HTML, %d already exist in the target), %d section page(s) would be created, %d path(s) ignored\n",
			nSource, len(res.HTML), len(existing), len(entries)-nSource, len(res.Ignored))
		return conflict
	}
	if conflict != nil {
		return conflict
	}

	if o.Clean {
		if err := os.RemoveAll(dest); err != nil {
			return err
		}
		if err := os.RemoveAll(htmlDest); err != nil {
			return err
		}
	}
	for _, e := range entries {
		for _, wr := range e.writes {
			if err := wr.run(); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(w, "%d file(s) copied (%d HTML, %d replaced an existing file), %d section page(s) created, %d path(s) ignored\n",
		nSource, len(res.HTML), len(existing), len(entries)-nSource, len(res.Ignored))
	return nil
}

// plan turns the scan result into the files to write, ordered by source path.
func plan(o Options, res scanResult) ([]entry, error) {
	dest, htmlDest := o.DestDir(), o.HTMLDir()
	entries := make([]entry, 0, len(res.Files)+len(res.HTML))
	taken := map[string]bool{} // page paths in use, relative to dest
	for _, f := range res.Files {
		taken[f] = true
		src := filepath.Join(o.SourceScan, filepath.FromSlash(f))
		data, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry{rel: f, action: "copy", writes: []write{{
			data: withTitle(data),
			dst:  filepath.Join(dest, filepath.FromSlash(f)),
		}}})
	}
	for _, f := range res.HTML {
		src := filepath.Join(o.SourceScan, filepath.FromSlash(f))
		page := wrapperPath(f, taken)
		if taken[page] {
			return nil, fmt.Errorf("no free page name for %s: %s is already used", f, page)
		}
		taken[page] = true
		data, err := wrapperPage(src, o.SourceName, f)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry{rel: f, action: "html", writes: []write{
			{src: src, dst: filepath.Join(htmlDest, filepath.FromSlash(f))},
			{data: data, dst: filepath.Join(dest, filepath.FromSlash(page))},
		}})
	}
	entries = append(entries, sectionPages(o, taken)...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].rel < entries[j].rel })
	return entries, nil
}

// sectionPages plans an _index.md for every directory that holds pages (the paths in
// taken, relative to the destination) and for the directories of a nested source name.
// One that the source provides, or that already exists in the site, is left alone, so a
// hand-edited section page survives later imports. --clean removes the ones inside the
// destination with everything else, and they are created again.
func sectionPages(o Options, taken map[string]bool) []entry {
	dest := o.DestDir()
	inSource := map[string]bool{}
	dirs := map[string]bool{".": true}
	for p := range taken {
		inSource[strings.ToLower(p)] = true
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			dirs[d] = true
		}
	}
	name := filepath.ToSlash(o.SourceName)
	var out []entry
	add := func(rel, title string, keepOnClean bool) {
		dst := filepath.Join(dest, filepath.FromSlash(rel))
		if !o.Clean || keepOnClean {
			if _, err := os.Lstat(dst); err == nil {
				return
			}
		}
		out = append(out, entry{rel: rel, action: "index", writes: []write{{data: sectionPage(title), dst: dst}}})
	}
	for d := range dirs {
		idx := path.Join(d, "_index.md")
		if inSource[strings.ToLower(idx)] {
			continue
		}
		title := d
		if d == "." {
			title = name
		}
		add(idx, title, false)
	}
	// Parent directories of a nested source name ("feat_x" for "feat_x/analysis").
	up := ".."
	for d := path.Dir(name); d != "."; d = path.Dir(d) {
		add(path.Join(up, "_index.md"), d, true)
		up = path.Join(up, "..")
	}
	return out
}

func (wr write) run() error {
	data := wr.data
	if data == nil {
		var err error
		if data, err = os.ReadFile(wr.src); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(wr.dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(wr.dst, data, 0o644)
}
