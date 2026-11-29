package middleware_test

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/middleware"
)

const rahasiaUji = "rahasia-uji-middleware"

func appUji(t *testing.T) *fiber.App {
	t.Helper()
	t.Setenv("JWT_SECRET", rahasiaUji)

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

	ok := func(c fiber.Ctx) error { return c.SendString("ok") }

	app.Get("/lindung", middleware.Autentikasi(), ok)
	// Middleware peran ditulis sebelum handler, sama seperti pada router asli.
	app.Get("/admin", middleware.Autentikasi(), middleware.HanyaPeran("admin"), ok)

	return app
}

func panggil(t *testing.T, app *fiber.App, alamat string, header string) int {
	t.Helper()

	permintaan := httptest.NewRequest("GET", alamat, nil)
	if header != "" {
		permintaan.Header.Set("Authorization", header)
	}

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	return respons.StatusCode
}

func TestTanpaHeaderDitolak(t *testing.T) {
	if kode := panggil(t, appUji(t), "/lindung", ""); kode != 401 {
		t.Fatalf("diharapkan 401, didapat %d", kode)
	}
}

func TestFormatHeaderSalahDitolak(t *testing.T) {
	if kode := panggil(t, appUji(t), "/lindung", "Token abc"); kode != 401 {
		t.Fatalf("diharapkan 401, didapat %d", kode)
	}
}

func TestTokenPalsuDitolak(t *testing.T) {
	if kode := panggil(t, appUji(t), "/lindung", "Bearer palsu.palsu.palsu"); kode != 401 {
		t.Fatalf("diharapkan 401, didapat %d", kode)
	}
}

func TestTokenValidDiterima(t *testing.T) {
	token, _ := auth.TerbitkanToken(1, "mahasiswa", rahasiaUji, 5)

	if kode := panggil(t, appUji(t), "/lindung", "Bearer "+token); kode != 200 {
		t.Fatalf("diharapkan 200, didapat %d", kode)
	}
}

func TestPeranMahasiswaDitolakDiRuteAdmin(t *testing.T) {
	token, _ := auth.TerbitkanToken(1, "mahasiswa", rahasiaUji, 5)

	if kode := panggil(t, appUji(t), "/admin", "Bearer "+token); kode != 403 {
		t.Fatalf("diharapkan 403, didapat %d", kode)
	}
}

func TestPeranAdminDiterimaDiRuteAdmin(t *testing.T) {
	token, _ := auth.TerbitkanToken(1, "admin", rahasiaUji, 5)

	if kode := panggil(t, appUji(t), "/admin", "Bearer "+token); kode != 200 {
		t.Fatalf("diharapkan 200, didapat %d", kode)
	}
}

func TestTokenDicabutDitolak(t *testing.T) {
	token, _ := auth.TerbitkanToken(1, "admin", rahasiaUji, 5)

	asli := middleware.SudahDicabut
	middleware.SudahDicabut = func(jti string) bool { return true }
	defer func() { middleware.SudahDicabut = asli }()

	if kode := panggil(t, appUji(t), "/lindung", "Bearer "+token); kode != 401 {
		t.Fatalf("diharapkan 401, didapat %d", kode)
	}
}
