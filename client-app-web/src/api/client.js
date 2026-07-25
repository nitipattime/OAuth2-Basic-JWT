const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8000'

// เหมือนฝั่ง System A: ต้องใส่ credentials: 'include' ทุก request
// เพื่อให้ browser แนบ app_session cookie ไปกับ request แต่ละครั้ง

export function loginUrl() {
  // นี่ไม่ใช่ fetch! ต้องเป็น full-page redirect (window.location.href)
  // เพราะต้องพา user ไปเห็นหน้า login/consent ของ System A จริงๆ ผ่าน browser
  return `${API_BASE}/login`
}

export async function getMe() {
  const res = await fetch(`${API_BASE}/api/me`, { credentials: 'include' })
  return res.json()
}

export async function getProfile() {
  const res = await fetch(`${API_BASE}/api/profile`, { credentials: 'include' })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'failed to load profile')
  return data
}

export async function logout() {
  const res = await fetch(`${API_BASE}/api/logout`, {
    method: 'POST',
    credentials: 'include',
  })
  return res.json()
}
