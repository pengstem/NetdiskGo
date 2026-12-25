package quark

import (
	"net/http"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestMemberExpiry(t *testing.T) {
	for _, tc := range []struct {
		data  string
		vip   int
		until int64
	}{
		{`"member_type":"SUPER_VIP","super_vip_exp_at":2000000000123,"vip_exp_at":1700000000000,"exp_at":2100000000000`, 2, 2000000000123},
		{`"member_type":"SVIP","super_vip_exp_at":0,"exp_at":"2000000000"`, 2, 2000000000000},
		{`"member_type":"VIP","vip_exp_at":"2000000000123","super_vip_exp_at":1700000000000`, 1, 2000000000123},
		{`"member_type":"Z_VIP","exp_at":2000000000123`, 1, 2000000000123},
		{`"member_type":"VIP","vip_exp_at":null,"exp_at":"bad"`, 1, 0},
		{`"member_type":"NORMAL","super_vip_exp_at":1700000000000,"exp_at":1700000000000`, 0, 0},
		{`"member_type":"other","exp_at":2000000000123`, -1, 0},
	} {
		c := Open(baidu.Credentials{})
		calls := 0
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/desktop/account/userinfo" {
				return reply(200, `{"uid":1}`)
			}
			calls++
			if calls > 1 {
				return reply(200, `{"data":{"member_type":"NORMAL","total_capacity":50}}`)
			}
			return reply(200, `{"data":{"total_capacity":100,`+tc.data+`}}`)
		})
		u, err := c.User(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var want time.Time
		if tc.until > 0 {
			want = time.UnixMilli(tc.until)
		}
		m, err := c.Membership(t.Context())
		if err != nil || calls != 1 || u.VIP != tc.vip || !u.VIPUntil.Equal(want) || m.VIP != u.VIP || !m.VIPUntil.Equal(want) || m.Quota.Total != 100 {
			t.Errorf("%s: user %+v, membership %+v, calls %d, err %v", tc.data, u, m, calls, err)
		}
		m, err = c.Membership(t.Context())
		if err != nil || calls != 2 || m.VIP != 0 || !m.VIPUntil.IsZero() || m.Quota.Total != 50 {
			t.Errorf("stale membership: %+v, %v", m, err)
		}
	}
}
