# markdown-rendering Specification

## Purpose

Turns local Markdown documents into safe, navigable HTML with core GitLab Flavored Markdown behavior and working document relationships.

## Requirements

### Requirement: Recognize Markdown documents case-insensitively
Mavis SHALL treat filenames ending in `.md` or `.markdown` as Markdown documents regardless of extension letter case.

#### Scenario: Common extensions
- **WHEN** a directory contains `guide.md`, `guide.markdown`, and `GUIDE.MD`
- **THEN** Mavis renders each as a Markdown document

### Requirement: Render core GitLab Flavored Markdown
Mavis SHALL render core GLFM, including tables, task lists, strikethrough, fenced code blocks, headings, lists, links, and other standard Markdown content.

#### Scenario: Render core extensions
- **WHEN** a document contains a table, task list, strikethrough, and fenced code
- **THEN** the generated HTML presents those constructs with their core GLFM meaning

#### Scenario: Encounter an unsupported extension
- **WHEN** a document uses a specialized GitLab extension outside the supported core
- **THEN** Mavis handles it without compromising the page or other documents and documents the compatibility limitation

### Requirement: Generate stable heading navigation
Mavis SHALL generate heading anchors and table-of-contents entries for the current rendered document, linking each entry to its corresponding section.

#### Scenario: Navigate a long document
- **WHEN** a rendered document contains multiple headings
- **THEN** its table-of-contents data reflects that document's heading hierarchy and links to the matching anchors

### Requirement: Rewrite relative document links
Mavis SHALL rewrite relative links to served Markdown documents into rendered Mavis routes while preserving heading fragments.

#### Scenario: Follow a cross-folder document link
- **WHEN** a document links to `../guide/setup.md#prerequisites`
- **THEN** the rendered link opens the rendered setup document at the prerequisites section, subject to access rules

### Requirement: Preserve external and root-relative URL behavior
Mavis SHALL leave external absolute URLs unchanged and resolve root-relative paths against the Mavis served root.

#### Scenario: External link
- **WHEN** a document contains an external HTTPS link
- **THEN** the rendered link retains the external destination

#### Scenario: Root-relative asset
- **WHEN** a document references `/images/architecture.png`
- **THEN** Mavis resolves the path against the served root rather than the current document's folder

### Requirement: Preserve relative asset links
Mavis SHALL resolve relative image and other asset references against the source document's location and SHALL apply normal content access rules.

#### Scenario: Image beside the document
- **WHEN** a document references `images/diagram.png`
- **THEN** the rendered page loads the eligible asset relative to that document

#### Scenario: Excluded asset
- **WHEN** a referenced asset is excluded or outside the served root
- **THEN** Mavis does not expose the asset through the rendered link

### Requirement: Prevent active-content injection
Mavis SHALL sanitize rendered document HTML so Markdown-supplied scripts, event handlers, and unsafe embeds cannot execute in the Mavis interface.

#### Scenario: Document contains a script
- **WHEN** a Markdown document contains a script or event-handler payload
- **THEN** Mavis does not return it in an executable form within the documentation interface

#### Scenario: Document contains safe formatting
- **WHEN** a Markdown document uses supported non-executable formatting
- **THEN** sanitization preserves that formatting and its intended links

### Requirement: Isolate Markdown rendering failures
Mavis SHALL prevent invalid or unusual Markdown in one document from making the rest of the documentation site unavailable.

#### Scenario: Problematic document
- **WHEN** one document cannot be rendered normally
- **THEN** Mavis presents an appropriate error or safe fallback for that document while other eligible documents remain browsable

### Requirement: Separate leading YAML front matter from Markdown
Mavis SHALL recognize a YAML front-matter block only at the start of a Markdown document and SHALL exclude its delimiters and contents from the rendered Markdown body and table of contents.

#### Scenario: Document begins with front matter
- **WHEN** a Markdown document begins with a delimited YAML front-matter block followed by headings and content
- **THEN** Mavis renders only the following Markdown and builds the TOC only from its headings

#### Scenario: Delimiters appear later in a document
- **WHEN** delimiter-like lines appear outside a leading front-matter block
- **THEN** Mavis handles them as ordinary Markdown rather than front matter

### Requirement: Present collapsible YAML front matter
When front matter is present, Mavis SHALL display a thin collapsed panel above the document that indicates its presence. Expanded, the panel SHALL present every entry by structure alone, without depending on any key name: a plain value beside its key, and a list or map as a collapsed branch that expands to the same presentation at any depth. The panel SHALL also offer the original YAML source in monospaced text, and SHALL show the source alone when the front matter cannot be parsed.

#### Scenario: Open a document with front matter
- **WHEN** a user opens a Markdown document with leading YAML front matter
- **THEN** a collapsed front-matter panel appears above the document without adding front-matter content to the TOC

#### Scenario: Expand front matter
- **WHEN** a user activates the front-matter panel with a pointer or keyboard
- **THEN** the panel lists each top-level entry with its escaped value, and lists and maps appear as collapsed branches labelled with their size

#### Scenario: Expand a nested value
- **WHEN** a user activates a branch at any depth
- **THEN** its entries appear with the same presentation as the top level

#### Scenario: Inspect the source
- **WHEN** a user activates the source control in the expanded panel
- **THEN** the escaped original YAML appears in a monospaced, readable format

#### Scenario: Front matter is not valid YAML
- **WHEN** a user expands the panel of a document whose front matter cannot be parsed
- **THEN** the panel shows the escaped original source only

#### Scenario: Front matter is very deep or large
- **WHEN** front matter nests or repeats beyond Mavis's limits, or reuses anchors
- **THEN** Mavis marks the omitted part and names aliases instead of expanding them

#### Scenario: Document has no front matter
- **WHEN** a user opens a Markdown document without leading YAML front matter
- **THEN** Mavis does not display a front-matter panel

### Requirement: Use raw representations for embedded local assets
Mavis SHALL resolve embedded local image sources against the source document or served root as applicable and SHALL use their raw representations so viewer pages are never substituted for image content.

#### Scenario: Embed a relative image
- **WHEN** a Markdown document embeds an eligible image from a relative path
- **THEN** the rendered image loads the raw image bytes from the resolved location

#### Scenario: Embed a root-relative image
- **WHEN** a Markdown document embeds an eligible image using a root-relative path
- **THEN** the rendered image loads the raw image bytes from the served root

#### Scenario: Link rather than embed a viewable file
- **WHEN** a Markdown document contains an ordinary link to an eligible viewable non-Markdown file
- **THEN** the link opens that file's documentation viewer rather than its raw representation

### Requirement: Render GitLab alert blocks
Mavis SHALL render a block quote whose first line is the marker `[!note]`, `[!tip]`, `[!important]`, `[!caution]` or `[!warning]`, in any letter case, as an alert: a titled block that is visually distinct from an ordinary quote, without the marker, with the rest of the quote as its body. The title SHALL be the type name (Note, Tip, Important, Caution, Warning) unless text follows the marker on the same line; that text SHALL replace the title and be shown as plain text.

#### Scenario: Alert with the default title
- **WHEN** a document contains `> [!IMPORTANT]` followed by `> Read this first.`
- **THEN** Mavis shows an alert titled "Important" with the body "Read this first." and no literal marker

#### Scenario: Alert with structured content
- **WHEN** an alert's body contains a bold paragraph and an ordered list
- **THEN** the paragraph and the numbered list render inside the alert with their usual formatting

#### Scenario: Alert with a custom title
- **WHEN** a document contains `> [!warning] Data deletion` followed by `> This cannot be undone.`
- **THEN** Mavis shows a warning alert titled "Data deletion" rather than "Warning"

#### Scenario: Marker in lower or mixed case
- **WHEN** a document writes the marker as `[!note]`, `[!Note]` or `[!NOTE]`
- **THEN** each renders as a note alert

#### Scenario: Unrecognized alert type
- **WHEN** a block quote begins with `[!danger]` or another unlisted type
- **THEN** Mavis renders an ordinary quote with its text unchanged

#### Scenario: Marker is not on the first line
- **WHEN** a recognized marker appears after other text in a block quote, or outside a block quote
- **THEN** Mavis renders it as ordinary text

#### Scenario: Custom title contains markup
- **WHEN** a custom title contains HTML or Markdown syntax
- **THEN** the title shows those characters as text and nothing in it is executable

### Requirement: Present alert types accessibly
Mavis SHALL identify each alert by its visible title text, so that its type does not depend on color alone, and SHALL give the five types distinguishable accents. Alert titles and bodies SHALL meet the color-contrast requirement in the light and dark themes. Alerts SHALL NOT add entries to the table of contents.

#### Scenario: Read alerts in both themes
- **WHEN** a user views a document with all five alert types in the light theme and then in the dark theme
- **THEN** every title and body is readable at WCAG AA contrast and each type can be told apart from the others

#### Scenario: Read alerts with assistive technology
- **WHEN** an accessibility tool examines a rendered alert
- **THEN** the title text precedes the body and names the alert

#### Scenario: Document with alerts and headings
- **WHEN** a document contains headings and alerts
- **THEN** the table of contents lists the headings only
