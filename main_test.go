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
		"web/templates/partials/refund_modal.html",
		"web/templates/public/index.html",
		"web/templates/auth/login.html",
		"web/templates/admin/partials.html",
		"web/templates/admin/dashboard.html",
		"web/templates/admin/menu.html",
		"web/templates/admin/staf.html",
		"web/templates/admin/laporan.html",
		"web/static/css/style.css",
		"web/static/css/pos.css",
		"web/static/js/app.js",
		"web/static/js/admin-common.js",
		"web/static/js/admin.js",
		"web/static/js/admin-menu.js",
		"web/static/js/admin-staf.js",
		"web/static/js/admin-laporan.js",
		"web/static/js/refund-modal.js",
	}

	for _, p := range paths {
		if _, err := fs.Stat(content, p); err != nil {
			t.Errorf("aset %q tidak ditemukan: %v", p, err)
		}
	}
}
