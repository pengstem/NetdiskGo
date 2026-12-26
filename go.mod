module github.com/pengstem/NetdiskGo

go 1.27.4

require (
	github.com/ebitengine/purego v0.11.1
	github.com/egoist/mygo v1.0.0-beta.16
	github.com/godbus/dbus/v5 v5.2.2
	github.com/google/uuid v1.6.0
	github.com/klippa-app/go-pdfium v1.21.3
	github.com/qjfoidnh/BaiduPCS-Go v0.0.0-20260909034501-1b9131817aaf
	github.com/qjfoidnh/baidu-tools v1.2.0
	github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e
	github.com/xo/ivy v0.6.18
	github.com/xo/okage v0.27.1
	golang.org/x/sys v0.51.0
	golang.org/x/text v0.45.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/bitly/go-simplejson v0.5.0 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/fatih/color v1.18.0 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/jfreymuth/oggvorbis v1.0.6 // indirect
	github.com/jolestar/go-commons-pool/v2 v2.1.2 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.9 // indirect
	github.com/qjfoidnh/Baidu-Login v1.4.1 // indirect
	github.com/rs/dnscache v0.0.0-20230804202142-fc85eb664529 // indirect
	github.com/tetratelabs/wazero v1.12.0 // indirect
	github.com/tidwall/gjson v1.18.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.0 // indirect
	github.com/tphakala/go-mp3 v0.4.0 // indirect
	github.com/tphakala/simd v1.16.0 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	github.com/xo/magic v0.10.5 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)

tool github.com/egoist/mygo/cmd/mygo

replace github.com/qjfoidnh/BaiduPCS-Go => ./third_party/baidupcs
