// docsimport scans a directory for markdown documentation and copies it, keeping the
// directory structure, into the Hugo site at
// <hugodir>/content/docs/<source-name>/.
//
// Standalone HTML documents are copied to <hugodir>/static/html/<source-name>/, where Hugo
// serves them untouched, and each gets a small wrapper page under content/docs that embeds
// it through the site's "htmldoc" shortcode.
//
// It knows nothing about where the files come from: everything specific to a source or a
// site arrives through the flags. The only assumptions are Hugo's content/docs and static
// layout, and that shortcode.
package main

import (
	"os"

	"github.com/alecthomas/kong"
)

type cli struct {
	SourceScan string   `help:"Root directory to scan for markdown (.md) and HTML (.html, .htm) files." required:"" type:"existingdir" placeholder:"DIR"`
	SourceName string   `help:"Directory name under content/docs (default: base name of --source-scan)." placeholder:"NAME"`
	Ignore     []string `help:"File or glob pattern to exclude from the scan, appended to the built-in skipped directories (repeatable). Uses .gitignore syntax." sep:"none" placeholder:"GLOB"`
	Hugodir    string   `help:"Root directory of the Hugo site to import into. Pages go to <hugodir>/content/docs/<source-name>, HTML documents to <hugodir>/static/html/<source-name>." required:"" type:"path" placeholder:"DIR"`
	Clean      bool     `help:"Remove <hugodir>/content/docs/<source-name> and <hugodir>/static/html/<source-name> before copying, so files that no longer exist in the source disappear. The source is never modified."`
	Overwrite  bool     `help:"Overwrite files that already exist in the target. With --no-overwrite the run fails, before writing anything, when a file to copy already exists there." default:"true" negatable:""`
	DryRun     bool     `help:"Report what would be copied and ignored, write nothing."`
}

func (c *cli) Run() error {
	return Import(Options{
		Clean:       c.Clean,
		SourceScan:  c.SourceScan,
		SourceName:  c.SourceName,
		Ignores:     c.Ignore,
		HugoDir:     c.Hugodir,
		NoOverwrite: !c.Overwrite,
		DryRun:      c.DryRun,
	}, os.Stdout)
}

func main() {
	var c cli
	ctx := kong.Parse(&c,
		kong.Name("docsimport"),
		kong.Description("Copy markdown documentation from a source directory into a Hugo site, under <hugodir>/content/docs/<source-name>, keeping its structure. HTML documents are served as they are from <hugodir>/static/html/<source-name> and embedded in a wrapper page."),
		kong.UsageOnError(),
	)
	ctx.FatalIfErrorf(ctx.Run())
}
