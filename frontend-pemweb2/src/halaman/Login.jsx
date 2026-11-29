import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { login } from '../api/layananAuth'
import { adaptor } from '../api/adaptor'

export default function Login() {
  const [email, setEmail] = useState('')
  const [kataSandi, setKataSandi] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()
    setPesanGalat('')
    setSedangMemuat(true)

    try {
      const hasil = await login(email, kataSandi)
      sessionStorage.setItem('token', hasil.data.token)
      navigasi('/mahasiswa')
    } catch (galat) {
      if (galat.response && galat.response.data && galat.response.data.pesan) {
        setPesanGalat(galat.response.data.pesan)
      } else if (galat.response) {
        setPesanGalat('Permintaan ditolak server')
      } else {
        setPesanGalat('Tidak dapat menghubungi server')
      }
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div style={{ maxWidth: 360, margin: '80px auto' }}>
      <h1>Masuk</h1>
      <p>Backend aktif: <strong>{adaptor.nama}</strong></p>
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      <form onSubmit={tanganiKirim}>
        <div>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(peristiwa) => setEmail(peristiwa.target.value)}
            required
          />
        </div>
        <div>
          <label htmlFor="kata-sandi">Kata Sandi</label>
          <input
            id="kata-sandi"
            type="password"
            value={kataSandi}
            onChange={(peristiwa) => setKataSandi(peristiwa.target.value)}
            required
          />
        </div>
        <button type="submit" disabled={sedangMemuat}>
          {sedangMemuat ? 'Memproses' : 'Masuk'}
        </button>
      </form>
    </div>
  )
}
