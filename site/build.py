#!/usr/bin/env python3
"""Build the project site into docs/ (Python 3 standard library only).

    python3 site/build.py            build docs/, then verify it
    python3 site/build.py --check    verify that docs/ is up to date, write nothing

The Markdown documents of the repository are the source of truth. This script
renders them into HTML pages with Jekyll front matter, writes the site settings
and the sidebar, and fails on any broken internal link or anchor. GitHub Pages
runs Jekyll on docs/ and wraps each page in the layouts of the shared theme
(docs/_layouts, docs/_includes). See site/README.md.
"""

import argparse
import html
import json
import os
import posixpath
import re
import sys
from html.parser import HTMLParser

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import mdsite  # noqa: E402

ROOT = os.path.dirname(HERE)
DOCS = os.path.join(ROOT, "docs")
PAGES_DIR = os.path.join(HERE, "pages")

SITE = "https://vikunja.bahadirdogru.com"
REPO = "https://github.com/bahadirdogru/vikunja-enterprise"
UPSTREAM = "https://github.com/go-vikunja/vikunja"
CSP = (
    "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; "
    "object-src 'none'; base-uri 'none'; form-action 'none'"
)
TAGLINE = "Custom fields, workflows and approvals, automation, dashboards and forms on top of Vikunja."
# The theme cuts meta descriptions after this many characters.
DESC_MAX = 200
# Ids the shared theme uses itself; a heading must not take one of them.
THEME_IDS = ("main", "sidebar", "q", "results", "table-filter")
# Groups whose sidebar entries use the short label of a page.
SHORT_LABEL_GROUPS = ("Modules", "Design history")


class BuildError(Exception):
    pass


# ---------------------------------------------------------------- site map


class Page:
    def __init__(self, out, title, group, desc, parts, nav=None, kind="doc"):
        self.out = out  # path below docs/
        self.title = title
        self.nav = nav or title
        self.group = group
        self.desc = desc
        self.parts = parts  # [("file", path, skip)] | [("include", path, heading, mode)]
        self.kind = kind  # doc | landing
        self.h1 = title
        self.edit_path = None


def F(path, skip=()):
    return ("file", path, tuple(skip))


def INC(path, heading, mode="heading"):
    return ("include", path, heading, mode)


def P(name):
    return "site/pages/" + name


GROUPS = ["Start", "Modules", "Reference", "Project", "Design history"]

PAGES = [
    Page("getting-started.html", "Getting started", "Start",
         "Install vikunja-enterprise with Docker: configuration, database choice, reverse proxy, upgrading and backups.",
         [F(P("getting-started.md"))]),
    Page("configuration.html", "Configuration", "Start",
         "The configuration keys the fork adds, with their defaults, and how settings are read.",
         [F(P("configuration.md"))]),
    Page("modules/index.html", "Modules", "Modules",
         "The six modules the fork adds to Vikunja and how they fit together.",
         [F("docs/modules/README.md")], nav="Overview"),
    Page("modules/custom-fields.html", "Custom fields", "Modules",
         "Per-project typed fields on tasks: types, permissions, API, filters and limits.",
         [F("docs/modules/custom-fields.md")]),
    Page("modules/workflows.html", "Workflows", "Modules",
         "Task statuses, categories, restricted transitions and status history.",
         [F("docs/modules/workflows.md")]),
    Page("modules/approvals.html", "Approvals", "Modules",
         "Approvals on workflow transitions and ad-hoc approvals by people, teams or fields.",
         [F("docs/modules/approvals.md")]),
    Page("modules/automation.html", "Automation", "Modules",
         "When / If / Then rules, the outbox, triggers, actions, scripts, limits and run history.",
         [F("docs/modules/automation.md")]),
    Page("modules/dashboards-reports.html", "Dashboards and reports", "Modules",
         "The task aggregation API, dashboards of widgets, drill-down and CSV export.",
         [F("docs/modules/dashboards-reports.md")]),
    Page("modules/forms.html", "Forms", "Modules",
         "Form builder and public forms whose submissions become tasks.",
         [F("docs/modules/forms.md")]),
    Page("api.html", "API reference", "Reference",
         "The vikunja-enterprise API: versions, authentication, filters, errors, and every endpoint the fork adds.",
         [F("API.md", ["Contents"])], nav="API"),
    Page("architecture.html", "Architecture", "Reference",
         "How vikunja-enterprise is built: deployment, packages, request lifecycle, data model, permissions and decisions.",
         [F("ARCHITECTURE.md", ["Contents"])]),
    Page("design.html", "Design", "Reference",
         "User interface and visual design decisions of the fork's features.",
         [F("DESIGN.md", ["Contents"])]),
    Page("roadmap.html", "Roadmap and status", "Reference",
         "What is done, what has been tested on which database, and what is still open.",
         [F("docs/enterprise/ROADMAP.md")], nav="Roadmap"),
    Page("upstream.html", "Relationship to upstream", "Project",
         "How vikunja-enterprise relates to Vikunja: what the fork is and is not, credit, and when to use upstream instead.",
         [F(P("upstream.md"))], nav="Upstream"),
    Page("security.html", "Security", "Project",
         "How to report a security problem in vikunja-enterprise, and what the public surface is.",
         [F(P("security.md"))]),
    Page("contributing.html", "Contributing", "Project",
         "How to contribute to vikunja-enterprise.",
         [F(P("contributing.md"))]),
    Page("license.html", "License", "Project",
         "vikunja-enterprise is licensed under AGPL-3.0-or-later. The full license text.",
         [F(P("license.md"))]),
    Page("enterprise/index.html", "Design documents", "Design history",
         "The original design documents of the fork's modules, kept for their history and rationale.",
         [F(P("history.md"))], nav="Overview"),
    Page("enterprise/custom-fields.html", "Custom fields design", "Design history",
         "Design document of the custom fields module.", [F("docs/enterprise/custom-fields.md")]),
    Page("enterprise/workflow.html", "Workflow design", "Design history",
         "Design document of the workflow module.", [F("docs/enterprise/workflow.md")]),
    Page("enterprise/forms-approvals.html", "Forms and approvals design", "Design history",
         "Design document of the forms and approvals modules.", [F("docs/enterprise/forms-approvals.md")]),
    Page("enterprise/automation.html", "Automation design", "Design history",
         "Design document of the automation module.", [F("docs/enterprise/automation.md")]),
    Page("enterprise/dashboards.html", "Dashboards design", "Design history",
         "Design document of the dashboards and reports module.", [F("docs/enterprise/dashboards.md")]),
    Page("enterprise/theme.html", "Enterprise theme design", "Design history",
         "Design document of the enterprise theme: reference products, palette, mechanism.", [F("docs/enterprise/theme.md")]),
]

LANDING = Page(
    "index.html", "vikunja-enterprise: an independent community fork of Vikunja", None,
    "An independent community fork of Vikunja, the self-hosted to-do and project app, adding custom fields, "
    "workflows, approvals, automation, dashboards and forms. Not an official Vikunja product.",
    [], kind="landing")

# Repository paths that stand for a page. README.md is the landing page; the
# README sections that are shown elsewhere register their anchors on that page.
HOME_ALIASES = {
    "README.md": "index.html",
    "docs/modules": "modules/index.html",
    "docs/enterprise": "enterprise/index.html",
}

# Top navigation (desktop)
TOP_NAV = [
    ("modules/index.html", "Modules"),
    ("getting-started.html", "Get started"),
    ("api.html", "API"),
    ("architecture.html", "Architecture"),
    ("roadmap.html", "Roadmap"),
    ("upstream.html", "Upstream"),
]

# ---------------------------------------------------------------- helpers


def read(path):
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        return f.read()


def exists(path):
    return os.path.exists(os.path.join(ROOT, path))


def rel(from_out, to_out):
    """Relative URL from one output file to another."""
    d = posixpath.dirname(from_out)
    r = posixpath.relpath(to_out, d or ".")
    return r


def site_path(out):
    """The URL path Jekyll gives a page: an index.html stands for its directory."""
    return "/" + (out[: -len("index.html")] if posixpath.basename(out) == "index.html" else out)


def page_url(out):
    return SITE + site_path(out)


def liquid_safe(text):
    """Pages with front matter go through Liquid, which would silently drop
    `{{ ... }}` and `{% ... %}`. Write such braces as character references."""
    return re.sub(r"\{(?=[{%])", "&#123;", text)


def quoted(value):
    """A value as YAML; JSON strings and booleans are valid YAML."""
    return json.dumps(value, ensure_ascii=False)


def jekyll_page(meta, body):
    front = "".join("%s: %s\n" % (k, quoted(v)) for k, v in meta.items())
    return "---\n%s---\n%s\n" % (front, liquid_safe(body))


def nav_label(page):
    return page.nav if page.group in SHORT_LABEL_GROUPS else page.title


def site_config():
    """docs/_config.yml: the settings the shared theme reads."""
    note = (
        "vikunja-enterprise is an independent community fork of Vikunja. It is not affiliated with, endorsed by or "
        "supported by the Vikunja project. Almost all of the software is their work. Licensed under "
        "AGPL-3.0-or-later, as upstream; the <code>desktop/</code> directory is GPL-3.0-or-later. This site has no "
        "cookies or trackers and loads nothing from other servers; its scripts handle only search, the theme, "
        'menus, the page outline and copy buttons. <a href="%(repo)s/issues">Issues</a>. Upstream Vikunja: '
        '<a href="%(up)s">source code</a>, <a href="https://vikunja.io/docs/">documentation</a>, '
        '<a href="https://vikunja.io/support/">support upstream</a>.'
    ) % {"repo": REPO, "up": UPSTREAM}
    ui = [
        ("search", "Search the documentation  ( / )"), ("search_label", "Search"), ("empty", "No results."),
        ("copy", "Copy"), ("copied", "Copied"), ("skip", "Skip to content"), ("menu", "Menu"),
        ("theme", "Toggle theme"), ("projects", "Projects"), ("main_nav", "Main"), ("toc", "On this page"),
        ("edit", "Source of this page on GitHub"), ("pager", "Pages"), ("prev", "Previous"), ("next", "Next"),
    ]
    lines = [
        "# Generated by site/build.py; do not edit.",
        "title: vikunja-enterprise",
        "short_title: vikunja-enterprise",
        "description: " + quoted(TAGLINE),
        "url: " + SITE,
        'baseurl: ""',
        "lang: en",
        "key: vikunja",
        "hue: 295",
        "repo: " + REPO,
        "copyright: '© 2018-present Vikunja and contributors'",
        "license_name: AGPL-3.0-or-later",
        "license_url: %s/blob/main/LICENSE" % REPO,
        "footer_note: " + quoted(note),
        "favicon: /assets/favicon.svg",
        "og_image: /assets/og.png",
        "apple_touch_icon: /assets/apple-touch-icon.png",
        "manifest: /site.webmanifest",
        "csp: " + quoted(CSP),
        "extra_css:",
        "  - /assets/css/site.css",
        "nav:",
    ]
    lines += ["  - { title: %s, url: %s }" % (quoted(label), quoted(site_path(out))) for out, label in TOP_NAV]
    lines.append("ui:")
    lines += ["  %s: %s" % (k, quoted(v)) for k, v in ui]
    lines += [
        "",
        "# The Markdown documents below docs/ are sources of generated pages. They are",
        "# published unchanged as plain files and must not be rendered over those pages.",
        "optional_front_matter: { enabled: false }",
        "readme_index: { enabled: false }",
        "titles_from_headings: { enabled: false }",
        "relative_links: { enabled: false }",
    ]
    return "\n".join(lines) + "\n"


class Builder:
    def __init__(self):
        self.pages = PAGES
        self.by_out = {p.out: p for p in PAGES}
        self.by_out[LANDING.out] = LANDING
        self.home = {}  # repo path -> output path
        for p in PAGES:
            if p.parts and p.parts[0][0] == "file":
                self.home[p.parts[0][1]] = p.out
        self.home.update(HOME_ALIASES)
        self.registry = {}  # (source, anchor id) -> output path
        self.pass_no = 1
        self.out_files = {}  # docs-relative path -> bytes
        self.stats = {"links": 0, "anchors": 0, "external": 0, "repo": 0}
        self.errors = []

    # -------------------------------------------------- links
    def make_resolver(self, source, page):
        def resolve(href, text, image=False):
            resolve.last_label = None
            href = href.strip()
            if re.match(r"^(https?:|mailto:)", href):
                if image:
                    raise BuildError("%s: external image %s (CSP allows only local images)" % (source, href))
                self.stats["external"] += 1
                return href
            if image:
                # Local images live in docs/assets/ and are served from there.
                target = posixpath.normpath(posixpath.join(posixpath.dirname(source), href))
                if not target.startswith("docs/assets/") or not os.path.isfile(os.path.join(ROOT, target)):
                    raise BuildError("%s: image %s (images must be existing files in docs/assets/)" % (source, href))
                return rel(page.out, target[len("docs/"):])
            path, _, frag = href.partition("#")
            if not path:
                target_src, target_out = source, None
            else:
                target_src = posixpath.normpath(posixpath.join(posixpath.dirname(source), path))
                target_out = None
            home = self.home.get(target_src) or self.home.get(target_src.rstrip("/"))
            if frag and self.pass_no == 2:
                key = (target_src, frag)
                if key not in self.registry:
                    self.errors.append("%s: [%s](%s): anchor #%s not found in a rendered page" % (source, text, href, frag))
                    return "#"
                target_out = self.registry[key]
                self.stats["anchors"] += 1
                self.stats["links"] += 1
                if target_out == page.out:
                    return "#" + frag
                return rel(page.out, target_out) + "#" + frag
            if home:
                self.stats["links"] += 1
                if not frag:
                    resolve.last_label = "Home" if home == "index.html" else self.by_out[home].title
                if home == page.out and not frag:
                    return "#" if False else rel(page.out, home)
                return rel(page.out, home) + ("#" + frag if frag else "")
            if not path:
                return "#" + frag if self.pass_no == 1 else "#"
            if exists(target_src):
                kind = "tree" if os.path.isdir(os.path.join(ROOT, target_src)) else "blob"
                self.stats["repo"] += 1
                return "%s/%s/main/%s%s" % (REPO, kind, target_src.rstrip("/"), "#" + frag if frag else "")
            if self.pass_no == 2:
                self.errors.append("%s: [%s](%s): no such file %s" % (source, text, href, target_src))
            return "#"

        resolve.last_label = None
        return resolve

    # -------------------------------------------------- source handling
    @staticmethod
    def section_range(lines, heading):
        """(start, end) line indexes of the section whose heading text is `heading`."""
        in_fence = False
        start = level = None
        for idx, ln in enumerate(lines):
            if re.match(r"^\s*(```|~~~)", ln):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            m = re.match(r"^(#{1,6})\s+(.*?)\s*$", ln)
            if not m:
                continue
            if start is None:
                if m.group(2) == heading:
                    start, level = idx, len(m.group(1))
            elif len(m.group(1)) <= level:
                return start, idx
        if start is None:
            raise BuildError("section %r not found" % heading)
        return start, len(lines)

    def render_source(self, page, source, lines, line0, ctx_cache):
        ctx = ctx_cache.get(source)
        if ctx is None:
            ctx = mdsite.Context(
                source,
                self.make_resolver(source, page),
                mermaid_url=lambda n, s=source: "%s/blob/main/%s#L%d" % (REPO, s, n),
            )
            ctx_cache[source] = ctx
        return ctx

    def segments(self, lines, skip):
        """Split lines around skipped sections: list of (line0, lines)."""
        spans = []
        for heading in skip:
            try:
                spans.append(self.section_range(lines, heading))
            except BuildError:
                raise BuildError("skip section %r not found" % heading)
        spans.sort()
        out, pos = [], 0
        for s, e in spans:
            out.append((pos, lines[pos:s]))
            pos = e
        out.append((pos, lines[pos:]))
        return out

    def render_page_body(self, page):
        ctxs = {}
        chunks = []
        h1 = None
        for k, part in enumerate(page.parts):
            if part[0] == "file":
                _, src, skip = part
                lines = read(src).split("\n")
                base = 0
                if lines and lines[0].startswith("# "):
                    if k == 0:
                        h1 = lines[0][2:].strip()
                    lines = lines[1:]
                    base = 1
                segs = [(base + s, ls) for s, ls in self.segments(lines, skip)]
            elif part[0] == "text":
                _, src, start, tl = part
                lines = list(tl)
                if k == 0 and lines and lines[0].startswith("# "):
                    h1 = lines[0][2:].strip()
                    lines = lines[1:]
                    start += 1
                segs = [(start, lines)]
            elif part[0] == "raw":
                chunks.append('<pre class="code"><code>%s</code></pre>' % html.escape(read(part[1])))
                continue
            else:
                _, src, heading, mode = part
                full = read(src).split("\n")
                s, e = self.section_range(full, heading)
                if mode == "body":
                    s += 1
                segs = [(s, full[s:e])]
            if k == 0:
                page.edit_path = src
            ctx = self.render_source(page, src, None, 0, ctxs)
            if part[0] == "include" and part[3] == "body":
                ctx.level_shift = -1
            for line0, ls in segs:
                n0 = len(ctx.headings)
                chunks.append(mdsite.render_blocks(ls, ctx, line0=line0))
                if part[0] == "include":
                    ctx.level_shift = 0
                for _, _, hid in ctx.headings[n0:]:
                    key = (src, hid)
                    if self.pass_no == 1:
                        self.registry[key] = page.out
        body = "\n".join(chunks)
        return body, h1

    # -------------------------------------------------- pages
    def doc_page(self, page):
        body, h1 = self.render_page_body(page)
        page.h1 = h1 or page.title
        meta = {"layout": "docs", "title": page.title, "description": page.desc}
        if page.edit_path:
            meta["edit_url"] = "%s/blob/main/%s" % (REPO, page.edit_path)
        crumbs = ' <span aria-hidden="true">/</span> '.join([
            '<a href="/">Home</a>',
            html.escape(page.group),
            '<b aria-current="page">%s</b>' % html.escape(page.title),
        ])
        return jekyll_page(meta, "\n".join([
            '<nav class="crumbs" aria-label="Breadcrumb">%s</nav>' % crumbs,
            "<h1>%s</h1>" % mdsite.inline(page.h1, mdsite.Context("", lambda *a, **k: "#")),
            body,
        ]))

    def landing_page(self):
        page = LANDING
        frag = read("site/pages/landing.html")
        frag = self.fix_fragment_links(page, frag, "site/pages/landing.html")
        meta = {"layout": "landing", "title": page.title, "head_title": page.title, "description": page.desc}
        return jekyll_page(meta, frag.rstrip("\n"))

    def fix_fragment_links(self, page, frag, src):
        """Hand-written HTML fragments use `@out/path.html` for page links; a
        fragment is resolved to a path relative to the page."""
        def sub(m):
            target = m.group(1)
            frag_id = m.group(2) or ""
            out = target
            if out not in self.by_out:
                raise BuildError("%s: link to unknown page %s" % (src, out))
            return 'href="%s%s"' % (rel(page.out, out), frag_id)
        return re.sub(r'href="@([^"#]+)(#[^"]*)?"', sub, frag)

    def not_found_page(self):
        meta = {
            "layout": "landing", "title": "Page not found",
            "description": "This page does not exist. vikunja-enterprise is an independent community fork of Vikunja.",
            "permalink": "/404.html", "search": False,
        }
        # GitHub Pages serves this page for any missing address, so its links start at the root.
        return jekyll_page(meta, """<section class="hero lost">
  <p class="eyebrow">404</p>
  <h1>Nothing here.</h1>
  <p class="lede">This page does not exist. It may have moved when the site grew from one page to a documentation site.</p>
  <div class="actions"><a class="btn" href="/">Back to the home page</a><a class="btn btn-outline" href="/modules/">Browse the modules</a><a class="btn btn-outline" href="/getting-started.html">Get started</a></div>
  <p class="fine">vikunja-enterprise is an independent community fork, not affiliated with the Vikunja project.</p>
</section>""")

    # -------------------------------------------------- output
    def sidebar_data(self):
        """docs/_data/nav.yml: the sidebar and the previous/next order."""
        lines = ["# Generated by site/build.py from PAGES; do not edit."]
        for g in GROUPS:
            lines += ["- title: " + quoted(g), "  collapsed: false", "  items:"]
            lines += [
                "    - { title: %s, url: %s }" % (quoted(nav_label(p)), quoted(site_path(p.out)))
                for p in self.pages if p.group == g
            ]
        return "\n".join(lines) + "\n"

    def sitemap(self):
        urls = [LANDING] + [p for p in self.pages]
        rows = "\n".join("  <url><loc>%s</loc></url>" % page_url(p.out) for p in urls)
        return '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n%s\n</urlset>\n' % rows

    def build(self):
        for self.pass_no in (1, 2):
            self.stats = {"links": 0, "anchors": 0, "external": 0, "repo": 0}
            self.errors = []
            self.out_files = {}
            self.parts_expand()
            for p in self.pages:
                self.out_files[p.out] = self.doc_page(p).encode("utf-8")
            self.out_files[LANDING.out] = self.landing_page().encode("utf-8")
            self.out_files["404.html"] = self.not_found_page().encode("utf-8")
            self.out_files["_config.yml"] = site_config().encode("utf-8")
            self.out_files["_data/nav.yml"] = self.sidebar_data().encode("utf-8")
            self.out_files["sitemap.xml"] = self.sitemap().encode("utf-8")
            self.out_files["robots.txt"] = ("User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n" % SITE).encode("utf-8")
            self.out_files["site.webmanifest"] = MANIFEST.encode("utf-8")
        if self.errors:
            raise BuildError("\n".join(self.errors))

    def parts_expand(self):
        """Expand `{{include PATH | Heading | mode}}` lines of hand-written pages."""
        for p in self.pages:
            if getattr(p, "_expanded", False):
                continue
            new_parts = []
            for part in p.parts:
                if part[0] == "file" and part[1].startswith("site/pages/"):
                    new_parts.extend(self.split_directives(part))
                else:
                    new_parts.append(part)
            p.parts = new_parts
            p._expanded = True

    def split_directives(self, part):
        _, src, skip = part
        lines = read(src).split("\n")
        parts, buf, start = [], [], 0
        for idx, ln in enumerate(lines):
            mr = re.match(r"^\{\{raw\s+(.+?)\s*\}\}\s*$", ln)
            if mr:
                if buf:
                    parts.append(("text", src, start, tuple(buf)))
                    buf = []
                parts.append(("raw", mr.group(1)))
                start = idx + 1
                continue
            m = re.match(r"^\{\{include\s+(.+?)\s*\|\s*(.+?)\s*(?:\|\s*(heading|body)\s*)?\}\}\s*$", ln)
            if m:
                if buf:
                    parts.append(("text", src, start, tuple(buf)))
                    buf = []
                parts.append(("include", m.group(1), m.group(2), m.group(3) or "heading"))
                start = idx + 1
            else:
                if not buf:
                    start = idx
                buf.append(ln)
        if buf:
            parts.append(("text", src, start, tuple(buf)))
        return parts


MANIFEST = """{
  "name": "vikunja-enterprise",
  "short_name": "vikunja-enterprise",
  "description": "An independent community fork of Vikunja with custom fields, workflows, approvals, automation, dashboards and forms.",
  "lang": "en",
  "start_url": "./",
  "scope": "./",
  "display": "browser",
  "background_color": "#ffffff",
  "theme_color": "#4252d9",
  "icons": [
    {"src": "assets/favicon-192.png", "sizes": "192x192", "type": "image/png"},
    {"src": "assets/favicon-512.png", "sizes": "512x512", "type": "image/png"},
    {"src": "assets/favicon.svg", "sizes": "any", "type": "image/svg+xml"}
  ]
}
"""


# ---------------------------------------------------------------- verification


class PageScan(HTMLParser):
    """Collect what the checks need from the body of one generated page."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.ids, self.links, self.res, self.problems = set(), [], [], []
        self.headings = []

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if "id" in a:
            if a["id"] in self.ids:
                self.problems.append("duplicate id %s" % a["id"])
            if a["id"] in THEME_IDS:
                self.problems.append("id %s is used by the theme" % a["id"])
            self.ids.add(a["id"])
        if "style" in a:
            self.problems.append("style attribute on <%s>" % tag)
        for k in a:
            if k.startswith("on"):
                self.problems.append("event handler attribute %s on <%s>" % (k, tag))
        if tag in ("script", "style", "iframe", "object", "embed", "form", "link", "meta"):
            self.problems.append("<%s> element" % tag)
        if tag == "a" and "href" in a:
            self.links.append(a["href"])
        if tag == "img" and "alt" not in a:
            self.problems.append("img without alt: %s" % a.get("src"))
        if tag in ("img", "source", "video", "audio") and "src" in a:
            self.res.append(a["src"])
        if re.fullmatch(r"h[1-6]", tag):
            self.headings.append(int(tag[1]))


def split_page(text):
    """(front matter values, body) of a generated page."""
    m = re.match(r"---\n(.*?\n)---\n(.*)\Z", text, re.S)
    if not m:
        return None, text
    meta = {}
    for line in m.group(1).splitlines():
        key, _, value = line.partition(": ")
        meta[key] = json.loads(value)
    return meta, m.group(2)


# Files of docs/ that the layouts and the settings point at (not generated).
THEME_FILES = (
    "_layouts/default.html", "assets/favicon.svg", "assets/og.png", "assets/css/theme.css", "assets/css/site.css",
    "assets/js/theme.js", "assets/js/theme-init.js", "search.json",
)


def verify(files, root_for_assets=DOCS):
    """Check the generated site. Returns (problems, stats)."""
    problems = []
    stats = {"pages": 0, "links": 0, "anchors": 0, "resources": 0, "external": 0}
    scans = {}

    def asset_exists(path):
        return path in files or os.path.isfile(os.path.join(root_for_assets, path))

    for res in THEME_FILES:
        stats["resources"] += 1
        if not asset_exists(res):
            problems.append("missing theme file docs/%s" % res)
    html_files = [p for p in files if p.endswith(".html")]
    for out in html_files:
        meta, body = split_page(files[out].decode("utf-8"))
        scan = PageScan()
        scan.feed(body)
        scans[out] = scan
        stats["pages"] += 1
        for pr in scan.problems:
            problems.append("%s: %s" % (out, pr))
        if meta is None:
            problems.append("%s: no front matter" % out)
            continue
        if not asset_exists("_layouts/%s.html" % meta.get("layout")):
            problems.append("%s: missing layout %s" % (out, meta.get("layout")))
        if not meta.get("title", "").strip():
            problems.append("%s: empty title" % out)
        if not 0 < len(meta.get("description", "")) <= DESC_MAX:
            problems.append("%s: description is empty or longer than %d characters" % (out, DESC_MAX))
        if re.search(r"\{\{|\{%", body):
            problems.append("%s: unescaped Liquid braces" % out)
        if scan.headings.count(1) != 1:
            problems.append("%s: %d h1 elements" % (out, scan.headings.count(1)))
        prev = 0
        for h in scan.headings:
            if prev and h > prev + 1:
                problems.append("%s: heading level jumps from h%d to h%d" % (out, prev, h))
            prev = h
    for out, scan in scans.items():
        base = posixpath.dirname(out)
        for res in scan.res:
            stats["resources"] += 1
            if re.match(r"^(https?:)?//|^data:", res):
                problems.append("%s: external or data resource %s" % (out, res))
                continue
            target = res.lstrip("/") if res.startswith("/") else posixpath.normpath(posixpath.join(base, res))
            if not asset_exists(target):
                problems.append("%s: missing resource %s" % (out, res))
        for href in scan.links:
            if re.match(r"^(https?:|mailto:)", href):
                stats["external"] += 1
                continue
            stats["links"] += 1
            path, _, frag = href.partition("#")
            if not path:
                target = out
            elif path.startswith("/"):
                target = path.lstrip("/") or "index.html"
            else:
                target = posixpath.normpath(posixpath.join(base, path))
            if path.endswith("/") and path != "/":
                target = target.rstrip("/") + "/index.html"
            if target not in files and not os.path.isfile(os.path.join(root_for_assets, target)):
                problems.append("%s: broken link %s" % (out, href))
                continue
            if frag:
                stats["anchors"] += 1
                if target in scans and frag not in scans[target].ids:
                    problems.append("%s: anchor #%s not found in %s (link %s)" % (out, frag, target, href))
    return problems, stats


def collect_disk(root):
    files = {}
    for dp, _, fns in os.walk(root):
        for fn in fns:
            full = os.path.join(dp, fn)
            files[os.path.relpath(full, root).replace(os.sep, "/")] = full
    return files


GENERATED_ROOTS = ("index.html", "404.html", "getting-started.html", "configuration.html", "api.html",
                   "architecture.html", "design.html", "roadmap.html", "upstream.html", "security.html",
                   "contributing.html", "license.html", "sitemap.xml", "robots.txt", "site.webmanifest",
                   "_config.yml", "_data/nav.yml")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--check", action="store_true", help="verify that docs/ is up to date; write nothing")
    args = ap.parse_args()
    b = Builder()
    try:
        b.build()
    except BuildError as e:
        print("BUILD FAILED:\n%s" % e, file=sys.stderr)
        return 1
    problems, stats = verify(b.out_files)
    if problems:
        print("SITE CHECK FAILED (%d problems):" % len(problems), file=sys.stderr)
        for p in problems:
            print("  " + p, file=sys.stderr)
        return 1
    if args.check:
        stale = []
        for out, data in b.out_files.items():
            path = os.path.join(DOCS, out)
            if not os.path.isfile(path):
                stale.append(out)
                continue
            with open(path, "rb") as f:
                current = f.read()
            if current.replace(b"\r\n", b"\n") != data.replace(b"\r\n", b"\n"):
                stale.append(out)
        if stale:
            print("docs/ is out of date, run: python3 site/build.py\n  " + "\n  ".join(stale), file=sys.stderr)
            return 1
    else:
        for out, data in b.out_files.items():
            path = os.path.join(DOCS, out)
            os.makedirs(os.path.dirname(path), exist_ok=True)
            with open(path, "wb") as f:
                f.write(data)
    print("%s: %d pages; %d internal links, %d anchors, %d resources checked; %d external links, %d links to repository files"
          % ("up to date" if args.check else "built", stats["pages"], stats["links"], stats["anchors"],
             stats["resources"], stats["external"], b.stats["repo"]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
