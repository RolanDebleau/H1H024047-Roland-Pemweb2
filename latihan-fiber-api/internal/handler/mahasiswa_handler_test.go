package handler_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

func buatApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			kode := fiber.StatusInternalServerError
			if galat, ok := err.(*fiber.Error); ok {
				kode = galat.Code
			}
			return c.Status(kode).JSON(fiber.Map{"sukses": false, "pesan": err.Error()})
		},
	})
	api := app.Group("/api")
	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"sukses": true, "pesan": "API Fiber aktif"})
	})
	api.Get("/mahasiswa", handler.DaftarMahasiswa)
	api.Get("/mahasiswa/:id", handler.DetailMahasiswa)
	return app
}

func ambil(t *testing.T, alamat string) (int, string) {
	t.Helper()
	respons, err := buatApp().Test(httptest.NewRequest("GET", alamat, nil))
	if err != nil {
		t.Fatal(err)
	}
	isi, _ := io.ReadAll(respons.Body)
	return respons.StatusCode, string(isi)
}

func TestStatusEndpoint(t *testing.T) {
	kode, isi := ambil(t, "/api/status")
	if kode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", kode)
	}
	if !strings.Contains(isi, `"sukses":true`) {
		t.Errorf("body tidak memuat sukses:true, diperoleh %s", isi)
	}
}

func TestDaftarMahasiswaMengembalikan200(t *testing.T) {
	kode, isi := ambil(t, "/api/mahasiswa")
	if kode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", kode)
	}
	if !strings.Contains(isi, `"data"`) {
		t.Errorf("body tidak memuat kunci data, diperoleh %s", isi)
	}
}

func TestFilterAngkatanBukanAngkaMengembalikan400(t *testing.T) {
	kode, _ := ambil(t, "/api/mahasiswa?angkatan=abc")
	if kode != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", kode)
	}
}

func TestDetailMahasiswaIdBukanAngka(t *testing.T) {
	kode, _ := ambil(t, "/api/mahasiswa/abc")
	if kode != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", kode)
	}
}

func TestDetailMahasiswaTidakDitemukan(t *testing.T) {
	kode, _ := ambil(t, "/api/mahasiswa/999")
	if kode != 404 {
		t.Errorf("status yang diharapkan 404, diperoleh %d", kode)
	}
}

func TestDetailMahasiswaDitemukan(t *testing.T) {
	kode, isi := ambil(t, "/api/mahasiswa/1")
	if kode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", kode)
	}
	if !strings.Contains(isi, "Andi Prasetyo") {
		t.Errorf("data mahasiswa id 1 tidak sesuai, diperoleh %s", isi)
	}
}
