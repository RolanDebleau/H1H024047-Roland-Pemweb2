package validasi

import "testing"

type contoh struct {
	Nim   string `json:"nim" validate:"required,nimh"`
	Email string `json:"email" validate:"required,email"`
}

func TestPeriksaDataValid(t *testing.T) {
	galat := Periksa(contoh{Nim: "H1A125001", Email: "a@example.com"})

	if galat != nil {
		t.Fatalf("tidak boleh ada galat, didapat %v", galat)
	}
}

func TestPeriksaNimKustom(t *testing.T) {
	kasus := map[string]bool{
		"H1A125001": true,
		"H1H024047": true,
		"H12345":    true,
		"X1A125001": false,
		"HABC":      false,
		"h1a125001": false,
	}

	for nim, diharapkanValid := range kasus {
		galat := Periksa(contoh{Nim: nim, Email: "a@example.com"})
		valid := galat == nil

		if valid != diharapkanValid {
			t.Errorf("NIM %s: valid=%v, diharapkan %v", nim, valid, diharapkanValid)
		}
	}
}

func TestPeriksaNamaFieldMemakaiJson(t *testing.T) {
	galat := Periksa(contoh{Nim: "H1A125001", Email: "bukan-email"})

	if len(galat) != 1 || galat[0].Field != "email" {
		t.Fatalf("galat harus pada field 'email', didapat %v", galat)
	}
}
