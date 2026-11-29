//go:build linux || darwin

package web

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSiteIconRejectsPipeBeforeOpen(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "logo"), 0600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := loadSiteIcon(root, "logo"); done <- err }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Fatalf("unexpected FIFO result: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("validating a site icon waited for a pipe writer")
	}
}
