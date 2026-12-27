<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import AppIcon from './AppIcon.vue'
import UserAvatar from './UserAvatar.vue'

const auth = useAuthStore()
const router = useRouter()
const error = ref('')

async function logout() {
  try {
    await auth.logout()
    router.push({ name: 'login' })
  } catch (e) {
    error.value = e.message
  }
}
</script>

<template>
  <div class="layout">
    <aside>
      <strong class="brand">CV Kurnia <br />Saputra</strong>
      <nav aria-label="Menu utama">
        <RouterLink to="/"><AppIcon name="home" />Dashboard</RouterLink>
        <RouterLink v-if="auth.can('unit.view')" to="/units"><AppIcon name="truck" />Alat Berat</RouterLink>
        <RouterLink v-if="auth.can('service.view') || auth.can('service.work')" to="/services"><AppIcon name="wrench" />Service</RouterLink>
        <RouterLink v-if="auth.can('report.view')" to="/reports"><AppIcon name="report" />Laporan</RouterLink>
        <RouterLink v-if="auth.can('user.view')" to="/users"><AppIcon name="user" />User</RouterLink>
        <RouterLink v-if="auth.can('role.view')" to="/roles"><AppIcon name="shield" />Role &amp; Permission</RouterLink>
      </nav>
      <div class="account">
        <UserAvatar :name="auth.user?.name" />
        <div class="who"><span>{{ auth.user?.name }}</span><small>{{ auth.user?.roleName }}</small></div>
        <button class="icon-button" aria-label="Keluar" title="Keluar" @click="logout"><AppIcon name="logout" /></button>
        <p v-if="error" role="alert">{{ error }}</p>
      </div>
    </aside>
    <main><RouterView /></main>
  </div>
</template>
