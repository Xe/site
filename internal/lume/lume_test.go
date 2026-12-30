package lume

import (
	"os"
	"path/filepath"
	"testing"

	"xeiaso.net/v4/internal/config"
)

// Build the checkout under test, including uncommitted config changes.
// Lume and Typst write into their source trees, so give them private copies.
func TestCanBuildSite(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"config", "lume", "resume"} {
		if err := os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join("../..", name))); err != nil {
			t.Fatal(err)
		}
	}
	c, err := config.Load(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	site := FS{repoDir: dir, conf: c, opt: &Options{
		StaticSiteDir: "lume", URL: "https://devel.xeiaso.net/", DataDir: dir,
	}}
	if err := site.build(t.Context(), "development"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, "lume", "_site", "static", "resume", "resume.pdf")); err != nil || info.Size() == 0 {
		t.Fatalf("missing or empty resume PDF: %v", err)
	}
}
