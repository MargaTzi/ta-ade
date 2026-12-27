<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { useAuthStore } from '../stores/auth'
import { useCrud } from '../useCrud'
import ModalForm from '../components/ModalForm.vue'
import AppIcon from '../components/AppIcon.vue'

const auth = useAuthStore()
const { items, loading, error, form, deleting, formError, saving, notice, open, askDelete, save, remove } = useCrud('/roles')
const permissions = ref([])
const modules = { unit: 'Alat Berat', service: 'Service', report: 'Laporan', user: 'User', role: 'Role & Permission' }
const actions = { view: 'Lihat', create: 'Tambah', update: 'Ubah', delete: 'Hapus', work: 'Kerjakan tugas sendiri' }

const groups = computed(() => Object.entries(Object.groupBy(permissions.value, (p) => p.split('.')[0])))
const actionLabel = (p) => actions[p.split('.')[1]] ?? p

onMounted(async () => {
  try {
    permissions.value = await api('/permissions')
  } catch (e) {
    error.value = e.message
  }
})

const edit = (r) => open(r
  ? { id: r.id, name: r.name, description: r.description, permissions: [...r.permissions] }
  : { name: '', description: '', permissions: [] })

async function submit() {
  const own = form.value.id === auth.user.roleId
  await save()
  if (own && !form.value) await auth.load().catch(() => {})
}
</script>

<template>
  <header class="page">
    <div><h1>Role &amp; Permission</h1><p class="muted">Tentukan apa saja yang boleh dilakukan setiap role.</p></div>
    <button v-if="auth.can('role.create')" class="primary" @click="edit()"><AppIcon name="plus" />Tambah role</button>
  </header>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="loading">Memuat…</p>
  <div v-else class="roles">
    <article v-for="r in items" :key="r.id" class="card role">
      <header>
        <div><h2>{{ r.name }}</h2><p class="muted">{{ r.description || 'Tanpa deskripsi' }}</p></div>
        <span v-if="r.isSystem" class="badge"><AppIcon name="lock" />Bawaan sistem</span>
        <div v-else class="row-actions">
          <button v-if="auth.can('role.update')" @click="edit(r)"><AppIcon name="edit" />Edit</button>
          <button v-if="auth.can('role.delete')" class="danger-text" @click="askDelete(r)"><AppIcon name="trash" />Hapus</button>
        </div>
      </header>
      <dl>
        <div v-for="[module, list] in groups" :key="module">
          <dt>{{ modules[module] ?? module }}</dt>
          <dd>
            <span v-for="p in list.filter((x) => r.permissions.includes(x))" :key="p" class="badge on">{{ actionLabel(p) }}</span>
            <span v-if="!list.some((x) => r.permissions.includes(x))" class="muted">Tidak ada akses</span>
          </dd>
        </div>
      </dl>
    </article>
  </div>

  <ModalForm v-if="form" :title="form.id ? 'Edit role' : 'Tambah role'" :error="formError" :saving="saving" @submit="submit" @close="form = null">
    <label>Nama role <input v-model="form.name" maxlength="50" required /></label>
    <label>Deskripsi <input v-model="form.description" maxlength="200" /></label>
    <fieldset v-for="[module, list] in groups" :key="module">
      <legend>{{ modules[module] ?? module }}</legend>
      <label v-for="p in list" :key="p" class="check">
        <input v-model="form.permissions" type="checkbox" :value="p" :disabled="!auth.can(p)" /> {{ actionLabel(p) }}
      </label>
    </fieldset>
  </ModalForm>

  <ModalForm v-if="deleting" title="Hapus role" submit-label="Hapus" danger :error="formError" :saving="saving" @submit="remove" @close="deleting = null">
    <p>Hapus role <strong>{{ deleting.name }}</strong>? Tindakan ini tidak dapat dibatalkan.</p>
  </ModalForm>

  <div class="toast" role="status"><span v-if="notice">{{ notice }}</span></div>
</template>
