import axios from 'axios'
import { BASE_URL } from './adaptor'

const klien = axios.create({
  baseURL: BASE_URL,
  headers: {
    Accept: 'application/json',
    'Content-Type': 'application/json',
  },
  timeout: 10000,
})

klien.interceptors.request.use((konfigurasi) => {
  const token = sessionStorage.getItem('token')

  if (token) {
    konfigurasi.headers.Authorization = `Bearer ${token}`
  }

  return konfigurasi
})

klien.interceptors.response.use(
  (respons) => respons,
  (galat) => {
    const url = (galat.config && galat.config.url) || ''
    const sedangLogin = url.includes('/auth/login')

    // Login yang gagal juga 401, jangan dialihkan agar pesan galat tetap tampil.
    if (galat.response && galat.response.status === 401 && sedangLogin === false) {
      sessionStorage.removeItem('token')
      window.location.href = '/login'
    }

    return Promise.reject(galat)
  }
)

export default klien
