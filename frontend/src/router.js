import { createRouter, createWebHistory } from 'vue-router'
import { isLoggedIn } from './api'

const routes = [
  { path: '/', name: 'home', component: () => import('./views/PostList.vue') },
  { path: '/signin', name: 'signin', component: () => import('./views/SignIn.vue') },
  {
    path: '/post/new',
    name: 'post-create',
    component: () => import('./views/PostCreate.vue'),
    meta: { requiresAuth: true },
  },
  { path: '/post/:id', name: 'post-detail', component: () => import('./views/PostDetail.vue') },
  {
    path: '/chat',
    name: 'chat',
    component: () => import('./views/Chat.vue'),
    meta: { requiresAuth: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 需要登录的页面，没登录就先跳登录页，登录完再跳回来
router.beforeEach((to) => {
  if (to.meta.requiresAuth && !isLoggedIn()) {
    return { name: 'signin', query: { redirect: to.fullPath } }
  }
})

export default router
