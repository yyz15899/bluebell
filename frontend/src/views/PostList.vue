<script setup>
import { ref, onMounted, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api'
import { toast } from '../toast'

const SIZE = 10

const communities = ref([])
const communityId = ref(0) // 0 表示全部社区
const sort = ref('new') // new 最新 | hot 热榜
const page = ref(1)
const posts = ref([])
const loading = ref(false)
const hasNext = ref(false)
const loadErr = ref('')

async function load() {
  loading.value = true
  loadErr.value = ''
  try {
    const q = { page: page.value, size: SIZE }
    if (communityId.value > 0) q.community_id = communityId.value
    // 后端分页接口不返回总数，用"返回条数是否满一页"判断还有没有下一页
    const data = sort.value === 'hot' ? await api.hotPosts(q) : await api.posts(q)
    posts.value = data || []
    hasNext.value = posts.value.length >= SIZE
  } catch (e) {
    loadErr.value = e.message
  } finally {
    loading.value = false
  }
}

function fmtTime(s) {
  return s ? new Date(s).toLocaleString('zh-CN', { hour12: false }) : ''
}

async function vote(post, direction) {
  try {
    await api.like(post.post_id, direction)
    load()
  } catch (e) {
    toast(e.message, 'error')
  }
}

onMounted(async () => {
  try {
    communities.value = (await api.communities()) || []
  } catch {
    // 社区列表拉不下来不阻塞帖子列表
  }
  load()
})

watch([communityId, sort], () => {
  page.value = 1
  load()
})
</script>

<template>
  <div class="toolbar">
    <div class="seg">
      <button class="seg-btn" :class="{ active: sort === 'new' }" @click="sort = 'new'">最新</button>
      <button class="seg-btn" :class="{ active: sort === 'hot' }" @click="sort = 'hot'">热榜</button>
    </div>

    <select
      v-model.number="communityId"
      class="select"
      :disabled="sort === 'hot'"
      :title="sort === 'hot' ? '热榜暂不支持按社区筛选' : ''"
    >
      <option :value="0">全部社区</option>
      <option v-for="c in communities" :key="c.community_id" :value="c.community_id">
        {{ c.community_name }}
      </option>
    </select>

    <RouterLink to="/post/new" class="btn sm">✍️ 发帖</RouterLink>
  </div>

  <p v-if="loading" class="tip">加载中...</p>
  <p v-else-if="loadErr" class="tip">{{ loadErr }}，<RouterLink to="/signin" class="link">去登录</RouterLink></p>
  <p v-else-if="posts.length === 0" class="tip">还没有帖子，点右上角"发帖"发第一帖吧～</p>

  <div v-else class="post-list">
    <article v-for="p in posts" :key="p.post_id" class="card post-item">
      <div class="post-main">
        <RouterLink :to="`/post/${p.post_id}`" class="post-title">{{ p.title }}</RouterLink>
        <!-- 后端列表接口(03-dao/mysql/post.go)没有查 content 字段,所以这里不展示摘要 -->
        <div class="meta">
          <span class="tag">{{ p.community_name }}</span>
          <span>{{ p.author_name }}</span>
          <span>{{ fmtTime(p.create_time) }}</span>
        </div>
      </div>
      <div class="vote">
        <button class="vote-btn" title="点赞" @click="vote(p, 1)">👍 {{ p.vote_num }}</button>
        <button class="vote-btn" title="点踩" @click="vote(p, -1)">👎</button>
      </div>
    </article>
  </div>

  <div class="page-bar">
    <button class="btn ghost sm" :disabled="page <= 1 || loading" @click="page--; load()">
      上一页
    </button>
    <span class="page-num">第 {{ page }} 页</span>
    <button class="btn ghost sm" :disabled="!hasNext || loading" @click="page++; load()">
      下一页
    </button>
  </div>
</template>
