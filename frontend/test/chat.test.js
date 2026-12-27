import assert from 'node:assert/strict'
import test from 'node:test'
import { parseChatMessage } from '../src/chat.js'

test('超过 2^53 的本人消息标为“我”，相邻 ID 不混淆', () => {
  const me = { userid: '9007199254740993' }
  const mine = parseChatMessage('{"uid":"9007199254740993","msg":"你好"}', me)
  assert.equal(mine.self, true)
  assert.equal(mine.msg, '你好')
  assert.equal(parseChatMessage('{"uid":"9007199254740992"}', me).self, false)
})

test('旧广播里的大数字可能已被舍入，不能把相邻用户标为“我”', () => {
  const me = { userid: '9007199254740992' }
  assert.equal(parseChatMessage('{"uid":9007199254740993}', me).self, false)
})

test('普通 ID 与登录信息中的小整数、字符串都能匹配', () => {
  assert.equal(parseChatMessage('{"uid":"42"}', { userid: 42 }).self, true)
  assert.equal(parseChatMessage('{"uid":"42"}', { userid: '42' }).self, true)
  assert.equal(parseChatMessage('{"uid":"43"}', { userid: 42 }).self, false)
  assert.equal(parseChatMessage('{"uid":42}', { userid: 42 }).self, true)
})

test('缺少身份时不能标为“我”', () => {
  assert.equal(parseChatMessage('{"uid":"42"}', null).self, false)
  assert.equal(parseChatMessage('{"msg":"你好"}', null).self, false)
})
