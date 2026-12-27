import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { onUnauthorized } from './api'
import { useAuthStore } from './stores/auth'
import '@fontsource/barlow/400.css'
import '@fontsource/barlow/500.css'
import '@fontsource/barlow/600.css'
import '@fontsource/barlow-condensed/600.css'
import './style.css'

const app = createApp(App).use(createPinia())
onUnauthorized(() => {
  useAuthStore().user = null
  if (router.currentRoute.value.name !== 'login') router.push({ name: 'login' })
})
app.use(router).mount('#app')
