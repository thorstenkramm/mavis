package web

import (
	"bytes"
	_ "embed"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/thorstenkramm/mavis/internal/config"
	"github.com/thorstenkramm/mavis/internal/content"
	"github.com/thorstenkramm/mavis/internal/render"
)

var (
	//go:embed testdata/site-icons/pixel.png
	pngIcon []byte
	//go:embed testdata/site-icons/pixel.jpeg
	jpegIcon []byte
	//go:embed testdata/site-icons/pixel.gif
	gifIcon []byte
	//go:embed testdata/site-icons/pixel.webp
	webpIcon []byte
	//go:embed testdata/site-icons/animated.webp
	animatedWebP []byte
	//go:embed testdata/site-icons/pixel.ico
	icoIcon []byte
	svgIcon = []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><path d="M0 0h1v1z"/></svg>`)
)

// newSiteHandler builds a handler the way the server does for a configuration.
func newSiteHandler(t *testing.T, root string, configuration config.Config) http.Handler {
	t.Helper()
	resolver, err := content.NewResolver(root, configuration)
	if err != nil {
		t.Fatal(err)
	}
	site, err := LoadSite(resolver.Root(), configuration.Site)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandlerWithExporter(resolver, render.NewRenderer(), nil, nil, config.EditTemplate{}, site)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func siteConfiguration(title, icon string) config.Config {
	configuration := config.Default()
	if title != "" {
		configuration.Site.Title = title
	}
	configuration.Site.Icon = icon
	return configuration
}

func TestSiteIconTypesAndHeaders(t *testing.T) {
	tests := []struct {
		name        string
		data        []byte
		contentType string
	}{
		{name: "logo.png", data: pngIcon, contentType: "image/png"},
		{name: "logo.jpg", data: jpegIcon, contentType: "image/jpeg"},
		{name: "logo.gif", data: gifIcon, contentType: "image/gif"},
		{name: "logo.webp", data: webpIcon, contentType: "image/webp"},
		{name: "animated.webp", data: animatedWebP, contentType: "image/webp"},
		{name: "favicon.ico", data: icoIcon, contentType: "image/x-icon"},
		{name: "logo.svg", data: svgIcon, contentType: "image/svg+xml"},
		{name: "LOGO.SVG", data: svgIcon, contentType: "image/svg+xml"},
		{name: "detected-not-named.dat", data: pngIcon, contentType: "image/png"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeWebFile(t, root, "assets/"+test.name, string(test.data))
			handler := newSiteHandler(t, root, siteConfiguration("", "assets/"+test.name))

			response := requestWeb(handler, siteIconPath)
			if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), test.data) {
				t.Fatalf("icon response = %d %q", response.Code, response.Body.Bytes())
			}
			header := response.Header()
			if header.Get("Content-Type") != test.contentType || header.Get("Cache-Control") != "no-cache" || header.Get("Last-Modified") == "" {
				t.Fatalf("icon headers = %+v", header)
			}
			if header.Get("X-Content-Type-Options") != "nosniff" || header.Get("X-Frame-Options") != "DENY" ||
				header.Get("Content-Security-Policy") != content.RawContentPolicy {
				t.Fatalf("icon security headers = %+v", header)
			}

			conditional := httptest.NewRequest(http.MethodGet, siteIconPath, nil)
			conditional.Header.Set("If-Modified-Since", header.Get("Last-Modified"))
			revalidated := httptest.NewRecorder()
			handler.ServeHTTP(revalidated, conditional)
			if revalidated.Code != http.StatusNotModified || revalidated.Body.Len() != 0 {
				t.Fatalf("conditional response = %d with %d bytes", revalidated.Code, revalidated.Body.Len())
			}

			head := httptest.NewRecorder()
			handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, siteIconPath, nil))
			if head.Code != http.StatusOK || head.Body.Len() != 0 || head.Header().Get("Content-Type") != test.contentType {
				t.Fatalf("HEAD response = %d, %d bytes, %+v", head.Code, head.Body.Len(), head.Header())
			}
			post := httptest.NewRecorder()
			handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, siteIconPath, nil))
			if post.Code != http.StatusMethodNotAllowed {
				t.Fatalf("POST status = %d", post.Code)
			}
		})
	}
}

func TestInvalidSiteImages(t *testing.T) {
	for name, data := range map[string][]byte{
		"truncated.png": pngIcon[:len(pngIcon)/2], "truncated.jpeg": jpegIcon[:len(jpegIcon)/2],
		"truncated.gif": gifIcon[:len(gifIcon)/2], "truncated.webp": webpIcon[:len(webpIcon)/2],
		"truncated.ico": icoIcon[:len(icoIcon)/2], "html.svg": []byte(`<html><svg xmlns="http://www.w3.org/2000/svg"/></html>`),
		"incomplete.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path>`),
		"multiple.svg":   append(append([]byte{}, svgIcon...), svgIcon...),
	} {
		if typ := siteIconContentType(name, data); typ != "" {
			t.Errorf("accepted %s as %s", name, typ)
		}
	}
}

func TestLoadSiteRejectsUnusableIcons(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeWebFile(t, root, "large.png", string(pngIcon)+strings.Repeat("x", maxSiteIconSize))
	writeWebFile(t, root, "limit.png", string(pngIcon)+strings.Repeat("x", maxSiteIconSize-len(pngIcon)))
	writeWebFile(t, root, "text.png", "This is not an image.\n")
	writeWebFile(t, root, "page.svg", "<html><body>not a vector</body></html>")
	writeWebFile(t, root, "vector.txt", string(svgIcon))
	writeWebFile(t, root, "empty.png", "")
	writeWebFile(t, root, "folder/logo.png", string(pngIcon))
	writeWebFile(t, root, ".mavis.conf", "# <svg> is mentioned here\n")
	writeWebFile(t, outside, "logo.png", string(pngIcon))

	tests := []struct {
		name string
		icon string
		want string
	}{
		{name: "missing", icon: "missing.png", want: "does not exist"},
		{name: "directory", icon: "folder", want: "not a regular file"},
		{name: "over the limit", icon: "large.png", want: "larger than 1 MiB"},
		{name: "text named as PNG", icon: "text.png", want: "is not an SVG, PNG, JPEG, GIF, WebP or ICO image"},
		{name: "HTML named as SVG", icon: "page.svg", want: "is not an SVG"},
		{name: "SVG without its extension", icon: "vector.txt", want: "is not an SVG"},
		{name: "empty file", icon: "empty.png", want: "is not an SVG"},
		{name: "configuration file", icon: ".mavis.conf", want: "must not be the configuration file"},
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink(filepath.Join(outside, "logo.png"), filepath.Join(root, "escape.png")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(root, ".mavis.conf"), filepath.Join(root, "alias.svg")); err != nil {
			t.Fatal(err)
		}
		tests = append(tests,
			struct{ name, icon, want string }{name: "symlink leaving the root", icon: "escape.png", want: "outside the served root"},
			struct{ name, icon, want string }{name: "directory symlink leaving the root", icon: "linked/logo.png", want: "outside the served root"},
			struct{ name, icon, want string }{name: "alias of the configuration file", icon: "alias.svg", want: "must not be the configuration file"},
		)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := LoadSite(root, config.Site{Title: "Docs", Icon: test.icon})
			if err == nil || !strings.Contains(err.Error(), "site.icon") || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("LoadSite() error = %v, want site.icon and %q", err, test.want)
			}
			if strings.Contains(err.Error(), root) || strings.Contains(err.Error(), outside) {
				t.Fatalf("error exposes an absolute path: %v", err)
			}
		})
	}

	if _, err := LoadSite(root, config.Site{Icon: "limit.png"}); err != nil {
		t.Fatalf("1 MiB icon rejected: %v", err)
	}
	if _, err := LoadSite(filepath.Join(root, "absent-root"), config.Site{Icon: "limit.png"}); err == nil || !strings.Contains(err.Error(), "site.icon") {
		t.Fatalf("missing root error = %v", err)
	}
	if site, err := LoadSite(root, config.Site{Title: "Docs"}); err != nil || site.Icon != nil || site.Title != "Docs" {
		t.Fatalf("LoadSite() without icon = %+v, %v", site, err)
	}
}

func TestSiteIconInsideRootSymlinkIsAccepted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	root := t.TempDir()
	writeWebFile(t, root, "assets/logo.png", string(pngIcon))
	if err := os.Symlink(filepath.Join(root, "assets", "logo.png"), filepath.Join(root, "brand.png")); err != nil {
		t.Fatal(err)
	}
	handler := newSiteHandler(t, root, siteConfiguration("", "brand.png"))
	if response := requestWeb(handler, siteIconPath); response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), pngIcon) {
		t.Fatalf("icon response = %d", response.Code)
	}
}

func TestHiddenAndExcludedIconsPublishOnlyTheImage(t *testing.T) {
	tests := []struct {
		name    string
		icon    string
		exclude []string
	}{
		{name: "hidden folder", icon: ".branding/logo.png"},
		{name: "excluded folder", icon: "private/logo.png", exclude: []string{"private/**"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			folder := strings.TrimSuffix(test.icon, "/logo.png")
			writeWebFile(t, root, test.icon, string(pngIcon))
			writeWebFile(t, root, folder+"/notes.md", "# Brandsecret notes\n")
			writeWebFile(t, root, "README.md", "# Welcome\n")
			configuration := siteConfiguration("Docs", test.icon)
			configuration.Exclude = test.exclude
			handler := newSiteHandler(t, root, configuration)

			if response := requestWeb(handler, siteIconPath); response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), pngIcon) {
				t.Fatalf("icon response = %d", response.Code)
			}
			page := requestWeb(handler, "/").Body.String()
			if !strings.Contains(page, `<img class="brand-mark" src="/_mavis/site-icon" alt="">`) {
				t.Fatalf("page does not display the icon: %s", page)
			}
			for _, target := range []string{"/" + test.icon, "/" + test.icon + "?raw=1", "/" + folder + "/", "/" + folder + "/notes.md"} {
				if response := requestWeb(handler, target); response.Code != http.StatusNotFound {
					t.Errorf("GET %s = %d, want 404", target, response.Code)
				}
			}
			if response := requestWeb(handler, navigationPath+"?path="+folder); response.Code != http.StatusNotFound {
				t.Errorf("navigation of %s = %d, want 404", folder, response.Code)
			}
			rootNavigation := requestWeb(handler, navigationPath+"?path=").Body.String()
			search := requestWeb(handler, "/_mavis/search?q=Brandsecret").Body.String()
			for name, body := range map[string]string{"page": page, "navigation": rootNavigation, "search": search} {
				if strings.Contains(body, folder) || strings.Contains(body, "notes.md") {
					t.Errorf("%s exposes the icon's folder: %s", name, body)
				}
			}
			if !strings.Contains(search, "No results found") {
				t.Errorf("search found hidden content: %s", search)
			}
		})
	}
}

func TestSiteIconIsReadOnceAtStartup(t *testing.T) {
	root := t.TempDir()
	writeWebFile(t, root, "logo.png", string(pngIcon))
	handler := newSiteHandler(t, root, siteConfiguration("", "logo.png"))

	writeWebFile(t, root, "logo.png", string(gifIcon))
	if response := requestWeb(handler, siteIconPath); !bytes.Equal(response.Body.Bytes(), pngIcon) || response.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("icon changed after the file was replaced: %q", response.Body.Bytes())
	}
	if err := os.Remove(filepath.Join(root, "logo.png")); err != nil {
		t.Fatal(err)
	}
	if response := requestWeb(handler, siteIconPath); response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), pngIcon) {
		t.Fatalf("icon unavailable after the file was removed: %d", response.Code)
	}
}

func TestSiteIconRouteWithoutIconAndReservedName(t *testing.T) {
	root := t.TempDir()
	writeWebFile(t, root, "README.md", "# Welcome\n")
	writeWebFile(t, root, "_mavis/site-icon", "Shadowedneedle content\n")
	handler := newWebHandler(t, root, render.NewRenderer(), nil)

	response := requestWeb(handler, siteIconPath)
	if response.Code != http.StatusNotFound || response.Header().Get("Cache-Control") != "no-store" || strings.Contains(response.Body.String(), "Shadowedneedle") {
		t.Fatalf("route without an icon = %d %q", response.Code, response.Body.String())
	}
	if search := requestWeb(handler, "/_mavis/search?q=Shadowedneedle").Body.String(); !strings.Contains(search, "No results found") {
		t.Fatalf("search links to a file behind the reserved route: %s", search)
	}
	for _, url := range []string{"/_mavis/", navigationPath + "?path=_mavis"} {
		resp := requestWeb(handler, url)
		if resp.Code != http.StatusOK || strings.Contains(resp.Body.String(), siteIconPath) {
			t.Fatalf("shadowed entry listed at %s: %s", url, resp.Body.String())
		}
	}
	if err := os.Remove(filepath.Join(root, "_mavis", "site-icon")); err != nil {
		t.Fatal(err)
	}
	writeWebFile(t, root, "_mavis/site-icon/guide.md", "# Guide\n")
	for _, url := range []string{"/_mavis/", navigationPath + "?path=_mavis"} {
		if !strings.Contains(requestWeb(handler, url).Body.String(), siteIconPath+"/") {
			t.Fatalf("reachable directory missing at %s", url)
		}
	}
}

func TestSiteIdentityOnEveryPageType(t *testing.T) {
	const title = `Über <uns> & "wir"`
	const escaped = `Über &lt;uns&gt; &amp; &#34;wir&#34;`
	pages := map[string]int{
		"/guide.md":              http.StatusOK,
		"/folder/":               http.StatusOK,
		"/notes.txt":             http.StatusOK,
		"/_mavis/search?q=guide": http.StatusOK,
		"/missing.md":            http.StatusNotFound,
	}
	tests := []struct {
		name     string
		title    string
		icon     string
		want     []string
		unwanted []string
	}{
		{
			name: "title and icon", title: title, icon: "logo.svg",
			want: []string{
				`· ` + escaped + `</title>`, `<a class="brand" href="/" aria-label="` + escaped + ` home">`,
				`<img class="brand-mark" src="/_mavis/site-icon" alt=""><span class="brand-name">` + escaped + `</span>`,
				`<link rel="icon" href="/_mavis/site-icon" type="image/svg&#43;xml">`,
			},
			unwanted: []string{`<svg class="brand-mark"`, "icons/mavis.svg", "<uns>", "Mavis</span>", "· Mavis<"},
		},
		{
			name: "title only", title: title,
			want: []string{
				`· ` + escaped + `</title>`, `aria-label="` + escaped + ` home"`, `<svg class="brand-mark"`,
				`<span class="brand-name">` + escaped + `</span>`, `<link rel="icon" href="/_mavis/assets/icons/mavis.svg" type="image/svg+xml">`,
			},
			unwanted: []string{`<img class="brand-mark"`, siteIconPath, "<uns>"},
		},
		{
			name: "icon only", icon: "logo.svg",
			want: []string{
				`· Mavis</title>`, `aria-label="Mavis home"`, `<img class="brand-mark" src="/_mavis/site-icon" alt=""><span class="brand-name">Mavis</span>`,
				`<link rel="icon" href="/_mavis/site-icon" type="image/svg&#43;xml">`,
			},
			unwanted: []string{`<svg class="brand-mark"`, "icons/mavis.svg"},
		},
		{
			name: "no configuration",
			want: []string{
				`· Mavis</title>`, `<a class="brand" href="/" aria-label="Mavis home"><svg class="brand-mark"`,
				`<span class="brand-name">Mavis</span>`, `<link rel="icon" href="/_mavis/assets/icons/mavis.svg" type="image/svg+xml">`,
			},
			unwanted: []string{`<img class="brand-mark"`, siteIconPath},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeWebFile(t, root, "guide.md", "# Access policy\n")
			writeWebFile(t, root, "folder/item.txt", "item\n")
			writeWebFile(t, root, "notes.txt", "notes\n")
			writeWebFile(t, root, "logo.svg", string(svgIcon))
			handler := newSiteHandler(t, root, siteConfiguration(test.title, test.icon))
			for target, status := range pages {
				response := requestWeb(handler, target)
				body := response.Body.String()
				if response.Code != status {
					t.Fatalf("GET %s = %d, want %d", target, response.Code, status)
				}
				for _, want := range test.want {
					if !strings.Contains(body, want) {
						t.Errorf("GET %s does not contain %q:\n%s", target, want, body)
					}
				}
				for _, unwanted := range test.unwanted {
					if strings.Contains(body, unwanted) {
						t.Errorf("GET %s contains %q:\n%s", target, unwanted, body)
					}
				}
			}
		})
	}

	root := t.TempDir()
	writeWebFile(t, root, "guide.md", "# Access policy\n")
	handler := newSiteHandler(t, root, siteConfiguration("ISMS Handbook", ""))
	if body := requestWeb(handler, "/guide.md").Body.String(); !strings.Contains(body, "<title>Access policy · ISMS Handbook</title>") {
		t.Fatalf("browser title missing: %s", body)
	}
}
