package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	dir := t.TempDir()
	out := t.TempDir()

	o := Options{SourceScan: dir, HugoDir: out}
	if err := o.Normalize(); err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if want := filepath.Base(dir); o.SourceName != want {
		t.Errorf("SourceName = %q, want %q", o.SourceName, want)
	}
	if want := filepath.Join(out, "content", "docs", filepath.Base(dir)); o.DestDir() != want {
		t.Errorf("DestDir = %q, want %q", o.DestDir(), want)
	}
	if !slices.Equal(o.Ignores, skipDirs) {
		t.Errorf("Ignores = %q, want the default skip dirs", o.Ignores)
	}

	named := Options{SourceScan: dir, SourceName: "custom", HugoDir: "rel/out", Ignores: []string{"*.html", "drafts"}}
	if err := named.Normalize(); err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if named.SourceName != "custom" {
		t.Errorf("SourceName = %q, want custom", named.SourceName)
	}
	if want := append(slices.Clone(skipDirs), "*.html", "drafts"); !slices.Equal(named.Ignores, want) {
		t.Errorf("Ignores = %q, want %q", named.Ignores, want)
	}
	if !filepath.IsAbs(named.HugoDir) {
		t.Errorf("HugoDir = %q, want an absolute path", named.HugoDir)
	}

	for name, bad := range map[string]Options{
		"no source":      {HugoDir: out},
		"missing source": {SourceScan: filepath.Join(dir, "nope"), HugoDir: out},
		"no hugodir":     {SourceScan: dir},
		"name escapes":   {SourceScan: dir, HugoDir: out, SourceName: "../x"},
		"name is dot":    {SourceScan: dir, HugoDir: out, SourceName: "."},
		"name absolute":  {SourceScan: dir, HugoDir: out, SourceName: "/tmp/x"},
	} {
		if err := bad.Normalize(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
