# 开发与发版

```bash
go tool mygo dev                     # 带热重载运行
BAIDUNETGO_FAKE=1 go run .           # 连接内置的假网盘，不需要账号
BAIDUNETGO_FAKE=1 MYGO_AUTOMATION=/tmp/baidunetgo.sock go run -tags e2e .   # 用 socket 驱动真实窗口
go test ./...
go test -tags videocard ./app -run TestVideoCard -count=1 -v  # 需要系统 H.264 解码器
go vet ./... && gofmt -l .
GOFLAGS=-tags=mygo_nowebview,netdiskgo_release go tool mygo build         # 默认精简版
GOFLAGS=-tags=mygo_nowebview,netdiskgo_release,office go tool mygo build  # 可选完整预览版
go tool mygo build -sign "BaiduNetGo Dev"   # macOS：用固定的自签名证书签名，钥匙串的“始终允许”不会每次重新询问
```

依赖：Go 1.27.4+、MyGo v1.0.0-beta.16；Linux 需要 GTK 4；完整播放视频需要安装 mpv、VLC 或 macOS 上的 IINA。代码不使用 cgo，可以从任意平台交叉编译到 Windows / macOS / Linux。

### 构建选项

- `netdiskgo_release` 从客户端移除模拟网盘、截图、自检和窗口自动化入口。常规开发构建保留这些工具。发布工作流按 Linux、Windows 和 macOS 分三组，分别缓存 Go 模块与编译产物。
- 默认用 PDFium WebAssembly 预览 PDF。加上 `office` 标签后，[Ivy](https://github.com/xo/ivy/tree/v0.6.18) 接管 PDF 和 Office 预览。可用 `go run -tags office .` 在开发时体验。
- 两版的 PDF 下载上限均为 200 MiB。完整版另支持 32 MiB 以内的 DOC、DOCX、XLS、XLSX、PPT、PPTX。预览在内存里分页渲染，支持滚动和缩放。字体、图表和复杂排版可能与原应用有差异。遇到加密、超限或无法打开的文档时可下载到本地。
- [精简的 BaiduPCS-Go 源码](../third_party/baidupcs/README.md) 随仓库维护。更新上游时需要同步检查本地修改。

### 调试用的环境变量

| 变量 | 作用 |
|---|---|
| `BAIDUNETGO_FAKE=1` | 登录内置假网盘 `internal/fakepan` |
| `BAIDUNETGO_ROUTE=/files/照片` | 启动后打开的页面 |
| `BAIDUNETGO_GRID=1` | 以网格视图启动 |
| `BAIDUNETGO_CAPTURE=out.png` | 窗口打开几秒后截图并退出（`BAIDUNETGO_CAPTURE_AFTER=4s` 调等待时间） |
| `BAIDUNETGO_SELFTEST=report.json` | 用真实百度账号无界面地自检每项功能（在临时文件夹里进行，结束后删除）；加 `BAIDUNETGO_PROBE=1` 再测一次下载速度 |
| `BAIDUNETGO_SNAPSHOTS=dir` | 配合 `go test ./app`，把界面测试的画面存成 PNG |
| `MYGO_AUTOMATION=/tmp/baidunetgo.sock` | 配合 `go run -tags e2e .`，开放仅当前用户可访问的窗口自动化 socket；正式版不包含此入口 |

窗口自动化可读取控件、点击、输入、选择菜单并截图，协议见 [MyGo automation](https://github.com/egoist/mygo/blob/v1.0.0-beta.16/docs/plugins/automation.md)。例如列出窗口：

```bash
echo '{"id":1,"method":"windows"}' | socat - UNIX-CONNECT:/tmp/baidunetgo.sock
```

真实网盘的接口测试：`go test -tags live ./internal/baidu -run Live -v`（使用 BaiduPCS-Go 的登录）。

### 多网盘与兼容性

应用、模块和界面统一使用 NetdiskGo。如果应用数据根目录下已有 BaiduNetGo 目录，启动时会继续使用它。应用标识、钥匙串服务、签名证书和 `BAIDUNETGO_*` 调试变量沿用原名。

账号凭据中空的 `provider` 代表百度，`quark` 代表夸克。百度使用原有的正数 UK，夸克使用用户标识映射出的负数作为本地账号键。文件 ID 始终为正数，负数留给界面草稿。切换账号会关闭旧的传输队列和串流服务，异步回调通过 `updateFor` 或会话标识检查丢弃过期结果。

- `go test ./app -run 'TestProvider|TestQuark|TestSwitchBetweenProviders|TestAutoSelf'` 验证账号选择、旧会话兼容、跨网盘切换、分享转存和快传授权。
- `go test -race ./internal/quark ./internal/stream` 用模拟响应验证登录、分页、预览、链接刷新和本地 HLS 串流。
- `go test -tags live ./internal/quark -run TestLiveQR -count=1 -v` 匿名获取夸克二维码并轮询一次，无需扫码。真实账号测试可在窗口内扫码，再检查目录、头像、容量、重启后的登录状态和视频跳转。分享日志前请移除 Cookie、二维码和带签名的链接。

### 发布

推送客户端变更到 `main` 会触发自动发版（`.github/workflows/release.yml`）：跑测试 → 按版本号规则计算新版本 → 把更新说明写进 [CHANGELOG.md](../CHANGELOG.md) 并提交、打 tag → 在 GitHub 上打包 Linux（amd64 / arm64 的 .deb、tar.gz 和 AppImage）、Windows（amd64 / arm64 安装包与免安装 zip）、macOS（Apple 芯片和 Intel 分开的 .dmg，另保留通用版更新通道）→ 发布 Release。

- GitHub Actions 通过仓库密钥 `MYGO_UPDATER_PRIVATE_KEY` 签名更新包，随安装包发布各平台的更新清单、完整包和可用的增量包。客户端用 `mygo.json` 中的公钥验签。请妥善备份私钥，换密钥后旧客户端将无法安装更新。
- macOS 正式版用固定的自签名证书签名。自签名不提供 Apple 公证。
- Actions 从 `MACOS_SIGNING_P12`（Base64 编码的 PKCS#12 文件）和 `MACOS_SIGNING_PASSWORD` 导入证书到临时钥匙串，打包后校验应用标识和证书指纹。请备份原证书、私钥和密码，重建同名证书也会改变应用身份。
- 更新说明：`CHANGELOG.md` 的 `## Unreleased` 下写了内容就用它，否则按提交记录自动分成「新增 / 修复 / 改进」。
- 直接推送到 `main` 时，纯 Markdown、`docs/` 和 `.claude/` 改动跳过 CI。测试、开发工具和工作流改动会运行 CI。向 `main` 提交的 PR 只运行 CI。
- [发版规则](../tools/release/paths.go)包含客户端 Go 源码、图标、资源、依赖和打包配置，排除测试和测试数据。混合推送按实际文件差异判断。新增客户端构建输入时请同步更新规则。
- 最后一个提交带 `[skip release]` 时只跳过本次自动发布。必要时可通过 Actions 的 CI and Release 在 `main` 上手动发布。
- 发版会往 `main` 推一个 `Release vX.Y.Z` 提交，本地推送前先 `git pull --rebase`。

### 版本号规则

按用户能完成的任务判断升级幅度。代码量、提交数量和更新日志里的「新增」分类都不决定版本号。以下示例均从 `v0.14.3` 开始。

| 变化 | 提交标题末尾 | 发布结果 |
| --- | --- | --- |
| 仅修改文档、测试、工具或工作流 | 无标记 | 不发版 |
| 修复问题、调整布局、优化速度、重构、升级依赖，或为已有操作增加快捷键 | 无标记 | `v0.14.4` |
| 新增独立可用的功能，例如首次支持用 PotPlayer 串流播放 | `#minor` | `v0.15.0` |
| 破坏兼容性（例如旧配置无法迁移）或正式发布 1.0，经维护者明确决定升主版本 | `#major` | `v1.0.0` |

同一功能分多次提交时，只在首次可用的提交上标记次版本。后续修补和打磨按补丁处理。疑似破坏兼容性的改动应在推送前确认发布计划。

自动发版以最近的可达版本标签为基准，只扫描此后涉及客户端文件的非合并提交的标题和正文，自动生成更新说明也只使用这些提交，取最高级别，只升一次，低位归零。即使某次推送跳过发版，其中的标记仍可能影响下次发布。因此只在需要升版时写标记，提交正文也避免引用标记示例。

日常发布交给工作流计算版本、更新 `mygo.json` 并打标签。不要手改版本或手动指定升级幅度，以免覆盖自动计算结果。

### 目录

| 路径 | 内容 |
|---|---|
| `app/` | 原生界面：登录、浏览、预览、对话框、传输、分享、设置、动效 |
| `internal/baidu` | 网盘客户端：登录（含二维码）、列表、直链、文件操作、分享、离线 |
| `internal/auth` | 加密保存登录状态，macOS 使用同目录的 session.key（0600），其他平台优先使用系统钥匙串 |
| `internal/migrate`、`internal/pcsimport` | 沿用百度网盘 Linux 客户端、BaiduPCS-Go 的登录 |
| `internal/remote` | 基于 HTTP Range 的内存读取，预览与边播 |
| `internal/stream` | 给外部播放器用的本地回环服务，把请求拆成有界的分块 |
| `internal/pdf` | 默认使用 PDFium，可选 Ivy 预览 PDF 和 Office 文档 |
| `internal/player` | 查找并启动外部播放器 |
| `internal/transfer` | 下载 / 上传队列 |
| `internal/tune` | 测速与传输参数调优 |
| `internal/pcsport` | 移植自 BaiduPCS-Go internal 的上传流程 |
| `internal/fakepan` | 测试与演示用的假网盘服务 |
| `internal/selftest` | 真实账号自检 |
| `tools/release` | 发版：算版本号、写更新日志 |
| `tools/appicon` | 绘制应用图标 `resources/icon.png` |
| `docs/course` | 软件工程课程材料：需求、设计、项目管理、AI 开发心得、汇报讲稿 |

## 致谢

见 [NOTICE](../NOTICE)。

macOS 首次读取旧会话时会尝试从 com.pengstem.baidunetgo 钥匙串服务读取旧密钥，再用本地密钥重新加密。拒绝授权或仅有更早的开发版密钥时可重新登录。日常读写和退出登录均不操作钥匙串。请将整个应用数据目录视为敏感信息，同一用户下有权读取这两个文件的程序可以恢复登录凭据。

## 包管理器与官网

正式版发布成功后，Actions 的 [Package channels](https://github.com/pengstem/NetdiskGo/actions/workflows/channels.yml) 分别同步 Homebrew 和 AUR。只在 CI 中的 `release / publish` 成功后自动执行。改动该任务名称时同步更新筛选条件。各渠道互不等待，官网由 [NetdiskGo website](https://github.com/pengstem/NetdiskGo/actions/workflows/pages.yml) 单独构建，详见[官网说明](site/README.md)。

重试时在 Package channels 点 **Run workflow**，选择 `main` 和 `homebrew`、`aur` 或 `all`。每个渠道开始时重新读取最新正式版。重试不会创建客户端版本。不要用 CI and Release 的手动升版入口重试。

- Homebrew 使用 `TAP_SSH_KEY` 写入 `pengstem/homebrew-tap` 的 Cask，更新版本号和 DMG 的 SHA-256。Tap 的工作流会验证安装。
- AUR 使用 `AUR_SSH_KEY` 写入 `netdiskgo-bin`，同时更新 PKGBUILD 和 .SRCINFO。两种架构的包使用 GitHub 发布文件的 SHA-256，NOTICE 取自同一标签。SSH 主机公钥固定在 `tools/channels/known_hosts`。

在仓库根目录运行 `python3 -B -m unittest discover -s tools/channels` 测试 Homebrew 和 AUR 元数据更新，不会访问远端。
