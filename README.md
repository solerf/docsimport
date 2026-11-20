# docsimport

Scans a directory for markdown documentation and copies it, keeping the directory structure, into a
[Hugo](https://gohugo.io/) site at `<hugodir>/content/docs/<source-name>/`. It knows nothing about the source or the
site beyond that `content/docs` layout: everything specific arrives through the flags, so the same tool can feed
different documentation aggregators.

The source is only read. Markdown files are copied as they are, with two additions that make them show properly in
the site (see [Titles and sections](#titles-and-sections)); links are not rewritten and images are not copied yet.
Standalone HTML documents (`.html`, `.htm`) are imported too, see [HTML documents](#html-documents).

```bash
docsimport --source-scan <dir> --hugodir <dir> [--source-name <name>] [--ignore <glob>]... [--clean] [--no-overwrite] [--dry-run]
```

- `--source-scan`: root directory to scan for `.md`, `.html` and `.htm` files. Symlinks are not followed.
- `--hugodir`: root directory of the Hugo site. Pages go to `<hugodir>/content/docs/<source-name>`, HTML documents
  to `<hugodir>/static/html/<source-name>`. When the site
  sits inside the scan root it is skipped, so it is never imported into itself.
- `--source-name`: directory name under `content/docs` and `static/html`; defaults to the base name of `--source-scan`.
- `--ignore`: pattern to exclude from the scan; repeatable. Appended to the built-in skipped directories (see
  `skip.go`), which cannot be removed.
- `--clean`: remove `<hugodir>/content/docs/<source-name>` and `<hugodir>/static/html/<source-name>` before copying, so files that no longer exist in the
  source disappear from the site. Off by default: existing files are overwritten and stale ones stay.
- `--overwrite`: on by default; files that already exist in the target are replaced. With `--no-overwrite` the run
  fails, before writing anything, when a file to copy already exists in the target. After `--clean` the target is
  empty, so there is never a conflict.
- `--dry-run`: print the report below and write nothing.

Every run, dry or not, prints one line per path:

| Line | Meaning |
|---|---|
| `copy` | A markdown file that is new in the target |
| `html` | An HTML document that is new in the target |
| `update` | A file that already exists in the target and is replaced |
| `exists` | With `--no-overwrite`: a file that already exists in the target, which makes the run fail |
| `index` | A section page (`_index.md`) that is created |
| `ignore` | A file or directory left out by the built-in skips or `--ignore` |

## Titles and sections

- **Page titles:** a markdown file without front matter gets one with a `title` taken from its first `# H1`
  (backticks removed). The rest of the file is unchanged. A file that already has front matter, or has no H1, is
  copied verbatim.
- **Section pages:** every directory that receives pages gets an `_index.md` titled with the directory name, as do
  the parent directories of a nested `--source-name` (`feat_x` for `feat_x/analysis`). Without one, Hugo lists the
  pages loose instead of grouping them in a section.
  - An `_index.md` that comes from the source is used as it is.
  - One that already exists in the site is never overwritten, so you can edit the generated one (title, weight,
    text) and later imports keep it. `--clean` removes and recreates those inside `<source-name>`.

## HTML documents

An HTML document has its own styles and scripts, so it is not turned into a themed page. For each one, say
`docs/explainer.html`:

- The file is copied verbatim to `<hugodir>/static/html/<source-name>/docs/explainer.html`. Hugo publishes `static/`
  untouched, so it is served at `/html/<source-name>/docs/explainer.html` looking exactly as it does on disk.
- A wrapper page is written to `<hugodir>/content/docs/<source-name>/docs/explainer.md`, so the document shows up in
  the site's navigation:

  ```markdown
  ---
  title: "<the document's <title>, or the file name>"
  ---

  {{< htmldoc src="html/<source-name>/docs/explainer.html" >}}
  ```

The site must provide the `htmldoc` shortcode, which receives the path relative to the site root and embeds the
document (an `<iframe>` is the simplest way). Hugo fails the build with a clear error when the shortcode is missing.

- When `explainer.md` also exists in the source, the wrapper is named `explainer-html.md`.
- Only the HTML file is copied: images, stylesheets or scripts it references by relative path are not, so documents
  should be self-contained.
- To leave HTML out, pass `--ignore '*.html' --ignore '*.htm'`.

## Ignore patterns

The syntax follows `.gitignore`:

| Pattern | Matches |
|---|---|
| `CHANGELOG.md`, `*.html`, `node_modules` | A file or directory with that name, at any depth |
| `docs/drafts`, `/top.md` | That path relative to the scan root |
| `**/templates/*.md` | `*` stays within one path segment, `**` crosses segments |
| `tmp/` | Directories only |

An ignored directory is not descended into.

## Development

```bash
make test      # go vet + go test
make build     # bin/docsimport
make install   # docsimport on your PATH, see below
```

`make install` runs `go install .`, which puts the binary in `$GOBIN`, or `$(go env GOPATH)/bin` when `GOBIN` is not
set. That directory must be on your `PATH` to call `docsimport` from anywhere.
