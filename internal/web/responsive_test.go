package web

import (
	"strings"
	"testing"
)

func TestResponsiveNavigationControlsAndOrdinaryHistory(t *testing.T) {
	root := t.TempDir()
	writeWebFile(t, root, "README.md", "# Responsive\n")
	handler := newWebHandler(t, root, nilRenderer{}, nil)
	response := requestWeb(handler, "/")
	for _, want := range []string{
		`id="navigation-toggle"`, `aria-controls="file-navigation"`, `aria-expanded="false"`,
		`id="navigation-close"`, `id="navigation-backdrop"`, `href="#main-content"`,
		`id="sidebar-resizer"`, `role="separator"`, `aria-orientation="vertical"`,
		`aria-valuemin="240"`, `aria-valuemax="480"`, `aria-valuenow="304"`,
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("page does not contain responsive control %q", want)
		}
	}

	script := readEmbeddedText(t, "static/app.js")
	for _, unwanted := range []string{"pushState", "replaceState", "popstate", "location.href"} {
		if strings.Contains(script, unwanted) {
			t.Errorf("JavaScript installs client routing behavior %q", unwanted)
		}
	}
	for _, want := range []string{
		"Escape", "aria-expanded", "addEventListener", "ArrowLeft", "ArrowRight",
		"setPointerCapture", "mavis.sidebar-width.v1", "aria-valuenow",
		"navigation-name-split", "navigation-name-head", "navigation-name-tail", `"aria-label", entry.name`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("JavaScript does not contain %q", want)
		}
	}
}

func TestResponsiveCSSIncludesMobileDrawerAndOverflowGuards(t *testing.T) {
	stylesheet := readEmbeddedText(t, "static/app.css")
	for _, want := range []string{
		"@media (max-width: 48rem)", "body.nav-open .sidebar", "overflow-x: hidden",
		"max-width: 100%", "overflow-x: auto", ":focus-visible", "prefers-reduced-motion",
		"--sidebar-width: 19rem", "grid-template-columns: var(--sidebar-width)",
		"grid-template-columns: minmax(3ch, max-content) max-content", "text-overflow: ellipsis", "white-space: pre",
		"min-width: 44px", "min-height: 44px",
		"--topbar-height: 3.75rem", "--topbar-height: calc(88px + 1.5rem + 1px)", "top: var(--topbar-height)",
		"height: calc(100dvh - var(--topbar-height))", "scroll-padding-top: calc(var(--topbar-height) + 1rem)",
	} {
		if !strings.Contains(stylesheet, want) {
			t.Errorf("stylesheet does not contain %q", want)
		}
	}
}

func readEmbeddedText(t *testing.T, name string) string {
	t.Helper()
	data, err := embedded.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
