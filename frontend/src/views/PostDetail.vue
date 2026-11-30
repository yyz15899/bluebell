<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, auth } from '../api'
import { toast } from '../toast'

const route = useRoute()
const router = useRouter()

const post = ref(null)
const mine = ref(false) // 是否是自己发的帖子（决定显示编辑/删除按钮）
const editing = ref(false)
const form = ref({ title: '', content: '' })
const saving = ref(false)

function fmtTime(s) {
  return s ? new Date(s).toLocaleString('zh-CN', { hour12: false }) : ''
}

async function load() {
  try {
    post.value = await api.post(route.params.id)
    mine.value = !!auth.user && String(post.value.author_id) === String(auth.user.userid)
  } catch (e) {
    toast(e.message, 'error')
  }
}

function startEdit() {
  form.value = { title: post.value.title, content: post.value.content }
  editing.value = true
}

async function save() {
  saving.value = true
  try {
    await api.updatePost(route.params.id, {
      title: form.value.title,
      content: form.value.content,
    })
    toast('修改成功')
    editing.value = false
    load()
  } catch (e) {
    toast(e.message, 'error')
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (!confirm('确定删除这篇帖子吗？')) return
  try {
    await api.deletePost(route.params.id)
    toast('已删除')
    router.push('/')
  } catch (e) {
    toast(e.message, 'error')
  }
}

async function vote(direction) {
  try {
    await api.like(post.value.post_id, direction)
    load()
  } catch (e) {
    toast(e.message, 'error')
  }
}

onMounted(load)
</script>

<template>
  <p v-if="!post" class="tip">加载中...</p>

  <article v-else class="card detail">
    <div class="meta detail-meta">
      <span class="tag">{{ post.community_name }}</span>
      <span>{{ post.author_name }}</span>
      <span>{{ fmtTime(post.create_time) }}</span>
      <span class="spacer"></span>
      <template v-if="mine">
        <button class="btn ghost sm" @click="startEdit">编辑</button>
        <button class="btn danger ghost sm" @click="remove">删除</button>
      </template>
    </div>

    <form v-if="editing" @submit.prevent="save">
      <label class="field">
        <span>标题</span>
        <input v-model.trim="form.title" class="input" placeholder="标题" />
      </label>
      <label class="field">
        <span>正文</span>
        <textarea v-model="form.content" class="textarea" rows="8" placeholder="正文"></textarea>
      </label>
      <div class="row">
        <button class="btn sm" type="submit" :disabled="saving">保存</button>
        <button class="btn ghost sm" type="button" @click="editing = false">取消</button>
      </div>
    </form>
    <template v-else>
      <h1 class="detail-title">{{ post.title }}</h1>
      <p class="detail-content">{{ post.content }}</p>
    </template>

    <div class="detail-foot">
      <button class="vote-btn" @click="vote(1)">👍 点赞 ({{ post.vote_num }})</button>
      <button class="vote-btn" @click="vote(-1)">👎 点踩</button>
    </div>
  </article>
</template>
