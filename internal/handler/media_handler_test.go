package handler

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository/memory"
	"landing-page-pkl/internal/service"
)

func pngContoh(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))
	img.Set(1, 1, color.RGBA{G: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png = %v", err)
	}
	return buf.Bytes()
}

func newMediaRouter(t *testing.T) (*gin.Engine, *memory.Store) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	store := memory.NewStore()
	adminSvc := service.NewAdminService(store, nil)
	posSvc := service.NewPOSService(store)
	adminHandler := NewAdminHandler(adminSvc)
	mediaHandler := NewMediaHandler(posSvc)

	user := &model.User{ID: 1, Nama: "Admin Kedai", Role: model.RoleAdmin, Aktif: true}
	withUser := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.ContextUserKey, user)
			c.Set(middleware.CSRFContextKey, "test-csrf")
			handler(c)
		}
	}

	r := gin.New()
	r.POST("/api/admin/menu/:id/image", withUser(adminHandler.UploadMenuImage))
	r.DELETE("/api/admin/menu/:id/image", withUser(adminHandler.DeleteMenuImage))
	r.GET("/media/menu/:id", mediaHandler.MenuImage)
	return r, store
}

func multipartGambar(t *testing.T, field string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, "menu.png")
	if err != nil {
		t.Fatalf("create form file = %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("tulis berkas = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer = %v", err)
	}
	return &body, writer.FormDataContentType()
}

func TestMediaMenuUploadDanAmbil(t *testing.T) {
	r, _ := newMediaRouter(t)
	data := pngContoh(t)

	body, contentType := multipartGambar(t, "gambar", data)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/menu/1/image", body)
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("upload = %d, want 200: %s", w.Code, w.Body.String())
	}

	get := httptest.NewRecorder()
	r.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/media/menu/1", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("GET media = %d, want 200", get.Code)
	}
	if ct := get.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}
	if !bytes.Equal(get.Body.Bytes(), data) {
		t.Errorf("byte gambar tidak sama dengan yang diunggah")
	}

	hapus := httptest.NewRecorder()
	r.ServeHTTP(hapus, httptest.NewRequest(http.MethodDelete, "/api/admin/menu/1/image", nil))
	if hapus.Code != http.StatusOK {
		t.Fatalf("hapus = %d, want 200: %s", hapus.Code, hapus.Body.String())
	}

	kosong := httptest.NewRecorder()
	r.ServeHTTP(kosong, httptest.NewRequest(http.MethodGet, "/media/menu/1", nil))
	if kosong.Code != http.StatusNotFound {
		t.Errorf("GET setelah hapus = %d, want 404", kosong.Code)
	}
}

func TestMediaMenuTanpaBerkas(t *testing.T) {
	r, _ := newMediaRouter(t)

	body, contentType := multipartGambar(t, "salah", pngContoh(t))
	req := httptest.NewRequest(http.MethodPost, "/api/admin/menu/1/image", body)
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("field salah = %d, want 400", w.Code)
	}

	invalid := multipartGambarDari(t, []byte("bukan gambar"))
	req2 := httptest.NewRequest(http.MethodPost, "/api/admin/menu/1/image", invalid.body)
	req2.Header.Set("Content-Type", invalid.contentType)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusBadRequest {
		t.Errorf("berkas bukan gambar = %d, want 400: %s", w2.Code, w2.Body.String())
	}
}

type multipartBody struct {
	body        *bytes.Buffer
	contentType string
}

func multipartGambarDari(t *testing.T, data []byte) multipartBody {
	t.Helper()
	body, contentType := multipartGambar(t, "gambar", data)
	return multipartBody{body: body, contentType: contentType}
}
