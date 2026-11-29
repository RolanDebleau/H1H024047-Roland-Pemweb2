package auth

import "testing"

func TestTerbitkanDanPeriksaToken(t *testing.T) {
	token, err := TerbitkanToken(7, "admin", "rahasia-uji", 5)
	if err != nil {
		t.Fatal(err)
	}

	klaim, err := PeriksaToken(token, "rahasia-uji")
	if err != nil {
		t.Fatal(err)
	}

	if klaim.Subject != "7" || klaim.Peran != "admin" || klaim.ID == "" {
		t.Fatalf("klaim tidak sesuai: %+v", klaim)
	}
}

func TestTokenRahasiaSalahDitolak(t *testing.T) {
	token, _ := TerbitkanToken(1, "mahasiswa", "rahasia-uji", 5)

	_, err := PeriksaToken(token, "rahasia-lain")
	if err == nil {
		t.Fatal("token dengan rahasia berbeda harus ditolak")
	}
}

func TestTokenKedaluwarsaDitolak(t *testing.T) {
	token, _ := TerbitkanToken(1, "mahasiswa", "rahasia-uji", -1)

	_, err := PeriksaToken(token, "rahasia-uji")
	if err == nil {
		t.Fatal("token kedaluwarsa harus ditolak")
	}
}

func TestJtiSetiapTokenBerbeda(t *testing.T) {
	a, _ := TerbitkanToken(1, "mahasiswa", "rahasia-uji", 5)
	b, _ := TerbitkanToken(1, "mahasiswa", "rahasia-uji", 5)

	ka, _ := PeriksaToken(a, "rahasia-uji")
	kb, _ := PeriksaToken(b, "rahasia-uji")

	if ka.ID == kb.ID {
		t.Fatal("jti harus unik untuk setiap token")
	}
}
