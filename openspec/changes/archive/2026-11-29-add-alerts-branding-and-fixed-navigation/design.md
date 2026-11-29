# Design

## Context

See `proposal.md` for motivation. Findings from the code and a live check that shape the approach:

- **Two Markdown pipelines.** `render.NewMarkdown()` produces sanitized HTML for pages and, through `docx.articleHTML`, for DOCX. `internal/export/pdf/converter.go` builds its own goldmark instance and renders the syntax tree directly with goldmark-pdf. goldmark v1.8.7 ships no alert extension.
- **Sanitizer.** `render.NewSanitizer()` starts from bluemonday's UGC policy and allows `class` only on `code`. Raw HTML in Markdown is already dropped by the renderer.
- **Content security policy.** `style-src 'self'`, `img-src 'self' http: https:`, `script-src 'self'`. No inline styles; same-origin images are allowed.
- **Configuration.** `.mavis.conf` is decoded strictly (`DisallowUnknownFields`) in `config.Load(root)`. `server.Serve` builds the handler before it opens the listener, so an error there prevents listening.
- **Layout today, observed in Chrome at 1440×900.** `.topbar` is in normal flow and scrolls away. `.sidebar` is `position: sticky; top: 0; height: 100vh`: it does stay in place once the page has scrolled, but before that its last 60px sit below the viewport because it starts under the top bar. The page itself is the scroll container.
- **File-browser names today.** `.navigation-root`, `.navigation-children` and `.navigation-row` are sized `max-content`, so long names widen the tree and the pane scrolls sideways. Entries are rendered twice: by the `navigation-item` template and by `createNavigationEntry` in `app.js` from `/_mavis/navigation` JSON.
- **Open changes.** `redesign-browser-interface` (complete) and `complete-operator-and-editor-feedback` (in progress) are not archived. Their deltas touch other requirements than this change; the code they describe is already in the tree and is the baseline here.

## Goals / Non-Goals

**Goals:**

- One alert recognition shared by page, DOCX and PDF output.
- Everything keeps working without JavaScript and under the existing content security policy.
- The page stays the scroll container, so browser scroll restoration and fragment navigation keep working.

**Non-Goals:**

- Other GitLab extensions, including `>>>` multiline quotes and alerts written with them.
- Inline Markdown in a custom alert title, alert icons, and localized type names.
- CLI flags for title or icon, remote icon URLs, theme-specific icon variants, and reloading the icon without a restart.
- Middle-shortening outside the file browser. Directory listings, the directory trail and search results wrap and already show full names.
- Faithful alert styling in PDF and DOCX; they get the title and body only.

## Decisions

### 1. Recognize alerts at block level, in `internal/render`, and rewrite them into ordinary nodes

A block parser consumes a recognized marker on the opening source line of a quote. The next quoted line starts a fresh Markdown block, so reference definitions, lists and indented code parse normally. A later marker cannot replace the first. After inline parsing, an AST transformer inserts a bold, literal title paragraph. Both pipelines enable these steps with `render.WithAlerts()`.

- *Why block level:* after inline parsing the marker is split across text nodes, and `[!note]` could even resolve as a link reference. The raw line is unambiguous.
- *Why ordinary nodes instead of a new node kind:* goldmark-pdf only renders kinds it knows. A block quote that starts with a bold paragraph renders correctly there with no PDF-specific code beyond registering the option. `ast.String` nodes are already handled by the PDF text renderer.
- *Alternative considered:* a post-parse AST transformer walking block quotes. Rejected because it has to reassemble the marker from inline nodes. A third-party alert extension was rejected to avoid a dependency for about a hundred lines, and because none emits nodes the PDF renderer understands.

The custom title is taken as plain text. GitLab's documentation does not say whether titles carry inline Markdown; plain text is the safe reading and is recorded in the Markdown reference. A marker-only quote renders as a title-only alert.

### 2. Alert HTML and sanitizing

A block-quote node renderer registered ahead of the default one writes `<div class="markdown-alert markdown-alert-<type>" role="note">` for marked quotes and delegates to the default output otherwise. The title paragraph carries `class="markdown-alert-title"`. The sanitizer additionally allows exactly these class values on `div` and `p` and `role="note"` on `div`, by anchored pattern. Because raw HTML is never rendered, authors cannot produce these attributes themselves.

A `div` rather than a `blockquote` is used because an alert is not a quotation. If the title is customized, a separate `markdown-alert-type` paragraph names the type visibly and for assistive technology.

### 3. Alert styling as theme tokens

Each type gets one accent token per palette (`--alert-note`, `--alert-tip`, `--alert-important`, `--alert-caution`, `--alert-warning`) used for the left border and the title text; the body keeps `--text` on the page background. The existing contrast test reads tokens from both palettes, so the five title colors are added to its table at 4.5:1 against `--background`.

### 4. Site identity: a `[site]` table, loaded at startup, served from memory

```toml
[site]
title = "ISMS Handbook"
icon = ".branding/logo.svg"
```

- *Why a table:* top-level keys must precede every TOML table, a trap the configuration reference already has to warn about for `edit_url_template`. A table has no ordering constraint.
- `config.Load` validates the title and path syntax. Before listening, the server resolves the icon inside the root, rejects non-regular files before opening, and checks the opened file and the 1 MiB limit. It validates raster images within a pixel budget, ICO entries against the container, and SVG as a complete XML document with an SVG root. Errors name `site.icon`.
- The image is served at `GET /_mavis/site-icon` with its detected content type and the existing security headers. The route does not go through the content resolver, so it works for hidden and excluded files and exposes nothing but those bytes (user decision: any file in the root is allowed).
- *Why read once:* the icon is configuration, and configuration is read at startup. Reading per request would need the resolver's visibility bypass on a hot path and a fallback for a vanished file.
- The template receives a site model: title, and icon URL plus content type when configured. With an icon, the brand link renders an `<img>` and the `<link rel="icon">` points at the route; without one, the inline mark and embedded `mavis.svg` are used as today. `<title>`, the home link's accessible name and the brand text use the site title through `html/template` escaping.
- The brand text gets a maximum width with end-ellipsis so the search field keeps its space. At mobile widths the brand text is already hidden and only the icon shows; that stays.
- The image route uses the script-disabled raw-file sandbox and `nosniff`, including when opened directly. Directory listings, search and navigation omit files shadowed by application routes.

### 5. Fixed chrome with sticky positioning and a height token

`.topbar` becomes `position: sticky; top: 0` with a z-index above page content and the download menu, and below the mobile drawer and its backdrop. A custom property `--topbar-height` holds the bar's height per breakpoint (one row on desktop, two rows at mobile widths), and the bar is given that fixed height instead of a minimum. The sidebar and its resizer use `top: var(--topbar-height)` and `height: calc(100dvh - var(--topbar-height))`, with a `100vh` fallback. `scroll-padding-top` on `html` and the table of contents' sticky offset add the same token, and the table of contents gets a maximum height with its own scrolling so it never slides under the bar. At mobile widths the controls in the bar get an explicit 44px height, so the token `calc(88px + 1.5rem + 1px)` is exact at any root font size. The viewer heights that subtract a fixed allowance from `100vh` were checked against the new layout and needed no change.

- *Alternative considered:* an application shell where `body` is a fixed-height grid and `main` scrolls. Rejected: the browser restores scroll position only for the page scroller, so Back would lose the reading position, which the history requirement relies on. It also changes mobile address-bar behavior and printing.
- *Alternative considered:* measuring the bar with JavaScript. Rejected: the layout must hold without scripts, and a token per breakpoint is enough once the bar cannot wrap. The bounded brand width from decision 4 is what keeps the desktop bar on one row.

### 6. Middle-shortening with two spans, split on the server

A name longer than 12 characters is emitted as a head span and a tail span holding its second half, up to its final 14 characters; shorter names stay one span and are never shortened. CSS lays a divided name out as a two-column grid, `minmax(3ch, max-content) max-content`: the head shrinks with `text-overflow: ellipsis`, the tail never shrinks, and `white-space: pre` keeps a space at the split. A grid rather than a flex row is used because its minimum width is definite (three characters plus the tail), so a link is never narrower than the shortest form of its name and no ancestor needs `min-width: 0`. A prototype of these rules, injected into a running page in Chrome, displayed a 62-character name at the default 304px width as `20250515_Tech… men_dimedis.md` with no sideways overflow and the full text intact.

- The split is on character boundaries, never inside a combining sequence. The navigation JSON gains the head and tail so `app.js` builds identical markup without repeating the rule, as it already does for icons.
- Each navigation link gets `title` and `aria-label` set to the complete name. The label keeps the accessible name whole even where a screen reader would announce the two spans separately; a title equal to the name is not announced twice. `syncFolder` keeps reading the concatenated text for the expander labels.
- The tree stops being sized `max-content`. A row that cannot fit even the shortest form of its name, or an undivided short name, overflows; only then does the pane scroll sideways, as it does today.
- *Alternative considered:* measuring and truncating in JavaScript. Rejected: needs resize observers for the resizable pane, fails without scripts, and replaces the text that copy and find-in-page rely on.
- *Alternative considered:* `direction: rtl` end-anchoring tricks. Rejected: reorders punctuation and breaks with mixed-direction names.

The thresholds (12 and 14) are constants, not part of the contract. They were tuned during browser verification: with the first choice, 28, names of medium length could only be cut at the end, and short names in a deep tree collapsed to an ellipsis.

## Risks / Trade-offs

- [A quote that legitimately starts with `[!note]` as text becomes an alert] → This matches GitLab and GitHub; the Markdown reference documents it, and a backslash before the bracket keeps it literal.
- [goldmark-pdf lays the inserted title out unexpectedly, for example without spacing] → A PDF test extracts text and asserts title, body and absence of the marker; layout is inspected once by eye and recorded.
- [An operator points the icon at a sensitive hidden image] → Only image types are accepted, the behavior is stated in the configuration and security references, and the file must be inside the root.
- [A two-row sticky bar takes about 7rem on phones] → Accepted by the user for constant access to search; target sizes stay at 44px.
- [`--topbar-height` drifts from the real bar height after a later restyle] → A browser check compares the token with the measured bar at both breakpoints.
- [Shortening hides the distinguishing part of names that differ only in the middle] → The tooltip and accessible name carry the full name, and widening the pane reveals more.
- [Tests and the local browser matrix assert the old overflow behavior and exact brand markup] → They are updated in the same task groups as the code they cover.

## Migration Plan

No migration. Configurations without `[site]` behave as before. Rolling back the binary restores the previous rendering; a `[site]` table must then be removed, because older versions reject unknown keys.
