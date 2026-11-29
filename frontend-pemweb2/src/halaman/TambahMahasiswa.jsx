import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { simpanMahasiswa } from '../api/layananMahasiswa'
import { adaptor } from '../api/adaptor'

const nilaiAwal = {
  program_studi_id: 1,
  nim: '',
  nama: '',
  email: '',
  angkatan: 2025,
  ipk: 0,
}

export default function TambahMahasiswa() {
  const [form, setForm] = useState(nilaiAwal)
  const [galatField, setGalatField] = useState({})
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  function ubah(nama, nilai) {
    setForm({ ...form, [nama]: nilai })
  }

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()
    setGalatField({})
    setPesanGalat('')
    setSedangMemuat(true)

    try {
      await simpanMahasiswa({
        ...form,
        program_studi_id: Number(form.program_studi_id),
        angkatan: Number(form.angkatan),
        ipk: Number(form.ipk),
      })
      navigasi('/mahasiswa')
    } catch (galat) {
      if (galat.response && galat.response.status === 422) {
        setGalatField(adaptor.galatValidasi(galat.response.data))
        setPesanGalat(galat.response.data.pesan || 'Data tidak valid')
      } else if (galat.response && galat.response.status === 403) {
        setPesanGalat('Anda tidak berwenang menambah data. Gunakan akun admin atau dosen.')
      } else if (galat.response) {
        setPesanGalat('Gagal menyimpan data')
      } else {
        setPesanGalat('Tidak dapat menghubungi server')
      }
    } finally {
      setSedangMemuat(false)
    }
  }

  function baris(nama, label, tipe = 'text') {
    return (
      <div style={{ marginBottom: 12 }}>
        <label htmlFor={nama}>{label}</label>
        <br />
        <input
          id={nama}
          type={tipe}
          step={nama === 'ipk' ? '0.01' : undefined}
          value={form[nama]}
          onChange={(peristiwa) => ubah(nama, peristiwa.target.value)}
        />
        {galatField[nama] && <div style={{ color: 'crimson' }}>{galatField[nama]}</div>}
      </div>
    )
  }

  return (
    <div style={{ maxWidth: 420, margin: '40px auto' }}>
      <h1>Tambah Mahasiswa</h1>
      <p>Backend aktif: <strong>{adaptor.nama}</strong></p>
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}

      <form onSubmit={tanganiKirim}>
        {baris('program_studi_id', 'ID Program Studi', 'number')}
        {baris('nim', 'NIM')}
        {baris('nama', 'Nama')}
        {baris('email', 'Email')}
        {baris('angkatan', 'Angkatan', 'number')}
        {baris('ipk', 'IPK', 'number')}
        <button type="submit" disabled={sedangMemuat}>
          {sedangMemuat ? 'Menyimpan' : 'Simpan'}
        </button>{' '}
        <Link to="/mahasiswa">Batal</Link>
      </form>
    </div>
  )
}
