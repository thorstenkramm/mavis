# Proposal

## Why

Documents written for GitLab use alert blocks (`> [!IMPORTANT]`), which Mavis shows as plain quotes with the marker as literal text. The interface is also always branded "Mavis", loses the search field as soon as a reader scrolls, and cuts long file names off at the edge of the file browser so that similarly named files cannot be told apart.

## What Changes

- Render GitLab alert blocks of the five types note, tip, important, caution and warning as titled, visually distinct callouts, including GitLab's title override (`> [!warning] Data deletion`). PDF and DOCX downloads show the title and body instead of the literal marker.
- Accept an optional `[site]` table in `.mavis.conf` with `title` and `icon`. The top bar, the browser-tab title and the browser-tab icon use them. "Mavis" and its built-in mark remain the defaults.
- Keep the top bar, with the search field, in view while a page scrolls on every viewport width. On desktop the file browser stays in view below it and is fully visible from its first to its last entry.
- Shorten file-browser names that do not fit from the middle, so the start and the end with the extension stay readable, and give every entry a tooltip with its full name. This replaces sideways scrolling as the way to read a long name.

Alerts leave the list of intentionally unsupported Markdown. Other GitLab extensions (multiline `>>>` quotes, footnotes, description lists, diagrams, math, references) stay out of scope.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `markdown-rendering`: alert blocks are recognized and rendered as accessible callouts.
- `document-downloads`: generated PDF and DOCX files represent alert blocks without the source marker.
- `server-configuration`: optional site title and site icon, validated before serving.
- `documentation-browser`: configured site identity in the top bar and browser tab; top bar and file browser stay in view while scrolling; long file-browser names are shortened in the middle and carry their full name as a tooltip.

## Impact

- Code: Markdown parsing, rendering and sanitizing (`internal/render`), the PDF pipeline (`internal/export/pdf`), configuration loading (`internal/config`), handler wiring (`internal/server`), and the page template, stylesheet, script, navigation JSON and one new route for the configured icon (`internal/web`).
- Behavior: a quote that starts with a recognized alert marker changes appearance in the browser and in exports. File-browser names no longer extend past the pane. Existing configurations keep working unchanged; no CLI flag is added.
- Security: the operator can name a hidden or excluded file as the site icon, which makes that one file retrievable. Nothing else about content visibility changes.
- Documentation: the Markdown, configuration, security and browser-compatibility references, the serving guide and the browser verification matrix.
- Dependencies: none added.
