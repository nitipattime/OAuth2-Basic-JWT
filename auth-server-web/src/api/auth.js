// ปรับตรงนี้ถ้า deploy backend ไป domain อื่น
const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:9000'

// credentials: 'include' สำคัญมาก! ต้องใส่ทุก request เพื่อให้ browser แนบ session cookie ไปด้วย
// (เพราะ frontend กับ backend คนละ origin/port กัน ถ้าไม่ใส่ cookie จะไม่ถูกส่งไป)

export async function login(email, password) {
  const res = await fetch(`${API_BASE}/api/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({ email, password }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'login failed')
  return data
}

export async function getSession() {
  const res = await fetch(`${API_BASE}/api/session`, { credentials: 'include' })
  return res.json()
}

export async function getClientInfo(clientId, redirectUri) {
  const params = new URLSearchParams({ client_id: clientId, redirect_uri: redirectUri })
  const res = await fetch(`${API_BASE}/api/client-info?${params}`, { credentials: 'include' })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'invalid client')
  return data
}

export async function decide({ clientId, redirectUri, state, scope, approve }) {
  const res = await fetch(`${API_BASE}/api/oauth/decision`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({
      client_id: clientId,
      redirect_uri: redirectUri,
      state,
      scope,
      approve,
    }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'decision failed')
  return data // { redirect_to: '...' }
}
