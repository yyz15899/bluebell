<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { getMe, getToken } from '../api'

const me = getMe()
const msgs = ref([]) // { uid, username, msg, send_time } 或 { system: true, msg }
const input = ref('')
const status = ref('connecting') // connecting | open | closed
const listEl = ref(null)

let ws = null

function scrollBottom() {
  nextTick(() => {
    if (listEl.value) listEl.value.scrollTop = listEl.value.scrollHeight
  })
}

function push(m) {
  msgs.value.push(m)
  scrollBottom()
}

function fmtTime(t) {
  return t ? new Date(t * 1000).toLocaleTimeString('zh-CN', { hour12: false }) : ''
}

function connect() {
  status.value = 'connecting'
  // token 放在 query 里传给后端（ws.go 里 c.Query("token") 取出并校验）
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  const roomID = new URLSearchParams(location.search).get('room_id') || 'lobby'
  const url = new URL(`${proto}://${location.host}/api/v1/ws`)
url.searchParams.set('token', getToken() || '')
url.searchParams.set('room_id', roomID)
ws = new WebSocket(url)

  ws.onopen = () => {
    status.value = 'open'
    push({ system: true, msg: `已连接，${me?.username ?? '游客'}，开始聊天吧` })
  }
  ws.onmessage = (ev) => {
    try {
      const m = JSON.parse(ev.data)
      // 服务端广播给所有人，用 uid 判断是不是自己发的（决定气泡靠左还是靠右）
      m.self = String(m.uid) === String(me?.userid)
      push(m)
    } catch {
      // 忽略无法解析的消息
    }
  }
  ws.onclose = () => {
    status.value = 'closed'
    push({ system: true, msg: '连接已断开' })
  }
  ws.onerror = () => {
    status.value = 'closed'
  }
}

function send() {
  const text = input.value.trim()
  if (!text) return
  if (!ws || ws.readyState !== WebSocket.OPEN) return
  // 服务端会用 token 里的身份覆盖 uid/username/send_time，客户端只需带正文
  ws.send(JSON.stringify({ msg: text }))
  input.value = ''
}

onMounted(connect)
onBeforeUnmount(() => {
  try {
    ws && ws.close()
  } catch {
    // 已关闭的连接再 close 会抛错，忽略
  }
})
</script>

<template>
  <div class="card chat">
    <div class="chat-head">
      <span class="dot" :class="status"></span>
      <span>
        聊天室 ·
        {{ status === 'open' ? '已连接' : status === 'connecting' ? '连接中...' : '已断开' }}
      </span>
      <button v-if="status === 'closed'" class="btn ghost sm" @click="connect">重新连接</button>
    </div>

    <div ref="listEl" class="chat-list">
      <template v-for="(m, i) in msgs" :key="i">
        <div v-if="m.system" class="chat-system">{{ m.msg }}</div>
        <div v-else class="chat-msg" :class="{ self: m.self }">
          <div class="chat-info">{{ m.self ? '我' : m.username }} · {{ fmtTime(m.send_time) }}</div>
          <div class="bubble">{{ m.msg }}</div>
        </div>
      </template>
    </div>

    <form class="chat-input" @submit.prevent="send">
      <input
        v-model="input"
        class="input"
        placeholder="说点什么..."
        :disabled="status !== 'open'"
      />
      <button class="btn" type="submit" :disabled="status !== 'open'">发送</button>
    </form>
  </div>
</template>
