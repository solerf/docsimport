package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// writeTree creates the given files (slash-separated, relative to root) with their path as content.
func writeTree(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// listTree returns every file under root, slash-separated and sorted.
func listTree(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

func TestIgnoreRules(t *testing.T) {
	rules, err := parseIgnores([]string{"node_modules", "*.html", "docs/drafts", "**/templates/*.md", "tmp/", "/top.md"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		rel   string
		isDir bool
		want  bool
	}{
		{"node_modules", true, true},
		{"a/b/node_modules", true, true},
		{"a/page.html", false, true},
		{"docs/drafts", true, true},
		{"x/docs/drafts", true, false}, // patterns with "/" are relative to the scan root
		{"a/templates/issue.md", false, true},
		{"a/templates/sub/issue.md", false, false}, // "*" stays within one segment
		{"tmp", true, true},
		{"tmp", false, false}, // trailing "/" means directories only
		{"top.md", false, true},
		{"a/top.md", false, false},
		{"docs/guide.md", false, false},
	} {
		if got := rules.match(c.rel, c.isDir); got != c.want {
			t.Errorf("match(%q, dir=%v) = %v, want %v", c.rel, c.isDir, got, c.want)
		}
	}

	for _, bad := range []string{"", "/", "a/[b"} {
		if _, err := parseIgnores([]string{bad}); err == nil {
			t.Errorf("parseIgnores(%q): expected an error", bad)
		}
	}
}

func TestImport(t *testing.T) {
	src, hugo := t.TempDir(), t.TempDir()
	writeTree(t, src,
		"README.md",
		"docs/guide.md",
		"docs/UPPER.MD",
		"docs/drafts/wip.md",
		"docs/image.png",
		"CHANGELOG.md",
		"node_modules/pkg/README.md", // built-in skip
		".github/PULL_REQUEST_TEMPLATE.md",
		"svc/build/notes.md", // built-in skip, nested
		"svc/spike.md",
	)
	opts := Options{SourceScan: src, SourceName: "mysrc", HugoDir: hugo, Ignores: []string{"CHANGELOG.md", "docs/drafts"}}
	dest := filepath.Join(hugo, "content", "docs", "mysrc")
	want := []string{"README.md", "_index.md", "docs/UPPER.MD", "docs/_index.md", "docs/guide.md", "svc/_index.md", "svc/spike.md"}

	// Dry run writes nothing and reports both lists.
	var out bytes.Buffer
	dry := opts
	dry.DryRun, dry.Clean = true, true
	if err := Import(dry, &out); err != nil {
		t.Fatal(err)
	}
	if got := listTree(t, hugo); len(got) != 0 {
		t.Errorf("dry run wrote %q", got)
	}
	for _, s := range []string{"copy    docs/guide.md", "ignore  CHANGELOG.md", "ignore  docs/drafts/", "ignore  node_modules/", "ignore  svc/build/", "would remove " + dest} {
		if !bytes.Contains(out.Bytes(), []byte(s)) {
			t.Errorf("dry run output lacks %q:\n%s", s, out.String())
		}
	}

	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if got := listTree(t, dest); !slices.Equal(got, want) {
		t.Errorf("imported %q, want %q", got, want)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "docs", "guide.md")); string(b) != "docs/guide.md" {
		t.Errorf("content not copied verbatim: %q", b)
	}

	// A file removed from the source stays without --clean and goes with it.
	// Another source's directory is never touched.
	other := filepath.Join(hugo, "content", "docs", "other", "keep.md")
	writeTree(t, hugo, "content/docs/other/keep.md")
	if err := os.Remove(filepath.Join(src, "svc", "spike.md")); err != nil {
		t.Fatal(err)
	}
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if got := listTree(t, dest); !slices.Equal(got, want) {
		t.Errorf("without --clean: %q, want %q", got, want)
	}
	opts.Clean = true
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := listTree(t, dest), []string{"README.md", "_index.md", "docs/UPPER.MD", "docs/_index.md", "docs/guide.md"}; !slices.Equal(got, want) {
		t.Errorf("with --clean: %q, want %q", got, want)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("--clean touched another source: %v", err)
	}
	// The source is only read.
	if got := listTree(t, src); len(got) != 9 {
		t.Errorf("source changed: %q", got)
	}
}

func TestImportNoOverwrite(t *testing.T) {
	src, hugo := t.TempDir(), t.TempDir()
	writeTree(t, src, "a.md", "docs/b.md")
	opts := Options{SourceScan: src, SourceName: "s", HugoDir: hugo, NoOverwrite: true}
	dest := filepath.Join(hugo, "content", "docs", "s")
	var out bytes.Buffer

	// Empty target: nothing to overwrite, the run succeeds and lists what it copied.
	if err := Import(opts, &out); err != nil {
		t.Fatalf("first import: %v", err)
	}
	for _, s := range []string{"copy    a.md", "copy    docs/b.md", "index   _index.md", "2 file(s) copied"} {
		if !bytes.Contains(out.Bytes(), []byte(s)) {
			t.Errorf("output lacks %q:\n%s", s, out.String())
		}
	}

	// Second run finds the same files in source and target: it fails and writes nothing.
	writeTree(t, src, "new.md")
	if err := os.WriteFile(filepath.Join(dest, "a.md"), []byte("edited in target"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Import(opts, &out); err == nil {
		t.Fatal("expected an error when target files exist and overwriting is off")
	}
	if got, want := listTree(t, dest), []string{"_index.md", "a.md", "docs/_index.md", "docs/b.md"}; !slices.Equal(got, want) {
		t.Errorf("failed run wrote files: %q, want %q", got, want)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "a.md")); string(b) != "edited in target" {
		t.Errorf("failed run overwrote a.md: %q", b)
	}

	// The dry run reports the existing files and fails the same way.
	out.Reset()
	dry := opts
	dry.DryRun = true
	if err := Import(dry, &out); err == nil {
		t.Error("dry run: expected an error")
	}
	for _, s := range []string{"exists  a.md", "exists  docs/b.md", "copy    new.md"} {
		if !bytes.Contains(out.Bytes(), []byte(s)) {
			t.Errorf("dry run output lacks %q:\n%s", s, out.String())
		}
	}

	// --clean empties the target first, so there is nothing to overwrite.
	clean := opts
	clean.Clean = true
	if err := Import(clean, &out); err != nil {
		t.Fatalf("with --clean: %v", err)
	}

	// Overwriting on (the default) replaces the file.
	opts.NoOverwrite = false
	if err := os.WriteFile(filepath.Join(dest, "a.md"), []byte("edited in target"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Bytes(), []byte("update  a.md")) {
		t.Errorf("output lacks the update line:\n%s", out.String())
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "a.md")); string(b) != "a.md" {
		t.Errorf("a.md not overwritten: %q", b)
	}
}

// A Hugo site that sits inside the scan root must not be re-imported into itself.
func TestImportSkipsHugoDir(t *testing.T) {
	src := t.TempDir()
	hugo := filepath.Join(src, "site")
	writeTree(t, src, "a.md", "site/content/docs/old/b.md", "site/content/_index.md")
	if err := Import(Options{SourceScan: src, SourceName: "s", HugoDir: hugo}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if got, want := listTree(t, filepath.Join(hugo, "content", "docs", "s")), []string{"_index.md", "a.md"}; !slices.Equal(got, want) {
		t.Errorf("imported %q, want %q", got, want)
	}
}

// HTML documents are copied verbatim to static/html/<source> and get a wrapper page.
func TestImportHTML(t *testing.T) {
	src, hugo := t.TempDir(), t.TempDir()
	writeTree(t, src, "docs/guide.md", "docs/guide.html", "docs/plain.HTM", "docs/drafts/skip.html", "build/report.html")
	doc := "<!doctype html><html><head><title>\n  Redeem &amp; \"hang\"\n</title></head><body>x</body></html>"
	if err := os.WriteFile(filepath.Join(src, "docs", "explainer.html"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := Options{SourceScan: src, SourceName: "s", HugoDir: hugo, Ignores: []string{"docs/drafts"}}
	pages := filepath.Join(hugo, "content", "docs", "s")
	static := filepath.Join(hugo, "static", "html", "s")

	var out bytes.Buffer
	dry := opts
	dry.DryRun = true
	if err := Import(dry, &out); err != nil {
		t.Fatal(err)
	}
	if got := listTree(t, hugo); len(got) != 0 {
		t.Errorf("dry run wrote %q", got)
	}
	for _, s := range []string{"html    docs/explainer.html", "copy    docs/guide.md", "html:   " + static} {
		if !bytes.Contains(out.Bytes(), []byte(s)) {
			t.Errorf("dry run output lacks %q:\n%s", s, out.String())
		}
	}

	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	// guide.html sits next to guide.md, so its wrapper takes the -html suffix.
	if got, want := listTree(t, pages), []string{"_index.md", "docs/_index.md", "docs/explainer.md", "docs/guide-html.md", "docs/guide.md", "docs/plain.md"}; !slices.Equal(got, want) {
		t.Errorf("pages %q, want %q", got, want)
	}
	if got, want := listTree(t, static), []string{"docs/explainer.html", "docs/guide.html", "docs/plain.HTM"}; !slices.Equal(got, want) {
		t.Errorf("static %q, want %q", got, want)
	}
	if b, _ := os.ReadFile(filepath.Join(static, "docs", "explainer.html")); string(b) != doc {
		t.Errorf("HTML not copied verbatim: %q", b)
	}
	want := "---\ntitle: \"Redeem & \\\"hang\\\"\"\n---\n\n{{< htmldoc src=\"html/s/docs/explainer.html\" >}}\n"
	if b, _ := os.ReadFile(filepath.Join(pages, "docs", "explainer.md")); string(b) != want {
		t.Errorf("wrapper page:\n%s\nwant:\n%s", b, want)
	}
	// Without a <title> the file name is the title.
	if b, _ := os.ReadFile(filepath.Join(pages, "docs", "plain.md")); !bytes.Contains(b, []byte("title: \"plain\"\n")) {
		t.Errorf("wrapper page without <title>: %s", b)
	}

	// --no-overwrite sees both the wrapper and the static copy.
	no := opts
	no.NoOverwrite = true
	if err := Import(no, &out); err == nil {
		t.Error("expected an error when HTML targets exist and overwriting is off")
	}

	// --clean removes the static copies too; another source's are kept.
	writeTree(t, hugo, "static/html/other/keep.html")
	for _, f := range []string{"explainer.html", "guide.html", "plain.HTM"} {
		if err := os.Remove(filepath.Join(src, "docs", f)); err != nil {
			t.Fatal(err)
		}
	}
	opts.Clean = true
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := listTree(t, pages), []string{"_index.md", "docs/_index.md", "docs/guide.md"}; !slices.Equal(got, want) {
		t.Errorf("pages after --clean: %q, want %q", got, want)
	}
	if got, want := listTree(t, filepath.Join(hugo, "static", "html")), []string{"other/keep.html"}; !slices.Equal(got, want) {
		t.Errorf("static after --clean: %q, want %q", got, want)
	}
}

// Pages get a title from their H1, and directories get a section page, unless they
// already have their own.
func TestImportTitlesAndSections(t *testing.T) {
	src, hugo := t.TempDir(), t.TempDir()
	for f, body := range map[string]string{
		"a/plain.md":     "intro\n\n```\n# not a title\n```\n\n# The `real` title #\n\ntext\n",
		"a/front.md":     "---\ntitle: kept\n---\n\n# Other\n",
		"a/b/notitle.md": "just text\n",
		"own/_index.md":  "---\ntitle: mine\n---\n",
		"own/page.md":    "# Page\n",
	} {
		p := filepath.Join(src, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{SourceScan: src, SourceName: "feat_x/analysis", HugoDir: hugo}
	docs := filepath.Join(hugo, "content", "docs")
	var out bytes.Buffer
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(docs, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got, want := listTree(t, docs), []string{
		"feat_x/_index.md",
		"feat_x/analysis/_index.md",
		"feat_x/analysis/a/_index.md",
		"feat_x/analysis/a/b/_index.md",
		"feat_x/analysis/a/b/notitle.md",
		"feat_x/analysis/a/front.md",
		"feat_x/analysis/a/plain.md",
		"feat_x/analysis/own/_index.md",
		"feat_x/analysis/own/page.md",
	}; !slices.Equal(got, want) {
		t.Errorf("tree %q, want %q", got, want)
	}
	if got, want := read("feat_x/analysis/a/plain.md"), "---\ntitle: \"The real title\"\n---\n\nintro\n\n```\n# not a title\n```\n\n# The `real` title #\n\ntext\n"; got != want {
		t.Errorf("plain.md:\n%s\nwant:\n%s", got, want)
	}
	for f, want := range map[string]string{
		"feat_x/analysis/a/front.md":     "---\ntitle: kept\n---\n\n# Other\n",
		"feat_x/analysis/a/b/notitle.md": "just text\n",
		"feat_x/analysis/own/_index.md":  "---\ntitle: mine\n---\n",
		"feat_x/analysis/a/b/_index.md":  "---\ntitle: \"b\"\n---\n\n# b\n",
		"feat_x/analysis/_index.md":      "---\ntitle: \"analysis\"\n---\n\n# analysis\n",
		"feat_x/_index.md":               "---\ntitle: \"feat_x\"\n---\n\n# feat_x\n",
	} {
		if got := read(f); got != want {
			t.Errorf("%s:\n%q\nwant:\n%q", f, got, want)
		}
	}

	// A section page edited in the site survives the next import, and --no-overwrite
	// does not count it as a conflict; --clean recreates the ones inside the destination.
	edited := filepath.Join(docs, "feat_x", "analysis", "a", "_index.md")
	if err := os.WriteFile(edited, []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "feat_x", "_index.md"), []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if got := read("feat_x/analysis/a/_index.md"); got != "edited" {
		t.Errorf("edited section page was overwritten: %q", got)
	}
	opts.Clean = true
	if err := Import(opts, &out); err != nil {
		t.Fatal(err)
	}
	if got := read("feat_x/analysis/a/_index.md"); got == "edited" {
		t.Error("--clean kept the section page inside the destination")
	}
	if got := read("feat_x/_index.md"); got != "edited" {
		t.Errorf("--clean touched the parent section page: %q", got)
	}
}
