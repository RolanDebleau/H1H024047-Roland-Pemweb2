package handler

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/model"
)

func DaftarMahasiswa(c fiber.Ctx) error {
	angkatan := c.Query("angkatan", "")
	urut := c.Query("urut", "")
	arah := c.Query("arah", "asc")

	hasil := []model.Mahasiswa{}

	if angkatan == "" {
		hasil = append(hasil, model.Daftar...)
	} else {
		nilaiAngkatan, err := strconv.Atoi(angkatan)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Parameter angkatan harus berupa angka")
		}

		for i := 0; i < len(model.Daftar); i++ {
			if model.Daftar[i].Angkatan == nilaiAngkatan {
				hasil = append(hasil, model.Daftar[i])
			}
		}
	}

	if urut != "" {
		if urut != "nama" && urut != "ipk" {
			return fiber.NewError(fiber.StatusBadRequest, "Parameter urut harus bernilai nama atau ipk")
		}

		if arah != "asc" && arah != "desc" {
			return fiber.NewError(fiber.StatusBadRequest, "Parameter arah harus bernilai asc atau desc")
		}

		menurun := arah == "desc"

		sort.SliceStable(hasil, func(i, j int) bool {
			if urut == "nama" {
				a := strings.ToLower(hasil[i].Nama)
				b := strings.ToLower(hasil[j].Nama)

				if menurun {
					return a > b
				}

				return a < b
			}

			if menurun {
				return hasil[i].Ipk > hasil[j].Ipk
			}

			return hasil[i].Ipk < hasil[j].Ipk
		})
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   hasil,
	})
}

func DetailMahasiswa(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
	}

	for i := 0; i < len(model.Daftar); i++ {
		if model.Daftar[i].ID == id {
			return c.JSON(fiber.Map{
				"sukses": true,
				"data":   model.Daftar[i],
			})
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
}

// DetailMahasiswaNim mencari mahasiswa berdasarkan NIM (Tugas 1).
func DetailMahasiswaNim(c fiber.Ctx) error {
	nim := strings.ToUpper(c.Params("nim"))

	for i := 0; i < len(model.Daftar); i++ {
		if strings.ToUpper(model.Daftar[i].Nim) == nim {
			return c.JSON(fiber.Map{
				"sukses": true,
				"data":   model.Daftar[i],
			})
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "Mahasiswa dengan NIM tersebut tidak ditemukan")
}
