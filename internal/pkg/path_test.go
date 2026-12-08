package pkg_test

import (
	"downloads-organizer/internal/pkg"
	"os"
	"path/filepath"
	"testing"
)

func TestGetDownloadPath(t *testing.T) {
	homeDir, _ := os.UserHomeDir()
	want := filepath.Join(homeDir, "Downloads")
	got := pkg.GetDownloadPath()
	if want != got {
		t.Fatalf("got %q, want %q", got, want)
	}
}
