import { reactive } from 'vue'

export const toasts = reactive([])
let seq = 0

// 轻提示：toast('已保存') / toast('出错了', 'error')，3 秒自动消失
export function toast(msg, type = 'info') {
  const id = ++seq
  toasts.push({ id, msg, type })
  setTimeout(() => {
    const i = toasts.findIndex((t) => t.id === id)
    if (i > -1) toasts.splice(i, 1)
  }, 3000)
}
