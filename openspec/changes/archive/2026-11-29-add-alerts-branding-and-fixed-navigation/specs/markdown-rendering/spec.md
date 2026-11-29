# Spec Delta

## ADDED Requirements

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
