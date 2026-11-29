import klien from './klien'
import { adaptor } from './adaptor'

export async function login(email, kataSandi) {
  const respons = await klien.post('/auth/login', adaptor.badanLogin(email, kataSandi))
  return respons.data
}

export async function ambilProfil() {
  const respons = await klien.get('/auth/profil')
  return respons.data
}

export async function logout() {
  const respons = await klien.post('/auth/logout')
  return respons.data
}
