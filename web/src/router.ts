import { createRouter, createWebHistory } from 'vue-router'
import { api, authState, roleAtLeast, setUnauthorizedHandler } from './api/client'
// Route-level code splitting: each view (and the Naive UI components only it
// uses) loads on first visit instead of in the initial bundle. Naive UI is
// imported by name everywhere, so tree-shaking already applies per chunk.
const LoginView = () => import('./views/LoginView.vue')
const InstanceListView = () => import('./views/InstanceListView.vue')
const InstanceDetailView = () => import('./views/InstanceDetailView.vue')
const SettingsView = () => import('./views/SettingsView.vue')
const ChecklistView = () => import('./views/ChecklistView.vue')
const UsersView = () => import('./views/UsersView.vue')
const PublicStatusView = () => import('./views/PublicStatusView.vue')

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView },
    { path: '/', name: 'instances', component: InstanceListView },
    {
      path: '/instances/:id',
      name: 'instance-detail',
      component: InstanceDetailView,
      props: true,
    },
    { path: '/checklist', name: 'checklist', component: ChecklistView },
    { path: '/settings', name: 'settings', component: SettingsView },
    { path: '/users', name: 'users', component: UsersView, meta: { adminOnly: true } },
    {
      path: '/status/:token',
      name: 'public-status',
      component: PublicStatusView,
      props: true,
      meta: { public: true },
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.public) return true
  if (!authState.checked) {
    await api.me()
  }
  if (to.name === 'login') {
    return authState.authenticated ? { name: 'instances' } : true
  }
  if (!authState.authenticated) {
    return {
      name: 'login',
      query: to.fullPath === '/' ? undefined : { redirect: to.fullPath },
    }
  }
  if (to.meta.adminOnly && !roleAtLeast('admin')) {
    return { name: 'instances' }
  }
  return true
})

setUnauthorizedHandler(() => {
  if (router.currentRoute.value.name !== 'login') {
    void router.push({ name: 'login' })
  }
})

export default router
