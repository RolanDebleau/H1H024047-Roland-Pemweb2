// Tugas 3: satu pengaturan (VITE_BACKEND) memilih backend. Perbedaan kontrak API
// dikumpulkan di sini sehingga halaman React tidak perlu tahu backend yang dipakai.

export const BACKEND = import.meta.env.VITE_BACKEND === 'fiber' ? 'fiber' : 'laravel'

const alamat = {
  laravel: import.meta.env.VITE_API_LARAVEL,
  fiber: import.meta.env.VITE_API_FIBER,
}

export const BASE_URL = alamat[BACKEND]

const laravel = {
  nama: 'Laravel',
  badanLogin: (email, kataSandi) => ({ email, password: kataSandi }),
  parameterDaftar: ({ halaman, cari, perHalaman }) => ({
    page: halaman,
    cari,
    per_halaman: perHalaman,
  }),
  meta: (m) => ({ halaman: m.current_page, totalHalaman: m.last_page, total: m.total }),
  // Laravel: galat = { nim: ["pesan", ...] }
  galatValidasi: (data) => {
    const hasil = {}
    if (data && data.galat && !Array.isArray(data.galat)) {
      Object.entries(data.galat).forEach(([field, pesan]) => {
        hasil[field] = Array.isArray(pesan) ? pesan[0] : pesan
      })
    }
    return hasil
  },
}

const fiber = {
  nama: 'Fiber',
  badanLogin: (email, kataSandi) => ({ email, kata_sandi: kataSandi }),
  parameterDaftar: ({ halaman, cari, perHalaman }) => ({
    halaman,
    cari,
    per_halaman: perHalaman,
  }),
  meta: (m) => ({ halaman: m.halaman, totalHalaman: m.total_halaman, total: m.total }),
  // Fiber: galat = [{ field: "nim", pesan: "..." }]
  galatValidasi: (data) => {
    const hasil = {}
    if (data && Array.isArray(data.galat)) {
      data.galat.forEach((g) => {
        hasil[g.field] = g.pesan
      })
    }
    return hasil
  },
}

export const adaptor = BACKEND === 'fiber' ? fiber : laravel
