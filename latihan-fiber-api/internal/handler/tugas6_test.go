package handler_test

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
	"latihan-fiber-api/internal/middleware"
)

type bentukDaftar struct {
	Data []struct {
		Nama string  `json:"nama"`
		Ipk  float64 `json:"ipk"`
	} `json:"data"`
}

func appTugas6(t *testing.T) *fiber.App {
	t.Helper()
	t.Setenv("API_KEY", "kunci-uji")

	app := fiber.New()
	grup := app.Group("/api/mahasiswa", middleware.KunciApi())
	grup.Get("/", handler.DaftarMahasiswa)
	grup.Get("/nim/:nim", handler.DetailMahasiswaNim)
	grup.Get("/:id", handler.DetailMahasiswa)

	return app
}

func kirim(t *testing.T, app *fiber.App, alamat string, kunci string) (int, []byte) {
	t.Helper()

	permintaan := httptest.NewRequest("GET", alamat, nil)
	if kunci != "" {
		permintaan.Header.Set("X-Api-Key", kunci)
	}

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	isi, _ := io.ReadAll(respons.Body)

	return respons.StatusCode, isi
}

func TestKunciApiTanpaHeaderDitolak(t *testing.T) {
	kode, _ := kirim(t, appTugas6(t), "/api/mahasiswa", "")
	if kode != 401 {
		t.Errorf("status yang diharapkan 401, diperoleh %d", kode)
	}
}

func TestKunciApiSalahDitolak(t *testing.T) {
	kode, _ := kirim(t, appTugas6(t), "/api/mahasiswa", "kunci-salah")
	if kode != 401 {
		t.Errorf("status yang diharapkan 401, diperoleh %d", kode)
	}
}

func TestKunciApiBenarDiterima(t *testing.T) {
	kode, _ := kirim(t, appTugas6(t), "/api/mahasiswa", "kunci-uji")
	if kode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", kode)
	}
}

func TestCariBerdasarkanNimDitemukan(t *testing.T) {
	kode, isi := kirim(t, appTugas6(t), "/api/mahasiswa/nim/H1A123002", "kunci-uji")
	if kode != 200 {
		t.Fatalf("status yang diharapkan 200, diperoleh %d", kode)
	}

	var hasil struct {
		Data struct {
			Nama string `json:"nama"`
		} `json:"data"`
	}
	json.Unmarshal(isi, &hasil)

	if hasil.Data.Nama != "Bunga Lestari" {
		t.Errorf("nama yang diharapkan Bunga Lestari, diperoleh %s", hasil.Data.Nama)
	}
}

func TestCariBerdasarkanNimTidakDitemukan(t *testing.T) {
	kode, _ := kirim(t, appTugas6(t), "/api/mahasiswa/nim/H1A000000", "kunci-uji")
	if kode != 404 {
		t.Errorf("status yang diharapkan 404, diperoleh %d", kode)
	}
}

func TestUrutBerdasarkanIpkMenurun(t *testing.T) {
	kode, isi := kirim(t, appTugas6(t), "/api/mahasiswa?urut=ipk&arah=desc", "kunci-uji")
	if kode != 200 {
		t.Fatalf("status yang diharapkan 200, diperoleh %d", kode)
	}

	var hasil bentukDaftar
	json.Unmarshal(isi, &hasil)

	if len(hasil.Data) == 0 || hasil.Data[0].Nama != "Bunga Lestari" {
		t.Errorf("urutan ipk menurun tidak sesuai: %s", string(isi))
	}
}

func TestUrutBerdasarkanNamaMenaik(t *testing.T) {
	_, isi := kirim(t, appTugas6(t), "/api/mahasiswa?urut=nama", "kunci-uji")

	var hasil bentukDaftar
	json.Unmarshal(isi, &hasil)

	if len(hasil.Data) == 0 || hasil.Data[0].Nama != "Andi Prasetyo" {
		t.Errorf("urutan nama menaik tidak sesuai: %s", string(isi))
	}
}

func TestUrutDenganNilaiTidakValidMengembalikan400(t *testing.T) {
	kode, _ := kirim(t, appTugas6(t), "/api/mahasiswa?urut=email", "kunci-uji")
	if kode != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", kode)
	}
}
