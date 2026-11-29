package web

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thorstenkramm/mavis/internal/config"
	"github.com/thorstenkramm/mavis/internal/content"
)

const (
	siteIconPath    = "/_mavis/site-icon"
	maxSiteIconSize = 1 << 20
)

// Site is the identity shown in the top bar and the browser tab. A nil Icon
// selects the built-in mark.
type Site struct {
	Title string
	Icon  *SiteIcon
}

// SiteIcon is a validated image held in memory for one serving session.
type SiteIcon struct {
	contentType string
	data        []byte
	loaded      time.Time
}

// siteModel is the identity as the page template needs it.
type siteModel struct {
	Title    string
	IconURL  string
	IconType string
}

// LoadSite reads the configured icon once. The icon is configuration rather
// than content, so hidden-file and exclusion rules do not apply to it; it
// must still be a supported image inside the served root.
func LoadSite(root string, configured config.Site) (Site, error) {
	site := Site{Title: configured.Title}
	if configured.Icon == "" {
		return site, nil
	}
	icon, err := loadSiteIcon(root, configured.Icon)
	if err != nil {
		return Site{}, err
	}
	site.Icon = icon
	return site, nil
}

func loadSiteIcon(root, relative string) (icon *SiteIcon, err error) {
	fail := func(reason string) (*SiteIcon, error) {
		return nil, fmt.Errorf("site.icon %q %s", relative, reason)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fail("cannot be read: the served root cannot be resolved")
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(resolvedRoot, filepath.FromSlash(relative)))
	if errors.Is(err, fs.ErrNotExist) {
		return fail("does not exist")
	}
	if err != nil {
		return fail("cannot be read")
	}
	target, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil || filepath.IsAbs(target) || target == ".." || strings.HasPrefix(target, ".."+string(filepath.Separator)) {
		return fail("is outside the served root")
	}
	// A blocking open on a named pipe may never return to the descriptor check.
	before, err := os.Stat(resolved)
	if err != nil {
		return fail("cannot be read")
	}
	if !before.Mode().IsRegular() {
		return fail("is not a regular file")
	}
	file, err := os.Open(resolved)
	if err != nil {
		return fail("cannot be read")
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			icon, err = fail("cannot be read")
		}
	}()
	info, err := file.Stat()
	if err != nil {
		return fail("cannot be read")
	}
	if !info.Mode().IsRegular() {
		return fail("is not a regular file")
	}
	if private, statErr := os.Stat(filepath.Join(resolvedRoot, config.FileName)); statErr == nil && os.SameFile(private, info) {
		return fail("must not be the configuration file")
	}
	if info.Size() > maxSiteIconSize {
		return fail("is larger than 1 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSiteIconSize+1))
	if err != nil {
		return fail("cannot be read")
	}
	if len(data) > maxSiteIconSize {
		return fail("is larger than 1 MiB")
	}
	contentType := siteIconContentType(relative, data)
	if contentType == "" {
		return fail("is not an SVG, PNG, JPEG, GIF, WebP or ICO image")
	}
	return &SiteIcon{contentType: contentType, data: data, loaded: time.Now().Truncate(time.Second)}, nil
}

func (site Site) model() siteModel {
	model := siteModel{Title: site.Title}
	if model.Title == "" {
		model.Title = config.DefaultSiteTitle
	}
	if site.Icon != nil {
		model.IconURL = siteIconPath
		model.IconType = site.Icon.contentType
	}
	return model
}

func (handler *webHandler) serveSiteIcon(writer http.ResponseWriter, request *http.Request) {
	icon := handler.site.Icon
	if icon == nil {
		writer.Header().Set("Cache-Control", "no-store")
		http.Error(writer, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	// The image appears on every page, so browsers may keep it but must
	// revalidate; a restart with another icon changes the modification time.
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Content-Security-Policy", content.RawContentPolicy)
	writer.Header().Set("Content-Type", icon.contentType)
	http.ServeContent(writer, request, "", icon.loaded, bytes.NewReader(icon.data))
}
