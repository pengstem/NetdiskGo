package app

import (
	"encoding/json"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
	"github.com/pengstem/NetdiskGo/internal/tune"
)

func TestAutoTuneOnceAcrossRestarts(t *testing.T) {
	var s settings
	if !s.beginAutoTune() {
		t.Fatal("first probe skipped")
	}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{
		string(data),
		`{"tune":{"vip":2,"result":{"version":1,"at":"2020-01-01T00:00:00Z"}}}`,
		`{"tune_attempts":{"2":"2020-01-01T00:00:00Z"}}`,
	} {
		var s settings
		if err := json.Unmarshal([]byte(data), &s); err != nil {
			t.Fatal(err)
		}
		if s.beginAutoTune() {
			t.Errorf("repeated probe for %s", data)
		}
	}
}

func TestQuarkAccountTuning(t *testing.T) {
	a := New()
	a.sess = &session{provider: quark.Provider, user: &baidu.User{UK: -1, VIP: 2}}
	r := &tune.Result{Version: tune.Version, Threads: []tune.Sample{{Value: 8, Speed: 2 << 20}}, Blocks: []tune.Sample{{Value: 2 << 20, Speed: 3 << 20}}}
	a.settings.Tune = &tuneRecord{VIP: 2, Result: &tune.Result{Version: tune.Version}}
	a.settings.QuarkTune = map[int64]*tuneRecord{-1: {VIP: 2, Result: r}}
	if cfg := a.transferConfig(); cfg.Threads != 8 || cfg.Block != 2<<20 || cfg.Ahead != 8 || cfg.Upload != 4 {
		t.Fatal(cfg)
	}
	a.sess.user.UK = -2
	if a.measured() != nil || a.transferConfig().Threads != 4 {
		t.Fatal("reused another account's measurement")
	}
	a.sess.user.UK = -1
	a.sess.user.VIP = 0
	if a.measured() != nil {
		t.Fatal("reused SVIP speeds on a free account")
	}
	a.sess.user.VIP = 2
	a.settings.Manual = true
	a.settings.Threads = 3
	if cfg := a.transferConfig(); cfg.Threads != 3 || cfg.Block != 2<<20 {
		t.Fatal(cfg)
	}
	a.sess.provider = ""
	if a.measured() != a.settings.Tune.Result {
		t.Fatal("lost Baidu settings")
	}
}
