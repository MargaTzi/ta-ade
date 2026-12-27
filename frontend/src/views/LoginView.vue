<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import ExcavatorArt from '../components/ExcavatorArt.vue'

const auth = useAuthStore()
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  loading.value = true
  error.value = ''
  try {
    await auth.login(username.value, password.value)
    router.push({ name: 'home' })
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login">
    <section class="login-art">
      <div><h1>CV Kurnia Saputra</h1><p>Monitoring Service Alat Berat</p></div>
      <ExcavatorArt />
    </section>
    <form @submit.prevent="submit">
      <div><h2>Masuk</h2><p class="muted">Gunakan akun yang diberikan admin.</p></div>
      <label>Username <input v-model="username" autocomplete="username" required autofocus /></label>
      <label>Password <input v-model="password" type="password" autocomplete="current-password" required /></label>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="primary" :disabled="loading">{{ loading ? 'Memproses…' : 'Masuk' }}</button>
    </form>
  </div>
</template>
