<script setup>
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { auth, clearToken, api } from './api'
import { toasts, toast } from './toast'

const router = useRouter()

async function signout() {
  try {
    await api.signout() // 让后端把 redis 里的 token 记录删掉
  } catch {
    // 后端异常也要把本地登录态清掉
  }
  clearToken()
  toast('已退出登录')
  router.push('/signin')
}
</script>

<template>
  <header class="nav">
    <div class="nav-inner">
      <RouterLink to="/" class="logo">🐚 bluebell</RouterLink>
      <nav class="nav-links">
        <RouterLink to="/">首页</RouterLink>
        <RouterLink to="/chat">聊天室</RouterLink>
      </nav>
      <div class="nav-user">
        <template v-if="auth.user">
          <span class="hello">{{ auth.user.username }}</span>
          <button class="btn ghost sm" @click="signout">退出登录</button>
        </template>
        <RouterLink v-else to="/signin" class="btn sm">登录 / 注册</RouterLink>
      </div>
    </div>
  </header>

  <main class="container">
    <RouterView />
  </main>

  <div class="toasts">
    <div v-for="t in toasts" :key="t.id" class="toast" :class="t.type">{{ t.msg }}</div>
  </div>
</template>
