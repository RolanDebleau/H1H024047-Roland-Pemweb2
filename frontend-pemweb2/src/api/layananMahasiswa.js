import klien from './klien'
import { adaptor } from './adaptor'

// Mengembalikan { daftar, meta: { halaman, totalHalaman, total } }
export async function ambilDaftarMahasiswa(parameter) {
  const respons = await klien.get('/mahasiswa', {
    params: adaptor.parameterDaftar(parameter),
  })

  return {
    daftar: respons.data.data,
    meta: adaptor.meta(respons.data.meta),
  }
}

export async function ambilDetailMahasiswa(id) {
  const respons = await klien.get(`/mahasiswa/${id}`)
  return respons.data
}

export async function simpanMahasiswa(data) {
  const respons = await klien.post('/mahasiswa', data)
  return respons.data
}

export async function hapusMahasiswa(id) {
  const respons = await klien.delete(`/mahasiswa/${id}`)
  return respons.data
}
