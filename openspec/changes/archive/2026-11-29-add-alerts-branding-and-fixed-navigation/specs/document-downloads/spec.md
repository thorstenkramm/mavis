# Spec Delta

## ADDED Requirements

### Requirement: Represent alert blocks in generated downloads
Generated PDF and DOCX downloads SHALL present each alert block as its title followed by its body and SHALL NOT contain the literal alert marker. Original Markdown downloads SHALL remain unmodified.

#### Scenario: Download a document with an alert as PDF
- **WHEN** a user downloads Markdown containing `> [!IMPORTANT]` followed by quoted text as PDF
- **THEN** the PDF contains the title "Important" and the quoted text, and does not contain `[!IMPORTANT]`

#### Scenario: Download a document with a titled alert as DOCX
- **WHEN** DOCX is enabled and a user downloads Markdown containing `> [!warning] Data deletion` followed by quoted text
- **THEN** the DOCX contains "Data deletion" and the quoted text, and does not contain `[!warning]`

#### Scenario: Download the Markdown source
- **WHEN** a user downloads the same document as Markdown
- **THEN** Mavis returns the source with its alert markers unchanged
