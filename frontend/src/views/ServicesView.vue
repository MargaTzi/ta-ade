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
const { items, loading, error, form, deleting, formError, saving, notice, open, askDelete, save, remove, run } = useCrud('/services')
const options = ref({ units: [], mechanics: [] })
const status = ref('')
const starting = ref(null)
const finishing = ref(null)

const filtered = computed(() => items.value.filter((o) => !status.value || o.status === status.value))
const canWork = (o) => auth.can('service.update') || (auth.can('service.work') && o.mechanicId === auth.user?.id)

async function edit(o) {
  try {
    options.value = await api('/services/options')
  } catch (e) {
    error.value = e.message
    return
  }
  open(o
    ? { id: o.id, unitId: o.unitId, mechanicId: o.mechanicId, description: o.description, scheduledDate: o.scheduledDate, started: o.status === 'dikerjakan' }
    : { unitId: '', mechanicId: '', description: '', scheduledDate: isoDate() })
}
function submit() {
  delete form.value.started
  return save()
}
function askStart(o) { formError.value = ''; starting.value = o }
function askFinish(o) { formError.value = ''; finishing.value = { order: o, notes: '', hourMeter: o.unitHourMeter } }

const start = () => run(() => api(`/services/${starting.value.id}/start`, { method: 'POST' }), () => { starting.value = null }, 'Service dimulai')
const finish = () => run(() => api(`/services/${finishing.value.order.id}/finish`, {
  method: 'POST', body: { notes: finishing.value.notes, hourMeter: finishing.value.hourMeter },
}), () => { finishing.value = null }, 'Service selesai, jadwal unit diperbarui')
</script>

<template>
  <header class="page">
    <div><h1>Service</h1><p class="muted">{{ auth.can('service.view') ? 'Penugasan dan progres pekerjaan mekanik.' : 'Pekerjaan yang ditugaskan kepada Anda.' }}</p></div>
    <button v-if="auth.can('service.create')" class="primary" @click="edit()"><AppIcon name="plus" />Buat service</button>
  </header>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="loading">Memuat…</p>
  <div v-else class="card table">
    <div class="toolbar">
      <select v-model="status" aria-label="Status service">
        <option value="">Semua status</option><option value="ditugaskan">Ditugaskan</option><option value="dikerjakan">Dikerjakan</option><option value="selesai">Selesai</option>
      </select>
      <span class="muted">{{ filtered.length }} service</span>
    </div>
    <table class="stack">
      <thead><tr><th>Unit</th><th>Pekerjaan</th><th>Mekanik</th><th>Tanggal</th><th>Status</th><th><span class="sr-only">Aksi</span></th></tr></thead>
      <tbody>
        <tr v-for="o in filtered" :key="o.id">
          <td><div class="two-line"><strong>{{ o.unitName }}</strong><span class="muted">{{ o.serialNumber }}</span></div></td>
          <td class="wide"><div class="two-line"><span>{{ o.description }}</span><span v-if="o.notes" class="muted">Hasil: {{ o.notes }}</span></div></td>
          <td data-label="Mekanik">{{ o.mechanicName }}</td>
          <td data-label="Tanggal">{{ formatDate(o.completedDate || o.scheduledDate) }}</td>
          <td data-label="Status"><StatusBadge :status="o.status" /></td>
          <td class="row-actions">
            <button v-if="o.status === 'ditugaskan' && canWork(o)" class="primary" @click="askStart(o)">Mulai</button>
            <button v-if="o.status === 'dikerjakan' && canWork(o)" class="primary" @click="askFinish(o)">Selesaikan</button>
            <button v-if="o.status !== 'selesai' && auth.can('service.update')" @click="edit(o)">Edit</button>
            <button v-if="o.status === 'ditugaskan' && auth.can('service.delete')" class="danger-text" @click="askDelete(o)">Hapus</button>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-if="!filtered.length" class="empty">{{ status ? 'Tidak ada service dengan status ini.' : 'Belum ada service.' }}</p>
  </div>

  <ModalForm v-if="form" :title="form.id ? 'Edit service' : 'Buat service'" :error="formError" :saving="saving" @submit="submit" @close="form = null">
    <label>Unit
      <select v-model="form.unitId" required :disabled="form.started">
        <option value="" disabled>Pilih unit</option>
        <option v-for="u in options.units" :key="u.id" :value="u.id">{{ u.name }}</option>
      </select>
    </label>
    <label>Mekanik
      <select v-model="form.mechanicId" required>
        <option value="" disabled>Pilih mekanik</option>
        <option v-for="m in options.mechanics" :key="m.id" :value="m.id">{{ m.name }}</option>
      </select>
    </label>
    <label>Pekerjaan atau keluhan <textarea v-model="form.description" rows="3" maxlength="500" required /></label>
    <label>Tanggal pengerjaan <input v-model="form.scheduledDate" type="date" required /></label>
  </ModalForm>

  <ModalForm v-if="starting" title="Mulai service" submit-label="Mulai" :error="formError" :saving="saving" @submit="start" @close="starting = null">
    <p>Mulai mengerjakan <strong>{{ starting.unitName }}</strong>?</p>
    <p class="muted">{{ starting.description }}</p>
  </ModalForm>

  <ModalForm v-if="finishing" title="Selesaikan service" submit-label="Selesaikan" :error="formError" :saving="saving" @submit="finish" @close="finishing = null">
    <p><strong>{{ finishing.order.unitName }}</strong></p>
    <label>Hasil pekerjaan dan sparepart yang diganti <textarea v-model="finishing.notes" rows="4" maxlength="1000" required /></label>
    <label>Hour meter saat ini (terakhir {{ formatNumber(finishing.order.unitHourMeter) }} jam)
      <input v-model.number="finishing.hourMeter" type="number" :min="finishing.order.unitHourMeter" required />
    </label>
  </ModalForm>

  <ModalForm v-if="deleting" title="Hapus service" submit-label="Hapus" danger :error="formError" :saving="saving" @submit="remove" @close="deleting = null">
    <p>Hapus penugasan service <strong>{{ deleting.unitName }}</strong>? Tindakan ini tidak dapat dibatalkan.</p>
  </ModalForm>

  <div class="toast" role="status"><span v-if="notice">{{ notice }}</span></div>
</template>
