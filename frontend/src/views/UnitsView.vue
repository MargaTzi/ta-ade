<script setup>
import { computed, ref } from 'vue'
import { api } from '../api'
import { formatDate, formatNumber, isoDate } from '../format'
import { useAuthStore } from '../stores/auth'
import { useCrud } from '../useCrud'
import AppIcon from '../components/AppIcon.vue'
import ModalForm from '../components/ModalForm.vue'
import StatusBadge from '../components/StatusBadge.vue'

const auth = useAuthStore()
const { items, loading, error, form, deleting, formError, saving, notice, open, askDelete, save, remove } = useCrud('/units')
const query = ref('')
const schedule = ref('')
const history = ref(null)
const today = isoDate()

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return items.value.filter((u) => (!schedule.value || u.schedule === schedule.value)
    && [u.name, u.serialNumber, u.ownerName].some((v) => v.toLowerCase().includes(q)))
})

const fields = ['id', 'type', 'brand', 'model', 'serialNumber', 'year', 'hourMeter', 'ownerName', 'ownerPhone', 'intervalMonths', 'lastServiceDate']
const edit = (u) => open(u
  ? Object.fromEntries(fields.map((f) => [f, u[f]]))
  : { type: '', brand: '', model: '', serialNumber: '', year: new Date().getFullYear(), hourMeter: 0, ownerName: '', ownerPhone: '', intervalMonths: 3, lastServiceDate: today })

async function showHistory(u) {
  try {
    history.value = { unit: u, items: await api(`/units/${u.id}/history`) }
  } catch (e) {
    error.value = e.message
  }
}
</script>

<template>
  <header class="page">
    <div><h1>Alat Berat</h1><p class="muted">Data unit pelanggan dan jadwal service berikutnya.</p></div>
    <button v-if="auth.can('unit.create')" class="primary" @click="edit()"><AppIcon name="plus" />Tambah unit</button>
  </header>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="loading">Memuat…</p>
  <div v-else class="card table">
    <div class="toolbar">
      <label class="search"><AppIcon name="search" /><input v-model="query" type="search" aria-label="Cari unit" placeholder="Cari unit, nomor seri, atau pemilik" /></label>
      <select v-model="schedule" aria-label="Status jadwal">
        <option value="">Semua jadwal</option><option value="terlambat">Terlambat</option><option value="segera">Segera</option><option value="aman">Aman</option>
      </select>
    </div>
    <table class="stack">
      <thead><tr><th>Unit</th><th>Pemilik</th><th>Hour meter</th><th>Service berikutnya</th><th>Jadwal</th><th><span class="sr-only">Aksi</span></th></tr></thead>
      <tbody>
        <tr v-for="u in filtered" :key="u.id">
          <td><div class="two-line"><strong>{{ u.name }}</strong><span class="muted">{{ u.serialNumber }}, {{ u.year }}</span></div></td>
          <td data-label="Pemilik"><div class="two-line"><span>{{ u.ownerName }}</span><span class="muted">{{ u.ownerPhone }}</span></div></td>
          <td data-label="Hour meter">{{ formatNumber(u.hourMeter) }} jam</td>
          <td data-label="Service berikutnya">{{ formatDate(u.nextServiceDate) }}</td>
          <td data-label="Jadwal"><StatusBadge :status="u.schedule" /></td>
          <td class="row-actions">
            <button @click="showHistory(u)">Riwayat</button>
            <button v-if="auth.can('unit.update')" @click="edit(u)">Edit</button>
            <button v-if="auth.can('unit.delete')" class="danger-text" @click="askDelete(u)">Hapus</button>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-if="!filtered.length" class="empty">{{ items.length ? 'Tidak ada unit yang cocok dengan pencarian.' : 'Belum ada unit yang terdaftar.' }}</p>
  </div>

  <ModalForm v-if="form" :title="form.id ? 'Edit unit' : 'Tambah unit'" :error="formError" :saving="saving" @submit="save" @close="form = null">
    <div class="fields">
      <label>Jenis alat <input v-model="form.type" maxlength="50" placeholder="Excavator" required /></label>
      <label>Merek <input v-model="form.brand" maxlength="50" required /></label>
      <label>Model <input v-model="form.model" maxlength="50" required /></label>
      <label>Nomor seri <input v-model="form.serialNumber" maxlength="50" required /></label>
      <label>Tahun <input v-model.number="form.year" type="number" min="1950" required /></label>
      <label>Hour meter <input v-model.number="form.hourMeter" type="number" min="0" required /></label>
      <label>Nama pemilik <input v-model="form.ownerName" maxlength="100" required /></label>
      <label>Nomor HP pemilik <input v-model="form.ownerPhone" type="tel" maxlength="20" required /></label>
      <label>Service setiap (bulan) <input v-model.number="form.intervalMonths" type="number" min="1" max="60" required /></label>
      <label>Service terakhir <input v-model="form.lastServiceDate" type="date" :max="today" required /></label>
    </div>
  </ModalForm>

  <ModalForm v-if="deleting" title="Hapus unit" submit-label="Hapus" danger :error="formError" :saving="saving" @submit="remove" @close="deleting = null">
    <p>Hapus <strong>{{ deleting.name }}</strong> ({{ deleting.serialNumber }})? Tindakan ini tidak dapat dibatalkan.</p>
  </ModalForm>

  <ModalForm v-if="history" title="Riwayat service" submit-label="Tutup" hide-cancel @submit="history = null" @close="history = null">
    <p class="muted">{{ history.unit.name }}, {{ history.unit.serialNumber }}</p>
    <ol v-if="history.items.length" class="history">
      <li v-for="o in history.items" :key="o.id">
        <strong>{{ formatDate(o.completedDate) }}</strong>
        <p>{{ o.description }}</p>
        <p>Hasil: {{ o.notes }}</p>
        <p class="muted">{{ o.mechanicName }}, {{ formatNumber(o.hourMeter) }} jam</p>
      </li>
    </ol>
    <p v-else>Belum ada service yang selesai untuk unit ini.</p>
  </ModalForm>

  <div class="toast" role="status"><span v-if="notice">{{ notice }}</span></div>
</template>
