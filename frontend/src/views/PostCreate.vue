<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { toast } from '../toast'

const router = useRouter()
const communities = ref([])
const form = ref({ community_id: '', title: '', content: '' })
const loading = ref(false)
const err = ref('')

async function submit() {
  err.value = ''
  if (!form.value.community_id) {
    err.value = '请选择社区'
    return
  }
  if (!form.value.title.trim() || !form.value.content.trim()) {
    err.value = '标题和正文不能为空'
    return
  }
  loading.value = true
  try {
    await api.createPost({
      community_id: Number(form.value.community_id),
      title: form.value.title.trim(),
      content: form.value.content.trim(),
    })
    toast('发布成功')
    router.push('/')
  } catch (e) {
    err.value = e.message
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    communities.value = (await api.communities()) || []
  } catch (e) {
    toast(e.message, 'error')
  }
})
</script>

<template>
  <div class="card editor">
    <h2>发布新帖</h2>
    <form @submit.prevent="submit">
      <label class="field">
        <span>社区</span>
        <select v-model="form.community_id" class="select">
          <option value="" disabled>选择社区</option>
          <option v-for="c in communities" :key="c.community_id" :value="c.community_id">
            {{ c.community_name }}
          </option>
        </select>
      </label>
      <label class="field">
        <span>标题</span>
        <input v-model.trim="form.title" class="input" placeholder="给帖子起个标题" />
      </label>
      <label class="field">
        <span>正文</span>
        <textarea v-model="form.content" class="textarea" rows="10" placeholder="正文"></textarea>
      </label>
      <p v-if="err" class="form-err">{{ err }}</p>
      <button class="btn" type="submit" :disabled="loading">
        {{ loading ? '发布中...' : '发布' }}
      </button>
    </form>
  </div>
</template>
