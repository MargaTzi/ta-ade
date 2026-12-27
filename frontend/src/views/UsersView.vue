<script setup>
import { computed, ref } from 'vue'
import { api } from '../api'
import { useAuthStore } from '../stores/auth'
import { useCrud } from '../useCrud'
import ModalForm from '../components/ModalForm.vue'
import AppIcon from '../components/AppIcon.vue'
import UserAvatar from '../components/UserAvatar.vue'

const auth = useAuthStore()
const { items, loading, error, form, deleting, formError, saving, notice, open, askDelete, save, remove } = useCrud('/users')
const roles = ref([])
const query = ref('')
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return items.value.filter((u) => [u.name, u.username, u.roleName].some((v) => v.toLowerCase().includes(q)))
})

async function edit(u) {
  try {
    roles.value = await api('/users/role-options')
  } catch (e) {
    error.value = e.message
    return
  }
  open(u
    ? { id: u.id, name: u.name, username: u.username, password: '', roleId: u.roleId, active: u.active }
    : { name: '', username: '', password: '', roleId: '', active: true })
}

async function submit() {
  const self = form.value.id === auth.user.id
  await save()
  if (self && !form.value) await auth.load().catch(() => {})
}
</script>

<template>
  <header class="page">
    <div><h1>User</h1><p class="muted">Akun yang dapat masuk ke aplikasi.</p></div>
    <button v-if="auth.can('user.create')" class="primary" @click="edit()"><AppIcon name="plus" />Tambah user</button>
  </header>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="loading">Memuat…</p>
  <div v-else class="card table">
    <div class="toolbar">
      <label class="search"><AppIcon name="search" /><input v-model="query" type="search" aria-label="Cari user" placeholder="Cari nama, username, atau role" /></label>
      <span class="muted">{{ filtered.length }} user</span>
    </div>
    <table class="stack">
      <thead><tr><th>Nama</th><th>Username</th><th>Role</th><th>Status</th><th><span class="sr-only">Aksi</span></th></tr></thead>
      <tbody>
        <tr v-for="u in filtered" :key="u.id">
          <td><div class="person"><UserAvatar :name="u.name" />{{ u.name }}</div></td>
          <td data-label="Username">{{ u.username }}</td>
          <td data-label="Role">{{ u.roleName }}</td>
          <td data-label="Status"><span class="badge" :class="{ on: u.active }">{{ u.active ? 'Aktif' : 'Nonaktif' }}</span></td>
          <td class="row-actions">
            <button v-if="auth.can('user.update')" @click="edit(u)"><AppIcon name="edit" />Edit</button>
            <button v-if="auth.can('user.delete') && u.id !== auth.user?.id" class="danger-text" @click="askDelete(u)"><AppIcon name="trash" />Hapus</button>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-if="!filtered.length" class="empty">Tidak ada user yang cocok dengan “{{ query }}”.</p>
  </div>

  <ModalForm v-if="form" :title="form.id ? 'Edit user' : 'Tambah user'" :error="formError" :saving="saving" @submit="submit" @close="form = null">
    <label>Nama <input v-model="form.name" maxlength="100" required /></label>
    <label>Username <input v-model="form.username" autocomplete="off" minlength="3" maxlength="30" required /></label>
    <label>
      {{ form.id ? 'Password baru (kosongkan bila tidak diganti)' : 'Password (minimal 8 karakter)' }}
      <input v-model="form.password" type="password" autocomplete="new-password" minlength="8" maxlength="72" :required="!form.id" />
    </label>
    <label>Role
      <select v-model="form.roleId" required :disabled="form.id === auth.user?.id">
        <option value="" disabled>Pilih role</option>
        <option v-for="r in roles" :key="r.id" :value="r.id">{{ r.name }}</option>
      </select>
    </label>
    <label class="check"><input v-model="form.active" type="checkbox" :disabled="form.id === auth.user?.id" /> Akun aktif</label>
  </ModalForm>

  <ModalForm v-if="deleting" title="Hapus user" submit-label="Hapus" danger :error="formError" :saving="saving" @submit="remove" @close="deleting = null">
    <p>Hapus <strong>{{ deleting.name }}</strong>? Tindakan ini tidak dapat dibatalkan.</p>
  </ModalForm>

  <div class="toast" role="status"><span v-if="notice">{{ notice }}</span></div>
</template>
