# Website generator

This directory generates the pages of the project website, <https://vikunja.bahadirdogru.com>, into `docs/`. GitHub Pages builds `docs/` from `main` with Jekyll, which wraps each page in the layouts of the theme shared with <https://bahadirdogru.com> and its project sites. The generated files are committed.

```bash
python3 site/build.py          # build docs/ and verify it
python3 site/build.py --check  # verify that docs/ is up to date; write nothing (exit 1 if not)
```

Python 3 standard library only; nothing to install. To preview the finished site, build `docs/` with Jekyll as GitHub Pages does (`jekyll build -s docs -d <directory outside the repository>`).

## Why it lives here

`site/` is a fork-owned top-level directory outside `docs/`, so that the generator, its page sources and the asset sources are not served as public pages. GitHub Pages publishes only `docs/`.

## What is in `docs/`

| Files | Origin |
|---|---|
| `*.html`, `modules/*.html`, `enterprise/*.html` | Generated: Jekyll front matter and the body of the page. |
| `_config.yml`, `_data/nav.yml`, `sitemap.xml`, `robots.txt`, `site.webmanifest` | Generated. |
| `_layouts/`, `_includes/`, `_data/family.yml`, `search.json`, `assets/css/theme.css`, `assets/js/`, `assets/fonts/`, `assets/images/signature.svg` | The shared theme, identical in every site of the family. Do not edit it here. |
| `assets/css/site.css` | Hand-written rules of this site only, using the theme's variables. |
| `assets/favicon*`, `assets/apple-touch-icon.png`, `assets/og.png` | Icons and social image, see below. |
| `assets/screenshots/*.webp` | Screenshots of the app, used by `README.md`, the landing page and the theme document. See below. |
| `modules/*.md`, `enterprise/*.md` | Sources of generated pages, also published unchanged as plain files. |

## Where the text comes from

The Markdown documents of the repository are the single source of truth. They are rendered, not copied:

- `README.md`, `ARCHITECTURE.md`, `DESIGN.md`, `API.md`, `docs/modules/*.md`, `docs/enterprise/*.md` (including the roadmap) are rendered as they are. Edit those files.
- `site/pages/*.md` are hand-written pages (getting started, configuration, upstream relationship, security, contributing, license, design history). They pull sections of other documents in with a directive on its own line: `{{include README.md | Quick start with Docker}}` (heading and body) or `... | body` (without the heading), and `{{raw LICENSE}}` for a file shown as preformatted text.
- `site/pages/landing.html` is the hand-written landing page body. Links to other pages are written `href="@modules/forms.html"`.
- The page list, order, titles, descriptions and navigation are in `PAGES` in `build.py`.

## What the generator does

- Renders Markdown (headings with GitHub-style anchors, tables, code, lists, admonitions such as `> [!IMPORTANT]`) in `mdsite.py`. Raw HTML in Markdown is escaped, never passed through.
- Rewrites links between documents to the generated pages, and links to other repository files to GitHub (`blob` or `tree` on `main`).
- Writes each page with front matter (layout, title, description, source link) and breadcrumbs. Braces that Liquid would interpret (`{{`, `{%`) are written as character references. The header, sidebar, "On this page" list, previous and next links, footer and the `<head>` come from the theme.
- Writes the site settings (`_config.yml`: top navigation, footer note, Content-Security-Policy, interface texts), the sidebar (`_data/nav.yml`), `sitemap.xml`, `robots.txt` and `site.webmanifest`.
- Fails loudly (exit 1, message on stderr) on a link to a missing file, a missing anchor, an unknown include, an image outside `docs/assets/`, a missing section, and, after the build, on any generated page that has a `style` attribute, a script or an event handler, a broken relative link or anchor, an external resource, unescaped Liquid braces, an id the theme uses itself, a missing layout or title, a missing or too long description, more or fewer than one `h1`, or a skipped heading level.

The site ships no Mermaid renderer, so each diagram is shown as a labelled block of its Mermaid source with a link to the file on GitHub, where it renders.

## Assets

The icons and the social image are made from the sources in `site/assets-src/`, see the commands in `site/assets-src/README.md`.

The screenshots in `docs/assets/screenshots/` are taken from a local build of `main` with demo data and the default enterprise theme, at 1440 × 900, and saved as WebP (quality 82 to 84). A `-card` file is cropped to the dialog or content area for the small module cards. Markdown documents may show images only from `docs/assets/`; the generator rejects any other image.

## Rules for the site

No inline styles or scripts, and no external fonts, images, scripts or other resources. The only scripts are the theme's own files, served by this site (search, light and dark theme, menus, page outline, copy buttons); every page carries a Content-Security-Policy that allows nothing from elsewhere. The site is English only. It must not claim more than `docs/enterprise/ROADMAP.md` supports.
