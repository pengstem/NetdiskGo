module github.com/pengstem/NetdiskGo

go 1.27.5

require (
	github.com/Microsoft/go-winio v0.6.4
	github.com/ebitengine/purego v0.11.3
	github.com/egoist/mygo v1.0.0-beta.19
	github.com/go-text/typesetting v0.3.5
	github.com/godbus/dbus/v5 v5.2.4
	github.com/google/uuid v1.6.0
	github.com/ledongthuc/pdf v0.0.0-20261209143936-5d80f2d4399e
	github.com/modelcontextprotocol/go-sdk v1.9.1
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/qjfoidnh/BaiduPCS-Go v0.0.0-20260909034501-1b9131817aaf
	github.com/qjfoidnh/baidu-tools v1.2.0
	github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e
	github.com/tailscale/hujson v0.0.0-20261214173757-8cf2fc3ee7af
	github.com/xo/ivy v0.6.18
	github.com/xo/okage v0.28.0
	github.com/yinzhenyu/qrypt v0.8.0
	golang.org/x/image v0.49.0
	golang.org/x/net v0.65.0
	golang.org/x/sys v0.51.0
	golang.org/x/text v0.45.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/bitly/go-simplejson v0.5.0 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/fatih/color v1.18.0 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/jfreymuth/oggvorbis v1.0.6 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.9 // indirect
	github.com/qjfoidnh/Baidu-Login v1.4.1 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/rs/dnscache v0.0.0-20230804202142-fc85eb664529 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/tidwall/gjson v1.18.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.0 // indirect
	github.com/tphakala/go-mp3 v0.6.0 // indirect
	github.com/tphakala/simd v1.22.0 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	github.com/xo/magic v0.13.0 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
)

tool github.com/egoist/mygo/cmd/mygo

replace github.com/qjfoidnh/BaiduPCS-Go => ./third_party/baidupcs

replace github.com/yinzhenyu/qrypt => github.com/yinzhenyu-su/qrypt v0.8.0
