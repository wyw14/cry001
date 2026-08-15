import { createRouter, createWebHistory } from 'vue-router'
import LoginPage from '../pages/LoginPage.vue'
import WorkspacePage from '../pages/WorkspacePage.vue'
import AdminPage from '../pages/AdminPage.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: LoginPage },
    { path: '/workspaces/:id', component: WorkspacePage, meta: { auth: true } },
    { path: '/admin', component: AdminPage, meta: { auth: true } },
    { path: '/', redirect: '/login' }
  ]
})

router.beforeEach(to => to.meta.auth && !sessionStorage.getItem('access_token') ? '/login' : true)
