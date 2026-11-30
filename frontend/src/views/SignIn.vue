<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, setToken } from '../api'
import { toast } from '../toast'

const route = useRoute()
const router = useRouter()

const mode = ref('signin') // signin 登录 | signup 注册
const form = ref({ username: '', password: '', re_password: '' })
const loading = ref(false)
const err = ref('')

async function submit() {
  err.value = ''
  if (!form.value.username || !form.value.password) {
    err.value = '请输入用户名和密码'
    return
  }
  if (mode.value === 'signup' && form.value.password !== form.value.re_password) {
    err.value = '两次输入的密码不一致'
    return
  }
  loading.value = true
  try {
    if (mode.value === 'signup') {
      await api.signup({
        username: form.value.username,
        password: form.value.password,
        re_password: form.value.re_password,
      })
      toast('注册成功，请登录')
      mode.value = 'signin'
    } else {
      // 登录成功后 data 就是 token，存起来并更新全局登录状态
      const token = await api.signin({
        username: form.value.username,
        password: form.value.password,
      })
      setToken(token)
      toast('登录成功')
      router.push(route.query.redirect || '/')
    }
  } catch (e) {
    err.value = e.message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-wrap">
    <div class="card auth-card">
      <div class="tabs">
        <button class="tab" :class="{ active: mode === 'signin' }" @click="mode = 'signin'">
          登录
        </button>
        <button class="tab" :class="{ active: mode === 'signup' }" @click="mode = 'signup'">
          注册
        </button>
      </div>

      <form @submit.prevent="submit">
        <label class="field">
          <span>用户名</span>
          <input
            v-model.trim="form.username"
            class="input"
            placeholder="用户名"
            autocomplete="username"
          />
        </label>
        <label class="field">
          <span>密码</span>
          <input
            v-model.trim="form.password"
            type="password"
            class="input"
            placeholder="密码"
            autocomplete="current-password"
          />
        </label>
        <label v-if="mode === 'signup'" class="field">
          <span>确认密码</span>
          <input
            v-model.trim="form.re_password"
            type="password"
            class="input"
            placeholder="再输一遍密码"
          />
        </label>

        <p v-if="err" class="form-err">{{ err }}</p>
        <button class="btn block" :disabled="loading" type="submit">
          {{ loading ? '提交中...' : mode === 'signin' ? '登录' : '注册' }}
        </button>
      </form>
    </div>
  </div>
</template>
