package repository

import (
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

type FilterMahasiswa struct {
	Cari       string
	Angkatan   int
	Urut       string
	Arah       string
	Halaman    int
	PerHalaman int
}

func Ambil(filter FilterMahasiswa) ([]model.Mahasiswa, int64, error) {
	var daftar []model.Mahasiswa
	var total int64

	kueri := config.DB.Model(&model.Mahasiswa{})

	if filter.Cari != "" {
		pola := "%" + filter.Cari + "%"
		kueri = kueri.Where("nama LIKE ? OR nim LIKE ?", pola, pola)
	}

	if filter.Angkatan > 0 {
		kueri = kueri.Where("angkatan = ?", filter.Angkatan)
	}

	err := kueri.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Daftar putih kolom agar nilai dari klien tidak masuk mentah ke SQL.
	kolom := "nama"
	if filter.Urut == "ipk" || filter.Urut == "angkatan" || filter.Urut == "nim" {
		kolom = filter.Urut
	}

	arah := "ASC"
	if filter.Arah == "desc" {
		arah = "DESC"
	}

	lompat := (filter.Halaman - 1) * filter.PerHalaman

	err = kueri.Preload("ProgramStudi").
		Order(kolom + " " + arah).
		Limit(filter.PerHalaman).
		Offset(lompat).
		Find(&daftar).Error
	if err != nil {
		return nil, 0, err
	}

	return daftar, total, nil
}

func AmbilPerId(id uint) (model.Mahasiswa, error) {
	var mahasiswa model.Mahasiswa
	err := config.DB.Preload("ProgramStudi").First(&mahasiswa, id).Error
	return mahasiswa, err
}

func AmbilPerNim(nim string) (model.Mahasiswa, error) {
	var mahasiswa model.Mahasiswa
	err := config.DB.Preload("ProgramStudi").Where("nim = ?", nim).First(&mahasiswa).Error
	return mahasiswa, err
}

func Simpan(mahasiswa *model.Mahasiswa) error {
	return config.DB.Create(mahasiswa).Error
}

// Perbarui memakai Omit("ProgramStudi") karena objek relasi hasil Preload
// dapat menimpa ProgramStudiID dengan nilai lama bila ikut disimpan.
func Perbarui(mahasiswa *model.Mahasiswa) error {
	return config.DB.Omit("ProgramStudi").Save(mahasiswa).Error
}

// Hapus adalah soft delete karena model memiliki gorm.DeletedAt.
func Hapus(mahasiswa *model.Mahasiswa) error {
	return config.DB.Delete(mahasiswa).Error
}

func AmbilTerhapusPerId(id uint) (model.Mahasiswa, error) {
	var mahasiswa model.Mahasiswa
	err := config.DB.Unscoped().
		Where("id = ? AND deleted_at IS NOT NULL", id).
		First(&mahasiswa).Error
	return mahasiswa, err
}

func Pulihkan(mahasiswa *model.Mahasiswa) error {
	return config.DB.Unscoped().Model(mahasiswa).Update("deleted_at", nil).Error
}
