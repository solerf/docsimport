package main

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var (
	h1RE    = regexp.MustCompile(`^#[ \t]+(.+?)[ \t#]*$`)
	fenceRE = regexp.MustCompile("^ {0,3}(```|~~~)")
)

// withTitle gives a markdown page a front matter title taken from its first "# H1", so
// the site's navigation shows that instead of a name derived from the file name. A page
// that already has front matter, or has no H1, is returned unchanged.
func withTitle(data []byte) []byte {
	trimmed := bytes.TrimLeft(data, "\ufeff \t\r\n")
	if bytes.HasPrefix(trimmed, []byte("---")) || bytes.HasPrefix(trimmed, []byte("+++")) || bytes.HasPrefix(trimmed, []byte("{")) {
		return data
	}
	inFence := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if fenceRE.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := h1RE.FindStringSubmatch(line); m != nil {
			title := strings.TrimSpace(strings.ReplaceAll(m[1], "`", ""))
			if title == "" {
				return data
			}
			return append(fmt.Appendf(nil, "---\ntitle: %s\n---\n\n", strconv.Quote(title)), data...)
		}
	}
	return data
}

// sectionPage is the _index.md that turns a directory into a section of the site, titled
// with the directory name. Without it Hugo lists the directory's pages loose, outside any
// section.
func sectionPage(dir string) []byte {
	title := path.Base(dir)
	return fmt.Appendf(nil, "---\ntitle: %s\n---\n\n# %s\n", strconv.Quote(title), title)
}
