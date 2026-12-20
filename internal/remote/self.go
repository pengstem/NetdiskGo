package remote

import "context"

// SelfReceipt identifies a real file message in the current account's
// self conversation. It contains neither the download token nor the URL.
type SelfReceipt struct {
	FileID       string `json:"fid"`
	Conversation string `json:"conversation_id"`
	Message      string `json:"msg_id"`
}

// SelfSource renews a download without sending the message again.
type SelfSource interface {
	SelfURL(context.Context, SelfReceipt) (string, error)
}
