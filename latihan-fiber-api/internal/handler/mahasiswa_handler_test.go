package handler_test

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

// Tes pada berkas ini tidak membutuhkan basis data: seluruhnya menguji
// jalur yang berhenti sebelum repository dipanggil.

func buatApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			kode := fiber.StatusInternalServerError

			var galat *fiber.Error
			if errors.As(err, &galat) {
				kode = galat.Code
			}

			return c.Status(kode).JSON(fiber.Map{"sukses": false, "pesan": err.Error()})
		},
	})

	api := app.Group("/api")
	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"sukses": true, "pesan": "API Fiber aktif"})
	})
	api.Post("/mahasiswa", handler.BuatMahasiswa)
	api.Get("/mahasiswa/:id", handler.DetailMahasiswa)
	api.Put("/mahasiswa/:id", handler.PerbaruiMahasiswa)
	api.Delete("/mahasiswa/:id", handler.HapusMahasiswa)
	api.Patch("/mahasiswa/:id/pulihkan", handler.PulihkanMahasiswa)
	api.Get("/matakuliah/:id", handler.DetailMatakuliah)

	return app
}

func kirim(t *testing.T, metode string, alamat string, isi string) (int, string) {
	t.Helper()

	permintaan := httptest.NewRequest(metode, alamat, strings.NewReader(isi))
	permintaan.Header.Set("Content-Type", "application/json")

	respons, err := buatApp().Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	badan, _ := io.ReadAll(respons.Body)

	return respons.StatusCode, string(badan)
}

func TestStatusEndpoint(t *testing.T) {
	kode, isi := kirim(t, "GET", "/api/status", "")

	if kode != 200 {
		t.Fatalf("status diharapkan 200, didapat %d", kode)
	}

	if !strings.Contains(isi, `"sukses":true`) {
		t.Fatalf("isi respons tidak sesuai: %s", isi)
	}
}

func TestDetailMahasiswaIdBukanAngka(t *testing.T) {
	kode, isi := kirim(t, "GET", "/api/mahasiswa/abc", "")

	if kode != 400 {
		t.Fatalf("status diharapkan 400, didapat %d", kode)
	}

	if !strings.Contains(isi, `"sukses":false`) {
		t.Fatalf("isi respons tidak sesuai: %s", isi)
	}
}

func TestPerbaruiMahasiswaIdBukanAngka(t *testing.T) {
	kode, _ := kirim(t, "PUT", "/api/mahasiswa/abc", `{"ipk":3.5}`)

	if kode != 400 {
		t.Fatalf("status diharapkan 400, didapat %d", kode)
	}
}

func TestHapusMahasiswaIdBukanAngka(t *testing.T) {
	kode, _ := kirim(t, "DELETE", "/api/mahasiswa/xyz", "")

	if kode != 400 {
		t.Fatalf("status diharapkan 400, didapat %d", kode)
	}
}

func TestPulihkanMahasiswaIdBukanAngka(t *testing.T) {
	kode, _ := kirim(t, "PATCH", "/api/mahasiswa/xyz/pulihkan", "")

	if kode != 400 {
		t.Fatalf("status diharapkan 400, didapat %d", kode)
	}
}

func TestBuatMahasiswaBodyBukanJson(t *testing.T) {
	kode, _ := kirim(t, "POST", "/api/mahasiswa", "ini bukan json")

	if kode != 400 {
		t.Fatalf("status diharapkan 400, didapat %d", kode)
	}
}

func TestDetailMatakuliahIdBukanAngka(t *testing.T) {
	kode, _ := kirim(t, "GET", "/api/matakuliah/abc", "")

	if kode != 400 {
		t.Fatalf("status diharapkan 400, didapat %d", kode)
	}
}
