package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func ambilId(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return 0, fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
	}

	return uint(id), nil
}

// galatCari mengubah galat GORM menjadi galat HTTP yang sesuai.
func galatCari(err error, pesanTidakAda string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, pesanTidakAda)
	}

	return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data")
}
