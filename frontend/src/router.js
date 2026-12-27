import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from './stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: () => import('./views/LoginView.vue') },
    {
      path: '/',
      component: () => import('./components/AppLayout.vue'),
      children: [
        { path: '', name: 'home', component: () => import('./views/HomeView.vue') },
        { path: 'units', name: 'units', component: () => import('./views/UnitsView.vue'), meta: { anyOf: ['unit.view'] } },
        { path: 'services', name: 'services', component: () => import('./views/ServicesView.vue'), meta: { anyOf: ['service.view', 'service.work'] } },
        { path: 'reports', name: 'reports', component: () => import('./views/ReportView.vue'), meta: { anyOf: ['report.view'] } },
        { path: 'users', name: 'users', component: () => import('./views/UsersView.vue'), meta: { anyOf: ['user.view'] } },
        { path: 'roles', name: 'roles', component: () => import('./views/RolesView.vue'), meta: { anyOf: ['role.view'] } },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.loaded) {
    try {
      await auth.load()
    } catch {
      if (to.name !== 'login') return { name: 'login' }
    }
  }
  if (to.name === 'login') return auth.user ? { name: 'home' } : true
  if (!auth.user) return { name: 'login' }
  if (to.meta.anyOf && !to.meta.anyOf.some((p) => auth.can(p))) return { name: 'home' }
})

export default router
