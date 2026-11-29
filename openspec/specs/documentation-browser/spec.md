# documentation-browser Specification

## Purpose

Provides an accessible, responsive reading and navigation experience for browsing directories and rendered documentation in a browser.

## Requirements

### Requirement: Present a two-pane desktop reading experience
On desktop viewports, Mavis SHALL display file navigation on the left and rendered Markdown or a supported non-Markdown viewer with any applicable current-document table of contents on the right.

#### Scenario: Read a document on desktop
- **WHEN** a user opens a Markdown document at a common desktop viewport
- **THEN** the file browser remains available on the left and the content and table of contents appear on the right

#### Scenario: View a non-Markdown file on desktop
- **WHEN** a user opens a supported text, code, image, or PDF file at a common desktop viewport
- **THEN** the file browser remains available on the left and the selected file appears in the content area

### Requirement: Navigate the file hierarchy
Mavis SHALL let users navigate folders, open eligible documents, and identify the current document in the file browser.

#### Scenario: Open a nested document
- **WHEN** a user navigates into a folder and selects a document
- **THEN** Mavis displays that document and identifies it as current in the file browser

#### Scenario: Return to a folder
- **WHEN** a user navigates back toward a parent folder
- **THEN** Mavis presents the corresponding eligible directory hierarchy without requiring a CLI restart

### Requirement: Support browser and heading navigation
Mavis SHALL support browser back/forward navigation between documents and shareable URLs for document headings.

#### Scenario: Use browser history
- **WHEN** a user opens one document after another and selects browser Back
- **THEN** Mavis returns to the prior document and its navigation state

#### Scenario: Open a heading URL
- **WHEN** a user opens a rendered document URL containing a valid heading fragment
- **THEN** the browser presents the document at the corresponding section

### Requirement: Provide responsive narrow-screen navigation
Mavis SHALL keep reading and file navigation usable on mobile and narrow screens, including a way to reach the file browser when space is limited.

#### Scenario: Read on a narrow screen
- **WHEN** a user opens Mavis at a mobile-width viewport
- **THEN** the user can read the document and open and dismiss file navigation without horizontal page scrolling

### Requirement: Meet baseline accessibility expectations
Mavis SHALL provide keyboard-accessible controls, visible focus, semantic navigation and document structure, and WCAG AA color contrast for text and controls.

#### Scenario: Navigate without a pointer
- **WHEN** a user operates file navigation and document controls with a keyboard
- **THEN** all controls are reachable and usable with a visible focus indicator

#### Scenario: Inspect page structure
- **WHEN** an accessibility tool examines the interface
- **THEN** navigation, headings, links, and document content expose semantic roles and structure

### Requirement: Present useful empty and error states
Mavis SHALL provide clear, actionable states for empty directories, missing or excluded content, unreadable files, and invalid requests without exposing unnecessary system details.

#### Scenario: Directory has no visible documents
- **WHEN** a user opens a served directory with no eligible documents
- **THEN** Mavis explains that no visible documents are available rather than showing a blank page

#### Scenario: Requested content is unavailable
- **WHEN** a user requests missing, excluded, or unreadable content
- **THEN** Mavis presents an appropriate error state while keeping site navigation available where possible

### Requirement: Derive Markdown page titles from the first H1
When a rendered Markdown document contains an H1, Mavis SHALL use the plain text of its first H1 for the browser page title. Documents without an H1 SHALL retain their existing filename or directory-derived title.

#### Scenario: Document has an H1
- **WHEN** a user opens a Markdown document whose first H1 differs from its filename
- **THEN** the browser title displays the first H1 text while the H1 remains in the rendered document

#### Scenario: Document has multiple H1 headings
- **WHEN** a user opens a Markdown document containing more than one H1
- **THEN** Mavis uses only the first H1 as the page title

#### Scenario: Document has no H1
- **WHEN** a user opens a Markdown document without an H1
- **THEN** Mavis displays the existing filename or directory-derived page title

### Requirement: Display text and code within the documentation layout
Mavis SHALL display eligible UTF-8 text and code files as escaped, monospaced source in the content area while keeping file navigation available.

#### Scenario: Open a source file
- **WHEN** a user selects an eligible text or code file
- **THEN** Mavis displays its source in the viewer area with file navigation visible and provides access to the raw file

### Requirement: Display images and PDFs within the documentation layout
Mavis SHALL display eligible images and PDFs in the content area rather than replacing the documentation interface, and SHALL provide access to the raw file.

#### Scenario: Open an image
- **WHEN** a user selects an eligible image
- **THEN** the image appears in the viewer area and file navigation remains visible

#### Scenario: Open a PDF
- **WHEN** a user selects an eligible PDF
- **THEN** the browser's PDF display appears in the viewer area and file navigation remains visible

### Requirement: Provide an expandable iconic folder tree
Mavis SHALL display distinct file and folder icons and SHALL let users independently expand or collapse any eligible folder, with icon and arrow state indicating whether it is expanded.

#### Scenario: Expand a folder without leaving the current document
- **WHEN** a user activates a collapsed folder's expansion control
- **THEN** its eligible children appear in the file browser, its indicators show the expanded state, and the current content remains open

#### Scenario: Collapse an expanded folder
- **WHEN** a user activates an expanded folder's expansion control
- **THEN** its descendants are hidden and its indicators show the collapsed state

#### Scenario: Navigate with folder controls
- **WHEN** a user operates folder expansion controls with a keyboard
- **THEN** each control is reachable, has an accessible name and state, and can be activated without a pointer

#### Scenario: Open a document after changing folder states
- **WHEN** a user opens another document or refreshes the page
- **THEN** Mavis retains the user's folder expansion states and automatically reveals the current document's ancestry

### Requirement: Resize desktop file navigation
Mavis SHALL let desktop users resize the file browser within usable minimum and maximum bounds while keeping the content area usable, and SHALL retain the selected width across navigation and refresh.

#### Scenario: Drag the navigation separator
- **WHEN** a desktop user drags the file-browser separator to a different allowed width
- **THEN** the file browser and content area adjust without overlapping

#### Scenario: Resize with a keyboard
- **WHEN** a desktop user focuses the separator and presses supported arrow keys
- **THEN** the file browser width changes by a predictable increment and its accessible value is updated

#### Scenario: Navigate after resizing
- **WHEN** a user opens another document or refreshes the page
- **THEN** Mavis restores the previously selected file-browser width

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

### Requirement: Show a directory trail
Mavis SHALL show, above documents, file viewers and directory listings below the content root, a trail that links each parent folder and names the current page.

#### Scenario: Open a nested document
- **WHEN** a user opens `area/topic/page.md`
- **THEN** the trail links `area` and `area/topic` and names `page.md` as the current location

#### Scenario: Open the content root
- **WHEN** a user opens the content root
- **THEN** Mavis shows no trail

### Requirement: Identify entries by type
Mavis SHALL show an icon for folders and for recognized file types in the file browser and in directory listings, and a neutral icon for every other file. Directory listings SHALL state each entry's name and type.

#### Scenario: List a mixed directory
- **WHEN** a user opens a directory containing a folder, a Markdown file, a YAML file and an unrecognized file
- **THEN** each entry shows its icon, name and type, and the unrecognized file shows the neutral icon and its extension

### Requirement: Offer light and dark themes
Mavis SHALL provide light and dark themes that both meet the color-contrast requirement. It SHALL follow the operating system's preference, let the user switch themes from the top bar, and retain that choice across navigation and refresh.

#### Scenario: Open Mavis with a dark system preference
- **WHEN** a user with a dark system preference and no saved choice opens a page
- **THEN** Mavis displays the dark theme

#### Scenario: Switch the theme
- **WHEN** a user activates the theme control and opens another page
- **THEN** the chosen theme is still applied

#### Scenario: JavaScript is unavailable
- **WHEN** a user opens a page without JavaScript
- **THEN** Mavis displays the light theme and every other control keeps working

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

### Requirement: Link editable pages to their repository source
When an edit URL template is configured, Mavis SHALL place a keyboard-accessible “Edit page” link with a decorative Git icon beneath the rendered Markdown or UTF-8 text/code viewer. It SHALL substitute the eligible file's root-relative logical path with each segment URL-escaped. Rendering the control SHALL require neither JavaScript nor a request to the repository host.

#### Scenario: Edit a file with special characters
- **WHEN** the viewer displays `guides/Über #1%.md` with a configured template
- **THEN** the link preserves the `guides/` hierarchy and encodes the filename as data without changing the destination host, query or fragment

#### Scenario: Edit a directory README
- **WHEN** the user reads a directory index backed by `guide/README.md`
- **THEN** the edit link identifies `guide/README.md`, not the directory URL

#### Scenario: Edit a text or code file
- **WHEN** a user navigates by keyboard with JavaScript disabled on a text/code viewer
- **THEN** the user can focus the visibly labelled edit link below the source and follow it normally

#### Scenario: No applicable editor
- **WHEN** the template is absent or the response is an image or PDF viewer, directory listing, search result page, raw file, download or error
- **THEN** Mavis adds no edit control to that response
