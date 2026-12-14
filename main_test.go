package main

import (
	"io/fs"
	"testing"
)

// TestLoadFSMemuatAsetWeb memastikan template dan aset statis tetap terbaca,
// baik dari hasil embed maupun fallback folder lokal.
func TestLoadFSMemuatAsetWeb(t *testing.T) {
	content := loadFS()
	paths := []string{
		"web/templates/layouts/base.html",
		"web/templates/layouts/auth.html",
		"web/templates/partials/partials.html",
		"web/templates/public/index.html",
		"web/templates/auth/login.html",
		"web/templates/auth/staff.html",
		"web/static/css/style.css",
		"web/static/js/app.js",
	}

	for _, p := range paths {
		if _, err := fs.Stat(content, p); err != nil {
			t.Errorf("aset %q tidak ditemukan: %v", p, err)
		}
	}
}
