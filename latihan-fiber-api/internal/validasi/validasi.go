package validasi

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Tugas 2: NIM diawali huruf H lalu angka. Pola ini juga menerima NIM nyata
// seperti H1A125001 dan H1H024047 (angka, satu huruf, lalu angka).
var polaNim = regexp.MustCompile(`^H[0-9][A-Z]?[0-9]+$`)

var pemeriksa = buatPemeriksa()

type PesanGalat struct {
	Field string `json:"field"`
	Pesan string `json:"pesan"`
}

func buatPemeriksa() *validator.Validate {
	v := validator.New()

	// Nama field pada galat memakai nama JSON (nim, kata_sandi), bukan nama struct.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		nama := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if nama == "" || nama == "-" {
			return f.Name
		}

		return nama
	})

	v.RegisterValidation("nimh", func(fl validator.FieldLevel) bool {
		return polaNim.MatchString(fl.Field().String())
	})

	return v
}

func Periksa(data any) []PesanGalat {
	err := pemeriksa.Struct(data)
	if err == nil {
		return nil
	}

	daftar := []PesanGalat{}

	galatValidasi, ok := err.(validator.ValidationErrors)
	if ok == false {
		return []PesanGalat{{Field: "-", Pesan: err.Error()}}
	}

	for _, item := range galatValidasi {
		daftar = append(daftar, PesanGalat{
			Field: item.Field(),
			Pesan: susunPesan(item),
		})
	}

	return daftar
}

func susunPesan(item validator.FieldError) string {
	switch item.Tag() {
	case "required":
		return "Field ini wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		return "Nilai minimal adalah " + item.Param()
	case "max":
		return "Nilai maksimal adalah " + item.Param()
	case "gte":
		return "Nilai tidak boleh kurang dari " + item.Param()
	case "lte":
		return "Nilai tidak boleh lebih dari " + item.Param()
	case "nimh":
		return "NIM harus diawali huruf H lalu angka, contoh H1A125001"
	default:
		return "Nilai tidak memenuhi aturan " + item.Tag()
	}
}
