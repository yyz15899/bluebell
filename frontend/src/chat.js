function exactID(id) {
  // 大 ID 必须保留原字符串。先转 Number 会舍入，之后用 String 也找不回丢失的位。
  if (typeof id === 'string') return id
  // 登录信息和旧版广播可能带数字，只兼容能精确表示的安全整数。
  return Number.isSafeInteger(id) ? String(id) : null
}

export function parseChatMessage(data, me) {
  const m = JSON.parse(data)
  const sender = exactID(m.uid)
  m.self = sender !== null && sender === exactID(me?.userid)
  return m
}
