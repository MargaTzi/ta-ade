const pad = (n) => String(n).padStart(2, '0')
export const isoDate = (d = new Date()) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`

const dateFormat = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
// T00:00 membuat tanggal dibaca menurut waktu lokal, bukan UTC.
export const formatDate = (s) => (s ? dateFormat.format(new Date(s + 'T00:00')) : '-')
export const formatNumber = (n) => n.toLocaleString('id-ID')
