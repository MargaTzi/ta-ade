<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { api } from '../api'
import { formatDate } from '../format'
import { useAuthStore } from '../stores/auth'
import ExcavatorArt from '../components/ExcavatorArt.vue'
import StatusBadge from '../components/StatusBadge.vue'

const REFRESH_MS = 10_000
const auth = useAuthStore()
const data = ref(null)
const error = ref('')
let timer
let stopped = false

async function refresh() {
  clearTimeout(timer)
  try {
    if (!document.hidden) {
      data.value = await api('/dashboard')
      error.value = ''
    }
  } catch (e) {
    error.value = e.message + '. Data di bawah mungkin bukan yang terbaru.'
  }
  if (!stopped) timer = setTimeout(refresh, REFRESH_MS)
}
const onVisible = () => { if (!document.hidden) refresh() }

onMounted(() => { refresh(); document.addEventListener('visibilitychange', onVisible) })
onUnmounted(() => { stopped = true; clearTimeout(timer); document.removeEventListener('visibilitychange', onVisible) })
</script>

<template>
  <section class="welcome">
    <div>
      <h1>Halo, {{ auth.user?.name }}</h1>
      <p v-if="data">Diperbarui otomatis setiap 10 detik. Terakhir {{ new Date(data.updatedAt).toLocaleTimeString('id-ID') }}</p>
    </div>
    <ExcavatorArt />
  </section>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <template v-if="data">
    <dl v-if="data.showUnits" class="stats card">
      <div class="late"><dt>Terlambat service</dt><dd>{{ data.counts.terlambat }}</dd></div>
      <div class="soon"><dt>Segera service</dt><dd>{{ data.counts.segera }}</dd></div>
      <div class="safe"><dt>Jadwal aman</dt><dd>{{ data.counts.aman }}</dd></div>
      <div v-if="data.showServices"><dt>{{ auth.can('service.view') ? 'Sedang dikerjakan' : 'Tugas dikerjakan' }}</dt><dd>{{ data.active.filter((o) => o.status === 'dikerjakan').length }}</dd></div>
    </dl>
    <div class="panels">
      <section v-if="data.showUnits" class="card panel">
        <h2>Perlu diservice</h2>
        <ul v-if="data.attention.length">
          <li v-for="u in data.attention" :key="u.id">
            <div><strong>{{ u.name }}</strong><span class="muted">{{ u.ownerName }}, jadwal {{ formatDate(u.nextServiceDate) }}</span></div>
            <StatusBadge :status="u.schedule" />
          </li>
        </ul>
        <p v-else class="muted">Semua unit masih sesuai jadwal.</p>
      </section>
      <section v-if="data.showServices" class="card panel">
        <h2>{{ auth.can('service.view') ? 'Service berjalan' : 'Tugas saya' }}</h2>
        <ul v-if="data.active.length">
          <li v-for="o in data.active" :key="o.id">
            <div><strong>{{ o.unitName }}</strong><span class="muted">{{ o.mechanicName }}, {{ formatDate(o.scheduledDate) }}</span></div>
            <StatusBadge :status="o.status" />
          </li>
        </ul>
        <p v-else class="muted">Tidak ada service yang sedang berjalan.</p>
      </section>
    </div>
    <p v-if="!data.showUnits && !data.showServices" class="card empty">Belum ada data dashboard untuk role Anda.</p>
  </template>
  <p v-else-if="!error">Memuat…</p>
</template>
