package config

import (
	"strings"
	"testing"
)

func TestSiteDefaultsAndValues(t *testing.T) {
	absent, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if absent.Site != (Site{Title: "Mavis"}) {
		t.Fatalf("Site without configuration = %+v", absent.Site)
	}

	tests := []struct {
		name    string
		content string
		want    Site
	}{
		{name: "empty table", content: "[site]\n", want: Site{Title: "Mavis"}},
		{name: "title only", content: "[site]\ntitle = \"ISMS Handbook\"\n", want: Site{Title: "ISMS Handbook"}},
		{name: "icon only", content: "[site]\nicon = \"assets/logo.svg\"\n", want: Site{Title: "Mavis", Icon: "assets/logo.svg"}},
		{name: "both", content: "[site]\ntitle = \"Über <uns> & \\\"wir\\\"\"\nicon = \".branding/logo.png\"\n", want: Site{Title: `Über <uns> & "wir"`, Icon: ".branding/logo.png"}},
		{name: "surrounding space is trimmed", content: "[site]\ntitle = \"  Docs  \"\n", want: Site{Title: "Docs"}},
		{name: "80 characters", content: "[site]\ntitle = \"" + strings.Repeat("ä", 80) + "\"\n", want: Site{Title: strings.Repeat("ä", 80)}},
		{name: "table after other tables", content: "[server]\nport = 4000\n\n[site]\ntitle = \"Docs\"\n", want: Site{Title: "Docs"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeConfig(t, root, test.content)
			configuration, err := Load(root)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if configuration.Site != test.want {
				t.Fatalf("Site = %+v, want %+v", configuration.Site, test.want)
			}
		})
	}
}

func TestSiteRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "empty title", content: "[site]\ntitle = \"\"\n", want: "site.title"},
		{name: "blank title", content: "[site]\ntitle = \"  \"\n", want: "site.title"},
		{name: "multi-line title", content: "[site]\ntitle = \"One\\nTwo\"\n", want: "site.title"},
		{name: "tab in title", content: "[site]\ntitle = \"One\\tTwo\"\n", want: "site.title"},
		{name: "line separator in title", content: "[site]\ntitle = \"One\\u2028Two\"\n", want: "site.title"},
		{name: "81 characters", content: "[site]\ntitle = \"" + strings.Repeat("a", 81) + "\"\n", want: "site.title"},
		{name: "numeric title", content: "[site]\ntitle = 1\n", want: "site.title"},
		{name: "boolean icon", content: "[site]\nicon = true\n", want: "site.icon"},
		{name: "empty icon", content: "[site]\nicon = \"\"\n", want: "site.icon"},
		{name: "absolute icon", content: "[site]\nicon = \"/etc/logo.png\"\n", want: "site.icon"},
		{name: "volume icon", content: "[site]\nicon = \"C:/logo.png\"\n", want: "site.icon"},
		{name: "backslash icon", content: "[site]\nicon = 'assets\\logo.png'\n", want: "site.icon"},
		{name: "parent icon", content: "[site]\nicon = \"../logo.png\"\n", want: "site.icon"},
		{name: "inner parent icon", content: "[site]\nicon = \"assets/../../logo.png\"\n", want: "site.icon"},
		{name: "dot segment icon", content: "[site]\nicon = \"./logo.png\"\n", want: "site.icon"},
		{name: "empty segment icon", content: "[site]\nicon = \"assets//logo.png\"\n", want: "site.icon"},
		{name: "unknown key", content: "[site]\nlogo = \"logo.png\"\n", want: "unknown setting \"site.logo\""},
		{name: "top-level title", content: "title = \"Docs\"\n", want: "unknown setting \"title\""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeConfig(t, root, test.content)
			_, err := Load(root)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Load() error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestMergePreservesSite(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "[site]\ntitle = \"Docs\"\nicon = \"logo.svg\"\n")
	configuration, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	port := 5000
	merged, err := Merge(configuration, Overrides{Port: &port, Exclude: []string{"*.tmp"}})
	if err != nil {
		t.Fatal(err)
	}
	if merged.Site != (Site{Title: "Docs", Icon: "logo.svg"}) {
		t.Fatalf("merged Site = %+v", merged.Site)
	}
	defaults, err := Merge(Default(), Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if defaults.Site != (Site{Title: "Mavis"}) {
		t.Fatalf("default Site = %+v", defaults.Site)
	}
}
