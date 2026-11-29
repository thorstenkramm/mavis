# Spec Delta

## MODIFIED Requirements

### Requirement: Keep file-browser names on one line
Mavis SHALL display each file and folder name in the file browser on a single unwrapped line. A name that does not fit the available width SHALL be shortened in the middle with an ellipsis so that its beginning and its end, including any extension, remain visible. Every file-browser entry SHALL expose its complete name as a tooltip and as its accessible name, whether or not it is shortened. Long names SHALL NOT cause horizontal page scrolling.

#### Scenario: Display a long filename
- **WHEN** a filename does not fit within the selected file-browser width
- **THEN** the name stays on one line inside the pane, showing its beginning, an ellipsis, and its end with the extension

#### Scenario: Tell similar long names apart
- **WHEN** two files in one folder share a long common beginning and differ only near the end
- **THEN** their shortened names differ visibly

#### Scenario: Read the full name
- **WHEN** a user hovers over any file or folder entry, shortened or not
- **THEN** a tooltip shows the complete name

#### Scenario: Widen the file browser
- **WHEN** a desktop user widens the file browser until a shortened name fits
- **THEN** the complete name is displayed without an ellipsis

#### Scenario: Expand a folder with long names
- **WHEN** a user expands a folder whose entries are loaded on demand
- **THEN** those entries are shortened and carry tooltips in the same way as entries present when the page loaded

#### Scenario: Use the file browser without JavaScript
- **WHEN** a user opens a page with JavaScript unavailable
- **THEN** long names are still shortened in the middle and every entry still has its tooltip

#### Scenario: Read a shortened name with assistive technology
- **WHEN** an accessibility tool examines a shortened entry
- **THEN** the entry's accessible name is the complete file or folder name

#### Scenario: Browse a deeply nested tree
- **WHEN** nesting leaves too little width to show a usefully shortened name
- **THEN** the file browser scrolls horizontally within its own pane and the page does not scroll sideways

## ADDED Requirements

### Requirement: Keep search and file navigation in view while scrolling
Mavis SHALL keep the top bar, with the home link, search field and theme control, visible at the top of the viewport while a page scrolls, at every viewport width. On desktop viewports the file browser SHALL remain in view beneath the top bar, entirely within the viewport, and SHALL scroll independently of the page when its entries exceed its height. The top bar SHALL NOT cover a heading reached through a fragment link or an element that receives keyboard focus.

#### Scenario: Scroll a long document on desktop
- **WHEN** a desktop user scrolls to the end of a document several screens long
- **THEN** the top bar with the search field and the file browser are still visible in the same positions

#### Scenario: Reach the last file-browser entry
- **WHEN** the file tree is taller than the viewport and a desktop user scrolls the file browser to its end, at any page scroll position
- **THEN** the last entry is fully visible above the bottom edge of the viewport

#### Scenario: Scroll on a narrow screen
- **WHEN** a user scrolls a document at a mobile-width viewport
- **THEN** the top bar with the Files button and the search field remains visible, and the file-navigation drawer still opens above the page

#### Scenario: Follow a heading link
- **WHEN** a user opens a heading URL or selects a table-of-contents entry
- **THEN** the heading appears below the top bar, not underneath it

#### Scenario: Tab through a long page
- **WHEN** a keyboard user moves focus to a link far down the page
- **THEN** the focused element scrolls into view without being hidden by the top bar

#### Scenario: Return through browser history
- **WHEN** a user scrolls a document, opens another and selects browser Back
- **THEN** Mavis returns to the prior document at its previous scroll position

### Requirement: Display the configured site identity
Mavis SHALL show the effective site title and site icon in the top-left home link on every page, including directory listings, viewers, search results and error pages. The browser title SHALL end with the site title in place of "Mavis", and the browser-tab icon SHALL be the site icon. Without configuration, Mavis SHALL show "Mavis" and its built-in mark. A long title SHALL be shortened rather than displace or hide the search field and theme control.

#### Scenario: Open a page with a configured title and icon
- **WHEN** a title "ISMS Handbook" and an icon are configured and a user opens a document titled "Access policy"
- **THEN** the top bar shows the icon and "ISMS Handbook", the home link is named "ISMS Handbook home", the browser title is "Access policy · ISMS Handbook", and the browser tab uses the configured icon

#### Scenario: Open a page with only a title configured
- **WHEN** a title is configured without an icon
- **THEN** the top bar shows the built-in mark beside the configured title

#### Scenario: Open a page without site configuration
- **WHEN** neither a title nor an icon is configured
- **THEN** the top bar and browser title show "Mavis" with the built-in mark, as before

#### Scenario: Title contains special characters
- **WHEN** the configured title contains characters such as `<`, `&` or quotes
- **THEN** every place that shows the title displays them as text

#### Scenario: Title is long
- **WHEN** an 80-character title is configured and a user opens a page at a common desktop width
- **THEN** the title is shortened with an ellipsis and the search field and theme control remain fully usable

#### Scenario: Open an error page
- **WHEN** a user requests missing content while a title and icon are configured
- **THEN** the error page shows the configured title and icon
