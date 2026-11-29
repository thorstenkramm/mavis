package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thorstenkramm/mavis/internal/config"
)

func TestServeRejectsUnusableSiteIconBeforeListening(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "logo.png"), []byte("not an image\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, icon := range []string{"missing.png", "logo.png"} {
		configuration := config.Default()
		configuration.Server.Port = availablePort(t)
		configuration.Site.Icon = icon
		var stdout, stderr bytes.Buffer
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := Serve(ctx, root, configuration, &stdout, &stderr)
		cancel()
		if err == nil || !strings.Contains(err.Error(), "site.icon") || !strings.Contains(err.Error(), config.FileName) {
			t.Fatalf("Serve() with icon %q error = %v, want a site.icon diagnostic", icon, err)
		}
		if stdout.Len() != 0 {
			t.Fatalf("Serve() announced a listener: %q", stdout.String())
		}
	}
}

func TestServeUsesConfiguredSiteIdentity(t *testing.T) {
	root := t.TempDir()
	png, err := os.ReadFile("../web/testdata/site-icons/pixel.png")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"README.md": []byte("# Welcome\n"), ".branding/logo.png": png} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	port := availablePort(t)
	configuration := config.Default()
	configuration.Server.Port = port
	configuration.Site = config.Site{Title: "ISMS Handbook", Icon: ".branding/logo.png"}
	ctx, cancel := context.WithCancel(context.Background())
	serveErrors := make(chan error, 1)
	var stdout, stderr bytes.Buffer
	go func() {
		serveErrors <- Serve(ctx, root, configuration, &stdout, &stderr)
	}()
	waitForTCP(t, port)

	fetch := func(path string) (int, string, string) {
		response, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d%s", port, path)) //nolint:bodyclose // Closed below.
		if err != nil {
			t.Errorf("GET %s error = %v", path, err)
			return 0, "", ""
		}
		body, readErr := io.ReadAll(response.Body)
		if closeErr := response.Body.Close(); readErr != nil || closeErr != nil {
			t.Errorf("read %s: read = %v, close = %v", path, readErr, closeErr)
		}
		return response.StatusCode, response.Header.Get("Content-Type"), string(body)
	}
	pageStatus, _, page := fetch("/")
	iconStatus, iconType, icon := fetch("/_mavis/site-icon")
	hiddenStatus, _, _ := fetch("/.branding/logo.png")
	cancel()
	select {
	case err := <-serveErrors:
		if err != nil {
			t.Fatalf("Serve() shutdown error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve() did not stop")
	}

	if pageStatus != http.StatusOK || !strings.Contains(page, "<title>Welcome · ISMS Handbook</title>") ||
		!strings.Contains(page, `<img class="brand-mark" src="/_mavis/site-icon" alt="">`) {
		t.Fatalf("page = %d %s", pageStatus, page)
	}
	if iconStatus != http.StatusOK || iconType != "image/png" || icon != string(png) {
		t.Fatalf("icon = %d %q %q", iconStatus, iconType, icon)
	}
	if hiddenStatus != http.StatusNotFound {
		t.Fatalf("hidden icon content URL = %d, want 404", hiddenStatus)
	}
}
