let unauthorized = () => {}
export const onUnauthorized = (fn) => { unauthorized = fn }

export async function api(path, { method = 'GET', body } = {}) {
  let res
  try {
    res = await fetch('/api' + path, {
      method,
      headers: body ? { 'Content-Type': 'application/json' } : {},
      body: body ? JSON.stringify(body) : undefined,
    })
  } catch {
    throw new Error('Tidak dapat terhubung ke server')
  }
  if (res.status === 204) return null
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    // 401 pada /login berarti password salah, dan /me ditangani router.
    if (res.status === 401 && path !== '/login' && path !== '/me') unauthorized()
    const err = new Error(data?.error ?? 'Terjadi kesalahan pada server')
    err.status = res.status
    throw err
  }
  return data
}
