import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ambilDaftarMahasiswa, hapusMahasiswa } from '../api/layananMahasiswa'
import { logout } from '../api/layananAuth'
import { adaptor } from '../api/adaptor'

export default function DaftarMahasiswa() {
  const [daftar, setDaftar] = useState([])
  const [meta, setMeta] = useState(null)
  const [halaman, setHalaman] = useState(1)
  const [cari, setCari] = useState('')
  const [muatUlang, setMuatUlang] = useState(0)
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [pesanGalat, setPesanGalat] = useState('')
  const [pesanInfo, setPesanInfo] = useState('')
  const navigasi = useNavigate()

  useEffect(() => {
    let dibatalkan = false

    async function muatData() {
      setSedangMemuat(true)
      setPesanGalat('')

      try {
        const hasil = await ambilDaftarMahasiswa({ halaman, cari, perHalaman: 10 })

        if (dibatalkan === false) {
          setDaftar(hasil.daftar)
          setMeta(hasil.meta)
        }
      } catch (galat) {
        if (dibatalkan === false) {
          setPesanGalat('Gagal memuat data mahasiswa')
        }
      } finally {
        if (dibatalkan === false) {
          setSedangMemuat(false)
        }
      }
    }

    // Debounce 400 ms agar tidak mengirim permintaan pada setiap ketukan tombol
    const penunda = setTimeout(muatData, 400)

    return () => {
      dibatalkan = true
      clearTimeout(penunda)
    }
  }, [halaman, cari, muatUlang])

  async function tanganiHapus(mahasiswa) {
    const yakin = window.confirm(`Hapus ${mahasiswa.nama} (${mahasiswa.nim})?`)
    if (yakin === false) {
      return
    }

    setPesanGalat('')
    setPesanInfo('')

    try {
      await hapusMahasiswa(mahasiswa.id)
      setPesanInfo('Data berhasil dihapus')
      // Jika halaman ini tinggal satu baris, mundur satu halaman
      if (daftar.length === 1 && halaman > 1) {
        setHalaman(halaman - 1)
      } else {
        setMuatUlang(muatUlang + 1)
      }
    } catch (galat) {
      if (galat.response && galat.response.status === 403) {
        setPesanGalat('Anda tidak berwenang menghapus data ini')
      } else {
        setPesanGalat('Gagal menghapus data')
      }
    }
  }

  async function tanganiLogout() {
    try {
      await logout()
    } catch (galat) {
      // Token tetap dibuang di klien walaupun server gagal dihubungi
    }
    sessionStorage.removeItem('token')
    navigasi('/login')
  }

  return (
    <div style={{ maxWidth: 900, margin: '40px auto' }}>
      <h1>Daftar Mahasiswa</h1>
      <p>
        Backend aktif: <strong>{adaptor.nama}</strong> |{' '}
        <Link to="/mahasiswa/tambah">Tambah mahasiswa</Link> |{' '}
        <button onClick={tanganiLogout}>Keluar</button>
      </p>

      <input
        type="search"
        placeholder="Cari nama atau NIM"
        value={cari}
        onChange={(peristiwa) => {
          setHalaman(1)
          setCari(peristiwa.target.value)
        }}
      />

      {sedangMemuat && <p>Memuat data</p>}
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      {pesanInfo && <p style={{ color: 'green' }}>{pesanInfo}</p>}
      {sedangMemuat === false && pesanGalat === '' && daftar.length === 0 && <p>Data tidak ditemukan</p>}

      <table border="1" cellPadding="8" style={{ width: '100%', marginTop: 16 }}>
        <thead>
          <tr>
            <th>NIM</th>
            <th>Nama</th>
            <th>Angkatan</th>
            <th>IPK</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {daftar.map((mahasiswa) => (
            <tr key={mahasiswa.id}>
              <td>{mahasiswa.nim}</td>
              <td>{mahasiswa.nama}</td>
              <td>{mahasiswa.angkatan}</td>
              <td>{mahasiswa.ipk}</td>
              <td>
                <button onClick={() => tanganiHapus(mahasiswa)}>Hapus</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {meta && (
        <div style={{ marginTop: 16 }}>
          <button onClick={() => setHalaman(halaman - 1)} disabled={halaman <= 1}>
            Sebelumnya
          </button>
          <span style={{ margin: '0 12px' }}>
            Halaman {meta.halaman} dari {meta.totalHalaman}
          </span>
          <button
            onClick={() => setHalaman(halaman + 1)}
            disabled={meta.halaman >= meta.totalHalaman}
          >
            Berikutnya
          </button>
        </div>
      )}
    </div>
  )
}
