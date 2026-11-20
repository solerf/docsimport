package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Options configures one import run. One run owns exactly two directories:
// <HugoDir>/content/docs/<SourceName> (pages) and <HugoDir>/static/html/<SourceName>
// (HTML documents, served as they are).
type Options struct {
	SourceScan  string   // root directory to scan for markdown files
	SourceName  string   // directory name under content/docs; empty means the base name of SourceScan
	Ignores     []string // extra ignore patterns, appended to skipDirs
	HugoDir     string   // root directory of the Hugo site
	Clean       bool     // remove both directories of this source before copying
	NoOverwrite bool     // fail instead of overwriting files that already exist in the destination
	DryRun      bool     // report only, write nothing
}

// docsSubdir is where the docs live inside a Hugo site, relative to Options.HugoDir.
var docsSubdir = filepath.Join("content", "docs")

// htmlSubdir is where HTML documents are published from, relative to Options.HugoDir.
// Hugo copies static/ to the site root untouched, so they are served at /html/....
var htmlSubdir = filepath.Join("static", "html")

// DestDir is where this run writes pages: <HugoDir>/content/docs/<SourceName>.
func (o *Options) DestDir() string { return filepath.Join(o.HugoDir, docsSubdir, o.SourceName) }

// HTMLDir is where this run writes HTML documents: <HugoDir>/static/html/<SourceName>.
func (o *Options) HTMLDir() string { return filepath.Join(o.HugoDir, htmlSubdir, o.SourceName) }

// Normalize validates the options and fills in defaults.
func (o *Options) Normalize() error {
	if o.SourceScan == "" {
		return errors.New("source scan directory is required")
	}
	abs, err := filepath.Abs(o.SourceScan)
	if err != nil {
		return err
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return fmt.Errorf("source scan %s is not a directory", o.SourceScan)
	}
	o.SourceScan = abs
	if o.SourceName == "" {
		o.SourceName = filepath.Base(abs)
	}
	// The name must stay a real subdirectory of content/docs: --clean removes it.
	o.SourceName = filepath.Clean(o.SourceName)
	if o.SourceName == "." || !filepath.IsLocal(o.SourceName) {
		return fmt.Errorf("source name %q must be a directory name under content/docs", o.SourceName)
	}
	if o.HugoDir == "" {
		return errors.New("hugo directory is required")
	}
	if o.HugoDir, err = filepath.Abs(o.HugoDir); err != nil {
		return err
	}
	o.Ignores = append(append([]string{}, skipDirs...), o.Ignores...)
	return nil
}
