package handler

import (
	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"
)

func DaftarMatakuliah(c fiber.Ctx) error {
	daftar, err := repository.AmbilSemuaMatakuliah()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data")
	}

	return c.JSON(fiber.Map{"sukses": true, "data": daftar})
}

func DetailMatakuliah(c fiber.Ctx) error {
	id, err := ambilId(c)
	if err != nil {
		return err
	}

	mk, err := repository.AmbilMatakuliahPerId(id)
	if err != nil {
		return galatCari(err, "Matakuliah tidak ditemukan")
	}

	return c.JSON(fiber.Map{"sukses": true, "data": mk})
}

func BuatMatakuliah(c fiber.Ctx) error {
	var permintaan PermintaanMatakuliah

	err := c.Bind().Body(&permintaan)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	mk := model.Matakuliah{
		Kode: permintaan.Kode,
		Nama: permintaan.Nama,
		Sks:  permintaan.Sks,
	}

	err = repository.SimpanMatakuliah(&mk)
	if err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Gagal menyimpan data, periksa keunikan kode")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data matakuliah berhasil dibuat",
		"data":   mk,
	})
}

func PerbaruiMatakuliah(c fiber.Ctx) error {
	id, err := ambilId(c)
	if err != nil {
		return err
	}

	mk, err := repository.AmbilMatakuliahPerId(id)
	if err != nil {
		return galatCari(err, "Matakuliah tidak ditemukan")
	}

	var permintaan PermintaanMatakuliah

	err = c.Bind().Body(&permintaan)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	if permintaan.Kode != "" {
		mk.Kode = permintaan.Kode
	}

	if permintaan.Nama != "" {
		mk.Nama = permintaan.Nama
	}

	if permintaan.Sks > 0 {
		mk.Sks = permintaan.Sks
	}

	err = repository.PerbaruiMatakuliah(&mk)
	if err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Gagal memperbarui data")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data matakuliah berhasil diperbarui",
		"data":   mk,
	})
}

func HapusMatakuliah(c fiber.Ctx) error {
	id, err := ambilId(c)
	if err != nil {
		return err
	}

	mk, err := repository.AmbilMatakuliahPerId(id)
	if err != nil {
		return galatCari(err, "Matakuliah tidak ditemukan")
	}

	err = repository.HapusMatakuliah(&mk)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus data")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data matakuliah berhasil dihapus",
	})
}
