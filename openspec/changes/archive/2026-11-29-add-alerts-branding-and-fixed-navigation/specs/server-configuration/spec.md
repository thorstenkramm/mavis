# Spec Delta

## ADDED Requirements

### Requirement: Configure the site title
Mavis SHALL accept an optional `title` string under `[site]` in `.mavis.conf` and SHALL use "Mavis" when it is absent. A title that is blank, spans more than one line, contains control characters, or is longer than 80 characters SHALL be rejected before serving.

#### Scenario: Set a title
- **WHEN** `.mavis.conf` sets `title = "ISMS Handbook"` under `[site]`
- **THEN** Mavis starts and uses "ISMS Handbook" as the site title for the session

#### Scenario: Omit the title
- **WHEN** `.mavis.conf` is absent or has no `[site]` title
- **THEN** the site title is "Mavis"

#### Scenario: Reject an unusable title
- **WHEN** the title is empty, only whitespace, contains a line break, or exceeds 80 characters
- **THEN** startup fails with a diagnostic naming `site.title` and no listener is opened

### Requirement: Configure the site icon
Mavis SHALL accept an optional `icon` under `[site]`: a slash-separated path, relative to the served root, to an SVG, PNG, JPEG, GIF, WebP or ICO image of at most 1 MiB. Mavis SHALL read the image once at startup and use its built-in mark when the key is absent. A path that is absolute, contains `..`, resolves outside the served root, or does not name a readable regular file of a supported type and size SHALL be rejected before serving.

#### Scenario: Set an icon
- **WHEN** `.mavis.conf` sets `icon = "assets/logo.svg"` under `[site]` and that file is a valid SVG image
- **THEN** Mavis starts and uses that image as the site icon for the session

#### Scenario: Omit the icon
- **WHEN** no `[site]` icon is configured
- **THEN** Mavis uses its built-in mark, whether or not a title is configured

#### Scenario: Reject an unusable icon
- **WHEN** the icon path is missing, a directory, larger than 1 MiB, not a supported image, absolute, or leaves the served root directly or through a symbolic link
- **THEN** startup fails with a diagnostic naming `site.icon` and no listener is opened

#### Scenario: Replace the icon file while serving
- **WHEN** the icon file changes or is removed after startup
- **THEN** Mavis keeps serving the image it read at startup until it is restarted

### Requirement: Publish only the configured icon from hidden or excluded content
The site icon MAY be a hidden or excluded file. Mavis SHALL make that image available to browsers as the site icon and SHALL keep the file absent from the file browser, directory listings, search results and ordinary content URLs. Configuring an icon SHALL NOT change the visibility of any other content.

#### Scenario: Icon in a hidden folder
- **WHEN** hidden content is not included and `icon = ".branding/logo.png"` is configured
- **THEN** pages display the logo, while `.branding` is absent from navigation and search and a request for `/.branding/logo.png` is answered as not found

#### Scenario: Neighbouring hidden file
- **WHEN** `.branding/notes.md` exists beside the configured icon
- **THEN** Mavis does not serve, list or search that file
