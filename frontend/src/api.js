import { reactive } from 'vue'

// 后端统一响应格式是 { code, msg, data }，code === 1000 才算成功（见后端 07-pkg/code.go）
const BASE = '/api/v1'
const TOKEN_KEY = 'bluebell_token'

// snowflake 生成的 int64 id（帖子id、用户id）超出了 JS Number 的安全范围(2^53)，
// 直接 JSON.parse 会丢失最后几位，导致"查详情/点赞"查错帖子。
// 所以先把响应里的大整数字段捕获成字符串，再交给 JSON.parse。
const BIG_ID_RE = /("(?:post_id|author_id|userid|uid)"\s*:\s*)(-?\d{10,})/g

function parseJSON(text) {
  return JSON.parse(text.replace(BIG_ID_RE, '$1"$2"'))
}

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function isLoggedIn() {
  return !!getToken()
}

// JWT 的 payload 段是 base64url 编码的 JSON，解开就能拿到当前登录的 userid/username，
// 不用再向后端查一次"我是谁"
export function getMe() {
  const token = getToken()
  if (!token) return null
  try {
    const b64 = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    const bin = atob(b64)
    const json = decodeURIComponent(
      bin
        .split('')
        .map((c) => '%' + c.charCodeAt(0).toString(16).padStart(2, '0'))
        .join('')
    )
    const payload = parseJSON(json)
    return { userid: payload.userid, username: payload.username }
  } catch {
    return null
  }
}

// 全局共享的登录状态：登录/退出后导航栏等地方自动跟着变
export const auth = reactive({ user: getMe() })

export function setToken(token) {
  localStorage.setItem(TOKEN_KEY, token)
  auth.user = getMe()
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
  auth.user = null
}

export async function request(path, { method = 'GET', body, query } = {}) {
  const url = new URL(BASE + path, location.origin)
  if (query) {
    for (const [k, v] of Object.entries(query)) {
      if (v !== undefined && v !== null && v !== '') url.searchParams.set(k, v)
    }
  }
  const headers = {}
  const token = getToken()
  if (token) headers.Authorization = 'Bearer ' + token
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  const res = await fetch(url, {
    method,
    headers,
    // body 直接传字符串时原样发送（用于手工拼带大整数的 JSON，绕开精度丢失）
    body:
      body === undefined ? undefined : typeof body === 'string' ? body : JSON.stringify(body),
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  const json = parseJSON(await res.text())
  if (json.code !== 1000) throw new Error(json.msg || `错误码 ${json.code}`)
  return json.data
}

export const api = {
  signup: (p) => request('/signup', { method: 'POST', body: p }),
  signin: (p) => request('/signin', { method: 'POST', body: p }),
  signout: () => request('/signout'),
  communities: () => request('/community'),
  posts: (q) => request('/posts', { query: q }),
  hotPosts: (q) => request('/posts/hot', { query: q }),
  post: (id) => request(`/post/${id}`),
  createPost: (p) => request('/post', { method: 'POST', body: p }),
  updatePost: (id, p) => request(`/post/${id}`, { method: 'PATCH', body: p }),
  deletePost: (id) => request(`/post/${id}`, { method: 'DELETE' }),
  // post_id 是大整数，这里手工拼 JSON 保证数字原样发给后端
  like: (postId, direction) =>
    request('/like', { method: 'POST', body: `{"post_id":${postId},"direction":${direction}}` }),
}
