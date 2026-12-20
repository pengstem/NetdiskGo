package quark

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"path"

	"github.com/google/uuid"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

const selfAPI = "https://drive-social-api.quark.cn/1/clouddrive/chat/conv/"
const selfConversation = 3

type selfSend struct {
	done    chan struct{}
	receipt remote.SelfReceipt
	err     error
}

// SendSelf is called only after confirmation. Do not retry a failed send:
// even an interrupted response may have created a message.
func (c *Client) SendSelf(ctx context.Context, f baidu.File) (remote.SelfReceipt, error) {
	var receipt remote.SelfReceipt
	id, err := c.resolve(ctx, f.Path)
	if err != nil {
		return receipt, err
	}
	if f.IsDir || key(id) != f.FsID || path.Base(f.Path) != f.Name {
		return receipt, errors.New("文件已变化，请刷新后重试")
	}
	if err := ctx.Err(); err != nil {
		return receipt, err
	}
	c.mu.Lock()
	if cached := c.sends[id]; cached != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return receipt, ctx.Err()
		case <-cached.done:
			return cached.receipt, cached.err
		}
	}
	if c.sends == nil {
		c.sends = make(map[string]*selfSend)
	}
	send := &selfSend{done: make(chan struct{})}
	c.sends[id] = send
	c.mu.Unlock()
	send.receipt, send.err = c.sendSelf(ctx, id, f.Name)
	close(send.done)
	return send.receipt, send.err
}

func (c *Client) sendSelf(ctx context.Context, id, name string) (remote.SelfReceipt, error) {
	var receipt remote.SelfReceipt
	type fields = map[string]any
	item := fields{"fid": id, "content": name, "client_extra": fields{"local_msg_id": uuid.NewString(), "group_id": uuid.NewString(), "device_model": "NetdiskGo"}}
	conversation := fields{"conversation_type": selfConversation, "merge_file": 0, "file_list": []fields{item}}
	var result response[struct {
		Sent map[string]json.RawMessage `json:"send_msg_map"`
	}]
	if err := c.api(ctx, selfAPI+"msg/batch_send", nil, fields{"conversations": []fields{conversation}}, &result); err != nil {
		return receipt, err
	}
	for _, raw := range result.Data.Sent {
		if r, ok := selfReceipt(raw, id); ok {
			return r, nil
		}
	}
	return receipt, errors.New("未取得快传回执，请先检查「发给自己」中的记录")
}

func (c *Client) SelfURL(ctx context.Context, r remote.SelfReceipt) (string, error) {
	if r.Conversation == "" || r.Message == "" || r.FileID == "" {
		return "", errors.New("缺少快传回执")
	}
	var res response[struct{ Token string }]
	req := map[string]any{"conversation_id": r.Conversation, "conversation_type": selfConversation, "msg_id": r.Message}
	if err := c.api(ctx, selfAPI+"file/acquire_dl_token", nil, req, &res); err != nil {
		return "", err
	}
	if res.Data.Token == "" {
		return "", errors.New("快传记录不可用，请使用普通下载")
	}
	return c.fileURL(ctx, r.FileID, res.Data.Token)
}

// Web and desktop responses may nest the message or put its IDs on the
// envelope. Keep IDs as text even when sent as large JSON numbers.
func selfReceipt(raw json.RawMessage, id string) (remote.SelfReceipt, bool) {
	var envelope map[string]json.RawMessage
	var r remote.SelfReceipt
	if json.Unmarshal(raw, &envelope) != nil {
		return r, false
	}
	value := func(raw json.RawMessage) string {
		if len(raw) == 0 {
			return ""
		}
		if raw[0] == '"' {
			var text string
			if json.Unmarshal(raw, &text) == nil {
				return text
			}
		} else if raw[0] >= '0' && raw[0] <= '9' {
			return string(raw)
		}
		return ""
	}
	var stored string
	for _, field := range []string{"", "send_result", "msg", "msg_info", "message", "msg_data", "msg_detail", "send_msg"} {
		part := envelope
		if field != "" {
			// Some versions return a status string in "message" rather than an object.
			part = nil
			if raw := envelope[field]; len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &part) != nil {
				continue
			}
		}
		if field == "send_result" {
			if code := value(part["code"]); code != "" && code != "0" {
				return r, false
			}
		}
		if kind := value(part["conversation_type"]); kind != "" && kind != "3" {
			return r, false
		}
		r.Conversation = cmp.Or(r.Conversation, value(part["conversation_id"]))
		r.Message = cmp.Or(r.Message, value(part["msg_id"]))
		stored = cmp.Or(stored, value(part["store_msg_id"]))
	}
	r.Message = cmp.Or(r.Message, stored)
	r.FileID = id
	return r, r.Message != "" && r.Conversation != ""
}
