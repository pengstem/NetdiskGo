//go:build live

package quark

import (
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestLiveQR(t *testing.T) {
	q, err := NewQRLogin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Image) == 0 {
		t.Fatal("empty QR")
	}
	if state, err := q.Poll(t.Context()); err != nil || state != baidu.QRWaiting {
		t.Fatalf("poll: %v %v", state, err)
	}
}
