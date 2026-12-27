package models

import "encoding/json"

type Message struct {
	UID      int64  `json:"uid"`
	Username string `json:"username"`  // JWT claims 里有,不用查库
	Content  string `json:"msg"`       // 用户发来的正文
	SendTime int64  `json:"send_time"` // time.Now().Unix()
}

// MarshalJSON 只把出站 uid 写成十进制字符串。直接改 Message 的标签会让入站的数字 uid 解析失败。
func (m Message) MarshalJSON() ([]byte, error) {
	// 新类型不继承 MarshalJSON，避免递归。外层只覆盖 uid，其余字段沿用原标签。
	type plainMessage Message
	return json.Marshal(struct {
		UID int64 `json:"uid,string"`
		plainMessage
	}{UID: m.UID, plainMessage: plainMessage(m)})
}
