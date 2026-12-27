<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api'
import { formatDate, formatNumber, isoDate } from '../format'
import AppIcon from '../components/AppIcon.vue'

const now = new Date()
const from = ref(isoDate(new Date(now.getFullYear(), now.getMonth(), 1)))
const to = ref(isoDate(now))
const report = ref(null)
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const period = { from: from.value, to: to.value }
    report.value = { ...period, items: await api('/reports/services?' + new URLSearchParams(period)) }
  } catch (e) {
    report.value = null
    error.value = e.message
  } finally {
    loading.value = false
  }
}
const print = () => window.print()
onMounted(load)
</script>

<template>
  <header class="page">
    <div>
      <h1>Laporan Service</h1>
      <p v-if="report" class="muted">Service selesai {{ formatDate(report.from) }} sampai {{ formatDate(report.to) }}, total {{ report.items.length }}</p>
    </div>
    <button class="no-print" :disabled="!report?.items.length" @click="print"><AppIcon name="print" />Cetak / simpan PDF</button>
  </header>
  <form class="card period no-print" @submit.prevent="load">
    <label>Dari tanggal <input v-model="from" type="date" required /></label>
    <label>Sampai tanggal <input v-model="to" type="date" required /></label>
    <button class="primary" :disabled="loading">{{ loading ? 'Memuat…' : 'Tampilkan' }}</button>
  </form>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <div v-if="report" class="card table">
    <table v-if="report.items.length" class="stack">
      <thead><tr><th>Selesai</th><th>Unit</th><th>Pemilik</th><th>Pekerjaan dan hasil</th><th>Hour meter</th><th>Mekanik</th></tr></thead>
      <tbody>
        <tr v-for="o in report.items" :key="o.id">
          <td data-label="Selesai">{{ formatDate(o.completedDate) }}</td>
          <td data-label="Unit"><div class="two-line"><strong>{{ o.unitName }}</strong><span class="muted">{{ o.serialNumber }}</span></div></td>
          <td data-label="Pemilik">{{ o.ownerName }}</td>
          <td class="wide"><div class="two-line"><span>{{ o.description }}</span><span class="muted">Hasil: {{ o.notes }}</span></div></td>
          <td data-label="Hour meter">{{ formatNumber(o.hourMeter) }}</td>
          <td data-label="Mekanik">{{ o.mechanicName }}</td>
        </tr>
      </tbody>
    </table>
    <p v-else class="empty">Tidak ada service yang selesai pada periode ini.</p>
  </div>
</template>
