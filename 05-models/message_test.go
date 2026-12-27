package models

import (
	"encoding/json"
	"testing"
)

func TestMessageOutboundUID(t *testing.T) {
	for _, tc := range []struct {
		uid  int64
		want string
	}{
		{42, "42"},
		{9007199254740992, "9007199254740992"},
		{9007199254740993, "9007199254740993"},
		{9223372036854775807, "9223372036854775807"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			msg := Message{UID: tc.uid, Username: "小蓝", Content: "你好", SendTime: 1700000000}
			data, err := json.Marshal(&msg)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got["uid"] != tc.want {
				t.Errorf("uid = %#v, want string %q (frame %s)", got["uid"], tc.want, data)
			}
			if len(got) != 4 || got["username"] != "小蓝" || got["msg"] != "你好" || got["send_time"] != float64(1700000000) {
				t.Errorf("unexpected message fields: %s", data)
			}
		})
	}
}

func TestMessageInbound(t *testing.T) {
	// 旧客户端可能附带数字 uid，读泵解析正文后会用连接身份覆盖它。
	for _, data := range []string{`{"msg":"你好"}`, `{"uid":42,"msg":"你好"}`} {
		var msg Message
		if err := json.Unmarshal([]byte(data), &msg); err != nil || msg.Content != "你好" {
			t.Errorf("decode %s: msg = %q, err = %v", data, msg.Content, err)
		}
	}
}
